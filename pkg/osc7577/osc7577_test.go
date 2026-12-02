package osc7577

import (
	"os"
	"strings"
	"testing"
	"time"
)

const specToken = "dummy-token-replace-me"

// Examples from the spec (draft v0.5), "Examples" section.
func TestSpecExamples(t *testing.T) {
	cases := []struct {
		body, mac string
		build     func() (string, error)
	}{
		{
			"pid=74877:time=1795543200:argv=bnZpbQ==,LVM=,L2hvbWUvdXNlci8ubG9jYWwvc3RhdGUvbnZpbS9zZXNzaW9ucy84ZjJjMWQudmlt",
			"9dbb99bfb856749a87563839d7ce9062818d78cf25909db93f309e0cd3b1909b",
			func() (string, error) {
				return ArgvBody(74877, 1795543200, []string{"nvim", "-S", "/home/user/.local/state/nvim/sessions/8f2c1d.vim"}, "")
			},
		},
		{
			"pid=74877:time=1795543200:clear=1",
			"c30603369f98fef581a4098be889175b0c74f0641e49f8b25f4326cb38f97c93",
			func() (string, error) { return ClearBody(74877, 1795543200), nil },
		},
		{
			"pid=74877:time=1795543200:argv=bGF6eWdpdA==:cwd=L2hvbWUvdXNlci9zcmMvcHJvamVjdA==",
			"35cb909805c380336efd3689a125acc774a9dec8422a1d21492ebec06ca758e1",
			func() (string, error) {
				return ArgvBody(74877, 1795543200, []string{"lazygit"}, "/home/user/src/project")
			},
		},
		{
			"pid=90412:time=1795543200:argv=cmVzdW1lLXdyYXA=,c3No,ZGV2Ym94",
			"e76149d0ba54a83570ffab0583867dacdfa23928ba9d18604f0badea88b62b65",
			func() (string, error) {
				return ArgvBody(90412, 1795543200, []string{"resume-wrap", "ssh", "devbox"}, "")
			},
		},
	}
	for _, c := range cases {
		got, err := c.build()
		if err != nil || got != c.body {
			t.Fatalf("body = %q, %v; want %q", got, err, c.body)
		}
		if m := Mac(got, specToken); m != c.mac {
			t.Fatalf("mac(%q) = %s; want %s", got, m, c.mac)
		}
		want := "\x1b]7577;" + c.body + ":mac=" + c.mac + "\x1b\\"
		if s := Seal(got, specToken); s != want {
			t.Fatalf("seal = %q; want %q", s, want)
		}
	}
}

func TestArgvBodyRejects(t *testing.T) {
	bad := []struct {
		argv []string
		cwd  string
	}{
		{nil, ""},
		{[]string{""}, ""},
		{[]string{"-x"}, ""},
		{[]string{"./run.sh"}, ""},
		{[]string{"fir", "a\nb"}, ""},
		{[]string{"fir", "\u0085"}, ""},
		{[]string{"fir", "\xff"}, ""},
		{[]string{"fir"}, "project"},
		{make([]string, maxArgv+1), ""},
	}
	for _, b := range bad {
		if _, err := ArgvBody(1, 1, b.argv, b.cwd); err == nil {
			t.Errorf("ArgvBody(%q, %q) accepted", b.argv, b.cwd)
		}
	}
	if _, err := ArgvBody(1, 1, []string{"fir", ""}, ""); err != nil {
		t.Errorf("empty non-first element rejected: %v", err)
	}
}

func newRec(t *testing.T) (*Reporter, *[]string) {
	t.Helper()
	var out []string
	r := New(true, true, func(string) string { return "" }, Options{
		Token: specToken, Exe: "fir", Pid: 42,
		Write: func(s string) { out = append(out, s) },
		Now:   func() time.Time { return time.Unix(1795543200, 0) },
	})
	if r == nil {
		t.Fatal("reporter disabled")
	}
	return r, &out
}

func TestGating(t *testing.T) {
	w := func(string) {}
	noenv := func(string) string { return "" }
	tmux := func(k string) string {
		if k == "TMUX" {
			return "/tmp/tmux-1/default,1,0"
		}
		return ""
	}
	cases := []struct {
		name    string
		enabled bool
		tty     bool
		env     func(string) string
		token   string
		on      bool
	}{
		{"on", true, true, noenv, "tok", true},
		{"no token", true, true, noenv, "", false},
		{"no tty", true, false, noenv, "tok", false},
		{"setting off", false, true, noenv, "tok", false},
		{"tmux", true, true, tmux, "tok", false},
	}
	for _, c := range cases {
		r := New(c.enabled, c.tty, c.env, Options{Token: c.token, Write: w, Exe: "fir"})
		if (r != nil) != c.on {
			t.Errorf("%s: enabled=%v", c.name, r != nil)
		}
	}
	var nilR *Reporter
	nilR.Report("/x.jsonl", "/")
	nilR.Clear()
	nilR.Reset()
}

func TestReportDedupAndClear(t *testing.T) {
	r, out := newRec(t)
	r.Report("/s/a.jsonl", "/w")
	r.Report("/s/a.jsonl", "/w")
	if len(*out) != 1 {
		t.Fatalf("want 1 report, got %d", len(*out))
	}
	body, _ := ArgvBody(42, 1795543200, []string{"fir", "--resume", "/s/a.jsonl"}, "/w")
	if (*out)[0] != Seal(body, specToken) {
		t.Fatalf("report = %q", (*out)[0])
	}
	r.Report("/s/b.jsonl", "/w")
	if len(*out) != 2 || !strings.Contains((*out)[1], b64("/s/b.jsonl")) {
		t.Fatalf("new session not reported: %q", *out)
	}
	r.Report("/s/b.jsonl", "/w2")
	r.Reset()
	r.Report("/s/b.jsonl", "/w2")
	if len(*out) != 4 {
		t.Fatalf("cwd change and reset must re-report, got %d", len(*out))
	}
	*out = (*out)[:2]
	r.Clear()
	if (*out)[2] != Seal(ClearBody(42, 1795543200), specToken) {
		t.Fatalf("clear = %q", (*out)[2])
	}
	if strings.Contains(strings.Join(*out, ""), specToken) {
		t.Fatal("token leaked into output")
	}
}

func TestUnreportableSendsClear(t *testing.T) {
	r, out := newRec(t)
	r.Report("/s/a.jsonl", "/w")
	r.Report("/s/bad\nname.jsonl", "/w")
	if len(*out) != 2 || !strings.Contains((*out)[1], ":clear=1:") {
		t.Fatalf("want clear after unreportable, got %q", *out)
	}
	r.Report("relative.jsonl", "/w")
	if len(*out) != 2 {
		t.Fatalf("relative path must not report, got %q", *out)
	}
	r.Report("/"+strings.Repeat("x", maxLen)+".jsonl", "/w")
	if len(*out) != 2 {
		t.Fatalf("oversize after clear must stay silent, got %q", *out)
	}
}

func TestTakeToken(t *testing.T) {
	t.Setenv(EnvToken, "abc")
	if got := TakeToken(); got != "abc" {
		t.Fatalf("token = %q", got)
	}
	if _, ok := os.LookupEnv(EnvToken); ok {
		t.Fatal("token still in env")
	}
}

func TestExecutable(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Skip(err)
	}
	if got := Executable(self, nil); got != self {
		t.Errorf("abs arg0: %q", got)
	}
	if got := Executable("./fir", nil); got != self {
		t.Errorf("relative arg0: %q", got)
	}
	look := func(string) (string, error) { return self, nil }
	if got := Executable("fir", look); got != "fir" {
		t.Errorf("bare on PATH: %q", got)
	}
	other := func(string) (string, error) { return "/nonexistent/fir", nil }
	if got := Executable("fir", other); got != self {
		t.Errorf("bare elsewhere: %q", got)
	}
}
