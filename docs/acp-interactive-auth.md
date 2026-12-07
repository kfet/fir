# Interactive authentication over ACP

A chat relay (zulip-acp, poe-acp-relay — anything built on acp-kit) talks to
fir over ACP on behalf of a user whose browser is usually **not** on the
agent host. An OAuth redirect to `127.0.0.1` on the agent host never reaches
fir, so the user has to paste the landing URL back through chat. The
`authenticate` method carries that round trip as a two-call protocol, opted
into with `_meta.auth.interactive`.

Two families of method ids use it:

| methodId | Logs in to | Advertised in `initialize.authMethods` | Needs `sessionId` |
|----------|------------|-----------------------------------------|-------------------|
| `oauth-<provider>` | a model provider (`!login`) | yes | no |
| `mcp:<server>` | a remote MCP server from the MCP config (`!mcp login`) | **no** — dynamic | **yes** |

Code: `pkg/modes/acp/auth_interactive.go` (shared machinery, provider flow),
`pkg/modes/acp/auth_mcp.go` (MCP flow).

## Wire format

```
Call 1 request:  authenticate { methodId, _meta: { auth: { interactive: true, sessionId? } } }
Call 1 response: { _meta: { auth: { state: "needs_redirect", id, url, short_url?, instructions? } } }
             or  { _meta: { auth: { state: "ok", id } } }     already authorised / finished without a URL
             or  JSON-RPC error                               login failed before producing a URL

Call 2 request:  authenticate { methodId, _meta: { auth: { interactive: true, id, redirect: "<landing URL or bare code>" } } }
Call 2 response: { _meta: { auth: { state: "ok", id } } } or JSON-RPC error

Cancel:          authenticate { methodId, _meta: { auth: { interactive: true, id, cancel: true } } }
                 → { _meta: { auth: { state: "cancelled", id } } }

Wait:            authenticate { methodId, _meta: { auth: { interactive: true, id, wait: true } } }
                 → blocks until the flow ends by ANY source (call 2, loopback
                   callback, device-code poll, cancel, timeout), then
                   { _meta: { auth: { state: "ok" | "cancelled", id } } } or JSON-RPC error

Classify:        call 2 plus classify: true — fir decides whether `redirect` is a paste:
                 → { _meta: { auth: { state: "not_a_paste", id } } }    not a paste; login stays pending
                 → { _meta: { auth: { state: "unknown_login", id } } }  id unknown or finished
                 → otherwise as call 2 (ok or JSON-RPC error)
```

- Capability: fir announces both extensions at `initialize` as
  `agentCapabilities._meta.auth = { wait: true, classify: true }`. Clients
  must not send `wait` or `classify` to an agent that does not announce them.
- Classify lets a relay send every chat message to fir while a login is
  pending. A paste is a redirect URL, `code#state` or `code=…&state=…` whose
  state matches the auth URL's `state` (when it has one), or a bare code that
  fits the provider's format (Google: `4/…`; others: a long token of URL-safe
  characters mixing letters and digits). Text with spaces is never a paste.
  On `not_a_paste` or `unknown_login` the relay forwards the message to the
  agent as chat; on any state it does not recognise it should do the same.
  A paste that passes classification but fails token exchange still ends the
  login with an error.

- Wait lets a client learn that a login finished out of band (device code,
  browser on the agent host) so it can stop treating the next chat message as
  a paste. It neither feeds nor cancels the flow; dropping the wait request
  only stops waiting. Unknown `id` → "no pending interactive login". Any
  number of waits may run alongside call 2. A fir without wait support treats
  the request as a new call 1 and answers `needs_redirect` with a fresh `id`:
  clients should cancel that id and fall back to paste-only behaviour.

- `id` is an opaque per-flow handle returned by call 1. Several flows for the
  same method may run at once. Call 2 and cancel must send the same `methodId`
  as call 1; a call 2 with an `id` from another method is rejected as "no
  pending interactive login", and such a cancel is a no-op.
- A parked flow times out after 16 minutes. Call 2 after that, or for an
  unknown `id`, fails with "no pending interactive login" — the relay should
  tell the user to start over.
- If the caller drops call 1 before a URL is produced, or call 2 before the
  login finishes, the flow is cancelled.

## `mcp:<server>` specifics

- `<server>` is the MCP server name as it appears in the session's MCP config.
- `_meta.auth.sessionId` (the ACP session id) is **required** on call 1: the
  MCP manager is per session. Missing → error; unknown session → error
  ("session not found"). An idle-reaped session is re-hydrated first.
- Only the interactive protocol is accepted; a call without
  `_meta.auth.interactive`, `redirect` or `cancel` is an error.
- Errors on call 1 come straight from the login: server not configured, a
  stdio server, `auth.mode` `none`/`bearer`, discovery failure, …
- The loopback callback listener stays up while fir waits for call 2, so a
  browser that *is* on the agent host still completes the flow on its own;
  whichever of loopback hit and pasted URL arrives first wins. The `state` in a
  pasted URL is validated; a bare code carries no state. A bare code (just the
  `code=` value, surrounding whitespace ignored) is accepted — relays may pass
  whatever the user pasted verbatim.
- When an OAuth code drop-box is configured or advertised
  (`auth.dropEndpoint` / `oauth_drop_endpoint`, see [mcp.md](mcp.md#oauth-code-drop-box)),
  the redirect goes there instead of to loopback and fir polls for the code, so
  the login completes as soon as the user approves on any device — call 2 never
  arrives. The instructions on call 1 say so. Paste still works.
- When the authorization server supports the device flow (RFC 8628) and no
  drop-box is available, call 1 carries the verification link and the
  instructions carry the user code; fir polls, and call 2 never arrives.
- When the stored credential has a refresh token that still works, call 1
  answers `ok` at once with no URL.
- On success the server is reconnected and its tools are pushed into the
  session — no `/mcp reload` needed. A credential minted out-of-band
  (`fir mcp login <server>` on the agent host) is also picked up by running
  sessions within ~5s, or at once on a tool call to that server.
- The method ids are dynamic, so clients must not reject an `mcp:*` method for
  being absent from `initialize.authMethods`.

## Legacy `/mcp login` over ACP

Typing `/mcp login <server>` as a prompt still works over ACP, but it has no
paste-back channel: it posts the URL and waits for the loopback redirect,
which has to land on the agent host. Its message says so and points at the
relay's interactive flow (`!mcp login <server>`), which uses `mcp:<server>`.
