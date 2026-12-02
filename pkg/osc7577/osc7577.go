// Package osc7577 implements the reporting side of the OSC 7577 Program
// Resume Protocol, draft v0.5 (2026-11-25):
// https://www.superlogical.com/rex/docs/build/program-resume
//
// A program tells the terminal how to resume it with
//
//	ESC ] 7577 ; pid=P:time=T:argv=B64,B64,...[:cwd=B64]:mac=HEX ESC \
//
// where mac is the plain SHA-256 (not HMAC) of the body before ":mac=",
// then ":", then the token from OSC7577_TOKEN. clear=1 replaces argv when
// the user quits. Keep every spec detail in this file.
package osc7577

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// EnvToken is the environment variable the terminal sets with the token.
const EnvToken = "OSC7577_TOKEN"

// maxLen is the spec's minimum total length a terminal must accept,
// including the OSC prefix and ST. Larger reports may be ignored.
const maxLen = 2048

// maxArgv is the spec's minimum argv element count a terminal must accept.
const maxArgv = 64

// ErrUnreportable means the command cannot be expressed in a report.
var ErrUnreportable = errors.New("osc7577: command cannot be reported")

// validText reports whether s is UTF-8 without control characters
// (U+0000-U+001F, U+007F, U+0080-U+009F).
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

func b64(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

// ArgvBody builds the report body (without mac) for argv and an optional
// absolute cwd ("" omits the key).
func ArgvBody(pid int, t int64, argv []string, cwd string) (string, error) {
	if len(argv) == 0 || len(argv) > maxArgv || argv[0] == "" || strings.HasPrefix(argv[0], "-") {
		return "", ErrUnreportable
	}
	if strings.Contains(argv[0], "/") && !filepath.IsAbs(argv[0]) {
		return "", ErrUnreportable
	}
	enc := make([]string, len(argv))
	for i, a := range argv {
		if !validText(a) {
			return "", ErrUnreportable
		}
		enc[i] = b64(a)
	}
	body := "pid=" + strconv.Itoa(pid) + ":time=" + strconv.FormatInt(t, 10) + ":argv=" + strings.Join(enc, ",")
	if cwd != "" {
		if !filepath.IsAbs(cwd) || !validText(cwd) {
			return "", ErrUnreportable
		}
		body += ":cwd=" + b64(cwd)
	}
	return body, nil
}

// ClearBody builds the body (without mac) that removes the record.
func ClearBody(pid int, t int64) string {
	return "pid=" + strconv.Itoa(pid) + ":time=" + strconv.FormatInt(t, 10) + ":clear=1"
}

// Mac is SHA-256 over body + ":" + token, as 64 lowercase hex chars.
func Mac(body, token string) string {
	sum := sha256.Sum256([]byte(body + ":" + token))
	return hex.EncodeToString(sum[:])
}

// Seal appends the mac and wraps body in OSC 7577 ... ST.
func Seal(body, token string) string {
	return "\x1b]7577;" + body + ":mac=" + Mac(body, token) + "\x1b\\"
}

// Options configure a Reporter.
type Options struct {
	Token string           // OSC7577_TOKEN value
	Write func(string)     // terminal output path
	Exe   string           // argv[0] of the resume command
	Pid   int              // owning pid; 0 = os.Getpid()
	Now   func() time.Time // clock; nil = time.Now
}

// Reporter emits resume reports, skipping duplicates.
type Reporter struct {
	opts Options
	mu   sync.Mutex
	last string // last reported session file + cwd; "" = none or cleared
}

// New returns a Reporter, or nil when reporting is off. Reporting needs a
// token, a terminal on stdout and stdin, and no tmux (tmux drops the
// sequence and does not set its own token).
func New(enabled, isTTY bool, getenv func(string) string, o Options) *Reporter {
	if !enabled || !isTTY || o.Token == "" || o.Write == nil || getenv("TMUX") != "" {
		return nil
	}
	if o.Pid == 0 {
		o.Pid = os.Getpid()
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	return &Reporter{opts: o}
}

// Report emits argv = [exe, --resume, sessionFile] with cwd when either
// differs from the last report. Safe on a nil receiver.
func (r *Reporter) Report(sessionFile, cwd string) {
	if r == nil || sessionFile == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	key := sessionFile + "\x00" + cwd
	if key == r.last {
		return
	}
	t := r.opts.Now().Unix()
	body, err := ArgvBody(r.opts.Pid, t, []string{r.opts.Exe, "--resume", sessionFile}, cwd)
	var seq string
	if err == nil && filepath.IsAbs(sessionFile) {
		seq = Seal(body, r.opts.Token)
	}
	if seq == "" || len(seq) > maxLen {
		// Spec: a program whose command cannot be reported sends clear so
		// the earlier command is not resumed in its place.
		if r.last != "" {
			r.opts.Write(Seal(ClearBody(r.opts.Pid, t), r.opts.Token))
		}
		r.last = ""
		return
	}
	r.opts.Write(seq)
	r.last = key
}

// Clear emits clear=1. Call only when the user quits, never on SIGHUP,
// SIGTERM or loss of the terminal. Safe on a nil receiver.
func (r *Reporter) Clear() {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.opts.Write(Seal(ClearBody(r.opts.Pid, r.opts.Now().Unix()), r.opts.Token))
	r.last = ""
}

// Reset makes the next Report emit even if nothing changed, e.g. after the
// program gets the terminal back from a stop. Safe on a nil receiver.
func (r *Reporter) Reset() {
	if r == nil {
		return
	}
	r.mu.Lock()
	r.last = ""
	r.mu.Unlock()
}

// TakeToken reads the token and removes it from this process's environment
// so children (tools, extensions, MCP servers) cannot report in fir's place.
// Restore it with os.Setenv before re-exec'ing fir itself.
func TakeToken() string {
	tok := os.Getenv(EnvToken)
	_ = os.Unsetenv(EnvToken)
	return tok
}

// Executable returns the resume command's program: the bare name fir was
// invoked as when PATH resolves it to this binary, else an absolute path
// (arg0 if absolute, otherwise the resolved executable).
func Executable(arg0 string, lookPath func(string) (string, error)) string {
	self, _ := os.Executable() // "" on error
	if arg0 != "" && !strings.Contains(arg0, "/") && self != "" {
		if p, err := lookPath(arg0); err == nil && sameFile(p, self) {
			return arg0
		}
	}
	if filepath.IsAbs(arg0) {
		return filepath.Clean(arg0)
	}
	return self
}

func sameFile(a, b string) bool {
	fa, err1 := os.Stat(a)
	fb, err2 := os.Stat(b)
	return err1 == nil && err2 == nil && os.SameFile(fa, fb)
}
