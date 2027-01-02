// Wire fir's provider-registry-backed default StreamFn into the agent
// module (github.com/kfet/agent).
//
// Before Phase 3.5, the agent code shipped a hardcoded fallback closure
// that called ai.StreamSimple(ctx, ai.DefaultRegistry, ...). That
// coupling is gone — the agent module now consults a pluggable factory
// in agent.DefaultStreamFn whenever the per-call StreamFn is nil. Fir
// installs the factory here so existing call sites keep working
// without changing their AgentOptions.
//
// See docs/design/ai-agent-extraction.md (Phase 3.5 / Phase 5).

package session

import (
	"context"

	"github.com/kfet/agent"
	core "github.com/kfet/ai"
	"github.com/kfet/fir/pkg/ai"
	"github.com/kfet/fir/pkg/ai/providers"
)

func init() {
	agent.DefaultStreamFn = func(ctx context.Context) agent.StreamFn {
		// A side-query call marks its context (see sidequery_ctx.go). The
		// marker is resolved once here, at factory time, on the very ctx the
		// caller handed to Agent.SimplePromptStream.
		mark, sideQuery := sideQueryFromContext(ctx)
		return func(model *core.Model, prompt core.Context, opts *core.SimpleStreamOptions) *core.AssistantMessageEventStream {
			// Read before ApplySideQueryOptions renames the session id: the
			// context recorder is registered under main's.
			mainSessionID := ""
			if opts != nil {
				mainSessionID = opts.SessionID
			}
			if sideQuery {
				opts = providers.ApplySideQueryOptions(model, opts)
			}
			// Side queries get the same notes, so they share the cached prefix.
			prompt.Messages = noteProviderErrors(prompt.Messages)
			callCtx := ctx
			switch {
			case !sideQuery && opts != nil:
				callCtx = withResponseHeaderCapture(ctx, mainSessionID)
				prompt = applyContextProvenance(mainSessionID, model, prompt)
			case mark.mainTools != nil:
				prompt.Tools = mark.mainTools
				prompt = tagLikeMain(mainSessionID, prompt)
			}
			return streamWithImageRecovery(sharedRejectedImages, model, prompt, func(p core.Context) *core.AssistantMessageEventStream {
				return ai.StreamSimple(callCtx, ai.DefaultRegistry, model, p, opts)
			})
		}
	}
}
