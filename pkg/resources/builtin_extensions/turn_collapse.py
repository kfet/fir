#!/usr/bin/env python3
# ---
# name: turn-collapse
# description: After each turn, ask the model whether finished turns can be replaced by a digest it writes, and do it; on by default
# builtin: true
# ---
"""turn-collapse — model-decided context collapse at turn boundaries.

Long sessions re-read every earlier turn on every request, and most of a
finished turn (file reads, greps, test output) is never looked at again.

Auto fold (on by default): when a run ends and the finished turns on the
branch hold at least ``autoMinTokens``, one side query asks the session's
own model to reply KEEP, or ``DIGEST back=k`` and a digest of the last k
turns. The query reads the main conversation from the prompt cache. The
extension then moves the conversation to the digest with
``ctx.branch_to``. It does nothing when a new message arrived meanwhile,
and never runs in one-shot print/json mode.

The old turns stay in the session file on the old branch; nothing is
deleted. The digest names that file.

``collapse(back, digest)`` tool (opt-in, ``"enabled": true``): the model
folds on its own initiative, also in the middle of a turn. ``back=0``
replaces its work since the current user message; ``back=k`` also
replaces the k finished user turns before it. The current user message is
kept verbatim.

Every decision is logged to ``turn-collapse-<session id>.jsonl`` next to
the session transcript, with the tool calls that were folded, so cost and
re-fetches can be measured.

``turn-collapse.json`` in a config dir (project ``.fir/`` wins over
``~/.config/fir/``); these are the defaults::

    {"auto": true, "autoMinTokens": 15000, "enabled": false}

``FIR_TURN_COLLAPSE=0`` turns everything off, ``1`` turns everything on;
the env wins over the file.
"""

from __future__ import annotations

import contextlib
import json
import os
import re
import time
from typing import Any

import fir_ext

CONFIG_FILENAME = "turn-collapse.json"
ENV_VAR = "FIR_TURN_COLLAPSE"
DEFAULT_AUTO_MIN_TOKENS = 15_000
IMAGE_TOKENS = 1_500
ONE_SHOT_MODES = ("text", "json")  # agent_info mode of `fir -p`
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


def _switch(key: str, default: bool) -> bool:
    env = os.environ.get(ENV_VAR, "").strip().lower()
    if env in ("1", "true", "on", "yes"):
        return True
    if env in ("0", "false", "off", "no"):
        return False
    value = _config().get(key)
    return value if isinstance(value, bool) else default


def enabled() -> bool:
    """Whether the model gets the ``collapse`` tool."""
    return _switch("enabled", False)


def auto_enabled() -> bool:
    return _switch("auto", True)


def _auto_min_tokens() -> int:
    try:
        return int(_config().get("autoMinTokens", DEFAULT_AUTO_MIN_TOKENS))
    except (TypeError, ValueError):
        return DEFAULT_AUTO_MIN_TOKENS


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


def _content_chars(content: Any) -> int:
    if isinstance(content, str):
        return len(content)
    n = 0
    for c in content if isinstance(content, list) else []:
        if not isinstance(c, dict):
            continue
        if c.get("type") == "image":
            n += IMAGE_TOKENS * CHARS_PER_TOKEN
        elif c.get("type") == "toolCall":
            n += len(c.get("name") or "") + len(json.dumps(c.get("arguments") or {}))
        else:
            n += len(c.get("text") or "") + len(c.get("thinking") or "")
    return n


def est_tokens(entries: list[dict[str, Any]]) -> int:
    n = 0
    for e in entries:
        if e.get("type") == "message":
            n += _content_chars((e.get("message") or {}).get("content"))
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


def turn_sizes(path: list[dict[str, Any]]) -> list[int]:
    """Estimated tokens of each user turn, oldest first."""
    users = [i for i, e in enumerate(path) if is_user_turn(e)]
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


# --- auto fold -----------------------------------------------------------

AUTO_PROMPT = """[turn-collapse] Decision step, not a user message. Do not do the task and do not call tools.
You resend every earlier turn on each call. Decide whether to replace finished turns with a digest.
DIGEST when their work is done and you need only the result: logs after a fix, files you read and will not edit, searches, debugging.
KEEP when the turns are small, or when later work needs their exact text, such as a file you are about to edit.
The digest is all you will see of those turns. Keep results, decisions, paths and open questions. Quote word for word any data, rule or constraint the user gave.
The next user message is not known yet.
Finished user turns, newest first (back=1 is the newest): {sizes}
Reply KEEP, or reply with "DIGEST back=<k>" on line 1 (k = how many of the newest turns to replace) and the digest after it."""


def parse_decision(text: str, turns: int) -> tuple[int, str] | None:
    """``(back, digest)``; ``(0, "")`` for KEEP; None for anything else."""
    text = text.strip()
    m = re.match(r"\W*DIGEST\s+back\s*=\s*(\d+)\W*\n(.*)", text, re.S)
    if m:
        back, digest = int(m.group(1)), m.group(2).strip()
        return (back, digest) if 1 <= back <= turns and digest else None
    return (0, "") if re.match(r"\W*KEEP\b", text) else None


def auto_summary(digest: str, session_file: str) -> str:
    return (
        "[turn-collapse] The finished turns before this point, as a digest you wrote. "
        f"Their full text is still in {session_file}; search it if you need an exact detail "
        "that is missing here.\n\n" + digest
    )


def auto_fold(ctx: fir_ext.Context) -> None:
    info = ctx.agent_info() or {}
    if info.get("mode") in ONE_SHOT_MODES:
        return
    sess = info.get("session") or {}
    session_file, leaf = sess.get("file") or "", sess.get("leafId") or ""
    if not leaf or not os.path.isfile(session_file):
        return
    path = branch_path(read_entries(session_file), leaf)
    users = [i for i, e in enumerate(path) if is_user_turn(e)]
    sizes = turn_sizes(path)
    if not users or sum(sizes) < _auto_min_tokens():
        return

    start = time.time()
    question = AUTO_PROMPT.format(sizes=", ".join(f"~{s / 1000:.1f}k" for s in reversed(sizes)))
    stream = ctx.side_query_stream(question)
    for _ in stream:
        pass
    reply = stream.result or {}
    usage = {k: reply.get(k, 0) for k in ("tokens_in", "tokens_out", "cache_read", "cache_write")}
    record: dict[str, Any] = {"event": "auto", "turn_tokens_est": sizes, "usage": usage}
    decision = parse_decision(reply.get("text") or "", len(users))
    if decision is None:
        record["decision"] = "invalid"
    elif decision[0] == 0:
        record["decision"] = "keep"
    else:
        back, digest = decision
        i = users[-back]
        target = path[i - 1]["id"] if i > 0 else "root"
        record["decision"] = "digest"
        try:
            # if_leaf: a message that arrived meanwhile must not be dropped.
            ctx.branch_to(target, auto_summary(digest, session_file), if_leaf=leaf)
        except RuntimeError as e:
            record.update(decision="late", error=str(e))
        record.update(
            back=back,
            tokens_removed_est=est_tokens(path[i:]),
            digest_tokens_est=len(digest) // CHARS_PER_TOKEN,
            collapsed_calls=tool_calls(path[i:]),
        )
    record.update(ts=time.time(), seconds=round(time.time() - start, 1))
    append_log(log_path(session_file, sess.get("id") or "session"), record)


@fir_ext.on("agent_end")
def on_agent_end(params, ctx):
    """Measure the last tool collapse, then auto fold. Never raises."""
    global _awaiting_measure
    if _awaiting_measure is not None:
        with contextlib.suppress(Exception):
            tokens = int(_session(ctx)[1].get("tokens") or 0)
            if tokens > 0:
                lp, ts = _awaiting_measure
                _awaiting_measure = None
                append_log(
                    lp,
                    {
                        "event": "measured",
                        "ts": time.time(),
                        "collapse_ts": ts,
                        "tokens_after": tokens,
                    },
                )
    if auto_enabled():
        with contextlib.suppress(Exception):
            auto_fold(ctx)


fir_ext.run(name="turn-collapse")
