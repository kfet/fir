#!/usr/bin/env python3
"""Tests for the handoff builtin extension.

Covers the validation logic in ``handoff.py``:

* content type / emptiness / length floor / length ceiling / line count;
* normalisation (trailing newline);
* end-to-end self_handoff handler calls restart_session with the briefing
  in ``prepend_context`` and a short natural prompt;
* the /handoff slash command injects a user-message asking the agent to
  write a briefing.

The ``ctx.restart_session`` round-trip itself is exercised through the
``demo_ext_test.py`` ``restart_demo`` tool — here we only verify the
extension's *local* logic, with a stub ctx.
"""

from __future__ import annotations

import json
import os
import shutil
import sys
import tempfile
import time
import unittest
from unittest import mock

_ext_dir = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "builtin_extensions")
_sdk_dir = os.path.join(
    os.path.dirname(os.path.abspath(__file__)),
    "..",
    "..",
    "extension",
    "sdk",
    "python",
)
sys.path.insert(0, _ext_dir)
sys.path.insert(0, _sdk_dir)

import fir_ext


def _load_handoff(cwd: str):
    """(Re-)import handoff.py with fir_ext.cwd pointed at ``cwd``.

    Forcing a re-import gives every test an isolated copy of the module's
    state.
    """
    if "handoff" in sys.modules:
        del sys.modules["handoff"]
    fir_ext.cwd = cwd
    with mock.patch.object(fir_ext, "run"):
        import handoff  # type: ignore[import-not-found]
    return handoff


class _StubContext:
    """Minimal stub of fir_ext.Context used by the tool handler.

    Captures restart_session calls (both prompt and prepend_context);
    everything else either no-ops or raises (so accidental usage during
    validation is surfaced).
    """

    def __init__(
        self,
        raise_on_restart: bool = False,
        session_file: str = "",
        session_id: str = "",
        side_query_reply: str = "",
        raise_on_side_query: bool = False,
    ):
        self.restart_calls: list[tuple[str, str]] = []
        self.user_messages: list[str] = []
        self.raise_on_restart = raise_on_restart
        self.restart_waits: list[bool] = []
        self.unanswered = False
        self.observable_writes: list[tuple[str, str, str]] = []
        self._session_file = session_file
        self._session_id = session_id
        self._side_query_reply = side_query_reply
        self._raise_on_side_query = raise_on_side_query
        self.side_query_calls: list[str] = []
        self.side_query_kwargs: list[dict] = []

    def side_query(self, question: str, **kwargs) -> str:
        self.side_query_calls.append(question)
        self.side_query_kwargs.append(kwargs)
        if self._raise_on_side_query:
            raise RuntimeError("simulated side_query failure")
        return self._side_query_reply

    def restart_session(self, prompt: str, prepend_context: str = "", wait: bool = False) -> None:
        if self.raise_on_restart:
            raise RuntimeError("simulated restart failure")
        if wait and self.unanswered:
            raise RuntimeError(
                "cannot hand off with next_step=wait: 1 user message(s) not "
                "answered yet. Answer the user's last message as text, then "
                "call self_handoff again"
            )
        self.restart_calls.append((prompt, prepend_context))
        self.restart_waits.append(wait)

    def send_user_message(self, content: str, deliver_as: str | None = None) -> None:
        del deliver_as
        self.user_messages.append(content)

    def get_session_file(self) -> str:
        return self._session_file

    def get_session_id(self) -> str:
        return self._session_id

    def put_observable(self, key: str, slug: str, detail: str = "") -> None:
        self.observable_writes.append((key, slug, detail))


def _good_content() -> str:
    """A content body that satisfies every validation rule.

    >=200 chars after strip, >=3 non-blank lines, <=64 KB.
    """
    return (
        "# Self-Handoff\n"
        "\n"
        "## Context\n"
        "Working on the reliable-self-handoff branch. The handoff extension "
        "carries the briefing in-context via restart_session's "
        "prepend_context, no filesystem artifact is written.\n"
        "\n"
        "## Next\n"
        "Run review-and-fix; merge to main.\n"
    )


# ---------------------------------------------------------------------------
# Validation
# ---------------------------------------------------------------------------


class TestValidateContent(unittest.TestCase):
    def setUp(self) -> None:
        self.tmp = tempfile.mkdtemp()
        self.handoff = _load_handoff(self.tmp)

    def tearDown(self) -> None:
        shutil.rmtree(self.tmp, ignore_errors=True)

    def test_rejects_non_string(self) -> None:
        err, _ = self.handoff._validate_content(42)
        self.assertIsNotNone(err)
        assert err is not None
        self.assertIn("must be a string", err)

    def test_rejects_empty(self) -> None:
        err, _ = self.handoff._validate_content("")
        self.assertIsNotNone(err)

    def test_rejects_whitespace_only(self) -> None:
        err, _ = self.handoff._validate_content("   \n\n  \t\n")
        self.assertIsNotNone(err)

    def test_rejects_too_short(self) -> None:
        err, _ = self.handoff._validate_content("short briefing\nline two\nline three")
        self.assertIsNotNone(err)
        assert err is not None
        self.assertIn("too short", err)

    def test_rejects_too_long(self) -> None:
        body = "x" * (self.handoff.MAX_CONTENT_LEN + 1)
        err, _ = self.handoff._validate_content(body)
        self.assertIsNotNone(err)
        assert err is not None
        self.assertIn("too long", err)

    def test_rejects_too_few_lines(self) -> None:
        single = "x" * 220
        err, _ = self.handoff._validate_content(single)
        self.assertIsNotNone(err)
        assert err is not None
        self.assertIn("non-blank line", err)

    def test_accepts_good_content(self) -> None:
        err, normalised = self.handoff._validate_content(_good_content())
        self.assertIsNone(err)
        self.assertTrue(normalised.endswith("\n"))

    def test_normalises_trailing_newline(self) -> None:
        body = _good_content().rstrip("\n")
        _, normalised = self.handoff._validate_content(body)
        self.assertTrue(normalised.endswith("\n"))
        self.assertFalse(normalised.endswith("\n\n"))


# ---------------------------------------------------------------------------
# End-to-end self_handoff handler
# ---------------------------------------------------------------------------


class TestSelfHandoffHandler(unittest.TestCase):
    def setUp(self) -> None:
        self.tmp = tempfile.mkdtemp()
        self.handoff = _load_handoff(self.tmp)

    def tearDown(self) -> None:
        shutil.rmtree(self.tmp, ignore_errors=True)

    def test_validation_failure_returns_error_no_restart(self) -> None:
        ctx = _StubContext()
        result = self.handoff.self_handoff({"content": "too short"}, ctx)
        self.assertTrue(result.get("is_error"))
        self.assertEqual(ctx.restart_calls, [])

    def test_missing_content_returns_error(self) -> None:
        ctx = _StubContext()
        result = self.handoff.self_handoff({}, ctx)
        self.assertTrue(result.get("is_error"))
        self.assertEqual(ctx.restart_calls, [])

    def test_happy_path_passes_briefing_via_prepend_context(self) -> None:
        ctx = _StubContext()
        good = _good_content()
        result = self.handoff.self_handoff({"content": good, "next_step": "run make all"}, ctx)
        self.assertFalse(result.get("is_error"), result)
        self.assertEqual(len(ctx.restart_calls), 1)
        prompt, prepend = ctx.restart_calls[0]
        self.assertIn("handoff", prompt.lower())
        # Briefing travels in prepend_context, modulo trailing-newline
        # normalisation done by _validate_content.
        self.assertIn(good.rstrip("\n"), prepend)

    def test_missing_next_step_returns_error_no_restart(self) -> None:
        ctx = _StubContext()
        for params in (
            {"content": _good_content()},
            {"content": _good_content(), "next_step": "  "},
        ):
            result = self.handoff.self_handoff(params, ctx)
            self.assertTrue(result.get("is_error"))
            self.assertIn("next_step", result["content"][0]["text"])
        self.assertEqual(ctx.restart_calls, [])

    def test_too_long_next_step_returns_error(self) -> None:
        ctx = _StubContext()
        step = "x" * (self.handoff.MAX_NEXT_STEP_LEN + 1)
        result = self.handoff.self_handoff({"content": _good_content(), "next_step": step}, ctx)
        self.assertTrue(result.get("is_error"))
        self.assertEqual(ctx.restart_calls, [])

    def test_next_step_tells_child_to_resume_without_asking(self) -> None:
        """Regression: after a handoff mid-work, the child stopped to ask the
        user which next step to do first. The prompt must carry the parent's
        next step and say to start it without asking."""
        ctx = _StubContext()
        step = "Fix the failing test in foo_test.go, then run make all."
        self.handoff.self_handoff({"content": _good_content(), "next_step": step}, ctx)
        prompt, _ = ctx.restart_calls[0]
        self.assertIn(step, prompt)
        self.assertIn("Resume now", prompt)
        self.assertIn("Do not ask the user", prompt)
        self.assertIn("not a user message", prompt.lower())

    def test_wait_next_step_tells_child_to_wait(self) -> None:
        for step in ("wait", "WAIT", "`wait`", " wait. "):
            ctx = _StubContext()
            self.handoff.self_handoff({"content": _good_content(), "next_step": step}, ctx)
            prompt, _ = ctx.restart_calls[0]
            self.assertIn("has not replied yet", prompt, step)
            self.assertIn("Do nothing until they do", prompt)
            self.assertIn("do not repeat the previous agent's question", prompt)
            self.assertNotIn("Resume now", prompt)
            self.assertIn("not a user message", prompt.lower())
            self.assertEqual(ctx.restart_waits, [True])

    def test_resume_next_step_is_not_wait(self) -> None:
        ctx = _StubContext()
        self.handoff.self_handoff({"content": _good_content(), "next_step": "run make"}, ctx)
        self.assertEqual(ctx.restart_waits, [False])

    def test_wait_with_unanswered_message_is_rejected(self) -> None:
        """Regression: a wait handoff with the user's message unanswered
        left the new session told to do nothing. fir refuses it; the tool
        error must tell the model to answer as text first."""
        ctx = _StubContext()
        ctx.unanswered = True
        result = self.handoff.self_handoff({"content": _good_content(), "next_step": "wait"}, ctx)
        self.assertTrue(result.get("is_error"))
        text = result["content"][0]["text"]
        self.assertIn("Answer the user's last message as text, then call self_handoff again", text)
        self.assertNotIn("not available in this session's mode", text)
        self.assertEqual(ctx.restart_calls, [])

    def test_schema_requires_next_step(self) -> None:
        self.assertEqual(self.handoff._TOOL_PARAMS["required"], ["content", "next_step"])

    def test_briefing_is_labelled_as_agent_written_not_user(self) -> None:
        """Regression: children called a parent agent's rule a "user order".

        The briefing rides in an authoritative [SYS_EXT] block, so it must
        say up front that the previous agent wrote it, and that its claims
        about what the user wants are not user orders.
        """
        ctx = _StubContext()
        good = _good_content()
        self.handoff.self_handoff({"content": good, "next_step": "run make all"}, ctx)
        prompt, prepend = ctx.restart_calls[0]
        header = prepend[: prepend.index(good.rstrip("\n"))]
        self.assertIn("previous agent", header)
        self.assertIn("not the user", header)
        # The continuation prompt arrives user-role: it must not pose as user.
        self.assertIn("not a user message", prompt.lower())

    def test_no_filesystem_artifact_written(self) -> None:
        """Handoff must not create .fir/ or any file in the cwd."""
        ctx = _StubContext()
        self.handoff.self_handoff({"content": _good_content(), "next_step": "run make all"}, ctx)
        # No .fir directory should be created by the handoff.
        self.assertFalse(
            os.path.exists(os.path.join(self.tmp, ".fir")),
            "handoff must not create .fir/ in cwd",
        )
        # Cwd should remain empty.
        self.assertEqual(os.listdir(self.tmp), [])

    def test_restart_failure_surfaces_as_tool_error(self) -> None:
        ctx = _StubContext(raise_on_restart=True)
        result = self.handoff.self_handoff(
            {"content": _good_content(), "next_step": "run make all"}, ctx
        )
        self.assertTrue(result.get("is_error"))
        text = result["content"][0]["text"]
        self.assertIn("requires session-restart support", text)
        self.assertIn("simulated restart failure", text)


# ---------------------------------------------------------------------------
# /handoff slash command
# ---------------------------------------------------------------------------


class TestSlashCommand(unittest.TestCase):
    def setUp(self) -> None:
        self.tmp = tempfile.mkdtemp()
        self.handoff = _load_handoff(self.tmp)

    def tearDown(self) -> None:
        shutil.rmtree(self.tmp, ignore_errors=True)

    def test_no_args_injects_briefing_prompt(self) -> None:
        ctx = _StubContext()
        result = self.handoff.cmd_handoff([], ctx)
        self.assertIn("message", result)
        self.assertEqual(len(ctx.user_messages), 1)
        msg = ctx.user_messages[0]
        self.assertIn("self_handoff", msg)
        self.assertIn("/handoff", msg)
        self.assertNotIn("Additional focus", msg)

    def test_args_appended_as_focus_hints(self) -> None:
        ctx = _StubContext()
        self.handoff.cmd_handoff(["focus", "on", "the", "parser"], ctx)
        self.assertEqual(len(ctx.user_messages), 1)
        self.assertIn("Additional focus", ctx.user_messages[0])
        self.assertIn("focus on the parser", ctx.user_messages[0])

    def test_does_not_call_restart_or_write(self) -> None:
        ctx = _StubContext()
        self.handoff.cmd_handoff([], ctx)
        self.assertEqual(ctx.restart_calls, [])
        self.assertEqual(os.listdir(self.tmp), [])


# ---------------------------------------------------------------------------
# Bookmark helpers — pure-function unit tests
# ---------------------------------------------------------------------------


def _write_jsonl(path: str, rows: list[dict]) -> None:
    import json

    with open(path, "wb") as f:
        for row in rows:
            f.write((json.dumps(row) + "\n").encode())


def _read_jsonl(path: str) -> list[dict]:
    with open(path, "rb") as f:
        return [json.loads(line) for line in f.read().splitlines() if line.strip()]


class TestBookmarksPath(unittest.TestCase):
    def setUp(self) -> None:
        self.tmp = tempfile.mkdtemp()
        self.handoff = _load_handoff(self.tmp)

    def tearDown(self) -> None:
        shutil.rmtree(self.tmp, ignore_errors=True)

    def test_path_is_sibling_of_transcript(self) -> None:
        session_file = os.path.join(self.tmp, "20250522-100000_abc-xyz.jsonl")
        ctx = _StubContext(session_file=session_file, session_id="abc-xyz")
        got = self.handoff._bookmarks_path(ctx)
        self.assertEqual(got, os.path.join(self.tmp, "bookmarks-abc-xyz.jsonl"))

    def test_no_session_file_returns_empty_string(self) -> None:
        ctx = _StubContext(session_file="", session_id="abc")
        self.assertEqual(self.handoff._bookmarks_path(ctx), "")


class TestFindTurnByQuote(unittest.TestCase):
    def setUp(self) -> None:
        self.tmp = tempfile.mkdtemp()
        self.handoff = _load_handoff(self.tmp)
        self.path = os.path.join(self.tmp, "transcript.jsonl")
        # Header first (no `type` field — must be skipped).
        _write_jsonl(
            self.path,
            [
                {"id": "test-session", "model": "test"},
                {
                    "type": "message",
                    "id": "e1",
                    "timestamp": "2025-05-22T14:00:00",
                    "message": {"role": "user", "content": "alpha bravo charlie"},
                },
                {
                    "type": "message",
                    "id": "e2",
                    "timestamp": "2025-05-22T14:05:00",
                    "message": {"role": "assistant", "content": "alpha delta"},
                },
                {
                    "type": "message",
                    "id": "e3",
                    "timestamp": "2025-05-22T14:10:00",
                    "message": {"role": "user", "content": "epsilon zeta"},
                },
                {
                    "type": "message",
                    "id": "e4",
                    "timestamp": "2025-05-22T14:15:00",
                    "message": {"role": "assistant", "content": "line one\nline two"},
                },
            ],
        )
        # Go's encoding/json escapes HTML-sensitive bytes by default;
        # a quote copied from context contains "<tag>", not the raw
        # "\\u003ctag\\u003e" bytes in the transcript. Append one such
        # line manually so the decoded-field search path is exercised.
        with open(self.path, "ab") as f:
            f.write(
                b'{"type":"message","id":"e5",'
                b'"timestamp":"2025-05-22T14:20:00",'
                b'"message":{"role":"user",'
                b'"content":"use \\u003ctag\\u003e now"}}\n'
            )

    def tearDown(self) -> None:
        shutil.rmtree(self.tmp, ignore_errors=True)

    def test_exact_match_returns_entry(self) -> None:
        entry, count = self.handoff._find_turn_by_quote(self.path, "epsilon zeta")
        assert entry is not None
        self.assertEqual(entry["id"], "e3")
        self.assertEqual(count, 1)

    def test_ambiguous_match_returns_most_recent(self) -> None:
        entry, count = self.handoff._find_turn_by_quote(self.path, "alpha")
        assert entry is not None
        # e2 is more recent than e1.
        self.assertEqual(entry["id"], "e2")
        self.assertEqual(count, 2)

    def test_decoded_newline_match_returns_entry(self) -> None:
        entry, count = self.handoff._find_turn_by_quote(self.path, "line one\nline two")
        assert entry is not None
        self.assertEqual(entry["id"], "e4")
        self.assertEqual(count, 1)

    def test_decoded_go_html_escape_match_returns_entry(self) -> None:
        entry, count = self.handoff._find_turn_by_quote(self.path, "use <tag> now")
        assert entry is not None
        self.assertEqual(entry["id"], "e5")
        self.assertEqual(count, 1)

    def test_no_match_returns_none(self) -> None:
        entry, count = self.handoff._find_turn_by_quote(self.path, "nonexistent substring")
        self.assertIsNone(entry)
        self.assertEqual(count, 0)

    def test_missing_file_returns_none(self) -> None:
        entry, count = self.handoff._find_turn_by_quote(
            os.path.join(self.tmp, "does-not-exist.jsonl"), "anything"
        )
        self.assertIsNone(entry)
        self.assertEqual(count, 0)

    def test_header_line_is_skipped(self) -> None:
        # The header has neither `type` nor a message; substring match on
        # "test-session" should find nothing bookmarkable.
        entry, count = self.handoff._find_turn_by_quote(self.path, "test-session")
        self.assertIsNone(entry)
        self.assertEqual(count, 0)


class TestRenderCard(unittest.TestCase):
    def setUp(self) -> None:
        self.tmp = tempfile.mkdtemp()
        self.handoff = _load_handoff(self.tmp)

    def tearDown(self) -> None:
        shutil.rmtree(self.tmp, ignore_errors=True)

    def test_zero_bookmarks(self) -> None:
        slug, detail = self.handoff._render_card("/p/bookmarks.jsonl", [])
        self.assertEqual(slug, "0 pinned")
        self.assertIn("/p/bookmarks.jsonl", detail)

    def test_singular_phrasing(self) -> None:
        rows = [
            {
                "id": "e1",
                "timestamp": "2025-05-22T14:32:00",
                "_bookmark_note": "schema",
            }
        ]
        slug, detail = self.handoff._render_card("/p/b.jsonl", rows)
        self.assertEqual(slug, "1 pinned")
        self.assertIn("1 bookmark (", detail)  # singular, not "bookmarks"
        self.assertIn("14:32  schema", detail)

    def test_multiple_bookmarks_include_path_and_time_prefix(self) -> None:
        rows = [
            {"id": "e1", "timestamp": "2025-05-22T14:32:00", "_bookmark_note": "schema"},
            {"id": "e2", "timestamp": "2025-05-22T14:45:00", "_bookmark_note": "skip auth"},
        ]
        slug, detail = self.handoff._render_card("/p/b.jsonl", rows)
        self.assertEqual(slug, "2 pinned")
        self.assertIn("2 bookmarks (/p/b.jsonl):", detail)
        self.assertIn("14:32  schema", detail)
        self.assertIn("14:45  skip auth", detail)

    def test_slug_never_exceeds_24_chars(self) -> None:
        rows = [
            {"_bookmark_note": f"n{i}", "timestamp": f"2025-05-22T14:{i:02d}:00", "id": f"e{i}"}
            for i in range(999)
        ]
        slug, _detail = self.handoff._render_card("/p/b.jsonl", rows)
        self.assertLessEqual(len(slug), 24, slug)


class TestEntrySortKey(unittest.TestCase):
    def setUp(self) -> None:
        self.tmp = tempfile.mkdtemp()
        self.handoff = _load_handoff(self.tmp)

    def tearDown(self) -> None:
        shutil.rmtree(self.tmp, ignore_errors=True)

    def test_primary_key_is_original_timestamp(self) -> None:
        a = {"id": "a", "timestamp": "2025-05-22T14:00:00"}
        b = {"id": "b", "timestamp": "2025-05-22T13:00:00"}
        # Sorting [a, b] ascending should put b first.
        got = sorted([a, b], key=self.handoff._entry_sort_key)
        self.assertEqual([e["id"] for e in got], ["b", "a"])

    def test_id_breaks_ties(self) -> None:
        a = {"id": "alpha", "timestamp": "2025-05-22T14:00:00"}
        b = {"id": "bravo", "timestamp": "2025-05-22T14:00:00"}
        got = sorted([b, a], key=self.handoff._entry_sort_key)
        self.assertEqual([e["id"] for e in got], ["alpha", "bravo"])


class TestSelfHandoffPointerStub(unittest.TestCase):
    """Stub-context coverage for the pointer-line append in self_handoff."""

    def setUp(self) -> None:
        self.tmp = tempfile.mkdtemp()
        self.handoff = _load_handoff(self.tmp)
        self.session_file = os.path.join(self.tmp, "transcript.jsonl")
        self.bookmarks = os.path.join(self.tmp, "bookmarks-sid.jsonl")
        # Minimal transcript so any quote scan that happens during
        # self_handoff (it shouldn't) doesn't crash.
        _write_jsonl(
            self.session_file,
            [
                {"id": "h", "model": "m"},
                {
                    "type": "message",
                    "id": "e1",
                    "timestamp": "2025-05-22T14:00:00",
                    "message": {"role": "user", "content": "hi"},
                },
            ],
        )

    def tearDown(self) -> None:
        shutil.rmtree(self.tmp, ignore_errors=True)

    def _good(self) -> str:
        return _good_content()

    def test_no_bookmarks_file_no_pointer(self) -> None:
        ctx = _StubContext(session_file=self.session_file, session_id="sid")
        self.handoff.self_handoff({"content": self._good(), "next_step": "run make all"}, ctx)
        prepend = ctx.restart_calls[0][1]
        self.assertNotIn("Bookmarks from parent session", prepend)

    def test_empty_file_no_pointer(self) -> None:
        open(self.bookmarks, "wb").close()
        ctx = _StubContext(session_file=self.session_file, session_id="sid")
        self.handoff.self_handoff({"content": self._good(), "next_step": "run make all"}, ctx)
        prepend = ctx.restart_calls[0][1]
        self.assertNotIn("Bookmarks from parent session", prepend)

    def test_non_empty_file_appends_pointer_with_absolute_path(self) -> None:
        _write_jsonl(
            self.bookmarks,
            [
                {
                    "type": "message",
                    "id": "e1",
                    "timestamp": "2025-05-22T14:00:00",
                    "message": {"role": "user", "content": "hi"},
                    "_bookmark_note": "the first turn",
                }
            ],
        )
        ctx = _StubContext(session_file=self.session_file, session_id="sid")
        self.handoff.self_handoff({"content": self._good(), "next_step": "run make all"}, ctx)
        prepend = ctx.restart_calls[0][1]
        self.assertIn("Bookmarks from parent session", prepend)
        self.assertIn(self.bookmarks, prepend)
        # Briefing body still present and ahead of the pointer.
        self.assertIn("Self-Handoff", prepend)
        self.assertLess(
            prepend.index("Self-Handoff"),
            prepend.index("Bookmarks from parent session"),
        )

    def test_digest_lists_notes_in_utc_chronological(self) -> None:
        _write_jsonl(
            self.bookmarks,
            [
                {
                    "id": "a",
                    "timestamp": "2025-05-22T14:05:00+03:00",
                    "_bookmark_note": "first  note",
                },
                {
                    "id": "b",
                    "timestamp": "2025-05-22T12:30:00.123456789Z",
                    "_bookmark_note": "second note",
                },
            ],
        )
        ctx = _StubContext(session_file=self.session_file, session_id="sid")
        self.handoff.self_handoff({"content": self._good(), "next_step": "run make all"}, ctx)
        prepend = ctx.restart_calls[0][1]
        self.assertIn("- 11:05 (UTC) first note", prepend)
        self.assertIn("- 12:30 (UTC) second note", prepend)
        self.assertLess(prepend.index("first note"), prepend.index("second note"))
        self.assertLess(prepend.index("Self-Handoff"), prepend.index("first note"))
        self.assertLess(prepend.index("second note"), prepend.index(self.bookmarks))
        self.assertNotIn("earlier)", prepend)

    def test_digest_caps_with_earlier_count(self) -> None:
        cap = self.handoff._DIGEST_MAX_BOOKMARKS
        _write_jsonl(
            self.bookmarks,
            [
                {
                    "id": f"e{i:03d}",
                    "timestamp": f"2025-05-22T10:{i % 60:02d}:00Z",
                    "_bookmark_note": f"note-{i:03d}",
                }
                for i in range(cap + 5)
            ],
        )
        ctx = _StubContext(session_file=self.session_file, session_id="sid")
        self.handoff.self_handoff({"content": self._good(), "next_step": "run make all"}, ctx)
        prepend = ctx.restart_calls[0][1]
        self.assertIn("(+5 earlier)", prepend)
        self.assertNotIn("note-004", prepend)
        self.assertIn("note-005", prepend)
        self.assertIn(f"note-{cap + 4:03d}", prepend)

    def test_hhmm_utc_fallback(self) -> None:
        self.assertEqual(self.handoff._hhmm_utc("2025-05-22T14:00:00"), "14:00")
        self.assertEqual(self.handoff._hhmm_utc("garbage"), "")
        self.assertEqual(self.handoff._hhmm_utc("2025-05-22T23:30:00-07:00"), "06:30")


class TestBookmarkMigration(unittest.TestCase):
    """One-time repair of v1 bookmarks that self-matched the bookmark call."""

    SID = "abc12345-dead-beef-0000-000000000001"
    QUOTE = "msgs = agent.StripUnmatchedToolCalls(msgs)"

    def setUp(self) -> None:
        self.tmp = tempfile.mkdtemp()
        self.handoff = _load_handoff(self.tmp)
        # Realistic layout: <config>/sessions/<slug>/<ts>_<sid>.jsonl
        self.config = os.path.join(self.tmp, "config")
        self.slug_dir = os.path.join(self.config, "sessions", "--proj--")
        os.makedirs(self.slug_dir, exist_ok=True)
        self.transcript = os.path.join(self.slug_dir, f"2026-06-02T07-30-00Z_{self.SID}.jsonl")
        self.bookmarks = os.path.join(self.slug_dir, f"bookmarks-{self.SID}.jsonl")
        self.cards = self.transcript + ".cards"

        # Transcript: the real turn + a later bookmark-call turn.
        self.real_turn = {
            "type": "message",
            "id": "e-real",
            "parentId": "",
            "timestamp": "2026-06-02T07:33:23",
            "message": {"role": "assistant", "content": f"Applied:\n{self.QUOTE}\ngreen."},
        }
        self.bm_call_turn = {
            "type": "message",
            "id": "e-bmcall",
            "parentId": "",
            "timestamp": "2026-06-02T07:34:45",
            "message": {
                "role": "assistant",
                "content": [
                    {
                        "type": "toolCall",
                        "name": "bookmark",
                        "arguments": {"quote": self.QUOTE, "note": "the fix"},
                    },
                ],
            },
        }
        _write_jsonl(
            self.transcript,
            [
                {"id": self.SID, "model": "m"},
                self.real_turn,
                self.bm_call_turn,
            ],
        )
        # v1 bookmarks file: stores the bookmark-call turn (the bug).
        v1_entry = dict(self.bm_call_turn)
        v1_entry["_bookmark_note"] = "the fix"
        _write_jsonl(self.bookmarks, [v1_entry])
        # Persisted card with the wrong (bookmark-call) timestamp.
        with open(self.cards, "w") as f:
            json.dump(
                [
                    {"source": "aside", "key": "query/1", "slug": "x", "detail": "unrelated"},
                    {
                        "source": "handoff",
                        "key": "bookmarks",
                        "slug": "1 pinned",
                        "detail": f"1 bookmark ({self.bookmarks}):\n- 07:34  the fix",
                    },
                ],
                f,
            )
        # Simulate an INACTIVE session: backdate the .cards mtime so the
        # direct-rewrite path's live-writer guard lets the sweep proceed.
        old = time.time() - 3600
        os.utime(self.cards, (old, old))

    def tearDown(self) -> None:
        shutil.rmtree(self.tmp, ignore_errors=True)

    def _stub_ctx(self):
        return _StubContext(session_file=self.transcript, session_id=self.SID)

    def test_repair_swaps_in_real_turn_and_preserves_note(self) -> None:
        changed = self.handoff._repair_bookmarks_file(self.bookmarks)
        self.assertTrue(changed)
        rows = _read_jsonl(self.bookmarks)
        self.assertEqual(len(rows), 1)
        self.assertEqual(rows[0]["id"], "e-real")
        self.assertEqual(rows[0]["timestamp"], "2026-06-02T07:33:23")
        self.assertEqual(rows[0]["_bookmark_note"], "the fix")
        # The repaired entry is no longer a bookmark call.
        self.assertFalse(self.handoff._is_bookmark_call(rows[0]))

    def test_repair_patches_persisted_card(self) -> None:
        self.handoff._repair_bookmarks_file(self.bookmarks)
        with open(self.cards) as f:
            cards = json.load(f)
        bm = next(c for c in cards if c.get("key") == "bookmarks")
        # Card now reflects the real turn's HH:MM (07:33), not 07:34.
        self.assertIn("07:33", bm["detail"])
        self.assertEqual(bm["slug"], "1 pinned")
        # Unrelated card left intact.
        self.assertTrue(any(c.get("source") == "aside" for c in cards))

    def test_repair_is_idempotent(self) -> None:
        self.assertTrue(self.handoff._repair_bookmarks_file(self.bookmarks))
        # Second pass: nothing left to fix.
        self.assertFalse(self.handoff._repair_bookmarks_file(self.bookmarks))

    def test_repair_keeps_entry_when_transcript_missing(self) -> None:
        os.remove(self.transcript)
        # No sibling transcript → can't re-resolve → entry kept, note safe.
        self.assertFalse(self.handoff._repair_bookmarks_file(self.bookmarks))
        rows = _read_jsonl(self.bookmarks)
        self.assertEqual(rows[0]["_bookmark_note"], "the fix")

    def test_sibling_transcript_is_not_another_log(self) -> None:
        d = os.path.dirname(self.bookmarks)
        sid = os.path.basename(self.bookmarks)[len("bookmarks-") : -len(".jsonl")]
        os.remove(self.transcript)
        for prefix in ("ctx-", "turn-collapse-"):
            with open(os.path.join(d, f"{prefix}{sid}.jsonl"), "w"):
                pass
        self.assertEqual(self.handoff._sibling_transcript(self.bookmarks), "")

    def test_run_migration_once_repairs_and_marks_done(self) -> None:
        self.handoff._run_migration_once(self.transcript)
        rows = _read_jsonl(self.bookmarks)
        self.assertEqual(rows[0]["id"], "e-real")
        marker = os.path.join(self.config, self.handoff._MIGRATION_MARKER)
        self.assertTrue(os.path.exists(marker))

    def test_run_migration_once_short_circuits_on_marker(self) -> None:
        marker = os.path.join(self.config, self.handoff._MIGRATION_MARKER)
        with open(marker, "w") as f:
            f.write(str(self.handoff._MIGRATION_VERSION))
        self.handoff._run_migration_once(self.transcript)
        # Marker present at current version → no repair performed.
        rows = _read_jsonl(self.bookmarks)
        self.assertEqual(rows[0]["id"], "e-bmcall")

    def test_run_migration_once_leaves_no_sweep_lock(self) -> None:
        # The old O_EXCL ".lock" elector is gone — nothing to leak/wedge.
        self.handoff._run_migration_once(self.transcript)
        marker = os.path.join(self.config, self.handoff._MIGRATION_MARKER)
        self.assertFalse(os.path.exists(marker + ".lock"))

    def test_repair_skips_file_locked_by_live_session(self) -> None:
        import fcntl

        # Simulate a concurrent live session holding the file lock.
        lock_path = self.bookmarks + ".lock"
        fd = os.open(lock_path, os.O_CREAT | os.O_RDWR, 0o644)
        fcntl.flock(fd, fcntl.LOCK_EX)
        try:
            changed = self.handoff._repair_bookmarks_file(self.bookmarks)
        finally:
            fcntl.flock(fd, fcntl.LOCK_UN)
            os.close(fd)
        # Migration backed off; the file is untouched (no lost update).
        self.assertFalse(changed)
        rows = _read_jsonl(self.bookmarks)
        self.assertEqual(rows[0]["id"], "e-bmcall")

    def test_session_start_self_heals_own_file_despite_marker(self) -> None:
        # Straggler: a session upgraded AFTER the global sweep marked done
        # still repairs its own file on session_start (covers /reexec,
        # which keeps the same session id + file).
        marker = os.path.join(self.config, self.handoff._MIGRATION_MARKER)
        with open(marker, "w") as f:
            f.write(str(self.handoff._MIGRATION_VERSION))
        ctx = self._stub_ctx()
        self.handoff.on_session_start({}, ctx)
        rows = _read_jsonl(self.bookmarks)
        self.assertEqual(rows[0]["id"], "e-real")
        self.assertEqual(rows[0]["_bookmark_note"], "the fix")
        # The current session republishes its card via put_observable
        # (fir core owns the .cards write) — it does NOT directly rewrite
        # the .cards file for its own live session.
        writes = [w for w in ctx.observable_writes if w[0] == "bookmarks"]
        self.assertTrue(writes, "self-heal must publish via ctx.put_observable")
        self.assertIn("07:33", writes[-1][2])


class TestParsePinBranch(unittest.TestCase):
    def setUp(self) -> None:
        self.tmp = tempfile.mkdtemp()
        self.handoff = _load_handoff(self.tmp)

    def tearDown(self) -> None:
        shutil.rmtree(self.tmp, ignore_errors=True)

    def test_skip_returns_empty(self) -> None:
        self.assertEqual(self.handoff._parse_pin_branch("SKIP"), [])
        self.assertEqual(self.handoff._parse_pin_branch("  skip \n"), [])

    def test_empty_returns_empty(self) -> None:
        self.assertEqual(self.handoff._parse_pin_branch(""), [])
        self.assertEqual(self.handoff._parse_pin_branch("\n\n"), [])

    def test_single_pair(self) -> None:
        got = self.handoff._parse_pin_branch("final schema ||| the DB schema")
        self.assertEqual(got, [("final schema", "the DB schema")])

    def test_multiple_pairs(self) -> None:
        out = "alpha ||| note a\nbravo ||| note b\n"
        self.assertEqual(
            self.handoff._parse_pin_branch(out),
            [("alpha", "note a"), ("bravo", "note b")],
        )

    def test_tolerates_bullets_and_fences(self) -> None:
        out = "```\n- alpha ||| note a\n* bravo ||| note b\n```"
        self.assertEqual(
            self.handoff._parse_pin_branch(out),
            [("alpha", "note a"), ("bravo", "note b")],
        )

    def test_skips_lines_without_delimiter_or_empty_sides(self) -> None:
        out = "no delimiter here\n ||| empty quote\nquote ||| \nok ||| good"
        self.assertEqual(self.handoff._parse_pin_branch(out), [("ok", "good")])

    def test_note_keeps_internal_delimiter_split_once(self) -> None:
        got = self.handoff._parse_pin_branch("q ||| a ||| b")
        self.assertEqual(got, [("q", "a ||| b")])


class TestPinTool(unittest.TestCase):
    def setUp(self) -> None:
        self.tmp = tempfile.mkdtemp()
        self.handoff = _load_handoff(self.tmp)
        self.session_file = os.path.join(self.tmp, "20250522_sess.jsonl")
        _write_jsonl(
            self.session_file,
            [
                {"id": "sess", "model": "test"},
                {
                    "type": "message",
                    "id": "e1",
                    "timestamp": "2025-05-22T14:00:00",
                    "message": {"role": "user", "content": "alpha bravo charlie"},
                },
                {
                    "type": "message",
                    "id": "e2",
                    "timestamp": "2025-05-22T14:05:00",
                    "message": {"role": "assistant", "content": "epsilon zeta"},
                },
            ],
        )
        self.bm_path = os.path.join(self.tmp, "bookmarks-sess.jsonl")

    def tearDown(self) -> None:
        shutil.rmtree(self.tmp, ignore_errors=True)

    def _ctx(self, reply: str = "", **kw):
        return _StubContext(
            session_file=self.session_file, session_id="sess", side_query_reply=reply, **kw
        )

    def test_writes_resolved_bookmarks(self) -> None:
        ctx = self._ctx("alpha bravo ||| first turn\nepsilon ||| second turn")
        res = self.handoff.pin({}, ctx)
        self.assertFalse(res["is_error"])
        self.assertEqual(len(ctx.side_query_calls), 1)
        # The branch must run with thinking OFF — it is mechanical quote
        # extraction, and leaving thinking on 400s on thinking-enabled models
        # (budget_tokens < 1024). Regression guard for that production bug.
        self.assertEqual(ctx.side_query_kwargs[0].get("effort"), "off")
        rows = _read_jsonl(self.bm_path)
        self.assertEqual(len(rows), 2)
        notes = {r["_bookmark_note"] for r in rows}
        self.assertEqual(notes, {"first turn", "second turn"})

    def test_skip_writes_nothing(self) -> None:
        ctx = self._ctx("SKIP")
        res = self.handoff.pin({}, ctx)
        self.assertFalse(res["is_error"])
        self.assertFalse(os.path.exists(self.bm_path))

    def test_unresolvable_quote_is_swallowed(self) -> None:
        ctx = self._ctx("nonexistent quote text ||| nope")
        res = self.handoff.pin({}, ctx)
        # Never errors back to the model — pinning is a free reflex.
        self.assertFalse(res["is_error"])
        self.assertFalse(os.path.exists(self.bm_path))

    def test_side_query_failure_is_swallowed(self) -> None:
        ctx = self._ctx(raise_on_side_query=True)
        res = self.handoff.pin({}, ctx)
        self.assertFalse(res["is_error"])

    def test_partial_resolution_counts_written(self) -> None:
        ctx = self._ctx("alpha bravo ||| good\nnope nope ||| bad")
        res = self.handoff.pin({}, ctx)
        self.assertFalse(res["is_error"])
        rows = _read_jsonl(self.bm_path)
        self.assertEqual(len(rows), 1)
        self.assertEqual(rows[0]["_bookmark_note"], "good")


class TestAutoMark(unittest.TestCase):
    """Turn-end auto-mark hook: config gate, turn rendering, verbatim check."""

    def setUp(self) -> None:
        self.tmp = tempfile.mkdtemp()
        self.handoff = _load_handoff(self.tmp)
        self.session_file = os.path.join(self.tmp, "20250522_sess.jsonl")
        self.bm_path = os.path.join(self.tmp, "bookmarks-sess.jsonl")

    def tearDown(self) -> None:
        shutil.rmtree(self.tmp, ignore_errors=True)

    def _write(self, msgs) -> None:
        rows = [{"id": "sess", "model": "test"}]
        for i, m in enumerate(msgs):
            rows.append(
                {
                    "type": "message",
                    "id": f"e{i}",
                    "timestamp": f"2025-05-22T14:0{i}:00",
                    "message": m,
                }
            )
        _write_jsonl(self.session_file, rows)

    def _ctx(self, reply: str = "", **kw):
        return _StubContext(
            session_file=self.session_file, session_id="sess", side_query_reply=reply, **kw
        )

    def _on(self, spec: str = "openrouter/cheap-model"):
        return mock.patch.object(fir_ext, "load_config", return_value={"autoMark": spec})

    def _tool_turn(self) -> None:
        self._write(
            [
                {"role": "assistant", "content": [{"type": "text", "text": "Which format?"}]},
                {"role": "user", "content": "csv. tests are flaky, find out why"},
                {
                    "role": "assistant",
                    "content": [
                        {
                            "type": "toolCall",
                            "name": "bash",
                            "arguments": {"command": "go test -race"},
                        }
                    ],
                },
                {
                    "role": "toolResult",
                    "content": [{"type": "text", "text": "WARNING: DATA RACE in cache.Store.Put"}],
                },
            ]
        )

    def test_off_by_default(self) -> None:
        self._tool_turn()
        ctx = self._ctx("DATA RACE ||| root cause")
        with mock.patch.object(fir_ext, "load_config", return_value=None):
            self.assertEqual(self.handoff._automark(ctx), 0)
        self.assertEqual(ctx.side_query_calls, [])

    def test_off_value(self) -> None:
        self._tool_turn()
        ctx = self._ctx("DATA RACE ||| root cause")
        with self._on("off"):
            self.assertEqual(self.handoff._automark(ctx), 0)
        self.assertEqual(ctx.side_query_calls, [])

    def test_marks_tool_finding_context_free(self) -> None:
        self._tool_turn()
        ctx = self._ctx("DATA RACE in cache.Store.Put ||| flaky tests root cause: race")
        with self._on():
            self.assertEqual(self.handoff._automark(ctx), 1)
        kw = ctx.side_query_kwargs[0]
        self.assertEqual(
            (kw["provider"], kw["model"], kw["effort"], kw["messages"]),
            ("openrouter", "cheap-model", "off", []),
        )
        q = ctx.side_query_calls[0]
        self.assertIn("Which format?", q)  # the question the user answers
        self.assertIn("[tool result]", q)
        rows = _read_jsonl(self.bm_path)
        self.assertEqual(rows[0]["_bookmark_note"], "auto: flaky tests root cause: race")

    def test_non_verbatim_quote_dropped(self) -> None:
        self._tool_turn()
        ctx = self._ctx("a data race was found ||| paraphrase")
        with self._on():
            self.assertEqual(self.handoff._automark(ctx), 0)
        self.assertFalse(os.path.exists(self.bm_path))

    def test_quote_from_previous_turn_dropped(self) -> None:
        self._tool_turn()
        ctx = self._ctx("Which format? ||| old question")
        with self._on():
            self.assertEqual(self.handoff._automark(ctx), 0)

    def test_openrouter_rejects_effort_off_retries(self) -> None:
        self._tool_turn()
        calls = []

        class Ctx(_StubContext):
            def side_query(self, question, **kw):
                calls.append(kw.get("effort"))
                if kw.get("effort") == "off":
                    raise RuntimeError("side-query: 400: reasoning_effort: Invalid option")
                return "DATA RACE ||| root cause"

        ctx = Ctx(session_file=self.session_file, session_id="sess")
        with self._on():
            self.assertEqual(self.handoff._automark(ctx), 1)
        self.assertEqual(calls, ["off", None])

    def test_skip_turn_without_tool_or_reply(self) -> None:
        self._write([{"role": "user", "content": "let me think"}])
        ctx = self._ctx("let me think ||| x")
        with self._on():
            self.assertEqual(self.handoff._automark(ctx), 0)
        self.assertEqual(ctx.side_query_calls, [])

    def test_bare_model_spec(self) -> None:
        with self._on("m1"):
            self.assertEqual(self.handoff._automark_model(), ("", "m1"))

    def test_agent_end_swallows_errors(self) -> None:
        self._tool_turn()
        ctx = self._ctx(raise_on_side_query=True)
        with self._on():
            self.handoff.on_agent_end({}, ctx)  # must not raise


if __name__ == "__main__":
    unittest.main()
