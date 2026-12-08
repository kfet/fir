package acp

import (
	"context"
	"errors"
	"fmt"
	"os"

	acpsdk "github.com/coder/acp-go-sdk"
	"github.com/google/uuid"

	firlog "github.com/kfet/fir/pkg/log"
	"github.com/kfet/fir/pkg/session/store"
)

// deletedSuffix marks a soft-deleted transcript. store.IsTranscriptName
// rejects the name, so session/list, session/load and session/resume skip it,
// and renaming it back restores the session.
const deletedSuffix = ".deleted"

// DeleteSession handles session/delete. Deletion is soft: the transcript is
// renamed to <name>.jsonl.deleted, so it disappears from session/list but
// stays on disk. The spec leaves soft or hard deletion to the agent; fir keeps
// the file because transcripts feed cross-session recall and a hard delete
// cannot be undone. A live session is torn down first. Sessions in read-only
// stores (archives of other hosts) cannot be deleted.
func (pa *firAgent) DeleteSession(ctx context.Context, params acpsdk.DeleteSessionRequest) (acpsdk.DeleteSessionResponse, error) {
	id := string(params.SessionId)
	if id == "" {
		return acpsdk.DeleteSessionResponse{}, acpsdk.NewInvalidParams(map[string]any{"error": "sessionId is required"})
	}

	// Find the transcript before teardown, while a live session still
	// names it.
	var path string
	pa.mu.Lock()
	if entry, ok := pa.sessions[id]; ok && entry.session != nil && entry.session.SessionStore != nil {
		path = entry.session.SessionStore.GetSessionFile()
	}
	pa.mu.Unlock()
	if path == "" {
		// Transcript lookup matches a substring of the file name, so only a
		// full session UUID may select a file; a fragment could hit another
		// session.
		if _, err := uuid.Parse(id); err != nil {
			return acpsdk.DeleteSessionResponse{}, newSessionNotFound(id)
		}
		path = resolveSessionByUUID(id, resolveAgentDir(), "")
	}
	if path == "" {
		return acpsdk.DeleteSessionResponse{}, newSessionNotFound(id)
	}
	if _, ro := store.ReadOnlyStoreFor(path); ro {
		return acpsdk.DeleteSessionResponse{}, acpsdk.NewInvalidParams(map[string]any{
			"error": fmt.Sprintf("session %s is in a read-only session store", id),
		})
	}

	if entry, ok := pa.removeSession(id); ok {
		pa.teardownSession(ctx, id, entry)
	}
	pa.forgetSession(id)

	if err := os.Rename(path, path+deletedSuffix); err != nil && !errors.Is(err, os.ErrNotExist) {
		return acpsdk.DeleteSessionResponse{}, fmt.Errorf("delete session %s: %w", id, err)
	}
	firlog.Info("acp session/delete: soft-deleted", "sessionId", id, "path", path)
	return acpsdk.DeleteSessionResponse{}, nil
}
