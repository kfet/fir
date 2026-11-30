package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kfet/firpty"
)

func TestParsePTYServeArgs(t *testing.T) {
	o, err := parsePTYServeArgs(nil)
	if err != nil || o.detach || o.exitIdle != 0 {
		t.Fatalf("defaults: %+v %v", o, err)
	}
	o, err = parsePTYServeArgs([]string{"--detach", "--exit-when-empty"})
	if err != nil || !o.detach || o.exitIdle != 30*time.Second {
		t.Fatalf("flags: %+v %v", o, err)
	}
	o, err = parsePTYServeArgs([]string{"--exit-when-empty=2m"})
	if err != nil || o.exitIdle != 2*time.Minute {
		t.Fatalf("duration: %+v %v", o, err)
	}
	for _, bad := range [][]string{{"--exit-when-empty=0s"}, {"--exit-when-empty=x"}, {"--nope"}} {
		if _, err := parsePTYServeArgs(bad); err == nil {
			t.Errorf("%v: want error", bad)
		}
	}
}

// startTestPTYServer serves on a private socket and reports when Serve returns.
func startTestPTYServer(t *testing.T) (*firpty.Server, string, <-chan struct{}) {
	t.Helper()
	dir, err := os.MkdirTemp("", "ptyt") // short: unix socket paths are length-limited
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	sock := filepath.Join(dir, "s")
	srv, err := firpty.NewServer(sock, nil)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { _ = srv.Serve(); close(done) }()
	t.Cleanup(func() { _ = srv.Close() })
	return srv, sock, done
}

func TestWatchIdleExitsOnlyAfterLastWindowEnds(t *testing.T) {
	srv, sock, done := startTestPTYServer(t)
	if _, err := srv.Manager().NewWindow("s", "w", "sleep 1"); err != nil {
		t.Fatal(err)
	}
	stop := make(chan struct{})
	defer close(stop)
	start := time.Now()
	go watchIdle(srv, ptyServeOpts{exitIdle: 300 * time.Millisecond, checkPeriod: 50 * time.Millisecond}, stop)
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("server did not exit after its last window ended")
	}
	if time.Since(start) < time.Second {
		t.Fatalf("server exited while a window was alive (%v)", time.Since(start))
	}
	if pingPTY(sock) {
		t.Fatal("socket still answers after idle exit")
	}
}

func TestWatchIdleStop(t *testing.T) {
	srv, sock, done := startTestPTYServer(t)
	stop := make(chan struct{})
	finished := make(chan struct{})
	go func() {
		watchIdle(srv, ptyServeOpts{exitIdle: time.Hour, checkPeriod: 10 * time.Millisecond}, stop)
		close(finished)
	}()
	time.Sleep(50 * time.Millisecond)
	close(stop)
	<-finished
	select {
	case <-done:
		t.Fatal("stop must not close the server")
	default:
	}
	if !pingPTY(sock) {
		t.Fatal("server should still answer")
	}
}

func TestDetachPTYServerAlreadyRunning(t *testing.T) {
	_, sock, _ := startTestPTYServer(t)
	// A live server is reused; nothing is started.
	if err := detachPTYServer(nil, sock); err != nil {
		t.Fatal(err)
	}
}

func TestPTYServerEnvDropsCallerContext(t *testing.T) {
	got := ptyServerEnv([]string{"PATH=/bin", "FIR_HOST_PID=9", "TMUX=x", "TMUX_PANE=%1", "FIR_IDLE_EXIT=6h", "FIR_REEXEC_CONTINUE=1", "HOME=/h"})
	if len(got) != 2 || got[0] != "PATH=/bin" || got[1] != "HOME=/h" {
		t.Fatalf("got %v", got)
	}
}

func TestDetachPTYServerBadSocketDir(t *testing.T) {
	if err := detachPTYServer(nil, "/nonexistent-dir/x/s"); err == nil {
		t.Fatal("want error")
	}
}
