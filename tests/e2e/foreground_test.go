//go:build e2e

package e2e

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/creack/pty"
	"golang.org/x/sys/unix"
)

// thief does what an interactive zsh does: it makes its own process group the
// terminal's foreground group and does not give it back.
const thief = `import os, signal
signal.signal(signal.SIGTTOU, signal.SIG_IGN)
try:
    os.tcsetpgrp(os.open("/dev/tty", os.O_RDWR), os.getpgrp())
except OSError:
    pass
open("done", "w").close()
`

func TestTerminalForegroundSurvivesCommand(t *testing.T) {
	for name, input := range map[string]string{
		"bash tool":    "RUN_BASH python3 thief.py",
		"bang command": "!python3 thief.py",
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if err := writeFile(dir, "thief.py", thief); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(firBinary, "--provider", "mock", "--model", "mock-model",
				"--no-auto-update", "--no-extensions", "--no-session")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "FIR_AGENT_DIR="+mockAgentDir, "TERM=xterm-256color")
			ptmx, err := pty.StartWithSize(cmd, &pty.Winsize{Rows: 40, Cols: 120})
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				_ = cmd.Process.Kill()
				_ = cmd.Wait()
				_ = ptmx.Close()
			}()

			var mu sync.Mutex
			var out bytes.Buffer
			go func() {
				chunk := make([]byte, 4096)
				for {
					n, err := ptmx.Read(chunk)
					mu.Lock()
					out.Write(chunk[:n])
					mu.Unlock()
					if err != nil {
						return
					}
				}
			}()
			waitFor := func(what string, ok func() bool) {
				t.Helper()
				for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
					if ok() {
						return
					}
				}
				mu.Lock()
				defer mu.Unlock()
				t.Fatalf("timed out waiting for %s\noutput: %q", what, out.String())
			}

			waitFor("prompt", func() bool {
				mu.Lock()
				defer mu.Unlock()
				return bytes.Contains(out.Bytes(), []byte("enter submit")) || bytes.Contains(out.Bytes(), []byte("commands"))
			})
			if _, err := ptmx.WriteString(input); err != nil {
				t.Fatal(err)
			}
			waitFor("input echo", func() bool {
				mu.Lock()
				defer mu.Unlock()
				return bytes.Contains(out.Bytes(), []byte("thief.py"))
			})
			if _, err := ptmx.WriteString("\r"); err != nil {
				t.Fatal(err)
			}
			waitFor("command", func() bool {
				_, err := os.Stat(filepath.Join(dir, "done"))
				return err == nil
			})

			fg, err := unix.IoctlGetInt(int(ptmx.Fd()), unix.TIOCGPGRP)
			if err != nil {
				t.Fatal(err)
			}
			if fg != cmd.Process.Pid {
				t.Errorf("foreground process group = %d, want fir %d", fg, cmd.Process.Pid)
			}
		})
	}
}
