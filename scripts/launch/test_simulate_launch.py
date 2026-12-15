#!/usr/bin/env python3
"""Focused tests for the launch simulation's report emission. No nodes required."""

import importlib.util
import io
import json
import sys
import unittest
from contextlib import redirect_stderr, redirect_stdout
from pathlib import Path

HERE = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location("simulate_launch", HERE / "simulate_launch.py")
simulate_launch = importlib.util.module_from_spec(spec)
sys.modules["simulate_launch"] = simulate_launch
spec.loader.exec_module(simulate_launch)


class EmitTests(unittest.TestCase):
    def emit(self, report):
        out, err = io.StringIO(), io.StringIO()
        with redirect_stdout(out), redirect_stderr(err):
            simulate_launch.emit(report)
        return out.getvalue(), err.getvalue()

    def test_a_passing_report_writes_json_and_no_stderr(self):
        out, err = self.emit({"ok": True, "checks": [{"name": "quorum_finality", "passed": True}]})
        self.assertEqual(json.loads(out)["ok"], True)
        self.assertEqual(err, "")

    def test_a_failing_report_copies_the_reason_to_stderr(self):
        out, err = self.emit({"ok": False, "error": "go build failed: proxy stream error"})
        self.assertEqual(json.loads(out)["error"], "go build failed: proxy stream error")
        self.assertIn("launch simulation failed", err)
        self.assertIn("proxy stream error", err)

    def test_a_failing_report_without_a_message_still_says_something(self):
        out, err = self.emit({"ok": False})
        self.assertEqual(json.loads(out), {"ok": False})
        self.assertIn("unknown error", err)


if __name__ == "__main__":
    unittest.main()
