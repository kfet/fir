package session

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kfet/agent"
	"github.com/kfet/ai"
	"github.com/kfet/fir/pkg/auth"
	"github.com/kfet/fir/pkg/config"
	"github.com/kfet/fir/pkg/models"
	"github.com/kfet/fir/pkg/resources"
	"github.com/kfet/fir/pkg/sections"
	fmsg "github.com/kfet/fir/pkg/session/store"
)

// newBranchTestSession builds a session whose agent carries the branch gate's
// ReplaceContext hook, as sdk.go wires it in production.
func newBranchTestSession(t *testing.T) *AgentSession {
	t.Helper()
	cwd, agentDir := t.TempDir(), t.TempDir()
	st := fmsg.InMemorySessionStore(cwd)
	sec := newSectionTracker(sections.NewStore(filepath.Join(agentDir, "sections")))
	gate := newBranchGate(st, sec)
	rl := resources.NewResourceLoader(resources.ResourceLoaderOptions{Cwd: cwd, AgentDir: agentDir})
	_ = rl.Reload()
	a := agent.NewAgent(agent.AgentOptions{
		InitialState: &agent.AgentState{
			Model:         &ai.Model{ID: "test-model", Provider: "test-provider", ContextWindow: 100000, MaxTokens: 4096},
			ThinkingLevel: agent.ThinkingOff,
		},
		ConvertToLLM:   func(m []agent.AgentMessage) ([]ai.Message, error) { return sec.convert(m, fmsg.ConvertToLLM) },
		ReplaceContext: gate.replaceContext,
	})
	s := NewAgentSession(AgentSessionOptions{
		Agent:           a,
		SessionStore:    st,
		SettingsManager: config.NewSettingsManager(cwd, agentDir),
		ResourceLoader:  rl,
		ModelRegistry:   models.NewModelRegistry(auth.NewAuthStorage(filepath.Join(agentDir, "auth.json")), ""),
		Cwd:             cwd,
		sections:        sec,
		branches:        gate,
	})
	t.Cleanup(s.Close)
	return s
}

// userEntryID returns the id of the persisted user entry containing text.
// Persistence trails the instant mock stream, so it polls the store (the
// store offers no subscription); it never calls t.Fatal because it runs on
// tool and stream goroutines.
func userEntryID(t *testing.T, s *AgentSession, text string) string {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		for _, e := range s.SessionStore.GetBranch("") {
			if e.Type == "message" && strings.Contains(string(e.RawMessage), text) && strings.Contains(string(e.RawMessage), `"user"`) {
				return e.ID
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Errorf("no user entry %q on the current branch", text)
	return "missing"
}

func contextMentions(c ai.Context, needle string) bool {
	for _, m := range c.Messages {
		if strings.Contains(llmText(m), needle) {
			return true
		}
	}
	return false
}

func llmText(m ai.Message) string {
	var b strings.Builder
	if u := m.AsUser(); u != nil {
		if s, ok := u.Content.(string); ok {
			b.WriteString(s)
		}
		if parts, ok := u.Content.([]any); ok {
			for _, p := range parts {
				if tc, ok := p.(ai.TextContent); ok {
					b.WriteString(tc.Text)
				}
				if tc, ok := p.(*ai.TextContent); ok {
					b.WriteString(tc.Text)
				}
			}
		}
	}
	if a := m.AsAssistant(); a != nil {
		for _, c := range a.Content {
			if c.Text != nil {
				b.WriteString(c.Text.Text)
			}
			if c.ToolCall != nil {
				b.WriteString("toolcall:" + c.ToolCall.Name)
			}
		}
	}
	if tr := m.AsToolResult(); tr != nil {
		for _, c := range tr.Content {
			b.WriteString(c.Text)
		}
	}
	return b.String()
}

// A tool handler that calls BranchTo mid-turn: the next request already runs
// on the new branch, the turn continues, and store, agent state and the LLM
// view agree. The old branch stays in the tree.
func TestBranchTo_MidTurnFromTool(t *testing.T) {
	s := newBranchTestSession(t)
	var branchErr error
	addWorkTool(s, func() { branchErr = s.BranchTo(userEntryID(t, s, "task"), "DIGEST-TEXT", "") })
	r := &recordingStream{reply: func(i int) *ai.AssistantMessage {
		if i == 0 {
			return pcToolCall()
		}
		return pcText("final")
	}}
	s.Agent.SetStreamFn(r.fn)

	if err := s.Prompt("task"); err != nil {
		t.Fatal(err)
	}
	s.Agent.WaitForIdle()
	if branchErr != nil {
		t.Fatal(branchErr)
	}

	calls := r.requests()
	if len(calls) != 2 {
		t.Fatalf("requests = %d, want 2", len(calls))
	}
	next := calls[1]
	if !contextMentions(next, "DIGEST-TEXT") || !contextMentions(next, "task") {
		t.Fatal("second request lacks the user prompt or the digest")
	}
	if contextMentions(next, "tool-output") || contextMentions(next, "toolcall:work") {
		t.Fatal("collapsed tool call/result reached the second request")
	}

	// Store: user -> branch_summary -> final assistant.
	var types []string
	for _, e := range s.SessionStore.GetBranch("") {
		if e.Type == "message" || e.Type == "branch_summary" {
			types = append(types, e.Type)
		}
	}
	if got := strings.Join(types, ","); got != "message,branch_summary,message" {
		t.Fatalf("branch entries = %s", got)
	}
	built := s.SessionStore.BuildSessionContext().Messages
	if n := len(s.Agent.State().Messages); n != len(built) {
		t.Fatalf("agent messages %d != rebuilt %d", n, len(built))
	}
	// The collapsed tool result is still in the tree.
	found := false
	for _, e := range s.SessionStore.GetEntries() {
		if strings.Contains(string(e.RawMessage), "tool-output") {
			found = true
		}
	}
	if !found {
		t.Fatal("old branch was lost")
	}
}

func TestBranchTo_IdleAndValidation(t *testing.T) {
	s := newBranchTestSession(t)
	r := &recordingStream{reply: func(int) *ai.AssistantMessage { return pcText("a1") }}
	s.Agent.SetStreamFn(r.fn)
	if err := s.Prompt("first"); err != nil {
		t.Fatal(err)
	}
	s.Agent.WaitForIdle()

	if err := s.BranchTo(BranchRoot, "  ", ""); err == nil {
		t.Fatal("empty summary accepted")
	}
	if err := s.BranchTo("nope", "x", ""); err == nil {
		t.Fatal("unknown entry accepted")
	}
	if err := s.BranchTo("", "x", ""); err == nil {
		t.Fatal("empty entry accepted")
	}
	if err := s.BranchTo(BranchRoot, "x", "stale-leaf"); err == nil {
		t.Fatal("moved-on if_leaf accepted")
	}
	if err := s.BranchTo(BranchRoot, "ROOT-DIGEST", s.SessionStore.GetLeafID()); err != nil {
		t.Fatal(err)
	}
	msgs := s.Agent.State().Messages
	if len(msgs) != 1 || !strings.Contains(llmTextAgent(msgs[0]), "ROOT-DIGEST") {
		t.Fatalf("after root branch, messages = %d", len(msgs))
	}
	// The pre-branch user entry is no longer an ancestor of the leaf.
	var oldID string
	for _, e := range s.SessionStore.GetEntries() {
		if e.Type == "message" && strings.Contains(string(e.RawMessage), "first") {
			oldID = e.ID
		}
	}
	if err := s.BranchTo(oldID, "x", ""); err == nil {
		t.Fatal("non-ancestor entry accepted")
	}
}

// A conditional request never queues: applied mid-run it would drop the
// user message that started the run.
func TestBranchTo_IfLeafRefusedWhileStreaming(t *testing.T) {
	s := newBranchTestSession(t)
	var branchErr error
	r := &recordingStream{reply: func(i int) *ai.AssistantMessage {
		if i == 1 {
			branchErr = s.BranchTo(BranchRoot, "DIGEST", s.SessionStore.GetLeafID())
		}
		return pcText("a1")
	}}
	s.Agent.SetStreamFn(r.fn)
	for _, p := range []string{"first", "keep me"} {
		if err := s.Prompt(p); err != nil {
			t.Fatal(err)
		}
		s.Agent.WaitForIdle()
	}
	if branchErr == nil {
		t.Fatal("conditional branch accepted while streaming")
	}
	if got := llmTextAgent(s.Agent.State().Messages[2]); !strings.Contains(got, "keep me") {
		t.Fatalf("user message lost: %q", got)
	}
}

func llmTextAgent(m agent.AgentMessage) string {
	out, _ := fmsg.ConvertToLLM([]agent.AgentMessage{m})
	var b strings.Builder
	for _, x := range out {
		b.WriteString(llmText(x))
	}
	return b.String()
}

// A request left pending when the run ends without another LLM call is
// applied at agent_end; a second request in the same turn is refused.
func TestBranchTo_PendingAppliedAtRunEnd(t *testing.T) {
	s := newBranchTestSession(t)
	var second error
	r := &recordingStream{reply: func(int) *ai.AssistantMessage { return pcText("a1") }}
	r.onRequest = func(i int) {
		if i == 0 {
			id := userEntryID(t, s, "hello")
			if err := s.BranchTo(id, "LATE-DIGEST", ""); err != nil {
				t.Error(err)
			}
			second = s.BranchTo(id, "again", "")
		}
	}
	s.Agent.SetStreamFn(r.fn)
	if err := s.Prompt("hello"); err != nil {
		t.Fatal(err)
	}
	s.Agent.WaitForIdle()
	if second == nil {
		t.Fatal("second pending request accepted")
	}
	last := s.SessionStore.GetBranch("")
	if e := last[len(last)-1]; e.Type != "branch_summary" || e.Summary != "LATE-DIGEST" {
		t.Fatalf("leaf = %s %q, want the branch summary", e.Type, e.Summary)
	}
	if n := len(s.Agent.State().Messages); n != len(s.SessionStore.BuildSessionContext().Messages) {
		t.Fatal("agent state out of sync with store")
	}
}
