#!/usr/bin/env python3
"""Pick node ports that the node can actually bind.

A probe that binds 127.0.0.1 reports a port free when another socket holds it
on a different local address. A GitHub runner, for example, keeps outbound
connections whose local address is the runner's private IP; the node then binds
the wildcard address and fails with "address already in use" while the loopback
probe said the port was free.

This module probes the wildcard address, which is what a node binds, and keeps
the block below the ephemeral range so an outbound connection cannot take a
port between allocation and use.

Usage:
  python3 scripts/multihost/free_ports.py --hosts 4 --step 10 --extra 3
"""

from __future__ import annotations

import argparse
import random
import socket
from pathlib import Path

DEFAULT_LOW = 20000
DEFAULT_HIGH = 32000
DEFAULT_STEP = 10
DEFAULT_EXTRA = 3


def ephemeral_low(default: int = DEFAULT_HIGH) -> int:
    """Return the first port the kernel hands to an outbound connection.

    Below that boundary a port cannot be taken between allocation and use. The
    sysctl is the authority; the constant is the fallback for a host that does
    not expose it.
    """
    try:
        text = Path("/proc/sys/net/ipv4/ip_local_port_range").read_text()
        return int(text.split()[0])
    except (OSError, ValueError, IndexError):
        return default


def wildcard_free(port: int, host: str = "0.0.0.0") -> bool:
    """Report whether a wildcard bind on the port succeeds right now."""
    if not 0 < port < 65536:
        return False
    s = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    try:
        s.bind((host, port))
        return True
    except OSError:
        return False
    finally:
        s.close()


def block_free(base: int, hosts: int, step: int = DEFAULT_STEP, extra: int = DEFAULT_EXTRA) -> bool:
    """Report whether every port the hosts need, starting at base, is free."""
    for i in range(hosts):
        for off in range(extra):
            if not wildcard_free(base + i * step + off):
                return False
    return True


def allocate_block(
    hosts: int = 4,
    step: int = DEFAULT_STEP,
    extra: int = DEFAULT_EXTRA,
    low: int = DEFAULT_LOW,
    high: int = DEFAULT_HIGH,
    rng: random.Random | None = None,
) -> int:
    """Return a base port whose whole block is free on the wildcard address."""
    if hosts < 1 or step < extra or extra < 1:
        raise ValueError("need hosts>=1, step>=extra, extra>=1")
    high = min(high, ephemeral_low(high))
    # The last host's block runs `extra - 1` ports past its own base port, so the
    # highest base has to leave that tail below the boundary as well. Bounding
    # only the last base port let the block cross into the ephemeral range and a
    # port could be taken between allocation and use.
    span = (hosts - 1) * step + (extra - 1)
    last_base = high - 1 - span
    if last_base < low:
        raise ValueError("range too small for the requested block")
    rng = rng or random.Random()
    candidates = list(range(low, last_base + 1, step))
    rng.shuffle(candidates)
    for base in candidates:
        if block_free(base, hosts, step, extra):
            return base
    raise RuntimeError(f"no free block of {hosts} hosts in {low}-{high}")


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--hosts", type=int, default=4)
    ap.add_argument("--step", type=int, default=DEFAULT_STEP)
    ap.add_argument("--extra", type=int, default=DEFAULT_EXTRA)
    ap.add_argument("--low", type=int, default=DEFAULT_LOW)
    ap.add_argument("--high", type=int, default=DEFAULT_HIGH)
    args = ap.parse_args()
    print(allocate_block(args.hosts, args.step, args.extra, args.low, args.high))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
