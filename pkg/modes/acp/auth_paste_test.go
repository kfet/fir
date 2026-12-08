package acp

import (
	"context"
	"encoding/json"
	"io"
	"testing"

	acpsdk "github.com/coder/acp-go-sdk"
	"github.com/kfet/fir/pkg/ai"
	"github.com/kfet/pinoauth"
)

func TestClassifyPaste(t *testing.T) {
	const gen = "https://auth.example/authorize?client_id=x&state=S123"
	const goog = "https://accounts.google.com/o/oauth2/auth?state=S123"
	cases := []struct {
		name, url, text string
		want            bool
	}{
		{"empty", gen, "  ", false},
		{"chat", gen, "hello there", false},
		{"word", gen, "internationalization", false},
		{"short", gen, "abc123", false},
		{"redirect ok", gen, "https://cb.example/cb?code=C1&state=S123", true},
		{"redirect wrong state", gen, "https://cb.example/cb?code=C1&state=BAD", false},
		{"redirect no code", gen, "https://example.com/page", false},
		{"link in chat", gen, "see https://example.com/x?code=1&state=S123 now", false},
		{"code#state ok", gen, "abcdef#S123", true},
		{"code#state wrong", gen, "abcdef#nope", false},
		{"query ok", gen, "code=C1&state=S123", true},
		{"no expected state", "https://auth.example/a", "https://cb/x?code=C1", true},
		{"no state word#tag", "https://auth.example/a", "issue#123", false},
		{"no state spaced", gen, `a\ b`, false},
		{"bad auth url", "%zz", "https://cb/x?code=C1&state=any", true},
		{"bare generic", gen, "ac_9f8e7d6c5b4a3f2e1d0c", true},
		{"bare bad char", gen, "ac_9f8e7d6c5b4a3f2e1d0c!", false},
		{"bare letters only", gen, "abcdefghijklmnopqrstuvwxyz", false},
		{"bare google ok", goog, "4/0AeanS0abcdefghijklmnop", true},
		{"bare google no prefix", goog, "ac_9f8e7d6c5b4a3f2e1d0c", false},
		{"shell escaped", gen, `https://cb/x\?code=C1\&state=S123`, true},
	}
	for _, c := range cases {
		if got := classifyPaste(c.url, c.text); got != c.want {
			t.Errorf("%s: classifyPaste(%q) = %v, want %v", c.name, c.text, got, c.want)
		}
	}
}

func classifyReq(method, id, text string) acpsdk.AuthenticateRequest {
	return acpsdk.AuthenticateRequest{
		MethodId: acpsdk.AuthMethodId(method),
		Meta:     toMeta(map[string]any{"auth": map[string]any{"interactive": true, "id": id, "redirect": text, "classify": true}}),
	}
}

// A chat message during a login answers not_a_paste and leaves the login
// pending; a real paste then completes it; afterwards the id is unknown.
func TestInteractiveAuth_Classify(t *testing.T) {
	pa, cleanup := newAgentForAuthTest(t, "scripted-classify", func(cb pinoauth.LoginCallbacks) (*ai.OAuthCredentials, error) {
		cb.OnAuth(pinoauth.AuthInfo{URL: "https://auth.example/a?state=S1"})
		v, err := cb.OnManualCodeInput()
		if err != nil {
			return nil, err
		}
		if v != "code#S1" {
			t.Errorf("paste = %q", v)
		}
		return &ai.OAuthCredentials{Access: "tok"}, nil
	})
	defer cleanup()
	const m = "oauth-scripted-classify"
	id := startForWait(t, pa, m)

	r, err := pa.handleAuthenticate(context.Background(), classifyReq(m, id, "what is the weather?"))
	if err != nil {
		t.Fatal(err)
	}
	if state, _, _, _ := authMetaFromResponse(t, r); state != authStateNotAPaste {
		t.Fatalf("state=%q", state)
	}
	if pa.lookupPendingAuth(id) == nil {
		t.Fatal("not_a_paste dropped the login")
	}
	r, err = pa.handleAuthenticate(context.Background(), classifyReq(m, id, "code#S1"))
	if err != nil {
		t.Fatal(err)
	}
	if state, _, _, _ := authMetaFromResponse(t, r); state != authStateOK {
		t.Fatalf("state=%q", state)
	}
	r, err = pa.handleAuthenticate(context.Background(), classifyReq(m, id, "code#S1"))
	if err != nil {
		t.Fatal(err)
	}
	if state, _, _, _ := authMetaFromResponse(t, r); state != authStateUnknownLogin {
		t.Fatalf("state=%q", state)
	}
	// Wrong method for a live id is unknown too; empty id likewise.
	r, _ = pa.handleAuthenticate(context.Background(), classifyReq(m, "", "x"))
	if state, _, _, _ := authMetaFromResponse(t, r); state != authStateUnknownLogin {
		t.Fatalf("empty id state=%q", state)
	}
}

func TestInitialize_AdvertisesAuthWait(t *testing.T) {
	pa := &firAgent{sessions: make(map[string]*firSession)}
	handler := rawMethodHandler(pa, newWriteNotifier(io.Discard))
	params, _ := json.Marshal(acpsdk.InitializeRequest{ProtocolVersion: 1})
	resp, rerr := handler(context.Background(), "initialize", params)
	if rerr != nil {
		t.Fatal(rerr)
	}
	raw, _ := json.Marshal(resp)
	var got struct {
		AgentCapabilities struct {
			Meta map[string]json.RawMessage `json:"_meta"`
		} `json:"agentCapabilities"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	var a struct{ Wait, Classify bool }
	if err := json.Unmarshal(got.AgentCapabilities.Meta[authCapKey], &a); err != nil || !a.Wait || !a.Classify {
		t.Fatalf("capability = %s", raw)
	}
}
