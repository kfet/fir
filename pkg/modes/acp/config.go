package acp

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	acpsdk "github.com/coder/acp-go-sdk"

	"github.com/kfet/agent"
	"github.com/kfet/fir/pkg/ai"
	firlog "github.com/kfet/fir/pkg/log"
	"github.com/kfet/fir/pkg/models"
)

const (
	thinkingConfigID = "thinking_level"
	modelConfigID    = "model"
)

// thinkingAccessor abstracts the thinking-level operations on a session.
type thinkingAccessor interface {
	ThinkingLevel() string
	GetAvailableThinkingLevels() []agent.ThinkingLevel
	SetThinkingLevel(level string)
}

// thinkingLevelNames maps thinking levels to human-readable labels.
var thinkingLevelNames = map[agent.ThinkingLevel]string{
	agent.ThinkingOff:     "Off",
	agent.ThinkingMinimal: "Minimal",
	agent.ThinkingLow:     "Low",
	agent.ThinkingMedium:  "Medium",
	agent.ThinkingHigh:    "High",
	agent.ThinkingXHigh:   "Extra High",
}

// buildThinkingConfigOptionFromAccessor creates a SessionConfigOption for the thinking level selector.
func buildThinkingConfigOptionFromAccessor(s thinkingAccessor) SessionConfigOption {
	available := s.GetAvailableThinkingLevels()
	current := s.ThinkingLevel()
	if current == "" {
		current = string(agent.ThinkingOff)
	}

	options := make([]SessionConfigSelectOption, len(available))
	for i, lvl := range available {
		name := thinkingLevelNames[lvl]
		if name == "" {
			name = strings.ToUpper(string(lvl)[:1]) + string(lvl)[1:]
		}
		options[i] = SessionConfigSelectOption{
			Value: string(lvl),
			Name:  name,
		}
	}

	desc := "Controls the depth of reasoning the model uses"
	return SessionConfigOption{
		Type:         "select",
		Id:           thinkingConfigID,
		Name:         "Thinking",
		Description:  &desc,
		Category:     SessionConfigCategoryThoughtLevel,
		CurrentValue: current,
		Options:      options,
	}
}

// buildModelConfigOption creates a SessionConfigOption for the model selector.
func buildModelConfigOption(reg *models.ModelRegistry, currentModel *ai.Model) SessionConfigOption {
	// Sorted like BuildModelState: GetAvailable's order varies per call, and
	// session/options must list what session/new lists, in the same order.
	available := models.SortModels(reg.GetAvailable(), nil)
	options := make([]SessionConfigSelectOption, 0, len(available))
	for _, m := range available {
		value := fmt.Sprintf("%s/%s", m.Provider, m.ID)
		name := fmt.Sprintf("%s / %s", m.Name, shortProvider(m.Provider))
		options = append(options, SessionConfigSelectOption{
			Value: value,
			Name:  name,
		})
	}

	currentValue := ""
	if currentModel != nil {
		currentValue = fmt.Sprintf("%s/%s", currentModel.Provider, currentModel.ID)
	}

	desc := "The model to use for this session"
	return SessionConfigOption{
		Type:         "select",
		Id:           modelConfigID,
		Name:         "Model",
		Description:  &desc,
		Category:     SessionConfigCategoryModel,
		CurrentValue: currentValue,
		Options:      options,
	}
}

// buildConfigOptions returns all session config options for the given session.
func buildConfigOptions(entry *firSession) []SessionConfigOption {
	// The model comes first: the thinking levels on offer depend on it, and
	// clients send initial values in this order (session options).
	var opts []SessionConfigOption
	// Model config only if we have a real session with model registry.
	if entry.session != nil && entry.modelRegistry != nil {
		opts = append(opts, buildModelConfigOption(entry.modelRegistry, entry.session.Model()))
	}
	opts = append(opts, buildThinkingConfigOptionFromAccessor(entry.getThinkingAccessor()))
	return opts
}

// configOptionsForClient is buildConfigOptions for a response the client
// gets. It records the model list, so sendModelsIfChanged sends only news.
func configOptionsForClient(entry *firSession) []SessionConfigOption {
	entry.modelsMu.Lock()
	defer entry.modelsMu.Unlock()
	opts := buildConfigOptions(entry)
	entry.sentModels = modelChoices(opts)
	return opts
}

// modelChoices returns the choices of the model option.
func modelChoices(opts []SessionConfigOption) []SessionConfigSelectOption {
	for _, o := range opts {
		if o.Id == modelConfigID {
			return o.Options
		}
	}
	return nil
}

// sendModelsIfChanged sends config_option_update when the session's model
// list differs from the one the client has. Clients thus need not poll
// session/options to see a new model.
func (pa *firAgent) sendModelsIfChanged(sessionID string) {
	entry := pa.lookupSession(sessionID)
	if entry == nil || pa.conn == nil {
		return
	}
	entry.modelsMu.Lock()
	defer entry.modelsMu.Unlock()
	if entry.sentModels == nil {
		return // the session/new response will carry the list
	}
	opts := buildConfigOptions(entry)
	choices := modelChoices(opts)
	if slices.Equal(choices, entry.sentModels) {
		return
	}
	err := pa.conn.SessionUpdate(context.Background(), acpsdk.SessionNotification{
		SessionId: acpsdk.SessionId(sessionID),
		Update:    acpsdk.SessionUpdate{ConfigOptionUpdate: &acpsdk.SessionConfigOptionUpdate{ConfigOptions: sdkConfigOptions(opts)}},
	})
	if err != nil {
		firlog.Warn("acp config_option_update: delivery failed", "session", sessionID, "err", err)
		return
	}
	entry.sentModels = choices
	firlog.Info("acp model list changed", "sessionId", sessionID, "models", len(choices))
}

// SetSessionConfigOption handles the session/set_config_option method.
// setSessionConfigOptionLocal is fir's original session/set_config_option
// implementation, kept on fir's own flat request/response types (types.go).
// The SDK turned the request into a Boolean|ValueId union in v0.13; fir's own
// dispatch table (conn.go) still decodes the flat form it has always spoken.
func (pa *firAgent) setSessionConfigOptionLocal(_ context.Context, params SetSessionConfigOptionRequest) (SetSessionConfigOptionResponse, error) {
	pa.mu.Lock()
	entry, ok := pa.sessions[params.SessionId]
	pa.mu.Unlock()
	if !ok {
		return SetSessionConfigOptionResponse{}, newSessionNotFound(params.SessionId)
	}

	switch params.ConfigId {
	case modelConfigID:
		provider, modelID, err := ParseModelID(params.Value)
		if err != nil {
			return SetSessionConfigOptionResponse{}, err
		}
		model := entry.modelRegistry.Find(provider, modelID)
		if model == nil {
			return SetSessionConfigOptionResponse{}, fmt.Errorf("model not found: %s", params.Value)
		}
		if err := entry.session.SetModel(model); err != nil {
			return SetSessionConfigOptionResponse{}, err
		}
		firlog.Info("acp set model via config", "sessionId", params.SessionId, "model", params.Value)

	case thinkingConfigID:
		accessor := entry.getThinkingAccessor()
		requested := agent.ThinkingLevel(params.Value)
		// Reject values that aren't real thinking levels; clamp real-but-unsupported
		// levels down the canonical ladder to the highest the model supports.
		if !agent.IsCanonicalThinkingLevel(requested) {
			return SetSessionConfigOptionResponse{}, fmt.Errorf("invalid thinking level: %q", params.Value)
		}
		available := accessor.GetAvailableThinkingLevels()
		clamped := agent.ClampThinkingLevel(requested, available)
		accessor.SetThinkingLevel(string(clamped))
		if clamped != requested {
			firlog.Info("acp clamped thinking level", "sessionId", params.SessionId, "requested", params.Value, "clamped", string(clamped))
		} else {
			firlog.Info("acp set thinking level", "sessionId", params.SessionId, "level", params.Value)
		}
	default:
		return SetSessionConfigOptionResponse{}, fmt.Errorf("unknown config option: %s", params.ConfigId)
	}

	return SetSessionConfigOptionResponse{
		ConfigOptions: configOptionsForClient(entry),
	}, nil
}

// SetSessionConfigOption satisfies acpsdk.Agent. v0.13 modelled the request as
// a union — a boolean toggle or a value-id selection — so this flattens either
// variant onto fir's existing string-valued implementation.
//
// The response's ConfigOptions are left empty: rebuilding fir's option set as
// the SDK's SessionConfigOption union duplicates buildConfigOptions for a path
// no current client takes (fir's own dispatch route returns the full set).
// Worth revisiting if fir ever drops its own dispatch table.
func (pa *firAgent) SetSessionConfigOption(ctx context.Context, params acpsdk.SetSessionConfigOptionRequest) (acpsdk.SetSessionConfigOptionResponse, error) {
	var flat SetSessionConfigOptionRequest
	switch {
	case params.ValueId != nil:
		flat = SetSessionConfigOptionRequest{
			SessionId: string(params.ValueId.SessionId),
			ConfigId:  string(params.ValueId.ConfigId),
			Value:     string(params.ValueId.Value),
		}
	case params.Boolean != nil:
		flat = SetSessionConfigOptionRequest{
			SessionId: string(params.Boolean.SessionId),
			ConfigId:  string(params.Boolean.ConfigId),
			Value:     strconv.FormatBool(params.Boolean.Value),
		}
	default:
		return acpsdk.SetSessionConfigOptionResponse{}, acpsdk.NewInvalidParams(map[string]any{
			"error": "set_config_option requires either a boolean or a value-id variant",
		})
	}
	if _, err := pa.setSessionConfigOptionLocal(ctx, flat); err != nil {
		return acpsdk.SetSessionConfigOptionResponse{}, err
	}
	return acpsdk.SetSessionConfigOptionResponse{}, nil
}

// sdkConfigOptions converts fir's flat select options to the SDK's union.
func sdkConfigOptions(opts []SessionConfigOption) []acpsdk.SessionConfigOption {
	out := make([]acpsdk.SessionConfigOption, len(opts))
	for i, o := range opts {
		choices := make(acpsdk.SessionConfigSelectOptionsUngrouped, len(o.Options))
		for j, c := range o.Options {
			choices[j] = acpsdk.SessionConfigSelectOption{
				Value:       acpsdk.SessionConfigValueId(c.Value),
				Name:        c.Name,
				Description: c.Description,
			}
		}
		category := acpsdk.SessionConfigOptionCategory(o.Category)
		out[i] = acpsdk.SessionConfigOption{Select: &acpsdk.SessionConfigOptionSelect{
			Type:         o.Type,
			Id:           acpsdk.SessionConfigId(o.Id),
			Name:         o.Name,
			Description:  o.Description,
			Category:     &category,
			CurrentValue: acpsdk.SessionConfigValueId(o.CurrentValue),
			Options:      acpsdk.SessionConfigSelectOptions{Ungrouped: &choices},
		}}
	}
	return out
}
