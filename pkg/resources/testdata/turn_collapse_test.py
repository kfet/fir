#!/usr/bin/env python3
"""Tests for the turn-collapse builtin extension.

Pins the gates (auto fold on, tool off), the branch target for each
``back`` depth, auto fold decisions, the jsonl log next to the transcript,
and that the extension only calls real SDK methods (every fake ctx is
``spec``'d against fir_ext.Context).
"""

import importlib
import json
import os
import sys
import tempfile
import unittest
from unittest import mock

_HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(_HERE, "..", "builtin_extensions"))
sys.path.insert(0, os.path.join(_HERE, "..", "..", "extension", "sdk", "python"))

import fir_ext


def _load():
    sys.modules.pop("turn_collapse", None)
    with mock.patch.object(fir_ext, "run"):
        importlib.import_module("turn_collapse")
    return sys.modules["turn_collapse"]


def _msg(id_, parent, role, content):
    return {
        "type": "message",
        "id": id_,
        "parentId": parent,
        "message": {"role": role, "content": content},
    }


def _call(id_, parent, name, args):
    return {
        "type": "message",
        "id": id_,
        "parentId": parent,
        "message": {
            "role": "assistant",
            "content": [{"type": "toolCall", "name": name, "arguments": args}],
        },
    }


# Header (not a tree node); m0 -> u1 -> a1(read) -> r1 -> u2 -> sys -> a2 -> u3(current) -> a3
ENTRIES = [
    {"type": "session", "id": "sess"},
    {"type": "model_change", "id": "m0", "parentId": ""},
    _msg("u1", "m0", "user", "first"),
    _call("a1", "u1", "read", {"path": "x.go"}),
    _msg("r1", "a1", "toolResult", [{"type": "text", "text": "x" * 400}]),
    _msg("u2", "r1", "user", "second"),
    _msg("sys", "u2", "user", "[SYS_EXT]\nnote"),
    _msg("a2", "sys", "assistant", [{"type": "text", "text": "ok"}]),
    _msg("u3", "a2", "user", [{"type": "text", "text": "third"}]),
    _call("a3", "u3", "grep", {"pattern": "y"}),
    _msg("other", "u1", "user", "off-branch"),
]


class Base(unittest.TestCase):
    def setUp(self):
        self.mod = _load()
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.file = os.path.join(self.tmp.name, "s.jsonl")
        with open(self.file, "w") as f:
            for e in ENTRIES:
                f.write(json.dumps(e) + "\n")
            f.write("not json\n")
        env = mock.patch.dict(os.environ, {"FIR_TURN_COLLAPSE": "1"})
        env.start()
        self.addCleanup(env.stop)

    def ctx(self, tokens=50_000, leaf="a3"):
        ctx = mock.MagicMock(spec=fir_ext.Context)
        ctx.agent_info.return_value = {
            "session": {"file": self.file, "leafId": leaf, "id": "sid"},
            "context": {"tokens": tokens},
        }
        return ctx

    def log(self):
        p = os.path.join(self.tmp.name, "turn-collapse-sid.jsonl")
        with open(p) as f:
            return [json.loads(line) for line in f]


class GateTest(Base):
    def test_off_by_default(self):
        with mock.patch.dict(os.environ, {"FIR_TURN_COLLAPSE": ""}):
            with mock.patch.object(self.mod, "_config", return_value={}):
                self.assertFalse(self.mod.enabled())
            with mock.patch.object(self.mod, "_config", return_value={"enabled": True}):
                self.assertTrue(self.mod.enabled())

    def test_env_wins(self):
        with mock.patch.object(self.mod, "_config", return_value={"enabled": True}):
            with mock.patch.dict(os.environ, {"FIR_TURN_COLLAPSE": "off"}):
                self.assertFalse(self.mod.enabled())
        self.assertTrue(self.mod.enabled())

    def test_tool_hidden_when_disabled(self):
        with mock.patch.dict(os.environ, {"FIR_TURN_COLLAPSE": "0"}):
            self.assertFalse(fir_ext._tool_is_enabled("collapse"))
        self.assertTrue(fir_ext._tool_is_enabled("collapse"))


class PlanTest(Base):
    def path(self):
        return self.mod.branch_path(self.mod.read_entries(self.file), "a3")

    def test_path_follows_parents(self):
        self.assertEqual(
            [e["id"] for e in self.path()], ["m0", "u1", "a1", "r1", "u2", "sys", "a2", "u3", "a3"]
        )

    def test_back0_keeps_user_message(self):
        target, collapsed, current = self.mod.plan(self.path(), 0)
        self.assertEqual(target, "u3")
        self.assertEqual([e["id"] for e in collapsed], ["a3"])
        self.assertEqual(current, "")

    def test_back2_skips_sys_ext(self):
        # back counts finished turns only: back=1 folds u2 (and this turn),
        # never just this turn, and hands back the current message.
        target, collapsed, current = self.mod.plan(self.path(), 1)
        self.assertEqual(target, "r1")
        self.assertEqual(collapsed[0]["id"], "u2")
        self.assertEqual(current, "third")

    def test_back_all_is_root_parent(self):
        target, _, _ = self.mod.plan(self.path(), 2)
        self.assertEqual(target, "m0")
        two_users = [_msg("u", "", "user", "x"), _msg("v", "u", "user", "y")]
        self.assertEqual(self.mod.plan(two_users, 1)[0], "root")
        img = [_msg("u", "", "user", "x"), _msg("v", "u", "user", [{"type": "image"}])]
        self.assertEqual(self.mod.plan(img, 1)[2], "[non-text content]")

    def test_back_too_deep(self):
        with self.assertRaises(self.mod.CollapseError):
            self.mod.plan(self.path(), 3)
        with self.assertRaises(self.mod.CollapseError):
            self.mod.plan([], 0)

    def test_unknown_leaf_uses_last_entry(self):
        p = self.mod.branch_path(self.mod.read_entries(self.file), "")
        self.assertEqual(p[-1]["id"], "other")

    def test_turn_sizes(self):
        sizes = self.mod.turn_sizes(self.path())
        self.assertEqual(len(sizes), 3)
        self.assertGreater(sizes[0], sizes[2])

    def test_est_tokens_ignores_payload_bytes(self):
        img = _msg("i", "", "user", [{"type": "image", "data": "x" * 4_000_000}])
        sig = _msg(
            "s",
            "",
            "assistant",
            [{"type": "thinking", "thinking": "abcd", "thinkingSignature": "x" * 9000}],
        )
        self.assertEqual(self.mod.est_tokens([img]), self.mod.IMAGE_TOKENS)
        self.assertEqual(self.mod.est_tokens([sig]), 1)


class CollapseToolTest(Base):
    def test_collapse_branches_and_logs(self):
        ctx = self.ctx()
        out = self.mod.collapse({"back": 1, "digest": "read x.go; fine"}, ctx)
        ctx.branch_to.assert_called_once()
        target, summary = ctx.branch_to.call_args[0]
        self.assertEqual(target, "r1")
        self.assertIn("\n\nread x.go; fine\n\n", summary)
        self.assertTrue(summary.endswith("answer it:\n\nthird"))
        self.assertIn("not abandoned", summary)
        self.assertIn("1 finished user turn", out["content"][0]["text"])
        rec = self.log()[0]
        self.assertEqual(rec["event"], "collapse")
        self.assertEqual(rec["back"], 1)
        self.assertEqual(rec["tokens_before"], 50_000)
        self.assertLess(rec["tokens_after_est"], 50_000)
        self.assertEqual([c["name"] for c in rec["collapsed_calls"]], ["grep"])

        # The next agent_end records the measured size, once.
        self.mod.on_agent_end({}, self.ctx(tokens=30_000))
        self.mod.on_agent_end({}, self.ctx(tokens=31_000))
        measured = [r for r in self.log() if r["event"] == "measured"]
        self.assertEqual(len(measured), 1)
        self.assertEqual(measured[0]["tokens_after"], 30_000)

    def test_rejects_bad_params(self):
        for p in (
            {"back": -1, "digest": "d"},
            {"back": True, "digest": "d"},
            {"back": 0, "digest": " "},
        ):
            with self.assertRaises(self.mod.CollapseError):
                self.mod.collapse(p, self.ctx())

    def test_needs_transcript(self):
        ctx = self.ctx()
        ctx.agent_info.return_value = {"session": {"file": ""}, "context": {}}
        with self.assertRaises(self.mod.CollapseError):
            self.mod.collapse({"back": 0, "digest": "d"}, ctx)


class AutoFoldTest(Base):
    def setUp(self):
        super().setUp()
        cfg = mock.patch.object(self.mod, "_config", return_value={"autoMinTokens": 50})
        cfg.start()
        self.addCleanup(cfg.stop)

    def run_auto(self, reply, mode="acp", branch_error=None, env=""):
        ctx = self.ctx()
        session = {"file": self.file, "leafId": "a3", "id": "sid"}
        first = {"mode": mode, "session": session}
        ctx.agent_info.return_value = first
        ctx.branch_to.side_effect = branch_error
        stream = mock.MagicMock()
        stream.__iter__.return_value = iter(())
        stream.result = {"text": reply, "cache_read": 7}
        ctx.side_query_stream.return_value = stream
        with mock.patch.dict(os.environ, {"FIR_TURN_COLLAPSE": env}):
            self.mod.on_agent_end({}, ctx)
        return ctx

    def test_digest_folds_and_logs(self):
        ctx = self.run_auto("DIGEST back=2\nread x.go; fine")
        target, summary = ctx.branch_to.call_args[0]
        self.assertEqual(target, "r1")
        self.assertTrue(summary.endswith("\n\nread x.go; fine"))
        self.assertIn(self.file, summary)
        self.assertIn("newest first", ctx.side_query_stream.call_args[0][0])
        rec = self.log()[0]
        self.assertEqual((rec["decision"], rec["back"]), ("digest", 2))
        self.assertEqual(rec["usage"]["cache_read"], 7)
        self.assertEqual([c["name"] for c in rec["collapsed_calls"]], ["grep"])

    def test_digest_all_turns(self):
        ctx = self.run_auto("DIGEST back=3\nall")
        self.assertEqual(ctx.branch_to.call_args[0][0], "m0")

    def test_no_fold(self):
        for reply, decision in (
            ("KEEP", "keep"),
            ("DIGEST back=9\nx", "invalid"),
            ("DIGEST back=1\n", "invalid"),
            ("Sure, I will continue.", "invalid"),
        ):
            self.run_auto(reply).branch_to.assert_not_called()
            self.assertEqual(self.log()[-1]["decision"], decision)

    def test_late_message_is_not_dropped(self):
        ctx = self.run_auto("DIGEST back=1\nx", branch_error=RuntimeError("moved on"))
        self.assertEqual(ctx.branch_to.call_args[1], {"if_leaf": "a3"})
        self.assertEqual(self.log()[-1]["decision"], "late")

    def test_skipped(self):
        self.run_auto("KEEP", mode="text").side_query_stream.assert_not_called()
        self.run_auto("KEEP", env="0").agent_info.assert_not_called()
        with mock.patch.object(self.mod, "_config", return_value={"auto": False}):
            self.run_auto("KEEP").side_query_stream.assert_not_called()
        with mock.patch.object(self.mod, "_config", return_value={}):
            self.assertTrue(self.mod.auto_enabled())
            self.run_auto("KEEP").side_query_stream.assert_not_called()  # below 15k

    def test_errors_do_not_escape(self):
        ctx = self.ctx()
        ctx.side_query_stream.side_effect = RuntimeError("boom")
        self.mod.on_agent_end({}, ctx)
        ctx.branch_to.assert_not_called()


if __name__ == "__main__":
    unittest.main()
