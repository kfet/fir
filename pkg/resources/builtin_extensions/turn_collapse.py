#!/usr/bin/env python3
# ---
# name: turn-collapse
# description: Let the model fold finished or in-progress turns into a digest it writes itself (collapse tool); off unless enabled
# builtin: true
# ---
"""turn-collapse — model-decided context collapse at turn boundaries.

Long sessions re-read every earlier turn on every request. Most of a
finished turn (file reads, greps, test output) is never looked at again;
a simulation over 99 long sessions put turn-boundary collapse at about
-6% cost net, and re-fetching calls from a collapsed turn at about 1%.

This extension gives the model one tool, ``collapse(back, digest)``:

* ``back=0`` keeps the current user message and replaces everything the
  model did after it (this turn so far) with ``digest``.
* ``back=k`` (k >= 1) also replaces the ``k`` finished user turns before
  the current one. The current user message is appended verbatim to the
  summary, so an unanswered request is never lost.

The model writes the digest itself and may quote spans verbatim. Not
calling the tool keeps everything. Under the hood it is
``ctx.branch_to``: the session tree keeps the full history on the old
branch; nothing is deleted. Mid-turn the branch applies after the tool
returns, before the next LLM call.

After each run, once context passes ``minTokens``, a one-line note tells
the model the context size and the size of its recent turns. It is
information only.

Every collapse is logged to ``turn-collapse-<session id>.jsonl`` next to
the session transcript (depth, tokens before/after, timestamp, the tool
calls that were collapsed) so use rate and re-fetches can be measured.

Off by default. Enable with ``turn-collapse.json`` in a config dir
(project ``.fir/`` wins over ``~/.config/fir/``)::

    {"enabled": true, "minTokens": 20000}

or ``FIR_TURN_COLLAPSE=1`` (``0`` forces it off; the env wins over the
file).
"""

from __future__ import annotations

import contextlib
import json
import os
import time
from typing import Any

import fir_ext

CONFIG_FILENAME = "turn-collapse.json"
ENV_VAR = "FIR_TURN_COLLAPSE"
DEFAULT_MIN_TOKENS = 20_000
HINT_TURNS = 3
CHARS_PER_TOKEN = 4
SYS_EXT_PREFIX = "[SYS_EXT]"
CALL_ARGS_MAX = 300

TOOL_DESCRIPTION = """Replace turns you no longer need verbatim with a digest you write, to keep \
context small. back=0: replace your work since the current user message. back=k \
(k>=1): also folds the k finished turns before it. The current user message \
always stays. The digest is all you will see of the rest: keep facts, decisions, \
file paths, open questions; quote exact spans you still need. Skip the call when \
the detail is still useful."""


class CollapseError(Exception):
    """A rejected collapse; the message is the tool's error text."""


def _config() -> dict:
    return fir_ext.load_config(CONFIG_FILENAME) or {}


def enabled() -> bool:
    env = os.environ.get(ENV_VAR, "").strip().lower()
    if env in ("1", "true", "on", "yes"):
        return True
    if env in ("0", "false", "off", "no"):
        return False
    return _config().get("enabled") is True


def _min_tokens() -> int:
    try:
        return int(_config().get("minTokens", DEFAULT_MIN_TOKENS))
    except (TypeError, ValueError):
        return DEFAULT_MIN_TOKENS


# --- transcript ----------------------------------------------------------


def read_entries(path: str) -> list[dict[str, Any]]:
    """Parse a session transcript; unparseable lines are skipped."""
    out: list[dict[str, Any]] = []
    with open(path, encoding="utf-8") as f:
        for line in f:
            line = line.strip()
            if not line:
                continue
            with contextlib.suppress(ValueError):
                e = json.loads(line)
                if isinstance(e, dict) and e.get("id"):
                    out.append(e)
    return out


def branch_path(entries: list[dict[str, Any]], leaf_id: str) -> list[dict[str, Any]]:
    """Entries from the root to ``leaf_id`` (or to the last entry)."""
    by_id = {e["id"]: e for e in entries}
    cur = by_id.get(leaf_id) if leaf_id else None
    if cur is None and entries:
        cur = entries[-1]
    path: list[dict[str, Any]] = []
    seen: set = set()
    while cur is not None and cur["id"] not in seen:
        seen.add(cur["id"])
        path.append(cur)
        cur = by_id.get(cur.get("parentId") or "")
    path.reverse()
    return path


def _text(content: Any) -> str:
    if isinstance(content, str):
        return content
    if isinstance(content, list):
        return "".join(c.get("text", "") for c in content if isinstance(c, dict))
    return ""


def is_user_turn(e: dict[str, Any]) -> bool:
    """A message the user sent (not injected [SYS_EXT] context)."""
    if e.get("type") != "message":
        return False
    msg = e.get("message") or {}
    if msg.get("role") != "user":
        return False
    return not _text(msg.get("content")).startswith(SYS_EXT_PREFIX)


def est_tokens(entries: list[dict[str, Any]]) -> int:
    n = 0
    for e in entries:
        if e.get("type") == "message":
            n += len(json.dumps(e.get("message") or {}))
        elif e.get("type") == "branch_summary":
            n += len(e.get("summary") or "")
    return n // CHARS_PER_TOKEN


def tool_calls(entries: list[dict[str, Any]]) -> list[dict[str, str]]:
    """Name and truncated args of every tool call in ``entries``."""
    out = []
    for e in entries:
        msg = e.get("message") or {}
        if e.get("type") != "message" or msg.get("role") != "assistant":
            continue
        for c in msg.get("content") or []:
            if isinstance(c, dict) and c.get("type") == "toolCall":
                args = json.dumps(c.get("arguments") or {}, sort_keys=True)
                out.append({"name": c.get("name", ""), "args": args[:CALL_ARGS_MAX]})
    return out


def plan(path: list[dict[str, Any]], back: int) -> tuple[str, list[dict[str, Any]], str]:
    """Branch target, the entries a collapse of depth ``back`` replaces, and
    the current user message text, which the caller must keep."""
    users = [i for i, e in enumerate(path) if is_user_turn(e)]
    if not users:
        raise CollapseError("no user turn on the current branch")
    cur = users[-1]
    if back == 0:
        return path[cur]["id"], path[cur + 1 :], ""
    if back >= len(users):
        if len(users) == 1:
            raise CollapseError("no finished user turn precedes the current one; use back=0")
        raise CollapseError(
            f"back={back} but only {len(users) - 1} finished user turns precede the current one"
        )
    i = users[-1 - back]
    current = _text((path[cur].get("message") or {}).get("content")) or "[non-text content]"
    return (path[i - 1]["id"] if i > 0 else "root"), path[i:], current


def turn_sizes(path: list[dict[str, Any]], n: int) -> list[int]:
    """Estimated tokens of the last ``n`` user turns, oldest first."""
    users = [i for i, e in enumerate(path) if is_user_turn(e)][-n:]
    bounds = [*users, len(path)]
    return [est_tokens(path[bounds[k] : bounds[k + 1]]) for k in range(len(users))]


# --- log -----------------------------------------------------------------


def log_path(session_file: str, session_id: str) -> str:
    return os.path.join(os.path.dirname(session_file), f"turn-collapse-{session_id}.jsonl")


def append_log(path: str, record: dict[str, Any]) -> None:
    with open(path, "a", encoding="utf-8") as f:
        f.write(json.dumps(record) + "\n")


# Last collapse awaiting a measured context size: (log path, collapse ts).
_awaiting_measure: tuple[str, float] | None = None


# --- tool ----------------------------------------------------------------


def digest_summary(span: str, digest: str, current: str = "") -> str:
    """The branch summary text: the model's digest, framed as finished work,
    then the current user message verbatim so the open request survives."""
    out = (
        f"[turn-collapse] You collapsed {span} into this digest. The work it "
        "describes is done, not abandoned; continue the task from here.\n\n" + digest
    )
    if current:
        out += "\n\n[turn-collapse] The current user message, verbatim; answer it:\n\n" + current
    return out


def _session(ctx: fir_ext.Context) -> tuple[dict, dict]:
    info = ctx.agent_info() or {}
    return info.get("session") or {}, info.get("context") or {}


@fir_ext.tool(
    name="collapse",
    description=TOOL_DESCRIPTION,
    parameters={
        "type": "object",
        "properties": {
            "back": {
                "type": "integer",
                "minimum": 0,
                "description": "0 = your work this turn; k = that plus the k finished user turns before the current message.",
            },
            "digest": {
                "type": "string",
                "description": "What replaces the collapsed span. Quote exact text you still need.",
            },
        },
        "required": ["back", "digest"],
    },
    enabled=enabled,
)
def collapse(params: dict, ctx: fir_ext.Context) -> dict:
    global _awaiting_measure
    back = params.get("back")
    digest = params.get("digest")
    if not isinstance(back, int) or isinstance(back, bool) or back < 0:
        raise CollapseError("back must be an integer >= 0")
    if not isinstance(digest, str) or not digest.strip():
        raise CollapseError("digest must not be empty")

    sess, usage = _session(ctx)
    session_file = sess.get("file") or ""
    if not session_file or not os.path.isfile(session_file):
        raise CollapseError("collapse needs a persisted session transcript")
    path = branch_path(read_entries(session_file), sess.get("leafId") or "")
    target, collapsed, current = plan(path, back)

    tokens_before = int(usage.get("tokens") or 0)
    removed = est_tokens(collapsed)
    added = len(digest) // CHARS_PER_TOKEN
    span = "this turn so far" if back == 0 else f"{back} finished user turn(s) and this turn so far"
    ctx.branch_to(target, digest_summary(span, digest, current))

    now = time.time()
    lp = log_path(session_file, sess.get("id") or "session")
    with contextlib.suppress(OSError):
        append_log(
            lp,
            {
                "event": "collapse",
                "ts": now,
                "back": back,
                "target": target,
                "entries": len(collapsed),
                "tokens_before": tokens_before,
                "tokens_removed_est": removed,
                "digest_tokens_est": added,
                "tokens_after_est": max(tokens_before - removed + added, 0),
                "collapsed_calls": tool_calls(collapsed),
            },
        )
        _awaiting_measure = (lp, now)
    return {
        "content": [
            {
                "type": "text",
                "text": f"Collapsed {span} (~{removed:,} tokens) into your digest "
                f"(~{added:,} tokens). From your next step you see the digest instead.",
            }
        ]
    }


# --- hint ----------------------------------------------------------------


def hint_text(tokens: int, sizes: list[int]) -> str:
    recent = ", ".join(f"{s / 1000:.1f}k" for s in sizes)
    return (
        f"[turn-collapse] context {tokens / 1000:.0f}k tokens; last {len(sizes)} finished "
        f"user turns ~{recent} (oldest first). `collapse` back=k can fold the last k of "
        "them into a digest when you no longer need them verbatim."
    )


@fir_ext.on("agent_end")
def on_agent_end(params, ctx):
    """Measure the last collapse and leave the size hint. Never raises."""
    global _awaiting_measure
    if not enabled():
        return
    with contextlib.suppress(Exception):
        sess, usage = _session(ctx)
        tokens = int(usage.get("tokens") or 0)
        if _awaiting_measure is not None and tokens > 0:
            lp, ts = _awaiting_measure
            _awaiting_measure = None
            append_log(
                lp,
                {"event": "measured", "ts": time.time(), "collapse_ts": ts, "tokens_after": tokens},
            )
        if tokens < _min_tokens():
            return
        session_file = sess.get("file") or ""
        if not session_file or not os.path.isfile(session_file):
            return
        path = branch_path(read_entries(session_file), sess.get("leafId") or "")
        sizes = turn_sizes(path, HINT_TURNS)
        if sizes:
            ctx.prepend(hint_text(tokens, sizes))


fir_ext.run(name="turn-collapse")
