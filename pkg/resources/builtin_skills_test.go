package resources

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadBuiltinSkills_ReturnsExpectedSkills(t *testing.T) {
	result := LoadBuiltinSkills()

	if len(result.Diagnostics) > 0 {
		for _, d := range result.Diagnostics {
			t.Errorf("unexpected diagnostic: %s: %s", d.Type, d.Message)
		}
	}

	expected := map[string]bool{
		"acp-shepherd":        false,
		"autoresearch-create": false,
		"claude-usage":        false,
		"codex-usage":         false,
		"extension-creator":   false,
		"instruction-tune":    false,
		"loop":                false,
		"merge-to-main":       false,
		"notify":              false,
		"orient":              false,
		"poe-models":          false,
		"prompt-optimize":     false,
		"poe-usage":           false,
		"project-ops":         false,
		"rebase-on-main":      false,
		"recall":              false,
		"research":            false,
		"review-and-fix":      false,
		"self":                false,
		"shepherd":            false,
		"ship-it":             false,
		"ship-wt":             false,
		"skill-creator":       false,
		"rex-driver":          false,
		"terminal-mux":        false,
		"tmux-driver":         false,
		"tmux-observer":       false,
		"wrap-up":             false,
		"wt":                  false,
	}

	for _, s := range result.Skills {
		if _, ok := expected[s.Name]; !ok {
			t.Errorf("unexpected builtin skill: %s", s.Name)
			continue
		}
		expected[s.Name] = true

		if s.Source != "builtin" {
			t.Errorf("skill %s: source=%q, want %q", s.Name, s.Source, "builtin")
		}
		if s.Description == "" {
			t.Errorf("skill %s: empty description", s.Name)
		}
		if s.FilePath == "" {
			t.Errorf("skill %s: empty FilePath", s.Name)
		}
		if s.BaseDir == "" {
			t.Errorf("skill %s: empty BaseDir", s.Name)
		}
		// Verify extracted file exists on disk
		if _, err := os.Stat(s.FilePath); err != nil {
			t.Errorf("skill %s: FilePath %s does not exist: %v", s.Name, s.FilePath, err)
		}
	}

	for name, found := range expected {
		if !found {
			t.Errorf("missing expected builtin skill: %s", name)
		}
	}
}

func TestLoadSkills_UserCoexistsWithBuiltin(t *testing.T) {
	// A user skill with the same name as a builtin coexists by default.
	tmpDir := t.TempDir()
	agentDir := filepath.Join(tmpDir, "agent")
	skillDir := filepath.Join(agentDir, "skills", "research")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(`---
description: User research skill (coexists with builtin)
---
Custom research skill.
`), 0o644); err != nil {
		t.Fatal(err)
	}

	result := LoadSkills(LoadSkillsOptions{
		Cwd:             tmpDir,
		AgentDir:        agentDir,
		IncludeDefaults: true,
	})

	var sawUser, sawBuiltin bool
	for _, s := range result.Skills {
		if s.Name != "research" {
			continue
		}
		switch s.Origin {
		case "user":
			sawUser = true
			if s.ID != "user__research" {
				t.Errorf("user research ID=%q, want user__research", s.ID)
			}
		case "builtin":
			sawBuiltin = true
			if s.ID != "builtin__research" {
				t.Errorf("builtin research ID=%q, want builtin__research", s.ID)
			}
		}
	}
	if !sawUser || !sawBuiltin {
		t.Fatalf("expected both user and builtin research skills to coexist; sawUser=%v sawBuiltin=%v", sawUser, sawBuiltin)
	}

	// And we should get a duplicate-name diagnostic.
	var sawDup bool
	for _, d := range result.Diagnostics {
		if d.Type == "duplicate-name" && strings.Contains(d.Message, `"research"`) {
			sawDup = true
		}
	}
	if !sawDup {
		t.Errorf("expected duplicate-name diagnostic for research; got %+v", result.Diagnostics)
	}
}

func TestLoadSkills_UserOverrideTrueShadowsBuiltin(t *testing.T) {
	// override: true on a user skill replaces any other same-named skill.
	tmpDir := t.TempDir()
	agentDir := filepath.Join(tmpDir, "agent")
	skillDir := filepath.Join(agentDir, "skills", "research")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(`---
description: User override of research skill
override: true
---
Custom research skill.
`), 0o644); err != nil {
		t.Fatal(err)
	}

	result := LoadSkills(LoadSkillsOptions{
		Cwd:             tmpDir,
		AgentDir:        agentDir,
		IncludeDefaults: true,
	})

	var researches []Skill
	for _, s := range result.Skills {
		if s.Name == "research" {
			researches = append(researches, s)
		}
	}
	if len(researches) != 1 {
		t.Fatalf("expected exactly one research skill after override, got %d", len(researches))
	}
	if researches[0].Origin != "user" {
		t.Errorf("surviving research origin=%q, want user", researches[0].Origin)
	}
	if got := researches[0].Description; got != "User override of research skill" {
		t.Errorf("description=%q", got)
	}
	// Surviving skill should record what it overrode.
	var overrodeBuiltin bool
	for _, id := range researches[0].Overridden {
		if id == "builtin__research" {
			overrodeBuiltin = true
		}
	}
	if !overrodeBuiltin {
		t.Errorf("expected Overridden to contain builtin__research, got %v", researches[0].Overridden)
	}
	// An explicit `override: true` is intentional — no shadow warning should
	// be emitted. Only ambiguous/unintentional collisions deserve a diag.
	for _, d := range result.Diagnostics {
		if d.Type == "shadowed" {
			t.Errorf("unexpected shadowed diagnostic for explicit override: %+v", d)
		}
	}
}

func TestLoadSkills_ProjectCoexistsWithBuiltin(t *testing.T) {
	tmpDir := t.TempDir()
	agentDir := filepath.Join(tmpDir, "agent")
	if err := os.MkdirAll(agentDir, 0o755); err != nil {
		t.Fatal(err)
	}
	skillDir := filepath.Join(tmpDir, ".fir", "skills", "notify")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(`---
description: Project notify variant
---
`), 0o644); err != nil {
		t.Fatal(err)
	}

	result := LoadSkills(LoadSkillsOptions{
		Cwd:             tmpDir,
		AgentDir:        agentDir,
		IncludeDefaults: true,
	})

	var sawProject, sawBuiltin bool
	for _, s := range result.Skills {
		if s.Name != "notify" {
			continue
		}
		switch s.Origin {
		case "project":
			sawProject = true
		case "builtin":
			sawBuiltin = true
		}
	}
	if !sawProject || !sawBuiltin {
		t.Fatalf("expected project and builtin notify skills to coexist; sawProject=%v sawBuiltin=%v", sawProject, sawBuiltin)
	}
}

// TestLoadSkills_ProjectMirrorOfBuiltinShadows verifies the in-repo
// convention where `.fir/skills` is symlinked at (or copied from) the
// builtin source tree: each builtin SKILL.md carries `override: true` in its
// frontmatter so the project-origin copy shadows the builtin-origin copy.
// The builtin self-load must drop its own override claim, otherwise both
// copies would claim it and an override-conflict diagnostic would fire.
func TestLoadSkills_ProjectMirrorOfBuiltinShadows(t *testing.T) {
	tmpDir := t.TempDir()
	agentDir := filepath.Join(tmpDir, "agent")
	if err := os.MkdirAll(agentDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Mirror the builtin "notify" skill — same name, with override: true,
	// as every builtin SKILL.md now carries.
	skillDir := filepath.Join(tmpDir, ".fir", "skills", "notify")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(`---
name: notify
description: Project mirror of builtin notify
builtin: true
override: true
---
`), 0o644); err != nil {
		t.Fatal(err)
	}

	result := LoadSkills(LoadSkillsOptions{
		Cwd:             tmpDir,
		AgentDir:        agentDir,
		IncludeDefaults: true,
	})

	var notifies []Skill
	for _, s := range result.Skills {
		if s.Name == "notify" {
			notifies = append(notifies, s)
		}
	}
	if len(notifies) != 1 {
		t.Fatalf("expected exactly one notify skill after project override, got %d", len(notifies))
	}
	if notifies[0].Origin != "project" {
		t.Errorf("surviving notify origin=%q, want project", notifies[0].Origin)
	}
	var overrodeBuiltin bool
	for _, id := range notifies[0].Overridden {
		if id == "builtin__notify" {
			overrodeBuiltin = true
		}
	}
	if !overrodeBuiltin {
		t.Errorf("expected Overridden to contain builtin__notify, got %v", notifies[0].Overridden)
	}

	// And no override-conflict diagnostic should fire.
	for _, d := range result.Diagnostics {
		if d.Type == "override-conflict" && strings.Contains(d.Message, "notify") {
			t.Errorf("unexpected override-conflict diagnostic: %s", d.Message)
		}
	}

	// Also assert: with no project mirror, the agent listing must not
	// contain any duplicate-name diagnostics for builtin skills against
	// themselves — i.e. the builtin self-load is single-origin.
	plain := LoadSkills(LoadSkillsOptions{
		Cwd:             t.TempDir(),
		AgentDir:        filepath.Join(tmpDir, "agent-empty"),
		IncludeDefaults: true,
	})
	for _, d := range plain.Diagnostics {
		if d.Type == "duplicate-name" {
			t.Errorf("unexpected duplicate-name diagnostic on plain load: %s", d.Message)
		}
		if d.Type == "override-conflict" {
			t.Errorf("unexpected override-conflict diagnostic on plain load: %s", d.Message)
		}
	}
}

// TestExtractBuiltinSkills_IsContentAddressedAndStable is the regression
// guard for a leak: extraction used os.MkdirTemp, so every fir process
// wrote a fresh copy of the whole builtin tree into $TMPDIR and nothing
// ever collected it (594 dirs / 398 MB in one week on one host). The
// destination is now derived from the content, so repeated extraction
// lands in the same place and the paths handed to the model are stable
// across processes.
func TestExtractBuiltinSkills_IsContentAddressedAndStable(t *testing.T) {
	base := t.TempDir()
	t.Setenv("TMPDIR", t.TempDir()) // contain the legacy sweep
	builtinSkillsCacheDir = func() (string, error) { return base, nil }
	t.Cleanup(func() { builtinSkillsCacheDir = defaultBuiltinSkillsCacheDir })

	first, err := extractBuiltinSkillsTo()
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	second, err := extractBuiltinSkillsTo()
	if err != nil {
		t.Fatalf("re-extract: %v", err)
	}
	if first != second {
		t.Fatalf("extraction not stable: %q then %q", first, second)
	}
	if filepath.Dir(first) != base {
		t.Fatalf("extracted to %q, want a child of %q", first, base)
	}
	if _, err := os.Stat(filepath.Join(first, "notify", "SKILL.md")); err != nil {
		t.Fatalf("extracted tree incomplete: %v", err)
	}

	entries, err := os.ReadDir(base)
	if err != nil {
		t.Fatal(err)
	}
	// The tree and its lock file.
	if len(entries) != 2 {
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Fatalf("expected exactly one extraction dir, got %v", names)
	}
}

// TestSweepStaleBuiltinSkills_CollectsOldTreesOnly: a long-running
// session started by an older binary still holds absolute paths into its
// own tree, so collection ages dirs out instead of deleting eagerly, and
// never touches the tree this process just claimed.
func TestSweepStaleBuiltinSkills_CollectsOldTreesOnly(t *testing.T) {
	base := t.TempDir()
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)

	mk := func(dir, name string, age time.Duration) string {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
		ts := time.Now().Add(-age)
		if err := os.Chtimes(p, ts, ts); err != nil {
			t.Fatal(err)
		}
		return p
	}

	keep := mk(base, "aaaaaaaaaaaaaaaa", 2*time.Hour)
	fresh := mk(base, "bbbbbbbbbbbbbbbb", time.Hour) // newer than keep: never touched
	stale := mk(base, "cccccccccccccccc", 3*time.Hour)
	if err := os.WriteFile(stale+".lock", nil, 0o644); err != nil { // a tree from a fir with locks
		t.Fatal(err)
	}
	legacyOld := mk(tmp, "fir-builtin-skills-123456", 30*24*time.Hour)
	legacyNew := mk(tmp, "fir-builtin-skills-654321", time.Hour)
	unrelated := mk(tmp, "something-else-999", 30*24*time.Hour)

	sweepStaleBuiltinSkills(base, keep)

	for _, p := range []string{keep, fresh, legacyNew, unrelated} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("%s was collected but should have survived: %v", filepath.Base(p), err)
		}
	}
	for _, p := range []string{stale, legacyOld} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("%s survived but should have been collected (err=%v)", filepath.Base(p), err)
		}
	}

	// The own tree survives even when it is the oldest.
	oldest := mk(base, "dddddddddddddddd", 30*24*time.Hour)
	sweepStaleBuiltinSkills(base, oldest)
	if _, err := os.Stat(oldest); err != nil {
		t.Errorf("own tree collected: %v", err)
	}
}
