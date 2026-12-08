package acp

import (
	"context"
	"sync/atomic"

	acpsdk "github.com/coder/acp-go-sdk"

	"github.com/kfet/agent"
)

// planConn is the subset of acpConn needed by planTracker.
type planConn interface {
	SessionUpdate(ctx context.Context, params acpsdk.SessionNotification) error
}

// firPlanID names fir's one plan per session in plan operations.
const firPlanID acpsdk.PlanId = "fir"

// planTracker converts agent plan entries to ACP plan updates. With plan
// operations (ops, the client's clientCapabilities.plan opt-in) it sends
// plan_update with a plan ID and removes the plan with plan_removed; without
// them it sends the legacy whole-plan "plan" update.
type planTracker struct {
	conn      planConn
	sessionID string
	ops       bool
	// shown reports whether a plan_update is on the client, so clear sends
	// plan_removed only for a plan that exists. update runs on the event
	// goroutine and clear on the prompt goroutine.
	shown atomic.Bool
}

// update converts agent plan entries to ACP format and sends them.
func (p *planTracker) update(entries []agent.PlanEntry) {
	if p == nil || p.conn == nil {
		return
	}
	acpEntries := make([]acpsdk.PlanEntry, len(entries))
	for i, e := range entries {
		acpEntries[i] = acpsdk.PlanEntry{
			Content:  e.Content,
			Status:   acpsdk.PlanEntryStatus(e.Status),
			Priority: acpsdk.PlanEntryPriority(e.Priority),
		}
	}
	upd := acpsdk.UpdatePlan(acpEntries...)
	if p.ops {
		upd = acpsdk.SessionUpdate{PlanUpdate: &acpsdk.SessionPlanUpdate{
			Plan: acpsdk.PlanUpdateContent{Items: &acpsdk.PlanUpdateContentItems{
				PlanId:  firPlanID,
				Type:    "items",
				Entries: acpEntries,
			}},
		}}
		p.shown.Store(true)
	}
	_ = p.conn.SessionUpdate(context.Background(), acpsdk.SessionNotification{
		SessionId: acpsdk.SessionId(p.sessionID),
		Update:    upd,
	})
}

// clear removes the plan from the client.
func (p *planTracker) clear() {
	if p == nil || p.conn == nil {
		return
	}
	upd := acpsdk.UpdatePlan([]acpsdk.PlanEntry{}...)
	if p.ops {
		if !p.shown.Swap(false) {
			return
		}
		upd = acpsdk.SessionUpdate{PlanRemoved: &acpsdk.SessionUpdatePlanRemoved{PlanId: firPlanID}}
	}
	_ = p.conn.SessionUpdate(context.Background(), acpsdk.SessionNotification{
		SessionId: acpsdk.SessionId(p.sessionID),
		Update:    upd,
	})
}
