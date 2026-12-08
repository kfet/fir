package acp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	acpsdk "github.com/coder/acp-go-sdk"

	"github.com/kfet/agent"
	"github.com/kfet/ai"
	"github.com/kfet/fir/pkg/auth"
	"github.com/kfet/fir/pkg/models"
	"github.com/kfet/fir/pkg/session"
)

// optedIn returns client capabilities that opt in to every v1 session
// feature fir supports.
func optedIn() acpsdk.ClientCapabilities {
	return acpsdk.ClientCapabilities{
		Plan: &acpsdk.PlanCapabilities{},
		Session: &acpsdk.ClientSessionCapabilities{
			Notices:    &acpsdk.NoticeCapabilities{},
			Compaction: &acpsdk.CompactionCapabilities{},
		},
	}
}

func TestSendNotice_OptedInUsesNoticeUpdate(t *testing.T) {
	mc := newMockConn()
	pa := &firAgent{conn: mc, sessions: map[string]*firSession{}, clientCaps: optedIn()}

	pa.sendNotice("s1", "warning", "provider_retry", "retrying")

	if n := len(mc.noticesOf(NoticeMethod)); n != 0 {
		t.Fatalf("opted-in client got %d extension notices, want 0", n)
	}
	ups := mc.getUpdates()
	if len(ups) != 1 || ups[0].Update.Notice == nil {
		t.Fatalf("updates = %+v, want one notice", ups)
	}
	n := ups[0].Update.Notice
	if n.Severity != acpsdk.NoticeSeverityWarning || n.Title != "retrying" {
		t.Errorf("notice = %+v", n)
	}
	if kind, _ := fromMeta(n.Meta)["kind"].(string); kind != "provider_retry" {
		t.Errorf("notice kind = %q", kind)
	}
}

func TestNoticeSeverity(t *testing.T) {
	for in, want := range map[string]acpsdk.NoticeSeverity{
		"error": acpsdk.NoticeSeverityError, "warning": acpsdk.NoticeSeverityWarning,
		"info": acpsdk.NoticeSeverityInfo, "": acpsdk.NoticeSeverityInfo,
	} {
		if got := noticeSeverity(in); got != want {
			t.Errorf("noticeSeverity(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPlanTracker_Operations(t *testing.T) {
	mc := newMockConn()
	pt := &planTracker{conn: mc, sessionID: "s1", ops: true}

	pt.clear() // nothing shown yet: no plan_removed
	pt.update([]agent.PlanEntry{{Content: "a", Status: "pending", Priority: "high"}})
	pt.clear()
	pt.clear() // already removed

	ups := mc.getUpdates()
	if len(ups) != 2 {
		t.Fatalf("got %d updates, want 2: %+v", len(ups), ups)
	}
	pu := ups[0].Update.PlanUpdate
	if pu == nil || pu.Plan.Items == nil || pu.Plan.Items.PlanId != firPlanID || len(pu.Plan.Items.Entries) != 1 {
		t.Fatalf("first update = %+v, want plan_update items", ups[0].Update)
	}
	b, err := json.Marshal(ups[0].Update)
	if err != nil {
		t.Fatal(err)
	}
	var wire map[string]any
	_ = json.Unmarshal(b, &wire)
	if wire["sessionUpdate"] != "plan_update" {
		t.Errorf("wire = %s", b)
	}
	if rm := ups[1].Update.PlanRemoved; rm == nil || rm.PlanId != firPlanID {
		t.Fatalf("second update = %+v, want plan_removed", ups[1].Update)
	}
}

func TestSendCompactionUpdate(t *testing.T) {
	mc := newMockConn()
	pa := &firAgent{conn: mc, sessions: map[string]*firSession{}}
	if pa.sendCompactionUpdate("s1", "c1", acpsdk.CompactionStatusInProgress, "", "") {
		t.Fatal("sent compaction_update to a client that did not opt in")
	}

	pa.clientCaps = optedIn()
	if !pa.sendCompactionUpdate("s1", "c1", acpsdk.CompactionStatusCompleted, "the summary", "") {
		t.Fatal("opted-in client got no compaction_update")
	}
	pa.sendCompactionUpdate("s1", "c2", acpsdk.CompactionStatusFailed, "", "boom")
	ups := mc.getUpdates()
	if len(ups) != 2 {
		t.Fatalf("got %d updates", len(ups))
	}
	c := ups[0].Update.CompactionUpdate
	sum, _ := c.Summary.Value()
	if c.CompactionId != "c1" || c.Status != acpsdk.CompactionStatusCompleted || len(sum) != 1 || sum[0].Text.Text != "the summary" {
		t.Errorf("completed update = %+v", c)
	}
	f := ups[1].Update.CompactionUpdate
	if e, _ := f.Error.Value(); f.Status != acpsdk.CompactionStatusFailed || e != "boom" {
		t.Errorf("failed update = %+v", f)
	}
}

func TestHandleEvent_AutoCompactionReportsTimeline(t *testing.T) {
	mc := newMockConn()
	pa := &firAgent{conn: mc, sessions: map[string]*firSession{}, clientCaps: optedIn()}
	entry := &firSession{termState: newTerminalState()}

	pa.handleEvent("s1", entry, session.AgentSessionEvent{Type: "auto_compaction_start"})
	pa.handleEvent("s1", entry, session.AgentSessionEvent{Type: "auto_compaction_end",
		CompactionResult: &session.CompactionResultInfo{Summary: "kept"}})

	ups := mc.getUpdates()
	if len(ups) != 2 || ups[0].Update.CompactionUpdate == nil || ups[1].Update.CompactionUpdate == nil {
		t.Fatalf("updates = %+v", ups)
	}
	start, end := ups[0].Update.CompactionUpdate, ups[1].Update.CompactionUpdate
	if start.CompactionId != end.CompactionId || start.Status != acpsdk.CompactionStatusInProgress || end.Status != acpsdk.CompactionStatusCompleted {
		t.Errorf("start = %+v, end = %+v", start, end)
	}
	if n := len(mc.noticesOf(NoticeMethod)); n != 0 {
		t.Errorf("got %d notices", n)
	}
}

func TestWithMessageID(t *testing.T) {
	s := &firSession{}
	if u := s.withMessageID(acpsdk.UpdateAgentMessageText("x")); u.AgentMessageChunk.MessageId != nil {
		t.Fatal("chunk outside a message got an id")
	}
	s.messageID.Store("m1")
	a := s.withMessageID(acpsdk.UpdateAgentMessageText("x"))
	b := s.withMessageID(acpsdk.UpdateAgentThoughtText("y"))
	if a.AgentMessageChunk.MessageId == nil || *a.AgentMessageChunk.MessageId != "m1" ||
		b.AgentThoughtChunk.MessageId == nil || *b.AgentThoughtChunk.MessageId != "m1" {
		t.Fatalf("ids = %v / %v", a.AgentMessageChunk.MessageId, b.AgentThoughtChunk.MessageId)
	}
}

func TestHandleEvent_MessageIDPerAssistantMessage(t *testing.T) {
	mc := newMockConn()
	pa := &firAgent{conn: mc, sessions: map[string]*firSession{}}
	entry := &firSession{termState: newTerminalState()}
	msg := agent.NewAgentMessage(ai.NewAssistantMsg(ai.AssistantMessage{Role: "assistant"}))
	delta := func() {
		pa.handleEvent("s1", entry, session.AgentSessionEvent{AgentEvent: &agent.AgentEvent{
			Type: agent.EventMessageUpdate, AssistantMessageEvent: &ai.AssistantMessageEvent{Type: "text_delta", Delta: "hi"},
		}})
	}
	for i := 0; i < 2; i++ {
		pa.handleEvent("s1", entry, session.AgentSessionEvent{AgentEvent: &agent.AgentEvent{Type: agent.EventMessageStart, Message: &msg}})
		delta()
		delta()
		pa.handleEvent("s1", entry, session.AgentSessionEvent{AgentEvent: &agent.AgentEvent{Type: agent.EventMessageEnd, Message: &msg}})
	}
	var ids []string
	for _, u := range mc.getUpdates() {
		if c := u.Update.AgentMessageChunk; c != nil && c.MessageId != nil {
			ids = append(ids, string(*c.MessageId))
		}
	}
	if len(ids) != 4 || ids[0] != ids[1] || ids[2] != ids[3] || ids[0] == ids[2] {
		t.Fatalf("message ids = %v, want two pairs of equal ids", ids)
	}
}

func TestSendUsage(t *testing.T) {
	mc := newMockConn()
	pa := &firAgent{conn: mc, sessions: map[string]*firSession{}}
	// No model: context size unknown, nothing sent.
	pa.sendUsage("s1", &firSession{session: newMinimalSession(t)})
	pa.sendUsage("s1", nil)
	if n := len(mc.getUpdates()); n != 0 {
		t.Fatalf("got %d updates without a known context size", n)
	}
}

func TestAuthStatus(t *testing.T) {
	pa := &firAgent{sessions: map[string]*firSession{}}
	if st, _ := pa.authStatus(); st != acpsdk.UnstableAuthStateUnknown {
		t.Fatalf("before initialize: state = %q", st)
	}

	t.Setenv("FIR_TEST_NO_SUCH_PROVIDER_KEY", "")
	pa.authStorage = auth.NewAuthStorage(filepath.Join(t.TempDir(), "auth.json"))
	pa.authProviders = []string{"fir-test-provider"}
	if st, accts := pa.authStatus(); st != acpsdk.UnstableAuthStateUnauthenticated || len(accts) != 0 {
		t.Fatalf("no creds: state = %q accounts = %v", st, accts)
	}

	if err := pa.authStorage.Set("fir-test-provider", auth.AuthCredential{Type: "api_key", Key: "secret"}); err != nil {
		t.Fatal(err)
	}
	mc := newMockConn()
	pa.conn = mc
	resp, err := pa.UnstableAuthStatus(context.Background(), acpsdk.UnstableAuthStatusRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if resp.State != acpsdk.UnstableAuthStateAuthenticated || len(resp.Accounts) != 1 {
		t.Fatalf("resp = %+v", resp)
	}
	if d := resp.Accounts[0].Description; d == nil || *d != "api_key" {
		t.Errorf("description = %v, want api_key (never the key)", d)
	}
	pa.notifyAuthStatus()
	if n := mc.noticesOf(acpsdk.ClientMethodAuthStatusUpdate); len(n) != 1 {
		t.Fatalf("got %d auth/status_update", len(n))
	}
}

func TestBuildAuthMethods_StableTerminalAuth(t *testing.T) {
	storage := auth.NewAuthStorage(filepath.Join(t.TempDir(), "auth.json"))
	caps := acpsdk.ClientCapabilities{Auth: acpsdk.AuthCapabilities{Terminal: true}}
	methods := buildAuthMethods(storage, models.NewModelRegistry(storage, ""), caps)
	var terminal int
	for _, m := range methods {
		if m.Type != AuthMethodTypeTerminal {
			continue
		}
		terminal++
		if len(m.Args) != 2 || m.Args[0] != "--login" || m.Meta != nil {
			t.Errorf("terminal method = %+v", m)
		}
	}
	if len(storage.GetOAuthProviders()) > 0 && terminal == 0 {
		t.Fatal("no terminal auth methods for a client with auth.terminal")
	}
}

func TestDeleteSession_SoftDeletes(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FIR_AGENT_DIR", dir)
	id := "11111111-2222-3333-4444-555555555555"
	sdir := filepath.Join(dir, "sessions", "--proj--")
	if err := os.MkdirAll(sdir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(sdir, "2026-12-07T00-00-00_"+id+".jsonl")
	if err := os.WriteFile(path, []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pa := &firAgent{conn: newMockConn(), sessions: map[string]*firSession{}}

	if _, err := pa.DeleteSession(context.Background(), acpsdk.DeleteSessionRequest{SessionId: acpsdk.SessionId(id)}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("transcript still listed: %v", err)
	}
	if _, err := os.Stat(path + deletedSuffix); err != nil {
		t.Fatalf("soft-deleted file missing: %v", err)
	}
	// Gone now: a second delete reports session not found.
	_, err := pa.DeleteSession(context.Background(), acpsdk.DeleteSessionRequest{SessionId: acpsdk.SessionId(id)})
	var re *acpsdk.RequestError
	if !errors.As(err, &re) || re.Code != SessionNotFoundError {
		t.Fatalf("second delete err = %v", err)
	}
	if _, err := pa.DeleteSession(context.Background(), acpsdk.DeleteSessionRequest{}); err == nil {
		t.Fatal("empty sessionId accepted")
	}
}

func TestDispatch_SessionCloseAndDelete(t *testing.T) {
	t.Setenv("FIR_AGENT_DIR", t.TempDir())
	pa := &firAgent{conn: newMockConn(), sessions: map[string]*firSession{}}
	h := rawMethodHandler(pa, newWriteNotifier(io.Discard))
	for _, m := range []string{"session/close", "session/delete"} {
		_, rerr := h(context.Background(), m, json.RawMessage(`{"sessionId":"nope"}`))
		if rerr == nil || rerr.Code != SessionNotFoundError {
			t.Errorf("%s: err = %+v, want session not found (method must be routed)", m, rerr)
		}
	}
	resp, rerr := h(context.Background(), acpsdk.AgentMethodAuthStatus, nil)
	if rerr != nil {
		t.Fatalf("auth/status: %+v", rerr)
	}
	if r, ok := resp.(acpsdk.UnstableAuthStatusResponse); !ok || r.State != acpsdk.UnstableAuthStateUnknown {
		t.Errorf("auth/status = %+v", resp)
	}
}

func TestDeleteSession_RequiresFullID(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FIR_AGENT_DIR", dir)
	sdir := filepath.Join(dir, "sessions", "--proj--")
	if err := os.MkdirAll(sdir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(sdir, "2026-12-07T00-00-00_11111111-2222-3333-4444-555555555555.jsonl")
	if err := os.WriteFile(path, []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pa := &firAgent{conn: newMockConn(), sessions: map[string]*firSession{}}
	for _, id := range []string{"2026", "11111111", "jsonl"} {
		if _, err := pa.DeleteSession(context.Background(), acpsdk.DeleteSessionRequest{SessionId: acpsdk.SessionId(id)}); err == nil {
			t.Errorf("partial id %q accepted", id)
		}
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("a partial id deleted another session: %v", err)
	}
}
