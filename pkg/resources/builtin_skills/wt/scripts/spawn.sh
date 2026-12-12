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
# WT_WRAP is a command prefix that runs the agent at low priority, so
# parallel agents' builds cannot starve the box. Unset: auto-detect
# (systemd user agents.slice, else macOS `taskpolicy -b`, else
# `nice -n 15`). WT_WRAP=none: no prefix.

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

# wrap — print the low-priority prefix for the agent command. Fails open:
# a failed probe falls through to the next option, never blocks a spawn.
wrap() {
  if [[ -n "${WT_WRAP+x}" ]]; then
    [[ "$WT_WRAP" == none ]] || printf '%s' "$WT_WRAP"
    return 0
  fi
  local slice=(systemd-run --user --scope -q --slice=agents.slice)
  if [[ "$(uname -s)" == Linux ]] && command -v systemd-run >/dev/null 2>&1 &&
     "${slice[@]}" true >/dev/null 2>&1; then
    printf '%s --' "${slice[*]}"
  elif [[ "$(uname -s)" == Darwin ]] && command -v taskpolicy >/dev/null 2>&1; then
    printf 'taskpolicy -b'
  elif command -v nice >/dev/null 2>&1; then
    printf 'nice -n 15'
  fi
  return 0
}
WRAP="$(wrap || true)"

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

# A git-ignored scratch dir that `git worktree remove` deletes with the
# worktree. info/exclude is local to this clone and shared by its worktrees.
# Shell builtins only: the PATH here may be minimal.
EXCLUDE="$(git rev-parse --git-common-dir)/info/exclude"
has_scratch() {
  [ -f "$EXCLUDE" ] || return 1
  while IFS= read -r l || [ -n "$l" ]; do [ "$l" = .scratch/ ] && return 0; done < "$EXCLUDE"
  return 1
}
[ -d "${EXCLUDE%/*}" ] || mkdir -p "${EXCLUDE%/*}" 2>/dev/null || true
has_scratch || { printf '\n.scratch/\n' >> "$EXCLUDE"; } 2>/dev/null ||
  echo "spawn.sh: could not add .scratch/ to $EXCLUDE; git will not ignore it" >&2
TASK_TEXT="$TASK_TEXT

Put temporary files in ./.scratch/, not in /tmp. Git ignores it, and it is deleted with the worktree."

TASK_FILE="$(mktemp "${TMPDIR:-/tmp}/firtask.XXXXXX")"
printf '%s\n' "$TASK_TEXT" > "$TASK_FILE"

# Read the task, delete its file, then become the agent. The window's
# environment is the PTY server's, so the agent's settings go here.
CMD="cd $(q "$WORKTREE") && t=\$(cat $(q "$TASK_FILE")) && rm -f $(q "$TASK_FILE") && FIR_IDLE_EXIT=$(q "$IDLE_EXIT") exec $WRAP $FIR_CMD --session-name $(q "$FEATURE") \"\$t\""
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
