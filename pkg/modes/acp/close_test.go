package acp

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	acpsdk "github.com/coder/acp-go-sdk"
	"github.com/kfet/fir/pkg/session/store"
)

func closeSession(t *testing.T, pa *firAgent, sid string) {
	t.Helper()
	if _, err := pa.CloseSession(context.Background(), acpsdk.CloseSessionRequest{SessionId: acpsdk.SessionId(sid)}); err != nil {
		t.Fatalf("session/close: %v", err)
	}
	if pa.lookupSession(sid) != nil {
		t.Fatal("closed session still in memory")
	}
}

// resumedTranscript resumes sid and returns the transcript it opened.
func resumedTranscript(t *testing.T, pa *firAgent, sid, cwd string) string {
	t.Helper()
	if _, err := pa.resumeSessionLocal(context.Background(), ResumeSessionRequest{SessionId: sid, Cwd: cwd}); err != nil {
		t.Fatalf("session/resume: %v", err)
	}
	return pa.lookupSession(sid).session.SessionStore.GetSessionFile()
}

func TestClose_ThenResume_SameTranscript(t *testing.T) {
	for _, reaped := range []bool{false, true} {
		pa, cwd := newRehydrateAgent(t)
		const sid = "acp-sid-close"
		entry := openNew(t, pa, sid, &clientSetup{cwd: cwd})
		want := entry.session.SessionStore.GetSessionFile()
		if reaped {
			reapNow(t, pa, sid, entry)
		}
		closeSession(t, pa, sid)
		if got := resumedTranscript(t, pa, sid, cwd); got != want {
			t.Errorf("reaped=%v: resumed %q, want %q", reaped, got, want)
		}
		if files, _ := filepath.Glob(filepath.Join(filepath.Dir(want), "*Z_*.jsonl")); len(transcripts(files)) != 1 {
			t.Errorf("reaped=%v: resume left extra transcripts: %v", reaped, files)
		}
	}
}

func transcripts(files []string) (out []string) {
	for _, f := range files {
		if store.IsTranscriptName(filepath.Base(f)) {
			out = append(out, f)
		}
	}
	return out
}

func TestSaveAfterClose_DoesNotRebind(t *testing.T) {
	pa, cwd := newRehydrateAgent(t)
	const sid = "acp-sid-late-save"
	entry := openNew(t, pa, sid, &clientSetup{cwd: cwd})
	closeSession(t, pa, sid)
	store.ForgetHandle(pa.agentDir, sid)
	entry.session.SaveState()
	if pa.canRehydrate(sid) {
		t.Fatal("a save after close rebound the session")
	}
}

func TestClose_UnknownSession_TypedError(t *testing.T) {
	pa, _ := newRehydrateAgent(t)
	_, err := pa.CloseSession(context.Background(), acpsdk.CloseSessionRequest{SessionId: "ghost"})
	if !promptIsNotFound(err) {
		t.Fatalf("got %v, want session-not-found", err)
	}
}

// A lost binding (pruned, or dropped by an older fir on session/close) is
// found again through the handle saved in the transcript's state.
func TestResume_LostBinding_FindsNewestTranscript(t *testing.T) {
	pa, cwd := newRehydrateAgent(t)
	const sid = "acp-sid-lost"
	var want string
	for range 2 {
		entry := openNew(t, pa, sid, &clientSetup{cwd: cwd})
		want = entry.session.SessionStore.GetSessionFile()
		closeSession(t, pa, sid)
		store.ForgetHandle(pa.agentDir, sid)
		time.Sleep(2 * time.Millisecond) // file names sort by creation time
	}
	openNew(t, pa, "acp-sid-other", &clientSetup{cwd: cwd})
	if got := resumedTranscript(t, pa, sid, cwd); got != want {
		t.Fatalf("resumed %q, want %q", got, want)
	}
}

func TestResume_UnknownSession_TypedError(t *testing.T) {
	pa, cwd := newRehydrateAgent(t)
	_, err := pa.resumeSessionLocal(context.Background(), ResumeSessionRequest{SessionId: "ghost", Cwd: cwd})
	if !promptIsNotFound(err) {
		t.Fatalf("got %v, want session-not-found", err)
	}
}

// A session opened by its transcript's UUID has that UUID as its handle. After
// a handoff the UUID and the old path both mean the current transcript, and
// the one left behind is listed under its file name.
func TestResume_FollowsBindingAfterSwitch(t *testing.T) {
	pa, cwd := newRehydrateAgent(t)
	oldPath := writeUUIDSession(t, pa.agentDir, cwd)
	resumedTranscript(t, pa, idsTestUUID, cwd)
	want := handoff(t, pa, idsTestUUID)
	closeSession(t, pa, idsTestUUID)
	for _, id := range []string{idsTestUUID, oldPath} {
		if _, err := pa.resumeSessionLocal(context.Background(), ResumeSessionRequest{SessionId: id, Cwd: cwd}); err != nil {
			t.Fatalf("session/resume %q: %v", id, err)
		}
		if got := pa.lookupSession(idsTestUUID).session.SessionStore.GetSessionFile(); got != want {
			t.Fatalf("resume %q opened %q, want %q", id, got, want)
		}
	}
	checkListed(t, pa, cwd, map[string]string{want: idsTestUUID, oldPath: transcriptStem(oldPath)})
	if got := resumedTranscript(t, pa, transcriptStem(oldPath), cwd); got != oldPath {
		t.Fatalf("the ancestor's listed id opened %q, want %q", got, oldPath)
	}
	closeSession(t, pa, transcriptStem(oldPath))
}
