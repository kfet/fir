package interactive

import (
	"os"

	"github.com/kfet/agent"
	"github.com/kfet/ai"
	"github.com/kfet/fir/pkg/osc7501"
	"golang.org/x/term"
)

// statusProbe is a zero-height TUI child that writes the OSC 7501 status
// whenever it changes. Like resumeProbe, it writes on the render goroutine,
// ahead of the frame's output.
type statusProbe struct{ m *InteractiveMode }

func (p *statusProbe) Render(int) []string {
	p.m.status.Flush()
	return nil
}

func (p *statusProbe) Invalidate() {}

// setupStatus creates the OSC 7501 reporter and hooks it into the render
// loop. Terminals that do not know OSC 7501 ignore it.
func (m *InteractiveMode) setupStatus() {
	enabled := m.settings == nil || m.settings.GetTerminalStatus()
	isTTY := term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
	m.status = osc7501.New(enabled, isTTY, m.ui.Terminal.Write)
	if m.status != nil {
		m.ui.AddChild(&statusProbe{m: m})
	}
}

// setStatus records a new status and asks for a render to write it.
// Messages are fixed text: records are visible to every client of the
// terminal's server, so they never carry user content.
func (m *InteractiveMode) setStatus(r osc7501.Report) {
	if m.status.Set(r) && m.ui != nil {
		m.ui.RequestRender(false)
	}
}

// turnEndStatus maps an ended agent run to a status: idle when the user
// aborted it (an abort can surface as an error such as "context
// canceled"), error when the last assistant message failed, done otherwise.
func turnEndStatus(msgs []agent.AgentMessage, aborted bool) osc7501.Report {
	if aborted {
		return osc7501.Report{State: osc7501.Idle}
	}
	for i := len(msgs) - 1; i >= 0; i-- {
		a := msgs[i].AsAssistant()
		if a == nil {
			continue
		}
		switch {
		case a.StopReason == ai.StopReasonAborted:
			return osc7501.Report{State: osc7501.Idle}
		case a.StopReason == ai.StopReasonError || a.ErrorMessage != "":
			return osc7501.Report{State: osc7501.Error, Msg: "Turn failed"}
		}
		break
	}
	return osc7501.Report{State: osc7501.Done, Msg: "Finished"}
}
