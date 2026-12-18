#!/usr/bin/env bash
# auto-helpers.sh — selects the backend for the tm-* commands.
# Source this instead of tmux-helpers.sh or pty-helpers.sh.
#
# Default: fir pty (built-in, never touches the user's tmux server).
# TM_BACKEND=tmux: tmux on the private agent socket (a human can attach).

# shellcheck source-path=SCRIPTDIR
_SKILL_SCRIPTS_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if [ "${TM_BACKEND:-}" = "tmux" ] && command -v tmux &>/dev/null; then
  source "$_SKILL_SCRIPTS_DIR/tmux-helpers.sh"
  export _TM_BACKEND="tmux"
else
  source "$_SKILL_SCRIPTS_DIR/pty-helpers.sh"
  export _TM_BACKEND="fir-pty"
fi
