// ACP mode: expose fir as an ACP-compliant agent over stdio.
// Ported from: packages/coding-agent/src/modes/acp/acp-mode.ts
package acp

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/kfet/fir/pkg/slashcmd"

	acpsdk "github.com/coder/acp-go-sdk"
	"github.com/kfet/agent"
	"github.com/kfet/fir/pkg/auth"
	"github.com/kfet/fir/pkg/config"
	"github.com/kfet/fir/pkg/extension"
	firlog "github.com/kfet/fir/pkg/log"
	"github.com/kfet/fir/pkg/mcp"
	"github.com/kfet/fir/pkg/models"
	firpkg "github.com/kfet/fir/pkg/pkg"
	"github.com/kfet/fir/pkg/resources"
	"github.com/kfet/fir/pkg/session"
	"github.com/kfet/fir/pkg/session/compaction"
	"github.com/kfet/fir/pkg/session/store"
)

// version is set via SetVersion before RunAcpMode.
var version = "dev"

// SetVersion sets the version string for ACP mode responses.
func SetVersion(v string) { version = v }

// resolveAgentDir returns FIR_AGENT_DIR if set, otherwise the default agent directory.
func resolveAgentDir() string {
	if dir := os.Getenv("FIR_AGENT_DIR"); dir != "" {
		return dir
	}
	return session.DefaultAgentDir()
}

// firSession holds per-session state.
type firSession struct {
	session         *session.AgentSession
	modelRegistry   *models.ModelRegistry
	settingsManager *config.SettingsManager
	extSetup        *extension.SetupResult
	unsubscribe     func()
	cwd             string
	agentDir        string
	plan            *planTracker
	termState       *terminalState
	pendingArgs     sync.Map     // toolCallID → map[string]any
	pendingTitles   sync.Map     // toolCallID → string (title sent at tool call start)
	compactionID    atomic.Value // string: id of the auto-compaction in progress
	messageID       atomic.Value // string: messageId of the assistant message being streamed
	resumeMu        sync.Mutex
	lastResumeList  []store.SessionListInfo
	configAccessor  thinkingAccessor            // nil → use session (for testing)
	mcpManager      *mcp.Manager                // nil if no MCP servers configured; used for Close()
	mcpStatus       func() []mcp.ServerStatus   // status callback for /session display
	extReady        chan struct{}               // closed when async extension setup completes
	modelsMu        sync.Mutex                  // guards sentModels and the order of its updates
	sentModels      []SessionConfigSelectOption // model list the client has; nil before the first
	cancel          context.CancelFunc          // stops the session's background work; nil in tests
	// lastActiveNs is the UnixNano timestamp of the last activity on this
	// session (creation or a prompt). Accessed atomically. The idle reaper
	// uses it to decide when a session has been idle longer than the TTL.
	lastActiveNs int64
}

// clearPendingToolState drops the per-tool-call state kept for in-flight
// calls. Called when a turn ends, since a cancelled turn may never deliver
// the tool end events that would otherwise clean up.
func (s *firSession) clearPendingToolState() {
	s.pendingArgs.Range(func(k, _ any) bool {
		s.pendingArgs.Delete(k)
		return true
	})
	s.pendingTitles.Range(func(k, _ any) bool {
		s.pendingTitles.Delete(k)
		return true
	})
}

// touch records the session as active as of time t (atomic).
func (s *firSession) touch(t time.Time) {
	atomic.StoreInt64(&s.lastActiveNs, t.UnixNano())
}

// running reports whether a turn runs on this session.
func (s *firSession) running() bool {
	return s.session != nil && s.session.IsStreaming()
}

// lastActive returns the last-activity time recorded for this session.
func (s *firSession) lastActive() time.Time {
	return time.Unix(0, atomic.LoadInt64(&s.lastActiveNs))
}

// getThinkingAccessor returns the thinkingAccessor for this session.
// Uses configAccessor if set (tests), otherwise the AgentSession.
func (s *firSession) getThinkingAccessor() thinkingAccessor {
	if s.configAccessor != nil {
		return s.configAccessor
	}
	return s.session
}

// firAgent implements the ACP Agent interface.
type firAgent struct {
	conn     acpConn
	options  Options
	commands *slashcmd.Registry

	mu       sync.Mutex
	sessions map[string]*firSession
	// ids normalises path session ids to UUIDs and remembers the
	// client's path aliases (ids.go).
	ids         sessionIDs
	clientCaps  acpsdk.ClientCapabilities
	authMethods []ExtendedAuthMethod
	authStorage *auth.AuthStorage // global auth storage from Initialize, shared by all sessions
	// authProviders are the model providers known at Initialize; auth/status
	// reports the ones with credentials as accounts.
	authProviders []string
	// authExtSetup holds auth-provider extensions started eagerly in
	// Initialize so their OAuth providers are registered before
	// authMethods is built. Sessions exclude these names from their own
	// extension startup to avoid double-starting.
	authExtSetup *extension.AuthSetupResult

	// pendingAuths tracks in-flight interactive OAuth logins, keyed by
	// the per-flow opaque id returned to the client on call 1. Multiple
	// concurrent flows per auth method are supported. Used by the
	// two-call `_meta.auth.interactive` protocol so a relay (e.g.
	// poe-acp-relay) can surface the auth URL to a remote user and feed
	// the pasted redirect URL back into the login flow.
	pendingAuths map[string]*pendingAuth

	// mcpLogin runs an mcp:<server> login; nil means defaultMCPLogin.
	// Tests swap in a scripted flow.
	mcpLogin mcpLoginFunc

	// idleTTL is how long a session may sit idle before the reaper tears it
	// down. Zero disables the reaper.
	idleTTL time.Duration
	// agentDir is where session handles live (ACP sessionId → transcript,
	// see store.BindHandle) and legacy acp-sessions configs are migrated
	// from. Empty disables handle resolution (unit tests that build
	// firAgent directly).
	agentDir string
	// rehydrateLocks serialises rehydration per sessionID (*sync.Mutex).
	rehydrateLocks sync.Map
	// toolHeartbeats holds a stop channel per in-flight tool call, keyed by
	// heartbeatKey(sessionID, toolCallID). See heartbeat.go: a long silent
	// tool call must keep emitting tool_call updates or a relay watchdog
	// cancels the turn mid-work.
	toolHeartbeats map[string]chan struct{}
	// nowFn returns the current time; injectable so tests use a fake clock.
	// nil means time.Now.
	nowFn func() time.Time
	// reaperTick, when non-nil, drives the reaper loop in place of an
	// internal ticker (test injection).
	reaperTick <-chan time.Time
	// reaperNotify, when non-nil, receives a signal after each reaper cycle
	// completes (test synchronisation).
	reaperNotify chan struct{}
	stopReaper   chan struct{}
	reaperDone   chan struct{}
}

// now returns the agent's current time, honouring the injected clock.
func (pa *firAgent) now() time.Time {
	if pa.nowFn != nil {
		return pa.nowFn()
	}
	return time.Now()
}

// Compile-time interface check: firAgent must implement Agent.
var _ acpsdk.Agent = (*firAgent)(nil)

// builtInCommands returns the slash commands available in ACP mode
// by reading them from the global command registry.
func builtInCommands() []acpsdk.AvailableCommand {
	return availableCommands()
}

// RunAcpMode is the entry point for ACP mode over stdin/stdout.
func RunAcpMode(opts Options) error {
	runStart := time.Now()
	firlog.Info("acp server starting")
	pa := &firAgent{
		options:      opts,
		sessions:     make(map[string]*firSession),
		agentDir:     resolveAgentDir(),
		commands:     newCommandRegistry(),
		pendingAuths: make(map[string]*pendingAuth),
		idleTTL:      opts.IdleTTL,
	}

	// Start the idle-session reaper so sessions abandoned by a relay (which
	// may never send session/release) are eventually torn down instead of
	// leaking their extension sidecars and MCP subprocesses forever.
	pa.startIdleReaper(reaperIntervalFor(opts.IdleTTL))

	// Use newRawConn instead of AgentSideConnection so that session/list and
	// session/resume (not in the Go SDK's stable dispatch) are handled correctly.
	conn, done := newRawConn(pa, os.Stdout, os.Stdin)
	pa.conn = conn
	firlog.Info("acp server: connection established", "elapsed_ms", time.Since(runStart).Milliseconds())

	// Catch SIGTERM/SIGINT so we still run cleanup when the host kills us.
	// SIGHUP is intentionally not trapped — it takes its default action
	// (terminate) so tmux/ssh hangups cleanly tear down the process
	// rather than re-execing it and leaking MCP subprocesses.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)

	// Block until connection closes or we receive a signal.
	select {
	case <-done:
	case sig := <-sigCh:
		firlog.Info("acp received signal, shutting down", "signal", sig)
	}
	signal.Stop(sigCh)

	// Clean up all sessions. Empty the map while snapshotting so that a
	// concurrent session/release or resume (the connection may still be
	// serving inbound RPCs) finds nothing to remove and cannot double-tear
	// down an entry we already hold.
	pa.mu.Lock()
	sessions := pa.sessions
	pa.sessions = make(map[string]*firSession)
	pa.mu.Unlock()

	// Stop the idle reaper before tearing down sessions so it doesn't race
	// us on the sessions map.
	pa.stopIdleReaper()

	firlog.Debug("acp shutting down", "sessions", len(sessions))
	for sid, entry := range sessions {
		pa.teardownSession(context.Background(), sid, entry)
	}

	// Stop the auth-provider extensions started in Initialize.
	pa.mu.Lock()
	authExt := pa.authExtSetup
	pa.authExtSetup = nil
	pa.mu.Unlock()
	if authExt != nil {
		authExt.Stop()
	}

	return nil
}

// ============================================================================
// Session creation
// ============================================================================

// resourceLoaderOptions builds the ResourceLoaderOptions used by ACP session
// setup. It wires the package resolver (firpkg) so that skills and extensions
// contributed by installed fir packages are surfaced in ACP mode, at parity
// with the CLI/TUI path (cmd/fir/app.go). Without the PackageResolver
// GetPackageExtensionPaths() is empty and package skills are never loaded.
// NoSkills / AdditionalSkillPaths are read from the agent's options.
func (pa *firAgent) resourceLoaderOptions(agentDir, cwd string, sm *config.SettingsManager) *resources.ResourceLoaderOptions {
	return &resources.ResourceLoaderOptions{
		Cwd:                  cwd,
		AgentDir:             agentDir,
		SettingsManager:      sm,
		PackageResolver:      firpkg.New(agentDir, cwd, sm),
		NoSkills:             pa.options.NoSkills,
		AdditionalSkillPaths: pa.options.AdditionalSkillPaths,
	}
}

// createSession builds and registers an in-memory session. transcript, when
// non-empty and present on disk, is opened (forked if another process holds
// it); its saved state is restored by core, edited first by override.
func (pa *firAgent) createSession(ctx context.Context, sessionID, cwd, transcript string, override func(*session.SessionState)) (*firSession, bool, error) {
	createStart := time.Now()
	firlog.Info("acp createSession: start", "sessionID", sessionID, "cwd", cwd)

	agentDir := resolveAgentDir()

	// Reuse the global authStorage created in Initialize so that login/logout
	// changes are immediately visible to all sessions without a Reload().
	pa.mu.Lock()
	authStorage := pa.authStorage
	pa.mu.Unlock()
	if authStorage == nil {
		authStorage = auth.NewAuthStorage(filepath.Join(agentDir, "auth.json"))
	}

	modelRegistry := models.NewModelRegistry(authStorage, filepath.Join(agentDir, "models.json"))
	modelRegistry.SetOnChange(func() { pa.sendModelsIfChanged(sessionID) })
	settingsManager := config.NewSettingsManager(cwd, agentDir)

	// Create tools — use ACP delegation based on client capabilities.
	pa.mu.Lock()
	caps := pa.clientCaps
	pa.mu.Unlock()
	useClientTerminal := caps.Terminal
	useClientFs := caps.Fs.WriteTextFile
	shellCommandPrefix := settingsManager.GetShellCommandPrefix()

	var toolList []agent.AgentTool
	if useClientTerminal || useClientFs {
		toolList = pa.createAcpTools(cwd, sessionID, useClientTerminal, useClientFs, shellCommandPrefix)
	} else {
		if shellCommandPrefix != "" {
			toolList = session.DefaultCodingToolsWithPrefix(cwd, shellCommandPrefix)
		} else {
			toolList = session.DefaultCodingTools(cwd)
		}
	}
	firlog.Info("acp createSession: tools created", "count", len(toolList), "clientTerminal", useClientTerminal, "clientFs", useClientFs)

	sessionDir := store.DefaultSessionDir(agentDir, cwd)
	var sessionStore *store.SessionStore
	forked := false
	if fileExists(transcript) {
		sessionStore, forked = store.OpenSessionStore(transcript, sessionDir)
	} else {
		sessionStore = store.NewSessionStore(cwd, sessionDir)
	}

	// The session outlives the request that creates it. Setup hands ctx to
	// background work (MCP connects, extensions); a request-scoped ctx — e.g.
	// the session/prompt ctx during re-hydration, cancelled when the prompt
	// returns — would kill every still-connecting MCP server with "context
	// canceled". Keep values, drop cancellation.
	elicitFn, elicitModes := mcpElicitation(pa.conn, sessionID, caps.Elicitation)
	bgCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	result, err := session.Setup(bgCtx, session.SetupOptions{
		Cwd:                   cwd,
		AgentDir:              agentDir,
		AuthStorage:           authStorage,
		ModelRegistry:         modelRegistry,
		SettingsManager:       settingsManager,
		SessionStore:          sessionStore,
		StateOverride:         override,
		Tools:                 toolList,
		MCPConfigs:            pa.sessionMCPConfigs(cwd),
		MCPElicitation:        elicitFn,
		MCPElicitModes:        elicitModes,
		ResourceLoaderOptions: pa.resourceLoaderOptions(agentDir, cwd, settingsManager),
		CompactionRunner: &compaction.DefaultRunner{
			SettingsManager: settingsManager,
			ModelRegistry:   modelRegistry,
		},
		OnRetry: func(attempt int, delaySeconds float64, errMsg string) {
			// Keep the message short — errMsg can contain long provider bodies.
			// Slice by runes so multi-byte characters never split.
			short := errMsg
			if r := []rune(short); len(r) > 160 {
				short = string(r[:160]) + "…"
			}
			pa.sendNotice(sessionID, "warning", "provider_retry",
				fmt.Sprintf("⏳ Provider rate-limited/overloaded — retrying in %.0fs (attempt %d): %s", delaySeconds, attempt, short))
		},
	})
	if err != nil {
		cancel()
		return nil, false, err
	}

	entry := &firSession{
		cancel:          cancel,
		session:         result.Session,
		modelRegistry:   result.ModelRegistry,
		settingsManager: result.SettingsManager,
		cwd:             result.Cwd,
		agentDir:        result.AgentDir,
		plan:            &planTracker{conn: pa.conn, sessionID: sessionID, ops: pa.features().planOps},
		termState:       newTerminalState(),
		mcpManager:      result.MCPManager,
		mcpStatus:       mcp.StatusFunc(result.MCPManager),
	}

	// Drain MCP server lifecycle events into the log. These must NOT be sent
	// as agent message text: the pump is a session-lifetime goroutine that
	// races the answer stream on the same ordered connection, so a lifecycle
	// line can land mid-sentence inside the model's reply. MCP status is
	// state, not an event — clients pull it via the advertised /mcp command.
	// The goroutine exits when the Manager is closed (session teardown).
	entry.session.SetMCPFileApproval(mcpFileApproval(pa.conn, sessionID))
	if entry.mcpManager != nil {
		mgr := entry.mcpManager
		go drainMCPEvents(sessionID, mgr.Done(), mgr.ServerEvents())
	}

	// --wait-mcp: block session creation until every MCP server has finished
	// its initial handshake so the first prompt sees all MCP tools.
	if pa.options.WaitMCP && entry.mcpManager != nil {
		waitCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		if werr := entry.mcpManager.WaitReady(waitCtx); werr != nil {
			firlog.Warn("acp createSession: wait-mcp timed out", "err", werr)
		}
		cancel()
	}

	unsub := result.Session.Subscribe(func(event session.AgentSessionEvent) {
		pa.handleEvent(sessionID, entry, event)
	})
	entry.unsubscribe = unsub

	// Extension setup — start eager extensions synchronously (auth extensions
	// must be ready before session/new responds with models), but fire
	// session_start (lazy extensions) asynchronously.
	entry.extReady = make(chan struct{})
	if !pa.options.NoExtensions {
		t0 := time.Now()
		pa.mu.Lock()
		authExtNames := []string(nil)
		if pa.authExtSetup != nil {
			authExtNames = append(authExtNames, pa.authExtSetup.Names...)
		}
		pa.mu.Unlock()
		// Don't re-start auth-provider extensions; they're already running
		// from Initialize and their auth providers are globally registered.
		extension.SetExtraDisableSuffixes(result.SettingsManager.GetDisabledExtensionSuffixes())
		disabled := config.UnionNames(pa.options.DisabledExtensions, result.SettingsManager.GetDisabledExtensions())
		disabled = append(disabled, authExtNames...)
		extSetup, err := extension.Setup(result.Session, extension.SetupOptions{
			ProjectDir:    cwd,
			Cwd:           cwd,
			Mode:          "acp",
			Version:       version,
			EnabledNames:  resolveEnabledExtensions(pa.options.EnabledExtensions, result.SettingsManager),
			DisabledNames: disabled,
			ExtraSources:  extension.ResolveExtraSources(cwd, result.SettingsManager, result.ResourceLoader.GetPackageExtensionPaths()),
			ConfigDirs:    []string{filepath.Join(cwd, ".fir"), resolveAgentDir()},
		})
		firlog.Info("acp createSession: extension setup (eager)", "elapsed_ms", time.Since(t0).Milliseconds())
		if err == nil && extSetup != nil {
			entry.extSetup = extSetup
			// Enable self_handoff in ACP mode. The async RestartFn is a
			// no-op marker — its presence makes RestartSession report the
			// feature as supported — while the actual restart is driven
			// inline by Prompt() via TakePendingRestart, so the fresh
			// briefed turn's output streams within the same prompt
			// response. See runPendingHandoffs.
			if extSetup.Bridge != nil {
				extSetup.Bridge.SetRestartFn(func() {})
				// Wire the MCP reload callback so extensions can call reload_mcp.
				extSetup.Bridge.SetReloadMCPFn(func() (extension.ReloadMCPResult, error) {
					// Load config with collision reporting.
					_, collisions, err := mcp.LoadDefaultConfigsReport(entry.cwd)
					// Convert mcp.Collision to extension.MCPCollision.
					extCollisions := make([]extension.MCPCollision, len(collisions))
					for i, c := range collisions {
						extCollisions[i] = extension.ConvertMCPCollision(c.Server, c.WonFile, c.ShadowedFiles)
					}
					// Perform the actual reload, including client-provided MCP configs.
					reloadErr := session.ReloadMCP(context.Background(), &entry.mcpManager, entry.session, entry.cwd, "", nil)
					result := extension.ReloadMCPResult{Collisions: extCollisions}
					if err != nil {
						// Broken files were skipped; the rest reloaded. Report them.
						result.Errors = append(result.Errors, extension.MCPServerError{Message: err.Error()})
					}
					if reloadErr != nil {
						result.Errors = append(result.Errors, extension.MCPServerError{
							Message: reloadErr.Error(),
						})
					}
					return result, nil
				})
			}
			go func() {
				t1 := time.Now()
				extSetup.EmitSessionStart(nil)
				firlog.Info("acp createSession: EmitSessionStart (async)", "elapsed_ms", time.Since(t1).Milliseconds())
				close(entry.extReady)
			}()
		} else {
			close(entry.extReady)
		}
	} else {
		close(entry.extReady)
	}

	// Touch before the entry is visible: a zero lastActive reads as
	// idle since 1970, and the idle reaper would take a new session.
	entry.touch(pa.now())
	pa.mu.Lock()
	pa.sessions[sessionID] = entry
	pa.mu.Unlock()

	firlog.Info("acp createSession: done", "total_ms", time.Since(createStart).Milliseconds(), "sessionID", sessionID)
	return entry, forked, nil
}

// loadProjectMCPConfigs reads MCP server configurations from both the
// user-level and project-level config files and merges them (project wins).
// Returns nil if no configs are found. Logs a warning to stderr if a config
// file exists but cannot be read or parsed.
func loadProjectMCPConfigs(cwd, extraConfigPath string) map[string]mcp.ServerConfig {
	cfg, err := mcp.LoadDefaultConfigs(cwd)
	if err != nil {
		// Partial load: the broken files are skipped, the rest still start.
		fmt.Fprintf(os.Stderr, "fir: warning: MCP config warnings: %v\n", err)
		firlog.Warn("acp: skipped broken MCP config", "err", err)
	}
	if extraConfigPath != "" {
		extra, extraErr := mcp.LoadConfigFile(extraConfigPath)
		if extraErr != nil {
			fmt.Fprintf(os.Stderr, "fir: warning: failed to load MCP config %s: %v\n", extraConfigPath, extraErr)
		} else {
			cfg = mcp.MergeConfigs(cfg, extra)
		}
	}
	if cfg == nil {
		return nil
	}
	return cfg.MCPServers
}

// ============================================================================
// Helpers
// ============================================================================

// requestMCPServers converts ACP request-level MCP servers into session
// configs (nil when there are none). session.mergeMCP later lays them over
// mcp.json; a same-name configured entry keeps its files block there.
func requestMCPServers(servers []acpsdk.McpServer) map[string]mcp.ServerConfig {
	if len(servers) == 0 {
		return nil
	}
	configs := make(map[string]mcp.ServerConfig)
	for _, mcpServer := range servers {
		switch {
		case mcpServer.Stdio != nil:
			envs := map[string]string{}
			for _, v := range mcpServer.Stdio.Env {
				envs[v.Name] = v.Value
			}
			configs[mcpServer.Stdio.Name] = mcp.ServerConfig{
				Command: mcpServer.Stdio.Command,
				Args:    mcpServer.Stdio.Args,
				Env:     envs,
			}
		case mcpServer.Http != nil:
			if len(mcpServer.Http.Headers) > 0 {
				fmt.Fprintf(os.Stderr, "fir: warning: MCP server %q specifies HTTP headers which are not yet supported; headers will be ignored\n", mcpServer.Http.Name)
			}
			configs[mcpServer.Http.Name] = mcp.ServerConfig{
				Transport: "streamable",
				URL:       mcpServer.Http.Url,
			}
		case mcpServer.Sse != nil:
			if len(mcpServer.Sse.Headers) > 0 {
				fmt.Fprintf(os.Stderr, "fir: warning: MCP server %q specifies HTTP headers which are not yet supported; headers will be ignored\n", mcpServer.Sse.Name)
			}
			configs[mcpServer.Sse.Name] = mcp.ServerConfig{
				Transport: "sse",
				URL:       mcpServer.Sse.Url,
			}
		default:
			fmt.Fprintf(os.Stderr, "fir: warning: MCP server has unknown transport; skipping\n")
		}
	}
	return configs
}

// drainMCPEvents consumes the Manager's lifecycle event channel and logs each
// event. It deliberately produces no client-visible output — see the call site.
func drainMCPEvents(sessionID string, done <-chan struct{}, events <-chan mcp.ServerEvent) {
	for {
		select {
		case <-done:
			return
		case ev := <-events:
			switch ev.Kind {
			case mcp.ServerConnecting:
				firlog.Info("acp mcp: server connecting", "session", sessionID, "server", ev.Name)
			case mcp.ServerReady:
				if ev.Err != nil {
					firlog.Warn("acp mcp: server failed to connect", "session", sessionID, "server", ev.Name, "err", ev.Err)
				} else {
					firlog.Info("acp mcp: server connected", "session", sessionID, "server", ev.Name)
				}
			case mcp.ServerDisconnected:
				if ev.Err != nil {
					firlog.Warn("acp mcp: server disconnected", "session", sessionID, "server", ev.Name, "err", ev.Err)
				} else {
					firlog.Info("acp mcp: server disconnected", "session", sessionID, "server", ev.Name)
				}
			case mcp.ServerLoginPending:
				// Clients see the link through the mcp_state event and
				// agent_introspect; this is the log trail only.
				firlog.Info("acp mcp: automatic login waiting", "session", sessionID, "server", ev.Name)
			}
		}
	}
}

// NoticeMethod is the ACP extension-method name fir uses to deliver
// out-of-band, mid-turn operational notices (currently provider retries).
//
// Such notices must never be sent as agent message text: they would be
// byte-identical to the model's own answer tokens on the same ordered stream,
// and can interleave mid-sentence. Extension notifications are a separate
// JSON-RPC method, so a client can route them to a status line — and the ACP
// spec says implementations SHOULD ignore unrecognized notifications, so an
// older client simply drops them.
//
// It is namespaced under acp-kit rather than fir so sibling ACP relays
// (poe-acp, slack-acp, zulip-acp) can share one handler.
//
// See: https://agentclientprotocol.com/protocol/extensibility
const NoticeMethod = "_dev.acp-kit/notice"

// noticeParams is the payload of a NoticeMethod notification.
type noticeParams struct {
	SessionId string `json:"sessionId"`
	// Level is one of "info", "warning", "error".
	Level string `json:"level"`
	// Kind is a stable machine-readable discriminator, e.g. "provider_retry".
	Kind string `json:"kind"`
	// Text is a human-readable one-liner, safe to show in a status area.
	Text string `json:"text"`
}

// sendNotice delivers an operational notice over the ACP extension channel.
// Failures are logged and swallowed: a notice is never worth failing a turn.
func (pa *firAgent) sendNotice(sessionID, level, kind, text string) {
	if pa.conn == nil {
		return
	}
	if pa.features().notices {
		// Stable notice session update (ACP v1 opt-in). fir's kind rides in
		// _meta so clients can still tell notices apart.
		err := pa.conn.SessionUpdate(context.Background(), acpsdk.SessionNotification{
			SessionId: acpsdk.SessionId(sessionID),
			Update: acpsdk.SessionUpdate{Notice: &acpsdk.SessionUpdateNotice{
				Severity: noticeSeverity(level),
				Title:    text,
				Meta:     toMeta(map[string]any{"kind": kind}),
			}},
		})
		if err != nil {
			firlog.Warn("acp notice: delivery failed", "session", sessionID, "kind", kind, "err", err)
		}
		return
	}
	err := pa.conn.NotifyExtension(context.Background(), NoticeMethod, noticeParams{
		SessionId: sessionID,
		Level:     level,
		Kind:      kind,
		Text:      text,
	})
	if err != nil {
		firlog.Warn("acp notice: delivery failed", "session", sessionID, "kind", kind, "err", err)
	}
}

// noticeSeverity maps fir's notice levels onto the ACP severity enum.
func noticeSeverity(level string) acpsdk.NoticeSeverity {
	switch level {
	case "error":
		return acpsdk.NoticeSeverityError
	case "warning":
		return acpsdk.NoticeSeverityWarning
	default:
		return acpsdk.NoticeSeverityInfo
	}
}

// sendAgentMessage emits text as a genuine agent reply (command output,
// handoff/turn failures). A trailing blank line keeps it visually separate
// from anything the model streams next.
func (pa *firAgent) sendAgentMessage(sessionID, text string) {
	text = strings.TrimRight(text, "\n") + "\n\n"
	_ = pa.conn.SessionUpdate(context.Background(), acpsdk.SessionNotification{
		SessionId: acpsdk.SessionId(sessionID),
		Update:    acpsdk.UpdateAgentMessageText(text),
	})
}

func (pa *firAgent) sendAvailableCommands(sessionID string) {
	pa.mu.Lock()
	entry, ok := pa.sessions[sessionID]
	pa.mu.Unlock()
	if !ok {
		return
	}

	// Wait for async extension setup so extension commands are included.
	if entry.extReady != nil {
		<-entry.extReady
	}

	commands := builtInCommands()

	// Add skill commands
	if entry.settingsManager == nil || entry.settingsManager.GetEnableSkillCommands() {
		skills, _ := entry.session.ResourceLoader().GetSkills()
		for _, s := range skills {
			desc := s.Description
			if desc == "" {
				desc = "Skill: " + s.Name
			}
			commands = append(commands, acpsdk.AvailableCommand{Name: "skill:" + s.Name, Description: desc})
		}
	}

	// Add extension commands
	if entry.extSetup != nil && entry.extSetup.Manager != nil {
		for _, ec := range entry.extSetup.Manager.GetCommands() {
			desc := ec.Spec.Description
			if desc == "" {
				desc = "Extension command"
			}
			commands = append(commands, acpsdk.AvailableCommand{Name: ec.Spec.Name, Description: desc})
		}
	}

	_ = pa.conn.SessionUpdate(context.Background(), acpsdk.SessionNotification{
		SessionId: acpsdk.SessionId(sessionID),
		Update: acpsdk.SessionUpdate{
			AvailableCommandsUpdate: &acpsdk.SessionAvailableCommandsUpdate{
				AvailableCommands: commands,
			},
		},
	})
}

// parseInt parses a non-negative integer from s (trimming whitespace).
// Returns 0 for empty, non-numeric, or negative input — callers use n > 0 as a validity check.
func parseInt(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || n < 0 {
		return 0
	}
	return n
}

// resolveEnabledExtensions merges the CLI --extension names with the
// project/global settings "extensions" list. When the combined list is empty,
// all discovered extensions are started. The caller must check NoExtensions
// before calling this.
func resolveEnabledExtensions(cliNames []string, sm *config.SettingsManager) []string {
	seen := make(map[string]bool)
	var names []string
	for _, n := range sm.GetEnabledExtensions() {
		if !seen[n] {
			names = append(names, n)
			seen[n] = true
		}
	}
	for _, n := range cliNames {
		if !seen[n] {
			names = append(names, n)
			seen[n] = true
		}
	}
	return names
}
