package resources

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

var (
	wtFirOnce sync.Once
	wtFirBin  string
	wtFirErr  error
)

// wtFir builds the fir binary once; spawn.sh needs its `fir pty`.
func wtFir(t *testing.T) string {
	t.Helper()
	wtFirOnce.Do(func() {
		dir, err := os.MkdirTemp("", "wtfir")
		if err != nil {
			wtFirErr = err
			return
		}
		wtFirBin = filepath.Join(dir, "fir")
		out, err := exec.Command("go", "build", "-o", wtFirBin, "../../cmd/fir").CombinedOutput()
		if err != nil {
			wtFirErr = err
			t.Logf("%s", out)
		}
	})
	if wtFirErr != nil {
		t.Fatalf("build fir: %v", wtFirErr)
	}
	return wtFirBin
}

// wtEnv is a private PTY server: its socket dir is per test, so neither the
// test nor spawn.sh touches the user's own sessions.
type wtEnv struct {
	t   *testing.T
	env []string
	fir string
}

func newWTEnv(t *testing.T, agent string) *wtEnv {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("no PTY on windows")
	}
	fir := wtFir(t)
	sock, err := os.MkdirTemp("", "wtp") // short: socket paths are length-limited
	if err != nil {
		t.Fatal(err)
	}
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "FIRPTY_SOCKET_DIR=") && !strings.HasPrefix(kv, "FIR_PTY_SOCKET_DIR=") {
			env = append(env, kv)
		}
	}
	env = append(env, "FIRPTY_SOCKET_DIR="+sock, "FIR_BIN="+fir, "WT_FIR_CMD="+agent, "SHELL=/bin/bash")
	m := &wtEnv{t: t, env: env, fir: fir}
	t.Cleanup(func() {
		_, _ = m.run("", fir, "pty", "shutdown")
		_ = os.RemoveAll(sock)
	})
	return m
}

func (m *wtEnv) run(dir, name string, args ...string) (string, error) {
	c := exec.Command(name, args...)
	c.Env = m.env
	c.Dir = dir
	out, err := c.CombinedOutput()
	return string(out), err
}

func (m *wtEnv) alive(target string) bool {
	_, err := m.run("", m.fir, "pty", "alive", target)
	return err == nil
}

func (m *wtEnv) capture(target string) string {
	out, _ := m.run("", m.fir, "pty", "capture", target, "50")
	return out
}

func wtRepo(t *testing.T, m *wtEnv) string {
	t.Helper()
	root, err := os.MkdirTemp("", "wtrepo")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		matches, _ := filepath.Glob(root + "*")
		for _, p := range matches {
			_ = os.RemoveAll(p)
		}
	})
	for _, args := range [][]string{
		{"init", "-q"},
		{"-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "--allow-empty", "-m", "init"},
	} {
		if out, err := m.run(root, "git", args...); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return root
}

func spawnScript(t *testing.T) string {
	p, err := filepath.Abs("builtin_skills/wt/scripts/spawn.sh")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// The agent runs in the worktree, gets the task text verbatim, gets the
// idle-exit setting, and runs in fir's PTY — no tmux.
func TestWTSpawnRunsAgentInPTY(t *testing.T) {
	m := newWTEnv(t, `sh -c 'echo "ARGS[$PWD][$FIR_IDLE_EXIT][$*]"; sleep 600' x`)
	repo := wtRepo(t, m)
	task := `Mode: do. a 'quoted' "$task" ; done`
	out, err := m.run(repo, "bash", spawnScript(t), "feat.x", task)
	if err != nil {
		t.Fatalf("spawn: %v\n%s", err, out)
	}
	for _, want := range []string{"branch:   work/feat.x", "status:   fir observe feat.x --status", "exits after 6h idle"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "tmux") {
		t.Errorf("spawn must not use tmux:\n%s", out)
	}
	want := "ARGS[" + repo + "-wt-feat.x][6h][--session-name feat.x " + task
	waitFor(t, "agent output", func() bool { return strings.Contains(m.capture("feat.x:agent"), want) })
	// The task names the scratch dir, and git ignores it in the worktree.
	waitFor(t, "scratch hint", func() bool { return strings.Contains(m.capture("feat.x:agent"), "./.scratch/") })
	wt := repo + "-wt-feat.x"
	if err := os.MkdirAll(filepath.Join(wt, ".scratch"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wt, ".scratch", "f"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if st, err := m.run(wt, "git", "status", "--porcelain"); err != nil || strings.TrimSpace(st) != "" {
		t.Errorf("scratch dir not ignored: %v %q", err, st)
	}
	if left, _ := filepath.Glob(filepath.Join(os.TempDir(), "firtask.*")); len(left) > 0 {
		for _, f := range left {
			if b, _ := os.ReadFile(f); strings.Contains(string(b), task) {
				t.Errorf("task file not removed: %s", f)
			}
		}
	}
	// A second spawn of a running agent is refused.
	out, err = m.run(repo, "bash", spawnScript(t), "feat.x", "again")
	if err == nil || !strings.Contains(out, "already running") {
		t.Fatalf("want already-running failure: %v\n%s", err, out)
	}
}

func TestWTSpawnReportsAgentThatDiesAtOnce(t *testing.T) {
	m := newWTEnv(t, `sh -c 'echo boom-start-failure; exit 3' x`)
	repo := wtRepo(t, m)
	out, err := m.run(repo, "bash", spawnScript(t), "dead", "task")
	if err == nil {
		t.Fatalf("spawn succeeded for a dead agent:\n%s", out)
	}
	if !strings.Contains(out, "EXITED AT ONCE") || !strings.Contains(out, "boom-start-failure") {
		t.Errorf("unclear failure:\n%s", out)
	}
}

// When the agent exits its window is no longer alive, and the same name
// can be spawned again once the old worktree is gone.
func TestWTSpawnFinishedAgentFreesName(t *testing.T) {
	m := newWTEnv(t, `sh -c 'sleep 2' x`)
	repo := wtRepo(t, m)
	if out, err := m.run(repo, "bash", spawnScript(t), "again", "t"); err != nil {
		t.Fatalf("spawn: %v\n%s", err, out)
	}
	waitFor(t, "agent exit", func() bool { return !m.alive("again:agent") })
	for _, args := range [][]string{{"worktree", "remove", "--force", repo + "-wt-again"}, {"branch", "-D", "work/again"}} {
		if out, err := m.run(repo, "git", args...); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	if out, err := m.run(repo, "bash", spawnScript(t), "again", "t"); err != nil {
		t.Fatalf("respawn after exit: %v\n%s", err, out)
	}
}

// wtWrapRun spawns an agent that prints its niceness and a WRAPPED marker,
// with extra env, and returns the agent's screen once it printed.
func wtWrapRun(t *testing.T, extra ...string) string {
	t.Helper()
	m := newWTEnv(t, `sh -c 'echo "NICE[$(nice)][$WRAPPED]"; sleep 600' x`)
	m.env = append(m.env, extra...)
	repo := wtRepo(t, m)
	if out, err := m.run(repo, "bash", spawnScript(t), "wrap", "task"); err != nil {
		t.Fatalf("spawn: %v\n%s", err, out)
	}
	var screen string
	waitFor(t, "agent output", func() bool {
		screen = m.capture("wrap:agent")
		return strings.Contains(screen, "NICE[")
	})
	return screen
}

func TestWTSpawnWrapOverride(t *testing.T) {
	if s := wtWrapRun(t, "WT_WRAP=env WRAPPED=yes"); !strings.Contains(s, "[yes]") {
		t.Errorf("WT_WRAP prefix not applied:\n%s", s)
	}
}

func TestWTSpawnWrapNone(t *testing.T) {
	base, _ := exec.Command("nice").Output()
	want := "NICE[" + strings.TrimSpace(string(base)) + "][]"
	if s := wtWrapRun(t, "WT_WRAP=none"); !strings.Contains(s, want) {
		t.Errorf("WT_WRAP=none must not wrap, want %q:\n%s", want, s)
	}
}

// With no systemd-run or taskpolicy on PATH, the agent falls back to nice.
func TestWTSpawnWrapFallsBackToNice(t *testing.T) {
	bin := t.TempDir()
	for _, tool := range []string{"git", "nice", "sh", "bash", "cat", "rm", "mktemp", "sed", "tr", "uname", "sleep", "env", "printf"} {
		p, err := exec.LookPath(tool)
		if err != nil {
			continue
		}
		if err := os.Symlink(p, filepath.Join(bin, tool)); err != nil {
			t.Fatal(err)
		}
	}
	s := wtWrapRun(t, "PATH="+bin)
	if !strings.Contains(s, "NICE[15]") && !strings.Contains(s, "NICE[19]") {
		t.Errorf("want nice fallback:\n%s", s)
	}
}
