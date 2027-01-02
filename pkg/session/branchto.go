package session

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/kfet/agent"
	"github.com/kfet/fir/pkg/session/store"
)

// BranchRoot is the BranchTo target that branches from before the first entry.
const BranchRoot = "root"

// branchRequest is one BranchTo call awaiting application.
type branchRequest struct {
	fromID  string // "" for root
	summary string
}

// branchGate carries BranchTo requests made while a turn streams into the
// agent loop. The loop's ReplaceContext hook takes the request (single-shot)
// between turns and swaps the loop context; the context_replaced event then
// moves the store leaf in event order, after every earlier message is
// persisted.
type branchGate struct {
	store    *store.SessionStore
	sections *sectionTracker

	mu      sync.Mutex
	pending *branchRequest // requested, not yet taken by the loop
	taken   *branchRequest // taken by the loop, store not yet branched
}

func newBranchGate(st *store.SessionStore, sec *sectionTracker) *branchGate {
	return &branchGate{store: st, sections: sec}
}

// request queues r. Only one request may be outstanding.
func (g *branchGate) request(r *branchRequest) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.pending != nil || g.taken != nil {
		return errors.New("branch_to: a branch is already pending for this turn")
	}
	g.pending = r
	return nil
}

// replaceContext is the agent loop's ReplaceContext hook. It runs on the loop
// goroutine after a turn's tool results, before the next LLM call.
func (g *branchGate) replaceContext(_ []agent.AgentMessage) ([]agent.AgentMessage, bool) {
	g.mu.Lock()
	r := g.pending
	g.pending = nil
	if r != nil {
		g.taken = r
	}
	g.mu.Unlock()
	if r == nil {
		return nil, false
	}
	ctx := g.store.PreviewBranchWithSummary(r.fromID, r.summary)
	// The next convert must re-snapshot sections against the new history.
	g.sections.reset()
	return ctx.Messages, true
}

// takeApplied returns the request the loop applied, clearing it.
func (g *branchGate) takeApplied() *branchRequest {
	g.mu.Lock()
	defer g.mu.Unlock()
	r := g.taken
	g.taken = nil
	return r
}

// takePending returns a request the loop never took (the run ended first).
func (g *branchGate) takePending() *branchRequest {
	g.mu.Lock()
	defer g.mu.Unlock()
	r := g.pending
	g.pending = nil
	return r
}

// BranchTo moves the conversation to a new branch that forks at entryID
// (an ancestor of the current leaf, or BranchRoot) and carries summary as
// a branch_summary entry. The old branch stays in the session tree.
//
// When idle the branch applies at once. While a turn streams (e.g. called
// from a tool handler) it applies after the current tool batch returns and
// before the next LLM call; the turn then continues on the new branch.
//
// A non-empty ifLeaf makes the call conditional: it fails unless the session
// is idle and ifLeaf is still the current leaf, so a caller that decided on
// an older snapshot cannot drop a message that arrived since.
func (s *AgentSession) BranchTo(entryID, summary, ifLeaf string) error {
	if strings.TrimSpace(summary) == "" {
		return errors.New("branch_to: summary must not be empty")
	}
	fromID := entryID
	if entryID == BranchRoot {
		fromID = ""
	} else if !s.isAncestorOfLeaf(entryID) {
		return fmt.Errorf("branch_to: entry %q is not an ancestor of the current leaf", entryID)
	}
	r := &branchRequest{fromID: fromID, summary: summary}
	streaming := s.Agent.State().IsStreaming
	if ifLeaf != "" && (streaming || s.SessionStore.GetLeafID() != ifLeaf) {
		return errors.New("branch_to: the conversation has moved on from if_leaf")
	}
	if streaming {
		return s.branches.request(r)
	}
	s.applyBranchNow(r)
	return nil
}

func (s *AgentSession) isAncestorOfLeaf(id string) bool {
	if id == "" {
		return false
	}
	for _, e := range s.SessionStore.GetBranch("") {
		if e.ID == id {
			return true
		}
	}
	return false
}

// applyBranchNow branches the store and rebuilds the agent context. Only
// call when no loop is running (or the run has ended).
func (s *AgentSession) applyBranchNow(r *branchRequest) {
	s.SessionStore.BranchWithSummary(r.fromID, r.summary, nil, true)
	ctx := s.SessionStore.BuildSessionContext()
	s.Agent.ReplaceMessages(ctx.Messages)
	s.sections.reset()
	s.restorePlan(ctx.PlanTitle, ctx.PlanEntries, ctx.PlanMetadata)
}

// onBranchEvent finishes BranchTo requests in agent event order.
func (s *AgentSession) onBranchEvent(event agent.AgentEvent) {
	switch event.Type {
	case agent.EventContextReplaced:
		// The agent already holds the new context; move the store leaf.
		if r := s.branches.takeApplied(); r != nil {
			s.SessionStore.BranchWithSummary(r.fromID, r.summary, nil, true)
			ctx := s.SessionStore.BuildSessionContext()
			s.restorePlan(ctx.PlanTitle, ctx.PlanEntries, ctx.PlanMetadata)
		}
	case agent.EventAgentEnd:
		// The run ended before another request (e.g. a terminating tool
		// batch or an abort): apply now.
		if r := s.branches.takePending(); r != nil {
			s.applyBranchNow(r)
		}
	}
}
