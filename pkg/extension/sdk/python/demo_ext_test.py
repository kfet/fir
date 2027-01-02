#!/usr/bin/env python3
"""Protocol-level tests for demo.py — exercises every API surface via a
FakeFir that drives the real fir_ext JSON-RPC loop.

These tests are as close to end-to-end as possible in pure Python:
  • fir_ext.run() is invoked for real (in a background thread)
  • All messages travel as JSON-RPC over in-memory streams
  • FakeFir auto-responds to outbound extension requests
  • Assertions verify the outbound calls the extension makes
"""

import importlib.util
import json
import os
import queue
import re
import sys
import tempfile
import threading
import time
import unittest
from typing import ClassVar, Optional

# Ensure the SDK directory is on sys.path (needed when run directly).
_HERE = os.path.dirname(os.path.abspath(__file__))
if _HERE not in sys.path:
    sys.path.insert(0, _HERE)

import fir_ext  # noqa: E402

_PROJECT_ROOT = os.path.normpath(os.path.join(_HERE, "..", "..", "..", ".."))
_DEMO_PATH = os.path.join(_PROJECT_ROOT, ".fir", "extensions", "demo.py")


# ---------------------------------------------------------------------------
# Helper: import demo.py and register its handlers into fir_ext globals
# ---------------------------------------------------------------------------


_DEMO_EXT_NAME: Optional[str] = None


def _load_demo() -> None:
    """Execute demo.py so its decorators populate fir_ext's global registries.

    fir_ext.run() is stubbed to a no-op so the blocking event loop does not
    start; the caller drives the loop via fir_ext.run(input_stream=…) instead.
    Records the ``name`` argument passed by demo.py so tests can inject it.
    """
    global _DEMO_EXT_NAME

    fir_ext._tools.clear()
    fir_ext._tool_handlers.clear()
    fir_ext._hook_handlers.clear()
    fir_ext._event_handlers.clear()
    fir_ext._providers.clear()
    fir_ext._provider_stream_handlers.clear()
    fir_ext._provider_list_models_handlers.clear()
    fir_ext._provider_resolve_custom_id_handlers.clear()
    fir_ext._auth_providers.clear()
    fir_ext._auth_modify_models_handlers.clear()
    fir_ext._auth_list_models_handlers.clear()
    _DEMO_EXT_NAME = None

    orig_run = fir_ext.run

    def _capture_run(*a: object, **kw: object) -> None:
        global _DEMO_EXT_NAME
        name_val = kw.get("name") or (a[0] if a else None)
        _DEMO_EXT_NAME = name_val if isinstance(name_val, str) else None

    fir_ext.run = _capture_run  # type: ignore[assignment]  # ty: ignore[invalid-assignment]
    try:
        spec = importlib.util.spec_from_file_location("_demo_ext", _DEMO_PATH)
        assert spec and spec.loader
        mod = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(mod)
    finally:
        fir_ext.run = orig_run


# ---------------------------------------------------------------------------
# FakeFir — bidirectional fake fir server
# ---------------------------------------------------------------------------


class FakeFir:
    """Thread-safe in-memory fake fir server.

    Usage::

        fake = FakeFir()
        self.start_demo_ext(fake)        # runs fir_ext.run() in a thread (DemoTestCase helper)
        fake.send_init()
        fake.send_event("agent_start")
        msg = fake.wait_for_method("set_session_name", timeout=3)
        assert msg["params"]["name"] == "demo session"
        fake.stop()
    """

    def __init__(self, *, model_ok: bool = True):
        # Queue for fir → extension messages
        self._to_ext: queue.SimpleQueue[str] = queue.SimpleQueue()
        # All messages received from extension
        self._from_ext: list[dict] = []
        self._from_ext_lock = threading.Lock()
        self._from_ext_event = threading.Event()
        # Extension thread handle
        self._thread: Optional[threading.Thread] = None

        # Default auto-response data
        self._model_ok: bool = model_ok

        self.input = self._InputStream(self)
        self.output = self._OutputStream(self)

    # -- stream interfaces used by fir_ext.run() ---------------------------

    class _InputStream:
        def __init__(self, fake: "FakeFir") -> None:
            self._f = fake

        def readline(self) -> str:
            try:
                return self._f._to_ext.get(timeout=10)
            except Exception:
                return ""

    class _OutputStream:
        def __init__(self, fake: "FakeFir") -> None:
            self._f = fake

        def write(self, s: str) -> int:
            s = s.strip()
            if not s:
                return 0
            msg: dict = json.loads(s)
            with self._f._from_ext_lock:
                self._f._from_ext.append(msg)
            self._f._from_ext_event.set()
            self._f._handle_outbound(msg)
            return len(s)

        def flush(self) -> None:
            pass

    # -- auto-responder for outbound extension requests --------------------

    def _handle_outbound(self, msg: dict) -> None:
        """Respond automatically to requests the extension sends to fir."""
        rid = msg.get("id")
        method = msg.get("method", "")
        # No id → notification or response; nothing to respond to.
        if rid is None or not method:
            return
        if method == "set_model":
            result: object = {"ok": self._model_ok}
        elif method == "exec":
            result = {"stdout": "mock output", "stderr": "", "exit_code": 0}
        elif method == "call_tool":
            name = (msg.get("params") or {}).get("name", "unknown")
            result = {
                "content": [{"text": f"mock result of {name}"}],
                "is_error": False,
            }
        elif method == "side_query":
            params_in = msg.get("params") or {}
            if params_in.get("stream"):
                # Streaming flavor — emit a couple of deltas then the
                # terminating response on the same id.
                def _notif(body):
                    self._to_ext.put(
                        json.dumps(
                            {
                                "jsonrpc": "2.0",
                                "method": "side_query/delta",
                                "params": body,
                            }
                        )
                        + "\n"
                    )

                _notif({"request_id": rid, "type": "thinking", "text": "mulling…", "seq": 0})
                _notif({"request_id": rid, "type": "text", "text": "mock ", "seq": 1})
                _notif({"request_id": rid, "type": "text", "text": "synthesis", "seq": 2})
                _notif(
                    {
                        "request_id": rid,
                        "type": "usage",
                        "tokens_out": 7,
                        "tokens_in": 11,
                        "cache_read": 4096,
                        "cache_write": 64,
                        "seq": 3,
                    }
                )
                result = {
                    "ok": True,
                    "text": "mock synthesis",
                    "blocks": [{"type": "text", "len": 14}],
                    "finish_reason": "stop",
                    "tokens_in": 11,
                    "tokens_out": 7,
                    "cache_read": 4096,
                    "cache_write": 64,
                    "reasoning_effort": "minimal",
                }
            else:
                result = {"ok": True, "text": "mock synthesis"}
        elif method == "list_tools":
            result = [
                {"name": "bash", "description": "mock"},
                {"name": "read", "description": "mock"},
            ]
        elif method == "list_extensions":
            result = [
                {"name": "demo", "id": "builtin__demo", "scope": "builtin", "tools": []},
            ]
        elif method == "available_models":
            result = {
                "models": [
                    {"provider": "anthropic", "id": "claude-opus-4-8", "name": "Opus"},
                ]
            }
        elif method == "get_session_data":
            result = {"ok": True, "value": "mock_value"}
        elif method == "get_session_file":
            result = {"path": "/tmp/mock-session.jsonl"}
        elif method == "get_session_name":
            result = {"name": "mock-session-name"}
        elif method == "get_session_id":
            result = {"id": "mock-session-id-1234"}
        elif method == "pending_steers":
            result = {"count": 0}
        else:
            result = {"ok": True}
        resp = json.dumps({"jsonrpc": "2.0", "id": rid, "result": result}) + "\n"
        self._to_ext.put(resp)

    # -- test helpers -------------------------------------------------------

    def start_extension(self, name: Optional[str] = None) -> "FakeFir":
        """Spawn fir_ext.run() in a background daemon thread."""
        self._thread = threading.Thread(
            target=fir_ext.run,
            kwargs={"input_stream": self.input, "output_stream": self.output, "name": name},
            daemon=True,
        )
        self._thread.start()
        return self

    def stop(self, timeout: float = 5.0) -> None:
        """Send EOF to the extension and wait for it to finish."""
        self._to_ext.put("")  # EOF sentinel
        if self._thread:
            self._thread.join(timeout=timeout)

    def send(self, msg: dict) -> None:
        self._to_ext.put(json.dumps(msg) + "\n")

    def send_init(self, cwd: str = "/tmp", config_dirs: Optional[list] = None) -> dict:
        """Send init and wait for the response. Returns the parsed result."""
        params: dict = {"version": "1", "cwd": cwd}
        if config_dirs is not None:
            params["config_dirs"] = config_dirs
        self.send(
            {
                "jsonrpc": "2.0",
                "id": 1,
                "method": "init",
                "params": params,
            }
        )
        resp = self.wait_for_response(1)
        assert resp is not None, "no init response"
        return resp.get("result", {})

    def send_event(self, event_name: str, params: Optional[dict] = None) -> None:
        self.send({"jsonrpc": "2.0", "method": f"event/{event_name}", "params": params or {}})

    def send_tool_call(
        self, msg_id: int, tool_name: str, params: Optional[dict] = None
    ) -> Optional[dict]:
        self.send(
            {
                "jsonrpc": "2.0",
                "id": msg_id,
                "method": "tool_call",
                "params": {
                    "tool_call_id": f"tc-{msg_id}",
                    "name": tool_name,
                    "params": params or {},
                },
            }
        )
        return self.wait_for_response(msg_id)

    def send_hook(
        self, msg_id: int, hook_name: str, params: Optional[dict] = None
    ) -> Optional[dict]:
        self.send(
            {
                "jsonrpc": "2.0",
                "id": msg_id,
                "method": hook_name,
                "params": params or {},
            }
        )
        return self.wait_for_response(msg_id)

    def wait_for_method(self, method: str, timeout: float = 20.0) -> Optional[dict]:
        """Block until a message with the given outbound method is seen."""
        deadline = time.monotonic() + timeout
        while time.monotonic() < deadline:
            with self._from_ext_lock:
                for m in self._from_ext:
                    if m.get("method") == method:
                        return m
            remaining = deadline - time.monotonic()
            self._from_ext_event.wait(timeout=min(0.05, remaining))
            self._from_ext_event.clear()
        return None

    def wait_for_response(self, msg_id: int, timeout: float = 20.0) -> Optional[dict]:
        """Block until a response with the given id is seen."""
        deadline = time.monotonic() + timeout
        while time.monotonic() < deadline:
            with self._from_ext_lock:
                for m in self._from_ext:
                    if m.get("id") == msg_id and "method" not in m:
                        return m
            remaining = deadline - time.monotonic()
            self._from_ext_event.wait(timeout=min(0.05, remaining))
            self._from_ext_event.clear()
        return None

    def received_with_method(self, method: str) -> list[dict]:
        with self._from_ext_lock:
            return [m for m in self._from_ext if m.get("method") == method]

    def all_sent_methods(self) -> list[str]:
        with self._from_ext_lock:
            return [m.get("method", "") for m in self._from_ext if m.get("method")]


# ---------------------------------------------------------------------------
# Base class: loads demo.py before each test
# ---------------------------------------------------------------------------


class DemoTestCase(unittest.TestCase):
    def setUp(self) -> None:
        _load_demo()

    def start_demo_ext(self, fake: "FakeFir") -> "FakeFir":
        """Start extension using the name captured from demo.py's fir_ext.run() call."""
        return fake.start_extension(name=_DEMO_EXT_NAME)


# ---------------------------------------------------------------------------
# Init / capabilities
# ---------------------------------------------------------------------------


class TestDemoInit(DemoTestCase):
    def test_name_and_tools(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        result = fake.send_init()
        fake.stop()

        self.assertEqual(result["name"], "demo")
        tool_names = {t["name"] for t in result.get("tools", [])}
        self.assertSetEqual(
            tool_names,
            {
                "word_count",
                "shell_run",
                "change_model",
                "inject_message",
                "restart_demo",
                "branch_demo",
                "reload_ext_demo",
                "reload_mcp_demo",
                "reload_resources_demo",
                "batch_example",
                "show_config_dirs",
            },
        )

    def test_enabled_gate_reads_config_at_init(self) -> None:
        with tempfile.TemporaryDirectory() as d:
            with open(os.path.join(d, "demo.json"), "w") as f:
                json.dump({"configured_only": True}, f)
            fake = FakeFir()
            self.start_demo_ext(fake)
            result = fake.send_init(config_dirs=[d])
            fake.stop()
        self.assertIn("configured_only", {t["name"] for t in result.get("tools", [])})

    def test_batch_example_declares_generous_timeout(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        result = fake.send_init()
        fake.stop()

        tools = {t["name"]: t for t in result.get("tools", [])}
        # batch_example orchestrates inner call_tool/side_query, so it declares
        # a host-side timeout longer than the 30s default.
        self.assertEqual(tools["batch_example"].get("timeout"), 180)
        # Tools that don't declare a timeout omit the field entirely.
        self.assertNotIn("timeout", tools["word_count"])

    def test_events_include_all_handlers(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        result = fake.send_init()
        fake.stop()

        events = set(result.get("events", []))
        self.assertSetEqual(
            events,
            {
                "session_start",
                "session_shutdown",
                "agent_start",
                "agent_end",
                "turn_start",
                "turn_end",
                "message_start",
                "message_end",
                "tool_execution_start",
                "tool_execution_end",
                "provider_error",
                "mcp_state",
                "hook/tool_call",
            },
        )


# ---------------------------------------------------------------------------
# Tools
# ---------------------------------------------------------------------------


class TestDemoTools(DemoTestCase):
    # -- word_count ----------------------------------------------------------

    def test_word_count_returns_count(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        resp = fake.send_tool_call(2, "word_count", {"text": "hello world foo"})
        self.assertIsNotNone(resp)
        assert resp is not None
        self.assertIsNone(resp.get("error"))
        self.assertEqual(resp["result"]["count"], 3)

    def test_word_count_calls_set_label(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        fake.send_tool_call(2, "word_count", {"text": "one two"})
        msg = fake.wait_for_method("set_label")
        self.assertIsNotNone(msg, "expected set_label call")
        assert msg is not None
        self.assertEqual(msg["params"]["entry_id"], "last_wc")
        self.assertEqual(msg["params"]["label"], "2")
        fake.stop()

    def test_word_count_calls_notify(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        fake.send_tool_call(2, "word_count", {"text": "a b c"})
        msg = fake.wait_for_method("notify")
        self.assertIsNotNone(msg, "expected notify call")
        assert msg is not None
        self.assertIn("3", msg["params"]["message"])
        fake.stop()

    # -- hook/command --------------------------------------------------------

    def test_command_demo_echo(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        resp = fake.send_hook(7, "hook/command", {"name": "demo-echo", "args": ["hello"]})
        self.assertIsNotNone(resp)
        assert resp is not None
        result = resp["result"]
        self.assertEqual(result["message"], "demo-echo: hello")
        self.assertNotIn("markdown", result)
        fake.stop()

    def test_command_demo_markdown_sets_render_flags(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        resp = fake.send_hook(8, "hook/command", {"name": "demo-markdown", "args": ["hi", "there"]})
        self.assertIsNotNone(resp)
        assert resp is not None
        result = resp["result"]
        self.assertIn("demo-markdown:", result["message"])
        self.assertTrue(result["print_response"])
        self.assertTrue(result["markdown"])
        fake.stop()

    # -- shell_run -----------------------------------------------------------

    def test_shell_run_calls_exec(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        fake.send_tool_call(2, "shell_run", {"command": "echo", "args": ["hi"]})
        msg = fake.wait_for_method("exec")
        self.assertIsNotNone(msg, "expected exec call")
        assert msg is not None
        self.assertEqual(msg["params"]["command"], "echo")
        self.assertEqual(msg["params"]["args"], ["hi"])
        fake.stop()

    def test_shell_run_returns_exec_result(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        resp = fake.send_tool_call(2, "shell_run", {"command": "echo"})
        self.assertIsNotNone(resp)
        assert resp is not None
        self.assertIsNone(resp.get("error"))
        result = resp["result"]
        self.assertEqual(result["stdout"], "mock output")
        self.assertEqual(result["exit_code"], 0)
        fake.stop()

    # -- change_model --------------------------------------------------------

    def test_change_model_calls_set_model(self) -> None:
        fake = FakeFir(model_ok=True)
        self.start_demo_ext(fake)
        fake.send_init()
        fake.send_tool_call(2, "change_model", {"provider": "anthropic", "model": "claude-3"})
        msg = fake.wait_for_method("set_model")
        self.assertIsNotNone(msg, "expected set_model call")
        assert msg is not None
        self.assertEqual(msg["params"]["provider"], "anthropic")
        self.assertEqual(msg["params"]["id"], "claude-3")
        fake.stop()

    def test_change_model_returns_ok(self) -> None:
        fake = FakeFir(model_ok=True)
        self.start_demo_ext(fake)
        fake.send_init()
        resp = fake.send_tool_call(2, "change_model", {"provider": "openai", "model": "gpt-4"})
        self.assertIsNotNone(resp)
        assert resp is not None
        self.assertTrue(resp["result"]["ok"])
        fake.stop()

    # -- inject_message ------------------------------------------------------

    def test_inject_custom_message_calls_send_message(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        fake.send_tool_call(2, "inject_message", {"kind": "custom", "content": "hello"})
        msg = fake.wait_for_method("send_message")
        self.assertIsNotNone(msg, "expected send_message call")
        assert msg is not None
        self.assertEqual(msg["params"]["custom_type"], "demo_note")
        self.assertEqual(msg["params"]["content"], "hello")
        fake.stop()

    def test_inject_user_message_calls_send_user_message(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        fake.send_tool_call(2, "inject_message", {"kind": "user", "content": "hi agent"})
        msg = fake.wait_for_method("send_user_message")
        self.assertIsNotNone(msg, "expected send_user_message call")
        assert msg is not None
        self.assertEqual(msg["params"]["content"], "hi agent")
        fake.stop()

    def test_inject_abort_calls_send_user_message_with_abort(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        fake.send_tool_call(2, "inject_message", {"kind": "abort", "content": ""})
        msg = fake.wait_for_method("send_user_message")
        self.assertIsNotNone(msg, "expected send_user_message call")
        assert msg is not None
        self.assertEqual(msg["params"].get("deliver_as"), "abort")
        fake.stop()

    # -- branch_demo ---------------------------------------------------------

    def test_branch_demo_calls_branch_to(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        fake.send_tool_call(
            2,
            "branch_demo",
            {"entry_id": "root", "summary": "s", "if_leaf": "l", "confirm": "yes-really"},
        )
        msg = fake.wait_for_method("branch_to")
        self.assertIsNotNone(msg, "expected branch_to call")
        assert msg is not None
        self.assertEqual(msg["params"], {"entry_id": "root", "summary": "s", "if_leaf": "l"})
        fake.stop()

    def test_branch_demo_without_confirm_does_nothing(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        fake.send_tool_call(2, "branch_demo", {"entry_id": "root", "summary": "s"})
        self.assertIsNone(fake.wait_for_method("branch_to", timeout=0.5))
        fake.stop()

    # -- restart_demo --------------------------------------------------------

    def test_restart_demo_without_confirm_does_nothing(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        fake.send_tool_call(2, "restart_demo", {"prompt": "x"})
        # No restart_session method should be observed.
        msg = fake.wait_for_method("restart_session", timeout=0.5)
        self.assertIsNone(msg, "restart_session should not fire without confirm")
        fake.stop()

    def test_restart_demo_with_confirm_calls_restart_session(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        fake.send_tool_call(
            2, "restart_demo", {"prompt": "read /tmp/h.md", "confirm": "yes-really"}
        )
        msg = fake.wait_for_method("restart_session")
        self.assertIsNotNone(msg, "expected restart_session call")
        assert msg is not None
        self.assertEqual(msg["params"]["prompt"], "read /tmp/h.md")
        # prepend_context omitted when empty (SDK filters it out).
        self.assertNotIn("prepend_context", msg["params"])
        self.assertNotIn("wait", msg["params"])
        fake.stop()

    def test_restart_demo_with_wait(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        fake.send_tool_call(
            2, "restart_demo", {"prompt": "p", "confirm": "yes-really", "wait": True}
        )
        msg = fake.wait_for_method("restart_session")
        assert msg is not None
        self.assertIs(msg["params"]["wait"], True)
        fake.stop()

    def test_restart_demo_with_prepend_context(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        fake.send_tool_call(
            2,
            "restart_demo",
            {
                "prompt": "continue",
                "confirm": "yes-really",
                "prepend_context": "briefing-body",
            },
        )
        msg = fake.wait_for_method("restart_session")
        self.assertIsNotNone(msg, "expected restart_session call")
        assert msg is not None
        self.assertEqual(msg["params"]["prompt"], "continue")
        self.assertEqual(msg["params"]["prepend_context"], "briefing-body")
        fake.stop()

    # -- reload_ext_demo -----------------------------------------------------

    def test_reload_ext_demo_calls_reload_extension(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        fake.send_tool_call(2, "reload_ext_demo", {"name": "my-helper"})
        msg = fake.wait_for_method("reload_extension")
        self.assertIsNotNone(msg, "expected reload_extension call")
        assert msg is not None
        self.assertEqual(msg["params"]["name"], "my-helper")
        self.assertNotIn("path", msg["params"])
        fake.stop()

    def test_reload_ext_demo_session_only_path(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        fake.send_tool_call(
            2, "reload_ext_demo", {"name": "my-helper", "path": "/tmp/my-helper.py"}
        )
        msg = fake.wait_for_method("reload_extension")
        assert msg is not None
        self.assertEqual(msg["params"], {"name": "my-helper", "path": "/tmp/my-helper.py"})
        fake.stop()

    # -- reload_mcp_demo -----------------------------------------------------

    def test_reload_mcp_demo_calls_reload_mcp(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        fake.send_tool_call(2, "reload_mcp_demo", {})
        msg = fake.wait_for_method("reload_mcp")
        self.assertIsNotNone(msg, "expected reload_mcp call")
        fake.stop()

    # -- reload_resources_demo -----------------------------------------------

    def test_reload_resources_demo_calls_reload_resources(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        fake.send_tool_call(2, "reload_resources_demo", {})
        msg = fake.wait_for_method("reload_resources")
        self.assertIsNotNone(msg, "expected reload_resources call")
        fake.stop()

    # -- batch_example -------------------------------------------------------

    def test_batch_example_calls_exec_and_call_tool(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        resp = fake.send_tool_call(2, "batch_example", {"directory": "/tmp/myproject"})
        self.assertIsNotNone(resp)
        # Should have called exec to probe files
        msg = fake.wait_for_method("exec")
        self.assertIsNotNone(msg, "expected exec call to probe files")
        assert msg is not None
        self.assertEqual(msg["params"]["command"], "sh")
        # Should have called call_tool at least once (for git status Bash)
        ct = fake.wait_for_method("call_tool")
        self.assertIsNotNone(ct, "expected call_tool call")
        fake.stop()

    def test_batch_example_calls_side_query(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        fake.send_tool_call(2, "batch_example", {"directory": "/tmp/proj"})
        msg = fake.wait_for_method("side_query")
        self.assertIsNotNone(msg, "expected side_query call")
        assert msg is not None
        # The synthesis prompt should include instructions
        question = msg["params"]["question"]
        self.assertIn("Instructions", question)
        # The probe outputs travel as a caller-supplied thread, not the
        # session transcript.
        thread = msg["params"]["messages"]
        self.assertEqual(thread[0]["role"], "user")
        self.assertIn("git status", thread[0]["text"])
        fake.stop()

    def test_batch_example_reports_progress(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        fake.send_tool_call(2, "batch_example", {"directory": "/tmp/proj"})
        msg = fake.wait_for_method("report_progress")
        self.assertIsNotNone(msg, "expected report_progress call")
        assert msg is not None
        self.assertIn("message", msg["params"])
        fake.stop()

    def test_batch_example_returns_synthesis(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        resp = fake.send_tool_call(2, "batch_example", {"directory": "/tmp/proj"})
        self.assertIsNotNone(resp)
        assert resp is not None
        self.assertIsNone(resp.get("error"))
        # Result should be a string (the side_query synthesis)
        result = resp["result"]
        # The mock side_query returns "mock synthesis" — could be wrapped in content
        self.assertIsNotNone(result)
        # The footer reports the reasoning level the call ACTUALLY ran at,
        # which the mock reports as a downgraded "minimal".
        self.assertIn("effort minimal", json.dumps(result))
        fake.stop()

    def test_batch_example_uses_side_query_stream(self) -> None:
        """batch_example calls side_query_stream (when present on Context) and
        receives deltas from the host before the terminal response."""
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        resp = fake.send_tool_call(2, "batch_example", {"directory": "/tmp/proj"})
        # The outbound side_query call must carry stream:true so FakeFir
        # emits deltas.
        msg = fake.wait_for_method("side_query")
        self.assertIsNotNone(msg)
        assert msg is not None
        self.assertTrue(msg["params"].get("stream"), "expected stream:true on side_query")
        # The fake emits a few report_progress notifications as the
        # iterator consumes text deltas.
        progress = fake.wait_for_method("report_progress")
        self.assertIsNotNone(progress, "expected progress updates during streaming")
        # Final tool result is the synthesised text from the stream's
        # terminating response, footed with the usage delta's token
        # accounting (including the prompt-cache read/write sizes).
        self.assertIsNotNone(resp)
        assert resp is not None
        self.assertIsNone(resp.get("error"))
        body = json.dumps(resp.get("result"))
        self.assertIn("read 4096", body)
        self.assertIn("write 64", body)
        fake.stop()

    def test_batch_example_with_extra_instructions(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        fake.send_tool_call(
            2,
            "batch_example",
            {
                "directory": "/tmp/proj",
                "extra_instructions": "focus on test coverage",
            },
        )
        msg = fake.wait_for_method("side_query")
        self.assertIsNotNone(msg, "expected side_query call")
        assert msg is not None
        question = msg["params"]["question"]
        self.assertIn("focus on test coverage", question)
        fake.stop()


# ---------------------------------------------------------------------------
# Hook: hook/tool_call
# ---------------------------------------------------------------------------


class TestDemoHook(DemoTestCase):
    def test_blocks_tool_with_blocked_prefix(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        resp = fake.send_hook(2, "hook/tool_call", {"tool_name": "blocked:dangerous"})
        self.assertIsNotNone(resp)
        assert resp is not None
        self.assertIsNone(resp.get("error"))
        self.assertTrue(resp["result"]["block"])
        self.assertIn("blocked:dangerous", resp["result"]["reason"])
        fake.stop()

    def test_allows_normal_tool(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        resp = fake.send_hook(2, "hook/tool_call", {"tool_name": "bash"})
        self.assertIsNotNone(resp)
        assert resp is not None
        self.assertIsNone(resp.get("error"))
        self.assertIsNone(resp["result"])
        fake.stop()


# ---------------------------------------------------------------------------
# Events
# ---------------------------------------------------------------------------


class TestDemoEvents(DemoTestCase):
    def _run_event(self, event_name: str, params: Optional[dict] = None) -> "FakeFir":
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        fake.send_event(event_name, params)
        return fake

    # -- session_start -------------------------------------------------------

    def test_session_start_calls_set_status(self) -> None:
        fake = self._run_event("session_start")
        msg = fake.wait_for_method("set_status")
        fake.stop()
        self.assertIsNotNone(msg, "expected set_status after session_start")
        assert msg is not None
        self.assertEqual(msg["params"]["status"], "demo ready")

    def test_session_start_calls_set_session_data(self) -> None:
        fake = self._run_event("session_start")
        msg = fake.wait_for_method("set_session_data")
        fake.stop()
        self.assertIsNotNone(msg, "expected set_session_data after session_start")
        assert msg is not None
        self.assertEqual(msg["params"]["key"], "started")
        self.assertEqual(msg["params"]["value"], "true")

    def test_session_start_calls_list_extensions(self) -> None:
        fake = self._run_event("session_start")
        msg = fake.wait_for_method("list_extensions")
        fake.stop()
        self.assertIsNotNone(msg, "expected list_extensions after session_start")

    def test_session_start_calls_prepend(self) -> None:
        fake = self._run_event("session_start")
        msg = fake.wait_for_method("prepend_context")
        fake.stop()
        self.assertIsNotNone(msg, "expected prepend_context after session_start")
        assert msg is not None
        self.assertEqual(msg["params"]["content"], "Demo extension is active.")

    def test_session_start_sets_and_clears_section(self) -> None:
        fake = self._run_event("session_start")
        set_msg = fake.wait_for_method("set_section")
        clear_msg = fake.wait_for_method("clear_section")
        fake.stop()
        self.assertIsNotNone(set_msg, "expected set_section after session_start")
        assert set_msg is not None
        self.assertEqual(set_msg["params"]["text"], "Demo extension section.")
        self.assertIsNotNone(clear_msg, "expected clear_section after session_start")

    def test_session_start_calls_agent_info(self) -> None:
        fake = self._run_event("session_start")
        msg = fake.wait_for_method("agent.info")
        fake.stop()
        self.assertIsNotNone(msg, "expected agent.info after session_start")

    def test_session_start_calls_get_session_file(self) -> None:
        fake = self._run_event("session_start")
        msg = fake.wait_for_method("get_session_file")
        fake.stop()
        self.assertIsNotNone(msg, "expected get_session_file after session_start")

    def test_session_start_calls_get_session_name(self) -> None:
        fake = self._run_event("session_start")
        msg = fake.wait_for_method("get_session_name")
        fake.stop()
        self.assertIsNotNone(msg, "expected get_session_name after session_start")

    def test_session_start_calls_pending_steers(self) -> None:
        fake = self._run_event("session_start")
        msg = fake.wait_for_method("pending_steers")
        fake.stop()
        self.assertIsNotNone(msg, "expected pending_steers after session_start")

    def test_session_start_calls_put_observable(self) -> None:
        fake = self._run_event("session_start")
        msg = fake.wait_for_method("put_observable")
        fake.stop()
        self.assertIsNotNone(msg, "expected put_observable after session_start")
        assert msg is not None
        self.assertEqual(msg["params"]["key"], "hello")
        self.assertEqual(msg["params"]["slug"], "ready")
        self.assertEqual(msg["params"]["detail"], "demo extension up")

    def test_session_start_calls_clear_observable(self) -> None:
        fake = self._run_event("session_start")
        msg = fake.wait_for_method("clear_observable")
        fake.stop()
        self.assertIsNotNone(msg, "expected clear_observable after session_start")
        assert msg is not None
        self.assertEqual(msg["params"]["key"], "hello")

    # -- session_shutdown ----------------------------------------------------

    def test_session_shutdown_calls_get_session_data(self) -> None:
        fake = self._run_event("session_shutdown")
        msg = fake.wait_for_method("get_session_data")
        fake.stop()
        self.assertIsNotNone(msg, "expected get_session_data after session_shutdown")
        assert msg is not None
        self.assertEqual(msg["params"]["key"], "started")

    def test_session_shutdown_calls_set_status_clear(self) -> None:
        fake = self._run_event("session_shutdown")
        msg = fake.wait_for_method("set_status")
        fake.stop()
        self.assertIsNotNone(msg, "expected set_status after session_shutdown")
        assert msg is not None
        self.assertEqual(msg["params"]["status"], "")

    # -- agent_start ---------------------------------------------------------

    def test_agent_start_calls_set_session_name(self) -> None:
        fake = self._run_event("agent_start")
        msg = fake.wait_for_method("set_session_name")
        fake.stop()
        self.assertIsNotNone(msg, "expected set_session_name after agent_start")
        assert msg is not None
        self.assertEqual(msg["params"]["name"], "demo session")

    # -- agent_end -----------------------------------------------------------

    def test_agent_end_calls_notify(self) -> None:
        fake = self._run_event("agent_end")
        msg = fake.wait_for_method("notify")
        fake.stop()
        self.assertIsNotNone(msg, "expected notify after agent_end")
        assert msg is not None
        self.assertIn("finished", msg["params"]["message"].lower())

    def test_agent_end_clears_label(self) -> None:
        fake = self._run_event("agent_end")
        msg = fake.wait_for_method("clear_label")
        fake.stop()
        self.assertIsNotNone(msg, "expected clear_label after agent_end")
        assert msg is not None
        self.assertEqual(msg["params"]["entry_id"], "last_wc")

    # -- tool_execution_start ------------------------------------------------

    def test_tool_execution_start_calls_set_label(self) -> None:
        fake = self._run_event(
            "tool_execution_start",
            {"tool_call_id": "tc-99", "tool_name": "bash"},
        )
        msg = fake.wait_for_method("set_label")
        fake.stop()
        self.assertIsNotNone(msg, "expected set_label after tool_execution_start")
        assert msg is not None
        self.assertEqual(msg["params"]["entry_id"], "tc-99")
        self.assertIn("bash", msg["params"]["label"])

    # -- tool_execution_end --------------------------------------------------

    def test_tool_execution_end_clears_label(self) -> None:
        fake = self._run_event(
            "tool_execution_end",
            {"tool_call_id": "tc-99", "tool_name": "bash", "is_error": False},
        )
        msg = fake.wait_for_method("clear_label")
        fake.stop()
        self.assertIsNotNone(msg, "expected clear_label after tool_execution_end")
        assert msg is not None
        self.assertEqual(msg["params"]["entry_id"], "tc-99")

    # -- no-op events (subscribed but no outbound call) ----------------------

    def _assert_no_crash(self, event_name: str, params: Optional[dict] = None) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        fake.send_event(event_name, params)
        # Give handlers time to run, then verify the process is still alive
        time.sleep(0.1)
        # Confirm we can still get a tool response (process alive)
        resp = fake.send_tool_call(2, "word_count", {"text": "hello"})
        fake.stop()
        self.assertIsNotNone(resp, f"process died after event {event_name}")

    def test_turn_start_no_crash(self) -> None:
        self._assert_no_crash("turn_start")

    def test_turn_end_calls_continue_session(self) -> None:
        fake = self._run_event("turn_end")
        msg = fake.wait_for_method("continue_session")
        fake.stop()
        self.assertIsNotNone(msg, "expected continue_session after turn_end")

    def test_message_start_no_crash(self) -> None:
        self._assert_no_crash("message_start")

    def test_message_end_no_crash(self) -> None:
        self._assert_no_crash("message_end")

    def test_provider_error_no_crash(self) -> None:
        self._assert_no_crash("provider_error")

    def test_message_end_with_response_headers(self) -> None:
        self._assert_no_crash(
            "message_end",
            {
                "role": "assistant",
                "provider": "anthropic",
                "model": "m",
                "usage": {"total_tokens": 3, "cost": {"total": 0.0}},
                "response_headers": {"anthropic-ratelimit-unified-5h-utilization": "0.4"},
            },
        )

    def test_provider_error_with_response_headers(self) -> None:
        self._assert_no_crash(
            "provider_error",
            {
                "error_text": "429",
                "kind": "rate_limit",
                "retryable": True,
                "response_headers": {"retry-after": "5"},
            },
        )

    def test_mcp_state_no_crash(self) -> None:
        self._assert_no_crash("mcp_state")


# ---------------------------------------------------------------------------
# API coverage: ensure demo.py exercises every public ext API
# ---------------------------------------------------------------------------


class TestDemoAPIConverage(DemoTestCase):
    """Verify that demo.py exercises every public API surface so it stays
    useful as a comprehensive reference for extension authors."""

    _INTERNAL_METHODS: ClassVar[set[str]] = {"_call"}

    def _public_context_methods(self) -> set[str]:
        """Return the set of public method names on fir_ext.Context."""
        return {
            name
            for name in dir(fir_ext.Context)
            if not name.startswith("_")
            and callable(getattr(fir_ext.Context, name))
            and name not in self._INTERNAL_METHODS
        }

    def test_demo_covers_all_context_methods(self) -> None:
        """Every public Context method should be called somewhere in demo.py."""
        with open(_DEMO_PATH) as f:
            source = f.read()

        public_methods = self._public_context_methods()
        missing = {m for m in public_methods if f"ctx.{m}(" not in source}
        self.assertSetEqual(
            missing,
            set(),
            f"demo.py does not call these Context methods: {sorted(missing)}. "
            "Please add usage examples so the demo remains a complete API reference.",
        )

    def test_demo_covers_all_decorators(self) -> None:
        """demo.py should use every public decorator: @fir_ext.tool, @fir_ext.on,
        @fir_ext.command."""
        with open(_DEMO_PATH) as f:
            source = f.read()

        expected_decorators = {"@fir_ext.tool", "@fir_ext.on", "@fir_ext.command"}
        missing = {d for d in expected_decorators if d not in source}
        self.assertSetEqual(
            missing,
            set(),
            f"demo.py does not use these decorators: {sorted(missing)}. "
            "Please add examples so the demo remains a complete API reference.",
        )

    def test_demo_covers_all_events(self) -> None:
        """demo.py should subscribe to every known event type."""
        known_events = {
            "session_start",
            "session_shutdown",
            "agent_start",
            "agent_end",
            "turn_start",
            "turn_end",
            "message_start",
            "message_end",
            "tool_execution_start",
            "tool_execution_end",
        }
        registered = set(fir_ext._event_handlers.keys())
        missing = known_events - registered
        self.assertSetEqual(
            missing,
            set(),
            f"demo.py does not handle these events: {sorted(missing)}. "
            "Please add handlers so the demo remains a complete API reference.",
        )

    def test_demo_registers_hook(self) -> None:
        """demo.py should register at least the hook/tool_call hook."""
        self.assertIn(
            "hook/tool_call",
            fir_ext._hook_handlers,
            "demo.py should register a hook/tool_call handler.",
        )

    def test_tests_cover_all_context_methods(self) -> None:
        """This test file should reference every public Context method."""
        with open(__file__) as f:
            test_source = f.read()

        public_methods = self._public_context_methods()
        missing = {m for m in public_methods if m not in test_source}
        self.assertSetEqual(
            missing,
            set(),
            f"This test file does not reference these Context methods: {sorted(missing)}. "
            "Please add test coverage.",
        )


if __name__ == "__main__":
    unittest.main()


# ---------------------------------------------------------------------------
# CLI verb (cli_invoke / cli_stdout / cli_stderr / cli_stdin)
# ---------------------------------------------------------------------------


class TestDemoCLIVerb(DemoTestCase):
    def test_init_advertises_cli_verbs(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        result = fake.send_init()
        fake.stop()
        self.assertIn("demo-cli", result.get("cli_verbs", []))

    def test_cli_invoke_dispatch_returns_exit_code(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        fake.send(
            {
                "jsonrpc": "2.0",
                "id": 100,
                "method": "cli_invoke",
                "params": {
                    "verb": "demo-cli",
                    "argv": ["hello", "world"],
                    "cwd": "/tmp",
                    "stdin_is_tty": True,
                    "stdout_is_tty": True,
                    "stderr_is_tty": True,
                },
            }
        )
        resp = fake.wait_for_response(100)
        fake.stop()
        assert resp is not None
        self.assertEqual(resp["result"]["exit_code"], 0)
        # Check that cli_stdout was emitted with the argv echo.
        stdouts = fake.received_with_method("cli_stdout")
        joined = "".join(m["params"]["data"] for m in stdouts)
        self.assertIn("hello", joined)
        self.assertIn("world", joined)

    def test_cli_invoke_unknown_verb_errors(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        fake.send(
            {
                "jsonrpc": "2.0",
                "id": 101,
                "method": "cli_invoke",
                "params": {"verb": "no-such-verb", "argv": []},
            }
        )
        resp = fake.wait_for_response(101)
        fake.stop()
        assert resp is not None
        self.assertIn("error", resp)

    def test_cli_stdin_forwarded_to_handler(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        fake.send(
            {
                "jsonrpc": "2.0",
                "id": 102,
                "method": "cli_invoke",
                "params": {
                    "verb": "demo-cli",
                    "argv": [],
                    "cwd": "/tmp",
                    "stdin_is_tty": False,  # signals piped stdin → handler will read
                    "stdout_is_tty": True,
                    "stderr_is_tty": True,
                },
            }
        )
        # Forward two stdin lines, then EOF.
        fake.send({"jsonrpc": "2.0", "method": "cli_stdin", "params": {"data": "line1\n"}})
        fake.send({"jsonrpc": "2.0", "method": "cli_stdin", "params": {"data": "line2\n"}})
        fake.send({"jsonrpc": "2.0", "method": "cli_stdin", "params": {"eof": True}})
        resp = fake.wait_for_response(102, timeout=20.0)
        fake.stop()
        assert resp is not None
        self.assertEqual(resp["result"]["exit_code"], 0)
        joined = "".join(m["params"]["data"] for m in fake.received_with_method("cli_stdout"))
        self.assertIn("line1", joined)
        self.assertIn("line2", joined)


# ---------------------------------------------------------------------------
# Hosted provider — exercises the @provider_stream / register_provider surface
# ---------------------------------------------------------------------------


class TestDemoProvider(DemoTestCase):
    def test_init_advertises_echo_provider(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        result = fake.send_init()
        fake.stop()
        providers = result.get("providers", [])
        ids = [p.get("id") for p in providers]
        self.assertIn("echo", ids, f"providers={providers}")
        echo = next(p for p in providers if p["id"] == "echo")
        self.assertEqual(echo.get("display_name"), "Echo")
        self.assertEqual(echo.get("env_keys", {}).get("primary"), "ECHO_API_KEY")
        model_ids = [m.get("id") for m in echo.get("models", [])]
        self.assertEqual(model_ids, ["echo-1"])
        self.assertTrue(echo.get("supports_live_list"))

    def test_provider_list_models_returns_model_ids(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        fake.send(
            {
                "jsonrpc": "2.0",
                "id": 200,
                "method": "provider/listModels",
                "params": {"provider_id": "echo", "base_url": "", "api_key": ""},
            }
        )
        resp = fake.wait_for_response(200)
        fake.stop()
        assert resp is not None
        self.assertIsNone(resp.get("error"))
        self.assertEqual(resp["result"], {"model_ids": ["echo-1"]})

    def _collect_stream_events(
        self, fake: "FakeFir", stream_id: str, timeout: float = 20.0
    ) -> list[dict]:
        deadline = time.monotonic() + timeout
        events: list[dict] = []
        seen_terminal = False
        while time.monotonic() < deadline and not seen_terminal:
            with fake._from_ext_lock:
                for m in fake._from_ext:
                    if m.get("method") != "provider.stream.event":
                        continue
                    p = m.get("params") or {}
                    if p.get("stream_id") != stream_id:
                        continue
                    ev = p.get("event") or {}
                    if ev not in events:
                        events.append(ev)
                        if ev.get("type") in ("done", "error"):
                            seen_terminal = True
                            break
            if seen_terminal:
                break
            fake._from_ext_event.wait(timeout=0.05)
            fake._from_ext_event.clear()
        return events

    def test_provider_stream_emits_ordered_events(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        stream_id = "stream-abc"
        fake.send(
            {
                "jsonrpc": "2.0",
                "id": 201,
                "method": "provider/stream/start",
                "params": {
                    "provider_id": "echo",
                    "stream_id": stream_id,
                    "model": {"id": "echo-1", "api": "ext:echo", "provider": "echo"},
                    "prompt": {
                        "messages": [
                            {"role": "user", "content": "hello"},
                        ],
                    },
                    "options": {},
                },
            }
        )
        # Ack returns immediately.
        resp = fake.wait_for_response(201)
        assert resp is not None
        self.assertIsNone(resp.get("error"))
        self.assertEqual(resp["result"], {})

        events = self._collect_stream_events(fake, stream_id)
        fake.stop()
        types = [e.get("type") for e in events]
        self.assertIn("text_start", types)
        self.assertIn("text_delta", types)
        self.assertIn("text_end", types)
        self.assertEqual(types[-1], "done")
        # Concatenated deltas should equal the echoed text.
        deltas = "".join(e.get("delta", "") for e in events if e.get("type") == "text_delta")
        self.assertEqual(deltas, "Echo: hello")
        # Final done message should carry a usage block.
        done = events[-1]
        self.assertEqual(done.get("reason"), "stop")
        msg = done.get("message") or {}
        self.assertEqual(msg.get("provider"), "echo")
        self.assertIn("usage", msg)
        # response_headers is lifted out of the event into the params.
        self.assertTrue(all("response_headers" not in e for e in events))
        with fake._from_ext_lock:
            hdrs = [
                (m.get("params") or {}).get("response_headers")
                for m in fake._from_ext
                if m.get("method") == "provider.stream.event"
                and (m.get("params") or {}).get("stream_id") == stream_id
            ]
        self.assertIn({"x-ratelimit-remaining-requests": "99"}, hdrs)

    def test_provider_stream_cancel_acked(self) -> None:
        fake = FakeFir()
        self.start_demo_ext(fake)
        fake.send_init()
        fake.send(
            {
                "jsonrpc": "2.0",
                "id": 202,
                "method": "provider/stream/cancel",
                "params": {"stream_id": "no-such-stream"},
            }
        )
        resp = fake.wait_for_response(202)
        fake.stop()
        assert resp is not None
        self.assertIsNone(resp.get("error"))
        self.assertEqual(resp["result"], {"ok": True})


if __name__ == "__main__":
    unittest.main()


class TestTypedSurface(unittest.TestCase):
    """Smoke tests for the TypedDict surface introduced in the strong-typing
    pass.  TypedDicts are plain dict at runtime, so the goal here is to
    confirm:

      * the names exist and are importable from ``fir_ext``,
      * they accept the wire shapes our code actually emits/consumes,
      * the public ``__all__`` covers the names we promised to export.
    """

    def test_typeddicts_are_dicts(self) -> None:
        tr: fir_ext.ToolResult = {"content": [{"type": "text", "text": "hi"}], "is_error": False}
        self.assertIsInstance(tr, dict)
        er: fir_ext.ExecResult = {"stdout": "x", "stderr": "", "exit_code": 0}
        self.assertEqual(er["exit_code"], 0)

    def test_message_end_params_shape(self) -> None:
        params: fir_ext.MessageEndParams = {
            "role": "assistant",
            "provider": "anthropic",
            "model": "claude",
            "usage": {
                "input": 1,
                "output": 2,
                "cache_read": 0,
                "cache_write": 0,
                "total_tokens": 3,
                "cost": {
                    "input": 0.0,
                    "output": 0.0,
                    "cache_read": 0.0,
                    "cache_write": 0.0,
                    "total": 0.0,
                },
            },
        }
        self.assertEqual(params["role"], "assistant")
        self.assertIn("cost", params["usage"])
        params["response_headers"] = {"x-ratelimit-remaining": "1"}
        perr: fir_ext.ProviderErrorParams = {"kind": "rate_limit", "response_headers": {}}
        self.assertIn("response_headers", perr)

    def test_hook_result_optional_block(self) -> None:
        allow: fir_ext.ToolCallHookResult = {}
        block: fir_ext.ToolCallHookResult = {"block": True, "reason": "policy"}
        self.assertNotIn("block", allow)
        self.assertTrue(block["block"])

    def test_all_lists_typed_names(self) -> None:
        promised = {
            "ToolResult",
            "ExecResult",
            "MessageEndParams",
            "ToolCallHookParams",
            "ToolCallHookResult",
            "CommandHookResult",
            "OkResult",
            "SessionStartParams",
            "ToolExecutionStartParams",
            "ToolExecutionEndParams",
            "AgentLifecycleParams",
            "Context",
            "Host",
        }
        missing = promised - set(fir_ext.__all__)
        self.assertSetEqual(missing, set(), f"missing from __all__: {sorted(missing)}")


# ---------------------------------------------------------------------------
# Client version placeholder (auth providers)
# ---------------------------------------------------------------------------


class TestDemoClientVersionPlaceholder(DemoTestCase):
    """The vendor client version must travel as catalog DATA, never as a
    literal in an extension — see the module docstring section
    "CLIENT VERSION PLACEHOLDERS"."""

    def _provider(self) -> dict:
        for p in fir_ext._auth_providers:
            if p["id"] == "demo-oauth":
                return p
        raise AssertionError("demo-oauth provider not registered")

    def test_token_headers_carry_the_template(self) -> None:
        flow = self._provider()["flow"]
        self.assertEqual(
            flow["token_headers"]["User-Agent"],
            "demo-cli/{clientVersion.claudeCode} (external, cli)",
        )

    def test_no_version_literal_in_demo(self) -> None:
        path = os.path.join(
            os.path.dirname(os.path.abspath(__file__)),
            "..",
            "..",
            "..",
            "resources",
            "builtin_extensions",
            "demo.py",
        )
        with open(path, encoding="utf-8") as fh:
            source = fh.read()
        self.assertEqual(re.findall(r"demo-cli/[0-9]", source), [])

    def test_modify_models_returns_the_unexpanded_template(self) -> None:
        handler = fir_ext._auth_modify_models_handlers["demo-oauth"]
        out = handler({"models": [{"id": "m", "provider": "demo-oauth"}]}, None)
        self.assertEqual(
            out[0]["headers"]["user-agent"],
            "demo-cli/{clientVersion.claudeCode} (external, cli)",
        )

    def test_list_models_reads_ctx_client_version(self) -> None:
        handler = fir_ext._auth_list_models_handlers["demo-oauth"]
        seen = {}

        class FakeCtx:
            def client_version(self, key):
                seen["key"] = key
                return "1.2.3"

            def notify(self, message, level="info"):
                seen["message"] = message

        self.assertIsNone(handler({}, FakeCtx()))
        self.assertEqual(seen["key"], "claudeCode")
        self.assertIn("demo-cli/1.2.3 (external, cli)", seen["message"])

    def test_auth_context_client_version_is_a_plain_lookup(self) -> None:
        ctx = fir_ext.AuthContext()
        # No RPC, and an unset/unknown key is simply empty.
        self.assertEqual(ctx.client_version("claudeCode"), "")
        ctx.client_versions = {"claudeCode": "2.1.280"}
        self.assertEqual(ctx.client_version("claudeCode"), "2.1.280")
        self.assertEqual(ctx.client_version("nope"), "")
