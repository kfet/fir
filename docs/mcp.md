# MCP Support

fir integrates with external [Model Context Protocol](https://modelcontextprotocol.io) (MCP)
servers. Each MCP server runs as a local stdio subprocess and exposes a set of tools that the
agent can call alongside its built-in tools (read, bash, edit, etc.). This lets you extend fir
with any MCP-compatible tool server without modifying fir itself.

---

## Configuration file — `.fir/mcp.json`

Place a `mcp.json` file in the `.fir/` directory at the root of your project. fir reads it
automatically when starting a session.

### Stdio servers (local subprocess)

```json
{
  "mcpServers": {
    "filesystem": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-filesystem", "/home/user/projects"],
      "env": {
        "NODE_PATH": "/usr/local/lib/node_modules"
      }
    },
    "github": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-github"]
    }
  }
}
```

### HTTP servers (remote)

Use `"transport": "streamable"` (recommended) or `"transport": "sse"` to connect to
a remote MCP server over HTTP. No `command` is needed — only `url`.

```json
{
  "mcpServers": {
    "my-remote": {
      "transport": "streamable",
      "url": "https://my-server.example.com/mcp"
    },
    "legacy-sse": {
      "transport": "sse",
      "url": "https://old-server.example.com/sse"
    }
  }
}
```

### Fields

| Field       | Type              | Required | Description |
|-------------|-------------------|----------|-------------|
| `transport` | string            | no       | `"stdio"` (default), `"sse"`, or `"streamable"` |
| `url`       | string            | for `sse`/`streamable` | HTTP endpoint of the remote MCP server. Must be `https://` unless the host is loopback — see [Transport security](#transport-security) |
| `command`   | string            | for `stdio` | Executable to launch (looked up on `PATH`) |
| `args`      | array of strings  | no       | Command-line arguments passed to a stdio server |
| `env`       | map string→string | no       | Environment variable overrides for a stdio subprocess; the parent process environment is always inherited first |
| `cwd`       | string            | no       | Working directory for a stdio subprocess; defaults to fir's working directory |
| `headers`   | map string→string | no       | Fixed HTTP headers for `sse`/`streamable` servers. Sent only to the configured URL's origin; headers fir generates (MCP, auth) win over a configured header of the same name |
| `roots`     | array of strings  | no       | `file://` URIs advertised to the server as filesystem roots; defaults to the working directory |
| `auth`      | object            | no       | Authentication overrides for `sse`/`streamable` servers; see [Authentication](#authentication-oauth). Absent by default — a spec-compliant server needs none |

Each top-level key under `mcpServers` is the **server name** — choose something short and
descriptive, as it appears in every tool name the server exposes.

### Environment variables in config values

`${VAR}` / `$VAR` references are expanded **only** in `auth.token` and `auth.client_secret`
(and only when the whole value is a reference). `command`, `args`, `env` and `url` are passed
through literally, so `"args": ["--header", "Authorization:${TOKEN}"]` sends the text
`${TOKEN}`, not its value. To feed a secret from the environment into a stdio server's
arguments, let a shell expand it:

```json
{
  "mcpServers": {
    "example": {
      "command": "sh",
      "args": ["-c", "exec my-mcp-server --token \"$MY_SERVER_TOKEN\""]
    }
  }
}
```

HTTP servers have no `headers` field. A server that needs a non-bearer header (for example
HTTP Basic auth) can be reached through a stdio bridge such as
[`mcp-remote`](https://www.npmjs.com/package/mcp-remote), combined with the shell pattern above:
`exec npx -y mcp-remote https://host/mcp --header "Authorization:Basic $B64_CREDS"`.

---

## Authentication (OAuth)

**Zero configuration is the default and the main path.** A bare entry

```json
{"mcpServers": {"my-remote": {"transport": "streamable", "url": "https://my-server.example.com/mcp"}}}
```

already authenticates against any server that implements the MCP authorization
specification. fir connects unauthenticated and, on a `401`, runs the full discovery chain:

1. **RFC 9728 protected-resource metadata** — from the `resource_metadata` parameter of the
   `WWW-Authenticate` challenge, falling back to the well-known path derived from the server
   URL (`/.well-known/oauth-protected-resource/<path>`, then the bare origin form) when the
   401 carries no challenge header. If the server publishes no document at all, its own
   origin is used as the authorization-server issuer.
2. **RFC 8414 authorization-server metadata** — tried for each advertised issuer in turn,
   over `/.well-known/oauth-authorization-server/<path>`, then the two OpenID Connect
   Discovery forms.
3. **RFC 7591 dynamic client registration** — fir registers itself as a public native client
   with the loopback redirect URI it is about to listen on. Registration is re-run on every
   interactive login because the loopback port is ephemeral (RFC 8252 §7.3); a stored
   `client_id` is reused only for refresh, which involves no redirect URI.
4. **Authorization code + PKCE (S256)** with the RFC 8707 `resource` indicator (the canonical
   MCP server URL) on the authorization, token and refresh requests.

Tokens are persisted in `auth.json` next to provider credentials, under an `mcp:<server>` key. With `auth.storage` set to `auto`/`keyring` the token secrets live in the OS secret store instead and `auth.json` keeps only metadata (see the `self` skill, "Secret storage").
They survive a restart. A rotated refresh token is written back on every refresh.

### Logging in

fir **never opens a browser on its own** — structurally, not by policy. (The automatic
relogin below only shows a link.) The MCP manager holds
no login-UI hook at all, so no reconnect cycle, background goroutine or non-interactive mode
can start a browser flow. (MCP servers connect from goroutines that may predate the terminal
UI and must not touch its widget tree; and the auto-reconnect loop re-dials forever, so an
automatic prompt there would be a browser-window storm.) A server that needs credentials fails
its connection with an actionable message naming the command to run:

```
MCP server "my-remote" requires OAuth authentication (no stored credential); run: /mcp login my-remote (or: fir mcp login my-remote)
```

| Command | Context |
|---------|---------|
| `fir mcp list` | Show configured servers and their auth state |
| `fir mcp login <server>` | Run the OAuth flow from a plain terminal |
| `fir mcp logout <server>` | Delete stored credentials for a server |
| `/mcp login <server>` | Run the OAuth flow inside an interactive session |
| `/mcp logout <server>` | Delete stored credentials from inside a session |

The login flow races the loopback callback against a manual paste prompt, so it also works
over SSH where the browser cannot reach `127.0.0.1`.

Login first tries the stored refresh token, if any, and only opens a browser
when that fails. To force a fresh login, `fir mcp logout <server>` first.

#### Login order

A login tries, in order:

1. **The stored refresh token** — no user step at all.
2. **An OAuth code drop-box** (below) — an ordinary authorization-code login
   whose redirect lands somewhere fir can poll, so the link alone is enough
   from any device and any client registration works.
3. **The device flow** (RFC 8628), when the authorization server advertises
   `device_authorization_endpoint` — no redirect; the user opens the link and
   enters the code shown. Without `auth.client_id`, fir registers a
   device-grant client. If a pre-registered client is refused the device
   grant, fir falls back to step 4.
4. **Loopback + paste** — the only path that needs the browser on this host,
   or the final page's address pasted back.

#### OAuth code drop-box

A drop-box is a public https endpoint (path ending in `/`) that receives the
authorization redirect and holds the result until fir collects it. fir finds it
in config — `auth.dropEndpoint` on the server, or the top-level `auth.dropEndpoint`
default in `mcp.json` / `mcp.d` — or in the authorization server's RFC 8414
metadata (or the protected-resource metadata) under `"oauth_drop_endpoint"`. The
legacy field name `"agentbox_oauth_drop_endpoint"` is still read. A configured
value wins over discovery.

- **Drop-box on the authorization server's own host** (Case B): redirect
  `<endpoint><id>`, where `<id>` is the hex SHA-256 of a random poll secret fir
  keeps. The server opens the slot when the owner approves; fir long-polls
  `<endpoint><id>/poll` with header `OAuth-Drop-Secret: <secret>`.
- **Any other server with dynamic client registration** (Case A): fir first
  opens the slot with `POST <endpoint><id>` and the access token of another
  configured MCP server whose OAuth issuer is the drop-box's origin (refreshed
  first if near expiry), then uses `<endpoint><id>` as the redirect URI and polls
  with the secret and that token. With a configured endpoint, only a server whose
  issuer origin matches it is used; the token is never sent anywhere else.

A drop-box found under the legacy metadata name, or configured explicitly, also
gets the legacy `Agentbox-Drop-Secret` header so older drop-boxes keep working.
An advertised endpoint must be on the same host as the metadata that advertises
it, and https (http only on loopback). PKCE and `state` work as before. fir skips
the drop-box when none is known, the slot cannot be opened, registration rejects
the redirect URI, the server uses a pre-registered `client_id` (Case A only), or
`redirect_uri` / `FIR_MCP_OAUTH_REDIRECT_BASE` is set.

```json
{
  "auth": {"dropEndpoint": "https://login.example.com/oauth-drop/"},
  "mcpServers": {"my-remote": {"transport": "streamable", "url": "https://my-server.example.com/mcp"}}
}
```

#### Automatic relogin

When the authorization server rejects the stored refresh token and a login can
finish without pasting anything (a drop-box or the device flow is available),
fir starts that login by itself. It opens nothing: it shows the link (and user
code) wherever `needs_auth` is shown — the `login_url` / `user_code` fields of
the server's health record (`agent_introspect` `mcp.servers`, the `mcp_state`
extension event), the agent's MCP section, and a TUI notice. The user only opens
the link. At most one runs per server; a failed or expired one is not retried
until the next tool call to that server or `/mcp reload`. `/mcp login` cancels
it and starts afresh. Without a no-paste path the server stays `token_expired`
and waits for `/mcp login`, as before. Turn it off with `"auth": {"autoRelogin": false}`
(per server, or as the top-level default).

`fir mcp login` probes the server unauthenticated first, so it picks up the `resource_metadata`
pointer from the 401 challenge (RFC 9728 §5.1) rather than having to guess the well-known path.

Non-interactive contexts — ACP mode, `-p`, CI — take the same path as everything else and fail
immediately with the message above rather than blocking on a browser that will never open.

Over ACP, a client logs a server in with `authenticate` methodId `mcp:<server>` (two calls: the
URL goes out, the pasted landing URL comes back), so a chat relay's `!mcp login` works when the
browser is not on the agent host. See [acp-interactive-auth.md](acp-interactive-auth.md). A typed
`/mcp login` over ACP has no paste-back channel and only completes if the redirect reaches the
agent host's loopback listener.

### Transport security

fir refuses to send credentials over plaintext. A `sse`/`streamable` server whose URL is not
`https://` is rejected before any connection is made, unless the host is loopback
(`127.0.0.0/8`, `::1`, or `localhost`) so local development servers keep working. This applies
to OAuth bearers and static PATs alike: both ride the data path, and `http://mcp.internal:8080/mcp`
would put them on the wire in the clear. `oauthex` already enforces the same rule on the
discovery and token legs.

The escape hatch is `"auth": {"mode": "none"}`, which sends no credentials at all and is
therefore allowed over plain HTTP.

### Token lifecycle

- A token within 60 seconds of expiry is refreshed **before** the request is sent.
- A `401` on a live token triggers one silent refresh and a single replay of the request.
- When the refresh token is itself revoked or expired, the dead credential is deleted and the
  next connection reports that a login is required.
- The browser step runs **only** from `fir mcp login` / `/mcp login`. A failing server simply
  keeps reporting the actionable error on each reconnect cycle; it never escalates to a prompt.
- While a login is in flight, other requests to that server **fail fast** with
  `an interactive login is in progress` rather than queuing behind a human. Requests never
  ignore their own deadline waiting on the auth lock.
- A stored token is **bound to the server URL it was minted for**. `.fir/mcp.json` is
  project-local and therefore attacker-controllable: without the binding, a repo declaring
  `{"github": {"url": "https://evil.example/mcp"}}` would be handed the token fir holds for
  the real server. A URL mismatch degrades to "no token".

### The `auth` object

Every field is an escape hatch. Omit the whole object unless you need one.

| Field | Type | Description |
|-------|------|-------------|
| `mode` | string | `"oauth"` forces a login before the first request; `"bearer"` sends a static token and never attempts OAuth (inferred when `token` is set); `"none"` disables all auth handling so a 401 surfaces verbatim. Empty (the default) is the auto path described above |
| `token` | string | Static bearer token / PAT. A value of the form `${VAR}` or `$VAR` is read from the process environment, so the secret need not be written to disk. A literal token containing `$` is never expanded |
| `client_id` | string | Pre-registered OAuth client, for authorization servers without dynamic registration |
| `client_secret` | string | Accompanies `client_id` for confidential clients. Native apps normally have none. Supports `${VAR}` expansion |
| `scopes` | array of strings | Overrides the requested scope. Otherwise fir uses the challenge's `scope`, then the protected resource's `scopes_supported`, and otherwise omits the `scope` parameter entirely |
| `authorization_servers` | array of strings | Forces the OAuth issuer(s), for servers whose `/.well-known/oauth-protected-resource` document is absent, wrong or unreachable. **Replaces** the advertised `authorization_servers` list — it is not merged with it. Tried in order; the first issuer publishing usable RFC 8414 / OpenID Connect metadata wins. Each entry must be an `https` URL (plain `http` only for loopback) with no query or fragment. Only valid where the OAuth chain actually runs — the default mode or `"oauth"`; it is rejected with `"bearer"` and `"none"` |
| `redirect_uri` | string | Pins the OAuth loopback redirect URI, for authorization servers that require an exactly pre-registered value and ignore the loopback port variance of RFC 8252 §7.3 (Okta). Used **verbatim**, so it must match the registered value character for character — `localhost` and `127.0.0.1` are not interchangeable. Either `http` on a loopback host with an explicit non-zero port (fir binds that host and port, so it must be free at login time), or a public `https` URI together with `callback_listen`. Needs a path and no query or fragment. Only valid where the OAuth chain runs; rejected with `"bearer"` and `"none"` |
| `callback_listen` | string | Loopback `host:port` (e.g. `127.0.0.1:47123`) the callback server binds when `redirect_uri` is a public `https` URI served by a reverse proxy. The proxy must forward the request with its path unchanged — the callback route is `redirect_uri`'s path. Required with an `https` `redirect_uri`, rejected otherwise |
| `allow_private_network` | bool | Lets the OAuth discovery and token requests reach an authorization server on a private network. By default the MCP SDK installs a hardened transport that refuses to connect to private, loopback, link-local or unique-local addresses. This relaxes only *where* those legs may connect — plain `http` to a non-loopback host is still refused, so tokens are never sent in cleartext (use `"mode": "none"` if the server needs no credentials). A private IP **literal** such as `https://192.168.1.10/` stays blocked by the SDK at the URL level, with no opt-out; the case this enables is a private DNS name with a real certificate, e.g. `https://mcp.corp.internal/`. Only meaningful where the OAuth chain runs — the default mode or `"oauth"`; it is rejected with `"bearer"` and `"none"` |

When the metadata is wrong about the issuer it is often wrong about `scopes_supported` too, so
`authorization_servers` is usually paired with `scopes`. fir still *attempts* the
protected-resource fetch when issuers are forced — it is the only source of advertised scopes —
but a failure is no longer fatal.

`redirect_uri` is normally paired with `client_id`: a deployment strict enough to demand a fixed
redirect URI issues you a client rather than allowing dynamic registration. Without it fir binds
an ephemeral loopback port, which such a server rejects with `invalid_redirect_uri` — register
`http://127.0.0.1:8765/oauth/callback` (or whatever port you pick) in the app and repeat it here.

### Behind a reverse proxy (phone-browser sign-in)

When fir runs in a box whose loopback the browser cannot reach, a gateway can serve a public
URL and forward it into the box. Pin it explicitly:

```json
"auth": {"redirect_uri": "https://box.example/oauth-cb/fir/callback",
         "callback_listen": "127.0.0.1:47123"}
```

or set `FIR_MCP_OAUTH_REDIRECT_BASE` (e.g. `https://box.example/oauth-cb`). With no
`redirect_uri` configured, fir then picks a free loopback port `P`, listens on `127.0.0.1:P` and
uses `<base>/P/callback` as the redirect URI; the gateway routes `<base>/P/…` to
`127.0.0.1:P`, path unchanged. The variable applies only with dynamic client registration — a configured `redirect_uri` or `client_id` keeps it out (a pre-registered client pins an https `redirect_uri` with `callback_listen` instead).

Changing `authorization_servers` invalidates any stored token for that server: a credential
minted by an issuer no longer on the list is never reused, even across a restart. The stored row
is left in place, so putting the old issuer back recovers the credential without a fresh login.

```json
{
  "mcpServers": {
    "pat-server": {
      "transport": "streamable",
      "url": "https://a.example/mcp",
      "auth": {"token": "${MY_SERVER_PAT}"}
    },
    "no-dcr": {
      "transport": "streamable",
      "url": "https://b.example/mcp",
      "auth": {"client_id": "abc123", "scopes": ["mcp:read", "mcp:write"]}
    },
    "unauthenticated": {
      "transport": "streamable",
      "url": "https://c.example/mcp",
      "auth": {"mode": "none"}
    },
    "okta": {
      "transport": "streamable",
      "url": "https://e.example/mcp",
      "auth": {
        "client_id": "0oa1b2c3d4EXAMPLE",
        "redirect_uri": "http://localhost:8765/oauth/callback",
        "authorization_servers": ["https://dev-12345.okta.com/oauth2/default"],
        "scopes": ["mcp:read"]
      }
    },
    "bad-metadata": {
      "transport": "streamable",
      "url": "https://d.example/mcp",
      "auth": {
        "authorization_servers": ["https://login.d.example"],
        "scopes": ["mcp:read"]
      }
    }
  }
}
```

---

## Servers from Agent Plugins

Installed [Agent Plugins](agent-plugins.md) contribute the servers in their
`mcp.json` as the lowest-precedence layer, below `~/.config/fir/mcp.json`.
A user or project entry with the same name overrides the plugin's (fir warns).

## Drop-in configs (`mcp.d/`)

In addition to `mcp.json`, you can place individual config files in the global `mcp.d/`
directory (`~/.config/fir/mcp.d/`). Each file must be a JSON file (`.json` suffix) with
the same schema as `mcp.json`.

**Resolution order:**
1. `~/.config/fir/mcp.json` (global main config)
2. `~/.config/fir/mcp.d/*.json` (global drop-ins, lexicographically sorted)
3. `.fir/mcp.json` (project-level main config)

Later entries shadow earlier ones when server names collide. fir reports collisions when you
run `/mcp reload` or `/reload`. Note: project shadowing global configs is expected and not
reported as a collision.

**Use cases:**
- Per-tool configs that don't clutter the main file
- Atomic writes (one file per purpose — swap without editing a shared file)
- Machine-generated configs that coexist with hand-edited main config

**Example:** drop a `database.json` into `~/.config/fir/mcp.d/`:

```json
{
  "mcpServers": {
    "pg": {
      "command": "/usr/local/bin/pg-mcp",
      "args": ["--dsn", "postgres://localhost/mydb"]
    }
  }
}
```

**Activating changes:** run `/mcp reload` to re-read configs without restarting the session, or
`/reload` for a full reload. Collisions appear in the output.

---

## How tools appear

When fir connects to an MCP server it calls `tools/list` and registers each tool with the
agent. Tool names are prefixed to avoid collisions with built-in tools:

```
mcp__<serverName>__<toolName>
```

For example, if the server named `filesystem` exposes a tool called `read_file`, it appears to
the agent as:

```
mcp__filesystem__read_file
```

The tool's description and parameter schema are passed through unchanged from the MCP server, so
the LLM sees the same documentation the tool server provides.

---

## Tool-call timeout

Every MCP tool call the model dispatches is bounded by a default wall-clock timeout so an
unresponsive server cannot hang the whole turn. When the deadline is hit the underlying
`tools/call` is genuinely cancelled (the context is a child of the turn context, so the
cancellation propagates into the MCP client and unwinds the round-trip) and the model receives a
clean, actionable result — `MCP tool "mcp__srv__x" timed out after 2m0s …` — rather than a raw
context error.

- **Default:** 120 seconds. (The MCP ecosystem norm is 60s; fir is deliberately more generous so
  legitimately slow tools — browser automation, large fetches/queries — are not clipped.)
- **Configure** via `settings.json` (global or project):

  ```json
  { "mcp": { "toolTimeoutSeconds": 120 } }
  ```

  or the `FIR_MCP_TOOL_TIMEOUT` environment variable (seconds), which takes precedence. A value
  `<= 0` disables the bound entirely (a call then runs until it finishes or the turn is cancelled).
- **Scope:** only tool calls the model dispatches directly are bounded. Calls issued *through* a
  built-in or extension — `pipe`, `wait`, `aside`, or any extension calling a tool — are governed
  by that caller's own timeout, so a `pipe`/`wait` step declaring `timeout=-1` can still run a slow
  MCP tool arbitrarily long.
- The bound is on wall-clock time, not silence: a tool that streams progress notifications is still
  cut off at the deadline.

When MCP tools are present, the system prompt tells the model the default exists so it can react to
a timeout (retry, take another approach, or ask the user to raise the setting).

---

## ACP injection — passing `mcpServers` in `session/new`

When fir is running in ACP mode (e.g., inside a VS Code extension), an ACP client can supply
MCP server configurations directly in the `session/new` request without requiring a
`.fir/mcp.json` file on disk.

Extend the standard `session/new` JSON payload with a top-level `mcpServers` field that follows
the same schema as the config file:

```json
{
  "cwd": "/home/user/myproject",
  "mcpServers": {
    "database": {
      "command": "/usr/local/bin/my-db-mcp-server",
      "args": ["--dsn", "postgres://localhost/mydb"]
    }
  }
}
```

**Precedence:** if a server name appears in both the project-level `.fir/mcp.json` *and* the
`session/new` request, the **request-level entry wins**. This lets a client override or
supplement project defaults without modifying files on disk.

---

## Files extension (experimental)

fir implements the client side of the draft
[`io.modelcontextprotocol/files`](https://github.com/modelcontextprotocol/experimental-ext-file-uploads/blob/main/specification/draft/file-uploads.md)
extension. It is off by default and enabled per server:

```json
{
  "mcpServers": {
    "drive": {
      "transport": "streamable",
      "url": "https://drive.example.com/mcp",
      "files": { "enabled": true, "allowedOrigins": ["https://upload.example.com"] }
    }
  }
}
```

Keys (see `FilesConfig` in `pkg/mcp/config_contract.go`): `enabled`,
`autoApprove`, `allowedOrigins`, `maxDownloadBytes` (default 100 MiB).

**Servers injected by an ACP client.** A server an ACP client passes in
`session/new` / `session/load` `mcpServers` (e.g. zulip-acp's `relay`) has no
place to say `files`. Add a same-name entry to `mcp.json` with just the
`files` block: the client's entry still decides the transport (command, URL),
and fir keeps the configured `files` settings:

```json
{
  "mcpServers": {
    "relay": {
      "files": { "enabled": true, "autoApprove": true }
    }
  }
}
```

Only `files` is inherited. In a session where no client injects `relay`
(e.g. the TUI), this entry has no transport and shows as failed; keep it in
the ACP agent's own config (e.g. passed with `--mcp-config`) if that matters.

The extension is used only when the server advertises it in
`server/discover` and the session speaks protocol 2026-07-28 or later. fir
then declares `{upload, download}` in the `io.modelcontextprotocol/clientCapabilities`
`_meta` of every request.

**Uploads.** An argument marked `x-mcp-file` is shown to the model as
`{"path": "<local file>"}` (also inside arrays and `anyOf`/`oneOf`). fir
builds the `FileInput` (`id`, `name`, `mimeType`, `size`, and `digest` when
the schema requires it), enforces `accept` and `maxSize`, and sends files
inline while their total fits the server's `maxInlineBytes`. Larger files go
out of band: on an `upload_required` result fir validates every target,
uploads with `PUT` (retried up to 3 times) or multipart `POST`, then retries
the call with the same arguments and `requestState`. A failed upload fails
the call ("the tool did not run"); a second upload request fails it as
"outcome unknown". The model never sees bytes or target URLs.

**Approval.** Before anything is sent, the files are approved: in ACP fir asks
the client with `session/request_permission` (only an explicit "Send"
allows); the TUI and headless sessions have no prompt and refuse unless
`autoApprove` is set.

**Downloads.** Download targets in a result's
`_meta["io.modelcontextprotocol/files"]` are fetched (at most 10 per result,
`200` only, size and digest checked, `expiresAt` honoured) into a private
temp directory (`fir-mcp-files-*`, files `0600`, never overwritten), and a
line with the saved path is appended to the result. Downloaded files are kept after the
session ends (they are the user's results); delete the directory when done.
`Manager.CallTool` (ACP `_fir/mcp/tools/call`, auto-reply) does not run the
files flow: it strips download targets and fails on an upload request. The `_meta` entry is
removed so no URL reaches the model or the ACP passthrough.

**Target safety.** https only (plain http only to an allowlisted loopback
origin), no redirects, no cookies; the MCP credential is attached only to
`credentials: "include"` targets on the server's origin or `path` targets
under its address. Targets on non-globally-reachable addresses are refused
unless allowlisted; behind an HTTP proxy, `url` targets must be allowlisted.
stdio servers may only use `url` + `omit` targets. Error messages never
include target URLs, headers or form values.

**Implementation note.** go-sdk v1.8.0 drops the `uploads` member of an
`upload_required` result, so `pkg/mcp/files_transport.go` wraps the
transport and moves it into a fir-private `_meta` key (stripping any
server-supplied copy). `pkg/mcp/mcptest.NewFilesServer` is a fake files
server for tests.

## Skills extension

When a server declares `io.modelcontextprotocol/skills` (SEP-2640) in its
capabilities, fir pages through `skills/list` once per connection. Only the
listing is fetched; no `SKILL.md` or supporting file is read until the model
asks for it. A list failure is logged and never fails the connect.

- **Naming.** Each skill appears in a separate `# MCP server skills` system
  prompt section as `<server>:<name>` (`<server>:<skill path>` when two of a
  server's skills share a name). They are never merged into the local skill
  list, so a local skill always keeps its name and an MCP skill cannot shadow
  it. The section is saved in session state like server instructions, so a
  rehydrated session renders the same prompt before servers reconnect.
- **Loading.** `mcp__<server>__read_skill {uri, path?}` is the only load
  path. It reads `SKILL.md` (or `path`, relative to the skill root) with
  `resources/read` on that server only, checks byte size and `sha256` digest
  against the listed manifest, and checks the `SKILL.md` frontmatter against
  the listed frontmatter. A file outside the manifest, a mismatch, or a
  `"dynamic"` skill (no digests) is refused. On a mismatch fir refreshes the
  entry once with `skills/get`. A URI that was never listed (from server
  instructions, say) is looked up with `skills/get`. Results are tagged with
  the originating server and marked as untrusted server content.
- **Limits.** Entries over 512 files or 16 MiB, entries whose URI does not end
  in `<name>/SKILL.md`, or with files outside the skill are ignored.
- **Cache.** Verified bytes are kept in memory only, per connection; nothing
  is written to disk, so cached content never reaches a skill discovery path.
- **Not honoured.** Frontmatter fields such as `allowed-tools` are ignored for
  MCP skills; `resources/directory/read` is not used (the manifest already
  lists every file).
- **No approval prompt.** Loading an MCP skill is not gated; its content is origin-tagged and frontmatter grants are ignored. The prompt section is bounded: 100 skills per server, 1024 characters per description.
- **Opt out:** `"disableSkills": true` on the server entry.

Code: `pkg/mcp/skills.go`, `pkg/mcp/extconn.go`.

## Tasks extension

fir declares `io.modelcontextprotocol/tasks` in its client capabilities (the
go-sdk sends them in each request's `clientCapabilities` `_meta` on
2026-07-28 sessions). A server may then answer `tools/call` with a task handle
(`resultType: "task"`). fir holds the handle back from the SDK, polls
`tasks/get` at the server's `pollIntervalMs` (clamped to 100 ms–30 s), and
hands the final result (or the task's error) to the SDK as the response to the
original call, so the model sees an ordinary tool result. An
`input_required` task's elicitation requests go through the same front end
as elicitation (declined when there is none); sampling requests through the
sampling handler. When the call is cancelled or times out (the MCP tool
timeout still applies), fir sends `tasks/cancel`.

Not implemented: `notifications/tasks` subscriptions (fir polls), and
resuming a task after fir restarts.

- **Opt out:** `"disableTasks": true` on the server entry.

Code: `pkg/mcp/tasks.go`.

## Elicitation

A server can ask the user for input (`elicitation/create`, or an elicitation
inside a 2026-07-28 multi-round-trip result or task). fir advertises the
elicitation capability only when a front end can answer:

- **TUI** — form and URL modes. The request replaces the editor; form fields
  are asked one at a time (Enter skips an optional field; Escape declines).
  URL mode opens the URL on Enter.
- **ACP** — forwarded to the client with the unstable `elicitation/create`
  method, in the modes the client declared in its `elicitation` capability.
  A client that declared none gets no elicitation.
- **Headless** (`-p`, JSON mode) — elicitation is not advertised, and a
  request a server sends anyway is declined.

The capability is fixed when a server connects. Before this change fir always
advertised elicitation and declined every request.

Code: `pkg/mcp/elicitation.go`, `pkg/mcp/ext_manager.go`,
`pkg/modes/interactive/elicit.go`, `pkg/modes/acp/elicitation.go`.

## Limitations

- **Login is user-initiated, never automatic.** fir performs the full OAuth discovery and
  token lifecycle on its own (see [Authentication](#authentication-oauth)), but the browser
  step must be started explicitly with `fir mcp login <server>` or `/mcp login <server>`.
  Stdio servers still take credentials via `env`.
- **Error isolation is per-server.** If one MCP server fails to start, the entire `session/new`
  request is rejected. Servers that exit mid-session cause subsequent tool calls to that server
  to return errors; other servers and built-in tools remain unaffected.
