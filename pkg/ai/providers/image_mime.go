package providers

import (
	"encoding/base64"
	"net/http"

	"github.com/kfet/fir/pkg/ai"
)

const invalidImagePlaceholder = "(image omitted: the data is not a valid PNG, JPEG, GIF or WebP image)"

// sniffLen is the base64 prefix that decodes to the 512 bytes or fewer that
// http.DetectContentType reads. It is a multiple of 4.
const sniffLen = 680

func isWireImageType(mimeType string) bool {
	switch mimeType {
	case "image/png", "image/jpeg", "image/gif", "image/webp":
		return true
	}
	return false
}

// wireImageType returns the media type to send for a base64 image. The bytes
// win over the declared type: a file extension or a tool can be wrong, and a
// provider rejects the whole request when the two disagree. The image stays in
// the history, so one wrong label would make every later turn fail too.
//
// ok is false when the image claims a common type but its bytes are not an
// image. Other declared types (for example image/heic) pass through unchanged,
// because the sniffer does not know them and some providers accept them.
func wireImageType(data, declared string) (mimeType string, ok bool) {
	head := data
	if len(head) > sniffLen {
		head = head[:sniffLen]
	}
	// Line breaks or missing padding give an error at the cut; the bytes before
	// it are still good.
	raw, _ := base64.StdEncoding.DecodeString(head)
	if sniffed := http.DetectContentType(raw); isWireImageType(sniffed) {
		return sniffed, true
	}
	return declared, !isWireImageType(declared)
}

// fixImageTypes corrects image media types on the LLM-bound copy of the
// messages. It never changes the persisted messages.
func fixImageTypes(messages []ai.Message) []ai.Message {
	result := messages
	replace := func(i int, msg ai.Message) {
		if &result[0] == &messages[0] {
			result = append([]ai.Message(nil), messages...)
		}
		result[i] = msg
	}
	for i, msg := range messages {
		if u := msg.AsUser(); u != nil {
			if blocks, ok := u.Content.([]any); ok {
				if fixed, changed := fixUserImages(blocks); changed {
					replace(i, ai.NewUserMsg(fixed, u.Timestamp))
				}
			}
		} else if tr := msg.AsToolResult(); tr != nil {
			if fixed, changed := fixToolImages(tr.Content); changed {
				tr2 := *tr
				tr2.Content = fixed
				replace(i, ai.NewToolResultMsg(tr2))
			}
		}
	}
	return result
}

func fixUserImages(blocks []any) ([]any, bool) {
	out := append([]any(nil), blocks...)
	changed := false
	for i, block := range blocks {
		m, isMap := block.(map[string]any)
		if !isMap || m["type"] != "image" {
			continue
		}
		data, _ := m["data"].(string)
		declared, _ := m["mimeType"].(string)
		mimeType, ok := wireImageType(data, declared)
		if ok && mimeType == declared {
			continue
		}
		changed = true
		if !ok {
			out[i] = map[string]any{"type": "text", "text": invalidImagePlaceholder}
			continue
		}
		fixed := make(map[string]any, len(m))
		for k, v := range m {
			fixed[k] = v
		}
		fixed["mimeType"] = mimeType
		out[i] = fixed
	}
	return out, changed
}

func fixToolImages(content []ai.ToolResultContent) ([]ai.ToolResultContent, bool) {
	out := append([]ai.ToolResultContent(nil), content...)
	changed := false
	for i, c := range content {
		if !c.IsImage() {
			continue
		}
		mimeType, ok := wireImageType(c.Data, c.MimeType)
		if ok && mimeType == c.MimeType {
			continue
		}
		changed = true
		if ok {
			out[i].MimeType = mimeType
		} else {
			out[i] = ai.ToolResultContent{Type: ai.ContentTypeText, Text: invalidImagePlaceholder}
		}
	}
	return out, changed
}
