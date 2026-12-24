package providers

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/kfet/fir/pkg/ai"
)

var (
	jpegB64 = base64.StdEncoding.EncodeToString(append([]byte("\xff\xd8\xff\xe0\x00\x10JFIF\x00\x01"), make([]byte, 2000)...))
	pngB64  = base64.StdEncoding.EncodeToString([]byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR"))
	htmlB64 = base64.StdEncoding.EncodeToString([]byte("<html>not found</html>"))
)

func TestWireImageType(t *testing.T) {
	for _, tc := range []struct {
		name, data, declared, want string
		ok                         bool
	}{
		{"jpeg labelled png", jpegB64, "image/png", "image/jpeg", true},
		{"correct png", pngB64, "image/png", "image/png", true},
		{"missing type", pngB64, "", "image/png", true},
		{"html labelled png", htmlB64, "image/png", "image/png", false},
		{"bad base64", "!!!", "image/png", "image/png", false},
		{"type the sniffer does not know", htmlB64, "image/heic", "image/heic", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := wireImageType(tc.data, tc.declared)
			if got != tc.want || ok != tc.ok {
				t.Fatalf("got %q %v, want %q %v", got, ok, tc.want, tc.ok)
			}
		})
	}
}

// A mislabelled image in the history must not make every later request fail.
func TestTransformMessagesFixesImageTypes(t *testing.T) {
	model := &ai.Model{ID: "m", Input: []string{"text", "image"}}
	user := []any{
		map[string]any{"type": "text", "text": "hi"},
		map[string]any{"type": "image", "data": jpegB64, "mimeType": "image/png"},
		map[string]any{"type": "image", "data": htmlB64, "mimeType": "image/png"},
		map[string]any{"type": "image", "data": pngB64, "mimeType": "image/png"},
	}
	tool := []ai.ToolResultContent{
		{Type: "text", Text: "Read image file"},
		{Type: "image", Data: jpegB64, MimeType: "image/png"},
		{Type: "image", Data: htmlB64, MimeType: "image/png"},
		{Type: "image", Data: pngB64, MimeType: "image/png"},
	}
	msgs := []ai.Message{
		ai.NewUserMsg(user, 1),
		ai.NewToolResultMsg(ai.ToolResultMessage{ToolCallID: "x", Content: tool}),
	}
	var gotUser []any
	var gotTool []ai.ToolResultContent
	for _, m := range TransformMessages(msgs, model, nil) {
		if u := m.AsUser(); u != nil {
			gotUser = u.Content.([]any)
		}
		if tr := m.AsToolResult(); tr != nil {
			gotTool = tr.Content
		}
	}
	if got := gotUser[1].(map[string]any)["mimeType"]; got != "image/jpeg" {
		t.Errorf("user image type = %v", got)
	}
	if got := gotUser[2].(map[string]any)["text"]; got != invalidImagePlaceholder {
		t.Errorf("user invalid image = %v", got)
	}
	if got := gotUser[3].(map[string]any)["mimeType"]; got != "image/png" {
		t.Errorf("user png type = %v", got)
	}
	if gotTool[1].MimeType != "image/jpeg" || gotTool[2].Text != invalidImagePlaceholder || gotTool[3].MimeType != "image/png" {
		t.Errorf("tool content = %+v", gotTool)
	}
	// The persisted messages keep their content.
	if user[1].(map[string]any)["mimeType"] != "image/png" || tool[1].MimeType != "image/png" {
		t.Error("input messages were changed")
	}
}

func TestWireImageTypeWrappedOrUnpaddedBase64(t *testing.T) {
	raw := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 1000)...)
	enc := base64.StdEncoding.EncodeToString(raw)
	var wrapped strings.Builder
	for i := 0; i < len(enc); i += 64 {
		wrapped.WriteString(enc[i:min(i+64, len(enc))] + "\n")
	}
	small := base64.RawStdEncoding.EncodeToString(raw[:20])
	for name, data := range map[string]string{"wrapped": wrapped.String(), "unpadded": small} {
		if got, ok := wireImageType(data, "image/jpeg"); !ok || got != "image/png" {
			t.Errorf("%s: got %q, %v", name, got, ok)
		}
	}
}
