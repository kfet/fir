package mcp

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kfet/pinoauth"
	"github.com/stretchr/testify/require"
)

func init() {
	defaultDevicePollInterval = 5 * time.Millisecond
	minDevicePollInterval = time.Millisecond
	deviceSlowDownStep = time.Millisecond
}

// deviceCallbacks records what the user is shown and never opens anything.
func deviceCallbacks(got *pinoauth.AuthInfo) pinoauth.LoginCallbacks {
	return pinoauth.LoginCallbacks{OnAuth: func(info pinoauth.AuthInfo) { *got = info }}
}

// --- Device flow -----------------------------------------------------------

func TestMCPOAuthDevice_InteractiveLogin(t *testing.T) {
	as := newFakeAuthServer(t, asOptions{device: true, devicePending: 2})
	srv := newFakeMCPServer(t, as, mcpOptions{scopes: []string{"mcp:read"}})
	mgr, _ := newTestManager(t, srv.config(nil))

	var info pinoauth.AuthInfo
	require.NoError(t, login(t, mgr, "srv", deviceCallbacks(&info)))
	require.Equal(t, as.URL()+"/activate?user_code=ABCD-EFGH", info.URL)
	require.Contains(t, info.Instructions, "ABCD-EFGH")
	require.NotContains(t, info.Instructions, "paste")
	polls, regs := as.deviceCounters()
	require.Equal(t, 3, polls)
	require.Equal(t, 1, regs, "a device-grant client was registered")
	require.Equal(t, srv.resource(), as.lastDeviceReq.Get("resource"))
	require.Equal(t, "mcp:read", as.lastDeviceReq.Get("scope"))
	require.NoError(t, connectAndWait(t, mgr))
	requireToolsWork(t, mgr)
}

func TestMCPOAuthDevice_DropBoxWinsOverDevice(t *testing.T) {
	as := newFakeAuthServer(t, asOptions{device: true, drop: true})
	srv := newFakeMCPServer(t, as, mcpOptions{})
	mgr, _ := newTestManager(t, srv.config(nil))
	require.NoError(t, login(t, mgr, "srv", browserCallbacks(t, nil)))
	polls, _ := as.deviceCounters()
	require.Zero(t, polls)
	require.True(t, strings.HasPrefix(as.lastRedirectURI(), as.URL()+fakeDropPrefix))
}

func TestMCPOAuthDevice_RefusedFallsBackToLoopback(t *testing.T) {
	as := newFakeAuthServer(t, asOptions{device: true, deviceStatus: http.StatusBadRequest, noDCR: true, preRegistered: "pre"})
	srv := newFakeMCPServer(t, as, mcpOptions{})
	mgr, _ := newTestManager(t, srv.config(&AuthConfig{ClientID: "pre", ClientSecret: "s"}))
	require.NoError(t, login(t, mgr, "srv", browserCallbacks(t, nil)))
	require.True(t, strings.HasPrefix(as.lastRedirectURI(), "http://127.0.0.1:"))
	require.Equal(t, "s", as.lastDeviceReq.Get("client_secret"))
}

func TestMCPOAuthDevice_Denied(t *testing.T) {
	for code, want := range map[string]string{
		"access_denied":  "denied",
		"expired_token":  "expired",
		"invalid_client": "invalid_client",
	} {
		t.Run(code, func(t *testing.T) {
			as := newFakeAuthServer(t, asOptions{device: true, deviceError: code})
			srv := newFakeMCPServer(t, as, mcpOptions{})
			mgr, _ := newTestManager(t, srv.config(nil))
			var info pinoauth.AuthInfo
			err := login(t, mgr, "srv", deviceCallbacks(&info))
			require.ErrorContains(t, err, want)
		})
	}
}

func TestMCPOAuthDevice_RegistrationFailsFallsBack(t *testing.T) {
	// No DCR and no client id: device registration fails, loopback then
	// fails the same way — the error names client_id.
	as := newFakeAuthServer(t, asOptions{device: true, noDCR: true})
	srv := newFakeMCPServer(t, as, mcpOptions{})
	mgr, _ := newTestManager(t, srv.config(nil))
	err := login(t, mgr, "srv", browserCallbacks(t, nil))
	require.ErrorContains(t, err, "client_id")
}

func TestPollDeviceToken(t *testing.T) {
	var n atomic.Int32
	answers := []func(w http.ResponseWriter){
		func(w http.ResponseWriter) { w.WriteHeader(http.StatusBadGateway) },
		func(w http.ResponseWriter) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "slow_down"})
		},
		func(w http.ResponseWriter) {
			writeJSON(w, http.StatusOK, map[string]any{"access_token": "a", "expires_in": "60", "scope": "s"})
		},
	}
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, r.ParseForm())
		require.Equal(t, deviceGrantType, r.Form.Get("grant_type"))
		answers[n.Add(1)-1](w)
	}))
	defer ts.Close()
	tok, err := pollDeviceToken(context.Background(), ts.Client(), ts.URL, &deviceAuthorization{DeviceCode: "d", Interval: "0.0000001"}, url.Values{})
	require.NoError(t, err)
	require.Equal(t, "a", tok.AccessToken)
	require.Equal(t, "s", tok.Scope)
	require.False(t, tok.ExpiresAt.IsZero())

	// Expiry and cancellation.
	pending := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "authorization_pending"})
	}))
	defer pending.Close()
	_, err = pollDeviceToken(context.Background(), pending.Client(), pending.URL, &deviceAuthorization{DeviceCode: "d", ExpiresIn: 0.05}, url.Values{})
	require.ErrorContains(t, err, "expired")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = pollDeviceToken(ctx, pending.Client(), pending.URL, &deviceAuthorization{DeviceCode: "d"}, url.Values{})
	require.ErrorIs(t, err, context.Canceled)

	// Unreachable endpoint keeps polling until expiry.
	_, err = pollDeviceToken(context.Background(), http.DefaultClient, "http://127.0.0.1:1/token", &deviceAuthorization{DeviceCode: "d", ExpiresIn: 0.05}, url.Values{})
	require.ErrorContains(t, err, "expired")

	// A 200 with no token is an error.
	empty := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{})
	}))
	defer empty.Close()
	_, err = pollDeviceToken(context.Background(), empty.Client(), empty.URL, &deviceAuthorization{DeviceCode: "d"}, url.Values{})
	require.ErrorContains(t, err, "no access_token")
}

func TestRequestDeviceAuthorization(t *testing.T) {
	var body string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	defer ts.Close()
	cases := map[string]string{
		"{":                   "decode",
		`{"device_code":"d"}`: "lacks",
		`{"device_code":"d","user_code":"u","verification_uri":"http://example.com/x"}`: "verification link",
	}
	for b, want := range cases {
		body = b
		_, err := requestDeviceAuthorization(context.Background(), ts.Client(), ts.URL, url.Values{})
		require.ErrorContains(t, err, want, b)
	}
	body = `{"device_code":"d","user_code":"u","verification_uri":"https://example.com/x"}`
	d, err := requestDeviceAuthorization(context.Background(), ts.Client(), ts.URL, url.Values{})
	require.NoError(t, err)
	require.Equal(t, "https://example.com/x", d.link())

	_, err = requestDeviceAuthorization(context.Background(), ts.Client(), "http://127.0.0.1:1/", url.Values{})
	require.Error(t, err)
	_, err = requestDeviceAuthorization(context.Background(), ts.Client(), "://bad", url.Values{})
	require.Error(t, err)
}

func TestSecondsAndParseToken(t *testing.T) {
	require.Equal(t, 3*time.Second, seconds(3.0, 0))
	require.Equal(t, 2*time.Second, seconds(" 2 ", 0))
	require.Equal(t, time.Minute, seconds("x", time.Minute))
	require.Equal(t, time.Minute, seconds(-1.0, time.Minute))
	require.Equal(t, time.Minute, seconds(nil, time.Minute))
	_, err := parseToken([]byte("{"))
	require.Error(t, err)
	require.Equal(t, "x", tokenError(400, []byte(`{"error":"x","error_description":"d"}`)).Code)
	require.Empty(t, tokenError(400, []byte(`oops`)).Code)
}

// --- Drop-box names and configuration ----------------------------------------

func TestMCPOAuthDrop_GenericKeySendsOnlyGenericHeader(t *testing.T) {
	as := newFakeAuthServer(t, asOptions{drop: true})
	srv := newFakeMCPServer(t, as, mcpOptions{})
	mgr, _ := newTestManager(t, srv.config(nil))
	require.NoError(t, login(t, mgr, "srv", browserCallbacks(t, nil)))
	h := as.dropHeaders()
	require.NotEmpty(t, h.Get(dropSecretHeader))
	require.Empty(t, h.Get(legacyDropSecretHeader))
}

func TestMCPOAuthDrop_LegacyKeyStillWorks(t *testing.T) {
	as := newFakeAuthServer(t, asOptions{drop: true, legacyDrop: true})
	srv := newFakeMCPServer(t, as, mcpOptions{})
	mgr, _ := newTestManager(t, srv.config(nil))
	require.NoError(t, login(t, mgr, "srv", browserCallbacks(t, nil)))
	require.True(t, strings.HasPrefix(as.lastRedirectURI(), as.URL()+fakeDropPrefix))
	require.NotEmpty(t, as.dropHeaders().Get(legacyDropSecretHeader))
}

func TestMCPOAuthDrop_ConfiguredCaseB(t *testing.T) {
	// The server advertises nothing; config names its drop-box.
	as := newFakeAuthServer(t, asOptions{drop: true, dropHidden: true})
	srv := newFakeMCPServer(t, as, mcpOptions{})
	mgr, _ := newTestManager(t, srv.config(&AuthConfig{DropEndpoint: as.URL() + fakeDropPrefix}))
	require.NoError(t, login(t, mgr, "srv", browserCallbacks(t, nil)))
	require.True(t, strings.HasPrefix(as.lastRedirectURI(), as.URL()+fakeDropPrefix), as.lastRedirectURI())
}

func TestMCPOAuthDrop_ConfiguredCaseA(t *testing.T) {
	// The box advertises nothing; the third server is configured with it.
	box := newFakeAuthServer(t, asOptions{})
	boxSrv := newFakeMCPServer(t, box, mcpOptions{})
	third := newFakeAuthServer(t, asOptions{})
	thirdSrv := newFakeMCPServer(t, third, mcpOptions{})
	mgr := newDropManager(t, map[string]ServerConfig{
		"box": boxSrv.config(nil),
		"srv": thirdSrv.config(&AuthConfig{DropEndpoint: box.URL() + fakeDropPrefix}),
	})
	require.NoError(t, login(t, mgr, "box", browserCallbacks(t, nil)))
	require.NoError(t, login(t, mgr, "srv", browserCallbacks(t, nil)))
	require.True(t, strings.HasPrefix(third.lastRedirectURI(), box.URL()+fakeDropPrefix), third.lastRedirectURI())
	opens, _ := box.dropCounters()
	require.Equal(t, 1, opens)
	require.NotEmpty(t, box.dropHeaders().Get(legacyDropSecretHeader), "a configured drop-box also gets the legacy header")
}

func TestMCPOAuthDrop_ConfiguredWithoutMatchingIssuer(t *testing.T) {
	// A configured drop-box no logged-in server's issuer hosts: no token is
	// sent anywhere, the login falls back to loopback.
	box := newFakeAuthServer(t, asOptions{drop: true})
	boxSrv := newFakeMCPServer(t, box, mcpOptions{})
	other := newFakeAuthServer(t, asOptions{})
	third := newFakeAuthServer(t, asOptions{})
	thirdSrv := newFakeMCPServer(t, third, mcpOptions{})
	mgr := newDropManager(t, map[string]ServerConfig{
		"box": boxSrv.config(nil),
		"srv": thirdSrv.config(&AuthConfig{DropEndpoint: other.URL() + fakeDropPrefix}),
	})
	require.NoError(t, login(t, mgr, "box", browserCallbacks(t, nil)))
	require.NoError(t, login(t, mgr, "srv", browserCallbacks(t, nil)))
	require.True(t, strings.HasPrefix(third.lastRedirectURI(), "http://127.0.0.1:"), third.lastRedirectURI())
	opens, _ := other.dropCounters()
	require.Zero(t, opens)
}

func TestDropHelpers(t *testing.T) {
	require.True(t, sameOriginURL("https://A.example/x", "https://a.example:443/y"))
	require.False(t, sameOriginURL("https://a.example/", "http://a.example/"))
	require.False(t, sameOriginURL("::", "https://a.example/"))
	require.False(t, sameOriginURL("/rel", "/rel"))

	require.NoError(t, validateDropEndpoint("https://a.example/drop/"))
	require.NoError(t, validateDropEndpoint("http://127.0.0.1:9/drop/"))
	require.Error(t, validateDropEndpoint("http://a.example/drop/"))
	require.Error(t, validateDropEndpoint("https://a.example/drop"))
	require.Error(t, validateDropEndpoint("https://a.example/drop/?q=1"))
	require.Error(t, validateDropEndpoint("https://a.example/drop/#f"))
	require.Error(t, validateDropEndpoint("relative/"))

	require.Equal(t, metaExtras{}, fetchMetaExtras(context.Background(), http.DefaultClient, ""))
	require.Equal(t, metaExtras{}, fetchMetaExtras(context.Background(), http.DefaultClient, "://bad"))
	require.Equal(t, metaExtras{}, fetchMetaExtras(context.Background(), http.DefaultClient, "http://127.0.0.1:1/x"))
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/404":
			w.WriteHeader(http.StatusNotFound)
		case "/bad":
			_, _ = w.Write([]byte("{"))
		default:
			writeJSON(w, http.StatusOK, map[string]any{deviceMetadataKey: "http://example.com/device"})
		}
	}))
	defer ts.Close()
	require.Equal(t, metaExtras{}, fetchMetaExtras(context.Background(), ts.Client(), ts.URL+"/404"))
	require.Equal(t, metaExtras{}, fetchMetaExtras(context.Background(), ts.Client(), ts.URL+"/bad"))
	require.Equal(t, metaExtras{}, fetchMetaExtras(context.Background(), ts.Client(), ts.URL+"/ok"), "insecure device endpoint ignored")
}

// --- Automatic relogin ---------------------------------------------------------

// reloginSetup logs srv in through the device flow, starts it, then makes the
// authorization server reject every token and holds new device approvals.
func reloginSetup(t *testing.T, a *AuthConfig, opts asOptions) (*fakeAuthServer, *Manager) {
	t.Helper()
	as := newFakeAuthServer(t, opts)
	srv := newFakeMCPServer(t, as, mcpOptions{})
	mgr, _ := newTestManager(t, srv.config(a))
	if opts.device {
		var info pinoauth.AuthInfo
		require.NoError(t, login(t, mgr, "srv", deviceCallbacks(&info)))
	} else {
		require.NoError(t, login(t, mgr, "srv", browserCallbacks(t, nil)))
	}
	require.NoError(t, connectAndWait(t, mgr))
	as.mu.Lock()
	as.opts.devicePending = 1 << 30
	as.mu.Unlock()
	as.revokeAll()
	return as, mgr
}

func srvHealth(mgr *Manager) ServerHealth {
	for _, h := range mgr.Health() {
		if h.Name == "srv" {
			return h
		}
	}
	return ServerHealth{}
}

func callPing(mgr *Manager) error {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	_, err := mgr.CallTool(ctx, "srv", "ping", nil)
	return err
}

func TestMCPOAuthRelogin_DeviceFlowStartsByItself(t *testing.T) {
	as, mgr := reloginSetup(t, nil, asOptions{device: true})

	var authErr *AuthRequiredError
	require.True(t, errors.As(callPing(mgr), &authErr))

	require.Eventually(t, func() bool { return srvHealth(mgr).UserCode != "" }, 20*time.Second, 10*time.Millisecond)
	h := srvHealth(mgr)
	require.Equal(t, StateTokenExpired, h.State)
	require.Equal(t, as.URL()+"/activate?user_code=ABCD-EFGH", h.LoginURL)
	require.Equal(t, "ABCD-EFGH", h.UserCode)
	require.Contains(t, RenderHealthSection(mgr.Health()), "and enter code ABCD-EFGH")

	var sawPending bool
	for !sawPending {
		select {
		case ev := <-mgr.ServerEvents():
			sawPending = ev.Kind == ServerLoginPending && ev.Login != nil && ev.Login.UserCode == "ABCD-EFGH"
		case <-time.After(20 * time.Second):
			t.Fatal("no ServerLoginPending event")
		}
	}

	// A second trigger while one runs starts nothing new.
	mgr.maybeRelogin("srv")

	as.approveDevice()
	v, _ := mgr.auths.Load("srv")
	sa := v.(*serverAuth)
	require.Eventually(t, func() bool {
		return !sa.relogin.running.Load() && srvHealth(mgr).State == StateOK
	}, 20*time.Second, 10*time.Millisecond)
	require.Empty(t, srvHealth(mgr).LoginURL)
	requireToolsWork(t, mgr)
	_, regs := as.deviceCounters()
	require.Equal(t, 2, regs)
}

func TestMCPOAuthRelogin_DropBox(t *testing.T) {
	as, mgr := reloginSetup(t, nil, asOptions{drop: true})
	require.Error(t, callPing(mgr))
	require.Eventually(t, func() bool { return srvHealth(mgr).LoginURL != "" }, 20*time.Second, 10*time.Millisecond)
	h := srvHealth(mgr)
	require.Empty(t, h.UserCode)
	require.True(t, strings.HasPrefix(h.LoginURL, as.URL()+"/authorize"))
	// "Open" the link: the drop-box delivers the code.
	resp, err := http.Get(h.LoginURL) //nolint:gosec,noctx // loopback test server
	require.NoError(t, err)
	_ = resp.Body.Close()
	require.Eventually(t, func() bool { return srvHealth(mgr).State == StateOK }, 20*time.Second, 10*time.Millisecond)
}

func TestMCPOAuthRelogin_NoPastePathKeepsNeedsAuth(t *testing.T) {
	_, mgr := reloginSetup(t, nil, asOptions{})
	require.Error(t, callPing(mgr))
	v, _ := mgr.auths.Load("srv")
	sa := v.(*serverAuth)
	require.True(t, sa.relogin.eligible.Load())
	require.Eventually(t, func() bool { return !sa.relogin.running.Load() }, 20*time.Second, 10*time.Millisecond)
	h := srvHealth(mgr)
	require.Equal(t, StateTokenExpired, h.State)
	require.Empty(t, h.LoginURL)
	require.Equal(t, "/mcp login srv", h.Fix)
}

func TestMCPOAuthRelogin_OptOut(t *testing.T) {
	off := false
	_, mgr := reloginSetup(t, &AuthConfig{AutoRelogin: &off}, asOptions{device: true})
	require.Error(t, callPing(mgr))
	v, _ := mgr.auths.Load("srv")
	sa := v.(*serverAuth)
	require.True(t, sa.relogin.eligible.Load())
	mgr.maybeRelogin("srv")
	require.False(t, sa.relogin.running.Load())
	require.Empty(t, srvHealth(mgr).LoginURL)
}

func TestMCPOAuthRelogin_ExplicitLoginCancelsAuto(t *testing.T) {
	as, mgr := reloginSetup(t, nil, asOptions{device: true})
	require.Error(t, callPing(mgr))
	require.Eventually(t, func() bool { return srvHealth(mgr).UserCode != "" }, 20*time.Second, 10*time.Millisecond)
	// The explicit login waits behind nothing: the automatic one is cancelled.
	as.approveDevice()
	var info pinoauth.AuthInfo
	require.NoError(t, login(t, mgr, "srv", deviceCallbacks(&info)))
	require.Eventually(t, func() bool { return srvHealth(mgr).State == StateOK }, 20*time.Second, 10*time.Millisecond)
}

func TestMCPOAuthRelogin_CloseStopsIt(t *testing.T) {
	_, mgr := reloginSetup(t, nil, asOptions{device: true})
	require.Error(t, callPing(mgr))
	require.Eventually(t, func() bool { return srvHealth(mgr).UserCode != "" }, 20*time.Second, 10*time.Millisecond)
	_ = mgr.Close() // the session teardown may fail while the login holds the lock
	v, _ := mgr.auths.Load("srv")
	require.False(t, v.(*serverAuth).relogin.running.Load())
	// After Close nothing starts.
	mgr.maybeRelogin("srv")
	require.False(t, v.(*serverAuth).relogin.running.Load())
}

func TestMaybeRelogin_UnknownOrIneligible(t *testing.T) {
	mgr := NewManager(map[string]ServerConfig{"srv": {Transport: "streamable", URL: "https://example.com/mcp"}}, false)
	defer mgr.Close()       //nolint:errcheck
	mgr.maybeRelogin("srv") // no auth state yet
	sa, err := mgr.serverAuthFor("srv", ServerConfig{Transport: "streamable", URL: "https://example.com/mcp"})
	require.NoError(t, err)
	mgr.maybeRelogin("srv") // not eligible
	require.False(t, sa.relogin.running.Load())
	sa.cancelRelogin() // nothing running: no-op
	require.True(t, autoReloginEnabled(ServerConfig{}))
}

func TestMCPOAuthRelogin_DeviceRefusedKeepsNeedsAuth(t *testing.T) {
	as, mgr := reloginSetup(t, nil, asOptions{device: true})
	as.mu.Lock()
	as.opts.deviceStatus = http.StatusBadRequest
	as.mu.Unlock()
	require.Error(t, callPing(mgr))
	v, _ := mgr.auths.Load("srv")
	sa := v.(*serverAuth)
	require.Eventually(t, func() bool {
		as.mu.Lock()
		n := as.deviceReqs
		as.mu.Unlock()
		return n == 2 && !sa.relogin.running.Load()
	}, 20*time.Second, 10*time.Millisecond)
	require.Empty(t, srvHealth(mgr).LoginURL)
	require.Equal(t, StateTokenExpired, srvHealth(mgr).State)
}

func TestMCPOAuthDrop_CaseA_NoAdvertisedDropBox(t *testing.T) {
	box := newFakeAuthServer(t, asOptions{})
	boxSrv := newFakeMCPServer(t, box, mcpOptions{})
	third := newFakeAuthServer(t, asOptions{})
	thirdSrv := newFakeMCPServer(t, third, mcpOptions{})
	mgr := newDropManager(t, map[string]ServerConfig{"box": boxSrv.config(nil), "srv": thirdSrv.config(nil)})
	require.NoError(t, login(t, mgr, "box", browserCallbacks(t, nil)))
	require.NoError(t, login(t, mgr, "srv", browserCallbacks(t, nil)))
	require.True(t, strings.HasPrefix(third.lastRedirectURI(), "http://127.0.0.1:"))
}
