#!/usr/bin/env python3
"""Tests for the mcp_lazy builtin extension."""

import io
import json
import os
import sys
import tempfile
import unittest
from typing import Any
from unittest import mock

_here = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(_here, "..", "builtin_extensions"))
sys.path.insert(0, os.path.join(_here, "..", "..", "extension", "sdk", "python"))

import fir_ext
import mcp_lazy as m

TOOLS: list[dict[str, Any]] = [
    {
        "name": "complete-tasks",
        "description": "Complete up to 50 tasks per call by ID. More text.",
        "inputSchema": {
            "type": "object",
            "properties": {"ids": {"type": "array", "items": {"type": "string"}, "minItems": 1}},
            "required": ["ids"],
            "additionalProperties": False,
        },
    },
    {
        "name": "add-projects",
        "description": "Add one or more new projects.",
        "inputSchema": {"type": "object", "properties": {"name": {"type": "string"}}},
    },
    {
        "name": "find-comments",
        "description": "Find comments by task.",
        "inputSchema": {
            "type": "object",
            "properties": {"limit": {"type": "integer", "maximum": 10}},
        },
    },
]


class TmpDir(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.mkdtemp()

    def tearDown(self):
        import shutil

        shutil.rmtree(self.tmp, ignore_errors=True)

    def write(self, rel, data):
        p = os.path.join(self.tmp, rel)
        os.makedirs(os.path.dirname(p), exist_ok=True)
        with open(p, "w") as f:
            json.dump(data, f) if not isinstance(data, str) else f.write(data)
        return p


class ConfigTest(TmpDir):
    def test_global_dir(self):
        self.assertEqual(m.global_dir({"FIR_AGENT_DIR": "/a"}), "/a")
        self.assertEqual(m.global_dir({"XDG_CONFIG_HOME": "/x"}), "/x/fir")

    def test_settings_priority_and_env(self):
        g, p = os.path.join(self.tmp, "g"), os.path.join(self.tmp, "p")
        self.write("g/mcp_lazy.json", {"hot": ["a/x", "bad"], "schemaHits": 2})
        self.write("p/mcp_lazy.json", {"hot": ["b/y"]})
        s = m.load_settings([p, g], env={})
        self.assertEqual(s["hot"], ["b/y"])
        self.assertEqual(s["schemaHits"], 2)
        s = m.load_settings([p, g], env={"FIR_MCP_LAZY_HOT": "c/t, d/u"})
        self.assertEqual(s["hot"], ["c/t", "d/u"])

    def test_mcp_servers_merge(self):
        self.write("g/mcp.json", {"mcpServers": {"a": {"command": "x"}, "b": {"command": "g"}}})
        self.write("g/mcp.d/10.json", {"mcpServers": {"b": {"command": "d"}}})
        self.write("proj/.fir/mcp.json", {"mcpServers": {"c": {"command": "p"}}})
        srv = m.load_mcp_servers(os.path.join(self.tmp, "g"), os.path.join(self.tmp, "proj"))
        self.assertEqual({k: v["command"] for k, v in srv.items()}, {"a": "x", "b": "d", "c": "p"})

    def test_tool_name(self):
        self.assertEqual(m.tool_name("todo ist", "find-tasks"), "todo_ist__find-tasks")
        self.assertEqual(len(m.tool_name("s", "x" * 100)), 64)


class ValidateTest(unittest.TestCase):
    S = TOOLS[0]["inputSchema"]

    def test_ok(self):
        self.assertEqual(m.validate({"ids": ["1"]}, self.S), [])

    def test_errors(self):
        self.assertIn("missing required property 'ids'", m.validate({}, self.S)[0])
        self.assertIn("unknown property 'x'", " ".join(m.validate({"ids": ["1"], "x": 1}, self.S)))
        self.assertIn("args.ids[0]: expected string", m.validate({"ids": [1]}, self.S)[0])
        self.assertIn("at least 1", m.validate({"ids": []}, self.S)[0])

    def test_misc_keywords(self):
        s = {
            "type": "object",
            "$defs": {"P": {"type": "string", "enum": ["p1", "p2"]}},
            "properties": {
                "p": {"$ref": "#/$defs/P"},
                "n": {"type": "integer", "minimum": 1},
                "u": {"anyOf": [{"type": "string", "pattern": "^a"}, {"type": "null"}]},
                "m": {"type": "object", "additionalProperties": {"type": "number"}},
            },
        }
        self.assertEqual(m.validate({"p": "p1", "n": 2, "u": None, "m": {"a": 1.5}}, s), [])
        errs = m.validate({"p": "p9", "n": 0, "u": "b", "m": {"a": "x"}, "b": True}, s)
        self.assertEqual(len(errs), 4, errs)
        self.assertEqual(m.validate(3.0, {"type": "integer"}), [])
        self.assertTrue(m.validate(True, {"type": "integer"}))


class CatalogueTest(TmpDir):
    def test_parse_summary_fills_missing_and_drops_unknown(self):
        group = {
            "name": "tasks",
            "summary": "s",
            "tools": [{"name": "complete-tasks", "summary": "finish"}, {"name": "ghost"}],
        }
        reply = "sure: " + json.dumps({"groups": [group]})
        g = m.parse_summary(reply, TOOLS)
        self.assertEqual([x["name"] for x in g], ["tasks", "other"])
        self.assertEqual([t["name"] for t in g[1]["tools"]], ["add-projects", "find-comments"])
        self.assertIsNone(m.parse_summary("no json", TOOLS))

    def test_refresh_only_on_hash_change(self):
        cat = m.Catalogue(self.tmp)
        calls = []

        def summarise(prompt):
            calls.append(prompt)
            return json.dumps(
                {
                    "groups": [
                        {
                            "name": "all",
                            "summary": "",
                            "tools": [{"name": t["name"], "summary": "x"} for t in TOOLS],
                        }
                    ]
                }
            )

        e = cat.refresh("s", TOOLS, summarise)
        self.assertTrue(e["summarised"])
        cat2 = m.Catalogue(self.tmp)
        cat2.refresh("s", TOOLS, summarise)
        self.assertEqual(len(calls), 1)
        cat2.refresh("s", TOOLS[:2], summarise)
        self.assertEqual(len(calls), 2)

    def test_failed_summary_falls_back(self):
        cat = m.Catalogue(self.tmp)

        def boom(prompt):
            raise RuntimeError("no model")

        e = cat.refresh("s", TOOLS, boom)
        self.assertFalse(e["summarised"])
        self.assertEqual(
            e["groups"][0]["tools"][0]["summary"], "Complete up to 50 tasks per call by ID."
        )

    def test_search_ranks_name_hits(self):
        cat = m.Catalogue(self.tmp)
        cat.store("s", TOOLS, [m.fallback_group(TOOLS)], False)
        hits = m.search(cat, ["s"], "complete task")
        self.assertEqual(hits[0][3]["name"], "complete-tasks")
        self.assertEqual(m.search(cat, ["s"], "zebra"), [])
        self.assertEqual(len(m.search(cat, ["s"], "")), 3)


class FakeCtx:
    """Stands in for fir: list_tools/call_tool over deferred MCP tools."""

    def __init__(self, connected=True):
        self.connected = connected
        self.calls = []

    def list_tools(self):
        out: list[dict[str, Any]] = [{"name": "read", "description": "builtin"}]
        if self.connected:
            out += [
                {
                    "name": "mcp__fake__" + t["name"],
                    "description": t["description"],
                    "parameters": t["inputSchema"],
                    "deferred": True,
                    "server": "fake",
                }
                for t in TOOLS
            ]
        return out

    def call_tool(self, name, params, timeout=60.0):
        self.calls.append((name, params, timeout))
        return {"content": [{"type": "text", "text": json.dumps(params)}], "is_error": False}


class LazyTest(TmpDir):
    def make(self, settings=None):
        s = {"hot": []}
        s.update(settings or {})
        return m.Lazy(s, ["fake"], self.tmp)

    def text(self, res):
        return res["content"][0]["text"]

    def test_deferred_servers(self):
        cfg = {"a": {"deferred": True}, "b": {}, "c": {"deferred": True, "disabled": True}}
        self.assertEqual(m.deferred_servers(cfg), ["a"])

    def test_live_tools(self):
        tools = m.live_tools(FakeCtx(), "fake")
        self.assertEqual([t["name"] for t in tools], [t["name"] for t in TOOLS])
        self.assertEqual(tools[0]["full"], "mcp__fake__complete-tasks")
        self.assertIsNone(m.live_tools(FakeCtx(connected=False), "fake"))

    def test_search_then_call(self):
        lazy, ctx = self.make(), FakeCtx()
        out = self.text(lazy.do_search(ctx, "complete"))
        self.assertIn("fake/complete-tasks", out)
        self.assertIn('"required":["ids"]', out)
        self.assertIn("## fake / other", self.text(lazy.do_search(ctx, "")))
        self.assertIn("unknown server", self.text(lazy.do_search(ctx, "x", server="zzz")))
        ok = lazy.do_call(ctx, "fake", "complete-tasks", {"ids": ["1"]})
        self.assertFalse(ok["is_error"])
        self.assertEqual(ctx.calls[-1][:2], ("mcp__fake__complete-tasks", {"ids": ["1"]}))

    def test_call_errors_and_forms(self):
        lazy, ctx = self.make(), FakeCtx()
        bad = lazy.do_call(ctx, "fake", "complete-tasks", {"ids": [1]})
        self.assertTrue(bad["is_error"])
        self.assertIn("nothing was called", self.text(bad))
        self.assertIn(
            "Did you mean: complete-tasks",
            self.text(lazy.do_call(ctx, "fake", "complete-task", {})),
        )
        self.assertIn("not valid JSON", self.text(lazy.do_call(ctx, "fake", "add-projects", "{")))
        self.assertFalse(lazy.do_call(ctx, None, "fake/add-projects", '{"name":"a"}')["is_error"])
        self.assertFalse(lazy.do_call(ctx, None, "add-projects", None)["is_error"])
        self.assertIn("unknown server", self.text(lazy.do_call(ctx, "zz", "t", {})))
        self.assertEqual(len(ctx.calls), 2)

    def test_not_connected(self):
        lazy, ctx = self.make(), FakeCtx(connected=False)
        self.assertIn("unavailable", self.text(lazy.do_call(ctx, "fake", "add-projects", {})))
        self.assertIn("not connected", self.text(lazy.do_search(ctx, "x")))
        self.assertEqual(ctx.calls, [])

    def test_refresh_all_waits_for_connection(self):
        lazy, ctx = self.make(), FakeCtx(connected=False)
        sleeps = []

        def sleep(n):
            sleeps.append(n)
            ctx.connected = True

        lazy.refresh_all(ctx, wait=60, sleep=sleep)
        self.assertEqual(len(sleeps), 1)
        self.assertEqual(len(lazy.cat.get("fake")["tools"]), 3)
        self.assertEqual(lazy.problems, {})
        # Catalogue persists for the next session's hot tools.
        self.assertTrue(os.path.exists(lazy.cat.path("fake")))


class HandshakeTest(TmpDir):
    """Drive the real fir_ext.run() init so an SDK change that breaks the
    _BeforeInit trick (tools resolved from the init request's cwd and
    config_dirs) fails here."""

    def test_tools_registered_from_init_params(self):
        gdir, proj = os.path.join(self.tmp, "g"), os.path.join(self.tmp, "proj")
        self.write(
            "proj/.fir/mcp_lazy.json",
            {"hot": ["fake/add-projects", "fake/missing"]},
        )
        self.write("g/mcp.json", {"mcpServers": {"fake": {"command": "x", "deferred": True}}})
        m.Catalogue(os.path.join(gdir, "mcp_lazy")).store(
            "fake", TOOLS, [m.fallback_group(TOOLS)], False
        )

        saved = (list(fir_ext._tools), dict(fir_ext._tool_handlers), list(fir_ext._commands))
        self.addCleanup(self._restore, saved)
        fir_ext._tools = m._BeforeInit(fir_ext._tools, m._init)
        init = {
            "jsonrpc": "2.0",
            "id": 1,
            "method": "init",
            "params": {"cwd": proj, "config_dirs": [os.path.join(proj, ".fir"), gdir]},
        }
        inp, out = io.StringIO(json.dumps(init) + "\n"), io.StringIO()
        with mock.patch.dict(os.environ, {"FIR_MCP_LAZY_HOT": ""}):
            fir_ext.run(name="mcp_lazy", input_stream=inp, output_stream=out)
        reply = json.loads(out.getvalue().splitlines()[0])["result"]
        names = [t["name"] for t in reply["tools"]]
        self.assertIn("toolbox_search", names)
        self.assertIn("toolbox_call", names)
        self.assertIn("fake__add-projects", names)
        self.assertNotIn("fake__missing", names)
        hot = next(t for t in reply["tools"] if t["name"] == "fake__add-projects")
        self.assertEqual(hot["parameters"], TOOLS[1]["inputSchema"])
        self.assertIn("toolbox", [c["name"] for c in reply["commands"]])
        self.assertTrue(all(not n.startswith("mcp_") for n in names))

    def test_no_servers_registers_nothing(self):
        self.write("mcp.json", {"mcpServers": {"plain": {"command": "x"}}})
        self.assertIsNone(m.setup(self.tmp, [self.tmp]))

    def test_without_config_dirs_uses_cwd_and_global(self):
        # CLI mode sends no config_dirs; project .fir must still be read.
        proj, gdir = os.path.join(self.tmp, "proj"), os.path.join(self.tmp, "g")
        self.write(
            "proj/.fir/mcp.json", {"mcpServers": {"fake": {"command": "x", "deferred": True}}}
        )
        saved = (list(fir_ext._tools), dict(fir_ext._tool_handlers), list(fir_ext._commands))
        self.addCleanup(self._restore, saved)
        env = {"FIR_AGENT_DIR": gdir}
        lazy = m.setup(proj, [], env)
        self.assertEqual(lazy.servers, ["fake"])
        self.assertEqual(lazy.cat.dir, os.path.join(gdir, "mcp_lazy"))

    def _restore(self, saved):
        fir_ext._tools = saved[0]
        fir_ext._tool_handlers.clear()
        fir_ext._tool_handlers.update(saved[1])
        fir_ext._commands[:] = saved[2]
        m._LAZY = None


if __name__ == "__main__":
    unittest.main()
