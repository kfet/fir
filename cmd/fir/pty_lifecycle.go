package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"github.com/kfet/firpty"
)

// ptyServeOpts are the flags of `fir pty serve`.
type ptyServeOpts struct {
	detach      bool          // re-exec in a new session, return once it answers
	exitIdle    time.Duration // >0: exit once no window has been alive this long
	checkPeriod time.Duration // how often the idle watcher looks (tests shorten it)
}

func parsePTYServeArgs(args []string) (ptyServeOpts, error) {
	o := ptyServeOpts{checkPeriod: 5 * time.Second}
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--detach":
			o.detach = true
		case a == "--exit-when-empty":
			o.exitIdle = 30 * time.Second
		case strings.HasPrefix(a, "--exit-when-empty="):
			d, err := time.ParseDuration(strings.TrimPrefix(a, "--exit-when-empty="))
			if err != nil || d <= 0 {
				return o, fmt.Errorf("--exit-when-empty needs a positive duration, got %q", a)
			}
			o.exitIdle = d
		default:
			return o, fmt.Errorf("unknown serve flag %q", a)
		}
	}
	return o, nil
}

// anyWindowAlive reports whether some window of some session still runs.
// Windows whose program exited stay listed by firpty, so a plain List is
// not enough.
func anyWindowAlive(m *firpty.Manager) bool {
	for _, s := range m.List("") {
		for _, w := range m.List(s) {
			if m.Alive(s + ":" + w) {
				return true
			}
		}
	}
	return false
}

// watchIdle closes srv once no window has been alive for o.exitIdle. A fresh
// server counts as idle from the start, so one that never gets a window
// also goes away.
func watchIdle(srv *firpty.Server, o ptyServeOpts, stop <-chan struct{}) {
	t := time.NewTicker(o.checkPeriod)
	defer t.Stop()
	idleSince := time.Now()
	for {
		select {
		case <-stop:
			return
		case now := <-t.C:
			if anyWindowAlive(srv.Manager()) {
				idleSince = now
				continue
			}
			if now.Sub(idleSince) >= o.exitIdle {
				_ = srv.Close()
				return
			}
		}
	}
}

// detachPTYServer starts `fir pty serve` (minus --detach) in a new session,
// so it outlives the caller's process group and terminal. Setsid works the
// same on Linux and macOS; no setsid(1) or service manager is needed. It
// returns once the server answers, or an error if it never does.
func detachPTYServer(serveArgs []string, sock string) error {
	// Concurrent spawns must not both start a server on one socket: the
	// second would take the socket over and orphan the first one's windows.
	lock, err := os.OpenFile(sock+".lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	if pingPTY(sock) {
		return nil // already running
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	devnull, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer devnull.Close()
	args := append([]string{"pty", "serve"}, serveArgs...)
	cmd := exec.Command(self, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = devnull, devnull, devnull
	cmd.Env = ptyServerEnv(os.Environ())
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	deadline := time.After(5 * time.Second)
	for {
		if pingPTY(sock) {
			return nil
		}
		select {
		case err := <-exited:
			return fmt.Errorf("pty server exited at start: %v", err)
		case <-deadline:
			return errors.New("pty server did not answer within 5s")
		case <-time.After(50 * time.Millisecond):
		}
	}
}

func pingPTY(sock string) bool {
	resp, err := (&firpty.Client{SocketPath: sock}).Call("list", map[string]string{"session": ""})
	return err == nil && resp.Error == ""
}

// ptyServerEnv drops what describes the caller rather than the user: every
// window inherits the server's environment, and a window must not believe
// it runs inside the fir session or tmux pane that happened to start it.
func ptyServerEnv(env []string) []string {
	out := make([]string, 0, len(env))
	for _, kv := range env {
		k, _, _ := strings.Cut(kv, "=")
		switch k {
		case "FIR_HOST_PID", "FIR_REEXEC_CONTINUE", "FIR_IDLE_EXIT", "TMUX", "TMUX_PANE":
			continue
		}
		out = append(out, kv)
	}
	return out
}
