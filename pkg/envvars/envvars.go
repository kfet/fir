// Package envvars is the single source of truth for all FIR_* environment
// variables. Both the CLI --help text and the embedded "self" skill read from
// this registry so they can never drift apart.
package envvars

import (
	"fmt"
	"strings"
)

// Var describes one environment variable.
type Var struct {
	Name        string // e.g. "FIR_DEBUG"
	Description string // short one-liner for help text
	Default     string // default value (empty string = none)
	Internal    bool   // if true, omitted from user-facing docs
}

// Registry is the canonical list. Keep it sorted by name.
var Registry = []Var{
	{Name: "FIR_AGENT_DIR", Description: "Override config/session directory (default: ~/.config/fir; CLI --agent-dir wins)"},
	{Name: "FIR_AUTH_STORAGE", Description: "Override the auth.storage setting: file, auto or keyring (where credential secrets live)"},
	{Name: "FIR_BIN", Description: "Path of the running fir binary; set by fir for its extensions so they can call `$FIR_BIN <verb>` (an inherited value is kept)"},
	{Name: "FIR_CACHE_RETENTION", Description: "Anthropic prompt cache retention (set to \"long\" for extended)"},
	{Name: "FIR_DEBUG", Description: "Enable debug logging (set to 1)"},
	{Name: "FIR_DEBUG_LOG", Description: "Debug log file path (default: <agent-dir>/debug.log)"},
	{Name: "FIR_EXT_TIMEOUT", Description: "Extension init handshake timeout in seconds (default: 30)"},
	{Name: "FIR_HARDWARE_CURSOR", Description: "Show hardware cursor in TUI (set to 1)"},
	{Name: "FIR_IDLE_EXIT", Description: "Exit after this long with no turn running (e.g. 6h); used for spawned agents by the idle_exit extension"},
	{Name: "FIR_MCP_CONFIG", Description: "Extra MCP config file path (--mcp-config flag wins)"},
	{Name: "FIR_MCP_OAUTH_REDIRECT_BASE", Description: "Public https base a reverse proxy forwards to fir's MCP OAuth callback; with no auth.redirect_uri fir listens on 127.0.0.1:<P> and uses <base>/<P>/callback (dynamic client registration only)"},
	{Name: "FIR_MCP_SHUTDOWN_GRACE", Description: "Grace before an stdio MCP server is SIGTERM/SIGKILL-ed on exit (Go duration, e.g. 500ms; default 500ms)"},
	{Name: "FIR_POE_CLIENT_ID", Description: "Override Poe OAuth client ID (default: fir's registered client)"},
	{Name: "FIR_POE_REDIRECT_URI", Description: "Override Poe OAuth redirect URI (defaults to http://localhost:1456/auth/callback)"},
	{Name: "FIR_PTY_SOCKET_DIR", Description: "Override directory for PTY socket files"},
	{Name: "FIR_REEXEC_CONTINUE", Description: "Internal: signal that session is being re-exec'd", Internal: true},
	{Name: "FIR_SESSION_STORES", Description: "Extra read-only session stores, label=path[,label=path]; replaces the sessionStores setting (empty = none)"},
	{Name: "FIR_TIMING", Description: "Enable request timing logs (set to 1)"},
}

// ProviderKeys lists the provider API key env vars (non-FIR_* but still
// important to document alongside).
var ProviderKeys = []Var{
	{Name: "ANTHROPIC_API_KEY", Description: "Anthropic Claude API key"},
	{Name: "ANTHROPIC_MODEL", Description: "Model id or Bedrock ARN to use (paired with CLAUDE_CODE_USE_BEDROCK=1)"},
	{Name: "AWS_PROFILE", Description: "AWS profile for Amazon Bedrock"},
	{Name: "CLAUDE_CODE_USE_BEDROCK", Description: "Set to 1 to route ANTHROPIC_MODEL through Amazon Bedrock"},
	{Name: "GEMINI_API_KEY", Description: "Google Gemini API key"},
	{Name: "GROQ_API_KEY", Description: "Groq API key"},
	{Name: "MINIMAX_API_KEY", Description: "MiniMax API key"},
	{Name: "MISTRAL_API_KEY", Description: "Mistral API key"},
	{Name: "OPENAI_API_KEY", Description: "OpenAI GPT API key"},
	{Name: "OPENROUTER_API_KEY", Description: "OpenRouter API key"},
	{Name: "POE_API_KEY", Description: "Poe API key (see https://poe.com/api_key)"},
	{Name: "XAI_API_KEY", Description: "xAI Grok API key"},
}

// FormatHelpText returns a formatted block suitable for CLI --help output.
// Each line is: "  %-32s - %s\n". Internal vars are excluded.
func FormatHelpText() string {
	var sb strings.Builder
	// Provider keys first
	for _, v := range ProviderKeys {
		fmt.Fprintf(&sb, "  %-32s - %s\n", v.Name, v.Description)
	}
	// Then FIR_ vars
	for _, v := range Registry {
		if v.Internal {
			continue
		}
		fmt.Fprintf(&sb, "  %-32s - %s\n", v.Name, v.Description)
	}
	return sb.String()
}

// FormatMarkdownTable returns a Markdown table for embedding in skill docs.
// Internal vars are excluded.
func FormatMarkdownTable() string {
	var sb strings.Builder
	sb.WriteString("| Variable | Description |\n")
	sb.WriteString("|----------|-------------|\n")
	for _, v := range ProviderKeys {
		fmt.Fprintf(&sb, "| `%s` | %s |\n", v.Name, v.Description)
	}
	for _, v := range Registry {
		if v.Internal {
			continue
		}
		fmt.Fprintf(&sb, "| `%s` | %s |\n", v.Name, v.Description)
	}
	return sb.String()
}
