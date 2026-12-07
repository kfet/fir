package mcp

// OAuth 2.0 Device Authorization Grant (RFC 8628) for MCP logins.
//
// When the authorization server advertises device_authorization_endpoint,
// fir can log in without any redirect at all: it asks for a user code, shows
// the verification link and code, and polls the token endpoint until the user
// approves on any device. It needs nothing pasted back, so it also serves the
// automatic relogin (see autologin.go).
//
// pkg/extension/bridge_auth_device.go implements a provider-specific variant
// (JSON bodies, device_auth_id, a code exchange at the end); its wire format
// is not RFC 8628, so only the poll-interval floor is shared in spirit.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/kfet/pinoauth"
)

// deviceGrantType is the RFC 8628 §3.4 grant type.
const deviceGrantType = "urn:ietf:params:oauth:grant-type:device_code"

// Device poll pacing (vars so tests can poll fast): the default interval when
// the server names none (RFC 8628 §3.2), the floor for one it names, and the
// increase a slow_down answer demands (§3.5).
var (
	defaultDevicePollInterval = 5 * time.Second
	minDevicePollInterval     = time.Second
	deviceSlowDownStep        = 5 * time.Second
)

// defaultDeviceExpiry is the wait cap when the server omits expires_in.
const defaultDeviceExpiry = 15 * time.Minute

// deviceAuthorization is the RFC 8628 §3.2 response.
type deviceAuthorization struct {
	DeviceCode              string `json:"device_code"`
	UserCode                string `json:"user_code"`
	VerificationURI         string `json:"verification_uri"`
	VerificationURIComplete string `json:"verification_uri_complete"`
	ExpiresIn               any    `json:"expires_in"`
	Interval                any    `json:"interval"`
}

// link is the URL to show: the complete form (code embedded) when offered.
func (d *deviceAuthorization) link() string {
	if d.VerificationURIComplete != "" {
		return d.VerificationURIComplete
	}
	return d.VerificationURI
}

// seconds reads a JSON number or numeric string, returning def when absent
// or invalid.
func seconds(v any, def time.Duration) time.Duration {
	var f float64
	switch x := v.(type) {
	case float64:
		f = x
	case string:
		p, err := strconv.ParseFloat(strings.TrimSpace(x), 64)
		if err != nil {
			return def
		}
		f = p
	default:
		return def
	}
	if f <= 0 || f > 1<<31 {
		return def
	}
	return time.Duration(f * float64(time.Second))
}

// requestDeviceAuthorization starts a device login (RFC 8628 §3.1).
func requestDeviceAuthorization(ctx context.Context, hc *http.Client, endpoint string, form url.Values) (*deviceAuthorization, error) {
	status, body, err := postForm(ctx, hc, endpoint, form)
	if err != nil {
		return nil, fmt.Errorf("device authorization: %w", err)
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("device authorization: %w", tokenError(status, body))
	}
	var d deviceAuthorization
	if err := json.Unmarshal(body, &d); err != nil {
		return nil, fmt.Errorf("device authorization: decode response: %w", err)
	}
	if d.DeviceCode == "" || d.UserCode == "" || d.VerificationURI == "" {
		return nil, errors.New("device authorization: response lacks device_code, user_code or verification_uri")
	}
	if err := validateSecureURL(d.link()); err != nil {
		return nil, fmt.Errorf("device authorization: verification link: %w", err)
	}
	return &d, nil
}

// pollDeviceToken polls the token endpoint (RFC 8628 §3.4-3.5) until the user
// approves, denies, the code expires, or ctx ends.
func pollDeviceToken(ctx context.Context, hc *http.Client, tokenURL string, d *deviceAuthorization, form url.Values) (*pinoauth.Token, error) {
	ctx, cancel := context.WithTimeout(ctx, seconds(d.ExpiresIn, defaultDeviceExpiry))
	defer cancel()
	interval := seconds(d.Interval, defaultDevicePollInterval)
	if interval < minDevicePollInterval {
		interval = minDevicePollInterval
	}
	form.Set("grant_type", deviceGrantType)
	form.Set("device_code", d.DeviceCode)
	for {
		select {
		case <-ctx.Done():
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return nil, errors.New("the device code expired before it was approved; run the login again")
			}
			return nil, ctx.Err()
		case <-time.After(interval):
		}
		status, body, err := postForm(ctx, hc, tokenURL, form)
		if err != nil {
			continue // transient; ctx bounds the wait
		}
		if status == http.StatusOK {
			return parseToken(body)
		}
		te := tokenError(status, body)
		switch te.Code {
		case "authorization_pending":
		case "slow_down":
			interval += deviceSlowDownStep
		case "access_denied":
			return nil, errors.New("the login was denied")
		case "expired_token":
			return nil, errors.New("the device code expired before it was approved; run the login again")
		default:
			if status >= 500 {
				continue
			}
			return nil, fmt.Errorf("device token: %w", te)
		}
	}
}

// postForm POSTs a form and returns the status and a bounded body. It never
// follows redirects (the body carries credentials).
func postForm(ctx context.Context, hc *http.Client, endpoint string, form url.Values) (int, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	resp, err := hc.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return resp.StatusCode, body, err
}

// tokenError builds a pinoauth.TokenError from an RFC 6749 §5.2 error body.
func tokenError(status int, body []byte) *pinoauth.TokenError {
	te := &pinoauth.TokenError{HTTPStatus: status}
	var p struct {
		Error            string `json:"error"`
		ErrorDescription string `json:"error_description"`
	}
	if json.Unmarshal(body, &p) == nil && p.Error != "" {
		te.Code, te.Description = p.Error, p.ErrorDescription
	}
	return te
}

// parseToken decodes an RFC 6749 §5.1 token response.
func parseToken(body []byte) (*pinoauth.Token, error) {
	var raw map[string]any
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("device token: decode response: %w", err)
	}
	tok := &pinoauth.Token{Raw: raw}
	tok.AccessToken, _ = raw["access_token"].(string)
	tok.TokenType, _ = raw["token_type"].(string)
	tok.RefreshToken, _ = raw["refresh_token"].(string)
	tok.Scope, _ = raw["scope"].(string)
	if d := seconds(raw["expires_in"], 0); d > 0 {
		tok.ExpiresAt = time.Now().Add(d)
	}
	if tok.AccessToken == "" {
		return nil, errors.New("token endpoint returned no access_token")
	}
	return tok, nil
}

// deviceInstructions tells the user how to finish a device login.
func deviceInstructions(server string, d *deviceAuthorization) string {
	return fmt.Sprintf("Authorize fir to access the MCP server %q. On any device, open the link and enter the code %s;"+
		" fir picks up the result automatically.", server, d.UserCode)
}
