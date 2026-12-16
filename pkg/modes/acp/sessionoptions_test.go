package acp

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	acpsdk "github.com/coder/acp-go-sdk"

	"github.com/kfet/fir/pkg/auth"
	"github.com/kfet/fir/pkg/models"
	"github.com/kfet/fir/pkg/session/store"
)

// newOptionsAgent is newRehydrateAgent with an API key, so the model
// option lists real models.
func newOptionsAgent(t *testing.T) (*firAgent, string, acpsdk.MethodHandler) {
	t.Helper()
	t.Setenv("ANTHROPIC_API_KEY", "test-key")
	pa, cwd := newRehydrateAgent(t)
	return pa, cwd, rawMethodHandler(pa, newWriteNotifier(io.Discard))
}

func configOptionsOf(t *testing.T, resp any) []SessionConfigOption {
	t.Helper()
	raw, err := json.Marshal(resp)
	if err != nil {
		t.Fatal(err)
	}
	var env struct {
		ConfigOptions []SessionConfigOption `json:"configOptions"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatal(err)
	}
	return env.ConfigOptions
}

func optionByID(opts []SessionConfigOption, id string) (SessionConfigOption, bool) {
	for _, o := range opts {
		if o.Id == id {
			return o, true
		}
	}
	return SessionConfigOption{}, false
}

// otherModelValue returns a listed reasoning-capable value that is not
// current, so a test can switch to it.
func otherModelValue(t *testing.T, pa *firAgent, opts []SessionConfigOption) string {
	t.Helper()
	reg := models.NewModelRegistry(auth.NewAuthStorage(filepath.Join(pa.agentDir, "auth.json")), filepath.Join(pa.agentDir, "models.json"))
	m, ok := optionByID(opts, modelConfigID)
	if !ok || len(m.Options) < 2 {
		t.Skip("need at least two available models")
	}
	for _, o := range m.Options {
		if o.Value == m.CurrentValue {
			continue
		}
		provider, id, _ := ParseModelID(o.Value)
		if m := reg.Find(provider, id); m != nil && m.Reasoning {
			return o.Value
		}
	}
	t.Skip("no other reasoning model available")
	return ""
}

func TestInitialize_AdvertisesSessionOptions(t *testing.T) {
	pa := &firAgent{sessions: make(map[string]*firSession)}
	handler := rawMethodHandler(pa, newWriteNotifier(io.Discard))
	params, _ := json.Marshal(acpsdk.InitializeRequest{ProtocolVersion: 1})
	resp, rerr := handler(context.Background(), "initialize", params)
	if rerr != nil {
		t.Fatal(rerr)
	}
	raw, _ := json.Marshal(resp)
	var got struct {
		AgentCapabilities struct {
			SessionCapabilities map[string]json.RawMessage `json:"sessionCapabilities"`
		} `json:"agentCapabilities"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if string(got.AgentCapabilities.SessionCapabilities["options"]) != "{}" {
		t.Fatalf("options capability missing: %s", raw)
	}
}

func TestParseInitialConfigOptions(t *testing.T) {
	for _, tc := range []struct {
		name, params string
		want         []initialConfigOption
		bad          bool
	}{
		{name: "absent", params: `{"cwd":"/"}`},
		{name: "null", params: `{"configOptions":null}`},
		{name: "empty", params: `{"configOptions":[]}`, want: []initialConfigOption{}},
		{name: "values", params: `{"configOptions":[{"configId":"model","value":"a/b"},{"configId":"x","type":"boolean","value":true}]}`,
			want: []initialConfigOption{{ConfigId: "model", Value: "a/b"}, {ConfigId: "x", Boolean: true}}},
		{name: "id type", params: `{"configOptions":[{"configId":"m","type":"id","value":"v"}]}`,
			want: []initialConfigOption{{ConfigId: "m", Value: "v"}}},
		{name: "unknown type", params: `{"configOptions":[{"configId":"m","type":"future","value":"v"}]}`, bad: true},
		{name: "null value", params: `{"configOptions":[{"configId":"m","value":null}]}`, bad: true},
		{name: "null boolean", params: `{"configOptions":[{"configId":"m","type":"boolean","value":null}]}`, bad: true},
		{name: "not array", params: `{"configOptions":{}}`, bad: true},
		{name: "entry not object", params: `{"configOptions":["x"]}`, bad: true},
		{name: "missing configId", params: `{"configOptions":[{"value":"v"}]}`, bad: true},
		{name: "empty configId", params: `{"configOptions":[{"configId":"","value":"v"}]}`, bad: true},
		{name: "duplicate", params: `{"configOptions":[{"configId":"m","value":"a"},{"configId":"m","value":"b"}]}`, bad: true},
		{name: "boolean with string", params: `{"configOptions":[{"configId":"m","type":"boolean","value":"yes"}]}`, bad: true},
		{name: "string missing", params: `{"configOptions":[{"configId":"m"}]}`, bad: true},
		{name: "string as number", params: `{"configOptions":[{"configId":"m","value":3}]}`, bad: true},
		{name: "params not object", params: `[]`, bad: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseInitialConfigOptions([]byte(tc.params))
			if tc.bad {
				if err == nil {
					t.Fatalf("accepted: %+v", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %+v want %+v", got, tc.want)
			}
		})
	}
}

func TestSessionOptions_MatchesSessionNewAndCreatesNothing(t *testing.T) {
	pa, cwd, handler := newOptionsAgent(t)
	ctx := context.Background()
	mc := pa.conn.(*mockConn)

	params, _ := json.Marshal(map[string]any{"cwd": cwd})
	resp, rerr := handler(ctx, acpsdk.AgentMethodSessionOptions, params)
	if rerr != nil {
		t.Fatal(rerr)
	}
	before := configOptionsOf(t, resp)
	if len(before) != 2 || before[0].Id != modelConfigID || before[1].Id != thinkingConfigID {
		t.Fatalf("options = %+v, want model then thinking", before)
	}
	if len(pa.sessions) != 0 || len(mc.getUpdates()) != 0 {
		t.Fatal("session/options created a session or sent updates")
	}
	if _, err := os.Stat(store.DefaultSessionDir(pa.agentDir, cwd)); err == nil {
		entries, _ := os.ReadDir(store.DefaultSessionDir(pa.agentDir, cwd))
		if len(entries) != 0 {
			t.Fatalf("session/options wrote %d files", len(entries))
		}
	}

	params, _ = json.Marshal(map[string]any{"cwd": cwd, "mcpServers": []any{}})
	resp, rerr = handler(ctx, "session/new", params)
	if rerr != nil {
		t.Fatal(rerr)
	}
	cleanupChild(t, pa, resp.(map[string]any)["sessionId"].(string))
	if after := configOptionsOf(t, resp); !reflect.DeepEqual(before, after) {
		t.Fatalf("session/options %+v != session/new %+v", before, after)
	}
}

func TestSessionOptions_BadParams(t *testing.T) {
	pa, cwd, handler := newOptionsAgent(t)
	for _, p := range []map[string]any{
		{"cwd": "relative"},
		{},
		{"cwd": cwd, "additionalDirectories": []string{"rel"}},
	} {
		params, _ := json.Marshal(p)
		if _, rerr := handler(context.Background(), acpsdk.AgentMethodSessionOptions, params); rerr == nil || rerr.Code != -32602 {
			t.Fatalf("%v: want -32602, got %+v", p, rerr)
		}
	}
	if _, rerr := handler(context.Background(), acpsdk.AgentMethodSessionOptions, []byte(`[]`)); rerr == nil || rerr.Code != -32602 {
		t.Fatalf("non-object: want -32602, got %+v", rerr)
	}
	params, _ := json.Marshal(map[string]any{"cwd": cwd, "additionalDirectories": []string{cwd}, "sessionId": nil})
	if _, rerr := handler(context.Background(), acpsdk.AgentMethodSessionOptions, params); rerr != nil {
		t.Fatalf("null sessionId: %+v", rerr)
	}
	if len(pa.sessions) != 0 {
		t.Fatal("session/options created a session")
	}
}

func TestSessionOptions_UnknownSessionIsResourceNotFound(t *testing.T) {
	pa, cwd, handler := newOptionsAgent(t)
	params, _ := json.Marshal(map[string]any{"cwd": cwd, "sessionId": "no-such-session"})
	_, rerr := handler(context.Background(), acpsdk.AgentMethodSessionOptions, params)
	if rerr == nil || rerr.Code != ResourceNotFoundError {
		t.Fatalf("want -32002, got %+v", rerr)
	}
	if len(pa.sessions) != 0 {
		t.Fatal("unknown sessionId created a session")
	}
	if _, err := os.Stat(store.SessionDirForCwd(pa.agentDir, cwd)); !os.IsNotExist(err) {
		t.Fatalf("unknown sessionId created the session dir (stat err %v)", err)
	}
}

// writeOptionsTranscript writes a transcript whose model and thinking level
// were changed to model/thinking.
func writeOptionsTranscript(t *testing.T, agentDir, cwd, model, thinking string) string {
	t.Helper()
	dir := store.DefaultSessionDir(agentDir, cwd)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	provider, id, _ := ParseModelID(model)
	path := filepath.Join(dir, "2026_opts-uuid.jsonl")
	lines := []string{
		`{"type":"session","version":3,"id":"opts-uuid","timestamp":"2026-08-02T07:00:00Z","cwd":"` + cwd + `"}`,
		`{"type":"message","id":"e1","parentId":"","timestamp":"2026-08-02T07:00:01Z","message":{"role":"user","content":"hi","timestamp":1}}`,
		`{"type":"model_change","id":"e2","parentId":"e1","timestamp":"2026-08-02T07:00:02Z","provider":"` + provider + `","modelId":"` + id + `"}`,
		`{"type":"thinking_level_change","id":"e3","parentId":"e2","timestamp":"2026-08-02T07:00:03Z","thinkingLevel":"` + thinking + `"}`,
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestSessionOptions_ExistingSessionMatchesResume(t *testing.T) {
	pa, cwd, handler := newOptionsAgent(t)
	ctx := context.Background()
	params, _ := json.Marshal(map[string]any{"cwd": cwd})
	resp, rerr := handler(ctx, acpsdk.AgentMethodSessionOptions, params)
	if rerr != nil {
		t.Fatal(rerr)
	}
	model := otherModelValue(t, pa, configOptionsOf(t, resp))
	path := writeOptionsTranscript(t, pa.agentDir, cwd, model, "low")
	before, _ := os.ReadFile(path)

	params, _ = json.Marshal(map[string]any{"cwd": cwd, "sessionId": "opts-uuid"})
	resp, rerr = handler(ctx, acpsdk.AgentMethodSessionOptions, params)
	if rerr != nil {
		t.Fatal(rerr)
	}
	opts := configOptionsOf(t, resp)
	if m, _ := optionByID(opts, modelConfigID); m.CurrentValue != model {
		t.Fatalf("model = %q, want %q", m.CurrentValue, model)
	}
	if th, _ := optionByID(opts, thinkingConfigID); th.CurrentValue != "low" {
		t.Fatalf("thinking = %q, want low", th.CurrentValue)
	}
	if after, _ := os.ReadFile(path); string(after) != string(before) || len(pa.sessions) != 0 {
		t.Fatal("session/options changed the transcript or opened the session")
	}

	params, _ = json.Marshal(map[string]any{"sessionId": "opts-uuid", "cwd": cwd, "mcpServers": []any{}})
	resumed, rerr := handler(ctx, "session/resume", params)
	if rerr != nil {
		t.Fatal(rerr)
	}
	cleanupChild(t, pa, "opts-uuid")
	if got := configOptionsOf(t, resumed); !reflect.DeepEqual(opts, got) {
		t.Fatalf("session/options %+v != session/resume %+v", opts, got)
	}

	// A live session answers from its running state.
	params, _ = json.Marshal(map[string]any{"cwd": cwd, "sessionId": "opts-uuid"})
	live, rerr := handler(ctx, acpsdk.AgentMethodSessionOptions, params)
	if rerr != nil {
		t.Fatal(rerr)
	}
	if got := configOptionsOf(t, live); !reflect.DeepEqual(opts, got) {
		t.Fatalf("live %+v != %+v", got, opts)
	}
}

func TestSessionNew_AppliesInitialConfigOptions(t *testing.T) {
	pa, cwd, handler := newOptionsAgent(t)
	ctx := context.Background()
	mc := pa.conn.(*mockConn)
	params, _ := json.Marshal(map[string]any{"cwd": cwd})
	resp, rerr := handler(ctx, acpsdk.AgentMethodSessionOptions, params)
	if rerr != nil {
		t.Fatal(rerr)
	}
	model := otherModelValue(t, pa, configOptionsOf(t, resp))

	params, _ = json.Marshal(map[string]any{"cwd": cwd, "mcpServers": []any{}, "configOptions": []any{
		map[string]any{"configId": modelConfigID, "value": model},
		map[string]any{"configId": thinkingConfigID, "value": "minimal"},
		map[string]any{"configId": "unknown", "value": "x"},
		map[string]any{"configId": "flag", "type": "boolean", "value": true},
	}})
	resp, rerr = handler(ctx, "session/new", params)
	if rerr != nil {
		t.Fatal(rerr)
	}
	sid := resp.(map[string]any)["sessionId"].(string)
	cleanupChild(t, pa, sid)
	opts := configOptionsOf(t, resp)
	if m, _ := optionByID(opts, modelConfigID); m.CurrentValue != model {
		t.Fatalf("model = %q, want %q", m.CurrentValue, model)
	}
	if th, _ := optionByID(opts, thinkingConfigID); th.CurrentValue != "minimal" {
		t.Fatalf("thinking = %q, want minimal", th.CurrentValue)
	}
	if len(mc.getUpdates()) != 0 {
		t.Fatalf("updates sent before the response: %+v", mc.getUpdates())
	}

	// Values the option does not allow are ignored, not errors.
	params, _ = json.Marshal(map[string]any{"sessionId": sid, "cwd": cwd, "mcpServers": []any{}, "configOptions": []any{
		map[string]any{"configId": modelConfigID, "value": "nope/missing"},
		map[string]any{"configId": thinkingConfigID, "value": "bogus"},
	}})
	resp, rerr = handler(ctx, "session/load", params)
	if rerr != nil {
		t.Fatal(rerr)
	}
	opts = configOptionsOf(t, resp)
	if m, _ := optionByID(opts, modelConfigID); m.CurrentValue != model {
		t.Fatalf("after ignored entries model = %q, want %q", m.CurrentValue, model)
	}
	if th, _ := optionByID(opts, thinkingConfigID); th.CurrentValue != "minimal" {
		t.Fatalf("after ignored entries thinking = %q", th.CurrentValue)
	}

	// session/resume applies on top of the restored configuration.
	params, _ = json.Marshal(map[string]any{"sessionId": sid, "cwd": cwd, "mcpServers": []any{}, "configOptions": []any{
		map[string]any{"configId": thinkingConfigID, "value": "high"},
	}})
	resp, rerr = handler(ctx, "session/resume", params)
	if rerr != nil {
		t.Fatal(rerr)
	}
	if th, _ := optionByID(configOptionsOf(t, resp), thinkingConfigID); th.CurrentValue != "high" {
		t.Fatalf("resume thinking = %q, want high", th.CurrentValue)
	}
}

func TestSessionSetup_RejectsMalformedConfigOptionsBeforeCreating(t *testing.T) {
	pa, cwd, handler := newOptionsAgent(t)
	dup := []any{
		map[string]any{"configId": thinkingConfigID, "value": "low"},
		map[string]any{"configId": thinkingConfigID, "value": "high"},
	}
	for _, m := range []string{"session/new", "session/load", "session/resume"} {
		params, _ := json.Marshal(map[string]any{"sessionId": "fresh-" + strings.ReplaceAll(m, "/", "-"), "cwd": cwd, "mcpServers": []any{}, "configOptions": dup})
		if _, rerr := handler(context.Background(), m, params); rerr == nil || rerr.Code != -32602 {
			t.Fatalf("%s: want -32602, got %+v", m, rerr)
		}
	}
	if len(pa.sessions) != 0 {
		t.Fatalf("rejected setup left %d sessions", len(pa.sessions))
	}
}

// TestSessionOptions_UsesLiveModelCache checks model parity with session/new
// when a live model cache exists: session/options reads it (without
// fetching), so a live-only model a new session lists is listed too.
func TestSessionOptions_UsesLiveModelCache(t *testing.T) {
	pa, cwd, handler := newOptionsAgent(t)
	ctx := context.Background()

	reg := models.NewModelRegistry(auth.NewAuthStorage(filepath.Join(pa.agentDir, "auth.json")), filepath.Join(pa.agentDir, "models.json"))
	var ids []string
	for _, m := range reg.GetAvailable() {
		if m.Provider == "anthropic" {
			ids = append(ids, m.ID)
		}
	}
	if len(ids) == 0 {
		t.Skip("no anthropic models")
	}
	const liveOnly = "claude-live-only-test"
	ids = append(ids, liveOnly)
	cache, _ := json.Marshal(map[string]any{
		"fetchedAt": time.Now(),
		"ids":       ids,
		"models":    []map[string]any{{"id": liveOnly, "name": "Live Only", "provider": "anthropic", "api": "anthropic-messages"}},
	})
	cacheDir := filepath.Join(pa.agentDir, "cache")
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cacheDir, "live-models-v2-anthropic.json"), cache, 0o644); err != nil {
		t.Fatal(err)
	}

	params, _ := json.Marshal(map[string]any{"cwd": cwd})
	resp, rerr := handler(ctx, acpsdk.AgentMethodSessionOptions, params)
	if rerr != nil {
		t.Fatal(rerr)
	}
	before := configOptionsOf(t, resp)
	m, _ := optionByID(before, modelConfigID)
	found := false
	for _, o := range m.Options {
		found = found || o.Value == "anthropic/"+liveOnly
	}
	if !found {
		t.Fatalf("session/options did not list the cached live-only model: %+v", m.Options)
	}

	params, _ = json.Marshal(map[string]any{"cwd": cwd, "mcpServers": []any{}})
	resp, rerr = handler(ctx, "session/new", params)
	if rerr != nil {
		t.Fatal(rerr)
	}
	cleanupChild(t, pa, resp.(map[string]any)["sessionId"].(string))
	if after := configOptionsOf(t, resp); !reflect.DeepEqual(before, after) {
		t.Fatalf("session/options %+v != session/new %+v", before, after)
	}
}
