package interactive

import (
	"os"
	"testing"

	"github.com/creack/pty"
)

func TestTerminalGone(t *testing.T) {
	ptmx, tty, err := pty.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer tty.Close()
	if terminalGone(int(tty.Fd())) {
		t.Error("open terminal reported gone")
	}
	ptmx.Close()
	if !terminalGone(int(tty.Fd())) {
		t.Error("closed terminal not detected")
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	if terminalGone(int(r.Fd())) {
		t.Error("a pipe is not a terminal")
	}
}
