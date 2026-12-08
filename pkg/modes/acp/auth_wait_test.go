package acp

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	acpsdk "github.com/coder/acp-go-sdk"
	"github.com/kfet/fir/pkg/ai"
	"github.com/kfet/pinoauth"
)

func waitReq(method, id string) acpsdk.AuthenticateRequest {
	return acpsdk.AuthenticateRequest{
		MethodId: acpsdk.AuthMethodId(method),
		Meta:     toMeta(map[string]any{"auth": map[string]any{"interactive": true, "id": id, "wait": true}}),
	}
}

// startForWait runs call 1 and returns the pending id.
func startForWait(t *testing.T, pa *firAgent, method string) string {
	t.Helper()
	resp, err := pa.handleAuthenticate(context.Background(), acpsdk.AuthenticateRequest{
		MethodId: acpsdk.AuthMethodId(method),
		Meta:     toMeta(map[string]any{"auth": map[string]any{"interactive": true}}),
	})
	if err != nil {
		t.Fatalf("call 1: %v", err)
	}
	state, id, _, _ := authMetaFromResponse(t, resp)
	if state != authStateNeedsRedirect || id == "" {
		t.Fatalf("call 1 state=%q id=%q", state, id)
	}
	return id
}

func TestParseAuthMeta_Wait(t *testing.T) {
	if !parseAuthMeta(toMeta(map[string]any{"auth": map[string]any{"wait": true}})).Wait {
		t.Fatal("wait not parsed")
	}
}

// A login that finishes out of band (no call 2) wakes the waiter with ok.
func TestInteractiveAuth_WaitOutOfBandSuccess(t *testing.T) {
	release := make(chan struct{})
	pa, cleanup := newAgentForAuthTest(t, "scripted-wait-ok", func(cb pinoauth.LoginCallbacks) (*ai.OAuthCredentials, error) {
		cb.OnAuth(pinoauth.AuthInfo{URL: "https://example/auth"})
		<-release // the device-code poll / loopback hit
		return &ai.OAuthCredentials{Access: "tok"}, nil
	})
	defer cleanup()
	id := startForWait(t, pa, "oauth-scripted-wait-ok")

	got := make(chan acpsdk.AuthenticateResponse, 1)
	errc := make(chan error, 1)
	go func() {
		r, err := pa.handleAuthenticate(context.Background(), waitReq("oauth-scripted-wait-ok", id))
		got <- r
		errc <- err
	}()
	select {
	case <-got:
		t.Fatal("wait returned before the login finished")
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	r := <-got
	if err := <-errc; err != nil {
		t.Fatalf("wait: %v", err)
	}
	if state, gotID, _, _ := authMetaFromResponse(t, r); state != authStateOK || gotID != id {
		t.Fatalf("state=%q id=%q", state, gotID)
	}
	if pa.lookupPendingAuth(id) != nil {
		t.Error("pending not dropped after wait")
	}
}

func TestInteractiveAuth_WaitCancelled(t *testing.T) {
	pa, cleanup := newAgentForAuthTest(t, "scripted-wait-cancel", func(cb pinoauth.LoginCallbacks) (*ai.OAuthCredentials, error) {
		cb.OnAuth(pinoauth.AuthInfo{URL: "https://example/auth"})
		_, err := cb.OnManualCodeInput()
		return nil, err
	})
	defer cleanup()
	id := startForWait(t, pa, "oauth-scripted-wait-cancel")

	got := make(chan acpsdk.AuthenticateResponse, 1)
	go func() {
		r, _ := pa.waitPendingAuth(context.Background(), "oauth-scripted-wait-cancel", id)
		got <- r
	}()
	// Let the waiter look the entry up before cancel unregisters it.
	time.Sleep(20 * time.Millisecond)
	pa.cancelPendingAuth(id)
	r := <-got
	if state, _, _, _ := authMetaFromResponse(t, r); state != authStateCancelled {
		t.Fatalf("state=%q, want cancelled", state)
	}
}

func TestInteractiveAuth_WaitLoginError(t *testing.T) {
	release := make(chan struct{})
	pa, cleanup := newAgentForAuthTest(t, "scripted-wait-err", func(cb pinoauth.LoginCallbacks) (*ai.OAuthCredentials, error) {
		cb.OnAuth(pinoauth.AuthInfo{URL: "https://example/auth"})
		<-release
		return nil, errors.New("device code expired")
	})
	defer cleanup()
	id := startForWait(t, pa, "oauth-scripted-wait-err")
	close(release)
	_, err := pa.handleAuthenticate(context.Background(), waitReq("oauth-scripted-wait-err", id))
	if err == nil || !strings.Contains(err.Error(), "device code expired") {
		t.Fatalf("err = %v", err)
	}
}

func TestInteractiveAuth_WaitUnknownID(t *testing.T) {
	pa, cleanup := newAgentForAuthTest(t, "scripted-wait-unknown", nil)
	defer cleanup()
	for _, id := range []string{"", "auth-nope"} {
		if _, err := pa.handleAuthenticate(context.Background(), waitReq("oauth-scripted-wait-unknown", id)); !errors.Is(err, errNoPendingAuth) {
			t.Fatalf("id %q: err = %v", id, err)
		}
	}
	// MCP methods route wait the same way.
	if _, err := pa.handleAuthenticate(context.Background(), waitReq("mcp:srv", "auth-nope")); !errors.Is(err, errNoPendingAuth) {
		t.Fatalf("mcp: err = %v", err)
	}
}

// Dropping the wait request must not cancel the login.
func TestInteractiveAuth_WaitDroppedKeepsLogin(t *testing.T) {
	release := make(chan struct{})
	pa, cleanup := newAgentForAuthTest(t, "scripted-wait-drop", func(cb pinoauth.LoginCallbacks) (*ai.OAuthCredentials, error) {
		cb.OnAuth(pinoauth.AuthInfo{URL: "https://example/auth"})
		<-release
		return &ai.OAuthCredentials{Access: "tok"}, nil
	})
	defer cleanup()
	defer close(release)
	id := startForWait(t, pa, "oauth-scripted-wait-drop")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := pa.handleAuthenticate(ctx, waitReq("oauth-scripted-wait-drop", id)); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
	if pa.lookupPendingAuth(id) == nil {
		t.Fatal("dropped wait cancelled the login")
	}
}
