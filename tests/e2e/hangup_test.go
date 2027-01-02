//go:build e2e

package e2e

import (
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"

	"github.com/creack/pty"
)

// A terminal that closes during /reexec sends its SIGHUP to the old process,
// so the new one starts on a dead terminal and gets no signal. It must exit.
func TestInteractive_ExitsOnDeadTerminal(t *testing.T) {
	ptmx, tty, err := pty.Open()
	if err != nil {
		t.Fatal(err)
	}
	ptmx.Close()
	defer tty.Close()
	cmd := exec.Command(firBinary, "--provider", "mock", "--model", "mock-model",
		"--no-auto-update", "--no-extensions", "--no-session")
	cmd.Dir = t.TempDir()
	cmd.Env = append(os.Environ(), "FIR_AGENT_DIR="+mockAgentDir, "TERM=xterm-256color")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = tty, tty, tty
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		_ = cmd.Process.Kill()
		<-done
		t.Fatal("fir kept running on a dead terminal")
	}
}
