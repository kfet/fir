// It manages the TUI lifecycle, renders messages, handles user input,
// and delegates business logic to AgentSession.
package interactive

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/kfet/fir/pkg/config"
	"github.com/kfet/fir/pkg/extension"
	firlog "github.com/kfet/fir/pkg/log"
	"github.com/kfet/fir/pkg/mcp"
	"github.com/kfet/fir/pkg/modes/interactive/components"
	itheme "github.com/kfet/fir/pkg/modes/interactive/theme"
	"github.com/kfet/fir/pkg/osc7501"
	"github.com/kfet/fir/pkg/osc7577"
	"github.com/kfet/fir/pkg/resources"
	"github.com/kfet/fir/pkg/resources/clipboard"
	"github.com/kfet/fir/pkg/session"
	"github.com/kfet/fir/pkg/session/store"
	"github.com/kfet/fir/pkg/slashcmd"
	tuicomp "github.com/kfet/fir/pkg/tui/components"
	"github.com/kfet/fir/pkg/update"
	"github.com/kfet/pinoauth"
	"github.com/kfet/tui"
	"golang.org/x/term"
)

// version is set via SetVersion before Run. It is read from the TUI render
// goroutine, so it is stored atomically.
var version atomic.Pointer[string]

// SetVersion sets the version string shown by /session.
func SetVersion(v string) { version.Store(&v) }

// binaryVersion returns the version string set via SetVersion ("dev" if unset).
func binaryVersion() string {
	if v := version.Load(); v != nil {
		return *v
	}
	return "dev"
}

// InteractiveMode manages the interactive TUI session.
type InteractiveMode struct {
	// Core dependencies
	session     *session.AgentSession
	keybindings *tui.KeybindingsManager
	settings    *config.SettingsManager
	agentDir    string

	// TUI
	ui              *tui.TUI
	editor          *components.CustomEditor
	editorContainer *tui.Container // holds editor or selector overlay

	// State
	messageContainer       *tui.Container
	activityContainer      *tui.Container // spinners: "Inferring...", "Compacting..."
	commandStatusContainer *tui.Container // transient command result messages
	planContainer          *tui.Container // plan visualization
	planComponent          *components.PlanComponent
	planHidden             bool           // true = plan widget collapsed (footer still shows progress)
	planInContainer        bool           // true = planComponent is currently a child of planContainer
	sessionContainer       *tui.Container // session-info overlay
	sessionComponent       *components.OverlayComponent
	sessionHidden          bool           // true = session overlay collapsed
	sessionInContainer     bool           // true = sessionComponent is currently a child of sessionContainer
	helpContainer          *tui.Container // help overlay
	helpComponent          *components.OverlayComponent
	helpHidden             bool           // true = help overlay collapsed
	helpInContainer        bool           // true = helpComponent is currently a child of helpContainer
	mcpContainer           *tui.Container // mcp-info overlay
	mcpComponent           *components.OverlayComponent
	mcpHidden              bool // true = mcp overlay collapsed
	mcpInContainer         bool // true = mcpComponent is currently a child of mcpContainer
	footerComponent        *components.FooterComponent
	footerDataProvider     *FooterDataProvider
	markdownTheme          tuicomp.MarkdownTheme
	// pendingPreemptiveUserMsgs counts user messages that have been added to
	// the chat display preemptively (before the agent loop fires
	// EventMessageStart). When onMessageStart sees a user message and this
	// counter is > 0, it skips rendering to avoid a duplicate. Using an
	// atomic avoids a data race: AddUserMessage is called from the UI input
	// goroutine while onMessageStart is called from the agent goroutine.
	pendingPreemptiveUserMsgs atomic.Int32

	// Streaming state
	streamingComponent *components.AssistantMessageComponent
	pendingTools       map[string]*components.ToolExecutionComponent
	toolOutputExpanded bool

	// Dismissable aside cards. asideCardsTurn tracks aside cards created
	// during the in-flight turn (cleared when the turn ends) and drives the
	// first-Escape "clear card" behaviour; asideCardsAll tracks every aside
	// card in the session and drives the dedicated dismiss key.
	asideMu        sync.Mutex
	asideCardsTurn []*components.ToolExecutionComponent
	asideCardsAll  []*components.ToolExecutionComponent

	// Bash execution state
	bashComponent atomic.Pointer[components.BashExecutionComponent]

	// localAuthURL, when set, is the loopback authorize URL a provider
	// reported for the login in flight; OnAuth opens it locally and shows
	// the provider's manual URL. Consumed (cleared) by OnAuth.
	localAuthURL atomic.Pointer[string]

	// Flags
	running         bool
	shutdownRequest bool
	hideThinking    bool
	autoCompactMode string // "off", "client", "server"
	isBashMode      atomic.Bool
	initialPrompt   string // stored from InteractiveModeOptions for use in Run()

	// Theme
	themeSearchDirs []string

	// Reexec state (set by /reexec, checked after Run returns)
	reexecBinary   string
	reexecArgs     []string
	lastEscapeTime time.Time

	// Self-update seams. Nil means "use the real thing"; tests override them
	// to exercise /update without touching the network or the binary.
	fetchLatestRelease func(context.Context) (*update.Release, error)
	selfUpdate         func(context.Context, *update.Release) (string, error)

	// reexecSidecar is the full sidecar read during Init(); consumed by
	// restoreReexecSidecar in Run().  ReexecExtData() exposes the extension
	// data portion so app.go can pass it to EmitSessionStart.
	reexecSidecar *store.ReexecSidecar

	// Loading animation
	loadingAnimation *tuicomp.Loader

	// Cancellation
	ctx    context.Context
	cancel context.CancelFunc

	// Compaction cancellation
	compactCancel atomic.Pointer[context.CancelFunc]

	// Event subscription
	unsubscribe func()

	// Extproc extension setup (optional)
	extSetup *extension.SetupResult

	// beforeExtensionReload runs immediately before extSetup.Reload during /reload.
	// Used by callers to refresh extension-specific configuration (like allowlists)
	// from settings that were just reloaded by session.Reload().
	beforeExtensionReload func() error

	// updateCh receives a single available-release version string (or "")
	// when the background version check completes. Shown in the TUI at
	// startup and, persistently, in the footer.
	updateCh <-chan update.Notice

	// updateVersion holds the newer release version once the background check
	// reports one. Read by getFooterData on every render, written by the
	// update-notice watcher goroutine — hence atomic.
	updateVersion atomic.Pointer[string]
	// updateInstalled is true when updateVersion is already on disk and only
	// a restart is needed.
	updateInstalled atomic.Bool

	// clipboardReader reads an image from the system clipboard.
	// Defaults to clipboard.ReadClipboardImage; can be replaced in tests.
	clipboardReader func() *clipboard.ClipboardImage

	// mcpStatus returns MCP server status for /session display (optional).
	mcpStatus func() []mcp.ServerStatus
	// mcpDetails returns detailed MCP server info for /mcp display (optional).
	mcpDetails func() []mcp.ServerDetail
	// mcpReload reloads MCP server configs (optional).
	mcpReload func() error
	// mcpLogin runs the OAuth login flow for one MCP server (optional).
	mcpLogin func(ctx context.Context, server string, cb pinoauth.LoginCallbacks) error
	// mcpLogout removes stored credentials for one MCP server (optional).
	mcpLogout func(server string) error

	resumeToken string
	resume      *osc7577.Reporter
	status      *osc7501.Reporter
	userQuit    atomic.Bool
}

// InteractiveModeOptions configures the interactive mode.
type InteractiveModeOptions struct {
	// InitialPrompt is sent as the first message if non-empty.
	InitialPrompt string
	// ThemeName is "dark", "light", or a custom theme path.
	ThemeName string
	// ThemeSearchDirs are directories to search for custom theme JSON files.
	ThemeSearchDirs []string
	// AgentDir is the global config/session root. Defaults to FIR_AGENT_DIR,
	// then session.DefaultAgentDir().
	AgentDir string
	// MCPStatus returns MCP server status for /session display (optional).
	MCPStatus func() []mcp.ServerStatus
	// MCPDetails returns detailed MCP server info for /mcp display (optional).
	MCPDetails func() []mcp.ServerDetail
	// MCPReload reloads MCP server configs from disk (optional).
	MCPReload func() error
	// MCPLogin runs the OAuth login flow for one MCP server (optional).
	MCPLogin func(ctx context.Context, server string, cb pinoauth.LoginCallbacks) error
	// MCPLogout removes stored credentials for one MCP server (optional).
	MCPLogout func(server string) error
	// ResumeToken is the OSC7577_TOKEN taken from the environment; empty
	// disables resume reports.
	ResumeToken string
}

// NewInteractiveMode creates a new interactive mode.
func NewInteractiveMode(
	asession *session.AgentSession,
	keybindings *tui.KeybindingsManager,
	settings *config.SettingsManager,
	opts InteractiveModeOptions,
) *InteractiveMode {
	ctx, cancel := context.WithCancel(context.Background())

	// Initialize theme
	_ = itheme.InitTheme(opts.ThemeName, opts.ThemeSearchDirs)

	agentDir := opts.AgentDir
	if agentDir == "" {
		agentDir = os.Getenv("FIR_AGENT_DIR")
	}
	if agentDir == "" {
		agentDir = session.DefaultAgentDir()
	}

	cwd, _ := os.Getwd()

	autoCompactMode := "client"
	if settings != nil {
		if !settings.GetCompactionEnabled() {
			autoCompactMode = "off"
		}
		if sc := settings.GetServerCompaction(); sc != nil && sc.Enabled != nil && *sc.Enabled {
			autoCompactMode = "server"
		}
	}

	m := &InteractiveMode{
		session:            asession,
		keybindings:        keybindings,
		settings:           settings,
		agentDir:           agentDir,
		autoCompactMode:    autoCompactMode,
		footerDataProvider: NewFooterDataProvider(cwd),
		ctx:                ctx,
		cancel:             cancel,
		themeSearchDirs:    opts.ThemeSearchDirs,
		clipboardReader:    clipboard.ReadClipboardImage,
		initialPrompt:      opts.InitialPrompt,
		mcpStatus:          opts.MCPStatus,
		mcpDetails:         opts.MCPDetails,
		mcpReload:          opts.MCPReload,
		mcpLogin:           opts.MCPLogin,
		mcpLogout:          opts.MCPLogout,
		resumeToken:        opts.ResumeToken,
	}

	m.markdownTheme = itheme.GetMarkdownTheme()

	return m
}

// SetExtensionSetup stores the extension setup so that /reload can
// restart external process extensions.
func (m *InteractiveMode) SetExtensionSetup(setup *extension.SetupResult) {
	m.extSetup = setup
	if setup != nil && setup.Manager != nil {
		// Wire UI callbacks so extensions can set footer status and
		// show notifications.
		setup.Manager.SetNotifyFn(func(level, message string) {
			switch level {
			case "error", "warning":
				m.showWarning(message)
			default:
				m.showMessage(message)
			}
		})
		setup.Manager.SetSetStatusFn(func(name, status string) {
			if m.footerDataProvider != nil {
				m.footerDataProvider.SetExtensionStatus(name, status)
				if m.ui != nil {
					m.ui.RequestRender(false)
				}
			}
		})
	}
	if setup != nil && setup.Bridge != nil {
		// Register the session-restart callback used by the
		// self_handoff extension. The bridge has already taken the
		// queued messages and aborted the in-flight stream; we wait for
		// idle, clear UI state, start a new session, and submit the
		// handoff prompt as the first message of the fresh context, with
		// the carried queue after it.
		bridge := setup.Bridge
		bridge.SetRestartFn(func() { m.handleHandoff(bridge) })
	}

	// Refresh autocomplete so extension commands appear.
	m.setupAutocomplete()
}

// SetBeforeExtensionReload installs a hook executed during /reload after
func (m *InteractiveMode) SetBeforeExtensionReload(fn func() error) {
	m.beforeExtensionReload = fn
}

// NotifyExtensionFailures shows UI feedback for extensions that failed to
// start. Auth-provider extensions get a prominent warning; other extensions
// get a subtle muted message so the user knows without being interrupted.
func (m *InteractiveMode) NotifyExtensionFailures(failures []extension.StartFailure) {
	if len(failures) == 0 {
		return
	}
	for _, f := range failures {
		if f.IsAuth {
			m.showWarning(fmt.Sprintf("Auth extension %q failed to start: %v", f.Name, f.Err))
		} else {
			m.showMessage(fmt.Sprintf("Extension %q failed to start: %v", f.Name, f.Err))
		}
	}
}

// ConsumeMCPServerEvents drains MCP server lifecycle events from ch and
// surfaces them as collapsed TUI notices (see coalesceMCPServerEvents). The goroutine exits when the mode context is
// cancelled. Because ch is buffered by the Manager, events emitted before this
// consumer attaches — notably the initial "connecting" event fired while
// session.Setup dials the servers, before this mode exists — are not lost.
// Safe to call once during startup with the Manager's ServerEvents channel.
func (m *InteractiveMode) ConsumeMCPServerEvents(ch <-chan mcp.ServerEvent) {
	if ch == nil {
		return
	}
	go coalesceMCPServerEvents(m.ctx, ch, mcpNoticeQuietPeriod, m.flushMCPNotice)
}

// mcpNoticeQuietPeriod is how long the consumer waits for the event stream to
// go quiet before it prints one summary line.
const mcpNoticeQuietPeriod = 750 * time.Millisecond

// mcpServerState is the last known state of one MCP server, plus how many
// times it reconnected in this session.
type mcpServerState struct {
	seen       bool
	kind       mcp.ServerEventKind
	err        error
	login      *mcp.PendingLogin
	reconnects int
}

// coalesceMCPServerEvents collects lifecycle events and prints ONE line per
// quiet period instead of one line per event. A connecting→connected pair
// collapses into "connected", and a flapping server reports a reconnect count
// instead of a new pair of lines each cycle.
func coalesceMCPServerEvents(ctx context.Context, ch <-chan mcp.ServerEvent, quiet time.Duration, flush func([]string, map[string]*mcpServerState)) {
	var (
		order   []string
		pending = map[string]bool{} // names already in order since last flush
		states  = map[string]*mcpServerState{}
		timer   *time.Timer
		timerCh <-chan time.Time
	)
	for {
		select {
		case <-ctx.Done():
			if timer != nil {
				timer.Stop()
			}
			return
		case ev := <-ch:
			st, ok := states[ev.Name]
			if !ok {
				st = &mcpServerState{}
				states[ev.Name] = st
			}
			// Re-queue the server for every flush window it has events in,
			// so a later transition (e.g. connecting -> connected after an
			// earlier flush) is reported instead of silently swallowed.
			if !pending[ev.Name] {
				pending[ev.Name] = true
				order = append(order, ev.Name)
			}
			// A second connect, after an earlier one, is a reconnect.
			if ev.Kind == mcp.ServerConnecting && st.seen {
				st.reconnects++
			}
			st.seen = true
			st.kind = ev.Kind
			st.err = ev.Err
			st.login = ev.Login
			if timer == nil {
				timer = time.NewTimer(quiet)
			} else {
				if !timer.Stop() {
					select {
					case <-timer.C:
					default:
					}
				}
				timer.Reset(quiet)
			}
			timerCh = timer.C
		case <-timerCh:
			timerCh = nil
			flush(order, states)
			order = order[:0]
			clear(pending)
		}
	}
}

// flushMCPNotice prints one muted summary line for all servers seen since the
// last flush, and one warning line per server that is in an error state.
func (m *InteractiveMode) flushMCPNotice(order []string, states map[string]*mcpServerState) {
	summary, warnings := buildMCPNotice(order, states)
	for _, w := range warnings {
		m.showWarning(w)
	}
	if summary != "" {
		m.showMessage(summary)
	}
}

// buildMCPNotice renders the collapsed notice text. It is pure, so the
// collapsing rules are testable without a TUI.
func buildMCPNotice(order []string, states map[string]*mcpServerState) (summary string, warnings []string) {
	var good []string
	for _, name := range order {
		st := states[name]
		if st == nil {
			continue
		}
		if st.err != nil {
			warnings = append(warnings, fmt.Sprintf("MCP server %q %s: %v", name, mcpStateWord(st.kind), st.err))
			continue
		}
		if st.kind == mcp.ServerLoginPending && st.login != nil {
			w := fmt.Sprintf("MCP server %q needs a new login: open %s", name, st.login.URL)
			if st.login.UserCode != "" {
				w += " and enter code " + st.login.UserCode
			}
			warnings = append(warnings, w)
			continue
		}
		good = append(good, name+mcpSuffix(st))
	}
	if len(good) > 0 {
		summary = "MCP: " + strings.Join(good, ", ")
	}
	return summary, warnings
}

// mcpSuffix describes a server's state compactly, e.g. "atlassian (reconnected
// 4×)". A plain connected server gets no suffix.
func mcpSuffix(st *mcpServerState) string {
	word := mcpStateWord(st.kind)
	if st.kind == mcp.ServerReady && st.reconnects > 0 {
		return fmt.Sprintf(" (reconnected %d×)", st.reconnects)
	}
	if st.kind == mcp.ServerReady {
		return ""
	}
	return " (" + word + ")"
}

// mcpStateWord maps an event kind to a human word.
func mcpStateWord(k mcp.ServerEventKind) string {
	switch k {
	case mcp.ServerReady:
		return "connected"
	case mcp.ServerConnecting:
		return "connecting"
	case mcp.ServerDisconnected:
		return "disconnected"
	case mcp.ServerLoginPending:
		return "login pending"
	}
	return "unknown"
}

// SetUpdateChannel supplies a channel that delivers a single version string
// (the newer release available, or "") once the background version check
// completes.  When it is non-empty the TUI shows a one-shot notice in the
// message area and a persistent indicator in the footer.
func (m *InteractiveMode) SetUpdateChannel(ch <-chan string) {
	nc := make(chan update.Notice, 1)
	m.updateCh = nc
	go func() { nc <- update.Notice{Version: <-ch} }()
}

// SetUpdateNotices is SetUpdateChannel for a check that can also report an
// installed update (see update.Notice).
func (m *InteractiveMode) SetUpdateNotices(ch <-chan update.Notice) {
	m.updateCh = ch
}

// UpdateVersion returns the newer release version reported by the background
// version check, or "" when the running binary is current (or the check has
// not completed / is disabled). Safe to call from any goroutine.
func (m *InteractiveMode) UpdateVersion() string {
	if v := m.updateVersion.Load(); v != nil {
		return *v
	}
	return ""
}

// UpdateInstalled reports whether UpdateVersion is already installed and
// only a restart is needed.
func (m *InteractiveMode) UpdateInstalled() bool { return m.updateInstalled.Load() }

// startUpdateNoticeWatcher spawns a goroutine that waits for the version
// check result on m.updateCh and shows a notice if available. The goroutine
// exits silently when the mode context is cancelled.
func (m *InteractiveMode) startUpdateNoticeWatcher() {
	go func() {
		select {
		case <-m.ctx.Done():
			return
		case n := <-m.updateCh:
			if version := n.Version; version != "" {
				// Store before showing: showMessage triggers the render that
				// reads updateVersion for the footer, so the badge and the
				// one-shot notice land in the same frame.
				m.updateVersion.Store(&version)
				if n.Installed {
					m.updateInstalled.Store(true)
				}
				m.showMessage(n.Text())
			}
		}
	}()
}

// Init initializes the TUI and components.
func (m *InteractiveMode) Init() error {
	firlog.Debug("interactive: initializing TUI")
	// Create terminal and TUI
	term := tui.NewProcessTerminal()
	m.ui = tui.NewTUI(term, false)
	m.setupResume()
	m.setupStatus()

	// Create header with keybinding hints
	t := itheme.GetTheme()
	hints := t.Fg("dim", fmt.Sprintf(
		"  %s submit  %s new line  %s interrupt  /help for commands",
		components.EditorKey(tuicomp.ActSubmit),
		components.EditorKey(tuicomp.ActNewLine),
		components.EditorKey(tuicomp.ActSelectCancel),
	))
	headerText := tuicomp.NewText(hints, 0, 0, nil)
	m.ui.AddChild(headerText)
	m.ui.AddChild(tuicomp.NewSpacer(1))

	// Create message container
	m.messageContainer = &tui.Container{}
	m.ui.AddChild(m.messageContainer)

	// Create activity container (for spinners: "Inferring...", "Compacting...")
	m.activityContainer = &tui.Container{}
	m.ui.AddChild(m.activityContainer)

	// Create command status container (for transient command result messages)
	m.commandStatusContainer = &tui.Container{}
	m.ui.AddChild(m.commandStatusContainer)

	// Create plan container (shows plan entries above the editor)
	m.planContainer = &tui.Container{}
	m.planHidden = true // start collapsed; Ctrl+R or /plan to expand
	m.ui.AddChild(m.planContainer)

	// Create session-info container (collapsible overlay above the editor)
	m.sessionContainer = &tui.Container{}
	m.sessionHidden = true // start collapsed; /session or Ctrl+S to expand
	m.ui.AddChild(m.sessionContainer)

	// Create help container (collapsible overlay above the editor)
	m.helpContainer = &tui.Container{}
	m.helpHidden = true // start collapsed; /help to expand
	m.ui.AddChild(m.helpContainer)

	// Create MCP container (collapsible overlay above the editor)
	m.mcpContainer = &tui.Container{}
	m.mcpHidden = true // start collapsed; /mcp to expand
	m.ui.AddChild(m.mcpContainer)

	// Create editor container (holds editor or selector overlays)
	m.editorContainer = &tui.Container{}
	editorTheme := itheme.GetEditorTheme()
	m.editor = components.NewCustomEditor(m.ui, editorTheme, m.keybindings)
	m.editor.Prompt = "⟩ "
	m.setupEditorHandlers()
	m.editorContainer.AddChild(m.editor)
	m.ui.AddChild(m.editorContainer)

	// Create footer (below the input box)
	m.footerComponent = components.NewFooterComponent(func() components.FooterData {
		return m.getFooterData()
	})
	m.ui.AddChild(m.footerComponent)

	// Focus the editor so it receives keyboard input
	m.ui.SetFocus(m.editor)

	// Set up autocomplete with slash commands
	m.setupAutocomplete()

	// Subscribe to agent events
	m.subscribeToAgent()

	// Render existing session history (e.g. when --continue or --resume loads
	// a previous session). This must come after subscribeToAgent so that any
	// events emitted later are also handled.
	if m.session != nil {
		if state := m.session.State(); len(state.Messages) > 0 {
			m.rebuildChatFromMessages()
		}
	}

	// Show loaded resources and any diagnostics at startup
	m.showLoadedResources()

	// When a version check channel is available, show the update notice in the
	// TUI as soon as the background check completes.  The goroutine exits early
	// if the mode's context is cancelled (user quits before check finishes).
	if m.updateCh != nil {
		m.startUpdateNoticeWatcher()
	}

	// Pre-read the reexec sidecar so that extension data is available to
	// EmitSessionStart (called by the caller after Init returns).  The full
	// sidecar restore (queued messages, editor text) still happens inside Run().
	m.preloadReexecSidecar()

	return nil
}

// showLoadedResources displays skill diagnostics (parse errors, load warnings)
// in the chat area.
func (m *InteractiveMode) showLoadedResources() {
	if m.session == nil {
		return
	}
	t := itheme.GetTheme()

	// Show skill diagnostics. Skip the routine name-collision noise
	// (duplicate-name, override-conflict) — those are expected when the
	// same skill exists in both a global and a local source, and the
	// loader picks one deterministically. Only surface real issues
	// (parse errors and anything else unexpected).
	_, skillDiags := m.session.ResourceLoader().GetSkills()
	filtered := skillDiags[:0:0]
	for _, d := range skillDiags {
		if d.Type == "duplicate-name" || d.Type == "override-conflict" {
			continue
		}
		filtered = append(filtered, d)
	}

	if len(filtered) > 0 {
		lines := formatDiagnostics(t, "Skill issues", filtered)
		m.messageContainer.AddChild(tuicomp.NewText(lines, 0, 0, nil))
		m.messageContainer.AddChild(tuicomp.NewSpacer(1))
	}
}

// formatDiagnostics formats resource diagnostics for display.
func formatDiagnostics(t *itheme.Theme, header string, diags []resources.ResourceDiagnostic) string {
	var lines []string
	lines = append(lines, t.Fg("warning", "["+header+"]"))

	// Group collision diagnostics by name
	type collisionGroup struct {
		name   string
		winner string
		losers []string
	}
	groups := make(map[string]*collisionGroup)
	var otherDiags []resources.ResourceDiagnostic

	for _, d := range diags {
		if d.Type == "collision" && d.Collision != nil {
			g, ok := groups[d.Collision.Name]
			if !ok {
				g = &collisionGroup{
					name:   d.Collision.Name,
					winner: d.Collision.WinnerPath,
				}
				groups[d.Collision.Name] = g
			}
			g.losers = append(g.losers, d.Collision.LoserPath)
		} else {
			otherDiags = append(otherDiags, d)
		}
	}

	groupNames := make([]string, 0, len(groups))
	for name := range groups {
		groupNames = append(groupNames, name)
	}
	sort.Strings(groupNames)
	for _, name := range groupNames {
		g := groups[name]
		lines = append(lines, t.Fg("warning", fmt.Sprintf("  \"%s\" collision:", g.name)))
		lines = append(lines, t.Fg("dim", fmt.Sprintf("    %s %s", t.Fg("success", "✓"), g.winner)))
		for _, loser := range g.losers {
			lines = append(lines, t.Fg("dim", fmt.Sprintf("    %s %s (skipped)", t.Fg("warning", "✗"), loser)))
		}
	}

	for _, d := range otherDiags {
		color := "warning"
		if d.Type == "error" {
			color = "error"
		}
		if d.Path != "" {
			lines = append(lines, t.Fg(color, fmt.Sprintf("  %s", d.Path)))
			lines = append(lines, t.Fg(color, fmt.Sprintf("    %s", d.Message)))
		} else {
			lines = append(lines, t.Fg(color, fmt.Sprintf("  %s", d.Message)))
		}
	}

	return strings.Join(lines, "\n")
}

// Run starts the main event loop.
func (m *InteractiveMode) Run() error {
	m.running = true

	// SIGINT, SIGTERM and SIGHUP all mean "exit cleanly": shutdown runs, so
	// session_shutdown fires and extensions record the session as ended.
	// SIGHUP is the signal a PTY host (fir pty, tmux, ssh) sends when the
	// terminal goes away. It must NEVER trigger a re-exec: an old
	// SIGHUP->reexec handler orphaned MCP/extension trees on every hangup
	// (see pkg/session/reexec). Clean exit only.
	// Note: in raw mode Ctrl+C is handled as input (\x03), not as SIGINT.
	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	// A terminal that closed during a /reexec sent its SIGHUP to the old
	// process image. This one gets no signal, so it must look.
	if terminalGone(int(os.Stdin.Fd())) {
		firlog.Warn("terminal is gone; exiting")
		m.running = false
		m.Shutdown()
		return nil
	}
	go m.watchSignals(sigCh, os.Exit, signalExitGrace)

	// Restore sidecar state from a previous reexec (queued messages, editor text).
	m.restoreReexecSidecar()

	// Start TUI (sets up terminal input/resize handlers). This must happen
	// before the initial prompt is dispatched: slash commands render into
	// TUI containers or open selectors, both of which need a live render
	// loop. Start() is non-blocking.
	m.ui.Start()

	// Send initial prompt if provided
	if m.initialPrompt != "" {
		m.DispatchInitialPrompt(m.initialPrompt)
	}

	// Main loop: wait for shutdown
	<-m.ctx.Done()

	m.shutdown()
	return nil
}

// terminalGone reports whether fd is a terminal that has hung up.
func terminalGone(fd int) bool {
	_, err := term.GetState(fd)
	return errors.Is(err, syscall.EIO) || errors.Is(err, syscall.ENXIO)
}

// signalExitGrace bounds a signal-driven shutdown. After a hangup the tty is
// often gone and teardown can block on it; fir must still exit.
const signalExitGrace = 5 * time.Second

// watchSignals starts a clean shutdown on the first signal. A clean exit ends
// the process before grace runs out, so exit is only reached when a second
// signal arrives or shutdown hangs; it then exits at once with status 1.
func (m *InteractiveMode) watchSignals(sigCh chan os.Signal, exit func(int), grace time.Duration) {
	defer signal.Stop(sigCh)
	select {
	case <-sigCh:
	case <-m.ctx.Done():
		return
	}
	m.Shutdown()
	select {
	case <-sigCh:
	case <-time.After(grace):
	}
	exit(1)
}

// Shutdown cleanly stops the interactive mode.
func (m *InteractiveMode) Shutdown() {
	m.cancel()
}

func (m *InteractiveMode) shutdown() {
	if !m.running {
		return
	}
	m.running = false

	if m.unsubscribe != nil {
		m.unsubscribe()
		m.unsubscribe = nil
	}

	if m.footerDataProvider != nil {
		m.footerDataProvider.Dispose()
	}

	if m.ui != nil {
		m.ui.Stop()
	}
	if m.userQuit.Load() {
		m.resume.Clear()
	}
	// The terminal is still ours after ui.Stop, so the clear reaches it.
	m.status.Close()
}

// Send pushes a message into the running UI event loop. Safe to call from any
// goroutine. For InteractiveMode the message is currently used only to trigger
// a re-render; callers that need typed dispatch should use the concrete type.
func (m *InteractiveMode) Send(_ any) {
	if m.ui != nil {
		m.ui.RequestRender(false)
	}
}

// Cleanup releases TUI resources and subscriptions. Always call after Run
// returns. It is safe to call multiple times.
func (m *InteractiveMode) Cleanup() {
	m.shutdown()

	// Restore stdin to blocking mode.  Go's runtime sets stdin to
	// O_NONBLOCK for its internal I/O poller, and in some scenarios
	// (notably after syscall.Exec from /reexec) the runtime's own
	// cleanup on exit fails to restore blocking mode.  This leaves
	// the parent shell's stdin non-blocking, which causes it to
	// read EAGAIN, interpret it as EOF, and exit — closing the
	// terminal.  Explicitly clearing the flag here is harmless when
	// unnecessary and prevents the shell from dying.
	restoreStdinBlocking()
}

// Compile-time assertion: InteractiveMode must satisfy tui.UI.
var _ tui.UI = (*InteractiveMode)(nil)

// ============================================================================
// Editor handlers
// ============================================================================

func (m *InteractiveMode) setupEditorHandlers() {
	// Submit handler
	m.editor.OnSubmit = func(text string) {
		text = strings.TrimSpace(text)
		if text == "" {
			return
		}

		// Clear any lingering command status (e.g. from /queue, /session, etc.)
		if m.commandStatusContainer != nil {
			m.commandStatusContainer.Clear()
			if m.ui != nil {
				m.ui.RequestRender(false)
			}
		}

		// Handle slash commands — known builtins are dispatched locally;
		// everything else (skill commands) falls through to session.Prompt
		// which expands them.
		if strings.HasPrefix(text, "/") && m.isBuiltinSlashCommand(text) {
			m.editor.AddToHistory(text)
			m.editor.SetText("")
			m.handleSlashCommand(text)
			return
		}

		// Handle extension slash commands — dispatched to the owning extension.
		if strings.HasPrefix(text, "/") && m.isExtensionSlashCommand(text) {
			m.editor.AddToHistory(text)
			m.editor.SetText("")
			go m.handleExtensionSlashCommand(text)
			return
		}

		// Handle bash command (! for normal, !! for excluded from context)
		if strings.HasPrefix(strings.TrimSpace(text), "!") {
			trimmed := strings.TrimSpace(text)
			isExcluded := strings.HasPrefix(trimmed, "!!")
			var cmd string
			if isExcluded {
				cmd = strings.TrimSpace(trimmed[2:])
			} else {
				cmd = strings.TrimSpace(trimmed[1:])
			}
			if cmd != "" {
				if m.session != nil && m.session.IsBashRunning() {
					m.showWarning("A bash command is already running. Press Esc to cancel it first.")
					m.editor.SetText(text)
					return
				}
				m.editor.AddToHistory(text)
				m.editor.SetText("")
				go m.handleBashCommand(cmd, isExcluded)
				return
			}
		}

		// Add to history and clear
		m.editor.AddToHistory(text)
		m.editor.SetText("")

		// A message typed while a turn runs gets a quick reply from a
		// branch of the session, which judges whether to steer the turn.
		if m.session != nil && m.session.IsStreaming() && !strings.HasPrefix(text, "/") {
			m.addUserMessageToChat(text)
			m.ui.RequestRender(false)
			go m.quickReply(text)
			return
		}

		// Show the user message in the chat immediately so there is no
		// perceived latency between pressing Enter and seeing the message.
		m.AddUserMessage(text)

		// Send message
		if m.session != nil {
			go func() {
				if err := m.session.Prompt(text); err != nil {
					m.showWarning(fmt.Sprintf("Failed to send message: %v", err))
				}
			}()
		}
	}

	// Escape handler with double-escape support
	m.editor.OnEscape = func() {
		// If compaction is in progress, cancel it
		compactCancel := m.compactCancel.Load()
		if compactCancel != nil {
			(*compactCancel)()
			return
		}

		// First Escape clears a completed aside card from the active turn
		// (its bulky response collapses to one line) instead of aborting the
		// turn. Press Escape again — once no dismissable card remains — to
		// interrupt streaming as usual.
		if m.dismissLatestAside(true) {
			return
		}

		// If streaming, interrupt/abort
		if m.session != nil && m.session.IsStreaming() {
			m.session.Abort()
			return
		}

		// If bash is running, abort it
		if m.session != nil && m.session.IsBashRunning() {
			m.session.AbortBash()
			return
		}

		// If in bash mode, exit bash mode
		inBash := m.isBashMode.Load()
		if inBash {
			m.editor.SetText("")
			m.isBashMode.Store(false)
			m.updateEditorBorderColor()
			return
		}

		// Clear command status on Escape (dismiss stale messages)
		m.commandStatusContainer.Clear()
		if m.ui != nil {
			m.ui.RequestRender(false)
		}

		// Double-escape with empty editor
		if strings.TrimSpace(m.editor.GetText()) == "" {
			now := time.Now()
			if now.Sub(m.lastEscapeTime) < 500*time.Millisecond {
				m.showTreeSelector()
				m.lastEscapeTime = time.Time{}
			} else {
				m.lastEscapeTime = now
			}
		}
	}

	// Ctrl+D handler
	m.editor.OnCtrlD = func() {
		m.quit()
	}

	// Register app action handlers
	m.editor.OnAction(tui.ActionSelectModel, func() {
		m.showModelSelector("")
	})
	m.editor.OnAction(tui.ActionSelectThinking, func() {
		m.showThinkingSelector()
	})
	m.editor.OnAction(tui.ActionExpandTools, func() {
		m.toggleToolOutputExpansion()
	})
	m.editor.OnAction(tui.ActionToggleThinking, func() {
		m.toggleThinkingBlockVisibility()
	})
	m.editor.OnAction(tui.ActionCycleThinkingLevel, func() {
		m.cycleThinkingLevel()
	})
	m.editor.OnAction(tui.ActionCycleModelForward, func() {
		m.cycleModel("forward")
	})
	m.editor.OnAction(tui.ActionCycleModelBackward, func() {
		m.cycleModel("backward")
	})
	m.editor.OnAction(tui.ActionNewSession, func() {
		go m.handleClearCommand("", "")
	})
	m.editor.OnAction(tui.ActionTree, func() {
		m.showTreeSelector()
	})
	m.editor.OnAction(tui.ActionResume, func() {
		m.showSessionSelector()
	})
	m.editor.OnAction(tui.ActionTogglePlan, func() {
		m.togglePlanVisibility()
	})
	m.editor.OnAction(tui.ActionShowSession, func() {
		m.handleSessionCommand()
	})
	m.editor.OnAction(tui.ActionDismiss, func() {
		// Dedicated "clear" key (Ctrl+L): a safe alternative to Escape that
		// never aborts the running turn. It clears, in order, every kind of
		// transient surface clutter: aside response cards, lingering command
		// status / warning messages, and extension/notification statuses in
		// the footer.
		m.clearTransientSurfaces()
	})
	m.editor.OnAction(tui.ActionClear, func() {
		m.handleCtrlC()
	})
	m.editor.OnAction(tui.ActionSuspend, func() {
		m.handleCtrlZ()
	})
	m.editor.OnAction(tui.ActionExternalEditor, func() {
		m.handleExternalEditor()
	})

	// Clipboard image paste (Ctrl+V inserts the image path into editor)
	m.editor.OnPasteImage = func() {
		go m.handleClipboardImagePaste()
	}
	m.editor.OnAction(tui.ActionFollowUp, func() {
		text := strings.TrimSpace(m.editor.GetText())
		if text == "" {
			return
		}
		m.editor.AddToHistory(text)
		m.editor.SetText("")
		// Show the user message in the chat immediately so there is no
		// perceived latency between pressing Alt+Enter and seeing the message.
		m.AddUserMessage(text)
		if m.session != nil {
			go func() {
				_ = m.session.Prompt(text, &session.PromptOptions{StreamingBehavior: "followUp"})
			}()
		}
	})
	m.editor.OnAction(tui.ActionDequeue, func() {
		m.handleDequeue()
	})

	// Track bash mode on text change
	m.editor.OnChange = func(text string) {
		inBashMode := strings.HasPrefix(strings.TrimLeft(text, " \t"), "!")
		wasBashMode := m.isBashMode.Swap(inBashMode)
		changed := wasBashMode != inBashMode
		if changed {
			m.updateEditorBorderColor()
		}
	}
}

// ============================================================================
// Autocomplete setup
// ============================================================================

func (m *InteractiveMode) setupAutocomplete() {
	// Build slash command list from builtins
	var commands []SlashCommand
	reexecBin := "(current binary)"
	if bin, err := os.Executable(); err == nil {
		if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(bin, home+"/") {
			bin = "~/" + bin[len(home)+1:]
		}
		reexecBin = bin
	}
	for _, cmd := range slashcmd.ForMode(slashcmd.TUI) {
		desc := cmd.FullDescription(slashcmd.TUI)
		if cmd.Name == "reexec" {
			desc = fmt.Sprintf("Re-exec into %s (or a specified binary), preserving the session", reexecBin)
		}
		commands = append(commands, SlashCommand{
			Name:        cmd.Name,
			Description: desc,
		})
	}

	// Add skill commands from the resource loader
	if m.session != nil {
		rl := m.session.ResourceLoader()
		if rl != nil {
			if m.settings == nil || m.settings.GetEnableSkillCommands() {
				if skills, _ := rl.GetSkills(); len(skills) > 0 {
					for _, skill := range skills {
						desc := skill.Description
						if origin := resources.DisplayOrigin(skill); origin != "" {
							desc = fmt.Sprintf("[%s] %s", origin, skill.Description)
						}
						commands = append(commands, SlashCommand{
							Name:        "skill:" + skill.Name,
							Description: desc,
						})
					}
				}
			}
		}
	}

	// Add extension commands
	if m.extSetup != nil && m.extSetup.Manager != nil {
		for _, ec := range m.extSetup.Manager.GetCommands() {
			commands = append(commands, SlashCommand{
				Name:        ec.Spec.Name,
				Description: ec.Spec.Description,
			})
		}
	}

	basePath, _ := os.Getwd()

	// Build argument completion specs for commands that accept parameters.
	argSpecs := map[string]*CommandArgSpec{
		"export": {Type: ArgCompleteFile},
		"reexec": {Type: ArgCompleteFile},
	}

	// /skills has subcommands: list, install; /skills install completes builtin skill names.
	// Loaded skill names are also added as top-level args so `/skills <name>` shows details.
	skillInstallSpec := &CommandArgSpec{Type: ArgCompleteStatic}
	builtinSkills := resources.LoadBuiltinSkills()
	for _, s := range builtinSkills.Skills {
		skillInstallSpec.Values = append(skillInstallSpec.Values, s.Name)
	}
	sort.Strings(skillInstallSpec.Values)
	skillsSpec := &CommandArgSpec{
		Type: ArgCompleteStatic,
		SubCommands: map[string]*CommandArgSpec{
			"list":    {Type: ArgCompleteNone},
			"install": skillInstallSpec,
		},
	}
	skillsSpec.Values = []string{"list", "install"}
	if m.session != nil {
		if rl := m.session.ResourceLoader(); rl != nil {
			if loaded, _ := rl.GetSkills(); len(loaded) > 0 {
				seen := map[string]bool{"list": true, "install": true}
				for _, s := range loaded {
					if !seen[s.Name] {
						skillsSpec.Values = append(skillsSpec.Values, s.Name)
						seen[s.Name] = true
					}
				}
			}
		}
	}
	sort.Strings(skillsSpec.Values)
	argSpecs["skills"] = skillsSpec

	// /mcp completes with server names for detailed inspection, and
	// `/mcp login|logout` complete with server names too.
	if m.mcpDetails != nil {
		argSpecs["mcp"] = mcpArgSpec(m.mcpDetails)
	}

	provider := NewCombinedAutocompleteProvider(commands, basePath, argSpecs)
	m.editor.SetAutocompleteProvider(provider)
}

// mcpArgSpec builds the argument completion spec for /mcp. The first argument
// completes to a server name (for `/mcp <name>` detail) or a subcommand, and
// `/mcp login|logout|reload` then complete their second argument with server
// names. `/mcp login` lists servers that need attention (error, disconnected)
// first, using live status at completion time.
func mcpArgSpec(details func() []mcp.ServerDetail) *CommandArgSpec {
	var names []string
	for _, d := range details() {
		names = append(names, d.Name)
	}
	sort.Strings(names)
	serverSpec := &CommandArgSpec{Type: ArgCompleteStatic, Values: names}
	loginSpec := &CommandArgSpec{
		Type:     ArgCompleteStatic,
		ValuesFn: func() []string { return mcpLoginOrder(details()) },
	}

	values := append(append([]string{}, names...), "reload", "login", "logout")
	sort.Strings(values)
	return &CommandArgSpec{
		Type:   ArgCompleteStatic,
		Values: values,
		SubCommands: map[string]*CommandArgSpec{
			"reload": serverSpec,
			"login":  loginSpec,
			"logout": serverSpec,
		},
	}
}

// mcpLoginOrder returns server names with servers known to be unusable
// (error — incl. needs auth / expired token — or disconnected) first, then
// connected, connecting and disabled ones; names sort within each group.
func mcpLoginOrder(details []mcp.ServerDetail) []string {
	ds := append([]mcp.ServerDetail{}, details...)
	broken := func(d mcp.ServerDetail) bool {
		switch d.Status {
		case "connected", "connecting", "disabled":
			return false
		}
		return true
	}
	sort.SliceStable(ds, func(i, j int) bool {
		if bi, bj := broken(ds[i]), broken(ds[j]); bi != bj {
			return bi
		}
		return ds[i].Name < ds[j].Name
	})
	names := make([]string, len(ds))
	for i, d := range ds {
		names[i] = d.Name
	}
	return names
}
