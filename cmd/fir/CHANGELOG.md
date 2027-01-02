# Changelog

## [Unreleased]

## [1.92.0] - 2027-01-02

### Added
- `turn-collapse` folds finished turns automatically, on by default: when a run ends and the finished turns hold 15k tokens or more, the model decides whether a digest it writes can replace them. The old turns stay in the session file. Turn off with `{"auto": false}` in `turn-collapse.json` or `FIR_TURN_COLLAPSE=0`.
- Extensions: `ctx.branch_to(..., if_leaf=...)` fails when the conversation has moved on since the caller looked, so a new message is never dropped.

### Changed
- `turn-collapse`: the size hint after each turn is gone. The `collapse` tool stays opt-in with `{"enabled": true}`.
- Model catalog regenerated: 9 models with changed pricing/limits.

## [1.91.4] - 2027-01-01

### Changed
- Model catalog regenerated: added `amazon-bedrock/global.moonshotai.kimi-k3.2-flash`, `amazon-bedrock/us.moonshotai.kimi-k3.2-flash`, `opencode/crux-alpha-free` (+1 on aggregators); removed `github-copilot/grok-4.5`, `opencode-go/glm-5.3-fast`, `opencode-go/kimi-k3.1-pro-fast`, `opencode/glm-5.3-fast`, `opencode/kimi-k3.1-pro-fast` (+4 on aggregators); 68 models with changed pricing/limits, all on huggingface, openrouter and vercel-ai-gateway.

### Fixed
- `/reexec` and `/update` keep `/schedule` timers and other data that extensions save for the restart. Before, fir dropped it.
- Interactive mode: fir exits when its terminal closes during `/reexec` or `/update`. Before, the new process could stay alive without a terminal.
- Side queries on the session's own Anthropic model (`aside`, auto naming, quick replies) read the main conversation from the prompt cache. Before, each one paid to write the transcript to the cache again. The request now carries the same tools and context tags as the main turn; fir never runs a tool from a side query.
- `bash` tool and `!cmd`: an interactive shell in a command (`zsh -i`) no longer takes the terminal from fir and leaves it stopped in the background. Commands now run without a controlling terminal: `/dev/tty` prompts (sudo, ssh) fail instead of hanging, and a `sudo -v` in your terminal may not carry over to commands that fir runs.
- `notify` skill: works from the `bash` tool without a controlling terminal, and no longer exits 1 in Kitty when the body is empty.
- ACP `session/list` returns the same id as `session/new`. Before, it returned the transcript's UUID, so a client could not match a listed session to one it had opened. Transcript UUIDs and paths that clients saved still work, and every id of a session reaches the same live session. After a handoff the id lists the new transcript; the old one is listed under its own UUID.
- ACP: a path to a session's sidecar (`.state.jsonl`, `ctx-*`, `bookmarks-*`, `turn-collapse-*`) or to a file that does not exist gives session-not-found (-32001). Before, `session/resume` opened it as a session and could write to it. `fir --resume` and ACP `/resume` refuse sidecars too.
- ACP `session/fork` and `session/delete` after a handoff use the current transcript when the session is not live.
- `turn-collapse-*.jsonl` logs no longer count as transcripts in session lists and `fir sessions search`.

## [1.91.3] - 2026-12-28

### Fixed
- ACP `session/resume` by transcript path after a handoff also opens the current transcript.

## [1.91.2] - 2026-12-28

### Changed
- ACP `session/load` and `session/resume` of an unknown `sessionId` fail with session-not-found (-32001). Before, fir opened an empty session under that ID without an error.
- Model catalog regenerated: added 1 aggregator model; removed `huggingface/Qwen/Qwen3-30B-A3B-Instruct-2507` (+5 on aggregators); 35 models with changed pricing/limits.

### Fixed
- ACP `session/close` keeps the session resumable. Before, a client that closed an idle session and resumed it later got an empty session. Conversations that already lost their binding are found again on resume.
- ACP `session/resume` after a handoff opens the current transcript, not the one from before the handoff.
- ACP: fir no longer writes an extra empty session file each time it reopens a session.

## [1.91.1] - 2026-12-26

### Changed
- MCP files needs no config: fir uses the extension with every server that advertises it, also one an ACP client injects. The `files.enabled` key is gone and is ignored in old configs. `autoApprove`, `allowedOrigins` and `maxDownloadBytes` stay optional. fir still asks before it sends a local file, and refuses when the session has no prompt.
- Model catalog regenerated: added `huggingface/tencent/Hy4.1-flash`, `opencode/subq-savant-1.4`, `opencode/subq-savant-1.5` (+9 on aggregators); removed `huggingface/nvidia/NVIDIA-Nemotron-3-Nano-30B-A3B-BF16`, `huggingface/thinkingmachines/Inkling-Small` (+5 on aggregators); 38 models with changed pricing/limits, among them google: gemini-4-argon, gemini-4-carbon; the rest on huggingface, opencode, openrouter and vercel-ai-gateway.

## [1.91.0] - 2026-12-24

### Added
- The agent sees its own provider errors: after a failed turn the next request has a note with the error text, and `agent_introspect` lists the last five in `providerErrors`.

### Changed
- Model catalog regenerated: 1 model with changed pricing/limits.

### Fixed
- When a provider rejects a request because of an image, fir replaces the image with a note and tries again one time. Before, the image stayed in the history and every later turn failed. The saved session keeps the image.
- An image whose bytes do not match its declared type (for example a JPEG saved as `.png`) no longer breaks the session. fir now takes the type from the bytes for every provider, and sends a text note when the data is not an image. Sessions that already failed with this HTTP 400 work again.

## [1.90.0] - 2026-12-24

### Added
- Model selectors: `defaultModel` in settings.json, `--model`, and every model in `aside.json` accept `anthropic/claude-opus-*` or `anthropic/opus/latest` and follow the newest live model of that family. In settings.json the provider can also stay in `defaultProvider`.
- ACP: fir sends `config_option_update` when the model list of a live session changes, so clients need not poll `session/options`.

### Changed
- Model catalog regenerated: added `amazon-bedrock/eu.anthropic.claude-fable-5-2`, `amazon-bedrock/global.anthropic.claude-opus-5-6`, `amazon-bedrock/global.anthropic.claude-sonnet-5-6`, `amazon-bedrock/in.anthropic.claude-sonnet-5-6`, `amazon-bedrock/us.anthropic.claude-opus-5-6`, `amazon-bedrock/us.anthropic.claude-sonnet-5-6`, `anthropic/claude-opus-5-6`, `anthropic/claude-sonnet-5-6` +24 more (+42 on aggregators); removed `github-copilot/mai-code-1.1-flash`, `google/gemini-3.1-flash-lite-image`, `groq/llama-3.1-8b-instant`, `groq/llama-3.3-70b-versatile`, `huggingface/Qwen/Qwen3.8-Flash-Next`, `huggingface/inclusionAI/Ling-3.0-flash`, `huggingface/inclusionAI/Ling-3.0-flash-VL`, `opencode-go/subq-savant-1.4-free` +1 more (+13 on aggregators); 87 model(s) with changed pricing/limits.

### Fixed
- Long-lived sessions refresh the providers' live model lists every hour. Before, a model released after the session started stayed hidden until `/reload`.
- ACP: a released session stops its hourly catalog refresh; before, the goroutine ran until fir exited.

## [1.89.0] - 2026-12-17

### Added
- `terminal-mux` builtin skill: run long-running, background or interactive processes with `fir pty` instead of the user's tmux; tmux only on a private `-S` socket.

### Changed
- Model catalog regenerated: added `amazon-bedrock/in.anthropic.claude-haiku-5-5`, `mistral/mistral-5-flash`, `mistral/mistral-5-nano`, `opencode-go/muse-ember-1.1` (+7 on aggregators); removed `opencode-go/muse-ember-1.1-free`, `opencode-go/muse-spark-1.2-contributor`, `opencode-go/muse-spark-1.3-contributor`, `opencode/tidepool-alpha-free` (+6 on aggregators); 53 models with changed pricing/limits.
- tmux-driver and shepherd `tm-*` helpers use `fir pty` by default; `TM_BACKEND=tmux` selects tmux on the private agent socket.

### Fixed
- tmux-driver and shepherd `fir pty` helpers start the server with `--detach`, so it no longer dies with the fir session that started it.

## [1.88.2] - 2026-12-15

### Changed
- Model catalog regenerated: added `github-copilot/kimi-k3.1-pro` (+1 on aggregators); 8 models with changed pricing/limits.
- `fir sessions search` notes on stderr which top-level alternatives of the pattern had no hit (or that nothing matched), and that `--kind bookmark` left transcripts unsearched, so recall sees the part of a multi-part answer it is still missing.

## [1.88.1] - 2026-12-15

### Changed
- Model catalog regenerated: added `cerebras/inkling-2-small`, 4 `huggingface/CohereLabs/c4ai-command-*` models, `opencode-go/deepseek-v4.1-flash-fast`, `opencode/deepseek-v4.1-flash-fast` (+3 on aggregators); 1 aggregator model removed; 37 models with changed pricing/limits.

### Fixed
- recall skill: search each repo/worktree dir's sessions with `--cwd` (uncapped, bookmarks and transcripts) so other repos' hits no longer crowd them out; `fir sessions search` snippets keep the match near the front.

## [1.88.0] - 2026-12-15

### Added
- ACP session options (stabilized, capability `sessionCapabilities.options`): `session/options` returns the config options a session would start with — for a new session or an existing `sessionId` (`-32002` if unknown) — without creating, resuming or changing a session. `session/new`, `session/load` and `session/resume` accept initial values in `configOptions`, applied in order; unknown ids and disallowed values are ignored, malformed entries (missing or null value, unknown `type`) and duplicate ids fail with `-32602`.
- `session/options` reads the on-disk live model lists (no fetch), so it lists the same models a new session does. Unstable `session/fork` also accepts initial `configOptions`, applied on top of the forked configuration.

### Changed
- ACP config options list the model before the thinking level (the levels on offer depend on the model), and the model option is sorted like the legacy `models` list instead of varying per call.

### Fixed
- `ai.GetProviders` and `ai.GetModels` return a stable sorted order instead of map order, so the ACP model option list and the initial-model fallback no longer change between calls.
- ACP lookup of a session by id (`session/options`, `session/load`/`resume`) no longer creates an empty session directory for the cwd when the id is unknown.

## [1.87.4] - 2026-12-14

### Changed
- Model catalog regenerated: added `huggingface/deepseek-ai/DeepSeek-V4.1-Flash-1214` (+4 on aggregators); 29 models with changed pricing/limits.
- `fir login` now says when secrets sit in `auth.json` and how to move them to the OS keychain (`fir auth storage keyring`). Default storage stays `file`: headless hosts often have no unlocked secret store.

## [1.87.3] - 2026-12-13

### Fixed
- ACP reaper/release tests no longer flake under race-detector load: wait caps widened to 20s.
- `/ctx` and ctx findings read only logs modified in the last 30 days (`days` in `ctx.json`, 0 = no limit; `/ctx all` ignores it), and session start no longer scans every past ctx log — `/ctx` no longer times out on large session histories.
- recall skill: stale-fact check searches the bookmark's key with `--cwd` (an all-store search could outlast the bash timeout and read as "no newer session"); yes/no questions no longer confirm the old value — haiku stale 8/16 → 14/16 across 4 grid cells (deepseek not re-run)

### Changed
- Model catalog regenerated: added `amazon-bedrock/{global.,us.,}openai.gpt-6.3-astra`, `github-copilot/gpt-6.3-astra`; removed `zai/glm-4.7`, `zai/glm-5-turbo`, `zai/glm-5.2`, `zai/glm-5.2-highspeed`, `zai/glm-5.3-highspeed`; changed pricing/limits — huggingface: Amazon-FMR/Ergo, MiniMax-M3.1-Flash, Qwen3.6-27B, GLM-5.2, GLM-5.3-Flash; openrouter: amazon/ergo-1.0:tee, qwen3-vl-235b-a22b-instruct, qwen3.5-397b-a17b, qwen3.6-35b-a3b, qwen3.8-27b, +5 more
- prompt-optimize and autoresearch-create skills: add a design-variation grid step (paraphrases × scenario subsets × models, report "holds in k of n cells")
- docs/design/session-stitch.md: recall-gate robustness grid results, root causes, and the arXiv 2612.15599 motivation

## [1.87.2] - 2026-12-12

### Changed
- **ACP: one session id.** `session/list`, resume, load, fork and every `session/update` now use the bare session UUID, never the transcript path. Path ids are still accepted everywhere and normalised to the UUID before lookup, so a session can no longer be live twice; a client that resumed with a path keeps receiving that session under its path.
- **`wt` / `ship-wt`: agents get a git-ignored `./.scratch/` dir.** `spawn.sh` adds `.scratch/` to the repo's local `info/exclude` (never committed) and tells the agent to put temp files there, not in `/tmp`, so `git worktree remove` cleans them up with the worktree.
- **Model catalog regenerated**: added `azure-openai-responses/gpt-6-luna-healthcare`, `azure-openai-responses/gpt-6.1-terra-healthcare`, `azure-openai-responses/gpt-6.3-astra-healthcare`, `openai/gpt-6-luna-healthcare`, `openai/gpt-6.1-terra-healthcare`, `openai/gpt-6.3-astra-healthcare`; removed `azure-openai-responses/gpt-5`, `azure-openai-responses/gpt-5-mini`, `azure-openai-responses/gpt-5-nano`, `azure-openai-responses/gpt-5-pro`, `azure-openai-responses/o3`, `azure-openai-responses/o3-pro`, `openai/gpt-5`, `openai/gpt-5-mini` +6 more; 12 model(s) with changed pricing/limits.

## [1.87.1] - 2026-12-12

### Fixed
- **turn-collapse could drop the user's new message.** `collapse back=k` counted the current user turn, while the size hint counted only finished turns, so following the hint folded the unanswered request into the digest. `back=k` now folds the k finished turns before the current message, and the tool appends the current user message verbatim to the summary, so the request always survives.

### Changed
- **Model catalog regenerated**: added `azure-openai-responses/gpt-6.3-astra`, `openai/gpt-6.3-astra`, `opencode-go/deepseek-v4.1-flash-fast`, `opencode/gpt-6.3-astra` (+4 on aggregators); removed 10 aggregator model(s); 27 model(s) with changed pricing/limits.

## [1.87.0] - 2026-12-11

### Added
- **ACP `session/set_title`** (capability `sessionCapabilities.title`): a client can title any stored session, live or not; the response returns the stored title. A client-set title (like `/name` and `--session-name`) locks out later auto-generated names, every title change, auto-generated ones included, is sent as `session_info_update`, and so is the title of a session opened by `session/load`, `resume` or `fork`. The lock survives state restore. Extension `set_session_name` calls now count as generated names.

### Changed
- **Model catalog regenerated**: added `opencode-go/muse-ember-1.1-free`, `opencode/flint-v1.1-free`, `opencode/qwen3.8-omni-flash`; removed `github-copilot/claude-fable-5`, `github-copilot/gemini-3.8-flash`, `github-copilot/gemini-4-argon`, `github-copilot/grok-4.6`, `github-copilot/kimi-k3` and 3 Hugging Face Qwen/DeepSeek models +6 more (+11 on aggregators); 60 models with changed pricing/limits.

## [1.86.1] - 2026-12-08

### Fixed
- `self_handoff` refuses `next_step=wait` while user messages are unanswered and says to answer as text first; `restart_session` gains a `wait` param.
- A wait handoff that still carries messages tells the new session to answer them instead of "do nothing".
- ACP: the "N unanswered messages carried" handoff notice is a notice update, not agent message text the relay posts as a reply.
- Context-pressure handoff nudge says to post the answer as text before calling `self_handoff`.

### Changed
- **Model catalog regenerated**: added `opencode/muse-ember-1.1-free` (+4 on aggregators); removed 2 aggregator models; 17 models with changed pricing/limits.

## [1.86.0] - 2026-12-08

### Added
- `wt` skill: spawned agents run at low priority (systemd `agents.slice`, `taskpolicy -b`, or `nice -n 15`); `WT_WRAP` overrides, `WT_WRAP=none` disables.

### Changed
- Model catalog regenerated: added 3 openrouter models (`google/gemma-4-31b-it:tee`, `qwen/qwen3.5-27b:tee`, `qwen/qwen3.6-27b:tee`); changed pricing for openrouter: deepseek/deepseek-v4-pro, deepseek/deepseek-v4-pro-0813, qwen/qwen3.6-35b-a3b, z-ai/glm-5.1, ~deepseek/deepseek-pro-latest.

### Fixed
- Extension OAuth with device code: the token exchange no longer fails rarely with "context canceled" when the browser callback wins the race.

## [1.85.0] - 2026-12-08

### Added
- `turn-collapse` builtin extension (off unless `turn-collapse.json` sets `"enabled": true` or `FIR_TURN_COLLAPSE=1`): a `collapse(back, digest)` tool lets the model replace the current turn or the last k user turns with a digest it writes; a size hint after each run; every collapse logged to `turn-collapse-<session id>.jsonl` next to the transcript.
- Extension API `ctx.branch_to(entry_id | "root", summary)`: fork at an ancestor of the leaf with a branch summary; from a tool handler it applies after the tool batch and the turn continues on the new branch (kfet/agent v0.6.5 `ReplaceContext` hook).
- Python SDK: `fir_ext.tool(..., enabled=fn)` advertises a tool only when `fn()` is true at init.

### Changed
- Model catalog regenerated: removed `openrouter/google/gemma-4-31b-it:tee`; changed pricing/limits for openrouter: deepseek/deepseek-v4-pro, deepseek/deepseek-v4-pro-0813, deepseek/deepseek-v4.1-flash, minimax/minimax-m3.1-flash, ~deepseek/deepseek-pro-latest.

## [1.84.0] - 2026-12-08

### Added
- MCP server config `"deferred": true`: fir connects and handles auth, re-login, health and instructions as usual but keeps the server's tools off the model's tool list; extensions reach them via `list_tools` (`deferred`, `server` fields) and `call_tool`.
- `mcp_lazy` builtin extension: serves deferred MCP servers through `toolbox_search`/`toolbox_call` plus an optional hot set of real tools, with a side-model catalogue cached on disk; no transport or credentials of its own.

### Changed
- Model catalog regenerated: added `amazon-bedrock/jp.anthropic.claude-sonnet-5-5` (+3 on aggregators); removed 1 aggregator model; 14 models with changed pricing/limits.

### Fixed
- Extension `list_tools`/`call_tool` raced concurrent tool-list updates (e.g. an MCP server connecting); the session now hands out a locked snapshot.

## [1.83.0] - 2026-12-07

### Added
- ACP `auth/status` (capability `agentCapabilities.auth.status`): reports `authenticated`/`unauthenticated` and the provider accounts with credentials (source only, never the key); fir sends `auth/status_update` after `authenticate`.
- ACP `session/delete` (capability `sessionCapabilities.delete`): soft delete, the transcript is renamed to `<name>.jsonl.deleted` and leaves `session/list`; sessions in read-only stores are refused.
- ACP stable terminal auth: with `clientCapabilities.auth.terminal`, OAuth logins are advertised as `type: "terminal"` with `args: ["--login", <provider>]` (Zed's `_meta.terminal-auth` still works).
- ACP session updates for clients that opt in: `notice` (`session.notices`) replaces the `_dev.acp-kit/notice` extension, `compaction_update` (`session.compaction`) for auto and `/compact` compaction with the kept summary, and `plan_update`/`plan_removed` (`plan`) with plan ID `fir`.
- ACP `usage_update` at each turn end (context tokens, window, cost in USD when known), `messageId` on agent message and thought chunks (one per assistant message), and tool call `name` (fir's tool name).
- acp-shepherd client opts in to plans, notices and compaction, sends `clientInfo`, calls `session/close` when the agent supports it, and renders the new update kinds.

### Fixed
- ACP interactive login: when the loopback listener finished the login as the URL went out, call 2 could fail with "no pending interactive login"; it now reports ok.
- ACP `session/close` returned method-not-found: it is now routed and advertised (`sessionCapabilities.close`).
- ACP `$/cancel_request` on a `session/prompt` now aborts the running turn.

### Changed
- **Model catalog regenerated**: added `amazon-bedrock/global.zai.glm-5.4`, `amazon-bedrock/us.openai.gpt-5.4`, `amazon-bedrock/us.openai.gpt-5.5`, `amazon-bedrock/us.zai.glm-5.4`, `huggingface/deepseek-ai/DeepSeek-V3-0324`, `opencode/amazon-ergo-1.0`, `opencode/deepseek-v4.1-flash-ultra-fast` (+6 on aggregators); removed `opencode-go/hy3`, `opencode/claude-sonnet-4-5` (+1 on aggregators); 26 model(s) with changed pricing/limits.
- `github.com/coder/acp-go-sdk` 0.13.5 → 0.20.0 (ACP schema 1.32.0). Elicitation requests carry the stable session scope (`sessionId`); `_meta.sessionId` is kept for older clients.

## [1.82.0] - 2026-12-06

### Added
- MCP OAuth automatic relogin: when a refresh token is rejected and a drop-box or device flow is available, fir starts the login itself and shows its link and user code in server health (`login_url`, `user_code`), the agent's MCP section and a TUI notice. One per server, no retry loop; opt out with `auth.autoRelogin: false`.
- MCP OAuth device flow (RFC 8628) when the authorization server advertises `device_authorization_endpoint`. Login order: refresh → drop-box → device flow → loopback + paste.
- MCP OAuth drop-box can be configured: `auth.dropEndpoint` per server, or a top-level `"auth"` block in mcp.json / mcp.d as the default for every server. Config wins over discovery.
- TUI reports its state to terminals with OSC 7501 (Program Status Protocol): `working` during a turn, `done` after it, `error` on failure, `idle` at the prompt or after an abort; the record is cleared on exit. Rex shows it in tabs and its session picker. Setting `terminalStatus` (default true). Records never carry prompt text. tmux drops the sequence; run fir directly in the Rex pane.
- `rex-driver` builtin skill: `rx-*` helpers with tmux-driver's contract for the Rex terminal multiplexer (run, send, keys, capture, wait, program status), falling back to tmux-driver when `rex` is absent.

### Changed
- Model catalog regenerated: removed `opencode-go/hy4-preview`; openrouter `baidu/ernie-5.5-flash-preview` lost its `:free` suffix; changed pricing/limits — huggingface: Qwen3-Coder-480B-A35B-Instruct, Qwen3.5-9B, MiMo-V2.6-Flash-RL, DeepSeek-V4.1-Flash-1017, gpt-oss-120b; openrouter: deepseek-v4-pro-0813, gemma-4-26b-a4b-it, minimax-m3.1-flash, qwen3.6-35b-a3b, +2 more.
- MCP OAuth drop-box discovery reads the generic metadata field `oauth_drop_endpoint` and polls with `OAuth-Drop-Secret`; the legacy `agentbox_oauth_drop_endpoint` field and `Agentbox-Drop-Secret` header still work.

## [1.81.2] - 2026-12-06

### Fixed
- Release v1.81.1's tag was built from a commit that is not on `main`. v1.81.2 has the same changes, released from `main`.

## [1.81.1] - 2026-12-06

### Fixed
- `self_handoff` keeps the session name, so `fir observe`/`fir send` by name reach the new session. The old transcript ends with a `handoff` entry naming the new session id, and the new header's `parentSession` points at the old file.

### Changed
- Model catalog regenerated: added `huggingface/LiquidAI/LFM3-1.7B`, `huggingface/Qwen/Qwen3.8-Flash-Next`, `huggingface/Qwen/Qwen4-35B-A3B`, `mistral/zai-glm-5-4`, `opencode-go/glm-5.4`, `opencode-go/minimax-m4` +4 more (+19 on aggregators); removed `huggingface/deepseek-ai/DeepSeek-V3-0324` (+20 on aggregators); 108 models with changed pricing/limits.
- `release` skill notes that Dependabot PRs may be open (`gh pr list`).

## [1.81.0] - 2026-12-02

### Added

- Dependabot config (Go modules weekly, grouped; GitHub Actions monthly; 14-day cooldown) and a workflow that enables auto-merge on Dependabot PRs only when the base branch has required status checks.

### Changed
- Bump `github.com/modelcontextprotocol/go-sdk` to v1.9.0.

## [1.80.0] - 2026-12-02

### Added

- MCP HTTP transports retry HTTP 429 (and 503 with Retry-After), honouring Retry-After, so a rate-limited `server/discover` no longer falls back to `initialize`.
- MCP SSE/Streamable HTTP clients are now built from one ordered RoundTripper middleware chain (retry → headers → OAuth).

## [1.79.0] - 2026-12-02

### Added
- `fir pty osc TARGET [--clear]` prints the OSC 7577 sequences a window's program emitted (firpty v0.4.0), for testing terminal-resume reporting; see `docs/testing-osc7577.md`.

### Changed
- **Model catalog regenerated**: 11 model(s) with changed pricing/limits.

## [1.78.0] - 2026-12-02

### Added
- TUI reports `fir --resume <session>` to terminals supporting the OSC 7577 Program Resume Protocol (draft v0.5) when `OSC7577_TOKEN` is set; clears on /quit or Ctrl+D; `terminalResume: false` disables.

### Changed
- **Model catalog regenerated**: added `amazon-bedrock/global.amazon.ergo-1.0`, `amazon-bedrock/us.amazon.ergo-1.0`, `huggingface/Amazon-FMR/Ergo`, `opencode-go/beam-contributor` (+5 on aggregators); removed `opencode-go/beam-free`, `opencode/beam-free` (+7 on aggregators); 26 model(s) with changed pricing/limits.

## [1.77.0] - 2026-12-01

### Changed

- **Model catalog regenerated**: 2 models with changed pricing/limits (google: gemini-4-argon, gemini-4-carbon).

### Added

- ACP: `initialize` announces `agentCapabilities._meta.auth = {wait, classify}`, and call 2 with `_meta.auth.classify: true` lets fir decide whether a message is a login paste (per-provider rules, state checked against the auth URL): it answers `not_a_paste` (login stays pending) or `unknown_login` so relays forward chat instead of guessing.

## [1.76.1] - 2026-12-01

### Changed

- **Model catalog regenerated**: 10 model(s) with changed pricing/limits.

### Fixed

- `fir pty kill` no longer leaves an agent marked `crashed` in `fir observe`. Interactive fir now treats SIGHUP like SIGTERM: a clean shutdown (never a re-exec), with a 5s hard deadline and a second signal exiting at once. firpty v0.3.0 hangs up the window's program alone before its process group, so extensions stay alive to record the session as `ended`.

## [1.76.0] - 2026-12-01

### Changed

- **Model catalog regenerated**: 2 models with changed pricing/limits (openrouter: deepseek/deepseek-v4-pro, ~deepseek/deepseek-v4-flash-latest).

### Added

- ACP: `authenticate` with `_meta.auth.wait: true` and a pending login `id` blocks until that interactive login ends by any source (pasted redirect, loopback callback, device-code poll, cancel, timeout) and returns `ok`, `cancelled` or the login error, so clients learn about out-of-band completion. Dropping the wait does not cancel the login.

## [1.75.1] - 2026-12-01

### Changed

- **Model catalog regenerated**: added `huggingface/Qwen/Qwen3-Coder-480B-A35B-Instruct`, `huggingface/RadixArk/DaisyRose-27B` (+2 on aggregators); removed `opencode-go/kimi-k2.7-code`, `opencode/kimi-k2.7-code` (+4 on aggregators); 38 models with changed pricing/limits.
- Login prompts: device code shown alone on its own line for easy copying on phones; Codex/Antigravity/Poe browser instructions explain pasting the address back when fir runs on another machine.

## [1.75.0] - 2026-11-30

### Changed

- Auto-update now covers Homebrew installs: it runs `brew upgrade <fir formula>`, which upgrades fir only and no other formula. The existing `autoUpdate` setting controls it.

## [1.74.0] - 2026-11-30

### Fixed

- aside: escalation on an account-suffixed provider (`<provider>#<account>`) no longer falls back to the bare provider's stale credential.

### Changed

- Model catalog regenerated: added 4 aggregator models; removed `anthropic/claude-sonnet-4-5` (+ dated snapshot) and 7 aggregator models; 26 models with changed pricing/limits.
- aside: the default advisor/delegate no longer hardcode provider or model ids; they are derived per call from the executor's exact provider — advisor = live models at least as strong as the executor (by `swe_score`, else price), delegate = cheapest benchmarked model cheaper than the executor. No cross-provider default; pin one in `aside.json` if wanted.

### Added

- `available_models` bridge verb now returns `cost_input`, `cost_output` and `swe_score` so extensions can rank models provider-agnostically.

## [1.73.0] - 2026-11-30

### Added

- `fir pty serve --detach` starts the PTY server in its own session (same on Linux and macOS) and returns once it answers; `--exit-when-empty[=DUR]` stops it once no window has been alive for DUR (default 30s).
- Builtin extension `idle_exit`: opt-in via `FIR_IDLE_EXIT=<duration>`; fir exits cleanly (SIGTERM) after that long with no turn running.

### Changed

- Model catalog regenerated: opencode-go added hy4-flash, step-5; removed hungerg-free, hy4-flash-free, step-5-preview (+3 each on aggregators); 17 models with changed pricing/limits.
- wt / ship-wt: agents are interactive, multi-turn fir sessions again, now in fir's own PTY server instead of the user's tmux (1.72.0 made them single-shot `fir -p`). They exit after `WT_IDLE_EXIT` (default 6h) idle, and the PTY server exits with the last one, so nothing piles up and no service manager is needed.

### Removed

- wt `scripts/reap-idle.sh` and the 1.72.0 systemd/nohup runner; superseded by self-exit.

## [1.72.0] - 2026-11-30

### Changed

- Model catalog regenerated: huggingface added 4 models (Qwen2.5-72B-Instruct, Qwen3-14B, Qwen3-VL-8B-Instruct, LFM2.5-24B-A2B) and removed 26 (MiniMax-M2/M2.1, Hermes-3-70B, Qwen3-8B, … +22 more); 36 models with changed pricing/limits.
- wt / ship-wt: spawned agents now run headless (`fir -p`) instead of in the user's tmux server. Under systemd each agent is a transient user unit `fir-wt-<feature>` (`RuntimeMaxSec`, default 12h, via `WT_MAX_RUNTIME`); elsewhere a detached `nohup setsid` process. The agent exits when its task is done, so idle agents and their child processes no longer pile up. Output goes to `$XDG_STATE_HOME/fir/wt/<feature>.log`. `spawn.sh --continue <feature> <msg>` starts the next turn in the same worktree and session.

### Removed

- wt `scripts/gc.sh` (tmux window sweep); no longer needed. `reap-idle.sh` stays for old tmux leftovers.

### Fixed

- A quick-reply "stopping" verdict or Esc abort that lands mid-tool-call no longer shows "Stream error (mid-tool-call): retrying" or injects a false network/stream-error note (agent v0.6.4).

## [1.71.2] - 2026-11-27

### Changed

- Model catalog regenerated: changed pricing for openrouter: deepseek/deepseek-v4-pro.
- ctx: the 300-turn review prompt that was prepended into whatever session crossed it is gone. Findings (duplicates, cost outliers; "never cited" only once ≥5% of turns carry cites) now surface as one `[ctx]` hint line when the agent touches the owning file, one `[interrupt:ctx]` nudge per new finding (dismiss/snooze), and the new `ctx_report` tool / `/ctx findings|<owner>`.

## [1.71.1] - 2026-11-27

### Fixed

- MCP: fir no longer sends its working directory as a default root to servers on the stateless protocol (2026-07-28). Roots are deprecated (SEP-2577), and the cwd sent a local path to remote servers. Servers on older protocols still get the cwd root, and roots set in the config are sent to all servers.

### Changed

- Model catalog: removed 1 aggregator model; 2 models with changed pricing/limits.

## [1.71.0] - 2026-11-27

### Removed

- MCP: fir no longer sets a server log level, neither with `logging/setLevel` nor with the per-request `_meta` log level, and it no longer redials without `setLevel`. SEP-2577 deprecates MCP logging. fir still records log messages that a server sends.

### Changed

- Model catalog: 3 models with changed pricing/limits.

## [1.70.3] - 2026-11-27

### Fixed

- MCP: on the stateless protocol (2026-07-28, SEP-2575), fir no longer sends `logging/setLevel`. It puts the log level in each request's `_meta` instead, and only for servers that declare `logging`. Before, fir sent `setLevel` to stateless servers too.
- MCP: fir reports its real version to MCP servers, not `dev`.

### Changed

- MCP: fir logs a debug line when a server uses a feature that MCP deprecates: logging and sampling (SEP-2577), or the HTTP+SSE transport.
- Model catalog: 5 models with changed pricing/limits.

## [1.70.2] - 2026-11-27

### Fixed

- MCP: fir sends `logging/setLevel` only to servers that declare the `logging` capability. Before, a server without it (e.g. Atlassian's v2 endpoint) could answer with a bare HTTP 400, which closed the connection, so none of its tools loaded. If `setLevel` fails and the connection then breaks, fir redials once without it.

### Changed

- Model catalog: added `huggingface/XiaomiMiMo/MiMo-V2.6-Flash-MOPD`, `huggingface/inclusionAI/LingSante-3.1-air-VL` (+1 on aggregators); removed 1 aggregator model; 20 models with changed pricing/limits.

## [1.70.1] - 2026-11-26

### Changed

- Model catalog: 15 models with changed pricing/limits (huggingface: DeepSeek-V4-Flash, DeepSeek-V4-Pro, gemma-4-31B-it, MiniMax-M3, GLM-5.2; openrouter: deepseek-v4.1-flash, deepseek-v4-pro, gemma-4-26b-a4b-it, llama-3.3-70b-instruct, hy3, +5 more).
- TUI: a message typed during a running turn gets a quick reply from a session branch that judges whether to just answer, steer the turn, or stop it instead of queuing it (Alt+Enter still queues a follow-up).

## [1.70.0] - 2026-11-26

### Added
- MCP skills extension (`io.modelcontextprotocol/skills`): skills of servers that declare it are listed as `<server>:<name>` in their own system prompt section and loaded on demand with `mcp__<server>__read_skill`, verified against the listed size, sha256 digest and frontmatter. Local skills are never shadowed. Opt out per server with `"disableSkills": true`.
- MCP tasks extension (`io.modelcontextprotocol/tasks`): fir declares it, polls task handles returned by `tools/call` to completion, and answers `input_required` through elicitation. Opt out per server with `"disableTasks": true`.
- MCP elicitation now reaches the user: the TUI asks in the editor area (form and URL modes), ACP forwards to the client's `elicitation/create`.

### Changed
- fir advertises the MCP elicitation capability only when a front end can answer (TUI, or an ACP client that declares elicitation). Before, every session advertised it and declined every request; headless sessions now no longer advertise it and still decline.
- Model catalog: added Hugging Face Qwen2.5-VL-72B-Instruct, reka-edge-2603, MiMo-V2.6-Flash-RL/Pro-RL (+3 on aggregators); 17 models with changed pricing/limits.

## [1.69.1] - 2026-11-25

### Changed
- Model catalog: added `opencode/seaglass-alpha-free` (+4 on aggregators); removed 1 aggregator model; 18 models with changed pricing/limits.

### Fixed
- `self_handoff` with `next_step: wait` no longer makes the new agent repeat the previous agent's question when the user's words already answer it.

## [1.69.0] - 2026-11-25

### Added

- MCP OAuth login uses an agentbox code drop-box when one is advertised (`agentbox_oauth_drop_endpoint` in OAuth metadata): the printed link is all a phone user needs, no paste-back. Logging in to agentbox itself uses its own drop-box; other DCR servers open a slot with the agentbox token. Falls back to loopback + paste otherwise. `fir mcp login` / `/mcp login` now try a stored refresh token before opening a browser.

### Changed

- Model catalog: added Bedrock Claude Haiku/Sonnet 5.5 (ca), Kimi K3/K3.1 (in), Azure GPT-6.x healthcare variants +4 more; removed old Bedrock regional Claude Sonnet 4 / Fable 5 / Opus 5 / Nova Premier ids; 17 models with changed pricing/limits.

## [1.68.0] - 2026-11-25

### Added

- **Codex login also offers a device code.** The one OpenAI Codex login now races three sources, first wins: the local browser (loopback port 1455), a pasted failed-localhost URL, and a device code shown after the browser link (https://auth.openai.com/codex/device). Device login is off by default in ChatGPT (enable it in Settings → Security); if no code can be issued the section is silently omitted. A taken port 1455 no longer aborts the login. Generic: declarative OAuth providers opt in with `device_code`.

## [1.67.0] - 2026-11-25

### Added
- **Google Gemini CLI login works remotely:** the sign-in page now uses Gemini CLI's `codeassist.google.com/authcode` redirect, which shows a code to copy and paste back into fir.

### Fixed
- **OAuth paste of a bare code failed with "state mismatch"** while the loopback callback server was also listening; a bare code now exchanges with the manual redirect_uri.

### Changed
- **Model catalog regenerated**: pricing changed for openrouter: xiaomi/mimo-v2.6-flash-mopd.

## [1.66.1] - 2026-11-24

### Fixed
- **OAuth login works when the browser is on another device.** Providers with a `manual_redirect_uri` (Anthropic) now always show the manual copy-the-code URL, open the loopback URL in the local browser in every mode (CLI, TUI, ACP), race the callback against the paste, and exchange with the redirect_uri that produced the code — the Claude Code flow.

### Changed
- **Model catalog regenerated**: added `huggingface/Qwen/Qwen3.8-Flash-Next`; 6 model(s) with changed pricing/limits (huggingface: Qwen/Qwen3-235B-A22B-Instruct-2507, Qwen/Qwen3.6-35B-A3B, deepseek-ai/DeepSeek-V3-0324, deepseek-ai/DeepSeek-V4.1-Flash-1017, google/gemma-3-4b-it; openrouter: google/gemma-4-26b-a4b-it).

## [1.66.0] - 2026-11-24

### Added
- MCP server `instructions` (from `initialize`) now reach the model: one `# MCP server instructions` system-prompt section, a subsection per server in name order, each cut at 4,096 characters, identical texts merged, absent when no server sends any. It updates on connect, reconnect and reload, and is saved in session state so a resumed session keeps the same prompt before its servers reconnect.

### Changed
- **Model catalog regenerated**: added 3 aggregator models; 70 models with changed pricing/limits.

## [1.65.0] - 2026-11-24

### Added
- **Auto-update**: interactive and ACP sessions install a new release in the background once it is 24h old, then say `fir X installed — restart fir to use it` (TUI notice and footer badge; stderr in ACP). fir never restarts itself. Skips dev builds, Homebrew installs and read-only install dirs; backs off 6h after a failure. Turn off with `"autoUpdate": false` or `FIR_NO_AUTO_UPDATE=1`.

### Changed
- **Model catalog regenerated**: added 22 HuggingFace models (e.g. `huggingface/Qwen/Qwen3.8-Flash-Next-FP8`, `huggingface/ibm-granite/granite-4.2-8b`); removed 9 (e.g. `github-copilot/claude-opus-5`, `opencode/kimi-k2.5`); 31 models with changed pricing/limits.

## [1.64.0] - 2026-11-23

### Added

- **Antigravity models stay current with no account.** The nightly model-watch reads Antigravity model IDs from router-for-me/models and their numbers from models.dev (limits: the smaller of both; cost: zero), and proposes them in a new `extensionProviders` section of the catalog overlay. It only adds, at most 8 per run, with its own anomaly guard; when aggregator churn trips the global cap, the run still opens an overlay-only PR for them.

### Fixed

- `fir --list-models` and `--list-available-models` showed no models for extension-registered providers such as `google-antigravity`: they now load extensions (unless `--no-extensions`).
- The Antigravity live probe now checks every model ID fir knows for the provider (`auth/list_models` gets `model_ids`), so catalog-overlay models are no longer hidden.
- `TestFiles_ApprovalRequired` no longer fails on macOS, where the temp dir is reported through its resolved `/private/var` path.

### Changed

- **Model catalog regenerated**: added `huggingface/thinkingmachines/Inkling-2-Mini`, `mistral/ministral-14b-latest`, `opencode-go/hungerg-free`, `zai/glm-5.4` (+1 on aggregators); removed 30 retired first-party models (azure-openai-responses/openai `gpt-4`, `o1`, `o3-mini`, … +3 on aggregators); 28 model(s) with changed pricing/limits.
- Antigravity models report zero cost: the service is subscription-billed, so per-token API prices overstated session cost.

## [1.63.4] - 2026-11-22

### Changed
- **Model catalog regenerated**: added `opencode-go/longcat-2.5`; removed `opencode-go/longcat-2.0`, `opencode-go/longcat-2.5-free`, `opencode/longcat-2.5-free`; changed pricing/limits — openrouter: minimax/minimax-m3.1-flash, moonshotai/kimi-k3.1-pro, openai/gpt-oss-20b, tencent/hy4-preview, z-ai/glm-4.7, z-ai/glm-5.1, ~deepseek/deepseek-pro-latest.
- provider-usage never calls Anthropic's `/api/oauth/usage` endpoint; usage comes only from inference response headers, and a new session shows the last cached reading with its age (`☁ 5h 4% · 12m ago`). The `stale_after_seconds` and `endpoint_poll_seconds` settings are gone (ignored if present).

### Fixed
- provider-usage no longer raises false "usage endpoint rejected the OAuth token" / stale-data alerts, and its credential-health alerts never trigger a turn in ACP (they spammed unrelated relay chats).
- provider-usage status drops a cached window whose reset has passed instead of showing its void number.

## [1.63.3] - 2026-11-21

### Fixed
- gemini-cli login accepts a free-tier account Google already serves even when it has no project, instead of demanding `GOOGLE_CLOUD_PROJECT`.
- Cloud Code Assist requests no longer refuse an empty project ID locally; Google decides.

### Changed
- `fir login google-gemini-cli` no longer stops early when `GOOGLE_CLOUD_PROJECT` is unset: it always asks Google to onboard the account and, if Google returns no project, reports Google's own ineligible-tier reasons.

## [1.63.2] - 2026-11-21

### Changed
- Model catalog regenerated: 4 models with changed pricing/limits (openrouter: minimax/minimax-m3.1-flash, particle-ai/particle-1, qwen/qwen3.8-27b, ~moonshotai/kimi-latest).

### Fixed
- gemini-cli login no longer refuses free-tier accounts up front: it onboards them as before and, only if a Google call fails, appends a hint about Google's 2026-06-18 move of personal accounts to `google-antigravity`.

## [1.63.1] - 2026-11-21

### Fixed
- Release CI no longer fails when the fir-dist mirror is caught mid-upload (only LICENSE published yet).

## [1.63.0] - 2026-11-21

### Added
- **`google-gemini-cli` provider is back.** Gemini CLI "Sign in with Google" still works for Gemini Code Assist Standard/Enterprise (GCP project) users. Personal accounts (free, Google AI Pro/Ultra) should keep using `google-antigravity`; login says so. OAuth client, scopes and endpoints checked against gemini-cli v0.70.0; the model list now matches it (adds Gemini 3.5/3.8 Flash and 3.1/3.5 Flash Lite).

### Changed
- **Model catalog regenerated**: added 1 aggregator model, removed 2 aggregator models; 9 models with changed pricing/limits (opencode: deepseek-v4.1-flash, glm-5.3; openrouter: deepseek/deepseek-v4.1-flash, minimax/minimax-m3.1-flash, ~moonshotai/kimi-latest, qwen/qwen3.5-27b, qwen/qwen3.8-2.4t-a95b, tencent/hy3).

### Fixed
- A session's saved MCP tool schemas could be lost when an MCP server failed to connect while the state was being updated; the read and write now happen under one lock.
- Tests no longer extract into or sweep the real fir cache, which could delete the builtin trees of running fir sessions.

## [1.62.4] - 2026-11-20

### Fixed
- Extracted builtin skills, extensions and SDKs no longer outlive the fir that uses them. Each running fir holds a lock on its tree; a starting fir deletes older trees that no fir holds, and never a newer one. This replaces the 14-day age sweep, which let a long-running or resumed session read a stale builtin skill after an update.

### Changed
- Model catalog regenerated: 1 aggregator model added, 1 removed; 16 models with changed pricing/limits.

## [1.62.3] - 2026-11-20

### Changed

- review-and-fix: the sweep rule now targets similar, systemic issues and no longer says how to search.

## [1.62.2] - 2026-11-20

### Changed

- review-and-fix: before fixing an issue, sweep the codebase for the same pattern and fix every instance.
- Model catalog regenerated: added `huggingface/tencent/Hy4`; removed `opencode/gemini-3-flash`, `opencode/gemini-3.1-pro`, `xai/grok-build-0.1`; 42 models with changed pricing/limits.

## [1.62.1] - 2026-11-19

### Changed
- The default system prompt now tells the agent to load the `prompt-optimize` skill before it writes prompt text (prompts, tool and skill descriptions, skills, agent instructions, briefs). The skill now sets the goal (fewest words, most effect) and requires a test on the cheapest latest-generation model, with positive, edge and negative probes, before the text ships.
- Model catalog regenerated: 1 model with changed pricing/limits.

### Fixed
- MCP: fix a "close of closed channel" panic when `Close` raced a server finishing its connect.

## [1.62.0] - 2026-11-19

### Added
- settings.json `disabledExtensionSuffixes` adds suffixes to the built-in list (`.disabled`, `.bak`, `.orig`, `.old`, `~`); extensions-dir entries ending in one are skipped.

## [1.61.0] - 2026-11-19

### Added
- settings.json `disabledExtensions`: persistent denylist (global and project unioned, plus `-d`); the way to switch off one builtin extension.

### Changed
- Lessons split out of the `mood` builtin into a new `lessons` builtin (`lesson_*` tools, lessons section, promotion from the bets ledger). Disable it alone with `-d lessons` or `"disabledExtensions": ["lessons"]`; mood clears its legacy section. Store path unchanged.

## [1.60.0] - 2026-11-19

### Changed

- `aside` advisor guidance: judgement calls (which option, is the approach sound, is the work good enough) now go to the advisor via `escalate`, not to the user. Ask the user only for facts only they hold: intent, preferences, credentials, approval for irreversible or external actions.

### Changed
- Extension discovery skips entries renamed to look disabled (`foo.py.bak`, `gcal.py.migrated-to-mcp`, `*.disabled`, `*.bak`, `*.orig`, `*.old`, `*~`) and logs a warning.
## [1.59.1] - 2026-11-19

### Changed
- Model catalog regenerated: added gpt-6.2-astra / gpt-6.2-sol (Bedrock, Azure) +19 more (+20 on aggregators); removed opencode glm-5.x and free-tier models (+9 on aggregators); 42 models with changed pricing/limits.
- provider_usage: Anthropic usage endpoint is polled every 6h (was 30m) while response-header readings are fresh; configurable via `endpoint_poll_seconds`.

## [1.59.0] - 2026-11-16

### Added

- The `handoff` extension publishes a short `[SYS_EXT]` memory section: it says that future sessions know only what is marked, and when to mark (decisions, rules, corrections, and findings in tool output). In a probe on haiku-5.5 and sonnet-5.5 it raised balanced marking accuracy from 70.8 to 79.5.
- Opt-in turn-end auto-mark: set `{"autoMark": "provider/model"}` in `bookmarks.json` and a cheap model bookmarks findings from the last turn (notes start with `auto:`). Off by default.

### Changed

- The `pin` tool description is shorter and names tool results as a source of findings; the "not optional" rule is gone.

### Fixed

- Side queries with thinking off retry with the default effort when the provider rejects `effort=off`.

## [1.58.1] - 2026-11-16

### Fixed

- `fir sessions --cwd` reaches the subcommand as a filter instead of being taken by the global `-C/--cwd` flag, so cwd-scoped session search no longer scans every store.

### Changed

- `recall` skill: before trusting a bookmark for a value that can change, search newer transcripts for the same terms, answer with the newest grounded value, and write a `correct:` bookmark on contradiction.
- Model catalog regenerated: added `opencode-go/hy4-flash-free`, `opencode-go/qwen4-max`, `opencode/hy4-flash-free` (+4 on aggregators); 16 models with changed pricing/limits.

## [1.58.0] - 2026-11-15

### Added

- `forge_tool` proves a new extension in a sandbox `fir -p` sub-agent (caller's provider and model, a real model call, each tool checked visible) before installing it, and returns the sub-agent's error on failure.
- `forge_tool` `scope: "session"` loads the extension into the calling session only; `reload_extension` takes an optional `path` for session-only loading.

### Fixed

- `forge_tool` refuses tool names providers reject, from a data table: an `mcp_` prefix (fails every Anthropic subscription request), the `mcp__` MCP namespace, and names outside 1-64 `[a-zA-Z0-9_-]`.
- Targeted extension reload now also finds package-contributed extensions.

### Changed

- **Model catalog regenerated**: 1 model with changed pricing/limits (openrouter: qwen/qwen3.5-9b).

## [1.57.0] - 2026-11-15

### Added

- ACP: advertise `sessionCapabilities.systemPrompt` and accept `params.systemPrompt` (mode `append`) on `session/new`, `load`, `resume` and `fork`. The text is appended to the session system prompt (cached), replaces any earlier client prompt instead of piling up, and is saved with the session state so it survives an idle reap.

### Changed

- **Model catalog regenerated**: 2 models with changed pricing/limits (openrouter: deepseek/deepseek-v4.1-flash-1017:batch, qwen/qwen3.5-9b).

## [1.56.0] - 2026-11-15

### Added

- **`reload_resources` extension RPC** (`ctx.reload_resources()`): an agent can reload skills, themes, the system prompt and the model registry itself. Deferred to the end of the current turn; the next turn gets a summary of skills/models added and removed. Settings, extensions and MCP are not touched.

### Changed

- Model catalog regenerated: added `github-copilot/gemini-4-hydrogen`, `huggingface/moonshotai/Kimi-K3.1-Pro`, `huggingface/thinkingmachines/Inkling-2-Small`; removed 6 aggregator models; 10 models with changed pricing/limits (openrouter: deepseek-r1-0528, deepseek-v4.1-flash-1017, granite-4.2-8b, kimi-k2.7-code, nemotron-3.5-super-vl, gpt-5.6-sol, qwen3.5-9b, glm-4.7, +2 more).

### Fixed

- ACP `/reload` now reports an extension reload failure instead of ignoring it.

## [1.55.2] - 2026-11-14

### Changed

- Model catalog regenerated: added 2 aggregator models, removed 2 aggregator models, 27 models with changed pricing/limits.

### Fixed

- MCP: closing a manager cancels and waits for initial server connects still in flight, so none outlives it.
- MCP OAuth: a credential shared by several fir processes is no longer deleted when one of them refreshes it. Refreshes run under the auth.json lock, a stale in-memory token adopts the stored one, and a credential is deleted only when the authorization server rejects it — never on a network error.
- MCP OAuth: running sessions pick up a credential saved by `fir mcp login` in another process without `/mcp reload`.
- MCP OAuth: the login prompt says that from another device the final page will not load, and that its address or bare `code=` value can be pasted back.

## [1.55.1] - 2026-11-13

### Fixed

- An MCP server injected by an ACP client (`session/new` `mcpServers`) no longer drops the `files` block of a same-name `mcp.json` entry, so the files extension can be enabled for relay-injected servers such as zulip-acp's `relay`.

## [1.55.0] - 2026-11-13

### Added

- **Idle stop for extension children.** After `extensionIdleStopMinutes` (default 30, `0` = off) of idle time, fir stops its forked builtin Python extension children (the warm fork template stays up) and re-forks them before the next turn, replaying `session_start` with their saved session data and `session_named`. Idle stops do not count toward the crash respawn budget. Extensions opt out with `keep_alive: true` frontmatter; `schedule`, `observe` and `tmuxspinner` do, as do extensions serving auth providers, providers or apis. The builtin `doctor` extension carries its tool-error log across an idle stop instead of writing a partial failure record. Measured on hpbox: resuming the 16 idle-stopped builtins takes ~56 ms in total (7–52 ms per child, forked in parallel), up to ~175 ms under full test-suite load.

### Changed

- **Model catalog regenerated**: added `google/gemini-4-hydrogen`, `opencode/gemini-4-hydrogen` (+9 on aggregators); removed 4 aggregator model(s); 14 model(s) with changed pricing/limits, incl. mistral: mistral-large-latest; openrouter: deepseek/deepseek-v4-pro, deepseek/deepseek-v4.1-flash-1017, google/gemma-4-26b-a4b-it, ibm-granite/granite-4.2-8b.

## [1.54.1] - 2026-11-12

### Changed
- **Model catalog regenerated**: added 2 aggregator models (openrouter, vercel-ai-gateway: google/gemini-4-hydrogen); changed pricing/limits for 1 (openrouter: qwen/qwen3.5-9b).

### Fixed
- **ACP idle reaper tore down a session while its turn ran.** The idle clock was touched only when a prompt started, so a turn longer than the idle TTL (default 90m) was reaped mid-run: its tool was aborted and `_fir/session/steer` then failed, so a relay with interject cancelled the turn and re-prompted. The reaper now skips a session with a running turn, and the idle clock restarts when the turn ends. A new session is also touched before it is registered, so a reaper pass can no longer see it as idle since 1970.

## [1.54.0] - 2026-11-12

### Added
- **OS secret-store backend for credentials**: set `"auth": {"storage": "auto"|"keyring"}` (global settings, or `FIR_AUTH_STORAGE`) to keep provider and MCP OAuth secrets in the macOS Keychain / Linux Secret Service / Windows Credential Manager, with `auth.json` holding only metadata; `auto` falls back to `auth.json` when no store answers. `fir auth storage [keyring|file]` shows or migrates (verified, reversible). Default stays `file`.

### Changed
- **Model catalog regenerated**: removed 1 aggregator model (openrouter: deepseek/deepseek-v4.1-flash-1017:batch); changed pricing/limits for 10 (openrouter: deepseek-v4-pro, deepseek-v4.1-flash, gemma-4-26b-a4b-it, minimax-m3.1-flash, kimi-k3.1-pro, qwen3-14b, qwen3.5-9b, hy3, hy4-preview, glm-5.3:batch).
- `AuthStorage.Set`/`Remove` now return the persistence error instead of only recording it, so a failed save (e.g. a locked keychain) is reported rather than appearing to succeed.

## [1.53.1] - 2026-11-12

### Fixed
- **ACP `_fir/session/steer` could accept a steer right after `session/cancel`** (race with async event handling); the cancelled run is now tracked exactly, so the steer is refused with `-32002`.

## [1.53.0] - 2026-11-12

### Added
- **ACP `_fir/session/steer`** injects a message into a running `session/prompt` turn without cancelling it (seen at the next tool boundary); returns `-32002` when no turn is running. `mode: "record"` instead logs a side Q&A as a `side_query` custom entry that the LLM never sees. Advertised as `_meta["dev.fir.steer/v1"]` (`docs/acp-steer.md`).

### Changed
- **Model catalog:** pricing changed for openrouter: deepseek/deepseek-v4.1-flash-1017, qwen/qwen3.5-9b, z-ai/glm-5.2:batch, z-ai/glm-5.3:batch.
- **Forked Python extension children use ~47-54% less private memory** (~6.0 MB → ~3.2 MB each, ~2.7 MB when sessions share a template; measured with the 25 builtin extensions on hpbox): the fork template pre-imports common stdlib modules (ssl, asyncio, urllib, …) and caches each extension's compiled code so children share both copy-on-write.
- **`make -j1 all` (or `make all JOBS=N`) now caps the inner parallel make**; before, `all` always ran its sub-targets with unlimited `-j`.

### Fixed
- **Fork template left exited extension children as zombies** until its next control message; it now reaps them on SIGCHLD.

## [1.52.1] - 2026-11-11

### Fixed
- **A dead extension child no longer leaves auth broken.** When an extension process dies unexpectedly (e.g. a forked sidecar reaped from outside), the manager tears its registrations down and respawns it (up to 3 times). OAuth providers are now tracked per instance, so one session's extension going away no longer unregisters the same provider for every other ACP session.
- **Stopping a forked extension whose fork template is dead kills the child directly** instead of silently ignoring the template error.

### Changed
- **Model catalog regenerated**: added 1 aggregator model; 15 models with changed pricing/limits.

## [1.52.0] - 2026-11-11

### Added

- **Experimental MCP files extension** (draft `io.modelcontextprotocol/files`), off by default, per server via `"files": {"enabled": true}`: `x-mcp-file` arguments become local paths for the model; fir sends files inline or uploads them (PUT or multipart POST) on `upload_required` and retries with `requestState`; download targets are fetched into a private dir. Files are approved via ACP `session/request_permission` or `files.autoApprove`; headless and TUI sessions refuse otherwise.

### Changed

- **Model catalog regenerated**: added `github-copilot/claude-fable-5.2`, `github-copilot/gemini-4-carbon` (+1 on aggregators); removed 6 aggregator model(s); 11 model(s) with changed pricing/limits.

### Fixed

- `pkg/extension` tests no longer load the developer's real global extensions (they skewed registered-tool counts).

## [1.51.0] - 2026-11-10

### Changed
- **`aside` self-mode escalation frames the question with a short advisor role and a 120-word cap**, cutting padded advisor answers (~476 → ~122 words in eval) without quality loss.

## [1.50.0] - 2026-11-10

### Added

- MCP OAuth: public `https` `auth.redirect_uri` with `auth.callback_listen` (loopback bind), and `FIR_MCP_OAUTH_REDIRECT_BASE` deriving `<base>/<port>/callback` so a gateway can proxy phone-browser sign-in.

### Changed

- **Model catalog regenerated**: added `anthropic/claude-fable-5-2` (+ Bedrock/opencode variants), `google/gemini-4-carbon`, `amazon-bedrock/global.moonshotai.kimi-k3.1` +more (+17 on aggregators); removed `opencode-go/crouton-alpha-free`, `opencode/crouton-alpha-free` (+3 on aggregators); 27 model(s) with changed pricing/limits.

## [1.49.2] - 2026-11-09

### Changed

- TUI `/mcp login` autocomplete lists errored/disconnected servers first, using live status.
- **Model catalog regenerated**: added `opencode-go/longcat-2.5-free`, `opencode/longcat-2.5-free`, `opencode/muse-ember-1.0` (+1 on aggregators); removed `opencode/frantic-ferret-free` (+1 on aggregators); 21 model(s) with changed pricing/limits.

## [1.49.1] - 2026-11-08

### Fixed
- **Prompt shown twice after Enter when a SYS_EXT section changed.** The `[SYS_EXT section=…]` update prepended to the prompt consumed the TUI's preemptive-echo slot, so the real prompt rendered again. Section updates are now hidden in the TUI (live and on resume) and in ACP replay, and are not carried across a context handoff; injected `[SYS_EXT]` context no longer takes the prompt's slot either.
- **tmux scrollback filled with copies of the screen on every full redraw** (resize, shrink): bumped `github.com/kfet/tui` to v0.1.2, which clears the screen before the scrollback.

### Changed
- **Model catalog regenerated**: added `opencode-go/crouton-alpha-free`, `opencode-go/hy4`, `opencode/frantic-ferret-free`, `opencode/iceman-free`, `opencode/inkling-2-small-free` (+16 on aggregators); removed `opencode/pulse-alpha-free` (+8 on aggregators); 39 model(s) with changed pricing/limits.

## [1.49.0] - 2026-11-04

### Added
- **Interactive MCP OAuth login over ACP.** `authenticate` with methodId `mcp:<server>` and `_meta.auth.{interactive, sessionId}` runs that session's MCP login through the two-call protocol provider logins use: call 1 returns the URL, call 2 takes the pasted landing URL (the loopback listener still races it), and the server reconnects with its tools on success. Lets a chat relay finish `!mcp login` when the browser is not on the agent host. Protocol: `docs/acp-interactive-auth.md`.

### Changed
- **Model catalog regenerated**: added 2 aggregator model(s); removed 2 aggregator model(s); 25 model(s) with changed pricing/limits.
- Typed `/mcp login` over ACP now says the redirect must land on the agent host and points at the relay's interactive `!mcp login`.

## [1.48.2] - 2026-11-04

### Changed
- **Bash tool description says the shell is usually online and curl works when other fetch tools fail** (`github.com/kfet/agent` v0.6.3), so models fall back to curl instead of settling for search snippets.
- **Model catalog regenerated**: 15 model(s) with changed pricing/limits — openrouter: deepseek/deepseek-v4-pro-0813, deepseek/deepseek-v4.1-flash, google/gemma-4-26b-a4b-it, ibm-granite/granite-4.2-8b, meta-llama/llama-3.3-70b-instruct, minimax/minimax-m3.1-flash, moonshotai/kimi-k3, openai/gpt-oss-120b, qwen/qwen3-235b-a22b-2507, tencent/hy3 +5 more; vercel-ai-gateway: tencent/hy3.

## [1.48.1] - 2026-11-04

### Changed
- `self_handoff` now requires `next_step`: the first concrete action, or `wait`. With an action, the new session is told to resume at once and not ask the user for a go-ahead; with `wait`, it waits for the user. Before, a bare "continue" made new sessions stop and ask which step to do first.
- **Model catalog regenerated**: added `opencode/crouton-alpha-free` (+1 on aggregators); pricing/limits changed for openrouter: google/gemma-4-26b-a4b-it, moonshotai/kimi-k3, nvidia/nemotron-3.5-super-vl, openai/gpt-oss-120b, openai/gpt-oss-20b, ~moonshotai/kimi-latest.

## [1.48.0] - 2026-11-03

### Added
- **Read-only session stores (`sessionStores`).** Global `settings.json` `"sessionStores": [{"path": "~/fir-traces/zbox", "label": "zbox"}]` (or `FIR_SESSION_STORES=label=path,...`) adds other hosts' synced session archives. `/resume`, `fir --resume`, ACP `session/list`/`resume`, `observe_session all=true` and the `recall` skill now see them, labelled; resuming one forks it into the local store and nothing is ever written inside an archive.
- **`fir sessions list|dirs|search`** — line-oriented (TSV or `--json`) listing of sessions across all stores, the store set, and a regexp search over bookmarks then transcripts, newest first.
- Extensions get `FIR_BIN` (the running fir binary) so they can call back into the CLI.

### Changed
- **Model catalog regenerated**: added 2 aggregator model(s); removed 1 aggregator model(s); 13 model(s) with changed pricing/limits (openrouter: deepseek/deepseek-v4.1-flash, google/gemma-4-26b-a4b-it, minimax/minimax-m3.1-flash, openai/gpt-oss-20b, qwen/qwen3-235b-a22b-2507, tencent/hy3, tencent/hy4-preview, z-ai/glm-5.3-flash; opencode-go: deepseek-v4-pro; vercel-ai-gateway: inclusionai/ling-3.1-flash-1019; +3 more).
- `fir sessions list` prints tab-separated records (`store modified id msgs path cwd name first_message`) instead of a table; it covers every store.

### Fixed
- `~/` paths in the `skills`, `extensionPaths` and `themes` settings arrays are expanded; they were silently ignored.
- Session lookups by id no longer treat `bookmarks-<id>.jsonl` / `<id>.jsonl.state.jsonl` as transcripts (an id could resolve as ambiguous).

## [1.47.3] - 2026-11-02

### Fixed

- Plans no longer go stale in long runs: `plan-nudger` again counts turns since the last `plan` call and, every 3 turns with the plan unfinished, injects `Plan N/M, stale K turns. Update it now.` mid-run (no side query). Wording picked by a behaviour benchmark: stale-plan score 50% → 100% on claude-haiku-4-5.

### Changed

- kfet/agent v0.6.2: the plan tool description and result no longer promise reminders or stagnation tracking (`next_update_in`, `progress_metric`); the extension owns its own wording.
- **Model catalog regenerated**: 3 model(s) with changed pricing/limits (openrouter: google/gemma-4-26b-a4b-it, openai/gpt-oss-120b, ~moonshotai/kimi-latest).

## [1.47.2] - 2026-11-02

### Changed
- **Node SDK tests run under bun.** `make test-node-sdk` prefers bun and falls back to node; CI now installs bun.
- **Model catalog regenerated**: 3 model(s) with changed pricing/limits.

## [1.47.1] - 2026-11-02

### Fixed
- **auto-namer no longer names sessions after a chat reply.** When the naming model answered the conversation instead of naming it, the sanitiser stripped the spaces and set the whole sentence as the session (and tmux window) name. Spaces now become hyphens, and replies that are questions, longer than 4 words or longer than 40 characters are rejected. The naming prompt is shorter and tells the model not to reply to the conversation.

### Changed
- **Model catalog regenerated**: 3 model(s) with changed pricing/limits (openrouter: google/gemma-4-26b-a4b-it, openai/gpt-oss-120b, ~moonshotai/kimi-latest).

## [1.47.0] - 2026-11-02

### Fixed
- **`wt` agent sessions close when the agent exits.** `spawn.sh` no longer chains `exec $SHELL` after fir, so finished agents stop leaving idle shell sessions that pile up (and that tmux-resurrect restored). `gc.sh` still sweeps windows left by older spawns.

### Changed
- **Model catalog regenerated**: added `opencode/pulse-alpha-free` (+3 on aggregators); removed 3 aggregator model(s); 14 model(s) with changed pricing/limits.

### Added
- **`wt/scripts/reap-idle.sh`** closes every tmux session whose panes are all idle shells — leftovers from before the fix above, and sessions tmux-resurrect restored. Dry run by default, `--reap` to act; never closes an attached session or its own.

## [1.46.4] - 2026-11-01

### Changed
- **provider-usage: no more prompt pressure.** The section no longer tells the agent to "not start heavy work"; burst alerts are dropped from the prompt (they stalled subagents).

## [1.46.3] - 2026-11-01

### Changed
- **Model catalog regenerated**: 8 models with changed pricing/limits (openrouter: gpt-oss-120b, gpt-oss-20b, qwen3.8-27b, glm-5.3, glm-5.3-flash, deepseek-flash-latest, deepseek-v4-flash-latest, glm-flash-latest).
- Recall skill now triggers before the agent denies a capability ("we patched X", "can't you X") and greps sibling repo docs; default system prompt tells agents to run recall first.

## [1.46.2] - 2026-10-31

### Fixed
- **OAuth login from another fir process no longer 401s a running session ("invalid x-api-key").** The model registry now rebuilds when auth.json's credential set changes on disk (new default credential or new account slot), and each prompt re-resolves the session model, so the OAuth token is sent as `Authorization: Bearer` instead of `x-api-key`.

### Changed
- **Model catalog regenerated**: removed 4 aggregator models (openrouter: poolside laguna-s-2.1, laguna-xs-2.1 and their :free variants); 13 models with changed pricing/limits (openrouter: deepseek-flash-latest, deepseek-pro-latest, deepseek-v4-flash-latest, deepseek-v4-pro-0813, minimax-m3.1-flash, kimi-latest, qwen3.8-27b, hy3, hy4-preview, glm-4.7, +3 more).

## [1.46.1] - 2026-10-31

### Changed
- **Model catalog regenerated**: 5 models with changed pricing/limits (openrouter: glm-5.3-flash, deepseek-flash-latest, deepseek-v4-flash-latest, kimi-latest, glm-flash-latest).

### Fixed
- ACP: a non-retryable provider rejection (HTTP 401/402/403, e.g. "402 Budget exceeded") now fails the `session/prompt` with a JSON-RPC error (401 → AUTH_REQUIRED) instead of ending the turn with the error as answer text.
- **CI on release commits**: the distkit asset-parity test skips while the new release has no assets yet, instead of failing during the upload window.

## [1.46.0] - 2026-10-31

### Added
- **Agent Plugins v1.0.0 support.** `fir install <path|git>` on a package with `plugin.json` loads it as an [Agent Plugin](https://agent-plugins.org/specification): validated manifest, `skills/*/SKILL.md` skills, and `mcp.json` MCP servers (stdio, streamable-http, sse) as the lowest MCP config layer, with `PLUGIN_ROOT`/`PLUGIN_DATA`, path containment and per-component failure isolation. Meets the client conformance checklist. Guide: `docs/agent-plugins.md`.
- **MCP config: `cwd` and `headers`.** Stdio servers can set a working directory; HTTP servers can send fixed headers (same origin only; fir-generated headers win).

### Changed
- **Model catalog regenerated**: removed 1 aggregator model; 10 models with changed pricing/limits (deepseek-flash-latest, minimax-m2.5, minimax-m3.1-flash, kimi-latest, qwen3.6-27b, tencent hy3, hy4-preview, glm-5.3, glm-5.3-flash, +1 more).

## [1.45.3] - 2026-10-31

### Fixed
- **CI tree-clean check**: `zfsgen` no longer rewrites an embedded archive whose content is unchanged, so a different Go version's gzip bytes no longer dirty the tree.

## [1.45.2] - 2026-10-30

### Changed
- **provider-usage reports only the account in use.** Status bar, prompt section and quota warnings follow the session's provider slot: the default Anthropic account, an extra account (`anthropic#<id>`, with its own cache, header feed and warnings), or Poe. Other providers get nothing. Re-checked every cycle, so a model switch takes effect.
- **Model catalog regenerated**: 6 models with changed pricing/limits.

## [1.45.1] - 2026-10-30

### Fixed
- **Builtin extensions no longer write into project repos.** `ctx` (`ctx-state.json`) and `poe_auth` (memo) wrote to `<cwd>/.fir/`, creating the dir in repos; they now use the new SDK `fir_ext.state_path()` (global dir). `aside` config writes use new `fir_ext.config_write_path()`: the existing file's tier, else global — never a new project `.fir/`.

### Changed
- **Model catalog regenerated**: added `mistral/mistral-large-4-0-8` (+1 on aggregators); removed 1 aggregator model; 21 models with changed pricing/limits.

## [1.45.0] - 2026-10-29

### Added
- Remote model switch: `fir send <id> --model provider/id`, `send_session(model=…)`; observe socket op `set_model` replies with the result; `/model provider/id` typed in interactive `fir send` / `fir observe --interact`.

### Fixed
- Extension `set_model` now resolves the full catalog model (API, base URL, limits) and refuses unknown models instead of installing a provider+id skeleton.
- Handoff: the briefing now says the previous agent wrote it, not the user, and the continue prompt is marked as fir machinery. Children no longer pass the parent's own rules on as "user orders".

### Changed
- Model catalog regenerated: removed 1 aggregator model; 15 models with changed pricing/limits.

## [1.44.1] - 2026-10-29

### Changed

- Model catalog regenerated: added `mistral/deepseek-v4-1-flash-1017` (+2 on aggregators); removed `opencode/nemotron-3-ultra-free` (+7 on aggregators); 22 models with changed pricing/limits.

### Fixed

- ACP: a `session/prompt` that arrives while a cancelled run is still unwinding now waits for the run to end and gets its own turn. Before, it was queued as a follow-up, answered at once with an empty `end_turn`, and then drained into the aborted run as an empty assistant message, so a mid-turn chat message was never acted on. Slash commands sent over ACP now also wait for the running turn to end.

## [1.44.0] - 2026-10-28

### Added

- `fir update` now checks the downloaded binary against the release's `checksums.txt` and refuses to install a corrupt or truncated download.

### Changed

- Built-in model catalog is now a flate-compressed JSON blob (`pkg/ai/models_catalog.bin`) decoded lazily on first use instead of ~1500 Go struct literals; binary ~0.6 MB smaller, registry contents identical (golden-tested).
- Embedded skills, builtin extensions and SDK stubs are now stored as gzip archives (`pkg/zfs`), and SDK test files are no longer embedded; binary ~1.1 MB smaller.
- Model catalog regenerated: pricing/limits changed for openrouter: kimi-k3, glm-5.2, ~deepseek-flash-latest, ~kimi-latest, ~glm-flash-latest.
- Self-update no longer depends on go-selfupdate (go-github, xz, bzip2, oauth2): a small stdlib implementation does release lookup, platform asset selection and atomic replace with rollback; binary ~1.3 MB smaller.

## [1.43.2] - 2026-10-28

### Fixed

- **`self_handoff` no longer hands off twice.** The message that started the handing-off turn is carried with a note that the handoff already happened, so the new session answers it instead of handing off again.
- **`self_handoff` carries a repeated message.** Carry-at-most-once now tracks each message, not its text, so a later message that repeats an earlier one (e.g. "continue") is still carried.
- **`self_handoff` keeps message order.** A message that arrives while the handoff is unwinding is carried after the messages queued before it, not ahead of them.

### Changed

- **`ship-it` / `ship-wt`: the review-and-fix loop is mandatory.** An urgent or "quick" brief, or a small diff, no longer waives it.
- Model catalog regenerated: added `amazon-bedrock/{global.,us.,}openai.gpt-6.1-terra`; pricing/limits changed for openrouter: deepseek-v4.1-flash-1017, deepseek-v4-pro-0813, gemma-4-26b-a4b-it, kimi-k3, kimi-latest, nemotron-3-super-120b-a12b, glm-5.2, glm-5.3-flash.

## [1.43.1] - 2026-10-28

### Fixed

- **`self_handoff` no longer loops.** A carried user message is carried at most once, so a message asking for a handoff no longer re-triggers it in every new session.

### Changed

- Model catalog regenerated: 4 models with changed pricing/limits.

## [1.43.0] - 2026-10-28

### Added

- **Context provenance (`ctx`)**: core logs every prompt chunk (system prompt, AGENTS.md, sections, lessons, skills index, tool schemas, skill reads, tool results, user msgs) per provider call to `ctx-<session>.jsonl` and tags chunks ≥100 tokens with a stable `[ctx:<addr>]` (provider copy only, cache-safe); the builtin `ctx` extension adds the `ctx_used` cite tool, a `ctx` observable card, `/ctx` cross-session report, and a periodic per-model trim/dedupe review prompt (proposals only, pinned chunks exempt).

### Changed

- **Model catalog regenerated**: 4 model(s) with changed pricing/limits (amazon-bedrock: amazon.nova-2-lite-v1:0; openrouter: moonshotai/kimi-k3, moonshotai/kimi-k3.1-pro, z-ai/glm-5.3-flash).

## [1.42.2] - 2026-10-28

### Fixed

- `self_handoff` no longer drops the user message that started the turn: unanswered user messages (after the last text answer) are carried into the new session after the handoff prompt and ahead of queued messages, in every mode; the notice now reads "N unanswered message(s) carried into the new session".

### Changed

- **Model catalog regenerated**: added `amazon-bedrock/au.anthropic.claude-sonnet-5-5`, `azure-openai-responses/gpt-6.1-terra`, `github-copilot/gpt-6.1-terra`, `huggingface/MiniMaxAI/MiniMax-M3.1-Flash`, `openai/gpt-6.1-terra` (+7 on aggregators); removed `opencode/deepseek-v4-flash` (+8 on aggregators); 33 model(s) with changed pricing/limits.

## [1.42.1] - 2026-10-26

### Fixed

- Context prepended by extensions now reaches the model on the run it lands in: `session_start` is awaited (bounded 5s, logged) before a queued first prompt is dispatched (`fir -p`, ACP `session/prompt`, interactive initial prompt, wt briefs), and a `PrependContext` during a run is delivered as a `[SYS_EXT]` user message before the next request (after tool calls, or ahead of a steer or follow-up), or appended at agent_end — never forcing a turn or touching tool results (agent v0.6.1 `AppendContext`).

### Changed

- **Model catalog regenerated**: pricing/limits changed for openrouter: deepseek/deepseek-v4-flash-0731, deepseek/deepseek-v4-pro, qwen/qwen3.6-27b, tencent/hy3, tencent/hy4-preview, ~deepseek/deepseek-pro-latest, ~deepseek/deepseek-v4-flash-latest, ~moonshotai/kimi-latest, ~z-ai/glm-flash-latest.

## [1.42.0] - 2026-10-25

### Added

- ACP: generic MCP data passthrough (`dev.fir.mcp/v1`) for client-side MCP Apps — tool-call `_meta` with tool/result `_meta` and `structuredContent`, `resource`/`resource_link` blocks kept, and `_fir/mcp/resources/read` / `_fir/mcp/tools/call` methods on the session's MCP connections. See `docs/acp-mcp-passthrough.md`.

### Changed

- **Model catalog regenerated**: pricing changed for openrouter: ~z-ai/glm-flash-latest.
- ACP: live tool-call `rawOutput` now uses the `session/load` replay shape (`content`/`isError`/`details`, image `data`/`mimeType` included) instead of Go field names, and live results show their text content.

## [1.41.0] - 2026-10-25

### Added

- Extensions receive provider HTTP response headers: `response_headers` (lowercase, credential/cookie headers removed) on `message_end` and `provider_error`, captured for every built-in HTTP provider; extension providers can report theirs via `provider.stream.event`.
- provider-usage reads account-wide Anthropic quota from `anthropic-ratelimit-unified-*` response headers: fresher shared cache, endpoint polled every 30 min while headers are fresh, a reading time-series, and a burst warning when 5h utilization jumps ≥3 points in 10 min.

### Changed

- **Model catalog regenerated**: pricing changed for amazon-bedrock: amazon.nova-2-lite-v1:0.
- claude-usage skill prefers the header-fed cache; `--cached` reports the age of header and endpoint readings.

## [1.40.3] - 2026-10-25

### Fixed

- Test flake: `TestManager_SetSetStatusFn_PropagatesToRunningBridges` ignores set_status from other (builtin) extensions.

### Changed

- `self_handoff` inlines a digest of the parent's bookmark notes (UTC time + note, last 40) into the briefing footer, not just the file path; `bookmark` tool description now says so.

## [1.40.2] - 2026-10-25

### Changed

- Model catalog regenerated: added `opencode-go/gemini-4-argon`, `opencode-go/iceman-contributor-free` (+1 on aggregators); removed `opencode-go/gemini-4-argon-contributor` (+2 on aggregators); 6 models with changed pricing/limits.
- Docs/skills: extension discovery requires the exec bit + frontmatter; disable an extension with `chmod -x` (renaming the file still loads it).

## [1.40.1] - 2026-10-24

### Fixed

- wt skill: spawn each agent in its own detached tmux session so an unrelated `tmux kill-session` cannot kill it.

### Changed

- Model catalog regenerated: pricing/limits changed for openrouter: deepseek/deepseek-v4-pro, ~z-ai/glm-flash-latest.

## [1.40.0] - 2026-10-24

### Changed
- `provider-usage` extension is enabled by default again (TUI + ACP). The April concern (always-on API polling) is fixed: one fetch per 5 min shared across all sessions, and every failure (not just 429) now backs off exponentially. It also re-reads the OAuth token each cycle, so it no longer goes 401 after fir refreshes the token. Disable with `{"enabled": false}` in `provider-usage.json`
- **Model catalog regenerated**: added `opencode-go/kimi-k3.1-pro` (+4 on aggregators); 12 models with changed pricing/limits.

### Added
- `provider-usage` health alerts, announced exactly once: usage data stale beyond `stale_after_seconds` (default 600) or token rejected (401/403); Anthropic OAuth token left unrefreshed past `refresh_grace_minutes` (refresh token failing); optional `login_max_age_days` login-age warning. Warning levels configurable via `warn_levels` (default `[80, 95]`)

## [1.39.0] - 2026-10-23

### Added
- MCP server health: per-server state (ok/connecting/needs_auth/token_expired/error/disabled) with config source, last error, tool count and fix command; a core `[section=mcp]` lists only unhealthy servers so the agent never mistakes a configured-but-unauthenticated server for a missing one; `agent_introspect` gains `mcp.servers`; extensions get an `mcp_state` event; `/mcp reload <server>`; `"disabled": true` server config key

### Changed
- **Model catalog regenerated**: added `mistral/zai-glm-5-3-flash`, `opencode-go/minimax-m3.1-flash` (+5 on aggregators); removed 11 first-party models incl. older `mistral/devstral-*` and `mistral/mistral-large-2411` (+35 on aggregators); 29 models with changed pricing/limits.

## [1.38.1] - 2026-10-22

### Changed

- **The print-mode background-job note forbids detaching** (agent v0.5.2): "Do not detach it (no setsid, nohup, tmux, at)." In an A/B test, gpt-5.5 no longer escapes the session with `setsid` on delayed tasks.

## [1.38.0] - 2026-10-22

### Fixed

- `wait` and `pipe` now yield to a steer (`fir send <id> '!msg'`, deliver_as=steer): wait returns `outcome=interrupted` with a resume handle within ~1s, pipe stops between steps, and the agent sees the steer. Previously both ran to their own cap.
- Go extension SDK `GetSessionID` read the wrong result key and always returned "".

### Added

- Extension bridge method `pending_steers` (Python `ctx.pending_steers()`, Go `ctx.PendingSteers()`) so long-running tools can yield to queued steers.

### Changed

- **Model catalog regenerated**: removed `opencode-go/longcat-2.5-preview-free`, `opencode/longcat-2.5-preview-free`; changed pricing — openrouter: z-ai/glm-5.3-flash, ~z-ai/glm-flash-latest.

## [1.37.1] - 2026-10-22

### Changed

- **Tighter bash tool prompt text** (agent v0.5.1). In `-p`/json print mode, the background-job note now says that the session ends after this turn, so the job will die, and suggests running in the foreground with a larger timeout. In an A/B test, opus now waits out "in 2 minutes create x" instead of leaving a job that gets killed.

## [1.37.0] - 2026-10-22

### Fixed
- **`aside` escalation no longer returns tool-call text as advice.** A reply that is only tool calls — native tool_use blocks or `<invoke>`/`<function_calls>` markup written as text — is rejected, retried once, then advances the chain; it is never returned as an answer. No-tool side queries now end with "Answer in text. You cannot call tools." (requests already carried no tool schemas).
- **Redacted-reasoning advisor errors no longer blame a "content policy" or tell the caller to rephrase.** They state the failure mode and what was tried; the cause is reported as not established.

### Added
- **Thinking-off advisor fallback:** the default advisor chain appends one non-adaptive reasoning model (Opus 4.x / Sonnet, effort `off`) when every flagship reasons adaptively, so a redacted-reasoning failure has a candidate that can really run with thinking off. Explicit chains can add one as the last entry.
- **Every advisor/delegate attempt failure is logged to the doctor log** as an `advisor_failure` record with a `kind` (redacted, empty, overloaded, tool_calls_only, …), including failures a later candidate recovered from; `doctor_summary` counts them by kind.

### Changed

- Model catalog regenerated: 10 aggregator models added, 2 removed, 5 with changed pricing or limits.
- **bash background jobs use an in-memory pipe and a job id** (agent v0.4.0). Temp log files are gone. A call that leaves processes running returns `[background job <id>: …]`. `bash job=<id>` reads the job's status and new output (1MB ring), `job=<id>, kill=true` stops it, and `jobs=true` lists jobs. Jobs are still killed when the session ends. A/B-tested against a separate `jobs` tool, which got less use.

## [1.36.2] - 2026-10-22

### Fixed

- Flaky `TestBridge_CallHook_ActivityExtendsTimeout`: wider hook timeout and activity gaps so CI load cannot starve it.

### Changed

- `bash` tool (agent v0.3.0): background jobs (`cmd &`, `nohup cmd &`) now survive the call instead of being killed with the process group; the result reports their pids and log file. fir kills them when it exits or before `/reexec`. Logs are capped at 50MB, at most 10 jobs run at once, and logs live in a per-process dir whose stale siblings are cleaned up.
- Model catalog: added aggregator models `recursive/flint-v1.0:free`, `deepseek-v4-pro-0813-ds`, `spacexai/grok-voice-3.0`; removed 6 aggregator models; 18 models with changed pricing/limits.

## [1.36.1] - 2026-10-21

### Fixed

- Data race between extension hook installation and MCP server startup reading session hooks.
- `fir observe` no longer reports a working session as `crashed` when only its observe extension died or its socket stopped answering. `crashed` now means the fir host (`host_pid`) is dead; the other case is the new `observe-lost` status (listed by default, explained by `--status`, `fir send` and `send_session`).

### Changed

- Model catalog: added `opencode/flint-40b-free`; pricing changed for opencode: gpt-6.1-sol; openrouter: deepseek/deepseek-v4-pro.

## [1.36.0] - 2026-10-21

### Added

- Builtin `prompt-optimize` skill for writing and fixing model-facing instructions.

### Changed

- **Model catalog regenerated**: added `huggingface/Qwen/Qwen3-8B`; removed 12 `github-copilot` models (incl. `claude-opus-4.7`, `gpt-5.4`, `gpt-5.5`, `gemini-3.x-flash`); 29 models with changed pricing/limits.

## [1.35.8] - 2026-10-21

### Fixed
- Restored the root `CHANGELOG.md` symlink that the v1.35.7 release commit replaced with a copy (v1.35.7's built-in `/changelog` lacked its own entry).

## [1.35.7] - 2026-10-21

### Added
- `make lint-shell` (part of `make all`/CI): `bash -n` + shellcheck over every tracked shell script; fixed all findings.

## [1.35.6] - 2026-10-21

### Changed
- **Model catalog regenerated**: added `google/gemini-pro-latest`, `opencode/muse-wonder-1.0`; removed 7 aggregator model(s); 19 model(s) with changed pricing/limits.

### Fixed
- **`aside`: tool-call-only side-query replies were returned as answers.** A reply with tool calls and no text is retried once with a "no tools available" instruction, then becomes an error — never the `[tool X …]` marker.
- **`aside` agentic `goal` mode: native tool_use replies ended the loop as the answer.** Host-rendered `[tool X …]` markers now run as tool calls when allowlisted and are refused (loop continues) otherwise.
- **`aside` schema promised read/glob/grep/ls** even when the session registers fewer; descriptions now say the subset present this session.
- **`aside` `mode: strong` fell back to self when `strong_advisor` was unset.** The default strong advisor chain (Fable first, live strongest-first) now runs; only an explicit `"off"` disables it, and messages no longer tell agents to edit aside.json.

## [1.35.5] - 2026-10-20

### Changed
- **Model catalog regenerated**: added `huggingface/deepseek-ai/DeepSeek-V4.1-Flash-1017`, `opencode-go/minimax-m3.1-flash-free`, `opencode/minimax-m3.1-flash-free` (+12 on aggregators); removed `azure-openai-responses/gpt-5.2-chat-latest`, `azure-openai-responses/gpt-5.3-chat-latest`, `mistral/open-mistral-7b`, `mistral/open-mixtral-8x22b`, `mistral/open-mixtral-8x7b`, `openai/gpt-5.2-chat-latest`, `openai/gpt-5.3-chat-latest`, `opencode-go/space-bunny` +3 more (+2 on aggregators); 40 model(s) with changed pricing/limits.
- **`release` skill: Known pitfalls section** — covers GoReleaser 422 `already_exists` on re-tag (which skips the fir-dist mirror), unpinned `@latest` Python linters, the `.fir/extensions`/`CHANGELOG.md` symlinks, and fleet-deploy rules (enumerate hosts, check model pins).

## [1.35.4] - 2026-10-17

### Changed
- **Model catalog regenerated**: added opencode/opencode-go free models (beam-free, deepseek-v4.1-flash-free, glm-5.3-flash-free, +13 on aggregators); removed 11 opencode(-go) models (+6 on aggregators); 38 models with changed pricing/limits.

### Fixed
- **TUI: Enter in slash-command arguments submits what you typed** — e.g. `/mcp ` + Enter no longer applies the highlighted (not yet accepted) menu item. Tab still accepts a suggestion; Enter still completes a partial command name.

## [1.35.3] - 2026-10-14

### Changed
- **Model catalog regenerated**: 3 models with changed pricing/limits (amazon-bedrock: amazon.nova-2-lite-v1:0; openrouter: deepseek v4.1 flash, glm-5.x).

### Fixed
- **GitHub releases now carry highlights** — the release body on kfet/fir and kfet/fir-dist is the version's CHANGELOG section plus the compare link (`scripts/release-notes.sh`), not just the compare link.

## [1.35.2] - 2026-10-14

### Fixed
- **CI: `ty` invalid-mutable-override in `openrouter_auth_test.py`** — the handler narrows `self.server` with `isinstance` instead of re-annotating the attribute.
- **Flaky `TestMCPOAuth_PinnedRedirectURI` under `-race`** — retries with a fresh port when the released port is grabbed before the callback server binds it.

### Changed
- **Model catalog regenerated**: added `github-copilot/gemini-4-argon` (+4 on aggregators); removed 1 aggregator model; 17 models with changed pricing/limits.

## [1.35.1] - 2026-10-13

### Changed
- **Model catalog regenerated**: added `google/gemini-4-argon`, `opencode-go/cat-jam-free`, `opencode/gemini-4-argon` (+5 on aggregators); removed 4 aggregator model(s); 20 model(s) with changed pricing/limits (openrouter: deepseek v4 flash/pro, kimi-k3, glm-5.3-flash, qwen3.5-35b-a3b, hy3, ling-3.1-flash, +more).

### Fixed
- **Bedrock requests now go to the resolved region's endpoint.** The model catalog hardcoded the us-east-1 endpoint on all 194 Bedrock models, so an account set to another region (`fir login bedrock --region`, `AWS_REGION`, or the profile's region) signed for that region but called us-east-1, and every request failed with `Credential should be scoped to a valid region`. Catalog Bedrock models no longer carry a base URL; the endpoint is derived from the resolved region, including for bearer-token accounts, and `AWS_ENDPOINT_URL_BEDROCK_RUNTIME` is now honoured. A custom `models.json` baseUrl still wins.

## [1.35.0] - 2026-10-13

### Changed
- **Model catalog regenerated**: added `opencode/cat-jam-free`; 6 model(s) with changed pricing/limits (amazon-bedrock: amazon.nova-2-lite-v1:0; openrouter: deepseek v4 flash/pro, gemma-4-26b variants).

### Removed
- ACP `-32010 session_needs_reload`: a resumed session no longer waits up to 30s for client MCP servers and no longer fails when one is down; like config servers, they connect in the background and are advertised from saved tool schemas (calls return a tool error until connected).

### Fixed
- A session resumed with no MCP servers configured forgets the saved tool schemas of removed servers, so a later server reusing the name does not advertise stale tools.

## [1.34.1] - 2026-10-13

### Changed
- **Model catalog regenerated**: 4 model(s) with changed pricing/limits (amazon-bedrock: amazon.nova-2-lite-v1:0; openrouter: deepseek v4 flash/pro variants).

### Fixed
- ACP: a session resumed after an idle reap now sends a byte-identical request prefix, so the prompt cache hits. Context injected by extensions (`ctx.prepend`, e.g. watchers at session_start) is saved in the transcript at its original position and not injected twice. MCP tool schemas are saved per server and advertised from saved state while a server is still connecting or down (calls return a tool error), so a late-connecting server no longer rewrites the cache on the second call of every resumed turn.

## [1.34.0] - 2026-10-13

### Added

- Builtin skills `recall` (cross-session recall over bookmarks/transcripts, ranked by repo incl. worktrees) and `orient` (seed an `orient:` repo-map bookmark); `wt`, `ship-wt`, `acp-shepherd` children run `recall` first

## [1.33.1] - 2026-10-13

### Changed
- **Model catalog regenerated**: added 54 aggregator model(s); removed 15 aggregator model(s); 29 model(s) with changed pricing/limits.
- ACP: the default idle-session reap is now 90m (was 15m). It must stay above the 1h prompt-cache TTL. A reap restarts the session in a new process, and that loses the whole cached prefix. At 15m most 15-60 min reply gaps paid a full history rewrite, so the 1h cache from 1.29 cost more than it saved.

## [1.33.0] - 2026-10-10

### Changed
- **Model catalog regenerated**: added `huggingface/MiniMaxAI/MiniMax-M1-80k`, `huggingface/Qwen/Qwen3-VL-30B-A3B-Instruct` (+1 on aggregators); removed 12 aggregator models; 27 models with changed pricing/limits.

### Added
- **`provider-usage` in ACP mode.** The provider-usage extension now runs in ACP sessions and warns early when a quota window crosses 80% / 95% (system section plus a one-time announcement per reset window).

## [1.32.0] - 2026-10-09

### Changed
- **Model catalog regenerated**: added 3 aggregator models; 23 models with changed pricing/limits (aggregators: openrouter, vercel-ai-gateway).

### Added
- **Strong-advisor mode for `aside` escalation.** New `mode` (`auto`/`self`/`strong`), `refs` and `high_stakes` params: `strong` routes to the `strong_advisor` model from `aside.json` on a composed brief (task + recent turns + referenced turns + question) held in an append-only, prompt-cache-stable thread per session and model; `auto` picks strong deterministically (user asked, high stakes, or self already consulted on the same problem). Unset config falls back to self with a note.
- **`side_query` `messages` param.** Extensions can run a side query on a caller-supplied thread instead of the session transcript (`[]` = context-free).

## [1.31.2] - 2026-10-08

### Changed
- Model catalog regenerated: 7 models with changed pricing/limits (openrouter: deepseek/deepseek-v4.1-flash, deepseek/deepseek-v4-flash, deepseek/deepseek-v4-flash-0731, ~deepseek/deepseek-v4-flash-latest, moonshotai/kimi-k3, ~moonshotai/kimi-latest, ~z-ai/glm-flash-latest).

### Fixed
- **Messages queued during a `self_handoff` are no longer lost.** The handoff aborted the running turn, which drained the follow-up/steer queues into the old history — and the new session then erased it. The queues are now taken off the agent (new `Agent.TakeQueues`, kfet/agent v0.1.4) before the abort and re-queued on the new session after the handoff prompt, steer first, in original order, with one line "N queued messages carried into the new session". Covers both interactive and ACP mode. `/new` and `Ctrl+N` still start clean but now report "Discarded N queued messages" instead of dropping them silently.

## [1.31.1] - 2026-10-08

### Changed

- Model catalog regenerated: 7 models with changed pricing/limits (openrouter: deepseek/deepseek-v4-flash, deepseek/deepseek-v4-flash-0731, deepseek/deepseek-v4-pro, moonshotai/kimi-k3, z-ai/glm-5.3, ~deepseek/deepseek-v4-flash-latest, +1 more).
- Builtin slash commands now come from one mode-neutral registry (`pkg/slashcmd`): `/mcp` (+ `reload`/`login`/`logout`), `/login`, `/logout`, `/name`, `/skills` (+ `list`/`install`), `/export`, `/share` and `/sections` run the same code in TUI and ACP; `/help`, autocomplete and ACP `available_commands` are generated from it, and a parity test fails when a command exists in one mode without a mode-only mark.
- TUI gains `/login <provider-id>`, `/logout <provider-id|all>`, `/skills install --user/--force`, the `/share` preview link and `/mcp reload` collision reporting; ACP gains `/help`, `/name` without args, and the TUI's `/skills` column layout. `/logout` lists every non-MCP credential in both modes; result wording is unified (e.g. "Logged out from X.", "MCP servers reloaded.").
### Added

## [1.31.0] - 2026-10-08

### Removed
- **`google-gemini-cli` provider.** Google retired Gemini CLI / Code Assist for individuals on 2026-06-18; the `gemini-cli-auth` builtin extension, its models and `fir login` entry are gone. Use `google-antigravity`. A stored `google-gemini-cli` credential is harmless and is flagged in `fir login list` with a `fir logout` hint.

### Changed
- **Model catalog regenerated**: added 1 aggregator model; removed 1 aggregator model; 6 models with changed pricing/limits.

## [1.30.4] - 2026-10-08

### Changed

- Model catalog regenerated: added `opencode-go/step-5-preview-free`, `opencode/step-5-preview-free`; removed `opencode/fledge-alpha-free` (+1 on aggregators); 19 models with changed pricing/limits.

### Fixed

- ACP mode now supports `/mcp login <server>` and `/mcp logout <server>`; previously `/mcp login slack` replied `MCP server "login slack" not found.`

## [1.30.3] - 2026-10-08

### Fixed
- **A model with `reasoning: false` got a `thinking` parameter.** fir no longer sends one. Before, the Anthropic Messages path sent `thinking: enabled` to such a model (e.g. Haiku behind Bifrost), and `--thinking off` did not help on the retry.

### Changed
- **Model catalog regenerated**: added `github-copilot/claude-haiku-5.5` (+1 on aggregators); removed 1 aggregator model; 24 models with changed pricing/limits.

## [1.30.2] - 2026-10-08

### Fixed
- **`fir --resume <file> -p '...'` wrote the turn to a new session file.** It now opens `<file>` and appends to it; `--resume --at` still forks into a new child.

## [1.30.1] - 2026-10-08

### Added
- **Claude Haiku 5.5** (`claude-haiku-5-5`) on Anthropic, Bedrock (`anthropic.`/`us.`/`eu.`/`au.`/`jp.`/`global.`) and aggregators: 1M context, 128k output, vision, adaptive thinking with low…max effort incl. xhigh, server-side compaction; $0.10/$0.50 in/out, $0.01 cache read, $0.125 cache write (≤100k-prompt rates; fir has no tiered pricing).

### Changed
- **Claude Sonnet 5.5 cache-read price** lowered to $0.10/M (was $0.20/M) across all catalog entries.
- **Model catalog regenerated**: 9 model(s) with changed pricing/limits (Sonnet 5.5 cache read; Haiku 5.5 adaptive/effort/compaction flags).

### Fixed
- **Claude 5-generation models (Opus/Sonnet/Haiku 5.x, Fable/Mythos 5) now offer and send `xhigh`/`max` thinking** — `SupportsXhigh`/`SupportsMax` and Bedrock adaptive-thinking detection only knew 4.x IDs, so `--thinking xhigh|max` was clamped to `high` and Bedrock gen-5 models used budget thinking.

## [1.29.1] - 2026-10-08

### Fixed
- **Anthropic 1h cache writes were priced at the 5m rate.** fir now reads `usage.cache_creation.ephemeral_1h_input_tokens` and prices that share at 2x input (5m writes stay at 1.25x); the `cacheWrite` token total is unchanged.

### Changed
- **Model catalog regenerated**: added Claude Haiku 5.5 (anthropic, amazon-bedrock incl. regional), `mistral/codestral-2508` +8 more (+6 on aggregators); removed 3 aggregator models; 23 with changed pricing/limits.

## [1.29.0] - 2026-10-07

### Added
- **Anthropic: each turn's user message is cached with a 1h TTL in interactive sessions (TUI, ACP).** Replies after a >5m pause no longer re-write the whole history (replay of 1,159 relay sessions: −9.4% input cost). The tail keeps its 5m breakpoint; the previous turn's anchor is also marked so a long tool loop cannot push it out of the 20-block lookback. Print mode is unchanged. Disable with `"turnCache1h": false` or `FIR_TURN_CACHE_1H=0`; `-vv` now traces raw Anthropic usage including `ephemeral_1h_input_tokens`.

### Changed
- **Model catalog regenerated**: added `amazon-bedrock/global.zai.glm-5.3`, `amazon-bedrock/us.zai.glm-5.3`, `opencode/exo-free`; removed 1 aggregator model(s); 20 model(s) with changed pricing/limits.

## [1.28.1] - 2026-10-07

### Changed
- Model catalog: added `mistral/mistral-large-4`, `opencode-go/space-bunny`, `opencode/mistral-large-4` (+3 on aggregators); removed `opencode-go/space-bunny-free`; 21 models with changed pricing/limits.
- `/changelog` shows the last 5 releases by default, with a footer when cut. `/changelog N` shows the last N; `/changelog all` shows everything. An empty `[Unreleased]` section is no longer shown.
- **Removed the builtin `aside-advisor` skill.** Its `[SYS_EXT]` description repeated the `aside` tool description in every system prompt, and agents rarely read its body. The escalation guidance now lives in the `aside` tool description. The `instructions` parameter now says the advisor already sees the session, so a brief must not recap it: escalation briefs were the longest sub-agent prompts in the traces (median 1.3k–3k chars), sent to the one sub-agent that already has full context.

## [1.28.0] - 2026-10-06

### Added
- **ACP: `session/prompt` responses report the turn's leaf entry in `_meta.leafId`**, accepted as `session/fork` `_meta.at` to fork exactly after that turn. Advertised as `agentCapabilities.promptCapabilities._meta.leafId`. Cancelled turns report the leaf they left; omitted when that leaf is a dangling tool call or the turn errored (error responses carry no result).

### Changed
- Model catalog regenerated: 11 model(s) with changed pricing/limits.

## [1.27.0] - 2026-10-06

### Added
- ACP: standard `session/fork` (advertised as `sessionCapabilities.fork`). Forks at the parent's forkable leaf by default, or at `_meta.at` (advertised as `fork._meta.at`); parent untouched, child history a byte-identical prefix. `at` on `session/load`/`resume` is now fir-only legacy.

### Changed
- **Model catalog regenerated**: 8 model(s) with changed pricing/limits (openrouter: deepseek/deepseek-v3.1-terminus, deepseek/deepseek-v3.2, deepseek/deepseek-v4-pro-0813, google/gemma-4-26b-a4b-it, moonshotai/kimi-k3, z-ai/glm-5.2, z-ai/glm-5.3, ~moonshotai/kimi-latest).

## [1.26.1] - 2026-10-05

### Fixed
- `fir observe -f` (and other CLI verbs) could still print "read from extension: file already closed" on Ctrl-C / SIGTERM when the pipe closed before EOF was read.

### Changed
- `release` skill: the catalog entry now names the models with changed pricing/limits (grouped by provider, at most 10). Entries back to 1.19.0 backfilled.
- **Model catalog regenerated**: removed 3 aggregator model(s); 16 model(s) with changed pricing/limits (openrouter: deepseek/deepseek-chat-v3-0324, deepseek/deepseek-v4-flash, deepseek/deepseek-v4-pro-0813, deepseek/deepseek-v4.1-flash, google/gemma-4-26b-a4b-it, moonshotai/kimi-k3, nvidia/nemotron-3.5-lightning, openai/gpt-5.6-sol-pro, qwen/qwen3.6-27b, z-ai/glm-5.2 +6 more).

## [1.26.0] - 2026-10-04

### Added
- **`fir observe` / `fir send` can drive a fir agent on another host over ssh, better than scraping its tmux screen.** `fir send <id> 'text'` takes the message as arguments (it used to fail with "unexpected extra argument"); piped stdin is sent as one message; `fir send <id> --wait` blocks until that turn ends and prints the agent's final reply (exit 1 if the turn failed, 124 on `--timeout`). Without a TTY, `fir observe <id>` prints a snapshot and exits (`-n N` for size, `-f` to follow), so `ssh host fir observe <id>` no longer hangs; `--status [--json]` and `--wait` give scripts the session state, and `fir observe --json` lists sessions as JSON.
- **Session status that matches what the TUI shows.** Core now publishes a `session/status` observable card from the agent loop, in order: `idle`, `running` (with the current tool), `error` (with the provider/auth error), `no-model` (with the startup "No models available…" notice). `fir observe`, `fir htop` and `observe_session` read it, and every snapshot starts with a status line. Before, a session that couldn't log in or had no model showed only `✎ thinking level changed`, and a busy session could be listed as `idle`.
- `observe_session` / `send_session` say they are local-only and give the exact `fir observe` / `fir send` commands to run over ssh for a session on another host; `rexec`/`rtmux`/`rput` and the `shepherd`, `acp-shepherd`, `tmux-observer`, `wt` and `self` skills now use that as the default loop, with screen capture only as a fallback.

### Fixed
- `fir observe` transcript rendering shows tool calls (`→ bash  make test`), tool results (`✓`/`✗` name, truncated) and failed turns (`✗ error: …`); they were blank lines before.
- `fir observe` no longer lists long-dead sessions as running after a reboot: liveness also probes the session's socket, since a reused pid made `kill -0` succeed.
- `fir observe --cwd <dir>` / `fir send --cwd <dir>` reach the verb again; fir's global `-C/--cwd` chdir flag had been swallowing them. `--cwd` matching also resolves symlinks (`/tmp` vs `/private/tmp`).
- Ctrl-C / SIGTERM / SIGHUP on a CLI verb such as `fir observe -f` exits cleanly instead of printing "Error: extension exited before returning a result".
- `fir observe` / `fir send` prefer the live session when a name, id prefix or `--cwd` also matches ended/crashed ones, so a re-spawned worker keeps its name instead of hitting "ambiguous match".
- `fir send --steer` / `--follow` (and the `!`/`+` sigils) to an idle session start a turn; they used to sit in a queue nothing drained.
- A prompt injected by `fir send` while the agent was just starting a run is queued as a follow-up instead of being dropped.

### Changed
- **Model catalog regenerated**: added `amazon-bedrock/eu.anthropic.claude-sonnet-5-5`, `amazon-bedrock/us.anthropic.claude-sonnet-5-5`; removed 1 aggregator model(s); 17 model(s) with changed pricing/limits (openrouter: deepseek/deepseek-chat-v3-0324, deepseek/deepseek-v4-flash, deepseek/deepseek-v4-flash-0731, deepseek/deepseek-v4-pro-0813, deepseek/deepseek-v4.1-flash, meta-llama/llama-3.3-70b-instruct, moonshotai/kimi-k3, qwen/qwen3.8-27b, tencent/hy3, tencent/hy4-preview +7 more).

## [1.25.1] - 2026-10-03

### Changed

- Model catalog regenerated: 8 model(s) with changed pricing/limits (openrouter: deepseek/deepseek-v4-flash-0731, moonshotai/kimi-k2.6, qwen/qwen3-30b-a3b-instruct-2507, ~deepseek/deepseek-flash-latest, ~deepseek/deepseek-pro-latest, ~deepseek/deepseek-v4-flash-latest, ~moonshotai/kimi-latest, ~z-ai/glm-flash-latest).
- `self` and `acp-shepherd` skills: "Subagent with context: fork yourself" recipe is now the default way to start a context-needing subagent.

## [1.25.0] - 2026-10-03

### Changed
- **Model catalog regenerated**: 7 model(s) with changed pricing/limits (openrouter: nvidia/nemotron-3.5-lightning, qwen/qwen3-30b-a3b-instruct-2507, qwen/qwen3-next-80b-a3b-thinking, tencent/hy3, tencent/hy4-preview, z-ai/glm-5.1, ~deepseek/deepseek-v4-flash-latest).

### Added
- **Fork a session at an entry, non-interactively.** `fir --resume <session> --at <entry-id>` (or `--session <path> --at <id>`) starts a child session branched at that entry — `/resume` + `/tree` in a fresh process — without writing the parent. ACP `session/load`/`session/resume` accept `at` (response `sessionId` names the child) and ACP `/resume` takes `--at`. Entries that leave a dangling tool call are rejected; the child replays a byte-identical prefix so prompt caches hit. `agent_introspect` now reports `session.leafId` and `session.forkAt`.

### Fixed
- A forked session (locked-file fork, `--at`) no longer copies the parent's ACP handle into its saved state, so the child cannot steal the parent's `sessionId` binding on its next save.
- A session branched with `--at` keeps the parent's recorded invocation, so resuming the branch restores the same model/tools.

## [1.24.5] - 2026-10-03

### Fixed
- **`TestStreamGoogle_ContextCancelled` could hang the race suite for 10 minutes** when the server never saw the client disconnect; the handler now also exits at test end.

### Changed
- **Model catalog regenerated**: added 1 aggregator model(s); 3 model(s) with changed pricing/limits (openrouter: deepseek/deepseek-v4.1-flash, ~deepseek/deepseek-flash-latest, ~moonshotai/kimi-latest).
- **Anthropic system prompt now sent as two cached blocks**: a stable prefix (core text, guidelines, skills list) and a per-session suffix (context files, appended prompts, date, cwd, host), each with its own breakpoint, so turn one of a fresh session hits the prompt cache instead of rewriting ~30k tokens. The volatile breakpoint is dropped when needed to stay within the 4-breakpoint limit.

## [1.24.4] - 2026-10-03

### Changed
- **Model catalog regenerated**: 9 model(s) with changed pricing/limits (openrouter: deepseek/deepseek-v3.1-terminus, deepseek/deepseek-v4-flash-0731, google/gemma-4-26b-a4b-it, inclusionai/ling-3.0-flash-fin, moonshotai/kimi-k2-thinking, nvidia/nemotron-3-ultra-550b-a55b, ~deepseek/deepseek-v4-flash-latest, ~moonshotai/kimi-latest, ~z-ai/glm-flash-latest).

### Fixed
- **ACP: config-file MCP servers survive session re-hydration.** A session restored by `session/prompt` (after an idle reap or agent restart) no longer loses every `mcp.json` / `mcp.d` server with "connect: context canceled" when that prompt returns.

## [1.24.3] - 2026-10-02

### Changed
- **Model catalog regenerated**: added `amazon-bedrock/in.anthropic.claude-haiku-4-5-20251001-v1:0`, `amazon-bedrock/in.anthropic.claude-opus-5`, `amazon-bedrock/in.anthropic.claude-sonnet-5`, `opencode/fledge-alpha-free`, `opencode/ling-3.1-flash-free` (+4 on aggregators); 18 model(s) with changed pricing/limits (openrouter: deepseek/deepseek-chat-v3-0324, deepseek/deepseek-v4-flash, deepseek/deepseek-v4-flash-0731, deepseek/deepseek-v4.1-flash, moonshotai/kimi-k2-thinking, moonshotai/kimi-k3, nvidia/nemotron-3.5-lightning, qwen/qwen3.5-35b-a3b, tencent/hy3, tencent/hy4-preview +8 more).
- **MCP: a server that connects after an earlier "connecting" notice is now reported as ready.**

### Fixed
- **TUI: Tab-accepting a slash subcommand now opens the next argument list** (e.g. `/mcp lo<Tab>` → `/mcp login ` shows the MCP server list), the same as typing the space by hand.

## [1.24.2] - 2026-10-01

### Changed
- **Model catalog regenerated**: 3 model(s) with changed pricing/limits (openrouter: moonshotai/kimi-k3, ~deepseek/deepseek-pro-latest, ~moonshotai/kimi-latest).
- **Session state is now an append-only history** (`<session>.jsonl.state.jsonl`, 0600): one timestamped full snapshot per actual change, fsynced, torn last line ignored on restore, capped at 1000 lines; a legacy `.state.json` is migrated automatically.

## [1.24.1] - 2026-10-01

### Changed
- **Session state is saved and restored universally, in every mode.** Model, thinking level, name, cwd, mode, client metadata and session-scoped MCP servers are saved next to each transcript (`<session>.jsonl.state.json`, 0600) and restored through one core path on `-c`/`--session`/`/resume`/ACP new/load/resume/rehydrate; new `SessionState` fields ride along automatically. ACP drops its private `acp-sessions/` store for a `sessionId` handle (old configs are migrated on first use). See `docs/session-restore.md`.
- **Model catalog regenerated**: added 1 aggregator model(s); 14 model(s) with changed pricing/limits (openrouter: deepseek/deepseek-v4-flash, deepseek/deepseek-v4-pro, deepseek/deepseek-v4-pro-0813, deepseek/deepseek-v4.1-flash, moonshotai/kimi-k2.6, moonshotai/kimi-k3, z-ai/glm-4.6v, z-ai/glm-5.2, z-ai/glm-5.3, ~deepseek/deepseek-flash-latest +4 more).

## [1.24.0] - 2026-10-01

### Changed
- **ACP sessions persist and restore their full setup.** cwd, client `mcpServers`, `_meta`, mode, transcript, model and thinking level are saved per session (0600, `<agentDir>/acp-sessions/`) and every path — new, load, resume, idle-reap rehydrate, rehydrate after restart — rebuilds through one function. Client values override the saved ones; configs untouched for 30 days are pruned. Replaces the MCP-only reap record from 1.23.1.
- **Model catalog regenerated**: added `amazon-bedrock/global.openai.gpt-6.1-sol`; removed 2 aggregator model(s); 20 model(s) with changed pricing/limits (openrouter: deepseek/deepseek-v4-flash, deepseek/deepseek-v4-flash-0731, deepseek/deepseek-v4-pro, deepseek/deepseek-v4-pro-0813, deepseek/deepseek-v4.1-flash, google/gemma-4-26b-a4b-it, minimax/minimax-m1, moonshotai/kimi-k2-thinking, moonshotai/kimi-k3, nvidia/nemotron-3.5-lightning +10 more).

### Added
- **ACP `session_needs_reload` error (-32010)** on a prompt when a restored client MCP server fails to start, so the client can `session/load` with fresh `mcpServers`.

## [1.23.2] - 2026-10-01

### Changed
- **release skill gains a docs step (2b)**: review repo docs each release; update or generate high-level docs — bigger diagrams, less words.
- **Model catalog regenerated**: added `amazon-bedrock/openai.gpt-6.1-sol`, `amazon-bedrock/us.openai.gpt-6.1-sol` (+1 on aggregators); 4 model(s) with changed pricing/limits (openrouter: google/gemma-4-26b-a4b-it, qwen/qwen3.8-27b, z-ai/glm-5.2, ~moonshotai/kimi-latest).

## [1.23.1] - 2026-09-30

### Fixed
- **ACP: client-supplied MCP servers survive idle reaping.** A session reaped by the idle reaper and re-hydrated by the next Prompt lost its `session/new` `mcpServers` (e.g. zulip-acp's `relay`), yielding `Tool mcp__relay__* not found`; the reap record now carries and re-applies them.
- **Data race in MCP tool registration** when several MCP servers finished starting concurrently (shared `prevMCPNames` slice); the callback is now serialised, and the lazily-created auto-reply state is published atomically.
- **`TestLoadDefaultConfigs_MissingFiles` no longer reads the real user `mcp.json`.**

### Changed
- **Model catalog regenerated**: added `amazon-bedrock/anthropic.claude-sonnet-5-5`, `amazon-bedrock/global.anthropic.claude-sonnet-5-5`, `amazon-bedrock/global.xai.grok-4.7`, `amazon-bedrock/us.xai.grok-4.7`, `anthropic/claude-sonnet-5-5`, `azure-openai-responses/gpt-6.1-sol`, `github-copilot/claude-sonnet-5.5`, `github-copilot/gpt-6.1-sol` +3 more (+17 on aggregators); removed `mistral/magistral-small` (+2 on aggregators); 44 model(s) with changed pricing/limits (cerebras: qwen-3.8-27b; mistral: codestral-latest, mistral-large-2512, mistral-large-latest, mistral-medium-2604, mistral-medium-latest, mistral-small-2603, mistral-small-latest; opencode: grok-4.7; openrouter: deepseek/deepseek-v3.1-terminus +34 more).

## [1.23.0] - 2026-09-28

### Added
- **Extension sections**: extensions own one persistent context section each (`set_section` / `clear_section` RPCs, stored at `~/.config/fir/sections/<ext>.md`, atomic, ~500-token/section and ~2000-token total caps with rejection). Fir reads them from disk before the first turn and injects them as one `[SYS_EXT sections]` message after the system prompt (with its own cache breakpoint); changes are re-injected in full on the next turn. Only installed, enabled, trusted owners are emitted; uninstalled owners' files are pruned. New `/sections` command.

### Changed
- **Model catalog regenerated**: 2 model(s) with changed pricing/limits (openrouter: deepseek/deepseek-v4-flash, ~moonshotai/kimi-latest).
- **mood: lessons are published as a persistent section** instead of a `session_start` prepend, so `fir -p` and the very first turn see them. The render is now model-independent (lists the models each lesson was tested on).

## [1.22.1] - 2026-09-28

### Changed
- **Model catalog regenerated**: added 1 aggregator model(s); removed 1 aggregator model(s); 14 model(s) with changed pricing/limits (openrouter: deepseek/deepseek-v3.1-terminus, deepseek/deepseek-v3.2-exp, deepseek/deepseek-v4-flash, deepseek/deepseek-v4-pro, deepseek/deepseek-v4-pro-0813, deepseek/deepseek-v4.1-flash, google/gemma-4-26b-a4b-it, tencent/hy3, z-ai/glm-5.1, z-ai/glm-5.3 +4 more).
- **mood: `lesson_add` description now defines the :mortar_board: reaction trigger** — a user :mortar_board: reaction on a message means read it, add or propose a lesson, and reply briefly; ships with the tool so every deployment (including relay-fronted bots) gets it.

## [1.22.0] - 2026-09-28

### Added
- **mood: pre-registered bets, computed surprise, and lessons.** `mood_note` takes optional `bet` / `conf` / `anchor` and returns a short entry id; `mood_outcome(id, outcome, correct)` records what happened and computes `surprise = |conf - correct|` — surprise is never accepted as input. New `lesson_add` / `lesson_score` / `lesson_list` / `lesson_state` keep standing predictions in `~/.config/fir/mood/lessons.jsonl` with a per-model hit/miss map that only grows; nothing expires by date, retire by archiving. Active lessons are injected at session start via `[SYS_EXT]` prepend (prompt cache untouched), rendered as bets with evidence and tagged `[strong]`, `[weak - probe it]`, or `[unverified on this model - probe it]` when the current model has no column. Three high-surprise bets on one exact anchor from three different sessions propose a lesson at `agent_end`, best-effort.

### Changed
- **Model catalog regenerated**: added `azure-openai-responses/gpt-daybreak-blue-latest`, `azure-openai-responses/gpt-daybreak-red-latest`, `openai/gpt-daybreak-blue-latest`, `openai/gpt-daybreak-red-latest`; removed `opencode-go/glm-5.1`, `opencode-go/kimi-k2.6`, `opencode-go/qwen3.6-plus`, `opencode-go/qwen3.7-max`; 18 model(s) with changed pricing/limits (openrouter: deepseek/deepseek-chat-v3-0324, deepseek/deepseek-v3.2, deepseek/deepseek-v4-flash, deepseek/deepseek-v4-flash-vision-exp, deepseek/deepseek-v4-pro, deepseek/deepseek-v4-pro-0813, deepseek/deepseek-v4.1-flash, minimax/minimax-m2.7, moonshotai/kimi-k2.6, qwen/qwen3.5-35b-a3b +8 more).

## [1.21.2] - 2026-09-27

### Fixed
- **model-watch PRs now say what a new model does to provider defaults.** `claude-opus-5-5` shipped in 1.19.0 via the nightly model-watch PR yet sat unused for five days because the report never mentioned defaults. The report now compares each new model against the provider's auto-resolved default (same ordering and compiled + overlay baseline as `DefaultModelForProvider`): models auto-resolution will adopt are listed as becoming the default for unpinned hosts on the next release (or on merge for catalog-overlay entries), with a reminder to check host `settings.json` `defaultModel` and Poe bot `defaults.model` pins; a loud "NOT adopted" section remains only for newer generations it will not follow (e.g. `-preview` or variant shapes), naming `DefaultModelID` and catalog `providerDefaults`.

## [1.21.1] - 2026-09-27

### Changed
- **Provider defaults follow their product line automatically.** The configured default (compiled-in or catalog `providerDefaults`) is now an anchor that resolves to the newest registered generation of the same product line — e.g. `claude-opus-5` → `claude-opus-5-5`, `us.anthropic.claude-opus-5` → `us.anthropic.claude-opus-5-5` — with no code or data edit. Conservative: never crosses product lines, variants, regional/aggregator prefixes or `-preview` tags, skips dated snapshots, respects the provider's live model list, and falls back to the anchor. Explicit pins are unchanged; the stale-pin warning compares against the resolved default.
- **Model catalog regenerated**: added `opencode-go/longcat-2.5-preview-free`, `opencode/longcat-2.5-preview-free` (+1 on aggregators); 14 model(s) with changed pricing/limits (openrouter: deepseek/deepseek-chat, deepseek/deepseek-v4-flash, deepseek/deepseek-v4-flash-vision-exp, deepseek/deepseek-v4-pro, deepseek/deepseek-v4-pro-0813, deepseek/deepseek-v4.1-flash, minimax/minimax-m2.7, qwen/qwen3.5-122b-a10b, tencent/hy3, z-ai/glm-5.3-flash +4 more).

## [1.21.0] - 2026-09-26

### Added
- **`unix://` provider base URLs.** `baseUrl: "unix:///run/x.sock/path"` sends HTTP (incl. SSE streaming) over the unix socket; custom providers whose baseUrl is `unix://` may omit `apiKey` and send no auth header.

### Changed
- **Model catalog regenerated**: removed 1 aggregator model(s); 7 model(s) with changed pricing/limits (openrouter: deepseek/deepseek-v4-flash-0731, deepseek/deepseek-v4-pro, qwen/qwen3-235b-a22b-2507, z-ai/glm-5.3-flash, ~deepseek/deepseek-v4-flash-latest, ~z-ai/glm-flash-latest, ~z-ai/glm-latest).

## [1.20.2] - 2026-09-26

### Fixed
- **`/mcp reload` in the TUI now shows servers added after startup.** When fir started with no MCP servers, the `/mcp` view and the connection notices stayed bound to that empty startup state. A server added later in `mcp.d/` or `mcp.json` did start on reload, but `/mcp` never listed it. Both now follow the manager that the reload creates.

### Changed
- **Model catalog regenerated**: added `amazon-bedrock/openai.gpt-6-luna`, `amazon-bedrock/openai.gpt-6-sol`, `opencode/qwen3.8-max` (+11 on aggregators); removed `opencode/muse-spark-1.2-contributor-free` (+8 on aggregators); 58 model(s) with changed pricing/limits (amazon-bedrock: global.moonshotai.kimi-k3, minimax.minimax-m2.1, mistral.devstral-2-123b, mistral.mistral-large-3-675b-instruct, moonshot.kimi-k2-thinking, moonshotai.kimi-k2.5, nvidia.nemotron-nano-12b-v2, openai.gpt-5.5, openai.gpt-oss-120b, openai.gpt-oss-120b-1:0 +48 more).

## [1.20.1] - 2026-09-23

### Fixed
- **One broken MCP config file no longer disables every MCP server.** A parse error in `~/.config/fir/mcp.json`, any `mcp.d/*.json` drop-in, or a project `.fir/mcp.json` made fir start no MCP servers at all — in ACP, CLI, `/reload` and `reload_mcp` alike — and the only trace was a stderr line an ACP client never shows. Loading is now best-effort: the broken file is skipped, the rest start, and the error names each skipped file (also written to the fir log in ACP mode, and returned by `reload_mcp`).

### Changed
- **Model catalog regenerated**: added Bedrock `kimi-k3` and `gpt-6-luna`/`gpt-6-sol`, `github-copilot/claude-opus-5.5` and `gpt-6-luna`, +4 more (+5 on aggregators); removed 3 aggregator model(s); 17 model(s) with changed pricing/limits (amazon-bedrock: openai.gpt-5.4; openrouter: deepseek/deepseek-v4-flash, deepseek/deepseek-v4-pro, deepseek/deepseek-v4-pro-0813, inclusionai/ling-3.0-flash-vl, nvidia/nemotron-3.5-lightning, tencent/hy3, z-ai/glm-5.3-flashx, z-ai/glm-5.3:batch, ~deepseek/deepseek-pro-latest +7 more).

## [1.20.0] - 2026-09-23

### Added
- **A Claude Code version-gate rejection is now detected, recorded, and nagged about until the pin moves.** v1.19.0 made the claude-cli pin deliverable as data, but nothing told anyone a bump was *needed*: a gate rejection surfaced as an opaque provider error and the only detector was a human recognising it. Now, on an OAuth-mode Anthropic request, fir matches the vendor's exact gate sentence — `Claude Code <advertised> does not support this model; version <required> or newer is required`, the one signature ever observed, with `required > advertised` enforced — and nothing looser: ordinary 400s, 401/403, quota, overload and network errors are never classified, because a false positive teaches people to ignore the warning. The error is rewritten to name the pin, its source (catalog overlay vs. embedded floor), the required version and the remedy, and a `client-version-gate` record (pin, pinSource, effectivePin, required, model, host, ts, vendor error) goes to `~/.config/fir/doctor.jsonl`, once per pin/model per session, with no network call — so `doctor_query pattern=client-version-gate` answers "is this happening, and since when". Every session start warns in one line while an unresolved record exists, and the warning clears itself the moment the effective pin moves strictly past the rejected one — no acknowledge step. New `fir doctor client-version-gates` prints the unresolved records (nothing when clear) for fleet aggregation; `fir-converge` in `kfet/fir-exts` publishes it as `~/sync/shared/fleet/status/<host>.gates`. The nightly `model-watch` PR does **not** yet say "a host hit the gate": it runs on GitHub Actions, which cannot see the Syncthing-shared fleet status, and bridging that would be new infrastructure — read `status/*.gates` when reviewing the PR instead.

### Changed
- **Model catalog regenerated**: added `opencode/grok-4.7` (+1 on aggregators); 16 model(s) with changed pricing/limits (openrouter: deepseek/deepseek-v4-flash, deepseek/deepseek-v4-pro, deepseek/deepseek-v4-pro-0813, deepseek/deepseek-v4.1-flash, tencent/hy3, z-ai/glm-5.3, ~deepseek/deepseek-flash-latest, ~deepseek/deepseek-pro-latest, ~moonshotai/kimi-latest, ~z-ai/glm-flash-latest +6 more).

## [1.19.0] - 2026-09-22

### Added
- **The Claude Code version pin ships as catalog data, so v1.18.3 was the last release of its kind.** Anthropic gates new models on the `claude-cli/<version>` a request advertises, and that number was a literal in the `anthropic-auth` extension — every gate bump cost a binary release plus the fleet's update lag (v1.18.3 was exactly that, a one-line release). The catalog overlay gains one additive, tightly-typed key, `clientVersions.claudeCode`, and the extension now declares a template (`claude-cli/{clientVersion.claudeCode} (external, cli)`) with no version literal anywhere in the file. fir expands `{clientVersion.<key>}` in header **values only** — never a header name, never a URL — at token exchange/refresh and after `auth/modify_models`, so a published catalog moves the pin fleet-wide within one TTL with no restart, and the model that needs the pin travels in the same document. Values must match `^[0-9]+(\.[0-9]+){0,3}$` and be ≤ 32 bytes, making injection structurally impossible, and the version compiled into each binary is a **floor**: data can only ever advance the pin, never roll a host below what it shipped with. Hooks that issue their own HTTP requests (`auth/list_models`) receive the scalar as a `client_versions` param, exposed to the Python SDK as `ctx.client_version("claudeCode")`. The nightly `model-watch` job learns the value from npm `dist-tags.latest` for `@anthropic-ai/claude-code`, forward-only, on the same rolling PR as new models — and a moved pin alone now qualifies to open one.

### Changed
- **Model catalog regenerated**: 6 model(s) with changed pricing/limits (openrouter: aion-labs/aion-2.0, aion-labs/aion-3.0, aion-labs/aion-3.0-mini, deepseek/deepseek-v4-pro, deepseek/deepseek-v4.1-flash, ~deepseek/deepseek-flash-latest).

## [1.18.4] - 2026-09-22

### Fixed
- **A flapping MCP server could print its collapsed notice early.** The notice timer was reset without draining an already-fired tick, so a race between a timer fire and a new event could flush the summary before the quiet period elapsed.

### Changed
- **Model catalog regenerated**: 1 model with changed pricing.

## [1.18.3] - 2026-09-22

### Fixed
- **MCP server notices no longer flood the screen at startup.** Every `connecting…` / `connected` / `disconnected` event printed its own spaced line, so three servers plus one flapping server produced a screenful before the first prompt. Lifecycle events are now coalesced over a 750 ms quiet period and rendered as one `MCP: slack, atlassian, daisy-main` line; a reconnect cycle becomes a `(reconnected 4×)` suffix on that server instead of a new pair of lines each time. Failures still get their own warning line, so nothing is hidden.
- **Anthropic OAuth advertises Claude Code `2.1.280`.** The `anthropic-auth` builtin extension pin moves from `2.1.257` to `2.1.280`, so the newest Anthropic models (e.g. `claude-opus-5-5`) are not rejected with a version error.

## [1.18.2] - 2026-09-22

### Added
- **Model catalog refresh.** 32 new models, including `anthropic/claude-opus-5-5` (direct, Bedrock, OpenRouter, opencode) and the GPT-6 `luna` / `sol` families.

### Fixed

## [1.18.1] - 2026-09-21

### Fixed
- **The advisor's "retry with reasoning off" was a no-op on always-on adaptive models, and the walk then blamed the input.** When a side query came back as REDACTED REASONING ONLY (a scrubbed thinking block with no text), `aside` retried the same candidate with `effort="off"` — nothing left to scrub, so the model must emit text or a legible refusal — and if that failed too it STOPPED the candidate walk and told the calling agent that only rewording could help. But `ai.resolveReasoning` downgrades thinking-off to minimal effort for any model with `Reasoning && AdaptiveThinking`, which every current Anthropic flagship is: thinking stayed on, the trace was still scrubbed, and the "degraded retry" was two identical calls. The extension could not see the downgrade, so an unchanged answer was read as fresh evidence. The 2026-09-08 forensics quoted in the code (8/8 redacted across three models) measured exactly this — no attempt in that experiment ever ran with thinking disabled. The transport now reports the reasoning level it ACTUALLY dispatched: on the `side_query` result as `reasoning_effort`, and — because a scrubbed response arrives as an *error* — in the JSON-RPC error's `data` object. `aside` only counts a reasoning-off retry that was honoured; a downgraded one advances the walk instead of stopping it, reordering the remaining candidates to prefer one that can genuinely disable thinking (`available_models` now carries `reasoning` / `adaptive_thinking`). The two false claims in the diagnosis and in the `aside-advisor` skill ("including a retry with reasoning disabled", "advancing to another model cannot help") are corrected, and a chain where nothing could disable thinking gets its own honest diagnosis rather than an assertion about the input.

## [1.18.0] - 2026-09-21

### Changed
- **Model catalog regenerated**: added 4 aggregator model(s); removed 1 aggregator model(s); 18 model(s) with changed pricing/limits.
- **A repeat login for a provider with no account identity now REPLACES the default instead of adding a slot nobody reads.** Slot assignment derives an account identity from the credential profile; OpenRouter's flow returns only an opaque key, so the identity is empty and every repeat `fir login openrouter` allocated `#account2`, `#account3`… The fresh key then sat in a named slot while the stale one kept serving every lookup, and removing the default stranded the rest. Policy now: an explicit `--account NAME` wins; an empty default slot is claimed; a matching identity refreshes that account in place; a *new* identity is still added alongside (two identities cannot collide, so multi-account Anthropic is unchanged); and an *absent* identity replaces the default. `fir login <provider> --add` opts out and keeps both. A login that lands in a named slot now says so and prints the `fir login use` line, instead of reporting success for a credential nothing will read.
- **`fir logout <provider>` promotes the sole surviving account.** Removing the default left a single named account unreachable, because lookups that do not name an account read the bare slot. With exactly one account left it is promoted automatically; with two or more the choice stays the user's and the command prints the `fir login use` options.

### Added
- **`fir login use <provider#account>` switches which stored account is a provider's default.** A provider's bare `auth.json` slot is what every lookup that does not name an account resolves to, but nothing could write that slot except a fresh login: adding a second account always landed in `<provider>#<account>`, and `fir logout <provider>` removed the only reachable one, stranding the rest (`no API key for provider "openrouter"` with two accounts still stored). The new verb promotes a named account into the bare slot and demotes the previous default to a named slot of its own — named after its identity (email/account id/label) or the first free `accountN`. Nothing is deleted, so the switch is reversible by running it again. Both moves land in one locked read-modify-write (`AuthStorage.persistChanges`), so auth.json is never observed without a default. `fir logout` now prints the `fir login use` lines for the accounts it left behind when it removes a default, `fir login list` advertises the verb, and bash/zsh completions offer stored slot keys after `fir login use`.

## [1.17.0] - 2026-09-19

### Changed
- **Model catalog regenerated**: added `opencode/deepseek-v4.1-flash`, `opencode/qwen3.8-flash` (+2 on aggregators); removed `kimi-coding/k3`, `kimi-coding/k3-256k`, `kimi-coding/kimi-for-coding`, `kimi-coding/kimi-for-coding-highspeed`; 19 model(s) with changed pricing/limits.

### Added
- **`wt` skill reaps its own litter**: new `scripts/gc.sh` kills tmux windows left behind by finished worktree agents, and the skill runs it after every spawn. Classification comes from tmux alone — no bookkeeping. A window with no agent process is reaped when its worktree is gone or it has been idle for more than three days; a window with a live agent is only ever reported, never killed. Liveness is read from the pane's process tree, because `spawn.sh` starts the agent as `fir ...; exec $SHELL` and tmux therefore reports the pane command as the shell; any live pane protects the whole window.

## [1.16.0] - 2026-09-18

### Changed
- **Model catalog regenerated**: added 1 aggregator model; removed 1 aggregator model; 4 model(s) with changed pricing/limits.
- **`self` skill MCP reference is now the source, not a copy of it**: the user-facing config contract lives in `pkg/mcp/config_contract.go`, is embedded into the binary as `mcp.ConfigContractSource`, and is served as the on-demand skill resource `self/mcp-config-contract.md`. The hand-written field-by-field enumeration in `SKILL.md` is gone; the skill now carries only operational judgement (worked examples, mode selection, failure modes).
- **Skill placeholder expansion applies to every builtin `.md` file**, not just `SKILL.md`, so generated reference material can live in a companion resource file.

### Removed
- **Forward prose drift guard for the MCP reference** (the reflection test asserting every json tag appears in `SKILL.md`): an undocumented field is now structurally impossible. Replaced by AST tests in `pkg/mcp` asserting the contract file declares exactly the contract — only exported types and consts, and every type reachable from `ConfigFile`. The inverse guard (no stale keys in the skill's prose) is kept.


## [1.15.0] - 2026-09-18

### Changed
- **Model catalog regenerated**: 8 model(s) with changed pricing/limits.

### Added
- **Drift guard for the `self` skill's MCP reference**: tests in `pkg/resources` reflect over `mcp.ServerConfig`/`mcp.AuthConfig` and fail if a json tag is undocumented in the embedded skill, or if the skill documents a key that no longer exists in Go.
- **`self` skill**: documents the per-server `roots` key, which was never covered.

## [1.14.1] - 2026-09-18

### Changed
- **Model catalog regenerated**: added `mistral/zai-glm-5-3`; 2 model(s) with changed pricing/limits.

### Fixed
- **`self` skill**: documents `auth.allow_private_network`, which was missing from the MCP auth-override reference.

## [1.14.0] - 2026-09-18

### Changed
- **Model catalog regenerated**: added 4 aggregator model(s); removed `opencode-go/union-alpha`, `opencode/union-alpha` (+1 on aggregators); 11 model(s) with changed pricing/limits.

### Added
- **MCP `auth.allow_private_network`**: per-server opt-in letting OAuth discovery/token traffic reach an authorization server on a private network. Sets an explicit `DialContext` on the OAuth HTTP client, which is the go-sdk's documented signal to skip its hardened discovery transport. Transport requirements are unchanged — plaintext http to a non-loopback host is still refused, and private IP literals remain blocked by the SDK; this enables private DNS names with real certificates (e.g. `https://mcp.corp.internal/`). Rejected with `"bearer"` and `"none"`, where it would be dead config.

## [1.13.1] - 2026-09-17

### Changed
- **Model catalog regenerated**: 9 model(s) with changed pricing/limits.

### Fixed
- **`wait` no longer tells agents its own progress is invisible.** The tool's description ended `Returns once — progress is UI-only`, and `Context.report_progress` was documented as sending "to the UI". Both are false in ACP mode: `report_progress` is wired through `session_bridge.go` to `EventToolExecutionUpdate` and emitted by `pkg/modes/acp/methods.go` as a `tool_call` update with `status=in_progress`, which `acp-kit`'s `client.IsProgress` counts as evidence of progress. The claim was load-bearing in the worst way — agents read their own tool descriptions, concluded a long `wait` was invisible to the supervising relay, and then *misdiagnosed unrelated turn cancellations* as "my wait looked wedged", recommending 90-second chunk-and-`resume` workarounds for a failure mode `heartbeat.go` has prevented since 0.88.0. Two independent agents reached the same wrong conclusion from the same sentence, which is what a confidently-wrong docstring buys: agreement, not accuracy. Corrected in all three places (`wait`, `pipe`, and the SDK docstring that is upstream of both), with the ACP-mode qualifier stated explicitly rather than implied. Documentation only; no behaviour change.

## [1.13.0] - 2026-09-17

### Fixed
- **ACP lifecycle notices no longer land inside the model's reply.** fir sent MCP server connect/disconnect events, provider rate-limit retries and compaction failures through `sendAgentMessage`, which wraps them as `UpdateAgentMessageText` — byte-identical to the model's own answer tokens. The MCP event pump is a session-lifetime goroutine on `context.Background()`; it races the answer stream on the SDK's `writeMu`, which serialises whole messages but imposes no ordering between producers. The observed result was a notice spliced mid-sentence into a user's reply: `So if I put the mutation endpoint MCP server "daisy-main" connectedinside that space,`. A separator or italic formatting cannot fix this — two independent writers share one ordered stream — so the fix is to stop putting them on that stream. The same leak also quietly defeated relays' ambient-silence detection, which accumulates agent message text to decide whether a turn abstained: an MCP server connecting mid-turn counted as a reply.

  **MCP lifecycle events are now logged, not sent.** Connection status is state, not an event, and clients pull it with the `/mcp` command fir already advertises — which is exactly what the reference ACP adapter does (`claude-agent-acp` #1106). This removes code rather than adding any.

  **Provider retries and compaction failures move to an extension notification**, `_dev.acp-kit/notice`. These are genuinely mid-turn and have no pull equivalent: a relay that shows nothing while a provider backs off looks hung. The method is namespaced under acp-kit rather than fir so sibling relays (zulip-acp, poe-acp, slack-acp) share one handler, and support is advertised in `agentCapabilities._meta`. Version skew is safe in both directions by spec — implementations SHOULD ignore unrecognized notifications — so an older client simply drops them. Requires the SDK v0.13.5 migration in 1.12.0, which is what made `NotifyExtension` reachable at all.

  `sendAgentMessage` keeps its remaining callers — `/resume`, `/share`, handoff and turn failures, which are genuine replies — and now normalises a trailing blank line so they never fuse with streamed text.

## [1.12.0] - 2026-09-17

### Added
- **The coverage-gate on-ramp is cleared: queue items 1-6 sealed at 100%.** `pkg/extension/apikind`, `pkg/ai/envkeys`, `pkg/extension/sdk`, `pkg/ai/providers/declcfg`, `pkg/agent/tools` and `pkg/log` are out of section 2 of `.covignore` — the "pure debt" half of the ledger, which exists only to be deleted — and the gate now enforces them forever. With `pkg/pkg` (queue item 12, taken out of order) that is **seven packages promoted, 372 → 1,483 gated statements**, and the whole tree from 67.8% to 68.7%; `COVERAGE_FLOOR` moves 66 → 67, keeping the ~1 point of slack the Makefile comment argues for. **Nothing was added to the ledger to achieve it**: every uncovered branch was either reached by a test or deleted as genuinely dead code, and no test skips, mocks the thing under test, or touches the network. The tests are aimed at the properties that would actually cost something if they regressed rather than at the statement count — the `apikind` registry under concurrent provider `init()`s (a plain nil on a miss, not a typed nil that survives an `h != nil` check); `envkeys`' Vertex ADC gate failing closed on each of its three preconditions and `KnownApiKeyEnvVars` asserted as a property against the live provider registry rather than a list that rots; `declcfg`'s env-access refusal (the reason a declarative provider config cannot exfiltrate process environment) and its float64-renders-as-"4096" rule; the schema codec's tolerance rules (undeclared keys and unknown enum tokens pass through, which is what keeps old transcripts rendering) and its located structural errors; and every failure path of log rotation, where the contract is that no bytes are lost, no partial `.gz` is left looking like a valid backup, and the rotating flag is always cleared. Three seams were introduced, each in the style already used by the file it lives in: `sdkFS` (an `fs.FS` var beside the existing `cacheDir` var) because `embed.FS` cannot fail a read; `debugEnvSet()` split out of `pkg/log`'s `init()` because `init` runs once per process before any test can set `FIR_DEBUG`; and nothing else. Two dead branches were deleted rather than covered: `fnRandID` checked an error from `crypto/rand.Read`, which since Go 1.24 never returns one (it fills the buffer or crashes the program), and `globPatterns`' `WalkDir` error check whose callback swallows everything. Note a standing constraint the gate now enforces: three of these packages force failures with `chmod 0500`, so **the suite must run unprivileged** — as root those checks are no-ops and the build fails.
- **`pkg/pkg` is now at 100% statement coverage and sealed behind the gate** — the first package promoted out of the `.covignore` debt ledger since the gate was adopted, taking the gated scope from 372 to **890 statements** (518 of them `pkg/pkg`'s). The package manager was 69.6% covered, and the gap was concentrated exactly where it matters: `resources.go` at 27.8% (nothing exercised the `fir.json` manifest path at all — glob expansion, trailing-slash directory patterns, bad-pattern rejection), plus every error path in the git plumbing. All git tests run against **local bare repos created in `t.TempDir()`**, with an `insteadOf` rewrite standing in for `https://github.com/`, so no test touches the network and none is skipped when offline. The harder branches are pinned by real failures rather than mocks: a sparse checkout that fails mid-way must delete its half-built clone (forced with a cone-mode-invalid subdirectory), a read-only working tree makes `sparse-checkout disable` fail, an unwritable `.git/info` makes `sparse-checkout set` fail, and `Pull`'s error precedence — fetch error reported *only* when the fast-forward could not stand in for it, the rule that keeps a racing sibling fetch from becoming a spurious failure — is pinned by diverging a clone from a moved origin with a broken remote URL. Five dead or duplicated fragments were removed rather than covered: the unused `gitDirBase` helper, the unused exported `CurrentRef`, the unconditionally-`nil` `error` returns of `addPackage`/`removePackage` (`SettingsBackend.Set*` returns nothing, so persistence failures were already invisible — the signature was aspirational plumbing, and the two `if err != nil` branches at the call sites were unreachable), a duplicated local-path resolution in `ParseSource` (now one `parseLocal`), and a `filepath.WalkDir` error check whose callback swallows every error unconditionally. **No line-level or file-level exclusion was added** — the ledger's own rule is file-level patterns only, and every branch was either reached by a test or deleted as dead.

### Changed
- **ACP mode now builds against `acp-go-sdk` v0.13.5, up from v0.6.3.** The gap was not merely staleness: v0.6.3 predates the SDK's `extensions.go` entirely, so `NotifyExtension` and `ExtensionMethodHandler` — the plumbing for ACP's spec-blessed `_`-prefixed custom methods and notifications — were unreachable from fir at all. **The wire is unchanged throughout.** fir keeps its own dispatch table (`rawMethodHandler`), so where upstream deleted a type fir still speaks, the type is reproduced locally rather than the JSON being altered: `legacymodels.go` reinstates `SessionModelState`/`ModelInfo`/`ModelId` and the `session/set_model` request pair that v0.13 replaced with generic config options, and the legacy `models` object is re-attached to `session/new` beside the `configOptions` injection already there. That shape is still what clients read — `acp-kit` parses both generations — and migrating to config options is a separate change with model-dropdown consequences. `AuthMethod` became a union; fir emits the `Agent` variant, which marshals with no top-level `"type"` and is therefore byte-identical to the flat pre-v0.13 shape, with fir's extended auth kinds staying in `_meta` where its clients already look for them. The four `Agent` methods the spec gained are implemented rather than stubbed: `CloseSession` delegates to the teardown already behind the older unstable `session/release` (identical contract — cancel in-flight work, free the session — so the two entry points share one implementation); `ListSessions`, `ResumeSession` and `SetSessionConfigOption` adapt the spec-shaped types onto fir's existing handlers, which are renamed `*Local` and continue to serve fir's own dispatch route verbatim, including the `"title": null` that fir always emits and the spec marks `omitempty`. `Logout` reports method-not-found deliberately: fir's credentials are process-wide (`pkg/auth` backs the CLI, the TUI and every other mode), so honouring a session-scoped logout would sign the user out everywhere with no way to confirm — use `fir auth logout`. Also renamed by upstream: `KillTerminalCommand` → `KillTerminal`, and `_meta` fields are now typed `map[string]any` rather than `any`, removing a type assertion at each use. Newly available to build on, unused so far: the `UsageUpdate` (context window and cost) and `SessionInfoUpdate` (session title, timestamps) session-update variants, both standard replacements for parts of what fir currently hand-rolls in `_meta`.

- **Model catalog regenerated**: added `opencode-go/union-alpha`, `opencode/union-alpha` (+2 on aggregators); removed 6 aggregator model(s); 24 model(s) with changed pricing/limits.

### Fixed
- **fir leaked a complete SDK copy into `~/.cache/fir/sdks/` every time two processes raced to extract it.** `EnsureExtracted` publishes the embedded SDK tree by renaming a temp directory into its content-addressed home. When a second fir process gets there first the rename fails with ENOTEMPTY, and the loser correctly adopts the winner's copy — but it also set `success = true` on the way out, with the comment "prevent cleanup of already-renamed dir". The rename had *failed*, so nothing had been renamed: the only thing that flag suppressed was the deferred cleanup of our own temp directory, which was then abandoned as `.extract-XXXXXX` forever. The concern the comment names could not happen either, since the deferred `RemoveAll` only ever touches `tmp`, never the published directory. Every lost race leaked one full copy; on a host running several fir sessions the cache grew without bound and nothing ever collected it. Leaving `success` false does the right thing. Found by asserting that no `.extract-*` directory survives a simulated lost race — the assertion, not the error path, is what caught it.
- **`containsPackage` recognised an unparseable settings entry only through a branch that could never execute.** Its verbatim-match fallback (`if existing == source`) sat *after* a parse of the same string that had already returned early on failure — so reaching it required one string to both parse and not parse within a single call. `filterPackage` meanwhile does honour a verbatim match when removing, which meant install-dedup and uninstall disagreed about what "the same package" is: a hand-edited or legacy entry fir can no longer parse could be removed by its exact spelling but never recognised as already installed, so re-installing it appended a duplicate. The candidate's identity is now resolved the same way `filterPackage` resolves its target (empty identity when unparseable, which matches nothing, since every real identity is non-empty), and the verbatim check runs before any parse — reachable, tested, symmetric with removal, and one parse cheaper on the common path.
- `findJSTSEntryDirs` no longer carries an error return that could never be non-nil. Every arm of the scan swallows its own `ReadDir` failure (an unreadable directory is skipped, deliberately — one bad subdirectory must not cost a package its other extensions), so the plumbing propagated a value that was always `nil` through five call sites. Deleted rather than covered, matching the `WalkDir`-callback precedent already established in this package.
- The `main → run.sh` wrapper symlink is now replaced **atomically** (temp link + `rename`) and re-pointed only when its target is inside fir's **actual** SDK cache. Previously the re-point was licensed by any ancestor directory merely *named* `sdks`, so a user maintaining their own fork at `~/projects/sdks/myfork/run.sh` would have had their hand-made symlink silently overwritten; and a remove-then-create that lost a race (or died) between the two steps left no `main` at all, making the extension permanently undiscoverable until the next `fir install`. Install-time repair now delegates to the same healing policy discovery uses, so the two paths can no longer disagree.
- `fir install` now generates a `main → run.sh` wrapper for the conventional `extensions/<name>/index.ts` layout. Wrapper generation only looked at `extensions/` itself while package auto-discovery recurses fully, so a JS/TS entry one level down was discovered-but-never-wrapped — i.e. never loaded.
- Package discovery no longer reads an entire compiled-binary entry point into memory to look for a comment frontmatter block that a binary cannot carry; it reads a bounded 64 KiB prefix. It also logs (at debug) when two entry points in one package claim the same extension name, instead of silently letting the last one win.
- Installed JS/TS ("pi-style") and **compiled binary** package extensions are now discovered and loaded by a fresh session. Package discovery previously collected only `.py`/`.sh` files carrying comment frontmatter, so a bare extensionless `main` symlink (or a binary, which can't carry frontmatter at all) was never picked up — a new session loaded nothing (`Discovered: 0 extension(s)`). Package discovery now honours the same extensionless entry-point convention as `.fir/extensions/<name>/`: a `main` (or `<dirname>`) executable in any package directory is an extension named after its directory, with frontmatter optional. `fir install` creates a `main → run.sh` symlink next to each JS/TS entry point (in core, so the `fir install` CLI verb and the `/install` slash-command behave identically); a `main → run.sh` symlink left dangling by an SDK-cache change is self-healed to the current SDK's `run.sh` at discovery time, so the extension keeps loading across fir upgrades. `fir install git:github.com/huggingface/pi-llama` now reports `1 extension(s)`, `fir packages` shows it, and a live session spawns the `pi-llama` extension and completes its handshake.
- `run.sh` (the generic JS/TS runtime wrapper) now finds bun/node even when fir's spawn `PATH` is minimal: it probes common install locations (`~/.bun/bin`, `~/.local/bin`, nvm/fnm/volta/pnpm/deno, `/usr/local/bin`, `/opt/homebrew/bin`). It also detects the `@earendil-works/pi-coding-agent` import scope (the pi-llama fork) as pi-mono, in addition to `@mariozechner/`.
- **A literal `apiKey` from an extension-registered provider now authenticates.** `ProviderSpec` gained an `api_key` field carrying the key *itself*, as distinct from `env_keys.primary` which carries the NAME of an environment variable. The pi-mono compat layer mapped pi's `config.apiKey` — which in pi semantics is the literal value — onto `env_keys.primary`, so a provider like pi-llama's `llama-cpp` (whose default is the conventional `"no-key"` a local llama.cpp server accepts) failed with `no API key for provider "llama-cpp"` and needed a `models.json` stanza or a bogus `LLAMA_API_KEY=<name>` env var to work at all. A literal key is now published to the models registry at the init handshake (`models.RegisterProviderAPIKey`, withdrawn on unregister) and resolved **last** — after the runtime `--api-key` override, an `auth.json` credential, the environment variable and any `models.json` custom-provider stanza — so what an extension ships is always overridable by user configuration and never masks it. The key is held in memory only; it is never written to `auth.json`. It is deliberately kept out of `ModelRegistry.customProviderApiKeys`, which is rebuilt from the `models.json` snapshot on every `Refresh()` and would silently drop it. `pi_compat` now passes `apiKey` as the literal and *additionally* as `envKeys.primary` when it matches `^[A-Z][A-Z0-9_]+$`, so the old env-var-name reading keeps working without a heuristic having to reject anything: if a variable of that name is set, precedence picks it; otherwise the string is the key.
- **The Node SDK answers `auth/resolve_endpoint`.** fir asks every extension to confirm or correct a selected model's endpoint, but the Node SDK had no handler for the method at all, so every session using a pi-registered provider logged `WARN hook call failed … auth/resolve_endpoint: Unknown auth method`. New `authResolveEndpoint(providerId, handler)` registration mirroring the Python SDK's `auth_resolve_endpoint`; an extension with no handler answers `null` ("no correction") rather than `-32601`, since the hook is legitimately optional and fir fans it out to everyone. `pi_compat` installs a resolver for any pi provider configured with a `baseUrl`, reporting that URL when fir has none. Unknown auth methods still error.
- **A package's `main → run.sh` wrapper now follows SDK upgrades even when the old SDK cache survives.** Self-healing previously fired only for a *dangling* symlink (pruned cache dir). If the previous `~/.cache/fir/sdks/<hash>/` directory still existed the link kept resolving, so the extension silently ran a superseded `run.sh`/`fir_ext.js`/`pi_compat.js` — everything looked healthy while the extension was several releases behind, and a freshly built fir would see none of its own SDK's fixes. Discovery now re-points any wrapper symlink whose target is a `run.sh` **inside the SDK cache** at the current SDK; a symlink to a `run.sh` anywhere else is the user's and is left untouched.
- **A pi extension is named after its package directory, not its entry file.** `pi_compat` derived the handshake name from the entry-point filename, so every pi package whose entry is the conventional `index.ts`/`main.ts` reported itself as `index` — fir discovered it as `pi-llama` but then logged, named and addressed it as `index`. The directory name now wins for a generic entry filename; a specific one (`todos.ts`) is still used as-is.

## [1.11.0] - 2026-09-16

### Added
- **The system prompt now states the machine the agent is running on** (`Current host:`, beside date and cwd), from `os.Hostname()`; omitted entirely if the lookup fails, and overridable via `BuildSystemPromptOptions.Host` for deterministic tests. Without it, an agent on a fleet box would `rexec` into an ssh alias for its own machine and reason about isolation that does not exist.

### Changed
- **Model catalog regenerated**: added `amazon-bedrock/apac.anthropic.claude-sonnet-4-20250514-v1:0`, `amazon-bedrock/eu.anthropic.claude-sonnet-4-20250514-v1:0`, `amazon-bedrock/global.anthropic.claude-sonnet-4-20250514-v1:0`, `amazon-bedrock/us.anthropic.claude-sonnet-4-20250514-v1:0`; removed 4 aggregator model(s); 29 model(s) with changed pricing/limits.

## [1.10.3] - 2026-09-15

### Fixed
- **The remote tools now detect that the target IS this host and run locally.** An agent on a fleet box asking for its own machine by ssh alias got `Permission denied (publickey)` — a host's key is not in its own `authorized_keys` — and then burned turns, or "fixed" it by installing a loopback key. `rexec`, `rjob`, `rput` and `rget` now drop the ssh prefix and run the identical supervisor argv locally under an sshd-shaped scrubbed environment ($HOME cwd, bare PATH, no `TMUX`/`FIR_*`/`SSH_AUTH_SOCK`, the passwd login shell), disclosing it as `local: true` in the envelope; `rhosts` marks the entry `self: true`. The identity test never compares hostnames — `--net=host` containers, cloned VMs and stale reverse lookups all make that signal worthless. Instead `ssh -G` resolves the target, a `ProxyCommand`/`ProxyJump`, a non-22 port or a non-local target user bail straight back to ssh, and otherwise each resolved address is `bind()`-tested, which succeeds only for an address configured on a local interface. `via_ssh=True` (or `FIR_REMOTE_FORCE_SSH=1`) forces the wire for the one case transparency would lie about — probing reachability or auth; an ssh call that *does* fail with `auth_failed` against a lookalike name now carries a hint instead of a dead end. `ip_nonlocal_bind` (routinely on for keepalived/anycast) makes every bind succeed and so bails to ssh rather than classifying the whole fleet as self, and the local environment supplies `XDG_RUNTIME_DIR`/`DBUS_SESSION_BUS_ADDRESS` — which `pam_systemd` provides over ssh — so `detach=True` still gets a transient `systemd-run --user` unit rather than silently degrading to a forked process group. `rtmux` stays on ssh and refuses a self-host outright, since `send-keys` into the local tmux server can land in the agent's own pane.

### Changed
- **Model catalog regenerated**: removed 4 aggregator model(s); 16 model(s) with changed pricing/limits.

## [1.10.2] - 2026-09-15

### Fixed
- **`tmuxspinner` could still bake the session name into the window title it was supposed to restore.** The previous fix for this (v0.92.1) guarded the ticker's user-rename detector by re-checking `_last_set` under the lock, which closes the window where another thread's paint has *fully completed* — but `_rename_to_current_title` wrote to tmux **outside** the lock and only then re-acquired it to record `_last_set`. Between those two steps the window showed a title we had written but not yet recorded, so the detector could take the lock, see an unchanged `_last_set` beside an unrecognised name, and adopt our own title as a user rename: `fir` → `fir mysess`, rendering `fir mysess mysess` from then on and "restoring" the window to a name the user never chose. The tmux write and the record are now indivisible, and `set_session_name`'s check-then-write is closed the same way (a concurrent `start()` could slip into that gap). Regression test asserts the invariant directly — every `_rename_window` call must be issued with the lock held. The lifecycle tests that caught this intermittently also stopped sleeping on `TICK_INTERVAL` multiples and now wait on a paint event, which is both deterministic under parallel load and ~6x faster.

### Changed
- **`modelcontextprotocol/go-sdk` bumped v1.7.0 → v1.8.0, and the workaround scaffolding it forced is gone.** v1.7.0 deadlocked in `ServerSession.Close` while a SEP-2575 `subscriptions/listen` stream was in flight (upstream #1160) — and fir opens one on *every* connect, so the `pkg/mcp` suite could never shut a test server down cleanly. Two real costs are now paid back. `TestManager_OnServerDisconnected_BenignOnServerShutdown` was a deliberate coverage substitution that called `handleSessionEnd` directly, bypassing the wire, because a nil `waitErr` was unreachable over a real connection; it is now a genuine wire test driven by an orderly `ServerSession.Close`. `waitForServerTeardown` tolerated a server that never released its sessions — logging instead of failing — and now fails hard with the live-session count, so a teardown hang is caught rather than absorbed. The `breakableTransport` harness stays: severing a connection mid-flight is the *abrupt* peer-death stimulus, distinct from an orderly close, and the two drive different halves of `handleSessionEnd`. v1.8.0 also bounds every buffered decode path — stdio JSON-RPC frames and SSE events cap at 16 MiB by default — which fir accepts as-is; that is a deliberate resource-exhaustion guard well above any real tool result, and fir truncates results far below it anyway.

## [1.10.1] - 2026-09-15

### Fixed
- **`/reload` did not pick up a provider you had just logged into.** Authenticate a new provider mid-session — `fir login` in another terminal, a sibling fir session, Claude Code writing the same shared `auth.json` — and the running session stayed blind to it: `/reload` (and the ACP `!reload` surface) rebuilt models, extensions, skills, themes and MCP servers, but `AuthStorage` only ever read the credential file at construction (`newAuthStorage` → `Reload`) and on OAuth token refresh. Nothing on the reload path re-read it, so `HasAuth` kept answering with the process's startup state and `GetAvailable` — which filters models by exactly that — kept omitting the provider. `ModelRegistry.Refresh` therefore did a lot of honest work over a stale credential map, which is why the symptom looked like a model-catalog problem rather than an auth one, and why restarting fir was the only cure. `Refresh` now re-reads the auth storage through its existing flock'd backend *before* rebuilding, which fixes both reload surfaces at once (they already funnel through it) and, as a free side effect, makes a logout performed elsewhere propagate too. Runtime-injected API keys are untouched: they live outside the on-disk map, and a test pins that they survive the re-read. Nothing new is logged — the reload path never sees credential contents, only the provider names `HasAuth` already exposed.

## [1.10.0] - 2026-09-14

### Added
- **`aside` gains agentic delegate mode.** Passing `goal` (with `delegate=true`; mutually exclusive with `tools`) lets the cheap delegate model drive its own **read-only** tool calls — `read`/`glob`/`grep`/`ls`, never anything mutating — in a loop until it can answer, instead of forcing the caller to know the whole chain upfront. Bounded by `max_iterations` (default 8, clamped 1-20), a 200k-char total tool-output cap and a 5-minute wall clock; hitting any cap makes one final toolless synthesis call and names the cap in the result header. `allow_tools` narrows the set and rejects anything outside the read-only four. Escalation deliberately does NOT get agentic mode (the pattern stays "delegate gathers → escalate judges"), and an exhausted delegate chain returns an error telling the caller to work inline rather than silently running the loop on the executor model. Usage is summed across the whole loop and one observable card tracks it per iteration.
- **The full OpenRouter provider-routing surface is now settable from `models.json`.** fir's loader exposed two of thirteen fields (`only`, `order`) while the underlying `github.com/kfet/ai` struct carried the rest, so the knobs that matter most for correctness and privacy were unreachable from config: `requireParameters` (only route to backends supporting every parameter in the request — the vision / reasoning-effort mismatch guard), `zdr` and `dataCollection` (Zero Data Retention routing), `allowFallbacks: false` (fail rather than silently leave the allow-list), plus `ignore`, `quantizations`, `sort`, `maxPrice`, `preferredMinThroughput`, `preferredMaxLatency` and `enforceDistillableText`. Keys are camelCase in config and translated to OpenRouter's snake_case on the wire; the three union-typed fields (`sort`, `preferredMinThroughput`, `preferredMaxLatency`) are forwarded verbatim and validated by the API rather than locally. Purely additive to the `ProviderConfig` wire format, so the published catalog overlay is unaffected.

### Fixed
- **The `aside` tool declared no host-side timeout, so it inherited the 30-second default** while its body waits on `ctx.call_tool(timeout=60)` and runs multi-minute LLM work — a documented SDK invariant violation that only survived because `CallHook`'s deadline is activity-aware and the extension happens to be chatty. It now declares `timeout=-1`; the call stays bounded by turn cancel / ESC and `side_query`'s own 600s idle timeout.
- **51 tests in `pkg/resources/testdata/aside_test.py` never ran.** A stray `if __name__ == "__main__": unittest.main()` block sat in the *middle* of the file, so everything defined after it — the streaming-card, empty-content-retry, redacted-thinking and dynamic-default-chain suites — was never collected when the file was executed as a script. The guard now lives at the end of the file, where it belongs.
- **A per-model routing override silently rewrote the built-in catalog entry it was overriding.** `mergeCompat` shallow-copies the base `OpenAICompletionsCompat`, so the merged struct's `OpenRouterRouting` / `VercelGatewayRouting` pointers still aliased the base model's — and the merge then wrote through them in place. Any built-in model carrying routing defaults would have had them mutated process-wide by one model's override, in an order-dependent way. Both merges now clone before writing, with a regression test (`TestMergeCompat_RoutingOverrideDoesNotMutateBase`). Latent today because no built-in model ships routing defaults; a live bug the moment one does.

### Documentation
- **OpenRouter / Vercel AI Gateway provider routing is now documented.** fir has emitted `provider: {only, order}` on OpenRouter requests (and `providerOptions.gateway` on Vercel AI Gateway) since the routing config landed, but the feature appeared in no `.md` in the repo and had no test — an aggregator pins a request to whichever backend it likes, and those backends differ in vision support, reasoning-effort handling, quantization and context window, so an undiscoverable pinning knob is the same as no knob. The `self` skill gains a "Provider routing" section: the key is the **per-model** `compat` block (there is no provider-level `compat`), reachable on a built-in via `modelOverrides`; routing is emitted only when the model's `baseUrl` matches the aggregator's host, so a stray key is inert rather than an error; and it names the `/endpoints` API for discovering valid provider slugs. It documents the full routing surface (see Added above). `TestModelRegistry_OpenRouterRoutingOverride` locks the JSON tag names, which are the user-facing contract.

### Changed
- **Model catalog regenerated**: added `amazon-bedrock/google.gemma-4-26b-a4b`, `amazon-bedrock/google.gemma-4-31b`, `amazon-bedrock/google.gemma-4-e2b`, `amazon-bedrock/in.openai.gpt-5.6-luna`, `amazon-bedrock/in.openai.gpt-5.6-terra`, `amazon-bedrock/us-gov.openai.gpt-oss-120b-1:0`, `amazon-bedrock/us-gov.openai.gpt-oss-20b-1:0`, `huggingface/google/gemma-3-12b-it` +2 more (+14 on aggregators); removed `amazon-bedrock/deepseek.r1-v1:0`, `amazon-bedrock/google.gemma-3-27b-it`, `amazon-bedrock/google.gemma-3-4b-it`, `amazon-bedrock/us.deepseek.r1-v1:0` (+2 on aggregators); 49 model(s) with changed pricing/limits.

## [1.9.1] - 2026-09-11

### Fixed
- **`make generate-models` had gone completely silent.** The generator imports `pkg/ai`, which pulls in `pkg/log`, whose init calls `slog.SetDefault` — and that also redirects the **standard** `log` package's default writer into fir's discard handler (deliberate for the fir binary: stray output must never corrupt the TUI or a JSON-RPC stream). For a build-time CLI whose log output *is* the product, it meant every `log.Printf` — "Generated …", the per-provider statistics, fetch-failure warnings, and now the catalog diff a release changelog is written from — vanished with no trace and an exit code of 0. `main` restores `os.Stderr` as the standard log writer before doing anything else, with a regression test.

### Changed
- **Model catalog regenerated**: added `amazon-bedrock/us.amazon.nova-premier-v1:0`; 33 model(s) with changed pricing/limits.
- **The release-time model-catalog changelog line now says what actually changed.** Every release carried the same canned "routine upstream refresh of model ids, pricing and limits", which hid whether a flagship landed or nothing at all moved. `cmd/generate-models` now diffs the fresh fetch against the compiled-in catalog on **every** run — not just when a nightly-watch flag is set — and logs a compact summary: first-party added/removed ids named explicitly (capped at 8, then `+N more`), aggregator churn rolled into counts, pricing/limit changes as a count, and an explicit "no changes" verdict so the release can drop the line entirely. `-changelog <path>` writes the same summary as a ready-to-paste markdown bullet. The diff baseline is the compiled-in catalog alone, not the catalog overlay: the overlay ships without a release, so folding it in would hide precisely the models a release compiles in for the first time. When an upstream source fails to fetch, removals are suppressed rather than caveated — everything a dead source lists looks deleted, and a ready-to-paste line that must not be pasted is a trap. The `release` skill now writes the entry from this output, and the 1.9.0 and 1.8.3 entries have been retro-fixed to their real diffs.

## [1.9.0] - 2026-09-11

### Changed
- **Model catalog regenerated**: added `huggingface/deepseek-ai/DeepSeek-V4.1-Flash`, `opencode-go/deepseek-v4.1-flash` (+2 on aggregators); removed `opencode-go/deepseek-flash` (+1 on aggregators); 11 model(s) with changed pricing/limits.

### Added
- **MCP `auth.redirect_uri` pins the OAuth loopback redirect URI**, for authorization servers that require an exactly pre-registered value and ignore the loopback port variance of RFC 8252 §7.3 (Okta). fir otherwise binds `127.0.0.1:0` and derives the redirect URI from the ephemeral port, which such a server rejects with `invalid_redirect_uri`. The configured URI is used verbatim in registration, authorization and the code grant — `localhost` and `127.0.0.1` are not interchangeable — and the callback server binds its host, port and path. Validation requires `http` on a loopback host with an explicit non-zero port and a non-empty path, no query or fragment, and rejects the field in `bearer`/`none` mode where the OAuth chain never runs; a busy port reports the configured `redirect_uri` instead of a bare "address already in use".

## [1.8.3] - 2026-09-10

### Changed
- **Model catalog regenerated**: added `opencode-go/deepseek-flash` (+7 on aggregators); removed `opencode-go/omen-alpha` (+1 on aggregators); 22 model(s) with changed pricing/limits.

### Fixed
- **A configured skill root that does not exist is no longer reported as a problem.** Relative entries in `settings.json`'s `skills` array resolve against the *session's* working directory (`addSkillsFromRoot` does `filepath.Join(cwd, path)`), so the common `"skills": ["skills"]` convention — pick up a project-local `skills/` dir — is by design absent in every session started outside such a project. Each of those sessions opened with `[Skill conflicts] … skill path does not exist`, which was wrong twice over: a missing per-project root is the expected case rather than a fault, and it is in no sense a *conflict*. `os.IsNotExist` now returns silently. A stat failure that is **not** absence (permissions, I/O) still warns, as `skill path unreadable: <err>`, since that one does mean a root the user asked for is being skipped for a reason they cannot see. The diagnostic block is now headed `[Skill issues]`: the collision classes (`duplicate-name`, `override-conflict`) are deliberately filtered out before it renders, so the only things it ever displayed were parse errors and load warnings.

## [1.8.2] - 2026-09-09

### Changed
- **Model catalog regenerated** at release time: routine upstream refresh of model ids, pricing and limits.

### Fixed
- **An `aside escalate=true` whose reasoning gets scrubbed no longer burns the whole advisor chain re-measuring a constant.** A redacted-thinking response (`no usable content (blocks: [thinking(th=0,sig=N>0)])`) means the model *did* reason and the provider scrubbed the trace; since all the output had gone into reasoning, nothing came back. It was classified as the transient empty-content blip, so one call fanned out into 8 attempts across 3 models plus the executor fallback in 77s — **all 8 redacted**, because `SideQueryStream` snapshots the entire session transcript and every candidate therefore receives byte-identical input. The trigger is `question × transcript` and it is deterministic on that pair: 31s later a differently-phrased question succeeded on the first candidate. `empty:redacted` is now split out of the transient class in `pkg/resources/builtin_extensions/aside.py` — the same-candidate retry runs with **reasoning off** (nothing left to scrub, so the model must emit text or a legible refusal), the walk does **not** advance to another model, and the answer is labelled `[advisor: … (reasoning off)]` so a degraded path is never silent. The prompt is untouched — only the effort changes — so the cached transcript prefix still hits. When the reasoning-off retry is redacted too, the surfaced error now states the diagnosis (every attempt returned redacted reasoning only; the input is likely tripping content policy; another model cannot help) and the only available remedy — the calling agent rephrasing or narrowing the question — while keeping the per-candidate block summaries as evidence. The other empty classes (`empty:noblocks`, `empty:text`, `empty:thinking`, `empty:toolcall`) keep the retry-then-advance behaviour. The `aside-advisor` skill now tells the calling agent what to do with that diagnosis.

## [1.8.1] - 2026-09-08

### Changed
- **The cache directory is now the one the OS actually specifies, per platform.** `pkg/cache.Dir` asks `os.UserCacheDir`, so extracted trees land in `~/.cache/fir/…` on Linux/BSD (or `$XDG_CACHE_HOME`), `~/Library/Caches/fir/…` on macOS, and `%LocalAppData%\fir\…` on Windows. `~/.cache` is the **XDG Base Directory** answer and it is canonical on Linux only — Apple's cache directory is `~/Library/Caches` (`NSCachesDirectory`) — so the previous hardcoded path put fir's caches in a non-standard place on every Mac it ran on, which is also the one platform whose OS cleans caches under disk pressure. `$XDG_CACHE_HOME` is honoured on *all* platforms when absolute, one step beyond `os.UserCacheDir` (which consults it on unix only): a user who exports it has said where caches go, and this matches fir already honouring `$XDG_CONFIG_HOME` everywhere for its agent dir. The abandoned `~/.cache/fir/<sub>` location is collected wherever it is no longer the real cache dir, so a Mac migrates itself.
- **One cache location and one collection policy for everything fir extracts out of its own binary.** Builtin skills, builtin extensions and the extension SDKs each answered "where does an extracted tree live, and who deletes it" differently: two hardcoded `~/.cache` paths, one `$TMPDIR` path, and no collection anywhere. New `pkg/cache` is the single answer.
  - Builtin extensions move from `$TMPDIR/fir-builtin-extensions/<hash>/` to `<cache>/fir/builtin-extensions/<hash>/`. This is also a bug fix: the `.complete` sentinel exists precisely because macOS periodic temp cleanup can delete an extension tree out from under a live session that is still launching subprocesses from it, and a cache dir is not swept by the OS. The legacy `$TMPDIR` location is collected, and its now-empty parent removed.
  - The extension SDKs (`<cache>/fir/sdks/<hash>/`) are collected for the first time. Every release shipped a new hash and nothing ever deleted the old one, so the directory grew one full SDK copy per version, forever — 22 of them on the host this was found on. This closes item 18 of `docs/pi-mono-compat-remaining.md`, which had it logged as known debt.
  - Collection is uniform: 14 days for cache trees, 3 days for the legacy `$TMPDIR` ones, aged out rather than deleted eagerly, because a running session started by an older binary still holds absolute paths into a tree the current binary will never choose. Each process refreshes the mtime of the tree it claims, so "old" means "unclaimed by any recent process", not "extracted long ago".

### Fixed
- **Builtin skills no longer leak a copy of the whole skill tree per fir process.** `pkg/resources/builtin_skills.go` extracted the embedded tree with `os.MkdirTemp`, so every invocation wrote a fresh `/tmp/fir-builtin-skills-XXXX/` that nothing ever collected — one host had accumulated 594 directories and 398 MB in a week, ~85/day. Extraction is now content-addressed under `<cache>/fir/builtin-skills/<hash>/`, the same scheme `pkg/extension/sdk` already uses for the embedded SDKs: identical content lands in the same directory, so a re-run reuses it instead of duplicating it, and the absolute skill paths handed to the model are stable across processes rather than differing per invocation. Extraction stays atomic (write to a sibling temp dir, rename into place), so concurrent fir processes never observe a partial tree. The hash covers the *post-expansion* bytes, so a change to the `{{FIR_ENV_VARS_TABLE}}` the loader injects yields a new directory rather than a stale one. Leftovers are collected on startup, in the background: older hashes under the cache dir and the legacy `$TMPDIR` extractions from earlier versions.

  - Builtin extensions move from `$TMPDIR/fir-builtin-extensions/<hash>/` to `<cache>/fir/builtin-extensions/<hash>/`. This is also a bug fix: the `.complete` sentinel exists precisely because macOS periodic temp cleanup can delete an extension tree out from under a live session that is still launching subprocesses from it, and a cache dir is not swept by the OS. The legacy `$TMPDIR` location is collected, and its now-empty parent removed.
  - The extension SDKs (`<cache>/fir/sdks/<hash>/`) are collected for the first time. Every release shipped a new hash and nothing ever deleted the old one, so the directory grew one full SDK copy per version, forever — 22 of them on the host this was found on. This closes item 18 of `docs/pi-mono-compat-remaining.md`, which had it logged as known debt.
  - Collection is uniform: 14 days for cache trees, 3 days for the legacy `$TMPDIR` ones, aged out rather than deleted eagerly, because a running session started by an older binary still holds absolute paths into a tree the current binary will never choose. Each process refreshes the mtime of the tree it claims, so "old" means "unclaimed by any recent process", not "extracted long ago".

### Fixed
- **Builtin skills no longer leak a copy of the whole skill tree per fir process.** `pkg/resources/builtin_skills.go` extracted the embedded tree with `os.MkdirTemp`, so every invocation wrote a fresh `/tmp/fir-builtin-skills-XXXX/` that nothing ever collected — one host had accumulated 594 directories and 398 MB in a week, ~85/day. Extraction is now content-addressed under `<cache>/fir/builtin-skills/<hash>/`, the same scheme `pkg/extension/sdk` already uses for the embedded SDKs: identical content lands in the same directory, so a re-run reuses it instead of duplicating it, and the absolute skill paths handed to the model are stable across processes rather than differing per invocation. Extraction stays atomic (write to a sibling temp dir, rename into place), so concurrent fir processes never observe a partial tree. The hash covers the *post-expansion* bytes, so a change to the `{{FIR_ENV_VARS_TABLE}}` the loader injects yields a new directory rather than a stale one. Leftovers are collected on startup, in the background: older hashes under the cache dir and the legacy `$TMPDIR` extractions from earlier versions.

## [1.8.0] - 2026-09-07

### Added
- **`github.com/kfet/distkit` wired in as a DORMANT second update path — this is a bridge release.** distkit is the family's single home for binary distribution and self-update (six sibling repos already use it; `pkg/update/brew.go` is in fact where distkit's brew support was lifted from). fir is the tool you need in working order to recover from a bad update, so no shipped binary performs its first swap with an implementation the fleet has not already exercised read-only. In this release distkit **resolves and reports only**; `go-selfupdate` still performs every byte of the actual swap, and `pkg/update` is untouched as the update path. The swap moves to distkit in a later release, gated on this one running clean on the fleet and producing agreement data. `pkg/update/distkit_dormant_test.go` parses every Go file in the module and fails if any of them so much as names `distkit.Update`, `Main`, `Download`, `Apply`, `StagingDir` or `UpgradeViaBrew` — the dormant path cannot swap, by construction, including via code added tomorrow.
- **`fir update -check`** — report-only update check backed by distkit. Prints the running and latest versions and exits **3** when an update is available (0 up to date, 1 on error) so a fleet script can branch without parsing text. Nothing is downloaded or written. A Homebrew-managed install is reported as such, with the `brew upgrade` command to use.
- **Asset-name parity test against the real distribution repo.** `TestDistkitAssetNameParity` fetches the latest `kfet/fir-dist` release and asserts distkit renders exactly the asset names it publishes, for all five shipped platforms plus `checksums.txt`. It skips when GitHub is unreachable or the anonymous API budget (60/hour, shared per IP by a NAT'd fleet) is spent; `FIR_PARITY_STRICT=1` turns those skips into failures for a release check.

### Changed
- **The cached 24h background update check now runs both resolvers and records disagreement.** go-selfupdate remains authoritative; distkit resolves concurrently (so the shadow adds latency only when it is the slower of the two), on its own 15s lifetime detached from the caller's cancellation — the authoritative result returns without waiting, and a shadow that merely lost the race must not be recorded as a failure — and anonymously — no `gh auth token` exec on a startup path, and no resolution path that differs between a host with `gh` logged in and one without, which is what makes the agreement data interpretable. Disagreement, or a shadow that cannot resolve at all, is logged at WARN and persisted in `<agentDir>/update-check.json` as `distkit_version` / `distkit_error`, so a fleet can be swept after the fact without debug logging having been enabled at the right moment. The cache stays in fir: a CLI-oriented distribution library should not own a state file in another program's agent directory. When go-selfupdate cannot complete the check at all — the API path it uses is capped at 60 requests/hour *per IP*, which a NAT'd fleet spends between its own hosts — a distkit resolve that succeeded anyway is logged at WARN and deliberately not cached, since an entry with no authoritative version would satisfy the 24h fast path and silence the update notice for a day.
- **Model catalog regenerated** at release time: routine upstream refresh of model ids, pricing and limits.
- **`update-check.json` is now written atomically** (temp file + rename). It is written twice per check, and a concurrent fir process reading a half-written file would throw away a good result.

## [1.7.1] - 2026-09-04

### Fixed
- **Extension integration tests no longer flake with `callHook …: timed out`.** The test harness sent a JSON-RPC request and only *then* registered its response waiter, so a reply that landed inside that window was dropped by the pump goroutine and the caller burned the full 20s `rpcTimeout` before failing — reproducibly on loaded CI runners, and not fixable by widening the timeout. Unclaimed responses are now parked and picked up by `recv`.

## [1.7.0] - 2026-09-04

### Added
- **New `codex-usage` builtin skill** — reports OpenAI Codex / ChatGPT subscription usage (plan type, rate-limit windows, credits) from `GET chatgpt.com/backend-api/wham/usage`, using the OAuth token fir stores for `openai-codex` (all accounts, including `openai-codex#<accountId>` slots) or the Codex CLI's `~/.codex/auth.json` as a fallback. Windows are labelled from their declared `limit_window_seconds` (5-Hour / Weekly / Monthly) rather than by slot, since which window lands in which slot varies by plan.

### Changed
- **Model catalog regenerated** at release time: routine upstream refresh of model ids, pricing and limits.

## [1.6.4] - 2026-09-03

### Changed
- **Model catalog regenerated** at release time: routine upstream refresh of model ids, pricing and limits.
- **`self_handoff` no longer wipes the visible chat in the TUI.** A handoff reset the LLM context *and* cleared the terminal transcript, so the whole conversation vanished the moment the tool fired — disruptive, and the wipe was purely display state the new session did not need. The new-session path is now split (`startNewSession(initialPrompt, prependContext, preserveTranscript)`): `/new` and `/clear` keep clearing everything, while a handoff keeps the scrollback and appends a muted in-line rule — `──── context handoff — new session started (previous context cleared) ────` — so the new session's briefing and first message read as one continuous history. Transient state (activity spinner, pending tool components, status line, footer, streaming component) is still reset either way. Known limitation: an `auto_compaction_end` event calls `rebuildChatFromMessages()`, which rebuilds the container from the *current* session's messages and would drop the preserved pre-handoff history; that is rare immediately after a handoff (the context is fresh) and fixing it properly means deciding when a preserved prefix should survive `/session`, `/tree` and theme rebuilds, so it is left as is.

## [1.6.3] - 2026-09-03

### Fixed
- **`fir auth refresh` now accepts an account slot key, not just a provider id.** The command prints slot keys in its own output (`<slot> <label> <outcome> …`) and slot keys are what `fir login list` and `fir logout` speak — but the positional argument was validated as a provider id only, so pasting one back in (`fir auth refresh anthropic#me@x.com-inventory`) answered `Unknown OAuth provider` right above a list that visibly contained its provider. The argument is now split on the first `#`: the provider half is validated as before, and when an account half is present exactly that slot is refreshed, leaving its siblings untouched. A bare provider id still refreshes every slot, default first. An unknown slot under a valid provider now says so and lists the provider's actual stored slot keys instead of falling through to the unknown-provider path or silently refreshing everything, and when the argument contained a `#` the unknown-provider error names the *provider half* it rejected so it lines up with the list printed beneath it. Bash and zsh completions now offer stored slot keys for `fir auth refresh`.

### Changed
- **Model catalog regenerated** at release time: routine upstream refresh of model ids, pricing and limits.

## [1.6.2] - 2026-09-03

### Fixed
- **`fir update` works when two taps provide `fir`.** Resolving the fully-qualified formula name relied on `brew info --json=v2 --formula fir`, which exits non-zero with `Formulae found in multiple taps` in exactly that case — so fir fell back to the bare keg name and `brew upgrade fir` failed with the same ambiguity error. The tap is now read from Homebrew's own `INSTALL_RECEIPT.json` in the keg directory (`.source.tap`), which is unambiguous, costs no subprocess, and works even when `brew` is not on `PATH`. `brew info` and the bare keg name remain fallbacks.

### Changed
- **Model catalog regenerated** at release time: routine upstream refresh of model ids, pricing and limits.

## [1.6.1] - 2026-09-03

### Changed
- **Model catalog regenerated** at release time: routine upstream refresh of model ids, pricing and limits.
- **`review-and-fix`, `ship-it`, and `wrap-up` skills now carry a Writing section.** Commit subject line only, PR description one sentence, comments only where necessary.

## [1.6.0] - 2026-09-02

### Added
- **`fir auth refresh [provider]` keeps an OAuth login alive with zero inference.** fir previously only refreshed an access token as a side effect of running a turn, so a machine that sits idle — a chat-relay bot host, a rarely-touched fleet box — eventually let its *refresh* token expire and needed an interactive browser re-login, which is miserable on a headless box. The workaround was a daily cron running a full agent turn (`fir -p "reply with: ok"`) purely to trigger the internal refresh path, burning subscription quota and starting a tools-enabled agent to achieve a side effect. `fir auth refresh` does exactly the refresh grant and nothing else. It refreshes **every stored account slot** of the provider (default account first), reports one terse tab-separated line per slot (`<slot> <label> <outcome> expires=<RFC3339> in=<duration>`), keeps going when a slot fails, and exits non-zero if any did — so cron and the journal can see it. It is generic over fir's declared OAuth providers: the token endpoint, client id, body encoding and headers all come from the extension's `declare_oauth_provider` spec and the `auth_post_exchange` hook still runs, so provider-specific normalisation (Anthropic's 5-minute expiry buffer) still applies. Nothing about Anthropic is hardcoded beyond it being the default provider name. By default a credential more than an hour from expiry is left alone rather than needlessly rotated (`--within DURATION` to change the guard, `--force` to override). Rotation and write-back go through the same flock-protected `auth.json` path fir's own mid-turn refresh uses — there is no second writer. Note for anyone testing it: copying the agent dir does **not** isolate a `--force` run — the refresh token in the copy is the same credential upstream, so the grant rotates the real one; a real `--force` test needs a separate login.

### Fixed
- **A live session no longer wedges permanently on `401 OAuth access token has been revoked` when its credential is rotated by another process.** Anthropic **revokes the previous access token the instant a refresh grant rotates the credential** — the old token does not linger until its stated expiry, it dies immediately. fir cached the resolved credential in memory and only ever re-read `auth.json` on an *expiry* it could see locally, so a session that was live across a rotation (another fir session refreshing, or `fir auth refresh` from cron) kept presenting a token that was already dead while its cached `expires` still read hours into the future. Nothing in the expiry-driven path would ever fire, and the session 401'd forever against an `auth.json` that was perfectly healthy on disk. `AuthStorage` now notices out-of-process rotation two ways: key resolution stats `auth.json` and re-reads it when the file changed (cheap, and it covers every provider, not just the one with a retry path), and the request path resolves through a new `RefreshApiKey` that re-reads unconditionally — so the provider's existing 401/403 retry sees a *different* key and retries once instead of giving up. Deliberately, an unchanged key after the re-read is surfaced as an error rather than triggering a fresh grant: a genuinely dead credential must not produce a storm of failing refreshes. This is what makes a cron keepalive safe to run on a host with live fir sessions.

### Changed
- **Model catalog regenerated** at release time: routine upstream refresh of model ids, pricing and limits.

## [1.5.0] - 2026-09-02

### Changed
- **Model catalog regenerated** at release time: routine upstream refresh of model ids, pricing and limits.
- **The advisor path (`aside` with `escalate=true`) no longer pays a full prompt-cache write on every escalation.** A side query replays the whole executor conversation and appends the one-off question, and the only breakpoint sat on that question — a block that can never recur — so with more than the ~20-block automatic lookback of tool calls between escalations every escalation re-wrote the entire history at flagship rates. Side queries now place *anchored rolling breakpoints*: one at the previous side query's write point (an exact prefix read of what was written last time), one at the current last **stable** history entry (writing only the delta, and becoming the next call's anchor), and none on the question. "Stable" excludes a trailing assistant turn, which is the one message guaranteed to be rewritten before the next escalation — it carries the in-flight `aside` tool call that `StripUnmatchedToolCalls` removes for this request and that is restored, with its tool result, by the next one. Anchors are keyed by session **and** model — an advisor-chain fallback to a different model is a different cache namespace — and held in a bounded map; a compacted or rewritten history is detected by content hash and degrades to a plain delta write rather than pointing at the wrong message. The side-query request is also marked for **1h cache retention per call**, without touching executor writes the way the global `FIR_CACHE_RETENTION` switch would, degrading to the default 5m TTL for models that don't support it.
- **`PrefixGuard` no longer conflates advisor traffic with executor traffic.** Side queries hash into their own `<session>:sidequery:<model>` namespace, so a `-vv` cache-invalidation trace names drift that actually belongs to the request it is describing. The guard also stops hashing `cache_control` markers, which move by design every turn and previously produced a spurious "message changed" on essentially every single turn.

### Added
- **Side-query token accounting is now visible.** `SideQueryResult` and the terminal streaming `usage` delta carry `tokens_in`, `tokens_out`, `cache_read` and `cache_write` through the extension bridge and the Python SDK, and `aside` footers both its observable card and its tool result with a compact `in 1.2k · read 48.3k · write 612 · out 900` line, summed across every attempt the escalation made (candidate probes, empty-content retries, executor fallback) rather than just the one that answered. Without it, whether an escalation hit the advisor cache or paid a full write was unobservable from outside the process.

## [1.4.2] - 2026-09-02

### Changed
- **Model catalog regenerated** at release time: routine upstream refresh of model ids, pricing and limits.
- **MCP auth messages now name the in-session `/mcp login` form, and `/mcp login|logout` complete server names.** A server needing OAuth reported only `run: fir mcp login <server>` — sending a user who was already at a fir prompt out to a second terminal for a flow the session can run itself. Both message sites (the `*AuthRequiredError` text and the expired-token line in `fir mcp list`) now share one `loginHint` helper and read `run: /mcp login <server> (or: fir mcp login <server>)`, slash form first because the message is nearly always read inside a session. Separately, `/mcp login` and `/mcp logout` gained argument autocomplete over the configured server names, via the existing `CommandArgSpec.SubCommands` mechanism that already backs `/skills install`; `/mcp <name>` and `/mcp reload` are unchanged.

## [1.4.1] - 2026-09-01

### Changed
- **Model catalog regenerated** at release time: routine upstream refresh of model ids, pricing and limits.

### Fixed
- **Newer Anthropic OAuth models no longer fail with a version error.** The `anthropic-auth` builtin extension identifies itself to the OAuth endpoint as `claude-cli/<version>`, and that version was pinned at `2.1.112`. Anthropic gates recent models on the advertised Claude Code version, so selecting one (e.g. `claude-fable-5-1`) died with `400 ... does not support this model; version 2.1.251 or newer is required`. The pin is now `2.1.257`.

## [1.4.0] - 2026-09-01

### Added
- **`fir /<command>` runs slash commands from the CLI.** A leading-`/` argument used to resolve as a *skill* only, so `fir /changelog` died with `unknown skill "changelog"`. It now resolves skill first (back-compat — a skill named like a command still wins), then falls back to the interactive slash command registry: `fir /changelog`, `fir /session`, `fir /mcp`, `fir /model sonnet`, `fir /theme` and extension-provided commands all launch fir and execute exactly as if typed at the prompt. Headless modes (`-p`, `--output-mode json`, ACP) fail fast with `command /x requires interactive mode`; unresolvable names report both unknown-skill and unknown-command context. Bash and zsh completion now offer built-in commands alongside skills after `fir /<TAB>`.

### Changed
- **Model catalog regenerated** at release time: routine upstream refresh of model ids, pricing and limits.

### Fixed
- **Flaky `TestSetupSession_DeferExtensions_FasterThanBlocking`.** The deferred-extension invariant was asserted with a 500ms wall-clock cap, which blows past under the race detector on a loaded machine while saying nothing more than a generous budget does. The cap is now 5s — still a sixth of the 30s the test's blocker extension sleeps for, so the invariant it checks is unchanged.

## [1.3.7] - 2026-09-01

### Changed
- **Model catalog regenerated** at release time: routine upstream refresh of model ids, pricing and limits.
- **`release` and `ship-it` skills now point at the canonical update path instead of hand-copying binaries.** The `release` skill's PATH-reconciliation step used to *offer* to `cp` the freshly `make install`ed binary over a shadowing `fir` on `PATH`, keeping a `.prev` backup — guidance that put locally built, unpublished artifacts onto hosts and left multi-MB litter behind. Step 10 now diagnoses and reports only (nothing is published yet, so there is nothing to reconcile against), and a new post-publish section — gated on the existing green-CI signal — reconciles a shadowing binary with `fir update` run on the host that carries it, including the `hash -r` re-check and the "already up to date" no-op trap for dev builds. `ship-it`'s deploy step makes per-host `fir update` the rollout and demotes `make deploy HOST=<host>` to an explicit exception. `make deploy`'s behaviour is unchanged, but the target now carries a comment saying it is not the update path.

## [1.3.6] - 2026-09-01

### Changed
- **Model catalog regenerated** at release time: routine upstream refresh of model ids, pricing and limits.

### Fixed
- **Anthropic `refusal` / `sensitive` / unrecognised stop reasons lost their diagnosis.** The `message_delta` SSE handler mapped those raw stop reasons to `StopReasonError` but never set `ErrorMessage`, so the turn reached the agent loop empty and the user saw only its last-ditch backstop ("provider reported stop_reason=error with no error message"). The handler now sets a truthful message naming the **raw** stop reason — the model declined, the response was filtered, or Anthropic shipped a value fir does not know — without clobbering an `ErrorMessage` an earlier error path already set. Wording deliberately avoids anything `ratelimit.IsRetryableError` matches: these outcomes are terminal, not re-rollable.

## [1.3.5] - 2026-08-30

### Fixed
- **Flaky Python SDK extension tests under parallel `make all`.** The fake-host harnesses waited only 3–5s for a subprocess extension's JSON-RPC response, so interpreter startup under full-build load could time out `init` (`handoff_ext_test`, and the same pattern in `mood_ext_test`, `demo_ext_test`, `fir_ext_test`). All of these are early-exit polls, so the deadlines widen to 20s at no cost on the happy path.
- **`fir update` corrupted Homebrew installs.** On a brew-managed install (`brew install kfet/ai/fir`), `/opt/homebrew/bin/fir` is a symlink into the Cellar, so self-update rewrote the binary *inside the keg* while Homebrew still recorded the old version — the next `brew upgrade` silently reverted it. `fir update` now detects a brew-managed executable and delegates to `brew update && brew upgrade kfet/ai/fir`, streaming brew's output. Detection is deliberately conservative (anything uncertain falls through to self-update); the sole hard failure is a Cellar-resident binary with no `brew` on PATH, which stops with an explanation rather than corrupting the keg.

### Changed
- **Model catalog regenerated** at release time: routine upstream refresh of model ids, pricing and limits.
### Fixed
- **`fir pty kill` orphaned everything the window had started.** The underlying `firpty` tore a window down by SIGKILLing its session leader and nothing else, so a language server, a build, or any command the shell had launched kept running with its terminal closed under it. Bumped to `firpty` v0.2.0, which signals the process **group** — SIGHUP first so terminal-attached programs flush, then SIGKILL after a grace period — decides whether to signal from whether the terminal still has a holder rather than from a pid that may have been recycled, and closes the master last so the window's final output is still captured. The same release also reaps windows whose program exited on its own (they used to stay zombies for the life of the server) and fixes `alive` reporting on the output stream rather than on the process.

## [1.3.4] - 2026-08-29

### Changed
- **`handoff-nudger` is far less chatty, and now knows about the 1h prompt cache.** It nudged at the lower of 150k tokens / 60% of the window and repeated every 40k, which on a 1M-window model meant nagging from 150k onwards — while the prefix was cache-warm and a re-read cost ~0.1x input, i.e. noise. The ceiling moves to 500k / 65% (repeat every 100k), and a second trigger fires at 30% of that ceiling (floored at 100k, capped at the ceiling) once the session has been idle past `idleMinutes` (65) — by then the provider's extended cache has expired and every further turn pays full input on the whole prefix plus a fresh cache write, so that is the cheap moment to cut over. Idle is measured turn-end to turn-start, so a single long-running turn (which keeps the cache warm with its own API calls) never reads as idle, and the first turn of a cold streak is exempt from the `nudgeEvery` throttle so the cheap cut-over turn is never suppressed by a nudge 20k tokens earlier — only the first, so a slow-cadence session (cold on every turn) is nudged once rather than continuously. The cold-cache threshold is derived from the ceiling rather than being its own config key, so the knob count grows by one (`idleMinutes`) and no more.
- **Model catalog regenerated** at release time: routine upstream refresh of model ids, pricing and limits.

## [1.3.3] - 2026-08-28

### Fixed
- **`fir skills list|show` and `fir /<skill>` honour the `skills` paths in `.fir/settings.json`.** The CLI called `resources.LoadSkills` with `IncludeDefaults` only — the user dir, `.fir/skills` and builtins — never constructing the `ResourceLoader` a live session builds, so settings-declared skill directories and package-contributed skills were invisible to the inspection and slash-resolution commands while the running agent loaded them fine. All three call sites now go through the same loader (settings manager + package resolver), so the CLI and the TUI's `/skills` can no longer disagree.
- **`/mcp reload` now picks up a token minted by another process.** `fir mcp login <server>` in a second terminal writes `auth.json` from outside the session, whose credential store was read once at startup and whose per-server credential cache never looked at disk again — so a reload diffed configs, saw no change, and left the server down until a full restart. `Manager.Reload` re-reads the store and invalidates the cache before diffing (skipped for a memory-only store, and non-blocking so a reload never parks behind an interactive login). The reload path that creates the *first* manager re-reads too.
- **A corrupt `auth.json` no longer wipes in-memory credentials on reload.** `AuthStorage.Reload` replaced its whole credential map with an empty one when the file failed to parse; now it keeps what it holds and records the error, so a mid-session reload cannot log the session out of every provider. A subsequent login still repairs the damaged file.
- **Flaky supervisor tests under parallel `make all`.** `remote_test.TestSupervisorExecution` charged a login shell's profile sourcing against fixed 20–30s bounds, so machine load could turn an exit-code assertion into a timeout. The bounds that are not about expiry are now generous, and the SIGTERM test scales its wait to the measured startup cost.

### Changed
- **Model catalog regenerated** at release time: routine upstream refresh of model ids, pricing and limits.

## [1.3.2] - 2026-08-28

### Fixed
- **`release` skill: `gh --json` output could still be unparseable.** A shell exporting `CLICOLOR_FORCE`/`FORCE_COLOR` makes `gh` write ANSI escapes into its `--json` output while still exiting 0, so `jq` fails with "Invalid numeric literal" — this, not a transient error, was the real cause of the 45-minute poll hang fixed in 1.3.1. `NO_COLOR=1` does *not* override `CLICOLOR_FORCE`, and `gh --jq` is colourised too; the snippet now unsets the forcing variables. *Probe hygiene* gains the general rule: never assume a `--json` flag yields clean JSON, and inspect the raw bytes before writing an unparseable probe off as transient.

## [1.3.1] - 2026-08-28

### Fixed
- **`release` skill: post-publish workflow poll could hang for 45 minutes.** The prescribed `gh run list --json … 2>&1` merged stderr into output that must parse as JSON, so a transient `gh` error made `jq` fail and the probe read "broken" as "not ready". The snippet now checks the exit code and validates JSON, and a new *Probe hygiene* section states that an errored or unparseable probe is a failure — never a reason to keep polling.
- **`release` skill: `--version` verification could pass on a stale binary.** Step 10 now runs the exact path `make install` writes — resolved as `go install` resolves it (`GOBIN` if set, else `GOPATH/bin`) — and reconciles it against `command -v fir`, instead of trusting a bare `fir --version` that PATH may resolve to a shadowing copy.
- **`merge-to-main` skill: no check that local `main` is current**, which allowed a release to be cut on a base 10 commits behind `origin/main`. A new step 0 fetches and verifies before merging.
- **`merge-to-main` / `rebase-on-main` skills: CHANGELOG entries could land in an already-released section.** Rebasing across a release boundary relocates `[Unreleased]` entries conflict-free, and the existing diff check still looks clean. Both skills now require confirming entries sit under `## [Unreleased]`, not merely that they exist.

### Changed
- **`make install` warns when `fir` on PATH is not the binary it just installed** (silent when fir is absent from PATH or is a symlink to the go-install target), so a shadowing copy can no longer make a fresh install look like it did nothing.
- **Model catalog regenerated** at release time: routine upstream refresh of model ids, pricing and limits.

## [1.3.0] - 2026-08-28

### Added
- **`auth.authorization_servers` for remote MCP servers.** An ordered list of OAuth issuer URLs that *replaces* the ones a server advertises in its RFC 9728 protected-resource metadata, for servers whose metadata is absent, wrong or unreachable. When set, a failed metadata fetch is no longer fatal (scope discovery still uses the document when it is there), and a stored token minted by an issuer no longer on the list is never reused — including across a restart.

### Changed
- **Model catalog regenerated** at release time: routine upstream refresh of model ids, pricing and limits.

## [1.2.2] - 2026-08-27

### Fixed
- **`/update` failed to restart, dying with `reexec failed: exec …/.fir.old`.** The self-updater renames the running binary to `.<name>.old`, moves the new one into place and deletes the old file — so by the time the restart ran, `os.Executable()` (`/proc/self/exe`) pointed at a deleted path. The update flow now restarts into the path `SelfUpdate` reports it replaced, so the queued messages and extension state saved for the restart are actually consumed. If a reexec target has vanished anyway, fir now says the binary was replaced and to restart manually instead of emitting a bare exec failure.

### Changed
- **Model catalog regenerated** at release time: routine upstream refresh of model ids, pricing and limits.

## [1.2.1] - 2026-08-27

### Fixed
- **In-flight tool progress is now visible in ACP clients.** A tool's status message was only put in the `tool_call_update` *content*, but clients render their live spinner label from the update's `title` — so a running `pipe`/`wait` showed a generic animating verb instead of what it was doing. The status message now goes out as the title as well as the content, and the completion update restores the call's original title so a finished call is not left labelled with its last progress message.
- **A cancelled turn leaked per-tool-call state.** Tool calls that never receive an end event (cancelled or errored turn) left their pending args and title in the ACP session's maps for its whole lifetime; the end of a turn now clears them.

### Changed
- **Progress strings are front-loaded.** Clients truncate the spinner label to ~12 runes, so `wait`, `pipe` and `aside` now lead with the useful part: `rl-reset 7/60` instead of `wait poll 7: step 1/1 Bash`.
- **Model catalog regenerated** at release time: routine upstream refresh of model ids, pricing and limits.

## [1.2.0] - 2026-08-26

### Added
- **A Claude subscription rate limit now says when it resets.** The `provider-usage` extension already polls `oauth/usage` and caches the `five_hour` / `seven_day` windows, so it now also listens for `provider_error` and, on an Anthropic OAuth rate limit, notifies (level `warning`): `Anthropic 5-hour limit reached — resets Feb 25, 6:00 PM EET (in 42m)`. The instant comes from the error body when it carries one, else from the cache, else from a provider-indicated delay long enough to be a window reset rather than a transient backoff — the error path only ever reads the cache file, never refreshes it. Nothing is said when no reset time is known, the window label is never guessed, and API-key accounts are untouched.

### Fixed
- **`resets_at` timestamps were silently dropped on Python 3.9.** The status-bar countdown parsed them with `datetime.fromisoformat`, which only learned to accept a trailing `Z` in 3.11 — and the failure was swallowed by a bare suppress, so on a stock macOS Python the usage indicator just quietly lost its `(1h20m)` suffix. Parsing now normalises the offset.

### Changed
- **Model catalog regenerated** at release time: routine upstream refresh of model ids, pricing and limits.

## [1.1.1] - 2026-08-25

### Fixed
- **A demo extension integration test could fail *after* it had already passed.** `demoProc.send` called `t.Fatalf` on write errors, but it also runs on the background pump goroutine that answers the extension's outbound calls — so a late request answered just after `t.Cleanup` closed stdin surfaced as `send: write |1: file already closed` against a finished test, failing CI at random with no real defect (hit on the v1.1.0 CI run). Teardown now sets a `closed` flag *before* closing the pipe, `send` treats a write that loses that race as a silent no-op, and error reporting moved from `Fatalf` to `Errorf`, which is the only one of the two that means anything off the test goroutine. Pinned by a deterministic regression test that fails against the old `Fatalf` path.

## [1.1.0] - 2026-08-25

### Added
- **The interactive TUI footer now shows the version you are actually running** (`fir 0.99.1`, right-aligned on the pwd/branch/session line, matching `fir --version` with no leading `v`). The footer already told you when a *newer* release existed but never what was in front of you, so "which build is this window?" meant quitting or opening another shell — awkward on a fleet host with several long-lived sessions on different binaries. It reuses the package-level version `SetVersion` already stores, so nothing new is plumbed through from `main`. The version is the least important thing on that line and is dropped first when the width gets tight — extension statuses survive, then the pwd is truncated — and an empty version renders nothing at all. A latent overflow was fixed on the way: at width ≤ 0 the pwd line skipped truncation entirely and rendered wider than the terminal.

### Changed
- **Model catalog regenerated** at release time: routine upstream refresh of model ids, pricing and limits.
- **`ship-it` now finishes the job: it cuts and publishes a release, and worktree cleanup is no longer optional.** The skill previously stopped after the ff-merge and gated cleanup on an explicit `Mode: do, final.` tag in the task text — so the common case left a merged branch and a stale worktree lying around, and shipping a change still required a separate manual release pass. The mode gate is gone (cleanup is unconditional), and two orchestration steps sit between merge and cleanup: invoke the existing `release` skill (version from `CHANGELOG.md`'s `[Unreleased]` section, `make all`, `VERSION` + `CHANGELOG.md`, commit, tag, install), then complete its Publishing step — `make publish` plus the post-publish GitHub Actions monitoring, or `make deploy HOST=<host>` when the target is a specific host. Both steps *delegate* rather than restate: the release procedure lives in one place and this skill points at it, which is the same discipline `ship-it` already applies to `review-and-fix` and `merge-to-main`. One contradiction had to be resolved explicitly — the `release` skill gates publishing on user confirmation, which would stall an autonomous run, so `ship-it` declares its own invocation to be that confirmation. `ship-wt` was updated in step, since it embeds a verbatim description of what `ship-it` does into every task text it spawns and would otherwise keep emitting now-meaningless `final` tags.

## [1.0.0] - 2026-08-23

### Added
- **The `self` skill now enumerates the legal `api` values for custom models, and names the failure they cause.** `api` is the wire-protocol selector, so an OpenRouter fragment written with `"api": "openai"` (a provider name) loads fine, appears in `--list-models` and `/model`, and only dies per-request with `no API provider registered for api: openai` — a debugging cycle the skill's "Adding Custom Models" section did nothing to prevent. It now lists the eight `API` constants from `github.com/kfet/ai` with the command to re-derive them, states the model → provider → built-in-default precedence for `api` (and that only a built-in provider's model may omit it), and records that a *missing* `api` instead rejects the whole custom-model load — so every custom model vanishes, `--provider X` says `Unknown provider "X"`, and the real error is visible only in the interactive `/model` selector. Also documents `apiKey`/header resolution: `!cmd` runs a shell command, a bare value is used as an env var name when that variable is set, else literally — there is no `${VAR}` interpolation.
- **OpenRouter OAuth (PKCE) login is now a built-in auth extension** (`openrouter_auth.py`), replacing the config-dir drop-in. OpenRouter's flow is PKCE-shaped but not RFC 6749 — no `client_id`, the redirect travels as `callback_url`, no `state` round-trip, and the "token endpoint" (`POST /api/v1/auth/keys`) takes a JSON body and answers a bare `{"key": …}` — so it uses fir's imperative `auth_provider` path: the extension drives PKCE generation, the loopback callback server, the browser open and the exchange through the bridge helpers. The minted user-owned `sk-or-v1-…` key is stored in `auth.json` under the `openrouter` slot, where `AuthStorage.GetApiKey("openrouter")` finds it before any env-var or models.json fallback — so an OAuth'd OpenRouter account needs no literal API key anywhere in models.d/models.json. Keys never expire (no refresh token; `expires=0`, refresh is a no-op), and the provider record now carries `OAuthProviderID: "openrouter"` plus a KeyLink, so `fir login list`, `fir login openrouter` and `fir logout openrouter` treat it like every other first-class provider. Unit-tested end-to-end against a local fake exchange server (happy path, missing code, HTTP-error mapping, refresh no-op).
- **Migration note:** if you previously installed the `openrouter_auth.py` drop-in in `~/.config/fir/extensions/`, delete it — the built-in now owns the `openrouter` auth-provider ID, and the stale copy (which lacks `builtin: true` frontmatter) fails its handshake with "auth provider ID \"openrouter\" conflicts with built-in provider" on every `fir login`.

### Fixed
- **Two tests depended on the host's real environment variables and failed on machines with live credentials.** `TestRefreshLive_ClearsStateAndDiskCache` asserted that `RefreshLive` leaves `liveModels` empty, but `StartLiveModelFetch` re-populates it for any provider with auth — including an exported `OPENROUTER_API_KEY` on a developer's shell, which made the test fail with "expected liveModels cleared, got 1 entries" everywhere except CI. The test now clears the relevant key env vars via `t.Setenv`. Similarly `TestManager_StartFailures_Empty` scanned the host's global extensions dir (`~/.config/fir/extensions`) as part of discovery, so any user-installed extension that fails to start leaked into its expected-empty failure list; it now isolates `XDG_CONFIG_HOME` to a temp dir.
- **A user's `aside.json` advisor/delegate pin never took effect at all — the defect that made every other bug here so hard to diagnose.** `_advisor()` memoized on first access, and the `@fir_ext.tool` decorator evaluates it at *import* time — before the host's init handshake populates `fir_ext.config_dirs`. So the memoized value was always the built-in default, read from an empty config-dir list, and every later call returned that stale default. Because `aside` is a builtin, `ext_reload` refuses it, so nothing could dislodge it for the life of the session — and `/aside-advisor` confidently reported a value that was not the one in the file. The practical effect is worse than a config simply being ignored: there was no way to change the routing to test a hypothesis, and no way to observe what the routing actually was, so an investigation into a failing advisor could be sent down entirely the wrong path. The config is now re-read per access — two stat calls and a small JSON parse, free next to the LLM call it is about to route — so pins work, mid-session edits take effect on the next escalation, and `/aside-advisor` is a live view instead of an echo. (Whether the `escalate` parameter appears in the tool *schema* remains fixed at session start; the host collects schemas during the handshake.)
- **`aside escalate=true` hard-failed whenever the chain head failed without saying why.** The chain walk advanced only on `_is_model_unavailable_error`, which is substring matching (`404`, `not_found_error`, `does not exist`, …) against the provider's error text — but a provider can assert `stop_reason=error` and supply no text at all. Before `github.com/kfet/agent` v0.1.3 that case was laundered into `response had no usable content (blocks: []) (stop_reason=error)`, matching no signature, so the walk returned immediately with healthy candidates still sitting behind the dead head, breaking the module's own guarantee that "escalation NEVER disables itself on a dead chain". v0.1.3 (bumped here) intercepts it upstream and synthesises `provider reported stop_reason=error with no error message (provider=… model=… blocks: …)`, which fir now classifies as unavailability: cool the model off, advance the chain. It is deliberately *not* retried on the same candidate — upstream already classifies that text as terminal, so a retry would spend a round trip to reach the same verdict with less information — and it is matched as a short stable substring rather than a regex over the parenthesised tail, which is the part most likely to drift. A test pins the full verbatim v0.1.3 wording so upstream drift fails loudly instead of silently dead-ending a chain again.
- **Conversely, an empty response is now treated as the transient blip it is, including the `blocks: []` variant.** An earlier structural rule read an empty block list as proof of a failed call. That *was* true against agent < v0.1.3, where a message-less provider error wore exactly that costume. From v0.1.3 the costume is gone, so every remaining `no usable content` error comes from a stream that did not error — a live model that genuinely rendered nothing. It is retried once and advanced past, and the model is never cooled off. This also keeps the ambiguous residue safe: a provider that asserts neither an error nor a stop reason lands in this class and degrades gracefully rather than getting a healthy model benched. Note that fleet telemetry gathered before the bump counted `blocks: []` events that were in fact costumed hard failures; those now resurface under the synthesised wording, so the two populations are not directly comparable.
- **An advisor failure could still be a hard error even though a working executor model was sitting right there.** The terminal executor fallback ran only when the chain was walked to exhaustion. Now a route-shaped failure (transport, auth) stops the walk *without* cooling the model off — we have no evidence it is dead — and terminates on the executor, which answers with an `[advisor failed (<reason>) — answered on executor model]` note naming the actual fault instead of asserting an unavailability that was never established. Walking the remaining candidates was rejected: the default chain is all-Anthropic, so a provider-wide fault (429, bad key) would spend N doomed calls to reach the same executor. Two carve-outs surface immediately and are **not** retried or advanced, because they are attributable to the *request* rather than the route: context overflow (another model receives the identical oversized prompt, so the retry is near-certainly futile *and* expensive — it re-sends a whole context window of input tokens — and the existing "shrink the prompt" hint is the actionable answer), and user cancellation (firing another LLM call after Ctrl-C is actively hostile). The cancellation check runs first in the walk, so not even the empty-content retry can fire a call after an abort.
- **One blip banned the advisor for the entire session.** `_mark_model_unavailable` wrote a permanent tombstone into a module-level set, on the assumption that unavailability is a steady state — "the model is dead, stop probing it". The head of the default chain is *intermittent*: it fails some calls and answers others, so a single failure silently cost the best advisor until the process restarted, with no way to clear it (`aside` is a builtin, so `ext_reload` can't reset the module either). It is now a circuit breaker with backoff: a failure opens it for 60s, doubling per consecutive failure to a 30-minute cap, and a successful call closes it and resets the count. That settles "intermittent vs genuinely dead" empirically instead of by assumption — a blip costs one skipped escalation and recovers within a minute, while a genuinely dead model backs off to near-zero probe cost. Resetting the failure count on success (rather than only the deadline) is what stops an intermittent model ratcheting itself into the 30-minute cap over a long session.
- **Escalation could silently become a no-op.** When every candidate in the chain was already cooling off (or nothing was resolvable at all), chain resolution returned an empty list, no candidate was probed, and the executor answered with *no note* — because the note was gated on "we recorded at least one candidate error on this call". The caller had explicitly asked for advisor judgement, got its own model's answer back, and had no signal that the escalation never happened, so it would treat that answer as advisor-endorsed. Exactly the class of silent misdirection this whole change exists to remove. The note is now gated on "a role was requested and nothing advisory answered", covering both the chain dying on this call and the chain having been cooled off before it started; only a call that requested no role at all answers silently.

## [0.99.1] - 2026-08-22

### Added
- **An available update is now visible inside the interactive TUI, not just on CLI paths.** `pkg/update`'s cached, async check already ran for interactive sessions, but its result was a one-shot message that scrolled away — so fleet hosts silently drifted versions behind. The footer now carries a compact, persistent, actionable indicator (`⬆ 0.99.1 · fir update`) driven by the same check (no second mechanism, no blocking network call), and it disappears the moment the running binary is current. `/update` already existed to act on it.

## [0.99.0] - 2026-08-21

### Added
- **`handoff-nudger`, a new builtin extension: nothing was telling the agent when a session had become too expensive to continue.** Auto-compaction fires at 70% of the context window, which on a 1M-window model is ~700k tokens — so a long session happily re-reads a 400k-token prefix on *every* turn. Prompt caching works exactly as advertised (fresh `input` stays around 2 tokens/turn), and that is precisely the trap: the cost is entirely **cache-read**, it grows linearly with conversation length, and nothing bounds it. One measured 198-turn session ended at `cacheRead=422,917` on its final turn, 45.7M cache-read tokens in total, ~$46, and never compacted once — 4x the next biggest line item on that account, and the reason a sub window drained in under two hours. `self_handoff` (curated briefing plus bookmarks) already existed and is strictly better than compaction, which is lossy and in-band; the missing piece was the trigger. The extension reads `agent.info` after each `turn_end` and, once context crosses the lower of `atTokens` (150k) and `atPercent` (60% of window), injects a `[SYS_EXT]` note telling the agent to finish the current request, bookmark what matters and hand off — re-nudging every `nudgeEvery` (40k) further tokens, with `off` to disable. Configured via `handoff-nudger.json` in a config dir (project `.fir/` over `~/.config/fir/`), the same mechanism `aside` uses; no new core surface. Delivery is `ctx.prepend` and *only* `ctx.prepend`: `send_message` without `deliver_as` is log-only and the model never sees it, and `deliver_as="followUp"` calls `Agent.FollowUp`, which makes the agent answer the nudge out loud — in a relayed chat that is an unsolicited message to the user. `prepend_context` appends a `[SYS_EXT]`-wrapped user message to live agent state and deliberately does not touch the system prompt, so the nudge itself does not invalidate the prompt cache. A shrinking context (post-compaction, session rewind) resets the high-water mark, so the re-nudge interval cannot be stranded above a level it can never beat again. Verified end-to-end against a live agent: at 22k tokens silent, at 145k nudged, the agent finished its task, bookmarked the key result and handed off into a child session at 24.8k.
- **A coverage gate (`covgate`), adopted with an honest exclusion ledger rather than a green light that means nothing.** fir was the only repo in the family without one; it was also 67.0% covered, which is exactly why a straight `-min=100` gate would have been theatre — 212 of 237 files hold at least one uncovered statement, so a file-level ignore list that reaches 100% today has to exclude 95% of the tree, and 81% of what survives is `models_generated.go`, a generated lookup table that covers itself via `init()`. `make coverage` therefore runs **two tiers off one profile**. Tier 1 is the sibling convention verbatim — `-ignore=.covignore -min=100` — and it is an *invariant*, not a trend: one uncovered statement in a gated package fails the build. Its scope is small (372 statements) but it is real, because `pkg/ai` (hand-written), `pkg/envvars`, `pkg/mcp/history` and `pkg/modes/print` were taken to exactly 100% as part of this change rather than excluded. The `.covignore` patterns are deliberately **non-recursive** (`[^/]+\.go:`), which buys the two properties that make a 1.2% gate worth having anyway: a subpackage can be promoted without its parent (`pkg/session/store` need not wait for `pkg/session`), and a **brand-new package is gated at 100%** until someone consciously adds it to the ledger — so the gate's teeth are on new code. Tier 2 is the whole tree with no ignore file at `COVERAGE_FLOOR` (66), which catches catastrophic rot in the part tier 1 cannot see; ratchet it up, never down. The ledger itself is split into two labelled sections and the distinction is load-bearing: **structural** (process entrypoints, Bubble Tea rendering, self-update, re-exec, OS clipboard, generated code — covering these tests the terminal or the OS, not fir) versus **pure debt** (ordinary testable Go, 59.3% of the tree, listed with no excuse offered). Laundering the second as the first is how these files become permanent. `BACKLOG.md` carries the quantified debt and a promotion queue ordered cheapest-first — the first six units are sub-day, which is what stops a ledger of 2,000-statement packages from never moving. Gate lives inside `make all`: `-j` hides the ~38s non-race coverage pass under the race pass, and an unenforced gate is decoration. covgate is pinned as a **go.mod tool directive** (`go tool covgate`, matching acp-kit and slack-acp) rather than `go run …@version` — the version is then visible to `go get -u` and dependabot instead of rotting in a Makefile string no update tool reads, and it costs one `// indirect` require plus two `go.sum` lines because covgate has zero dependencies. `go-licenses` deliberately stays on `go run …@version`: a tool directive for it would drag ~25 requires and ~750 `go.sum` lines into the very module graph it exists to audit. `make test-cover` stays the exploratory per-function dump; `make open_coverage` browses the gated profile.
- **`pkg/ai`, `pkg/mcp/history` and `pkg/modes/print` are now at 100% statement coverage.** New tests cover the Bedrock IAM credential envelope (round-trip, bearer-token and malformed-JSON rejection), model/provider registry deregistration and priority ordering, the package-level `IsBuiltInApi` wrapper, the thinking-off fallback's pass-through and its post-start-error guard (a late error must *not* silently retry and duplicate streamed content), the alpha-prefix token split (`gemini.5` → `gemini` + `5`), malformed version tokens, unknown channel roles, and print mode's image attachment, prompt-failure and non-assistant-final-message paths. One genuinely unreachable branch was deleted instead of excluded: `ExtractFamily`'s empty-family fallback could not fire, because `modelIDTokens` always returns at least one token — `strings.Split` never yields an empty slice and every loop iteration appends. Its now-unused second return value went with it, and the invariant that licensed the deletion is now pinned by a property test running over adversarial ids *plus every model id in the shipped catalogue*, so it fails loudly if a future edit reintroduces a no-append path. Writing that test immediately earned its keep by catching a false assertion in its own first draft: degenerate ids that normalise away to nothing (`-`, `.`, `-preview`) legitimately yield an empty family, verified byte-for-byte identical before and after the deletion.

### Fixed
- **A test rollback silently deleted every built-in Bedrock model for the rest of the `pkg/models` run.** `TestBedrockAccountModelOverrides` registers one scratch model under the *real* `amazon-bedrock` provider, but rolled back with `ai.UnregisterProviderModels("amazon-bedrock")`, which deletes the whole provider key — taking all 118 genuine Bedrock models with it. `ai.GetProviders()` derives from those keys, so from that point on `amazon-bedrock` was no longer a *built-in* provider, and catalog-overlay validation (which may only add models to built-in providers) rejected the embedded catalog with a thoroughly misleading `"baseUrl" is required when defining custom models`. The damage stayed invisible until an overlay actually carried Bedrock entries, and then failed only in a full-package run — every affected test passed when run alone, which is the worst possible signature. The rollback is now the surgical `ai.UnregisterModel`, and a cleanup registered *before* it (cleanups run LIFO, so it runs last) asserts the provider still has models, pinning the invariant at the site that broke it.
- **Node SDK test failures were silently ignored by `make all`.** The `test-node-sdk` recipe was `command -v node && node …_test.js || echo "node not found — skipping"`, so a *failing* test took the `||` branch, printed the skip message and reported success — the entire Node SDK suite has been non-blocking. Found by deliberately breaking a Node SDK behaviour and watching the target still pass. Now an `if`/`else`: absent node still skips, a failing test fails the build.
- **Extension shutdown handlers were cut off mid-work, and `fir observe` reported cleanly-exited sessions as crashed.** Two independent bugs on the same path. First, the shutdown events (`session_end`, `session_shutdown`) were emitted fire-and-forget and followed by a blind sleep — 250ms in `Stop`, 500ms in `ShutdownAndCollect`, 100ms in `ReloadOne` — before the bridge context was cancelled and the extension processes killed. Any handler that outlived its grace lost its work permanently, with no error anywhere: on slow hardware (an RPi, a loaded CI runner) a handler doing real work simply never finished. Events are now delivered as JSON-RPC **requests** and awaited: the ack means the handler returned, so anything it did — a `set_session_data` call, a sidecar write — has already landed, and `ShutdownAndCollect` collects data that is complete by construction rather than by grace period. The wait is a *hard* cap (`shutdownAckTimeout`, 2s), deliberately not `CallHook`'s activity-aware deadline, which an extension with a chatty background thread would reset indefinitely and hang shutdown. Extensions are awaited concurrently, so the cost does not scale with extension count, and the happy path is now *faster* than the sleep it replaced — an ack arrives in milliseconds where every exit previously paid the full grace. All three bundled SDKs (Python, Node, Go) reply once the handler returns, even if it raised, and reply immediately when no handler is registered; an extension built against an older SDK never replies and simply waits out the cap, which is no worse than before. Second — and the actual cause of the observed misreporting — the observe extension's status was clobbered by event ordering: every event runs in its own SDK worker thread, so a slow `agent_end` (`status="idle"`) could land *after* `session_shutdown` (`status="ended"`) and resurrect a session that had already exited. `observe` classifies "pid gone but status still running/idle" as **crashed**, so a clean exit was reported as a crash. A longer grace period made this *more* likely rather than less, which is why no amount of waiting ever fixed it; `ended` and `crashed` are now terminal and no later event can overwrite them (non-status fields still apply, so late activity counters remain useful). The e2e regression test that caught this failed roughly one run in three and now passes 20 for 20.

### Changed
- **Model catalog regenerated** at release time: new upstream models picked up (`grok-4.20` multi-agent/reasoning variants plus `grok-4.3`/`4.5`/`4.6`, the `openai/*-fast` served-endpoint family, `Qwen3-VL-235B-A22B` instruct/thinking, `step-3.5`/`3.7-flash`, `tencent/hy3`), plus routine pricing/limit refresh.
- **Catalog overlay: the three Bedrock `global.openai.gpt-5.6-*` models now reach the fleet without a binary release.** v0.98.3 compiled them into `models_generated.go`, but the published overlay carried no `amazon-bedrock` entries at all, so every host still on an older binary was blind to them. Added as overlay entries carrying only what upstream asserts (id, name, api, pricing, context, modalities — no behavioural fields inherited from a sibling), which `publish-catalog.yml` mirrors to `kfet/fir-dist` on merge, so the fleet picks them up within the 1h TTL. `generatedAt` is bumped deliberately rather than left alone: a binary loads whichever of its embedded snapshot and its cached document has the later timestamp, so republishing with an unchanged timestamp would be silently ignored by every 0.98.3 host, whose embedded snapshot already carries it.
- **Retired the `hack/` directory.** It was a Kubernetes-ism — a junk-drawer name with no admission criteria, which is how a release-pipeline template and an unrelated one-off debug script ended up as its only two occupants. The `go-licenses` template moved to `release/notices.tpl`, alongside the existing `homebrew/` release inputs (`make notices` and `.github/workflows/release.yml` are otherwise unchanged).
- **`hack/verify-orphan-toolcall.sh` is now a real e2e test** (`tests/e2e/acp_orphan_test.go`). The script hand-rolled the whole harness — a `sed`-derived session-dir slug, a hardcoded `bin/fir` path, `sleep`-separated JSON-RPC on stdin and a Python stdout parser — and nothing ran it: not the Makefile, not CI, not `make all`. The coverage it was the only thing asserting was therefore rotting silently, because `pkg/session/store/orphan_test.go` stops at the store layer and the ACP suite never loaded an orphaned transcript. The port reuses the existing `runFirWithDelay` harness and the real `store.SessionDirForCwd` instead of duplicating the slug format, and pins the contract one layer up: the actual binary, over a real `session/load`, replays a synthesized `failed` tool result for *both* parallel orphans, persists neither, and repairs the truncated final line **additively** — appending the newline that stops the next append gluing on, while leaving the partial bytes in place as inert garbage.

## [0.98.4] - 2026-08-21

### Fixed
- **`fir` package updates died with "fatal: Cannot fast-forward to multiple branches" on 5 of 7 fleet hosts.** `pkg/pkg` `Pull()` ran `git pull --ff-only`, and `git pull` is the one git command that decides *what* to merge by reading `FETCH_HEAD` — a file git rewrites non-atomically. fir's own `Fetch()` (`git fetch --tags origin`) runs on these very clones at session start, so a second fir session on the same host interleaves its fetch with the fetch inside our pull, and the merge step then reads a clobbered file: duplicated merge candidates give "Cannot fast-forward to multiple branches", a lost entry gives "no such ref was fetched". This is a race, not per-host config — which is why it looked transient and why the dev box mostly escaped it. Measured before fixing: 200 pulls against a background fetch loop produced 63 failures with the exact field error. Notably a *statically* poisoned `FETCH_HEAD` does **not** reproduce it, because pull re-fetches and overwrites the file first; only a genuine race, or a `FETCH_HEAD` with several merge candidates at merge time, does. `Pull()` now resolves the tracked branch from the clone itself, fetches that branch **by name**, and fast-forwards to the remote-tracking ref — never consulting `FETCH_HEAD` at all. Ref updates are atomic, so a racing fetch can at worst leave the clone one commit behind, which the next update picks up. The upstream comes from `@{u}` with an `origin/<branch>` fallback rather than a hardcoded `main`, so a package pinned to a non-default branch still updates. A fetch that loses the ref lock to a racing fetch (`cannot lock ref …: is at X but expected Y`) is no longer fatal on its own: the rival fetch has already moved the ref, so the fast-forward is still attempted and the fetch error surfaces only if that fails too. **Detached HEAD** — a package pinned to a tag or sha via `CloneRef` — has no branch to fast-forward: `Pull()` refreshes refs and tags and returns nil, leaving the pin intact, because updating a pinned package is a re-pin through `CheckoutRef`, not a pull; previously it failed outright with "You are not currently on a branch". Same shape as the fix already shipped in `kfet/fir-exts` `7fd8a55` (`fleet/converge.sh`).
- **A transient empty response from the advisor killed the whole `aside` call — every third escalation, measured.** Anthropic intermittently returns a *successful* response (`stop_reason=stop`) carrying only a redacted thinking block and no text, which fir's side-query path surfaces as `response had no usable content (blocks: [thinking(th=0,sig=940)])`, plus a `blocks: []` variant. On 2026-08-11 that was 42 of 74 aside calls on one host (34 thinking-only, 8 no-blocks) and 15 of 56 on another — a steady drip since 2026-07-03, no burst, no hour-of-day pattern, no correlation with local config (neither host has an `aside.json`, their `settings.json` differ). It is transient: the same question that failed three times running succeeded on a re-probe hours later. Yet empty content was the **only** failure class in the advisor chain walk that dead-ended: a 404 gracefully walks `fable-5 → opus-4-8 → opus-4-7 → executor`, while an empty response got no retry, no chain advance and no executor fallback. It is now its own retryable class — retried **once** on the same candidate after a short backoff, then advancing to the next chain candidate, then falling through to the existing executor-model fallback, with the chained-error message preserved when everything is exhausted. Crucially the model is **not** memoized via `_mark_model_unavailable`: it is alive, it blipped, and memoizing would degrade the chain for the entire session over a hiccup. The retry and the advance are visible on the observable card (`retry:empty` / `advance:empty`) rather than silently swallowed, and the executor-fallback note distinguishes "returned no usable content" from "unavailable". Overflow and connection errors are deliberately **not** retried. Note the durable fix belongs in fir's Go SideQuery streaming client — one transport-level retry there would fix this for every `side_query` caller and make the same-candidate retry here redundant; this change is the graceful-degradation layer (chain-advance and executor fallback are policy only the extension knows), not the root fix.
- **The default advisor chain was hardcoded and had already drifted below the executor's own model.** `aside.py` shipped a static `fable-5 → opus-4-8 → opus-4-7` default while hosts were running `claude-opus-5` as their executor — so "escalate to a stronger model" could silently route to a **weaker** one, policed only by a unit test that forced a human to bump a constant on every registry addition. The default chain is now resolved at call time from `ctx.available_models()` (the session registry's live-and-authed set — a local bridge call, no network), ranked with the same helpers the degrade path already used: Fable tier above Opus, then major/minor, strongest first, top 3; delegate takes the highest live Haiku. New flagships are picked up with zero code changes. Two ranking bugs that only a live host exposed were fixed in the process, and both are exactly the failure this feature exists to prevent. The id patterns *required* a minor version, so the bare, live `claude-opus-5` was unrankable and the first dynamic chain came out byte-identical to the stale static one (`fable-5 → opus-4-8 → opus-4-7`) — the minor is now optional for every tier, and the chain on that host is `fable-5 → opus-5 → opus-4-8`. And date-stamped ids were rejected outright, but the only live Haiku on that host was `claude-haiku-4-5-20251001`, so the delegate role resolved to nothing and delegation was silently disabled — snapshots are now ranked strictly *below* the bare alias of the same version and deduped away when both are live, so the same model is never probed twice, while the snapshot is used verbatim when it is the only live spelling (never normalised to a bare alias the API may reject). Sonnet is still not considered (escalating to a mid tier defeats the purpose). Resolution never raises: an empty, erroring or Anthropic-less registry — or a host too old to implement the verb — degrades to the bundled static chain, which is now documented as a last-resort fallback only. Precedence is unchanged: an explicit `aside.json` `advisor`/`delegate` value still wins over everything, and `off`/`none` still disables the role. The two drift tests (`DefaultAdvisorTracksHighestAnthropicFlagship`, `DefaultDelegateTracksHighestAnthropicHaiku`) were **deleted** — pinning a fallback constant to the registry head is meaningless once the head is resolved dynamically, and a test that forces a manual bump for no behavioural gain is a test that lies. They are replaced by `DefaultAdvisorFallbackIsSane` / `DefaultDelegateFallbackIsSane`, which assert what still matters: the fallback specs parse, rank, are ordered strongest-first, and actually exist in fir's bundled model registry.

## [0.98.3] - 2026-08-17

### Changed
- **Model catalog regenerated** at release time: new upstream models picked up (`gpt-5.6-luna` / `-sol` / `-terra` on Bedrock, Qwen3.8 family including `Qwen3.8-2.4T-A95B` and `qwen3.8-27b`, `nemotron-3.5-lightning`, `dots-3-note-preview`), plus routine pricing/limit refresh.

## [0.98.2] - 2026-08-15

### Fixed
- **`rexec` (and everything built on it) failed against every Mac in the fleet.** The remote argv was `ssh <host> timeout -k 5 <secs> bash -l -s`, and macOS has no `timeout` — it is GNU coreutils, which Homebrew installs as `gtimeout` — so every single call to a Mac died instantly with `command not found`, exit 127, no work done; a whole incident had to be driven through raw `ssh` in Bash instead. The bound is now a **one-line bash supervisor passed as the ssh command**, needing nothing on the remote host but bash and `sleep`: it backgrounds `bash -l -s` under job control, so the command leads its own process **group**, and a watchdog TERMs that group, waits the grace, then KILLs it, reporting the same clean 124 with partial stdout/stderr. The trick that keeps it this small is that `set -m` does two jobs at once — POSIX only redirects an async command's stdin to `/dev/null` when job control is *off*, so the backgrounded child still reads the user's script **verbatim off the ssh channel**. Nothing is staged, encoded or re-quoted, and `$0`, `$$` and shell error prefixes are exactly what they were before the bound existed. No probe (an extra round trip per host that still fails where neither binary exists) and no per-host shim to install. Two details are load-bearing and easy to get wrong: the supervisor text carries no newline and no single quote, so one `shlex.quote` makes it survive being re-parsed by whatever login shell the host has (zsh on macOS, even csh), and `ssh -T` is now mandatory — a background job reading from a *tty* takes SIGTTIN, so against a host with `RequestTTY yes` the call would return 149 having run nothing. A TERM/HUP/INT delivered to the supervisor is forwarded to the group; when the *local* side gives up first the remote is usually never signalled at all (no pty means no HUP, and the ssh mux holds the channel open), so the watchdog is the backstop there, bounded by `timeout_s` — GNU `timeout` could not see a dead client either. The old "remote host lacks GNU `timeout`" hint is gone: we no longer run it, so a 127 about `timeout` is now honestly the user's own command failing.
- **`rexec detach=True` silently never ran the job on macOS.** The non-systemd launcher was `( setsid /bin/bash runner & ) &`, and macOS has no `setsid` either — the subshell failed, the outer fork still exited 0, `rexec` reported success, and `rjob` then sat in `state=unknown` with an empty log forever. There is now a third tier, `( set -m; nohup /bin/bash runner & ) &`: job control gives the runner its own process group (so `rjob kill`'s `kill -TERM -$PID` still signals the group, since the runner records its own `$$`) and `nohup` shields it from the HUP when the ssh session goes away.
- **A `rexec` timeout that produced no output at all now says why it might have.** The remote bound's clock starts when the supervisor launches `bash -l`, so it covers the child's *login-shell startup* — sourcing `/etc/profile`, `/etc/profile.d/*`, `~/.profile` — exactly as the old `timeout -k` argv wrapper did. Against a host with a fat profile a very small `timeout_s` can therefore expire before the user's first line ever runs, and the envelope that comes back is a bare `outcome=timeout`, exit 124, both streams empty: indistinguishable from a command that hung, one that prints nothing by design, and one that never started. A 124 with nothing on either stream now carries a hint naming the login-shell-startup case and pointing at `timeout_s`. It asserts only what is true, so it stays honest for a legitimately silent `sleep 999`; a timeout that *did* produce partial output is left alone, because the output is the diagnosis and a hint would only add noise. This surfaced as a red `test_expiry_kills_the_whole_process_group_and_reports_124` on CI only: the test hardcoded a 1-second bound, which on a loaded GitHub runner expired while the child was still sourcing profile, so stdout was legitimately empty rather than lost (data already written into a pipe cannot be destroyed by killing the writer — the kernel holds it until the reader drains it). The test now measures the login-shell startup the machine actually pays and scales its bound to it, and a new sibling pins the opposite contract — a bound expiring *during* startup reports a clean 124 with empty streams — which is load-monotonic by construction: heavier load makes the profile slower, which makes the assertion more certain rather than flakier. Verified on two real Linux hosts including a 1-vCPU box under 8x CPU oversubscription.
- **The v0.98.1 "remote host lacks GNU `timeout`" hint is superseded and removed.** v0.98.1 shipped a shell-agnostic fix for that hint (it only matched bash's wording, so the zsh phrasing macOS actually emits — `zsh:1: command not found: timeout` — never fired it). The wrapper removal above lands in the same release and deletes the argv-level `timeout -k` the hint existed to explain, so the code path can no longer execute: `_missing_remote_timeout` and `_RC_NOT_FOUND` are gone with it. A 127 mentioning `timeout` from `rexec` is now honestly the user's own command failing, which is what the hint was there to deny.

## [0.98.1] - 2026-08-14

### Fixed
- **model-watch reported ~220 phantom "changed" models every night.** The churn count compared freshly fetched costs against the values already written into `models_generated.go`, but aggregator prices arrive as $/token × 1e6 and carry float noise (`0.30000000000000004`), while the generator emits them rounded to 8 decimals. Every aggregator model therefore looked changed forever — on a catalog regenerated minutes earlier. Both sides now round through one `roundEmitted()`, and the first observed run went from 220 to 3.
- **fir leaked a goroutine on every MCP reconnect under protocol 2026-07-28.** Each connect opens a SEP-2575 `subscriptions/listen` stream, and go-sdk derives that stream's context from `context.Background()` inside `Client.Connect` — so it does not unwind when the connection dies; only `ClientSession.Close` cancels it. `handleSessionEnd` dropped the dead session without closing it, stranding one `mcp.callSubscriptionsListen` goroutine per reconnect for the life of the process, so a long-running fir against a flaky MCP server accumulated them indefinitely. It now closes the session it is retiring. Separately, `installReconnectedSession` could store a session dialled concurrently with `Manager.Close()` — after Close had already snapshotted the sessions to close — stranding that session and its listen goroutine too; it now tests the shutdown signal under the entry lock (Close closes `done` before snapshotting, making the handoff airtight) and closes the session instead of installing it. Both are covered by `go.uber.org/goleak` regression tests. A refused install now reports so, instead of letting `tryReconnect` log a reconnect that never happened and letting the loop redial in a tight spin; `reconnectLoop` also stops when the manager is shutting down or its entry has been removed, not only when its context is cancelled. The initial-connect path (`startServer`, used by `Start` and `Reload`) shared the same window and now goes through the same guarded install, so a dial in flight when `Close` runs is refused and closed rather than silently stranded.

### Changed
- **Model catalog regenerated** at release time: new upstream models picked up across providers (Gemini 3.7 Flash, Grok 4.6, GLM 5.3, DeepSeek V4 Pro, Seed 2.x and others), plus routine pricing/limit refresh.
- **`github.com/modelcontextprotocol/go-sdk` v1.6.1 → v1.7.0 (MCP protocol 2026-07-28).** No production behaviour change beyond the leak fixes above. Test-side rework for the new protocol: servers may no longer initiate `roots/list`, `elicitation/create` or `sampling/createMessage` mid-request and must ask via Multi Round-Trip Requests (SEP-2322), so the roots, elicitation and sampling tests now go through `InputRequests`/`InputResponses`; `tools/list_changed` requires the client to opt in via one `subscriptions/listen` at connect, which a server honours only for capabilities it advertised at discovery. SEP-2577 deprecated logging and made the level a per-request `_meta` value, so a 2026-07-28 server cannot deliver `logging/message` notifications — `TestManager_LoggingHandler` is deliberately narrowed to assert fir-side level mapping only.

## [0.98.0] - 2026-08-11

### Added
- **Nightly model-watch: fir now notices new models by itself, and opens a PR instead of waiting to be told.** The catalog overlay (v0.86.0) solved *distribution* — merging `pkg/models/catalog-v1.json` updates the whole fleet without a release — but nothing solved *detection*: a human still had to read a launch blog and go looking, which is how Claude Opus 5 cost an evening. A scheduled `model-watch` workflow now runs `cmd/generate-models` against upstream every night, diffs the result against the catalog compiled into the checkout, and opens (or updates) a single rolling PR on `bot/model-watch` when upstream has models fir does not know about. It never merges, never releases and never publishes the overlay — publishing stays a push-to-main trigger, so the human merge is the approval gate. The PR body distinguishes genuinely NEW models from mere metadata churn and, for each new model, names the fir-specific curated fields (compaction, adaptive thinking, reasoning-effort values, SWE score, compat) that its closest compiled-in relative has and it does not — the relative being found with the generator's own lineage heuristics, now shared in `pkg/ai/family.go` (`ExtractFamily`, plus a generation-stripped `ExtractLineage` and a comparable `GenerationVector`) rather than a second set of guesses. Noise, not detection, is the failure mode that kills a feature like this, so the default `-trigger curated` opens a PR only for a new model on a first-party provider, or one whose product line fir already ships; pure pricing/limit churn (219 models on a typical night) and models that merely vanished upstream are reported but never trigger, aggregator suffix variants (`:batch`, `:free`, `:exacto` — OpenRouter enabled `:batch` for ~55 ids in one go) are recognised as variants of models fir already has, and models already shipped by the committed overlay count as known. Past 50 qualifying models the run declares an upstream anomaly and opens nothing. `-trigger all-new` / `any-diff` and an overlay toggle are available from `workflow_dispatch`. Upstream flakiness produces neither a PR nor a red badge: `-strict` treats any failed source as a no-run, because a partial fetch looks exactly like a mass deletion. When a PR is opened the run also proposes the corresponding catalog-overlay entries, so merging reaches the fleet within the TTL without a release; those entries carry only what upstream asserts (id, name, api, pricing, context, modalities, and this model's own compat) — never a behavioural field inherited from a sibling, never an inferred SWE score, and never `baseUrl`/`headers`, which the overlay validator forbids. Hand-curated overlay entries are never rewritten, a model whose compat the overlay schema cannot express is skipped with a reason instead of published in a quietly weaker form, and the proposed document is validated with `models.ParseCatalogOverlay` — the very code that loads it in production.
- **`/doctor` warns when a stale `defaultModel` pin is shadowing a newer provider default.** Three layers can set a default model (app/bot config → per-host `settings.json` → the provider's own `DefaultModelID`, which the catalog overlay can move without a release) and a stale lower layer silently beat a newer upper one forever — a host sat on `claude-opus-4-6` long after the built-in default moved to `claude-opus-5` and nothing said a word. `session.Introspection` (the `agent.info` bridge method) now carries a `diagnostics` array of actionable configuration problems, and the builtin `doctor` extension renders it above the failure history, naming the pinned value, the value it shadows, the exact file to edit, and the two ways out. It is a warning only — an explicit pin is a deliberate act and is never rewritten. The bar for warning is deliberately high, because a wrong warning trains the operator to ignore the check: fir stays silent unless the provider's own current default is a strictly newer generation of the *same product line* as the pin, with both ids known to fir and both carrying a comparable generation. No pin, a current pin, an id fir does not know (very likely a valid custom `models.json` model), a different line (`opus`→`sonnet` is a cost choice, not staleness), a dated or `-preview` spelling of the same generation, a pin *newer* than the default, and any id pair that cannot be ordered (`kimi-k2-thinking`, `deepseek-r1`) all stay silent.

### Fixed
- **`make test` failed on any machine with `tag.gpgsign = true`.** The `pkg/pkg` git fixtures set a fixed author identity by environment but inherited the developer's global git config, so a perfectly normal signing setup turned `git tag v1` into a signed annotated tag and six tests died with `fatal: no tag message?` — on that machine only. Both fixtures now go through one `testGitEnv()` helper that also neutralises `GIT_CONFIG_GLOBAL`/`GIT_CONFIG_SYSTEM`.

## [0.97.0] - 2026-08-09

### Fixed
- **`forge_tool` could write an extension that fir would never load, and report it as success.** Forging an extension whose source lacked comment frontmatter produced a syntactically valid file in `~/.config/fir/extensions/` that `scanExtDir` skipped forever and silently (a file is an extension only when it is executable **and** carries a `# ---` frontmatter block **and** is not `builtin: true`) — while forge replied "loaded extension '<name>' … No new tools detected", which reads as success and costs an hour of debugging. `forge_tool` now validates and repairs the source *before* writing: it compiles it (syntax errors are rejected up front, with the line number), prepends `#!/usr/bin/env python3` when missing, and injects a minimal `# ---` frontmatter block with the extension's `name` when absent. Frontmatter that would defeat discovery or mislead is a hard error instead of a silent write: a malformed `# ---` block, `builtin: true`, or a `name:` that disagrees with the file basename; a valid block merely missing `name:` is repaired in place. After `reload_extension`, forge no longer guesses from a tool-list delta — it asks the host, over a new `list_extensions` RPC (`ctx.list_extensions()` in the Python SDK), which extensions are *actually running*, and returns `is_error` naming the file and likely causes when the freshly written one is absent. An extension that loads but registers no tools is now reported as loaded-with-no-tools, so the two cases are distinguishable; an extension mode-gated out of the current session is reported as written-but-not-loaded rather than as a failure; and a host that cannot answer (no extension manager wired) gets wording that asserts neither. Injected frontmatter deliberately declares no `modes:`, so a forged extension loads in every mode. Separately, `scanExtDir` stopped being silent: skipping an executable file for missing frontmatter logs at debug with the path and the fix, and a file that *has* valid non-builtin frontmatter but lacks the executable bit logs at warn. Expected skips (`builtin: true`, files that are not extensions at all) stay quiet.

## [0.96.0] - 2026-08-09

### Fixed
- **Reloading an extension name that was never discovered now fails instead of reporting success.** `Manager.ReloadOne` ended with `if found == nil { return nil }`, so when a name was neither found by discovery **nor** currently running, the call did literally nothing and returned success — the `reload_extension` RPC answered `{ok:true}` and `ext_reload` / `forge_tool` reported a reload that never happened. That cost a real ~30-tool-call misdiagnosis: an extension file lacking its `# ---` frontmatter was never discovered, the reload silently no-op'd, and the conclusion drawn was the false "reload can't add tools to a live session". `ReloadOne` now returns `extension %q not found in discovery (found: …)`, listing the names that *were* discovered — it does not attempt to explain *why* the file was skipped. The genuine stop-only unload (not discovered but running, i.e. the file was deleted mid-session) still succeeds and is logged at INFO. **Behaviour break:** a `reload_extension` RPC for an unknown name now returns a JSON-RPC error instead of `{ok:true}`.

## [0.95.0] - 2026-08-04

### Added
- **`autoresearch`: benchmark integrity lock + wall-time efficiency stats.** An autoresearch campaign optimises the metric emitted by `autoresearch_bench.sh`, but nothing stopped an experiment worktree from editing that script — a change could rewrite its own benchmark, "win", and get merged with the tampered script, invalidating the whole campaign (a self-confirming loop). A new `lock_benchmark` tool computes the sha256 of `autoresearch_bench.sh` and writes `autoresearch.lock` (sha256, path, iso timestamp, git short sha) in the campaign root, next to `autoresearch.jsonl`; the `autoresearch-create` skill calls it right after the baseline. `run_experiment` now finds that lock by collecting every `autoresearch.lock` across the repo's worktrees and deduplicating them **by content** (the campaign's lock is routinely committed, so sub-worktrees inherit identical copies — one logical lock); one distinct lock governs the run, and several distinct locks are refused as ambiguous rather than guessed at, so an experiment cannot authorise itself by re-locking its own rewritten benchmark. It hashes the benchmark before running and **refuses** (returns `success: false`, `is_error`) when it differs, naming both hashes and the fix (revert the change, or re-baseline + re-lock with user consent). Deleting the benchmark, or a lock that is unreadable or missing its hash, is refused too. Fully back-compat: with no lock file present it runs exactly as before, noting that no lock is set. Separately, `run_experiment` measures and returns `wall_ms`, `log_experiment` persists it, and `/autoresearch` now reports total wall time, keep rate (keeps/total), and wall time per kept win. No token-cost numbers are invented — the extension cannot see them.

### Fixed
- **Installed fir packages' extensions and skills were invisible under `--mode acp`.** A package installed with `fir install` (recorded in `settings.json`, its files under `~/.config/fir/packages/…`) loaded normally in the TUI — `started extension ext=reminders` — but under `--mode acp`, with the same cwd and only `--mode` differing, its extension was never discovered and its `SKILL.md` was absent from the skills list; copying the same file into `~/.config/fir/extensions/` made it load, proving it was neither the mode filter nor the file. The cause was that the ACP session-setup path never wired the resources the `cmd/fir` CLI/TUI path did: it built the `ResourceLoader` with **no `PackageResolver`** (so `GetPackageExtensionPaths()` was empty and package-contributed skills never loaded) and called `extension.Setup` with **neither** the package extension files nor the settings `extensionPaths` directories. A package-provided *auth* extension could not load at all, because ACP's `Initialize` auth-provider bootstrap omitted those extra sources too. ACP now wires the `PackageResolver` into its resource loader and feeds both the package extension files and the resolved settings dirs into the session extension setup and the auth bootstrap; the auth path gained an `ExtraExtensionFiles` source, which is load-bearing rather than redundant — the manager re-runs discovery on reload / lazy `session_start`, so without it package auth extensions would be dropped on the second pass. To close this drift class — where a new mode or a new source kind silently misses wiring the CLI already had — the two overlapping option fields collapse into one embedded `ExtraSources{Files, Dirs}` on both `SetupOptions` and `AuthSetupOptions`, populated by a single `extension.ResolveExtraSources` constructor shared across all four call sites (CLI, `login`, ACP session, ACP auth), and the thrice-repeated "append-if-absent by name, with project/global shadowing package" merge is extracted into one `mergeConfigsByName` helper that is now the sole home of that precedence rule. The `# modes` filter was untouched.

## [0.94.0] - 2026-08-03

### Added
- **Default per-call timeout for MCP tools, with true cancellation.** Every MCP tool call the model dispatches is now bounded by a default 120s wall-clock timeout (the MCP ecosystem norm is 60s; fir is more generous so slow-but-legitimate tools — browser automation, large fetches/queries — aren't clipped). Previously fir had *no* per-call MCP timeout, so a hung server hung the whole turn until the user hit ESC. On expiry the underlying `tools/call` is genuinely cancelled — the derived context is a child of the turn context, so cancellation propagates into the go-sdk MCP client and unwinds the round-trip — and the model gets a clean `MCP tool "…" timed out after 2m0s …` result rather than a raw context error. Configurable via `settings.json` `mcp.toolTimeoutSeconds` or the `FIR_MCP_TOOL_TIMEOUT` env var (seconds; env wins); `<= 0` disables the bound. The timeout is scoped to the model-dispatch path only: calls made *through* `pipe`/`wait`/`aside` or any extension (via `SessionBridge.CallTool`) are stamped internal and keep honouring their own declared timeout, so a `timeout=-1` step whose body is a slow MCP tool still runs arbitrarily long. When MCP tools are present the system prompt advertises the default so the model can react to a timeout. Documented in `docs/mcp.md` and the `self` skill.

## [0.93.0] - 2026-08-02

### Added
- **Extension tool calls now carry real detail in `--mode acp`.** Every non-builtin tool rendered as a bare tool name in an ACP client, so a turn that ran three `rexec` calls to three different hosts showed three identical lines reading just `rexec` — no host, no command, nothing to tell the calls apart. Builtins escaped this only because `BuildToolTitle` had a hardcoded switch over their names, with `default: return toolName`. Extensions already ship the metadata needed (`display_hint.title_args` / `use_box`, which the interactive TUI has always consumed); ACP simply ignored it. Titles are now built from `TitleArgs` with TUI semantics preserved — argument order, boolean args as badges, missing/empty args skipped, `pattern` values wrapped — plus the bash-style 80-character truncation and backtick escaping, so `rexec` reads as `rexec zboxserver make all`. Boxed hinted tools also get a start-content block (context args, then the command in a fenced block) the way `bash` gets `$ <cmd>`, and tool kind is derived from a conservative, name-agnostic heuristic over argument names (`command` ⇒ execute, `pattern` ⇒ search, `content`/`newText` ⇒ edit, `path` ⇒ read) so extension calls keep a client-side icon instead of collapsing to `other`. Both the live path (via the start event's `DisplayHint`) and history replay (which resolves the hint from the session's registered tools) are wired; builtin titles are byte-identical to before.

## [0.92.1] - 2026-08-02

### Fixed
- **`brew-smoke (ubuntu-latest)` release leg is green again.** It had failed on every release since v0.90.2. `HOMEBREW_NO_INSTALL_FROM_API=1` — added to suppress a "Broken pipe" flake — forces brew to resolve through a local `homebrew/core` git checkout. The `ubuntu-latest` image ships none, so `brew tap` cloned core at master HEAD (1.4GB, 5.5min) while `HOMEBREW_NO_AUTO_UPDATE` held the image's library frozen at 6.0.11; weeks-newer core formulae then failed to import en masse (`undefined method 'run'/'on_macos'/'if_path_exists' for an instance of Homebrew::InstallSteps::DSL`) and `brew install` exited 1 on an unrelated core formula, even though `kfet/ai/fir` itself resolved. The macOS legs escaped only because their images ship an era-matched core checkout. Dropped that variable so the JSON API is used — our zero-dependency formula never needs core at all — and replaced the env hardening with a bounded 3-attempt retry plus `HOMEBREW_CURL_RETRIES`, which tolerates the transient pipe fault while a genuinely broken formula still fails all attempts and turns the leg red. The Linux leg now takes ~66s instead of 6.5min.
- **A tool call orphaned by process death is answered on resume instead of silently re-run.** When fir is killed mid tool call (e.g. the `fir --mode acp` child dropped on a relay worker swap) the transcript's last assistant message carries `toolCall` blocks that no `toolResult` ever answered. The wire-time backstop in `providers.TransformMessages` already kept providers from rejecting that history, but it filled the gap with `"No result provided"` — indistinguishable from a tool that genuinely failed, so the model's natural move was to just re-run the call and duplicate its side effects (file writes, `git push`, HTTP POSTs). Session load now synthesizes a distinct error result for every unanswered tool call, stating plainly that the process was terminated before the tool returned and that any side effects are UNKNOWN and must be verified before retrying. It lives in `store.BuildSessionContextFromEntries`, the single choke point every resume path goes through (`fir -c`, ACP `session/load`, `/resume`, tree navigation), handles several parallel tool calls in one message, repairs orphans mid-history as well as at the tail, leaves calls that already have a result anywhere in history untouched, and skips errored/aborted assistant messages (which the provider transform drops, so a result there would orphan itself). The synthesized result is derived on each load and never written back to the transcript. Separately, a session file whose final line was truncated by a SIGKILL mid-write is now repaired with a newline at open, so the next appended entry can no longer be glued onto the partial record.
- **`tmuxspinner`: our own repaint is no longer mistaken for a user rename.** The ticker thread snapshotted `_last_set` under the lock, then read the tmux window name *outside* it. A rename issued by another thread of ours — `start()`'s initial paint, which runs on the caller's thread after the ticker is already spawned, or `set_session_name` — could land in that gap, so the read returned a name we had set that no longer matched the stale snapshot. That was mis-detected as a user rename and the spinner/session suffix was baked into `_original_name` (`zsh` → `zsh mysess`), after which `shutdown()` "restored" the window to a name the user never chose. Detection now re-checks under the lock that `_last_set` is unchanged before treating a difference as external, so only genuine user renames are adopted. This surfaced as an intermittently red `test_shutdown_restores_original_name`, which failed the v0.92.1 release run.

## [0.92.0] - 2026-08-02

### Fixed
- **`wait` timeouts are now resumable checkpoints.** Hitting the `timeout`/`max_polls` cap used to discard everything — the probe `steps`, the poll counter, and the `$WAIT_STATE` scratch file the probe had accumulated settle/delta data in across dozens of polls — so "re-issue with a larger cap" meant re-authoring the chain and starting the state from scratch. A timeout now stashes that state under a short handle and reports it as `resume: w_8f3a21`; calling `wait` with `resume: <handle>` (steps optional) re-enters the same loop with the same scratch file and contents, the poll counter continuing where it stopped, and a fresh cap budget. Caps passed alongside `resume` override the originals; omitted ones are reused. Handles are session-scoped, expire after 2h, and are dropped — with their tempfile — on any non-timeout outcome, on an unknown/expired-handle error (which lists the valid handles rather than silently starting over), and at process exit, including files of loops still in flight.

## [0.91.0] - 2026-08-02

### Added
- **`remote` builtin extension — ssh execution and remote tmux driving as first-class tools.** Measured across real fir sessions, 59% of all `Bash` calls contained ssh/scp/rsync and each paid a per-call correctness tax: 2639 escaped-quote sequences, 881 `timeout N`, 557 `bash -lc "..."` wrappers, 555 `ConnectTimeout=`, 247 heredocs. `remote.py` converts that recurring tax into one implementation with six tools — `rexec` (script shipped on **ssh stdin** to `bash -l -s`, never `ssh host "bash -lc '...'"`, so nothing is re-split by an intermediate shell and login-shell/zsh-host semantics are guaranteed; `detach=True` runs it under `systemd-run --user --collect`, falling back to a double-forked `setsid`), `rjob` (status/log/tail/kill over remote-side state in `~/.cache/fir/rjobs/`, no local registry to drift), `rput`/`rget`, `rtmux` (`ls|new|send|cap|kill` — remote tmux **is** the PTY, every action a stateless short exec with no held `ssh -tt`; `cap` returns `unchanged: true` for a byte-identical pane so polling is cheap), and `rhosts` (reads `~/.ssh/config`, optional parallel reachability sweep). Connection flags including a `ControlMaster` mux are owned by the extension, and every tool returns a discriminated envelope (`ok | nonzero_exit | timeout | unreachable | auth_failed | no_tmux | no_target`) with `stdout_bytes` always explicit, so an empty success can never be misread as no signal — a remote command exiting nonzero is signal, not a tool error. Non-UTF-8 remote output is decoded with replacement rather than raising, and truncation slices on bytes, so a binary `cat` or a huge log still comes back as a well-formed envelope. Auth classification keys on the method list ssh always prints (`Permission denied (publickey)`), so an ordinary unwritable remote path — which `scp` also reports as "Permission denied", with the same exit 1 it uses for everything — stays `nonzero_exit` signal instead of being flagged as a transport failure.

## [0.90.2] - 2026-08-02

### Fixed
- **`fir install org/repo/subdir` now works for a second subdirectory of the same repo.** All subdirs of a repo share one clone directory, and the re-install path only ran `git pull` — never `git sparse-checkout add` — so the new subdir was never checked out and the install reported "Discovered: 0 skill(s), 0 extension(s)" with exit 0. Installs into an existing clone now sparse-add the subdirectory (no-op on a full clone, idempotent), a whole-repo install on top of a sparse clone disables sparse checkout, and a missing install path is now a hard error instead of a silent success. `fir uninstall` no longer deletes a shared clone while sibling subdirs are still installed (it shrinks the sparse set instead), and `fir update` pulls the clone root once per repo rather than each subdirectory. Pinned installs (`repo/sub@v1`) also work on the shared-clone path — a pinned clone has a detached HEAD where `git pull --ff-only` fails, so fir now fetches and checks the ref out; installing two subdirs of one repo at *different* refs is rejected with a clear message, since they share one working tree. A failed install no longer leaves a stray clone behind, and `fir uninstall` / `fir update` match a package by canonical identity, so an alternate spelling of the same source (`https://github.com/o/r/sub` vs `github.com/o/r/sub`) is no longer a no-op.

### Changed
- **Documented and pinned the agent lifecycle-event contract for extensions.** A report that the `agent_start` extension event never fires under `--mode acp` does not reproduce: forwarding lives in `extension.Setup` (`AgentSession` → extension manager) and is mode-independent, which end-to-end ACP runs confirm for fresh, sequential and idle-reaped/re-hydrated sessions. What is real is that `agent_start` marks an *agent loop*, not a user prompt: a prompt submitted while the agent is streaming is queued as a follow-up and runs inside the current loop, yielding `turn_start`/`turn_end` with no extra `agent_start` — visible to ACP clients that pipeline prompts. Both properties are now guarded by tests (`pkg/extension/lifecycle_events_test.go`: a mode-matrix test over `interactive`/`acp`, and a follow-up test asserting `agent_start`/`agent_end` stay paired 1:1) and spelled out in `docs/extension-protocol.md` and the `fir_ext.py` event table.

## [0.90.1] - 2026-07-28

### Fixed
- **`observe`: `host_pid` now points at the fir binary, not the python forkserver.** The sidecar recorded `os.getppid()`, which under the forkserver architecture is the *python forkserver* process — so `stop_session` signalled the wrong pid, the target session survived, and the session listing went stale. The fir host now exports `FIR_HOST_PID` (`pkg/extension/sdk/env.go`) and `observe.py` reads it, falling back to `getppid()` for older hosts or a missing SDK. Covered by a Go forkserver test plus python tests for both the env-var and fallback paths, including the negative assertion that the recorded pid is *not* `getppid()`.
- **`wt` skill: portable `mktemp` template in `spawn.sh`.** `mktemp -t firtask` relies on BSD semantics; GNU coreutils requires at least six trailing `X`s, so spawning a worktree agent failed on Linux. Now `firtask.XXXXXX`.

### Changed
- **Refreshed the generated model catalog** (`make generate-models`).
- **Bumped `kfet/agent` to v0.1.2**, which corrects the `bash` tool description. It claimed daemons detaching via `setsid` **or double-fork** escape the post-command cleanup; the double-fork half is false, because cleanup is a process-*group* kill and `fork()` preserves the process group. The description now states the underlying rule — cleanup kills the process group, `setsid` starts a new one, and it does not start a new cgroup — and leaves the consequences to be inferred.
- **The release workflow no longer hangs forever on a retired runner.** `brew-smoke` matrixed over `macos-13` to cover Intel macOS; GitHub has retired that image, so the label stopped resolving and the job sat in "waiting for a runner" until cancelled by hand — v0.89.0 for ~7h, v0.90.0 for 50m+. Artifacts were never at risk (the job is post-publish with `fail-fast: false`); only the run's terminal state was affected. The Intel leg now uses the successor label `macos-15-intel` (verified out-of-band: picked up in 15s, reports `Darwin x86_64`), and `timeout-minutes` was added. Note that `timeout-minutes` does **not** bound queue time — it only starts once a runner picks the job up, so it guards a wedged `brew install`, not an unresolvable label; GitHub's ~24h queue cull is the only backstop there. Intel coverage is worth keeping — fir ships `darwin-amd64` and the formula's `/usr/local` Intel path differs from arm64's `/opt/homebrew` — so a new manual-only `runner-probe.yml` validates a candidate runner label out-of-band. Use it before changing any `runs-on` label: an unverified label can then never hang a release run.

## [0.90.0] - 2026-07-27

### Added
- **Remote MCP servers now authenticate over OAuth, with zero configuration.** fir previously had no auth for HTTP MCP servers at all — `ServerConfig` carried no headers and no credentials, and both HTTP transports were built with a nil `HTTPClient`. A bare `{"url": …, "transport": "streamable"}` entry now Just Works against any spec-compliant server: fir connects unauthenticated and, on a `401`, runs the MCP authorization-spec discovery chain automatically — RFC 9728 protected-resource metadata (from the `WWW-Authenticate` `resource_metadata` parameter, falling back to well-known path derivation when the 401 carries no challenge, and to the resource origin when no document exists), RFC 8414 authorization-server metadata across every advertised issuer and all three well-known forms, and RFC 7591 dynamic client registration — then an authorization-code + PKCE (S256) login carrying the RFC 8707 `resource` indicator on the authorization, token **and** refresh requests. Tokens live in the existing `auth.json` under an `mcp:<server>` key (flock, 0600, atomic rewrite), survive a restart, and are **bound to the server URL they were minted for** so a project-local `.fir/mcp.json` cannot redirect a name at a hostile host and inherit its token. A rotated refresh token is persisted on every refresh. The bearer is attached only to requests whose origin matches the credential's, and the MCP data-path client refuses to follow redirects — net/http's own cross-host `Authorization` stripping runs *above* the transport, so without both locks a server answering `302` to a host of its choosing would be handed the token.
  - The transport half (`pkg/mcp/oauth.go`) is a small `http.RoundTripper` rather than the SDK's `auth.HTTPTransport`: the latter sits behind the `mcp_go_client_oauth` build tag and is documented one-shot ("subsequent 401s are not processed"), which cannot recover from a revoked token in a long-lived agent session. Ours attaches the bearer, refreshes 60s ahead of expiry, silently refreshes and replays once on a 401, and drops the credential when the refresh token is itself dead. It never blocks on a human — a genuine login requirement surfaces as `*mcp.AuthRequiredError`, which the dial path reports verbatim because its message names the command that fixes it.
  - **fir never opens a browser on its own — structurally.** The `Manager` holds no login-UI hook, so no reconnect cycle, background goroutine or non-interactive mode can start a browser flow; MCP servers connect from goroutines that may predate the TUI and must not touch its widget tree, and the reconnect loop re-dials forever. A server needing credentials reports `run: fir mcp login <server>` on every cycle and stops there. New `fir mcp list|login|logout <server>` subcommand and `/mcp login|logout <server>` slash commands are the only paths that open a browser (loopback callback raced against a manual paste prompt, so SSH works). `fir mcp login` probes the server unauthenticated first so it can use the 401 challenge's `resource_metadata` pointer rather than guessing the well-known path. While a login is in flight, other requests to that server fail fast with "an interactive login is in progress" instead of queuing behind a human, and the auth lock is acquired with the caller's context so a request never outlives its own deadline.
  - **Credentials never ride plaintext.** A `sse`/`streamable` server whose URL is not `https://` is rejected before any connection, unless the host is loopback (`127.0.0.0/8`, `::1`, `localhost`) so local dev servers keep working. This covers OAuth bearers and static PATs alike — `http://mcp.internal:8080/mcp` would otherwise put every token on the wire in the clear. `"auth": {"mode": "none"}` sends nothing and is therefore still allowed over plain HTTP.
  - Optional `auth` overrides, all absent by default: `mode` (`oauth` / `bearer` / `none`), `token` (static PAT, with `${VAR}` environment expansion), `client_id`/`client_secret` (authorization servers without dynamic registration), and `scopes`. Documented in `docs/mcp.md` and the `self` skill.
  - Tests use a strict fake authorization server plus a real OAuth-gated MCP server (`pkg/mcp/oauth_testserver_test.go`) that reject a missing PKCE verifier, a missing `resource` parameter, a mismatched `redirect_uri` and a revoked refresh token — covering discovery from header, discovery without a header, dynamic registration, pre-registered client, proactive refresh, silent refresh after 401, re-auth after full revoke, static bearer (literal and `${VAR}`), opt-out, persistence across restart, URL binding, plaintext refusal, redirect containment, fail-fast during an in-flight login, and the structural guarantee that the dial path never starts one.

### Changed
- Bumped the MCP Go SDK from v1.3.1 to v1.6.1 (and, transitively, `google/jsonschema-go` to v0.4.3 and `segmentio/encoding` to v0.5.4). No API breakage in fir's usage; the SDK's `oauthex` package now ships the RFC 9728 / 8414 / 7591 discovery primitives fir uses for MCP OAuth. The `go` directive moves to 1.25.0 to match the SDK's minimum — CI already resolves its toolchain from `go.mod`.

## [0.89.0] - 2026-07-27

### Fixed
- A tool result with no content no longer reaches the model as an empty string. Every provider converter flattened an empty `ai.ToolResultMessage` to `""` (Anthropic: `strings.Join(nil, "\n")`); providers accept it, but the model then sees a tool call answered with literally nothing, indistinguishable from a tool whose output genuinely *was* the empty string. `TransformMessages` — the one copy-on-write, LLM-bound-only chokepoint every converter (anthropic, openai, openai-responses, google, google-shared, bedrock) already calls — now floors blank results to an out-of-band marker (`<system>Tool executed successfully and produced no output.</system>`, or `...Tool failed...` when `IsError`). Blank means no blocks or only whitespace text; an image-bearing result is never blank. The floor is wire-time only: persisted history keeps the truthful empty content, so the wording can change without rewriting old sessions. Sources of empty results include MCP tools returning zero content items (`pkg/mcp/tool_adapter.go`) and extension tools. Tests: `TestTransformMessages_FloorsEmptyToolResult`, `...FloorsWhitespaceOnlyToolResult`, `...FloorsEmptyErrorToolResult`, `...LeavesNonEmptyToolResultAlone`, `...FloorDoesNotMutateInput`, `...DoesNotFloorImageOnlyToolResult`.

## [0.88.0] - 2026-07-27

### Fixed
- **ACP mode now emits periodic `in_progress` `tool_call` updates while a tool runs, so a relay watchdog no longer cancels long, quiet tool calls mid-work.** A relay in front of ACP mode (`poe-acp -idle-write-timeout`, default 2m) cancels a turn that emits no agent output within its window — and per its own docs SSE keepalives do **not** reset that timer, only a `tool_call` update does. ACP mode emitted a `tool_call` update on tool start and tool end and nothing in between, and never handled `agent.EventToolExecutionUpdate` at all, so a single tool quiet for >2m looked identical to a hung agent: the relay cancelled the turn and fir persisted an assistant message with `StopReason=error` / `"http request: ... context canceled"` (23 such kills in one local session corpus, 5 in two days). A per-tool-call ticker (`pkg/modes/acp/heartbeat.go`) now emits an `in_progress` `tool_call` update every 30s while a tool runs — also touching the session so the idle reaper counts a long tool as activity — and `EventToolExecutionUpdate` is forwarded as an `in_progress` update; heartbeats stop on tool end, agent end (covers cancel/error), session release and idle reap so no goroutine outlives its work. `FIR_ACP_TOOL_HEARTBEAT` overrides the interval (`<=0` disables). Tests: `TestToolHeartbeat_EmitsWhileToolRuns`, `TestToolHeartbeat_DisabledByEnv`, `TestToolHeartbeat_StoppedOnAgentEnd`, `TestToolExecutionUpdate_EmitsInProgress`.

## [0.87.0] - 2026-07-26

### Changed
- Embedded skills no longer carry the author's personal paths or email. `extract-module` pointed at `/Users/kfet/dev/ai/` for its sibling repos — a path that does not exist on a Linux box, let alone on anyone else's machine — and now says `~/dev/ai/`; `telegram-bot-setup`'s `.fir/mcp.json` example had two hardcoded `/Users/kfet` paths, now placeholders plus a note that `~` is **not** expanded in that JSON so the value must be absolute (`command -v bun`); `claude-usage`'s sample output carried a real personal email address. These ship inside every binary, so they were wrong for every user but one.
- **`pkg/tui` is now the standalone module [github.com/kfet/tui](https://github.com/kfet/tui) v0.1.1**, adopted as a dependency; the in-tree copy is deleted (-7,234 lines). The terminal toolkit — ANSI parsing, grapheme- and width-aware measurement and wrapping, key/keybinding parsing (legacy + Kitty protocol), inline image rendering (Kitty/iTerm2) and the overlay-capable render loop — had no fir-specific coupling and is useful on its own. `pkg/tui/components` (editor, input, markdown, selectlist — the fir-shaped widgets) stays in-tree and now imports the external package. The extracted module carries a 100% coverage gate (1,632/1,632 statements) with the real-TTY adapter isolated in `terminal_process.go` and excluded via `.covignore`; unreachable defensive branches were pruned to reach it, verified behaviour-preserving against the in-tree copy by differential testing (4,000 randomized and truncated image inputs plus the fuzzy-filter cases produce identical results, and `ParseKey`/`MatchesKey` for `delete`/`pageUp`/`pageDown` are unchanged). Standing obligation, as with `kfet/ai` and `kfet/agent`: TUI improvements must now be released upstream before fir can adopt them.
- Python linters now track the **latest** ruff/ty instead of pinned versions (`RUFF_VERSION`/`TY_VERSION` removed from the Makefile; `make lint-python` runs `uvx ruff@latest` / `uvx ty@latest`). Newer ruff releases carry fixes and better rules that are worth picking up as they land; the pin from v0.86.0 was hiding them. The `@latest` suffix is deliberate — a bare `uvx ruff` reuses a locally `uv tool install`ed ruff, which can silently differ from CI. Four stale `# noqa: S310` suppressions that ruff 0.16 flags as unused (RUF100) were removed from `poe_auth.py`, `codex_auth.py` and the SDK auth-provider example. If a future linter release turns the tree red, fix the code or adjust `pyproject.toml` rather than re-pinning.

### Fixed
- **`wait` no longer reports a timeout as an error, and defaults to 900s instead of 300s.** Measured across 517 local session transcripts, `wait` set `isError` on 64 of 125 unique calls (51.2%) — the worst rate of any tool — and 44 of those were plain cap-hits on legitimately long jobs (release workflows, fsck runs, tailnet waits), not failures. A probe loop that has run clean for 36 polls and simply has not settled yet is a *partial result*: flagging it poisons tool error-rate metrics and trains the model to read "still running" as "broken". The timeout message now names which cap bound the loop (`max_polls` vs wall-clock), shows both budgets, and says to re-issue with a larger one; the missing-sentinel error now quotes the offending final stdout line, since that error is an authoring bug and the line is what fixes it. Reclassifying drops the observed error rate to roughly 14%, in line with the rest of the toolset.

## [0.86.0] - 2026-07-25

### Added
- **Catalog overlay** — new-model metadata now ships as *data*, not as a binary release. fir fetches a `models.d`-shaped JSON document from the public fir-dist mirror (`catalog-v1.json`, 1-hour TTL, cached under `<agent-dir>/cache/`, refetched every hour for the life of the process and hot-applied on change) and merges it **above** the compiled-in catalog and **below** your `models.json` / `models.d` fragments — user config always wins. The overlay can add models, correct metadata, and move a provider's `DefaultModelID` via `providerDefaults`, so a launch like Claude Opus 5 no longer costs two releases plus a fleet redeploy: merging `pkg/models/catalog-v1.json` updates every host within the TTL. A snapshot is embedded in the binary, so fir is fully offline-first; a cold cache, no network, a 404, a malformed document or an unknown schema version all fail soft at debug level and never degrade below current behaviour. The overlay may not set `apiKey`/`baseUrl`/`headers`/`authHeader` at any level, so a published catalog can never redirect where requests go or what credentials ride along. Escape hatches: `FIR_NO_CATALOG_OVERLAY=1` disables fetching (the embedded snapshot still applies), `FIR_CATALOG_OVERLAY_URL` repoints it, and `/reload` forces a refetch ignoring the TTL and hot-applies the result to the running session.
- `fir --list-models --verbose` now prints each model's **origin** (`builtin`, `overlay`, `user:models.json`, `user:models.d/<file>`), so an operator can see which layer's definition won without reading source.

### Fixed
- Test binaries no longer reach the public catalog URL by default, so building a session in a test cannot depend on the network or schedule a post-test write into a `t.TempDir()`. Point `FIR_CATALOG_OVERLAY_URL` at a local server to exercise the fetch path.
- `ModelRegistry.Refresh()` is now serialised against itself and no longer runs OAuth `ModifyModels` callbacks while holding the registry write lock. The extension-backed implementation does a blocking JSON-RPC round trip that can re-enter the registry, which would deadlock the process; the new model list is now computed off-lock and swapped in under it.

## [0.85.1] - 2026-07-25

### Fixed
- Corrected Claude Opus 5's curated SWE-bench Verified score from the **83.0 placeholder estimate** shipped in v0.84.0 to the published **96.0%** (Claude Opus 5 System Card §8.2 — 500-problem subset, mean over five trials). The estimate was made before the system card was available and was far too low, which under-ranked Opus 5 in model sorting/selection. For reference the same source reports SWE-bench Pro 79.2%, Multilingual 89.5%, Multimodal 59.4%.

## [0.85.0] - 2026-07-24

### Changed
- Built-in provider defaults now point at **Claude Opus 5**: the `anthropic` provider's `DefaultModelID` moves from `claude-opus-4-8` to `claude-opus-5`, and `amazon-bedrock` from `us.anthropic.claude-opus-4-6-v1` to `us.anthropic.claude-opus-5` (`pkg/ai/provider_registry_builtins.go`). This is the value used when no `defaultModel` is pinned in `settings.json`, so fresh installs and unpinned hosts now get Opus 5 without per-host configuration.

## [0.84.0] - 2026-07-24

### Changed
- CI/lint determinism: the Python linters are now pinned (`RUFF_VERSION`/`TY_VERSION` in the Makefile; ruff 0.15.17, ty 0.0.63) instead of `uvx` resolving the latest release on every run. A ruff release (0.16) had started flagging previously-suppressed `# noqa` directives, turning a green tree red with no code change; pinning makes `make lint-python` reproducible. Bump the versions deliberately.

### Fixed
- Flaky `pkg/mcp` tests that could hang CI to the 10-minute global timeout are fixed at the root. `TestManager_Reload_Concurrent_ConfigChange` deadlocked because the shared `startAndWait` test helper installed a **blocking** `OnToolsChanged` callback (bounded channel, no longer drained after startup); `Reload` fires that callback while holding `reloadMu`, so once the buffer filled, every concurrent `Reload` wedged. The helper now uses a non-blocking send. Separately, `startAndWait` no longer counts callbacks against a fixed 20ms drain window (which raced and could return a partial tool list, e.g. `TestMCP_E2E_MultipleServers` “3 vs 6”) — it now waits deterministically on `WaitReady` (server `startWG`) and returns the complete `allTools()` aggregate. 100× `-race` stress of both tests is clean.

### Added
- **Claude Opus 5** (`claude-opus-5`) is now a first-class curated model in the generated catalog. Anthropic released it 2026-07-24 (frontier coding/knowledge-work performance at Opus pricing, $5/$25 per Mtok). Beyond the auto-pulled catalog entry, `generate-models` now applies the fir-specific curated metadata that the upstream sources don't carry: prompt-cache **compaction**, **adaptive (effort-based) thinking** with the full `low|medium|high|xhigh|max` effort enum, and a curated SWE-bench baseline (83.0, an estimate above the Opus 4.x line pending a public system-card number). Applies to the direct `anthropic-messages` model and all Bedrock region variants.
### Added
- Extensions can now declare a **per-tool host-side timeout**. `ToolSpec` gains a `timeout` field (seconds): `0`/absent keeps the 30s default (now overridable via the `FIR_EXT_TOOL_TIMEOUT` env var), `> 0` sets an explicit bound, and `< 0` **disables** the host-side timeout so the call is bounded only by the turn context (ESC/turn abort) or the extension stream closing. The wait stays activity-aware, so it only clips a call that goes silent. Exposed as `fir_ext.tool(timeout=...)` in the Python SDK and `firext.ToolSpec.Timeout` in the Go SDK.
- The `pipe` and `wait` builtins can no longer be clipped mid-work: they declare their host-side timeout disabled, so a single slow step (e.g. a slow MCP or bash call silently exceeding 30s) runs to completion instead of being cut off. `pipe` steps now accept an optional `timeout_s` (seconds); a single-step `pipe` is thus a run-with-timeout wrapper for any tool.

### Fixed
- Outstanding extension hook calls (`CallHook`) now fail fast when the extension's stream closes (crash / EOF) or the bridge context is cancelled, instead of blocking until their per-call timeout. This matters most for tool calls with a disabled host-side timeout, which otherwise had no deadline of their own. A `CallHook` that begins *after* the read loop has already exited now also fails fast (the bridge latches closed) instead of parking a waiter nothing will complete.

## [0.83.0] - 2026-07-23

### Added
- Poe model endpoint/callability is now resolved lazily at **runtime**, entirely inside the `poe-auth` extension. A new provider-neutral host hook `auth/resolve_endpoint` fires once when a model is selected for inference (`{provider_id, model_id, base_url, api, api_key}` -> optional `{base_url?, api?, callable?}`). `poe_auth.py` uses it to probe an empty-`supported_endpoints` bot exactly once (a tiny `/v1/chat/completions` ping), memoise the verdict to `poe-endpoints.json` under fir's config dir (probe once, reuse forever - zero network on a memo hit), and return `callable=false` on a definitive `not_found_error` 404 so fir refuses the selection with a clean "not enabled on Poe" message instead of failing mid-stream. Models with explicit endpoints are never probed. New SDK decorator `fir_ext.auth_resolve_endpoint(provider)`.

### Changed
- `generate-models` no longer makes any billable Poe calls: the build-time empty-endpoint callability probe (which sent a `/v1/chat/completions` ping to every such model on each regen) was removed. Catalog generation is now fully offline/free; callability is resolved on-demand at inference selection (see Added).

## [0.82.0] - 2026-07-22

### Fixed
- `/mcp reload` now injects a newly added server's tools into the **running** session. Previously, when a session started with at least one MCP server (so the MCP manager already existed), reloading after adding a new server (e.g. dropping a file into `mcp.d/` or editing `mcp.json`) connected the server — it showed as connected in `/mcp` and its tools listed under `/mcp <name>` — but the tools were never pushed into the live agent's tool set, so the model could neither see nor call them until a full session restart. `Manager.Reload` now fires the `onToolsChanged` notification (matching the initial-start and reconnect paths), so added/removed servers take effect immediately in both TUI and ACP modes.

## [0.81.0] - 2026-07-22

### Added
- Error output now carries a muted local-time timestamp (`[HH:MM:SS]`) in both the interactive TUI (assistant error/abort lines, compaction-failure and stream-retry status messages, and `/mcp` server-error lines) and non-interactive print mode (stderr), so it is clear when a failure occurred.
- Tool-call cards in the TUI now show a muted timestamp captured when the tool started, on the card title (text, bash/box, and collapsed/dismissed forms) — handy for debugging tool timing.

## [0.80.1] - 2026-07-22

### Changed
- Docs: the built-in `self` skill now documents the `~/.config/fir/mcp.d/*.json` per-server drop-in directory and the config merge precedence (`mcp.json` < `mcp.d/*.json` < project `.fir/mcp.json`), and notes that `/mcp reload` re-reads drop-ins and reports server-name collisions. (`docs/mcp.md` and `README.md` already covered this; the skill was the remaining gap.)

## [0.80.0] - 2026-07-18

### Changed
- TUI editor Tab file completion now follows bash/zsh behaviour: with multiple candidates, Tab first extends the input to the longest common prefix (re-showing the list for the remaining ambiguity) instead of auto-jumping to the first match. Single candidates still complete fully.

## [0.79.0] - 2026-07-15

### Changed
- `/mcp` and `/mcp <server>` now render as a collapsible overlay above the editor (like `/session`, `/plan`, and `/help`) instead of printing into the conversation stream. Ctrl+L collapses it. Repeat invocations refresh-and-show (list vs a specific server) rather than toggling.
### Added
- Poe model endpoint/callability is now resolved lazily at **runtime**, entirely inside the `poe-auth` extension — no billable build-time probe, `generate-models` stays free/offline. A new provider-neutral host hook `auth/resolve_endpoint` fires once when a model is selected for inference (`{provider_id, model_id, base_url, api, api_key}` → optional `{base_url?, api?, callable?}`). `poe_auth.py` uses it to probe an empty-`supported_endpoints` bot exactly once (a tiny `/v1/chat/completions` ping), memoise the verdict to `poe-endpoints.json` under fir's config dir (probe once, reuse forever — zero network on a memo hit), and return `callable=false` on a definitive `not_found_error` 404 so fir refuses the selection with a clean "not enabled on Poe" message instead of failing mid-stream. Models with explicit endpoints are never probed. New SDK decorator `fir_ext.auth_resolve_endpoint(provider)`.
- **`wt` skill spawn.sh no longer fails on GNU `mktemp`.** The task-file template was `mktemp -t firtask`, which GNU coreutils rejects (`too few X's in template`); it needs ≥6 trailing X's. Changed to `mktemp -t firtask.XXXXXX`, which both GNU and BSD/macOS accept.
- **`fir observe` / `stop_session` now target the real fir binary, not the python forkserver.** The observe sidecar's `host_pid` (used by the observe PID column and by `stop_session` to signal the host) was set from `os.getppid()`, which under the forkserver architecture is the python forkserver — not fir. Killing it left the session running and the observe listing showing stale entries. The fir host now exports its pid as `FIR_HOST_PID` (injected in `SDKEnv`, inherited by both the forkserver and `FIR_NO_FORKSERVER` exec paths); observe.py reads it, falling back to `os.getppid()` only for old hosts.

## [0.78.2] - 2026-07-10

### Fixed
- Release/CI no longer fails on a dirty tree: `pkg/tui/components/editor_atref_test.go` was committed (in the 0.78.0-era `@`-file autocomplete change) without gofmt, so `make all` reformatted it and CI's post-`make all` cleanliness check — and GoReleaser's dirty-tree guard — aborted the 0.78.1 release. The file is now gofmt-clean.

## [0.78.0] - 2026-07-10

### Added
- Refreshed the model catalog: adds the OpenAI **gpt-5.6** family (`gpt-5.6`, and the `luna`/`sol`/`terra` variants plus their `-pro` counterparts), along with other new models surfaced upstream (e.g. `claude-sonnet-4.6`).

### Fixed
- Dropped stale dated model snapshots removed upstream (e.g. `claude-sonnet-4-20250514`); retargeted `TestGetModel_Anthropic` to a currently-present id (`claude-sonnet-4-5-20250929`).

## [0.76.0] - 2026-07-02

### Changed
- **aside advisor/delegate escalation is now an ordered fallback CHAIN, not a single model.** The advisor default is a chain `anthropic/claude-fable-5 -> claude-opus-4-8 -> claude-opus-4-7` (Fable kept first by design — it looks live in `/v1/models` but 404s at runtime, so we try it and let the 404 advance the chain). `aside.json`'s `"advisor"` / `"delegate"` now accept a JSON **array** of `provider/model[:effort]` specs (ordered chain) in addition to the back-compat single string and `null`/`"off"`. Resolution walks the chain in order — each candidate passing through the existing availability/memo filter (`_degrade_role`, which degrades a pruned model to a live sibling of its tier and skips models memoized unavailable this session) — and on a model-unavailability error memoizes that model and advances to the next candidate. A candidate that answers past a dead head is traced with the existing `(fallback: … unavailable)` style. When the whole chain is exhausted, the query terminates on the executor/current-session model (never a hard failure) prefixed `[advisor unavailable — answered on executor model]`. `/advise` and delegate routing share the same chain semantics. A memoized-dead model is no longer re-probed even when live availability is unknown.

### Fixed
- **aside chain no longer discards the executor-fallback error.** When an escalated/delegated side query exhausted its model chain *and* the terminal executor-model fallback also failed, the previous reactive path returned only the original advisor error and dropped the executor error. Both error sets are now chained into one message (`<role> chain exhausted: <joined>; executor fallback also failed: <err>`) so neither is lost. Context-overflow errors keep their dedicated hint path and are not treated as model-unavailability.

## [0.75.0] - 2026-07-01

### Added
- Claude **Sonnet 5** support. models.dev published `claude-sonnet-5` (gen-5 everyday agent model: 1M context, 128k output, $2/$10 in/out, released 2026-06-30); the model catalog was regenerated to pick it up and the generator (`cmd/generate-models`) now classifies it — adaptive (always-on, effort-based) thinking with the full `{low,medium,high,xhigh,max}` effort enum, compaction, and the standard Anthropic server-tool set — plus a curated SWE-bench baseline (82.0, pending system card) and leaderboard-name aliases. The regeneration also refreshed the rest of the live catalog.
- Observe/send socket protocol gains an **abort** control: an external observer can now cancel a running turn — including a stuck/hung tool call — without killing the session (the ESC equivalent, `Agent.Abort()`). It threads through the existing `deliver_as` channel: `send_user_message` accepts `deliver_as="abort"` (content ignored), wired to `b.session.Agent.Abort()` in the session bridge. In the `fir send`/`fir observe --interact` CLI a bare `~` line sends abort (escape with `\~`), and `fir send <id> --abort` does a one-shot cancel. The `send_session` AI tool also accepts `deliver_as="abort"`. Previously the only out-of-band levers were steer/followUp (queued at turn boundaries, useless against a stuck tool) and `fir stop` (SIGTERMs the whole process).

### Fixed
- Custom models from `models.json` can now declare `reasoningEffortValues`. The loader structs (`ModelDefinition` / `ModelOverride` in `pkg/models/modelregistry.go`) had no `reasoningEffortValues` field, so the value was silently dropped and the built `ai.Model` left it empty — meaning the outbound `reasoning.effort` clamp (`clampEffortToEnum`, guarded by `len(model.ReasoningEffortValues) > 0` on the Responses/Codex/Completions paths) never fired for custom models. A provider whose models only accept e.g. `{high, xhigh, max}` (fugu/fugu-ultra) would receive a raw `low` and 400. The field is now parsed for both custom model definitions and per-model overrides and propagated to `ai.Model`. Coverage extended in `TestModelRegistry_CustomModelCapabilities` / `TestModelRegistry_ModelOverrideCapabilities`.

## [0.74.3] - 2026-06-23

### Added
- `-n` is now a short alias for `--session-name`, so `fir -n quick "…"` sets the session display name without the long flag.

## [0.74.2] - 2026-06-23

### Fixed
- TUI no longer overwrites/loses the status-bar footer on a terminal height change (e.g. a tmux vertical pane resize). The differential renderer forced a full repaint on width changes but tracked no previous height, so a height-only resize ran the diff path against stale viewport geometry and could scroll the footer off-screen without redrawing it. A new `previousHeight` is now tracked and a height change triggers a full clear+redraw just like a width change. Regression coverage: `TestDoRender_HeightResizeForcesFullRedraw` in `pkg/tui/footer_overwrite_test.go` (with a small virtual-terminal emulator that models scroll-on-linefeed), plus a `TestDoRender_FooterNeverOverwritten` fuzz that guards footer visibility through content-height oscillations.
- Outbound `reasoning.effort` is now clamped to the model's declared `ReasoningEffortValues` (from models.json) on the OpenAI Responses and Codex Responses paths, matching the existing completions-path behaviour. Previously these paths sent the raw global thinking level, so a model whose catalog pins a restricted effort enum (e.g. `{high,xhigh,max}`) would 400 when fir's level was `low`/`medium`. Requests below the allowed range clamp up to the lowest allowed value, above the range clamp down to the highest; empty/unset values preserve the previous (unclamped) behaviour.

## [0.74.1] - 2026-06-20

### Changed

- **aside advisor/delegate now memoizes unavailable models per session.** Anthropic still lists `claude-fable-5` in `/v1/models` but it 404s on use, so Layer A cannot pre-empt it. Previously every escalation re-probed the dead model and fell back to the executor. Now the first model-unavailability error is recorded for the session; `_degrade_role` treats memoized models as unavailable, so subsequent escalations degrade straight to the next live Anthropic flagship/Haiku (e.g. opus-4-8) instead of repeating the failed call.

## [0.74.0] - 2026-06-19

### Added
- Advisor/delegate runtime adaptation in the `aside` extension. The bundled default advisor (`anthropic/claude-fable-5`) and delegate are now a *preference seed*, not a fixed target. A new `available_models` host bridge verb (with `ctx.available_models()` in the Python/Go SDKs) exposes the session model registry's live-and-authed set. **Layer A (proactive):** when the configured advisor/delegate model isn't live, resolution degrades to the highest-ranked available Anthropic flagship (advisor) or Haiku (delegate), preserving effort and tracing the redirect (`[advisor: anthropic/claude-opus-4-8 (fallback: claude-fable-5 unavailable)]`); the ranking helper is shared with the drift tests so test and runtime agree. **Layer B (reactive):** an escalated/delegated side query that fails with a model-unavailability error (`not_found_error`, HTTP 400/404, "model not found", etc.) auto-retries once on the executor's own model and notes it (`[advisor unavailable — answered on executor model]`); context-overflow errors still hit their dedicated hint path. `/advise` degrades the same way. Older hosts without the verb degrade gracefully to the static config (no regression).

## [0.73.1] - 2026-06-18

### Fixed
- ACP `session/list` now skips empty / header-only sessions (`MessageCount == 0`), matching the `--continue` most-recent selector (`findMostRecentSession`/`sessionFileHasMessages`). A cancelled `session/new` (for example an ACP client dropping its transport during a cold start) leaves a stillborn header-only session file; because `session/list` returned it sorted most-recent-first, a resuming client that picks the first entry (such as poe-acp’s `sessions[0]`) would attach to the empty session and bury the real conversation history. Empty sessions are now excluded from the listing, so resume lands on the newest session that actually has messages.

## [0.73.0] - 2026-06-18

### Added
- Package install now accepts the `git:host/path[@ref]` URL scheme (e.g. `git:github.com/owner/repo`), and the `git://host/path` protocol form. Previously an unrecognized `git:` prefix fell through and was mangled into `https://git:host/...`, which git rejected with "Port number was not a decimal number". Refs and subdirectories are supported and the source resolves to the standard `https://` clone URL.

## [0.72.1] - 2026-06-16

### Fixed
- `claude-usage` skill now reports usage for **every** stored Anthropic account instead of only the default. fir keeps multiple OAuth logins under composite slot keys in `auth.json` (the bare `anthropic` key is the default, extras live under `anthropic#<account>`); the skill previously read only `.anthropic.access` and silently ignored the rest. It now enumerates all `anthropic`/`anthropic#*` slots and prints one labelled section per account, with the default first. A failure on one account (e.g. an expired token) is reported under its header and no longer aborts the others (exit is non-zero if any failed); single-account output is unchanged. Under `--cached` only the default account uses the cache (which tracks one account) — additional accounts are fetched live. Falls back to the Claude Code credential only when no fir Anthropic account is stored; `FIR_AUTH_FILE` overrides the auth path.
- `fir update` / `/update` no longer abort mid-download on slow links. The version check and the binary download previously shared a single hard wall-clock deadline (60s CLI, 30s in-session), so a multi-MB download couldn't finish in time and failed with `context deadline exceeded`. Split into a 30s bound for the metadata/version check and a separate 15min bound for the download.

### Changed
- `fir observe --help` now documents the input sigils (plain → prompt, `!` → steer/interrupt, `+` → followUp, `\!`/`\+` → escaped literals) used by `--interact`, and references `fir send <id> '!...'` for one-shot steering without attaching. `fir send --help` clarifies the same sigil rules and one-shot steer usage.

## [0.72.0] - 2026-06-14

### Added
- `forge` builtin extension: a single `forge_tool` lets the agent author a new fir extension and load it live this session. It writes `<name>.py` to the global (user) config dir's `extensions/` — never the project-local `.fir`, so it avoids the trust prompt that would silently skip it in headless/ACP mode — then calls `reload_extension` and reports the new tools the extension exposes (or the init/handshake error so the agent can fix and retry). Rejects unsafe names and refuses to self-reload (`name == "forge"`).

## [0.71.1] - 2026-06-14

### Fixed
- Multi-account Anthropic logins now distinguish accounts by **organization**, not just user, with **human-readable** account ids. One Anthropic user can belong to several orgs and each OAuth login is org-scoped; previously two org logins for the same user collided and overwrote each other. The account id (which becomes the `auth.json` slot key shown in the selector badge, `fir login list`, and `fir logout`) is now a readable slug built from the email + organization name — e.g. `anthropic#me@example.com-acme-corp` — instead of opaque uuids (uuids are only a last-resort fallback). The selector label shows the display name when Anthropic provides one, otherwise the email, plus the org — e.g. `Ada Lovelace (Acme Corp)`. A personal-org and a work-org login for the same user coexist and switch live.

## [0.71.0] - 2026-06-13

### Added
- `/mcp reload` command (TUI and ACP): targeted MCP-only reload that re-reads `mcp.json` and `mcp.d/` configs without triggering a full session reload. Reports collisions when multiple files define the same server name. Use instead of `/reload` when you only need to pick up MCP config changes.
- Amazon Bedrock multi-account support (Phase B). `fir login bedrock` configures one or more Bedrock accounts — `iam-profile` (named `~/.aws` profile, SigV4), `iam-keys` (explicit AWS keys, SigV4), or `bearer` (Bedrock API key, suppresses SigV4) — interactively or via flags (`--mode`/`--account`/`--region`/`--profile`/`--access-key`/`--secret-key`/`--session-token`/`--token`). Accounts are stored as `aws_iam` or `api_key` credentials and coexist/switch live like OAuth accounts. The Bedrock provider now threads the resolved per-account credential into the skipstone client (bearer token, IAM profile, or static keys), with per-account region (regional `bedrock-runtime` endpoint) and per-model inference-profile ARN overrides. Profiles are seeded from `~/.aws/config`; bearer seeded from `$AWS_BEARER_TOKEN_BEDROCK`.
- Multiple accounts per provider, switchable live with no restart. A provider can now hold N named accounts at once (typed provider accounts): logging in to the same OAuth provider twice keeps both (`fir login anthropic` again ADDS a second account instead of evicting the first). Accounts are stored under composite slot keys (`<provider>#<account>`) in `auth.json`; the bare `<provider>` key is the default account and stays back-compatible with older fir builds (which read the default and ignore `#account` keys). Each account is fanned out into its own labelled model group in the selector and `--list-models`, and switching accounts is just picking a model under that group. New `fir login list` shows stored accounts; new `fir logout <provider[#account]>` removes a single account slot. The Anthropic OAuth provider captures the account profile (uuid/email) so accounts are labelled by email.

### Fixed
- Live model-list discovery now works for OAuth-authenticated Anthropic (Claude Pro/Max) accounts. The built-in Go lister authenticates with an `x-api-key` header, which Anthropic rejects for OAuth access tokens (HTTP 401), so the live catalogue never populated and fir silently fell back to the static built-in model list — meaning a model the account can no longer reach would still show in `--list-models`, the model selector, and downstream surfaces. `StartLiveModelFetch` now skips the bare API-key lister for OAuth-authed providers, and the `anthropic-auth` extension grows an `auth/list_models` hook that pages `GET /v1/models` with `Authorization: Bearer` + the `oauth-2025-04-20` beta header. The fetch stays permissive: on any failure fir falls back to the static catalogue rather than masking models.

## [0.70.0] - 2026-06-11

### Added
- Tool cards now render boolean `title_args` as badges: the styled label shows only when the flag is `true` (the literal `true`/`false` value is never printed). The `aside` tool uses this to surface routing on its collapsed header — `↑ escalated` (advisor) and `↓ delegated` (cheap delegate). Hint styles gain `warning`/`success`/`muted`/`dim` alongside the existing `accent`/`path`/`pattern`.

## [0.69.0] - 2026-06-11

### Added
- User-level `models.d` drop-ins: model/provider definitions can now be placed in `~/.config/fir/models.d/*.json` (or `$FIR_AGENT_DIR/models.d/`, and project-level `.fir/models.d/`). Each fragment has the same shape as `models.json`. Files load in lexical filename order and deep-merge on top of `models.json`: per provider, scalar fields (`baseUrl`/`apiKey`/`api`) and `authHeader` overwrite when set, `headers`/`modelOverrides` maps key-merge, and the `models` array concatenates then de-duplicates by `id` with the last writer winning. A fragment alone is sufficient (no `models.json` required); a malformed or `providers`-less fragment surfaces a load error instead of being silently skipped. Mirrors the existing `mcp.d` mechanism, letting tools/agents self-serve models by dropping in JSON files.

### Changed
- `/reload` now also refreshes the model registry (both ACP and interactive modes), re-reading `models.json` + `models.d/` from disk. Previously `/reload` reloaded extensions/skills/themes/MCP but left the model catalog stale until a login/logout or model-selector open, so newly added models were invisible mid-session.

## [0.68.1] - 2026-06-11

### Fixed

- `pin` tool: the decision branch now runs with thinking **off** (`side_query(..., effort="off")`). Previously it inherited the session's reasoning level, and on thinking-enabled models the side-query produced `thinking.enabled.budget_tokens: Input should be >= 1024` -> a 400 that failed every pin (observed: 0% pin success on an opus/low-effort bot). The branch is mechanical quote-extraction and needs no reasoning, so disabling it is both correct and a fix.

### Changed

- The Go extension SDK (`firext`) is now built and tested by `make all` via a
  new `test-go-sdk` target. It remains a dependency-free nested module that is
  **not** embedded in the fir binary (unlike the Python and Node SDKs, which are
  `go:embed`-ed and extracted at runtime): Go extension authors `go get` it and
  compile it into their own standalone binaries, so fir ships nothing for it at
  runtime. Wiring it into the pipeline keeps the external module from rotting.

## [0.68.0] - 2026-06-11

### Fixed
- `fir -V` now performs a fresh update check instead of reusing the 24-hour background cache. Previously, for up to 24h after a new release was published, an explicit `fir -V` kept printing "You are on the latest version" even when a newer release existed (the cache, written by the background startup check, masked it). The explicit version check now bypasses the cache read and always queries the distribution repo (still refreshing the cache); the background startup notice keeps using the cache to avoid hammering the API.

### Added
- User-level `mcp.d` drop-ins: MCP configs can now be placed in `~/.config/fir/mcp.d/*.json` (or `$FIR_AGENT_DIR/mcp.d/`). Files are loaded in lexical filename order and merged after the user-level `mcp.json`; later files override earlier ones when the same server name appears. Collision detection reports shadowed servers to the `reload_mcp` tool result so agents can see and fix conflicts.
- `reload_mcp` bridge method: extensions can call `ctx.reload_mcp()` to re-read MCP config from disk and apply changes mid-session. Returns collisions (when server names are shadowed across config files) and errors so the agent can fix and retry. This enables AI sessions to self-serve MCP servers by writing drop-in JSON files and reloading.
- In-place rotation for the debug log (`<agent-dir>/debug.log`). When the file passes a size cap it is raw-copied and truncated in place (same inode, no writer reopen) under an advisory `flock` that drains in-flight writes — loss-free and cross-process safe. Compression to `debug.log.N.gz` (standard gzip, `zcat`-readable) runs detached, never under the lock. Configurable via `settings.json` `"debugLog"`: `maxSizeMB` (100), `keep` (20), `compress` (true), `checkEveryWrites` (1000), `checkEverySeconds` (30).

## [0.67.2] - 2026-06-10

### Changed
- `cmd/generate-models` now verifies Poe models with an empty `supported_endpoints` list by probing `/v1/chat/completions` live, instead of trusting the empty list (and instead of the hand-maintained `poeUncallable` skip-list added in v0.66.1). Poe sometimes catalogs a model before enabling API access — it appears in `/v1/models` with full metadata but a 404 on call (first seen with `claude-fable-5`). No catalog field distinguishes these pre-release listings from genuinely callable empty-endpoint bots (e.g. `grok-4.20-multi-agent`), so the only reliable signal is a request. Only the ambiguous empty-endpoint set is probed (concurrently); models with explicit endpoints are trusted as-is. A model is dropped solely on a definitive `404 not_found`; any other outcome (success, rate-limit, bad-request, transient/5xx) keeps it, so a flaky probe never prunes a working model. The token comes from `POE_API_KEY` or fir's `auth.json`; with no token the probe is skipped and empty-endpoint models are kept (permissive default) with a warning.

## [0.67.1] - 2026-06-10

### Changed

- Test coverage only (no behaviour change). Added `TestMetaChannel` to the pipe/wait extension suite, locking in the post-`Meta` wait×hash contract: the tool-result content hash now travels in the `meta` sibling field, so it never reaches `_result_text`, the `WAIT:` verdict line, or `{{prev}}` substitutions (the prior `TestHashBlockFiltering` only covered the legacy `[hash: …]` content-block defense). Also hardened the flaky observable-cards sidecar e2e test.

## [0.67.0] - 2026-06-10

### Added

- Generic LLM-visible tool-result metadata: tool results carry a structured `Meta map[string]string` (core `ToolResultMessage`, agent `AgentToolResult`, extension `ToolResult`) rendered deterministically as trailing `[key: value]` lines on the provider-bound message only (shared transform pass, all providers). Bash/Read hashes use it instead of an extra text content block, so internal consumers (pipe `{{prev}}`, wait sentinels, extensions) see clean content; the extension bridge `call_tool` now also forwards `details` and `meta`.

## [0.66.1] - 2026-06-10

### Fixed
- Poe model catalog: drop `poe/claude-fable-5`. Poe lists it in `/v1/models` (with full pricing/context metadata and an empty `supported_endpoints`) but does not expose it over any API endpoint yet — calling it returns `404 "Model not found"`. No catalog field distinguishes such pre-release listings from genuinely callable empty-endpoint bots (e.g. `poe/grok-4.20-multi-agent` is empty-endpoint yet works), so `cmd/generate-models` now carries a small hand-maintained `poeUncallable` skip-list; the entry is removed once Poe enables the endpoint. Fable remains reachable via `anthropic/`, `openrouter/`, and `amazon-bedrock/` providers.

## [0.66.0] - 2026-06-10

### Added

- `aside` de-escalation via a new `delegate: bool` parameter — the opposite of `escalate`. When the executor runs an expensive flagship, context-heavy but low-judgement asides (bulk reads + synthesis, log summarisation, data extraction) can be routed down to a cheap delegate model (default `anthropic/claude-haiku-4-5`). Configured under the `"delegate"` key in `aside.json`, managed with a new `/aside-delegate` command (show / set / off); delegated results carry a `[delegate: provider/model]` trace line. `escalate` and `delegate` together are a validation error.

### Changed
- Default aside advisor is now `anthropic/claude-fable-5` (the Mythos-class flagship) instead of the highest Opus tier.
- The `pin` tool description was rewritten from soft reflex framing to an imperative with concrete trigger cues ("call pin BEFORE you write your reply whenever the latest turn contains ANY of…"). Benchmarked across 5 cheap models (poe gpt-4o-mini / GPT-5-mini / Gemini-2.5-Flash / claude-haiku-4.5, codex gpt-5): pin-firing accuracy went from 0.50 (recall 0.25) to 1.00 (recall 1.00, zero false fires on hardened negatives).
- AI/agent extraction Phase 5. The portable AI primitives (`pkg/ai/core` +
  `ratelimit`/`overflow`/`jsonparse`) moved to a new sibling module
  `github.com/kfet/ai`, and the agent runtime (`pkg/agent` +
  `pkg/agent/tools`) to `github.com/kfet/agent`. Both modules are published
  at `v0.0.1` and `v0.0.2` respectively; fir depends on them directly (no
  `replace` directives). The in-tree copies were deleted; `pkg/ai/aliases.go`
  re-exports from `github.com/kfet/ai` so the 150+ fir call sites are unchanged.
  Behaviour is byte-identical — a mechanical move. See
  `docs/design/ai-agent-extraction.md`.

- The Python extension forkserver (warm COW fork template) is now a process-lifetime singleton shared across all sessions, keyed by SDK hash, instead of one per session. Under `fir --mode acp` (one process, many sessions) this collapses N byte-identical warm interpreters to one; session end / `session/release` still stops and reaps that session's forked children but leaves the shared template running. The template now also removes its own `/tmp/firfork*` socket dir on exit (passed via argv), so no temp dir leaks even when fir never gets to clean up (normal exit, `/reexec`, crash).

## [0.65.8] - 2026-06-09

### Changed

- Thinking-off handling is now provider-agnostic: the policy and recovery live in the generic `ai.StreamSimple` (the single dispatch every provider goes through), instead of inside the Anthropic provider. A thinking-off request to a model that cannot disable thinking (an always-on adaptive model) is resolved to minimal effort up front, so the unsupported combination never reaches a provider; and if a thinking-off request is still rejected by the API before any output streams, it is transparently retried with minimal thinking — keyed on the error text, not the provider or model identity, so every provider (Anthropic, Bedrock, OpenAI, …) benefits without re-implementing it. Providers now only *render* a resolved reasoning level to their wire format.

## [0.65.7] - 2026-06-09

### Added

- Bedrock authentication now supports **Bedrock API keys** (bearer tokens). When `AWS_BEARER_TOKEN_BEDROCK` is set, requests authenticate with an `Authorization: Bearer <token>` header and SigV4 signing is skipped entirely, mirroring the AWS SDK. The bearer token takes precedence over any resolved SigV4 credentials. Previously a Bedrock API key produced `403 "The security token included in the request is invalid."` because the request was still SigV4-signed. (skipstone v0.1.2.)

## [0.65.6] - 2026-06-09

### Fixed

- Bedrock requests using an **application-inference-profile ARN** (or any model ID whose path contains a `/`) no longer fail with `403 SignatureDoesNotMatch`. The bundled `skipstone` SigV4 signer (bumped to v0.1.1) now canonicalises the request path from `EscapedPath()` rather than the decoded path, so the in-ARN slash is correctly double-encoded to `%252F` in the canonical URI to match what AWS computes. Plain model IDs were unaffected; only slash-bearing ARNs hit the mismatch.

## [0.65.5] - 2026-06-09

### Changed

- Anthropic adaptive thinking is now driven by declarative model metadata instead of provider-specific model-ID substring matching. `ai.Model` gains an `AdaptiveThinking` capability (always-on, effort-based thinking that cannot disable thinking or set a token budget), populated by `cmd/generate-models` for the Opus 4.6/4.7/4.8, Sonnet 4.6 and Fable/Mythos 5 generations and overridable via `models.json` (`adaptiveThinking`). The effort tier is likewise declarative: `xhigh` is emitted only when a model advertises it in `reasoningEffortValues`, otherwise it clamps to `high` — no model names in the runtime provider code. Bedrock prefers the declarative capability too, keeping the ID/Name heuristic only for runtime inference-profile ARNs that aren't in the catalog.

### Fixed

- Requesting thinking-off against a model that cannot disable thinking no longer surfaces as a user error. The Anthropic provider now catches the `"thinking.type.disabled" is not supported for this model` API error for **any** model and transparently re-issues the request as adaptive thinking before any output has streamed. This is a generic "try the other way" safety net, so even an adaptive-only model that wasn't flagged in the catalog recovers automatically (the original `/aside`-on-Fable failure class).

## [0.65.4] - 2026-06-09

### Fixed

- `cmd/generate-models` now runs the generated source through `go/format` before writing `pkg/ai/models_generated.go`, so the committed catalog is always gofmt-clean. A model with a long struct field (e.g. `ReasoningEffortValues` on the Poe `assistant` model) had widened the gofmt column alignment, so `make all`'s `fmt` step rewrote the file during release CI, leaving the tree dirty and failing GoReleaser's git-state check. This had blocked every release since v0.65.0 (fir-dist was stuck at v0.64.1). The catalog itself is also refreshed from upstream models.dev.

## [0.65.3] - 2026-06-09

### Fixed

- Interactive TUI: plain-letter alt combos (e.g. `Alt+L` model selector, plus `Alt+D`/`Alt+Y` editor actions) no longer silently fail when the Kitty keyboard protocol is active but alt keys still arrive legacy-encoded — most notably Ghostty behind tmux, where fir negotiates Kitty and skips `modifyOtherKeys` yet tmux delivers `\x1bl`. The `alt+letter` (and `ctrl+alt+letter`) matchers in `MatchesKey` were gated on `!kitty`; the legacy `ESC`+<non-bracket> form never collides with a Kitty CSI-u sequence, so the guard is removed. (`Alt+B`/`Alt+F` only appeared to work because they also matched the unguarded `Alt+Left`/`Alt+Right` legacy aliases.)

## [0.65.2] - 2026-06-09

### Fixed

- Anthropic adaptive-thinking models (Opus 4.6+, Claude Fable 5 / Mythos 5) no longer send `thinking.type=disabled` when a thinking-off request is made (e.g. the `aside` side-query path). These models cannot disable thinking, and the API rejected the request with `"thinking.type.disabled" is not supported for this model`. Thinking-off now falls through to adaptive thinking at the lowest effort for these models; other reasoning models still disable thinking as before.

## [0.65.1] - 2026-06-09

### Changed

- Claude Fable 5 / Mythos 5 now carry their SWE-bench Verified score (95.5%, per Anthropic's announcement) in the model catalog, so the model picker and cost/capability surfaces rank them correctly.

## [0.65.0] - 2026-06-09

### Added

- Claude Fable 5 (`claude-fable-5`) is now in the model catalog (Anthropic, plus OpenRouter and Vercel AI Gateway surfaces). It is Anthropic's Mythos-class flagship: 1M-token context window, 128k max output, $10/$50 per MTok, text+image input with vision. The Anthropic provider treats it like Opus 4.8 — always-on adaptive thinking (no extended-thinking toggle), `xhigh` effort support, and server-side context compaction. `claude-mythos-5` (limited availability) shares the same runtime capability detection. Catalog data is generated from upstream models.dev; the Compaction/adaptive-thinking/effort patterns for the Fable/Mythos 5 generation were added in `cmd/generate-models` and `pkg/ai/providers/anthropic.go`.
- Session transcripts now record the fir binary version. The `session` header record carries a new `firVersion` field (and `commit` when the build embeds a VCS stamp), written once at session start — distinct from the schema `version` int. On resume, if the running binary differs from the version that last wrote to the session, an `agent_version` delta entry is appended so a session spanning two fir versions is visible. These records are never sent to the LLM.

### Changed

- `observe_session` now supports partial-range retrieval (transcript-footprint P5): pass `start` (and optional `end`) to fetch a 1-indexed inclusive transcript line range instead of the trailing tail, for paging through a long session. The `/observe` command gains matching `--start=`/`--end=` flags. Default tail behaviour is unchanged.
- Bash tool now carries a `hash` of its output and accepts an optional `if_hash` param (transcript-footprint P4): the command always executes, but if the fresh output matches the supplied `if_hash` you get back a tiny `unchanged` stub instead of the full output. Fresh data is always guaranteed because the command runs regardless.
- Read tool now carries a content `hash` and accepts an optional `if_hash` param (transcript-footprint P2): when the model already holds a file's contents and only needs to confirm it is still current, passing `if_hash` returns a tiny `unchanged` stub instead of the full body. The hash is recomputed every call, so outside changes invalidate it automatically; omitting `if_hash` is a normal full read. No "unless you changed it" assumption.
- Plan tool now uses a compressed wire form (transcript-footprint P3): entries are emitted as `{c,p,s}` (content/priority/status) with short enum codes (`h|m|l`, `p|i|x`), expanded to the canonical full-name form before validation. A new reusable, fail-closed schema-compression codec (`pkg/agent/tools/schemacodec.go`) drives this via explicitly-declared per-field aliases; it is enabled per-field, opt-in, and only `plan` uses it for now. Readers are tolerant — old transcripts using full keys/enum values still decode and render unchanged (no version header).
- Tool descriptions now steer file I/O toward the dedicated tools (transcript-footprint P1): `bash` advises preferring `read` over `cat`/`sed -n`/`head`/`tail` for viewing and `edit`/`write` over `sed -i`/heredoc for modifying; `read`/`write`/`edit` carry reciprocal one-liners. Prose only, no behaviour change.

## [0.64.1] - 2026-06-08

### Changed

- Extension fork-template now calls `gc.collect()` + `gc.freeze()` before
  serving spawn requests, moving the imported SDK heap into a permanent GC
  generation the collector never rescans. This stops a forked child's
  `gc.collect()` from dirtying (COW-copying) the shared template heap,
  cutting per-child `Private_Dirty` ~58% (measured: ~5.5MB -> ~2.3MB).
  (`pkg/extension/sdk/python/forkserver.py`)

## [0.64.0] - 2026-06-08

### Changed

- Homebrew tap renamed `kfet/homebrew-fir` -> `kfet/homebrew-ai` (the shared tap
  also serves poe-acp and slack-acp). Install path is now
  `brew install kfet/ai/fir` (pinned: `kfet/ai/fir@MAJOR.MINOR`). The old tap
  name redirects on GitHub so existing installs keep working, but re-tap with
  `brew untap kfet/fir && brew tap kfet/ai` is recommended. GoReleaser brews
  target, the tap-prune workflow, the brew-smoke release job, README, the `self`
  skill and the formula template were updated accordingly.

## [0.63.0] - 2026-06-08

### Added

- `self_handoff` now works in ACP mode (any ACP client / chat relay), not just
  interactive sessions. The agent-initiated handoff aborts the current turn,
  resets the session, injects the briefing as a `[SYS_EXT]` message, and runs
  the fresh continuation turn inline within the same prompt response so its
  output streams to the client (a detached restart would be lost once the turn
  closes). The bridge records the restart request synchronously before the
  abort (`TakePendingRestart`); the ACP mode drains it after the aborted turn
  unwinds. (`pkg/extension/session_bridge.go`, `pkg/modes/acp`)

### Changed

- `/help` now renders as a sticky, collapsible overlay above the editor (like
  `/session`) instead of dumping into the conversation stream. Run `/help` to
  toggle it; `Ctrl+L` (dismiss) also collapses it. The shortcut list was
  corrected against the current keybindings (model selector is `Alt+L`,
  dismiss/clear is `Ctrl+L`) and now includes `Ctrl+N`, `Ctrl+G`, `Alt+Enter`,
  and `Alt+Up`. The session/help overlays share one generic `OverlayComponent`.
  (`pkg/modes/interactive`)

## [0.62.0] - 2026-06-07

### Added

- Python extension sidecars can now COW-share a single warm interpreter heap via
  a fork template. fir starts one `forkserver.py` per session that imports the
  `fir_ext` SDK + stdlib once, then `os.fork()`s a child per builtin Python
  extension; each child inherits the warm heap copy-on-write (Shared_Clean) and
  reconnects its JSON-RPC channel over a private unix socket, collapsing
  per-sidecar private memory (~7MB×N → ~one shared heap + tiny deltas) and
  skipping re-import on every spawn (~12× faster cold start, measured). Only
  builtin `*.py` extensions are forked; shell/JS/project extensions keep the
  exec path, and any fork failure falls back to exec. Disable with
  `FIR_NO_FORKSERVER=1`. (`pkg/extension/forkserver.go`,
  `pkg/extension/sdk/python/forkserver.py`)

## [0.61.3] - 2026-06-07

### Changed

- Interactive TUI keybindings: the model selector moves from `Ctrl+L` to
  `Alt+L`, and the general-purpose dismiss/clear key moves from `Alt+A` to
  `Ctrl+L`.

## [0.61.2] - 2026-06-08

### Changed

- ACP idle sessions now cost **zero** processes. The default
  `--acp-session-idle-ttl` drops from 1h to **15m**, so an abandoned
  conversation no longer squats ~25 python extension sidecars (~175MB) for a
  full hour. Idle sessions are reaped down to zero sidecars; the next prompt on
  the same `sessionId` transparently re-hydrates them in place (same ID, prior
  transcript restored) instead of returning `session-not-found` — no ID churn,
  no re-resume round-trip. See `pkg/modes/acp/release.go`,
  `pkg/modes/acp/methods.go` (`hydrateSessionFromFile`, `rehydrateForPrompt`).

## [0.61.1] - 2026-06-08

### Fixed

- Session restore (`-c` / `--continue`) no longer spuriously fails for
  OAuth-authenticated providers. `pkg/session/sdk.go` gated the recorded model
  on `GetApiKey() != ""`, which is always empty for OAuth (e.g. Anthropic via
  `/login`), so every continue fell back via `FindInitialModel` — often to the
  exact same model, printing the nonsensical
  `Could not restore model anthropic/claude-opus-4-8. Using anthropic/claude-opus-4-8`.
  Restore now uses `HasConfiguredAuth` (matching `RestoreModelFromSession`), and
  the fallback message is suppressed when it resolves to the identical model.

## [0.60.1] - 2026-06-08

### Changed

- `/session` (and `Ctrl+S`) now renders session info into a sticky, collapsible
  overlay above the editor instead of dumping a large block into the transcript.
  Toggling it closed removes it from the conversation stream entirely (snapshot
  is rebuilt fresh each time it opens). `Alt+A` (clear key) now also collapses
  any open session-info or plan overlay alongside aside cards and status
  messages.

## [0.60.0] - 2026-06-06

### Fixed

- `tmuxspinner` test isolation: the start/stop/shutdown lifecycle tests started
  the real spin loop without mocking `_read_window_name`, so when the suite ran
  inside an actual tmux pane the loop's user-rename detection picked up the live
  window name and clobbered `_original_name`, failing the assertions. The tests
  now mock `_read_window_name` to echo back the last name set (mirroring tmux).

### Added

- `pkg/agent` API polish (Phase 4.5, in-tree before extraction to `kfet/agent`):
  `Agent.IdleChan() <-chan struct{}` exposes the idle channel so callers can
  `select` agent idleness against their own ctx/timeout (`WaitForIdle` is now a
  thin wrapper); `AgentMessage.Text()` returns the concatenated assistant text
  (or "") instead of walking `AsAssistant().Content` by hand; `AgentOptions`
  gains lifted `Model`/`SystemPrompt`/`ThinkingLevel`/`Tools` convenience fields
  (`InitialState` is retained for bulk restore and wins when both set a field);
  and `ConvertToLLM` now defaults to `DefaultConvertToLLM` when nil instead of
  erroring.
- New `pin` tool in the handoff extension: an argless 📌 reflex. The model calls it the instant it senses something worth keeping (no quote, no note, no deliberation); a `side_query` branch with full session context then decides which past turn(s) actually merit a bookmark and writes them via the existing bookmark path. Lowers the cost of *signalling* to near zero while moving the *judgement* off the main thread. The handoff extension is now also enabled in `acp` mode (was `tui`-only) so `pin`/`bookmark` work on ACP sessions; `self_handoff` degrades to a clear "interactive only" message there.
- Extensions can now reload a single other extension mid-session via the new
  `reload_extension` SDK method (`ctx.reload_extension(name)`). It stops the
  named extension, removes **only** that extension's tools (others untouched),
  and re-spawns the edited/new version from disk — or unloads it if its file
  was deleted. Builtins are never reloadable, and an extension cannot reload
  itself (the process servicing the call). Intended for an agent that has just
  created or modified an extension and wants to pick up the change without a
  full reload.

### Changed

- Reverted the `CGO_ENABLED=0` build default introduced in 0.56.0. Benchmarking
  on Raspberry Pi / SBC hosts (armv6 single-core and low-RAM arm64) showed the
  cgo flag makes no meaningful difference to fir's build time (~2% on armv6,
  noise elsewhere) — the build is dominated by compiling the large pure-Go
  dependency tree, which is identical either way. `make build`/`install` now use
  Go's platform default again (cgo enabled where available); the `test-race`
  target no longer needs its `CGO_ENABLED=1` override. The test sleep→poll and
  image-fill speedups from that change are unaffected and remain.

## [0.59.0] - 2026-06-06

### Changed

- Interactive TUI: the dedicated `Alt+A` key is now a general-purpose **dismiss**
  key, offered as a safe alternative to `Escape` that never aborts the running
  turn. Previously it only collapsed the latest aside response card; it now
  clears every kind of transient surface clutter at once — all dismissable aside
  cards, lingering command status / warning messages, and extension/notification
  statuses shown in the footer. The underlying keybinding action was renamed
  `dismissAside` -> `dismiss` (`ActionDismissAside` -> `ActionDismiss`); existing
  `keybindings.json` entries using the old `dismissAside` name keep working via a
  backward-compatibility alias.

## [0.58.0] - 2026-06-05

### Added

- New `wait` agent tool in the builtin `pipe` extension. Runs a probe tool-chain server-side on a fixed interval and returns to the model exactly once when it settles, replacing token-wasting in-context busy-poll loops (`watch` / `while-sleep`). Same step shape and `{{prev}}`/`{{step:N}}`/`{{step:N.field}}` substitution as `pipe`; the last step is the verdict step whose final stdout line must be `WAIT:done`, `WAIT:continue`, or `WAIT:fail <msg>`. Bounded by `interval` (default 5s), `timeout` (default 300s) and a mandatory `max_polls` circuit-breaker (default 60). Each probe step sees `WAIT_POLL` and `WAIT_STATE` (a stable per-wait scratch file) exported into Bash `command` params. Missing sentinel is a hard error; 3 consecutive verdict-step errors abort.

## [0.57.0] - 2026-06-04

### Added

- New `acp-shepherd` skill in `.fir/skills/acp-shepherd/`: replaces the PTY-scraping `tmux-driver`+`shepherd` combo for **agent** orchestration by driving a fleet of `fir --mode acp` (or any ACP-speaking) subprocesses over JSON-RPC. Ships five Python tools — `acp_client.py` (async ACP client with `initialize`/`session/new`/`session/prompt`/`session/cancel`, auto-approves `session/request_permission`), `fleetd.py` (per-fleet daemon holding N agents alive behind a Unix control socket, appending every `session/update` to per-agent JSONL), `fleet.py` (CLI: `init|spawn|prompt|cancel|kill|status|tail|capture|log-path|shutdown`, `--provider`/`--model`/`--cwd`/`--cmd`/`--mcp-config`/`--env`, accepts both ACP-wire and Claude-Desktop MCP config shapes), `fleet_loop.py` (structured replacement for `tm-loop-tick`: prints a dashboard, flags dead/idle/no-tool-progress agents, optionally runs tests and writes `FLEET.md`), and `fleet_bridge.py` (ANSI renderer for tmux panes — `python3 fleet_bridge.py NAME` as a pane command gives you scrollback/copy-mode/detach/SSH-viewable observability without reimplementing a tmux server). `tmux-driver` stays for non-agent interactive CLIs (gdb, repls, servers); `acp-shepherd` becomes the default for fleets, skill+MCP A/B experiments, and mixed-provider coordination (cheap workers + expensive reviewer).
- Pi-mono (JS/TS) extension compatibility layer. Fir can now run pi-mono
  extensions without core changes: a Node SDK (`pkg/extension/sdk/node/`) with a
  `fir_ext.js` shim and a `pi_compat.js` adapter that maps pi-mono's
  `ExtensionAPI` surface (tools, commands, events/hooks, messaging, `exec`,
  `setModel`) onto fir's JSON-RPC bridge, plus a generic `run.sh` runtime
  wrapper (bun → tsx → node, with pi-mono import auto-detection). The `install`
  post-hook symlinks `main` → `run.sh` for JS/TS packages, and `discovery.go`
  prefers directly-executable entry points. See `docs/pi-mono-compat-layer.md`
  and `docs/pi-mono-compat-remaining.md` for the supported surface and known
  gaps (notably interactive UI prompts, still unsupported).
- Pi-mono provider registration. The Node SDK (`fir_ext.js`) now exposes
  `registerProvider`, `providerStream`, `providerListModels`,
  `providerResolveCustomId`, and `isCancelled`, reporting providers in the init
  handshake and dispatching the `provider/*` RPCs (mirroring the Python SDK). The
  pi-mono compat shim (`pi_compat.js`) maps `pi.registerProvider(name, config)`
  onto this, so pi-mono provider extensions (e.g. a llama.cpp provider with live
  model discovery) work via `api` passthrough. Constraints — `oauth`,
  `streamSimple`, `headers`, literal `apiKey`, and live `unregisterProvider()` —
  warn and degrade, since providers are fixed at the handshake. Covered by a new
  Node SDK test (`make test-node-sdk`, wired into `make all`).

### Fixed

- Handoff bookmarks: `bookmark(quote, note)` always resolved to its own
  `bookmark()` call turn instead of the earlier turn the model meant to pin.
  The assistant turn that invokes `bookmark()` is persisted to the transcript
  (with the `quote` verbatim in its tool-call arguments) before the extension
  reverse-scans, so the quote always self-matched the newest entry. The scanner
  now skips `bookmark` tool-call turns (`_is_bookmark_call`), so quotes resolve
  to the real substantive turn. A one-time, idempotent `session_start` migration
  repairs pre-existing `bookmarks-<sid>.jsonl` files and their persisted
  `handoff/bookmarks` cards in place — the broken entries are self-describing
  (they carry the original `quote`+`note`) and the sibling transcript is still
  present, so each is re-resolved against the fixed scanner. On `session_start`
  each session first self-heals its own file (so `/reexec`'d and late-upgraded
  sessions fix themselves — `/reexec` keeps the same session id/file), then runs
  a one-time global backlog sweep (version-marker-gated) for files of sessions
  that never reopen (off the hot path in a daemon thread so a large backlog
  never delays startup). Card writes are race-safe with fir core's observable
  store: the current session republishes its card via `put_observable` (fir core
  owns the `.cards` write), while the sweep only rewrites `.cards` for inactive
  sessions and skips any recently-modified `.cards`. Concurrency-safe on the
  bookmarks file too: `bookmark()` and the repair share a per-file advisory
  `flock` sidecar (blocking for the live writer, non-blocking for the sweep,
  which skips files a live session holds), so there are no cross-process lost
  updates; no host-wide sweep lock is taken, so a crash can never wedge the
  migration.
- `make deploy` now replaces the remote `fir` binary atomically (`scp` to a
  temp path + `mv`, keeping a `fir.prev` backup) instead of overwriting the
  running inode in place — avoids SIGBUS/crashes in fir processes executing the
  old binary during a fleet rollout.

## [0.56.0] - 2026-06-03

### Added

- ACP sessions now surface provider retry notices to the user. A new
  `StreamOptions.OnRetry` callback plumbs from `pkg/ai/core` through the agent
  loop, `agent.AgentOptions`, `session.SetupOptions`/`CreateAgentSessionOptions`
  and into `pkg/modes/acp`, which emits a `⏳ Provider rate-limited/overloaded —
  retrying in Ns …` message on each pre-stream retry. Invoked by the anthropic,
  openai, openai-responses, google, and google-gemini-cli retry loops. Users
  see feedback within ~half a second instead of staring at a blank stream for
  up to 75s of provider backoff.

### Changed

- Release and `make build`/`install` binaries are now built with
  `CGO_ENABLED=0`, producing a fully static, pure-Go binary (pure-Go `net` and
  `os/user` resolvers, no libc dependency). This is transparent for normal use
  and removes the need for a C toolchain to build fir.

### Fixed

- Reverted the auto-resume in the `schedule` extension, since it kept braking and killing the rate limits

- Fixed a timezone subtraction race/bug in the `schedule` extension's auto-resume countdown loop that caused it to fire immediately (within 20ms of scheduling) instead of waiting for the backoff window to cool down.

- Aside response cards can now be cleared (collapsed to a single muted
  `(cleared)` line) without aborting the turn. In the interactive TUI the
  first `Escape` during a turn clears the most recent completed aside card
  from the active turn instead of interrupting streaming; press `Escape`
  again (once no dismissable card remains) to abort as usual. A dedicated
  `Alt+A` key clears the most recent completed aside card anywhere in the
  session at any time. Cards stay in the transcript — only their bulky body
  is hidden. New `ActionDismissAside` keybinding (`pkg/tui/keybindings.go`)
  and `ToolExecutionComponent.Dismiss`/`IsDismissable` (`pkg/modes/interactive/components/tool_execution.go`).

- Phase 0 of the `kfet/ai` / `kfet/agent` extraction plan cleared: upstream `github.com/badlogic/pi-mono` is MIT-licensed (Mario Zechner, 2025). Documented in `docs/design/ai-agent-extraction.md`. No code change; this is the publication unblock — Phase 5 (mechanical extraction to external repos) is now decision-cleared and waits only on Phase 4 bake-in and Phase 4.5 polish.

- `pkg/agent/doc.go` documenting the package-level API surface, and `pkg/agent/example_test.go` with four testable examples (`Example`, `ExampleAgent_SimplePrompt`, `ExampleDefaultStreamFn`, `ExampleClampThinkingLevel`) that drive `pkg/agent` with a fake `StreamFn` and zero fir-side imports. This is the second internal consumer required by Phase 4 of the extraction plan; ergonomic friction surfaced during the exercise is captured in `docs/design/ai-agent-extraction-phase4-feedback.md` for later API polish.

### Changed

- `pkg/agent` is now self-contained — its only fir-side import is `pkg/ai/core`. Phase 3.5 of the extraction refactor moved `AvailableThinkingLevelsForModel` to `pkg/session/thinkinglevels.go` (the fir-side model-ID knowledge belongs there) and replaced the default-StreamFn closure with an injectable `agent.DefaultStreamFn` hook installed by `pkg/session/defaultstream.go`. The forbidden-imports test now bans `pkg/ai` (with an explicit `pkg/ai/core` exemption). See `docs/design/ai-agent-extraction.md`.

- `pkg/agent/tools` switched from `pkg/ai` to `pkg/ai/core` for all type references; `pkg/agent` switched its pure-type files (`types.go`, `loop.go`) the same way and kept `pkg/ai` only in `agent.go` and `clamp.go` where four fir-policy helpers (`ai.StreamSimple`, `ai.DefaultRegistry`, `ai.SupportsXhigh`, `ai.SupportsMax`) still live. Phase 2 part 2 of the `kfet/agent` / `kfet/ai` extraction refactor — see `docs/design/ai-agent-extraction.md`.

- `pkg/agent` and `pkg/agent/tools` no longer depend on fir's `pkg/log` — debug/warn calls now go through `log/slog` directly. Fir's `pkg/log.Init` already mirrors its handler onto `slog.SetDefault` so end-user log routing is unchanged. The `forbidden_imports_test` now bans `pkg/log` from the agent boundary. Phase 3 of the extraction refactor.

- Portable AI primitives (`Message`, `Tool`, `Model`, `Usage`, `Context`, streaming types, etc.) moved from `pkg/ai` into a new `pkg/ai/core` subpackage; `pkg/ai` re-exports every symbol via type aliases so existing call sites are unchanged. Phase 2 of the `kfet/agent` / `kfet/ai` extraction refactor — see `docs/design/ai-agent-extraction.md`.

- `tools.NewPlanTool` now takes a minimal `PlanSink` interface plus an optional `CardPublisher` callback, dropping the `pkg/session/store` import from `pkg/agent/tools`. Fir's observable-card wiring moved to `pkg/session/plancard.go`. First slice of the `kfet/agent` / `kfet/ai` extraction refactor — see `docs/design/ai-agent-extraction.md`. A new `TestForbiddenImports` in `pkg/agent/` keeps the boundary from eroding. Behaviour is byte-identical for in-tree consumers.

## [0.55.0] - 2026-06-02

### Added

- `ship-it` workflow skills: `ship-it` (loop review-and-fix until clean →
  ff-merge → optional worktree cleanup → instruction-friction log), `ship-wt`
  (a `wt` variant that spawns a self-shipping worktree agent), and
  `instruction-tune` (process the cross-project friction log into edits). The
  `loop` skill gains a condition mode (iterate until an exit predicate holds,
  re-printing the predicate each cycle to prevent loop collapse), and
  `review-and-fix` now drives its iterate-until-clean repeat through it. See
  `docs/ship-it-workflow.md`.
- New `provider_error` extension event, emitted on `turn_end` when a turn ends
  in a provider/LLM error (assistant `stop_reason == error`). Payload carries
  `error_text`, a classified `kind` (`rate_limit`/`overloaded`/`server`/
  `transport`/`terminal`), `retryable` (via `pkg/ai/ratelimit`), `provider`,
  `model`, and `retry_after_ms` when the provider indicates one. Documented in
  `docs/extension-protocol.md`, mirrored in the Python SDK, and exercised by the
  demo extension.
- The `schedule` extension now auto-resumes the session after a *retryable*
  provider error (Anthropic Overloaded/529, rate limit/429, transient 5xx).
  It honours the provider's `retry_after` when given, otherwise backs off on a
  fixed escalating schedule (30s, 1m, 1.75m, 2m, …), gives up after 20 minutes
  of continuous failure, and resets on the first successful turn. Terminal
  errors (auth/400/context-length) are surfaced to the user, never resumed.

### Fixed

- Escalated `aside` side queries (and any other `SideQuery` caller) sometimes
  returned role-confused narration instead of a real answer — e.g. the advisor
  model "replying" with *"The aside tool errored... I'll proceed..."*. The
  side-query snapshot is taken from live session state, where the assistant turn
  is committed on `EventMessageEnd` *before* its tools run, so it could end with
  a dangling tool_use (the very `aside` call driving the query) that had no
  matching tool_result. Appending the question as a user turn after that
  malformed shape made the model role-play a continuation of the executor's
  turn. `SideQueryStream` now strips unmatched tool calls
  (`agent.StripUnmatchedToolCalls`) before appending the question, yielding a
  well-formed context that ends on a complete turn.

### Changed

- Anthropic server-side content blocks are now captured generically. The stream
  parser previously enumerated the server `*_tool_result` block types it would
  store, so each new Anthropic server tool silently dropped its result block
  (orphaning the `server_tool_use` into a 400 on the next turn) until the type
  was added by hand. The parser now captures any non-client block type
  (everything except text/thinking/redacted_thinking/tool_use) verbatim as
  ServerContent via a default passthrough, so new server tools round-trip with
  no code change. The `dropOrphanedServerToolUse` guard remains as a safety net.

## [0.54.0] - 2026-06-01

### Fixed

- Anthropic server tools `text_editor_code_execution` and `bash_code_execution`
  wedged a session on the next turn with 400 "`text_editor_code_execution` tool
  use with id ... was found without a corresponding
  `text_editor_code_execution_tool_result` block"
  (req_011Cbc9z9qxJmH2Yrg6vGVSa). The Anthropic stream parser's server-block
  allow-list recognised `code_execution_tool_result`/`web_search_tool_result`/
  `web_fetch_tool_result` but not the `bash_code_execution_tool_result` /
  `text_editor_code_execution_tool_result` variants, so it captured the
  `server_tool_use` half while silently dropping the result half — leaving an
  orphaned server tool_use that the API rejects on replay. Both result types are
  now captured (and rendered in the transcript). A defensive replay-side guard
  also drops any `server_tool_use` whose paired `*_tool_result` is missing, so
  already-wedged sessions recover and any future capture gap can't hard-fail a
  turn. Confirmed live: before/after A/B on the reproducing session, 400 -> OK.

## [0.53.0] - 2026-05-31

### Fixed

- Anthropic turns could fail on resume/continuation with 400 "`thinking` or
  `redacted_thinking` blocks in the latest assistant message cannot be
  modified" (e.g. req_011Cbc2WRJXu2Q3UBWH3YChM, messages.1.content.57). When a
  response stream is interrupted mid-thought (transport error, abort, provider
  4xx/5xx while a thinking block is still open), the assistant turn is persisted
  ending on a signed-but-empty `thinking` block. Its signature was issued over
  thinking text that is no longer present, so replaying it verbatim in the
  latest assistant message fails Anthropic's validation and rejects the whole
  request. The Anthropic converter now strips a *trailing empty-text* thinking
  block on replay (only that case — completed thinking blocks and
  redacted_thinking are still replayed verbatim). Confirmed against the live API
  with a before/after A/B on the reproducing sessions.

### Added

- Single-shot `SimplePrompt`/`SideQuery` LLM calls (used by the `aside` tool
  and advisor escalation) now retry on transient failures instead of
  dead-ending. Previously a transport reset, or a degenerate "thinking-only /
  empty" response from a thinking model, surfaced as
  `side-query: response had no usable content` and the advisor call failed
  outright — this path has no agent loop, tools, or auto-resume to fall back
  on. Bounded retry (2 extra attempts with backoff) re-rolls transport-class
  errors and no-usable-content generations; genuine API rejections (400, auth,
  context-length) still surface immediately. On a no-usable-content result the
  retry forces thinking OFF so the model is structurally required to emit text
  (rather than re-rolling into the same thinking-only/budget-exhausted
  outcome), and the surfaced error now includes the LLM `stop_reason` for
  diagnosis.
- Automatic resume of an assistant turn killed by a transport/stream error
  (TCP reset, broken pipe, unexpected EOF, truncated stream, HTTP/2 GOAWAY).
  Previously such a turn ended with `stopReason: error` and the session paused
  until a human typed "continue". The agent loop now auto-resumes: when a
  partial response was already emitted it sanitises the prefix and injects a
  single-symbol resume marker (`▶`, `agent.AutoResumeMarker` — "press play to
  resume the paused turn") as a user message so the model continues cleanly;
  when nothing was emitted it retries transparently. Bounded by 3 consecutive resumes with backoff, after which it
  falls back to pausing for a human. Genuine API rejections (400, auth,
  context-length) and user aborts are never auto-resumed. Emits a new
  `EventAutoResume` agent event (surfaced as a status line in interactive mode).
- Extension slash-command results gain an optional `markdown` field. When set with `print_response`, the message is rendered as markdown inside a high-contrast accent-bordered box in the conversation area. Documented in `docs/extension-protocol.md` and exercised by the `demo-markdown` command.
- The `bash` tool gained an optional `cwd` parameter to run a command in a
  specific directory (absolute, or relative to the session directory) instead
  of the session default — useful for one-off commands in a subdirectory, and
  as the recovery path when the session's working directory has been deleted.
  When set, the interactive TUI renders the directory as a shell-style prompt
  prefix (`/path $ cmd`) so it's always clear where a command ran.

### Changed

- `/advise` output now renders with high visual contrast in the TUI: the advisor response is markdown-rendered in themed foreground text inside an accent-coloured rounded border, instead of the flat low-contrast muted grey used for brief status notices. It opts in via the new `markdown` result field; preformatted output like `/observe`'s aligned tables keeps its plain rendering so column alignment is preserved. Border and body colours are theme-driven (`accent`/`text`), so they follow the active theme.

### Fixed

- The `bash` tool no longer crashes with a cryptic `working directory does not
  exist` when the session's CWD is deleted out from under a running session
  (git worktree removed, temp dir cleaned up, branch switch deleting the dir).
  It now returns a clear, actionable error result explaining the directory
  vanished and that the command was **not** run — and deliberately does not
  fall back to running in another directory (nearest ancestor, `$HOME`, etc.),
  since a relative-path command would then hit real files the agent was never
  pointed at. To proceed, the model can pass the new `cwd` parameter pointing
  at an existing directory, or recreate the missing directory.
- MCP "connecting…" indication now appears for the initial connect in interactive mode. The TUI consumer attaches only after `session.Setup` has already begun dialing, so the start-of-connection event was previously lost — the user saw only the success/failure notice on completion. MCP server lifecycle transitions (connecting/ready/disconnected) are now delivered over a single buffered `Manager.ServerEvents()` channel that retains events emitted before a consumer attaches, so slow or hanging MCP servers are visibly in progress. Replaces the three `SetOnServer*` callbacks (and the `OnMCPServer*` factory plumbing), removing the "callbacks must be wired before Start" constraint; both the interactive TUI and ACP now attach a consumer after Setup returns.

## [0.52.0] - 2026-05-28

### Added

- Claude Opus 4.8 model metadata across Anthropic-compatible providers, including `claude-opus-4-8` as the Anthropic default, xhigh/max effort support, adaptive-thinking handling, and regenerated live model catalogs for Bedrock/Cloudflare/OpenRouter/Vercel surfaces.
- `wrap-up` builtin skill — short recipe for finishing a feature branch: review/fix/simplify in a loop until clean, then ff-merge to main. Composes the existing `review-and-fix` and `merge-to-main` skills.

### Changed

- `antigravity-models` skill moved from the global user skills dir into `.fir/skills/` as a project-scoped (non-builtin) skill. It's fir-specific — references `pkg/resources/builtin_extensions/antigravity_auth.py` and this repo's `CHANGELOG.md` — so it now only loads when fir runs inside this repo, instead of polluting every other project's skill list.
- `AGENTS.md` clarifies that `.fir/skills/` files only ship in the binary when frontmatter sets `builtin: true`; without it, the file lives in the embedded tree but loads as a `project`-scoped resource only inside this repo.

### Fixed

- Observable-card store: `Put` now stamps strictly monotonic timestamps even when two calls happen inside the same wall-clock tick. Fixes a latent flake where `buildStatusLineMeta` (ACP) could pick the older of two same-source cards because `time.Now()` returned identical values for both `Put` calls.

## [0.51.0] - 2026-05-27

### Added

- ACP mode now emits the `dev.acp-kit.status-line/v1` extension in `_meta` on every `session/update` notification, carrying the current mood and plan slugs from the observable cards store. ACP relays (poe-acp, slack-acp) use this to render a status header. When no mood/plan cards are present, the `_meta` key is omitted entirely.

### Changed

- `/schedule` extension is now builtin — it auto-loads in TUI mode without needing a project-local `.fir/extensions/` symlink or `-e schedule`.
- `wt` builtin skill now instructs the parent agent to prepend an explicit worktree-discipline pin to the task text when spawning. Without it, spawned agents tend to misread "Repo: ~/dev/ai/foo" in the task as "cd there and commit to main" rather than staying in the dedicated worktree. The skill includes a template pin and calls out the failure mode by name.

## [0.50.1] - 2026-05-26

### Changed

- `tmuxspinner` extension overhauled: the timer-driven braille spinner is replaced with a box-drawing spinner glyph (`│ ╱ ─ ╲`, U+2502/2571/2500/2572) in the tmux window title. Title layout: `{tab} {session} {glyph}` (e.g. `fir mysess │`). The glyph cycles at 1 Hz as a peripheral-vision liveness cue. Box Drawing is the Unicode block screen readers (NVDA/VoiceOver/JAWS/Orca) commonly skip at normal verbosity, so a11y stays quiet. ASCII alternatives with a backslash frame don't survive tmux's `rename-window`, which runs titles through `strvis(3)` for terminal-escape-injection defense (cascades a literal backslash on every format-expand pass — tmux issue #2070). When the composed title exceeds 30 display columns, parts are dropped in priority order: tab first, then session — the glyph is always preserved. Crash-recovery via the stashed `@fir_original_name` window option still works. Pure stdlib — no `wcwidth` dependency, so the extension works on a fresh macOS install with no extra setup.
- TUI loader (`pkg/tui/components/loader.go`) now uses an ASCII spinner (`| / - \`) instead of the braille frames, fixing tofu rendering in terminals/SSH sessions without the U+2800–U+28FF block. The same change is applied to the inline tool-execution spinner. After 30 s of spinning without a `SetMessage` (i.e. no streaming progress), the loader appends a compact elapsed counter (`Inferring... 45s`, `1m05s`, `1h05m`).
- `plan-nudger` builtin extension rewritten as single-trigger, side-query-driven handler. When `metadata.progress_metric` is unchanged across >=2 consecutive plan updates, calls `ctx.side_query(PROMPT)` on the current session model (no advisor escalation, no config) and injects the reply verbatim as a `followUp`. Empty reply = noop. Re-fire guard clears on stagnation reset so oscillating metrics still re-fire. All judgement delegated to the model; extension is just a trigger and transport. Previous hand-rolled body composition (idle-turn / wall-clock backstops) removed.

## [0.50.0] - 2026-05-26

### Added

- Streaming `side_query` flavor across the extension API. New `ctx.side_query_stream(...)` Python SDK method returns an iterable yielding `SideQueryDelta` objects (text/thinking/usage) as the host streams them, with a final `SideQueryResult` on `.result`. Each delta resets the per-RPC deadline, so long-running advisor calls cannot trip the timeout. The blocking `ctx.side_query(...)` flavor keeps its byte-for-byte wire shape, but its default timeout is bumped from 120s to 600s and now honors `FIR_SIDE_QUERY_TIMEOUT` (seconds). Wire protocol uses correlated `side_query/delta` notifications keyed by the originating request id in `params.request_id`; SDK ignores unknown delta `type`s for forward compatibility. Spec: `docs/design/streaming-side-query.md`.
- `aside` extension now publishes one observable card per side query (`source=aside`, `key=query/<unix-ms>`) and updates it in place as the stream runs — slug ticks through `running` → progress (e.g. `2.1kc`) → terminal `stop` / `empty:redacted` / `ERR`. Detail holds the running partial text, then the full text on success or the block summary on failure. The card is not cleared on completion: historical state is the whole point. Card layer is the cards sidecar from `docs/design/observable-cards.md` — no new persistence machinery.
- `SimplePromptStream` on `*agent.Agent` + `SideQueryStream` on `*session.AgentSession`: the streaming primitives the extension wire builds on. Same NO-COMPACTION contract as their blocking counterparts.

### Fixed

- "Response had no usable content" errors from `SimplePrompt` / `SideQuery` now include a per-block summary inline (e.g. `(blocks: [thinking(th=0,sig=940)])`), so callers can classify redacted-thinking failures without keeping the raw response. Previously the raw response was thrown away and the error was uninformative.

## [0.49.0] - 2026-05-25
### Added

- `antigravity-models` skill (non-bundled, global): probes Google Antigravity's `/v1internal:streamGenerateContent` endpoint with stored OAuth creds to discover which model IDs are actually live, plus a companion scraper that pulls the desktop-app fingerprint (version, User-Agent, X-Goog-Api-Client) from `/Applications/Antigravity.app`. Antigravity has no public list-models endpoint and ships its menu via a server-pushed protobuf gRPC stream that isn't trivially replayable, so probing is the only reliable way to keep `pkg/resources/builtin_extensions/antigravity_auth.py` in sync. Status-code classifier: `200/400/429/500` → exists; `404` → missing. Run the probe whenever a new Gemini/Claude release lands or after an Antigravity desktop-app update; diff against `antigravity_auth.py` and apply changes.
- `gemini-3.5-flash-low` model added to the Antigravity provider catalogue (`pkg/resources/builtin_extensions/antigravity_auth.py`). Discovered via the new `antigravity-models` probe skill — the model is live on `cloudcode-pa.googleapis.com` under the `-low` suffix only (`gemini-3.5-flash` and `gemini-3.5-flash-high` are 404 today). Pricing inherits from models.dev's `google/gemini-3.5-flash` entry (1.5 / 9 / 0.15 / 0.083 per M tokens; 1,048,576 context / 65,535 max).
- `handoff` extension gains a new `bookmark(quote, note)` tool — pin any past turn (user message, assistant message, tool call, tool result, system message) as significant. Quotes are reverse-scanned against the session JSONL (substring-matched against decoded turn text, latest-first; most recent wins on ambiguity); the matched turn entry is copied as-is to `bookmarks-<session-id>.jsonl` next to the transcript, with the note injected as `_bookmark_note`. The file is kept sorted by the original turn's `timestamp` so it reads chronologically regardless of bookmark-call order. `self_handoff` appends a pointer line to its `prepend_context` when the bookmarks file is non-empty so the child session reads the high-fidelity highlight reel directly via `read`/`grep` — no new child-side tools, no model re-authoring at the moment of handoff. An observable card (`handoff/bookmarks`) is published on every bookmark call; survives `/reexec` via the cards-file-on-construct mechanism (no event reconciler needed). Designed in `docs/design/handoff-bookmarks.md`.

### Fixed

- Antigravity provider catalogue had `gemini-3.1-flash-light` (with `-light`) which returns 404 from Cloud Code Assist; the real ID is `gemini-3.1-flash-lite` (with `-lite`). Renamed in `pkg/resources/builtin_extensions/antigravity_auth.py`. Discovered via the new `antigravity-models` probe skill.
- MCP channel history and auto-reply plumbing no longer carries Poe-specific wording or server-name assumptions; the core now describes and handles message history/replies by generic channel capabilities (`history` metadata and `message_id` reply tools).

### Changed

- Antigravity provider `auth_list_models` hook is no longer a no-op — it now opportunistically probes `/v1internal:streamGenerateContent` for every ID in the static catalogue and returns only the live ones, so stale catalogue entries are hidden from the model picker automatically. Status-code classifier: `200/400/429/500` → live; `404` → missing; everything else (network/auth) → permissive (treat as live). A pre-flight probe against one known-good ID (`gemini-3-flash`) is fired first; on `401/403/0` the hook aborts before the parallel sweep, saving 12 wasted requests on a dead token. Bails to `None` (= no filter) if every probe is 404, since that's almost always an auth/endpoint problem rather than a fully stale catalogue. Probe runs in fir's existing live-models background goroutine and is cached for 1 hour (`pkg/models/live_models.go:liveCacheTTL`), so it adds zero cost to the cold-start hot path. Set `FIR_ANTIGRAVITY_DISABLE_PROBE=1` to opt out (recommended for paid users who'd rather not spend tokens on diagnostics; default-on is appropriate for free-tier where the saving from auto-hiding stale entries outweighs the ~13 probe-tokens/hour). Catalogue *additions* (genuinely new model IDs) still go through the `antigravity-models` discovery skill — the in-extension probe can only filter what it already knows about. 14 tests in `pkg/resources/testdata/antigravity_auth_test.py` cover classifier semantics, pre-flight short-circuit, all-404 fallback, env-var opt-out, missing-creds handling, and presence of the renamed/added catalogue IDs.
- Antigravity client User-Agent bumped from `antigravity/1.21.9` to `antigravity/1.107.0` (matches the locally installed Antigravity desktop app's `package.json` version). Override with `PI_AI_ANTIGRAVITY_VERSION` if needed. Set in `pkg/resources/builtin_extensions/antigravity_auth.py`.

## [0.48.1] - 2026-05-21

### Fixed

- `mood` extension was bundled in v0.48.0 but missing `builtin: true` frontmatter, so the manager neither listed it (`fir extensions` omitted it) nor auto-loaded it — leaving the tool inert on fresh installs. The filter at `cmd/fir/extensions.go:106` and `pkg/resources/builtin_extensions.go:LoadBuiltinExtensions` skips any embedded script without `builtin: true` or `explicit: true`. Now correctly registered as a builtin. The bug was masked in the dev worktree because `.fir/extensions/` is a symlink to `pkg/resources/builtin_extensions/`, so project-scope discovery picked the file up regardless of frontmatter — only end users on fresh `brew install` / `fir update` saw the missing extension.
- `autoresearch` extension had the same accidental defect (commit `b9cd9b89` introduced it as "builtin extension" per its own message, but the frontmatter never declared `builtin: true`). Same symptom: `run_experiment` / `log_experiment` / `/autoresearch` were unavailable on fresh installs while appearing to work in-repo via the project symlink. Now correctly registered as a builtin alongside `mood`. The `schedule` and `provider-usage` extensions both retain explicit `builtin: false` plus `modes: tui` — those are intentionally mode-restricted, not regressions, and remain untouched.

## [0.48.0] - 2026-05-21

### Added

- Observable cards (`<sessionFile>.cards`) — per-session sidecar of state summaries that producers (extensions, plan tool, core) publish through a single primitive. Designed in `docs/design/observable-cards.md`. Plan tool publishes `plan/active` on every mutation; mood extension publishes `mood/current`; `ctx.set_status` is reimplemented as a wrapper over `put_observable("footer", ...)`. Extension SDK gains `ctx.put_observable(key, slug, detail)` and `ctx.clear_observable(key)`; source and `entry_id` are stamped host-side and cannot be spoofed. Extension names `plan`, `model`, and `session` are reserved and rejected at startup. `observe_session` prepends a one-line cards header (`plan: 3/8 in_progress  ·  mood: #engaged`) and gains `--ext <name>` / `--raw_json` flags. Observe's discovery sidecar gains a `cards_path` field. Plan progress is now visible across sibling agents through `observe_session` without parsing transcripts.
- `fir --agent-dir <dir>` overrides the global config/session root for one invocation (same target as `FIR_AGENT_DIR`, with the CLI flag taking precedence), covering auth/settings/sessions/debug logs/packages and user-level MCP config.

### Fixed

- The interactive `/resume` selector's "all sessions" scope now uses the active agent dir (including `--agent-dir` / `FIR_AGENT_DIR`) instead of always scanning the default `~/.config/fir` session root.

## [0.47.1] - 2026-05-17

### Fixed

- Homebrew install of `kfet/fir/fir` no longer fails with `unsupported shell: fish (supported: bash, zsh)`. Regression introduced in 0.47.0's brew-smoke CI surfaced — but the bug is older: Homebrew's `generate_completions_from_executable` defaults to invoking the binary for **bash, zsh, and fish**, and fir's `completion` subcommand only handles bash and zsh, exiting non-zero on `fish`. Under `brew install` that non-zero exit kills the whole install (`Failure while executing; \`{"SHELL" => "fish"} .../bin/fir completion fish\` exited with 1`). Fixed by passing `shells: [:bash, :zsh]` to `generate_completions_from_executable` in both the rolling `fir` and pinned `fir@X.Y` formula blocks of `.goreleaser.yaml`. The new brew-smoke job (added in 0.47.0) caught it on the first release — exactly the kind of end-to-end gap it was built to close. 0.47.0 binaries themselves are fine; only the brew install path is affected, and 0.47.1 supersedes it in the tap.

## [0.47.0] - 2026-05-17

### Changed

- `/skills` listings and `/skill:` autocomplete no longer print full filesystem paths for skills installed under well-known locations. Built-in, project (`.fir/skills/`), and user-scope (`~/.config/fir/skills/`, `~/.config/fir/packages/...`) skills now render as `built-in`, `project`, or `user`; only ad-hoc paths still show the absolute location. New helper `resources.DisplayOrigin` centralises the mapping; used by `cmd/fir/skills.go` (CLI `fir skills list`), `pkg/modes/interactive/commands.go` and `mode.go` (TUI `/skills` list, `/skills <name>` detail, `/skill:` autocomplete), and `pkg/modes/acp/commands.go` (ACP `/skills`). Regression coverage: `TestDisplayOrigin` in `pkg/resources/skills_test.go`.

### Fixed

- `wt` skill's `spawn.sh` no longer false-negatives the "window stuck" verification step. The old check ran `tmux list-windows -a | grep -q " <feature> "`, which depended on the window name being surrounded by spaces in tmux's default list-windows output — but the actual format puts the name right after `: ` (no leading space) and often immediately follows it with a `*`/`-` activity marker, so the match failed intermittently depending on tmux config and window state. Replaced with id-based verification: `tmux new-window -P -F '#{window_id}'` captures the new window's stable `@N` handle, then `tmux display-message -t "$WIN_ID"` checks it's still alive, wrapped in a short retry loop (~5s with 100ms backoff) to also handle the fresh-tmux-server case and survive a brief crash-on-start window. Using the id (not the name) additionally eliminates false-positives from stale windows with the same feature-name in other sessions. The flat `sleep 1` is gone, so the success path is faster. When verification really does fail, the error now dumps `tmux list-windows -a` to stderr so the next investigator has something to look at.
### Fixed

- Homebrew install/upgrade no longer fails with `brew: exec failed (EACCES): .../bin/fir` on the post-install completion step. Regression introduced in 0.33.x when `generate_completions_from_executable(bin/"fir", "completion")` was added to the goreleaser brews install block: the downloaded artifact is a raw binary (`archives.formats=binary`, no archive to carry a Unix mode), it lands in the cellar at 0644 because `bin.install` is just `FileUtils.mv` with no chmod, and exec'ing a non-executable file is EACCES. The kernel rejects the call before fir even starts, the install rolls back, and the user is left on the old version. Fixed by adding `chmod 0755, bin/"fir"` after `bin.install` in both the rolling `fir` formula and the per-minor `fir@X.Y` pinned formula blocks in `.goreleaser.yaml`. Older 0.32.0 installs were unaffected because that release predated the completion call.

### Added

- Release workflow has a new `brew-smoke` job that runs after the tap push and the kfet/fir-dist mirror step, on a matrix of `macos-latest` + `ubuntu-latest`. It does `brew tap kfet/fir && brew install kfet/fir/fir`, runs `fir --version`, exercises `fir completion bash|zsh` (the exact code path that broke with EACCES), and runs `brew test kfet/fir/fir`. Closes the gap that let the previous brew regression ship undetected for several releases — nothing in CI ever exercised the published tap end-to-end. `fail-fast: false` so a macOS-only or Linux-only break still surfaces both signals.
### Fixed

- `ctx.set_status` / `ctx.notify` from extensions silently no-oped in interactive (TUI) mode. The `SetStatusFn` / `NotifyFn` callbacks the mode constructs against its `footerDataProvider` are only available after `TUI.Init`, and `extension.Setup` runs in a background goroutine started *before* `mode.SetExtensionSetup` is invoked — so by the time `Manager.SetSetStatusFn` was finally called the bridges had already started and each one had snapshotted `setStatusFn = nil` at startup. The manager-level setter never propagated to existing bridges, leaving every `ctx.set_status` call from inside a running extension with no path to the footer. Fixed by (a) moving the callback fields on `Bridge` behind `atomic.Pointer[T]` with `SetNotifyFn` / `SetSetStatusFn` setter methods so the host can hot-swap the callback from any goroutine race-free, and (b) making `Manager.SetNotifyFn` / `Manager.SetSetStatusFn` snapshot the live bridge list under the manager mutex and propagate the new fn to every running bridge in addition to caching it for future ones. Regression coverage: `TestManager_SetSetStatusFn_PropagatesToRunningBridges` in `pkg/extension/manager_test.go` registers the callback *after* `Manager.Start`, fires `session_start`, and asserts the extension's `set_status` payload reaches the receiver. Affected every extension that called `ctx.set_status` (demo, plan_nudger, tmuxspinner, mood, etc.) — none of their statuses were visible in the TUI footer until now.

### Added

- `mood` extension (project-local, `.fir/extensions/mood.py`) — lightweight diary / mood-introspection mechanism inspired by Anthropic's "Emotion concepts and functional states" research. Gives the model two tools (`mood_note`, `mood_recent`) and a `/mood [--all]` slash command for an append-only log of brief self-observations stored in `set_session_data("mood_log", …)` (survives `/reexec`). On every `agent_end` a *gating step* asks the advisor (escalated via `ctx.call_tool("aside", {escalate: true, …})`) whether the current moment is a natural pause point; the gate is deliberately conservative — default "no", uncertain "no", parse-fail / RPC error / advisor-unavailable all log a silent gating entry and bail with no nag. When the advisor returns `{"checkin": true}` the extension does **not** synthesise a reflection via `ctx.side_query` (that would be a journal entry written by a clone — the in-session model would never have actually noticed anything, only inherited a note). Instead it calls `ctx.send_message(custom_type="mood_nudge", display=False, deliver_as="steer")` carrying a short ambient-context message; the steered message is converted to a plain user-role message by `store.convertCustomToLLM` (no `[SYS_EXT]` framing — deliberately *plainer* than a prepend, just an additional voice arriving as the model starts its next real turn), self-labelled with a `[mood-introspection]` prefix so the model doesn't misattribute the words to the user. `display=False` keeps it out of the TUI render; the JSONL transcript still records it as an audit trail. The model itself encounters that nudge on its **next real turn** — whenever the user prompts next — and decides for itself whether to call `mood_note` ("nothing notable" is a valid call, and so is skipping it entirely). The advisor's `reason` field is sanitised before splicing — `[SYS_EXT]` / `[/SYS_EXT]` markers stripped, newlines collapsed — so a hallucinating or jailbroken advisor can't smuggle in markers that fir's base system prompt would treat as authoritative. The advisor gate IS the dynamic off-switch — no on/off toggle exposed. The model never volunteers mood content into the visible transcript; the only surfaces are the tools, `/mood`, and the footer. Behaviour coverage in `pkg/extension/sdk/python/mood_ext_test.py` exercises the init handshake, both tools, `/mood` (with and without `--all`), the gating floor, advisor=NO / YES / is_error branches, the steered `send_message` payload (custom_type, display=False, deliver_as=steer, self-label, reason carry-through), explicit anti-assertions that `side_query` and `prepend_context` are *not* used, the marker sanitisation (incl. whitespace-inside-brackets and sanitise-before-truncate ordering), the stale-footer clear after TTL, and log persistence across a simulated `/reexec`.

## [0.46.5] - 2026-05-16

### Fixed

- Anthropic OAuth login (Claude Pro/Max) — token exchange now succeeds again against `https://platform.claude.com/v1/oauth/token`. Anthropic's token endpoint is a non-standard quirk of the Claude-Code OAuth client: it requires the OAuth `state` value to be echoed back in the token-request body. Until v0.43.x the Python `anthropic_auth` extension drove the exchange itself and included `state` in the body; commit `5bcc3d7b` extracted the flow into pinoauth and dropped state, so subsequent logins failed with `invalid_request`. Fixed by (a) bumping pinoauth to v0.3.0 which adds `ExchangeRequest.Extra` / `RefreshRequest.Extra` with reserved-key validation (callers can inject extra token-body fields without being able to overwrite security-critical fields like `client_id` or `code`); (b) extending `OAuthFlowSpec` with `TokenBodyExtra map[string]string` exposed on the wire / SDK as `token_body_extra`, whose values may contain the literal `"{state}"` placeholder that fir substitutes with the per-session state at request time (empty on refresh); (c) `anthropic_auth.py` declares `token_body_extra={"state": "{state}"}` — the Anthropic-specific quirk lives entirely in the Python extension, the core stays provider-agnostic. The extras path flows into Refresh too for provider-specific knobs that need to round-trip on both grants. Regression guard: `test_state_echoed_in_token_body` in `pkg/resources/testdata/anthropic_auth_test.py` and `TestGenericAuthProvider_TokenBodyExtraStatePlaceholder` / `TestGenericAuthProvider_RefreshIncludesTokenBodyExtra` in `pkg/extension/bridge_auth_generic_test.go`.

- Agent loop now logs errors from the `GetFollowUpMessages` hook at warn level (`firlog.Warn`) instead of silently swallowing them. Previously a failing telegram/channel poll, session-store read, or host-implementation bug would cause the agent to behave as if no messages were queued, dropping the user's message on the floor with zero trace in `debug.log`. Control flow is unchanged — the hook error still returns `nil` so the loop continues best-effort, as many callers rely on. Also folded the remaining inline `config.GetFollowUpMessages()` call site at the end-of-loop error-exit branch in `pkg/agent/loop.go` through the shared `drainFollowUps` helper so the logging happens in one place. Regression coverage: `TestAgentLoop_FollowUpHookError` in `pkg/agent/loop_test.go`.

- `SimplePrompt` / `SideQuery` (the path used by the `aside` extension when escalating to a stronger advisor model) no longer silently returns an empty string when the LLM responds with only thinking or only tool-call content. Previously the implementation in `pkg/agent/agent.go` collected just `Text` blocks, so a reasoning-heavy advisor reply with no top-level text block came back as `""` with `nil` error — the outer agent saw a bare `[advisor: …]` trace line with no body and either hallucinated a "fir returned empty" explanation or improvised an answer of its own, attributing nothing to the advisor. Now the response is flattened in source order: text verbatim, thinking with a `[think] …` prefix, tool calls as `[tool <name> <compact-json-args>]` markers (useful signal that the advisor *wanted* to run a tool the caller can't execute). When every content block is unusable (the truly-empty case) `SimplePrompt` returns an explicit error instead of `("", nil)`. The `aside.py` extension also gained a belt-and-suspenders empty-synthesis check that returns `is_error: True` with `"advisor returned no content"` so any future regression at lower layers still surfaces clearly to the calling agent. Regression coverage: `TestSimplePrompt_ThinkingOnlyReturnsMarker`, `TestSimplePrompt_ToolCallOnlyReturnsMarker`, `TestSimplePrompt_MixedContent`, `TestSimplePrompt_EmptyContentReturnsError` in `pkg/agent/agent_test.go`.

- Anthropic streaming connection dying mid-tool-call no longer silently commits a wire-poison partial assistant turn to history and exits. When the SSE stream drops after a `tool_use` block opens but before `input_json_delta` finishes (e.g. `read tcp ... operation timed out`), the resulting assistant message has `stop_reason=error` plus a `tool_use` content block with empty `Arguments` — unreplayable through Anthropic's API and previously the cause of the agent appearing to "stop mid-sentence" and then gaslighting the user about what happened. The agent loop now detects this shape (`hasIncompleteToolCall`: `StopReason==error` AND any `tool_use` with empty Arguments), drops the partial from history, and transparently retries up to 3 times with backoff (250ms / 750ms / 2s), emitting a new `EventStreamRetry` lifecycle event each attempt. If all retries fail it drops the partial entirely and injects a regular user-role note ("your previous response was cut off mid-tool-call by a network/stream error … the tool did NOT execute") so the next assistant turn has accurate context. When channel follow-up messages are queued at exhaustion time, the note is **folded into the first follow-up's text** rather than appended as a standalone user turn (Anthropic accepts consecutive user messages but keeping them attached is cleaner and avoids fragmenting history). Clean pre-content errors (e.g. 429 with empty `Content`) are deliberately left untouched so the existing follow-up-after-error path keeps working. Fix lives in `pkg/agent/loop.go` (core), so both CLI and ACP modes inherit it. Regression coverage: `TestAgentLoop_DropsPartialToolCallAndRetries`, `TestAgentLoop_MidToolCallRetryExhaustedInjectsUserNote`, `TestAgentLoop_MidToolCallExhaustedWithFollowUpsFoldsNote` in `pkg/agent/loop_test.go`.

### Changed

- Skill conflict warnings on session startup are now suppressed for the routine cases (`duplicate-name`, `override-conflict`) — when the same skill name exists in both a global and a project source, the loader picks one deterministically and there's nothing for the user to do. Parse errors and other unexpected diagnostics still surface. The `/skill:<name>` slash-command completion now prefixes the description with the skill's file path so it's obvious which copy `/skill:` would expand.

## [0.46.4] - 2026-05-14

### Changed

- Anthropic server-side content blocks (`server_tool_use`, `web_search_tool_result`, `code_execution_tool_result`, `web_fetch_tool_result`, `tool_invocation`, `tool_output`) now round-trip verbatim via a new generic passthrough variant `ai.ServerContent` (carries the provider's block-type tag, the raw `content_block` JSON, and a pre-formatted display string). The Anthropic streamer captures the original bytes; `convertAnthropicMessages` writes them back on the wire unchanged; `TransformMessages` drops them when crossing providers (replacing with the display text so user intent survives) since the wire shape is Anthropic-specific. Replaces six special-case handlers in the streamer with a single generic branch — future Anthropic server-side block types round-trip automatically. The TUI / ACP transcript renders `ServerContent.Display` so output looks identical to before. The v0.46.3 band-aids (`separateAdjacentThinkingBlocks` wire-time splice, non-empty `[server tool: <name>]` placeholder) are kept as defence-in-depth for sessions whose history was stored under the older text-flattened format; they can be removed once such sessions age out. `BACKLOG.md` marks the work done.

- Anthropic server-side tool invocations (`server_tool_use`, e.g. `web_search`, `code_execution`) now render as a visible `[server tool: <name>]` text marker in the TUI / ACP transcript instead of an invisible empty placeholder. Side effect of the v0.46.3 fix — the marker exists so the placeholder survives `pruneEmptyAssistantTextBlocks` (which would otherwise drop it and leave adjacent thinking blocks on disk). Will be replaced by proper passthrough rendering once the structural fix in `BACKLOG.md` lands.
### Fixed

- Anthropic and Codex OAuth login: "Redirect URI http://localhost:NNNNN/cb is not supported by client". Regression from the short-link refactor (`3c894eff`), which migrated every provider to OS-assigned loopback port (`127.0.0.1:0`) + unified `/cb` path. Empirically verified against the live providers (2026-05-14) that Anthropic whitelists the path exactly (`/callback`) but accepts any loopback port per RFC 8252 §7.3, while Codex requires both exact port (`1455`) and exact path (`/auth/callback`). Restored: Anthropic now uses wildcard port + `/callback`, Codex pins `http://localhost:1455/auth/callback`. Other providers (gemini-cli, antigravity, poe) were already fine. Regression guards added to `pkg/resources/testdata/anthropic_auth_test.py` and `codex_auth_test.py` freezing the callback addr/path.

## [0.46.3] - 2026-05-13
### Changed

- Skill/extension override resolver: an explicit `override:` (either `override: true` or `override: <full-id>`) no longer emits a "shadowed" warning for the displaced item — intentional overrides are silent. The killer→victim relationship is still returned via `overriddenBy` for listings/doctor. Genuinely ambiguous cases (`override-conflict`, unresolved override targets, `duplicate-name` coexistence) still warn.

### Fixed

- Anthropic 400 "thinking or redacted_thinking blocks in the latest assistant message cannot be modified" on resume of sessions containing a server-side tool block (e.g. `web_search`). Root cause: fir's stream parser flattens server-side content blocks (`server_tool_use`, `web_search_tool_result`, `code_execution_tool_result`, `web_fetch_tool_result`, `tool_invocation`, `tool_output`) into plain `text` blocks during streaming, and the `server_tool_use` invocation in particular became an **empty** text placeholder that `pruneEmptyAssistantTextBlocks` stripped end-of-stream — leaving the two signed `thinking` blocks that originally sandwiched it adjacent on disk. Anthropic's input validator rejects assistant messages with two consecutive thinking blocks (a structural rule), reporting it with the misleading "blocks cannot be modified" error string and a non-actionable cumulative-position pointer (e.g. `messages.1.content.12`). Confirmed by reproducing the failing wire 1:1 against `/v1/messages` with the user's actual signed-thinking bytes via `curl`, then bisecting to the adjacency rule. Two band-aids land in this release: the `server_tool_use` placeholder is now a non-empty `[server tool: <name>]` text block so the pruner leaves it in place; and a new `separateAdjacentThinkingBlocks` pass at wire-build time splices a synthetic text separator between any thinking blocks that would otherwise be emitted adjacent, preserving every signed block byte-for-byte. The proper structural fix — generic passthrough storage for server-side blocks so they round-trip verbatim — is tracked in `BACKLOG.md`. Regression coverage in `pkg/ai/providers/anthropic_adjacent_thinking_test.go`; existing `anthropic_thinking_invariants_test.go` updated to reflect the new wire-build invariant.

- Skill loading: every builtin `SKILL.md` now carries `override: true` in its frontmatter so that when the same file is also discovered via a project skills directory (the in-repo `.fir/skills` symlink at the builtin source tree, or a user-copied skill), the project-origin copy shadows the builtin-origin copy instead of coexisting under disambiguated `builtin__`/`project__` IDs. `LoadBuiltinSkills` deliberately drops the `Override` claim on the builtin self-load so the two copies don't both claim override and trigger an `override-conflict` diagnostic.

- `fir -c` on first invocation in a project (no prior session) now correctly stamps the user's `SessionInvocation` so a subsequent `fir -c` can restore `--mcp-config` / `--model` / `--extension` / etc. Previously `createSessionStore` reported `isResumed=true` whenever `--continue` (or a `--session <path>` to a non-existent file) was passed, even when `ContinueRecentSession` had silently fallen back to creating a fresh session — so `maybeRestoreInvocation` took the "resume" branch, found no stamped invocation, and skipped stamping. New `SessionStore.WasResumed()` is the single source of truth: it returns true only when an existing header was successfully loaded from disk. Doc on `maybeRestoreInvocation` corrected to match actual stderr-notice behaviour (drift/missing warnings only).

## [0.46.2] - 2026-05-13

### Added

- Per-message wire-summary trace at `-vv` across every provider — anthropic, openai (chat completions), openai-responses, bedrock, google (Gemini), google-vertex, and declgoogle. One `firlog.Trace` line per outgoing wire message with role, block count, and per-block-type structure: thinking-block signature lengths, tool_use / function_call names, text/reasoning lengths, Gemini parts (text/functionCall/functionResponse/thought/inlineData), OpenAI tool_calls and `reasoning_content` siblings. Single generic helper (`pkg/ai/providers/trace.go`) walks the body after JSON-marshalling it (which also handles SDK types like Bedrock's `*skipstone.ConverseStreamInput`) and looks for the message array under one of the well-known keys (`messages` / `input` / `contents`). No body bytes are ever logged — bounded cost per request; safe to leave on for whole sessions while investigating prefix-reconstruction / replay bugs.

## [0.46.0] - 2026-05-13
### Added

- Discovered extensions now carry `Origin` and `ID` fields (`<sanitized-origin>__<name>`, MCP-style) on `ExtProcConfig`, plus an `Override` field parsed from comment frontmatter. Origin maps Scope to the resource-coexistence vocabulary (`global` → `user`; `project`/`builtin`/`package` identity-mapped). Behaviour is unchanged — same-named extensions still shadow by name on discovery; the new fields exist for diagnostics and to lay groundwork for future coexistence/override support. The shared `ResolveOverrides[T Overridable]` helper used by skills now lives in `pkg/resources/overrides.go` and is reusable by any future Origin/ID-aware resource type. `resources.MakeResourceID` is the generic alias of `MakeSkillID` for non-skill callers.
### Changed

- `fir -c` / `fir -r` / `/resume` now restore the resumed session's original invocation config by default — `--mcp-config`, `--extension`/`-e`, `--no-extensions`, `--provider`, `--model`, `--models`, `--thinking`, `--system-prompt`, `--append-system-prompt`, `--tools`, `--no-tools`, `--no-mcp`, `--skill`, `--no-skills`, `--theme`, `--no-themes`, and `--disable-extension` are re-applied so the resumed session has the same tools/MCPs/extensions/model as the session it claims to continue. The user-intent config is stamped once into the session header (first jsonl line, new optional `invocation` field) at session creation and never rewritten on resume, so resume-of-resume preserves the *original* invocation. Explicit flags on the resume invocation override the persisted value per-field (list-valued flags like `-e` replace, never union — passing any `-e` means you're choosing the set yourself). `--mcp-config` is stored as a path + sha256; on resume the file is re-read and a stderr warning surfaces if the contents have changed since stamp time, or if the file has gone missing. New `--no-restore-config` flag opts out and behaves like the old `-c`. Sessions created before this change carry no `invocation` field and behave as today (no restore). Restore currently applies on the startup path (`-c` and ACP/CLI starts that open an existing session); restoring config mid-process on `/resume` / `-r` interactive selection is a planned follow-up. New `pkg/session/store.SessionInvocation` + `StampInvocation` / `GetInvocation` / `LoadInvocation` / `HashFile` helpers; CLI-side `BuildInvocation` / `ApplyInvocation` / `maybeRestoreInvocation` in `cmd/fir/invocation.go`; `Args` gained a `Seen map[string]bool` populated by `ParseArgs` so per-field "user explicitly passed it" beats "user didn't pass it" cleanly.

### Fixed

- bash tool: secondary race in the pipe-drain unblock path. The unconditional `pr.Close()` after `cmd.Process.Wait()` could win the race against the drain goroutine's first `Read` under Linux + race detector, truncating output to empty (`TestBashTool_Echo` failed in CI). Now wait for drain to finish naturally with a 50ms grace period, falling back to force-close only if a held-open descendant keeps the pipe alive past our killpg.
- bash tool: race where a backgrounded subshell (`(sleep 30; ...) &`) could keep the stdout pipe open after bash exited and `killpg(SIGKILL)` returned success, blocking `Execute` for the full child duration. After reaping bash and killpg'ing the group, we now force-close the pipe's read end to unblock the drain — bash's own output is already in the kernel buffer by the time `Wait` returns and the concurrent drain goroutine has captured it. Matches the documented contract that backgrounded jobs are killed when the foreground command exits.
### Added

- Repeatable `-v` verbosity flags driving slog levels. `-v` enables Debug, `-vv` enables Trace (a new level below Debug, slog -8). `-vvv` and beyond clamp to `-vv` with a warning log line. New `FIR_LOG_LEVEL=info|debug|trace` environment variable (numeric slog levels also accepted) — wins over `FIR_DEBUG`. New `firlog.Trace` / `firlog.TraceEnabled` / `firlog.SetLevel` / `firlog.ParseLevel` API in `pkg/log` with a custom `LevelTrace` constant; the JSON handler renders the custom level as `"TRACE"`.

### Changed

- Discovered extensions now carry `Origin` and `ID` fields (`<sanitized-origin>__<name>`, MCP-style) on `ExtProcConfig`, plus an `Override` field parsed from comment frontmatter. Origin maps Scope to the resource-coexistence vocabulary (`global` → `user`; `project`/`builtin`/`package` identity-mapped). Behaviour is unchanged — same-named extensions still shadow by name on discovery; the new fields exist for diagnostics and to lay groundwork for future coexistence/override support. The shared `ResolveOverrides[T Overridable]` helper used by skills now lives in `pkg/resources/overrides.go` and is reusable by any future Origin/ID-aware resource type. `resources.MakeResourceID` is the generic alias of `MakeSkillID` for non-skill callers.
- `-V` (and `--version`) now prints the version. The old short alias `-v` for `--version` is gone — `-v` now means verbose. When `fir -v` is invoked alone (no other args, matching the legacy version invocation pattern), a migration note is printed to stderr pointing at `-V` / `--version`. `FIR_DEBUG=1` still works as a Debug-level shortcut.
- `pkg/ai/providers/cacheguard.go` prefix-invalidation logs moved from Debug to Trace. Run with `-vv` to see them.
- MCP per-event Debug logs that fire dozens of times per turn (`typing indicator sent/failed`, auto-reply chunk/event/queue-full notices) moved from Debug to Trace.

### Removed

- `FIR_CACHE_DEBUG` environment variable. Use `-vv` (or `FIR_LOG_LEVEL=trace`) instead — cache invalidation logs are now at Trace level unconditionally.

### Changed

- `self_handoff` no longer writes `.fir/handoff-<ts>.md` to the user's cwd. The briefing is now carried in-context to the new session via a new optional `prepend_context` parameter on the `restart_session` extension RPC, which injects the briefing as a `[SYS_EXT]`-wrapped user message ahead of the (now-short) restart prompt. No filesystem artifact, no `.fir/` directory created in repos that did not opt into it. The briefing persists in the new session's jsonl log like any other message. Slimmer `handoff.py` (dropped `_default_path`, `_atomic_write`, `_verify_readable`). Wire-level: `restart_session` gains an optional `prepend_context: string`; SDK signature is `ctx.restart_session(prompt, prepend_context="")`. Tool description updated; restart prompt is now `"Continue from the handoff briefing above."`.

### Fixed

- `AgentSession.PrependContext` no longer silently drops the message when the `enableSysExtensions` setting is off. The setting now governs only how already-injected `[SYS_EXT]` blocks are *interpreted* — via the static authority hook line in the system prompt — so flipping it mid-session naturally re-interprets prior injections. Injection itself is unconditional; we never silently lose extension-supplied context. Previously self_handoff would have appeared to no-op for users who disabled SYS_EXT.

## [0.45.0] - 2026-05-13
### Removed

- **Prompt templates** — the `.fir/prompts/` and `~/.config/fir/prompts/` slash-command template feature is gone. The `--prompt-template` and `--no-prompt-templates` CLI flags, the `"prompts"` settings array, the `prompts` field in `fir.json` package manifests, `ResourceLoader.GetPrompts()`, `PromptTemplate`, `LoadPromptTemplates`, `ExpandPromptTemplate`, `SetProjectPromptTemplatePaths`, `GetPromptPaths`, and the ACP `prompts` capability listing all removed. ACP/`pkg/pkg`'s `ResolvePackageResources` signature shrinks from 4 path lists to 3. `pkg/mcp/prompts.go` (MCP server prompt support, unrelated feature) is unaffected.

### Added

- **Skill name conflicts now allowed.** Same-named skills from different origins coexist by default; each loaded skill carries an `Origin` (`builtin` / `user` / `project` / `pkg:<source>` / `path:<basename>`) and a unique `ID` of the form `<sanitized-origin>__<name>` (MCP-tool-name style — every char outside `[a-z0-9_]` in the origin becomes `_`). The agent-facing `<available_skills>` block uses bare names when unique and disambiguated IDs when not, with a one-line preamble noting the convention. To deliberately replace another same-named skill, add `override: true` (replaces all) or `override: <full-id>` (replaces one) to the skill's frontmatter. Override conflicts (multiple `override: true` for the same name) are resolved by origin precedence (user > project > path > pkg > builtin) and surface a warning. New diagnostic types: `duplicate-name` (info), `shadowed` (warning), `override-conflict` (warning); old `collision` type for skills retired. `fir skills list` gains an `ID` column and `[ambiguous]` / `[overrides …]` markers; `fir skills show` and `fir /<ref>` accept either bare name or full ID, and reject ambiguous bare names with the candidate IDs. `pkg.Manager` gains `ResolvePackageContributions()` so package-sourced skills get `pkg:<source>` origins. Documented in the `self` skill. Extensions, themes, and prompts continue to use the legacy first-wins behaviour for now and will get the same treatment in a follow-up.

- `pkg/exec` extracted to [`github.com/kfet/pinexec`](https://github.com/kfet/pinexec) v0.0.4 — now a standalone, dependency-free Go module (MIT, Go 1.21+, 100% coverage gate). The in-tree `pkg/exec/` directory is gone. `exec.ExecuteBash` → `pinexec.Execute`; `exec.BashResult` → `pinexec.Result`. Call site in `pkg/session/agentsession.go` updated. `pkg/agent/tools/{ansi,truncate}.go` (`StripAnsi`, `AppendColorEnv`, `TruncateHead`, `TruncateTail`, `TruncationOptions`, `TruncationResult`, `DefaultMaxBytes`, `DefaultMaxLines`, `GrepMaxLineLength`, `FormatSize`, `TruncateLine`) moved into pinexec — they live with the bash runner because they describe how its output is shaped. A small `pkg/agent/tools/exec_reexport.go` shim re-exports them as type aliases / vars so the dozens of existing in-fir call sites that import them from `tools` keep compiling unchanged; new code should import from pinexec directly. Temp-file prefix for the >50KB output spill changed from `fir-bash-` to `pinexec-`.

- OAuth extensions can now hand fir a pre-shortened auth URL alongside the full one. `auth/open_url` (and the Python SDK `ctx.open_url`) gained an optional `short_url` parameter; `oauth.AuthInfo` gained a matching `ShortURL` field. Modes show the short URL prominently with the full URL on a fallback line (`session.FormatAuthURLs`) and open the short one in the browser (`session.PreferredAuthURL`). All five OAuth provider extensions (gemini-cli, antigravity, codex, anthropic, poe) now pre-shorten their authorize URL via `https://tinyurl.com/fir-{gem,agr,cdx,ant,poe}` — pre-created links whose stored target is the static (non per-session) portion of the URL; per-session params (`state`, `code_challenge`, `redirect_uri`) are appended client-side and merged by the shortener. Cuts the worst-case auth URL from 624 → ~200 chars. Drift between each provider's static URL and its short-link target is caught by per-provider unit tests in `pkg/resources/testdata/*_auth_test.py`. Note: TinyURL routes Google destinations through an affiliate redirect (`redirect.viglink.com`) — functional end-to-end, an extra hop for gemini/antigravity only.

### Changed

- OAuth extensions now bind their local callback server on an OS-assigned port (`127.0.0.1:0`, RFC 8252 §7.3) with a unified `/cb` callback path, instead of each provider hardcoding a fixed port (8085 / 51121 / 1455 / 1456 / 53692) and a provider-specific path. The fixed-port fallback paths in gemini-cli, antigravity, and codex (which were dead code — they pointed at a port no listener was on) are removed; on callback-server start failure these three now raise a clear error instead of silently using a broken redirect URI. Anthropic's manual-paste fallback to `https://platform.claude.com/oauth/code/callback` and poe's manual-paste fallback are preserved. `_REDIRECT_URI` constants removed where dead. Affected files: `pkg/resources/builtin_extensions/{gemini_cli,antigravity,codex,poe,anthropic}_auth.py`.

- Adapt to pinoauth v0.2.0 breaking API: `pinoauth.Credentials` removed → fir now defines its own `ai.OAuthCredentials` (same `Access/Refresh/Expires/Extra` shape) so the toolkit stays stateless and fir-domain extras (project IDs, account IDs) live where they belong; standalone `ExchangeCode` / `Refresh` functions replaced by `pinoauth.Client{...}.Exchange` / `.Refresh` (per-provider config no longer repeated on every refresh — both `genericAuthProvider` and `pkg/ai/providers/google_vertex.go` now build one client and reuse it); `Provider` interface slimmed (lost `GetAPIKey` / `ListModels`) so `ai.OAuthProvider` is no longer an extension of `pinoauth.Provider` — it's a standalone fir interface that uses `*ai.OAuthCredentials` end-to-end, with provider implementations using `pinoauth.Token` only inside the conversion boundary; `GeneratePKCE` no longer returns an error (drop the `, err :=` and nil check). 69 call sites updated across `pkg/ai`, `pkg/auth`, `pkg/extension`, `pkg/models`, `pkg/modes/acp`, `pkg/modes/interactive`, `cmd/fir/login.go`, and all test mocks. The post_exchange hook and JSON-RPC wire shape extensions consume are unchanged.
- OAuth provider extensions now declarative — fir drives the flow, extensions only carry provider-specifics. The standard authorization-code+PKCE plumbing (PKCE generation, callback server, browser opening, token exchange, token refresh) moved out of every Python extension into Go via `pinoauth`. Extensions now register a static [`OAuthFlowSpec`](docs/extension-protocol.md#oauth-flow-spec) at init (URLs, client ID, scope, callback addr, body encoding, custom headers, optional `short_url_base` for pre-shortened authorize URLs) plus a handful of optional JSON-RPC hooks for the genuinely provider-specific bits — `auth/post_exchange` (extract account ID from JWT, preserve project ID across refresh), `auth/api_key` (override the trivial `creds.access` default), `auth/list_models`, `auth/modify_models`, and `auth/refresh` (only for non-standard refresh shapes). New SDK helpers: `fir_ext.declare_oauth_provider(...)` and `@fir_ext.auth_post_exchange(provider=...)`. Eliminates 5-7 JSON-RPC round-trips per login (one per generic step) and shrinks the auth code in each extension from ~200-300 lines to ~30-80. Converted: `anthropic-auth`, `codex-auth` (JWT chatgpt_account_id extraction), `poe-auth` (non-standard `api_key` token shape, no refresh), `antigravity-auth` and `gemini-cli-auth` (project-discovery hooks preserved). `copilot-auth` keeps its imperative `auth/login` because GitHub uses device-code, not authorization-code. New Go-side code: `pkg/extension/bridge_auth_generic.go` (`genericAuthProvider`), test in `pkg/extension/bridge_auth_generic_test.go` against a fake OAuth server. Wire-level addition to `AuthProviderSpec`: optional `flow` field carrying the static config.
- `pkg/ai/oauth` extracted to [`github.com/kfet/pinoauth`](https://github.com/kfet/pinoauth) v0.2.3 — now a standalone, stdlib-only Go module. All call sites import `pinoauth` directly; the in-tree `pkg/ai/oauth/` directory is gone. Notable shape changes adopted from the new module: `Provider.Login` and `Provider.RefreshToken` take `ctx` as their first argument (the `LoginCallbacks.Ctx` field is gone); `StartOAuthCallbackServer` → `StartCallbackServer`; the "browser callback OR manual paste, whichever wins" race in `pkg/extension/bridge_auth.go` collapses to a single `pinoauth.AwaitAuthCode` call; `pkg/auth.AuthStorage.Login` grew a `ctx` first argument; Google Vertex AI's ADC access-token refresh in `pkg/ai/providers/google_vertex.go` uses `pinoauth.Refresh` instead of an inline `http.PostForm` (error reporting improves slightly via `*pinoauth.TokenError`).
- `pkg/ai/oauth` was first refactored to be self-contained (zero fir-domain imports) before the lift-out. The `Provider` interface lost its `ModifyModels(models []*ai.Model, ...)` method and the `ModelDefaulter` interface was removed; both lived only to bridge OAuth credentials back to `ai.Model` and now live on the fir-side typed wrapper. The global `RegisterProvider` / `GetProvider` / `GetProviders` registry moved to `pkg/ai/oauthreg.go` as a typed `ai.OAuthProvider` registry. The new `ai.OAuthProvider` interface carries `ModifyModels` and `ModelDefaults` directly so `live_synthesis.go` no longer needs the old type-assertion. The unused `GetOAuthAPIKey` and `GetOAuthProviderInfoList` helpers were dropped.
- `extract-module` skill: add idiomatic-Go review pass (treat the copy-paste as the starting state; rework naming/errors/interfaces/docs/options for a standalone Go module before the first commit) and insist on a 100% coverage gate in the new module's Makefile (copy the exact recipe from skipstone/firpty rather than rolling your own).

### Fixed

- Transient network/transport errors (TCP `connection reset by peer`, `broken pipe`, `connection refused`/`timed out`, DNS `no such host`, `network is unreachable`, `TLS handshake timeout`, `i/o timeout`, `unexpected EOF`, bare trailing `EOF`, HTTP/2 stream `INTERNAL_ERROR` / `GOAWAY`, `use of closed network connection`) are now classified as retryable in `pkg/ai/ratelimit.IsRetryableError` via the new `IsTransientNetworkError`. Previously such errors fell through the provider retry loops and surfaced as `StopReasonError`, ending the turn — e.g. `read tcp 192.168.x.x:port->160.79.x.x:443: read: connection reset by peer` from Anthropic. All three providers (anthropic, google, openai/openai_responses) already route through the shared classifier and pick up the fix automatically; pre-stream resets are now retried transparently with the existing backoff, mid-stream resets still surface (replay would risk duplicated output). Also added HTTP 504 Gateway Timeout to `IsTransientServerError`.

### Removed

- The Go-side `OpenAICodexProvider` (`pkg/ai/oauth/openai_codex.go`) and its now-redundant fir-side wrapper (`pkg/ai/oauthproviders/`) have been deleted. The `openai-codex` OAuth provider is registered exclusively by the `codex-auth` Python builtin extension (`pkg/resources/builtin_extensions/codex_auth.py`), matching how the other OAuth providers (anthropic, github-copilot, gemini-cli, …) are already handled. This means `fir login openai-codex` requires extensions to be enabled (the default). The OpenAI-specific `JWTClaimPath` constant moved to `pkg/ai/providers/openai_codex_responses.go` as an unexported `codexJWTClaimPath`. The generic `ParseAuthorizationInput` helper stays in pinoauth since it's reused by the extension bridge for user-pasted auth codes.

## [0.44.0] - 2026-05-10

### Changed

- README install instructions now point at `https://raw.githubusercontent.com/kfet/fir-dist/main/install.sh` (the canonical install source on the public binary distribution repo) instead of `kfet/fir/main/install.sh`.

### Added

- Bash tool now applies a 10-second default timeout when the agent does not pass an explicit `timeout` parameter. Previously a missing timeout meant "no timeout", which let runaway commands (e.g. `strings` on a large binary) hang a session indefinitely. Agents can still override up or down by passing `timeout` explicitly. `pkg/agent/tools/bash.go` (new `DefaultBashTimeout` var) + tests in `bash_test.go`.

- MCP server lifecycle: fir now surfaces `connecting…` and `disconnected` notifications in addition to the existing `connected` event, in both interactive (TUI) and ACP modes. The MCP `Manager` exposes two new callbacks — `SetOnServerConnecting(name)` (fires once at the initial dial and once at the start of each reconnect cycle, not per retry) and `SetOnServerDisconnected(name, err)` (fires when an active session terminates unexpectedly; clean `Close`/`Reload` are silent). `SetOnServerReady` now also fires on each successful reconnect (previously initial-connect only) so every `connecting…` is followed by a matching `connected`. `pkg/session/factory.go` plumbs the new callbacks through `MCPManagerOptions` / `SetupOptions.OnMCPServerConnecting` / `OnMCPServerDisconnected`. Interactive mode adds `NotifyMCPServerConnecting` / `NotifyMCPServerDisconnected`. Tests in `pkg/mcp/client_test.go`.

### Fixed

- Builtin extensions (`demo`, `hello`, etc.) no longer fail to start with `fork/exec .../fir-builtin-extensions/<hash>/<name>.py: no such file or directory` when the temp cache directory has been partially purged (e.g. by macOS periodic temp cleanup). Extraction now writes a `.complete` sentinel file last and the cache-reuse check requires the sentinel to be present — if any file is missing the cache is wiped and re-extracted. Previously the check only verified that *some* top-level file existed, so a partial purge that left `.pyc` caches but removed the actual `.py` scripts would silently reuse a broken cache. `pkg/resources/builtin_extensions.go` + test in `builtin_extensions_test.go`.

### Changed

- `pipe` builtin extension now returns only **leaf** step outputs to the LLM. A leaf is a step whose output is not referenced by any later step via `{{prev}}`, `{{step:N}}`, or `{{step:N.field}}`. Non-leaf steps still execute and feed forward into substitutions, but their outputs are replaced in the final markdown by a one-line size marker (`## Step N: tool (intermediate, X bytes — omitted)`). Single-step pipes remain transparent passthrough. Errors that abort the pipe always surface the failing step's output regardless of leaf status. This enables large data pipelines whose intermediate blobs never enter LLM context. `pkg/resources/builtin_extensions/pipe.py` + tests in `pkg/resources/testdata/pipe_test.py`.
- `wt` skill now covers discussion/design sessions, not just autonomous task delegation. Description rewritten so the skill fires whenever the user wants the work *or* the conversation about it to happen in a separate window — including "let's discuss / design / propose this over there". Added explicit do-mode vs discuss-mode distinction with discuss as the safe default on ambiguity, and an anti-pattern note: don't draft designs inline in response to a wt-shaped cue.
### Added

- `fir skills show <name>` subcommand inspects a single skill — prints metadata (name, source, description, file path, base dir). Flags: `--full`/`-f` appends the SKILL.md body, `--path` prints only the file path for piping (e.g. `bat $(fir skills show foo --path)`). Bare-name shorthand `fir skills <name>` dispatches to `show` when `<name>` isn't a known subcommand. Unknown names suggest substring matches. Implemented in `cmd/fir/skills.go`.

## [0.43.3] - 2026-05-06

### Fixed

- `TestBridge_KeepAlive_UpdatesLastActivity` and `TestBridge_KeepAlive_ExtendsDuringSlowSideQuery` in `pkg/extension/bridge_test.go` no longer flake under `-race` / loaded CI. Both relied on a fixed `time.Sleep` to wait for a background ticker goroutine to emit at least one tick, but under the race detector the goroutine can be delayed past that single sleep window. Replaced both with bounded polling (3s deadline, 10ms intervals) that checks the same invariant deterministically. Per `AGENTS.md` testing guidance: avoid wall-clock waits in tests.

### Changed
- `extract-module` skill: add idiomatic-Go review pass — when extracting
  a package into its own repo, treat the copy-paste as the starting state
  and rework naming/errors/interfaces/docs/options for a standalone Go
  module before the first commit. Behaviour stays identical; shape and
  ergonomics get a fresh-start treatment.

### Changed
- `extract-module` skill: insist on a 100% coverage gate in the new module's
  Makefile (copy the exact recipe from skipstone/firpty rather than rolling
  your own). Plugs the loophole that produced a coverage-gate-less Makefile
  during the pinoauth extraction.
### Changed

- Model picker search now matches across all rendered fields, not just `id` and `provider`. Typing `[free` (or `FREE`) filters to the FREE-tagged models; typing `128k` filters by context window; `[openai]` filters by provider badge; `SWE:70` filters by SWE-bench score. `pkg/modes/interactive/components/model_selector.go` builds a richer haystack including the model display name, the `[FREE]` / cost / context / SWE badges, and the bracketed provider badge, then passes that to `tui.FuzzyFilter`. Test in `pkg/modes/interactive/components/model_selector_test.go`.

## [0.43.2] - 2026-05-05

### Changed

- Bedrock provider migrated from `aws-sdk-go-v2` (`bedrockruntime` + `smithy-go`) to the stdlib-only [`github.com/kfet/skipstone`](https://github.com/kfet/skipstone) client (pinned at `v0.1.0`). Drops 16 transitive `aws/*` modules + `smithy-go` (~58 MB of module cache) from fir's dependency graph. Behaviour preserved: ConverseStream API, prompt caching, tool calls, image content, reasoning/thinking blocks, stop-reason mapping, all streaming events, `AWS_BEDROCK_SKIP_AUTH=1`, `BaseURL` override. Credential resolution (env, shared profile, `credential_process`, IRSA, ECS task creds, IMDSv2, STS `AssumeRole` + `source_profile` + `mfa_serial`) is now provided by `skipstone/creds`.
- Model sort logic unified: `pkg/models/SortModels` is now the single source of truth for both ACP `session/new` model lists and the interactive TUI model selector. Previously `pkg/modes/acp/modelstate.go` and `pkg/modes/interactive/components/model_selector.go` carried separate, divergent implementations. The shared function takes an optional `currentModel` to pin (TUI uses it; ACP passes nil), groups by `OrderedProviders()` (TUI now uses canonical provider order instead of alphabetical), and uses the strict `IsFreeModel` definition (Poe + all four cost axes zero) everywhere. The ACP path previously used a looser zero-input+output check that incorrectly classified subscription/OAuth-gated zero-cost providers (github-copilot, openai-codex, opencode, …) as free and promoted them above paid API models in the dropdown.

### Fixed

- MCP reconnect warnings no longer corrupt the TUI. `pkg/mcp/client.go` previously emitted "MCP reconnect failing" / "MCP re-list tools error" / Reload errors via the `slog` package's *default* logger, whose default text handler writes to `os.Stderr` — so a flaky MCP server (victoria-metrics, grafana, …) printed raw `WARN ...` lines straight over the rendered TUI. All such call sites now route through `pkg/log` (firlog), which goes to the debug-log file or a discard handler — never stderr. Defense in depth: `pkg/log` now also calls `slog.SetDefault(...)` on init and on `Init`, so any stray `slog.*` call (ours or a dependency's) lands in our handler instead of stderr. Regression test `TestManager_ReconnectWarning_DoesNotLeakToDefaultSlog` asserts no record reaches `slog.Default()` while a reconnect loop fails past the surface threshold.

- Bedrock provider no longer crashes the request when an MCP tool reports an empty, missing, or non-object JSON Schema. The Bedrock Converse API requires `toolConfig.tools[].toolSpec.inputSchema.json` to be a JSON object and rejects anything else with `ValidationException`. `convertBedrockToolConfig` now coerces nil, empty, string-encoded, or otherwise non-object schemas to `{"type":"object","properties":{}}`, and decodes `json.RawMessage`/`[]byte`/`string` payloads (the shape MCP tools arrive in via `pkg/mcp/tool_adapter.go`) into a real map. Test in `pkg/ai/providers/bedrock_test.go`.
- Skill discovery now follows symlinks inside the skills subtree. `loadSkillsFromDirInternal` previously skipped any `os.ReadDir` entry that wasn't a regular file or directory according to lstat, so a symlinked `SKILL.md` or symlinked subdirectory was silently dropped. We now `os.Stat` symlinked entries and branch on the resolved mode, with cycle protection via a `filepath.EvalSymlinks`-keyed visited set threaded through the recursion. Tests added in `pkg/resources/skills_test.go`.
- Extension discovery (`pkg/extension/discovery.go` `scanExtDir`) had the same lstat-vs-stat issue: a symlink-to-directory ext slot was treated as a file (because `e.IsDir()` is false on a symlink) and ended up registered as a broken file extension pointing at the symlink itself rather than recursing into it. Now resolves symlinks via `os.Stat` and treats them as directories when appropriate. Test added.

## [0.43.1] - 2026-05-05

### Changed

- ACP `session/new` model list ordering refined: models are now grouped by **provider first** (using the canonical `models.KnownProviderOrder` — anthropic > openai > google > …), and only within each provider group sorted by SWE-bench Verified score descending, then free-before-paid, then ID. Previously the list was a flat capability-sorted mix that interleaved providers; the Poe chat model dropdown now keeps each provider's models contiguous, which matches operator mental model when scanning the list. `models.knownProviderOrder` is exported as `models.KnownProviderOrder` so the ACP modelstate builder can reuse the same canonical order. Test `TestSortAvailableModels` updated to cover provider grouping with unknown-provider fallback.

## [0.43.0] - 2026-05-05
### Fixed

- `--model <ext-shipped-id>` flag (e.g. `--provider google-gemini-cli --model gemini-2.5-flash`) failed with `Unknown provider` in `-p` / non-interactive modes because CLI model resolution ran before extensions had registered their providers. Resolution is now deferred until after `extension.Setup` completes and `modelRegistry.Refresh()` has picked up ext-shipped `ProviderSpec` records; the resolved model is then applied via `Session.SetModel`.
- `Registry.ResetApiProviders` was wiping extension-shipped wire-protocol Api providers (e.g. `google-gemini-cli`, `google-antigravity`) when `ModelRegistry.Refresh()` re-registered built-ins after auth-extension `ModifyModels` ran. The reset is now scoped: entries owned by extensions are preserved across both Api shapes — stand-alone wire-protocol Api specs (`builtin-ext-api:*` / `ext-api:*` source ids) and synthetic Apis allocated for hosted providers without a separate Api spec (`builtin-ext:*` / `ext:*`). Their lifecycle is owned by the contributing extension via `UnregisterApiProviders(sourceID)`; built-in and unsourced dynamic entries are still cleared and rebuilt as before. Regression test: `TestRegistry_ResetPreservesExtSources`. Without this fix, every `fir -p` run with an ext-shipped provider would fail mid-stream with `no API provider registered for api: <id>`.
- Hosted-provider extensions using the synthetic-stream dispatch path (`ProviderSpec.Api == ""`, e.g. demo's `echo` provider) registered only `Stream` on the synthetic Api's `ApiProvider` entry; `StreamSimple` was nil. The agent loop calls `StreamSimple` for every turn, so any third-party hosted-provider extension would have crashed with a nil-pointer panic on first message. The bridge now wires both — `StreamSimple` downgrades to `Stream` by passing the embedded `StreamOptions` through. Test coverage: `TestCLI_DemoEchoProvider_E2E` exercises the contract end-to-end against the demo extension's echo provider.

### Added

- `ApiSpec` wire-protocol contract — extensions can now ship the *wire-protocol Api* itself (endpoints, headers, request envelope, etc.) as data, not just hosted-provider metadata. Each `ApiSpec` carries a `kind` discriminator dispatched to an `apikind.Handler` registered in core (currently `decl-google` for the Cloud-Code-Assist Gemini family). Python SDK gains `DeclGoogleApi` / `DeclGoogleConditional` dataclasses and `register_api()`. The new `pkg/extension/apikind` subpackage is a tiny shared seam between `pkg/extension` and `pkg/ai/providers` to keep layering one-way and avoid an import cycle. See `docs/extension-protocol.md` § Wire-protocol Api specs.

- Full migration of `google-gemini-cli` and `google-antigravity` providers to extensions. The `gemini-cli-auth` and `antigravity-auth` builtin extensions now ship the entire provider — wire-protocol Api spec (`DeclGoogleApi`), `RegisteredProvider` record, and model catalogue (7 + 12 entries) — so `pkg/ai/providers/` carries no provider-specific literals for those services. `register_gemini_cli.go` and `register_antigravity.go` are deleted; `register_builtins.go` no longer registers them; the `ApiGoogleGeminiCLI`, `ProviderGoogleGeminiCLI`, `ProviderGoogleAntigravity` constants and 19 model entries are removed from `pkg/ai/types.go`, `cmd/generate-models/main.go`, and `pkg/ai/models_generated.go`. Net: zero "gemini-cli" / "antigravity" code paths in non-extension Go.

- `ProviderSpec.api` field — extension-shipped providers can opt into streaming-dispatch passthrough by setting `api` to a built-in wire protocol id (e.g. `"openai-completions"`, `"anthropic-messages"`). When set, fir reuses its in-process stream function for that wire protocol and the extension ships only metadata (display name, priority, env keys, OAuth wiring, models). Empty `api` keeps today's behaviour: fir allocates a synthetic `ext:<id>` Api and routes streams to a `@provider_stream` handler in the extension. Documented in `docs/extension-protocol.md` § Hosted Providers / Streaming dispatch modes.

- Extensions can register hosted AI providers via `InitResult.providers`. Python SDK adds `Provider`/`Model`/`EnvKeys` dataclasses, `register_provider()`, and `@provider_stream` / `@provider_list_models` / `@provider_resolve_custom_id` decorators (plus `is_cancelled()` for cooperative cancellation). fir registers a synthetic `ext:<id>` Api in its provider registry and proxies `provider/stream/start`, `provider/stream/cancel`, and `provider/listModels` over JSON-RPC; streamed events flow back as `provider.stream.event` notifications. Built-in `demo` extension now ships an `echo` provider as a worked example. See `docs/extension-protocol.md` § Hosted Providers.

### Changed

- Extension init handshake timeout default raised from **5s → 30s** to accommodate very slow hardware (e.g. Raspberry Pi Zero W, where Python interpreter startup alone can take many seconds and previously caused every extension to fail handshake). Still overridable via `FIR_EXT_TIMEOUT` (seconds). Updated `pkg/extension/capability.go`, `pkg/envvars/envvars.go`, `docs/extension-protocol.md`, and the `fir_ext` SDK module docstring.
- Strong typing across the extension wire boundary. `pkg/extension/types.go` now declares one Go struct per JSON-RPC method param/result and per event payload (e.g. `OkResult`, `SideQueryResult`, `GetSessionDataResult`, `MessageEndPayload`, `ToolExecutionEndPayload`, `SessionStartPayload`); the bridge marshals typed values instead of ad-hoc `map[string]any` literals. The Python SDK (`fir_ext`) re-exports a `TypedDict` for every wire shape (`ToolResult`, `ExecResult`, `MessageEndParams`, `ToolCallHookParams`, `ToolCallHookResult`, `CommandHookResult`, `SessionStartParams`, etc.) via `__all__`, so handlers can be annotated for IDE/type-checker support. TypedDicts are plain `dict` at runtime — existing extensions keep working unchanged; wire JSON is byte-for-byte identical. `demo.py` now uses the typed annotations as a reference example.

### Removed

### Fixed

- ACP `session/new` model list (used by Poe relay's chat-options dropdown, among others) now arrives in a stable, capability-ordered sequence instead of whatever order Go's map iteration happened to return. `BuildModelState` in `pkg/modes/acp/modelstate.go` runs `sortAvailableModels` over `ModelRegistry.GetAvailable()` before serialising, sorting by SWE-bench Verified score descending, then free-before-paid (zero input+output cost), then provider name, then model ID. Mirrors the priority order of the interactive TUI model picker so the same most-capable / cheapest models surface first wherever the list is shown. Test `TestSortAvailableModels` covers SWE-desc, free-vs-paid for same score, and ID tiebreaker stability.

- Model stats/metadata corrected in `cmd/generate-models/main.go` (`applyOverridesAndAdditions` and related tables): `claude-opus-4-7` now inherits the latest known Opus SWE-bench Verified score (80.9%, from Opus 4.5) instead of falling through to the base `claude-opus-4` pattern (67.6%); Poe-hosted `glm-5` and `glm-5.1-fw` context windows corrected from 131072 to 202752 (Z.ai's documented ~200K window, matches OpenRouter/Vercel entries); Poe-hosted `kimi-k2.5` and `kimi-k2.5-fw` context windows corrected from 128000 to 262144 (Moonshot's documented 256K window for Kimi K2.5 / K2 Thinking — Poe's own `max_output_tokens` parameter even allows 262144, confirming the lower number was a metadata bug). Implemented as entries in `poeContextOverrides` and a new `claude-opus-4-7` entry near the top of `sweModelPatterns`.
- `send_session` tool schema rejected by Gemini/Gemma providers because `deliver_as` enum contained an empty string (`["", "steer", "followUp"]`), which Google's API forbids. Renamed the default value to `"prompt"` (enum is now `["prompt", "steer", "followUp"]`); the handler maps `"prompt"` back to `""` on the wire so behaviour is unchanged.
- Anthropic Messages API 400 `messages.N.content.M: thinking or redacted_thinking blocks in the latest assistant message cannot be modified` (request id `req_011CaisANCxQkzQfGsdKwEcH`) on multi-turn extended-thinking turns. Anthropic's stream sometimes opens a `text` content block that never receives a delta — typically in interleaved-thinking turns that go straight from `thinking` to `tool_use`. Storing that empty text block put the codebase between two contradictory validators: keeping it on replay triggered the earlier 400 "messages: text content blocks must be non-empty" (`req_011CaiKVdgvopStQzBuvt3kq`); dropping it later in `convertAnthropicMessages` mutated a sibling of a signed thinking block and triggered the new 400. Fixed at the source: streaming aggregators now prune empty/whitespace-only text blocks from `output.Content` before emitting `EventDone`, so the stored assistant message and every subsequent replay are byte-stable and pass both validators. The shared helper `pruneEmptyAssistantTextBlocks` (in `pkg/ai/providers/anthropic.go`) is invoked by all four streaming aggregators — Anthropic, Bedrock, OpenAI completions, OpenAI Responses — closing the same class of bug across providers. The OpenAI completions, OpenAI Responses, and Bedrock paths were also leaking: whitespace-only `delta.Content` deltas in OpenAI completions accumulate into a whitespace-only text block; the OpenAI Responses streamer eagerly creates a `NewTextContent("")` on every `output_item.added` for type=message and leaves it empty when no `output_text.delta` arrives; Bedrock creates a text block on the first `text_delta` regardless of value, so whitespace-only deltas accumulate the same way. Regression tests cover: signed thinking + empty text sibling (`TestAnthropicStream_PrunesEmptyTextBlocksBesideThinking`), interleaved-thinking with multiple empty texts (`TestAnthropicStream_InterleavedThinking_AllEmptyTextsPruned`), redacted thinking + empty text (`TestAnthropicStream_RedactedThinking_EmptyTextPruned`), pruner idempotency (`TestPruneEmptyAssistantTextBlocks_Idempotent`), cross-provider resume with stored empty text plus gemini-thinking-downgrade preservation (`TestAnthropic_ConvertMessages_DropsStoredEmptyTextFromOtherProvider`), Bedrock whitespace-only deltas (`TestBedrock_PostStreamPruneRemovesWhitespaceText`), OpenAI Responses empty message item (`TestStreamOpenAIResponses_EmptyMessageItem`), OpenAI completions whitespace-only deltas (`TestStreamOpenAICompletions_WhitespaceOnlyTextPruned`), and compaction never summarises the latest signed-thinking turn or fragments an assistant message on split-turn cuts (`pkg/session/compaction/thinking_invariant_test.go`).

- `/schedule` extension no longer leaves a misleading "Scheduled: will continue in …" notice in the transcript with no follow-up when the timer fires. The initial response is now reworded as a clear future-tense announcement that explicitly states the notice will not change after firing, and the countdown thread emits a `[schedule_fired]` custom message in the transcript immediately before sending the user message — so it's unambiguous from the scrollback that the schedule actually ran.

### Added

- `/handoff` slash command on the `handoff` builtin extension. Lets the user explicitly trigger a self-handoff on demand (in addition to the agent invoking the `self_handoff` tool autonomously when context fills up). The command injects a user-role message instructing the agent to author a curated briefing and call `self_handoff`; any extra args after `/handoff` are passed through as focus hints.

- `pipe` builtin extension exposing one tool: `pipe(steps, label?)`. Chains multiple tool calls in a single agent turn with no intermediate LLM round-trip. Steps run sequentially; string params can reference earlier outputs via `{{prev}}`, `{{step:N}}` (0-indexed), or `{{step:N.field}}` for JSON field access. Aborts on the first error unless that step has `continue_on_error: true`. Single-step calls return the raw result (transparent passthrough); multi-step calls return a markdown block with one section per step.

### Changed

- AI providers: declarative Gemini adapter. `google_gemini_cli.go` (1012 LOC) is replaced by a generic, config-driven adapter (`pkg/ai/providers/declgoogle.go`) parameterised by `DeclGoogleConfig`. The `google-gemini-cli` and `google-antigravity` providers initially became data-only `DeclGoogleConfig` records and have since moved into their respective builtin extensions (see Added above). New `pkg/ai/providers/declcfg/` subpackage carries the substitution grammar (`${var.path}`, `${env.NAME}`, `${fn.rand_id(prefix)}`, `${fn.unix_millis()}`, `$$` escape, `"$inner"` JSON sentinel) used by the JSON-encoded ApiSpec payloads.

- Antigravity wire-protocol Api ("google-antigravity") is now actively used: model entries route through it (`api="google-antigravity"`) instead of through the gemini-cli Api as before. This activates the antigravity-specific config (system-instruction prefix, conditional `anthropic-beta: interleaved-thinking-2025-05-14` header on Claude+thinking) which was previously registered but never selected at runtime. Behaviour change: antigravity requests on Claude+reasoning models now correctly include the interleaved-thinking beta header and the antigravity system-prompt prefix; previous releases sent gemini-cli's plainer envelope.

- Cold-start failure mode for `google-gemini-cli` and `google-antigravity` providers extends to provider metadata + model catalogue (in addition to OAuth, which already had this property): if the `gemini-cli-auth` or `antigravity-auth` builtin extension fails to handshake, the corresponding provider/models won't appear in `--list-models`, the model picker, or env-key lookups until the extension is fixed. Recoverable: fir restarts the extension with exponential backoff up to 5 attempts.

- Strong typing across the extension wire boundary. `pkg/extension/types.go` now declares one Go struct per JSON-RPC method param/result and per event payload (e.g. `OkResult`, `SideQueryResult`, `GetSessionDataResult`, `MessageEndPayload`, `ToolExecutionEndPayload`, `SessionStartPayload`); the bridge marshals typed values instead of ad-hoc `map[string]any` literals. The Python SDK (`fir_ext`) re-exports a `TypedDict` for every wire shape (`ToolResult`, `ExecResult`, `MessageEndParams`, `ToolCallHookParams`, `ToolCallHookResult`, `CommandHookResult`, `SessionStartParams`, etc.) via `__all__`, so handlers can be annotated for IDE/type-checker support. TypedDicts are plain `dict` at runtime — existing extensions keep working unchanged; wire JSON is byte-for-byte identical. `demo.py` now uses the typed annotations as a reference example.

- Extension init handshake timeout default raised from **5s → 30s** to accommodate very slow hardware (e.g. Raspberry Pi Zero W, where Python interpreter startup alone can take many seconds and previously caused every extension to fail handshake). Still overridable via `FIR_EXT_TIMEOUT` (seconds). Updated `pkg/extension/capability.go`, `pkg/envvars/envvars.go`, `docs/extension-protocol.md`, and the `fir_ext` SDK module docstring.

### Fixed

- `--model <ext-shipped-id>` flag (e.g. `--provider google-gemini-cli --model gemini-2.5-flash`) failed with `Unknown provider` in `-p` / non-interactive modes because CLI model resolution ran before extensions had registered their providers. Resolution is now deferred until after `extension.Setup` completes and `modelRegistry.Refresh()` has picked up ext-shipped `ProviderSpec` records; the resolved model is then applied via `Session.SetModel`.

- `Registry.ResetApiProviders` was wiping extension-shipped wire-protocol Api providers (e.g. `google-gemini-cli`, `google-antigravity`) when `ModelRegistry.Refresh()` re-registered built-ins after auth-extension `ModifyModels` ran. The reset is now scoped: entries owned by extensions are preserved across both Api shapes — stand-alone wire-protocol Api specs (`builtin-ext-api:*` / `ext-api:*` source ids) and synthetic Apis allocated for hosted providers without a separate Api spec (`builtin-ext:*` / `ext:*`). Their lifecycle is owned by the contributing extension via `UnregisterApiProviders(sourceID)`; built-in and unsourced dynamic entries are still cleared and rebuilt as before. Regression test: `TestRegistry_ResetPreservesExtSources`. Without this fix, every `fir -p` run with an ext-shipped provider would fail mid-stream with `no API provider registered for api: <id>`.

- Hosted-provider extensions using the synthetic-stream dispatch path (`ProviderSpec.Api == ""`, e.g. demo's `echo` provider) registered only `Stream` on the synthetic Api's `ApiProvider` entry; `StreamSimple` was nil. The agent loop calls `StreamSimple` for every turn, so any third-party hosted-provider extension would have crashed with a nil-pointer panic on first message. The bridge now wires both — `StreamSimple` downgrades to `Stream` by passing the embedded `StreamOptions` through. Test coverage: `TestCLI_DemoEchoProvider_E2E` exercises the contract end-to-end against the demo extension's echo provider.

- `send_session` tool schema rejected by Gemini/Gemma providers because `deliver_as` enum contained an empty string (`["", "steer", "followUp"]`), which Google's API forbids. Renamed the default value to `"prompt"` (enum is now `["prompt", "steer", "followUp"]`); the handler maps `"prompt"` back to `""` on the wire so behaviour is unchanged.

- Anthropic Messages API 400 `messages.N.content.M: thinking or redacted_thinking blocks in the latest assistant message cannot be modified` (request id `req_011CaisANCxQkzQfGsdKwEcH`) on multi-turn extended-thinking turns. Anthropic's stream sometimes opens a `text` content block that never receives a delta — typically in interleaved-thinking turns that go straight from `thinking` to `tool_use`. Storing that empty text block put the codebase between two contradictory validators: keeping it on replay triggered the earlier 400 "messages: text content blocks must be non-empty" (`req_011CaiKVdgvopStQzBuvt3kq`); dropping it later in `convertAnthropicMessages` mutated a sibling of a signed thinking block and triggered the new 400. Fixed at the source: streaming aggregators now prune empty/whitespace-only text blocks from `output.Content` before emitting `EventDone`, so the stored assistant message and every subsequent replay are byte-stable and pass both validators. The shared helper `pruneEmptyAssistantTextBlocks` (in `pkg/ai/providers/anthropic.go`) is invoked by all four streaming aggregators — Anthropic, Bedrock, OpenAI completions, OpenAI Responses — closing the same class of bug across providers. The OpenAI completions, OpenAI Responses, and Bedrock paths were also leaking: whitespace-only `delta.Content` deltas in OpenAI completions accumulate into a whitespace-only text block; the OpenAI Responses streamer eagerly creates a `NewTextContent("")` on every `output_item.added` for type=message and leaves it empty when no `output_text.delta` arrives; Bedrock creates a text block on the first `text_delta` regardless of value, so whitespace-only deltas accumulate the same way. Regression tests cover: signed thinking + empty text sibling (`TestAnthropicStream_PrunesEmptyTextBlocksBesideThinking`), interleaved-thinking with multiple empty texts (`TestAnthropicStream_InterleavedThinking_AllEmptyTextsPruned`), redacted thinking + empty text (`TestAnthropicStream_RedactedThinking_EmptyTextPruned`), pruner idempotency (`TestPruneEmptyAssistantTextBlocks_Idempotent`), cross-provider resume with stored empty text plus gemini-thinking-downgrade preservation (`TestAnthropic_ConvertMessages_DropsStoredEmptyTextFromOtherProvider`), Bedrock whitespace-only deltas (`TestBedrock_PostStreamPruneRemovesWhitespaceText`), OpenAI Responses empty message item (`TestStreamOpenAIResponses_EmptyMessageItem`), OpenAI completions whitespace-only deltas (`TestStreamOpenAICompletions_WhitespaceOnlyTextPruned`), and compaction never summarises the latest signed-thinking turn or fragments an assistant message on split-turn cuts (`pkg/session/compaction/thinking_invariant_test.go`).

- `/schedule` extension no longer leaves a misleading "Scheduled: will continue in …" notice in the transcript with no follow-up when the timer fires. The initial response is now reworded as a clear future-tense announcement that explicitly states the notice will not change after firing, and the countdown thread emits a `[schedule_fired]` custom message in the transcript immediately before sending the user message — so it's unambiguous from the scrollback that the schedule actually ran.

## [0.42.0] - 2026-05-04

### Added

- `handoff` builtin extension exposing one strictly-typed tool: `self_handoff(content)`. Atomically validates the doc (≥200 chars after strip, ≥3 non-blank lines, ≤64 KB), writes it to `<cwd>/.fir/handoff-<timestamp>.md`, verifies the result is readable and non-empty, then triggers a session restart whose first user message points the new agent at the doc. Replaces the old `tmux send-keys "/new ..."` skill mechanism — typed JSON-RPC, no shell, no tmux dependency, hard validation before any restart fires. Validation failures return a regular tool error and the session continues. Bridge plumbing: new `restart_session` extension RPC plus `BridgeAPI.RestartSession`. `SessionBridge` calls `Agent.Abort()` synchronously to short-circuit the calling tool's result writeback, then runs `WaitForIdle` + UI clear + `NewSessionCmd` + `Prompt` on a goroutine via a mode-supplied callback (parallel to `SetStatusFn`). `InteractiveMode.SetExtensionSetup` registers the callback. Modes without a registered restart callback (ACP, headless) return a clear JSON-RPC error.

- MCP tool output handling: defensive size cap and TUI rendering. `pkg/mcp/tool_adapter.go` `convertResult` now applies `tools.TruncateTail` (DefaultMaxLines=2000 / DefaultMaxBytes=50KB) to `TextContent` and `EmbeddedResource` text returned by MCP servers. When truncation occurs the full original is spilled to a `fir-mcp-*.txt` temp file (single file per CallTool result, reused across content blocks), the truncated text gets a footer pointing the agent at the path (`[Output truncated (… lines, …). Full output written to <path> — use Read to view.]`), and the path is stashed under `Details["fullOutputPath"]` for the TUI. Image/audio/blob content unchanged. Mirrors bash's truncation behaviour so a misbehaving server can no longer blow up the LLM context. Test: `TestConvertResult_TruncatesOversizedText` (and `…_NoTruncationForSmallText`). On the TUI side, `tool_execution.go` `formatGeneric` now (a) detects `mcp__<server>__<tool>` tool names and renders a clean `mcp <server> · <tool> k="v" …` header with a compact scalar-arg summary instead of dumping the full args JSON, (b) pretty-prints JSON-shaped result text, and (c) applies the same 10-line preview cap + "ctrl+o to expand" footer used by `formatWithHint` — fixing a latent bug where any generic tool without a `DisplayHint` dumped the full body verbatim.

### Changed

- Strong typing across the extension wire boundary. `pkg/extension/types.go` now declares one Go struct per JSON-RPC method param/result and per event payload (e.g. `OkResult`, `SideQueryResult`, `GetSessionDataResult`, `MessageEndPayload`, `ToolExecutionEndPayload`, `SessionStartPayload`); the bridge marshals typed values instead of ad-hoc `map[string]any` literals. The Python SDK (`fir_ext`) re-exports a `TypedDict` for every wire shape (`ToolResult`, `ExecResult`, `MessageEndParams`, `ToolCallHookParams`, `ToolCallHookResult`, `CommandHookResult`, `SessionStartParams`, etc.) via `__all__`, so handlers can be annotated for IDE/type-checker support. TypedDicts are plain `dict` at runtime — existing extensions keep working unchanged; wire JSON is byte-for-byte identical. `demo.py` now uses the typed annotations as a reference example.

### Removed

- Builtin `self-handoff` skill — superseded by the `handoff` extension's `self_handoff` tool. The tool description carries the operational content; the doc body is left to the agent (no template).
- `fir observe --full` flag. Full untruncated formatted output (no message body or command-args truncation) is now the default and only behaviour. The previous truncating default was useless for agent consumers and only marginally helpful for humans, who can scroll. The `/observe` slash command also no longer accepts `--full`. `--json` is still available for raw JSONL output.

### Fixed

- Anthropic Messages API 400 "messages: text content blocks must be non-empty" on resumed sessions (e.g. opus-4.7 multi-turn after several "resume"/"continue" prompts; observed request id `req_011CaiKVdgvopStQzBuvt3kq`). `convertAnthropicMessages` previously preserved empty text blocks verbatim when the assistant turn carried a signed thinking block, on the theory that dropping a sibling would trigger a "thinking blocks cannot be modified" 400. Production evidence shows Anthropic's empty-text validation runs first and rejects the request. Empty/whitespace-only text blocks are now always dropped; signed/redacted thinking blocks are still replayed verbatim. Regression test `TestAnthropic_ConvertMessages_DropsEmptyTextBesideThinking` plus updated invariants matrix in `pkg/ai/providers/anthropic_thinking_invariants_test.go` (10-case block-sequence matrix, multi-turn property test, SSE-stream→replay roundtrip for `thinking` and `redacted_thinking`, tool_use input byte-stability test). The agent's partial-message `hasContent` check (`pkg/agent/agent.go`) also now counts redacted/signed thinking blocks even when their text is empty, so a redacted-only assistant turn is no longer silently dropped.
- Startup race after upgrade where the first LLM call could fail with `authentication failed for "anthropic". Credentials may have expired. Run /login anthropic to re-authenticate` even though the OAuth token was valid. Auth-provider extensions (`anthropic_auth`, etc.) register their `oauth.Provider` asynchronously during extension setup; on a fresh upgrade the embedded SDK is re-extracted and the handshake is slow enough that the agent's first turn could fire before registration. `pkg/session.AgentSession.Prompt` and `InjectMessage` now wait on the existing `ExtReady` channel before starting a turn — a single uniform "no turn before extensions are loaded" rule across all entry points. Wired through `AgentSessionOptions.ExtReady` from `CreateAgentSession`. Removes the previous ad-hoc waits at the initial-prompt path (`pkg/modes/interactive/mode.go`) and the MCP channel injection path (`pkg/session/factory.go`), which only covered specific call sites; both now rely on the central gate.
- ACP `session/set_config_option(thinking_level)` now clamps unsupported levels down the canonical ladder (max→xhigh→high→medium→low→minimal→off) to the highest level the current model supports, instead of erroring out. Matches the behaviour of `--thinking` on the CLI. The shared `agent.ClampThinkingLevel` and `agent.AvailableThinkingLevelsForModel` helpers in `pkg/agent/clamp.go` are now used by both `cmd/fir/app.go` and `pkg/modes/acp/config.go`; `pkg/session.AgentSession.GetAvailableThinkingLevels` delegates to them too.

## [0.41.0] - 2026-05-03

### Changed

- Built-in skills `fix`, `review`, `monitor`, and `e2e` collapsed into a single `project-ops` catalog skill. The catalog has a narrow trigger description and points to per-role sub-docs under `project-ops/docs/{fix,review,monitor,e2e}.md` (loaded on demand via `Read`). Cuts system-prompt surface for four mutually-exclusive, similarly-triggered loop agents. `skill-creator` now documents the catalog pattern.

- `fir observe` (no args) now lists only **live** sessions (status `running` or `idle`) by default. Ended and crashed sessions are hidden, with a one-line hint pointing at `--all`. Use `fir observe --all` to include them. The `/observe` slash command and the `observe_session` AI tool gain the same default behaviour (the tool takes a new `all` boolean parameter). `fir htop` is unchanged — it still shows every sidecar with status counters since that is its job. Rationale: a "crashed" sidecar means the fir process is gone and so are its socket and transcript writer, so the session is not observable in real time; only its post-mortem transcript can be tailed by id, which still works via `fir observe <id>`.

### Added

- `stop_session` AI tool in the `observe` extension — terminate a sibling fir session by id_prefix or cwd. Sends SIGTERM to the target's host process by default (graceful: fir flushes the transcript and runs session_end handlers); `force=true` sends SIGKILL. Resolves the target the same way as `send_session`. Sidecar gains a `host_pid` field (the fir process — distinct from `pid`, which is the observe extension subprocess); the list view (`fir observe`, `/observe`, `observe_session`) shows it as a `PID` column.

- `wt` skill promoted to a built-in skill — ships with fir by default (added `builtin: true` to its frontmatter and to the builtin-skills test expectation).

- Sync of upstream pi-mono v0.70.2 → v0.72.1.
  - New provider identifiers and env-key mappings: `moonshotai`, `moonshotai-cn` (`MOONSHOT_API_KEY`), `cloudflare-workers-ai`, `cloudflare-ai-gateway` (`CLOUDFLARE_API_KEY`), `xiaomi` (`XIAOMI_API_KEY`). Default model IDs for each added to the model resolver. Generator now ships 62 catalog entries for the five providers (cloudflare-workers-ai 8, cloudflare-ai-gateway 35, xiaomi 5, moonshotai 7, moonshotai-cn 7).
  - `AssistantMessage.ResponseModel` field — set when a provider chunk's `model` differs from the requested model (e.g. OpenRouter `auto` → concrete provider id). Wired through `pkg/ai/providers/openai.go`.
  - `AgentLoopConfig.ShouldStopAfterTurn` callback — request a graceful stop after the current turn fully completes, before steering/follow-up polling and before the next LLM call. Includes new `ShouldStopAfterTurnContext` struct.
  - `Transport "websocket-cached"` constant + Codex `previous_response_id` cached-WebSocket continuation in `pkg/ai/providers/codex_websocket.go`. Cached connections track `(lastBodyJSONNoInput, lastInput, lastResponseId)`. Follow-up requests are rewritten to send only the new input items + `previous_response_id`: the helper finds the prefix matching the prior input, skips any contiguous run of assistant-output items (`message[role=assistant]`, `reasoning`, `function_call`) since the server replays them, and sends the rest. New helpers `computeWSContinuationDelta`, `isAssistantOutputItem`, `responseInputsEqual`, `requestBodyJSONWithoutInput`. Test added.
  - Cloudflare AI Gateway client wiring: `pkg/ai/providers/cloudflare.go` resolves `{CLOUDFLARE_ACCOUNT_ID}`/`{CLOUDFLARE_GATEWAY_ID}` placeholders and rewrites Authorization → `cf-aig-authorization`. Integrated into `anthropic.go`, `openai.go`, `openai_responses.go`.
  - Xiaomi MiMo-style length-stop overflow detection in `pkg/ai/overflow` (stopReason "length" + output 0 + input filling the context window).
  - `gpt-5.5` recognised as an xhigh-thinking model.
  - Mistral `mistral-medium-3.5` model added to the catalog override list.
  - Azure OpenAI Responses URL normalisation: `normalizeAzureBaseURL` auto-appends `/openai/v1` for bare `*.openai.azure.com` / `*.cognitiveservices.azure.com` hosts.
  - DeepSeek-style `prompt_cache_hit_tokens` fallback for cache-hit token counting in `pkg/ai/providers/openai.go`.
  - Anthropic truncated-stream guard (`pkg/ai/providers/anthropic.go`): tracks `message_start`/`message_stop`; if the SSE channel closes after `message_start` without a matching `message_stop`, the stream is reported as an error instead of a successful (truncated) response.

### Changed

- Default agent transport is now `auto` instead of `sse` (matches upstream pi-mono v0.71.1).
- Bedrock model detection (Anthropic Claude, adaptive thinking, prompt caching) now also matches against `model.Name`, supporting AWS application inference profiles whose ARNs don't contain the model name.
- OpenAI Codex Responses default `text.verbosity` is now `"low"` (was `"medium"`).
- OpenAI Completions compat detection now recognises Moonshot AI (`moonshotai`/`moonshotai-cn`/`api.moonshot.*`) and Cloudflare Workers AI / AI Gateway: Moonshot and Cloudflare AI Gateway disable strict mode and `reasoning_effort` and use `max_tokens`; Cloudflare disables long cache retention.
- `acquireWebSocket` now returns the cached entry alongside the connection so callers can read/write per-connection continuation state.

## [0.40.0] - 2026-05-02

### Removed

- `full_text` parameter on the `observe_session` AI tool. The tool now always returns the full untruncated transcript snapshot — the previous default truncated long messages, which was useless for an agent consuming the output. The CLI `fir observe --full` flag is unchanged. Schema, handler, and tests updated.

- `quietStartup` setting. The flag was dead — fir no longer prints a startup banner, so nothing was reading the value. Removed the `Settings.QuietStartup` field and merge, the `/settings` "Quiet startup" entry / callback / case, the `SettingsConfig.QuietStartup` field, the test getter, and the mention in the `self` skill doc.

- `editorPaddingX` setting and the matching `/settings` "Editor padding" item. The setting was dead-wired: the production getter, settings-selector callback, and `Editor.SetPaddingX` were never connected, so changing it had no effect. Removed the field from `Settings`, the selector entry/callback, the `Editor.PaddingX` option / internal field / `GetPaddingX` / `SetPaddingX`, the render-time padding logic, and the mention in the `self` skill doc.
### Added

- MCP auto-reconnect with on-demand kick. Each MCP server now has a per-entry reconnect loop that transparently re-establishes the session when it drops (server-side timeout, dropped TCP, transient network failure). Tool calls arriving during the disconnect window block (bounded by ctx) on the loop's `ready` channel and proceed once a fresh session is installed; `CallTool` also sends a non-blocking kick so an on-demand call short-circuits any backoff sleep. Backoff is exponential (1s → 60s cap, ±20% jitter); errors surface in `Status()` only after 3 consecutive dial failures so transient blips don't churn the UI. `onToolsChanged` re-fires after every successful reconnect, fulfilling the contract that the aggregate tool list stays accurate. Reconnect goroutines are tracked by a WaitGroup so `Close()` returns cleanly with no leaks. `AdaptTool` now resolves the active session per-call via a `SessionGetter` so individual tool calls survive a transparent reconnect mid-turn instead of failing on a stale captured session. Covered by unit tests (in-memory transport, deterministic) and a wire-level integration test using `httptest.NewServer` + `sdk.StreamableHTTPHandler` that force-closes the server-side session and asserts auto-recovery over real HTTP/SSE.

### Changed

- The `pty` subcommand and PTY multiplexer are now provided by the standalone [`firpty`](https://github.com/kfet/firpty) module (extracted from `pkg/ptydriver/`). `fir` re-exposes `fir pty …` as a thin shim that imports `github.com/kfet/firpty`, so all existing skills and shell helpers keep working unchanged. The new module has 100% unit-test coverage with thin wrappers over `creack/pty` and `os/exec` excluded via `.covignore`.

### Fixed

- Update notification on dev builds: `fir 0.39.0-dev+sha` builds no longer get told "fir v0.39.0 available" because a dev build off the v0.39.0 tag is by construction *ahead* of that release. `update.IsNewer` now treats a `-dev` prerelease on the running binary as already past its core version, so the notice only fires when a strictly higher core release lands. Other prereleases (`-rc`, `-beta`) keep their standard semver semantics.

- MCP streamable HTTP transport: a clean session shutdown no longer surfaces as a user-visible disconnect error. The transport sends a `DELETE /mcp` to terminate the session in `Close()`; some servers (e.g. grafana MCP) close the TCP connection without sending an HTTP response, so the DELETE returns `Delete "URL": EOF`. `pkg/mcp` now treats EOF / `io.ErrUnexpectedEOF` / `context.Canceled` errors with `Op="Delete"` as benign in the post-startup disconnect goroutine — Status() shows `disconnected` instead of `error: disconnected: Delete "...": EOF`. Real mid-session failures (Op `Get`/`Post` or non-url errors) still surface unchanged.

- Interactive TUI: tool-result background colour stayed in the "pending" tone when `Ctrl+O` (toggle tool-output expansion) was active. `onToolExecEnd` was passing `m.toolOutputExpanded` as the `isPartial` argument to `UpdateResult`, conflating expansion state with completion state. Pass `false` (the tool has finished) and rely on the existing `SetExpanded` call in `onToolExecStart` for expansion. No verbosity change — output truncation thresholds are unchanged.

## [0.39.0] - 2026-05-01

### Added

- Slash-skill CLI invocation: `fir /<skill-name> <task...>` rewrites into an initial agent message that points at the named skill's `SKILL.md` and supplies the rest of the positional arguments as the task body. Composes with all other flags (`-p`, `--model`, etc.). Skill names are resolved via the usual loader (project + user + builtin); typos fail fast with the available list. Bash and zsh completion are extended so `fir /<TAB>` enumerates installed skills dynamically (cached per shell invocation, sourced from `fir skills list`).
- New `wt` builtin skill: delegate a task to a fresh fir agent in a new tmux window on its own git worktree. Replaces the old `.fir/prompts/wt.md` slash-prompt with a discoverable, descriptioned skill that the agent picks up automatically when the user asks to "kick off" / "spin up" / "delegate" a task.
- New `caveman` builtin skill: ultra-compressed caveman-speech mode that cuts token usage ~75% while keeping technical accuracy. Extracted from `AGENTS.md` so it's only loaded when the user asks for it (e.g. "caveman mode") instead of bloating every session's system prompt.
- Compaction rework Phase 2 (see `docs/review-compact-flow/COMPACTION_REWORK.md`):
  - **#4** `SerializeConversation` now stubs old/large tool results in **summarizer input** as `[entry <id> tool=<name> bytes=<n> head="..." tail="..."]` — pointer-stub references back to the session log. Live LLM context is unchanged so prompt-cache prefixes remain valid. Default threshold: 4 KiB; 128 head + 128 tail. Entry IDs are plumbed through `CompactionPreparation.EntryIDsToSummarize` / `TurnPrefixEntryIDs`.
  - **#8** File-op extraction now tracks `bash` tool redirects (`>`, `>>`) and `tee` targets, plus `multi_edit` / `MultiEdit` as edit ops. `/dev/null`, `/dev/std{out,err}`, and fd-dup tokens (`>&2`) are skipped. (`sed -i` extraction is documented as TODO — needs a real tokeniser.)
  - **#11** Summary format gains a `## Working Set` section: per-file one-line status (role, recent change, pending work). Carries forward across compactions via the update prompt.
  - **#12** New deterministic **`## Facts (verbatim)`** block appended to every summary: bash command lines and error/exit-code/build-failure lines extracted verbatim from the summarised history (and split-turn prefix). Capped at 20 each, deduped, in original order. Survives any LLM paraphrasing.
- Compaction rework Phase 1 (see `docs/review-compact-flow/COMPACTION_REWORK.md`):
  - **#3** File-op tracking now records the source session-store entry ID for each path; `<modified-files>` and `<read-files>` render `path (entry <id>)` so summaries become navigable back-references rather than orphaned filenames. Carried-forward paths from prior compactions render without IDs.
  - **#5** Summarization prompts now explain that older/large tool outputs may appear as `[entry <id> tool=<name> ...]` stubs (Phase 2 lands the actual stubbing) — the model is told to treat them as references and to recover content by re-running the command or re-`read`ing the file rather than guessing. The same hint is also attached to the post-compaction synthetic message (in `CompactionSummarySuffix`) so the *continuing* agent — not just the summarizer — knows how to interpret `(entry <id>)` file refs and `[entry <id> ...]` stubs in the summary it just received.
  - **#6** `[Assistant thinking]` blocks are no longer serialized into summarizer input — they bloated the prompt, biased the summary toward the agent's prior CoT, and leaked reasoning across compactions.
  - **#7** Auto-compaction triggers at **70%** fill ratio (was 90% AND-with-reserve). Models degrade well before the stated window is full; trigger early.
  - **#9** Update prompt now bounds the "Done" list to the most recent ~20 items, rolling older items into a single "Earlier (summarized)" bullet so multi-compaction sessions don't grow unbounded changelogs.
  - **#10** `/compact <instructions>` is now promoted to a `<user-focus>` section above the format spec (was a trailing footer the model under-weighted).
  - **#13** TUI re-renders during compaction streaming are throttled to ~20 Hz; per-token deltas no longer swamp the render loop.
- Compaction rework Phase 0 (see `docs/review-compact-flow/COMPACTION_REWORK.md`): moved `pkg/compaction` under `pkg/session/compaction` (compaction is a session operation), split the 850-line `compaction.go` into `compaction.go` / `cutpoint.go` / `prompts.go` / `tokens.go`. Introduced a neutral `session.Artifact` type (with `EntryID`, `Kind`, `Message`, `ToolName`, `Bytes`) plus `(*AgentSession).CompactionArtifacts()` and `(*AgentSession).ApplyCompaction()` so the compaction runner no longer reaches into `SessionStore.AppendCompaction` / `Agent.ReplaceMessages` directly. Removed the unused `compaction.SessionEntry` placeholder. No behaviour change.
- `# explicit: true` extension frontmatter flag: extensions marked explicit are **discovered** (so `fir -e <name>` and listings find them) but **not auto-loaded** — they only run when the user names them in the allowlist. Replaces the dropped `# demo: true` flag with a semantically clean opt-in marker. The shipped example/fixture extensions `demo.py` and `hello.py` are now annotated with it: they're loaded by the builtin extension loader so `fir -e demo` works, but stay dormant by default.
- Versioned Homebrew formulas: each release publishes `fir@MAJOR.MINOR` to the `kfet/homebrew-fir` tap alongside the rolling `fir`, letting users pin or roll back with `brew install kfet/fir/fir@0.29`. A `tap-prune` workflow keeps the 10 most-recent minor channels and removes older ones automatically after each release. Pinned and rolling formulas both ship a `bin/fir`; switching between them is `brew unlink` / `brew link --overwrite` (the requested clobber UX).
- New `pebble-emu` builtin skill: AI-friendly recipe for the Rebble/Core-Devices `pebble-tool` v5 emulator. Documents the build → install → screenshot loop (`pebble screenshot --no-open` pulls a live PNG over the pebble-protocol socket — the agent's eye), the `--vnc` flag (QEMU `-vnc :1` on port 5901 + websockify noVNC on 6080), input/sensor injection (`emu-tap`, `emu-accel`, `emu-battery`, `emu-bt-connection`, `emu-compass`, `emu-app-config`, `emu-control`), all six platforms (aplite/basalt/chalk/diorite/emery/flint), and cleanup (`pebble kill`, `pebble wipe`).
- Extensions can now register top-level CLI verbs via `cli_verbs:` in their comment frontmatter. `fir <verb> [args...]` spawns the extension cold (no session, no Manager), performs the standard init handshake, and dispatches via a `cli_invoke` JSON-RPC request. The extension drives fir's real TTY through `host.println()` / `host.eprintln()` / `host.readline()`; Ctrl-C/Ctrl-\ are forwarded as `cli_signal` notifications. Reserved built-in subcommands cannot be shadowed; verb collisions between two extensions surface as a startup error. Python SDK adds `@fir_ext.cli_verb(name)` and `@fir_ext.on_cli_signal`. See `docs/design/extension-cli-verbs.md`.
- `/observe` and `/send` slash commands plus `observe_session` and `send_session` AI tools, all served by the builtin `observe` extension. The slash commands and tools take **snapshots** of another session's transcript / inject single messages — they do not live-tail (use `fir observe` from another terminal for that). Lets one fir agent inspect or steer a sibling session as part of its turn.
- `observe.py` now meters live session activity in the sidecar: provider/model, token usage (input/output/cache_read/cache_write/total), USD cost (per-category + total), and per-event activity counters (turns, messages, assistant_messages, tool_calls, tool_errors, last_event timestamp). Sidecar schema bumped to 2; older clients see the original keys plus the new ones additively. Hooks into the existing `message_end` extension event, which now carries `{role, provider?, model?, stop_reason?, response_id?, usage?}` for assistant messages — see `docs/extension-protocol.md`.
- New `fir htop` CLI verb (served by the builtin `observe` extension): a top/htop-style live monitor for fir sessions. Reuses the same sidecar discovery as `fir observe` and surfaces the new metering as MODEL · TOK (total tokens) · $ (cost) · TOOLS (calls/errors) columns alongside ID/NAME/CWD/STATUS/AGE/ACT. Auto-refreshes every `--interval <dur>` (default 1s; min 100ms). Input is line-based per the cli-verbs protocol — `q<Enter>` or Ctrl-C to quit, `<Enter>` to force a refresh. Falls back to a one-shot list when stdout is not a TTY.

### Changed

- `AGENTS.md` reorganised: worktree convention (previously in the demoted `work` skill) and advisor-escalation guidance are now first-class sections, and the standing Python-3.9 / "you own this codebase" rules are tightened. Caveman mode moved out into its own skill.
- `shepherd` skill no longer references the removed `work` skill — it points at the worktree convention in `AGENTS.md` instead.
- `notify` builtin extension now uses the tmux session id (`$TMUX`) as the OSC 99 notification identifier when running inside tmux. Kitty coalesces same-id notifications, so multiple background fir agents in one tmux session collapse into a single updating banner instead of stacking. Outside tmux, falls back to the previous fixed id. OSC 777 terminals (Ghostty, iTerm2, WezTerm) are unaffected — that protocol has no id field.
- `fir observe` and `fir send` are now CLI verbs of the builtin `observe` extension instead of Go subcommands. Behaviour is identical (sidecar discovery, formatter, `--json` / `--full` / `--interact`, sigil parsing, `--cwd`, NDJSON wire to the per-session socket); the implementation moved from `cmd/fir/observe.go` + `cmd/fir/send.go` (~880 LoC of Go) into `pkg/resources/builtin_extensions/observe.py`. First real users of the extension-CLI-verbs mechanism.

### Removed

- `work` builtin skill and `.fir/prompts/wt.md` slash-prompt — content folded into `AGENTS.md` (worktree convention) and the new `wt` skill (delegated-agent recipe) respectively.
- `# demo: true` extension frontmatter flag and its `Demo` gating in the manager. The flag's only effective use was skipping demo extensions in real sessions, but the only files marked with it (`demo.py`, `hello.py`) are also missing `# builtin: true` (the real load gate) and were already not loaded at runtime — so the gate never fired in practice. Both files remain as test fixtures in `pkg/resources/builtin_extensions/` for direct-path loading by tests.

### Fixed

- `fir htop` no longer leaves the shell cursor hidden after exit. Empirical capture (tmux 3.6a) showed tmux composites alt-screen toggles internally and never forwards `?1049l` from the verb's exit to the outer terminal — its own follow-up redraw frame ends in `?25l` from a stale alt-screen state, which sticks. The fix sidesteps the entire DECTCEM dance: the verb no longer hides the cursor (`?25l`) on entry, so there is nothing to restore on exit. Cursor blinks briefly between frames during the 1s redraw — acceptable for a batch-mode monitor; permanently-hidden cursor afterwards is not. SIGQUIT (Ctrl-\) during `htop` now also runs the cleanup path instead of `os._exit(0)`-ing past the `finally` block. Supersedes the earlier 0.38.0 attempt that re-emitted `?25h` after `?1049l` — that fix worked on plain ghostty/iTerm but not under tmux, which composites alt-screen toggles internally and dedupes the trailing `?25h`.
- `observe` builtin extension daemon no longer pegs a CPU on long-running sessions. `_accept_loop` now does a plain blocking `accept()` and relies on `on_session_shutdown` closing the listening socket (which raises `OSError` and exits the loop) — the previous 0.5s `settimeout` poll was inherited by accepted sockets on POSIX, so `_handle_conn`'s `for line in f` over `conn.makefile()` could surface `socket.timeout` mid-read instead of blocking. The transcript tail loop in `fir observe` also yields 10ms when `readline()` returns a partial line (no trailing `\n`), preventing a writer that appends bytes without newlines from busy-spinning.

## [0.38.0] - 2026-04-29

### Added

- ACP `authenticate` RPC now supports a non-blocking interactive OAuth flow via `_meta.auth.interactive`. Two-call protocol: call 1 starts the login and returns the auth URL plus an opaque pending-id; call 2 submits the pasted redirect URL to complete. Reuses the existing `oauth.LoginCallbacks` plumbing (same flow as the TUI's `fir login`). Lets ACP clients without an attached browser (e.g. `poe-acp-relay`) drive OAuth by surfacing the URL to the end user and feeding the redirect back. Legacy clients that don't set the meta flag use the existing blocking `OpenBrowser` path unchanged. Multiple concurrent logins per provider are supported via the per-flow id.
- New `tmux-observer` builtin skill: instructions for attaching a tmux window to an already-running fir session and driving it via `tmux send-keys`. Pure markdown — three tmux primitives (`new-window`, `capture-pane`, `send-keys`) plus `fir observe <id> --interact --full`. No script, no orchestration logic — the parent agent decides layout and window strategy.

### Fixed

- Poe bots that route to Google Gemini/Gemma upstream (e.g. `poe/gemma-4-31b`) no longer fail with a 400 `Unknown name "additional_properties"` error. Tool parameter schemas now have `additionalProperties` stripped recursively when targeting Poe — Google's API rejects the field even though OpenAI accepts it.
- `fir --model poe/<unknown-bot>` now fails fast with a clear "Model not found for provider \"poe\". Use --list-models …" error instead of falling back to a custom model id and producing an opaque upstream 500. Poe's full bot catalogue lives in our model list, so a missing id is always a typo.
- `bash` tool no longer hangs when a command backgrounds a process that inherits the stdout pipe (e.g. `(sleep 30; echo done) &`). After the foreground bash process exits we now `killpg(-pgid, SIGKILL)` to reap any orphaned background children still holding the pipe, so the tool returns immediately. Well-behaved daemons that `setsid` (tmux server, sshd, etc.) escape the process group and are unaffected.
- `fir observe --interact` now sends each non-empty line on the first Enter, matching `fir send` and every other line-oriented CLI tool. Previously it accumulated lines and only flushed on a blank line (second Enter), which broke `tmux send-keys "msg" Enter` driving and confused human users. Sigils (`!` steer, `+` followUp, `\` escape) are still parsed via the shared `sendMsg`.

### Changed

- Demoted `review` from built-in skills. Still available via `fir skills install review` or by checking out the source.
- `/skills` listing now classifies skills as `builtin`, `user`, `project`, `package`, or `path` based on file location, instead of labelling everything from `SkillPaths` as `path`. Makes it obvious whether a skill came from `~/.fir/skills`, `<cwd>/.fir/skills`, an installed package, or an explicit `--skill` path.

## [0.37.0] - 2026-04-29

### Changed

- Built-in skill set re-evaluated. Promoted to built-in: `self-handoff`, `rebase-on-main`, `merge-to-main`, `poe-usage`. Demoted (no longer built-in): `work`, `fix`, `loop`, `monitor` — these were too opinionated or niche to ship by default. Merged `skill-updater` into `skill-creator` (the review checklist now lives in the creator skill; updater is removed).

### Added

- Bedrock ARN model support: when `CLAUDE_CODE_USE_BEDROCK=1` and `ANTHROPIC_MODEL` is set, fir routes through `amazon-bedrock` and passes `ANTHROPIC_MODEL` to Bedrock as the model id. Accepts both regular Bedrock model ids and full ARNs (e.g. `arn:aws:bedrock:us-east-1:123:application-inference-profile/abc`). ARN-form ids are passed through to `ConverseStream` verbatim — no "model not found" warning. Explicit `--model`/`--provider` CLI flags still take precedence.
- Shell completion for bash and zsh, shipped in `cmd/fir/completions/` and embedded into the binary. New subcommand `fir completion <bash|zsh>` prints the script. Static completion covers every flag and subcommand; dynamic completion shells out to the binary itself (`fir --list-models`, `fir extensions list`, `fir skills list`, `fir sessions list`, `fir packages list`) so providers, models, extensions, skills, sessions, and installed packages all complete live. Homebrew (via `generate_completions_from_executable` in the goreleaser brews block) and `install.sh` (per-user `~/.local/share/{bash-completion,zsh}/`) drop the files automatically; `make install` runs the new `install-completions` target. Build-time test `cmd/fir/completion_test.go` parses `args.go` and `subcommands.go` for every flag/short-flag/subcommand and fails CI if any are missing from either completion script — and additionally runs `bash -n` / `zsh -fn` over the embedded scripts so a typo in the static files fails the build, not the user's shell.
- `--list-models` and `--list-available-models` now display each model's context window size (e.g. `128k`, `1M`) and color-code entries by cost tier: cyan for free/unknown, green for cheap (input < $0.50/M tokens), yellow for expensive (input > $3/M tokens), default for mid-range.
- Interactive `/models` selector popup: new `[ctx]` column shows each model's context window (`128k`, `1M`, `200k`, ...) aligned across rows; model IDs are now color-coded by input-cost tier (green for cheap < $0.50/M, yellow for expensive > $3/M, default for mid-range) — previously only free Poe bots were highlighted. The selected row is now highlighted with a full-width background bar across all columns, not just the arrow + ID.
- New `fir observe` CLI command (`cmd/fir/observe.go`): `fir observe` (no args) lists live sessions across all running fir processes, reading sidecars from `$XDG_STATE_HOME/fir/agents/`, with kill-0 liveness check (dead pid + status running ⇒ crashed), sorted newest-first. `fir observe <id-prefix>` tails-and-formats the matching session's JSONL transcript (prefix-match against session id / name / cwd-basename, Git-style ambiguity error, 100ms stat-poll tail loop, exits cleanly when sidecar status flips to ended). `--json` outputs raw JSONL with no truncation (best for agent consumers). `--full` outputs formatted prose with no truncation (agent-readable). Default formatted output truncates message content (200 runes) and command args (60 runes) for human readability. `--cwd <path>` / `--cwd .` resolves session by working directory. `--interact` starts the `fir send` input loop concurrently with the tail for single-pane use. ANSI colour on TTY, `NO_COLOR` respected. Test coverage: 33 unit tests in `cmd/fir/observe_test.go` (sidecar reader, resolver, formatter, age formatting, rune-aware truncation) + 11 e2e tests in `tests/e2e/observe_test.go`.
- New `fir send` CLI command (`cmd/fir/send.go`): interactive stdin → session input socket. **Enter submits each non-empty line as a message** (matches every other line-oriented CLI tool — no blank-line accumulator). First-line sigils set `deliver_as` per-message: `!message` → steer (interrupt current turn), `+message` → followUp (queue for after current turn), `\!` / `\+` to escape. `--steer` / `--follow` flags set the default `deliver_as` for all messages. `--cwd .` resolves by directory. Greeting on TTY connect. SIGQUIT (Ctrl-\\) for clean detach. Also works as a stdin filter (`echo "msg" | fir send <id>`). Test coverage: 13 unit tests in `cmd/fir/send_test.go` (all sigil combinations, default override, conflict between `--steer` + `--follow`, empty-content skip, arg parsing) + 5 e2e tests covering the full socket round-trip.
- `observe` builtin extension (`pkg/resources/builtin_extensions/observe.py`): per-session sidecar writer + Unix-socket listener that powers `fir observe` and `fir send`. On `session_start` writes a JSON sidecar at `$XDG_STATE_HOME/fir/agents/<session-id>.json` carrying `{schema:1, session_id, pid, socket_path, store_path, cwd, started_at, status, session_name}` for discovery (atomic write via `tmp` + `rename`; persists past `session_shutdown` for post-mortem reads with `status=ended`). Binds a Unix socket at `<runtime-dir>/fir/observe/<session-id-prefix>.sock` (mode 0600; runtime-dir resolves `FIR_OBSERVE_DIR → XDG_RUNTIME_DIR → TMPDIR → ~/.fir-tmp`; 16-char session-id prefix to fit macOS's 104-byte sun_path cap) accepting NDJSON `{deliver_as, content}` lines that get forwarded as `send_user_message` calls. Defensive `_is_safe_session_id()` rejects path-traversal characters in session ids. Status transitions tracked: `running` (default) → `idle` (agent_end) → `running` (agent_start) → `ended` (session_shutdown). 17 unit tests in `pkg/resources/testdata/observe_test.py`.
- Subcommand registry (`cmd/fir/subcommands.go`): single source of truth for both subcommand dispatch (in `app.go`) and `--help` rendering (in `args.go`). Adding a new top-level `fir <verb>` is a single struct literal — no more diverging dispatch and help text. Existing subcommands (update, skills, extensions, install, uninstall, packages, pty, sessions, observe, send, login, completion) all moved to the registry; `pty` is dispatch-only (omitted from help as an internal helper). The completion build-time test scans `subcommands.go` for the `Name:` fields and fails CI if any subcommand is missing from the bash/zsh completion scripts.
- Extension protocol: three new `EXTENSION → FIR` bridge methods. `get_session_file` returns the absolute path to the session's JSONL transcript on disk (the foundation of `fir observe`: the observation extension announces this path so external readers can `tail -F` directly without further IPC into fir). `get_session_name` returns the session's display name. `get_session_id` returns the unique session id (also delivered in `session_start` event params under the `session_id` key — the bridge method allows retrieval at any point during the session lifetime). All three return empty string for unset / in-memory / non-persisted values. Wired through `pkg/extension/{api.go,bridge.go,session_bridge.go,auth_setup.go,manager.go}`, exposed via the Python SDK as `Context.get_session_file()` / `Context.get_session_name()` / `Context.get_session_id()`, documented in `docs/extension-protocol.md` (event reference + bridge method reference) and the `fir_ext.py` docstring table, exercised by the canonical `demo.py` (with matching `demo_ext_test.py` assertions).
- Design docs: session observability (`docs/design/observe.md`) — `fir observe <session-id>` tails the per-session JSONL transcript across all fir modes (interactive/ACP/print), with the observation extension providing discovery sidecars and input sockets. PTY sub-process attach (`docs/design/pty-attach.md`) — lower-priority `fir pty attach <target>` design with bounded scrollback for ptydriver-managed sessions. Extension CLI verbs stub (`docs/design/extension-cli-verbs.md`) — future-anchor for letting extensions register top-level `fir <verb>` commands via frontmatter; deferred until ≥3 unrelated motivating cases.

### Fixed

- `/reload` now reconnects MCP servers that have disconnected or errored even when their config is unchanged. Previously `Manager.Reload` only restarted servers whose config differed, so a dead-but-still-configured MCP server (e.g. a local HTTP server that went away on `connect: connection refused`) could not be recovered without restarting fir. Reload now also retries any unchanged-config server whose session is nil or whose last error is set, and clears `e.err` on successful (re)connect. Regression test in `pkg/mcp/reload_test.go::TestManager_Reload_ReconnectsDisconnected`.
- `fir completion <bash|zsh>` no longer drops into interactive mode. The dedicated dispatch branch in `cmd/fir/app.go::run()` was removed when subcommands were migrated to the `subcommands.go` registry, but `dispatchSubcommand` was never wired in — so `completion` (and any other registry-only entry) fell through to TUI startup. `run()` now calls `dispatchSubcommand(os.Args[1])` before normal arg parsing, collapsing the eleven hand-written `if os.Args[1] == "..."` branches into a single registry lookup. Matches the "single source of truth" intent the registry was introduced for.
- `/advise` command now prints the advisor response to the scrollable conversation area instead of the transient status bar, so long multi-line answers are fully visible and persistent. Added `print_response` field to `CommandResult`; when true, interactive mode routes the message to `showMessage` (conversation area) rather than `showStatus` (status bar).
- Anthropic provider no longer drops or downgrades thinking blocks when replaying conversation history, which caused `400 thinking or redacted_thinking blocks in the latest assistant message cannot be modified` errors on multi-turn sessions with extended thinking enabled. Two root causes fixed:
  1. `convertAnthropicMessages`: a thinking block with a non-empty `ThinkingSignature` but empty `Thinking` text was silently dropped by the empty-text guard. Reordered checks so any block with a valid signature is always forwarded verbatim.
  2. `TransformMessages`: when model IDs didn't match exactly (e.g. alias `claude-opus-4-7` vs dated `claude-opus-4-7-20250514`), thinking blocks with signatures were converted to plain text, stripping the signature. A new `isSameProvider` check (same `Provider` + `Api`) now preserves all signed thinking blocks — including `redacted_thinking` — verbatim across model-ID variations within the same provider.
- `pkg/session/store.SetSessionFile` now holds the write mutex for its entire duration. Concurrent `GetSessionFile()` reads (e.g. from the extension bridge while the user runs `/resume`) no longer race against the file-switch path. Race detector caught this on `TestResumeSession_DuplicateIDCleansUpOldSession` once the bridge gained `GetSessionFile()`.

### Changed

- `pkg/session/store`: session JSONL file is now created with its header line at session creation, and every `Append*` call appends to disk immediately (was gated on first assistant message; first persist was a non-atomic truncate-rewrite). The new behaviour is the contract required by `fir observe`: observers can `tail -F` the transcript from byte 0 without missing the first turn. The `rewriteFile` path remains for compaction-driven full rewrites. Two regression tests in `pkg/session/store/session_test.go` pin the contract.

### Removed

- Removed the "Available tools" section from `--help` output and from the default system prompt; tool definitions are already supplied via the API, so listing them in prose was redundant. Also removed `ToolSnippets` from `BuildSystemPromptOptions`.

## [0.36.0] - 2026-04-27

### Added

- New `/advise` slash command in the `aside` extension: routes a side question directly to the configured advisor model (same resolution as `escalate=true` on the `aside` tool). When no advisor is configured, prints a hint to `/aside-advisor` instead of silently falling back — the whole point of the command is to ask a stronger model. Output is prefixed `[advisor: provider/model[:effort]]` for traceability, mirroring the tool path.

### Fixed

- Anthropic provider no longer emits an empty `anthropic-beta` header when no beta features are needed (or when the OAuth `x-anthropic-oauth-beta-prefix` is empty). The API rejects empty values with `400 Unexpected value(s) `` for the `anthropic-beta` header`, which surfaced as `aside LLM call failed` for users on accounts where no betas applied to the chosen model. New helper `joinBetaParts` strips empty entries; the header is omitted entirely when the result is empty. Regression tests in `pkg/ai/providers/anthropic_test.go`.

## [0.35.0] - 2026-04-27

### Fixed

- `pkg/mcp`: eliminate root cause of `ToolListChangedHandler` race — if a server sends `notifications/tools/list_changed` during the `initialize` handshake (before `Connect()` returns), the re-list goroutine now detects that `e.session` is still nil and exits early instead of calling `session.Tools()` on a mid-initialization session. The `startServer` call already does a full tool enumeration after `Connect()` returns, so the notification is redundant and safe to skip.

### Added

- New builtin skill `aside-advisor`: teaches the executor the advisor/escalation pattern via a `[SYS_EXT]` description in the base system prompt. Unlike the old `session_start` prepend (a user-role history message that drifts during compaction), the skill's description lives in `<available_skills>` inside the system prompt and is present on every turn. The skill body adds detailed guidance on when to escalate, timing, and how to formulate a good advisor query. Removed the `on_session_start` handler from `aside.py` — the skill now owns this steering. Body and description rewritten to incorporate Anthropic advisor-tool best practices: call before substantive work, before declaring done (after making deliverable durable), when stuck or changing approach; treat advice with weight and surface conflicts in a reconcile call; ask advisor for <100-word enumerated responses. Description now keyword-dense (deliberating · stuck · uncertain · change of approach · declare done · second opinion) so the executor pattern-matches on the actual trigger states.

## [0.34.0] - 2026-04-26

### Fixed

- `pkg/mcp.TestManager_LoggingHandler` flaked on CI: the slog-capture channel sometimes received an unrelated `"MCP re-list tools error"` record (from a startup-race re-list against a server that hadn't yet completed its initialize handshake) before the expected `"MCP server log"` warning, and the test's blocking `<-ch` consumed the wrong record. Test now drains the channel until it sees the expected message (with the same 3 s overall deadline). Reproduced under CI load on the v0.34.0 release build.

### Added

- `aside` extension now subscribes to `session_start` and prepends a `[SYS_EXT]` note teaching the LLM *why* the advisor model exists when one is configured. Principle-based, not a checklist — the note frames the advisor as a second opinion to reach for when the LLM's own reasoning (not its tools) is the bottleneck and the cost of being wrong outweighs the cost of asking. Co-located with the tool that owns the behaviour and only fires when the advisor is enabled, so users who run `/aside-advisor off` see zero prompt bloat.
- Extension init handshake now includes `config_dirs` — a priority-ordered list of directories (project-local `.fir` first, global `~/.config/fir` last) for per-extension config storage. The Python SDK exposes `fir_ext.config_dirs`, `fir_ext.load_config()` (first-found JSON read), and `fir_ext.config_path()` (highest-priority write target). `aside.py`, `doctor.py`, and `provider_usage.py` migrated away from hardcoded `~/.config/fir` paths. `aside.py` default advisor model now guarded by unit test `DefaultAdvisorTracksHighestAnthropicOpus` in `pkg/resources/testdata/aside_test.py`, which ensures `_DEFAULT_ADVISOR_SPEC` stays in sync with the highest Anthropic Opus in the model registry.
- Upstream sync v0.67.68 → v0.70.2: DeepSeek V4 provider (`deepseek-v4-flash`, `deepseek-v4-pro`) and Fireworks provider with API key support; gpt-5.5 codex model; updated default models (anthropic→claude-opus-4-7, openai-codex→gpt-5.5, google→gemini-3.1-pro-preview); `AnthropicMessagesCompat` for conditional fine-grained-tool-streaming beta and long cache retention; agent tool `Terminate` flag for early loop exit; `sanitizeForOpenAPI` strips JSON Schema meta-keys from Gemini tool parameters; `downgradeUnsupportedImages` centralises image-to-placeholder conversion for non-vision models; synthetic tool results now inserted at end of conversation; `PI_OAUTH_CALLBACK_HOST` env var for Codex OAuth; `TimeoutMs`/`MaxRetries` fields on `StreamOptions`.

### Changed

- Extensions now always start eagerly in parallel — lazy/deferred startup is gone.  Removed `pendingExtension` machinery from `pkg/extension/manager.go` (`startPendingForEvent`, the `m.pending` slice, lazy command stub registration, lazy session_start dispatch).  Removed the entire `frontmatter_check.go` pipeline — `FrontmatterMismatch`, `CheckFrontmatter`, `FixFrontmatter`, `FormatFrontmatterWarning` and the `Manager.OfferFixFn` hook — because there is no longer any frontmatter declaration to validate against.  `events:`, `commands:`, and `tools:` keys are no longer parsed and have been stripped from every builtin extension; the actual capability set is reported by the extension during the init handshake and that's the single source of truth.  Measured impact: ~30ms additional startup wall-clock (on M-series, ~9 builtin extensions, parallel handshakes — well inside session-start noise) in exchange for ~hundreds of lines deleted across `manager.go`, `frontmatter_check.go`, `setup.go`, `auth_setup.go`, `discovery.go`, `pkg/resources/builtin_extensions.go` and the matching tests.  Eager startup also makes the cost predictable: it no longer ambushes the user mid-session when a lazy extension is finally triggered.  Slash-command autocomplete, session-start event dispatch, and command discovery all keep working out of the box because every extension is now running by the time the user can submit a message.
- Python SDK (`fir_ext.py`) dropped all keyword-only (`*,`) separators from public Context methods (`side_query`, `send_message`, `send_user_message`). Optional arguments are now ordinary positional-with-default parameters, and aside.py/extensions pass them as named arguments rather than splatting `**kwargs`. Stronger typing, more deterministic at test time, and easier to mock — assertions can match the exact call shape without `assert_called_with(**kwargs_dict)` dances.
- `plan-nudger` extension: kept the firing rules from main (idle-turn threshold, wall-clock backstop, stagnation tracking — those proved sound) but replaced every imperative with calm collaborator-to-collaborator framing. The previous design — "your next reply MUST contain a tool call" + escalation tiers + tool-hint prose + `[SYS_EXT]` prepend at the critical tier — produced two failure modes: (1) the agent gamed the literal check by marking incomplete items completed or splitting them off into a "future work" plan, and (2) the procedural voice triggered either brittle compliance or rationalisation-driven evasion. The new steer body opens with `[plan-status — keeping plan visible to the user]` (framing *why* before any counters), then a single counter line that grows with whichever signals are non-trivial (incomplete steps · idle turns · plan-updates since `progress_metric` changed · consecutive pauses without plan progress). Two optional blocks appear only when relevant: a `progress_metric` tip when the AI hasn't set one (gentle, not nagging — only on a steer that's already firing for another reason), and the `self-handoff` reassurance line once stagnation is real. No `MUST`, no `[CONTINUE]`, no `[SYS_EXT]` prepend, no escalation tiers — same shape every fire so it stays legible. The plan tool description in `pkg/agent/tools/plan.go` was updated to teach the AI about `progress_metric`. Test file `pkg/resources/testdata/plan_nudger_test.py` rewritten — covers firing rules (never on tool-using turns, fires after idle threshold, wall-clock backstop, agent_end always fires when in flight), body composition (every optional block conditionally present), and a hard "must not contain" assertion that pins the psychology fix so a future copy-edit can't quietly re-introduce the parental voice.

### Fixed

- ACP `ResumeSession` data race exposed by faster eager extension startup: the goroutine spawned by `createSession` to call `EmitSessionStart` reads session state via `GetSessionName`, while the main thread proceeds to `SwitchSession` on the same `SessionStore`. After lazy startup was removed the goroutine ran fast enough to overlap with the `SwitchSession` write, triggering `-race` detection in `TestResumeSession_DuplicateIDCleansUpOldSession`. Fixed by waiting on `entry.extReady` before `SwitchSession` (mirrors what `Prompt` already does).
- Reverted accidental regression: `/reload` no longer resets session date for active sessions; date remains stable across session lifetime unless session recreated, preventing prompt-cache invalidation after midnight.
- Anthropic prompt-cache thrash. Several sources of non-deterministic prefix serialisation between turns were busting the prompt cache and inflating Claude plan token usage. Fixed five issues: (1) `LoadSkills` returned skills in random map-iteration order, so the system prompt's `<available_skills>` block reordered on every process start / `Reload`, invalidating the system+tools cache slot. Now sorted alphabetically (with a second sort after appended builtins). (2) `convertAnthropicTools` emitted tools in `ToolSet` insertion order, which depends on extension and MCP-server startup races; now sorted alphabetically by name at the provider boundary so the `tools` block is byte-stable across turns regardless of registration order. (3) `AgentSession.Reload()` reset `sessionDate` to today's date and rebuilt the system prompt — any `/reload` after midnight permanently invalidated the cache for the rest of the session. `sessionDate` is no longer touched in `Reload()`; it still refreshes on `NewSessionCmd`/`SwitchSession` (where a fresh prompt is expected). (4) The OAuth Claude Code identity prefix system block was carrying its own `cache_control` breakpoint — wasted, since the next system block's breakpoint already covers it as a strict prefix. Dropped, freeing one of the four available breakpoints for messages. (5) `cacheguard.PrefixGuard` only logged invalidations at Debug level. Now promoted to Warn when `FIR_CACHE_DEBUG=1` so the thrashing is observable in the wild without recompiling. Tests added: `TestLoadSkills_StableOrder`, `TestAnthropic_ConvertTools_StableOrder`, `TestAnthropic_BuildParams_OAuthPrefixNoCacheControl`.
- Provider HTTP calls (streaming SSE + non-streaming `DoJSONRequest`) used `http.Client`s with no custom `Transport`, so they inherited Go's default `TLSHandshakeTimeout` of 10s. On slow networks / corporate proxies this surfaced as `net/http: TLS handshake timeout` against `api.anthropic.com` and other providers. Switched both clients to a shared `*http.Transport` cloned from `http.DefaultTransport` (preserving proxy/env settings) and tuned for long-lived sessions: `TLSHandshakeTimeout` 60s (up from Go's 10s default; an interim 30s wasn't always enough on slow corp links), `MaxIdleConnsPerHost` 20 (up from 2 — sessions issue several parallel calls and the default forced a new dial + handshake for every extra concurrent request, itself a major source of the handshake timeouts we were seeing), and `IdleConnTimeout` 10m (up from 90s) so TCP/TLS connections stay warm across turns and we reuse instead of re-handshake. TCP keep-alive is inherited from the default dialer to detect dead paths. Regression test in `pkg/ai/providers/sse_transport_test.go`.

## [0.33.1] - 2026-04-23

### Changed

- TUI spinner label: rename `Working...` to `Inferring...` throughout the interactive mode (agent turn spinner, post-compaction resume spinner, and the default fallback for hint-based tool spinners like `aside`). A small cosmetic nod to the fact that what fir is actually doing while the wheel spins is LLM inference.

### Fixed

- Live-model filter incorrectly hid every built-in model of a provider once its live-list fetch completed. The regression was introduced in commit `47f0954f` ("feat: live-list new-model synthesis with provider extensions") where `liveModelState.models` was repurposed to store only *synthesised* metadata for IDs not in the built-in registry, but `has(modelID)` still scanned that same slice to confirm liveness. Because `synthesiseForLiveIDs` skips any ID already present as a built-in, all known models were absent from `s.models`, so `has("claude-sonnet-4-5")` returned `false` and `GetAvailable` filtered them out. Most visible in ACP mode's model selector (all 23 built-in Anthropic models vanished once the OAuth-authenticated live fetch succeeded). Fixed by adding a separate `liveIDs map[string]bool` on `liveModelState` that holds the raw ID list from `ListModels`; `has()` now consults that set while `models` continues to carry synth metadata for novel IDs. Cache format (`live-models-v2-<provider>.json`) grew an `ids` field; legacy v2 caches without the field are rejected so they're repopulated on next run (prevents silently reloading a broken cache). Test coverage: existing `TestLiveModelState_Filters` and `TestGetAvailable_WithLiveFiltering` were updated to pass both ID lists and synth slices; they continue to verify that `has()` returns true only for live-listed IDs.
- ACP mode: OAuth auth methods (Anthropic, Codex, Copilot, Gemini, Antigravity, Poe) were never advertised in the `initialize` response. `Initialize` called `buildAuthMethods` against an empty `oauth` registry because auth providers are registered by builtin extensions (`anthropic_auth.py`, `copilot_auth.py`, …) and ACP only started extensions inside `createSession` — after Initialize had already returned. An ACP client (Zed, etc.) therefore only saw `env-*` methods and had no way to start an OAuth flow. Fixed by adding `extension.SetupAuthProviders`, a parallel startup path that discovers extensions declaring `auth_providers` in frontmatter and handshakes them concurrently via the existing Manager goroutine pool (so the Initialize hit is one parallel wave of handshakes, not sequential). ACP Initialize now calls it before `buildAuthMethods`; Session setup excludes the already-running auth-extension names from its own `DisabledNames` to avoid double-starting them. Auth extensions are stopped on agent shutdown alongside session extensions. A nop `BridgeAPI` is used during this early phase because auth extensions only invoke `auth/*` helper RPCs (handled directly by `Bridge`) and never touch session-scoped APIs during login.
- First turn of a freshly-created session now includes the system prompt. `NewAgentSession` built `baseSystemPrompt` but never pushed it onto the underlying `agent.Agent`'s state — only `Reload()`, `NewSessionCmd()`, and `SwitchSession()` did. A brand-new session's first LLM call therefore went out with no `system`/`developer` message at all (confirmed empirically via captured OpenAI chat-completions requests against a mock backend, affecting TUI, print, and ACP modes equally). Fixed by moving the `Agent.SetSystemPrompt` call into `buildSystemPrompt()` itself so every build path (construction, new session, session switch, resource reload) propagates the prompt to the agent in one step — the four duplicated two-line sequences at each call site collapse to one, and no future caller can forget the second half. Regression test `TestAgentSession_NewAgentSession_WiresSystemPromptOntoAgent` constructs an agent with an empty initial `SystemPrompt` and asserts that `session.Agent.State().SystemPrompt` is non-empty and equal to `session.baseSystemPrompt` immediately after `NewAgentSession` returns (no `Reload` required).
- `anthropic-auth` builtin extension: corrected the Claude Code tool-name map for fir's two background-bash tools. They were previously mapped `bash_output → Monitor` and `bash_kill → TaskStop`, neither of which exist in Claude Code's tool surface — the renames were essentially decorative custom names that the OAuth backend would still see as foreign. They now map to the real CC names: `bash_output → BashOutput` and `bash_kill → KillShell`. `BashOutput` is unambiguous; `KillShell` is the name CC's own internal system prompt uses (the public Python SDK's `claude-agent-sdk` exposes it as `KillBash`, but the model-facing surface — which is what an OAuth backend would compare against — uses `KillShell`). The header comment listing the canonical CC surface in `pkg/resources/builtin_extensions/anthropic_auth.py` was updated to include `BashOutput` and `KillShell` accordingly.

## [0.33.0] - 2026-04-23

### Added

- `fir login <provider-id>` CLI subcommand: drives the interactive OAuth login flow for a named provider and persists credentials to `~/.config/fir/auth.json`, equivalent to the existing `--login` flag but available as a first-class subcommand alongside `fir skills` / `fir extensions` / `fir sessions`. Because OAuth providers are contributed by auth extensions (`anthropic_auth.py`, `copilot_auth.py`, `gemini_cli_auth.py`, `poe_auth.py`, `codex_auth.py`, `antigravity_auth.py`), the subcommand boots a minimal ephemeral session (no tools, no MCP, no skills, in-memory session store) that loads extensions the same way the main CLI does — honouring `settings.json` `extensions`, `--extension`/`-e` allow-listing, `--disable-extension`/`-d`, and `--no-extensions` — so every extension-registered provider is visible and usable. `fir login list` (or bare `fir login`) prints all registered providers after loading extensions. Also supports `--debug` for login-time log output.

### Removed

- `ls` tool. The fir-native directory-listing tool duplicated `bash ls`, was not in `DefaultCodingTools` (CLI/interactive/print never shipped it by default), and its system-prompt claim of respecting `.gitignore` was untrue — the implementation was a plain `os.ReadDir` with no ignore logic. `grep` and `find` are retained (ripgrep speed, structured glob matching); `ls` was the weakest of the three. Cleanup touched `pkg/agent/tools/ls.go` (deleted), `pkg/session/sdk.go` (`AllTools` dropped), `cmd/fir/app.go` (`--tools ls` whitelist + warning message), `pkg/modes/interactive/components/tool_execution.go` + `tree_selector.go` (display cases), `pkg/resources/systemprompt.go` (re-attributed `.gitignore` to `grep` only). Users who relied on the tool can do the same thing with `bash("ls <path>")`.

### Changed

- `plan-nudger` extension: revamped into a "keep-working" reminder.
  (1) **Renamed** `STUCK LOOP DETECTED` → `[CONTINUE]` across all nudge variants (mild/warn/crit/agent-end). The old wording produced false-positive reactions when the agent was actually making steady progress; the neutral tag reads as a loop-tick reminder instead of an accusation.
  (2) **Removed** the "rewrite the most problematic file completely from scratch" advice from the critical nudge. That was bad advice inside a healthy work loop — it invited the agent to second-guess the current approach and reply-to-explain instead of acting.
  (3) **Unskippable**: every nudge now says "Your next reply MUST contain a tool call" and forbids prose-only replies, so the agent can no longer satisfy the reminder by narrating.
  (4) **Concrete next-action hint**: nudge text now includes the last tool the agent ran and whether it errored (e.g. `Last tool was Bash (ok).` or `No tool has run yet this session.`), making inaction feel wrong. Implemented by subscribing to the new `tool_execution_end` event.
  (5) **Only fires on genuine idleness**: the nudge condition changed from "N turns since last plan update" (which tripped mid-loop even when the agent was calling tools every turn) to "N *consecutive* turns that ended without any tool call". A healthy loop tick — tool calls with successful exits — now resets the counter and never nudges. Idle-turn threshold is `2`; backstop wall-clock threshold raised from 60s → 120s. Agent-end nudge similarly reframed: end-of-turn is "a pause point in the loop, not a stopping point", and demands a tool call next rather than asking an open-ended question the agent can answer with prose.
- ACP mode no longer auto-registers `ls` alongside read/bash/edit/write/grep/find — it was the only mode doing so, and since the tool itself is now gone this closes the asymmetry flagged by the ACP system-tools audit (`pkg/modes/acp/tools.go::createAcpTools`). The ACP branch that falls back to `DefaultCodingTools` (no client Terminal/Fs capabilities) is unchanged.
- `anthropic-auth` builtin extension: map `bash_output` → `Monitor` and `bash_kill` → `TaskStop` in the Claude Code tool-name map. These two fir-specific tools (state accessors for ACP's `run_in_background` feature) previously went to Anthropic's OAuth endpoint under their raw fir names. The rename is cosmetic — neither `Monitor` nor `TaskStop` is part of CC's canonical tool surface (Agent/Bash/Edit/Glob/Grep/Read/ScheduleWakeup/Skill/ToolSearch/Write), so the endpoint still treats them as custom tool names — but it gives nicer wire-level display.

## [0.32.0] - 2026-04-21

### Fixed

- `fir --help` no longer claims `--provider` defaults to `google`. The actual resolution (in `pkg/models/modelresolver.go::FindInitialModel`) is: CLI flags → `settings.json` `defaultProvider`/`defaultModelID` → first available provider with a valid API key (in `knownProviderOrder`). The hardcoded `(default: google)` text was misleading — `ParseArgs` leaves `Args.Provider` empty when the flag is omitted, with no implicit provider.

### Added

- Print/JSON (`-p`) mode now waits up to 30 seconds for all configured MCP servers to finish their initial connect/initialize handshake before sending the first prompt. This fixes the case where `fir -p "use my mcp tool"` would race the LLM call against the MCP subprocess spawn and run without the tools being registered. New `(*mcp.Manager).WaitReady(ctx)` blocks until every `Start`-launched goroutine has settled (success or error) and is used under a `context.WithTimeout` from `cmd/fir/app.go` — a timeout only emits a stderr warning rather than aborting. Interactive and ACP modes opt into the same behaviour via a new `--wait-mcp` flag: the TUI prints `Waiting for MCP servers to initialize...` to stderr and blocks before `ui.Init()`; ACP blocks inside `createSession` after `session.Setup` returns (plumbed through `acpmode.Options.WaitMCP`) so the first `session/prompt` for that session sees every tool.
- Model selector rows now show model pricing in a dedicated aligned column as `[$input/$output]` (USD per million tokens) with two-decimal precision, and include a compact selected-model cost details line (`in/out/cache` per 1M tokens).
- `[FREE]` free-marker is now rendered in the price column (for Poe free variants), replacing prior inline placement.
- Model selector rows now align the price (`[$..]`/`[FREE]`) and SWE score (`[SWE:xx%]`) columns across the filtered list for stable readability while scrolling.
- Model picker highlights free Poe bots with a green `[FREE]` badge and coloured model ID, and sorts them ahead of paid duplicates. When two entries share the same provider + display name — the common Poe case where the same underlying model is exposed as both a paid bot and a free bot — the free variant is listed first so `/model` selects it by default. Scoped to `ai.ProviderPoe` on purpose: other zero-cost entries (GitHub Copilot, Gemini CLI, Antigravity, OpenAI Codex) are gated behind a subscription / OAuth plan, so labelling them as "free" would be misleading.
- Live-list new-model synthesis: when a provider's `/models` endpoint returns an ID that isn't in the built-in registry (e.g. a model released after the last `cmd/generate-models` run), fir now synthesises a `*ai.Model` for it on the fly so the user can select and use it without waiting for a release. The synthesised metadata is also persisted to disk (cache filename bumped to `live-models-v2-<provider>.json` so v1 caches from older builds are ignored rather than silently mis-decoded), so a model selected one session is resolvable on the next cold start before live-fetch completes. Resolution order in `ModelRegistry.Find`: built-in models → live-list state (authoritative when present — mistyped IDs against an authed provider return nil rather than a phantom model) → cold-start sibling-clone synthesis. New optional interfaces let providers ship per-provider heuristics: `oauth.ModelDefaulter` for OAuth providers (including extension-backed ones via the new `auth/model_defaults` JSON-RPC hook) and `models.ListerModelDefaulter` for API-key providers via `ModelLister`. Built-in defaulters: OpenAI parses families (`gpt-4o`, `gpt-4.1`, `gpt-5`, `o1`–`o4`) and clones the most recent same-family sibling — preserves correct `MaxTokensField`/`Reasoning`; OpenRouter parses `vendor/model` and clones from the same vendor (carries OpenRouter routing config); Anthropic parses `claude-{opus,sonnet,haiku}-…-yyyymmdd` and produces a readable name like `Claude Sonnet 4 7 (2026-06-01)`.
- Poe support for the OpenAI `/v1/responses` endpoint. Some Poe bots (notably `gpt-5.3-codex-spark`, the Cerebras-hosted ~1000 tok/s variant) don't expose `/v1/chat/completions` at all — they're reachable only via `/v1/responses`. The Poe catalog fetcher now picks an API per bot based on `supported_endpoints`: prefers `openai-completions`, falls back to `openai-responses` when only that is advertised. `buildOpenAIResponsesBody` / `convertResponsesInput` also learned to suppress three OpenAI/Azure-only extensions when talking to Poe: the `developer` role (Poe accepts only system/user/assistant), `reasoning.effort: "none"` (Poe's enum is `{low, medium, high, xhigh}`), and `include: ["reasoning.encrypted_content"]` (unknown include value). The shared Responses SSE processor also learned to cope with Poe's event shape: Poe lazy-sends `response.output_text.delta` without a preceding `response.output_item.added`, and for tool-call-only responses it sends NO delta events at all — just a final `response.completed` carrying the full `response.output[]` array. `handleTextDelta` now lazy-opens a message item when one isn't live (with an anonymous id — Poe's delta `item_id` is actually the *response* id, not the message id, so matching falls back to type), and `handleResponseCompleted` walks `response.output[]` to replay any items (text, reasoning, function_call) that were never streamed, tracked via a new `seenItemIDs` set. Detection mirrors `detectCompat`: `provider == "poe"` or base URL contains `poe.com`. Auth still flows through `POE_API_KEY`, so the existing `poe-auth` OAuth extension works unchanged.

- `/skills <name>` shows details for a loaded skill (name, source, location, description). The loaded-skills names are also offered as top-level autocomplete suggestions alongside `list` and `install`, so `/skills <tab>` cycles through subcommands *and* every loaded skill. The combined autocomplete is driven by letting `CommandArgSpec` carry both `SubCommands` and a static `Values` list at the first-arg position.
- `fir sessions [list]` subcommand: prints the sessions associated with the current working directory (resolved via `store.SessionDirForCwd`), as a table with id / modified / message count / name / first-message columns. Mirrors the existing `fir skills` / `fir extensions` / `fir packages` list UX and works without touching auth or extensions.
- Global `-C <dir>` flag (also `-C=dir`, `--cwd[=dir]`, `--directory[=dir]`): runs fir as if it had been launched in `<dir>`. Handled in `main` before argument parsing by `applyChdirFlag`, which `os.Chdir`s and strips the flag from `os.Args`, so every subcommand (including `sessions`, interactive, print, ACP) sees the requested cwd. Mirrors `git -C <dir>` / `make -C <dir>` ergonomics.
- Poe (poe.com) OAuth provider ("Sign in with Poe") via a new builtin extension `poe-auth`. Implements the OAuth 2.0 Authorization Code + PKCE flow documented at `creator.poe.com`, with a default client ID baked in for fir's registered app (overridable via `FIR_POE_CLIENT_ID` / `FIR_POE_REDIRECT_URI`). Run `fir --login poe` to authenticate. Poe doesn't issue refresh tokens, so on expiry the user is told to re-run `--login`. New env vars `POE_API_KEY`, `FIR_POE_CLIENT_ID`, `FIR_POE_REDIRECT_URI` documented in the registry; new provider constant `ai.ProviderPoe`.
- Poe model catalog (106 tool-capable bots) auto-generated from `https://api.poe.com/v1/models`: spans `gpt-5`, `claude-opus-4.x`, `gemini-3.x`, `grok-4`, `kimi-k2.x`, `glm-5`, `qwen3.x`, `minimax-m2.x`, `nova`, `seed-2.0`, and more. Context windows are resolved via a three-tier fallback (structured `context_window` → `parameters[].schema.maximum` for `max_output_tokens` → free-text regex scrape of model descriptions), plus sibling inheritance for `-fw`/`-tog`/`-t`/`-n` variants and a hardcoded override for `magistral-medium-2509-thinking` (Poe's metadata has a `40,000k` typo). Only 2 legacy models (`gpt-3.5-turbo-raw`, `gpt-3.5-turbo-instruct`) fall below 16k; every modern bot gets a real size signal.
- Poe Claude-family bots now route through Anthropic's native `/v1/messages` endpoint (instead of `/v1/chat/completions`) when Poe advertises it in the model's `supported_endpoints`. Preserves native `thinking` content blocks and Anthropic-shaped tool-use streaming that Poe's OpenAI translation would otherwise flatten. The 13 affected models (opus/sonnet/haiku 3→4.7) get `Api: "anthropic-messages"` at generation time; non-Claude bots stay on `openai-completions` since Poe returns a 200 error envelope for them on `/v1/messages`. `buildAnthropicHeaders` gains a Poe branch: `Authorization: Bearer <POE_API_KEY or OAuth access token>`, no `x-api-key`, no `anthropic-beta` headers (Poe's Bedrock-backed proxy rejects unknown beta flags). `cache_control` annotations are still emitted and currently dropped silently by Poe — if they fix that, fir gets prompt caching for free.

### Added

- `agent_introspect` builtin extension + host `agent.info` RPC: gives the agent a single tool that returns a structured JSON snapshot of the current runtime (version, mode, cwd, session id/file/name, model, context usage + compact mode, thinking level + available levels, message counts, token totals, cost). Backed by a new `AgentSession.Introspect()` method reusing existing helpers (`GetSessionStats`, `GetContextUsage`, `GetAvailableThinkingLevels`). Served per-session via the extension bridge so concurrent ACP sessions each get their own snapshot with no cross-session leakage. Python SDK gains `Context.agent_info()`; the builtin extension is ~20 lines that just forwards the RPC.
- `/session` output (both interactive and ACP) now includes a `Context:` line showing `<percent>% / <used> / <window> (<off|client|server>)`, so context-window usage and compaction mode are visible alongside the existing session details. Unknown usage (e.g. right after compaction) renders as `?%`. Backed by new `session.FormatContextUsage` helper and `AgentSession.CompactMode()` accessor.
- Interactive mode: new `Ctrl+S` keybinding (action `showSession`) prints the full session info inline — same content as `/session`, without typing the slash command. Exposed via `ActionShowSession` in the keybindings manager and listed in the keyboard shortcuts help text.

- Pressing the model-selector keybinding (default `Ctrl+L`) a second time while the selector is open now closes it, the same as `Esc`. Resolved dynamically via `KeybindingsManager.Matches(ActionSelectModel)` so it tracks any user rebinding in `keybindings.json`.

### Changed

- Builtin `review-and-fix` skill: highlight simplification as an explicit goal of the review phase (one-line emphasis above the checklist).
- Tool-name mapping for Anthropic OAuth in ACP is now extension-owned: the `anthropic-auth` builtin extension now ships a static `tool_name_map` via handshake, and the provider uses that map to translate between fir tool names and Claude Code names at startup (no hardcoded/duplicate mapping in provider code). This keeps mapping logic centralized in the auth extension and preserves ACP-only tool behavior (`bash_output`/`bash_kill` pass through unchanged if unmapped).

### Fixed

- Poe usage builtin skill (`poe-usage`) now resolves Poe OAuth credentials from `~/.config/fir/auth.json` (`poe.access`) as well as legacy `poe.key`, so usage queries work right after `fir login poe` without manually setting `POE_API_KEY`.

- Poe `assistant` bot (backed by `gpt-5.2-chat-latest`) no longer 400s with `Unsupported value: 'low' is not supported with the 'gpt-5.2-chat-latest' model. Supported values are: 'medium'.` when the user's thinking level is anything other than medium. Generalised as a metadata-driven clamp: `ai.Model` gained a `ReasoningEffortValues []string` field, populated by the Poe catalog generator from each bot's `parameters[].schema.enum` (Poe exposes narrower enums per bot — e.g. `gpt-5.4-pro` is `{medium, high, xhigh}`, `gemini-3.1-pro` is `{low, high}`, `grok-4.20-multi-agent` is `{medium, high}`). `buildOpenAIRequestBody` now snaps the requested effort to the nearest allowed neighbour on fir's canonical ladder (`none < minimal < low < medium < high < xhigh < max`) before serialising. The `assistant` bot is a special case — Poe ships `parameters: []` for it despite `supports_reasoning_effort: true`, so the generator emits a hardcoded `ReasoningEffortValues: []string{"medium"}` override (removable once Poe populates the enum).
- Homebrew formula install: the GoReleaser-generated `Formula/fir.rb` previously hardcoded `bin.install "fir"`, but `archives.formats=binary` publishes raw binaries named `fir-<os>-<arch>`, causing `brew install kfet/fir/fir` to fail with `Errno::ENOENT: No such file or directory - fir`. Updated the `brews.install` template (and the reference `homebrew/fir.rb.template`) to glob the staged artifact: `bin.install Dir["fir-*"].first => "fir"`. Durable — every future release regenerates the tap's formula from this config.
- Flaky test `TestStartUpdateNoticeWatcher_ShowsNotice` (CI run 24650519048): the watcher goroutine raced with the test's single `waitRender()` check. Replaced with a poll loop that re-renders up to 2s.
- Poe API compatibility: fir no longer sends `"store": false` on OpenAI-completions requests routed at `api.poe.com`. Poe rejects the field with `400 body.store: property 'body.store' is unsupported`, which broke every Poe-hosted model (e.g. `gpt-oss-120b-cs`). Added `provider == "poe"` / `baseURL contains "poe.com"` to the `isNonStandard` set in `detectCompat`, so `SupportsStore` is `false` for Poe and the field is omitted. Same treatment keeps `developer`-role and other OpenAI-only extensions off the wire for Poe.

## [0.31.0] - 2026-04-19

### Added

- `/reexec` now accepts an optional continuation prompt that is injected as the first user message after the re-exec. Forms: `/reexec -- <prompt>`, `/reexec <path> -- <prompt>`, and the shorthand `/reexec <prompt>` (when the first token doesn't look like a path, i.e. contains no `/` and doesn't start with `.`). The prompt rides along in the existing reexec sidecar `QueueMessages`, which is already replayed via `Agent.FollowUp` on the restored side, so no new plumbing was needed.

### Fixed

- Builtin slash commands (e.g. `/help`, `/model`, `/compact`) are now added to the editor's prompt history, so they can be recalled with up-arrow like regular prompts, `!`-bash commands, and extension slash commands. Previously the builtin-dispatch branch in `setupEditorHandlers` cleared the editor without calling `AddToHistory`.
- `/reload` now also refreshes the live model list. Previously, once a session was running the live model lists fetched from provider APIs were effectively frozen for the session lifetime (cached in-memory, with a 1-hour on-disk TTL that would also survive a reexec). After a binary bump, rotated API key, newly-added provider, or upstream model catalogue change, users had to kill and restart the session to see new models. `Session.Reload()` now calls `ModelRegistry.Refresh()` + new `ModelRegistry.RefreshLive(ctx)`, which drops the in-memory live-model state, deletes the `live-models-*.json` disk caches, and re-kicks the same background fetchers used at startup.
- `/reexec` (and the `/update`-triggered restart) now detects when the new binary ships a different set of builtin extensions and SIGKILLs the inherited extension subprocesses before the new manager starts. Previously `syscall.Exec` deliberately preserved the running extension pool for warm restarts, but any builtin added/removed/modified across the release boundary would either silently fail to load (clash with the orphan still holding its name/sockets) or remain stale. The check is hash-based: when the embedded `BuiltinExtensionsHash()` matches what the outgoing process recorded in the reexec sidecar, behavior is unchanged (warm reexec); only on mismatch are the orphans killed. A full kill-and-restart is no longer required to pick up new extensions like `anthropic-auth`.
- Flaky race test `TestHandleDequeue_ClearsQueueAfterDequeue` (and 17 sibling tests in `pkg/modes/interactive` sharing the same pattern) surfaced by CI run 24623416594. The `testMode.waitRender()` helper relied on a fixed 10 ms `time.Sleep`, racing against the asynchronous TUI render goroutine. Replaced with a synchronous `ui.DoRender()` call preceded by a single `runtime.Gosched()`, which is deterministic under `-race` and adds no extra sleep on the happy path.

### Changed

- `self` builtin skill: added "Installing fir" section covering `brew install kfet/fir/fir`, the `install.sh` one-liner, and `fir update` self-update, with a note disambiguating from `fir install <source>` (package manager).
- `review-and-fix` skill: final summary now leads with a one-line high-level description of what the reviewed code implements, giving reviewers immediate context before the file/iteration/issue breakdown.
- `provider-usage` extension no longer auto-loads: frontmatter flipped to `builtin: false`. It is still embedded in the binary and can be enabled explicitly (`--extension provider-usage` or via `settings.json` `"extensions"`). Rationale: it's a TUI-only status-bar widget that polls provider APIs every 5 minutes — not a sensible always-on default, especially for non-interactive / headless fir sessions.
- `tmux-driver` skill: new "Spawning `fir` Inside a Window" section instructing agents to pass `-d auto-namer -d notify -d provider-usage -d tmuxspinner` when they launch a child fir process in a tmux-driver window. These four builtin extensions fight tmux-driver's fixed window-name routing (`auto-namer`, `tmuxspinner`), spam the host desktop (`notify`), or render into a non-existent status bar (`provider-usage`).
- `shepherd` skill: worker-launch example now includes the same four `-d` flags.

### Added

- `extensionPaths` settings key: list of directories to scan for extensions, mirroring the existing `skills` / `prompts` / `themes` path arrays. Entries support absolute, `~/`-relative, and cwd-relative forms; missing paths are silently skipped. Works in both global (`~/.config/fir/settings.json`) and project (`.fir/settings.json`) configs. Lets you keep extensions under e.g. `<project>/extensions/` without symlinking into `.fir/extensions/`.
- Homebrew tap: `brew install kfet/fir/fir` now works. GoReleaser auto-publishes `Formula/fir.rb` to `kfet/homebrew-fir` on every release, with download URLs pointing at the public `kfet/fir-dist` mirror so installation requires no GitHub authentication. Uses the existing `HOMEBREW_TAP_TOKEN` secret.

### Changed

- `install.sh`, the in-binary self-updater (`fir update`, background notice), and the `licensesURL` embedded in the binary now read from the public [`kfet/fir-dist`](https://github.com/kfet/fir-dist) mirror instead of `kfet/fir`. No GitHub authentication is required to install or update. Dropped the `gh` CLI / `GITHUB_TOKEN` fallback paths and the `FetchLatestOrGH` / `ghToken` helpers from `pkg/update`.
- `homebrew/fir.rb.template` points at `kfet/fir-dist` too.

## [0.30.0] - 2026-04-19

### Added

- Thinking/reasoning effort level `max`: new top-tier reasoning level. Anthropic adaptive-thinking models (Opus 4.6+, Sonnet 4.6+, Opus 4.7) support `max` natively on first-party, Bedrock, and Vertex surfaces. Models that don't support it clamp down to the highest tier they do support (`xhigh` if available, else `high`).
- `ai.SupportsMax(model)` capability check and `ai.ThinkingMax` / `agent.ThinkingMax` constants.
- `providers.ClampReasoningForModel(level, model)`: model-aware clamp — preserves `xhigh`/`max` when the model supports them and clamps down otherwise. OpenAI Completions, OpenAI Responses, Azure OpenAI Responses, Codex Responses, and Bedrock (adaptive path) now use it so the requested level propagates correctly per-model.
- Bedrock: `xhigh` now propagates to Opus 4.7 on Bedrock (previously lost in the simple-stream clamp).
- Third-party attribution: `THIRD_PARTY_NOTICES.md` is now generated at release time via `go-licenses` and uploaded as a release asset alongside `LICENSE` and `checksums.txt` (sha256 covers every asset). New `make notices` and `make check-licenses` targets; the license check is wired into `make all` and fails on forbidden/restricted licenses.
- `fir --version` / `-v` prints a second line with the MIT license and a link to the exact release page. The URL is injected at build time via `-ldflags -X main.licensesURL=…`.
- Release workflow now mirrors every release to [kfet/fir-dist](https://github.com/kfet/fir-dist) — a public, binaries-only mirror that will eventually become the download source for `install.sh`, the self-updater, and distro packagers. Requires a `FIR_DIST_TOKEN` secret (fine-grained PAT scoped to `fir-dist` with Contents: read+write). If unset, the mirror step is skipped with a warning and the source release still succeeds.

### Changed

- Upstream sync to v0.67.68 (a1edb8a4): Claude Opus 4.7 recognised as adaptive-thinking across Anthropic/Bedrock/Vertex (including xhigh effort); z.ai `tool_stream: true` streams tool-call deltas on supported models (glm-4.5 family excluded via new `ZaiToolStream` compat flag); OpenAI Responses + Codex (SSE & WebSocket) now send `session_id` and `x-client-request-id` so session-keyed prompt caches hit; OpenRouter cache-write accounting fixed (`cache_write_tokens` subtracted from reported `cached_tokens`); `OpenRouterRouting` expanded to the full API surface (`allow_fallbacks`, `require_parameters`, `data_collection`, `zdr`, `enforce_distillable_text`, `ignore`, `quantizations`, `sort`, `max_price`, `preferred_min_throughput`, `preferred_max_latency`); context-overflow detection recognises Anthropic HTTP 413 `request_too_large` and excludes Bedrock throttling / rate-limit messages; `models.json` entries for built-in providers inherit `api`/`baseUrl` from the first built-in model; Gemma 4 family uses thinking-level semantics; Gemini 2.5 Flash Lite gets its own budget schedule; Antigravity default client version bumped `1.18.4` → `1.21.9`; kimi-coding default model renamed `kimi-k2-thinking` → `kimi-for-coding` (legacy `k2p5` normalizes); `qwen-chat-template` thinking now sets `preserve_thinking: true`; Vertex literal `gcp-vertex-credentials` treated as "use ADC"; `ProviderResponse` / `OnResponse` hook plumbed through `StreamOptions` and `BuildBaseOptions` (not yet invoked by fir's HTTP callers); per-tool `ToolExecutionMode` added to `AgentTool`.
- `ai.SupportsXhigh` narrowed on Anthropic: only **Opus 4.7** exposes a distinct `xhigh` tier. Opus 4.6 / Sonnet 4.6 now clamp `xhigh` to `high` and use the new `max` tier for their top effort. OpenAI `gpt-5.2`/`gpt-5.3` continue to support `xhigh` as before. `SupportsXhigh`/`SupportsMax` now recognize Anthropic model IDs across every API surface (first-party, Bedrock, Vertex), not just `ApiAnthropicMessages`.
- `providers.ClampReasoning` now folds both `xhigh` and `max` down to `high` (it's the safe fallback for providers that don't know about the higher tiers). Model-aware callers should use `ClampReasoningForModel` instead.
- Anthropic `mapThinkingLevelToEffort` is now model-aware (signature `(level, modelID)`): returns `xhigh` only for Opus 4.7, `max` for the new top tier, clamps other cases down.
- Bedrock `bedrockThinkingLevelToEffort` follows the same rule: `xhigh` only for Opus 4.7, `max` for all adaptive models.
- Codex `clampCodexReasoningEffort` accepts the new `max` effort and clamps it to `xhigh` up-front (no Codex model supports `max`), preserving existing model-specific rules.
- `--thinking` flag, interactive settings selector, theme color palette, and `/thinking` resolver all accept `max`.
- `clampThinkingLevel` (CLI) falls back `max` → `xhigh` → `high` based on model capability; `GetAvailableThinkingLevels` exposes `xhigh`/`max` only for supporting models.

### Fixed

- Redeploy no longer leaks agent processes. Previous versions installed a process-wide SIGHUP handler that converted SIGHUP into an in-place re-exec. When `tmux respawn-window -k` (used by `make poe-deploy`) or any ssh/tty hangup delivered SIGHUP, fir re-exec'd itself instead of exiting, detaching from the dying pane. Because MCP/extension subprocesses run in their own process groups (Setpgid), `syscall.Exec` preserved them across the re-exec, so each unintended SIGHUP orphaned a tree of subprocesses. SIGHUP now takes its default action (terminate); `/reexec` and `/update` continue to work since they call the reexec path directly without signals.
- OAuth tokens no longer sent as `x-api-key` when the auth extension is not loaded; `GetApiKey` returns empty instead, surfacing a clear "no API key" error.

### Removed

- `ANTHROPIC_OAUTH_TOKEN` environment variable — OAuth tokens require refreshing, which env vars cannot support. Use `fir login anthropic` instead.

## [0.29.0] - 2026-04-16

### Added

- `/new <prompt>` — atomic session clear + initial prompt. The prompt is submitted atomically after the session clears, fixing a race condition in self-handoff where `/new` and the follow-up message were sent as separate inputs.
- Auto-reply rich rendering: tool calls render inside markdown code fences (with language hints like `bash`, `text`, `tool`). Bash commands show `$ cmd` syntax. Tool output truncated to 8 lines with a line count when longer.
- Auto-reply thinking blocks: LLM thinking/reasoning streamed as italic blockquotes (`> *thinking...*`), giving visibility into the model's reasoning process.
- Auto-reply plan rendering: plan tool calls render as rich markdown with Unicode progress bars (`████░░░░`), status icons (✓/→/○), priority markers (❗), and metadata.
- `ChannelImage` type for multi-modal channel messages — base64-encoded image with MIME type and optional name.
- `MessageInjector` now accepts `any` content (string or `[]any` content blocks) instead of just `string`, enabling multi-modal message injection with text + images.
- MCP: channel meta (chat_id, message_id, etc.) included in injected message text.
- MCP: history preamble injection on empty sessions.
- MCP: `SendChannel` waits for connection instead of failing immediately.
- Session: wait for ExtReady before injecting channel messages.
- Shared SIGHUP reexec handler across all modes; interactive SIGHUP triggers graceful reexec.
- Adaptive grace period + faster reconnect + rejection notification for channel connections.
- Builtin skill: `telegram-bot-setup` — document subdir install form.
- Builtin skill: `remote-update` — self-update + reexec over channel.
- `make bridges-install` target for external bridges.

### Changed

- Self-handoff skill updated to use `/new <prompt>` instead of two-step `tmux send-keys`.
- Auto-reply tool arg formatting: bash commands show up to 120 characters (was 80) with `$ ` prefix; file paths use space separator instead of colon.
- Auto-reply only wires for Poe-style reply tools (not all MCP tools).

### Fixed

- Agent loop: drain follow-up queue after error/abort before exiting loop — prevents silently dropped channel messages after a 429 or other LLM error.
- Auto-reply: prevent `send on closed channel` panic — `sendCh` is never closed; a `closed` flag gates all sends.
- Auto-reply: recover from send-on-closed-channel race via deferred recover in `sendChunk`.
- Auto-reply: only finalize on `agent_end`, not `message_end`.
- Auto-reply: async send queue prevents agent event loop deadlock.
- Auto-reply: intercept manual `reply()` when auto-reply is active.
- Auto-reply: wire even when MCP tools not yet loaded.
- Extensions: handle empty temp cache dir from macOS cleanup.
- Agent callbacks moved to Config for race-safe initialization.
- Channel-based sync in reconnect tests, fix data race.
- Review pass: dead code removal, goroutine leak fix, ACP reexec safety, grep safety.

## [0.28.0] - 2026-04-08

### Added

- MCP server initialization notifications: the TUI and ACP mode now show a message when each MCP server finishes connecting (or fails), so users know when tools are ready.
- `/session` command now shows a **Tools** section listing built-in tools and extension tools grouped by extension name. MCP tools are excluded (use `/mcp` instead).
- `/session` command now shows a **Paths** section with SDK and skills extraction directories for debugging.
- `FIR_EXT_TIMEOUT` environment variable: configurable extension init handshake timeout in seconds (default: 5). Useful for slow hardware (e.g. Raspberry Pi) where extensions need more time to start.
- `pkg/envvars` registry: single source of truth for all `FIR_*` environment variables. Both CLI `--help` and the `self` skill now read from the same registry, so documentation can never drift.
- `self` skill: added `## Environment Variables` section with full table of all public env vars, auto-generated from the registry via `{{FIR_ENV_VARS_TABLE}}` placeholder.
- Extension startup failure notifications: when an extension fails to start, a warning is shown. Auth extensions get a prominent warning; regular extensions get a subtle muted message.
- Deterministic auth provider conflict resolution: when multiple extensions register the same auth provider ID, the highest-scope extension wins (project > global > package > builtin). Same-scope ties are broken alphabetically and produce a user-visible warning.

### Removed

- Legacy `~/.fir/agent/` config path support: removed `LegacyFirAgentDir()`, `MigrateConfigFromLegacyDir()`, legacy extension discovery fallback, legacy session directory scanning, and `provider-usage` extension cache/config paths. All users should already be on `~/.config/fir/`. The `~/.pi/agent` fallback for Claude Code sessions is retained.

### Fixed

- Extension shutdown is now parallelised: event emission and process stopping happen concurrently instead of sequentially, significantly reducing exit latency on low-powered hardware (e.g. Raspberry Pi) with multiple extensions.
- Model selector no longer calls `Refresh()` synchronously when opened, eliminating a slow full reload of models.json, built-in models, and OAuth hooks on every open. Dramatically improves model selector responsiveness on low-power devices like Raspberry Pi.
- Fixed flaky `TestHandleQueueCommand_ShowsQueuedMessages` test by replacing fixed sleep with polling.
- After `/reexec`, closing the session no longer kills the parent terminal (restore stdin blocking mode on every exit path, not just before exec). AST-based regression test added to prevent this from regressing again.
- `plan-nudger` extension: added "do not call plan again if you already did" guard to all nudge levels, preventing duplicate plan tool calls when a nudge races with an in-flight plan update.
- Ctrl+N (new session) now cancels any in-progress LLM stream before starting a new session.
- `AgentSession.Close()` now aborts any in-flight LLM stream before tearing down, preventing leaked goroutines in ACP session cleanup and shutdown.

### Changed

- Renamed `SessionManager` to `SessionStore` throughout the codebase to better reflect its role as a persistence/storage layer.
- `plan-nudger` extension: softened mild nudge to say "Use the plan tool" and encourage continuing work, instead of forbidding text replies. Added reminder to inform the user of work done on agent exit.

### Fixed

- ACP `session/resume`: MCP servers from project config and client request are now loaded (previously no MCPs were started on resume).
- `/reload` command: MCP servers are now reloaded from disk in both interactive and ACP modes. If no MCP servers existed at startup but configs are added later, `/reload` creates and wires them.
- Extracted shared `session.StartMCPManager` and `session.ReloadMCP` helpers to deduplicate MCP wiring across all modes.

## [0.27.0] - 2026-03-31

### Added

- `anthropic-auth` extension: Anthropic (Claude Pro/Max) OAuth provider ported from Go to a Python builtin extension, with OAuth-specific headers (authorization, beta prefix, system prompt, user-agent) injected via `modify_models`.
- `copilot-auth` extension: GitHub Copilot OAuth provider using the device code flow, ported from the Go implementation to a Python extension.
- `codex-auth` extension: OpenAI Codex OAuth provider ported to a Python builtin extension.
- Support sparse checkout for subdirectory package installs.
- Settings-based resource lookup paths: `"skills"`, `"prompts"`, and `"themes"` arrays in `settings.json` now add extra directories to the resource search. Relative paths resolve against the working directory, so a global `"skills": ["skills"]` discovers `./skills/` in every project automatically.

### Changed

- Unified Authorization header construction across all 8 providers with a shared `BuildRequestHeaders` helper enforcing canonical 3-layer merge order (auth < model.Headers < options.Headers).

### Fixed

- Interactive mode: initial prompt (CLI `fir 'task'`) no longer races against extension startup — waits for auth extensions to apply OAuth headers before making the first API call, fixing 400 errors on launch.
- Anthropic OAuth: token is now fetched fresh on every API call via `GetApiKey()` (with auto-refresh) instead of using a stale token baked into model headers at startup, fixing 401 errors after token expiry.
- `plan-nudger` extension: rewrote nudge messages to be directive ("Call the plan tool now… Do not reply with text") instead of conversational ("Reminder: update your plan") — prevents the model from responding with plain text instead of actually calling the plan tool.
- `plan-nudger` extension: `agent_end` nudge now asks the model whether it intended to stop instead of unconditionally commanding it to continue, avoiding hijacking one-off user questions mid-plan.
- `plan-nudger` extension: nudge messages now visible in UI (`display=True`) so users can see when nudges fire.
- `openai_codex_responses`: auth headers were set last, preventing user config overrides via model/options headers.
- `google_gemini_cli`: model.Headers were previously ignored entirely.
- Auto-clear transient command status messages (e.g. "No plan entries.") on the next turn or Escape instead of on a timer.
- Fixed sporadic `Error: 400` from Anthropic API when using the `aside` tool on long conversations by removing `trimMessagesForSideQuery` entirely. The old trimming dropped messages from the front of the conversation, which invalidated the provider's prompt cache and caused cache thrashing. Side queries now send the full conversation prefix (preserving cache hits) and let context-overflow errors surface gracefully.
- Fixed `Error: 401 invalid x-api-key` after `/reexec` when using OAuth auth. OAuth provider extensions now auto-refresh the model registry on registration, and the session model is re-resolved to pick up Bearer token headers.
- Fixed vague `Error: 400 Error (request-id: ...)` messages from Anthropic by surfacing the full API error body when the extracted message is too short.
- Show spinner ("Running /aside...") during extension slash command dispatch so the user sees progress while the command runs.
- Fixed `✓` (U+2713) and other dingbats being miscounted as width 2 instead of 1, causing rendering artifacts (ghost ANSI codes, truncated text) in the plan widget. Replaced hand-curated `couldBeEmoji` heuristic with `uniseg.StringWidth` which uses Unicode Emoji_Presentation property tables.
- Fixed plan widget data race: `updateDisplay` modified Box children without synchronization while `Render` read them concurrently from the TUI goroutine, causing ghost ANSI fragments (e.g. `250;123m`) from inconsistent line counts during diff rendering. Plan children are now rebuilt atomically under a mutex.
- Fixed plan widget metadata key ordering: map iteration produced random key order, causing unnecessary diff redraws on every plan update. Metadata keys are now sorted for stable rendering.
- Removed redundant double-padding in `Box.applyBg` → `ApplyBackgroundToLine` pipeline.
- Fixed 401 `Invalid authentication credentials` error when OAuth token expires mid-session: Anthropic provider now detects auth errors (401/403, `authentication_error`), calls `RefreshApiKey` to obtain a fresh token from the auth extension, and retries the request transparently.
- Added signal handler to ACP mode for clean extension shutdown.

### Removed

- Removed Go-side `GitHubCopilotProvider` (`pkg/ai/oauth/github_copilot.go`); login, refresh, token exchange, and `ModifyModels` are now handled entirely by the `copilot-auth` builtin extension.
- Removed Go-side `AnthropicProvider` (`pkg/ai/oauth/anthropic.go`); login, refresh, token exchange, and OAuth header injection are now handled entirely by the `anthropic-auth` builtin extension.

## [0.26.2] - 2026-03-29

### Changed

- Pinned GitHub Actions to commit SHAs for supply-chain security: `actions/checkout` v6.0.2, `actions/setup-go` v6.3.0, `goreleaser/goreleaser-action` v7.0.0, `astral-sh/setup-uv` v7.3.0.
- CI and release workflows now run `make all` instead of individual commands, ensuring CI matches local dev exactly.
- `make all` now includes `go vet` in its parallel targets.

### Fixed

- Fixed nil pointer dereference in MCP tool re-listing when `InitializeResult()` returns nil during a race with session initialization.
- Fixed data race between MCP `Connect()` and `ToolListChangedHandler` calling `InitializeResult()` concurrently; capabilities are now cached after connect.

## [0.26.1] - 2026-03-28

### Changed

- Regenerated model definitions with latest upstream data.
- Restored Python build optimizations: parallel test targets, lint coverage for testdata, and per-file-ignores in pyproject.toml.

### Fixed

- Fixed flaky `TestAnthropicLogin_EndToEnd` in CI: OAuth callback server now uses a dynamic port to avoid conflicts.
- Fixed Python 3.9 compatibility: replaced `datetime.UTC` with `datetime.timezone.utc` and `X | Y` type unions with `Optional[X]` across extensions and tests.
- Enforced Python ≥3.9 floor in pyproject.toml and documented the requirement.

## [0.26.0] - 2026-03-28

### Added

- `/reload` now also reloads MCP server configs from disk — adds new servers, removes deleted ones, and restarts changed ones.
- `/mcp` slash command to inspect configured MCP servers: shows connection status, transport, capabilities (resources, prompts), and a full list of exposed tools with descriptions. Available in both TUI and ACP modes.
- ACP: `session/resume` with a bare UUID (sent by Zed when opening a new window) now resolves the UUID to a session file and uses `flock` to detect if the session is active in another process; if locked, creates a fresh session instead of failing.

### Fixed

- ACP: `session/resume` rejected sessions stored in legacy directories (`~/.fir/agent`, `~/.pi/agent`) with "must be within sessions directory" error.

### Changed

- ACP `/session` command now uses Markdown lists for cleaner, more readable formatting.
- MCP server status now shows "connecting" instead of "disconnected" while a server is still establishing its connection.

## [0.25.0] - 2026-03-27

### Added

- Render thinking blocks in a rounded border frame instead of plain indented text.
- Unified OAuth callback server with server-side state validation, replacing per-provider callback implementations.
- MCP server status now shown in `/session` output.
- `merge-to-main` builtin skill.
- `tui.UI` interface extracted from interactive mode for cleaner abstraction.

### Fixed

- Session replay now renders tool calls and matches results to calls by ID.
- Show manual paste prompt immediately during OAuth login instead of waiting for callback timeout.
- Send `Chatgpt-Account-Id` header in OpenAI Codex `ListModels` requests.
- Provider usage backoff no longer compounds jitter, fixing ~2.5× growth per 429 instead of intended 2×.
- Snapshot streaming `AssistantMessage` in `Push` to prevent data race.
- Flaky OAuth callback server tests now use port 0 instead of hardcoded ports.

### Changed

- OAuth callback HTML page now has dark mode support and improved styling.
- Worktree prompt simplified for launching fir in new tmux windows.

## [0.24.0] - 2026-03-25

### Removed

- Removed scoped models feature (`/scoped-models` command, `ScopedModel` type, `ResolveModelScope`). Model cycling with `Ctrl+P` now always cycles through all available models.

### Added

- MCP channel server support: servers that advertise the `claude/channel` experimental capability can now push messages into the running session via `notifications/claude/channel` notifications. Channel messages are automatically injected into the agent conversation. The server's `channel_reply` tool works as a regular MCP tool with no special handling needed.
- Provider usage status bar now shows `⚠ rate-limited` or `⚠ stale` indicators when usage data cannot be refreshed due to API rate limits or fetch errors.
- Show a `⠋ Working...` spinner inside aside (and other hint-based extension tool) components while the tool call is in progress. Extensions can update the spinner text via `ctx.report_progress()` (e.g. "Calling Read...", "Synthesizing...").

## [0.23.0] - 2026-03-21

### Fixed

- ACP `session/list` now returns sessions from all projects when no `cwd` filter is given, matching the ACP spec. Previously it resolved to an empty/wrong directory.
- ACP `session/load` method is now handled, enabling session history loading in Zed. `session/resume` no longer replays history per the ACP spec.
- ACP debug log now dumps full JSON-RPC params instead of truncating to 200 chars.
- Doctor extension no longer crashes on `session_start` when params is `None`.
- Extension `tool_call` hook timeout is now activity-aware — the 30s deadline resets whenever the extension sends any message (request or response), preventing spurious timeouts for long-running tools like `aside` that make multiple bridge calls.
- Skills are now included in the system prompt even when a custom system prompt (`SYSTEM.md` / `--system-prompt`) is active; previously the custom override silently dropped the `<available_skills>` block.

### Changed

- Migrate Google Antigravity OAuth provider from Go core to a builtin Python extension (`antigravity_auth.py`), matching the earlier Gemini CLI migration pattern.
- Remove `google-antigravity` and `google-gemini-cli` from the built-in Go provider registry; both are now provided by builtin extensions.

### Added

- `aside` tool now accepts an optional `title` field on each tool call entry, shown in the TUI output header (e.g. `--- Bash: check go.mod ---` instead of `--- Bash ---`).

- `install` builtin extension — exposes package management as in-session slash commands (`/install`, `/uninstall`, `/packages`, `/update`) and AI tools (`install_package`, `uninstall_package`, `list_packages`, `update_packages`).
- `doctor` builtin extension — records tool errors and session failures to `~/.config/fir/doctor.jsonl`; exposes `doctor_query` and `doctor_summary` tools plus `/doctor` slash command for cross-session diagnostics.
- `session_end` event with `{reason, error}` payload emitted before `session_shutdown` on all exit paths (normal, error, reexec).
- `tool_execution_end` event now includes `error_text` when `is_error` is true.
- `docs/extension-protocol.md`: full wire-protocol reference covering transport, init handshake, tool calls, hooks, events, all ext→fir bridge methods, frontmatter, discovery/trust, and process lifecycle.
- `docs/extensions.md`: removed duplicated Protocol Reference section and stale Context Methods table; added cross-links to `extension-protocol.md` and `fir_ext.py`.
- `pkg/extension/sdk/python/fir_ext.py`: replaced terse module docstring with a self-contained protocol reference covering every message type, all bridge methods with exact params/responses, event table, and lifecycle notes.

## [0.22.0] - 2026-03-17

### Changed

- `plan-nudger`: escalate from plain reminder → warning steer → `[SYS_EXT]` prepend when `plan_completed` stalls across nudge cycles; ignore `next_update_in` hint while stagnating so the agent cannot delay its own intervention.

### Added

- `AGENTS.md`: explicit stuck-loop self-check rule (same command >5× without a file edit = rewrite from scratch).
- `shepherd/SKILL.md`: read-without-edit loop as a named intervention pattern.

## [0.21.0] - 2026-03-16

### Fixed

- `/schedule` entries now survive `/reexec`: `handleReexecCommand` previously called `CollectSessionData()` before emitting `session_shutdown`, so extension handlers that store data on shutdown (like the schedule extension) never ran in time. The new `ShutdownAndCollect()` on `Manager` fires `session_shutdown` first, waits for extensions to respond, then collects — matching the order extensions expect.

### Changed

- Renamed `batch_run` tool and `/batch` command → `aside` tool and `/aside` command. The new name reflects the unified concept: everything happens *off to the side*, ephemerally. Merged the old `/btw` side-question command into `/aside` (no tools = pure side query). Removed `batch.py` and `btw.py`, replaced with `aside.py`.

### Added

- `call_tool` bridge method: extensions can now call any registered tool (built-in, extension, or MCP) programmatically via `ctx.call_tool(name, params)` — results are returned directly and never enter conversation history
- `aside` builtin extension (`aside.py`): `aside` tool and `/aside` slash command for ephemeral side queries and multi-tool orchestration — uses `ctx.call_tool()` + `ctx.side_query()` to execute tools, collect outputs, and synthesise via a one-shot LLM call (replaces `batch.py` and `btw.py`)
- `pkg/pkg` package: `ParseSource`, `Clone`/`CloneRef`/`Pull`/`CurrentRef`, `ScanPackageResources`, and `Manager` (Install/Uninstall/Update/List/Resolve) for git and local package management
- `fir install <source> [--local]`, `fir uninstall <source> [--local]`, `fir packages [list|update]` CLI subcommands for external package management
- `GetGlobalPackages`, `GetProjectPackages`, `SetGlobalPackages` methods on `SettingsManager` for package list persistence
- `ResourcePackageResolver` interface in `pkg/resources`; installed packages now contribute skills, prompts, extensions, and themes automatically
- `GetPackageExtensionPaths`/`GetPackageThemePaths` on `ResourceLoader`; package extensions wired into extension discovery, package themes into theme search dirs
- `ExtraExtensionDirs`/`ExtraExtensionFiles` on `extension.SetupOptions`; `ConfigsFromFiles`/`DiscoverExtra` in `pkg/extension/discovery`
- `fir.json` package manifest format for declaring which resources a package exports
- `/btw <question>` slash command — ask a side question using the current session context; the Q&A is never added to history and works even while the agent is streaming
- `autoresearch` builtin extension: `run_experiment` tool (runs `autoresearch_bench.sh`, parses `METRIC name=value` lines), `log_experiment` tool (appends to `autoresearch.jsonl`), and `/autoresearch` slash command (experiment log summary)
- `autoresearch-create` builtin skill: sets up and drives an autonomous optimisation loop — benchmark, hypothesis, commit, run, keep/revert, repeat (inspired by [pi-autoresearch](https://github.com/davebcn87/pi-autoresearch))
- `/simplify [focus]` builtin extension — reviews recent git changes (staged, unstaged, or last commit) and asks the agent to apply simplifications across code reuse, quality, and efficiency; optional focus text narrows the review

### Changed

- Rename `ctx.btw()` → `ctx.side_query()` in the Python extension SDK — `side_query` matches the underlying RPC method name
- Freeze system prompt date per session — the `Current date:` line is now set once when the session starts, preventing cache invalidation at midnight
- Synthetic tool results for orphaned tool calls now use the assistant message's timestamp instead of `time.Now()`, making `TransformMessages` deterministic
- User text messages are now always serialized in block form for Anthropic, so `cache_control` breakpoints can be attached to all user messages (not just multi-block ones)
- Add `PrefixGuard` to the Anthropic provider — logs a debug warning when the serialized prefix changes between turns, helping detect cache-breaking regressions
- System prompt is no longer rebuilt before every turn — only on session creation and explicit actions (`/reload`, `/skill`), improving LLM provider prompt cache hit rates
- Extension auto-reload file watcher removed — use `/reload` to pick up extension changes explicitly

### Fixed

- Notify extension now includes the session name in the notification title (e.g. "fir — my-session")
- Extension manager re-emits `session_named` after `/reload` so reloaded extensions pick up the current session name
- OAuth token refresh errors are now propagated instead of silently swallowed — expired tokens produce actionable error messages (e.g. "OAuth token refresh failed for anthropic: …") instead of the generic "no API key for provider"
- All "no API key" error messages now include the underlying cause and guidance to run `fir login <provider>`
- Anthropic OAuth token refresh no longer sends `scope` parameter, which was causing `invalid_scope` errors and preventing auto-refresh
- ACP mode (Zed): auto-compaction failures are now shown to the user instead of being silently dropped
- builtin-skills test: add `autoresearch-create` to expected-skills allowlist
- Anthropic: `redacted_thinking` blocks (safety-filtered thinking, returned by Sonnet 4.6 and later) are now stored and passed back verbatim in multi-turn conversations, fixing a 400 error ("thinking blocks cannot be modified")
- `/schedule` countdown no longer disappears from the footer when other extensions call `set_status` — each extension now has its own status slot keyed by name
- ACP mode (Zed): inference errors (e.g. Bedrock API failures) are now shown to the user instead of being silently dropped
### Changed

- Dracula theme: brightened dim/muted text (status bar, tool output, markdown quotes/URLs, thinking text) for better contrast against the dark background

## [0.20.0] - 2026-03-13

### Added

- `Ctrl+N` keyboard shortcut for starting a new session (equivalent to `/new`)
- `OnPayload` hook on `StreamOptions` and `AgentLoopConfig` — lets callers intercept and mutate the raw request payload before each LLM call (all providers: Anthropic, Bedrock, OpenAI, Responses, Azure, Codex, Google, Gemini CLI, Vertex)
- Vertex AI API-key authentication: set `GOOGLE_CLOUD_API_KEY` to skip ADC and use the global Vertex AI Express endpoint
- Anthropic OAuth now uses a local callback server (port 53692) so the browser redirect is captured automatically; falls back to manual URL/code paste if the port is unavailable
- Anthropic OAuth scopes expanded: `user:sessions:claude_code`, `user:mcp_servers`, `user:file_upload`
- GitHub Copilot OAuth device-flow poll interval now applies a 1.2× initial multiplier and 1.4× slow-down multiplier; respects server-suggested intervals and surfaces descriptive errors
- Context overflow detection now recognises `model_context_window_exceeded` (z.ai non-standard finish reason)
- `claude-opus-4-6` and `claude-sonnet-4-6` context window corrected to 1 M tokens (was 200 K) across Anthropic, Bedrock, OpenAI-Codex, and OpenCode providers

### Changed

- System prompt now shows ISO date only (`Current date: YYYY-MM-DD`) instead of full local date-and-time string
- Anthropic OAuth token URL updated to `https://platform.claude.com/v1/oauth/token`
- GitHub Copilot OAuth device-flow and token-poll requests now use `application/x-www-form-urlencoded` bodies (was JSON)
- `claudeCodeVersion` bumped to `2.1.75`
- OpenAI Responses provider: `response.failed` error messages now include error code and detail fields
- OpenAI Responses provider: tool-result images are now inlined in `function_call_output` (not sent as a separate user message)
- OpenAI completions provider: assistant content is always a plain string (removed GitHub Copilot special-case array handling)

### Removed

- Fork feature (`/fork`, double-escape fork action, `ActionFork` keybinding)
- `doubleEscapeAction` setting — double-escape now always opens the tree selector
- `ActionToggleSessionNamedFilter` — dead action with no handler

### Fixed

- `/schedule` now uses `send_user_message("continue")` instead of `continue_session` to avoid errors on models that don't support assistant message prefill
- No longer creates `.fir/extensions/` directory in every project on startup

### Changed

- `make all` now runs `gofmt -s -w .` first, auto-formatting and simplifying all Go files in-place
- Extension status (e.g. `/schedule` countdown) now displays right-aligned on the pwd line instead of adding a third footer row
- `/session` command now shows current model and configured MCP servers
- Bash tool description now includes the current OS/arch (e.g. `darwin/arm64`) so the model knows the platform
- **Breaking:** `pkg/core` renamed to `pkg/session`; old `pkg/session` (persistence) moved to `pkg/session/store`
- **Breaking:** `pkg/core/compaction` moved to `pkg/compaction` (top-level)
- Split `pkg/ai` into sub-packages: `ai/jsonparse`, `ai/ratelimit`, `ai/overflow`, `ai/envkeys`
- Moved bash execution to `pkg/exec` (was `pkg/core/bashexec.go`)
- Moved clipboard image reading to `pkg/resources/clipboard` (was `pkg/core/clipboardimage.go`)
- Fixed `pkg/tui` test-time dependency on `pkg/modes/interactive/components`

### Fixed

- ACP: advertise `loadSession: true` in agent capabilities so Zed shows session history for fir

### Added

- `/session` now shows the current mode, model, and configured MCP servers
- Built-in PTY driver (`pkg/ptydriver`) — Go-native terminal multiplexer for agent-to-agent orchestration without requiring tmux
- `fir pty` subcommand — CLI for managing PTY sessions (serve, new, send, capture, wait, list, kill, etc.)
- `auto-helpers.sh` for shepherd and tmux-driver skills — auto-selects tmux or built-in PTY driver
- `pty-helpers.sh` — drop-in tm-* command replacements using `fir pty` backend
- Read tool: stream only needed lines when offset/limit are set instead of reading entire file into memory
- Compaction: `maxContextTokens` setting — hard token cap that triggers compaction regardless of fill ratio
- Plan nudger reads `next_update_in` from plan metadata — lets the LLM hint how many turns until its next plan update instead of the fixed 5-turn default
- Forward plan metadata to extensions via `session_update` events

### Removed

- Remove unused `CopyToClipboard` and helpers (dead code)

### Fixed

- Clear fully-completed plans immediately at the start of the next turn instead of waiting until the turn finishes
- Fix data race in `Editor.SetFocused` — acquire mutex to prevent concurrent read from `Render`

## [0.19.3] - 2026-03-09

### Fixed

- Fix plan not being cleared when starting a new session with `/new`

### Fixed

- Fix `fir update` downloading wrong platform binary — remove overly broad filter that bypassed OS/arch matching

## [0.19.2] - 2026-03-09

### Fixed

- Fix `fir update` on ARM devices (RPi) — rename asset from `arm6` to `armv6` to match go-selfupdate's expected naming convention

## [0.19.1] - 2026-03-09

### Changed

- `make publish` no longer builds or uploads assets locally — just pushes the tag and lets GoReleaser CI handle builds and releases

### Fixed

- Fix `TestSSEClient_Stream_ContextCancellation` hanging in CI by calling `CloseClientConnections` before `Close`

## [0.19.0] - 2026-03-09

### Added

- Extension frontmatter supports `events` and `commands` fields for lazy loading — extensions declare what they subscribe to without being started
- Test validates that each builtin extension's frontmatter declares all its `@fir_ext.on()` events and `@fir_ext.command()` commands
- Runtime frontmatter validation: after handshake, extensions with mismatched frontmatter get a warning and an offer to auto-fix the file

### Changed

- Parallelize extension process startup and handshakes, reducing startup time by ~50% when multiple extensions are active
- Add mutex to `SessionBridge` to protect concurrent tool registration during parallel extension startup
- Extensions that declare `events` in frontmatter are now started lazily on first matching event, reducing startup from ~760ms to ~30ms with default extensions

## [0.18.0] - 2026-03-09

### Added

- `/schedule` extension (`.fir/extensions/schedule.py`): defer agent continuation to a future time with live countdown status (`/schedule 45m`, `/schedule 2pm`, `/schedule cancel`)
- `/schedule` now supports multiple concurrent scheduled tasks, each with a unique ID (e.g. `[s1]`, `[s2]`); use `/schedule cancel <id>` to cancel a specific task or `/schedule cancel all` to cancel all
- `/schedule` now accepts an optional user message after the time argument (e.g. `/schedule 45m run the tests`); when present, the message is sent as a user turn instead of a bare continue
- `/new` command now accepts an optional `<name>` parameter to name the session on creation (e.g. `/new my-feature`)
- Demo/test extensions (`hello`, `demo`) are now marked with `demo: true` frontmatter and skipped during discovery unless explicitly listed in the extension allowlist
- Extensions auto-reload when their files are created, modified, or removed; interactive mode shows a status message on reload
- Extension bridge: `continue_session` method lets extensions call `session.Agent.Continue()` without injecting a message (`ctx.continue_session()` in Python SDK)
- Extensions can now use `deliver_as` option in `send_message` and `send_user_message` to steer or follow-up the agent directly
- New `session_update` event emitted to extensions on session state changes (plan updates, session naming)
- Plan nudger extracted from core into built-in extension (`plan_nudger.py`)
- Plan metadata: optional `metadata` key-value pairs (max 5 keys, 80-char values) shown in plan header — useful for fleet access info like session name, worktree path, attach command
- Plan title: optional `title` parameter on the plan tool, shown in the plan header and footer status bar
- `pkg/ai/ratelimit.go`: shared rate-limit detection utility — `RateLimitInfo`, `DetectRateLimit(msg)`, `IsRateLimitText(text)`, `ExtractRetryDelayFromText(text)`; `google_gemini_cli.go` refactored to delegate to the shared helpers
- Session listing speed: metadata sidecar cache (.jsonl.meta.json) eliminates full file reads on warm runs; parallel 8-worker loading; top-200 filename pre-sort caps cold-cache I/O; dropped AllMessagesText from search (ID + Name + FirstMessage + Cwd)
- `make publish` target to create GitHub releases marked as latest with cross-compiled binaries
- `make deploy` target to push binaries directly to Tailscale hosts via scp

### Changed

- Replace `Tools []AgentTool` with `*ToolSet` (ordered map keyed by name) in `AgentState` and `AgentContext`, making duplicate tool names structurally impossible
- Removed unused slash commands: `/hotkeys` (alias for `/help`), `/fork` (available via keybinding), `/copy` (copy last message to clipboard)
- Removed `/clear` slash command (use `/new` instead)
- Plan nudger now triggers on: 20 turns without an update, 2 minutes without an update, or when the agent stops with incomplete plan entries (compels continuation)
- Upstream sync to c99b9940: Mistral migrated to `mistral-conversations` API; added `opencode-go` provider; Sonnet 4.6 adaptive thinking in Bedrock; `skip_thought_signature_validator` for Gemini 3 unsigned tool calls; TextSignatureV1 with phase support; `ReasoningEffortMap` for per-model effort mapping; Groq qwen3-32b reasoning effort clamping; gpt-5.4 models; claude-sonnet-4-6 Antigravity; gemini-3.1-flash-lite-preview; provider fallback for unknown model IDs; `UnregisterProvider` and `ResetProviders` for dynamic provider lifecycle
- Upstream sync: trimmed tracked files from 580 to 48 (AI layer, providers, oauth, agent loop, model/prompt core only); dropped TUI, tools, interactive components, and other diverged layers
- Added PROJECT_WATCH.md for lightweight tracking of aider, goose, cline, and claude-code

### Removed

- Dead `EventBus` code from `pkg/core`

### Fixed

- Extension discovery now requires comment frontmatter (`# ---`); files without it (e.g. test scripts) are skipped, fixing a 5-second startup delay caused by `schedule_test.py` handshake timeout
- Move `schedule_test.py` out of `builtin_extensions/` to `pkg/resources/testdata/` so it is not embedded or discovered at runtime
- Fix ACP test `greet-ext.py` missing comment frontmatter, causing discovery to skip it after the frontmatter-required change
- Fix duplicate tool registration on extension reload (`/reload` and auto-reload) causing API "tools: Tool names must be unique" errors
- `Agent.Continue()` now resumes after an Escape-interrupted assistant response by injecting a synthetic "continue" user message, instead of returning an error
- Share single `AuthStorage` instance across all ACP sessions instead of creating duplicates per session; login/logout changes are now immediately visible without `Reload()`
- Fix MCP server subprocess leak when resuming an ACP session with a duplicate ID — `mcpManager.Close()` was missing from cleanup
- Handle `filepath.Abs` error in ACP `ResumeSession` instead of silently discarding it
- Plan tool no longer rendered as raw JSON in the TUI — shows a compact summary (title + done/in-progress/pending counts) instead of the full argument dump
- Plan tool: stale plans no longer cleared after a turn where the model updated the plan
- tmuxspinner now clears appended session name on `/new`, session switch, and `/reexec`

### Refactored

- Phase 7: split `pkg/modes/interactive/mode.go` (3308 lines) into `mode.go` (lifecycle), `commands.go` (slash commands + handlers), `selectors.go` (selector overlays), `events.go` (agent events + chat)
- Phase 7: split `pkg/modes/acp/acp.go` (1690 lines) into `acp.go` (core), `methods.go` (RPC handlers), `tools.go` (tool builders)
- Extract `resolveAgentDir()` helper in ACP mode — replaces 5 duplicated `DefaultAgentDir` + env-override blocks
- Move `pkg/core/tools` to `pkg/agent/tools` — tool implementations depend only on `pkg/agent`, `pkg/ai`, `pkg/log`; no core dependency
- Extract `footerdataprovider.go` from `pkg/core` to `pkg/modes/interactive/`
- Extract `bashexec.go` from `pkg/core` to `pkg/platform/`
- Extract `pkg/auth` from `pkg/core` — credential/OAuth storage as a standalone leaf package
- Extract `pkg/config` from `pkg/core` — settings, config value resolution, and defaults as a standalone leaf package
- Extract `pkg/models` from `pkg/core` — model registry and resolver as a standalone package
- Extract `pkg/session` from `pkg/core` — session persistence (save/load/list/tree) as a standalone package
- Extract `pkg/msg` from `pkg/core` — shared message types (branch summary, compaction summary, custom messages)
- Extract `pkg/resources` from `pkg/core` — resource loader, skills, builtin extensions, frontmatter, prompt templates, system prompt, slash commands

## [0.17.0] - 2026-03-06

### Added

- `/update` slash command: update fir to the latest version in-place and automatically restart the session
- OpenAI Responses API: `code_execution` server tool setting now enables the hosted shell tool (`container_auto`), with streaming support and multi-turn replay

### Fixed

- Skill commands setting now actually works: toggling it off hides `/skill:*` commands from autocomplete and prevents expansion
- 256-color fallback: dark background colors (toolPendingBg, customMessageBg, etc.) no longer map to saturated blue/red/green; they correctly fall back to dark grays

## [0.16.2] - 2026-03-06

### Changed

- Plan tool prompt rewritten to be directive ("MUST") with a concrete 3-step threshold

## [0.16.1] - 2026-03-06

### Changed

- Plan tool description now instructs the agent to create plans proactively at the start of multi-step tasks

## [0.16.0] - 2026-03-06

### Added

- Hot-reload via `/reexec` now preserves message queue and pending editor input
- Models ordered by SWE-bench Verified score in the model selector; scores are fetched live from the official leaderboard during `make generate-models` with curated baselines as fallback; unbenched models inherit scores from their family lineage (+0.1 bump, shown as `[SWE:~N%]`); `[SWE:N%]` badge shown per model in the selector list
- Session files now persist plan state (`plan_update` entries in JSONL); plan is restored automatically on session resume
- Auto-clear plan after the next user interaction completes, preventing stale plans from persisting across turns
- Plan visualization in TUI mode: plan entries are shown inline and updated live; toggle with `Ctrl+R` or `/plan` command (starts hidden, footer always shows progress)
- GPT-5.4 and GPT-5.4 Pro model support for OpenAI and Azure providers

### Removed

- Removed RPC mode (`--output-format rpc`); use ACP mode for programmatic integration

### Fixed

- `TestLoadBuiltinSkills_ReturnsExpectedSkills` now includes `skill-updater` in the expected set

## [0.15.0] - 2026-03-06

### Added

- Plan progress tracking in ACP mode: clients (e.g. Zed) see live tool execution status as plan entries
- Individual server tool toggles in `/settings`: web search, web fetch, code execution

### Changed

- Auto-compact is now a 3-way toggle: `client` → `server` → `off` (merges server compaction into existing setting)

## [0.14.1] - 2026-03-05

### Fixed

- Deduplicate OAuth auth URL display so it renders once instead of twice

## [0.14.0] - 2026-03-05

### Added
- Gemini 3.1 Flash Light enabled in Google, Google Vertex, Google Cloud Code Assist, and Google Antigravity OAuth providers
- Extensions can now constrain where they run via comment frontmatter (`# mode:` / `# modes:`), e.g. `tui`, `text`, `json`, `rpc`, and `acp`
- Updated notify and tmuxspinner extensions to be constrained to TUI mode
- Anthropic server-side tool/compaction capabilities are now model metadata (`Model.ServerTools`, `Model.Compaction`) populated by model generation and configurable in custom `models.json` definitions/overrides
- Anthropic server-side tools support: `web_search`, `web_fetch`, and `code_execution` can be enabled via `serverTools` setting; also supports raw type identifiers for newer versions with dynamic filtering
- Anthropic server-side context compaction via `serverCompaction` setting for long-running conversations
- `fir extensions [list]` and `fir extensions install <name>` CLI subcommands to list and install builtin extensions, mirroring the existing `fir skills` commands

### Changed
- Bedrock provider now uses the AWS SDK for Go v2 (`BedrockRuntime.ConverseStream`) instead of raw HTTP+SSE, enabling proper SigV4 signing, credential resolution (profiles, IAM, IRSA, ECS), and region handling

### Fixed
- Bedrock bearer token auth now sends the AWS_BEARER_TOKEN_BEDROCK value instead of the "<authenticated>" placeholder
- `/reload` now re-applies extension allowlists from current settings and `--extension` flags before restarting extensions, so removed names are actually disabled without restarting fir

### Changed
- `/reexec` now accepts an optional binary path (`/reexec [path]`) to exec a specific build while preserving the active session
- `/session` now includes the list of enabled extensions in both interactive and ACP modes

## [0.13.0] - 2026-03-03

### Added
- Local usage tracking: CLI flags, slash commands, tool use, session types, and modes are tracked in `~/.fir/agent/usage.json` (new `pkg/usage` package)

### Changed
- Rename `overseer` skill to `shepherd`
- Adopt `creativeprojects/go-selfupdate` for release detection and binary self-update, replacing custom HTTP download, checksum verification, and platform-matching code

### Fixed
- Fix ANSI escape sequence corruption in tmux: editor border lines no longer repeat per-character SGR color escapes; the entire border is now colored as a single string, matching DynamicBorder behavior

## [0.12.0] - 2026-03-03

### Added
- `--login <provider>` CLI flag for interactive OAuth login, used by ACP terminal auth so clients like Zed can spawn a terminal for the login flow
- ACP auth: terminal auth methods for all OAuth providers; when the client advertises `_meta["terminal-auth"]` capability (like Zed), auth methods include `_meta["terminal-auth"]` with command/args so the client spawns `fir --login <provider>` in an interactive terminal (matches Claude Agent's pattern)
- Local copy of ACP auth-methods RFD spec in `docs/acp-spec/rfd-auth-methods.md`
- Builtin `self` skill documenting fir configuration, modes, auth, extensions, skills, and full `settings.json` reference; kept in sync by tests that reflect on the `Settings` struct and parse the example JSON
- Builtin extensions: extensions in `builtin_extensions/` with `# --- / builtin: true / # ---` comment frontmatter are embedded in the binary and auto-discovered at lowest priority (shadowed by global/project extensions)

### Fixed
- Fix ANSI escape sequence corruption in tmux: only emit OSC 8 hyperlink reset on lines that contain hyperlinks, avoiding tmux OSC parsing issues that caused `8;2;R;G;Bm` fragments to appear as visible text in border lines
- ACP OAuth: GitHub Copilot and other device-code providers now work via `authenticate` — removed incorrect `UsesCallbackServer()` gate that blocked non-callback providers, added `OnPrompt` callback for providers that need it
- ACP OAuth: all OAuth providers now offered as `agent` type (not `terminal`) so clients without terminal-auth can still trigger the flow
- ACP auth: model registries are now refreshed after successful OAuth or env var authentication so newly available models appear immediately
- ACP auth: provider list is now stable-ordered (OAuth providers sorted by ID); previously map iteration caused random reordering on each initialize
- ACP auth: env_var auth methods hidden when client supports terminal-auth (e.g. Zed) since Zed renders them as non-functional buttons
- ACP auth: prompt errors now surface as JSON-RPC errors (AUTH_REQUIRED -32000 for auth failures) instead of being silently swallowed
- ACP auth: tests no longer trigger real Anthropic OAuth network calls
- ACP OAuth authentication: `--login` now saves credentials to the correct path (`auth.json`) so ACP mode can find them after terminal auth completes
- Google OAuth (Antigravity/Gemini CLI) and OpenAI Codex: no longer shows "Paste the redirect URL" prompt when browser callback succeeds; manual input is deferred 3 seconds, giving the browser flow time to complete first

## [0.11.0] - 2026-03-02

### Added
- Session `command` entry type records every slash command (and bash invocation) for audit/metering; entries are written to the JSONL session file but never included in the LLM context
- `AgentSession.RecordCommand` / `SessionManager.AppendCommandEntry` — new API to persist command audit entries
- `ModelRegistry.AddModel` — inject a model by value (useful for tests and dynamic registration)
- Extensions can now register slash commands via `InitResult.Commands`; users type `/name [args]` in the TUI and fir dispatches `hook/command` to the owning extension, showing any returned message; Python SDK gains a `@fir_ext.command()` decorator
- ACP session resume now replays full conversation history (user messages, assistant text/thinking, tool calls with results) to the client via session update notifications, so past sessions are fully visible in the client UI

### Fixed
- Bump `SDKVersion` to 2 so `fir_ext.command()` is actually extracted to the cache; without this, extensions crashed with `AttributeError` and extension commands were silently skipped
- ACP `session/resume` response now includes `configOptions` (thinking level, model selectors) matching `session/new` behavior
- `session_named` extension event emitted when session name changes or a named session is loaded; tmuxspinner extension now updates the tmux window name to match the session name
- ACP mode: fix race where `available_commands_update` notification was sent before the `session/new` response, causing clients to drop all slash commands; use a `writeNotifier` to defer notifications until after the response is flushed
- ACP mode: restore extension slash commands — `sendAvailableCommands` now includes extension-registered commands and `handleSlashCommand` dispatches them via `Manager.DispatchCommand`
- `SwitchSession` (`/resume`) now restores the model recorded in the resumed session, not just the thinking level
- tmuxspinner: session name now appended to the original window name rather than fully replacing it (e.g. `bash fix-bug ⠋` instead of `fix-bug ⠋`)
- tmuxspinner: spinner not always stopped on exit — restore window name immediately in `stop()`, add `atexit`/`SIGTERM` handlers as safety net, and add 250ms grace period in `Manager.Stop()` so extensions can process `session_shutdown` before being killed
- tmuxspinner: no longer renames the tmux window when fir runs as a subprocess (e.g. ACP mode) — checks for a controlling terminal via `/dev/tty` before activating

## [0.10.0] - 2026-03-02

### Added
- Restore `--extension <name>` / `-e <name>` CLI flag for filtering extensions by name (repeatable; merged with `settings.json` "extensions" list)
- `SetupOptions.EnabledNames` — allowlist of extension names; when non-empty only matching extensions are started
- `Manager.AllowedNames` — allowlist checked in `startOne`; skips extensions not in the list
- Sub-directory support for extension discovery: a directory inside `.fir/extensions/` (or `~/.config/fir/extensions/`) is treated as an extension whose name is the directory name; entry point is resolved as `main`, `main.py`, `main.sh`, `<dirname>`, `<dirname>.py`, `<dirname>.sh`, or the first executable found alphabetically
- `resolveEnabledExtensions()` in `cmd/fir/app.go` and `pkg/modes/acp/acp.go` merges settings + CLI flags into the enabled-names list
- `EnabledExtensions []string` restored to `acp.Options`; wired through to `extproc.Setup()`

### Removed
- Go-based compiled-in extension system (`pkg/extension/`, `pkg/extensions/`) — replaced by the stdio-based extproc system exclusively
- `pyrightconfig.json` — replaced by ty configured in `pyproject.toml`
- `sandbox` extension (incomplete framework with no real OS-level enforcement)

### Added
- `SetupOptions.TrustStorePath` — overrides default trust-store path; avoids polluting `~/.config/fir/` in tests
- `TestSetupHookToolCall` — Go integration test for `hook/tool_call` through `extproc.Setup()`
- `pkg/extproc/session_bridge.go` — `SessionBridge` implements `BridgeAPI` on `*core.AgentSession`, replacing the removed `ExtProcAdapter`
- `pkg/extproc/setup.go` — `Setup()` + `SetupResult` wire extproc extensions into a session without the old Go extension layer
- `Manager.SetNotifyFn` / `Manager.SetSetStatusFn` — lets modes hook UI callbacks into extproc bridges
- `demo.py` example extension covering every extproc API method and all ten lifecycle events; blocks tools prefixed `"blocked:"` via `hook/tool_call`
- `demo_ext_test.py` — 27 protocol-level Python tests for `demo.py` driven by `FakeFir` in-memory JSON-RPC server
- `demo_integration_test.go` — 19 Go e2e tests spawning the real `demo.py` via a background pump goroutine
- `Context.send_user_message()` added to the Python SDK (was missing; bridge already handled it)
- Python static checks: `make lint-python` runs ruff + ty; `make test-python` runs all Python tests
- Python SDK: `ReadStream`/`WriteStream` protocols replacing `IO[str]`, enabling simple test fakes
- Unified Python tooling config in `pyproject.toml` (ruff + ty) — removed separate `ruff.toml` and `ty.toml`
- Python extension tests moved from `.fir/extensions/` to `pkg/extproc/sdk/python/`
- `/reload` now reloads extproc extensions — re-discovers `.py`/`.sh` files without restarting the session
- External process extensions: write extensions in any language communicating via JSON-RPC 2.0 on stdio
- External process extensions: `notify` and `set_status` calls configurable `NotifyFn`/`SetStatusFn` on Bridge
- External process extensions: `Manager.ConfirmFn` for interactive trust prompts
- External process extensions: `CallHook` fans out concurrently across all bridges
- E2E: proper Go test suite in `tests/e2e/` — 48 test cases with embedded mock OpenAI SSE server
- ACP: `/skills` slash command — list and install builtin skills
- Skills: `builtin: true` frontmatter — only embedded skills get binary distribution

### Fixed
- Paste image (Ctrl+V): macOS `osascript` clipboard script now works — fixed three bugs: `NSPasteboardTypePNG`/`NSBitmapImageFileTypePNG` AppleScript constants caused "plural class name" syntax errors (replaced with string literals `"public.png"`/`"public.tiff"` and integer `4`); `do shell script "mktemp"` failed inside ASObjC scripts (temp file now created in Go); `properties:` is a reserved AppleScript keyword (escaped as `|properties|:`)
- Python SDK: `_workers` thread list now pruned after every 100 entries to prevent unbounded growth in long-running sessions
- `hook/tool_call` wired for extproc extensions in `pkg/extproc/setup.go`
- `handleOutbound` in demo integration test released `rec.mu` before pipe write (prevented `waitOutbound` timeout)
- `doInit` in demo integration test uses constant ID 0 instead of resetting mutable `nextID`
- `Context.set_model()` now returns `bool` (was `None`); surfaces `ok` field from response
- `Context.send_message()` now uses correct field names (`custom_type`/`content`/`display`); was `role`/`content`
- Event handlers in `fir_ext.py` dispatched in worker threads — prevents deadlock when handlers call `ctx.xxx()`
- `notify.py`: writes to `/dev/tty` directly instead of stderr to avoid capture by the extproc pipe
- Python extensions silently skipped: `ConfirmFn` never wired; now auto-trusts with stderr notice
- Python extensions never received `session_start` / proper `session_shutdown`; fixed via `EmitSessionStart()`/`EmitSessionShutdown()`
- `settings.json` stale `extensions` array removed
- Bash command color: `CLICOLOR=1` added to color-forcing env vars for macOS BSD tools
- `gh api` calls in update check strip `CLICOLOR_FORCE`/`FORCE_COLOR` to prevent ANSI in JSON
- Clear command status TUI when user submits new input
- `Manager.Reload` passes context as parameter instead of storing in struct
- `/reload` no longer calls `addExtensionTools` twice
- ACP: `/skills` output uses markdown table

### Changed
- Renamed `pkg/extproc` → `pkg/extension` — the package name now matches the user-facing concept; import path is `github.com/kfet/fir/pkg/extension`
- Python SDK: `Callable` import moved to `TYPE_CHECKING`; `id` params renamed to `msg_id`; modernised annotations
- E2E skill reduced to ~130 lines running `make test-e2e`
- Skills: `builtin: true` frontmatter distinguishes distributable from project-only skills
- Refactor: `.fir/skills` is a symlink to `pkg/core/builtin_skills` — single source of truth
- Refactor: `StripAnsi`/`AppendColorEnv` consolidated into `pkg/core/tools/ansi.go`
- Theme: dark theme `toolOutput` color brightened from `#808080` to `#b0b0b0`

## [0.9.0] - 2026-02-28

### Added
- Debug logging via `--debug` flag or `FIR_DEBUG=1` env var — writes timestamped debug messages to stderr without interfering with stdout protocols (RPC, ACP, JSON); instrumented in all modes (ACP, RPC, print, interactive)

### Fixed
- ACP: MCP server failures are now non-fatal — session starts without the failed server's tools and the error is reported to the client as an agent message
- ACP: `session/prompt` errors (e.g. no model selected, API key missing) now return JSON-RPC error responses instead of silently returning `end_turn` with no content — fixes "immediate return with no response" in Zed
- MCP: tool names are now sanitized to match LLM provider constraints (`^[a-zA-Z0-9_-]{1,128}$`) — fixes Anthropic 400 errors when MCP server/tool names contain dots or other special characters
- Interactive: Escape key now dismisses command status messages (e.g. `/queue` output)
- ACP: assistant responses now always reach the client — when a provider returns the full response without streaming deltas, the complete text is sent on message_end as a fallback
- ACP: error messages from the LLM (e.g. API failures) are now forwarded to the client instead of silently swallowed

### Changed
- Skills: all skills made project-independent — removed hardcoded paths, use `$PROJECT_ROOT` and `$SKILL_DIR` variables
- Skills: extracted reusable bash snippets into `scripts/` directories (monitor/snapshot.sh, notify/notify.sh)
- Skills: fixed typo in work skill description

### Fixed
- Interactive: split `statusContainer` into separate `activityContainer` (spinners) and `commandStatusContainer` (command results) so they no longer overwrite each other
- MCP: `Manager.Reload` is now safe for concurrent calls — serialised by an internal `reloadMu` mutex
- MCP: `Manager.Status()` now reflects post-startup server disconnections — `Connected` becomes false and any error is recorded via a background `session.Wait()` goroutine
- MCP: `Manager.Reload` now deletes servers from `m.subscribed` to prevent a minor memory leak when servers are removed from the config
- MCP: `WatchConfig` stop semantics documented as best-effort in the function comment

### Added
- Built-in skills: 10 portable skills (overseer, research, review, fix, loop, monitor, notify, tmux-driver, claude-usage, skills) embedded in the binary, loaded as `source=builtin` with lowest priority
- `fir skills [list]` CLI subcommand lists all loaded skills with name, source, and description
- `fir skills install <name> [--user] [--force]` extracts a builtin skill to project or user directory
- `/skills` slash command lists loaded skills inline; `/skills install <name>` extracts to project dir
- `/queue` slash command shows the follow-up message queue with 1-based numbered previews; `/dequeue [N]` removes a single item by index (existing Alt+Up restores all as before)
- MCP: hot reload — `WatchAndReload` watches `mcp.json` for changes and incrementally starts/stops servers; new servers connected, removed servers closed, changed servers restarted, unchanged left alone
- MCP: `NewToolServer` exposes fir `agent.AgentTool` values as an MCP server, enabling external MCP clients to call fir's tools
- MCP: `CompletePromptArg` and `CompleteResourceURI` helpers expose MCP argument completions for interactive use
- MCP: handle `AudioContent`, `ResourceLink`, and `EmbeddedResource` content types from MCP tool results (rendered as structured text)
- MCP: debug wire-level transport logging when `verbose=true` (`LoggingTransport` wraps all transports)
- MCP: `Manager.Status()` reports per-server connection health (connected/disconnected/error)
- MCP: keepalive ping every 30 s to detect dead server connections automatically
- MCP: `MergeConfigs`, `LoadDefaultConfigs`, `DefaultConfigPaths` — load and merge user (`~/.fir/mcp.json`) and project (`.fir/mcp.json`) configs with project taking precedence
- MCP: implement elicitation support; set `Manager.ElicitationFn` to handle `elicitation/create` requests; defaults to graceful decline for headless sessions
- MCP: implement `sampling/createMessage` support; set `Manager.SamplingFn` (or use `NewSamplingFn`) to let MCP servers request LLM calls through fir
- MCP: expose MCP prompt templates as `list_prompts` and `get_prompt` tools per server (text, image, embedded resource content)
- MCP: subscribe to resources on servers that support it; `OnResourceUpdated` callback fires when a subscribed resource changes
- MCP: expose MCP resources as `list_resources` and `read_resource` tools per server (text + blob content supported)
- MCP: support SSE (`"sse"`) and streamable HTTP (`"streamable"`) transports via `transport` and `url` fields in `mcp.json`
- MCP: receive and route server log messages through slog at the appropriate level; request `debug` level when verbose, `warning` otherwise
- MCP: advertise filesystem roots to MCP servers via `roots` field in `mcp.json`; defaults to process working directory
- MCP: handle paginated tool lists via the SDK iterator (fixes silent tool truncation on servers with many tools)
- MCP: handle dynamic tool list changes (`ToolListChangedHandler`) and forward progress notifications to tool callbacks

### Fixed
- MCP: `ToolListChangedHandler` no longer races on `m.OnToolsChanged`; stale-session guard prevents old sessions from overwriting tools after a hot reload
- MCP: removed duplicate `serverConfigEqual` helper; `Reload` and `WatchAnd- Auto-resume agent after both `/compact` (manual) and auto-compaction when there is pending work (unanswered user message, unprocessed tool result, or pending tool executions). Shows "Working..." spinner and resumes seamlessly. Unified handling: if cancelled, show status and stop; if pending work, show "Working..." and resume; otherwise show completion status.
- Overseer skill: each fleet now gets its own git worktree + branch (`fleet/<session>`); all agents work inside it
- Overseer skill: auto-resume mid-task agents after `/compact` or rate-limit pause with `"Continue."`
- Overseer skill: recommend cheap model (Haiku) since it doesn't write code
- Overseer skill: adaptive poll frequency — slows down at 60%+ usage to conserve tokens
- Overseer skill: snapshot each agent before rate-limit escape for clean resume on wakeup
- Overseer skill now watches for both hourly and daily limits

## [0.8.0] - 2026-02-26

### Added
- MCP client support: configure external MCP servers in `.fir/mcp.json`; tools appear alongside built-in tools; ACP mode accepts `mcpServers` in `session/new`

## [0.7.0] - 2026-02-25

### Fixed
- Kitty keyboard protocol now detected inside tmux when outer terminal is Ghostty (via `GHOSTTY_BIN_DIR`) or WezTerm (via `WEZTERM_EXECUTABLE`), enabling shift+enter for newline insertion in tmux sessions. modifyOtherKeys is skipped in this case because tmux mangles shift+enter into ctrl+j in modifyOtherKeys mode.
- Shift+Enter no longer fires the "follow-up" action on terminals that send `\x1b\r` for shift+enter (legacy terminals and tmux without modifyOtherKeys pass-through). `CustomEditor` was consuming `\x1b\r` as `alt+enter` (ActionFollowUp) before the editor's built-in legacy newline handler could see it; the fix passes `\x1b\r` directly to the editor in both Kitty and non-Kitty modes. Terminals with modifyOtherKeys support continue to use the unambiguous `\x1b[27;3;13~` sequence for alt+enter.
- Ctrl+C and Ctrl+D now work correctly inside tmux with `extended-keys always` — tmux's default `extended-keys-format xterm` sends modifier keys as `\x1b[27;mod;key~` (modifyOtherKeys) for plain letters too, which `MatchesKey` now handles.
- Shift+Enter now correctly inserts a newline again. The fix is two-pronged:
  - `modifyOtherKeys` level 2 (`\x1b[>4;2m`) is enabled for xterm/iTerm2-compatible terminals, sending `\x1b[27;2;13~` for Shift+Enter.
  - The Kitty keyboard protocol (`\x1b[>1u`) is enabled for Ghostty, WezTerm and Kitty terminals (detected via `TERM_PROGRAM`/`KITTY_WINDOW_ID`), sending `\x1b[13;2u` for Shift+Enter.
- `MatchesKey` now correctly parses `\x1b[13;2~` (CSI-tilde shift+enter variant) via the Kitty sequence parser (`funcCodes[13]=cpEnter`); the editor's hardcoded special-case for that sequence is removed.

### Changed
- Extension conflict resolution: tools, commands, and flags now use first-registration-wins (project-local extensions take precedence over global ones).
- Duplicate extension commands now log a warning and are skipped instead of silently overwriting the previous registration.

### Added
- New skill - shepherd (formerly overseer) - shepherds a fleet of agents to perform a task

## [0.6.0] - 2026-02-24

### Added
- Dev version tagging: non-release builds now show `0.5.0-dev+abc1234.dirty` instead of bare version, making it easy to identify exact commit and dirty state.
- `/changelog` now includes unreleased changes at the bottom.
- `/reexec` slash command: re-execs into the current binary preserving the active session, useful for picking up a rebuilt binary or testing a different branch.
- Queue indicator in footer: shows `📬 N queued` when follow-up messages are waiting while the agent is streaming.
- Line prompt `⟩ ` displayed at the start of the editor input box.
- `/changelog` output now uses theme colors: version headers in `mdHeading`, section names colored by type (Added=success, Fixed=accent, Changed=warning, Removed=error), styled `•` bullets, and dim rule borders at start/end.

### Fixed
- Messages submitted (Enter) while the agent is streaming are now queued as follow-ups instead of being silently dropped.
- `fir update` now self-updates on macOS (previously printed a "use `brew upgrade fir`" stub and exited).
- Update notice no longer suggests `brew upgrade fir` on macOS; shows `fir update` on all platforms.

## [0.5.0] - 2026-02-24

### Added
- `fir update` subcommand: on Linux/RPi downloads the latest release binary from GitHub and atomically replaces itself; on macOS prints instructions to use `brew upgrade fir`. For private repos, falls back to the `gh` CLI for authentication.
- Startup version check: async background check against GitHub Releases (24-hour cache); in interactive mode the notice appears inside the TUI at startup; in print mode it prints to stderr after the response — `brew upgrade fir` on macOS, `fir update` on Linux.
- `pkg/update`: new package with `CheckLatest` (cached), `FetchLatest` (HTTPS), `FetchLatestOrGH` (HTTPS → gh fallback), `SelfUpdate` (HTTPS → `gh release download` fallback), `CurrentPlatform`, `UpdateNotice`, `IsNewer`, and `HasGH`.
- GoReleaser config (`.goreleaser.yaml`): cross-compiles for darwin/arm64, darwin/amd64, linux/amd64, linux/arm64, linux/arm6; generates `checksums.txt`; pushes Homebrew formula to `kfet/homebrew-fir` tap.
- GitHub Actions: `release.yml` runs GoReleaser on `vX.Y.Z` tag push; `ci.yml` runs vet + tests on push/PR.
- `install.sh`: platform-detecting install script; tries `gh release download` first (private repo support), falls back to `curl`/`wget`.
- Help text: `fir update` now shown in usage and examples.
- ACP mode: `/share` command creates a secret GitHub Gist and returns both the raw gist URL and a `https://gistpreview.github.io/?{id}` preview link.
- ACP mode: `/export` command exports the session to an HTML file (usage: `/export [path]`).
- Built-in Dracula theme (`--theme dracula` or `/theme` → dracula), using the canonical Dracula palette.
- Built-in Gruvbox theme (`gruvbox`): retro earthy dark — warm yellows, greens, orange on charcoal.
- Built-in Nord theme (`nord`): arctic minimal — cool blue-grays from Polar Night through Frost.
- Built-in Catppuccin Mocha theme (`catppuccin-mocha`): modern pastel dark — soft mauve, sky, green on deep navy.
- Bundled themes (`dark.json`, `light.json`, `dracula.json`) are now embedded in the binary via `//go:embed`; `GetAvailableThemes` discovers them automatically without needing files on disk.

### Fixed
- TUI: `fir -c` / `fir -r` now displays the full previous conversation on startup instead of an empty chat.
- Input box: buffered keystrokes (e.g. multiple rapid backspaces arriving in one OS read) no longer silently dropped — `SplitKeySequences` splits the raw buffer into individual sequences before dispatch, fixing remaining delete lag.
- Input box: holding backspace no longer causes TUI to struggle — consecutive backspaces are now batched into a single undo entry (like typed words), and the undo stack eviction now correctly releases evicted string copies immediately.
- Input box: `Render()` scrolling now uses display-column widths instead of byte offsets, fixing garbled output when emoji or CJK characters exceed the terminal width.
- `formatDiagnostics` in interactive mode now outputs collision groups in deterministic (sorted) order.
- `TestGetTheme_LazyInit` now correctly saves/restores `globalTheme` under `globalThemeMu` to avoid data races under `-race`.
- Removed dead `OnThemeChange`/`onThemeChangeCb` code from the theme package (was exported but never called).
- Added tests for embedded theme functions: `TestEmbeddedThemeNames`, `TestLoadEmbeddedTheme_Valid/Invalid`, `TestGetAvailableThemes_IncludesEmbedded`, `TestInitTheme_EmbeddedTheme`.
- `/theme` (and `/thinking`, `/help`, `/clear`) now appear in autocomplete; they were missing from `BuiltinSlashCommands` despite being valid commands.
- `--no-themes` now disables all theme discovery (was only suppressing `--theme` CLI flag paths; `agentDir/themes` and settings paths were still searched).
- `get_messages` RPC command now returns `[]` instead of `null` for a fresh session.
- `--export <file>` CLI flag now exports the session to HTML and exits (was silently ignored, starting the TUI instead).
- Theme directories from `settings.json` (`themes` field) are now included in the theme search path (were previously silently ignored).
- Theme name is now read from settings (`GetTheme()`) instead of being hardcoded to `"dark"`.
- `~/.fir/agent/themes/` is now automatically searched for custom theme JSON files.
- `--theme <file|dir>` CLI flag is now wired through to the theme search dirs (was parsed but silently ignored).
- `/theme` selector and settings selector now show all discovered custom themes, not just `dark`/`light`.
- `/theme` live-preview now repaints the full TUI (messages, tool output, markdown) as you navigate, not just the selector panel itself.
- Dracula `dim` colour changed from `currentLine` (`#44475a`, contrast 1.56:1) to `comment` (`#6272a4`, contrast 3.03:1) — the status line was unreadable.

## [0.4.0] - 2026-02-22

### Added
- `ResolveCliModel` for sophisticated CLI model resolution: supports `--model provider/model`, fuzzy matching, thinking-level suffix (`--model claude:high`), and OpenRouter-style IDs.

### Fixed
- `settings.go`: `~/.fir/agent` is no longer created unconditionally on startup — only created when settings actually need to be written.
- Tool execution UI now shows `[invalid arg]` instead of `...` when the LLM sends a non-string value for a tool argument (path, pattern, content, etc.).
- `models_generated.go`: Updated MaxTokens and pricing for several models (openrouter, gemini).

## [0.3.1] - 2026-02-22

### Fixed

- Auto-compaction now retries the original user message instead of attempting a retry with the compacted history, which could cause the message to be lost in certain overflow scenarios.

## [0.3.0] - 2026-02-22

### Added

- E2E test coverage for 27 new scenarios: gemini-2.5-pro model lookup, all previously-untested RPC commands (set_model, cycle_model, cycle_thinking_level, bash, get_session_stats, get_messages, get_commands, get_last_assistant_text, set_session_name, get_fork_messages, new_session, set_auto_compaction, set_steering_mode, set_follow_up_mode, abort_bash, abort_retry, export_html) and their error paths, plus ErrAgentAborted non-zero exit and bad-provider-config no-panic regression tests.

### Fixed

- `pkg/modes/acp/conn.go` — `initialize` handler now falls back to returning the plain struct on marshal/unmarshal error instead of sending a `null` ACP handshake response.
- `/export [path]` command exports the current session to an HTML file (temp file if no path given).
- `/share` command creates a secret GitHub gist from the exported session (requires `gh` CLI).
- `/scoped-models` command now opens the interactive scoped-model selector (was "not yet implemented").
- `Ctrl+G` (`externalEditor` action) opens `$VISUAL` or `$EDITOR` to edit the current input.
- `ActionFollowUp` queues the current editor text as a follow-up message delivered after the ongoing agent turn.
- `ActionDequeue` restores any queued follow-up messages back to the editor.
- `SetScopedModels()` on `AgentSession` — session-level scoped model override used by `/scoped-models`.
- `AgentSession.ExportToHTML(path)` and `core.WriteConversationHTML` shared by interactive and RPC modes.
- `TreeSelectorComponent.SetOnLabelEdit()` and `SetInitialSelection()` for label editing and pre-selection.
- `Agent.GetAndClearFollowUpQueue()` for atomic queue inspection+clear.
- `AgentSession.ClearFollowUpQueue()` returns and drains queued follow-up message texts.
- Clipboard image paste (`handleClipboardImagePaste`) now wired via `editor.OnPasteImage` — writes image to temp file and inserts the path at cursor.
- Include agent version in `/session` slash command output (ACP and TUI modes).

### Fixed

- `/resume` session selector: `SortRelevance` mode now uses the rich search engine (`FilterAndSortSessions` with fuzzy/phrase/regex token support) instead of silently falling through to threaded; all sort modes (`threaded`, `recent`, `relevance`) now call `FilterAndSortSessions` for consistent search behaviour.
- `/resume` session selector: strip ASCII control characters (newlines, carriage returns, etc.) and Unicode line/paragraph separators (U+2028, U+2029) from session names AND working-directory paths before rendering; a session whose name or `cwd` contained an embedded newline caused each such session in the visible window to write an extra terminal row, shifting all subsequent rows down — the "items 73-83 (or 83+) shift down one line" visual glitch. Also sanitize DEL (0x7F) and C1 control codes (U+0080–U+009F).
- `/resume` session selector: increased visible window from 12 to 20 sessions (scroll pane is taller, easier to navigate large session lists).
- `/changelog` command now displays newest version last (at the bottom of the terminal) so it's most visible in both TUI and ACP modes.
- `/tree` command now shows the full interactive `TreeSelectorComponent` overlay instead of a static text dump — users can navigate, switch branches, and edit labels.
- `/fork` command now shows the interactive `UserMessageSelectorComponent` overlay instead of a static text list — users can navigate and select a message to branch from.
- Double-escape action now respects the `doubleEscapeAction` setting (`"tree"`, `"fork"`, or `"none"`); previously always opened the session selector.
- `ActionTree` and `ActionFork` keybindings now correctly call `showTreeSelector` and `showUserMessageSelector` (were not wired to any handler).
- `cycleModel` (Ctrl+P) now cycles only within the configured scoped model set when one is active; falls back to all available models otherwise.
- `Prompt()` with `StreamingBehavior = "followUp"` now correctly enqueues the message via `Agent.FollowUp()` instead of returning an error.
- Settings selector now reads `DoubleEscapeAction` from settings instead of hardcoding `"tree"`.
- RPC `export_html` now delegates to `AgentSession.ExportToHTML()` (eliminates code duplication).
- `OnPasteImage` (Ctrl+V) now wired in interactive mode — reads image from clipboard, writes to temp file, inserts path in editor.
- `pkg/modes/acp/terminal.go`: `AcpBashExec` now removes the terminal from `pendingBashTerminals` immediately after `ReleaseTerminal` in all exit paths, eliminating a double-release race with `CleanupPendingBashTerminals`.
- `pkg/modes/acp/acp.go`: `createSession` now propagates the caller's context to `core.CreateAgentSession` instead of using `context.Background()`.

### Changed

- Changelog embed: replaced `main.changelogB64` ldflags trick with `//go:embed CHANGELOG.md` in `cmd/fir/changelog_init.go`; `cmd/fir/CHANGELOG.md` is the embedded source.

## [0.2.0] - 2026-02-19

### Added

- ACP (Agent Client Protocol) mode over stdio JSON-RPC 2.0 for IDE integration.

### Changed

- `/changelog` command now uses embedded changelog content instead of looking for a file next to the binary.

## [0.1.0] - 2026-02-19

### Added

- Initial release of fir, a Go port of the pi-mono coding agent.
- Full agent loop with streaming LLM support (Anthropic, OpenAI, Google, Poe).
- TUI with fuzzy autocomplete, `/`-menus, and model picker.
- RPC mode over stdio for programmatic integration.
- Extension system with sandbox support and init()-based registration.
- Session management with resume, continue, and export.
- Tool execution framework with bash, read, write, edit, and glob.
- OAuth callback server for provider authentication.
- Compaction with progress UX.
- Model generation from upstream TypeScript definitions.
- Cross-compilation for darwin/linux (arm64, amd64, arm6).
- PGO-optimized build support.
- Thinking level control (off, minimal, low, medium, high, xhigh).
- Skill and prompt template system.
- HTML session export.
