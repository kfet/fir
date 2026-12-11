package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestGeneratedNameDoesNotReplaceUserName(t *testing.T) {
	ss := InMemorySessionStore(t.TempDir())
	if _, ok := ss.AppendGeneratedSessionInfo("auto one"); !ok {
		t.Fatal("generated name refused on an unnamed session")
	}
	if ss.IsSessionNameLocked() {
		t.Fatal("generated name locked the session")
	}
	ss.AppendUserSessionInfo("  chosen  ")
	if got := ss.GetSessionName(); got != "chosen" {
		t.Fatalf("name = %q", got)
	}
	if _, ok := ss.AppendGeneratedSessionInfo("auto two"); ok {
		t.Fatal("generated name replaced a user-chosen name")
	}
	if got := ss.GetSessionName(); got != "chosen" || !ss.IsSessionNameLocked() {
		t.Fatalf("name = %q locked=%v", got, ss.IsSessionNameLocked())
	}
	ss.AppendUserSessionInfo("renamed")
	if got := ss.GetSessionName(); got != "renamed" {
		t.Fatalf("user rename = %q", got)
	}
}

func TestSetUserSessionNameInFile(t *testing.T) {
	dir := t.TempDir()
	ss := NewSessionStore(t.TempDir(), dir)
	ss.AppendSessionInfo("old")
	ss.AppendCustomEntry("x", []byte(`{}`)) // make sure the file is flushed
	path := ss.GetSessionFile()

	// Held by a live store: refused, no fork.
	if err := SetUserSessionNameInFile(path, "new"); !errors.Is(err, ErrSessionBusy) {
		t.Fatalf("busy err = %v", err)
	}
	ss.Close()

	if err := SetUserSessionNameInFile(path, "new"); err != nil {
		t.Fatal(err)
	}
	re, forked := OpenSessionStore(path)
	defer re.Close()
	if forked || re.GetSessionName() != "new" || !re.IsSessionNameLocked() {
		t.Fatalf("forked=%v name=%q locked=%v", forked, re.GetSessionName(), re.IsSessionNameLocked())
	}
	entries, _ := os.ReadDir(dir)
	n := 0
	for _, e := range entries {
		if filepath.Ext(e.Name()) == ".jsonl" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d transcripts, want 1", n)
	}
	if err := SetUserSessionNameInFile(filepath.Join(dir, "missing.jsonl"), "x"); err == nil {
		t.Fatal("missing file accepted")
	}
}
