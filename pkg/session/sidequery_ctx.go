// Side-query request marking.
//
// The advisor path (AgentSession.SideQueryStream) needs the provider to treat
// its request differently from an executor turn: a separate prompt-cache
// namespace, long cache retention, and anchored breakpoint placement. None of
// that can be expressed through github.com/kfet/agent's SimplePromptOptions,
// which carries only Model and Reasoning — and that module is external and
// must not be modified.
//
// It does not need to be. Agent.SimplePromptStream resolves its stream
// function through agent.DefaultStreamFn(ctx) using the CALL's context, and
// fir owns that factory (defaultstream.go). So a value on the context fir
// itself passes into SimplePromptStream comes straight back to fir's own
// closure, where the per-call stream options are specialised. The marker
// never touches the external module's types, and never reaches any wire.
//
// The alternative — cloning the *ai.Model and hiding a marker in
// Model.Headers — was rejected: headers are provider-visible, so every
// provider would need to filter the marker out or leak it upstream.
//
// INVARIANT: fir must not set a per-agent stream function
// (AgentOptions.StreamFn / Agent.SetStreamFn). resolveStreamFn returns that
// override in preference to the DefaultStreamFn factory, so a side query
// routed through it would silently lose the marker — going out un-namespaced,
// on short retention, with the tail breakpoint back on the one-off question.
// The failure is invisible: correct answers, quietly full-price. If a per-
// agent stream fn is ever needed, it must apply
// providers.ApplySideQueryOptions itself.

package session

import (
	"context"

	"github.com/kfet/agent"
	"github.com/kfet/fir/pkg/ai"
)

// sideQueryCtxKey is the private context key marking a side-query call.
type sideQueryCtxKey struct{}

// sideQueryMark is the value under sideQueryCtxKey.
type sideQueryMark struct {
	// mainTools is non-nil when the call replays main's transcript on main's
	// model. The factory then attaches these tools and main's [ctx:] tags, so
	// the request extends the prefix main has already cached.
	mainTools []ai.Tool
}

// withSideQuery marks ctx as belonging to a side query. mainTools comes from
// sideQueryMainTools; nil sends the call without tools.
func withSideQuery(ctx context.Context, mainTools []ai.Tool) context.Context {
	return context.WithValue(ctx, sideQueryCtxKey{}, sideQueryMark{mainTools})
}

// sideQueryFromContext returns the mark and whether ctx carries one.
func sideQueryFromContext(ctx context.Context) (sideQueryMark, bool) {
	if ctx == nil {
		return sideQueryMark{}, false
	}
	m, ok := ctx.Value(sideQueryCtxKey{}).(sideQueryMark)
	return m, ok
}

// sideQueryNoTools ends the question of a side query that carries main's
// tools. Setting tool_choice instead would invalidate the messages cache.
const sideQueryNoTools = "\n\n[This is a side question; the main task goes on without this reply. Answer only the question above, in text. Tools do not run here.]"

// sideQueryMainTools returns the tools a side query on model (nil: main's)
// must send to read main's prompt cache, or nil when it cannot read it.
//
// Tools lead Anthropic's cache key: a request without them misses everything
// main has cached. Another model has its own cache, and the OpenAI-style APIs
// get a separate prompt_cache_key for side queries, so there the schemas would
// be pure cost. Main's server tools (off by default) are left out because the
// provider would run them; with them on, a side query still misses.
func (s *AgentSession) sideQueryMainTools(model *ai.Model) []ai.Tool {
	main := s.Agent.State().Model
	if main == nil || main.API != ai.ApiAnthropicMessages {
		return nil
	}
	if model != nil && (model.ID != main.ID || model.Provider != main.Provider || model.API != main.API) {
		return nil
	}
	// Non-nil: a session without tools still shares the prefix.
	out := []ai.Tool{}
	// The callback holds the agent lock.
	s.Agent.UpdateTools(func(ts *agent.ToolSet) {
		for _, t := range ts.Slice() {
			out = append(out, t.Tool)
		}
	})
	return out
}

func hasToolCall(content []ai.AssistantContent) bool {
	for _, c := range content {
		if c.ToolCall != nil {
			return true
		}
	}
	return false
}
