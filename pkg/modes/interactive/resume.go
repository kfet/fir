package interactive

import (
	"os"
	"os/exec"

	"github.com/kfet/fir/pkg/osc7577"
	"golang.org/x/term"
)

// resumeProbe is a zero-height TUI child that reports the resume command
// (OSC 7577) whenever the active session file changes. Running inside
// Render keeps the write on the render goroutine, ahead of the frame's
// output, so the sequence never lands in the middle of a frame.
type resumeProbe struct{ m *InteractiveMode }

func (p *resumeProbe) Render(int) []string {
	p.m.reportResume()
	return nil
}

func (p *resumeProbe) Invalidate() {}

// setupResume creates the OSC 7577 reporter when the terminal asked for
// one, and hooks it into the render loop.
func (m *InteractiveMode) setupResume() {
	enabled := m.settings == nil || m.settings.GetTerminalResume()
	isTTY := term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
	m.resume = osc7577.New(enabled, isTTY, os.Getenv, osc7577.Options{
		Token: m.resumeToken,
		Write: m.ui.Terminal.Write,
		Exe:   osc7577.Executable(os.Args[0], exec.LookPath),
	})
	if m.resume != nil {
		m.ui.AddChild(&resumeProbe{m: m})
	}
}

func (m *InteractiveMode) reportResume() {
	if m.resume == nil || m.session == nil || m.session.SessionStore == nil {
		return
	}
	cwd, _ := os.Getwd()
	m.resume.Report(m.session.SessionStore.GetSessionFile(), cwd)
}

// quit ends fir at the user's request. Unlike a signal-driven shutdown it
// clears the terminal's resume record.
func (m *InteractiveMode) quit() {
	m.userQuit.Store(true)
	m.Shutdown()
}
