#!/usr/bin/env python3
"""Focused tests for c3_sync timeout diagnostics. No CometBFT required."""

import importlib.util
import sys
import unittest
from pathlib import Path

HERE = Path(__file__).resolve().parent
SCRIPT = HERE / "run_devnet.py"

spec = importlib.util.spec_from_file_location("run_devnet", SCRIPT)
run_devnet = importlib.util.module_from_spec(spec)
sys.modules["run_devnet"] = run_devnet
spec.loader.exec_module(run_devnet)


class FakeNode:
    def __init__(self, name, height=None, error=None):
        self.name = name
        self._height = height
        self._error = error

    def height(self, timeout=15.0):
        if self._error is not None:
            raise RuntimeError(self._error)
        return self._height


class TimeoutDiagnosticsTests(unittest.TestCase):
    def test_timeout_includes_baseline_latest_and_last_error(self):
        nodes = [FakeNode("v0", 8), FakeNode("v1", 8)]
        baseline = {"v0": 8, "v1": 8}

        def never_advances():
            raise RuntimeError("rpc unavailable")

        with self.assertRaises(run_devnet.CheckFailed) as ctx:
            run_devnet.wait_until(
                never_advances, 0.05, f"all nodes to advance beyond {baseline}",
                interval=0.01,
                diagnostics=lambda: run_devnet.height_progress_diagnostics(nodes, baseline),
            )
        message = str(ctx.exception)
        self.assertIn(f"baseline heights {baseline}", message)
        self.assertIn("latest heights", message)
        self.assertIn("'v0': 8", message)
        self.assertIn("last error: rpc unavailable", message)

    def test_diagnostics_survive_unreachable_node(self):
        nodes = [FakeNode("v0", 9), FakeNode("v1", error="connection refused")]
        baseline = {"v0": 8, "v1": 8}

        text = run_devnet.height_progress_diagnostics(nodes, baseline)

        self.assertIn(f"baseline heights {baseline}", text)
        self.assertIn("'v0': 9", text)
        self.assertIn("'v1': None", text)
        self.assertIn("connection refused", text)

    def test_failing_diagnostics_do_not_mask_timeout(self):
        def never_advances():
            return False

        def broken_diagnostics():
            raise RuntimeError("diag boom")

        with self.assertRaises(run_devnet.CheckFailed) as ctx:
            run_devnet.wait_until(
                never_advances, 0.05, "desc", interval=0.01,
                diagnostics=broken_diagnostics,
            )
        message = str(ctx.exception)
        self.assertIn("timeout after", message)
        self.assertIn("diagnostics failed: diag boom", message)


if __name__ == "__main__":
    unittest.main()
