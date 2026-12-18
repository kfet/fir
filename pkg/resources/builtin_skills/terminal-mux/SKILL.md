---
builtin: true
name: terminal-mux
description: "fir pty — fir's own terminal multiplexer, use it instead of tmux. Gives a real TTY (REPL, gdb, TUI, prompts) and keeps processes running after this session ends; never touches the user's tmux server. Read it before you drive an interactive program or start a server."
---

# Terminal multiplexing

Pick the lightest holder that works.

| Need | Use |
|------|-----|
| Job that finishes in this session (build, tests), no TTY | Bash `cmd > log 2>&1 &`, then `Bash job=<id>` or the `wait` tool |
| A TTY (REPL, TUI, prompts), or the process must outlive this fir session | `fir pty` |
| A human must `tmux attach`, or `fir pty` fails | tmux on a private socket (below) |
| Another fir agent on a worktree | the `wt` skill (it uses `fir pty`) |

Facts:
- Bash `&` jobs have no TTY and die when this fir session ends.
- `fir pty` is fir's own PTY server, one per user, at `$TMPDIR/firpty/pty.sock`. It is not the user's tmux. Its processes keep running after the fir session that started them ends.
- tmux with no `-S`/`-L` uses the user's own tmux server (`$TMUX` or the default socket). Your sessions then show in their session list and can collide with their names.

## fir pty

```bash
fir pty serve --detach --exit-when-empty=2m >/dev/null   # start the server; safe to repeat
fir pty new  myjob                       # session (window "shell")
fir pty win  myjob srv 'npm run dev'     # window running a command
fir pty wait myjob:srv 'ready' 60        # block until the pattern shows (seconds)
fir pty capture myjob:srv 50             # last 50 lines; works after the command exits
fir pty send myjob:shell 'python3'       # type text + Enter
fir pty sendraw myjob:shell $'\x03'      # raw bytes, e.g. Ctrl-C
fir pty alive myjob:srv                  # prints alive/dead; exit 1 when dead
fir pty list                             # sessions
fir pty kill myjob                       # stop the session when done
```

- Always pass `--detach` to `serve`. A plain `fir pty serve &` is a Bash job and dies with this session.
- `--exit-when-empty=2m` stops the server 2 minutes after its last window ends. Kill your sessions when done.
- A window closes when its command exits; `capture` still reads its output. To keep a shell open after the command, run it with `fir pty send` in the `shell` window.

## tmux, only when required

Use one private socket for agents. Never run bare `tmux new`, `tmux new-window` or `tmux send-keys`.

```bash
S="${TMPDIR:-/tmp}/claude-tmux-sockets/claude.sock"; mkdir -p "${S%/*}"
tmux -S "$S" new-session -d -s myjob -c "$PWD" 'npm run dev'
tmux -S "$S" capture-pane -p -t myjob -S -50
tmux -S "$S" kill-session -t myjob
```

Tell the user the attach command: `tmux -S "$S" attach -t myjob`. The `tmux-driver` skill wraps this socket in `tm-*` helpers.
