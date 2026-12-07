package mcp

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
}

func TestGlobalAuth_LayeredAndApplied(t *testing.T) {
	agentDir := t.TempDir()
	t.Setenv("FIR_AGENT_DIR", agentDir)
	project := t.TempDir()
	writeFile(t, filepath.Join(agentDir, "mcp.json"), `{
		"auth": {"dropEndpoint": "https://user.example/drop/", "autoRelogin": true},
		"mcpServers": {
			"plain": {"transport": "streamable", "url": "https://a.example/mcp"},
			"own":   {"transport": "streamable", "url": "https://b.example/mcp", "auth": {"dropEndpoint": "https://own.example/d/"}},
			"pat":   {"transport": "streamable", "url": "https://c.example/mcp", "auth": {"token": "x"}},
			"local": {"command": "x"}
		}}`)
	writeFile(t, filepath.Join(agentDir, "mcp.d", "10.json"), `{"auth": {"autoRelogin": false}}`)
	writeFile(t, filepath.Join(project, ".fir", "mcp.json"), `{"auth": {"dropEndpoint": "https://proj.example/drop/"}}`)

	cfg, err := LoadDefaultConfigs(project)
	require.NoError(t, err)
	require.Equal(t, "https://proj.example/drop/", cfg.Auth.DropEndpoint)
	require.False(t, *cfg.Auth.AutoRelogin)

	plain := cfg.MCPServers["plain"].Auth
	require.Equal(t, "https://proj.example/drop/", plain.DropEndpoint)
	require.False(t, *plain.AutoRelogin)
	require.Equal(t, "https://own.example/d/", cfg.MCPServers["own"].Auth.DropEndpoint, "per-server value wins")
	require.Empty(t, cfg.MCPServers["pat"].Auth.DropEndpoint, "bearer servers untouched")
	require.Nil(t, cfg.MCPServers["local"].Auth, "stdio servers untouched")
	require.NoError(t, plain.Validate())

	// Injected servers merged later still get the defaults; idempotent.
	merged := MergeConfigs(cfg, &ConfigFile{MCPServers: map[string]ServerConfig{
		"acp": {Transport: "sse", URL: "https://d.example/mcp"},
	}})
	require.Equal(t, "https://proj.example/drop/", merged.MCPServers["acp"].Auth.DropEndpoint)
	require.Equal(t, merged.MCPServers["plain"], MergeConfigs(merged, &ConfigFile{}).MCPServers["plain"])
}

func TestGlobalAuth_MergeEdgeCases(t *testing.T) {
	require.Nil(t, mergeGlobalAuth(nil, nil))
	on := true
	g := mergeGlobalAuth(&GlobalAuthConfig{AutoRelogin: &on}, nil)
	require.True(t, *g.AutoRelogin)
	cfg := &ConfigFile{Auth: &GlobalAuthConfig{}, MCPServers: map[string]ServerConfig{"a": {Transport: "sse", URL: "https://a/"}}}
	applyGlobalAuth(cfg)
	require.Nil(t, cfg.MCPServers["a"].Auth, "an empty global block changes nothing")
}

func TestAuthConfig_ValidateDropAndRelogin(t *testing.T) {
	off := false
	require.ErrorContains(t, (&AuthConfig{DropEndpoint: "http://a.example/d/"}).Validate(), "auth.dropEndpoint")
	require.ErrorContains(t, (&AuthConfig{Token: "x", AutoRelogin: &off}).Validate(), "not used in mode")
	require.ErrorContains(t, (&AuthConfig{Mode: AuthModeNone, DropEndpoint: "https://a/d/"}).Validate(), "not used in mode")
	require.NoError(t, (&AuthConfig{Mode: AuthModeOAuth, DropEndpoint: "https://a.example/d/", AutoRelogin: &off}).Validate())
}

func TestRenderHealthSection_PendingLogin(t *testing.T) {
	out := RenderHealthSection([]ServerHealth{{Name: "s", State: StateTokenExpired, Fix: "/mcp login s", LoginURL: "https://x/a"}})
	require.Contains(t, out, "automatic login waiting: ask the user to open https://x/a")
	require.NotContains(t, out, "enter code")
}
