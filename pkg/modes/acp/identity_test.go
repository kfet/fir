package acp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	acpsdk "github.com/coder/acp-go-sdk"
	"github.com/kfet/agent"

	"github.com/kfet/fir/pkg/ai"
	"github.com/kfet/fir/pkg/session"
	"github.com/kfet/fir/pkg/session/store"
)

// say appends a user message, which also gets the transcript on disk.
func say(t *testing.T, pa *firAgent, sid, text string) string {
	t.Helper()
	ss := pa.lookupSession(sid).session.SessionStore
	ss.AppendAgentMessage(agent.NewAgentMessage(ai.NewUserMsg(text, time.Now().UnixMilli())))
	return ss.GetSessionFile()
}

// handoff moves the live session sid to a new transcript and returns it.
func handoff(t *testing.T, pa *firAgent, sid string) string {
	t.Helper()
	time.Sleep(2 * time.Millisecond) // file names sort by creation time
	if _, err := pa.lookupSession(sid).session.HandoffNewSession(); err != nil {
		t.Fatal(err)
	}
	return say(t, pa, sid, "after handoff")
}

// newACPSession opens a session as session/new does, with one message.
func newACPSession(t *testing.T, pa *firAgent, cwd string) (sid, transcript string) {
	t.Helper()
	resp, err := pa.NewSession(context.Background(), acpsdk.NewSessionRequest{Cwd: cwd, McpServers: []acpsdk.McpServer{}})
	if err != nil {
		t.Fatal(err)
	}
	sid = string(resp.SessionId)
	return sid, say(t, pa, sid, "hello")
}

// listedIDs returns session/list's ids by transcript, and fails when two
// sessions have the same id.
func listedIDs(t *testing.T, pa *firAgent, cwd string) []string {
	t.Helper()
	resp, err := pa.listSessionsLocal(context.Background(), ListSessionsRequest{Cwd: cwd})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	var ids []string
	for _, s := range resp.Sessions {
		if seen[s.SessionId] {
			t.Errorf("id %q listed twice", s.SessionId)
		}
		seen[s.SessionId] = true
		ids = append(ids, s.SessionId)
	}
	return ids
}

// checkListed checks that session/list returns exactly the ids in want
// (transcript -> id), and that each id leads back to its transcript.
func checkListed(t *testing.T, pa *firAgent, cwd string, want map[string]string) {
	t.Helper()
	ids := listedIDs(t, pa, cwd)
	if len(ids) != len(want) {
		t.Errorf("listed %v, want %v", ids, want)
	}
	got := map[string]bool{}
	for _, id := range ids {
		got[id] = true
	}
	for file, id := range want {
		if !got[id] {
			t.Errorf("listed %v, want %q for %s", ids, id, file)
		}
		if f := pa.findTranscript(id, cwd); f != file {
			t.Errorf("id %q leads to %q, want %q", id, f, file)
		}
	}
}

func call(t *testing.T, pa *firAgent, method string, params map[string]any) (any, *acpsdk.RequestError) {
	t.Helper()
	raw, err := json.Marshal(params)
	if err != nil {
		t.Fatal(err)
	}
	return rawMethodHandler(pa, newWriteNotifier(io.Discard))(context.Background(), method, raw)
}

// restart returns a second agent on the same agent dir: a new fir process.
func restart(t *testing.T, pa *firAgent) *firAgent {
	p := &firAgent{conn: newMockConn(), sessions: map[string]*firSession{}, agentDir: pa.agentDir, options: pa.options, idleTTL: pa.idleTTL, nowFn: pa.nowFn}
	teardownAll(t, p)
	return p
}

func TestList_IDMatchesSessionNew(t *testing.T) {
	pa, cwd := newRehydrateAgent(t)
	teardownAll(t, pa)
	sid, file := newACPSession(t, pa, cwd)
	checkListed(t, pa, cwd, map[string]string{file: sid})
	if got := listedIDs(t, pa, ""); len(got) != 1 || got[0] != sid {
		t.Errorf("unscoped list = %v, want [%s]", got, sid)
	}
}

func TestList_AfterHandoff(t *testing.T) {
	pa, cwd := newRehydrateAgent(t)
	teardownAll(t, pa)
	sid, first := newACPSession(t, pa, cwd)
	second := handoff(t, pa, sid)
	want := map[string]string{second: sid, first: sessionUUIDFromPath(first)}
	checkListed(t, pa, cwd, want)
	closeSession(t, pa, sid)

	// A lost binding is recovered: the newest transcript has the handle.
	store.ForgetHandle(pa.agentDir, sid)
	pa = restart(t, pa)
	checkListed(t, pa, cwd, want)

	// The ancestor's own UUID opens the ancestor, next to the session.
	for id, file := range map[string]string{sid: second, sessionUUIDFromPath(first): first} {
		if got := resumedTranscript(t, pa, id, cwd); got != file {
			t.Errorf("resume %q opened %q, want %q", id, got, file)
		}
	}
	checkListed(t, pa, cwd, want)
}

// Opening the transcript in the CLI saves a state with no handle; the binding
// stays, so the id does too.
func TestList_HandleSurvivesCLIOpen(t *testing.T) {
	pa, cwd := newRehydrateAgent(t)
	sid, file := newACPSession(t, pa, cwd)
	closeSession(t, pa, sid)
	st, _ := session.LoadState(file)
	st.Runtime.Handle = ""
	if err := store.WriteState(file, st); err != nil {
		t.Fatal(err)
	}
	checkListed(t, restart(t, pa), cwd, map[string]string{file: sid})
}

// The listed id, the transcript's UUID and its path, in any order, all reach
// one live session.
func TestResume_AllIDsHitOneLiveSession(t *testing.T) {
	pa, cwd := newRehydrateAgent(t)
	sid, file := newACPSession(t, pa, cwd)
	closeSession(t, pa, sid)
	u := sessionUUIDFromPath(file)
	for _, lost := range []bool{false, true} {
		for _, order := range [][]string{{sid, u, file}, {u, file, sid}, {file, sid, u}} {
			if lost {
				store.ForgetHandle(pa.agentDir, sid)
			}
			p := restart(t, pa)
			for _, id := range order {
				if _, rerr := call(t, p, "session/resume", map[string]any{"sessionId": id, "cwd": cwd, "mcpServers": []any{}}); rerr != nil {
					t.Fatalf("resume %q: %v", id, rerr)
				}
				if got := liveIDs(p); len(got) != 1 || got[0] != sid {
					t.Fatalf("lost=%v: live after resume %q = %v, want [%s]", lost, id, got, sid)
				}
				if got := p.ids.alias(sid); got != id {
					t.Errorf("session echoed as %q, want %q", got, id)
				}
			}
			if got := p.lookupSession(sid).session.SessionStore.GetSessionFile(); got != file {
				t.Fatalf("opened %q, want %q", got, file)
			}
			closeSession(t, p, sid)
		}
	}
}

// fir 1.91.3 bound a second handle, the transcript UUID, when a client
// resumed a listed session. Both must still mean one session, also after it
// moved on.
func TestResume_DoubleBinding(t *testing.T) {
	pa, cwd := newRehydrateAgent(t)
	sid, file := newACPSession(t, pa, cwd)
	closeSession(t, pa, sid)
	u := sessionUUIDFromPath(file)
	if _, _, err := pa.openSession(context.Background(), u, &clientSetup{cwd: cwd, transcript: file}); err != nil {
		t.Fatal(err)
	}
	if got := pa.canonicalID(sid, cwd); got != u {
		t.Errorf("canonicalID(first handle) = %q, want %q", got, u)
	}
	pa.ids = sessionIDs{}
	second := handoff(t, pa, u)
	checkListed(t, pa, cwd, map[string]string{second: u, file: transcriptStem(file)})
	if got := pa.canonicalID(sid, cwd); got != u {
		t.Errorf("after a handoff: canonicalID(first handle) = %q, want %q", got, u)
	}
	closeSession(t, pa, u)
}

// The id a client uses keeps meaning its live session after a handoff; the
// ancestor is then listed under another id.
func TestAlias_FollowsHandoff(t *testing.T) {
	pa, cwd := newRehydrateAgent(t)
	sid, first := newACPSession(t, pa, cwd)
	closeSession(t, pa, sid)
	pa = restart(t, pa)
	u := sessionUUIDFromPath(first)
	if _, rerr := call(t, pa, "session/resume", map[string]any{"sessionId": u, "cwd": cwd, "mcpServers": []any{}}); rerr != nil {
		t.Fatal(rerr)
	}
	second := handoff(t, pa, sid)
	if got := pa.canonicalID(u, cwd); got != sid {
		t.Errorf("canonicalID(alias) = %q, want %q", got, sid)
	}
	checkListed(t, pa, cwd, map[string]string{second: sid, first: transcriptStem(first)})
}

func TestDelete_ByListedID(t *testing.T) {
	for _, live := range []bool{true, false} {
		for _, lost := range []bool{false, true} {
			pa, cwd := newRehydrateAgent(t)
			sid, first := newACPSession(t, pa, cwd)
			second := handoff(t, pa, sid)
			if !live {
				closeSession(t, pa, sid)
			}
			if lost {
				store.ForgetHandle(pa.agentDir, sid)
			}
			if _, rerr := call(t, pa, "session/delete", map[string]any{"sessionId": sid}); rerr != nil {
				t.Fatalf("live=%v lost=%v: %v", live, lost, rerr)
			}
			if fileExists(second) || !fileExists(second+deletedSuffix) || !fileExists(first) {
				t.Errorf("live=%v lost=%v: wrong transcript deleted", live, lost)
			}
			// The handle went with the session; it does not fall back to
			// the ancestor.
			checkListed(t, pa, cwd, map[string]string{first: sessionUUIDFromPath(first)})
			if f := pa.findTranscript(sid, cwd); f != "" {
				t.Errorf("deleted id still leads to %q", f)
			}
		}
	}
}

// A lost binding is found in any project directory, and a deleted newest
// transcript ends the handle in all of them.
func TestFindTranscript_LostBindingAnywhere(t *testing.T) {
	pa, cwd := newRehydrateAgent(t)
	var files []string
	for _, dir := range []string{cwd, t.TempDir()} {
		openNew(t, pa, "h", &clientSetup{cwd: dir})
		files = append(files, say(t, pa, "h", "x"))
		closeSession(t, pa, "h")
		store.ForgetHandle(pa.agentDir, "h")
		time.Sleep(2 * time.Millisecond) // file names sort by creation time
	}
	if got := pa.findTranscript("h", ""); got != files[1] {
		t.Fatalf("found %q, want the newest %q", got, files[1])
	}
	if err := os.Rename(files[1], files[1]+deletedSuffix); err != nil {
		t.Fatal(err)
	}
	if got := pa.findTranscript("h", ""); got != "" {
		t.Fatalf("deleted session fell back to %q", got)
	}
}

func TestSetTitle_ByAnyIDChangesLiveSession(t *testing.T) {
	pa, cwd := newRehydrateAgent(t)
	teardownAll(t, pa)
	sid, file := newACPSession(t, pa, cwd)
	for _, id := range []string{listedIDs(t, pa, cwd)[0], sessionUUIDFromPath(file), file} {
		if _, rerr := call(t, pa, "session/set_title", map[string]any{"sessionId": id, "title": "T " + id}); rerr != nil {
			t.Fatalf("%q: %v", id, rerr)
		}
		if got := pa.lookupSession(sid).session.GetSessionName(); got != "T "+id {
			t.Errorf("live title = %q, want %q", got, "T "+id)
		}
	}
}

// Transcripts with no UUID in the name are listed and opened by path, also
// after a handoff.
func TestNonUUIDTranscript(t *testing.T) {
	pa, cwd := newRehydrateAgent(t)
	dir := store.DefaultSessionDir(pa.agentDir, cwd)
	src := writeUUIDSession(t, pa.agentDir, cwd)
	file := filepath.Join(dir, "s.jsonl")
	if err := os.Rename(src, file); err != nil {
		t.Fatal(err)
	}
	checkListed(t, pa, cwd, map[string]string{file: file})
	if got := resumedTranscript(t, pa, file, cwd); got != file {
		t.Fatalf("opened %q", got)
	}
	second := handoff(t, pa, file)
	closeSession(t, pa, file)
	pa = restart(t, pa)
	checkListed(t, pa, cwd, map[string]string{second: file, file: "s"})
	if got := resumedTranscript(t, pa, file, cwd); got != second {
		t.Errorf("path id opened %q, want the current transcript %q", got, second)
	}
}

// A sidecar is not a session: every method answers as for an unknown id and
// leaves the file alone.
func TestSidecarPath_IsUnknownSession(t *testing.T) {
	pa, cwd := newRehydrateAgent(t)
	teardownAll(t, pa)
	file := writeUUIDSession(t, pa.agentDir, cwd)
	dir := filepath.Dir(file)
	const body = `{"type":"session","version":3,"id":"x","timestamp":"2026-12-01T00:00:00Z","cwd":"/x"}` + "\n" +
		`{"type":"message","id":"e1","parentId":"","timestamp":"2026-12-01T00:00:01Z","message":{"role":"user","content":"hi","timestamp":1}}` + "\n"
	sidecars := []string{
		file + ".state.jsonl", file + ".state.jsonl.state.jsonl", file + ".meta.json", file + ".cards", file + deletedSuffix,
		filepath.Join(dir, "ctx-"+idsTestUUID+".jsonl"),
		filepath.Join(dir, "bookmarks-"+idsTestUUID+".jsonl"),
		filepath.Join(dir, "turn-collapse-"+idsTestUUID+".jsonl"),
	}
	for _, s := range sidecars {
		if err := os.WriteFile(s, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// A binding left by fir <= 1.91.3.
	if err := store.BindHandle(pa.agentDir, sidecars[0], sidecars[0]); err != nil {
		t.Fatal(err)
	}
	methods := []string{"session/resume", "session/load", "session/prompt", "session/fork", "session/delete", "session/close", "session/set_title"}
	for _, s := range sidecars {
		for _, m := range methods {
			_, rerr := call(t, pa, m, map[string]any{
				"sessionId": s, "cwd": cwd, "mcpServers": []any{}, "title": "T",
				"prompt": []any{map[string]any{"type": "text", "text": "x"}},
			})
			if rerr == nil || rerr.Code != SessionNotFoundError {
				t.Errorf("%s %s: err = %v, want session not found", m, filepath.Base(s), rerr)
			}
		}
		if got, err := os.ReadFile(s); err != nil || string(got) != body {
			t.Errorf("%s was changed (err %v)", filepath.Base(s), err)
		}
	}
	if len(liveIDs(pa)) != 0 {
		t.Errorf("live sessions: %v", liveIDs(pa))
	}
	if got := listedIDs(t, pa, cwd); len(got) != 1 || got[0] != idsTestUUID {
		t.Errorf("listed %v, want [%s]", got, idsTestUUID)
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if got := pa.findTranscript(idsTestUUID, cwd); got != "" {
		t.Errorf("UUID lookup picked %q", got)
	}
}

// A path to a transcript that does not exist must not create one.
func TestResume_MissingPath_IsUnknownSession(t *testing.T) {
	pa, cwd := newRehydrateAgent(t)
	for _, name := range []string{"2026_" + idsTestUUID + ".jsonl", "gone.jsonl"} {
		file := filepath.Join(store.DefaultSessionDir(pa.agentDir, cwd), name)
		_, rerr := call(t, pa, "session/resume", map[string]any{"sessionId": file, "cwd": cwd, "mcpServers": []any{}})
		if rerr == nil || rerr.Code != SessionNotFoundError {
			t.Errorf("%s: err = %v, want session not found", name, rerr)
		}
		if fileExists(file) {
			t.Errorf("%s was created", name)
		}
	}
}

func BenchmarkListSessionIDs(b *testing.B) {
	agentDir, cwd := b.TempDir(), b.TempDir()
	pa := &firAgent{agentDir: agentDir}
	dir := store.DefaultSessionDir(agentDir, cwd)
	pad := make([]byte, 40<<10)
	for i := range pad {
		pad[i] = 'x'
	}
	var files []string
	for i := range 3000 {
		f := filepath.Join(dir, fmt.Sprintf("2026-12-01T00-00-00-%09dZ_00000000-0000-4000-8000-%012d.jsonl", i, i))
		st := session.SessionState{Runtime: session.RuntimeState{Cwd: string(pad), Handle: fmt.Sprint("h", i)}}
		if err := store.WriteState(f, st); err != nil {
			b.Fatal(err)
		}
		if err := os.WriteFile(f, nil, 0o600); err != nil {
			b.Fatal(err)
		}
		files = append(files, f)
	}
	for b.Loop() {
		x := pa.identities()
		for _, f := range files {
			x.idOf(f)
		}
	}
}
