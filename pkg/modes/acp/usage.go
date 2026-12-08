package acp

import (
	"context"

	acpsdk "github.com/coder/acp-go-sdk"
)

// sendUsage reports the session's context usage (usage_update): tokens in
// context, the model's context window and, when known, the cumulative cost
// in USD. It is sent once per turn end, not per chunk. It is skipped while
// the context size is unknown (no model, or right after compaction).
func (pa *firAgent) sendUsage(sessionID string, entry *firSession) {
	if pa.conn == nil || entry == nil || entry.session == nil {
		return
	}
	cu := entry.session.GetContextUsage()
	if cu == nil || cu.Tokens < 0 || cu.ContextWindow <= 0 {
		return
	}
	u := &acpsdk.SessionUsageUpdate{Used: int64(cu.Tokens), Size: int64(cu.ContextWindow)}
	if cost := entry.session.GetSessionStats().Cost; cost > 0 {
		u.Cost = &acpsdk.Cost{Amount: cost, Currency: "USD"}
	}
	_ = pa.conn.SessionUpdate(context.Background(), acpsdk.SessionNotification{
		SessionId: acpsdk.SessionId(sessionID),
		Update:    acpsdk.SessionUpdate{UsageUpdate: u},
	})
}
