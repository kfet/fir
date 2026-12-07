---
builtin: true
name: rex-driver
description: Drive interactive CLIs and other agents in panes of the Rex terminal multiplexer (Superlogical) — run, type, send keys, capture scrollback, wait, read OSC 7501 program status. Use instead of tmux-driver when `rex` is installed or the user asks for Rex; falls back to tmux-driver when it is not.
---

Same contract as tmux-driver, with `rx-` in place of `tm-`. Without `rex` on PATH, every `rx-*` command runs the matching `tm-*` command.

```bash
source "$SKILL_DIR/scripts/rex-helpers.sh"
echo "$_RX_BACKEND"      # rex, tmux or fir-pty
rx-new myproject         # session "myproject", first window "shell"
```

Sessions survive disconnects and server restarts. The user watches them in the Rex app (Mac, iPhone, iPad). After `rx-new`, tell the user the session name.

## Commands

A TARGET is `NAME` (the session's active window) or `NAME:WINDOW`.

| Command | What it does |
|---|---|
| `rx-new NAME [WINDOW]` | New session |
| `rx-win NAME WINDOW [CMD...]` | New window; with CMD, the window stays open after CMD exits |
| `rx-send TARGET TEXT` | Type TEXT, then Enter |
| `rx-sendraw TARGET KEY...` | Keys: `enter`, `escape`, `ctrl+c`, `up`; tmux names `C-c`, `Escape`, `Enter` also work |
| `rx-capture TARGET [LINES]` | Last LINES lines of screen + scrollback (default 200) |
| `rx-wait TARGET REGEX [SECS]` | Poll capture for an extended regex; exit 1 on timeout (default 30s) |
| `rx-run NAME LABEL CMD...` | Run CMD in a new block, block until it ends, return its exit code (rex only) |
| `rx-status TARGET` | Program status records (OSC 7501) as JSON (rex only) |
| `rx-list [NAME]` | Sessions, or the windows of NAME |
| `rx-killwin NAME WINDOW` / `rx-kill NAME` | Close a window / kill a session |

## Drive another fir agent

fir reports its state with OSC 7501: `idle` at the prompt, `working` during a turn, `done` after a finished turn, `error` after a failed one. Read it with `rx-status` instead of matching the screen:

```bash
rx-win work agent fir
rx-send work:agent 'Run the tests and fix failures.'
until rx-status work:agent | grep -q '"state":"working"'; do sleep 1; done
until rx-status work:agent | grep -qE '"state":"(done|error|idle)"'; do sleep 5; done
rx-capture work:agent 60
```

tmux drops OSC 7501, so this works only when fir runs directly in a Rex pane. Wait for `working` first: right after the send the state is still `idle`.

For anything the helpers do not cover, use the `rex` CLI directly (`rex --help`, `rex block call -s NAME -w WINDOW <method> '{}'`; `rex block inspect` lists methods).
