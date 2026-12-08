package acp

import (
	"encoding/json"

	acpsdk "github.com/coder/acp-go-sdk"
)

// toMeta encodes a free-form map as an ACP _meta object. Values that fail to
// encode are dropped; fir only builds _meta from JSON-safe values.
func toMeta(m map[string]any) acpsdk.Meta {
	if m == nil {
		return nil
	}
	out := make(acpsdk.Meta, len(m))
	for k, v := range m {
		if b, err := json.Marshal(v); err == nil {
			out[k] = b
		}
	}
	return out
}

// fromMeta decodes an ACP _meta object into a free-form map. Values that are
// not valid JSON are dropped.
func fromMeta(m acpsdk.Meta) map[string]any {
	if m == nil {
		return nil
	}
	out := make(map[string]any, len(m))
	for k, raw := range m {
		var v any
		if err := json.Unmarshal(raw, &v); err == nil {
			out[k] = v
		}
	}
	return out
}

// rawJSON encodes v, returning nil when it cannot be encoded.
func rawJSON(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return b
}
