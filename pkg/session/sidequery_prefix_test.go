package session

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/kfet/agent"
	core "github.com/kfet/ai"
	"github.com/kfet/fir/pkg/ai"
	"github.com/kfet/fir/pkg/ai/providers"
	"github.com/stretchr/testify/require"
)

// wireRequest is one captured Anthropic request.
type wireRequest struct {
	body map[string]any
	beta string
}

// fakeAnthropic records request bodies and answers each with the next
// scripted reply ("tool" = a call of the probe tool, anything else = text).
type fakeAnthropic struct {
	mu      sync.Mutex
	replies []string
	reqs    []wireRequest
}

func (f *fakeAnthropic) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	var body map[string]any
	_ = json.Unmarshal(raw, &body)
	f.mu.Lock()
	f.reqs = append(f.reqs, wireRequest{body, r.Header.Get("anthropic-beta")})
	n := len(f.reqs)
	reply := "ok"
	if len(f.replies) > 0 {
		reply, f.replies = f.replies[0], f.replies[1:]
	}
	f.mu.Unlock()

	block, delta, stop := `{"type":"text","text":""}`, `{"type":"text_delta","text":"`+reply+`"}`, "end_turn"
	if reply == "tool" {
		block = fmt.Sprintf(`{"type":"tool_use","id":"toolu_%d","name":"probe","input":{}}`, n)
		delta, stop = `{"type":"input_json_delta","partial_json":"{}"}`, "tool_use"
	}
	w.Header().Set("Content-Type", "text/event-stream")
	for _, ev := range [][2]string{
		{"message_start", `{"type":"message_start","message":{"id":"m","role":"assistant","content":[],"usage":{"input_tokens":10,"output_tokens":1}}}`},
		{"content_block_start", `{"type":"content_block_start","index":0,"content_block":` + block + `}`},
		{"content_block_delta", `{"type":"content_block_delta","index":0,"delta":` + delta + `}`},
		{"content_block_stop", `{"type":"content_block_stop","index":0}`},
		{"message_delta", `{"type":"message_delta","delta":{"stop_reason":"` + stop + `"},"usage":{"output_tokens":5}}`},
		{"message_stop", `{"type":"message_stop"}`},
	} {
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev[0], ev[1])
	}
}

func (f *fakeAnthropic) requests() []wireRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]wireRequest(nil), f.reqs...)
}

// stripCC drops cache_control markers: they choose what is written, and are
// not part of the cached prefix.
func stripCC(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, e := range x {
			if k != "cache_control" {
				out[k] = stripCC(e)
			}
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = stripCC(e)
		}
		return out
	}
	return v
}

// prefixSession is a session on the real stream factory and the real
// Anthropic provider, talking to a fake server, with one large-schema tool.
func prefixSession(t *testing.T, tracking bool, replies ...string) (*AgentSession, *fakeAnthropic, *atomic.Int32) {
	t.Helper()
	f := &fakeAnthropic{replies: replies}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)

	s := newSideQueryTestSession(t)
	s.Agent.SetModel(&ai.Model{ID: "claude-exec", API: ai.ApiAnthropicMessages, Provider: ai.ProviderAnthropic, BaseURL: srv.URL, MaxTokens: 8192})
	s.Agent.SetSystemPrompt(big("You are fir."))
	providers.RegisterAnthropic(ai.DefaultRegistry)
	t.Setenv("ANTHROPIC_API_KEY", "k")
	runs := &atomic.Int32{}
	s.Agent.UpdateTools(func(ts *agent.ToolSet) {
		ts.Add(agent.AgentTool{
			Tool: core.Tool{Name: "probe", Description: big("probe the thing"), Parameters: map[string]any{"type": "object", "properties": map[string]any{}}},
			Execute: func(context.Context, string, map[string]any, agent.AgentToolUpdateCallback) (agent.AgentToolResult, error) {
				runs.Add(1)
				return agent.AgentToolResult{Content: []core.ToolResultContent{{Type: "text", Text: big("probe output")}}}, nil
			},
		})
	})
	if tracking {
		s.EnableContextProvenance(func() bool { return true }, nil)
	}
	return s, f, runs
}

func runMainTurn(t *testing.T, s *AgentSession) {
	t.Helper()
	require.NoError(t, s.Agent.Prompt(big("do the thing")))
	s.Agent.WaitForIdle()
	require.Empty(t, s.Agent.State().Error)
}

func ctxTurnRows(t *testing.T, s *AgentSession) int {
	t.Helper()
	p := filepath.Join(filepath.Dir(s.SessionStore.GetSessionFile()), CtxFileName(s.SessionStore.GetSessionID()))
	b, _ := os.ReadFile(p)
	return strings.Count(string(b), `"kind":"turn"`)
}

// A same-model side query must extend main's request: same beta header,
// tools, system prompt and messages. Tools lead Anthropic's cache key, so any
// difference there re-bills the whole transcript as a cache write.
func TestSideQueryStream_SharesMainPrefix(t *testing.T) {
	for _, tracking := range []bool{false, true} {
		t.Run(fmt.Sprintf("tracking=%v", tracking), func(t *testing.T) {
			s, f, runs := prefixSession(t, tracking, "tool", "done", "advice")
			runMainTurn(t, s)
			rows := ctxTurnRows(t, s)

			res, err := s.SideQueryStream(context.Background(), "what now?", nil, nil)
			require.NoError(t, err)
			require.Equal(t, "advice", res.Text)

			reqs := f.requests()
			require.Len(t, reqs, 3)
			main, side := reqs[1], reqs[2]
			require.NotEmpty(t, main.body["tools"])
			require.Equal(t, tracking, strings.Contains(fmt.Sprint(main.body), "[ctx:"), "fixture: tags follow tracking")

			require.Equal(t, stripCC(main.body["tools"]), stripCC(side.body["tools"]), "tools")
			require.Equal(t, main.beta, side.beta, "beta header")
			require.Equal(t, stripCC(main.body["system"]), stripCC(side.body["system"]), "system")
			mm := stripCC(main.body["messages"]).([]any)
			sm := stripCC(side.body["messages"]).([]any)
			require.Greater(t, len(sm), len(mm))
			require.Equal(t, mm, sm[:len(mm)], "messages")

			require.NotContains(t, side.body, "tool_choice", "tool_choice is part of the messages cache key")
			require.EqualValues(t, 1, runs.Load(), "only main runs tools")
			require.Equal(t, rows, ctxTurnRows(t, s), "a side query is not a recorded turn")
			if tracking {
				require.Equal(t, 2, rows)
			}
		})
	}
}

// A tool call in a side-query reply is never run and never shown as the
// answer: the question is asked again without tools.
func TestSideQueryStream_ToolCallReplyAsksAgainWithoutTools(t *testing.T) {
	s, f, runs := prefixSession(t, false, "tool", "done", "tool", "advice")
	runMainTurn(t, s)

	res, err := s.SideQueryStream(context.Background(), "what now?", nil, nil)
	require.NoError(t, err)
	require.Equal(t, "advice", res.Text)
	require.Equal(t, 20, res.TokensIn, "usage covers both calls")
	require.Equal(t, 10, res.TokensOut)
	require.EqualValues(t, 1, runs.Load())

	reqs := f.requests()
	require.Len(t, reqs, 4)
	require.NotEmpty(t, reqs[2].body["tools"])
	require.NotContains(t, reqs[3].body, "tools")
}

// Calls that cannot read main's cache must not pay for its tool schemas.
func TestSideQueryStream_NoToolsWithoutSharedPrefix(t *testing.T) {
	s, f, _ := prefixSession(t, true, "tool", "done")
	runMainTurn(t, s)
	_, err := s.SideQueryStream(context.Background(), "q", &SideQueryOptions{Messages: []SideQueryMessage{}}, nil)
	require.NoError(t, err)

	s.Agent.UpdateTools(func(ts *agent.ToolSet) { ts.Remove("probe") })
	require.NotNil(t, s.sideQueryMainTools(nil), "a session without tools still shares its prefix")

	other := *s.Agent.State().Model
	other.ID = "claude-other"
	require.Nil(t, s.sideQueryMainTools(&other), "another model")
	openai := *s.Agent.State().Model
	openai.API = "openai-responses"
	s.Agent.SetModel(&openai)
	require.Nil(t, s.sideQueryMainTools(nil), "another API")

	reqs := f.requests()
	require.NotContains(t, reqs[2].body, "tools", "caller-supplied thread")
}
