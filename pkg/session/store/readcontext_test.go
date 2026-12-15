package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadSessionContext(t *testing.T) {
	dir := t.TempDir()
	if _, ok := ReadSessionContext(filepath.Join(dir, "missing.jsonl")); ok {
		t.Fatal("missing file reported ok")
	}
	path := filepath.Join(dir, "s.jsonl")
	data := `{"type":"session","version":3,"id":"u","timestamp":"2026-08-02T07:00:00Z","cwd":"/"}
{"type":"message","id":"e1","parentId":"","timestamp":"2026-08-02T07:00:01Z","message":{"role":"user","content":"hi","timestamp":1}}
{"type":"model_change","id":"e2","parentId":"e1","timestamp":"2026-08-02T07:00:02Z","provider":"p","modelId":"m"}
{"type":"thinking_level_change","id":"e3","parentId":"e2","timestamp":"2026-08-02T07:00:03Z","thinkingLevel":"low"}
`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, ok := ReadSessionContext(path)
	if !ok || len(ctx.Messages) != 1 || ctx.Model == nil || ctx.Model.ModelID != "m" || ctx.ThinkingLevel != "low" {
		t.Fatalf("got ok=%v %+v", ok, ctx)
	}
	if _, err := os.Stat(path + ".lock"); err == nil {
		t.Fatal("ReadSessionContext locked the transcript")
	}
	empty := filepath.Join(dir, "e.jsonl")
	if err := os.WriteFile(empty, []byte(`{"type":"session","version":3,"id":"u2","timestamp":"2026-08-02T07:00:00Z","cwd":"/"}`+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if ctx, ok := ReadSessionContext(empty); !ok || len(ctx.Messages) != 0 {
		t.Fatalf("header-only: ok=%v %+v", ok, ctx)
	}
}
