package extension

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/kfet/agent"
	"github.com/kfet/fir/pkg/ai"
	"github.com/kfet/fir/pkg/models"
	"github.com/kfet/fir/pkg/sections"
	"github.com/kfet/fir/pkg/session"
	"github.com/kfet/fir/pkg/session/store"
)

// SessionBridge implements BridgeAPI directly on top of a session.AgentSession.
// It is the concrete adapter used in production so that external process
// extensions can call back into the running session without going through
// the (now removed) Go extension layer.
type SessionBridge struct {
	session  *session.AgentSession
	mu       sync.Mutex // protects extTools and RegisterTool/UnregisterExtensionTools
	extTools []string   // names of tools registered by extensions

	restartMu sync.RWMutex
	restartFn RestartFn
	// pendingRestart records the most recent RestartSession request,
	// captured synchronously before the in-flight turn is aborted —
	// including the queued messages taken off the agent so the abort cannot
	// drain them into the history that is about to be discarded. Every mode
	// consumes it via TakePendingRestart once the aborted turn has unwound.
	pendingRestart *RestartRequest
	// lastRestartPrompt is the prompt of the last consumed restart; it
	// starts the new session and must not be carried as unanswered when
	// that session hands off again.
	lastRestartPrompt string
	// lastCarried identifies the messages the last restart carried over
	// (see carryKey). A message is carried at most once: if a carried
	// message asks for a handoff, re-carrying it would loop forever. It is
	// replaced on every restart, so it never grows past one carry.
	lastCarried map[string]struct{}

	reloadMu      sync.RWMutex
	reloadFn      func(name string) error
	loadSessionFn func(name, path string) error

	reloadMCPMu sync.RWMutex
	reloadMCPFn func() (ReloadMCPResult, error)

	listExtMu sync.RWMutex
	listExtFn func() []ExtensionInfo

	// Version and Mode are passed through into Introspect results.
	// Populated by Setup.
	Version string
	Mode    string
}

// NewSessionBridge creates a SessionBridge wrapping the given session.
func NewSessionBridge(session *session.AgentSession) *SessionBridge {
	return &SessionBridge{session: session}
}

// Introspect returns an introspection snapshot for the bound session.
func (b *SessionBridge) Introspect() session.Introspection {
	return b.session.Introspect(session.IntrospectOptions{
		Version: b.Version,
		Mode:    b.Mode,
	})
}

// GetObservableStore returns the session's observable cards store, or
// nil if the session isn't fully constructed (matches the nil pattern
// of GetSessionFile / GetSessionID on this bridge).
func (b *SessionBridge) GetObservableStore() *store.ObservableStore {
	if b.session == nil || b.session.SessionStore == nil {
		return nil
	}
	return b.session.SessionStore.Observables()
}

var _ BridgeAPI = (*SessionBridge)(nil)

func (b *SessionBridge) Exec(command string, args []string) (ExecResult, error) {
	cmd := exec.Command(command, args...)
	stdout, err := cmd.Output()
	result := ExecResult{Stdout: string(stdout)}
	if exitErr, ok := err.(*exec.ExitError); ok {
		result.Stderr = string(exitErr.Stderr)
		result.ExitCode = exitErr.ExitCode()
		return result, nil
	}
	if err != nil {
		return ExecResult{}, err
	}
	return result, nil
}

func (b *SessionBridge) SendMessage(spec CustomMessageSpec, opts *SendMessageOptions) {
	raw, err := json.Marshal(spec.Content)
	if err != nil {
		return
	}
	b.session.SessionStore.AppendCustomEntry(spec.CustomType, raw)

	if opts != nil && opts.DeliverAs != "" {
		cm := &store.CustomMessage{
			Role:       "custom",
			CustomType: spec.CustomType,
			Content:    spec.Content,
			Display:    spec.Display,
			Timestamp:  time.Now().UnixMilli(),
		}
		msg := agent.AgentMessage{Custom: cm}
		switch opts.DeliverAs {
		case "steer":
			b.session.Agent.Steer(msg)
		case "followUp":
			b.session.Agent.FollowUp(msg)
		}
	}

	if opts != nil && opts.TriggerTurn {
		go func() { _ = b.session.Agent.Continue() }()
	}
}

func (b *SessionBridge) SendUserMessage(content string, opts *SendUserMessageOptions) {
	deliverAs := ""
	if opts != nil {
		deliverAs = opts.DeliverAs
	}
	// "abort" is the out-of-band ESC equivalent: cancel the in-flight run
	// context (propagating to any stuck/hung tool call) without killing the
	// session. It carries no content and never enqueues a message.
	if deliverAs == "abort" {
		if b.session != nil && b.session.Agent != nil {
			b.session.Abort()
		}
		return
	}
	// Steer and followUp only queue into a running loop; with no run in
	// progress they would sit unseen until some later prompt. Treat them as
	// a plain prompt then (Prompt itself still queues if a run starts in
	// the meantime).
	if deliverAs != "" && !b.session.IsStreaming() {
		deliverAs = ""
	}
	msg := agent.AgentMessage{
		Message: ai.NewUserMsg(content, time.Now().UnixMilli()),
	}
	switch deliverAs {
	case "steer":
		b.session.Agent.Steer(msg)
	case "followUp":
		b.session.Agent.FollowUp(msg)
	default:
		go func() { _ = b.session.Prompt(content) }()
	}
}

// SetSessionName applies an extension-provided name as a generated name:
// it never replaces a name the user or an ACP client chose.
func (b *SessionBridge) SetSessionName(name string) {
	b.session.SetGeneratedSessionName(name)
}

// PendingSteers returns the number of queued, undelivered steering messages.
func (b *SessionBridge) PendingSteers() int {
	if b.session == nil || b.session.Agent == nil {
		return 0
	}
	return b.session.Agent.SteeringQueueLen()
}

func (b *SessionBridge) GetSessionName() string {
	return b.session.GetSessionName()
}

// GetSessionFile returns the absolute path to the session's JSONL transcript,
// or "" for in-memory sessions. See BridgeAPI for full semantics.
func (b *SessionBridge) GetSessionFile() string {
	if b.session == nil || b.session.SessionStore == nil {
		return ""
	}
	return b.session.SessionStore.GetSessionFile()
}

// GetSessionID returns the unique identifier for the current session.
func (b *SessionBridge) GetSessionID() string {
	if b.session == nil || b.session.SessionStore == nil {
		return ""
	}
	return b.session.SessionStore.GetSessionID()
}

func (b *SessionBridge) SetLabel(entryID, label string) {
	b.session.SessionStore.AppendLabelChange(entryID, label)
}

func (b *SessionBridge) ClearLabel(entryID string) {
	b.session.SessionStore.AppendLabelChange(entryID, "")
}

func (b *SessionBridge) SetModel(model *ai.Model) bool {
	mr := b.session.ModelRegistryRef()
	// Extensions pass only provider+id over RPC. Resolve the full catalog
	// entry (API, base URL, context window…) or the next turn would run
	// against a skeleton model. Unknown models are refused.
	if mr != nil {
		full := mr.Find(model.Provider, model.ID)
		if full == nil {
			return false
		}
		model = full
	}
	if mr != nil && mr.GetApiKey(model) == "" && !mr.IsKeyless(model.Provider) {
		return false
	}
	if err := b.session.SetModel(model); err != nil {
		return false
	}
	return true
}

// GetAvailableModels returns the session registry's live-and-authed model
// set. Returns nil when the session has no model registry.
func (b *SessionBridge) GetAvailableModels() []*ai.Model {
	if b.session == nil {
		return nil
	}
	mr := b.session.ModelRegistryRef()
	if mr == nil {
		return nil
	}
	return mr.GetAvailable()
}

// GetProviderModelIDs returns every model ID the session registry defines
// for provider, live or not. Nil when the session has no model registry.
func (b *SessionBridge) GetProviderModelIDs(provider string) []string {
	if b.session == nil {
		return nil
	}
	mr := b.session.ModelRegistryRef()
	if mr == nil {
		return nil
	}
	var ids []string
	for _, m := range mr.GetAll() {
		if string(m.Provider) == provider {
			ids = append(ids, m.ID)
		}
	}
	return ids
}

// GetClientVersion resolves the pin through the session's model registry so
// a hot-applied catalog overlay takes effect without a restart. Falls back to
// the compiled-in floor when there is no registry.
func (b *SessionBridge) GetClientVersion(key string) string {
	if b.session != nil {
		if mr := b.session.ModelRegistryRef(); mr != nil {
			return mr.ClientVersion(key)
		}
	}
	return models.DefaultClientVersions().Get(key)
}

func (b *SessionBridge) ContinueSession() error {
	go func() { _ = b.session.Agent.Continue() }()
	return nil
}

func (b *SessionBridge) SideQuery(question string, opts *session.SideQueryOptions) (string, error) {
	return b.session.SideQuery(context.Background(), question, opts)
}

func (b *SessionBridge) SideQueryStream(question string, opts *session.SideQueryOptions, onDelta func(session.SideQueryDelta)) (session.SideQueryResult, error) {
	return b.session.SideQueryStream(context.Background(), question, opts, onDelta)
}

// SetSessionData / GetSessionData on SessionBridge are no-ops: the real
// per-extension routing is done by Bridge.handleInbound, which calls
// Bridge.SetSessionData / Bridge.GetSessionData directly.
func (b *SessionBridge) SetSessionData(_, _ string)             {}
func (b *SessionBridge) GetSessionData(_ string) (string, bool) { return "", false }

// CallTool executes a registered tool by name and returns its result.
// It looks up the tool in the agent's current tool set and calls its
// Execute function directly.
func (b *SessionBridge) CallTool(ctx context.Context, name string, params map[string]any) (ToolResult, error) {
	tools := b.session.GetTools()
	tool, found := tools.Get(name)
	if !found {
		tool, found = b.deferredTool(name)
	}
	if !found {
		return ToolResult{
			Content: []ai.ToolResultContent{{Type: ai.ContentTypeText, Text: fmt.Sprintf("tool %q not found. Available tools: %s", name, strings.Join(tools.Names(), ", "))}},
			IsError: true,
		}, nil
	}

	if tool.Execute == nil {
		return ToolResult{
			Content: []ai.ToolResultContent{{Type: ai.ContentTypeText, Text: fmt.Sprintf("tool %q has no execute function", name)}},
			IsError: true,
		}, nil
	}

	if params == nil {
		params = make(map[string]any)
	}

	// Mark this as an internal, re-entrant tool call so the default MCP
	// tool-call timeout is NOT applied here: the caller (pipe/wait/aside or
	// another extension) governs the deadline itself, and a step declaring
	// timeout=-1 must be able to run an MCP tool arbitrarily long.
	ctx = session.WithInternalToolCall(ctx)

	result, err := tool.Execute(ctx, fmt.Sprintf("ext-call-%s", name), params, nil)
	if err != nil {
		return ToolResult{}, err
	}

	return ToolResult{
		Content: result.Content,
		IsError: result.IsError,
		Details: detailsAsMap(result.Details),
		Meta:    result.Meta,
	}, nil
}

// detailsAsMap converts an AgentToolResult.Details value (any) into the
// map[string]any wire shape of extension ToolResult.Details. Non-map values
// (e.g. typed detail structs) are converted via a JSON round-trip; values
// that cannot be represented as a JSON object yield nil.
func detailsAsMap(details any) map[string]any {
	if details == nil {
		return nil
	}
	if m, ok := details.(map[string]any); ok {
		return m
	}
	raw, err := json.Marshal(details)
	if err != nil {
		return nil
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil
	}
	return m
}

// ListTools returns info about all registered tools.
func (b *SessionBridge) ListTools() []ToolInfo {
	var infos []ToolInfo
	add := func(t agent.AgentTool, server string) {
		var params map[string]any
		if m, ok := t.Tool.Parameters.(map[string]any); ok {
			params = m
		}
		infos = append(infos, ToolInfo{
			Name:        t.Tool.Name,
			Description: t.Tool.Description,
			Parameters:  params,
			Deferred:    server != "",
			Server:      server,
		})
	}
	for _, t := range b.session.GetTools().Slice() {
		add(t, "")
	}
	deferred := b.session.DeferredMCPTools()
	servers := make([]string, 0, len(deferred))
	for name := range deferred {
		servers = append(servers, name)
	}
	sort.Strings(servers)
	for _, server := range servers {
		for _, t := range deferred[server] {
			add(t, server)
		}
	}
	return infos
}

// deferredTool finds a tool of a deferred MCP server by its full name.
func (b *SessionBridge) deferredTool(name string) (agent.AgentTool, bool) {
	for _, tools := range b.session.DeferredMCPTools() {
		for _, t := range tools {
			if t.Name == name {
				return t, true
			}
		}
	}
	return agent.AgentTool{}, false
}

// BranchTo implements BridgeAPI.
func (b *SessionBridge) BranchTo(entryID, summary, ifLeaf string) error {
	return b.session.BranchTo(entryID, summary, ifLeaf)
}

func (b *SessionBridge) PrependContext(content string) {
	b.session.PrependContext(content)
}

// RegisterTool adds an externally-defined tool to the session's agent.
// The tool is wrapped with the session's hook interceptors so that
// hook/tool_call interception still fires for it.
func (b *SessionBridge) RegisterTool(def ToolDefinition) {
	b.mu.Lock()
	defer b.mu.Unlock()
	at := agent.AgentTool{
		Tool: ai.Tool{
			Name:        def.Name,
			Description: def.Description,
			Parameters:  def.Parameters,
		},
		DisplayHint: def.DisplayHint,
		Execute: func(ctx context.Context, toolCallID string, params map[string]any, onUpdate agent.AgentToolUpdateCallback) (agent.AgentToolResult, error) {
			// Wire the agent's progress callback to the Bridge so that
			// inbound report_progress calls reach the right place.
			if def.Bridge != nil && onUpdate != nil {
				fn := func(msg string) {
					go onUpdate(agent.AgentToolResult{StatusMessage: msg})
				}
				def.Bridge.activeReportProgress.Store(&fn)
				defer def.Bridge.activeReportProgress.Store(nil)
			}

			r, err := def.Execute(ToolContext{
				Context:    ctx,
				ToolCallID: toolCallID,
				Params:     params,
			})
			if err != nil {
				return agent.AgentToolResult{}, err
			}
			return agent.AgentToolResult{
				Content: r.Content,
				IsError: r.IsError,
				Details: r.Details,
				Meta:    r.Meta,
			}, nil
		},
	}

	// Wrap with session hooks so the hook/tool_call interceptor fires.
	wrapped := b.session.WrapToolsWithHooks([]agent.AgentTool{at})

	b.session.Agent.UpdateTools(func(ts *agent.ToolSet) {
		ts.Add(wrapped[0])
	})

	b.extTools = append(b.extTools, def.Name)
}

// UnregisterExtensionTools removes all tools previously registered by extensions.
// Called during reload to prevent duplicate tool names.
func (b *SessionBridge) UnregisterExtensionTools() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.extTools) == 0 {
		return
	}
	names := b.extTools
	b.session.Agent.UpdateTools(func(ts *agent.ToolSet) {
		for _, name := range names {
			ts.Remove(name)
		}
	})
	b.extTools = nil
}

// removeExtensionTools removes only the named extension tools from the
// session's tool set, leaving every other extension's tools intact. It is
// the targeted counterpart to UnregisterExtensionTools and is intentionally
// unexported: only Manager.ReloadOne (same package) reaches it, via a type
// assertion, so no caller-visible "unregister by name" surface is added.
func (b *SessionBridge) removeExtensionTools(names []string) {
	if len(names) == 0 {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	remove := make(map[string]bool, len(names))
	for _, n := range names {
		remove[n] = true
	}
	b.session.Agent.UpdateTools(func(ts *agent.ToolSet) {
		for _, name := range names {
			ts.Remove(name)
		}
	})
	kept := b.extTools[:0]
	for _, n := range b.extTools {
		if !remove[n] {
			kept = append(kept, n)
		}
	}
	b.extTools = kept
}

// ReportProgress is a no-op on the shared SessionBridge.
// Bridge.handleInbound calls the active progress reporter directly.
func (b *SessionBridge) ReportProgress(message string) {}

// RestartFn is set by the active mode to perform a session restart with
// mode-specific UI cleanup. When nil, RestartSession returns an error.
//
// The function is invoked from a fresh goroutine *after* the in-flight
// stream has been aborted. It carries no arguments: the request (prompt,
// prepend context and carried queued messages) is consumed with
// TakePendingRestart, after waiting for the aborted turn to unwind. A mode
// that drives the restart inline (ACP) registers a no-op so that
// RestartSession reports the feature as supported. See
// InteractiveMode.handleHandoff.
type RestartFn func()

// SetRestartFn registers a mode-specific restart handler. Pass nil to
// remove. Safe to call after the bridge is in use; the field is read on
// every RestartSession call.
func (b *SessionBridge) SetRestartFn(fn RestartFn) {
	b.restartMu.Lock()
	b.restartFn = fn
	b.restartMu.Unlock()
}

// RestartSession takes the queued messages off the agent, aborts the
// in-flight stream synchronously and schedules the mode's restart (session
// clear + optional prepend-context + prompt submission + carried queue)
// asynchronously. Returns an error when no RestartFn is registered (the
// current mode does not support restart).
func (b *SessionBridge) RestartSession(prompt, prependContext string, wait bool) error {
	b.restartMu.RLock()
	fn := b.restartFn
	b.restartMu.RUnlock()
	if fn == nil {
		return fmt.Errorf("session restart is not supported in this mode")
	}
	// Record the request synchronously BEFORE the abort, and take the
	// queues with it: an aborted run drains queued follow-ups into the old
	// history, which the restart then erases. This store happens-before
	// Abort, which happens-before the in-flight Prompt() returns, so an
	// inline consumer (ACP) always observes it without racing fn.
	req := &RestartRequest{Prompt: prompt, PrependContext: prependContext, Wait: wait, requestedAt: time.Now().UnixMilli()}
	b.restartMu.Lock()
	if wait {
		if n := b.unansweredCountLocked(); n > 0 {
			b.restartMu.Unlock()
			return fmt.Errorf("%w: %d user message(s) not answered yet. Answer the user's last message as text, then call self_handoff again", ErrUnansweredWait, n)
		}
	}
	if b.session != nil && b.session.Agent != nil {
		req.Carried = b.session.TakeQueuedMessages()
	}
	if prev := b.pendingRestart; prev != nil && len(prev.Carried) > 0 {
		// A superseded, unconsumed restart still owns earlier queued
		// messages; keep them, ahead of anything queued since.
		req.Carried = append(prev.Carried, req.Carried...)
	}
	b.pendingRestart = req
	b.restartMu.Unlock()
	// Abort synchronously so the tool-result writeback for the calling
	// extension tool is short-circuited and never lands in the session.
	if b.session != nil && b.session.Agent != nil {
		b.session.Abort()
	}
	// The rest must run on a goroutine: the bridge dispatch goroutine is
	// holding the JSON-RPC handler open, and the mode callback may need
	// to acquire UI locks that the dispatcher must not block on.
	go fn()
	return nil
}

// ErrUnansweredWait refuses a wait restart while the user is owed an answer:
// the new session would be told to do nothing and the user never answered.
var ErrUnansweredWait = errors.New("cannot hand off with next_step=wait")

// unansweredCountLocked counts the user messages a restart would carry:
// unanswered history plus queued messages. Caller holds restartMu.
func (b *SessionBridge) unansweredCountLocked() int {
	if b.session == nil || b.session.Agent == nil {
		return 0
	}
	a := b.session.Agent
	st := a.State()
	msgs := st.Messages
	// The agent applies events asynchronously: the assistant message that
	// answers and calls the tool may still be the stream message.
	if st.StreamMessage != nil {
		msgs = append(msgs[:len(msgs):len(msgs)], *st.StreamMessage)
	}
	n := len(unansweredUserMessages(msgs, b.lastRestartPrompt, b.lastCarried))
	return n + a.SteeringQueueLen() + a.FollowUpQueueLen()
}

// unansweredUserMessages returns the plain user messages that follow the
// last completed assistant message carrying text — the ones the user has not
// had an answer to yet. Tool-call-only, aborted and errored assistant
// messages do not count as an answer. Injected [SYS_EXT] context and the
// previous handoff's prompt (skip) are machinery, not the user speaking, so
// a chained handoff does not replay them.
func unansweredUserMessages(msgs []agent.AgentMessage, skip string, carried map[string]struct{}) []agent.AgentMessage {
	start := 0
	for i := len(msgs) - 1; i >= 0; i-- {
		m := msgs[i]
		if am := m.AsAssistant(); m.Custom == nil && am != nil &&
			am.StopReason != ai.StopReasonAborted && am.StopReason != ai.StopReasonError &&
			strings.TrimSpace(m.Text()) != "" {
			start = i + 1
			break
		}
	}
	var out []agent.AgentMessage
	for _, m := range msgs[start:] {
		u := m.AsUser()
		if m.Custom != nil || u == nil {
			continue
		}
		if text, ok := u.Content.(string); ok && (strings.HasPrefix(text, "[SYS_EXT]") || strings.HasPrefix(text, session.RestartPromptPrefix) || sections.IsUpdate(text) || (skip != "" && text == skip)) {
			continue
		}
		if _, done := carried[carryKey(m)]; done {
			continue
		}
		out = append(out, m)
	}
	return out
}

// CarriedNote prefixes a message that started the turn which handed off.
// The model already acted on it — the handoff included — so without the
// note the new session repeats the handoff it asks for.
const CarriedNote = "(Sent before the context handoff, which has already happened. Do not hand off again for this message.)"

// withCarriedNote returns m with CarriedNote before its content, keeping the
// timestamp.
func withCarriedNote(m agent.AgentMessage) agent.AgentMessage {
	u := m.AsUser()
	content := u.Content
	note := CarriedNote + "\n\n"
	switch c := u.Content.(type) {
	case string:
		if strings.HasPrefix(c, note) {
			return m
		}
		content = note + c
	case []any:
		if len(c) > 0 && c[0] == any(ai.TextContent{Type: "text", Text: note}) {
			return m
		}
		content = append([]any{ai.TextContent{Type: "text", Text: note}}, c...)
	}
	return agent.NewAgentMessage(ai.NewUserMsg(content, u.Timestamp))
}

// carryKey identifies a carried user message by content and timestamp. A
// carried message keeps its timestamp, so it is recognised in the new
// session; a later message that merely repeats its text is a new message.
func carryKey(m agent.AgentMessage) string {
	if u := m.AsUser(); u != nil {
		if b, err := json.Marshal(u); err == nil {
			return string(b)
		}
	}
	return ""
}

// RestartRequest is a captured RestartSession request awaiting consumption.
type RestartRequest struct {
	Prompt         string
	PrependContext string
	// Wait is set when the caller asked the new session to wait for the
	// user. If messages are carried anyway, Prompt is replaced with
	// session.CarriedAnswerPrompt so the new session answers them.
	Wait bool
	// Carried holds the messages that were queued (steering first, then
	// follow-ups, each in enqueue order) when the restart was requested.
	// They belong to the new session: deliver them after Prompt.
	Carried []agent.AgentMessage
	// requestedAt (Unix ms) splits unanswered history: messages newer than
	// the request arrived while the aborted turn unwound, after Carried.
	requestedAt int64
}

// PromptFor returns the prompt that starts the new session when carried
// messages are delivered after it: a wait prompt would tell the new session
// to do nothing while the user is owed an answer, so it is replaced.
func (r RestartRequest) PromptFor(carried []agent.AgentMessage) string {
	if r.Wait && len(carried) > 0 {
		return session.CarriedAnswerPrompt(len(carried))
	}
	return r.Prompt
}

// TakePendingRestart returns and clears any restart request recorded by
// RestartSession. Modes call this after the aborted turn unwinds (agent
// idle): only then is history settled — the agent applies events to its
// state asynchronously — so this is where the unanswered user messages that
// started the turn are read from history. They are prepended to Carried,
// ahead of the queued messages, because the restart erases history. Returns
// ok=false when no restart is pending (e.g. already consumed).
func (b *SessionBridge) TakePendingRestart() (RestartRequest, bool) {
	b.restartMu.Lock()
	defer b.restartMu.Unlock()
	if b.pendingRestart == nil {
		return RestartRequest{}, false
	}
	req := *b.pendingRestart
	b.pendingRestart = nil
	if b.session != nil && b.session.Agent != nil {
		var before, after []agent.AgentMessage
		for _, m := range unansweredUserMessages(b.session.Agent.State().Messages, b.lastRestartPrompt, b.lastCarried) {
			if m.AsUser().Timestamp > req.requestedAt {
				after = append(after, m)
			} else {
				before = append(before, withCarriedNote(m))
			}
		}
		req.Carried = append(append(before, req.Carried...), after...)
	}
	b.lastRestartPrompt = req.Prompt
	b.lastCarried = make(map[string]struct{}, len(req.Carried))
	for _, m := range req.Carried {
		b.lastCarried[carryKey(m)] = struct{}{}
	}
	return req, true
}

// SetReloadFn registers the targeted single-extension reload handler. It is
// wired by the extension Manager at Start so that the inbound
// reload_extension RPC can delegate back into Manager.ReloadOne. Pass nil to
// remove. Mirrors SetRestartFn.
func (b *SessionBridge) SetReloadFn(fn func(name string) error) {
	b.reloadMu.Lock()
	b.reloadFn = fn
	b.reloadMu.Unlock()
}

// ReloadExtension delegates to the manager-registered reload handler to
// reload exactly one extension by name. Returns an error when no handler is
// registered (reload unsupported) or the manager refuses the reload.
func (b *SessionBridge) ReloadExtension(name string) error {
	b.reloadMu.RLock()
	fn := b.reloadFn
	b.reloadMu.RUnlock()
	if fn == nil {
		return fmt.Errorf("extension reload is not supported in this session")
	}
	return fn(name)
}

// SetLoadSessionFn registers the session-only extension loader, wired by the
// extension Manager at Start so the reload_extension RPC with a path can
// delegate into Manager.LoadSessionExtension. Pass nil to remove.
func (b *SessionBridge) SetLoadSessionFn(fn func(name, path string) error) {
	b.reloadMu.Lock()
	b.loadSessionFn = fn
	b.reloadMu.Unlock()
}

// LoadSessionExtension loads the script at path into this session only.
func (b *SessionBridge) LoadSessionExtension(name, path string) error {
	b.reloadMu.RLock()
	fn := b.loadSessionFn
	b.reloadMu.RUnlock()
	if fn == nil {
		return fmt.Errorf("session-only extension loading is not supported in this session")
	}
	return fn(name, path)
}

// SetListExtensionsFn registers the loaded-extension lister. Wired by the
// extension Manager at Start so the inbound list_extensions RPC can report
// what is actually running. Pass nil to remove. Mirrors SetReloadFn.
func (b *SessionBridge) SetListExtensionsFn(fn func() []ExtensionInfo) {
	b.listExtMu.Lock()
	b.listExtFn = fn
	b.listExtMu.Unlock()
}

// ListExtensions reports the extensions currently running in this session.
// Returns nil when no manager is wired (reload/introspection unsupported).
func (b *SessionBridge) ListExtensions() []ExtensionInfo {
	b.listExtMu.RLock()
	fn := b.listExtFn
	b.listExtMu.RUnlock()
	if fn == nil {
		return nil
	}
	return fn()
}

// ReloadResources schedules a deferred skills/system-prompt/model-registry
// reload on the session (see session.AgentSession.RequestResourceReload).
func (b *SessionBridge) ReloadResources() error {
	if b.session == nil {
		return fmt.Errorf("resource reload is not supported in this session")
	}
	b.session.RequestResourceReload()
	return nil
}

// SetReloadMCPFn registers the MCP reload handler. It is wired by app.go at
// session setup so that the inbound reload_mcp RPC can re-read config from
// disk and apply it to the running MCP manager. Pass nil to remove.
// Mirrors SetReloadFn.
func (b *SessionBridge) SetReloadMCPFn(fn func() (ReloadMCPResult, error)) {
	b.reloadMCPMu.Lock()
	b.reloadMCPFn = fn
	b.reloadMCPMu.Unlock()
}

// ReloadMCP delegates to the registered MCP reload handler to re-read config
// from disk and apply changes. Returns an error when no handler is registered
// (MCP reload unsupported).
func (b *SessionBridge) ReloadMCP() (ReloadMCPResult, error) {
	b.reloadMCPMu.RLock()
	fn := b.reloadMCPFn
	b.reloadMCPMu.RUnlock()
	if fn == nil {
		return ReloadMCPResult{}, fmt.Errorf("MCP reload is not supported in this session")
	}
	return fn()
}
