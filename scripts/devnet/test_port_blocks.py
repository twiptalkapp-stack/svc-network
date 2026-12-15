#!/usr/bin/env python3
"""Port block locking tests: a skipped block must stay usable by other runs."""

import importlib.util
import socket
import subprocess
import sys
import unittest
from pathlib import Path

HERE = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location("run_devnet", HERE / "run_devnet.py")
run_devnet = importlib.util.module_from_spec(spec)
sys.modules["run_devnet"] = run_devnet
spec.loader.exec_module(run_devnet)


class PortLockReleaseTests(unittest.TestCase):
    """A block that fails the bind probe must give its lock back.

    Keeping it would reserve a block the run never uses and starve every other
    run on the host until this process exits.
    """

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

    def another_process_can_lock(self, base):
        """Ask a separate process for the block lock; True means it got it."""
        lock = run_devnet._lock_dir() / f"{base}.lock"
        code = (
            "import fcntl, os, sys\n"
            f"fd = os.open({str(lock)!r}, os.O_CREAT | os.O_RDWR, 0o600)\n"
            "try:\n"
            "    fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)\n"
            "except OSError:\n"
            "    sys.exit(1)\n"
            "sys.exit(0)\n"
        )
        proc = subprocess.run([sys.executable, "-c", code], capture_output=True, text=True, timeout=60)
        return proc.returncode == 0

    def test_an_occupied_block_is_not_locked_by_the_skipping_run(self):
        sock = self.hold(run_devnet.BASE_PORT + 7)
        try:
            chosen = run_devnet.choose_base_port(1)
        finally:
            sock.close()
        self.assertNotEqual(chosen, run_devnet.BASE_PORT)
        self.assertNotIn(run_devnet.BASE_PORT, run_devnet._PORT_LOCKS)
        self.assertIn(chosen, run_devnet._PORT_LOCKS)
        self.assertTrue(self.another_process_can_lock(run_devnet.BASE_PORT),
                        "the skipped block must stay lockable by other runs")

    def test_a_pinned_occupied_block_gives_its_lock_back(self):
        sock = self.hold(run_devnet.BASE_PORT + 16)
        try:
            with self.assertRaises(run_devnet.CheckFailed):
                run_devnet.choose_base_port(2, run_devnet.BASE_PORT)
        finally:
            sock.close()
        self.assertNotIn(run_devnet.BASE_PORT, run_devnet._PORT_LOCKS)
        self.assertTrue(self.another_process_can_lock(run_devnet.BASE_PORT))

    def test_release_blocks_drops_every_held_block(self):
        base = run_devnet.choose_base_port(1)
        self.assertIn(base, run_devnet._PORT_LOCKS)
        run_devnet.release_blocks()
        self.assertEqual(dict(run_devnet._PORT_LOCKS), {})
        self.assertTrue(self.another_process_can_lock(base))


if __name__ == "__main__":
    unittest.main()
