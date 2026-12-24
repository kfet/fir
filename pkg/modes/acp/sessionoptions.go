package acp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"

	acpsdk "github.com/coder/acp-go-sdk"
	"github.com/kfet/agent"

	"github.com/kfet/fir/pkg/ai"
	"github.com/kfet/fir/pkg/auth"
	"github.com/kfet/fir/pkg/config"
	firlog "github.com/kfet/fir/pkg/log"
	"github.com/kfet/fir/pkg/models"
	"github.com/kfet/fir/pkg/session"
	"github.com/kfet/fir/pkg/session/store"
)

// Session options (ACP v1, sessionCapabilities.options): session/options
// reports the config options a session would start with, without creating
// or resuming it, and session/new, session/load and session/resume accept
// initial values in params.configOptions.

// ResourceNotFoundError is the JSON-RPC code session/options answers for a
// sessionId that names no session.
const ResourceNotFoundError = -32002

// SessionOptionsRequest is the request for session/options.
type SessionOptionsRequest struct {
	Cwd                   string   `json:"cwd"`
	AdditionalDirectories []string `json:"additionalDirectories,omitempty"`
	SessionId             *string  `json:"sessionId,omitempty"`
}

// SessionOptionsResponse is the response for session/options.
type SessionOptionsResponse struct {
	ConfigOptions []SessionConfigOption `json:"configOptions"`
}

// initialConfigOption is one params.configOptions entry on session setup.
type initialConfigOption struct {
	ConfigId string
	Value    string
	Boolean  bool // type "boolean"; fir has no boolean options, so ignored
}

// parseInitialConfigOptions reads params.configOptions from a session setup
// request. Omitted and null mean no entries. A malformed entry or a
// duplicate configId is an error the caller answers with -32602.
func parseInitialConfigOptions(params json.RawMessage) ([]initialConfigOption, error) {
	var env struct {
		ConfigOptions json.RawMessage `json:"configOptions"`
	}
	if err := json.Unmarshal(params, &env); err != nil {
		return nil, err
	}
	raw := bytes.TrimSpace(env.ConfigOptions)
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("configOptions must be an array")
	}
	out := make([]initialConfigOption, 0, len(items))
	seen := make(map[string]bool, len(items))
	for i, item := range items {
		var e struct {
			ConfigId *string         `json:"configId"`
			Type     *string         `json:"type"`
			Value    json.RawMessage `json:"value"`
		}
		if err := json.Unmarshal(item, &e); err != nil {
			return nil, fmt.Errorf("configOptions[%d] must be an object", i)
		}
		if e.ConfigId == nil || *e.ConfigId == "" {
			return nil, fmt.Errorf("configOptions[%d]: configId is required", i)
		}
		if seen[*e.ConfigId] {
			return nil, fmt.Errorf("configOptions: duplicate configId %q", *e.ConfigId)
		}
		seen[*e.ConfigId] = true
		if string(bytes.TrimSpace(e.Value)) == "null" {
			return nil, fmt.Errorf("configOptions[%d]: value is required", i)
		}
		entry := initialConfigOption{ConfigId: *e.ConfigId}
		if e.Type != nil && *e.Type != "id" && *e.Type != "boolean" {
			return nil, fmt.Errorf("configOptions[%d]: unknown type %q", i, *e.Type)
		}
		if e.Type != nil && *e.Type == "boolean" {
			var b bool
			if err := json.Unmarshal(e.Value, &b); err != nil {
				return nil, fmt.Errorf("configOptions[%d]: value must be a boolean", i)
			}
			entry.Boolean = true
		} else if err := json.Unmarshal(e.Value, &entry.Value); err != nil {
			return nil, fmt.Errorf("configOptions[%d]: value must be a string", i)
		}
		out = append(out, entry)
	}
	return out, nil
}

// applyInitialConfigOptions applies setup entries in list order, each
// checked against the options as they are at that point. Entries with an
// unknown configId, a mismatched type, or a value the option does not allow
// (or that fails to apply) are ignored, as the spec requires.
func applyInitialConfigOptions(sessionID string, entry *firSession, entries []initialConfigOption) {
	for _, e := range entries {
		if !applyInitialConfigOption(entry, e) {
			firlog.Info("acp initial config option ignored", "sessionId", sessionID, "configId", e.ConfigId, "value", e.Value)
		}
	}
}

func applyInitialConfigOption(entry *firSession, e initialConfigOption) bool {
	if e.Boolean || !configValueAllowed(buildConfigOptions(entry), e.ConfigId, e.Value) {
		return false
	}
	switch e.ConfigId {
	case modelConfigID:
		provider, id, err := ParseModelID(e.Value)
		if err != nil {
			return false
		}
		m := entry.modelRegistry.Find(provider, id)
		if m == nil {
			return false
		}
		if err := entry.session.SetModel(m); err != nil {
			firlog.Warn("acp initial model not applied", "model", e.Value, "err", err)
			return false
		}
	case thinkingConfigID:
		entry.getThinkingAccessor().SetThinkingLevel(e.Value)
	default:
		return false
	}
	return true
}

// configValueAllowed reports whether value is one of the listed values of
// the select option configID.
func configValueAllowed(opts []SessionConfigOption, configID, value string) bool {
	for _, o := range opts {
		if o.Id != configID {
			continue
		}
		for _, v := range o.Options {
			if v.Value == value {
				return true
			}
		}
		return false
	}
	return false
}

// staticThinking is a thinkingAccessor over a resolved, not yet running
// session's model and level.
type staticThinking struct {
	model *ai.Model
	level string
}

func (s staticThinking) ThinkingLevel() string { return s.level }
func (s staticThinking) GetAvailableThinkingLevels() []agent.ThinkingLevel {
	return session.AvailableThinkingLevelsForModel(s.model)
}
func (staticThinking) SetThinkingLevel(string) {}

// sessionOptions answers session/options. It never creates, resumes or
// changes a session and connects to no MCP server.
func (pa *firAgent) sessionOptions(_ context.Context, params SessionOptionsRequest) (SessionOptionsResponse, error) {
	if params.Cwd == "" || !filepath.IsAbs(params.Cwd) {
		return SessionOptionsResponse{}, acpsdk.NewInvalidParams(map[string]any{"error": "cwd must be an absolute path"})
	}
	for _, d := range params.AdditionalDirectories {
		if !filepath.IsAbs(d) {
			return SessionOptionsResponse{}, acpsdk.NewInvalidParams(map[string]any{"error": "additionalDirectories must be absolute paths"})
		}
	}

	transcript := ""
	if params.SessionId != nil && *params.SessionId != "" {
		sid := *params.SessionId
		if entry := pa.lookupSession(canonicalSessionID(sid)); entry != nil {
			return SessionOptionsResponse{ConfigOptions: configOptionsForClient(entry)}, nil
		}
		transcript = pa.resolveSessionFilePath(canonicalSessionID(sid), params.Cwd)
		if transcript == "" && pa.agentDir != "" {
			transcript = store.ResolveHandle(pa.agentDir, canonicalSessionID(sid))
		}
		if transcript == "" {
			return SessionOptionsResponse{}, &acpsdk.RequestError{
				Code:    ResourceNotFoundError,
				Message: "Resource not found",
				Data:    rawJSON(map[string]any{"sessionId": sid}),
			}
		}
	}

	agentDir := resolveAgentDir()
	pa.mu.Lock()
	authStorage := pa.authStorage
	pa.mu.Unlock()
	if authStorage == nil {
		authStorage = auth.NewAuthStorage(filepath.Join(agentDir, "auth.json"))
	}
	reg := models.NewModelRegistry(authStorage, filepath.Join(agentDir, "models.json"))
	// Same live model lists a new session reads first (its disk cache), but
	// no fetch: session/options must stay cheap and side-effect free.
	reg.LoadLiveCaches(filepath.Join(agentDir, "cache"))
	settings := config.NewSettingsManager(params.Cwd, agentDir)
	model, thinking := session.ResolveInitialConfig(reg, settings, transcript)
	return SessionOptionsResponse{ConfigOptions: []SessionConfigOption{
		buildModelConfigOption(reg, model),
		buildThinkingConfigOptionFromAccessor(staticThinking{model: model, level: thinking}),
	}}, nil
}
