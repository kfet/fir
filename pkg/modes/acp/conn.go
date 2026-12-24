// Connection interface for ACP client communication.
// Extracted to enable testing with mock connections.
package acp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"runtime"
	"strings"
	"sync"
	"time"

	acpsdk "github.com/coder/acp-go-sdk"
	firlog "github.com/kfet/fir/pkg/log"
)

// acpConn abstracts the methods used on *acpsdk.AgentSideConnection,
// enabling tests to substitute a mock.
type acpConn interface {
	SessionUpdate(ctx context.Context, params acpsdk.SessionNotification) error
	CreateTerminal(ctx context.Context, params acpsdk.CreateTerminalRequest) (acpsdk.CreateTerminalResponse, error)
	KillTerminal(ctx context.Context, params acpsdk.KillTerminalRequest) (acpsdk.KillTerminalResponse, error)
	ReleaseTerminal(ctx context.Context, params acpsdk.ReleaseTerminalRequest) (acpsdk.ReleaseTerminalResponse, error)
	TerminalOutput(ctx context.Context, params acpsdk.TerminalOutputRequest) (acpsdk.TerminalOutputResponse, error)
	WaitForTerminalExit(ctx context.Context, params acpsdk.WaitForTerminalExitRequest) (acpsdk.WaitForTerminalExitResponse, error)
	ReadTextFile(ctx context.Context, params acpsdk.ReadTextFileRequest) (acpsdk.ReadTextFileResponse, error)
	WriteTextFile(ctx context.Context, params acpsdk.WriteTextFileRequest) (acpsdk.WriteTextFileResponse, error)
	RequestPermission(ctx context.Context, params acpsdk.RequestPermissionRequest) (acpsdk.RequestPermissionResponse, error)
	// CreateElicitation asks the user for input (elicitation/create).
	CreateElicitation(ctx context.Context, params acpsdk.CreateElicitationRequest) (acpsdk.CreateElicitationResponse, error)
	// UnstableAuthStatusUpdate reports an auth state change (auth/status_update).
	UnstableAuthStatusUpdate(ctx context.Context, params acpsdk.UnstableAuthStatusUpdateNotification) error
	// NotifyExtension sends an ACP extension-method notification ("_"-prefixed).
	NotifyExtension(ctx context.Context, method string, params any) error
}

// Compile-time check that *acpsdk.AgentSideConnection satisfies acpConn.
var _ acpConn = (*acpsdk.AgentSideConnection)(nil)

// rawMethodHandler builds an acpsdk.MethodHandler that handles ALL inbound methods,
// including session/list, session/load, and session/resume which the Go SDK doesn't know about.
// It is used by newRawConn below to create a connection that handles these methods.
//
// Unfortunately, AgentSideConnection.handle is unexported, so we can't chain
// to it. Instead, we build our own complete dispatch table. This keeps the code
// in one place and avoids any SDK forking.
func rawMethodHandler(pa *firAgent, wn *writeNotifier) acpsdk.MethodHandler {
	mu := sync.Mutex{}
	sessionCancels := map[string]func(){}

	var dispatch acpsdk.MethodHandler
	// Every handler sees the canonical session UUID; the response goes out
	// under the id the client used (ids.go).
	wrapped := func(ctx context.Context, method string, params json.RawMessage) (any, *acpsdk.RequestError) {
		resp, rerr := dispatch(ctx, method, pa.ids.inbound(params))
		return pa.ids.outbound(resp), rerr
	}
	dispatch = func(ctx context.Context, method string, params json.RawMessage) (any, *acpsdk.RequestError) {
		firlog.Debug("acp: incoming method", "method", method, "params", string(params))
		switch method {
		case "authenticate":
			var p acpsdk.AuthenticateRequest
			if err := json.Unmarshal(params, &p); err != nil {
				return nil, acpsdk.NewInvalidParams(map[string]any{"error": err.Error()})
			}
			resp, err := pa.Authenticate(ctx, p)
			if err != nil {
				return nil, toReqErr(err)
			}
			pa.notifyAuthStatus()
			return resp, nil

		case "initialize":
			methodStart := time.Now()
			firlog.Info("acp dispatch: initialize start")
			var p acpsdk.InitializeRequest
			if err := json.Unmarshal(params, &p); err != nil {
				return nil, acpsdk.NewInvalidParams(map[string]any{"error": err.Error()})
			}
			resp, err := pa.Initialize(ctx, p)
			if err != nil {
				return nil, toReqErr(err)
			}
			// Augment with sessionCapabilities and fir's _meta extensions.
			// Marshal to map and inject manually so clients like Zed know we support
			// session/list, session/load, session/resume, close and delete.
			rawResp, err := json.Marshal(resp)
			if err != nil {
				return resp, nil // fall back to plain struct (no session capabilities)
			}
			var respMap map[string]any
			if err := json.Unmarshal(rawResp, &respMap); err != nil {
				return resp, nil // fall back to plain struct (no session capabilities)
			}
			if caps, ok := respMap["agentCapabilities"].(map[string]any); ok {
				caps["loadSession"] = true
				caps["sessionCapabilities"] = map[string]any{
					"list":   map[string]any{},
					"resume": map[string]any{},
					"close":  map[string]any{},
					// Soft delete: the transcript is renamed, not removed.
					"delete": map[string]any{},
					// session/fork (RFD session-fork). fir extension: _meta.at
					// forks at an explicit entry id instead of the leaf.
					"fork": map[string]any{"_meta": map[string]any{"at": true}},
					// Client-provided system prompt (mode append only).
					"systemPrompt": systemPromptCapability(),
					// session/set_title (ACP v1 session titles).
					"title": map[string]any{},
					// session/options + configOptions on setup (sessionoptions.go).
					"options": map[string]any{},
				}
				// fir extension: session/prompt responses carry _meta.leafId,
				// the turn's leaf entry, accepted as session/fork _meta.at.
				caps["promptCapabilities"] = mergeMeta(caps["promptCapabilities"], "leafId")
				// fir extension: generic MCP data passthrough (mcppassthrough.go).
				capMeta, _ := caps["_meta"].(map[string]any)
				if capMeta == nil {
					capMeta = map[string]any{}
				}
				capMeta[mcpExtKey] = mcpCapability()
				// fir extension: _fir/session/steer (steer.go).
				capMeta[steerExtKey] = map[string]any{"method": SteerMethod}
				// fir extension: interactive login wait + paste classify
				// (auth_interactive.go).
				capMeta[authCapKey] = authCapability()
				caps["_meta"] = capMeta
			}
			// Replace authMethods with extended format (RFD auth-methods).
			// The SDK's AuthMethod only has id/name/description/_meta, but the RFD
			// defines type/varName/link/args/env as top-level fields.
			pa.mu.Lock()
			extMethods := pa.authMethods
			pa.mu.Unlock()
			if len(extMethods) > 0 {
				respMap["authMethods"] = extMethods
			}
			firlog.Info("acp dispatch: initialize done", "total_ms", time.Since(methodStart).Milliseconds())
			return respMap, nil

		case acpsdk.AgentMethodAuthStatus:
			var p acpsdk.UnstableAuthStatusRequest
			if len(params) > 0 {
				if err := json.Unmarshal(params, &p); err != nil {
					return nil, acpsdk.NewInvalidParams(map[string]any{"error": err.Error()})
				}
			}
			resp, err := pa.UnstableAuthStatus(ctx, p)
			if err != nil {
				return nil, toReqErr(err)
			}
			return resp, nil

		case "session/cancel":
			var p acpsdk.CancelNotification
			if err := json.Unmarshal(params, &p); err != nil {
				return nil, acpsdk.NewInvalidParams(map[string]any{"error": err.Error()})
			}
			mu.Lock()
			if cn, ok := sessionCancels[string(p.SessionId)]; ok {
				cn()
				delete(sessionCancels, string(p.SessionId))
			}
			mu.Unlock()
			if err := pa.Cancel(ctx, p); err != nil {
				return nil, toReqErr(err)
			}
			return nil, nil

		case "session/new":
			methodStart := time.Now()
			firlog.Info("acp dispatch: session/new start")
			var p acpsdk.NewSessionRequest
			if err := json.Unmarshal(params, &p); err != nil {
				return nil, acpsdk.NewInvalidParams(map[string]any{"error": err.Error()})
			}
			spText, spPresent, spErr := parseSystemPrompt(params)
			if spErr != nil {
				return nil, acpsdk.NewInvalidParams(map[string]any{"error": spErr.Error()})
			}
			initOpts, ioErr := parseInitialConfigOptions(params)
			if ioErr != nil {
				return nil, acpsdk.NewInvalidParams(map[string]any{"error": ioErr.Error()})
			}
			resp, err := pa.NewSession(ctx, p)
			if err != nil {
				firlog.Error("acp dispatch: session/new failed", "err", err, "cwd", p.Cwd)
				return nil, toReqErr(err)
			}
			if spPresent {
				pa.applySystemPrompt(string(resp.SessionId), spText)
			}
			// Re-attach fields fir sends that the SDK's typed response does
			// not carry: configOptions, and the legacy "models" object the
			// SDK dropped in v0.13 (see legacymodels.go).
			rawResp, merr := json.Marshal(resp)
			if merr != nil {
				return resp, nil
			}
			var respMap map[string]any
			if merr := json.Unmarshal(rawResp, &respMap); merr != nil {
				return resp, nil
			}
			pa.mu.Lock()
			entry, ok := pa.sessions[string(resp.SessionId)]
			pa.mu.Unlock()
			if ok {
				applyInitialConfigOptions(string(resp.SessionId), entry, initOpts)
				respMap["configOptions"] = configOptionsForClient(entry)
				if m := entry.session.Model(); m != nil {
					respMap["models"] = BuildModelState(entry.modelRegistry, m)
				}
			}
			// Send available commands AFTER the response is written to stdout.
			// Without this, the notification races the response and arrives first,
			// causing clients to drop commands for a session they don't know yet.
			//
			// AfterWrite waits for the next stdout write. In rare cases a concurrent
			// event-handler write could signal it before the response write; the
			// Gosched+Sleep below lets the SDK's handleInbound finish sending the
			// response even in that edge case.
			afterWrite := wn.AfterWrite()
			go func() {
				<-afterWrite
				runtime.Gosched()
				time.Sleep(5 * time.Millisecond)
				pa.sendAvailableCommands(string(resp.SessionId))
				pa.sendCurrentTitle(string(resp.SessionId))
			}()
			firlog.Info("acp dispatch: session/new done", "total_ms", time.Since(methodStart).Milliseconds())
			return respMap, nil

		case "session/prompt":
			var p acpsdk.PromptRequest
			if err := json.Unmarshal(params, &p); err != nil {
				return nil, acpsdk.NewInvalidParams(map[string]any{"error": err.Error()})
			}
			reqCtx, cancel := context.WithCancel(ctx)
			mu.Lock()
			sessionCancels[string(p.SessionId)] = cancel
			mu.Unlock()
			resp, err := pa.Prompt(reqCtx, p)
			mu.Lock()
			delete(sessionCancels, string(p.SessionId))
			mu.Unlock()
			cancel()
			if err != nil {
				return nil, toReqErr(err)
			}
			return resp, nil

		case "session/set_mode":
			var p acpsdk.SetSessionModeRequest
			if err := json.Unmarshal(params, &p); err != nil {
				return nil, acpsdk.NewInvalidParams(map[string]any{"error": err.Error()})
			}
			resp, err := pa.SetSessionMode(ctx, p)
			if err != nil {
				return nil, toReqErr(err)
			}
			return resp, nil

		case "session/set_model":
			var p SetSessionModelRequest
			if err := json.Unmarshal(params, &p); err != nil {
				return nil, acpsdk.NewInvalidParams(map[string]any{"error": err.Error()})
			}
			resp, err := pa.SetSessionModel(ctx, p)
			if err != nil {
				return nil, toReqErr(err)
			}
			return resp, nil

		case "session/set_config_option":
			var p SetSessionConfigOptionRequest
			if err := json.Unmarshal(params, &p); err != nil {
				return nil, acpsdk.NewInvalidParams(map[string]any{"error": err.Error()})
			}
			resp, err := pa.setSessionConfigOptionLocal(ctx, p)
			if err != nil {
				return nil, toReqErr(err)
			}
			return resp, nil

		case "session/release":
			var p ReleaseSessionRequest
			if err := json.Unmarshal(params, &p); err != nil {
				return nil, acpsdk.NewInvalidParams(map[string]any{"error": err.Error()})
			}
			resp, err := pa.ReleaseSession(ctx, p)
			if err != nil {
				return nil, toReqErr(err)
			}
			return resp, nil

		case "session/close":
			var p acpsdk.CloseSessionRequest
			if err := json.Unmarshal(params, &p); err != nil {
				return nil, acpsdk.NewInvalidParams(map[string]any{"error": err.Error()})
			}
			resp, err := pa.CloseSession(ctx, p)
			if err != nil {
				return nil, toReqErr(err)
			}
			return resp, nil

		case acpsdk.AgentMethodSessionOptions:
			var p SessionOptionsRequest
			if err := json.Unmarshal(params, &p); err != nil {
				return nil, acpsdk.NewInvalidParams(map[string]any{"error": err.Error()})
			}
			resp, err := pa.sessionOptions(ctx, p)
			if err != nil {
				return nil, toReqErr(err)
			}
			return resp, nil

		case "session/set_title":
			var p acpsdk.UnstableSetSessionTitleRequest
			if err := json.Unmarshal(params, &p); err != nil {
				return nil, acpsdk.NewInvalidParams(map[string]any{"error": err.Error()})
			}
			resp, err := pa.SetSessionTitle(ctx, p)
			if err != nil {
				return nil, toReqErr(err)
			}
			return resp, nil

		case "session/delete":
			var p acpsdk.DeleteSessionRequest
			if err := json.Unmarshal(params, &p); err != nil {
				return nil, acpsdk.NewInvalidParams(map[string]any{"error": err.Error()})
			}
			resp, err := pa.DeleteSession(ctx, p)
			if err != nil {
				return nil, toReqErr(err)
			}
			return resp, nil

		case "session/list":
			methodStart := time.Now()
			firlog.Info("acp dispatch: session/list start")
			var p ListSessionsRequest
			if err := json.Unmarshal(params, &p); err != nil {
				return nil, acpsdk.NewInvalidParams(map[string]any{"error": err.Error()})
			}
			resp, err := pa.listSessionsLocal(ctx, p)
			if err != nil {
				return nil, toReqErr(err)
			}
			firlog.Info("acp dispatch: session/list done", "total_ms", time.Since(methodStart).Milliseconds(), "count", len(resp.Sessions))
			return resp, nil

		case "session/fork":
			methodStart := time.Now()
			var p ForkSessionRequest
			if err := json.Unmarshal(params, &p); err != nil {
				return nil, acpsdk.NewInvalidParams(map[string]any{"error": err.Error()})
			}
			spText, spPresent, spErr := parseSystemPrompt(params)
			if spErr != nil {
				return nil, acpsdk.NewInvalidParams(map[string]any{"error": spErr.Error()})
			}
			// Unstable session/fork accepts initial configOptions too, on
			// top of the configuration the fork would start with.
			initOpts, ioErr := parseInitialConfigOptions(params)
			if ioErr != nil {
				return nil, acpsdk.NewInvalidParams(map[string]any{"error": ioErr.Error()})
			}
			childID, entry, err := pa.forkSessionLocal(ctx, p)
			if err != nil {
				firlog.Error("acp dispatch: session/fork failed", "err", err, "sessionId", p.SessionId)
				return nil, toReqErr(err)
			}
			if spPresent {
				pa.applySystemPrompt(childID, spText)
			}
			applyInitialConfigOptions(childID, entry, initOpts)
			respMap := map[string]any{
				"sessionId":     childID,
				"configOptions": configOptionsForClient(entry),
			}
			if m := entry.session.Model(); m != nil {
				respMap["models"] = BuildModelState(entry.modelRegistry, m)
			}
			afterWrite := wn.AfterWrite()
			go func() {
				<-afterWrite
				runtime.Gosched()
				time.Sleep(5 * time.Millisecond)
				pa.sendAvailableCommands(childID)
				pa.sendCurrentTitle(childID)
			}()
			firlog.Info("acp dispatch: session/fork done", "total_ms", time.Since(methodStart).Milliseconds(), "child", childID)
			return respMap, nil

		case "session/load", "session/resume":
			replayHistory := method == "session/load"
			methodStart := time.Now()
			firlog.Info("acp dispatch: " + method + " start")
			var p ResumeSessionRequest
			if err := json.Unmarshal(params, &p); err != nil {
				firlog.Error("acp dispatch: "+method+" unmarshal failed", "err", err, "raw", string(params))
				return nil, acpsdk.NewInvalidParams(map[string]any{"error": err.Error()})
			}
			firlog.Info("acp dispatch: "+method+" params", "sessionId", p.SessionId, "cwd", p.Cwd)
			spText, spPresent, spErr := parseSystemPrompt(params)
			if spErr != nil {
				return nil, acpsdk.NewInvalidParams(map[string]any{"error": spErr.Error()})
			}
			initOpts, ioErr := parseInitialConfigOptions(params)
			if ioErr != nil {
				return nil, acpsdk.NewInvalidParams(map[string]any{"error": ioErr.Error()})
			}
			resp, err := pa.resumeSessionLocal(ctx, p)
			if err != nil {
				firlog.Error("acp dispatch: "+method+" failed", "err", err, "sessionId", p.SessionId, "cwd", p.Cwd)
				return nil, toReqErr(err)
			}
			if spPresent {
				sidSP := p.SessionId
				if resp.SessionId != "" {
					sidSP = resp.SessionId
				}
				pa.applySystemPrompt(sidSP, spText)
			}
			rawResp, merr := json.Marshal(resp)
			if merr != nil {
				return resp, nil
			}
			var respMap map[string]any
			if merr := json.Unmarshal(rawResp, &respMap); merr != nil {
				return resp, nil
			}
			sid := p.SessionId
			if resp.SessionId != "" {
				sid = resp.SessionId // forked child (p.At)
			}
			pa.mu.Lock()
			entry, ok := pa.sessions[sid]
			pa.mu.Unlock()
			if ok {
				applyInitialConfigOptions(sid, entry, initOpts)
				respMap["configOptions"] = configOptionsForClient(entry)
				if m := entry.session.Model(); m != nil {
					respMap["models"] = BuildModelState(entry.modelRegistry, m)
				}
			}
			afterWrite := wn.AfterWrite()
			go func() {
				<-afterWrite
				runtime.Gosched()
				time.Sleep(5 * time.Millisecond)
				pa.sendAvailableCommands(sid)
				pa.sendCurrentTitle(sid)
				if replayHistory && ok {
					pa.replaySessionHistory(sid, entry)
				}
			}()
			firlog.Info("acp dispatch: "+method+" done", "total_ms", time.Since(methodStart).Milliseconds())
			return respMap, nil

		case SteerMethod:
			var p SteerSessionRequest
			if err := json.Unmarshal(params, &p); err != nil {
				return nil, acpsdk.NewInvalidParams(map[string]any{"error": err.Error()})
			}
			resp, err := pa.steerSession(ctx, p)
			if err != nil {
				return nil, toReqErr(err)
			}
			return resp, nil

		case mcpMethodReadResource, mcpMethodCallTool:
			return pa.handleMCPMethod(ctx, method, params)

		default:
			return nil, acpsdk.NewMethodNotFound(method)
		}
	}
	return wrapped
}

// rawConn wraps an *acpsdk.Connection and implements acpConn.
// It is used when we bypass AgentSideConnection and use NewConnection directly
// so that we can handle session/list, session/load, and session/resume.
type rawConn struct {
	conn *acpsdk.Connection
	ids  *sessionIDs // rewrites outgoing sessionIds to the client's aliases
}

func (r *rawConn) out(v any) any {
	if r.ids == nil {
		return v
	}
	return r.ids.outbound(v)
}

func (r *rawConn) SessionUpdate(ctx context.Context, params acpsdk.SessionNotification) error {
	return r.conn.SendNotification(ctx, acpsdk.ClientMethodSessionUpdate, r.out(params))
}

func (r *rawConn) CreateTerminal(ctx context.Context, params acpsdk.CreateTerminalRequest) (acpsdk.CreateTerminalResponse, error) {
	return acpsdk.SendRequest[acpsdk.CreateTerminalResponse](r.conn, ctx, acpsdk.ClientMethodTerminalCreate, r.out(params))
}

func (r *rawConn) KillTerminal(ctx context.Context, params acpsdk.KillTerminalRequest) (acpsdk.KillTerminalResponse, error) {
	return acpsdk.SendRequest[acpsdk.KillTerminalResponse](r.conn, ctx, acpsdk.ClientMethodTerminalKill, r.out(params))
}

func (r *rawConn) ReleaseTerminal(ctx context.Context, params acpsdk.ReleaseTerminalRequest) (acpsdk.ReleaseTerminalResponse, error) {
	return acpsdk.SendRequest[acpsdk.ReleaseTerminalResponse](r.conn, ctx, acpsdk.ClientMethodTerminalRelease, r.out(params))
}

func (r *rawConn) TerminalOutput(ctx context.Context, params acpsdk.TerminalOutputRequest) (acpsdk.TerminalOutputResponse, error) {
	return acpsdk.SendRequest[acpsdk.TerminalOutputResponse](r.conn, ctx, acpsdk.ClientMethodTerminalOutput, r.out(params))
}

func (r *rawConn) WaitForTerminalExit(ctx context.Context, params acpsdk.WaitForTerminalExitRequest) (acpsdk.WaitForTerminalExitResponse, error) {
	return acpsdk.SendRequest[acpsdk.WaitForTerminalExitResponse](r.conn, ctx, acpsdk.ClientMethodTerminalWaitForExit, r.out(params))
}

func (r *rawConn) ReadTextFile(ctx context.Context, params acpsdk.ReadTextFileRequest) (acpsdk.ReadTextFileResponse, error) {
	return acpsdk.SendRequest[acpsdk.ReadTextFileResponse](r.conn, ctx, acpsdk.ClientMethodFsReadTextFile, r.out(params))
}

func (r *rawConn) RequestPermission(ctx context.Context, params acpsdk.RequestPermissionRequest) (acpsdk.RequestPermissionResponse, error) {
	return acpsdk.SendRequest[acpsdk.RequestPermissionResponse](r.conn, ctx, acpsdk.ClientMethodSessionRequestPermission, r.out(params))
}

func (r *rawConn) CreateElicitation(ctx context.Context, params acpsdk.CreateElicitationRequest) (acpsdk.CreateElicitationResponse, error) {
	return acpsdk.SendRequest[acpsdk.CreateElicitationResponse](r.conn, ctx, acpsdk.ClientMethodElicitationCreate, r.out(params))
}

func (r *rawConn) WriteTextFile(ctx context.Context, params acpsdk.WriteTextFileRequest) (acpsdk.WriteTextFileResponse, error) {
	return acpsdk.SendRequest[acpsdk.WriteTextFileResponse](r.conn, ctx, acpsdk.ClientMethodFsWriteTextFile, r.out(params))
}

func (r *rawConn) UnstableAuthStatusUpdate(ctx context.Context, params acpsdk.UnstableAuthStatusUpdateNotification) error {
	return r.conn.SendNotification(ctx, acpsdk.ClientMethodAuthStatusUpdate, r.out(params))
}

// NotifyExtension sends an ACP extension-method notification. Method names
// must start with "_"; anything else is a programming error and is rejected
// rather than put on the wire.
func (r *rawConn) NotifyExtension(ctx context.Context, method string, params any) error {
	if !strings.HasPrefix(method, "_") {
		return fmt.Errorf("extension method name must start with '_' (got %q)", method)
	}
	return r.conn.SendNotification(ctx, method, r.out(params))
}

// toReqErr converts a Go error to a JSON-RPC RequestError.
func toReqErr(err error) *acpsdk.RequestError {
	if re, ok := err.(*acpsdk.RequestError); ok {
		return re
	}
	return acpsdk.NewInternalError(map[string]any{"error": err.Error()})
}

// writeNotifier wraps an io.Writer and signals waiters after each Write.
// This allows goroutines to wait for a response to be flushed before
// sending follow-up notifications, avoiding the race where a notification
// for a session arrives before the session/new response.
type writeNotifier struct {
	inner io.Writer
	mu    sync.Mutex
	ch    chan struct{} // closed after the next Write, then recreated
}

func newWriteNotifier(w io.Writer) *writeNotifier {
	return &writeNotifier{inner: w, ch: make(chan struct{})}
}

func (w *writeNotifier) Write(p []byte) (int, error) {
	n, err := w.inner.Write(p)
	// Signal all waiters that a write completed.
	w.mu.Lock()
	old := w.ch
	w.ch = make(chan struct{})
	w.mu.Unlock()
	close(old)
	return n, err
}

// AfterWrite returns a channel that is closed after the next Write completes.
// Used by handlers to defer notifications until after the response is sent.
func (w *writeNotifier) AfterWrite() <-chan struct{} {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.ch
}

// newRawConn creates a raw connection that handles ALL inbound methods
// (including unstable session/list, session/load, and session/resume) and returns
// an acpConn for outbound calls plus a done channel.
func newRawConn(pa *firAgent, stdout io.Writer, stdin io.Reader) (acpConn, <-chan struct{}) {
	wn := newWriteNotifier(stdout)
	handler := rawMethodHandler(pa, wn)
	conn := acpsdk.NewConnection(handler, wn, stdin)
	return &rawConn{conn: conn, ids: &pa.ids}, conn.Done()
}

// mergeMeta sets _meta[key]=true on a capability object, creating either
// level as needed and preserving existing fields.
func mergeMeta(v any, key string) map[string]any {
	obj, _ := v.(map[string]any)
	if obj == nil {
		obj = map[string]any{}
	}
	meta, _ := obj["_meta"].(map[string]any)
	if meta == nil {
		meta = map[string]any{}
	}
	meta[key] = true
	obj["_meta"] = meta
	return obj
}
