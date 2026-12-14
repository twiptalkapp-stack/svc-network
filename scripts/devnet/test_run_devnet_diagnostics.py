#!/usr/bin/env python3
"""Focused tests for c3_sync timeout diagnostics. No CometBFT required."""

import importlib.util
import subprocess
import sys
import tempfile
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


def make_node(name: str = "v1", home: Path | None = None) -> "run_devnet.Node":
    return run_devnet.Node(
        name=name, home=home or Path("/nonexistent"), rpc_port=1, p2p_port=2,
        abci_port=3, validator=True,
    )


class NodeFailClosedTests(unittest.TestCase):
    """A stopped or dead node must say so, not raise AttributeError."""

    def test_never_started_node_names_itself(self):
        node = make_node("orch-node1")
        with self.assertRaises(run_devnet.CheckFailed) as ctx:
            node.running_pid()
        self.assertIn("orch-node1", str(ctx.exception))
        self.assertIn("not running", str(ctx.exception))

    def test_exited_node_reports_status_and_log_path(self):
        node = make_node("v2")
        node.log_path = Path("/tmp/v2.log")
        node.proc = subprocess.Popen(["/bin/sh", "-c", "exit 3"])
        node.proc.wait()
        with self.assertRaises(run_devnet.CheckFailed) as ctx:
            node.running_pid()
        message = str(ctx.exception)
        self.assertIn("v2", message)
        self.assertIn("status 3", message)
        self.assertIn("/tmp/v2.log", message)

    def test_running_node_returns_its_pid(self):
        node = make_node("v3")
        node.proc = subprocess.Popen(["/bin/sleep", "5"])
        try:
            self.assertEqual(node.running_pid(), node.proc.pid)
        finally:
            node.proc.kill()
            node.proc.wait()

    def test_isolate_on_a_stopped_node_fails_closed(self):
        node = make_node("v4")
        with self.assertRaises(run_devnet.CheckFailed):
            node.isolate("signal")
        with self.assertRaises(run_devnet.CheckFailed):
            node.restore("signal")

    def test_missing_committed_state_is_a_check_failure(self):
        with tempfile.TemporaryDirectory() as tmp:
            node = make_node("v5", Path(tmp))
            with self.assertRaises(run_devnet.CheckFailed) as ctx:
                node.committed_height()
            self.assertIn("v5", str(ctx.exception))
            self.assertIn("committed state is missing", str(ctx.exception))

    def test_committed_state_without_height_is_a_check_failure(self):
        with tempfile.TemporaryDirectory() as tmp:
            (Path(tmp) / "data").mkdir()
            (Path(tmp) / "data" / "svc-app-state.json").write_text('{"height": "x"}')
            node = make_node("v6", Path(tmp))
            with self.assertRaises(run_devnet.CheckFailed) as ctx:
                node.committed_height()
            self.assertIn("no integer height", str(ctx.exception))

    def test_committed_state_that_is_not_json_is_a_check_failure(self):
        with tempfile.TemporaryDirectory() as tmp:
            (Path(tmp) / "data").mkdir()
            (Path(tmp) / "data" / "svc-app-state.json").write_text("{")
            node = make_node("v7", Path(tmp))
            with self.assertRaises(run_devnet.CheckFailed) as ctx:
                node.committed_height()
            self.assertIn("is not JSON", str(ctx.exception))


if __name__ == "__main__":
    unittest.main()
