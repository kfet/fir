package interactive

import (
	"context"
	"strings"
	"testing"

	"github.com/kfet/fir/pkg/osc7577"
)

func resumeMode(t *testing.T) (*InteractiveMode, *[]string) {
	t.Helper()
	var out []string
	ctx, cancel := context.WithCancel(context.Background())
	m := &InteractiveMode{ctx: ctx, cancel: cancel, running: true}
	m.resume = osc7577.New(true, true, func(string) string { return "" }, osc7577.Options{
		Token: "dummy-token-replace-me", Exe: "fir", Pid: 1,
		Write: func(s string) { out = append(out, s) },
	})
	return m, &out
}

func TestResumeClearOnUserQuit(t *testing.T) {
	m, out := resumeMode(t)
	m.quit()
	m.shutdown()
	if len(*out) != 1 || !strings.Contains((*out)[0], ":clear=1:mac=") {
		t.Fatalf("want clear on quit, got %q", *out)
	}
}

func TestResumeNoClearOnSignalShutdown(t *testing.T) {
	m, out := resumeMode(t)
	m.Shutdown() // signal path: watchSignals calls Shutdown, not quit
	m.shutdown()
	if len(*out) != 0 {
		t.Fatalf("signal shutdown must not clear, got %q", *out)
	}
}

func TestResumeProbeRendersNothing(t *testing.T) {
	m, out := resumeMode(t)
	if lines := (&resumeProbe{m: m}).Render(80); lines != nil {
		t.Fatalf("probe rendered %q", lines)
	}
	if len(*out) != 0 {
		t.Fatalf("no session: no report, got %q", *out)
	}
}
