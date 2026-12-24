package acp

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	acpsdk "github.com/coder/acp-go-sdk"
)

// pushConn reports each config_option_update on a channel.
type pushConn struct {
	*mockConn
	got chan *acpsdk.SessionConfigOptionUpdate
}

func (c *pushConn) SessionUpdate(ctx context.Context, n acpsdk.SessionNotification) error {
	if u := n.Update.ConfigOptionUpdate; u != nil {
		c.got <- u
	}
	return c.mockConn.SessionUpdate(ctx, n)
}

// A model that appears after session/new reaches the client as
// config_option_update, once.
func TestModelListChange_SendsConfigOptionUpdate(t *testing.T) {
	pa, cwd, handler := newOptionsAgent(t)
	conn := &pushConn{mockConn: newMockConn(), got: make(chan *acpsdk.SessionConfigOptionUpdate, 16)}
	pa.conn = conn

	params, _ := json.Marshal(map[string]any{"cwd": cwd, "mcpServers": []any{}})
	resp, rerr := handler(context.Background(), "session/new", params)
	if rerr != nil {
		t.Fatal(rerr)
	}
	sid := resp.(map[string]any)["sessionId"].(string)
	cleanupChild(t, pa, sid)
	entry := pa.lookupSession(sid)

	const added = "claude-opus-99"
	doc := `{"providers":{"anthropic":{"models":[{"id":"` + added + `","name":"New Opus"}]}}}`
	if err := os.WriteFile(filepath.Join(pa.agentDir, "models.json"), []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	entry.modelRegistry.Refresh()

	hasNew := func(u *acpsdk.SessionConfigOptionUpdate) bool {
		if len(u.ConfigOptions) != 2 || u.ConfigOptions[0].Select == nil {
			t.Fatalf("want the full option set, got %+v", u.ConfigOptions)
		}
		for _, c := range *u.ConfigOptions[0].Select.Options.Ungrouped {
			if string(c.Value) == "anthropic/"+added {
				return true
			}
		}
		return false
	}
	deadline := time.After(20 * time.Second)
	for found := false; !found; {
		select {
		case u := <-conn.got:
			found = hasNew(u)
		case <-deadline:
			t.Fatal("no config_option_update with the new model")
		}
	}

	// No change: no update.
	pa.sendModelsIfChanged(sid)
	select {
	case u := <-conn.got:
		t.Fatalf("update without a change: %+v", u)
	default:
	}
	pa.sendModelsIfChanged("unknown") // a released session: no-op
}
