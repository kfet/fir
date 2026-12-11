package acp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"testing"

	acpsdk "github.com/coder/acp-go-sdk"
	"github.com/kfet/agent"

	"github.com/kfet/fir/pkg/ai"
	"github.com/kfet/fir/pkg/extension"
	"github.com/kfet/fir/pkg/resources"
	"github.com/kfet/fir/pkg/session"
	"github.com/kfet/fir/pkg/session/store"
)

func TestInitialize_AdvertisesTitle(t *testing.T) {
	pa := &firAgent{sessions: make(map[string]*firSession)}
	handler := rawMethodHandler(pa, newWriteNotifier(io.Discard))
	params, _ := json.Marshal(acpsdk.InitializeRequest{ProtocolVersion: 1})
	resp, rerr := handler(context.Background(), "initialize", params)
	if rerr != nil {
		t.Fatal(rerr)
	}
	raw, _ := json.Marshal(resp)
	var got acpsdk.InitializeResponse
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.AgentCapabilities.SessionCapabilities.Title == nil {
		t.Fatalf("title capability missing: %s", raw)
	}
}

func newTitleSession(t *testing.T) *session.AgentSession {
	t.Helper()
	cwd, agentDir := t.TempDir(), t.TempDir()
	a := agent.NewAgent(agent.AgentOptions{
		InitialState: &agent.AgentState{Model: &ai.Model{Provider: "test", ID: "m"}},
		ConvertToLLM: store.ConvertToLLM,
	})
	sess := session.NewAgentSession(session.AgentSessionOptions{
		Agent:          a,
		SessionStore:   store.InMemorySessionStore(cwd),
		ResourceLoader: resources.NewResourceLoader(resources.ResourceLoaderOptions{Cwd: cwd, AgentDir: agentDir}),
		Cwd:            cwd,
	})
	t.Cleanup(sess.Close)
	return sess
}

func titleUpdates(mc *mockConn) []string {
	mc.mu.Lock()
	defer mc.mu.Unlock()
	var out []string
	for _, u := range mc.updates {
		if u.Update.SessionInfoUpdate != nil {
			if v, ok := u.Update.SessionInfoUpdate.Title.Value(); ok {
				out = append(out, v)
			}
		}
	}
	return out
}

func TestSetSessionTitle_LiveSessionLocksOutGeneratedNames(t *testing.T) {
	mc := newMockConn()
	pa := &firAgent{conn: mc, sessions: map[string]*firSession{}}
	sess := newTitleSession(t)
	entry := &firSession{session: sess}
	pa.sessions["s1"] = entry
	unsub := sess.Subscribe(func(ev session.AgentSessionEvent) { pa.handleEvent("s1", entry, ev) })
	defer unsub()

	bridge := extension.NewSessionBridge(sess)
	bridge.SetSessionName("auto name") // generated: applied while unnamed
	if got := sess.GetSessionName(); got != "auto name" {
		t.Fatalf("generated name = %q", got)
	}

	resp, err := pa.SetSessionTitle(context.Background(), acpsdk.UnstableSetSessionTitleRequest{SessionId: "s1", Title: "  Client Title "})
	if err != nil || resp.Title != "Client Title" {
		t.Fatalf("resp=%+v err=%v", resp, err)
	}
	bridge.SetSessionName("later auto name")
	if got := sess.GetSessionName(); got != "Client Title" {
		t.Fatalf("generated name replaced the client title: %q", got)
	}
	got := titleUpdates(mc)
	if len(got) != 2 || got[0] != "auto name" || got[1] != "Client Title" {
		t.Fatalf("session_info_update titles = %q", got)
	}

	if _, err := pa.SetSessionTitle(context.Background(), acpsdk.UnstableSetSessionTitleRequest{SessionId: "s1", Title: "  "}); err == nil {
		t.Fatal("blank title accepted")
	}
}

func TestSetSessionTitle_StoredSession(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FIR_AGENT_DIR", dir)
	ss := store.NewSessionStore(t.TempDir(), store.DefaultSessionDir(dir, "/proj"))
	ss.AppendSessionInfo("generated")
	ss.AppendCustomEntry("x", []byte(`{}`))
	id, path := ss.GetSessionID(), ss.GetSessionFile()
	ss.Close()

	pa := &firAgent{conn: newMockConn(), sessions: map[string]*firSession{}}
	for _, sid := range []string{id, path} {
		resp, err := pa.SetSessionTitle(context.Background(), acpsdk.UnstableSetSessionTitleRequest{SessionId: acpsdk.SessionId(sid), Title: "T " + sid[:4]})
		if err != nil || resp.Title != "T "+sid[:4] {
			t.Fatalf("%s: resp=%+v err=%v", sid, resp, err)
		}
	}
	re, _ := store.OpenSessionStore(path)
	defer re.Close()
	if re.GetSessionName() != "T "+path[:4] || !re.IsSessionNameLocked() {
		t.Fatalf("stored name = %q", re.GetSessionName())
	}

	// A UUID fragment never selects a transcript.
	_, err := pa.SetSessionTitle(context.Background(), acpsdk.UnstableSetSessionTitleRequest{SessionId: acpsdk.SessionId(id[:8]), Title: "x"})
	var rq *acpsdk.RequestError
	if !errors.As(err, &rq) || rq.Code != SessionNotFoundError {
		t.Fatalf("fragment err = %v", err)
	}
}

func TestDispatch_SetTitleRouted(t *testing.T) {
	t.Setenv("FIR_AGENT_DIR", t.TempDir())
	pa := &firAgent{conn: newMockConn(), sessions: map[string]*firSession{}}
	h := rawMethodHandler(pa, newWriteNotifier(io.Discard))
	_, rerr := h(context.Background(), "session/set_title", json.RawMessage(`{"sessionId":"11111111-2222-3333-4444-555555555555","title":"x"}`))
	if rerr == nil || rerr.Code != SessionNotFoundError {
		t.Fatalf("err = %+v, want session not found", rerr)
	}
}

func TestSendCurrentTitle(t *testing.T) {
	mc := newMockConn()
	pa := &firAgent{conn: mc, sessions: map[string]*firSession{}}
	sess := newTitleSession(t)
	pa.sessions["s1"] = &firSession{session: sess}
	pa.sendCurrentTitle("s1") // unnamed: nothing sent
	pa.sendCurrentTitle("missing")
	sess.SetSessionName("Named")
	pa.sendCurrentTitle("s1")
	if got := titleUpdates(mc); len(got) != 1 || got[0] != "Named" {
		t.Fatalf("titles = %q", got)
	}
}
