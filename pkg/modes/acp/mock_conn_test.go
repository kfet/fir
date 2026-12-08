package acp

import (
	"context"
	"sync"

	acpsdk "github.com/coder/acp-go-sdk"
)

// mockConn records all calls for assertions in tests.
type mockConn struct {
	mu      sync.Mutex
	updates []acpsdk.SessionNotification
	// terminals tracks created terminals
	nextTerminalID string
	terminalOutput string
	terminalExit   *int64
	// waitError, if non-nil, is returned by WaitForTerminalExit.
	waitError error
	// notices records extension-method notifications sent via NotifyExtension.
	notices []mockNotice
	// notifyErr, if non-nil, is returned by NotifyExtension.
	notifyErr error
	// permissions records session/request_permission calls; the response
	// selects permissionOption, or is cancelled when it is empty.
	permissions      []acpsdk.RequestPermissionRequest
	permissionOption acpsdk.PermissionOptionId
	elicitations     []acpsdk.CreateElicitationRequest
	elicitResponse   *acpsdk.CreateElicitationResponse
}

// mockNotice is one recorded extension notification.
type mockNotice struct {
	method string
	params any
}

// noticesOf returns the recorded notices for a given extension method.
func (m *mockConn) noticesOf(method string) []mockNotice {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []mockNotice
	for _, n := range m.notices {
		if n.method == method {
			out = append(out, n)
		}
	}
	return out
}

func (m *mockConn) UnstableAuthStatusUpdate(_ context.Context, p acpsdk.UnstableAuthStatusUpdateNotification) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.notices = append(m.notices, mockNotice{method: acpsdk.ClientMethodAuthStatusUpdate, params: p})
	return nil
}

func (m *mockConn) NotifyExtension(_ context.Context, method string, params any) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.notices = append(m.notices, mockNotice{method: method, params: params})
	return m.notifyErr
}

func newMockConn() *mockConn {
	return &mockConn{
		nextTerminalID: "term-1",
	}
}

func (m *mockConn) SessionUpdate(_ context.Context, params acpsdk.SessionNotification) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.updates = append(m.updates, params)
	return nil
}

func (m *mockConn) CreateTerminal(_ context.Context, _ acpsdk.CreateTerminalRequest) (acpsdk.CreateTerminalResponse, error) {
	return acpsdk.CreateTerminalResponse{TerminalId: acpsdk.TerminalId(m.nextTerminalID)}, nil
}

func (m *mockConn) KillTerminal(_ context.Context, _ acpsdk.KillTerminalRequest) (acpsdk.KillTerminalResponse, error) {
	return acpsdk.KillTerminalResponse{}, nil
}

func (m *mockConn) ReleaseTerminal(_ context.Context, _ acpsdk.ReleaseTerminalRequest) (acpsdk.ReleaseTerminalResponse, error) {
	return acpsdk.ReleaseTerminalResponse{}, nil
}

func (m *mockConn) TerminalOutput(_ context.Context, _ acpsdk.TerminalOutputRequest) (acpsdk.TerminalOutputResponse, error) {
	resp := acpsdk.TerminalOutputResponse{Output: m.terminalOutput}
	if m.terminalExit != nil {
		resp.ExitStatus = &acpsdk.TerminalExitStatus{ExitCode: m.terminalExit}
	}
	return resp, nil
}

func (m *mockConn) WaitForTerminalExit(_ context.Context, _ acpsdk.WaitForTerminalExitRequest) (acpsdk.WaitForTerminalExitResponse, error) {
	if m.waitError != nil {
		return acpsdk.WaitForTerminalExitResponse{}, m.waitError
	}
	resp := acpsdk.WaitForTerminalExitResponse{}
	if m.terminalExit != nil {
		resp.ExitCode = m.terminalExit
	}
	return resp, nil
}

func (m *mockConn) ReadTextFile(_ context.Context, params acpsdk.ReadTextFileRequest) (acpsdk.ReadTextFileResponse, error) {
	return acpsdk.ReadTextFileResponse{Content: ""}, nil
}

func (m *mockConn) CreateElicitation(_ context.Context, params acpsdk.CreateElicitationRequest) (acpsdk.CreateElicitationResponse, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.elicitations = append(m.elicitations, params)
	if m.elicitResponse != nil {
		return *m.elicitResponse, nil
	}
	return acpsdk.CreateElicitationResponse{Decline: &acpsdk.CreateElicitationDecline{Action: "decline"}}, nil
}

func (m *mockConn) RequestPermission(_ context.Context, params acpsdk.RequestPermissionRequest) (acpsdk.RequestPermissionResponse, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.permissions = append(m.permissions, params)
	if m.permissionOption == "" {
		return acpsdk.RequestPermissionResponse{Outcome: acpsdk.RequestPermissionOutcome{Cancelled: &acpsdk.RequestPermissionOutcomeCancelled{}}}, nil
	}
	return acpsdk.RequestPermissionResponse{Outcome: acpsdk.RequestPermissionOutcome{
		Selected: &acpsdk.RequestPermissionOutcomeSelected{OptionId: m.permissionOption},
	}}, nil
}

func (m *mockConn) WriteTextFile(_ context.Context, params acpsdk.WriteTextFileRequest) (acpsdk.WriteTextFileResponse, error) {
	return acpsdk.WriteTextFileResponse{}, nil
}

func (m *mockConn) getUpdates() []acpsdk.SessionNotification {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]acpsdk.SessionNotification, len(m.updates))
	copy(out, m.updates)
	return out
}
