package resources

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// wtTmux is an isolated tmux server: TMUX_TMPDIR points at a private dir so
// neither the test nor spawn.sh can touch the user's real sessions.
type wtTmux struct {
	t   *testing.T
	env []string
}

func newWTTmux(t *testing.T) *wtTmux {
	t.Helper()
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("tmux not installed")
	}
	// Short path: unix socket paths are length-limited.
	dir, err := os.MkdirTemp("", "wtt")
	if err != nil {
		t.Fatal(err)
	}
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "TMUX=") && !strings.HasPrefix(kv, "TMUX_PANE=") && !strings.HasPrefix(kv, "TMUX_TMPDIR=") {
			env = append(env, kv)
		}
	}
	env = append(env, "TMUX_TMPDIR="+dir, "WT_FIR_CMD=sleep 600 #")
	m := &wtTmux{t: t, env: env}
	t.Cleanup(func() {
		_ = m.cmd("tmux", "kill-server").Run()
		_ = os.RemoveAll(dir)
	})
	return m
}

func (m *wtTmux) cmd(name string, args ...string) *exec.Cmd {
	c := exec.Command(name, args...)
	c.Env = m.env
	return c
}

func (m *wtTmux) run(dir, name string, args ...string) (string, error) {
	c := m.cmd(name, args...)
	c.Dir = dir
	out, err := c.CombinedOutput()
	return string(out), err
}

func (m *wtTmux) hasSession(name string) bool {
	return m.cmd("tmux", "has-session", "-t", "="+name).Run() == nil
}

func wtRepo(t *testing.T, m *wtTmux) string {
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

// spawnEnv runs spawn.sh with the portable nohup runner, a private log dir,
// and a fake agent that records its argv and cwd, then sleeps.
func spawnEnv(t *testing.T, m *wtTmux, agent string) string {
	logs := t.TempDir()
	m.env = append(m.env, "WT_RUNNER=nohup", "WT_LOG_DIR="+logs, "WT_FIR_CMD="+agent)
	return logs
}

func readPID(t *testing.T, logs, name string) int {
	b, err := os.ReadFile(filepath.Join(logs, name+".pid"))
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil {
		t.Fatal(err)
	}
	return pid
}

func killAgent(t *testing.T, logs, name string) {
	pid := readPID(t, logs, name)
	_ = syscall.Kill(-pid, syscall.SIGKILL) // session leader: whole tree
	_ = syscall.Kill(pid, syscall.SIGKILL)
}

func TestWTSpawnHeadlessRunsPrintModeInWorktree(t *testing.T) {
	m := newWTTmux(t)
	repo := wtRepo(t, m)
	logs := spawnEnv(t, m, `f(){ printf '%s|' "$PWD" "$@"; echo; sleep 600; }; f`)
	out, err := m.run(repo, "bash", spawnScript(t), "feat.x", "Mode: do. a 'quoted' $task")
	if err != nil {
		t.Fatalf("spawn: %v\n%s", err, out)
	}
	t.Cleanup(func() { killAgent(t, logs, "feat.x") })
	for _, want := range []string{"branch:   work/feat.x", "agent:    feat.x", "status:   fir observe feat.x --status", "runner:   pid "} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "tmux") {
		t.Errorf("spawn must not use tmux:\n%s", out)
	}
	wt := repo + "-wt-feat.x"
	want := wt + "|-p|-n|feat.x|Mode: do. a 'quoted' $task|"
	deadline := time.Now().Add(5 * time.Second)
	for {
		b, _ := os.ReadFile(filepath.Join(logs, "feat.x.log"))
		if strings.Contains(string(b), want) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("agent argv/cwd not seen; want %q in log:\n%s", want, b)
		}
		time.Sleep(100 * time.Millisecond)
	}
	// A second spawn while the agent runs is refused.
	out, err = m.run(repo, "bash", spawnScript(t), "--continue", "feat.x", "more")
	if err == nil || !strings.Contains(out, "still running") {
		t.Fatalf("continue during a run should fail: %v\n%s", err, out)
	}
}

func TestWTSpawnContinueResumesInWorktree(t *testing.T) {
	m := newWTTmux(t)
	repo := wtRepo(t, m)
	logs := spawnEnv(t, m, `f(){ printf '%s|' "$PWD" "$@"; echo; sleep 2; }; f`)
	if out, err := m.run(repo, "bash", spawnScript(t), "c1", "first"); err != nil {
		t.Fatalf("spawn: %v\n%s", err, out)
	}
	pid := readPID(t, logs, "c1")
	deadline := time.Now().Add(10 * time.Second)
	for syscall.Kill(pid, 0) == nil {
		if time.Now().After(deadline) {
			t.Fatal("agent did not exit")
		}
		time.Sleep(100 * time.Millisecond)
	}
	out, err := m.run(repo, "bash", spawnScript(t), "--continue", "c1", "second")
	if err != nil {
		t.Fatalf("continue: %v\n%s", err, out)
	}
	t.Cleanup(func() { killAgent(t, logs, "c1") })
	want := repo + "-wt-c1|-c|-p|-n|c1|second|"
	deadline = time.Now().Add(5 * time.Second)
	for {
		b, _ := os.ReadFile(filepath.Join(logs, "c1.log"))
		if strings.Contains(string(b), want) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("want %q in log:\n%s", want, b)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func TestWTSpawnReportsAgentThatDiesAtOnce(t *testing.T) {
	m := newWTTmux(t)
	repo := wtRepo(t, m)
	spawnEnv(t, m, `echo boom-start-failure; false #`)
	out, err := m.run(repo, "bash", spawnScript(t), "dead", "task")
	if err == nil {
		t.Fatalf("spawn succeeded for a dead agent:\n%s", out)
	}
	if !strings.Contains(out, "EXITED AT ONCE") || !strings.Contains(out, "boom-start-failure") {
		t.Errorf("unclear failure:\n%s", out)
	}
}

func TestWTSpawnContinueWithoutWorktree(t *testing.T) {
	m := newWTTmux(t)
	repo := wtRepo(t, m)
	spawnEnv(t, m, "sleep 600 #")
	out, err := m.run(repo, "bash", spawnScript(t), "--continue", "nope", "x")
	if err == nil || !strings.Contains(out, "no worktree") {
		t.Fatalf("want no-worktree failure: %v\n%s", err, out)
	}
}
