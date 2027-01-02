package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func handleState(h, pad string) map[string]any {
	return map[string]any{"runtime": map[string]any{"meta": map[string]any{"handle": "decoy", "pad": pad}, "handle": h}}
}

func TestSavedHandle(t *testing.T) {
	file := filepath.Join(t.TempDir(), "2026_x.jsonl")
	if got := SavedHandle(file); got != "" {
		t.Fatalf("no state: %q", got)
	}
	// Lines longer than the read chunk, and a change that the cache must see.
	big := strings.Repeat("x", 200<<10)
	for _, h := range []string{"h1", "h2", ""} {
		if err := WriteState(file, handleState(h, big)); err != nil {
			t.Fatal(err)
		}
		if got := SavedHandle(file); got != h {
			t.Fatalf("SavedHandle = %q, want %q", got, h)
		}
	}
	if err := WriteState(file, handleState("h3", "")); err != nil {
		t.Fatal(err)
	}
	// A torn final line is skipped.
	f, err := os.OpenFile(StatePath(file), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString(`{"ts":"x","state":{"runtime":{"handle":"torn`)
	f.Close()
	if got := SavedHandle(file); got != "h3" {
		t.Fatalf("after a torn write: %q", got)
	}
}

func TestSavedHandle_LegacyState(t *testing.T) {
	file := filepath.Join(t.TempDir(), "2026_x.jsonl")
	if err := os.WriteFile(legacyStatePath(file), []byte(`{"runtime":{"handle":"old"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := SavedHandle(file); got != "old" {
		t.Fatalf("SavedHandle = %q", got)
	}
}

func TestEarlierHandle(t *testing.T) {
	agentDir := t.TempDir()
	file := filepath.Join(agentDir, "2026_x.jsonl")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, h := range []string{"bound", "unbound", ""} {
		if err := WriteState(file, handleState(h, "")); err != nil {
			t.Fatal(err)
		}
	}
	if got := EarlierHandle(agentDir, file); got != "" {
		t.Fatalf("unbound handle returned: %q", got)
	}
	if err := BindHandle(agentDir, "bound", file); err != nil {
		t.Fatal(err)
	}
	if !BoundTranscripts(agentDir)[file] || EarlierHandle(agentDir, file) != "bound" {
		t.Fatal("bound handle not found")
	}
}

// fir <= 1.91.3 could bind a handle to a transcript's sidecar.
func TestSidecarsNeverResolve(t *testing.T) {
	agentDir := t.TempDir()
	for _, name := range []string{"2026_x.jsonl.state.jsonl", "ctx-x.jsonl", "bookmarks-x.jsonl", "turn-collapse-x.jsonl"} {
		file := filepath.Join(agentDir, name)
		if err := os.WriteFile(file, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := BindHandle(agentDir, "h", file); err != nil {
			t.Fatal(err)
		}
		if got := ResolveHandle(agentDir, "h"); got != "" {
			t.Errorf("handle resolved to %q", got)
		}
		for _, ref := range []string{file, name} {
			if got := ResolveSessionRef(ref, agentDir, agentDir); got != "" {
				t.Errorf("ref %q resolved to %q", ref, got)
			}
		}
	}
}
