package osc7501

import (
	"testing"
)

func TestEncode(t *testing.T) {
	cases := []struct {
		in   Report
		want string
	}{
		{Report{State: Working}, "\x1b]7501;state=working:app=fir\x1b\\"},
		{Report{State: Done, Msg: "Finished"}, "\x1b]7501;state=done:app=fir:msg=RmluaXNoZWQ=\x1b\\"},
		{Report{State: Blocked, Kind: Permission}, "\x1b]7501;state=blocked:kind=permission:app=fir\x1b\\"},
		{Report{State: Working, Kind: Permission}, "\x1b]7501;state=working:app=fir\x1b\\"},
		{Report{State: Idle, Msg: "bad\nline"}, "\x1b]7501;state=idle:app=fir\x1b\\"},
		{Report{State: Idle, Msg: "bad\xff"}, "\x1b]7501;state=idle:app=fir\x1b\\"},
		{Report{State: Clear, Msg: "x"}, "\x1b]7501;state=clear\x1b\\"},
	}
	for _, c := range cases {
		if got := Encode(c.in); got != c.want {
			t.Errorf("Encode(%+v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestNewGates(t *testing.T) {
	w := func(string) {}
	if New(false, true, w) != nil || New(true, false, w) != nil || New(true, true, nil) != nil {
		t.Fatal("want nil reporter")
	}
	var r *Reporter
	r.Set(Report{State: Working})
	r.Flush()
	r.Close()
}

func TestReporterDedup(t *testing.T) {
	var out []string
	r := New(true, true, func(s string) { out = append(out, s) })
	r.Flush() // initial idle
	r.Flush()
	if !r.Set(Report{State: Working}) || r.Set(Report{State: Working}) {
		t.Fatal("Set change detection")
	}
	r.Flush()
	r.Flush()
	r.Close()
	want := []string{
		Encode(Report{State: Idle}),
		Encode(Report{State: Working}),
		Encode(Report{State: Clear}),
	}
	if len(out) != len(want) {
		t.Fatalf("got %q", out)
	}
	for i := range want {
		if out[i] != want[i] {
			t.Fatalf("out[%d] = %q, want %q", i, out[i], want[i])
		}
	}
}
