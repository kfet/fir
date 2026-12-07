#!/usr/bin/env bash
# rex-helpers.sh — rx-* helpers that drive the Rex terminal multiplexer.
# Same contract as tmux-driver's tm-* helpers. When `rex` is not on PATH,
# every rx-* command falls back to the matching tm-* command.
#
# Targets: NAME (session, its active window) or NAME:WINDOW (window label).

_RX_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if ! command -v rex &>/dev/null; then
  _TM_AUTO="${RX_TMUX_HELPERS:-$_RX_DIR/../../tmux-driver/scripts/auto-helpers.sh}"
  if [[ -f "$_TM_AUTO" ]]; then
    # shellcheck disable=SC1090
    source "$_TM_AUTO"
  else
    echo "rex-driver: rex not found and tmux-driver helpers missing at $_TM_AUTO" >&2
  fi
  export _RX_BACKEND="${_TM_BACKEND:-none}"
  for _c in new send sendraw capture wait win list killwin kill attach; do
    eval "rx-$_c() { tm-$_c \"\$@\"; }"
  done
  rx-status() { echo "rx-status: needs rex" >&2; return 1; }
  rx-run() { echo "rx-run: needs rex" >&2; return 1; }
  return 0
fi
export _RX_BACKEND="rex"

# _rx_t TARGET -> sets _rx_args to "-s NAME [-w WIN]"
_rx_t() {
  local s="${1%%:*}" w=""
  [[ "$1" == *:* ]] && w="${1#*:}"
  _rx_args=(-s "$s")
  [[ -n "$w" ]] && _rx_args+=(-w "$w")
  return 0
}

# rx-new NAME [WINDOW]: create session NAME with first window WINDOW (default shell).
rx-new() {
  rex new "$1" --window "${2:-shell}" >/dev/null || return
  echo "Monitor: open session $1 in the Rex app (or: rex ls)"
  echo "Capture: rx-capture $1"
}

# rx-send TARGET TEXT: type TEXT, then Enter.
rx-send() {
  _rx_t "$1"; shift
  rex send "${_rx_args[@]}" "$*" && rex send-key "${_rx_args[@]}" enter
}

# rx-sendraw TARGET KEY...: key presses (enter, ctrl+c, escape, up, ...).
# tmux names C-c, Escape, Enter are translated.
rx-sendraw() {
  _rx_t "$1"; shift
  local k keys=()
  for k in "$@"; do
    case "$k" in
      C-?) k="ctrl+${k#C-}" ;;
      M-?) k="alt+${k#M-}" ;;
      Enter) k=enter ;; Escape) k=escape ;; Tab) k=tab ;; BSpace) k=backspace ;;
      Up) k=up ;; Down) k=down ;; Left) k=left ;; Right) k=right ;;
    esac
    keys+=("$k")
  done
  rex send-key "${_rx_args[@]}" "${keys[@]}"
}

# rx-capture TARGET [LINES]: last LINES lines of screen + scrollback (default 200).
rx-capture() {
  _rx_t "$1"
  rex capture "${_rx_args[@]}" --trim --unwrap | tail -n "${2:-200}"
}

# rx-wait TARGET PATTERN [TIMEOUT]: poll capture for extended regex PATTERN.
rx-wait() {
  local t="$1" pat="$2" to="${3:-30}" end=$((SECONDS + ${3:-30}))
  while (( SECONDS < end )); do
    rx-capture "$t" 400 | grep -Eq -- "$pat" && return 0
    sleep 0.5
  done
  echo "rx-wait: timeout after ${to}s waiting for /$pat/ in $t" >&2
  return 1
}

# rx-win NAME WINDOW [CMD...]: new window WINDOW, optionally running CMD.
rx-win() {
  local name="$1" win="$2"; shift 2
  if [[ $# -gt 0 ]]; then
    rex window new -s "$name" "$win" --focus=false --keep-open -- "$@" >/dev/null
  else
    rex window new -s "$name" "$win" --focus=false >/dev/null
  fi
}

# rx-run NAME LABEL CMD...: run CMD in a labelled block and wait; exit code is CMD's.
rx-run() {
  local name="$1" label="$2"; shift 2
  rex run -s "$name" --label "$label" --focus=false --wait -- "$@" >/dev/null
}

rx-list() { if [[ -n "$1" ]]; then rex window ls -s "$1"; else rex ls; fi; }
rx-killwin() { rex window close -s "$1" "$2"; }
rx-kill() { rex kill "$1"; }
rx-attach() { echo "Open the Rex app and pick session $1 (or: rex ls)"; }

# rx-status TARGET: OSC 7501 program status records of the target's block (JSON).
rx-status() {
  _rx_t "$1"
  rex block call "${_rx_args[@]}" program_status '{}'
}
