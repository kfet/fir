package mcp

// Automatic relogin.
//
// When the authorization server rejects a stored refresh token, the only way
// back is a new login. If that login can finish without the user pasting
// anything — a drop-box or the device flow is available — fir starts it at
// once and shows its link (and user code) wherever needs_auth is shown: the
// health record (mcp_state event, agent_introspect, the agent's MCP section)
// and a ServerLoginPending lifecycle event (TUI notice). The user only has to
// open the link.
//
// Bounds, so this can never become a browser-window storm:
//   - It starts only for a server whose refresh grant was rejected
//     (reloginState.eligible), never for one that was simply never logged in.
//   - At most one runs per server (reloginState.running).
//   - A failed or expired one is not retried on its own; the next tool call
//     to that server or the next /mcp reload may start a new one.
//   - It never opens a browser or listens on loopback: without a no-paste
//     path it gives up silently and needs_auth stays as before.
//   - auth.autoRelogin: false turns it off.
//   - An explicit /mcp login cancels it.

import (
	"context"
	"errors"
	"sync/atomic"

	firlog "github.com/kfet/fir/pkg/log"
	"github.com/kfet/pinoauth"
)

// PendingLogin is an automatic login waiting for the user to approve it.
type PendingLogin struct {
	// URL is the link to open: the authorization URL, or the device flow's
	// verification URL.
	URL string `json:"url"`
	// UserCode is the device flow's user code ("" for a drop-box login).
	UserCode string `json:"user_code,omitempty"`
}

// reloginState is one server's automatic-relogin bookkeeping.
type reloginState struct {
	// eligible is set when a refresh grant is rejected and cleared by a
	// successful login.
	eligible atomic.Bool
	// running is set while an automatic login runs.
	running atomic.Bool
	// cancel stops the running automatic login.
	cancel atomic.Pointer[context.CancelFunc]
	// pending is the link the running login shows, once it has one.
	pending atomic.Pointer[PendingLogin]
	// onReject, when set, is called (in its own goroutine) when a refresh
	// grant is rejected. Set once by Manager.serverAuthFor before use.
	onReject func()
}

// markRejected records a rejected refresh grant and fires onReject.
func (sa *serverAuth) markRejected() {
	sa.relogin.eligible.Store(true)
	if sa.relogin.onReject != nil {
		go sa.relogin.onReject()
	}
}

// cancelRelogin stops a running automatic login, if any.
func (sa *serverAuth) cancelRelogin() {
	if c := sa.relogin.cancel.Load(); c != nil {
		(*c)()
	}
}

// autoReloginEnabled reports whether cfg allows automatic relogin.
func autoReloginEnabled(cfg ServerConfig) bool {
	return cfg.Auth == nil || cfg.Auth.AutoRelogin == nil || *cfg.Auth.AutoRelogin
}

// maybeRelogin starts an automatic login for name when it is eligible,
// enabled and not already running. It never blocks.
func (m *Manager) maybeRelogin(name string) {
	v, ok := m.auths.Load(name)
	if !ok {
		return
	}
	sa := v.(*serverAuth)
	var cfg ServerConfig
	if !m.withEntry(name, func(e *serverEntry) { cfg = e.config }) || cfg.Disabled || !autoReloginEnabled(cfg) {
		return
	}
	if !sa.relogin.eligible.Load() || !sa.relogin.running.CompareAndSwap(false, true) {
		return
	}
	m.authsMu.Lock()
	select {
	case <-m.done:
		m.authsMu.Unlock()
		sa.relogin.running.Store(false)
		return
	default:
	}
	life := m.doneCtx()
	m.reloginWG.Add(1)
	m.authsMu.Unlock()
	ctx, cancel := context.WithCancel(context.Background())
	sa.relogin.cancel.Store(&cancel)
	go func() {
		defer m.reloginWG.Done()
		stop := context.AfterFunc(life, cancel)
		defer stop()
		m.runRelogin(ctx, name, cfg, sa)
		sa.relogin.cancel.Store(nil)
		cancel()
		sa.relogin.pending.Store(nil)
		sa.relogin.running.Store(false)
		m.checkHealth()
	}()
}

// runRelogin performs one automatic login.
func (m *Manager) runRelogin(ctx context.Context, name string, cfg ServerConfig, sa *serverAuth) {
	opts := loginOptions{
		drops:   m.dropAccessFor(name),
		noPaste: true,
		onLink: func(link, code string) {
			sa.relogin.pending.Store(&PendingLogin{URL: link, UserCode: code})
			m.emitServerEvent(ServerEvent{Kind: ServerLoginPending, Name: name, Login: &PendingLogin{URL: link, UserCode: code}})
		},
	}
	ui := pinoauth.LoginCallbacks{OnProgress: func(msg string) {
		firlog.Debug("mcp oauth: automatic relogin", "server", name, "progress", msg)
	}}
	err := m.loginServer(ctx, name, cfg, sa, ui, opts)
	switch {
	case err == nil:
		firlog.Info("mcp oauth: automatic relogin complete", "server", name)
	case errors.Is(err, errNoPastePath):
		firlog.Debug("mcp oauth: no automatic relogin path; waiting for /mcp login", "server", name)
	default:
		firlog.Info("mcp oauth: automatic relogin ended", "server", name, "err", err)
	}
}

// doneCtx returns a context cancelled when the Manager closes.
func (m *Manager) doneCtx() context.Context {
	m.lifeOnce.Do(func() {
		ctx, cancel := context.WithCancel(context.Background())
		m.lifeCtx = ctx
		m.reloginWG.Add(1)
		go func() {
			defer m.reloginWG.Done()
			<-m.done
			cancel()
		}()
	})
	return m.lifeCtx
}
