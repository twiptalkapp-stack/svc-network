#!/usr/bin/env python3
"""Focused tests for c3_sync timeout diagnostics. No CometBFT required."""

import importlib.util
import socket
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


class BasePortSelectionTests(unittest.TestCase):
    """Two devnets on one host must not fight over a fixed port block."""

    def tearDown(self):
        run_devnet.release_blocks()

    def hold(self, port):
        s = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
        s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
        try:
            s.bind(("0.0.0.0", port))
            s.listen(1)
        except OSError:
            s.close()
            self.skipTest(f"port {port} is already in use on this host")
        return s

    def test_block_free_reports_a_held_port(self):
        sock = self.hold(run_devnet.BASE_PORT + 7)
        try:
            self.assertFalse(run_devnet.block_free(run_devnet.BASE_PORT, 1))
        finally:
            sock.close()
        self.assertTrue(run_devnet.block_free(run_devnet.BASE_PORT, 1))

    def test_choose_base_port_skips_an_occupied_block(self):
        sock = self.hold(run_devnet.BASE_PORT + 7)
        try:
            chosen = run_devnet.choose_base_port(1, hold=False)
        finally:
            sock.close()
        self.assertNotEqual(chosen, run_devnet.BASE_PORT)
        self.assertIn(chosen, run_devnet.BASE_PORT_CANDIDATES)

    def test_two_holders_get_different_blocks(self):
        first = run_devnet.choose_base_port(5)
        self.assertNotEqual(first, run_devnet.choose_base_port(5))

    def test_no_block_covers_the_default_node_ports(self):
        for total in range(1, 11):
            base = run_devnet.choose_base_port(total, hold=False)
            ports = {base + i * 10 + off
                     for i in range(total) for off in run_devnet.NODE_PORT_OFFSETS}
            self.assertFalse(ports & set(run_devnet.DEFAULT_NODE_PORTS),
                             f"{total} nodes at base {base} covers a default port")

    def test_pinned_block_in_use_fails_closed(self):
        sock = self.hold(run_devnet.BASE_PORT + 16)
        try:
            with self.assertRaises(run_devnet.CheckFailed):
                run_devnet.choose_base_port(2, run_devnet.BASE_PORT)
        finally:
            sock.close()

    def test_pinned_port_outside_range_fails_closed(self):
        for bad in (80, -1, 64999):
            with self.assertRaises(run_devnet.CheckFailed):
                run_devnet.choose_base_port(4, bad, hold=False)

    def test_block_covers_every_node_port(self):
        sock = self.hold(run_devnet.BASE_PORT + 26)
        try:
            self.assertFalse(run_devnet.block_free(run_devnet.BASE_PORT, 3))
        finally:
            sock.close()

    def test_validator_floor_is_enforced(self):
        import subprocess
        proc = subprocess.run([sys.executable, str(SCRIPT), "--validators", "2"],
                              capture_output=True, text=True, timeout=120)
        self.assertNotEqual(proc.returncode, 0)
        self.assertIn("at least 4", proc.stderr)


if __name__ == "__main__":
    unittest.main()
