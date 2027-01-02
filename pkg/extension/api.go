package extension

import (
	"context"

	"github.com/kfet/agent"
	"github.com/kfet/fir/pkg/ai"
	"github.com/kfet/fir/pkg/session"
	"github.com/kfet/fir/pkg/session/store"
)

// BridgeAPI is the subset of the session API that external process
// extensions can call. Implemented by SessionBridge in session_bridge.go.
type BridgeAPI interface {
	Exec(command string, args []string) (ExecResult, error)
	SendMessage(spec CustomMessageSpec, opts *SendMessageOptions)
	SendUserMessage(content string, opts *SendUserMessageOptions)
	SetSessionName(name string)
	GetSessionName() string
	// PendingSteers returns how many steering messages are queued but not
	// yet delivered to the model. Long-running tools (wait, pipe) poll it and
	// yield so the steer is seen promptly.
	PendingSteers() int
	// GetSessionFile returns the absolute path to the session's JSONL
	// transcript on disk, or "" for in-memory (non-persisted) sessions.
	// The file is created at session start and appended to as events occur,
	// so observers (e.g. `fir observe`) can `tail -F` it from byte 0.
	GetSessionFile() string
	// GetSessionID returns the unique identifier for the current session.
	GetSessionID() string
	SetLabel(entryID string, label string)
	ClearLabel(entryID string)
	SetModel(model *ai.Model) bool
	// GetAvailableModels returns the set of models the session's model
	// registry currently considers live and authed (registry.GetAvailable()).
	// Extensions query this to adapt routing to runtime availability — e.g.
	// the aside advisor degrades to the highest available flagship when its
	// configured default has gone unavailable. Returns nil when no registry
	// is reachable (e.g. the auth helper's nop bridge).
	GetAvailableModels() []*ai.Model
	// GetProviderModelIDs returns the IDs of every model the session's
	// registry defines for provider — built-in, extension-registered and
	// catalog-overlay alike — regardless of live availability. Handed to
	// auth/list_models so a probing extension checks overlay-added IDs too.
	// Returns nil when no registry is reachable.
	GetProviderModelIDs(provider string) []string
	// GetClientVersion returns the effective third-party client version pin
	// for key (a catalog-overlay clientVersions JSON name, e.g.
	// "claudeCode"): the newer of the published overlay's value and the
	// compiled-in floor. Used to expand {clientVersion.<key>} placeholders
	// in extension-declared header templates, and passed to hooks that make
	// their own HTTP calls. Returns "" for an unknown key.
	GetClientVersion(key string) string
	ContinueSession() error
	SideQuery(question string, opts *session.SideQueryOptions) (string, error)
	// SideQueryStream is the streaming flavor of SideQuery. onDelta is
	// called for each text/thinking/usage delta as the LLM streams; nil
	// makes it equivalent to SideQuery. Returns the full result on
	// completion. Same NO-COMPACTION contract as SideQuery.
	SideQueryStream(question string, opts *session.SideQueryOptions, onDelta func(session.SideQueryDelta)) (session.SideQueryResult, error)
	RegisterTool(def ToolDefinition)
	// SetSessionData stores a key/value pair in the extension's session data
	// store.  Values are persisted across /reexec via the reexec sidecar and
	// are handed back to the extension in the session_start event params under
	// the "session_data" key.
	SetSessionData(key, value string)
	// GetSessionData retrieves a previously stored value.  Returns ("", false)
	// when the key is absent.
	GetSessionData(key string) (string, bool)
	// CallTool executes a registered tool by name and returns its result.
	// Used by extensions that need to call other tools programmatically
	// (e.g. the aside extension).
	CallTool(ctx context.Context, name string, params map[string]any) (ToolResult, error)
	// ListTools returns the names and parameter schemas of all registered tools.
	ListTools() []ToolInfo
	// PrependContext appends a [SYS_EXT] user message to the conversation
	// and saves it in the transcript; text already injected is not re-added.
	PrependContext(content string)
	// ReportProgress sends a transient status message to the UI
	// (e.g. "Calling Read..."). Only meaningful while a tool is executing.
	ReportProgress(message string)
	// Introspect returns a snapshot of the session's runtime state.
	Introspect() session.Introspection
	// GetObservableStore returns the per-session observable cards
	// store, or nil for hosts without one (e.g. the auth helper).
	// Wired into Bridge at startOne.
	GetObservableStore() *store.ObservableStore
	// RestartSession aborts any in-flight stream, clears the session
	// (LLM history, plan, system prompt rebuild) and submits prompt as
	// the first message of the fresh session. Returns an error when the
	// active mode does not support restart (e.g. ACP, headless).
	//
	// If prependContext is non-empty, it is injected into the fresh
	// session via AgentSession.PrependContext (a [SYS_EXT]-wrapped user
	// message) before prompt is submitted. Used by self_handoff to carry
	// the briefing across the session boundary in-context, without a
	// filesystem artifact.
	//
	// The call is "fire-and-forget on the agent loop": Abort() is invoked
	// synchronously so the in-flight tool call's result is short-circuited;
	// the rest (clear + PrependContext + Prompt) happens asynchronously.
	// Callers therefore must not rely on any state from the *current* turn
	// surviving.
	// wait=true marks a restart whose new session waits for the user; it
	// returns ErrUnansweredWait while user messages are unanswered.
	RestartSession(prompt, prependContext string, wait bool) error
	// BranchTo forks the conversation at entryID (an ancestor of the
	// current leaf, or "root") with summary as a branch_summary entry; the
	// old branch stays in the tree. Mid-turn it applies after the current
	// tool batch and the turn continues on the new branch.
	// A non-empty ifLeaf makes it fail unless the session is idle and
	// ifLeaf is still the current leaf.
	BranchTo(entryID, summary, ifLeaf string) error
	// ReloadExtension reloads exactly one extension by name: it stops the
	// currently running instance (if any), removes only that extension's
	// tools, and re-spawns the edited/new version from disk. A deleted
	// file results in a stop-only unload. Builtins and self-reload are
	// refused. Returns an error when reload is unsupported (no manager
	// wired) or the target cannot be reloaded.
	ReloadExtension(name string) error
	// ReloadMCP re-reads MCP config from disk and applies the diff to
	// the running MCP servers. Returns a result containing any collisions
	// detected (when multiple config files define the same server name)
	// and any errors from individual server starts/restarts.
	ReloadMCP() (ReloadMCPResult, error)
	// ReloadResources schedules a reload of skills, themes, the system
	// prompt and the model registry. Deferred: it runs once after the
	// current turn ends (repeated calls collapse); a change summary is
	// injected for the next turn. Settings, extensions and MCP servers are
	// not touched.
	ReloadResources() error
	// ListExtensions returns one entry per extension currently running in
	// this session (name, canonical ID, scope, path, registered tools).
	// Extensions use it to verify that a file they just wrote actually
	// became a live extension — a file that fails discovery (missing
	// frontmatter, not executable, mode-gated) is simply absent here.
	// Returns nil for hosts without an extension manager wired.
	ListExtensions() []ExtensionInfo
}

// ExtensionInfo describes one running extension, as reported to extensions
// over the `list_extensions` RPC.
type ExtensionInfo struct {
	Name  string   `json:"name"`
	ID    string   `json:"id,omitempty"`
	Scope string   `json:"scope,omitempty"`
	Path  string   `json:"path,omitempty"`
	Tools []string `json:"tools,omitempty"`
}

// ExecResult is the result of a shell command.
type ExecResult struct {
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
	ExitCode int    `json:"exit_code"`
}

// CustomMessageSpec describes a custom message to inject.
type CustomMessageSpec struct {
	CustomType string `json:"custom_type"`
	Content    any    `json:"content"`
	Display    bool   `json:"display"`
}

// SendMessageOptions configures message delivery.
type SendMessageOptions struct {
	TriggerTurn bool   `json:"trigger_turn"`
	DeliverAs   string `json:"deliver_as"`
}

// SendUserMessageOptions configures user message delivery.
type SendUserMessageOptions struct {
	DeliverAs string `json:"deliver_as"`
}

// ToolDisplayHint is an alias for agent.ToolDisplayHint.
type ToolDisplayHint = agent.ToolDisplayHint

// TitleArg is an alias for agent.TitleArg.
type TitleArg = agent.TitleArg

// ToolDefinition defines a tool registered by an external extension.
type ToolDefinition struct {
	Name        string
	Description string
	Parameters  map[string]any
	DisplayHint *ToolDisplayHint
	Execute     ToolExecuteFunc
	// Bridge is the owning Bridge (set by Bridge.RegisterTools).
	// Used by SessionBridge to wire per-call progress reporting.
	Bridge *Bridge
}

// ToolExecuteFunc executes a tool.
type ToolExecuteFunc func(ctx ToolContext) (ToolResult, error)

// ToolContext provides context for tool execution.
type ToolContext struct {
	Context    context.Context
	ToolCallID string
	Params     map[string]any
}

// ToolResult is the result of a tool execution.
type ToolResult struct {
	Content []ai.ToolResultContent `json:"content"`
	IsError bool                   `json:"is_error"`
	Details map[string]any         `json:"details,omitempty"`
	// Meta is small, structured metadata the LLM should see alongside the
	// content (e.g. a content hash). Rendered into the provider-bound
	// message by core; the text content stays clean for extensions.
	Meta map[string]string `json:"meta,omitempty"`
}

// ToolInfo describes a registered tool's name and parameter schema.
type ToolInfo struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Parameters  map[string]any `json:"parameters,omitempty"`
	// Deferred marks a tool of a "deferred" MCP server: callable through
	// call_tool, but not on the model's tool list.
	Deferred bool `json:"deferred,omitempty"`
	// Server names the MCP server of a deferred tool.
	Server string `json:"server,omitempty"`
}

// ReloadMCPResult is returned by ReloadMCP with collision and error details.
type ReloadMCPResult struct {
	// Collisions records server names that were shadowed during config merge.
	Collisions []MCPCollision `json:"collisions,omitempty"`
	// Errors records per-server or global errors from the reload.
	Errors []MCPServerError `json:"errors,omitempty"`
}

// MCPCollision records when a server name is shadowed during config merging.
// This is a local mirror of mcp.Collision to avoid a pkg/extension → pkg/mcp
// import (which might create cycles in some call graphs). Conversion happens
// at the app.go callback boundary.
type MCPCollision struct {
	Server        string   `json:"server"`
	WonFile       string   `json:"won_file"`
	ShadowedFiles []string `json:"shadowed_files"`
}

// MCPServerError records an error from an individual MCP server during reload.
type MCPServerError struct {
	Server  string `json:"server"`
	Message string `json:"message"`
}

// ConvertMCPCollision converts a single collision struct. Used by callers
// with access to mcp.Collision who need to populate ReloadMCPResult.
func ConvertMCPCollision(server, wonFile string, shadowedFiles []string) MCPCollision {
	return MCPCollision{Server: server, WonFile: wonFile, ShadowedFiles: shadowedFiles}
}
