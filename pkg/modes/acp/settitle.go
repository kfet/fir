package acp

import (
	"context"
	"errors"
	"path/filepath"
	"strings"

	acpsdk "github.com/coder/acp-go-sdk"
	"github.com/google/uuid"

	firlog "github.com/kfet/fir/pkg/log"
	"github.com/kfet/fir/pkg/session/store"
)

// SetSessionTitle handles session/set_title (sessionCapabilities.title).
// The title is stored through the session-name path as a locked name, so
// later auto-generated names (auto_namer) never replace it. It works for
// any stored session: a live one is renamed in place (its session_named
// event sends session_info_update); an inactive one gets the name appended
// to its transcript. The response carries the stored (trimmed) title.
func (pa *firAgent) SetSessionTitle(_ context.Context, params acpsdk.UnstableSetSessionTitleRequest) (acpsdk.UnstableSetSessionTitleResponse, error) {
	id := string(params.SessionId)
	if id == "" {
		return acpsdk.UnstableSetSessionTitleResponse{}, acpsdk.NewInvalidParams(map[string]any{"error": "sessionId is required"})
	}
	title := strings.TrimSpace(params.Title)
	if title == "" {
		return acpsdk.UnstableSetSessionTitleResponse{}, acpsdk.NewInvalidParams(map[string]any{"error": "title must not be empty"})
	}

	if entry := pa.lookupSession(id); entry != nil && entry.session != nil && entry.session.SessionStore != nil {
		entry.session.SetSessionName(title)
		return acpsdk.UnstableSetSessionTitleResponse{Title: entry.session.GetSessionName()}, nil
	}

	path := pa.resolveTranscript(id)
	if !fileExists(path) {
		path = ""
		// A bare id must be a full UUID: transcript lookup matches a
		// substring of the file name, so a fragment could hit another
		// session. session/list ids are transcript paths.
		if _, err := uuid.Parse(id); err == nil || strings.Contains(id, string(filepath.Separator)) {
			path = pa.resolveSessionFilePath(id, "")
		}
	}
	if path == "" {
		return acpsdk.UnstableSetSessionTitleResponse{}, newSessionNotFound(id)
	}
	if err := store.SetUserSessionNameInFile(path, title); err != nil {
		if errors.Is(err, store.ErrSessionBusy) {
			return acpsdk.UnstableSetSessionTitleResponse{}, acpsdk.NewInvalidParams(map[string]any{"error": "session " + id + " is active in another process"})
		}
		if _, ro := store.ReadOnlyStoreFor(path); ro {
			return acpsdk.UnstableSetSessionTitleResponse{}, acpsdk.NewInvalidParams(map[string]any{"error": err.Error()})
		}
		return acpsdk.UnstableSetSessionTitleResponse{}, err
	}
	firlog.Info("acp session/set_title: renamed stored session", "sessionId", id, "path", path)
	return acpsdk.UnstableSetSessionTitleResponse{Title: title}, nil
}

// sendSessionInfo reports a session's new title (session_info_update).
// Empty names (a fresh transcript) are not sent: ACP v1 has no way to clear
// a title.
func (pa *firAgent) sendSessionInfo(sessionID, title string) {
	if pa.conn == nil || title == "" {
		return
	}
	_ = pa.conn.SessionUpdate(context.Background(), acpsdk.SessionNotification{
		SessionId: acpsdk.SessionId(sessionID),
		Update: acpsdk.SessionUpdate{SessionInfoUpdate: &acpsdk.SessionSessionInfoUpdate{
			Title: acpsdk.PatchSet(title),
		}},
	})
}

// sendCurrentTitle reports a newly opened session's title, if it has one,
// so a client that skipped session/list still shows it.
func (pa *firAgent) sendCurrentTitle(sessionID string) {
	if entry := pa.lookupSession(sessionID); entry != nil && entry.session != nil && entry.session.SessionStore != nil {
		pa.sendSessionInfo(sessionID, entry.session.GetSessionName())
	}
}
