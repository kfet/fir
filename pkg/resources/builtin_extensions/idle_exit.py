#!/usr/bin/env python3
# ---
# name: idle_exit
# description: Exit fir after it has been idle for $FIR_IDLE_EXIT (opt-in, for spawned agents)
# builtin: true
# keep_alive: true
# ---
"""Make a spawned agent exit by itself once it has nothing to do.

Opt-in: does nothing unless FIR_IDLE_EXIT is set to a duration such as
"6h", "90m" or "45s". The wt skill sets it for the agents it spawns, so a
finished agent does not sit idle forever. A human's own fir session never
sets it and never exits this way.

Idle means: no turn is running. The clock starts when fir starts and
restarts when a turn ends; every `fir send` turn keeps the agent alive.
A prompt scheduled for later does not: set the limit longer than any
schedule the agent must still serve.
When the limit passes, the extension sends SIGTERM to fir, which flushes
the transcript and shuts down cleanly. fir's pid comes from FIR_HOST_PID:
extensions may be forked from a shared fork server, so the parent pid is
not fir. Without FIR_HOST_PID the extension does nothing.
"""

import os
import re
import signal
import threading
import time

import fir_ext

_UNITS = {"s": 1, "m": 60, "h": 3600, "d": 86400}


def parse_duration(text):
    """Return seconds for "90m", "1h30m", "45s", "2d"; None if invalid or <= 0."""
    text = (text or "").strip()
    parts = re.findall(r"(\d+(?:\.\d+)?)([smhd])", text)
    if not parts or "".join(n + u for n, u in parts) != text:
        return None
    total = sum(float(n) * _UNITS[u] for n, u in parts)
    return total if total > 0 else None


class IdleExit:
    def __init__(self, limit, target_pid, kill=os.kill, clock=time.monotonic):
        self.limit = limit
        self._kill = kill
        self._pid = target_pid
        self._clock = clock
        self._lock = threading.Lock()
        self._busy = False
        self._since = clock()
        self.fired = False

    def turn_started(self):
        with self._lock:
            self._busy = True

    def turn_ended(self):
        with self._lock:
            self._busy = False
            self._since = self._clock()

    def check(self):
        """Signal fir if the limit has passed. Returns True once fired."""
        with self._lock:
            if self.fired or self._busy or self._clock() - self._since < self.limit:
                return self.fired
            self.fired = True
        self._kill(self._pid, signal.SIGTERM)
        return True

    def loop(self, period):
        while not self.check():
            time.sleep(period)


def host_pid(env=os.environ):
    """fir's pid from FIR_HOST_PID, or None if absent or invalid."""
    try:
        pid = int(env.get("FIR_HOST_PID", ""))
    except ValueError:
        return None
    return pid if pid > 1 else None


_limit = parse_duration(os.environ.get("FIR_IDLE_EXIT", ""))
_pid = host_pid()

if _limit and _pid:
    _idle = IdleExit(_limit, _pid)

    @fir_ext.on("agent_start")
    def on_agent_start(params, ctx):
        _idle.turn_started()

    @fir_ext.on("agent_end")
    def on_agent_end(params, ctx):
        _idle.turn_ended()

    threading.Thread(target=_idle.loop, args=(min(30.0, _limit / 4),), daemon=True).start()

fir_ext.run(name="idle_exit")
