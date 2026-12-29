package acp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	acpsdk "github.com/coder/acp-go-sdk"

	firlog "github.com/kfet/fir/pkg/log"
	"github.com/kfet/fir/pkg/mcp"
	"github.com/kfet/fir/pkg/session"
	"github.com/kfet/fir/pkg/session/store"
)

// ACP keeps only protocol glue here. Session settings are saved and restored
// by core (session.SessionState, next to each transcript); the ACP sessionId
// is the session's handle, which core keeps pointed at its transcript.

// clientSetup carries the values an ACP request supplied. Non-empty values
// override the saved state; nil/empty ones keep it.
type clientSetup struct {
	cwd        string
	mcpServers []acpsdk.McpServer
	meta       map[string]any
	transcript string
}

// handleMaxAge is how long an untouched sessionId binding is kept. Every
// turn refreshes it, so only abandoned sessions age out.
const handleMaxAge = 30 * 24 * time.Hour

// resolveTranscript returns the transcript bound to sessionID, migrating a
// legacy acp-sessions config on first sight.
func (pa *firAgent) resolveTranscript(sessionID string) string {
	if pa.agentDir == "" {
		return ""
	}
	if t := store.ResolveHandle(pa.agentDir, sessionID); t != "" {
		return t
	}
	if t := pa.migrateLegacyConfig(sessionID); t != "" {
		return t
	}
	// Older builds keyed state by the path id the client resumed with.
	if h := pa.ids.hint(sessionID); h != "" && h != sessionID {
		if t := store.ResolveHandle(pa.agentDir, h); t != "" {
			return t
		}
		return pa.migrateLegacyConfig(h)
	}
	return ""
}

// findTranscript returns the transcript a client means by the bare sessionID,
// or "". The path the client named wins. Then comes the binding, because a
// handoff moves it past the file that has the UUID in its name.
func (pa *firAgent) findTranscript(sessionID, cwd string) string {
	if h := pa.ids.hint(sessionID); h != "" {
		if t := pa.resolveSessionFilePath(h, cwd); t != "" {
			return t
		}
	}
	if t := pa.resolveTranscript(sessionID); t != "" {
		return t
	}
	if t := pa.resolveSessionFilePath(sessionID, cwd); t != "" {
		return t
	}
	return pa.transcriptBySavedHandle(sessionID, cwd)
}

// transcriptBySavedHandle finds the newest transcript of cwd whose saved state
// names sessionID as its handle. It recovers a lost binding: a pruned one, or
// one that fir v1.91.1 and older dropped on session/close.
func (pa *firAgent) transcriptBySavedHandle(sessionID, cwd string) string {
	if pa.agentDir == "" {
		return ""
	}
	dir := store.SessionDirForCwd(pa.agentDir, cwd)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	// Names start with the creation time, so the last match is the newest.
	for _, e := range slices.Backward(entries) {
		if e.IsDir() || !store.IsTranscriptName(e.Name()) {
			continue
		}
		path := filepath.Join(dir, e.Name())
		if st, ok := session.LoadState(path); ok && st.Runtime.Handle == sessionID {
			firlog.Info("acp: recovered lost session binding", "sessionId", sessionID)
			return path
		}
	}
	return ""
}

// legacyConfigDir is where fir v1.24.0 kept per-sessionId ACP configs.
func (pa *firAgent) legacyConfigDir() string {
	return filepath.Join(pa.agentDir, "acp-sessions")
}

// legacyConfig is the v1.24.0 acp-sessions file format.
type legacyConfig struct {
	Setup struct {
		Cwd        string                      `json:"cwd"`
		McpServers map[string]mcp.ServerConfig `json:"mcpServers"`
		Meta       map[string]any              `json:"meta"`
		Mode       string                      `json:"mode"`
	} `json:"setup"`
	Transcript string `json:"transcript"`
	Model      string `json:"model"`
	Thinking   string `json:"thinking"`
}

// migrateLegacyConfig converts a v1.24.0 acp-sessions config for sessionID
// into core session state next to its transcript plus a handle binding, then
// deletes it. Returns the transcript, or "" when there is nothing to migrate.
func (pa *firAgent) migrateLegacyConfig(sessionID string) string {
	sum := sha256.Sum256([]byte(sessionID))
	path := filepath.Join(pa.legacyConfigDir(), hex.EncodeToString(sum[:16])+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var old legacyConfig
	if err := json.Unmarshal(data, &old); err != nil || old.Transcript == "" || !fileExists(old.Transcript) {
		_ = os.Remove(path) // nothing to restore from
		return ""
	}
	if _, ok := session.LoadState(old.Transcript); !ok {
		st := session.SessionState{
			Runtime: session.RuntimeState{
				Cwd:        old.Setup.Cwd,
				McpServers: old.Setup.McpServers,
				Meta:       old.Setup.Meta,
				Mode:       old.Setup.Mode,
				Handle:     sessionID,
			},
			Conversation: session.ConversationState{Model: old.Model, Thinking: old.Thinking},
		}
		if err := store.WriteState(old.Transcript, st); err != nil {
			firlog.Warn("acp: legacy session config migration failed", "sessionId", sessionID, "err", err)
			return ""
		}
	}
	if err := store.BindHandle(pa.agentDir, sessionID, old.Transcript); err != nil {
		firlog.Warn("acp: legacy session config migration failed", "sessionId", sessionID, "err", err)
		return ""
	}
	_ = os.Remove(path)
	firlog.Info("acp: migrated legacy session config", "sessionId", sessionID,
		"mcpServers", session.ServerNames(old.Setup.McpServers))
	return old.Transcript
}

// pruneHandles drops sessionId bindings (and leftover legacy configs) not
// touched since cutoff.
func (pa *firAgent) pruneHandles(cutoff time.Time) {
	if pa.agentDir == "" {
		return
	}
	store.PruneHandles(pa.agentDir, cutoff)
	store.PruneDir(pa.legacyConfigDir(), cutoff)
}

// forgetSession drops sessionID's binding (and any legacy config) so it can
// no longer be rehydrated. Reports whether anything was bound.
func (pa *firAgent) forgetSession(sessionID string) bool {
	if pa.agentDir == "" {
		return false
	}
	bound := store.ForgetHandle(pa.agentDir, sessionID)
	if h := pa.ids.hint(sessionID); h != "" && h != sessionID && pa.forgetSession(h) {
		bound = true
	}
	pa.ids.drop(sessionID)
	sum := sha256.Sum256([]byte(sessionID))
	if os.Remove(filepath.Join(pa.legacyConfigDir(), hex.EncodeToString(sum[:16])+".json")) == nil {
		bound = true
	}
	return bound
}

// canRehydrate reports whether sessionID has saved state to come back to.
func (pa *firAgent) canRehydrate(sessionID string) bool {
	return pa.resolveTranscript(sessionID) != ""
}

// openSession is the single path that builds an in-memory session for
// session/new, session/load, session/resume and prompt-driven rehydration.
// It finds sessionID's transcript, lets req (nil for a rehydrate) override
// the saved client setup, and hands the rest to core, which restores the
// transcript's saved state.
func (pa *firAgent) openSession(ctx context.Context, sessionID string, req *clientSetup) (*firSession, bool, error) {
	transcript := ""
	if req != nil && req.transcript != "" {
		transcript = req.transcript
	} else {
		transcript = pa.resolveTranscript(sessionID)
	}
	saved, _ := session.LoadState(transcript)

	// The cwd decides tools and the session dir, so it is settled first.
	cwd := saved.Runtime.Cwd
	if req != nil && req.cwd != "" {
		cwd = req.cwd
	}
	if cwd == "" {
		cwd = defaultPromptCwd()
	}
	override := func(st *session.SessionState) {
		st.Runtime.Handle = sessionID
		st.Runtime.Cwd = cwd
		if req == nil {
			return
		}
		if req.mcpServers != nil {
			st.Runtime.McpServers = requestMCPServers(req.mcpServers)
		}
		if req.meta != nil {
			st.Runtime.Meta = req.meta
		}
	}

	// A client retry would otherwise leak the old session's goroutines.
	if existing, ok := pa.removeSession(sessionID); ok {
		pa.teardownSession(ctx, sessionID, existing)
	}

	entry, forked, err := pa.createSession(ctx, sessionID, cwd, transcript, override)
	if err != nil {
		return nil, false, fmt.Errorf("create session: %w", err)
	}

	// Client MCP servers connect in the background like any other: a slow
	// or broken one never delays the resume, and its saved tools answer
	// "not connected" until it is up (session/load replaces them).
	client := entry.session.SessionMCPServers()
	firlog.Info("acp session opened", "sessionId", sessionID, "restore", req == nil,
		"mcpServers", session.ServerNames(client), "transcript", transcript != "")
	return entry, forked, nil
}
