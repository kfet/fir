#!/usr/bin/env bash
# spawn.sh — create a worktree + branch and start a fir agent in it.
#
# Usage: spawn.sh <feature-name> <task-text>
#   feature-name : short kebab-case identifier (branch, worktree, session name)
#   task-text    : full prompt for the agent, including "Mode: do." or
#                  "Mode: discuss."
#
# Must be run from inside the source repo (current dir = project root).
#
# The agent is a normal interactive fir, in a window of fir's own PTY
# server (`fir pty`), not in the user's tmux. It is multi-turn: talk to it
# with `fir send <feature-name>`, watch it with `fir observe`.
#
# Nothing needs cleaning up by hand, on Linux or macOS alike:
#   - FIR_IDLE_EXIT (the idle_exit extension) makes the agent exit after
#     WT_IDLE_EXIT (default 6h) with no turn running;
#   - the PTY server runs detached (`--detach`) and exits once no window
#     has been alive for a while (`--exit-when-empty`).
#
# WT_FIR_CMD overrides the agent command (default: fir); used by tests.
# FIR_BIN overrides the fir binary used for `fir pty` (default: fir).

set -euo pipefail

if [[ $# -ne 2 ]]; then
  echo "usage: spawn.sh <feature-name> <task-text>" >&2
  exit 2
fi

FEATURE="$1"
TASK_TEXT="$2"
BRANCH="work/${FEATURE}"
WORKTREE="${PWD}-wt-${FEATURE}"
FIR_BIN="${FIR_BIN:-fir}"
FIR_CMD="${WT_FIR_CMD:-fir}"
IDLE_EXIT="${WT_IDLE_EXIT:-6h}"
# ':' separates session and window in a PTY target.
NAME="$(printf %s "$FEATURE" | tr ':' '_')"
TARGET="$NAME:agent"

# q <s> — quote s for a POSIX shell (the PTY window runs `$SHELL -c`).
q() { printf "'%s'" "$(printf %s "$1" | sed "s/'/'\\\\''/g")"; }

"$FIR_BIN" pty serve --detach --exit-when-empty=2m >/dev/null

if "$FIR_BIN" pty alive "$TARGET" >/dev/null 2>&1; then
  echo "spawn.sh: agent $NAME is already running; pick another feature name or stop it" >&2
  exit 1
fi
# A finished agent's window stays listed; drop it so the name can be reused.
"$FIR_BIN" pty kill "$NAME" >/dev/null 2>&1 || true

git worktree add "$WORKTREE" -b "$BRANCH" >/dev/null

TASK_FILE="$(mktemp "${TMPDIR:-/tmp}/firtask.XXXXXX")"
printf '%s\n' "$TASK_TEXT" > "$TASK_FILE"

# Read the task, delete its file, then become the agent. The window's
# environment is the PTY server's, so the agent's settings go here.
CMD="cd $(q "$WORKTREE") && t=\$(cat $(q "$TASK_FILE")) && rm -f $(q "$TASK_FILE") && FIR_IDLE_EXIT=$(q "$IDLE_EXIT") exec $FIR_CMD --session-name $(q "$FEATURE") \"\$t\""
# The window runs `$SHELL -c`; hand the command to /bin/sh so fish or
# another non-POSIX login shell cannot break it.
"$FIR_BIN" pty win "$NAME" agent "exec /bin/sh -c $(q "$CMD")" >/dev/null

# A real agent runs for minutes; one that is gone after a second failed.
sleep 1
if ! "$FIR_BIN" pty alive "$TARGET" >/dev/null 2>&1; then
  {
    echo "AGENT EXITED AT ONCE — investigate (worktree at $WORKTREE)"
    echo "last screen:"
    "$FIR_BIN" pty capture "$TARGET" 40 2>&1 || true
  } >&2
  exit 1
fi

echo "worktree: $WORKTREE"
echo "branch:   $BRANCH"
echo "agent:    $FEATURE (exits after $IDLE_EXIT idle)"
echo "status:   fir observe $FEATURE --status"
echo "talk:     fir send $FEATURE --wait --timeout 10m '<message>'"
echo "screen:   fir pty capture $TARGET"
echo "stop:     fir pty kill $NAME"
