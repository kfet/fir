#!/usr/bin/env bash
# notify.sh — send a native terminal notification
#
# Usage: ./notify.sh TITLE [BODY]
#
# Detects tmux/kitty and uses the appropriate escape sequence.

set -euo pipefail

TITLE="${1:?usage: notify.sh TITLE [BODY]}"
BODY="${2:-}"

# The bash tool runs commands without a controlling terminal, so /dev/tty
# cannot be opened there. Use the terminal of the nearest ancestor (fir).
find_tty() {
  if { : > /dev/tty; } 2>/dev/null; then
    echo /dev/tty
    return
  fi
  local pid=$PPID tty
  while [ "${pid:-0}" -gt 1 ]; do
    tty=$(ps -o tty= -p "$pid" | tr -d ' ')
    case "$tty" in
      '' | '?'* | -) ;;
      *)
        echo "/dev/$tty"
        return
        ;;
    esac
    pid=$(ps -o ppid= -p "$pid" | tr -d ' ')
  done
  echo "notify.sh: no terminal to notify" >&2
  return 1
}

TTY=$(find_tty)

if [ -n "${KITTY_WINDOW_ID:-}" ]; then
  printf '\e]99;i=1:d=0;%s\e\134' "$TITLE" > "$TTY"
  printf '\e]99;i=1:p=body;%s\e\134' "$BODY" > "$TTY"
elif [ -n "${TMUX:-}" ]; then
  printf '\ePtmux;\e\e]777;notify;%s;%s\e\e\134\e\134' "$TITLE" "$BODY" > "$TTY"
else
  printf '\e]777;notify;%s;%s\e\134' "$TITLE" "$BODY" > "$TTY"
fi
