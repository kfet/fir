#!/usr/bin/env bash
# spawn.sh — create a worktree + branch and run a headless fir agent in it.
#
# Usage:
#   spawn.sh <feature-name> <task-text>        new worktree, new agent
#   spawn.sh --continue <feature-name> <text>  new turn for a finished agent
#
#   feature-name : short kebab-case identifier (branch, worktree, session name)
#   task-text    : full prompt for the agent, including "Mode: do." or
#                  "Mode: discuss."
#
# Must be run from inside the source repo (current dir = project root).
#
# The agent runs `fir -p`: it does the task and EXITS. Nothing waits for
# input, so finished agents never pile up. There is no tmux: the agent is
# not in the user's tmux server, and there is no screen to attach to.
# Watch it with `fir observe <feature-name>`; it is a normal named session.
#
# Runner (WT_RUNNER overrides; default: systemd if a user manager is up):
#   systemd : `systemd-run --user` transient unit fir-wt-<name>. When fir
#             exits, systemd stops every child process too. RuntimeMaxSec
#             (WT_MAX_RUNTIME, default 12h) stops a hung agent.
#   nohup   : detached background process (macOS, no systemd).
# Both write the agent's output to the log path printed on success.
#
# WT_FIR_CMD overrides the agent command (default: fir); used by tests.
# WT_LOG_DIR overrides the log dir (default: $XDG_STATE_HOME/fir/wt).

set -euo pipefail

CONTINUE=0
if [[ "${1:-}" == "--continue" ]]; then
  CONTINUE=1
  shift
fi
if [[ $# -ne 2 ]]; then
  echo "usage: spawn.sh [--continue] <feature-name> <task-text>" >&2
  exit 2
fi

FEATURE="$1"
TASK_TEXT="$2"
BRANCH="work/${FEATURE}"
FIR_CMD="${WT_FIR_CMD:-fir}"
# systemd unit names allow only [A-Za-z0-9:_.-].
NAME="$(printf %s "$FEATURE" | tr -c 'A-Za-z0-9_.-' '_')"
UNIT="fir-wt-${NAME}"
LOG_DIR="${WT_LOG_DIR:-${XDG_STATE_HOME:-$HOME/.local/state}/fir/wt}"
LOG="$LOG_DIR/${NAME}.log"
MAX_RUNTIME="${WT_MAX_RUNTIME:-12h}"

RUNNER="${WT_RUNNER:-}"
if [[ -z "$RUNNER" ]]; then
  if command -v systemd-run >/dev/null 2>&1 && systemctl --user show-environment >/dev/null 2>&1; then
    RUNNER="systemd"
  else
    RUNNER="nohup"
  fi
fi
case "$RUNNER" in
  systemd|nohup) ;;
  *) echo "spawn.sh: WT_RUNNER must be systemd or nohup, not $RUNNER" >&2; exit 2 ;;
esac

if (( CONTINUE )); then
  # Find the existing worktree of this branch.
  WORKTREE="$(git worktree list --porcelain | awk -v b="refs/heads/$BRANCH" '
    /^worktree /{w=substr($0,10)} $0=="branch "b{print w; exit}')"
  if [[ -z "$WORKTREE" ]]; then
    echo "spawn.sh: no worktree for branch $BRANCH" >&2
    exit 1
  fi
  # -c continues the newest session in the worktree's cwd.
  FIR_ARGS=(-c -p -n "$FEATURE")
else
  WORKTREE="${PWD}-wt-${FEATURE}"
  FIR_ARGS=(-p -n "$FEATURE")
fi

# One agent per feature at a time.
if [[ "$RUNNER" == systemd ]] && systemctl --user is-active --quiet "$UNIT" 2>/dev/null; then
  echo "spawn.sh: agent $UNIT is still running; wait for it or stop it first" >&2
  exit 1
fi
PIDFILE="$LOG_DIR/${NAME}.pid"
if [[ "$RUNNER" == nohup && -f "$PIDFILE" ]] && kill -0 "$(cat "$PIDFILE")" 2>/dev/null; then
  echo "spawn.sh: agent $NAME (pid $(cat "$PIDFILE")) is still running; wait for it or stop it first" >&2
  exit 1
fi

(( CONTINUE )) || git worktree add "$WORKTREE" -b "$BRANCH" >/dev/null
mkdir -p "$LOG_DIR"
printf '\n=== %s %s\n' "$(date '+%F %T')" "$( (( CONTINUE )) && echo continue || echo spawn)" >> "$LOG"

# $0/$@ keep the task text out of shell parsing. FIR_CMD is a shell word
# list on purpose (tests pass e.g. "sleep 5 #").
# The agent writes its own pid: under the nohup runner it is the session
# leader, so `kill -- -<pid>` stops the whole tree.
RUN=(bash -c "[ -n \"\${WT_PIDFILE:-}\" ] && echo \$\$ > \"\$WT_PIDFILE\"; $FIR_CMD \"\$@\"" wt-agent "${FIR_ARGS[@]}" "$TASK_TEXT")

if [[ "$RUNNER" == systemd ]]; then
  # A user unit does not inherit this shell's env. Pass PATH and what fir,
  # git push and go builds may read from it.
  ENVS=(--setenv=PATH="$PATH" --setenv=HOME="$HOME")
  while IFS='=' read -r k _; do
    ENVS+=(--setenv="$k")
  done < <(env | grep -E '^((FIR_|ANTHROPIC_|OPENAI_|GEMINI_|GOOGLE_|POE_|OPENROUTER_|AWS_|CLAUDE_|GO)[A-Za-z0-9_]*|SSH_AUTH_SOCK|GH_TOKEN|GITHUB_TOKEN|XDG_(CONFIG|DATA|STATE|CACHE)_HOME)=' || true)
  systemctl --user reset-failed "$UNIT" >/dev/null 2>&1 || true
  systemd-run --user --quiet --collect --unit="$UNIT" \
    --working-directory="$WORKTREE" \
    --property=RuntimeMaxSec="$MAX_RUNTIME" \
    --property=StandardOutput=append:"$LOG" \
    --property=StandardError=append:"$LOG" \
    "${ENVS[@]}" -- "${RUN[@]}"
  alive() { systemctl --user is-active --quiet "$UNIT"; }
  STOP="systemctl --user stop $UNIT"
else
  rm -f "$PIDFILE"
  # Redirect the whole subshell: an intermediate fork must not keep this
  # script's stdout open, or a caller that reads it waits for the agent.
  (
    cd "$WORKTREE" || exit 1
    # macOS has no setsid(1); perl's POSIX::setsid does the same.
    if command -v setsid >/dev/null 2>&1; then
      WT_PIDFILE="$PIDFILE" nohup setsid "${RUN[@]}" &
    else
      WT_PIDFILE="$PIDFILE" nohup perl -MPOSIX -e 'POSIX::setsid(); exec @ARGV or die "exec: $!"' -- "${RUN[@]}" &
    fi
  ) >> "$LOG" 2>&1 < /dev/null
  for _ in $(seq 50); do [[ -s "$PIDFILE" ]] && break; sleep 0.1; done
  alive() { kill -0 "$(cat "$PIDFILE")" 2>/dev/null; }
  STOP="kill -- -\$(cat $PIDFILE)"
fi

# The runner returns as soon as the process starts. A real agent runs for
# minutes; one that is gone after a second failed to start.
sleep 1
if ! alive; then
  {
    echo "AGENT EXITED AT ONCE — investigate (worktree at $WORKTREE)"
    echo "last lines of $LOG:"
    tail -n 20 "$LOG"
  } >&2
  exit 1
fi

echo "worktree: $WORKTREE"
echo "branch:   $BRANCH"
echo "agent:    $FEATURE"
if [[ "$RUNNER" == systemd ]]; then
  echo "runner:   systemd unit $UNIT (max $MAX_RUNTIME)"
else
  echo "runner:   pid $(cat "$PIDFILE")"
fi
echo "log:      $LOG"
echo "status:   fir observe $FEATURE --status"
echo "stop:     $STOP"
