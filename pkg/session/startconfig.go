package session

import (
	"fmt"
	"strings"

	"github.com/kfet/fir/pkg/ai"
	"github.com/kfet/fir/pkg/config"
	"github.com/kfet/fir/pkg/models"
	"github.com/kfet/fir/pkg/session/store"
)

// resolveStartConfig picks the model and thinking level a session is built
// with, before its saved state is applied (see restoreState). optModel and
// optThinking are caller pins; empty means "resolve". The returned message
// explains a model fallback, or is empty.
func resolveStartConfig(modelRegistry *models.ModelRegistry, settingsManager *config.SettingsManager, existingSession store.SessionContext, hasExistingSession bool, optModel *ai.Model, optThinking string) (*ai.Model, string, string) {
	// Resolve model
	model := optModel
	var modelFallbackMessage string

	if model == nil && hasExistingSession && existingSession.Model != nil {
		restored := modelRegistry.Find(existingSession.Model.Provider, existingSession.Model.ModelID)
		// Use HasConfiguredAuth (not GetApiKey != "") so OAuth-authenticated
		// providers (e.g. Anthropic via /login) count as restorable. Otherwise
		// every -c restore of an OAuth model spuriously falls back, often to the
		// very same model: "Could not restore X. Using X."
		if restored != nil && modelRegistry.HasConfiguredAuth(restored) {
			model = restored
		}
		if model == nil {
			modelFallbackMessage = fmt.Sprintf("Could not restore model %s/%s",
				existingSession.Model.Provider, existingSession.Model.ModelID)
		}
	}

	if model == nil {
		result := models.FindInitialModel(models.FindInitialModelOptions{
			IsContinuing:         hasExistingSession,
			DefaultProvider:      settingsManager.GetDefaultProvider(),
			DefaultModelID:       settingsManager.GetDefaultModel(),
			DefaultThinkingLevel: settingsManager.GetDefaultThinkingLevel(),
			ModelRegistry:        modelRegistry,
		})
		model = result.Model
		if model == nil {
			if modelFallbackMessage == "" {
				modelFallbackMessage = "No models available. Use /login or set an API key environment variable."
			}
		} else if modelFallbackMessage != "" {
			// If we fell back to the exact same model that was recorded, the
			// warning is meaningless noise — suppress it.
			if existingSession.Model != nil &&
				model.Provider == existingSession.Model.Provider &&
				model.ID == existingSession.Model.ModelID {
				modelFallbackMessage = ""
			} else {
				modelFallbackMessage += fmt.Sprintf(". Using %s/%s", model.Provider, model.ID)
			}
		}
	}

	// Resolve thinking level
	thinkingLevel := optThinking
	if thinkingLevel == "" && hasExistingSession {
		if existingSession.ThinkingLevel != "" {
			thinkingLevel = existingSession.ThinkingLevel
		} else {
			tl := settingsManager.GetDefaultThinkingLevel()
			if tl == "" {
				tl = string(config.DefaultThinkingLevel)
			}
			thinkingLevel = tl
		}
	}
	if thinkingLevel == "" {
		tl := settingsManager.GetDefaultThinkingLevel()
		if tl == "" {
			tl = string(config.DefaultThinkingLevel)
		}
		thinkingLevel = tl
	}
	if model == nil || !model.Reasoning {
		thinkingLevel = "off"
	}
	return model, thinkingLevel, modelFallbackMessage
}

// ResolveInitialConfig returns the model and thinking level a session opened
// on transcript (empty for a new session) would start with, without opening,
// locking or writing anything. It is the CreateAgentSession resolution
// followed by restoreState's adoption of the saved conversation settings.
func ResolveInitialConfig(modelRegistry *models.ModelRegistry, settingsManager *config.SettingsManager, transcript string) (*ai.Model, string) {
	var existing store.SessionContext
	if transcript != "" {
		existing, _ = store.ReadSessionContext(transcript)
	}
	model, thinking, _ := resolveStartConfig(modelRegistry, settingsManager, existing, len(existing.Messages) > 0, nil, "")
	if transcript == "" {
		return model, thinking
	}
	saved, _ := LoadState(transcript)
	conv := saved.Conversation
	if provider, id, found := strings.Cut(conv.Model, "/"); found {
		if m := modelRegistry.Find(provider, id); m != nil {
			model = m
		}
	}
	if conv.Thinking != "" {
		thinking = conv.Thinking
	}
	return model, thinking
}
