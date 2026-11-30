#!/usr/bin/env python3
"""Tests for the idle_exit builtin extension."""

import os
import signal
import sys
import unittest
from unittest import mock

_here = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(_here, "..", "builtin_extensions"))
sys.path.insert(0, os.path.join(_here, "..", "..", "extension", "sdk", "python"))

import fir_ext

os.environ.pop("FIR_IDLE_EXIT", None)
with mock.patch.object(fir_ext, "run"):
    import idle_exit


class Clock:
    def __init__(self):
        self.t = 0.0

    def __call__(self):
        return self.t


class ParseDurationTest(unittest.TestCase):
    def test_valid(self):
        self.assertEqual(idle_exit.parse_duration("45s"), 45)
        self.assertEqual(idle_exit.parse_duration("1h30m"), 5400)
        self.assertEqual(idle_exit.parse_duration("2d"), 172800)
        self.assertEqual(idle_exit.parse_duration(" 6h "), 21600)

    def test_invalid(self):
        for bad in ("", None, "6", "0s", "h", "6x", "6h junk", "-1h"):
            self.assertIsNone(idle_exit.parse_duration(bad), bad)


class IdleExitTest(unittest.TestCase):
    def setUp(self):
        self.clock = Clock()
        self.kill = mock.Mock()
        self.idle = idle_exit.IdleExit(60, 4242, kill=self.kill, clock=self.clock)

    def test_fires_once_after_limit(self):
        self.clock.t = 59
        self.assertFalse(self.idle.check())
        self.clock.t = 60
        self.assertTrue(self.idle.check())
        self.assertTrue(self.idle.check())
        self.kill.assert_called_once_with(4242, signal.SIGTERM)

    def test_running_turn_is_never_idle(self):
        self.idle.turn_started()
        self.clock.t = 10_000
        self.assertFalse(self.idle.check())
        self.kill.assert_not_called()

    def test_turn_end_restarts_clock(self):
        self.clock.t = 50
        self.idle.turn_started()
        self.idle.turn_ended()
        self.clock.t = 100
        self.assertFalse(self.idle.check())
        self.clock.t = 110
        self.assertTrue(self.idle.check())

    def test_loop_stops_after_firing(self):
        self.clock.t = 60
        with mock.patch.object(idle_exit.time, "sleep") as sleep:
            self.idle.loop(1)
        sleep.assert_not_called()
        self.kill.assert_called_once()

    def test_host_pid(self):
        self.assertEqual(idle_exit.host_pid({"FIR_HOST_PID": "1234"}), 1234)
        for bad in (
            {},
            {"FIR_HOST_PID": ""},
            {"FIR_HOST_PID": "x"},
            {"FIR_HOST_PID": "1"},
            {"FIR_HOST_PID": "0"},
        ):
            self.assertIsNone(idle_exit.host_pid(bad), bad)


if __name__ == "__main__":
    unittest.main()
