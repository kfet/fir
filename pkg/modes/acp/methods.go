package acp

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	acpsdk "github.com/coder/acp-go-sdk"
	"github.com/kfet/agent"
	"github.com/kfet/fir/pkg/ai"
	"github.com/kfet/fir/pkg/auth"
	"github.com/kfet/fir/pkg/config"
	"github.com/kfet/fir/pkg/extension"
	firlog "github.com/kfet/fir/pkg/log"
	"github.com/kfet/fir/pkg/mcp"
	"github.com/kfet/fir/pkg/models"
	firpkg "github.com/kfet/fir/pkg/pkg"
	"github.com/kfet/fir/pkg/sections"
	"github.com/kfet/fir/pkg/session"
	"github.com/kfet/fir/pkg/session/store"
)

// ============================================================================
// Agent interface implementation
// ============================================================================

func (pa *firAgent) Initialize(_ context.Context, params acpsdk.InitializeRequest) (acpsdk.InitializeResponse, error) {
	initStart := time.Now()
	firlog.Info("acp initialize: start")
	if ci := params.ClientInfo; ci != nil {
		firlog.Info("acp initialize: client", "name", ci.Name, "version", ci.Version)
	}

	pa.mu.Lock()
	pa.clientCaps = params.ClientCapabilities
	pa.mu.Unlock()

	// Build auth methods from the global agent dir config.
	t0 := time.Now()
	agentDir := resolveAgentDir()
	authStorage := auth.NewAuthStorage(filepath.Join(agentDir, "auth.json"))
	firlog.Info("acp initialize: auth storage created", "elapsed_ms", time.Since(t0).Milliseconds())

	t0 = time.Now()
	modelRegistry := models.NewModelRegistry(authStorage, filepath.Join(agentDir, "models.json"))
	firlog.Info("acp initialize: model registry created", "elapsed_ms", time.Since(t0).Milliseconds())

	t0 = time.Now()
	// Eagerly start auth-provider extensions so OAuth providers (like
	// anthropic, codex, copilot, …) are registered in the global oauth
	// registry before we enumerate AuthMethods. Without this the ACP
	// client would only see env-var methods.
	if !pa.options.NoExtensions {
		cwd, _ := os.Getwd()
		// Wire package-contributed and settings-provided extension paths so a
		// package-provided auth extension is discoverable in ACP mode, at
		// parity with the CLI/TUI path.
		//
		// DELIBERATE: this builds a SettingsManager + resolves package
		// resources against the process cwd, and each ACP session later
		// resolves again against its own per-session cwd (see createSession).
		// Initialize runs once, before any session exists, so it can only use
		// the process cwd to advertise AuthMethods; session-scoped resolution
		// must stay per-session because different sessions may arrive with
		// different cwds. Do NOT hoist this into a cached field shared across
		// sessions — that would bind every session to Initialize's cwd.
		authSettings := config.NewSettingsManager(cwd, agentDir)
		pkgExtFiles, _, _, perr := firpkg.New(agentDir, cwd, authSettings).ResolvePackageResources()
		if perr != nil {
			firlog.Warn("acp initialize: resolve package resources failed", "err", perr)
		}
		authSetup, aerr := extension.SetupAuthProviders(extension.AuthSetupOptions{
			ProjectDir:    cwd,
			Cwd:           cwd,
			Mode:          "acp",
			Version:       version,
			EnabledNames:  pa.options.EnabledExtensions,
			DisabledNames: pa.options.DisabledExtensions,
			ExtraSources:  extension.ResolveExtraSources(cwd, authSettings, pkgExtFiles),
		})
		if aerr != nil {
			firlog.Warn("acp initialize: auth extension setup failed", "err", aerr)
		}
		pa.mu.Lock()
		oldAuthExt := pa.authExtSetup
		pa.authExtSetup = authSetup
		pa.mu.Unlock()
		if oldAuthExt != nil {
			oldAuthExt.Stop()
		}
		firlog.Info("acp initialize: auth extensions started", "elapsed_ms", time.Since(t0).Milliseconds())
	}

	t0 = time.Now()
	authMethods := buildAuthMethods(authStorage, modelRegistry, params.ClientCapabilities)
	pa.mu.Lock()
	pa.authProviders = collectProviders(modelRegistry)
	pa.mu.Unlock()
	firlog.Info("acp initialize: auth methods built", "elapsed_ms", time.Since(t0).Milliseconds())

	pa.mu.Lock()
	pa.authMethods = authMethods
	pa.authStorage = authStorage
	pa.mu.Unlock()

	firlog.Info("acp initialize: done", "total_ms", time.Since(initStart).Milliseconds())
	return acpsdk.InitializeResponse{
		ProtocolVersion: acpsdk.ProtocolVersionNumber,
		AgentInfo:       &acpsdk.Implementation{Name: "fir", Version: version},
		AgentCapabilities: acpsdk.AgentCapabilities{
			// Advertise the acp-kit notice extension so clients can route
			// out-of-band operational notices to a status area instead of
			// the transcript. Clients that do not know the key ignore it.
			Meta: toMeta(map[string]any{
				"dev.acp-kit": map[string]any{
					"notice": map[string]any{
						"method":  NoticeMethod,
						"version": 1,
					},
				},
			}),
			// auth/status, with auth/status_update after authenticate.
			Auth: acpsdk.AgentAuthCapabilities{Status: &acpsdk.AuthStatusCapabilities{}},
			PromptCapabilities: acpsdk.PromptCapabilities{
				Image:           true,
				EmbeddedContext: true,
			},
			McpCapabilities: acpsdk.McpCapabilities{
				Http: true,
				Sse:  true,
			},
		},
		AuthMethods: toSDKAuthMethods(authMethods),
	}, nil
}

func (pa *firAgent) Authenticate(ctx context.Context, req acpsdk.AuthenticateRequest) (acpsdk.AuthenticateResponse, error) {
	return pa.handleAuthenticate(ctx, req)
}

func (pa *firAgent) NewSession(ctx context.Context, params acpsdk.NewSessionRequest) (acpsdk.NewSessionResponse, error) {
	newSessionStart := time.Now()
	sessionID := uuid.New().String()
	firlog.Info("acp new session: start", "sessionID", sessionID)
	t0 := time.Now()
	if _, _, err := pa.openSession(ctx, sessionID, &clientSetup{
		cwd:        params.Cwd,
		mcpServers: params.McpServers,
		meta:       fromMeta(params.Meta),
	}); err != nil {
		return acpsdk.NewSessionResponse{}, err
	}
	firlog.Info("acp new session: openSession done", "elapsed_ms", time.Since(t0).Milliseconds())

	firlog.Info("acp new session: done", "total_ms", time.Since(newSessionStart).Milliseconds())
	return acpsdk.NewSessionResponse{
		SessionId: acpsdk.SessionId(sessionID),
	}, nil
}

func (pa *firAgent) Prompt(ctx context.Context, params acpsdk.PromptRequest) (acpsdk.PromptResponse, error) {
	pa.mu.Lock()
	entry, ok := pa.sessions[string(params.SessionId)]
	if ok {
		// Under pa.mu, so an idle reaper pass cannot take the session
		// between this lookup and the touch.
		entry.touch(pa.now())
	}
	pa.mu.Unlock()
	if !ok {
		// The session isn't in memory — it was likely reaped for idleness (an
		// idle session holds ZERO sidecars), or it exists only on disk. Try to
		// re-hydrate it in place under the SAME sessionID so waking an idle
		// conversation is seamless: no ID churn, no session-not-found
		// round-trip. Only surface session-not-found when there is genuinely
		// nothing to resume.
		rehydrated, err := pa.rehydrateForPrompt(ctx, string(params.SessionId))
		if err != nil {
			return acpsdk.PromptResponse{}, err
		}
		if rehydrated == nil {
			return acpsdk.PromptResponse{}, newSessionNotFound(string(params.SessionId))
		}
		entry = rehydrated
		entry.touch(pa.now())
	}
	// The idle clock starts when the turn ends, not when it began.
	defer func() { entry.touch(pa.now()) }()

	// Wait for async extension setup to complete so hooks and event
	// forwarding are wired before any tool calls execute.
	if entry.extReady != nil {
		<-entry.extReady
	}

	// ACP runs one prompt per session at a time. A prompt that arrives
	// while a run is still active is almost always the client's next
	// message after a session/cancel: the cancelled run is still
	// unwinding. Queueing it as a follow-up would answer this request
	// at once with an empty end_turn, and the aborted run would then
	// drain the message into an aborted, empty assistant turn. Wait for
	// the run to end, so the message gets a real turn of its own.
	select {
	case <-entry.session.Agent.IdleChan():
	case <-ctx.Done():
		return acpsdk.PromptResponse{}, ctx.Err()
	}

	text, images := ExtractPromptContent(params.Prompt)

	// Handle slash commands
	if strings.HasPrefix(text, "/") {
		parts := strings.Fields(strings.TrimSpace(text))
		command := strings.TrimPrefix(parts[0], "/")
		args := ""
		if len(parts) > 1 {
			args = strings.Join(parts[1:], " ")
		}
		if pa.handleSlashCommand(string(params.SessionId), entry, command, args) {
			return entry.promptResponse(), nil
		}
	}

	// Regular prompt
	var opts *session.PromptOptions
	if len(images) > 0 {
		opts = &session.PromptOptions{Images: images}
	}
	// Abort the turn when the request context ends: $/cancel_request for
	// this session/prompt, a session/cancel, or the connection closing.
	stopAbort := context.AfterFunc(ctx, entry.session.Abort)
	err := entry.session.Prompt(text, opts)
	stopAbort()
	if err != nil {
		errMsg := err.Error()
		// Surface auth errors as AUTH_REQUIRED so the client shows the login UI.
		if strings.Contains(errMsg, "no model selected") ||
			strings.Contains(errMsg, "API key") ||
			strings.Contains(errMsg, "authentication") ||
			strings.Contains(errMsg, "unauthorized") ||
			strings.Contains(errMsg, "401") {
			return acpsdk.PromptResponse{}, acpsdk.NewAuthRequired(map[string]any{"error": errMsg})
		}
		// Return other errors as internal errors so the client displays them.
		return acpsdk.PromptResponse{}, err
	}

	// Run any self-handoff requested during the turn inline, so the fresh
	// briefed turn's output streams within this same prompt response. The
	// relay treats the prompt as complete once we return StopReason, so a
	// handoff turn started on a detached goroutine (the interactive
	// approach) would be lost.
	pa.runPendingHandoffs(string(params.SessionId), entry)

	// A non-retryable provider rejection (401/402/403) is a turn failure,
	// not answer text: return it as a prompt error so ACP clients take
	// their error path.
	pa.sendUsage(string(params.SessionId), entry)

	if rej := entry.lastProviderRejection(); rej != "" {
		entry.plan.clear()
		return acpsdk.PromptResponse{}, providerRejectionError(rej)
	}

	// Clear plan at end of turn so the next turn starts fresh.
	entry.plan.clear()

	return entry.promptResponse(), nil
}

// promptResponse builds the end-of-turn session/prompt response. fir
// extension: _meta.leafId names the session's leaf entry after the turn,
// usable as session/fork _meta.at; omitted when that leaf is not forkable
// (a dangling tool call) or the session has no store.
func (s *firSession) promptResponse() acpsdk.PromptResponse {
	resp := acpsdk.PromptResponse{StopReason: acpsdk.StopReasonEndTurn}
	if s.session == nil || s.session.SessionStore == nil {
		return resp
	}
	if leaf := s.session.SessionStore.LeafIDIfForkable(); leaf != "" {
		resp.Meta = toMeta(map[string]any{"leafId": leaf})
	}
	return resp
}

// maxChainedHandoffs bounds how many self_handoff hops a single ACP prompt
// follows inline, so a briefing that immediately re-hands-off cannot loop
// forever within one turn.
const maxChainedHandoffs = 8

// runPendingHandoffs consumes any self_handoff restart requested during the
// just-finished turn and runs the fresh, briefed turn inline. The self_handoff
// tool aborts the current turn and records the request synchronously on the
// bridge (TakePendingRestart), together with the queued messages taken off the
// agent before the abort; here — after the aborted turn has unwound — we
// reset the session, inject the briefing, and submit the continuation prompt
// (followed by the carried queue), streaming its output over the same ACP
// session within the current prompt response. Chained handoffs are followed
// up to maxChainedHandoffs times.
//
// Relies on ACP being per-session serial: the relay never issues two
// concurrent Prompt() calls for one session, so the pendingRestart recorded
// during this turn is always consumed by this turn and never by a sibling.
func (pa *firAgent) runPendingHandoffs(sessionID string, entry *firSession) {
	if entry == nil || entry.extSetup == nil || entry.extSetup.Bridge == nil {
		return
	}
	for i := 0; i < maxChainedHandoffs; i++ {
		// The aborted turn must be fully unwound before we start a new one.
		entry.session.Agent.WaitForIdle()
		req, ok := entry.extSetup.Bridge.TakePendingRestart()
		if !ok {
			return
		}
		// The bridge took the queues before aborting; pick up anything
		// queued while the aborted turn unwound too.
		carried := append(req.Carried, entry.session.TakeQueuedMessages()...)
		if _, err := entry.session.HandoffNewSession(); err != nil {
			pa.sendAgentMessage(sessionID, fmt.Sprintf("Handoff failed: could not start a new session: %v", err))
			return
		}
		if n := len(carried); n > 0 {
			// A status notice, never agent text: relays post agent text
			// as the reply.
			pa.sendNotice(sessionID, "info", "handoff_carried", session.CarriedQueueNotice(n))
		}
		if req.PrependContext != "" {
			entry.session.PrependContext(req.PrependContext)
		}
		if err := entry.session.PromptWithCarried(req.PromptFor(carried), carried); err != nil {
			pa.sendAgentMessage(sessionID, fmt.Sprintf("Handoff: continuation prompt failed: %v", err))
			return
		}
	}
	// Hit the chain cap — surface it rather than silently swallow further
	// pending handoffs.
	pa.sendAgentMessage(sessionID, "Handoff: stopped after too many chained handoffs in one turn.")
}

func (pa *firAgent) Cancel(_ context.Context, params acpsdk.CancelNotification) error {
	pa.mu.Lock()
	entry, ok := pa.sessions[string(params.SessionId)]
	pa.mu.Unlock()
	if !ok {
		return newSessionNotFound(string(params.SessionId))
	}
	entry.session.Abort()
	CleanupPendingBashTerminals(context.Background(), pa.conn, entry.termState, string(params.SessionId))
	CleanupBackgroundTerminals(context.Background(), pa.conn, entry.termState, string(params.SessionId))
	return nil
}

// SetSessionMode records the requested mode. fir advertises no modes, so it
// changes no behaviour, but the value is persisted with the session setup.
func (pa *firAgent) SetSessionMode(_ context.Context, params acpsdk.SetSessionModeRequest) (acpsdk.SetSessionModeResponse, error) {
	entry := pa.lookupSession(string(params.SessionId))
	if entry == nil {
		return acpsdk.SetSessionModeResponse{}, newSessionNotFound(string(params.SessionId))
	}
	entry.session.UpdateSessionState(func(st *session.SessionState) { st.Runtime.Mode = string(params.ModeId) })
	return acpsdk.SetSessionModeResponse{}, nil
}

// ============================================================================
// Unstable ACP methods (session/set_model, session/list, session/resume)
// These are handled by rawMethodHandler in conn.go, which calls these methods.
// ============================================================================

func (pa *firAgent) SetSessionModel(_ context.Context, params SetSessionModelRequest) (SetSessionModelResponse, error) {
	pa.mu.Lock()
	entry, ok := pa.sessions[string(params.SessionId)]
	pa.mu.Unlock()
	if !ok {
		return SetSessionModelResponse{}, newSessionNotFound(string(params.SessionId))
	}

	provider, modelID, err := ParseModelID(string(params.ModelId))
	if err != nil {
		return SetSessionModelResponse{}, err
	}

	model := entry.modelRegistry.Find(provider, modelID)
	if model == nil {
		return SetSessionModelResponse{}, fmt.Errorf("model not found: %s", params.ModelId)
	}
	if err := entry.session.SetModel(model); err != nil {
		return SetSessionModelResponse{}, err
	}
	return SetSessionModelResponse{}, nil
}

// ListSessions handles the session/list method.
// It returns sessions from the caller's working directory.
// listSessionsLocal is fir's original session/list implementation. It keeps
// fir's own request/response types (types.go), which predate the SDK's and
// differ on the wire in one way that matters: fir always emits "title", as
// null when unknown, where the SDK marks it omitempty. fir's own dispatch
// table (conn.go) calls this directly, so that wire shape is unchanged.
func (pa *firAgent) listSessionsLocal(_ context.Context, params ListSessionsRequest) (ListSessionsResponse, error) {
	agentDir := resolveAgentDir()

	// When FIR_AGENT_DIR is explicitly set, don't scan legacy dirs.
	var legacyDirs []string
	if os.Getenv("FIR_AGENT_DIR") == "" {
		legacyDirs = []string{session.PiAgentDir()}
	}

	var allSessions []store.SessionListInfo

	if params.Cwd != "" {
		// Scoped to a specific cwd — check primary and legacy dirs.
		sessionDir := store.DefaultSessionDir(agentDir, params.Cwd)
		sessions, err := store.ListSessions(params.Cwd, sessionDir)
		if err != nil {
			return ListSessionsResponse{}, err
		}
		allSessions = sessions
		for _, legacyDir := range legacyDirs {
			legacySessionDir := store.DefaultSessionDir(legacyDir, params.Cwd)
			if legacySessions, err := store.ListSessions(params.Cwd, legacySessionDir); err == nil {
				allSessions = append(allSessions, legacySessions...)
			}
		}
	} else {
		// No cwd filter — enumerate all session directories (primary + legacy).
		allDirs := append([]string{agentDir}, legacyDirs...)
		for _, dir := range allDirs {
			sessionsRoot := filepath.Join(dir, "sessions")
			entries, err := os.ReadDir(sessionsRoot)
			if err != nil {
				continue
			}
			for _, entry := range entries {
				if !entry.IsDir() {
					continue
				}
				dir := filepath.Join(sessionsRoot, entry.Name())
				sessions, err := store.ListSessions("", dir)
				if err != nil {
					firlog.Debug("session/list: skipping dir", "dir", dir, "err", err)
					continue
				}
				allSessions = append(allSessions, sessions...)
			}
		}
	}

	// Read-only sessionStores (archives of other hosts), labelled in _meta.
	allSessions = append(allSessions, store.Catalog(store.CatalogOptions{Cwd: params.Cwd, ExtrasOnly: true})...)

	// Deduplicate sessions that appear in both new and legacy dirs.
	seen := make(map[string]bool)
	deduped := make([]store.SessionListInfo, 0, len(allSessions))
	for _, s := range allSessions {
		if !seen[s.Path] {
			seen[s.Path] = true
			deduped = append(deduped, s)
		}
	}
	allSessions = deduped

	// Sort all sessions by modification time (most recent first).
	sort.Slice(allSessions, func(i, j int) bool {
		return allSessions[i].Modified.After(allSessions[j].Modified)
	})

	infos := make([]SessionInfo, 0, len(allSessions))
	for _, s := range allSessions {
		// Skip empty/header-only sessions ("stillborn" sessions left by a
		// cancelled session/new or a crash). Returning one lets an ACP client
		// resume into it via sessions[0] and bury real history; mirror the
		// --continue guard (findMostRecentSession/sessionFileHasMessages).
		if s.MessageCount == 0 {
			continue
		}
		var title *string
		if s.Name != "" {
			title = &s.Name
		} else if s.FirstMessage != "" {
			msg := s.FirstMessage
			// Collapse whitespace and truncate for UI display.
			msg = strings.Join(strings.Fields(msg), " ")
			runes := []rune(msg)
			if len(runes) > 100 {
				msg = string(runes[:100]) + "…"
			}
			title = &msg
		}
		id := sessionUUIDFromPath(s.Path)
		if id == "" {
			id = s.Path // no UUID in the file name: the path is all there is
		}
		info := SessionInfo{
			SessionId: id,
			Cwd:       s.Cwd,
			Title:     title,
			UpdatedAt: s.Modified.UTC().Format("2006-01-02T15:04:05Z07:00"),
		}
		if s.ReadOnly {
			// Most clients ignore _meta, so the title carries the label too.
			if title != nil {
				t := "[" + s.Store + "] " + *title
				info.Title = &t
			}
			info.Meta = map[string]any{"fir/store": s.Store, "fir/readOnly": true}
		}
		infos = append(infos, info)
	}
	return ListSessionsResponse{Sessions: infos}, nil
}

// ResumeSession handles the session/resume method.
// It creates a new AgentSession and switches it to the requested session file.
// resumeSessionLocal is fir's original session/resume implementation, kept on
// fir's own request/response types (types.go) because its response carries the
// legacy "models" object that the spec-shaped ResumeSessionResponse has no
// field for. fir's dispatch table (conn.go) calls this directly.
func (pa *firAgent) resumeSessionLocal(ctx context.Context, params ResumeSessionRequest) (ResumeSessionResponse, error) {
	cwd := params.Cwd
	if cwd == "" {
		cwd = os.Getenv("PWD")
		if cwd == "" {
			cwd, _ = os.Getwd()
		}
	}

	// Validate session path is within any known sessions directory to prevent traversal.
	// If the sessionId is a bare UUID (from session/new), resolve it to the actual
	// session file path by searching known session directories.
	agentDir := resolveAgentDir()
	// A path id names the same session as its UUID: key the live session by
	// the UUID and open the exact file the client named (ids.go).
	if canonical := canonicalSessionID(params.SessionId); canonical != params.SessionId {
		pa.ids.note(params.SessionId, canonical)
		params.SessionId = canonical
	}
	sessionPath := params.SessionId
	createFreshInstead := false

	// Check if sessionId looks like a UUID (not a file path).
	if !isPathSessionID(params.SessionId) {
		// Prefer the path the client named; else search known session dirs.
		resolved := pa.resolveSessionFilePath(params.SessionId, cwd)
		if resolved == "" && params.At != "" {
			return ResumeSessionResponse{}, fmt.Errorf("session %q not found; cannot fork at %q", params.SessionId, params.At)
		}
		if resolved == "" {
			// No matching session file — create a fresh session instead.
			firlog.Info("session/resume: UUID not found, creating fresh session",
				"sessionId", params.SessionId, "cwd", cwd)
			createFreshInstead = true
		} else {
			sessionPath = resolved
		}
	}

	req := &clientSetup{cwd: params.Cwd, mcpServers: params.McpServers, meta: params.Meta}
	if createFreshInstead {
		// No transcript by that UUID. The saved config (if any) still knows
		// the transcript for an ACP sessionID, which the store names by its
		// own UUID; otherwise this starts a fresh session under that ID.
		entry, _, err := pa.openSession(ctx, params.SessionId, req)
		if err != nil {
			return ResumeSessionResponse{}, err
		}
		var mdls interface{}
		if m := entry.session.Model(); m != nil {
			mdls = BuildModelState(entry.modelRegistry, m)
		}
		return ResumeSessionResponse{Models: mdls}, nil
	}

	absPath, err := filepath.Abs(sessionPath)
	if err != nil {
		return ResumeSessionResponse{}, fmt.Errorf("invalid session path %q: %w", params.SessionId, err)
	}
	sessionPath = absPath

	if !isValidSessionPath(sessionPath, agentDir) {
		firlog.Warn("session/resume: path validation failed",
			"sessionId", params.SessionId,
			"resolvedPath", sessionPath,
			"agentDir", agentDir,
			"sessionsDir", store.SessionsDir(agentDir),
		)
		return ResumeSessionResponse{}, fmt.Errorf("invalid session path: must be within sessions directory (sessionId=%q, resolved=%q, sessionsDir=%q)", params.SessionId, sessionPath, store.SessionsDir(agentDir))
	}

	// The live session is keyed by the canonical UUID (or, for a transcript
	// with no UUID in its name, the path the client sent).
	sessionID := params.SessionId
	forkedAt := ""
	if params.At != "" {
		childPath, childID, err := forkSessionAt(sessionPath, params.At, cwd, store.DefaultSessionDir(agentDir, cwd))
		if err != nil {
			return ResumeSessionResponse{}, err
		}
		sessionPath, sessionID, forkedAt = childPath, childID, childID
	}

	req.transcript = sessionPath
	entry, forked, err := pa.openSession(ctx, sessionID, req)
	if err != nil {
		return ResumeSessionResponse{}, err
	}
	if forked {
		pa.sendAgentMessage(sessionID, entry.session.SessionStore.ForkNotice())
	}

	var models interface{}
	if m := entry.session.Model(); m != nil {
		models = BuildModelState(entry.modelRegistry, m)
	}
	return ResumeSessionResponse{SessionId: forkedAt, Models: models}, nil
}

// forkSessionAt writes a child of the session at sourcePath branched at
// entryID into sessionDir and returns the child's file path and session id.
// The child's store is closed so the caller can reopen (and lock) it.
func forkSessionAt(sourcePath, entryID, cwd, sessionDir string) (string, string, error) {
	child, err := store.ForkAt(sourcePath, entryID, cwd, sessionDir)
	if err != nil {
		return "", "", err
	}
	path, id := child.GetSessionFile(), child.GetSessionID()
	child.Close()
	return path, id, nil
}

// rehydrateForPrompt brings sessionID back into memory after it was reaped for
// idleness (or when it lives only on disk), re-hydrating it under the SAME
// sessionID. Returns the entry on success, (nil, nil) when there is no session
// to resume (caller surfaces session-not-found), or (nil, err) when
// re-hydration itself failed.
func (pa *firAgent) rehydrateForPrompt(ctx context.Context, sessionID string) (*firSession, error) {
	// Serialise per sessionID: a second concurrent Prompt must reuse the
	// first one's session, not tear it down by rebuilding it.
	muAny, _ := pa.rehydrateLocks.LoadOrStore(sessionID, &sync.Mutex{})
	mu := muAny.(*sync.Mutex)
	mu.Lock()
	defer mu.Unlock()
	if entry := pa.lookupSession(sessionID); entry != nil {
		return entry, nil
	}

	// The sessionId handle is the only sessionID→transcript mapping (the
	// store names files by its own UUID); the transcript's saved state
	// carries the full client setup.
	if pa.canRehydrate(sessionID) {
		entry, _, err := pa.openSession(ctx, sessionID, nil)
		if err != nil {
			firlog.Warn("acp prompt: re-hydration failed", "sessionId", sessionID, "err", err)
			return nil, err
		}
		firlog.Info("acp prompt: re-hydrated session in place", "sessionId", sessionID)
		return entry, nil
	}

	// No binding: sessionID may still be an explicit path or store UUID
	// the client retained. Its client setup is unknown.
	sessionPath := pa.resolveSessionFilePath(sessionID, defaultPromptCwd())
	if sessionPath == "" {
		return nil, nil // genuinely unknown — caller surfaces session-not-found
	}
	firlog.Warn("acp prompt: hydrating on-disk session with no saved config; client-supplied MCP servers cannot be restored",
		"sessionId", sessionID)
	entry, _, err := pa.openSession(ctx, sessionID, &clientSetup{transcript: sessionPath})
	if err != nil {
		firlog.Warn("acp prompt: on-disk re-hydration failed", "sessionId", sessionID, "err", err)
		return nil, err
	}
	return entry, nil
}

// lookupSession returns the in-memory session for sessionID, or nil.
func (pa *firAgent) lookupSession(sessionID string) *firSession {
	pa.mu.Lock()
	defer pa.mu.Unlock()
	return pa.sessions[sessionID]
}

// sessionMCPConfigs loads the MCP server configs for a session at cwd, honouring
// the --no-mcp option.
func (pa *firAgent) sessionMCPConfigs(cwd string) map[string]mcp.ServerConfig {
	if pa.options.NoMCP {
		return nil
	}
	return loadProjectMCPConfigs(cwd, pa.options.MCPConfig)
}

// resolveSessionFilePath resolves a sessionID to an existing on-disk session
// file path, or "" if none exists. It accepts either a bare UUID (resolved via
// the path the client last named for it, else by searching known session
// dirs) or an explicit path (validated to live within
// a sessions directory).
func (pa *firAgent) resolveSessionFilePath(sessionID, cwd string) string {
	agentDir := resolveAgentDir()
	if !isPathSessionID(sessionID) {
		if h := pa.ids.hint(sessionID); h != "" {
			if p := pa.resolveSessionFilePath(h, cwd); p != "" {
				return p
			}
		}
		return resolveSessionByUUID(sessionID, agentDir, cwd)
	}
	absPath, err := filepath.Abs(sessionID)
	if err != nil {
		return ""
	}
	if !isValidSessionPath(absPath, agentDir) || !fileExists(absPath) {
		return ""
	}
	return absPath
}

// defaultPromptCwd returns the working directory to use when re-hydrating a
// session whose original cwd is unknown.
func defaultPromptCwd() string {
	if cwd := os.Getenv("PWD"); cwd != "" {
		return cwd
	}
	cwd, _ := os.Getwd()
	return cwd
}

// fileExists reports whether path names an existing file.
func fileExists(path string) bool {
	if path == "" {
		return false
	}
	_, err := os.Stat(path)
	return err == nil
}

// resolveToolHint looks up a tool's display hint by name from the session's
// registered tool set. Returns nil when the session, tool set, or tool is
// unavailable (e.g. a tool that no longer exists on replay).
func resolveToolHint(entry *firSession, toolName string) *agent.ToolDisplayHint {
	if entry == nil || entry.session == nil || entry.session.Agent == nil {
		return nil
	}
	ts := entry.session.Agent.State().Tools
	if ts == nil {
		return nil
	}
	if tool, ok := ts.Get(toolName); ok {
		return tool.DisplayHint
	}
	return nil
}

// replaySessionHistory pushes the historical messages from a resumed session
// to the ACP client as session update notifications. This allows the client
// to display the full conversation history from previous turns.
func (pa *firAgent) replaySessionHistory(sessionID string, entry *firSession) {
	ctx := entry.session.SessionStore.BuildSessionContext()
	sid := acpsdk.SessionId(sessionID)

	// Track tool calls from assistant messages so we can match them with results.
	type pendingTool struct {
		name string
		args map[string]any
	}
	pendingTools := make(map[string]pendingTool)

	for _, msg := range ctx.Messages {
		switch msg.Role() {
		case "user":
			um := msg.AsUser()
			if um == nil {
				continue
			}
			text := extractUserText(um.Content)
			if text != "" && !sections.IsUpdate(text) {
				_ = pa.conn.SessionUpdate(context.Background(), entry.notification(sid, acpsdk.UpdateUserMessageText(text)))
			}

		case "assistant":
			am := msg.AsAssistant()
			if am == nil {
				continue
			}
			for _, c := range am.Content {
				if c.IsText() && c.Text != nil {
					_ = pa.conn.SessionUpdate(context.Background(), entry.notification(sid, acpsdk.UpdateAgentMessageText(c.Text.Text)))
				} else if c.IsServerContent() && c.Server != nil && c.Server.Display != "" {
					_ = pa.conn.SessionUpdate(context.Background(), entry.notification(sid, acpsdk.UpdateAgentMessageText(c.Server.Display)))
				} else if c.IsThinking() && c.Thinking != nil {
					_ = pa.conn.SessionUpdate(context.Background(), entry.notification(sid, acpsdk.UpdateAgentThoughtText(c.Thinking.Thinking)))
				} else if c.IsToolCall() && c.ToolCall != nil {
					tc := c.ToolCall
					pendingTools[tc.ID] = pendingTool{name: tc.Name, args: tc.Arguments}

					// The replayed message carries no display hint; resolve it
					// by tool name from the session's registered tools so
					// extension tool calls render as richly as on the live path.
					hint := resolveToolHint(entry, tc.Name)

					var startOpts []acpsdk.ToolCallStartOpt
					startOpts = append(startOpts,
						acpsdk.WithStartKind(MapToolKindForCall(tc.Name, tc.Arguments, hint)),
						acpsdk.WithStartStatus("completed"),
						acpsdk.WithStartRawInput(tc.Arguments),
					)
					locs := BuildToolLocations(tc.Name, tc.Arguments)
					if len(locs) > 0 {
						startOpts = append(startOpts, acpsdk.WithStartLocations(locs))
					}
					if meta := mcpToolStartMeta(entry, tc.Name); meta != nil {
						startOpts = append(startOpts, withStartMeta(meta))
					}
					_ = pa.conn.SessionUpdate(context.Background(), entry.notification(sid, acpsdk.StartToolCall(acpsdk.ToolCallId(tc.ID), BuildToolTitleWithHint(tc.Name, tc.Arguments, hint), startOpts...)))
				}
			}

		case "toolResult":
			tr := msg.AsToolResult()
			if tr == nil {
				continue
			}
			status := acpsdk.ToolCallStatus("completed")
			if tr.IsError {
				status = "failed"
			}
			var updateOpts []acpsdk.ToolCallUpdateOpt
			updateOpts = append(updateOpts, acpsdk.WithUpdateStatus(status))

			// Build result for raw output.
			resultMap := map[string]any{
				"content": toolResultToContent(tr.Content),
				"isError": tr.IsError,
			}
			if tr.Details != nil {
				resultMap["details"] = tr.Details
			}
			updateOpts = append(updateOpts, acpsdk.WithUpdateRawOutput(resultMap))

			// Build display content using the original tool args if available.
			var argsMap map[string]any
			toolName := tr.ToolName
			if pt, ok := pendingTools[tr.ToolCallID]; ok {
				argsMap = pt.args
				toolName = pt.name
				delete(pendingTools, tr.ToolCallID)
			}
			content, locations := BuildToolCallContent(toolName, argsMap, mcpDisplayResult(resultMap), tr.IsError)
			content = append(content, mcpResourceContent(resultMap)...)
			if meta := mcpToolEndMeta(entry, toolName, resultMap); meta != nil {
				updateOpts = append(updateOpts, withUpdateMeta(meta))
			}
			if len(content) > 0 {
				updateOpts = append(updateOpts, acpsdk.WithUpdateContent(content))
			}
			if len(locations) > 0 {
				updateOpts = append(updateOpts, acpsdk.WithUpdateLocations(locations))
			}

			_ = pa.conn.SessionUpdate(context.Background(), entry.notification(sid, acpsdk.UpdateToolCall(acpsdk.ToolCallId(tr.ToolCallID), updateOpts...)))
		}
	}
}

// extractUserText extracts text from a UserMessage content field,
// which may be a string or []UserContentBlock.
func extractUserText(content any) string {
	if s, ok := content.(string); ok {
		return s
	}
	blocks, ok := content.([]any)
	if !ok {
		return fmt.Sprint(content)
	}
	var parts []string
	for _, b := range blocks {
		m, ok := b.(map[string]any)
		if !ok {
			continue
		}
		if t, _ := m["type"].(string); t == "text" {
			if text, ok := m["text"].(string); ok {
				parts = append(parts, text)
			}
		}
	}
	return strings.Join(parts, "\n")
}

// toolResultToContent converts ToolResultContent to a generic slice for serialization.
func toolResultToContent(content []ai.ToolResultContent) []any {
	result := make([]any, 0, len(content))
	for _, c := range content {
		m := map[string]any{
			"type": c.Type,
			"text": c.Text,
		}
		if c.Data != "" {
			m["data"] = c.Data
		}
		if c.MimeType != "" {
			m["mimeType"] = c.MimeType
		}
		result = append(result, m)
	}
	return result
}

// ============================================================================
// Event handling
// ============================================================================

func (pa *firAgent) handleEvent(sessionID string, entry *firSession, event session.AgentSessionEvent) {
	// Mark the session active on every event so a session that is actively
	// streaming a long turn (with no new prompt) is never seen as idle by the
	// reaper and torn down mid-stream.
	entry.touch(pa.now())

	// Handle session-level events first (no AgentEvent required).
	switch event.Type {
	case "plan_update":
		entry.plan.update(event.PlanEntries)
		return
	case "session_named":
		pa.sendSessionInfo(sessionID, event.SessionName)
		return
	case "auto_compaction_start":
		id := newCompactionID()
		entry.compactionID.Store(id)
		pa.sendCompactionUpdate(sessionID, id, acpsdk.CompactionStatusInProgress, "", "")
		return
	case "auto_compaction_end":
		id, _ := entry.compactionID.Load().(string)
		if id != "" {
			entry.compactionID.Store("")
			status, summary := acpsdk.CompactionStatusCompleted, ""
			if event.ErrorMessage != "" {
				status = acpsdk.CompactionStatusFailed
			} else if event.CompactionResult != nil {
				summary = event.CompactionResult.Summary
			}
			if pa.sendCompactionUpdate(sessionID, id, status, summary, event.ErrorMessage) {
				return
			}
		}
		if event.ErrorMessage != "" {
			// Auto-compaction runs mid-turn, so this must go out of band —
			// as agent message text it could land inside the model's reply.
			pa.sendNotice(sessionID, "warning", "compaction_failed",
				fmt.Sprintf("⚠️ Compaction failed: %s", event.ErrorMessage))
		}
		return
	}

	if event.AgentEvent == nil {
		return
	}
	ev := event.AgentEvent

	switch ev.Type {
	case agent.EventMessageUpdate:
		if ev.AssistantMessageEvent == nil {
			return
		}
		msg := ev.AssistantMessageEvent
		switch msg.Type {
		case "text_delta":
			_ = pa.conn.SessionUpdate(context.Background(), entry.notification(acpsdk.SessionId(sessionID), entry.withMessageID(acpsdk.UpdateAgentMessageText(msg.Delta))))
		case "thinking_delta":
			_ = pa.conn.SessionUpdate(context.Background(), entry.notification(acpsdk.SessionId(sessionID), entry.withMessageID(acpsdk.UpdateAgentThoughtText(msg.Delta))))
		}

	case agent.EventMessageStart:
		// One messageId per assistant message, shared by its text and
		// thought chunks, so clients can group chunks into messages.
		if ev.Message != nil && ev.Message.AsAssistant() != nil {
			entry.messageID.Store(uuid.NewString())
		}

	case agent.EventToolExecutionStart:
		argsMap, _ := ev.Args.(map[string]any)
		if argsMap != nil {
			entry.pendingArgs.Store(ev.ToolCallID, argsMap)
		}

		var startOpts []acpsdk.ToolCallStartOpt
		startOpts = append(startOpts,
			acpsdk.WithStartKind(MapToolKindForCall(ev.ToolName, argsMap, ev.DisplayHint)),
			// Programmatic tool name, separate from the human title.
			acpsdk.WithStartName(ev.ToolName),
			acpsdk.WithStartStatus("in_progress"),
			acpsdk.WithStartRawInput(argsMap),
		)

		locs := BuildToolLocations(ev.ToolName, argsMap)
		if len(locs) > 0 {
			startOpts = append(startOpts, acpsdk.WithStartLocations(locs))
		}
		initContent := BuildToolInitialContentWithHint(ev.ToolName, argsMap, ev.DisplayHint)
		if len(initContent) > 0 {
			startOpts = append(startOpts, acpsdk.WithStartContent(initContent))
		}

		if meta := mcpToolStartMeta(entry, ev.ToolName); meta != nil {
			startOpts = append(startOpts, withStartMeta(meta))
		}

		title := BuildToolTitleWithHint(ev.ToolName, argsMap, ev.DisplayHint)
		// Progress updates overwrite the title (that is what clients render as
		// the spinner label), so remember it and restore it when the call ends.
		entry.pendingTitles.Store(ev.ToolCallID, title)

		_ = pa.conn.SessionUpdate(context.Background(), entry.notification(acpsdk.SessionId(sessionID), acpsdk.StartToolCall(acpsdk.ToolCallId(ev.ToolCallID), title, startOpts...)))

		// Keep the tool call visibly alive while it runs (see heartbeat.go).
		pa.startToolHeartbeat(sessionID, entry, ev.ToolCallID)

	case agent.EventToolExecutionUpdate:
		// A tool streamed partial progress. Forward it as an in_progress
		// tool_call update: it keeps relay watchdogs fed and surfaces the
		// tool status message to the client. Content is deliberately not
		// forwarded here — the full result lands on EventToolExecutionEnd.
		var updateOpts []acpsdk.ToolCallUpdateOpt
		updateOpts = append(updateOpts, acpsdk.WithUpdateStatus("in_progress"))
		if ev.StatusMessage != "" {
			// Title drives the live spinner label in most ACP clients; content
			// is kept for clients that render the update body instead.
			updateOpts = append(updateOpts,
				acpsdk.WithUpdateTitle(ev.StatusMessage),
				acpsdk.WithUpdateContent([]acpsdk.ToolCallContent{textContent(ev.StatusMessage)}),
			)
		}
		_ = pa.conn.SessionUpdate(context.Background(), entry.notification(acpsdk.SessionId(sessionID), acpsdk.UpdateToolCall(acpsdk.ToolCallId(ev.ToolCallID), updateOpts...)))

	case agent.EventToolExecutionEnd:
		pa.stopToolHeartbeat(sessionID, ev.ToolCallID)

		var argsMap map[string]any
		if v, ok := entry.pendingArgs.LoadAndDelete(ev.ToolCallID); ok {
			argsMap, _ = v.(map[string]any)
		}

		// Check if ACP client terminal was used (skip text content to avoid duplication)
		entry.termState.mu.Lock()
		usedAcpTerminal := false
		if _, ok := entry.termState.pendingBashTerminals[ev.ToolCallID]; ok {
			usedAcpTerminal = true
			delete(entry.termState.pendingBashTerminals, ev.ToolCallID)
		}
		entry.termState.mu.Unlock()

		status := acpsdk.ToolCallStatus("completed")
		if ev.IsError {
			status = "failed"
		}

		// Live results arrive as agent.AgentToolResult; use the replay map
		// shape so display content and rawOutput match session/load.
		result := normalizeToolResult(ev.Result)

		var updateOpts []acpsdk.ToolCallUpdateOpt
		updateOpts = append(updateOpts, acpsdk.WithUpdateStatus(status), acpsdk.WithUpdateRawOutput(result))
		if meta := mcpToolEndMeta(entry, ev.ToolName, result); meta != nil {
			updateOpts = append(updateOpts, withUpdateMeta(meta))
		}

		// Restore the title, which in-flight progress updates overwrote, so a
		// finished call is not left labelled with its last progress message.
		if v, ok := entry.pendingTitles.LoadAndDelete(ev.ToolCallID); ok {
			if title, _ := v.(string); title != "" {
				updateOpts = append(updateOpts, acpsdk.WithUpdateTitle(title))
			}
		}

		if !usedAcpTerminal {
			content, locations := BuildToolCallContent(ev.ToolName, argsMap, mcpDisplayResult(result), ev.IsError)
			content = append(content, mcpResourceContent(result)...)
			if len(content) > 0 {
				updateOpts = append(updateOpts, acpsdk.WithUpdateContent(content))
			}
			if len(locations) > 0 {
				updateOpts = append(updateOpts, acpsdk.WithUpdateLocations(locations))
			}
		}

		_ = pa.conn.SessionUpdate(context.Background(), entry.notification(acpsdk.SessionId(sessionID), acpsdk.UpdateToolCall(acpsdk.ToolCallId(ev.ToolCallID), updateOpts...)))

	case agent.EventAgentEnd:
		// The turn is over (normally, or via cancel/error). Never leave a
		// heartbeat goroutine reporting on work that has stopped.
		pa.stopSessionHeartbeats(sessionID)
		// A cancelled turn can leave tool calls without an end event; their
		// per-call state would then live as long as the session.
		entry.clearPendingToolState()

	case agent.EventMessageEnd:
		if ev.Message != nil && ev.Message.AsAssistant() != nil {
			entry.messageID.Store("")
		}
		// Surface inference errors (e.g. Bedrock API failures) to the ACP client.
		// errorAssistantMessage() produces a message with empty Content and a non-empty
		// ErrorMessage; without this handler those errors are silently dropped.
		if ev.Message == nil {
			return
		}
		msg := ev.Message.AsAssistant()
		if msg == nil || msg.ErrorMessage == "" {
			return
		}
		errText := msg.ErrorMessage
		// Suppress cancellation noise rather than surfacing it as an error.
		// A user cancel reports StopReasonAborted; an abort that lands while an
		// inference HTTP request is in flight (e.g. self_handoff aborting the
		// turn to restart) instead surfaces the request's context-cancellation
		// as StopReasonError with a "context canceled" message. Neither is a
		// genuine model/API failure, so neither should reach the client.
		if msg.StopReason == ai.StopReasonAborted || strings.Contains(errText, "context canceled") {
			return
		}
		// Prompt returns provider rejections as a turn failure.
		if ai.ProviderRejectionStatus(errText) != 0 {
			return
		}
		pa.sendAgentMessage(sessionID, fmt.Sprintf("⚠️ %s", errText))
	}
}

// lastProviderRejection returns the error text when the turn's final
// assistant message is a provider rejection (HTTP 401/402/403), else "".
func (s *firSession) lastProviderRejection() string {
	if s.session == nil || s.session.Agent == nil {
		return ""
	}
	msgs := s.session.Agent.State().Messages
	if len(msgs) == 0 {
		return ""
	}
	last := msgs[len(msgs)-1].AsAssistant()
	if last == nil || last.StopReason != ai.StopReasonError || ai.ProviderRejectionStatus(last.ErrorMessage) == 0 {
		return ""
	}
	return last.ErrorMessage
}

// providerRejectionError maps a provider rejection to a JSON-RPC error
// carrying the provider text: 401 → AUTH_REQUIRED (client shows login),
// 402/403 → internal error with the text as its message.
func providerRejectionError(errText string) *acpsdk.RequestError {
	data := map[string]any{"error": errText}
	if ai.ProviderRejectionStatus(errText) == 401 {
		return acpsdk.NewAuthRequired(data)
	}
	e := acpsdk.NewInternalError(data)
	e.Message = errText
	return e
}

// isValidSessionPath checks whether sessionPath is within any known sessions
// directory (primary + legacy + configured read-only sessionStores). This
// prevents path-traversal while still allowing resume of sessions created
// under legacy agent directories or archived from other hosts; a path
// inside a read-only store is forked into the local store when opened.
// Client-supplied paths outside all of them are always rejected.
func isValidSessionPath(sessionPath, agentDir string) bool {
	if store.IsWithinStore(sessionPath) {
		return true
	}
	dirs := []string{agentDir}
	if os.Getenv("FIR_AGENT_DIR") == "" {
		dirs = append(dirs, session.PiAgentDir())
	}
	for _, d := range dirs {
		if IsPathWithinDirectory(sessionPath, store.SessionsDir(d)) {
			return true
		}
	}
	return false
}

// resolveSessionByUUID searches known session directories for a session file
// whose name contains the given UUID. Returns the full path if found, or "".
func resolveSessionByUUID(uuid, agentDir, cwd string) string {
	// Build list of directories to search: cwd-specific dir first, then all dirs.
	dirs := []string{agentDir}
	if os.Getenv("FIR_AGENT_DIR") == "" {
		dirs = append(dirs, session.PiAgentDir())
	}

	// First check the cwd-specific session directory for each agent dir.
	if cwd != "" {
		for _, d := range dirs {
			sessionDir := store.DefaultSessionDir(d, cwd)
			if path := findSessionFileByUUID(sessionDir, uuid); path != "" {
				return path
			}
		}
	}

	// Fall back to scanning all session subdirectories.
	for _, d := range dirs {
		sessionsRoot := store.SessionsDir(d)
		entries, err := os.ReadDir(sessionsRoot)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			dir := filepath.Join(sessionsRoot, entry.Name())
			if path := findSessionFileByUUID(dir, uuid); path != "" {
				return path
			}
		}
	}
	// Last: read-only sessionStores (opening forks into the local store).
	for _, st := range store.ExtraStores() {
		if cwd != "" {
			if path := findSessionFileByUUID(store.SessionDirForRoot(st.Path, cwd), uuid); path != "" {
				return path
			}
		}
		entries, err := os.ReadDir(st.Path)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() {
				if path := findSessionFileByUUID(filepath.Join(st.Path, entry.Name()), uuid); path != "" {
					return path
				}
			}
		}
	}
	return ""
}

// findSessionFileByUUID looks for a .jsonl file containing the UUID in the given directory.
func findSessionFileByUUID(dir, uuid string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	for _, e := range entries {
		if !e.IsDir() && strings.Contains(e.Name(), uuid) && store.IsTranscriptName(e.Name()) {
			return filepath.Join(dir, e.Name())
		}
	}
	return ""
}

// ListSessions satisfies acpsdk.Agent, whose session/list became part of the
// spec in v0.13. It adapts the spec-shaped request onto fir's existing
// implementation and maps the result back. Clients reaching fir through its
// own dispatch table still get listSessionsLocal's response verbatim; this
// path exists for clients that go through the SDK's typed router.
func (pa *firAgent) ListSessions(ctx context.Context, params acpsdk.ListSessionsRequest) (acpsdk.ListSessionsResponse, error) {
	var cwd string
	if params.Cwd != nil {
		cwd = *params.Cwd
	}
	local, err := pa.listSessionsLocal(ctx, ListSessionsRequest{Cwd: cwd})
	if err != nil {
		return acpsdk.ListSessionsResponse{}, err
	}
	out := make([]acpsdk.SessionInfo, 0, len(local.Sessions))
	for _, s := range local.Sessions {
		info := acpsdk.SessionInfo{
			SessionId: acpsdk.SessionId(s.SessionId),
			Cwd:       s.Cwd,
			Title:     s.Title,
			Meta:      toMeta(s.Meta),
		}
		if s.UpdatedAt != "" {
			updated := s.UpdatedAt
			info.UpdatedAt = &updated
		}
		out = append(out, info)
	}
	// fir enumerates every session in one pass; there is no further page.
	return acpsdk.ListSessionsResponse{Sessions: out}, nil
}

// Logout satisfies acpsdk.Agent, which gained the method in v0.13.
//
// fir does not implement credential teardown over ACP on purpose: its
// credentials are shared process-wide (pkg/auth AuthStorage backs the CLI,
// the TUI and every other mode), so honouring session-scoped logout here
// would sign the user out everywhere with no way to confirm. Until that is
// designed properly, report it as unsupported rather than doing something
// destructive and surprising. Use `fir auth logout` instead.
func (pa *firAgent) Logout(_ context.Context, _ acpsdk.LogoutRequest) (acpsdk.LogoutResponse, error) {
	return acpsdk.LogoutResponse{}, acpsdk.NewMethodNotFound(acpsdk.AgentMethodLogout)
}

// ResumeSession satisfies acpsdk.Agent, whose session/resume became part of
// the spec in v0.13. It adapts the spec-shaped request onto fir's existing
// implementation. The legacy "models" object fir normally returns has no home
// in the spec response and is dropped on this path; clients that want it use
// fir's own dispatch route, which still calls resumeSessionLocal.
func (pa *firAgent) ResumeSession(ctx context.Context, params acpsdk.ResumeSessionRequest) (acpsdk.ResumeSessionResponse, error) {
	at, _ := fromMeta(params.Meta)["at"].(string)
	resp, err := pa.resumeSessionLocal(ctx, ResumeSessionRequest{
		SessionId:  string(params.SessionId),
		Cwd:        params.Cwd,
		McpServers: params.McpServers,
		Meta:       fromMeta(params.Meta),
		At:         at,
	})
	if err != nil {
		return acpsdk.ResumeSessionResponse{}, err
	}
	if resp.SessionId != "" {
		// Forked child: the spec response has no sessionId, so name it in _meta.
		return acpsdk.ResumeSessionResponse{Meta: toMeta(map[string]any{"sessionId": resp.SessionId})}, nil
	}
	return acpsdk.ResumeSessionResponse{}, nil
}

// forkSessionLocal implements session/fork (RFD session-fork). It writes a
// child of the source session into a new file and opens it under the child's
// id; the source file is only read. The fork point defaults to the parent's
// forkable leaf (the newest entry not mid tool call); fir's extension
// _meta.at names an explicit entry instead. The child's history is a
// byte-identical prefix of the parent's, so provider prompt caches hit.
func (pa *firAgent) forkSessionLocal(ctx context.Context, params ForkSessionRequest) (string, *firSession, error) {
	parentID := string(params.SessionId)
	if parentID == "" {
		return "", nil, fmt.Errorf("sessionId is required")
	}
	cwd := params.Cwd
	if cwd == "" {
		cwd = defaultPromptCwd()
	}
	at, _ := params.Meta["at"].(string)

	var sourcePath string
	if live := pa.lookupSession(parentID); live != nil && live.session.SessionStore != nil {
		sourcePath = live.session.SessionStore.GetSessionFile()
		if at == "" {
			at = live.session.SessionStore.ForkableLeafID()
		}
	} else {
		sourcePath = pa.resolveSessionFilePath(parentID, cwd)
	}
	if sourcePath == "" {
		return "", nil, fmt.Errorf("session %q not found", parentID)
	}
	if at == "" {
		at = store.ForkableLeafIDOfFile(sourcePath)
	}
	if at == "" {
		return "", nil, fmt.Errorf("session %q has no entry to fork at", parentID)
	}

	childPath, childID, err := forkSessionAt(sourcePath, at, cwd, store.DefaultSessionDir(resolveAgentDir(), cwd))
	if err != nil {
		return "", nil, err
	}
	var meta map[string]any
	for k, v := range params.Meta {
		if k != "at" {
			if meta == nil {
				meta = map[string]any{}
			}
			meta[k] = v
		}
	}
	entry, _, err := pa.openSession(ctx, childID, &clientSetup{
		cwd: params.Cwd, mcpServers: params.McpServers, meta: meta, transcript: childPath,
	})
	if err != nil {
		return "", nil, err
	}
	return childID, entry, nil
}

// UnstableForkSession satisfies acpsdk's experimental agent interface for
// session/fork; fir's dispatch table (conn.go) routes the method itself.
func (pa *firAgent) UnstableForkSession(ctx context.Context, params acpsdk.UnstableForkSessionRequest) (acpsdk.UnstableForkSessionResponse, error) {
	var req ForkSessionRequest
	raw, err := json.Marshal(params)
	if err == nil {
		err = json.Unmarshal(raw, &req)
	}
	if err != nil {
		return acpsdk.UnstableForkSessionResponse{}, err
	}
	childID, _, err := pa.forkSessionLocal(ctx, req)
	if err != nil {
		return acpsdk.UnstableForkSessionResponse{}, err
	}
	return acpsdk.UnstableForkSessionResponse{SessionId: acpsdk.SessionId(childID)}, nil
}
