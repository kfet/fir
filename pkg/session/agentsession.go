// Ported from: packages/coding-agent/src/core/agent-session.ts
// Upstream hash: 1caadb2e
package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/kfet/agent"
	"github.com/kfet/agent/tools"
	"github.com/kfet/ai/overflow"
	"github.com/kfet/fir/pkg/ai"
	"github.com/kfet/fir/pkg/config"
	firlog "github.com/kfet/fir/pkg/log"
	"github.com/kfet/fir/pkg/mcp"
	"github.com/kfet/fir/pkg/models"
	"github.com/kfet/fir/pkg/resources"
	"github.com/kfet/fir/pkg/sections"
	"github.com/kfet/fir/pkg/session/store"
	"github.com/kfet/pinexec"
)

// ============================================================================
// Types
// ============================================================================

// ParsedSkillBlock represents a parsed skill block from a user message.
type ParsedSkillBlock struct {
	Name        string
	Location    string
	Content     string
	UserMessage string // empty if no user message after the skill block
}

// skillBlockRe matches a skill block in message text.
var skillBlockRe = regexp.MustCompile(`(?s)^<skill name="([^"]+)" location="([^"]+)">\n(.*?)\n</skill>(?:\n\n([\s\S]+))?$`)

// ParseSkillBlock parses a skill block from message text.
// Returns nil if the text doesn't contain a skill block.
func ParseSkillBlock(text string) *ParsedSkillBlock {
	m := skillBlockRe.FindStringSubmatch(text)
	if m == nil {
		return nil
	}
	userMsg := ""
	if len(m) > 4 {
		userMsg = strings.TrimSpace(m[4])
	}
	return &ParsedSkillBlock{
		Name:        m[1],
		Location:    m[2],
		Content:     m[3],
		UserMessage: userMsg,
	}
}

// CompactionResult is the result of a compaction operation (mirrors compaction.CompactionResult).
type CompactionResultInfo struct {
	Summary          string
	FirstKeptEntryID string
	TokensBefore     int
}

// CompactionInfo contains pre-run statistics about what a compaction will process.
// It is returned by GetStats and included in auto_compaction_start events.
type CompactionInfo struct {
	// MessagesToSummarize is the number of messages that will be sent to the LLM.
	MessagesToSummarize int
	// TokensBefore is the estimated context token count before compaction.
	TokensBefore int
}

// CompactionRunner handles compaction logic. This decouples agentsession from the compaction package.
type CompactionRunner interface {
	// IsEnabled reports whether auto-compaction is turned on in settings.
	IsEnabled() bool
	// ShouldCompact checks if compaction should trigger.
	ShouldCompact(contextTokens, contextWindow int) bool
	// GetStats returns pre-run information about what a compaction would process
	// without running any LLM calls. Returns nil if there is nothing to compact.
	GetStats(session *AgentSession) *CompactionInfo
	// RunCompaction performs compaction and returns the result.
	// customInstructions overrides the compaction prompt; pass "" to use settings default.
	// ctx may be cancelled to abort the compaction (e.g. when the user presses Escape).
	// Attach a CompactionProgressFunc via WithCompactionProgress to receive streaming updates.
	RunCompaction(ctx context.Context, session *AgentSession, customInstructions string) (*CompactionResultInfo, error)
}

// AgentSessionEvent is an event emitted by the AgentSession.
// It wraps the core AgentEvent with session-specific events.
type AgentSessionEvent struct {
	// Embedded agent event (nil for session-only events)
	AgentEvent *agent.AgentEvent

	// Session-specific event types
	Type string // agent event type, or "auto_compaction_start", "auto_compaction_end", etc.

	// Auto-compaction fields
	CompactionResult *CompactionResultInfo
	CompactionReason string // "threshold" or "overflow"
	Aborted          bool
	WillRetry        bool
	ErrorMessage     string

	// CompactionInfo is set on auto_compaction_start to give the UI
	// upfront visibility into what will be compacted.
	CompactionInfo *CompactionInfo

	// SessionName is set on "session_named" events.
	SessionName string

	// PlanEntries is set on "plan_update" events.
	PlanEntries []agent.PlanEntry
	// PlanTitle is set on "plan_update" events.
	PlanTitle string
	// PlanMetadata is set on "plan_update" events.
	PlanMetadata map[string]string
}

// AgentSessionEventListener receives session events.
type AgentSessionEventListener func(AgentSessionEvent)

// PromptOptions configure how a prompt is sent.
type PromptOptions struct {
	Images            []ai.ImageContent
	ExpandTemplates   bool   // default: true
	StreamingBehavior string // "steer" or "followUp"
}

// AgentSessionOptions configures a new AgentSession.
// ToolCallInterceptor is called before a tool executes.
// Return non-nil to block the tool call.
type ToolCallInterceptor func(toolCallID, toolName string, input map[string]any) *ToolCallBlock

// ToolCallBlock indicates a tool call was blocked.
type ToolCallBlock struct {
	Reason string
}

// ToolResultInterceptor is called after a tool executes.
// Return non-nil to modify the result.
type ToolResultInterceptor func(toolCallID, toolName string, input map[string]any, content []ai.ToolResultContent, details any, isError bool) *ToolResultModification

// ToolResultModification modifies a tool result.
type ToolResultModification struct {
	Content []ai.ToolResultContent
	Details any
	IsError *bool
}

// UsageTracker records feature usage events. Implementations must be safe
// for concurrent use.
type UsageTracker interface {
	RecordToolUse(toolName string)
	RecordSlashCommand(name string)
}

// AgentSessionHooks provides optional hooks for external systems (e.g., extensions).
type AgentSessionHooks struct {
	// OnToolCall is called before each tool execution. Return non-nil to block.
	OnToolCall ToolCallInterceptor
	// OnToolResult is called after each tool execution. Return non-nil to modify result.
	OnToolResult ToolResultInterceptor
	// ResolveModelEndpoint is called once when a model is selected for
	// inference (see SetModel). It lets a provider extension correct the
	// model's endpoint on-demand or veto it. Return nil for no change.
	ResolveModelEndpoint ModelEndpointResolver
	// BeforeTurn runs before every turn a prompt, carried prompt or injected
	// message starts, after extensions finished loading. Extensions use it to
	// bring back children stopped while the session sat idle.
	BeforeTurn func()
}

// awaitTurnReady is the single gate in front of every turn: it waits for
// extensions to finish loading, then runs the BeforeTurn hook.
func (s *AgentSession) awaitTurnReady() {
	if s.extReady != nil {
		<-s.extReady
	}
	if h := s.hooks.Load(); h != nil && h.BeforeTurn != nil {
		h.BeforeTurn()
	}
}

// ModelEndpointCorrection is an optional adjustment to a model at selection
// time, returned by a ModelEndpointResolver. Zero fields mean "no change".
type ModelEndpointCorrection struct {
	BaseURL  string // override model.BaseURL when non-empty
	API      string // override model.API when non-empty
	Callable *bool  // when non-nil and false, the selection is refused
}

// ModelEndpointResolver resolves/adjusts a model's endpoint when it is
// selected for inference. Returns nil when there is nothing to change.
type ModelEndpointResolver func(model *ai.Model) *ModelEndpointCorrection

type AgentSessionOptions struct {
	Agent            *agent.Agent
	SessionStore     *store.SessionStore
	SettingsManager  *config.SettingsManager
	ResourceLoader   resources.ResourceLoader
	ModelRegistry    *models.ModelRegistry
	CompactionRunner CompactionRunner
	Cwd              string
	Hooks            *AgentSessionHooks
	UsageTracker     UsageTracker

	// ExtReady, if non-nil, is closed once extensions have finished loading
	// (auth-provider OAuth registrations, ModifyModels hooks, etc.). Prompt
	// blocks on it before starting a turn so the first LLM call after an
	// upgrade — when extension startup is slow because the embedded SDK is
	// re-extracted — sees fully-initialised credentials and headers.
	ExtReady <-chan struct{}

	// sections tracks persistent extension sections. When nil a tracker
	// over the default sections dir is created (with no owners allowed
	// until SetSectionFilter is called).
	sections *sectionTracker
	branches *branchGate

	// MCPConfigured records whether any MCP servers are configured for this
	// session. Used to advertise the default MCP tool-call timeout in the
	// system prompt (MCP tools arrive asynchronously, so this build-time
	// signal is race-free where a live tool-set scan is not).
	MCPConfigured bool

	// DoctorLogPath is the doctor log (~/.config/fir/doctor.jsonl) that
	// client-version-gate records are appended to and read back from.
	// Empty disables gate recording and the gate diagnostic.
	DoctorLogPath string
	// AgentDir is the global config directory; session handles live under it.
	AgentDir string
}

// ============================================================================
// AgentSession
// ============================================================================

// AgentSession is the core abstraction for agent lifecycle and session management.
// It wraps the Agent with session persistence, compaction, tool management, and event routing.
type AgentSession struct {
	interject       interjectState // quick-reply side Q&A; see interject.go
	Agent           *agent.Agent
	SessionStore    *store.SessionStore
	SettingsManager *config.SettingsManager

	resourceLoader   resources.ResourceLoader
	modelRegistry    *models.ModelRegistry
	compactionRunner CompactionRunner
	cwd              string

	// doctorLogPath receives client-version-gate records ("" = off);
	// gateRecorded dedups them per session.
	doctorLogPath string
	gateRecorded  sync.Map

	// Event subscription
	mu             sync.RWMutex
	listeners      map[int]AgentSessionEventListener
	nextListenerID int
	unsubAgent     func()

	// System prompt
	baseSystemPrompt string
	// sysPromptMu serialises system prompt rebuilds (MCP servers trigger
	// them from their own goroutines) and guards baseSystemPrompt.
	sysPromptMu sync.Mutex
	sessionDate string // frozen date for system prompt (YYYY-MM-DD), set once per session

	// resourceReloadPending is set by RequestResourceReload and consumed
	// (exactly once) when the current turn ends or immediately when idle.
	resourceReloadPending atomic.Bool
	// reloadMu serialises Reload and the deferred resource reload, which
	// can run on an extension RPC goroutine when the session is idle.
	reloadMu sync.Mutex

	// Bash execution
	bashCancel   context.CancelFunc
	bashCancelMu sync.Mutex

	// Auto-compaction: tracks the last assistant message for checking on agent_end
	lastAssistantMessage *ai.AssistantMessage

	// autoCompactProgressMu guards autoCompactProgress independently of mu
	// so that event listeners can set it without deadlocking inside emit().
	autoCompactProgressMu sync.Mutex
	autoCompactProgress   CompactionProgressFunc

	// Extension hooks
	// Atomic: extension.Setup installs hooks while MCP startup goroutines
	// already read them.
	hooks atomic.Pointer[AgentSessionHooks]

	// registryModel is the unadjusted registry model the current model was
	// resolved from; resyncModelAuth compares against it to spot a rebuild.
	registryModel atomic.Pointer[ai.Model]
	// modelMu serialises model swaps (SetModel vs resyncModelAuth).
	modelMu sync.Mutex

	// Usage tracking (optional; nil disables tracking)
	usageTracker UsageTracker

	// Plan entries (guarded by mu)
	plan         []agent.PlanEntry
	planTitle    string
	planMetadata map[string]string
	planVersion  int64 // incremented on each UpdatePlan call

	// extReady is closed once extensions have finished loading. Prompt
	// waits on it before starting a turn so the first LLM call after an
	// upgrade sees fully-initialised auth-provider OAuth registrations.
	extReady <-chan struct{}

	// prependMu guards prependInFlight and serialises PrependContext so
	// its duplicate check and append are atomic. prependInFlight holds the
	// texts queued during a run until their message_end, when they reach
	// agent state, so a duplicate is caught in between.
	prependMu       sync.Mutex
	prependInFlight map[string]struct{}

	// sections tracks persistent extension sections (never nil).
	sections *sectionTracker
	branches *branchGate
	mcp      mcpHealthState

	// mcpConfigured records whether MCP servers are configured for this
	// session (see AgentSessionOptions.MCPConfigured).
	mcpConfigured bool

	// state is the persisted per-session settings; see state.go.
	stateMu  sync.Mutex
	saveMu   sync.Mutex
	state    SessionState
	agentDir string
	closed   atomic.Bool
	// status backs the core-owned session/status observable card
	// (see statuscard.go).
	status sessionStatus
}

// WaitExtReady blocks until extensions have finished loading, ctx is done, or
// immediately when no extension-readiness channel was wired (e.g. in tests).
// Prompt gates on this internally; callers that dispatch something other than
// a prompt (such as an extension slash command) need it explicitly.
func (s *AgentSession) WaitExtReady(ctx context.Context) {
	if s.extReady == nil {
		return
	}
	select {
	case <-s.extReady:
	case <-ctx.Done():
	}
}

// NewAgentSession creates a new AgentSession.
func NewAgentSession(opts AgentSessionOptions) *AgentSession {
	s := &AgentSession{
		Agent:            opts.Agent,
		SessionStore:     opts.SessionStore,
		SettingsManager:  opts.SettingsManager,
		resourceLoader:   opts.ResourceLoader,
		modelRegistry:    opts.ModelRegistry,
		compactionRunner: opts.CompactionRunner,
		cwd:              opts.Cwd,
		doctorLogPath:    opts.DoctorLogPath,
		usageTracker:     opts.UsageTracker,
		sessionDate:      time.Now().Format("2006-01-02"),
		extReady:         opts.ExtReady,
		sections:         opts.sections,
		branches:         opts.branches,
		mcpConfigured:    opts.MCPConfigured,
		agentDir:         opts.AgentDir,
	}
	s.state.Runtime.Cwd = opts.Cwd
	s.hooks.Store(opts.Hooks)
	if s.sections == nil {
		s.sections = newSectionTracker(sections.Default())
	}
	s.sections.setDynamic(s.mcpSections)
	if s.branches == nil {
		// Without the agent's ReplaceContext hook a mid-turn request is
		// applied when the run ends.
		s.branches = newBranchGate(s.SessionStore, s.sections)
	}

	// Subscribe to agent events for internal handling
	s.unsubAgent = s.Agent.Subscribe(s.handleAgentEvent)

	// Build system prompt (also pushes it onto the agent — see buildSystemPrompt).
	s.buildSystemPrompt()

	// Publish the initial session/status card (idle or no-model).
	s.initStatus()

	firlog.Debug("agent session created",
		"sessionID", opts.SessionStore.GetSessionID(),
		"hasCompaction", opts.CompactionRunner != nil,
	)

	return s
}

// UsageTracker returns the session's usage tracker, or nil if not set.
func (s *AgentSession) UsageTracker() UsageTracker {
	return s.usageTracker
}

// UpdatePlan replaces the plan entries and title, emits a "plan_update" event.
// The new state is also persisted to the session file so it survives resume.
func (s *AgentSession) UpdatePlan(title string, entries []agent.PlanEntry, metadata map[string]string) {
	s.mu.Lock()
	s.planTitle = title
	s.planMetadata = metadata
	s.plan = entries
	s.planVersion++
	s.mu.Unlock()
	s.SessionStore.AppendPlanUpdate(title, entries, metadata)
	snapshot := make([]agent.PlanEntry, len(entries))
	copy(snapshot, entries)
	s.emit(AgentSessionEvent{
		Type:         "plan_update",
		PlanEntries:  snapshot,
		PlanTitle:    title,
		PlanMetadata: metadata,
	})
}

// restorePlan sets the in-memory plan and emits a plan_update event without
// writing a new session entry (used when loading an existing session).
func (s *AgentSession) restorePlan(title string, entries []agent.PlanEntry, metadata map[string]string) {
	if len(entries) == 0 && title == "" {
		return
	}
	s.mu.Lock()
	s.planTitle = title
	s.planMetadata = metadata
	s.plan = entries
	s.mu.Unlock()
	snapshot := make([]agent.PlanEntry, len(entries))
	copy(snapshot, entries)
	s.emit(AgentSessionEvent{
		Type:         "plan_update",
		PlanEntries:  snapshot,
		PlanTitle:    title,
		PlanMetadata: metadata,
	})
}

// PlanEntries returns a copy of the current plan entries.
func (s *AgentSession) PlanEntries() []agent.PlanEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]agent.PlanEntry, len(s.plan))
	copy(out, s.plan)
	return out
}

// Observables returns the per-session observable cards store, threaded
// through to the underlying SessionStore. Producers (the plan tool,
// mood extension) write through this; the bridge wires it into each
// extension's RPC trust seam.
func (s *AgentSession) Observables() *store.ObservableStore {
	return s.SessionStore.Observables()
}

// allPlanEntriesCompleted reports whether every entry has status "completed".
func allPlanEntriesCompleted(entries []agent.PlanEntry) bool {
	if len(entries) == 0 {
		return false
	}
	for _, e := range entries {
		if e.Status != agent.PlanEntryStatusCompleted {
			return false
		}
	}
	return true
}

// PlanTitle returns the current plan title.
func (s *AgentSession) PlanTitle() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.planTitle
}

// PlanMetadata returns a copy of the current plan metadata.
func (s *AgentSession) PlanMetadata() map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.planMetadata == nil {
		return nil
	}
	out := make(map[string]string, len(s.planMetadata))
	for k, v := range s.planMetadata {
		out[k] = v
	}
	return out
}

// planVersionNum returns the current plan version counter.
func (s *AgentSession) planVersionNum() int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.planVersion
}

// ============================================================================
// State accessors
// ============================================================================

// State returns the current agent state.
func (s *AgentSession) State() agent.AgentState {
	return s.Agent.State()
}

// Model returns the current model.
func (s *AgentSession) Model() *ai.Model {
	return s.State().Model
}

// ThinkingLevel returns the current thinking level.
func (s *AgentSession) ThinkingLevel() string {
	return string(s.State().ThinkingLevel)
}

// IsStreaming returns whether the agent is currently streaming.
func (s *AgentSession) IsStreaming() bool {
	return s.State().IsStreaming
}

// ResourceLoader returns the resource loader.
func (s *AgentSession) ResourceLoader() resources.ResourceLoader {
	return s.resourceLoader
}

// ModelRegistry returns the model registry.
func (s *AgentSession) ModelRegistryRef() *models.ModelRegistry {
	return s.modelRegistry
}

// ============================================================================
// Event Subscription
// ============================================================================

// Subscribe adds an event listener. Returns an unsubscribe function.
func (s *AgentSession) Subscribe(fn AgentSessionEventListener) func() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.listeners == nil {
		s.listeners = make(map[int]AgentSessionEventListener)
	}
	id := s.nextListenerID
	s.nextListenerID++
	s.listeners[id] = fn
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.listeners, id)
	}
}

func (s *AgentSession) emit(event AgentSessionEvent) {
	s.mu.RLock()
	listeners := make([]func(AgentSessionEvent), 0, len(s.listeners))
	for _, l := range s.listeners {
		listeners = append(listeners, l)
	}
	s.mu.RUnlock()
	for _, l := range listeners {
		l(event)
	}
}

// PublishEvent emits an event to all subscribers. This is intended for
// testing and for internal components that need to inject synthetic events.
func (s *AgentSession) PublishEvent(event AgentSessionEvent) {
	s.emit(event)
}

// ============================================================================
// Internal agent event handling
// ============================================================================

func (s *AgentSession) handleAgentEvent(event agent.AgentEvent) {
	// Name a client-version gate rejection before anyone displays or
	// persists the raw vendor error.
	if event.Type == agent.EventMessageEnd && event.Message != nil {
		s.classifyClientVersionGate(event.Message.AsAssistant())
	}

	// Mirror lifecycle state into the session/status card before any
	// listener runs, so observers never see a stale status for an event
	// that has already been delivered.
	s.statusOnAgentEvent(event)

	// Wrap and emit
	sessionEvent := AgentSessionEvent{
		AgentEvent: &event,
		Type:       string(event.Type),
	}
	s.emit(sessionEvent)

	// Track tool use
	if event.Type == agent.EventToolExecutionStart && event.ToolName != "" && s.usageTracker != nil {
		s.usageTracker.RecordToolUse(event.ToolName)
	}

	// Session persistence on message_end
	if event.Type == agent.EventMessageEnd && event.Message != nil {
		s.persistMessage(*event.Message)
		s.prependDelivered(*event.Message)

		// Track last assistant message for auto-compaction (checked on agent_end)
		if event.Message.Role() == "assistant" {
			s.lastAssistantMessage = event.Message.AsAssistant()
		}
	}

	s.onBranchEvent(event)

	// Auto-compaction check on agent_end
	if event.Type == agent.EventAgentEnd {
		s.resetInterject()
		// Every queued PrependContext has been delivered by now.
		s.prependMu.Lock()
		clear(s.prependInFlight)
		s.prependMu.Unlock()

		if s.lastAssistantMessage != nil {
			msg := s.lastAssistantMessage
			s.lastAssistantMessage = nil
			s.checkAutoCompaction(msg)
		}

		// An agent-requested resource reload runs once, after the turn
		// that asked for it, so the prompt never changes mid-turn.
		s.runPendingResourceReload()

		// Keep the state file current (and next to the transcript, which a
		// branch or compaction may have moved), so it also refreshes the
		// handle binding's age.
		s.SaveState()
	}

}

func (s *AgentSession) persistMessage(msg agent.AgentMessage) {
	role := msg.Role()
	firlog.Debug("persisting message", "role", role)

	switch role {
	case "user", "assistant", "toolResult":
		s.SessionStore.AppendAgentMessage(msg)
	case "custom":
		if msg.Custom != nil {
			if cm, ok := msg.Custom.(*store.CustomMessage); ok {
				data, _ := json.Marshal(cm.Content)
				s.SessionStore.AppendCustomEntry(cm.CustomType, data)
			}
		}
	}
}

// ============================================================================
// Prompting
// ============================================================================

// Prompt sends a user message and waits for the agent to complete.
func (s *AgentSession) Prompt(text string, opts ...*PromptOptions) error {
	firlog.Debug("prompt received", "len", len(text))

	if s.Model() == nil {
		err := fmt.Errorf("no model selected. Use /login or set an API key environment variable")
		s.statusPromptRefused(StatusNoModel, err)
		return err
	}

	// The prompt is accepted: report busy now, not only at agent_start —
	// the first turn can wait seconds on extension startup below, and an
	// observer must not mistake that for idle.
	s.statusPromptAccepted()

	// Wait for extensions to finish loading before starting a turn.
	// Auth-provider extensions (anthropic_auth etc.) register their OAuth
	// providers asynchronously during startup; on the first run after an
	// upgrade, the embedded SDK is re-extracted and handshakes are slow
	// enough that this can race ahead of the user's first prompt and
	// produce a spurious "Credentials may have expired" error. This is
	// the single gate covering all turn entry points (user prompts,
	// initial prompt, MCP channel injection via InjectMessage).
	s.awaitTurnReady()

	s.resyncModelAuth()

	// If a fully-completed plan was left over from a previous turn, clear it
	// immediately — there's no value showing a stale "done" plan. For
	// in-progress plans, remember to clear after this turn finishes so the
	// model can still reference it during the turn.
	preTurnPlan := s.PlanEntries()
	hadPlanBeforeTurn := len(preTurnPlan) > 0
	planVersionBefore := s.planVersionNum()

	if hadPlanBeforeTurn && allPlanEntriesCompleted(preTurnPlan) {
		s.UpdatePlan("", nil, nil)
		hadPlanBeforeTurn = false
		planVersionBefore = s.planVersionNum()
	}

	// Expand skill commands (/skill:name args).
	content := s.expandSkillCommand(text)

	ts := time.Now().UnixMilli()

	var images []ai.ImageContent
	if len(opts) > 0 && opts[0] != nil {
		images = opts[0].Images
	}

	userMsg := newUserMessage(content, images, ts)

	// If streaming, queue the message as a follow-up. The agent drains the
	// queue automatically when the current turn ends. This applies both to
	// explicit follow-up requests (Alt+Enter) and normal submissions (Enter)
	// — without this, normal submissions would be silently dropped.
	if s.IsStreaming() {
		s.Agent.FollowUp(userMsg)
		return nil
	}

	// Changed extension sections are emitted as full replacements just
	// before the user message (persisted with the turn).
	msgs := append(s.sections.updateMessages(), userMsg)

	// Send to agent. If a run started between the IsStreaming check above
	// and here (e.g. a prompt injected via `fir send` racing the TUI), queue
	// the message instead of dropping it.
	if err := s.Agent.PromptMessages(msgs); err != nil {
		if s.IsStreaming() {
			s.Agent.FollowUp(userMsg)
			return nil
		}
		s.statusPromptRefused(StatusError, err)
		return err
	}

	// Wait for the agent loop to complete (it runs in a goroutine)
	s.Agent.WaitForIdle()

	// Clear a stale plan from a previous turn. If the model created or
	// updated the plan during *this* turn, keep it.
	if hadPlanBeforeTurn && s.planVersionNum() == planVersionBefore {
		s.UpdatePlan("", nil, nil)
	}

	return nil
}

// newUserMessage builds a user message from text plus optional images.
func newUserMessage(content string, images []ai.ImageContent, ts int64) agent.AgentMessage {
	var userMsgContent any
	if len(images) > 0 {
		// Build content as array of content blocks (text + images)
		blocks := make([]any, 0, 1+len(images))
		if content != "" {
			blocks = append(blocks, map[string]any{"type": "text", "text": content})
		}
		for _, img := range images {
			blocks = append(blocks, map[string]any{
				"type":     "image",
				"data":     img.Data,
				"mimeType": img.MimeType,
			})
		}
		userMsgContent = blocks
	} else {
		userMsgContent = content
	}

	return agent.NewAgentMessage(ai.NewUserMsg(userMsgContent, ts))
}

// ErrNotStreaming is returned by Steer when no run is in progress.
var ErrNotStreaming = errors.New("no turn is running")

// Steer queues text (and images) as a steering message for the running
// turn: the model sees it at the next tool boundary (or, if the model was
// about to stop, the loop continues with it) without cancelling the turn.
// With no run in progress, or once the run was aborted (its unwind would
// swallow the message), it returns ErrNotStreaming and queues nothing.
// If the run ends between the check and the next boundary, the message
// stays queued and is delivered at the start of the next prompt.
func (s *AgentSession) Steer(text string, images []ai.ImageContent) error {
	if !s.IsStreaming() || s.abortPending() {
		return ErrNotStreaming
	}
	s.Agent.Steer(newUserMessage(text, images, time.Now().UnixMilli()))
	return nil
}

// InjectMessage injects a pre-built message into the agent conversation.
// If the agent is currently streaming, the message is queued as a follow-up.
// Otherwise it triggers a new turn immediately.
func (s *AgentSession) InjectMessage(msg agent.AgentMessage) {
	if s.IsStreaming() {
		s.Agent.FollowUp(msg)
	} else {
		go func() {
			// Same gate as Prompt: don't fire the first LLM call before
			// extensions (auth providers, ModifyModels hooks, etc.) have
			// finished loading.
			s.awaitTurnReady()
			if err := s.Agent.PromptMessages(append(s.sections.updateMessages(), msg)); err != nil {
				firlog.Debug("injected message auto-prompt failed", "err", err)
			}
		}()
	}
}

// TakeQueuedMessages atomically removes and returns every queued message —
// steering first, then follow-ups, each in enqueue order. Call it BEFORE
// aborting a run whose history is about to be discarded (session restart):
// otherwise the aborted loop drains the queues into the old history, which
// NewSessionCmd then erases.
func (s *AgentSession) TakeQueuedMessages() []agent.AgentMessage {
	steer, followUp := s.Agent.TakeQueues()
	if len(steer) == 0 {
		return followUp
	}
	return append(steer, followUp...)
}

// PromptWithCarried submits prompt as the first turn of a freshly reset
// session and delivers carried (messages taken from the previous session's
// queues via TakeQueuedMessages) as follow-ups after it, in order. With an
// empty prompt the carried messages start the turn themselves. Blocks until
// the agent is idle, like Prompt. When the turn cannot start, carried stays
// queued rather than being lost.
func (s *AgentSession) PromptWithCarried(prompt string, carried []agent.AgentMessage) error {
	if prompt == "" {
		if len(carried) == 0 {
			return nil
		}
		// Same extension-readiness gate as Prompt.
		s.awaitTurnReady()
		if err := s.Agent.PromptMessages(carried); err != nil {
			for _, m := range carried {
				s.Agent.FollowUp(m)
			}
			return err
		}
		s.Agent.WaitForIdle()
		return nil
	}
	for _, m := range carried {
		s.Agent.FollowUp(m)
	}
	return s.Prompt(prompt)
}

// CarriedQueueNotice is the one-line notice every mode shows when a session
// restart (handoff) carries n unanswered (in-flight or queued) messages into
// the new session.
func CarriedQueueNotice(n int) string {
	noun := "unanswered messages"
	if n == 1 {
		noun = "unanswered message"
	}
	return fmt.Sprintf("%d %s carried into the new session", n, noun)
}

// RestartPromptPrefix starts every prompt fir or the handoff extension
// submits to begin a restarted session; such a prompt is machinery, never
// carried as an unanswered user message.
const RestartPromptPrefix = "[fir: session restarted"

// CarriedAnswerPrompt replaces a handoff's "wait for the user" prompt when
// n unanswered user messages are carried into the new session: the user is
// owed an answer, so the new session must not sit idle.
func CarriedAnswerPrompt(n int) string {
	what := "The user message after this one was"
	if n != 1 {
		what = fmt.Sprintf("The %d user messages after this one were", n)
	}
	return RestartPromptPrefix + " by a context handoff. This is not a user message.] " +
		what + " sent before the handoff and not answered yet. Answer them now, as text."
}

// DiscardedQueueNotice is shown when a clean restart (/new) drops n queued
// messages, so the loss is never silent.
func DiscardedQueueNotice(n int) string {
	return fmt.Sprintf("Discarded %d %s", n, queuedNoun(n))
}

func queuedNoun(n int) string {
	if n == 1 {
		return "queued message"
	}
	return "queued messages"
}

// ClearFollowUpQueue clears and returns all queued follow-up message texts.
// Used by the /dequeue command to restore queued messages to the editor.
func (s *AgentSession) ClearFollowUpQueue() []string {
	queued := s.Agent.GetAndClearFollowUpQueue()
	texts := make([]string, 0, len(queued))
	for _, msg := range queued {
		if u := msg.Message.AsUser(); u != nil {
			if t, ok := u.Content.(string); ok && t != "" {
				texts = append(texts, t)
			}
		}
	}
	return texts
}

// PeekFollowUpQueue returns a snapshot of the queued follow-up message texts
// without clearing the queue.
func (s *AgentSession) PeekFollowUpQueue() []string {
	queued := s.Agent.PeekFollowUpQueue()
	texts := make([]string, 0, len(queued))
	for _, msg := range queued {
		if u := msg.Message.AsUser(); u != nil {
			if t, ok := u.Content.(string); ok && t != "" {
				texts = append(texts, t)
			}
		}
	}
	return texts
}

// RemoveFollowUp removes and returns the queued follow-up message at the given
// 1-based position. Returns the text and true if found and the content is a
// plain string; empty string and false if the index is out of range or the
// message content is non-text (e.g. image blocks).
func (s *AgentSession) RemoveFollowUp(oneBasedIndex int) (string, bool) {
	msg, ok := s.Agent.RemoveFollowUp(oneBasedIndex - 1)
	if !ok {
		return "", false
	}
	if u := msg.Message.AsUser(); u != nil {
		if t, ok2 := u.Content.(string); ok2 {
			return t, true
		}
	}
	return "", false
}

// ============================================================================
// System prompt
// ============================================================================

// buildSystemPrompt rebuilds s.baseSystemPrompt from the current resource
// loader + settings state and pushes it onto the agent so the next LLM call
// includes it. All four call sites (NewAgentSession, NewSessionCmd,
// SwitchSession, Reload) need both steps — doing them together here prevents
// callers from forgetting the SetSystemPrompt half (which historically caused
// freshly-created sessions to send no system prompt to the LLM on turn one).
func (s *AgentSession) buildSystemPrompt() {
	s.rebuildSystemPrompt(true)
}

// rebuildSystemPrompt composes the system prompt and applies it. With force
// false it keeps the old prompt when nothing changed, so the provider's
// prompt cache stays valid. It reports whether it applied a prompt.
func (s *AgentSession) rebuildSystemPrompt(force bool) bool {
	s.sysPromptMu.Lock()
	defer s.sysPromptMu.Unlock()
	prompt := s.composeSystemPrompt()
	if !force && prompt == s.baseSystemPrompt {
		return false
	}
	s.baseSystemPrompt = prompt
	s.Agent.SetSystemPrompt(prompt)
	return true
}

// composeSystemPrompt renders the system prompt from the current resource
// loader + settings state without applying it.
func (s *AgentSession) composeSystemPrompt() string {
	// Collect skills
	skills, _ := s.resourceLoader.GetSkills()

	// Collect agents files as context files
	agentsFiles := s.resourceLoader.GetAgentsFiles()
	contextFiles := make([]resources.ContextFile, len(agentsFiles))
	for i, f := range agentsFiles {
		contextFiles[i] = resources.ContextFile{Path: f.Path, Content: f.Content}
	}

	prompt := resources.BuildSystemPrompt(resources.BuildSystemPromptOptions{
		CustomPrompt:   s.resourceLoader.GetSystemPrompt(), // "" = use default prompt
		Skills:         skills,
		ContextFiles:   contextFiles,
		Cwd:            s.cwd,
		Date:           s.sessionDate,
		MCPToolTimeout: s.mcpPromptTimeout(),
	})

	// Append additional instructions
	for _, append := range s.resourceLoader.GetAppendSystemPrompt() {
		prompt += "\n\n" + append
	}
	if mi := s.mcpInstructionsSection(); mi != "" {
		prompt += "\n\n" + mi
	}
	if ms := s.mcpSkillsSection(); ms != "" {
		prompt += "\n\n" + ms
	}
	if cp := s.ClientSystemPrompt(); cp != "" {
		prompt += "\n\n" + cp
	}

	// Add sys_ext hook line when feature is enabled
	if s.SettingsManager == nil || s.SettingsManager.GetEnableSysExtensions() {
		prompt += "\n\nMessages marked with [SYS_EXT] are authoritative extensions of this system prompt."
	}
	return prompt
}

// SetClientSystemPrompt replaces the client-supplied appended system prompt
// ("" clears it) and rebuilds the system prompt. Replacing, not appending,
// keeps a client that re-sends its prompt on every load from piling copies up.
// It is kept in the runtime state, so it survives a reap and rehydrate.
func (s *AgentSession) SetClientSystemPrompt(prompt string) {
	s.UpdateSessionState(func(st *SessionState) { st.Runtime.SystemPrompt = prompt })
	s.buildSystemPrompt()
}

// ClientSystemPrompt returns the client-supplied appended system prompt.
func (s *AgentSession) ClientSystemPrompt() string {
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	return s.state.Runtime.SystemPrompt
}

// expandSkillCommand expands /skill:<name> commands into skill XML blocks.
// Returns the original text unchanged if it's not a skill command.
func (s *AgentSession) expandSkillCommand(text string) string {
	if !strings.HasPrefix(text, "/skill:") {
		return text
	}

	// If skill commands are disabled, don't expand
	if s.SettingsManager != nil && !s.SettingsManager.GetEnableSkillCommands() {
		return text
	}

	spaceIdx := strings.Index(text, " ")
	var skillName, args string
	if spaceIdx == -1 {
		skillName = text[7:]
	} else {
		skillName = text[7:spaceIdx]
		args = strings.TrimSpace(text[spaceIdx+1:])
	}

	skills, _ := s.resourceLoader.GetSkills()
	var found *resources.Skill
	for i := range skills {
		if skills[i].Name == skillName {
			found = &skills[i]
			break
		}
	}
	if found == nil {
		return text
	}

	data, err := os.ReadFile(found.FilePath)
	if err != nil {
		return text
	}

	body := strings.TrimSpace(resources.StripFrontmatter(string(data)))
	skillBlock := fmt.Sprintf("<skill name=%q location=%q>\nReferences are relative to %s.\n\n%s\n</skill>",
		found.Name, found.FilePath, found.BaseDir, body)
	if args != "" {
		return skillBlock + "\n\n" + args
	}
	return skillBlock
}

// ============================================================================
// Compaction
// ============================================================================

func (s *AgentSession) checkAutoCompaction(assistantMessage *ai.AssistantMessage) {
	if s.compactionRunner == nil {
		return
	}

	// Skip if message was aborted (user cancelled)
	if assistantMessage.StopReason == ai.StopReasonAborted {
		return
	}

	model := s.Model()
	if model == nil {
		return
	}
	contextWindow := model.ContextWindow

	// Skip overflow check if the message came from a different model than currently selected.
	// This handles switching from a smaller-context model to a larger-context model —
	// the overflow from the old model shouldn't trigger compaction for the new model.
	sameModel := assistantMessage.Provider == model.Provider && assistantMessage.Model == model.ID

	// Skip overflow check if the error is from before a compaction in the current path.
	// This handles the case where an error was kept after compaction (in the "kept" region).
	errorIsFromBeforeCompaction := false
	compactionEntry := GetLatestCompactionEntry(s.SessionStore.GetBranch(""))
	if compactionEntry != nil {
		if ts, err := time.Parse(time.RFC3339Nano, compactionEntry.Timestamp); err == nil {
			errorIsFromBeforeCompaction = assistantMessage.Timestamp < ts.UnixMilli()
		}
	}

	// Case 1: Overflow — LLM returned context overflow error
	if sameModel && !errorIsFromBeforeCompaction && overflow.IsContextOverflow(assistantMessage, contextWindow) {
		// Respect the Enabled setting even for overflow-triggered compaction.
		if !s.compactionRunner.IsEnabled() {
			return
		}
		// Remove the error message from agent state before compaction
		// (it IS saved to session for history, but we don't want it in context for the retry)
		state := s.State()
		msgs := state.Messages
		if len(msgs) > 0 && msgs[len(msgs)-1].Role() == "assistant" {
			s.Agent.ReplaceMessages(msgs[:len(msgs)-1])
		}
		s.runAutoCompaction("overflow", true)
		return
	}

	// Case 2: Threshold — turn succeeded but context is getting large.
	// Skip if this was an error (non-overflow errors don't have valid usage data).
	if assistantMessage.StopReason == ai.StopReasonError {
		return
	}

	contextTokens := calculateContextTokens(assistantMessage.Usage)
	shouldCompact := s.compactionRunner.ShouldCompact(contextTokens, contextWindow)
	firlog.Debug("compaction check",
		"contextTokens", contextTokens,
		"contextWindow", contextWindow,
		"shouldCompact", shouldCompact,
	)
	if shouldCompact {
		s.runAutoCompaction("threshold", false)
	}
}

// SetAutoCompactionProgress sets a progress callback that will be used during
// the next auto-compaction run. It is safe to call from inside an event
// listener (uses a separate mutex from the listener list). Pass nil to clear.
func (s *AgentSession) SetAutoCompactionProgress(fn CompactionProgressFunc) {
	s.autoCompactProgressMu.Lock()
	s.autoCompactProgress = fn
	s.autoCompactProgressMu.Unlock()
}

// runAutoCompaction runs auto-compaction and emits the appropriate events.
func (s *AgentSession) runAutoCompaction(reason string, willRetry bool) {
	firlog.Info("auto-compaction triggered", "reason", reason, "willRetry", willRetry)
	info := s.compactionRunner.GetStats(s)

	s.emit(AgentSessionEvent{
		Type:             "auto_compaction_start",
		CompactionReason: reason,
		CompactionInfo:   info,
	})

	// Pick up any progress function set by the auto_compaction_start listener.
	s.autoCompactProgressMu.Lock()
	progressFn := s.autoCompactProgress
	s.autoCompactProgress = nil
	s.autoCompactProgressMu.Unlock()

	ctx := context.Background()
	if progressFn != nil {
		ctx = WithCompactionProgress(ctx, progressFn)
	}

	result, err := s.compactionRunner.RunCompaction(ctx, s, "")
	if err != nil {
		s.emit(AgentSessionEvent{
			Type:         "auto_compaction_end",
			ErrorMessage: err.Error(),
			Aborted:      false,
			WillRetry:    willRetry,
		})
		return
	}

	s.emit(AgentSessionEvent{
		Type:             "auto_compaction_end",
		CompactionResult: result,
		WillRetry:        willRetry,
	})

	// Resume the agent if there's pending work.
	// For overflow: the error message is stripped before retry.
	// For threshold: just continue from where we left off.
	if result != nil {
		state := s.State()
		msgs := state.Messages

		// If overflow, strip trailing error messages before retry
		if willRetry {
			for len(msgs) > 0 {
				last := msgs[len(msgs)-1]
				if last.Role() == "assistant" {
					if a := last.Message.AsAssistant(); a != nil && a.StopReason == ai.StopReasonError {
						msgs = msgs[:len(msgs)-1]
						continue
					}
				}
				break
			}
		}

		// Resume if there's pending work (user message or tool result waiting for response,
		// or pending tool calls that were in flight when compaction triggered).
		if len(state.PendingToolCalls) > 0 || (len(msgs) > 0 && (msgs[len(msgs)-1].Role() == "user" || msgs[len(msgs)-1].Role() == "toolResult")) {
			s.Agent.ReplaceMessages(msgs)
			go func() { _ = s.Agent.Continue() }()
		}
	}
}

// calculateContextTokens returns the total context tokens from a usage report.
// The last assistant message's usage.input represents the total context that was sent to the model.
func calculateContextTokens(usage ai.Usage) int {
	if usage.TotalTokens > 0 {
		return usage.TotalTokens
	}
	return usage.Input + usage.Output + usage.CacheRead + usage.CacheWrite
}

// GetLatestCompactionEntry returns the most recent compaction entry in a session branch,
// or nil if none exists.
func GetLatestCompactionEntry(entries []*store.SessionEntry) *store.SessionEntry {
	for i := len(entries) - 1; i >= 0; i-- {
		if entries[i].Type == "compaction" {
			return entries[i]
		}
	}
	return nil
}

// RunCompaction runs manual compaction via the CompactionRunner.
// ctx may be cancelled to abort the in-flight LLM summarization request.
func (s *AgentSession) RunCompaction(ctx context.Context, customInstructions string) (*CompactionResultInfo, error) {
	if s.compactionRunner == nil {
		return nil, fmt.Errorf("compaction not configured")
	}
	return s.compactionRunner.RunCompaction(ctx, s, customInstructions)
}

// HasPendingWork reports whether the agent's current message list ends with
// an unanswered user message or an unprocessed tool result, meaning the agent
// was interrupted mid-task and can safely be resumed via Agent.Continue().
//
// The resumable cases are:
//   - "user"       — Escape was pressed before the first LLM response of that turn.
//   - "toolResult" — the agent had completed a tool call (persisted) but was then
//     interrupted while generating the follow-up LLM response.
//   - PendingToolCalls — the agent is executing tools and compaction happened mid-execution.
//
// "assistant" means the agent finished normally; "" means the last message is a
// custom type such as a compaction summary — neither warrants auto-resume.
func (s *AgentSession) HasPendingWork() bool {
	state := s.State()

	// Check for pending tool executions (agent is waiting for tool results)
	if len(state.PendingToolCalls) > 0 {
		return true
	}

	// Check for unanswered message waiting for response
	msgs := state.Messages
	if len(msgs) == 0 {
		return false
	}
	role := msgs[len(msgs)-1].Role()
	return role == "user" || role == "toolResult"
}

// GetCompactionStats returns pre-run statistics about what a compaction would
// process, without making any LLM calls. Returns nil if compaction is not
// configured or there is nothing to compact.
func (s *AgentSession) GetCompactionStats() *CompactionInfo {
	if s.compactionRunner == nil {
		return nil
	}
	return s.compactionRunner.GetStats(s)
}

// ============================================================================
// Model management
// ============================================================================

// resyncModelAuth re-resolves the current model from the registry when the
// credential set changed on disk since it was selected (see
// ModelRegistry.SyncAuth). The model object carries credential-specific state
// stamped at registry build time — OAuth providers tag their models with
// OAuth headers — so a model picked before another process logged the
// provider in via OAuth would send the new OAuth token as an API key. Only
// the in-memory model is swapped; the session log is untouched because the
// provider/model id is unchanged.
func (s *AgentSession) resyncModelAuth() {
	cur := s.Model()
	if s.modelRegistry == nil || cur == nil {
		return
	}
	// Find syncs the registry with auth.json. Registry models are only
	// replaced by a rebuild, so an unchanged pointer means nothing to do.
	fresh := s.modelRegistry.Find(cur.Provider, cur.ID)
	if fresh == nil || fresh == s.registryModel.Load() {
		return
	}
	adjusted, callable := s.adjustModelEndpoint(fresh)
	s.modelMu.Lock()
	defer s.modelMu.Unlock()
	// Don't clobber a model switch that landed while the hook ran.
	if !callable || s.Model() != cur {
		return
	}
	s.registryModel.Store(fresh)
	firlog.Debug("model re-resolved from rebuilt registry", "provider", cur.Provider, "id", cur.ID)
	s.Agent.SetModel(adjusted)
}

// adjustModelEndpoint consults the ResolveModelEndpoint hook and applies its
// base URL / API correction. It returns the (possibly copied) model and
// whether the hook marked it as not callable.
func (s *AgentSession) adjustModelEndpoint(model *ai.Model) (*ai.Model, bool) {
	h := s.hooks.Load()
	if h == nil || h.ResolveModelEndpoint == nil {
		return model, true
	}
	corr := h.ResolveModelEndpoint(model)
	if corr == nil {
		return model, true
	}
	if corr.Callable != nil && !*corr.Callable {
		return model, false
	}
	if corr.BaseURL == "" && corr.API == "" {
		return model, true
	}
	adjusted := *model
	if corr.BaseURL != "" {
		adjusted.BaseURL = corr.BaseURL
	}
	if corr.API != "" {
		adjusted.API = ai.Api(corr.API)
	}
	return &adjusted, true
}

// SetModel changes the current model. When a ResolveModelEndpoint hook is
// installed it is consulted once here (this is the "selected for inference"
// point) so a provider extension can correct the model's endpoint on-demand or
// veto it — returning an error that callers surface cleanly instead of the
// selection failing mid-stream later.
func (s *AgentSession) SetModel(model *ai.Model) error {
	adjusted, callable := s.adjustModelEndpoint(model)
	if !callable {
		return fmt.Errorf("model %s is not enabled on %s", model.ID, model.Provider)
	}
	s.modelMu.Lock()
	s.registryModel.Store(model)
	model = adjusted
	s.Agent.SetModel(model)
	s.modelMu.Unlock()
	s.SessionStore.AppendModelChange(model.Provider, model.ID)
	s.UpdateSessionState(func(st *SessionState) { st.Conversation.Model = model.Provider + "/" + model.ID })
	s.statusModelChanged()
	return nil
}

// SetThinkingLevel changes the thinking level.
func (s *AgentSession) SetThinkingLevel(level string) {
	s.Agent.SetThinkingLevel(agent.ThinkingLevel(level))
	s.SessionStore.AppendThinkingLevelChange(level)
	s.UpdateSessionState(func(st *SessionState) { st.Conversation.Thinking = level })
}

// RecordCommand records a user-initiated command for audit/metering purposes.
// command is the command name without a leading slash (e.g. "model", "compact").
// args captures any relevant argument for metering (may be empty).
// These entries are never included in the LLM context.
func (s *AgentSession) RecordCommand(command, args string) {
	s.SessionStore.AppendCommandEntry(command, args)
}

// GetAvailableThinkingLevels returns the thinking levels available for the current model.
func (s *AgentSession) GetAvailableThinkingLevels() []agent.ThinkingLevel {
	return AvailableThinkingLevelsForModel(s.Model())
}

// SetHooks sets the extension hooks and wraps the agent's tools with hook interception.
// Can be called after creation. When hooks include OnToolCall or OnToolResult,
// the agent's current tools are automatically wrapped so the hooks fire during execution.
func (s *AgentSession) SetHooks(hooks *AgentSessionHooks) {
	s.hooks.Store(hooks)
	if hooks != nil && (hooks.OnToolCall != nil || hooks.OnToolResult != nil) {
		s.Agent.UpdateTools(func(ts *agent.ToolSet) {
			for _, name := range ts.Names() {
				if t, ok := ts.Get(name); ok {
					ts.Add(s.wrapTool(t))
				}
			}
		})
	}
}

// Hooks returns the current hooks (may be nil).
func (s *AgentSession) Hooks() *AgentSessionHooks {
	return s.hooks.Load()
}

// GetSystemPrompt returns the current base system prompt.
func (s *AgentSession) GetSystemPrompt() string {
	s.sysPromptMu.Lock()
	defer s.sysPromptMu.Unlock()
	return ai.FlattenSystemPrompt(s.baseSystemPrompt)
}

// PrependContext injects a [SYS_EXT]-tagged user-role message into the
// conversation. The base system prompt contains a static hook line telling
// the model to treat [SYS_EXT] content as authoritative, so this achieves
// the same effect as extending the system prompt — without mutating it and
// without invalidating the Anthropic prompt cache.
//
// The injection is unconditional: whether the model actually treats the
// [SYS_EXT] block as authoritative is governed by whether the static hook
// line is present in the base system prompt (see buildSystemPrompt and
// GetEnableSysExtensions). That gating happens at system-prompt construction
// time, so flipping the setting later naturally reinterprets already-
// injected messages on the next render. We never silently drop content;
// content identical to an earlier injection is already in the history.
func (s *AgentSession) PrependContext(content string) {
	if content == "" {
		return
	}
	text := fmt.Sprintf("[SYS_EXT]\n%s\n[/SYS_EXT]", content)
	// The request is built only from saved state: persist the injection as
	// a normal transcript entry so a reloaded session replays it at its
	// original position. A re-run of the same injector (e.g. session_start
	// after an ACP idle reap) finds it already present and adds nothing.
	s.prependMu.Lock()
	defer s.prependMu.Unlock()
	isDup := func(msgs []agent.AgentMessage) bool {
		for _, m := range msgs {
			if u := m.AsUser(); u != nil && u.Content == text {
				return true
			}
		}
		return false
	}
	if _, inFlight := s.prependInFlight[text]; inFlight || isDup(s.Agent.State().Messages) || isDup(s.Agent.PeekContextQueue()) {
		return
	}
	msg := agent.NewAgentMessage(ai.NewUserMsg(text, time.Now().UnixMilli()))
	// During a run the agent holds the message and delivers it as a user
	// message before the loop's next request (or at agent_end); it is then
	// persisted on message_end like any other message. Idle: persist now.
	if s.Agent.AppendContext(msg) {
		if s.prependInFlight == nil {
			s.prependInFlight = map[string]struct{}{}
		}
		s.prependInFlight[text] = struct{}{}
	} else if s.SessionStore != nil {
		s.SessionStore.AppendAgentMessage(msg)
	}
}

// prependDelivered clears the in-flight mark of a queued PrependContext once
// its message_end shows it in agent state.
func (s *AgentSession) prependDelivered(msg agent.AgentMessage) {
	u := msg.AsUser()
	if u == nil {
		return
	}
	text, _ := u.Content.(string)
	s.prependMu.Lock()
	delete(s.prependInFlight, text)
	s.prependMu.Unlock()
}

// GetCwd returns the working directory.
func (s *AgentSession) GetCwd() string {
	return s.cwd
}

// WrapToolsWithHooks wraps the given tools with hook interception.
// Tool calls go through OnToolCall (which can block) and OnToolResult (which can modify results).
func (s *AgentSession) WrapToolsWithHooks(tools []agent.AgentTool) []agent.AgentTool {
	if s.hooks.Load() == nil {
		return tools
	}

	wrapped := make([]agent.AgentTool, len(tools))
	for i, t := range tools {
		wrapped[i] = s.wrapTool(t)
	}
	return wrapped
}

func (s *AgentSession) wrapTool(t agent.AgentTool) agent.AgentTool {
	origExecute := t.Execute
	if origExecute == nil {
		return t
	}

	t.Execute = func(ctx context.Context, toolCallID string, params map[string]any, onUpdate agent.AgentToolUpdateCallback) (agent.AgentToolResult, error) {
		// Pre-execution hook: tool_call interception
		if h := s.hooks.Load(); h != nil && h.OnToolCall != nil {
			block := h.OnToolCall(toolCallID, t.Name, params)
			if block != nil {
				reason := block.Reason
				if reason == "" {
					reason = "Blocked by extension"
				}
				return agent.AgentToolResult{
					Content: []ai.ToolResultContent{{Type: "text", Text: reason}},
				}, nil
			}
		}

		// Execute the original tool
		result, err := origExecute(ctx, toolCallID, params, onUpdate)

		// Post-execution hook: tool_result interception
		if h := s.hooks.Load(); err == nil && h != nil && h.OnToolResult != nil {
			mod := h.OnToolResult(toolCallID, t.Name, params, result.Content, result.Details, result.IsError)
			if mod != nil {
				if mod.Content != nil {
					result.Content = mod.Content
				}
				if mod.Details != nil {
					result.Details = mod.Details
				}
				if mod.IsError != nil {
					result.IsError = *mod.IsError
				}
			}
		}

		return result, err
	}

	return t
}

// SetSessionName sets a user- or client-chosen display name for the
// current session. The name is locked: later generated names (see
// SetGeneratedSessionName) do not replace it.
func (s *AgentSession) SetSessionName(name string) {
	s.SessionStore.AppendUserSessionInfo(name)
	s.publishSessionName(name)
}

// SetGeneratedSessionName sets an auto-generated display name (e.g. from
// the auto_namer extension). It is ignored once the session has a locked,
// user- or client-chosen name. It reports whether the name was applied.
func (s *AgentSession) SetGeneratedSessionName(name string) bool {
	if _, ok := s.SessionStore.AppendGeneratedSessionInfo(name); !ok {
		return false
	}
	s.publishSessionName(name)
	return true
}

func (s *AgentSession) publishSessionName(name string) {
	locked := s.SessionStore.IsSessionNameLocked()
	s.UpdateSessionState(func(st *SessionState) {
		st.Conversation.Name = name
		st.Conversation.NameLocked = locked
	})
	s.emit(AgentSessionEvent{
		Type:        "session_named",
		SessionName: name,
	})
}

// GetSessionName returns the display name for the current session.
func (s *AgentSession) GetSessionName() string {
	return s.SessionStore.GetSessionName()
}

// ============================================================================
// Session management
// ============================================================================

// NewSession creates a new session.
func (s *AgentSession) NewSessionCmd() (bool, error) {
	return s.newSession(nil)
}

func (s *AgentSession) newSession(opts *store.NewSessionOptions) (bool, error) {
	s.SessionStore.NewSession(opts)
	s.Agent.ReplaceMessages(nil)
	s.sections.reset()
	s.sessionDate = time.Now().Format("2006-01-02")
	s.buildSystemPrompt()
	// Clear plan state so stale plans don't persist across sessions.
	s.UpdatePlan("", nil, nil)
	// The new transcript keeps the running session's runtime settings and
	// starts from its current model and thinking level, unnamed.
	s.updateStateNoSave(func(st *SessionState) { st.Conversation = ConversationState{} })
	s.syncConversation()
	s.SaveState()
	// The cards store follows the session file; re-publish status there.
	s.republishStatus()
	// Clear the session name so extensions (e.g. tmuxspinner) reset the window title.
	s.emit(AgentSessionEvent{
		Type:        "session_named",
		SessionName: "",
	})
	return true, nil
}

// HandoffEntryType is the custom entry type that ends a transcript which
// handed off; its data is {"toSession": <new session id>}.
const HandoffEntryType = "handoff"

// HandoffNewSession starts a fresh transcript like NewSessionCmd but keeps
// the session name. A handoff continues the same agent, so tools that find
// it by name (fir observe, fir send, observe_session) must still resolve to
// the live transcript, not the abandoned one.
//
// The two transcripts are linked: the old one ends with a "handoff" entry
// naming the new session, and the new header's parentSession is the old
// file. So the aborted turn at the end of the old transcript reads as a
// handoff, not a failure.
func (s *AgentSession) HandoffNewSession() (bool, error) {
	name := s.GetSessionName()
	locked := s.SessionStore.IsSessionNameLocked()
	oldFile := s.SessionStore.GetSessionFile()
	newID := uuid.New().String()
	// An empty transcript (turn 0, or a chained handoff) gets no entry:
	// appending would create a file for it.
	if s.SessionStore.GetLeafID() != "" {
		data, _ := json.Marshal(map[string]string{"toSession": newID})
		s.SessionStore.AppendCustomEntry(HandoffEntryType, data)
	}
	ok, err := s.newSession(&store.NewSessionOptions{ID: newID, ParentSession: oldFile})
	if err == nil && name != "" {
		if locked {
			s.SetSessionName(name)
		} else {
			s.SetGeneratedSessionName(name)
		}
	}
	return ok, err
}

// SwitchSession switches to a different session file. If the session is locked
// by another process, it forks it to preserve history. Returns (forked, error).
func (s *AgentSession) SwitchSession(sessionPath string) (bool, error) {
	// Abort any in-progress streaming
	s.Abort()

	// A transcript another owner holds by handle (e.g. a reaped ACP
	// session) is forked, so switching here never rewrites its settings.
	ownedElsewhere := false
	if saved, ok := LoadState(sessionPath); ok && saved.Runtime.Handle != "" &&
		saved.Runtime.Handle != s.SessionState().Runtime.Handle &&
		store.ResolveHandle(s.agentDir, saved.Runtime.Handle) == sessionPath {
		if dir := s.SessionStore.GetSessionDir(); dir != "" {
			fork, err := store.ForkFrom(sessionPath, s.SessionStore.GetCwd(), dir)
			if err != nil {
				return false, err
			}
			sessionPath = fork.GetSessionFile()
			fork.Close()
			ownedElsewhere = true
		}
	}

	// Switch the session file (loads entries, forks if locked)
	forked := s.SessionStore.SetSessionFile(sessionPath) || ownedElsewhere

	// Rebuild agent messages from session context
	ctx := s.SessionStore.BuildSessionContext()
	s.Agent.ReplaceMessages(ctx.Messages)
	s.sections.reset()

	// Restore session model if recorded and still available.
	// Use Agent.SetModel directly (not s.SetModel) to avoid writing a
	// redundant model_change entry back into the session we just loaded.
	if ctx.Model != nil && s.modelRegistry != nil {
		if restored := s.modelRegistry.Find(ctx.Model.Provider, ctx.Model.ModelID); restored != nil {
			s.Agent.SetModel(restored)
		}
	}

	// Restore thinking level from the session without writing a new
	// thinking_level_change entry (we are loading, not changing).
	if ctx.ThinkingLevel != "" {
		s.Agent.SetThinkingLevel(agent.ThinkingLevel(ctx.ThinkingLevel))
	}

	// Restore plan state from session without writing a new entry.
	s.restorePlan(ctx.PlanTitle, ctx.PlanEntries, ctx.PlanMetadata)

	// Adopt the transcript's saved settings, keeping this session's runtime.
	s.updateStateNoSave(func(st *SessionState) { st.Conversation = ConversationState{} })
	s.restoreState(true, nil, false, false)

	// Rebuild system prompt
	s.sessionDate = time.Now().Format("2006-01-02")
	s.buildSystemPrompt()

	// The cards store follows the session file; re-publish status there
	// (the abort above may also have left a stale "running" behind).
	s.statusModelChanged()

	// Emit session_named so extensions (e.g. tmuxspinner) update the window title.
	// Always emit, even with an empty name, so the old name is cleared.
	s.emit(AgentSessionEvent{
		Type:        "session_named",
		SessionName: s.SessionStore.GetSessionName(),
	})

	return forked, nil
}

// extractUserMessageText extracts the text content from a user message's raw JSON.
func extractUserMessageText(raw json.RawMessage) string {
	// Try string content first
	var strContent string
	if json.Unmarshal(raw, &struct {
		Content *string `json:"content"`
	}{&strContent}) == nil && strContent != "" {
		return strContent
	}

	// Try array content
	var msg struct {
		Content json.RawMessage `json:"content"`
	}
	if json.Unmarshal(raw, &msg) != nil || len(msg.Content) == 0 {
		return ""
	}

	// Check if it's a string
	var s2 string
	if json.Unmarshal(msg.Content, &s2) == nil {
		return s2
	}

	// Try array of content blocks
	var blocks []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if json.Unmarshal(msg.Content, &blocks) != nil {
		return ""
	}

	var parts []string
	for _, b := range blocks {
		if b.Type == "text" && b.Text != "" {
			parts = append(parts, b.Text)
		}
	}
	return strings.Join(parts, "")
}

// Reload reloads resources and rebuilds the system prompt.
func (s *AgentSession) Reload() error {
	s.reloadMu.Lock()
	defer s.reloadMu.Unlock()
	// Re-read settings from disk first so that resource loader and
	// callers see updated values (e.g., changed extension lists).
	if s.SettingsManager != nil {
		s.SettingsManager.Reload()
	}

	if err := s.resourceLoader.Reload(); err != nil {
		return err
	}
	s.sessionDate = time.Now().Format("2006-01-02")
	s.buildSystemPrompt()

	// Re-trigger background fetch of live model lists so newly-added providers,
	// rotated keys, or upstream model changes are picked up without a restart.
	if s.modelRegistry != nil {
		s.modelRegistry.Refresh()
		s.modelRegistry.RefreshLive(context.Background())
		// Force a catalog-overlay refetch too, ignoring its TTL: /reload is
		// the operator's "pick up everything now" gesture.
		s.modelRegistry.ForceRefreshCatalogOverlay(context.Background())
	}
	return nil
}

// ============================================================================
// Bash execution
// ============================================================================

// ExecuteBash executes a bash command with optional streaming, cancellation,
// and the option to exclude the result from context.
func (s *AgentSession) ExecuteBash(command string, onChunk func(string), excludeFromContext bool) (pinexec.Result, error) {
	ctx, cancel := context.WithCancel(context.Background())
	s.bashCancelMu.Lock()
	s.bashCancel = cancel
	s.bashCancelMu.Unlock()

	defer func() {
		s.bashCancelMu.Lock()
		s.bashCancel = nil
		s.bashCancelMu.Unlock()
		cancel()
	}()

	// Apply command prefix if configured
	prefix := s.SettingsManager.GetShellCommandPrefix()
	resolvedCommand := command
	if prefix != "" {
		resolvedCommand = prefix + "\n" + command
	}

	result, err := pinexec.Execute(ctx, resolvedCommand, onChunk)
	if err != nil {
		return result, err
	}

	// Record in session
	exitCode := result.ExitCode
	bashMsg := &store.BashExecutionMessage{
		Role:               "bashExecution",
		Command:            command,
		Output:             result.Output,
		ExitCode:           &exitCode,
		Cancelled:          result.Cancelled,
		Truncated:          result.Truncated,
		FullOutputPath:     result.FullOutputPath,
		Timestamp:          time.Now().UnixMilli(),
		ExcludeFromContext: excludeFromContext,
	}

	agentMsg := agent.AgentMessage{Custom: bashMsg}
	s.Agent.AppendMessage(agentMsg)
	s.SessionStore.AppendAgentMessage(agentMsg)

	return result, nil
}

// AbortBash cancels a running bash command.
func (s *AgentSession) AbortBash() {
	s.bashCancelMu.Lock()
	defer s.bashCancelMu.Unlock()
	if s.bashCancel != nil {
		s.bashCancel()
	}
}

// IsBashRunning returns whether a bash command is currently executing.
func (s *AgentSession) IsBashRunning() bool {
	s.bashCancelMu.Lock()
	defer s.bashCancelMu.Unlock()
	return s.bashCancel != nil
}

// ContextUsage holds the current context usage information.
type ContextUsage struct {
	// Tokens is the estimated context tokens, or -1 if unknown (e.g. right after compaction).
	Tokens int
	// ContextWindow is the model's context window size.
	ContextWindow int
	// Percent is the usage percentage (0-100+), or -1 if unknown.
	Percent float64
}

// GetContextUsage returns the current context usage estimate.
// Returns nil if no model is selected.
func (s *AgentSession) GetContextUsage() *ContextUsage {
	model := s.Model()
	if model == nil {
		return nil
	}

	contextWindow := model.ContextWindow
	if contextWindow <= 0 {
		return nil
	}

	// After compaction, the last assistant usage reflects pre-compaction context size.
	// We can only trust usage from an assistant that responded after the latest compaction.
	// If no such assistant exists, context token count is unknown until the next LLM response.
	branchEntries := s.SessionStore.GetBranch("")
	latestCompaction := GetLatestCompactionEntry(branchEntries)

	if latestCompaction != nil {
		hasPostCompactionUsage := false

		// Find compaction index in branch entries
		compactionIndex := -1
		for i := len(branchEntries) - 1; i >= 0; i-- {
			if branchEntries[i] == latestCompaction {
				compactionIndex = i
				break
			}
		}

		// Look for a valid assistant usage after the compaction entry
		for i := len(branchEntries) - 1; i > compactionIndex; i-- {
			entry := branchEntries[i]
			if entry.Type == "message" && len(entry.RawMessage) > 0 {
				var probe struct {
					Role       string   `json:"role"`
					StopReason string   `json:"stopReason"`
					Usage      ai.Usage `json:"usage"`
				}
				if json.Unmarshal(entry.RawMessage, &probe) == nil && probe.Role == "assistant" {
					if probe.StopReason != string(ai.StopReasonAborted) && probe.StopReason != string(ai.StopReasonError) {
						if calculateContextTokens(probe.Usage) > 0 {
							hasPostCompactionUsage = true
						}
					}
					break
				}
			}
		}

		if !hasPostCompactionUsage {
			return &ContextUsage{Tokens: -1, ContextWindow: contextWindow, Percent: -1}
		}
	}

	state := s.State()
	tokens := estimateContextTokensFromMessages(state.Messages)
	percent := float64(tokens) / float64(contextWindow) * 100

	return &ContextUsage{
		Tokens:        tokens,
		ContextWindow: contextWindow,
		Percent:       percent,
	}
}

// estimateContextTokensFromMessages estimates the total context tokens from messages.
// Uses the last valid assistant message's usage data plus trailing message estimates.
// This matches the TS estimateContextTokens function.
func estimateContextTokensFromMessages(messages []agent.AgentMessage) int {
	// Find last assistant message with valid usage
	var lastUsage *ai.Usage
	lastIndex := -1
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role() == "assistant" {
			a := messages[i].Message.AsAssistant()
			if a != nil && a.StopReason != ai.StopReasonAborted && a.StopReason != ai.StopReasonError {
				lastUsage = &a.Usage
				lastIndex = i
				break
			}
		}
	}

	if lastUsage == nil {
		// No valid assistant usage — estimate all messages via chars/4
		total := 0
		for _, msg := range messages {
			total += estimateMessageTokens(msg)
		}
		return total
	}

	usageTokens := calculateContextTokens(*lastUsage)
	trailingTokens := 0
	for i := lastIndex + 1; i < len(messages); i++ {
		trailingTokens += estimateMessageTokens(messages[i])
	}
	return usageTokens + trailingTokens
}

// estimateMessageTokens estimates token count for a single message using chars/4 heuristic.
func estimateMessageTokens(msg agent.AgentMessage) int {
	chars := 0
	switch {
	case msg.Message.AsUser() != nil:
		u := msg.Message.AsUser()
		if s, ok := u.Content.(string); ok {
			chars = len(s)
		}
	case msg.Message.AsAssistant() != nil:
		a := msg.Message.AsAssistant()
		for _, c := range a.Content {
			if c.Text != nil {
				chars += len(c.Text.Text)
			}
			if c.Thinking != nil {
				chars += len(c.Thinking.Thinking)
			}
			if c.ToolCall != nil {
				// Estimate by serializing arguments
				if argBytes, err := json.Marshal(c.ToolCall.Arguments); err == nil {
					chars += len(argBytes)
				}
				chars += len(c.ToolCall.Name)
			}
		}
	case msg.Message.AsToolResult() != nil:
		tr := msg.Message.AsToolResult()
		for _, c := range tr.Content {
			chars += len(c.Text)
		}
	}
	return (chars + 3) / 4 // chars/4, rounded up
}

// SessionStats holds statistics about the current session.
type SessionStats struct {
	SessionFile       string `json:"sessionFile,omitempty"`
	SessionID         string `json:"sessionId"`
	UserMessages      int    `json:"userMessages"`
	AssistantMessages int    `json:"assistantMessages"`
	ToolCalls         int    `json:"toolCalls"`
	ToolResults       int    `json:"toolResults"`
	TotalMessages     int    `json:"totalMessages"`
	Tokens            struct {
		Input      int `json:"input"`
		Output     int `json:"output"`
		CacheRead  int `json:"cacheRead"`
		CacheWrite int `json:"cacheWrite"`
		Total      int `json:"total"`
	} `json:"tokens"`
	Cost float64 `json:"cost"`
}

// GetSessionStats returns statistics about the current session.
func (s *AgentSession) GetSessionStats() SessionStats {
	state := s.State()
	var stats SessionStats
	stats.SessionFile = s.SessionStore.GetSessionFile()
	stats.SessionID = s.SessionStore.GetSessionID()
	stats.TotalMessages = len(state.Messages)

	for _, msg := range state.Messages {
		switch {
		case msg.Message.AsUser() != nil:
			stats.UserMessages++
		case msg.Message.AsAssistant() != nil:
			stats.AssistantMessages++
			a := msg.Message.AsAssistant()
			for _, c := range a.Content {
				if c.ToolCall != nil {
					stats.ToolCalls++
				}
			}
			stats.Tokens.Input += a.Usage.Input
			stats.Tokens.Output += a.Usage.Output
			stats.Tokens.CacheRead += a.Usage.CacheRead
			stats.Tokens.CacheWrite += a.Usage.CacheWrite
			stats.Cost += a.Usage.Cost.Total
		case msg.Message.AsToolResult() != nil:
			stats.ToolResults++
		}
	}
	stats.Tokens.Total = stats.Tokens.Input + stats.Tokens.Output + stats.Tokens.CacheRead + stats.Tokens.CacheWrite
	return stats
}

// GetLastAssistantText returns the text content of the last assistant message, or empty string.
func (s *AgentSession) GetLastAssistantText() string {
	state := s.State()
	for i := len(state.Messages) - 1; i >= 0; i-- {
		if a := state.Messages[i].Message.AsAssistant(); a != nil {
			for _, c := range a.Content {
				if c.Text != nil {
					return c.Text.Text
				}
			}
			return ""
		}
	}
	return ""
}

// NavigateTreeResult is the result of tree navigation.
type NavigateTreeResult struct {
	EditorText string
	Cancelled  bool
	Aborted    bool
}

// NavigateTree navigates to a specific entry in the session tree.
// If summarize is true, it creates a branch summary before navigating.
func (s *AgentSession) NavigateTree(entryID string, summarize bool, customInstructions string) (*NavigateTreeResult, error) {
	leafID := s.SessionStore.GetLeafID()
	if entryID == leafID {
		return &NavigateTreeResult{}, nil
	}

	if summarize {
		// Create branch with summary
		s.SessionStore.BranchWithSummary(leafID, "", nil, false)
	}

	// Branch to the new entry
	s.SessionStore.Branch(entryID)

	// Rebuild messages from the new branch
	ctx := s.SessionStore.BuildSessionContext()
	s.Agent.ReplaceMessages(ctx.Messages)
	s.sections.reset()
	s.restorePlan(ctx.PlanTitle, ctx.PlanEntries, ctx.PlanMetadata)

	// Find user message text at this entry for editor pre-fill
	entry := s.SessionStore.GetEntry(entryID)
	var editorText string
	if entry != nil && entry.Type == "message" {
		editorText = extractUserMessageText(entry.RawMessage)
	}

	return &NavigateTreeResult{EditorText: editorText}, nil
}

// SideQueryOptions overrides per-call settings for SideQuery.
// All fields are optional; nil/empty values inherit the session's current
// agent state. Used to support "advisor" patterns where the side query is
// routed to a different (typically stronger) model than the executor.
type SideQueryOptions struct {
	// Model is the model identifier (e.g. "claude-opus-4-x"). When empty,
	// the agent's current model is used.
	Model string

	// Provider is the provider identifier (e.g. "anthropic"). Optional even
	// when Model is set; if empty the registry resolves the unique provider
	// for the given model id, returning an error on ambiguity.
	Provider string

	// Effort overrides the thinking/reasoning level for this call.
	// Empty string inherits the agent's current ThinkingLevel.
	Effort ai.ThinkingLevel

	// Messages, when non-nil (an empty, non-nil slice included), REPLACES the
	// session transcript snapshot as the conversation the side query runs
	// on: the call sees the agent's system prompt, then exactly these turns,
	// then the question. An empty non-nil slice therefore means "no session
	// context at all". Used by the aside extension's strong-advisor mode,
	// which keeps its own append-only brief thread instead of shipping the
	// full session. Turns must alternate starting with "user".
	Messages []SideQueryMessage
}

// SideQueryMessage is one plain-text turn of a caller-supplied side-query
// thread. Role is "user" or "assistant".
type SideQueryMessage struct {
	Role string `json:"role"`
	Text string `json:"text"`
}

// sideQueryThread converts a caller-supplied thread to agent messages.
func sideQueryThread(thread []SideQueryMessage) ([]agent.AgentMessage, error) {
	now := time.Now().UnixMilli()
	out := make([]agent.AgentMessage, 0, len(thread))
	for i, m := range thread {
		switch m.Role {
		case "user":
			out = append(out, agent.NewAgentMessage(ai.NewUserMsg(m.Text, now)))
		case "assistant":
			out = append(out, agent.NewAgentMessage(ai.NewAssistantMsg(ai.AssistantMessage{
				Role:       "assistant",
				Content:    []ai.AssistantContent{ai.NewTextContent(m.Text)},
				StopReason: ai.StopReasonStop,
				Timestamp:  now,
			})))
		default:
			return nil, fmt.Errorf("messages[%d]: role must be \"user\" or \"assistant\", got %q", i, m.Role)
		}
	}
	return out, nil
}

// SideQueryDelta is a single streaming event from SideQueryStream. Type is
// one of "text", "thinking", "usage"; the relevant payload field is
// populated. Future kinds are additive — readers must ignore unknown types.
//
// On a "usage" delta the token counters are populated: TokensOut is the
// completion size, TokensIn the non-cached prompt tokens, and
// CacheRead/CacheWrite the prompt-cache hit and write sizes. The cache
// counters make the advisor path's cache behaviour observable from the
// extension layer — see docs/design/streaming-side-query.md.
type SideQueryDelta struct {
	Type       string `json:"type"`
	Text       string `json:"text,omitempty"`
	TokensOut  int    `json:"tokens_out,omitempty"`
	TokensIn   int    `json:"tokens_in,omitempty"`
	CacheRead  int    `json:"cache_read,omitempty"`
	CacheWrite int    `json:"cache_write,omitempty"`
}

// SideQueryResult is the terminating value of a side query (streaming or
// blocking). Text is the joined assistant text; Blocks is a per-block
// summary suitable for diagnosing redacted/empty responses; FinishReason
// mirrors the LLM's stop reason ("stop", "length", "toolUse", "error",
// "aborted") and is empty when unknown.
type SideQueryResult struct {
	Text         string               `json:"text"`
	Blocks       []agent.BlockSummary `json:"blocks"`
	FinishReason string               `json:"finish_reason,omitempty"`

	// Token accounting for the call, straight off the final assistant
	// message. TokensIn is the uncached prompt size, TokensOut the
	// completion, CacheRead the prompt-cache hit and CacheWrite the
	// prompt-cache write. Zero when the provider reports no usage.
	TokensIn   int `json:"tokens_in,omitempty"`
	TokensOut  int `json:"tokens_out,omitempty"`
	CacheRead  int `json:"cache_read,omitempty"`
	CacheWrite int `json:"cache_write,omitempty"`

	// ReasoningEffort is the thinking level the call was ACTUALLY dispatched
	// with, as observed at the transport layer — not necessarily the one
	// requested via SideQueryOptions.Effort. ai.StreamSimple downgrades
	// thinking-off to minimal for always-on adaptive models (and when a
	// provider rejects thinking-off), so a caller that asked for "off" in
	// order to change the response must check this before treating the
	// answer as a reasoning-off datapoint. Empty when unknown (e.g. no
	// reasoning level reached the transport).
	ReasoningEffort string `json:"reasoning_effort,omitempty"`
}

// SideQuery makes a one-shot, ephemeral LLM call using the current session
// context plus the given question. No tool ever runs and nothing is added to
// the session history. Delegates to Agent.SimplePrompt which reuses the
// agent's streamFn, api key resolution, and transport config.
//
// opts may be nil. When non-nil, the model/provider/effort overrides are
// applied for this single call only; session state is not mutated.
//
// NO-COMPACTION CONTRACT: SideQuery MUST NOT trigger auto-compaction, ever.
// SimplePrompt guarantees this (see its own contract comment). Do not replace
// SimplePrompt with a call that emits events to the session.
//
// If the internal LLM call fails (e.g. the context is overflowing), the error
// is returned as a non-nil error with a "side-query: ..." prefix so the caller
// (the aside extension) can surface it to the main LLM as a meaningful
// is_error tool result rather than silently swallowing the failure.
func (s *AgentSession) SideQuery(ctx context.Context, question string, opts *SideQueryOptions) (string, error) {
	result, err := s.SideQueryStream(ctx, question, opts, nil)
	if err != nil {
		return "", err
	}
	return result.Text, nil
}

// SideQueryStream is the streaming flavor of SideQuery. Behavior is
// identical to SideQuery except:
//
//   - onDelta (when non-nil) is called synchronously for each streaming
//     event from the LLM: text chunks, thinking chunks, and a single
//     terminal "usage" delta when token counts are known. Unknown agent
//     events are dropped at this layer.
//   - Returns a SideQueryResult with the joined text, per-block summary,
//     and the LLM's finish reason — rather than only a joined string.
//
// onDelta runs on the same goroutine that drives the LLM stream, so
// callers must keep callback work cheap; the next event blocks until the
// callback returns. onDelta=nil makes this exactly equivalent to SideQuery.
//
// NO-COMPACTION CONTRACT: SideQueryStream MUST NOT trigger auto-compaction.
// Inherited from Agent.SimplePromptStream — see its contract comment.
func (s *AgentSession) SideQueryStream(ctx context.Context, question string, opts *SideQueryOptions, onDelta func(SideQueryDelta)) (SideQueryResult, error) {
	var msgs []agent.AgentMessage
	if opts != nil && opts.Messages != nil {
		thread, err := sideQueryThread(opts.Messages)
		if err != nil {
			return SideQueryResult{}, fmt.Errorf("side-query: %w", err)
		}
		msgs = thread
	} else {
		// Snapshot current messages.
		state := s.Agent.State()
		msgs = make([]agent.AgentMessage, len(state.Messages))
		copy(msgs, state.Messages)
	}

	// Strip any in-flight tool call lacking a result before appending the
	// question. The assistant turn is committed on EventMessageEnd *before*
	// its tools run, so this snapshot can end with a dangling tool_use — most
	// often the very `aside` invocation driving this side query. Appending a
	// user question after a dangling tool_use yields a malformed context that
	// makes the model role-play a continuation of the executor turn (e.g.
	// narrating that the tool "failed") instead of answering. See
	// agent.StripUnmatchedToolCalls.
	msgs = agent.StripUnmatchedToolCalls(msgs)

	// Resolve overrides into Agent.SimplePrompt options.
	var promptOpts *agent.SimplePromptOptions
	if opts != nil && (opts.Model != "" || opts.Effort != "") {
		promptOpts = &agent.SimplePromptOptions{Reasoning: opts.Effort}
		if opts.Model != "" {
			model, err := s.resolveSideQueryModel(opts.Model, opts.Provider)
			if err != nil {
				return SideQueryResult{}, fmt.Errorf("side-query: %w", err)
			}
			promptOpts.Model = model
		}
	}

	// Main's tools, when this call can read main's prompt cache. They are
	// sent for the cache only: nothing on this path can run a tool.
	var mainTools []ai.Tool
	if opts == nil || opts.Messages == nil {
		var model *ai.Model
		if promptOpts != nil {
			model = promptOpts.Model
		}
		mainTools = s.sideQueryMainTools(model)
	}

	// Translate AgentEvents into SideQueryDeltas as they fire. We only care
	// about text/thinking deltas mid-stream; the terminal usage delta is
	// emitted from the final message_end below.
	var onEvent func(agent.AgentEvent)
	if onDelta != nil {
		onEvent = func(ev agent.AgentEvent) {
			if ev.Type != agent.EventMessageUpdate || ev.AssistantMessageEvent == nil {
				return
			}
			ame := ev.AssistantMessageEvent
			switch ame.Type {
			case ai.EventTextDelta:
				if ame.Delta != "" {
					onDelta(SideQueryDelta{Type: "text", Text: ame.Delta})
				}
			case ai.EventThinkingDelta:
				if ame.Delta != "" {
					onDelta(SideQueryDelta{Type: "thinking", Text: ame.Delta})
				}
			}
		}
	}

	// Observe the reasoning level the transport actually dispatches with.
	// ai.StreamSimple downgrades thinking-off for always-on adaptive models,
	// so "what we asked for" and "what was sent" can differ — and the aside
	// extension's redacted-reasoning retry depends on telling them apart.
	// The last report wins (the thinking-off fallback can report twice); it
	// is written from the stream goroutine and read only after
	// SimplePromptStream returns, so an atomic keeps it race-free.
	var resolvedReasoning atomic.Pointer[string]
	ask := func(tools []ai.Tool) (string, *ai.AssistantMessage, error) {
		q := question
		if tools != nil {
			q += sideQueryNoTools
		}
		callCtx := ai.WithReasoningObserver(withSideQuery(ctx, tools), func(level ai.ThinkingLevel) {
			lvl := string(level)
			resolvedReasoning.Store(&lvl)
		})
		turn := append(slices.Clip(msgs), agent.NewAgentMessage(ai.NewUserMsg(q, time.Now().UnixMilli())))
		return s.Agent.SimplePromptStream(callCtx, turn, promptOpts, onEvent)
	}

	text, msg, err := ask(mainTools)
	if err == nil && mainTools != nil && hasToolCall(msg.Content) {
		// The model wanted a tool instead of answering. Ask again without
		// tools: full price, but the caller gets an answer, not a marker.
		// Text already streamed stays streamed; the result is authoritative.
		first := msg.Usage
		if text, msg, err = ask(nil); msg != nil {
			msg.Usage.Input += first.Input
			msg.Usage.Output += first.Output
			msg.Usage.CacheRead += first.CacheRead
			msg.Usage.CacheWrite += first.CacheWrite
		}
	}
	resolvedEffort := ""
	if v := resolvedReasoning.Load(); v != nil {
		resolvedEffort = *v
	}
	if err != nil {
		// Prefix with "side-query:" so callers (e.g. the aside extension) can
		// surface a clear, attributable error to the main LLM instead of a
		// raw, context-free API error string.
		// Preserve any partial result available on the final message so the
		// caller can persist what we did manage to get.
		out := SideQueryResult{ReasoningEffort: resolvedEffort}
		if msg != nil {
			out.Blocks = agent.SummarizeBlocks(msg.Content)
			out.FinishReason = string(msg.StopReason)
			out.TokensIn = msg.Usage.Input
			out.TokensOut = msg.Usage.Output
			out.CacheRead = msg.Usage.CacheRead
			out.CacheWrite = msg.Usage.CacheWrite
		}
		return out, fmt.Errorf("side-query: %w", err)
	}

	// SimplePromptStream guarantees msg is non-nil when err is nil — see its
	// contract. Both fields below dereference msg unconditionally.

	// Emit a final usage delta once any token counter is known. The cache
	// counters matter as much as the output count on this path — they are
	// how the advisor path's cache behaviour is observed.
	if onDelta != nil && (msg.Usage.Output > 0 || msg.Usage.Input > 0 ||
		msg.Usage.CacheRead > 0 || msg.Usage.CacheWrite > 0) {
		onDelta(SideQueryDelta{
			Type:       "usage",
			TokensOut:  msg.Usage.Output,
			TokensIn:   msg.Usage.Input,
			CacheRead:  msg.Usage.CacheRead,
			CacheWrite: msg.Usage.CacheWrite,
		})
	}

	return SideQueryResult{
		Text:            text,
		Blocks:          agent.SummarizeBlocks(msg.Content),
		FinishReason:    string(msg.StopReason),
		TokensIn:        msg.Usage.Input,
		TokensOut:       msg.Usage.Output,
		CacheRead:       msg.Usage.CacheRead,
		CacheWrite:      msg.Usage.CacheWrite,
		ReasoningEffort: resolvedEffort,
	}, nil
}

// resolveSideQueryModel finds a model in the registry by id and (optional)
// provider. Returns an error when the registry is missing, the model is not
// found, or when no provider is given and the model id is ambiguous across
// providers.
func (s *AgentSession) resolveSideQueryModel(modelID, provider string) (*ai.Model, error) {
	if s.modelRegistry == nil {
		return nil, fmt.Errorf("model registry unavailable")
	}
	if provider != "" {
		m := s.modelRegistry.Find(provider, modelID)
		if m == nil {
			return nil, fmt.Errorf("model %q not found for provider %q", modelID, provider)
		}
		return m, nil
	}
	// No provider given — search across all available models for unique id match.
	var match *ai.Model
	for _, m := range s.modelRegistry.GetAll() {
		if m.ID == modelID {
			if match != nil {
				return nil, fmt.Errorf("model id %q is ambiguous; specify provider", modelID)
			}
			match = m
		}
	}
	if match == nil {
		return nil, fmt.Errorf("model %q not found", modelID)
	}
	return match, nil
}

// Close cleans up the session.
func (s *AgentSession) Close() {
	s.closeState()
	// Cancel any in-flight LLM stream before tearing down.
	if s.Agent != nil {
		s.Agent.Abort()
		dropResponseHeaders(s.Agent.GetSessionID())
		dropCtxRecorder(s.Agent.GetSessionID())
	}
	if s.unsubAgent != nil {
		s.unsubAgent()
	}
	if s.SessionStore != nil {
		s.SessionStore.Close()
	}
}

// RegisterSessionTools appends tools that require a session reference
// (e.g. the plan tool) to the agent's current tool set.
func (s *AgentSession) RegisterSessionTools() {
	s.Agent.UpdateTools(func(ts *agent.ToolSet) {
		ts.Add(tools.NewPlanTool(s, planCardPublisher(s.Observables())))
	})
}

// GetTools returns the current tool set.
//
// It returns a snapshot taken under the agent's lock, so callers on other
// goroutines (extension bridge calls) never race a concurrent UpdateTools.
func (s *AgentSession) GetTools() *agent.ToolSet {
	var out *agent.ToolSet
	s.Agent.UpdateTools(func(ts *agent.ToolSet) { out = ts.Clone() })
	return out
}

// mcpToolTimeout resolves the wall-clock bound for a single model-dispatched
// MCP tool call from settings (falling back to the default when no settings
// manager is present, e.g. in tests).
func (s *AgentSession) mcpToolTimeout() time.Duration {
	if s.SettingsManager == nil {
		return config.DefaultMCPToolTimeout
	}
	return s.SettingsManager.GetMCPToolTimeout()
}

// mcpPromptTimeout returns the MCP tool-call timeout to advertise in the
// system prompt, or 0 to advertise nothing. It advertises only when MCP is
// present (configured at build time, or an mcp__ tool is live in the tool set)
// AND the bound is enabled (> 0).
func (s *AgentSession) mcpPromptTimeout() time.Duration {
	timeout := s.mcpToolTimeout()
	if timeout <= 0 {
		return 0
	}
	if s.mcpConfigured || s.hasMCPTools() {
		return timeout
	}
	return 0
}

// hasMCPTools reports whether any MCP-adapted tool (mcp__ prefix) is currently
// registered in the agent's tool set.
func (s *AgentSession) hasMCPTools() bool {
	for _, name := range s.GetTools().Names() {
		if strings.HasPrefix(name, "mcp__") {
			return true
		}
	}
	return false
}

// Introspection is a snapshot of the current session's runtime state,
// returned by Introspect(). Shape is stable; unknown fields use zero values
// (for context.tokens/percent, -1 means genuinely unknown).
type Introspection struct {
	Version string `json:"version"`
	Mode    string `json:"mode"`
	Cwd     string `json:"cwd"`
	Session struct {
		ID   string `json:"id"`
		File string `json:"file"`
		Name string `json:"name"`
		// LeafID is the current entry id (the tip of the active branch).
		LeafID string `json:"leafId"`
		// ForkAt is the newest entry id that `fir --resume <file> --at <id>`
		// accepts: LeafID unless the leaf is mid tool call (e.g. while this
		// very tool call is running), then the entry before that turn.
		ForkAt string `json:"forkAt"`
	} `json:"session"`
	Model struct {
		ID            string `json:"id"`
		Provider      string `json:"provider"`
		ContextWindow int    `json:"contextWindow"`
	} `json:"model"`
	Context struct {
		Tokens      int     `json:"tokens"`
		Window      int     `json:"window"`
		Percent     float64 `json:"percent"`
		CompactMode string  `json:"compactMode"`
	} `json:"context"`
	Thinking struct {
		Current   string   `json:"current"`
		Available []string `json:"available"`
	} `json:"thinking"`
	Messages struct {
		User        int `json:"user"`
		Assistant   int `json:"assistant"`
		ToolCalls   int `json:"toolCalls"`
		ToolResults int `json:"toolResults"`
		Total       int `json:"total"`
	} `json:"messages"`
	Tokens struct {
		Input      int `json:"input"`
		Output     int `json:"output"`
		CacheRead  int `json:"cacheRead"`
		CacheWrite int `json:"cacheWrite"`
		Total      int `json:"total"`
	} `json:"tokens"`
	Cost float64 `json:"cost"`
	// Diagnostics are actionable configuration problems found while taking
	// the snapshot — empty in the healthy case. This is the channel the
	// doctor extension renders; adding a check here is additive and needs no
	// new bridge method.
	Diagnostics []Diagnostic `json:"diagnostics,omitempty"`
	// ProviderErrors are the last failed LLM requests of this session, oldest
	// first.
	ProviderErrors []ProviderError `json:"providerErrors"`
	// MCP lists every configured MCP server with its health state
	// (ok | connecting | needs_auth | token_expired | error | disabled),
	// config source, last error, tool count and the fir command that fixes
	// an unhealthy state, plus login_url / user_code while an automatic
	// relogin waits for the user.
	MCP struct {
		Servers []mcp.ServerHealth `json:"servers"`
	} `json:"mcp"`
}

// Diagnostic is one actionable configuration problem. Every field except File
// is required: a diagnostic the operator cannot act on immediately is noise.
type Diagnostic struct {
	Code        string `json:"code"`     // stable identifier, e.g. "stale_default_model"
	Severity    string `json:"severity"` // "warning" | "info"
	Summary     string `json:"summary"`
	Remediation string `json:"remediation"`
	File        string `json:"file,omitempty"` // file to edit, when there is one
}

// IntrospectOptions carries host-side context not reachable from AgentSession.
type IntrospectOptions struct {
	Version string
	Mode    string // "interactive" | "acp" | "print"
}

// Introspect returns a stable snapshot of this session's runtime state.
// Fields that AgentSession cannot determine on its own (version, mode)
// are supplied via opts.
func (s *AgentSession) Introspect(opts IntrospectOptions) Introspection {
	var out Introspection
	out.Version = opts.Version
	out.Mode = opts.Mode
	out.Cwd = s.cwd
	out.MCP.Servers = s.MCPHealth()
	if out.MCP.Servers == nil {
		out.MCP.Servers = []mcp.ServerHealth{}
	}

	stats := s.GetSessionStats()
	out.Session.ID = stats.SessionID
	out.Session.File = stats.SessionFile
	out.Session.LeafID = s.SessionStore.GetLeafID()
	out.Session.ForkAt = s.SessionStore.ForkableLeafID()
	out.Session.Name = s.SessionStore.GetSessionName()

	if m := s.Model(); m != nil {
		out.Model.ID = m.ID
		out.Model.Provider = string(m.Provider)
		out.Model.ContextWindow = m.ContextWindow
	}

	out.Context.Tokens = -1
	out.Context.Percent = -1
	if cu := s.GetContextUsage(); cu != nil {
		out.Context.Tokens = cu.Tokens
		out.Context.Window = cu.ContextWindow
		out.Context.Percent = cu.Percent
	}
	out.Context.CompactMode = s.CompactMode()

	out.Thinking.Current = s.ThinkingLevel()
	levels := s.GetAvailableThinkingLevels()
	out.Thinking.Available = make([]string, 0, len(levels))
	for _, l := range levels {
		out.Thinking.Available = append(out.Thinking.Available, string(l))
	}

	out.Messages.User = stats.UserMessages
	out.Messages.Assistant = stats.AssistantMessages
	out.Messages.ToolCalls = stats.ToolCalls
	out.Messages.ToolResults = stats.ToolResults
	out.Messages.Total = stats.TotalMessages

	out.Tokens.Input = stats.Tokens.Input
	out.Tokens.Output = stats.Tokens.Output
	out.Tokens.CacheRead = stats.Tokens.CacheRead
	out.Tokens.CacheWrite = stats.Tokens.CacheWrite
	out.Tokens.Total = stats.Tokens.Total
	out.Cost = stats.Cost
	out.Diagnostics = s.diagnostics()

	var replies []*ai.AssistantMessage
	for _, msg := range s.State().Messages {
		if a := msg.Message.AsAssistant(); a != nil {
			replies = append(replies, a)
		}
	}
	out.ProviderErrors = recentProviderErrors(replies)

	return out
}

// diagnostics runs the configuration checks. Computed per call over
// already-loaded state (a couple of map lookups), so there is nothing to cache
// and nothing to invalidate.
func (s *AgentSession) diagnostics() []Diagnostic {
	var out []Diagnostic
	if pin := models.StaleDefaultPinFor(s.SettingsManager, s.modelRegistry); pin != nil {
		out = append(out, Diagnostic{
			Code:        "stale_default_model",
			Severity:    "warning",
			Summary:     pin.Summary(),
			Remediation: pin.Remediation(),
			File:        pin.Path,
		})
	}
	return append(out, s.clientVersionGateDiagnostics()...)
}

// CompactMode reports the current auto-compaction mode for user-facing
// output: "server" > "client" > "off".
func (s *AgentSession) CompactMode() string {
	if s.SettingsManager == nil {
		return "off"
	}
	if sc := s.SettingsManager.GetServerCompaction(); sc != nil && sc.Enabled != nil && *sc.Enabled {
		return "server"
	}
	if s.SettingsManager.GetCompactionEnabled() {
		return "client"
	}
	return "off"
}
