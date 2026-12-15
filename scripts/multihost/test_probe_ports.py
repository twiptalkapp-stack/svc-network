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


def listener_count(port: int) -> int:
    """Count LISTEN entries for the port in the kernel socket table."""
    path = Path("/proc/net/tcp")
    if not path.is_file():
        return 0
    want = f":{port:04X}"
    return sum(1 for line in path.read_text().splitlines()[1:]
               if want in line.split()[1] and line.split()[3] == "0A")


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

    def test_outbound_connection_on_a_private_address_reports_used(self) -> None:
        """An outbound connection holds the port; no listener exists on it.

        This is the CI failure: a runner's outbound connection had local address
        <private ip>:48820, the node bound 0.0.0.0:48820 and exited with
        "address already in use", while a listener-only check reported the port
        free. The probe must catch a socket that is not listening.
        """
        ip = non_loopback_ip()
        if ip is None:
            self.skipTest("no non-loopback address on this host")
        # A listener on loopback gives the outbound connection a peer.
        srv = socket.socket()
        srv.bind(("127.0.0.1", 0))
        srv.listen(1)
        target = self._free_wildcard_port()
        client = socket.socket()
        client.bind((ip, target))
        try:
            client.connect(srv.getsockname())
            self.assertEqual(client.getsockname(), (ip, target))
            with self.assertRaises(OSError, msg="the wildcard bind must fail"):
                wildcard = socket.socket()
                try:
                    wildcard.bind(("0.0.0.0", target))
                finally:
                    wildcard.close()
            self.assertEqual(listener_count(target), 0,
                             "the port must have no listener, or the old check would pass")
            facts = run_probe({"p2p": target, "rpc": target + 1, "abci": target + 2})
            self.assertEqual(facts.get("port_used_p2p"), "1",
                             "probe missed a port that blocks the wildcard bind")
        finally:
            client.close()
            srv.close()

    def _free_wildcard_port(self) -> int:
        probe = socket.socket()
        probe.bind(("0.0.0.0", 0))
        port = probe.getsockname()[1]
        probe.close()
        return port


if __name__ == "__main__":
    unittest.main(verbosity=2)
