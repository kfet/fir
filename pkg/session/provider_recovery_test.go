package session

import (
	"strings"
	"testing"

	"github.com/kfet/fir/pkg/ai"
)

const imageErr = "400 messages.96.content.0.tool_result.content.1.image.source.base64: The image was specified using the image/png media type, but the image appears to be a image/jpeg image"

func toolImage(data string) ai.Message {
	return ai.NewToolResultMsg(ai.ToolResultMessage{ToolCallID: "t", Content: []ai.ToolResultContent{
		{Type: "text", Text: "Read image file"}, {Type: "image", Data: data, MimeType: "image/png"},
	}})
}

func userImage(data string) ai.Message {
	return ai.NewUserMsg([]any{map[string]any{"type": "image", "data": data, "mimeType": "image/png"}}, 1)
}

func reply(stop ai.StopReason, errText string) *ai.AssistantMessage {
	return &ai.AssistantMessage{Role: "assistant", Provider: "p", Model: "m", StopReason: stop, ErrorMessage: errText, Timestamp: 1000}
}

func finished(m *ai.AssistantMessage) *ai.AssistantMessageEventStream {
	s := ai.NewAssistantMessageEventStream()
	s.Push(ai.AssistantMessageEvent{Type: ai.EventStart, Partial: m})
	if m.StopReason == ai.StopReasonError {
		s.Push(ai.AssistantMessageEvent{Type: ai.EventError, Reason: m.StopReason, Error: m})
	} else {
		s.Push(ai.AssistantMessageEvent{Type: ai.EventDone, Reason: m.StopReason, Message: m})
	}
	s.End(m)
	return s
}

// images lists the image data left in a request.
func images(msgs []ai.Message) string { return strings.Join(suspectAll(msgs), ",") }

func suspectAll(msgs []ai.Message) []string {
	var out []string
	for _, m := range msgs {
		out = append(out, suspectImages([]ai.Message{m})...)
	}
	return out
}

func TestImageRecovery(t *testing.T) {
	model := &ai.Model{Provider: "p", ID: "m"}
	history := []ai.Message{
		userImage("old"),
		ai.NewAssistantMsg(*reply(ai.StopReasonStop, "")),
		toolImage("bad"),
	}
	for _, tc := range []struct {
		name     string
		msgs     []ai.Message
		results  []*ai.AssistantMessage
		requests []string
		stop     ai.StopReason
	}{
		{"drops only the new image", history,
			[]*ai.AssistantMessage{reply(ai.StopReasonError, imageErr), reply(ai.StopReasonStop, "")},
			[]string{"old,bad", "old"}, ai.StopReasonStop},
		{"drops all when none is new", history[:2],
			[]*ai.AssistantMessage{reply(ai.StopReasonError, imageErr), reply(ai.StopReasonStop, "")},
			[]string{"old", ""}, ai.StopReasonStop},
		{"retries one time only", history,
			[]*ai.AssistantMessage{reply(ai.StopReasonError, imageErr), reply(ai.StopReasonError, imageErr)},
			[]string{"old,bad", "old"}, ai.StopReasonError},
		{"other errors pass through", history,
			[]*ai.AssistantMessage{reply(ai.StopReasonError, "529 overloaded, image service busy")},
			[]string{"old,bad"}, ai.StopReasonError},
		{"success passes through", history,
			[]*ai.AssistantMessage{reply(ai.StopReasonStop, "")},
			[]string{"old,bad"}, ai.StopReasonStop},
		{"no image, no retry", []ai.Message{ai.NewUserMsg("hi", 1)},
			[]*ai.AssistantMessage{reply(ai.StopReasonError, imageErr)},
			[]string{""}, ai.StopReasonError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rejected := &rejectedImages{notes: map[imageKey]string{}}
			var requests []string
			call := func(c ai.Context) *ai.AssistantMessageEventStream {
				requests = append(requests, images(c.Messages))
				return finished(tc.results[len(requests)-1])
			}
			events, result := streamWithImageRecovery(rejected, model, ai.Context{Messages: tc.msgs}, call).Collect()
			if strings.Join(requests, "|") != strings.Join(tc.requests, "|") {
				t.Fatalf("requests = %q, want %q", requests, tc.requests)
			}
			if result.StopReason != tc.stop {
				t.Fatalf("stop = %v", result.StopReason)
			}
			if len(events) != 2 || events[0].Type != ai.EventStart {
				t.Fatalf("events = %+v, want one start and one end", events)
			}
		})
	}
	if images(history) != "old,bad" {
		t.Fatal("the persisted history was changed")
	}
}

func TestRejectedImageStaysOutOfLaterTurns(t *testing.T) {
	model := &ai.Model{Provider: "p", ID: "m"}
	rejected := &rejectedImages{notes: map[imageKey]string{}}
	rejected.add(model, []string{"bad"}, imageErr)
	out := rejected.apply(model, []ai.Message{userImage("bad"), toolImage("bad"), toolImage("good")})
	if images(out) != "good" {
		t.Fatalf("images = %q", images(out))
	}
	if note := out[1].AsToolResult().Content[1].Text; !strings.Contains(note, "image/jpeg") {
		t.Fatalf("the note does not give the cause: %q", note)
	}
	if other := rejected.apply(&ai.Model{Provider: "p", ID: "x"}, []ai.Message{toolImage("bad")}); images(other) != "bad" {
		t.Fatal("another model lost the image")
	}
}

func TestNoteProviderErrors(t *testing.T) {
	failed := ai.NewAssistantMsg(*reply(ai.StopReasonError, "400 bad thing"))
	ok := ai.NewAssistantMsg(*reply(ai.StopReasonStop, ""))
	user := ai.NewUserMsg("next", 2)
	for _, tc := range []struct {
		name string
		msgs []ai.Message
		note int // index of the note, -1 for none
	}{
		{"failed turn then user", []ai.Message{user, failed, user}, 2},
		{"error then resumed", []ai.Message{user, failed, ok, user}, -1},
		{"the loop already told the model", []ai.Message{failed, ai.NewUserMsg("stream error: 400 bad thing", 2)}, -1},
		{"aborted by the user", []ai.Message{ai.NewAssistantMsg(*reply(ai.StopReasonAborted, "x")), user}, -1},
		{"tool result next", []ai.Message{failed, toolImage("a"), user}, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := noteProviderErrors(tc.msgs)
			if tc.note < 0 {
				if len(out) != len(tc.msgs) {
					t.Fatalf("got %d messages, want %d", len(out), len(tc.msgs))
				}
				return
			}
			if len(out) != len(tc.msgs)+1 {
				t.Fatalf("got %d messages", len(out))
			}
			if text, _ := out[tc.note].AsUser().Content.(string); !strings.Contains(text, "400 bad thing") {
				t.Fatalf("note = %q", text)
			}
		})
	}
}

func TestRecentProviderErrors(t *testing.T) {
	replies := []*ai.AssistantMessage{reply(ai.StopReasonStop, "")}
	for range maxProviderErrors + 2 {
		replies = append(replies, reply(ai.StopReasonError, strings.Repeat("e", maxProviderErrorText+10)))
	}
	got := recentProviderErrors(replies)
	if len(got) != maxProviderErrors || got[0].Time != "1970-01-01T00:00:01Z" || len(got[0].Error) > maxProviderErrorText+4 {
		t.Fatalf("got %+v", got)
	}
}
