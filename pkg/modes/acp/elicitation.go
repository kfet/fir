package acp

import (
	"context"
	"encoding/json"
	"fmt"

	acpsdk "github.com/coder/acp-go-sdk"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/kfet/fir/pkg/mcp"
)

// mcpElicitation forwards MCP servers' elicitation requests to the ACP
// client with the (unstable) elicitation/create method, in the modes the
// client declared. It returns a nil fn when the client declared none: fir
// then does not advertise elicitation to MCP servers and declines.
func mcpElicitation(conn acpConn, sessionID string, caps *acpsdk.ElicitationCapabilities) (mcp.ElicitFn, mcp.ElicitModes) {
	if caps == nil {
		return nil, mcp.ElicitModes{}
	}
	// An empty elicitation object predates modes and means form.
	modes := mcp.ElicitModes{Form: caps.Form != nil || caps.Url == nil, URL: caps.Url != nil}
	scope := &acpsdk.ElicitationSessionScope{SessionId: acpsdk.SessionId(sessionID)}
	// _meta.sessionId predates the session scope; older clients read it.
	meta := toMeta(map[string]any{"sessionId": sessionID})
	fn := func(ctx context.Context, req *sdk.ElicitRequest) (*sdk.ElicitResult, error) {
		p := req.Params
		var areq acpsdk.CreateElicitationRequest
		switch p.Mode {
		case "url":
			if !modes.URL {
				return &sdk.ElicitResult{Action: "decline"}, nil
			}
			areq.Url = &acpsdk.CreateElicitationUrl{
				Session: scope, Meta: meta, Mode: "url", Message: mcp.ElicitMessage(req),
				ElicitationId: acpsdk.ElicitationId(p.ElicitationID), Url: p.URL,
			}
		case "", "form":
			if !modes.Form {
				return &sdk.ElicitResult{Action: "decline"}, nil
			}
			var schema acpsdk.ElicitationSchema
			if p.RequestedSchema != nil {
				b, err := json.Marshal(p.RequestedSchema)
				if err != nil {
					return nil, err
				}
				if err := json.Unmarshal(b, &schema); err != nil {
					return nil, fmt.Errorf("elicitation schema: %w", err)
				}
			}
			areq.Form = &acpsdk.CreateElicitationForm{
				Session: scope, Meta: meta, Mode: "form", Message: mcp.ElicitMessage(req), RequestedSchema: schema,
			}
		default:
			return &sdk.ElicitResult{Action: "decline"}, nil
		}
		resp, err := conn.CreateElicitation(ctx, areq)
		if err != nil {
			return nil, err
		}
		switch {
		case resp.Accept != nil:
			content, err := elicitContent(resp.Accept.Content)
			if err != nil {
				return nil, err
			}
			return &sdk.ElicitResult{Action: "accept", Content: content}, nil
		case resp.Cancel != nil:
			return &sdk.ElicitResult{Action: "cancel"}, nil
		default:
			return &sdk.ElicitResult{Action: "decline"}, nil
		}
	}
	return fn, modes
}

// elicitContent converts typed ACP form values to the generic map the MCP SDK
// expects.
func elicitContent(in map[string]acpsdk.ElicitationContentValue) (map[string]any, error) {
	if in == nil {
		return nil, nil
	}
	b, err := json.Marshal(in)
	if err != nil {
		return nil, fmt.Errorf("elicitation content: %w", err)
	}
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, fmt.Errorf("elicitation content: %w", err)
	}
	return out, nil
}
