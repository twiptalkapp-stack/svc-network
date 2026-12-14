#!/usr/bin/env python3
"""Focused tests for c3_sync timeout diagnostics. No CometBFT required."""

import importlib.util
import socket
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
        sock = self.hold(first + 7)
        try:
            second = run_devnet.choose_base_port(5)
        finally:
            sock.close()
        self.assertNotEqual(first, second)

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





class ReproducibilityDiagnosticsTests(unittest.TestCase):
    """A rebuild mismatch must be attributable without a rerun."""

    def setUp(self):
        self.tmp = Path(tempfile.mkdtemp())
        self.addCleanup(lambda: __import__("shutil").rmtree(self.tmp, ignore_errors=True))
        self.workdir = self.tmp / "work"
        (self.workdir / "build").mkdir(parents=True)
        self.svc = self.workdir / "build" / "svc-node"
        self.svc.write_bytes(b"first")

    def test_diagnostics_carry_hashes_env_and_build_info(self):
        report = run_devnet.reproducibility_diagnostics(
            self.svc, self.svc, self.svc, "aaa", "bbb", "aaa")
        self.assertEqual(report["first_sha256"], "aaa")
        self.assertEqual(report["rebuild_sha256"], "bbb")
        self.assertTrue(report["first_matches_second"])
        self.assertFalse(report["rebuild_matches_second"])
        self.assertIn("CGO_ENABLED", report["env"])
        self.assertIn("go_version", report)
        self.assertTrue(report["first_build_info"])

    def test_mismatch_writes_report_and_names_all_three_builds(self):
        hashes = iter(["111", "222", "333"])

        def fake_sha(path):
            return next(hashes)

        original_run, original_sha = run_devnet.run, run_devnet.sha256_file
        run_devnet.run = lambda *a, **k: subprocess.CompletedProcess(a, 0, stdout="go version go1.99\n", stderr="")
        run_devnet.sha256_file = fake_sha
        try:
            with self.assertRaises(run_devnet.CheckFailed) as ctx:
                run_devnet.c12_reproducible({"workdir": self.workdir, "svc": self.svc})
        finally:
            run_devnet.run, run_devnet.sha256_file = original_run, original_sha

        message = str(ctx.exception)
        self.assertIn("first=111", message)
        self.assertIn("rebuild=222", message)
        self.assertIn("second_rebuild=333", message)
        self.assertIn("matches neither", message)
        report = self.workdir / "build" / "c12-reproducibility.json"
        self.assertTrue(report.is_file(), "diagnostics report must be written")
        import json as _json
        data = _json.loads(report.read_text())
        self.assertEqual(data["second_rebuild_sha256"], "333")
        self.assertIn("diagnostics:", message)


class InstallRetryTests(unittest.TestCase):
    """The cometbft install fetches over the network; one proxy error must not abort a run."""

    def test_a_transient_failure_is_retried_until_it_succeeds(self):
        with tempfile.TemporaryDirectory() as tmp:
            counter = Path(tmp) / "attempts"
            script = Path(tmp) / "flaky.sh"
            script.write_text(
                "#!/bin/sh\n"
                f"n=$(cat {counter} 2>/dev/null || echo 0)\n"
                f"echo $((n + 1)) > {counter}\n"
                "if [ \"$n\" -lt 2 ]; then echo 'stream error: INTERNAL_ERROR' >&2; exit 1; fi\n"
                "echo installed\n"
            )
            script.chmod(0o755)
            proc = run_devnet.run_retry(["sh", str(script)], attempts=4, delay=0.01)
            self.assertEqual(proc.returncode, 0)
            self.assertEqual(proc.stdout.strip(), "installed")
            self.assertEqual(counter.read_text().strip(), "3")

    def test_a_persistent_failure_reports_every_attempt(self):
        with tempfile.TemporaryDirectory() as tmp:
            counter = Path(tmp) / "attempts"
            script = Path(tmp) / "broken.sh"
            script.write_text(
                "#!/bin/sh\n"
                f"n=$(cat {counter} 2>/dev/null || echo 0)\n"
                f"echo $((n + 1)) > {counter}\n"
                "echo 'stream error: INTERNAL_ERROR' >&2\n"
                "exit 1\n"
            )
            script.chmod(0o755)
            with self.assertRaises(run_devnet.CheckFailed) as ctx:
                run_devnet.run_retry(["sh", str(script)], attempts=3, delay=0.01)
            message = str(ctx.exception)
            self.assertIn("after 3 attempts", message)
            self.assertIn("stream error: INTERNAL_ERROR", message)
            self.assertEqual(counter.read_text().strip(), "3")

    def test_a_successful_command_runs_once(self):
        with tempfile.TemporaryDirectory() as tmp:
            counter = Path(tmp) / "attempts"
            script = Path(tmp) / "fine.sh"
            script.write_text(
                "#!/bin/sh\n"
                f"n=$(cat {counter} 2>/dev/null || echo 0)\n"
                f"echo $((n + 1)) > {counter}\n"
                "exit 0\n"
            )
            script.chmod(0o755)
            run_devnet.run_retry(["sh", str(script)], attempts=4, delay=0.01)
            self.assertEqual(counter.read_text().strip(), "1")


if __name__ == "__main__":
    unittest.main()
