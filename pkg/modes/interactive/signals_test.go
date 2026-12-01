package interactive

import (
	"os"
	"syscall"
	"testing"
	"time"
)

func runWatch(t *testing.T, grace time.Duration) (*InteractiveMode, chan os.Signal, chan int) {
	t.Helper()
	m := NewInteractiveMode(nil, nil, nil, InteractiveModeOptions{})
	sigCh := make(chan os.Signal, 2)
	exited := make(chan int, 1)
	go m.watchSignals(sigCh, func(c int) { exited <- c }, grace)
	return m, sigCh, exited
}

// SIGHUP (a PTY host tearing the window down) must start a clean shutdown,
// not a re-exec and not an instant kill.
func TestWatchSignals_SIGHUPShutsDownCleanly(t *testing.T) {
	m, sigCh, exited := runWatch(t, time.Hour)
	sigCh <- syscall.SIGHUP
	select {
	case <-m.ctx.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("SIGHUP did not start shutdown")
	}
	select {
	case c := <-exited:
		t.Fatalf("forced exit %d before grace", c)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestWatchSignals_SecondSignalForcesExit(t *testing.T) {
	_, sigCh, exited := runWatch(t, time.Hour)
	sigCh <- syscall.SIGHUP
	sigCh <- syscall.SIGTERM
	select {
	case c := <-exited:
		if c != 1 {
			t.Fatalf("exit code %d, want 1", c)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("second signal did not force exit")
	}
}

func TestWatchSignals_GraceForcesExit(t *testing.T) {
	_, sigCh, exited := runWatch(t, 20*time.Millisecond)
	sigCh <- syscall.SIGHUP
	select {
	case <-exited:
	case <-time.After(2 * time.Second):
		t.Fatal("grace did not force exit")
	}
}

func TestWatchSignals_ContextDoneReturns(t *testing.T) {
	m, _, exited := runWatch(t, time.Hour)
	m.Shutdown()
	select {
	case <-exited:
		t.Fatal("exit called without a signal")
	case <-time.After(50 * time.Millisecond):
	}
}
