#!/usr/bin/env python3
"""Tests for the multihost port allocator."""

from __future__ import annotations

import random
import socket
import subprocess
import sys
import unittest
import unittest.mock
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

import free_ports  # noqa: E402


def non_loopback_ip() -> str | None:
    try:
        ip = socket.gethostbyname(socket.gethostname())
    except OSError:
        return None
    return None if ip.startswith("127.") else ip


class EphemeralRangeTest(unittest.TestCase):
    def test_allocation_stays_below_the_kernel_ephemeral_range(self) -> None:
        low = free_ports.ephemeral_low()
        base = free_ports.allocate_block(hosts=4, step=10, extra=3)
        self.assertLess(base + 3 * 10 + 2, low,
                        f"block starting at {base} reaches into {low}+")

    def test_a_low_ephemeral_boundary_shrinks_the_search_space(self) -> None:
        with unittest.mock.patch.object(free_ports, "ephemeral_low", return_value=20100):
            with unittest.mock.patch.object(free_ports, "block_free", return_value=True):
                for seed in range(20):
                    base = free_ports.allocate_block(
                        hosts=4, step=10, extra=3, low=20000, high=32000,
                        rng=random.Random(seed),
                    )
                    self.assertLess(
                        base + 3 * 10 + 2, 20100,
                        f"seed {seed}: block starting at {base} reaches into 20100+",
                    )

    def test_the_block_tail_is_never_offered_as_a_base(self) -> None:
        offered: list[int] = []

        def record(base: int, hosts: int, step: int, extra: int) -> bool:
            offered.append(base)
            return True

        with unittest.mock.patch.object(free_ports, "ephemeral_low", return_value=20100):
            with unittest.mock.patch.object(free_ports, "block_free", side_effect=record):
                free_ports.allocate_block(hosts=4, step=10, extra=3, low=20000, high=32000)
        self.assertNotIn(20070, offered)
        for base in offered:
            self.assertLess(base + 3 * 10 + 2, 20100)

    def test_a_range_that_fits_only_without_the_tail_is_rejected(self) -> None:
        with unittest.mock.patch.object(free_ports, "ephemeral_low", return_value=20032):
            with self.assertRaises(ValueError):
                free_ports.allocate_block(hosts=4, step=10, extra=3, low=20000, high=32000)

    def test_a_boundary_below_the_block_size_is_rejected(self) -> None:
        with unittest.mock.patch.object(free_ports, "ephemeral_low", return_value=20020):
            with self.assertRaises(ValueError):
                free_ports.allocate_block(hosts=4, step=10, extra=3, low=20000, high=32000)

    def test_boundary_from_the_sysctl_is_used_when_present(self) -> None:
        text = Path("/proc/sys/net/ipv4/ip_local_port_range").read_text()
        if text.split()[0]:
            self.assertEqual(free_ports.ephemeral_low(), int(text.split()[0]))


class WildcardProbeTest(unittest.TestCase):
    def test_wildcard_free_sees_a_bound_socket(self) -> None:
        s = socket.socket()
        s.bind(("0.0.0.0", 0))
        port = s.getsockname()[1]
        try:
            self.assertFalse(free_ports.wildcard_free(port))
        finally:
            s.close()
        self.assertTrue(free_ports.wildcard_free(port))

    def test_loopback_probe_would_have_missed_this_socket(self) -> None:
        """The regression: a socket held on another local address blocks the
        wildcard bind while a loopback probe reports the port free."""
        ip = non_loopback_ip()
        if ip is None:
            self.skipTest("no non-loopback address on this host")
        srv = socket.socket()
        srv.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
        srv.bind((ip, 0))
        srv.listen(1)
        port = srv.getsockname()[1]
        client = socket.socket()
        try:
            client.connect((ip, port))
            loopback = socket.socket()
            try:
                loopback.bind(("127.0.0.1", port))
                loopback_free = True
            except OSError:
                loopback_free = False
            finally:
                loopback.close()
            self.assertTrue(loopback_free, "expected the loopback probe to miss the socket")
            self.assertFalse(free_ports.wildcard_free(port))
        finally:
            client.close()
            srv.close()


class BlockTest(unittest.TestCase):
    def test_block_free_rejects_a_taken_port(self) -> None:
        base = free_ports.allocate_block(hosts=1, step=10, extra=3)
        self.assertTrue(free_ports.block_free(base, 1))
        s = socket.socket()
        s.bind(("0.0.0.0", base + 2))
        try:
            self.assertFalse(free_ports.block_free(base, 1))
        finally:
            s.close()

    def test_allocate_block_returns_a_bindable_block(self) -> None:
        base = free_ports.allocate_block(hosts=4, step=10, extra=3, rng=random.Random(7))
        for i in range(4):
            for off in range(3):
                self.assertTrue(free_ports.wildcard_free(base + i * 10 + off),
                                f"port {base + i * 10 + off} not free")

    def test_allocate_block_stays_below_the_ephemeral_range(self) -> None:
        base = free_ports.allocate_block(hosts=4, step=10, extra=3, rng=random.Random(11))
        self.assertLess(base, 32768)
        self.assertGreaterEqual(base, free_ports.DEFAULT_LOW)

    def test_allocate_block_rejects_an_impossible_range(self) -> None:
        with self.assertRaises(ValueError):
            free_ports.allocate_block(hosts=4, step=10, extra=3, low=20000, high=20030)


class CLITest(unittest.TestCase):
    def test_cli_prints_a_usable_base(self) -> None:
        out = subprocess.run(
            [sys.executable, str(Path(__file__).resolve().parent / "free_ports.py"),
             "--hosts", "2", "--step", "10", "--extra", "3"],
            check=True, capture_output=True, text=True,
        ).stdout.strip()
        base = int(out)
        self.assertTrue(free_ports.block_free(base, 2))


if __name__ == "__main__":
    unittest.main(verbosity=2)
