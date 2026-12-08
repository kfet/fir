package extension

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kfet/agent"
	"github.com/kfet/fir/pkg/ai"
	"github.com/kfet/fir/pkg/mcp"
	"github.com/kfet/fir/pkg/session"
	"github.com/kfet/fir/pkg/session/store"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// newEchoMCP serves one MCP server with a single "echo" tool over
// streamable HTTP.
func newEchoMCP(t *testing.T) string {
	t.Helper()
	srv := sdk.NewServer(&sdk.Implementation{Name: "echo", Version: "1"}, nil)
	type in struct {
		Msg string `json:"msg"`
	}
	sdk.AddTool(srv, &sdk.Tool{Name: "echo", Description: "Echo msg."},
		func(_ context.Context, _ *sdk.CallToolRequest, a in) (*sdk.CallToolResult, any, error) {
			return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: "echo:" + a.Msg}}}, nil, nil
		})
	hs := httptest.NewServer(sdk.NewStreamableHTTPHandler(func(*http.Request) *sdk.Server { return srv }, nil))
	t.Cleanup(hs.Close)
	return hs.URL
}

// A "deferred" MCP server connects, but its tools stay off the model's tool
// list; extensions still list and call them through the bridge.
func TestSessionBridge_DeferredMCPServer(t *testing.T) {
	t.Setenv("FIR_AGENT_DIR", t.TempDir())
	sess := session.NewAgentSession(session.AgentSessionOptions{
		Agent:          agent.NewAgent(agent.AgentOptions{InitialState: &agent.AgentState{Model: &ai.Model{ID: "m"}}}),
		SessionStore:   store.InMemorySessionStore(),
		ResourceLoader: &stubResourceLoader{},
		Cwd:            t.TempDir(),
	})
	url := newEchoMCP(t)
	mgr := session.StartMCPManager(context.Background(), sess, map[string]mcp.ServerConfig{
		"lazy":  {URL: url, Transport: "streamable", Deferred: true},
		"eager": {URL: url, Transport: "streamable"},
	})
	t.Cleanup(func() { _ = mgr.Close() })

	deadline := time.Now().Add(20 * time.Second)
	for len(sess.DeferredMCPTools()["lazy"]) == 0 || !hasTool(sess, "mcp__eager__echo") {
		if time.Now().After(deadline) {
			t.Fatal("servers never connected")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if hasTool(sess, "mcp__lazy__echo") {
		t.Fatal("deferred tool advertised to the model")
	}

	if _, saved := sess.SessionState().Runtime.McpTools["lazy"]; saved {
		t.Fatal("deferred tools saved as advertised schemas")
	}

	sb := NewSessionBridge(sess)
	var found *ToolInfo
	for _, ti := range sb.ListTools() {
		if ti.Name == "mcp__lazy__echo" {
			ti := ti
			found = &ti
		}
		if ti.Name == "mcp__eager__echo" && ti.Deferred {
			t.Fatal("eager tool marked deferred")
		}
	}
	if found == nil || !found.Deferred || found.Server != "lazy" {
		t.Fatalf("deferred tool info = %+v", found)
	}
	res, err := sb.CallTool(context.Background(), "mcp__lazy__echo", map[string]any{"msg": "hi"})
	if err != nil || res.IsError || len(res.Content) == 0 || !strings.Contains(res.Content[0].Text, "echo:hi") {
		t.Fatalf("CallTool = %+v, %v", res, err)
	}
}

func hasTool(sess *session.AgentSession, name string) bool {
	_, ok := sess.GetTools().Get(name)
	return ok
}
