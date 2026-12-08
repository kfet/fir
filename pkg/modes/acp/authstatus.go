package acp

import (
	"context"

	acpsdk "github.com/coder/acp-go-sdk"

	"github.com/kfet/fir/pkg/auth"
	firlog "github.com/kfet/fir/pkg/log"
)

// UnstableAuthStatus handles auth/status: whether the user needs to sign in,
// and which provider accounts fir would use. A provider counts as signed in
// when any credential is configured for it (stored login or API key,
// environment variable or key resolver); the spec says "authenticated" does
// not promise the credential is valid. Before initialize there is nothing to
// inspect, so the state is "unknown".
func (pa *firAgent) UnstableAuthStatus(_ context.Context, _ acpsdk.UnstableAuthStatusRequest) (acpsdk.UnstableAuthStatusResponse, error) {
	state, accounts := pa.authStatus()
	return acpsdk.UnstableAuthStatusResponse{State: state, Accounts: accounts}, nil
}

func (pa *firAgent) authStatus() (acpsdk.UnstableAuthState, []acpsdk.UnstableAuthAccount) {
	pa.mu.Lock()
	storage := pa.authStorage
	providers := pa.authProviders
	pa.mu.Unlock()
	if storage == nil {
		return acpsdk.UnstableAuthStateUnknown, nil
	}
	storage.ReloadIfStale()
	var accounts []acpsdk.UnstableAuthAccount
	for _, pid := range providers {
		if !storage.HasAuth(pid) {
			continue
		}
		acct := acpsdk.UnstableAuthAccount{Label: formatProviderName(pid)}
		if desc := credentialDescription(storage.Get(pid)); desc != "" {
			acct.Description = &desc
		}
		accounts = append(accounts, acct)
	}
	if len(accounts) == 0 {
		return acpsdk.UnstableAuthStateUnauthenticated, nil
	}
	return acpsdk.UnstableAuthStateAuthenticated, accounts
}

// credentialDescription names a stored credential's source, never its value.
func credentialDescription(c *auth.AuthCredential) string {
	if c == nil {
		return "environment"
	}
	if c.Label != "" {
		return string(c.Type) + ": " + c.Label
	}
	return string(c.Type)
}

// notifyAuthStatus sends auth/status_update with the current state.
func (pa *firAgent) notifyAuthStatus() {
	if pa.conn == nil {
		return
	}
	state, accounts := pa.authStatus()
	err := pa.conn.UnstableAuthStatusUpdate(context.Background(), acpsdk.UnstableAuthStatusUpdateNotification{State: state, Accounts: accounts})
	if err != nil {
		firlog.Warn("acp auth/status_update: delivery failed", "err", err)
	}
}
