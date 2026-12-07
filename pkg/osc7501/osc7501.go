// Package osc7501 implements the reporting side of the OSC 7501 Program
// Status Protocol, draft v0.4 (2026-10-10):
// https://www.superlogical.com/rex/docs/build/program-status
//
// A program tells the terminal what it is doing with
//
//	ESC ] 7501 ; state=S[:kind=K]:app=A[:msg=B64] ESC \
//
// Each report replaces its record completely, so every report repeats app.
// Terminals ignore unknown OSCs, so reports need no feature detection.
// Keep every spec detail in this file.
package osc7501

import (
	"encoding/base64"
	"sync"
	"unicode/utf8"
)

// State is a value of the state key.
type State string

// States defined by the spec. Clear removes the record.
const (
	Idle    State = "idle"
	Working State = "working"
	Done    State = "done"
	Blocked State = "blocked"
	Error   State = "error"
	Clear   State = "clear"
)

// Kind says what a blocked program waits for.
type Kind string

// Kinds defined by the spec.
const (
	Permission Kind = "permission"
	Question   Kind = "question"
	Auth       Kind = "auth"
)

// App is fir's stable identifier.
const App = "fir"

// maxMsg is the spec's decoded msg limit in bytes.
const maxMsg = 2048

// validText reports whether s is UTF-8 without control characters.
func validText(s string) bool {
	if !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		if r < 0x20 || (r >= 0x7f && r <= 0x9f) {
			return false
		}
	}
	return true
}

// Report is one status report.
type Report struct {
	State State
	Kind  Kind   // only with Blocked
	Msg   string // one line, no user content
}

// Encode returns the escape sequence for r. Clear carries no other key.
// An invalid msg is dropped rather than discarding the whole report.
func Encode(r Report) string {
	body := "state=" + string(r.State)
	if r.State != Clear {
		if r.State == Blocked && r.Kind != "" {
			body += ":kind=" + string(r.Kind)
		}
		body += ":app=" + App
		if r.Msg != "" && len(r.Msg) <= maxMsg && validText(r.Msg) {
			body += ":msg=" + base64.StdEncoding.EncodeToString([]byte(r.Msg))
		}
	}
	return "\x1b]7501;" + body + "\x1b\\"
}

// Reporter keeps the wanted status and writes it when it changes.
// Set may be called from any goroutine; Flush writes, so call it from the
// goroutine that owns the terminal output.
type Reporter struct {
	write func(string)

	mu      sync.Mutex
	want    Report
	sent    Report
	hasSent bool
}

// New returns a Reporter, or nil when reporting is off or stdout is not a
// terminal. All methods are no-ops on a nil Reporter.
func New(enabled, isTTY bool, write func(string)) *Reporter {
	if !enabled || !isTTY || write == nil {
		return nil
	}
	return &Reporter{write: write, want: Report{State: Idle}}
}

// Set records the wanted status. It reports whether it changed.
func (r *Reporter) Set(rep Report) bool {
	if r == nil {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.want == rep {
		return false
	}
	r.want = rep
	return true
}

// Flush writes the wanted status if it differs from the last one written.
func (r *Reporter) Flush() {
	if r == nil {
		return
	}
	r.mu.Lock()
	if r.hasSent && r.sent == r.want {
		r.mu.Unlock()
		return
	}
	rep := r.want
	r.sent, r.hasSent = rep, true
	r.mu.Unlock()
	r.write(Encode(rep))
}

// Close writes a clear report at once, so no record outlives fir.
func (r *Reporter) Close() {
	if r == nil {
		return
	}
	r.mu.Lock()
	r.want = Report{State: Clear}
	r.mu.Unlock()
	r.Flush()
}
