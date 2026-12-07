package interactive

import (
	"testing"

	"github.com/kfet/agent"
	"github.com/kfet/ai"
	"github.com/kfet/fir/pkg/osc7501"
)

func asst(stop ai.StopReason, errMsg string) agent.AgentMessage {
	return agent.NewAgentMessage(ai.NewAssistantMsg(ai.AssistantMessage{
		Role: ai.RoleAssistant, StopReason: stop, ErrorMessage: errMsg,
	}))
}

func TestTurnEndStatus(t *testing.T) {
	cases := []struct {
		name string
		msgs []agent.AgentMessage
		want osc7501.State
	}{
		{"none", nil, osc7501.Done},
		{"stop", []agent.AgentMessage{asst(ai.StopReasonStop, "")}, osc7501.Done},
		{"aborted", []agent.AgentMessage{asst(ai.StopReasonAborted, "aborted")}, osc7501.Idle},
		{"error", []agent.AgentMessage{asst(ai.StopReasonError, "boom")}, osc7501.Error},
		{"errmsg", []agent.AgentMessage{asst(ai.StopReasonStop, "boom")}, osc7501.Error},
		{"last wins", []agent.AgentMessage{asst(ai.StopReasonError, "x"), asst(ai.StopReasonStop, "")}, osc7501.Done},
	}
	for _, c := range cases {
		if got := turnEndStatus(c.msgs, false).State; got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
}

func TestTurnEndStatusAborted(t *testing.T) {
	msgs := []agent.AgentMessage{asst(ai.StopReasonError, "context canceled")}
	if got := turnEndStatus(msgs, true).State; got != osc7501.Idle {
		t.Fatalf("got %s, want idle", got)
	}
}

func TestSetStatusNilSafe(t *testing.T) {
	m := &InteractiveMode{}
	m.setStatus(osc7501.Report{State: osc7501.Working})
}
