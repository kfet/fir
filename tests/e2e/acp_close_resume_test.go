//go:build e2e

package e2e

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kfet/fir/pkg/session/store"
)

// acpClient drives one `fir --mode acp` process, one request at a time.
type acpClient struct {
	t      *testing.T
	stdin  io.Writer
	msgs   chan map[string]any
	nextID int
}

func startACPClient(t *testing.T, agentDir string) *acpClient {
	t.Helper()
	c := startACPProcess(t, agentDir, "--no-extensions", "--provider", "mock", "--model", "mock-model")
	c.call("initialize", map[string]any{"protocolVersion": 1, "clientCapabilities": map[string]any{}})
	return c
}

// startACPProcess starts `fir --mode acp args...` without initializing it.
func startACPProcess(t *testing.T, agentDir string, args ...string) *acpClient {
	t.Helper()
	cmd := exec.Command(firBinary, append([]string{"--mode", "acp"}, args...)...)
	cmd.Env = append(os.Environ(), "FIR_AGENT_DIR="+agentDir)
	cmd.Stderr = os.Stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	c := &acpClient{t: t, stdin: stdin, msgs: make(chan map[string]any)}
	done := make(chan struct{})
	go func() {
		defer close(c.msgs)
		dec := json.NewDecoder(stdout)
		for {
			var m map[string]any
			if dec.Decode(&m) != nil {
				return
			}
			select {
			case c.msgs <- m:
			case <-done:
				return
			}
		}
	}()
	t.Cleanup(func() {
		close(done)
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	return c
}

// call sends one request and returns its result. An error response fails the
// test.
func (c *acpClient) call(method string, params any) map[string]any {
	c.t.Helper()
	m := c.request(method, params)
	if m["error"] != nil {
		c.t.Fatalf("%s: %v", method, m["error"])
	}
	result, _ := m["result"].(map[string]any)
	return result
}

// request sends one request, skips notifications, and returns the response.
func (c *acpClient) request(method string, params any) map[string]any {
	c.t.Helper()
	c.nextID++
	req, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": c.nextID, "method": method, "params": params})
	if err != nil {
		c.t.Fatal(err)
	}
	if _, err := c.stdin.Write(append(req, '\n')); err != nil {
		c.t.Fatalf("%s: %v", method, err)
	}
	timeout := time.After(30 * time.Second)
	for {
		select {
		case m, ok := <-c.msgs:
			if !ok {
				c.t.Fatalf("%s: fir exited", method)
			}
			if m["id"] != float64(c.nextID) || m["method"] != nil {
				continue
			}
			return m
		case <-timeout:
			c.t.Fatalf("%s: no response", method)
		}
	}
}

func (c *acpClient) prompt(sid, text string) {
	c.t.Helper()
	c.call("session/prompt", map[string]any{
		"sessionId": sid,
		"prompt":    []map[string]any{{"type": "text", "text": text}},
	})
}

// A relay closes an idle session and resumes it on the next message, in the
// same fir process or, after a restart, in a new one. The model must then see
// the earlier turns, and the session must stay in one transcript.
func TestACP_CloseThenResume_KeepsHistory(t *testing.T) {
	for _, restart := range []bool{false, true} {
		t.Run(fmt.Sprintf("restart=%v", restart), func(t *testing.T) {
			requests := make(chan string, 16)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				requests <- string(body)
				writeSSETextResponse(w, "ok")
			}))
			t.Cleanup(srv.Close)
			agentDir := makeAgentDir(t, fmt.Sprintf(`{"providers":{"mock":{"baseUrl":%q,"apiKey":"k","api":"openai-completions",
				"models":[{"id":"mock-model","name":"Mock","contextWindow":128000,"maxTokens":4096}]}}}`, srv.URL))
			cwd := t.TempDir()
			setup := map[string]any{"cwd": cwd, "mcpServers": []any{}}

			c := startACPClient(t, agentDir)
			sid, _ := c.call("session/new", setup)["sessionId"].(string)
			c.prompt(sid, "first-turn-marker")
			c.call("session/close", map[string]any{"sessionId": sid})
			if restart {
				c = startACPClient(t, agentDir)
			}
			listed, _ := c.call("session/list", map[string]any{"cwd": cwd})["sessions"].([]any)
			if len(listed) != 1 || listed[0].(map[string]any)["sessionId"] != sid {
				t.Errorf("session/list = %v, want one session with id %s", listed, sid)
			}
			setup["sessionId"] = sid
			c.call("session/resume", setup)
			c.prompt(sid, "second-turn-marker")

			sawHistory := false
			for len(requests) > 0 {
				body := <-requests
				if strings.Contains(body, "second-turn-marker") && strings.Contains(body, "first-turn-marker") {
					sawHistory = true
				}
			}
			if !sawHistory {
				t.Error("after close and resume, the model did not get the earlier turn")
			}

			files, err := filepath.Glob(filepath.Join(store.SessionDirForCwd(agentDir, cwd), "*.jsonl"))
			if err != nil {
				t.Fatal(err)
			}
			var transcripts []string
			for _, f := range files {
				if store.IsTranscriptName(filepath.Base(f)) {
					transcripts = append(transcripts, f)
				}
			}
			if len(transcripts) != 1 {
				t.Errorf("want 1 transcript, got %v", transcripts)
			}
		})
	}
}
