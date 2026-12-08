package acp

import acpsdk "github.com/coder/acp-go-sdk"

// clientFeatures records which v1 opt-in session features the client
// advertised at initialize. Each stabilized feature (notices, compaction,
// plan operations) needs the client's opt-in under ACP v1; without it fir
// keeps the older behaviour.
type clientFeatures struct {
	notices    bool // clientCapabilities.session.notices: notice session updates
	compaction bool // clientCapabilities.session.compaction: compaction_update
	planOps    bool // clientCapabilities.plan: plan_update / plan_removed
}

func featuresFromCaps(c acpsdk.ClientCapabilities) clientFeatures {
	f := clientFeatures{planOps: c.Plan != nil}
	if c.Session != nil {
		f.notices = c.Session.Notices != nil
		f.compaction = c.Session.Compaction != nil
	}
	return f
}

// features returns the opt-in features of the connected client.
func (pa *firAgent) features() clientFeatures {
	pa.mu.Lock()
	defer pa.mu.Unlock()
	return featuresFromCaps(pa.clientCaps)
}
