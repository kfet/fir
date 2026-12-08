#!/usr/bin/env python3
# ---
# name: mcp_lazy
# description: Lazy MCP facade — search and call tools of deferred MCP servers without advertising every schema
# builtin: true
# ---
"""Cut MCP tool-schema bloat with a search + call facade.

fir advertises every tool of every connected MCP server to the model on every
request. A large server (dozens of tools with long JSON schemas) costs
thousands of tokens per turn whether or not the model uses it. Mark such a
server ``"deferred": true`` in fir's MCP config::

    {"mcpServers": {"todoist": {"url": "...", "transport": "streamable",
                                "deferred": true}}}

fir still connects to it and owns everything else — OAuth, keyring,
re-login, ``fir mcp login``, health in ``/mcp``, server instructions — but
does not put its tools on the model's tool list. This extension reaches
those tools through ``ctx.list_tools`` / ``ctx.call_tool`` and gives the
model:

- ``toolbox_search(query)`` — ranked groups and tools with one-line
  summaries, plus the full JSON schema of the top hits.
- ``toolbox_call(server, tool, args)`` — validates ``args`` against the
  tool's live schema, then calls it.
- one real tool per ``hot`` entry, named ``<server>__<tool>``, with the
  server's own schema. The tool list is fixed in the init handshake, before
  any server connects, so hot tools come from the on-disk catalogue; a hot
  tool whose server was never catalogued appears from the next session on.
  Calls always validate against the live schema.

Optional settings in ``mcp_lazy.json`` (``~/.config/fir/`` or
``<project>/.fir/``)::

    {"hot": ["todoist/find-tasks", "todoist/add-tasks"]}

or ``FIR_MCP_LAZY_HOT=todoist/find-tasks``. Other keys: ``summaryModel``,
``summaryProvider`` (model for catalogue summaries; default the session
model), ``schemaHits`` (full schemas returned per search, default 3),
``timeout`` (seconds per MCP call, default 60).

Names: the facade avoids ``mcp_*`` (the Anthropic subscription API rejects
every request carrying such a tool) and ``mcp__*`` (fir's own MCP namespace).

Catalogue: per server, the tool list is hashed; when the hash changes the
extension asks a side model to group the tools by theme and write short,
searchable summaries, and caches the result under
``~/.config/fir/mcp_lazy/<server>.json``. Until summaries exist, search uses
the tools' own descriptions.
"""

import difflib
import hashlib
import json
import math
import os
import re
import sys
import threading
import time

import fir_ext

DEFAULT_TIMEOUT = 60.0
DEFAULT_SCHEMA_HITS = 3
SEARCH_LIMIT = 10
# How long the session_start refresh waits for deferred servers to connect.
CONNECT_WAIT = 120.0

# ---------------------------------------------------------------------------
# Paths and configuration
# ---------------------------------------------------------------------------


def global_dir(env=None):
    """fir's global config dir, resolved like pkg/mcp defaultConfigDir."""
    env = os.environ if env is None else env
    if env.get("FIR_AGENT_DIR"):
        return env["FIR_AGENT_DIR"]
    if env.get("XDG_CONFIG_HOME"):
        return os.path.join(env["XDG_CONFIG_HOME"], "fir")
    return os.path.join(os.path.expanduser("~"), ".config", "fir")


def _read_json(path):
    try:
        with open(path, encoding="utf-8") as f:
            data = json.load(f)
        return data if isinstance(data, dict) else None
    except (OSError, ValueError):
        return None


def _split_list(value):
    return [s.strip() for s in (value or "").split(",") if s.strip()]


def load_settings(dirs, env=None):
    """Merge mcp_lazy.json from ``dirs`` (highest priority first) and env."""
    env = os.environ if env is None else env
    settings = {}
    for d in reversed(dirs):
        data = _read_json(os.path.join(d, "mcp_lazy.json"))
        if data:
            settings.update(data)
    if env.get("FIR_MCP_LAZY_HOT"):
        settings["hot"] = _split_list(env["FIR_MCP_LAZY_HOT"])
    settings["hot"] = [h for h in settings.get("hot") or [] if isinstance(h, str) and "/" in h]
    return settings


def load_mcp_servers(gdir, cwd):
    """fir's merged MCP server map: mcp.json < mcp.d/*.json < project .fir/mcp.json."""
    paths = [os.path.join(gdir, "mcp.json")]
    dropins = os.path.join(gdir, "mcp.d")
    if os.path.isdir(dropins):
        paths += [
            os.path.join(dropins, n) for n in sorted(os.listdir(dropins)) if n.endswith(".json")
        ]
    if cwd:
        paths.append(os.path.join(cwd, ".fir", "mcp.json"))
    servers = {}
    for p in paths:
        data = _read_json(p) or {}
        servers.update(
            {n: c for n, c in (data.get("mcpServers") or {}).items() if isinstance(c, dict)}
        )
    return servers


def tool_name(server, tool):
    """Provider-safe name for a hot tool: <server>__<tool>, [a-zA-Z0-9_-]{1,64}."""
    name = re.sub(r"[^a-zA-Z0-9_-]", "_", f"{server}__{tool}")
    return name[:64]


def deferred_servers(mcp_servers):
    """Names of enabled servers marked "deferred" in fir's MCP config."""
    return sorted(n for n, c in mcp_servers.items() if c.get("deferred") and not c.get("disabled"))


def live_tools(ctx, server):
    """The deferred server's live tools as MCP-shaped dicts, or None.

    None means fir has no connection to it (connecting, failed, needs
    login); fir's ``/mcp`` shows why. Each tool keeps fir's full name in
    ``full`` for ``ctx.call_tool``.
    """
    tools, seen = [], False
    for t in ctx.list_tools():
        if not t.get("deferred") or t.get("server") != server:
            continue
        seen = True
        full = t["name"]
        short = full.split("__", 2)[2] if full.count("__") >= 2 else full
        tools.append(
            {
                "name": short,
                "full": full,
                "description": t.get("description") or "",
                "inputSchema": t.get("parameters") or {"type": "object"},
            }
        )
    return tools if seen else None


# ---------------------------------------------------------------------------
# JSON-schema validation (the subset MCP servers use)
# ---------------------------------------------------------------------------

_TYPES = {
    "object": lambda v: isinstance(v, dict),
    "array": lambda v: isinstance(v, list),
    "string": lambda v: isinstance(v, str),
    "boolean": lambda v: isinstance(v, bool),
    "integer": lambda v: (
        (isinstance(v, int) and not isinstance(v, bool))
        or (isinstance(v, float) and v.is_integer())
    ),
    "number": lambda v: isinstance(v, (int, float)) and not isinstance(v, bool),
    "null": lambda v: v is None,
}


def _resolve(schema, root):
    ref = schema.get("$ref") if isinstance(schema, dict) else None
    if isinstance(ref, str) and ref.startswith("#/"):
        node = root
        for part in ref[2:].split("/"):
            node = (
                node.get(part.replace("~1", "/").replace("~0", "~"), {})
                if isinstance(node, dict)
                else {}
            )
        return node
    return schema


def validate(value, schema, path="args", root=None):
    """Return a list of human-readable problems (empty when valid)."""
    root = schema if root is None else root
    schema = _resolve(schema, root)
    if not isinstance(schema, dict):
        return []
    errs = []
    types = schema.get("type")
    if types is not None:
        tl = types if isinstance(types, list) else [types]
        if not any(_TYPES.get(t, lambda v: True)(value) for t in tl):
            return ["{}: expected {}, got {}".format(path, "|".join(tl), type(value).__name__)]
    if "const" in schema and value != schema["const"]:
        errs.append("{}: must be {!r}".format(path, schema["const"]))
    if "enum" in schema and value not in schema["enum"]:
        errs.append("{}: must be one of {}".format(path, json.dumps(schema["enum"])))
    for key, combine in (("anyOf", any), ("oneOf", any)):
        if key in schema:
            subs = [validate(value, s, path, root) for s in schema[key]]
            if not combine(not s for s in subs):
                errs.append(
                    "{}: matches none of the {} alternatives ({})".format(
                        path, key, "; ".join(s[0] for s in subs if s)
                    )
                )
    for s in schema.get("allOf") or []:
        errs += validate(value, s, path, root)
    if isinstance(value, str):
        if len(value) < schema.get("minLength", 0):
            errs.append(f"{path}: shorter than {schema['minLength']}")
        if "maxLength" in schema and len(value) > schema["maxLength"]:
            errs.append(f"{path}: longer than {schema['maxLength']}")
        if "pattern" in schema:
            try:
                if not re.search(schema["pattern"], value):
                    errs.append("{}: does not match pattern {}".format(path, schema["pattern"]))
            except re.error:
                pass
    if _TYPES["number"](value):
        if "minimum" in schema and value < schema["minimum"]:
            errs.append("{}: below minimum {}".format(path, schema["minimum"]))
        if "maximum" in schema and value > schema["maximum"]:
            errs.append("{}: above maximum {}".format(path, schema["maximum"]))
    if isinstance(value, list):
        if len(value) < schema.get("minItems", 0):
            errs.append(f"{path}: needs at least {schema['minItems']} items")
        if "maxItems" in schema and len(value) > schema["maxItems"]:
            errs.append(f"{path}: allows at most {schema['maxItems']} items")
        if isinstance(schema.get("items"), dict):
            for i, item in enumerate(value):
                errs += validate(item, schema["items"], f"{path}[{i}]", root)
    if isinstance(value, dict):
        props = schema.get("properties") or {}
        for req in schema.get("required") or []:
            if req not in value:
                errs.append(f"{path}: missing required property {req!r}")
        extra = schema.get("additionalProperties", True)
        for k, v in value.items():
            if k in props:
                errs += validate(v, props[k], f"{path}.{k}", root)
            elif extra is False:
                errs.append(
                    "{}: unknown property {!r} (allowed: {})".format(
                        path, k, ", ".join(sorted(props))
                    )
                )
            elif isinstance(extra, dict):
                errs += validate(v, extra, f"{path}.{k}", root)
    return errs


# ---------------------------------------------------------------------------
# Catalogue
# ---------------------------------------------------------------------------


def tools_hash(tools):
    canon = sorted(
        (
            {
                "name": t.get("name"),
                "description": t.get("description"),
                "inputSchema": t.get("inputSchema"),
            }
            for t in tools
        ),
        key=lambda t: t["name"],
    )
    return hashlib.sha256(json.dumps(canon, sort_keys=True).encode()).hexdigest()


def first_sentence(text, limit=140):
    text = " ".join((text or "").split())
    m = re.match(r"(.+?[.!?])(\s|$)", text)
    s = m.group(1) if m else text
    return s if len(s) <= limit else s[: limit - 1].rstrip() + "…"


SUMMARY_PROMPT = """You are indexing the tools of the MCP server "{server}" for keyword search.
Group the tools into a few themes (3-8 groups; fewer for small servers). For every
group write a one-line summary; for every tool write a one-line summary (max 20 words)
that starts with a verb and includes the nouns and synonyms a user would search for.
Every tool must appear in exactly one group. Reply with JSON only, no prose:
{{"groups":[{{"name":"short-theme","summary":"...","tools":[{{"name":"exact-tool-name","summary":"..."}}]}}]}}

Tools:
{tools}"""


def parse_summary(text, tools):
    """Turn a side-model reply into groups; None when unusable."""
    m = re.search(r"\{.*\}", text or "", re.S)
    if not m:
        return None
    try:
        data = json.loads(m.group(0))
    except ValueError:
        return None
    names = {t["name"] for t in tools}
    seen, groups = set(), []
    for g in data.get("groups") or []:
        if not isinstance(g, dict) or not g.get("name"):
            continue
        entries = []
        for t in g.get("tools") or []:
            if isinstance(t, dict) and t.get("name") in names and t["name"] not in seen:
                seen.add(t["name"])
                entries.append({"name": t["name"], "summary": str(t.get("summary") or "")})
        if entries:
            groups.append(
                {"name": str(g["name"]), "summary": str(g.get("summary") or ""), "tools": entries}
            )
    if not groups:
        return None
    missing = [t for t in tools if t["name"] not in seen]
    if missing:
        groups.append(fallback_group(missing))
    return groups


def fallback_group(tools):
    return {
        "name": "other",
        "summary": "",
        "tools": [
            {"name": t["name"], "summary": first_sentence(t.get("description"))} for t in tools
        ],
    }


class Catalogue:
    """Per-server cache: {hash, tools, groups} in <gdir>/mcp_lazy/<server>.json."""

    def __init__(self, cache_dir):
        self.dir = cache_dir
        self.servers = {}
        self._lock = threading.Lock()

    def path(self, server):
        return os.path.join(self.dir, re.sub(r"[^A-Za-z0-9_.-]", "_", server) + ".json")

    def load(self, server):
        data = _read_json(self.path(server))
        if data and isinstance(data.get("tools"), list):
            with self._lock:
                self.servers[server] = data
        return data

    def get(self, server):
        with self._lock:
            return self.servers.get(server)

    def store(self, server, tools, groups, summarised):
        entry = {
            "hash": tools_hash(tools),
            "tools": tools,
            "groups": groups,
            "summarised": summarised,
        }
        with self._lock:
            self.servers[server] = entry
        os.makedirs(self.dir, exist_ok=True)
        tmp = self.path(server) + ".tmp"
        with open(tmp, "w", encoding="utf-8") as f:
            json.dump(entry, f, indent=1)
        os.replace(tmp, self.path(server))
        return entry

    def tool(self, server, name):
        entry = self.get(server) or {}
        for t in entry.get("tools") or []:
            if t.get("name") == name:
                return t
        return None

    def refresh(self, server, tools, summarise=None):
        """Store a fresh tool list; re-summarise only when its hash changed."""
        old = self.get(server) or self.load(server) or {}
        if old.get("hash") == tools_hash(tools) and old.get("summarised"):
            return old
        groups = None
        if summarise:
            listing = "\n".join(
                "- {}: {}".format(t["name"], first_sentence(t.get("description"), 300))
                for t in tools
            )
            try:
                groups = parse_summary(
                    summarise(SUMMARY_PROMPT.format(server=server, tools=listing)), tools
                )
            except Exception:
                groups = None
        return self.store(server, tools, groups or [fallback_group(tools)], groups is not None)


_WORD = re.compile(r"[a-z0-9]+")


def _words(text):
    out = []
    for w in _WORD.findall((text or "").lower()):
        out.append(w)
        if len(w) > 4 and w.endswith("s"):
            out.append(w[:-1])
    return out


def search(catalogue, servers, query, limit=SEARCH_LIMIT):
    """Rank tools by weighted term overlap; returns [(score, server, group, tool)]."""
    q = set(_words(query))
    docs = []
    for server in servers:
        entry = catalogue.get(server) or {}
        by_name = {t["name"]: t for t in entry.get("tools") or []}
        for g in entry.get("groups") or []:
            for t in g["tools"]:
                full = by_name.get(t["name"]) or {}
                props = " ".join((full.get("inputSchema") or {}).get("properties") or {})
                fields = [
                    (3.0, t["name"].replace("-", " ").replace("_", " ") + " " + server),
                    (2.0, t.get("summary")),
                    (1.5, g["name"] + " " + g.get("summary", "")),
                    (1.0, full.get("description")),
                    (0.5, props),
                ]
                docs.append((server, g, t, fields))
    if not q:
        return [(0.0, s, g, t) for s, g, t, _ in docs][:limit]
    df = {}
    for *_, fields in docs:
        for w in {w for _, text in fields for w in _words(text)}:
            df[w] = df.get(w, 0) + 1
    n = max(len(docs), 1)
    hits = []
    for server, g, t, fields in docs:
        score = 0.0
        for w in q:
            best = max((weight for weight, text in fields if w in _words(text)), default=0.0)
            if best:
                score += best * (1 + math.log(n / df.get(w, 1)))
        if score > 0:
            hits.append((score, server, g, t))
    hits.sort(key=lambda h: (-h[0], h[1], h[3]["name"]))
    return hits[:limit]


def _err(text):
    return {"content": [{"type": "text", "text": text}], "is_error": True}


# ---------------------------------------------------------------------------
# The extension
# ---------------------------------------------------------------------------


class Lazy:
    def __init__(self, settings, servers, gdir):
        self.settings = settings
        self.cat = Catalogue(os.path.join(gdir, "mcp_lazy"))
        self.timeout = float(settings.get("timeout") or DEFAULT_TIMEOUT)
        self.schema_hits = int(settings.get("schemaHits") or DEFAULT_SCHEMA_HITS)
        self.servers = sorted(servers)
        self.problems = {}
        for name in self.servers:
            self.cat.load(name)
        self._refreshed = set()
        self._rlock = threading.Lock()

    def ensure(self, ctx, server, summarise=None, force=False):
        """Catalogue the server's live tool list once per session."""
        with self._rlock:
            if server in self._refreshed and not force:
                return self.cat.get(server)
        tools = live_tools(ctx, server)
        if tools is None:
            raise RuntimeError("not connected; run /mcp to see why")
        entry = self.cat.refresh(server, tools, summarise)
        with self._rlock:
            self._refreshed.add(server)
        self.problems.pop(server, None)
        return entry

    def refresh_all(self, ctx, summarise=None, wait=CONNECT_WAIT, sleep=time.sleep):
        """Catalogue every server, waiting up to ``wait`` s for connections."""
        deadline = time.monotonic() + wait
        pending = list(self.servers)
        while pending:
            for s in list(pending):
                try:
                    self.ensure(ctx, s, summarise)
                    pending.remove(s)
                except Exception as e:
                    self.problems[s] = str(e)
            if not pending or time.monotonic() >= deadline:
                return
            sleep(2.0)

    def describe_servers(self):
        parts = []
        for s in self.servers:
            entry = self.cat.get(s)
            if entry and entry.get("summarised"):
                parts.append("{} ({})".format(s, ", ".join(g["name"] for g in entry["groups"])))
            else:
                parts.append(s)
        return ", ".join(parts)

    # --- tools -----------------------------------------------------------

    def do_search(self, ctx, query, server=None, summarise=None):
        servers = [server] if server else self.servers
        unknown = [s for s in servers if s not in self.servers]
        if unknown:
            return _err(
                "unknown server {!r}; available: {}".format(unknown[0], ", ".join(self.servers))
            )
        notes = []
        for s in servers:
            if s not in self._refreshed:
                try:
                    self.ensure(ctx, s, summarise)
                except Exception as e:
                    notes.append(f"{s}: unavailable ({e})")
        hits = search(self.cat, servers, query or "")
        lines = []
        if not (query or "").strip():
            for s in servers:
                for g in (self.cat.get(s) or {}).get("groups") or []:
                    lines.append("## {} / {} — {}".format(s, g["name"], g.get("summary") or ""))
                    lines += [
                        "- {}: {}".format(t["name"], t.get("summary") or "") for t in g["tools"]
                    ]
        elif not hits:
            lines.append(
                f"No tools match {query!r}. Try other words, or an empty query to list every group."
            )
        else:
            for _, s, g, t in hits:
                lines.append(
                    "- {}/{} [{}]: {}".format(s, t["name"], g["name"], t.get("summary") or "")
                )
            lines.append("")
            for _, s, _g, t in hits[: self.schema_hits]:
                full = self.cat.tool(s, t["name"]) or {}
                lines.append("### {}/{}".format(s, t["name"]))
                lines.append(full.get("description") or "")
                lines.append(
                    "inputSchema: "
                    + json.dumps(full.get("inputSchema") or {}, separators=(",", ":"))
                )
                lines.append("")
            lines.append(
                "Call with toolbox_call(server, tool, args). Search the exact tool name to get a schema not shown."
            )
        lines += notes
        return {"content": [{"type": "text", "text": "\n".join(lines).strip()}], "is_error": False}

    def find_server(self, tool, server):
        if server:
            return server
        owners = [s for s in self.servers if self.cat.tool(s, tool)]
        return owners[0] if len(owners) == 1 else None

    def do_call(self, ctx, server, tool, args):
        if isinstance(args, str):
            try:
                args = json.loads(args) if args.strip() else {}
            except ValueError as e:
                return _err(f"args is not valid JSON: {e}")
        if args is None:
            args = {}
        if not isinstance(args, dict):
            return _err("args must be a JSON object")
        if (server and "/" in (tool or "") and not self.cat.tool(server, tool)) or (
            not server and "/" in (tool or "")
        ):
            server, tool = tool.split("/", 1)
        server = self.find_server(tool, server)
        if not server:
            return _err("which server? pass server; available: {}".format(", ".join(self.servers)))
        if server not in self.servers:
            return _err(
                "unknown server {!r}; available: {}".format(server, ", ".join(self.servers))
            )
        # Validate against the live schema: refresh once per session.
        if server not in self._refreshed or not self.cat.tool(server, tool):
            try:
                self.ensure(ctx, server, force=True)
            except Exception as e:
                return _err(f"{server} is unavailable: {e}")
        spec = self.cat.tool(server, tool)
        if spec is None:
            names = [t["name"] for t in (self.cat.get(server) or {}).get("tools") or []]
            close = difflib.get_close_matches(tool or "", names, n=3, cutoff=0.4)
            return _err(
                "no tool {!r} on {}.{} Use toolbox_search to find tools.".format(
                    tool, server, (" Did you mean: {}?".format(", ".join(close))) if close else ""
                )
            )
        schema = spec.get("inputSchema") or {"type": "object"}
        problems = validate(args, schema)
        if problems:
            return _err(
                "invalid args for {}/{} — nothing was called:\n- {}\ninputSchema: {}".format(
                    server,
                    tool,
                    "\n- ".join(problems[:10]),
                    json.dumps(schema, separators=(",", ":")),
                )
            )
        res = ctx.call_tool(spec.get("full") or tool, args, timeout=self.timeout)
        return {
            "content": res.get("content") or [{"type": "text", "text": "(no output)"}],
            "is_error": bool(res.get("is_error")),
        }


def _summariser(ctx, settings):
    def ask(prompt):
        return ctx.side_query(
            prompt,
            model=settings.get("summaryModel") or None,
            provider=settings.get("summaryProvider") or None,
            effort="low",
            messages=[],
            timeout=300,
        )

    return ask


def register(lazy):
    """Register the facade and the hot tools; called once at import."""
    if not lazy.servers:
        return
    timeout = lazy.timeout + 30
    desc_servers = lazy.describe_servers()

    @fir_ext.tool(
        name="toolbox_search",
        description=(
            f"Find tools on deferred MCP servers (not loaded as tools): {desc_servers}. "
            "Returns matching tools with one-line summaries and the full input schema "
            "of the best hits. Empty query lists every group. Then use toolbox_call."
        ),
        parameters={
            "type": "object",
            "properties": {
                "query": {
                    "type": "string",
                    "description": "Words describing the action, e.g. 'complete task'.",
                },
                "server": {"type": "string", "description": "Limit to one server."},
            },
        },
        timeout=-1,
    )
    def toolbox_search(params, ctx):
        return lazy.do_search(
            ctx, params.get("query") or "", params.get("server"), _summariser(ctx, lazy.settings)
        )

    @fir_ext.tool(
        name="toolbox_call",
        description=(
            "Call a tool found with toolbox_search. args are checked against the tool's "
            "input schema before the call; errors list what to fix."
        ),
        parameters={
            "type": "object",
            "properties": {
                "server": {"type": "string", "description": "MCP server name."},
                "tool": {"type": "string", "description": "Exact tool name."},
                "args": {
                    "type": "object",
                    "description": "Arguments matching the tool's inputSchema.",
                },
            },
            "required": ["tool"],
        },
        timeout=timeout,
    )
    def toolbox_call(params, ctx):
        return lazy.do_call(ctx, params.get("server"), params.get("tool"), params.get("args"))

    for hot in lazy.settings["hot"]:
        server, name = hot.split("/", 1)
        spec = lazy.cat.tool(server, name) if server in lazy.servers else None
        if spec is None:
            continue

        def handler(params, ctx, _s=server, _n=name):
            return lazy.do_call(ctx, _s, _n, params)

        fir_ext.tool(
            name=tool_name(server, name),
            description=spec.get("description") or name,
            parameters=spec.get("inputSchema") or {"type": "object", "properties": {}},
            timeout=timeout,
        )(handler)

    @fir_ext.command("toolbox", "mcp_lazy: show deferred servers, catalogue state and problems")
    def cmd_toolbox(args, ctx):
        lines = []
        for s in lazy.servers:
            entry = lazy.cat.get(s) or {}
            lines.append(
                f"{s}: {len(entry.get('tools') or [])} tools, "
                + ("summarised" if entry.get("summarised") else "not summarised")
            )
        lines += ["! {}: {}".format(*kv) for kv in sorted(lazy.problems.items())]
        return {"message": "\n".join(lines) or "no servers configured"}


_LAZY = None


def setup(cwd, dirs, env=None):
    """Build and register everything from fir's init params."""
    # Only some modes send config_dirs; fall back to fir's own layout.
    if not dirs:
        dirs = ([os.path.join(cwd, ".fir")] if cwd else []) + [global_dir(env)]
    gdir = dirs[-1]
    servers = deferred_servers(load_mcp_servers(gdir, cwd))
    if not servers:
        return None
    lazy = Lazy(load_settings(dirs, env), servers, gdir)
    register(lazy)
    return lazy


class _BeforeInit(list):
    """Run ``fn`` once, when fir_ext builds the init reply.

    Tools must be known in the init reply, but the project cwd and config
    dirs only arrive in the init request; the process cwd is not the project
    under the shared fork server. fir_ext sets ``cwd``/``config_dirs`` and
    then reads ``list(_tools)``, so iterating this list is the first moment
    both are known. pkg/resources/testdata/mcp_lazy_test.py drives the real
    handshake to catch an SDK change that breaks this.
    """

    def __init__(self, items, fn):
        super().__init__(items)
        self._fn = fn

    def __iter__(self):
        fn, self._fn = self._fn, None
        if fn:
            fn()
        return super().__iter__()


def _init():
    global _LAZY
    try:
        _LAZY = setup(fir_ext.cwd, list(fir_ext.config_dirs))
    except Exception as e:
        sys.stderr.write(f"mcp_lazy disabled: {e}\n")


# Events are subscribed when run() starts, before init, so this handler is
# registered unconditionally and does nothing when no server is configured.
@fir_ext.on("session_start")
def on_session_start(params, ctx):
    lazy = _LAZY
    if lazy is None:
        return
    # Refresh tool lists in the background so the next session's hot tools
    # and summaries are current. Never blocks startup.
    threading.Thread(
        target=lazy.refresh_all, args=(ctx, _summariser(ctx, lazy.settings)), daemon=True
    ).start()


if __name__ == "__main__":
    fir_ext._tools = _BeforeInit(fir_ext._tools, _init)
    fir_ext.run(name="mcp_lazy")
