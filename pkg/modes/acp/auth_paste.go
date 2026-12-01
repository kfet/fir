package acp

import (
	"net/url"
	"strings"
	"unicode"

	"github.com/kfet/pinoauth"
)

// authCapKey is the agentCapabilities._meta key announcing interactive
// login extensions: wait (_meta.auth.wait blocks until a login ends) and
// classify (_meta.auth.classify lets fir decide whether a message sent as
// a paste is one). Relays must not use either without this announcement.
const authCapKey = "auth"

func authCapability() map[string]any {
	return map[string]any{"wait": true, "classify": true}
}

// minBareCodeLen is the shortest bare authorization code accepted for a
// provider without a specific rule. Real codes are far longer; chat words
// are shorter.
const minBareCodeLen = 20

// classifyPaste reports whether text is a paste for the login whose auth
// URL is authURL: a redirect URL, "code#state" or "code=…&state=…" whose
// state matches the auth URL's state (when it has one), or a bare code
// matching the provider's format rule. A paste that passes here can still
// fail at token exchange; that ends the login with an error.
func classifyPaste(authURL, text string) bool {
	v := strings.TrimSpace(text)
	if v == "" || strings.IndexFunc(v, unicode.IsSpace) >= 0 {
		return false
	}
	var expected, host string
	if u, err := url.Parse(authURL); err == nil {
		expected = u.Query().Get("state")
		host = u.Hostname()
	}
	code, state := pinoauth.ParseAuthorizationInput(v)
	if code == "" {
		return false
	}
	if expected != "" && (strings.Contains(v, "://") || strings.Contains(v, "#") || strings.Contains(v, "code=")) {
		return state == expected
	}
	if expected == "" && strings.Contains(v, "://") {
		// No state to check (e.g. OpenRouter): a redirect with a code.
		return true
	}
	return bareCodeRule(host)(code)
}

// bareCodeRule returns the format rule for a bare code from the
// authorization server at host.
func bareCodeRule(host string) func(string) bool {
	if host == "accounts.google.com" {
		// Google's copy-code page (Gemini CLI, Antigravity) shows "4/…".
		return func(c string) bool { return strings.HasPrefix(c, "4/") && len(c) >= minBareCodeLen }
	}
	return genericBareCode
}

// genericBareCode accepts a long token of URL-safe characters that mixes
// letters and digits, so an ordinary word is never taken for a code.
func genericBareCode(c string) bool {
	if len(c) < minBareCodeLen {
		return false
	}
	var letter, digit bool
	for _, r := range c {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z':
			letter = true
		case r >= '0' && r <= '9':
			digit = true
		case strings.ContainsRune("-._~/+=", r):
		default:
			return false
		}
	}
	return letter && digit
}
