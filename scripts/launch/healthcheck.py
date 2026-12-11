#!/usr/bin/env python3
"""Local SVC node health check for operators and simple monitors.

It talks only to a local RPC endpoint. It does not use OpenHands, a cloud
service or a central dashboard.
"""
from __future__ import annotations

import argparse
import json
import sys
import time
import urllib.request


def get(url: str, timeout: float) -> dict:
    with urllib.request.urlopen(url, timeout=timeout) as r:
        return json.load(r)


def main() -> int:
    p = argparse.ArgumentParser()
    p.add_argument("--rpc", default="http://127.0.0.1:36057")
    p.add_argument("--interval", type=float, default=5.0)
    p.add_argument("--max-stall-seconds", type=float, default=60.0)
    p.add_argument("--min-peers", type=int, default=1)
    p.add_argument("--timeout", type=float, default=5.0)
    args = p.parse_args()
    rpc = args.rpc.rstrip("/")
    first = get(rpc + "/status", args.timeout)
    h1 = int(first["result"]["sync_info"]["latest_block_height"])
    t1 = time.time()
    time.sleep(args.interval)
    second = get(rpc + "/status", args.timeout)
    h2 = int(second["result"]["sync_info"]["latest_block_height"])
    peers = get(rpc + "/net_info", args.timeout)["result"]["peers"]
    node = second["result"]["node_info"]
    observed = time.time() - t1
    stalled = h2 <= h1 and observed >= args.max_stall_seconds
    healthy = (not stalled) and len(peers) >= args.min_peers
    out = {
        "ok": healthy,
        "rpc": rpc,
        "moniker": node.get("moniker", ""),
        "network": node.get("network", ""),
        "height": h2,
        "height_delta": h2 - h1,
        "peers": len(peers),
        "stalled": stalled,
        "observed_seconds": round(observed, 3),
    }
    print(json.dumps(out, indent=2))
    return 0 if healthy else 1


if __name__ == "__main__":
    sys.exit(main())
