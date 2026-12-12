package acp

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"strings"
	"sync"
	"testing"

	acpsdk "github.com/coder/acp-go-sdk"

	"github.com/kfet/fir/pkg/session/store"
)

const idsTestUUID = "5d0c6b1e-7a2f-4c3d-9e8f-0a1b2c3d4e5f"

// writeUUIDSession writes a resumable transcript named <ts>_<uuid>.jsonl and
// returns its path.
func writeUUIDSession(t *testing.T, agentDir, cwd string) string {
	t.Helper()
	dir := store.DefaultSessionDir(agentDir, cwd)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := dir + "/2026-12-01T00-00-00-000000000Z_" + idsTestUUID + ".jsonl"
	lines := []string{
		`{"type":"session","version":3,"id":"` + idsTestUUID + `","timestamp":"2026-12-01T00:00:00Z","cwd":"` + cwd + `"}`,
		`{"type":"message","id":"e1","parentId":"","timestamp":"2026-12-01T00:00:01Z","message":{"role":"user","content":"hi","timestamp":1}}`,
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func teardownAll(t *testing.T, pa *firAgent) {
	t.Cleanup(func() {
		pa.mu.Lock()
		ids := make([]string, 0, len(pa.sessions))
		for id := range pa.sessions {
			ids = append(ids, id)
		}
		pa.mu.Unlock()
		for _, id := range ids {
			if e, ok := pa.removeSession(id); ok {
				pa.teardownSession(context.Background(), id, e)
			}
		}
	})
}

func liveIDs(pa *firAgent) []string {
	pa.mu.Lock()
	defer pa.mu.Unlock()
	var ids []string
	for id := range pa.sessions {
		ids = append(ids, id)
	}
	return ids
}

func TestSessionUUIDFromPath(t *testing.T) {
	for in, want := range map[string]string{
		"/s/--p--/2026-12-01T00-00-00Z_" + idsTestUUID + ".jsonl": idsTestUUID,
		"2026_" + idsTestUUID + ".jsonl":                          idsTestUUID,
		"/s/--p--/2026_not-a-uuid.jsonl":                          "",
		idsTestUUID:                                               idsTestUUID,
	} {
		if got := sessionUUIDFromPath(in); got != want {
			t.Errorf("sessionUUIDFromPath(%q) = %q, want %q", in, got, want)
		}
	}
	if got := canonicalSessionID("/s/2026_not-a-uuid.jsonl"); got != "/s/2026_not-a-uuid.jsonl" {
		t.Errorf("path without uuid must pass through, got %q", got)
	}
}

func TestListSessions_ReturnsUUID(t *testing.T) {
	pa, cwd := newRehydrateAgent(t)
	path := writeUUIDSession(t, pa.agentDir, cwd)
	resp, err := pa.listSessionsLocal(context.Background(), ListSessionsRequest{Cwd: cwd})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Sessions) != 1 || resp.Sessions[0].SessionId != idsTestUUID {
		t.Fatalf("sessions = %+v, want one with id %s (not %s)", resp.Sessions, idsTestUUID, path)
	}
}

// Resuming by path and then by UUID (in either order, through the dispatcher)
// must address one live session keyed by the UUID: never two.
func TestResume_PathAndUUIDHitSameLiveSession(t *testing.T) {
	for _, order := range [][2]bool{{true, false}, {false, true}} {
		pa, cwd := newRehydrateAgent(t)
		teardownAll(t, pa)
		path := writeUUIDSession(t, pa.agentDir, cwd)
		handler := rawMethodHandler(pa, newWriteNotifier(io.Discard))
		for _, byPath := range order {
			id := idsTestUUID
			if byPath {
				id = path
			}
			params, _ := json.Marshal(map[string]any{"sessionId": id, "cwd": cwd, "mcpServers": []any{}})
			if _, rerr := handler(context.Background(), "session/resume", params); rerr != nil {
				t.Fatalf("resume %q: %v", id, rerr)
			}
			if got := liveIDs(pa); len(got) != 1 || got[0] != idsTestUUID {
				t.Fatalf("live sessions after resume %q = %v, want [%s]", id, got, idsTestUUID)
			}
		}
		e := pa.lookupSession(idsTestUUID)
		if e == nil || e.session.SessionStore.GetSessionFile() != path {
			t.Fatalf("live session does not use the transcript %s", path)
		}
	}
}

// Every request naming a session by path reaches handlers as the UUID.
func TestInbound_NormalisesPathOnEveryMethod(t *testing.T) {
	var s sessionIDs
	path := "/s/--p--/2026_" + idsTestUUID + ".jsonl"
	for _, method := range []string{"session/prompt", "session/cancel", "session/close", "session/delete", "session/set_title", "session/fork", SteerMethod} {
		raw, _ := json.Marshal(map[string]any{"sessionId": path, "x": method})
		var got map[string]any
		if err := json.Unmarshal(s.inbound(raw), &got); err != nil {
			t.Fatal(err)
		}
		if got["sessionId"] != idsTestUUID || got["x"] != method {
			t.Errorf("%s: params = %v", method, got)
		}
	}
	if s.hint(idsTestUUID) != path {
		t.Errorf("hint = %q, want %q", s.hint(idsTestUUID), path)
	}
}

type lockedBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuf) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuf) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

// A client that resumed with a path keeps hearing about the session under
// that path; once it uses the UUID, it hears the UUID. Other sessions are
// untouched.
func TestAlias_EchoesPathToPathClients(t *testing.T) {
	pa := &firAgent{sessions: map[string]*firSession{}}
	out := &lockedBuf{}
	pr, pw := io.Pipe()
	t.Cleanup(func() { pw.Close() })
	conn := acpsdk.NewConnection(rawMethodHandler(pa, newWriteNotifier(io.Discard)), out, pr)
	rc := &rawConn{conn: conn, ids: &pa.ids}

	path := "/s/--p--/2026_" + idsTestUUID + ".jsonl"
	pa.ids.inbound(json.RawMessage(`{"sessionId":"` + path + `"}`))

	send := func(id string) string {
		before := len(out.String())
		if err := rc.SessionUpdate(context.Background(), acpsdk.SessionNotification{
			SessionId: acpsdk.SessionId(id), Update: acpsdk.UpdateAgentMessageText("x"),
		}); err != nil {
			t.Fatal(err)
		}
		return out.String()[before:]
	}
	if got := send(idsTestUUID); !strings.Contains(got, `"sessionId":"`+path+`"`) {
		t.Errorf("notification not aliased: %s", got)
	}
	other := "11111111-2222-4333-8444-555555555555"
	if got := send(other); !strings.Contains(got, `"sessionId":"`+other+`"`) {
		t.Errorf("unrelated session rewritten: %s", got)
	}
	// Responses carrying the session id are aliased too.
	if m, ok := pa.ids.outbound(map[string]any{"sessionId": idsTestUUID}).(map[string]json.RawMessage); !ok || string(m["sessionId"]) != `"`+path+`"` {
		t.Errorf("response not aliased: %v", m)
	}

	pa.ids.inbound(json.RawMessage(`{"sessionId":"` + idsTestUUID + `"}`))
	if got := send(idsTestUUID); !strings.Contains(got, `"sessionId":"`+idsTestUUID+`"`) {
		t.Errorf("alias not cleared after UUID use: %s", got)
	}
}

// Older builds bound the rehydrate handle under the path id a client resumed
// with. After the client sends that path again, the UUID must still find it.
func TestRehydrate_FindsHandleBoundUnderPath(t *testing.T) {
	pa, cwd := newRehydrateAgent(t)
	path := writeUUIDSession(t, pa.agentDir, cwd)
	if err := store.BindHandle(pa.agentDir, path, path); err != nil {
		t.Fatal(err)
	}
	if pa.canRehydrate(idsTestUUID) {
		t.Fatal("UUID resolved with no alias recorded; fixture is wrong")
	}
	pa.ids.inbound(json.RawMessage(`{"sessionId":"` + path + `"}`))
	if got := pa.resolveTranscript(idsTestUUID); got != path {
		t.Fatalf("resolveTranscript(uuid) = %q, want %q", got, path)
	}
}

func TestForgetSession_DropsHandleBoundUnderPath(t *testing.T) {
	pa, cwd := newRehydrateAgent(t)
	path := writeUUIDSession(t, pa.agentDir, cwd)
	if err := store.BindHandle(pa.agentDir, path, path); err != nil {
		t.Fatal(err)
	}
	pa.ids.inbound(json.RawMessage(`{"sessionId":"` + path + `"}`))
	if !pa.forgetSession(idsTestUUID) {
		t.Fatal("forgetSession reported nothing bound")
	}
	if store.ResolveHandle(pa.agentDir, path) != "" {
		t.Fatal("path binding survived forgetSession")
	}
	if pa.ids.hint(idsTestUUID) != "" || pa.ids.alias(idsTestUUID) != idsTestUUID {
		t.Fatal("alias/hint survived forgetSession")
	}
}
