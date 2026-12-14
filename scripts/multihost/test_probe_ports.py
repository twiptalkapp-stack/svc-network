#!/usr/bin/env python3
"""Probe behaviour tests for the multihost harness. No SSH, no node start."""

from __future__ import annotations

import socket
import subprocess
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from test_inventory import load_harness  # noqa: E402


def non_loopback_ip() -> str | None:
    try:
        ip = socket.gethostbyname(socket.gethostname())
    except OSError:
        return None
    return None if ip.startswith("127.") else ip


def run_probe(ports: dict[str, int]) -> dict[str, str]:
    mod = load_harness()
    script = mod.probe_script("/tmp/svc-probe-home", "/tmp/svc-probe-bin", ports)
    res = subprocess.run(["bash", "-c", script], capture_output=True, text=True, timeout=60)
    facts = {}
    for line in res.stdout.splitlines():
        if line.startswith("PROBE "):
            key, _, value = line[len("PROBE "):].partition("=")
            facts[key] = value
    return facts


class PortProbeTest(unittest.TestCase):
    def test_free_port_reports_unused(self) -> None:
        s = socket.socket()
        s.bind(("0.0.0.0", 0))
        port = s.getsockname()[1]
        s.close()
        facts = run_probe({"p2p": port, "rpc": port + 1, "abci": port + 2})
        self.assertEqual(facts.get("probe_ok"), "1")
        self.assertEqual(facts.get("port_used_p2p"), "0")

    def test_listener_reports_used(self) -> None:
        s = socket.socket()
        s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
        s.bind(("0.0.0.0", 0))
        s.listen(1)
        port = s.getsockname()[1]
        try:
            facts = run_probe({"p2p": port, "rpc": port + 1, "abci": port + 2})
            self.assertEqual(facts.get("port_used_p2p"), "1")
        finally:
            s.close()

    def test_bound_socket_on_a_private_address_reports_used(self) -> None:
        """A wildcard bind fails while a listener-only check says free.

        This is the CI failure: an outbound connection's local address holds the
        port, the node binds 0.0.0.0 and exits with "address already in use".
        """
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
            facts = run_probe({"p2p": port, "rpc": port + 1, "abci": port + 2})
            self.assertEqual(facts.get("port_used_p2p"), "1",
                             "probe missed a port that blocks the wildcard bind")
        finally:
            client.close()
            srv.close()


if __name__ == "__main__":
    unittest.main(verbosity=2)
