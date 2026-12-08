package acp

import (
	"context"

	acpsdk "github.com/coder/acp-go-sdk"
	"github.com/google/uuid"

	firlog "github.com/kfet/fir/pkg/log"
)

// newCompactionID returns a fresh compaction id for compaction_update.
func newCompactionID() string { return "compaction-" + uuid.NewString() }

// sendCompactionUpdate reports a compaction in the session timeline
// (compaction_update) when the client opted in with
// clientCapabilities.session.compaction. It reports whether it sent one, so
// callers can fall back to older output for clients that did not opt in.
func (pa *firAgent) sendCompactionUpdate(sessionID, id string, status acpsdk.CompactionStatus, summary, errMsg string) bool {
	if pa.conn == nil || !pa.features().compaction {
		return false
	}
	u := &acpsdk.SessionCompactionUpdate{
		CompactionId: acpsdk.CompactionId(id),
		Status:       status,
	}
	if summary != "" {
		u.Summary = acpsdk.PatchSet([]acpsdk.ContentBlock{acpsdk.TextBlock(summary)})
	}
	if errMsg != "" {
		u.Error = acpsdk.PatchSet(errMsg)
	}
	err := pa.conn.SessionUpdate(context.Background(), acpsdk.SessionNotification{
		SessionId: acpsdk.SessionId(sessionID),
		Update:    acpsdk.SessionUpdate{CompactionUpdate: u},
	})
	if err != nil {
		firlog.Warn("acp compaction_update: delivery failed", "session", sessionID, "err", err)
	}
	return true
}
