#!/usr/bin/env python3
"""Dependency-free health monitor and alert rule engine for SVC nodes.

Polls one or more CometBFT RPC endpoints, evaluates operational rules and
emits machine-readable JSON. Optionally writes Prometheus textfile metrics and
runs an operator-supplied alert command. It starts no service and needs no
paid infrastructure.

Rules: reachability, network identity, catching_up, peer count, minimum
height, height progress (watch mode), cross-node height spread, and genesis
identity. It never changes chain state, keys or configuration.

Genesis identity is a canonical SHA-256 of the genesis document as served by
`/genesis`: parsed JSON re-serialised with sorted keys and no whitespace, so a
node that serves a different genesis is detected without trusting the file on
disk. `--genesis-file` pins the expected value; without it, nodes are compared
against each other.

Exit codes: 0 healthy, 1 alert active, 2 usage/error.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import subprocess
import sys
import time
import urllib.request
from dataclasses import dataclass, field
from pathlib import Path

SEVERITY_ORDER = {"ok": 0, "warning": 1, "critical": 2}


def now_utc() -> str:
    return time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())


def rpc(url: str, method: str, params=None, timeout: float = 10.0) -> dict:
    body = json.dumps({"jsonrpc": "2.0", "id": 1, "method": method,
                       "params": params or {}}).encode()
    req = urllib.request.Request(url, data=body, headers={"Content-Type": "application/json"})
    with urllib.request.urlopen(req, timeout=timeout) as resp:
        payload = json.loads(resp.read())
    if payload.get("error"):
        err = payload["error"]
        raise RuntimeError(f"rpc {method}: {err.get('message')} ({err.get('code')})")
    return payload["result"]


def canonical_genesis_sha256(doc) -> str:
    """SHA-256 of the genesis document with sorted keys and no whitespace.

    Floats are rejected: their text form is not stable across encoders, so a
    digest over them would not mean the same thing on both sides.
    """
    def walk(value):
        if isinstance(value, float):
            raise ValueError("genesis document contains a float, which has no stable canonical form")
        if isinstance(value, dict):
            return {k: walk(v) for k, v in value.items()}
        if isinstance(value, list):
            return [walk(v) for v in value]
        return value

    canonical = json.dumps(walk(doc), sort_keys=True, separators=(",", ":"))
    return hashlib.sha256(canonical.encode()).hexdigest()


@dataclass
class Node:
    name: str
    url: str
    expected_validator: str = ""
    state: dict = field(default_factory=dict)


@dataclass
class Alert:
    node: str
    rule: str
    severity: str
    message: str

    def as_dict(self) -> dict:
        return {"node": self.node, "rule": self.rule,
                "severity": self.severity, "message": self.message}


def sample(node: Node, timeout: float) -> dict:
    out = {"reachable": False}
    try:
        status = rpc(node.url, "status", timeout=timeout)
        out["reachable"] = True
        node_info = status.get("node_info", {})
        sync_info = status.get("sync_info", {})
        val_info = status.get("validator_info", {})
        out["network"] = node_info.get("network", "")
        out["moniker"] = node_info.get("moniker", "")
        out["height"] = int(sync_info.get("latest_block_height", "0") or 0)
        out["catching_up"] = bool(sync_info.get("catching_up", False))
        out["validator_address"] = str(val_info.get("address", "")).upper()
        try:
            net = rpc(node.url, "net_info", timeout=timeout)
            out["peers"] = int(net.get("n_peers", "0") or 0)
        except Exception as exc:  # noqa: BLE001
            out["peers"] = -1
            out["net_info_error"] = str(exc)
        try:
            gen = rpc(node.url, "genesis", timeout=timeout).get("genesis", {})
            out["genesis_sha256"] = canonical_genesis_sha256(gen)
            out["genesis_chain_id"] = str(gen.get("chain_id", ""))
        except Exception as exc:  # noqa: BLE001
            out["genesis_error"] = str(exc)
    except Exception as exc:  # noqa: BLE001
        out["error"] = str(exc)
    node.state = out
    return out


def evaluate(node: Node, prev_height: int | None, args, chain_id: str) -> list[Alert]:
    st = node.state
    alerts: list[Alert] = []
    if not st.get("reachable"):
        alerts.append(Alert(node.name, "reachable", "critical",
                            f"RPC unreachable: {st.get('error', 'unknown')}"))
        return alerts
    if chain_id and st.get("network") != chain_id:
        alerts.append(Alert(node.name, "network", "critical",
                            f"network {st.get('network')!r} != expected {chain_id!r}"))
    if st.get("catching_up"):
        alerts.append(Alert(node.name, "catching_up", "critical", "node reports catching_up=true"))
    peers = st.get("peers", -1)
    if peers >= 0 and peers < args.min_peers:
        # Zero peers is critical when peers are required; a single-validator
        # node with --min-peers 0 is legitimately peerless.
        severity = "critical" if peers == 0 else "warning"
        message = "no peers" if peers == 0 else f"{peers} peers < required {args.min_peers}"
        alerts.append(Alert(node.name, "peers", severity, message))
    height = st.get("height", 0)
    if height < args.min_height:
        alerts.append(Alert(node.name, "min_height", "warning",
                            f"height {height} < required {args.min_height}"))
    if prev_height is not None and height <= prev_height:
        alerts.append(Alert(node.name, "progress", "critical",
                            f"height did not advance ({prev_height} -> {height})"))
    expected_genesis = getattr(args, "expect_genesis_sha256", "")
    got_genesis = st.get("genesis_sha256", "")
    if st.get("genesis_error") and not expected_genesis:
        alerts.append(Alert(node.name, "genesis", "warning",
                            f"genesis identity unavailable: {st['genesis_error']}"))
    if expected_genesis and not got_genesis:
        # A pinned digest that cannot be read is not a warning: the check that
        # the operator asked for did not run.
        reason = st.get("genesis_error") or "the node returned no genesis document"
        alerts.append(Alert(node.name, "genesis", "critical",
                            f"genesis digest is pinned but could not be verified: {reason}"))
    elif expected_genesis and got_genesis != expected_genesis:
        alerts.append(Alert(node.name, "genesis", "critical",
                            f"genesis digest {got_genesis} != expected {expected_genesis}"))
    genesis_chain = st.get("genesis_chain_id", "")
    if genesis_chain and st.get("network") and genesis_chain != st["network"]:
        alerts.append(Alert(node.name, "genesis_chain_id", "critical",
                            f"genesis chain_id {genesis_chain!r} != status network {st['network']!r}"))
    if node.expected_validator and st.get("validator_address") != node.expected_validator.upper():
        alerts.append(Alert(node.name, "validator_address", "warning",
                            f"validator {st.get('validator_address')!r} != expected {node.expected_validator!r}"))
    return alerts


def spread_alert(nodes: list[Node], tolerance: int) -> Alert | None:
    heights = [n.state.get("height") for n in nodes if n.state.get("reachable")]
    if len(heights) < 2:
        return None
    if max(heights) - min(heights) > tolerance:
        return Alert("cluster", "height_spread", "warning",
                     f"height spread {max(heights) - min(heights)} > {tolerance} "
                     f"(min {min(heights)}, max {max(heights)})")
    return None


def genesis_alert(nodes: list[Node]) -> Alert | None:
    seen = {n.state.get("genesis_sha256"): n.name for n in nodes
            if n.state.get("reachable") and n.state.get("genesis_sha256")}
    if len(seen) < 2:
        return None
    detail = ", ".join(f"{name}={digest[:12]}" for digest, name in sorted(seen.items(), key=lambda kv: kv[1]))
    return Alert("cluster", "genesis", "critical", f"nodes serve different genesis documents: {detail}")


def metrics_text(nodes: list[Node], alerts: list[Alert], chain_id: str) -> str:
    lines = [
        "# HELP svc_monitor_alert_active Active alerts by severity",
        "# TYPE svc_monitor_alert_active gauge",
    ]
    for sev in ("warning", "critical"):
        lines.append(f'svc_monitor_alert_active{{severity="{sev}"}} '
                     f'{sum(1 for a in alerts if a.severity == sev)}')
    for n in nodes:
        st = n.state
        reachable = 1 if st.get("reachable") else 0
        lines.append(f'svc_node_reachable{{node="{n.name}"}} {reachable}')
        if st.get("reachable"):
            lines.append(f'svc_node_height{{node="{n.name}"}} {st.get("height", 0)}')
            lines.append(f'svc_node_catching_up{{node="{n.name}"}} '
                         f'{1 if st.get("catching_up") else 0}')
            lines.append(f'svc_node_peers{{node="{n.name}"}} {st.get("peers", -1)}')
            lines.append(f'svc_node_genesis_present{{node="{n.name}"}} '
                         f'{1 if st.get("genesis_sha256") else 0}')
    heights = [n.state.get("height") for n in nodes if n.state.get("reachable")]
    if len(heights) >= 2:
        lines.append(f'svc_cluster_height_spread {max(heights) - min(heights)}')
    digests = {n.state.get("genesis_sha256") for n in nodes
               if n.state.get("reachable") and n.state.get("genesis_sha256")}
    lines.append(f"svc_cluster_genesis_consistent {1 if len(digests) <= 1 else 0}")
    lines.append(f'svc_monitor_network_info{{chain_id="{chain_id}"}} 1')
    return "\n".join(lines) + "\n"


def write_metrics(path: str, text: str) -> None:
    p = Path(path)
    p.parent.mkdir(parents=True, exist_ok=True)
    tmp = p.with_suffix(p.suffix + ".tmp")
    tmp.write_text(text)
    os.replace(tmp, p)


def run_alert_command(command: str, payload: dict) -> None:
    proc = subprocess.run(command, shell=True, input=json.dumps(payload),
                          text=True, capture_output=True, timeout=60)
    if proc.returncode != 0:
        print(f"warning: alert command exited {proc.returncode}: {proc.stderr[:300]}",
              file=sys.stderr)


def parse_nodes(args) -> list[Node]:
    nodes = []
    for spec in args.node:
        if "=" not in spec:
            raise ValueError(f"--node must be name=url, got {spec!r}")
        name, url = spec.split("=", 1)
        nodes.append(Node(name=name.strip(), url=url.strip()))
    for spec in args.validator:
        if "=" not in spec:
            raise ValueError(f"--validator must be name=address, got {spec!r}")
        name, addr = spec.split("=", 1)
        match = next((n for n in nodes if n.name == name.strip()), None)
        if not match:
            raise ValueError(f"--validator name {name!r} has no --node")
        match.expected_validator = addr.strip()
    if not nodes:
        raise ValueError("at least one --node name=url is required")
    return nodes


def main() -> int:
    ap = argparse.ArgumentParser(description="SVC node health monitor and alert rule engine")
    ap.add_argument("--node", action="append", default=[], help="name=http://host:port (repeatable)")
    ap.add_argument("--validator", action="append", default=[],
                    help="name=EXPECTED_VALIDATOR_ADDRESS (optional, repeatable)")
    ap.add_argument("--chain-id", default="", help="expected CometBFT network/chain ID")
    ap.add_argument("--genesis-file", default="",
                    help="genesis.json to pin the expected canonical genesis digest")
    ap.add_argument("--min-peers", type=int, default=1)
    ap.add_argument("--min-height", type=int, default=1)
    ap.add_argument("--height-tolerance", type=int, default=50)
    ap.add_argument("--interval", type=float, default=5.0, help="seconds between polls")
    ap.add_argument("--cycles", type=int, default=1, help="poll cycles (0 = forever)")
    ap.add_argument("--timeout", type=float, default=10.0, help="per-RPC timeout")
    ap.add_argument("--metrics-file", default="", help="write Prometheus textfile metrics")
    ap.add_argument("--alert-command", default="", help="run command with alert JSON on stdin")
    ap.add_argument("--evidence", default="", help="write JSON evidence to this path")
    ap.add_argument("--quiet", action="store_true")
    args = ap.parse_args()

    try:
        nodes = parse_nodes(args)
    except ValueError as exc:
        print(f"error: {exc}", file=sys.stderr)
        return 2

    args.expect_genesis_sha256 = ""
    if args.genesis_file:
        try:
            doc = json.loads(Path(args.genesis_file).read_text())
            args.expect_genesis_sha256 = canonical_genesis_sha256(doc)
        except (OSError, ValueError) as exc:
            print(f"error: --genesis-file: {exc}", file=sys.stderr)
            return 2

    prev: dict[str, int] = {}
    cycles = args.cycles
    cycle = 0
    last_exit = 0
    evidence = {"schema_version": 1, "started_utc": now_utc(), "cycles": []}
    try:
        while cycles == 0 or cycle < cycles:
            alerts: list[Alert] = []
            for node in nodes:
                sample(node, args.timeout)
                alerts.extend(evaluate(node, prev.get(node.name), args, args.chain_id))
                if node.state.get("reachable"):
                    prev[node.name] = node.state.get("height", 0)
            sa = spread_alert(nodes, args.height_tolerance)
            if sa:
                alerts.append(sa)
            ga = genesis_alert(nodes)
            if ga:
                alerts.append(ga)
            alerts.sort(key=lambda a: (-SEVERITY_ORDER.get(a.severity, 0), a.node, a.rule))
            last_exit = 1 if alerts else 0
            snapshot = {
                "ts_utc": now_utc(),
                "nodes": {n.name: n.state for n in nodes},
                "alerts": [a.as_dict() for a in alerts],
                "status": "alert" if alerts else "ok",
            }
            evidence["cycles"].append(snapshot)
            if args.metrics_file:
                write_metrics(args.metrics_file, metrics_text(nodes, alerts, args.chain_id))
            if alerts and args.alert_command:
                run_alert_command(args.alert_command, snapshot)
            if not args.quiet:
                print(json.dumps(snapshot, sort_keys=True), flush=True)
            cycle += 1
            if cycles == 0 or cycle < cycles:
                time.sleep(args.interval)
    except KeyboardInterrupt:
        evidence["interrupted"] = True

    evidence["finished_utc"] = now_utc()
    evidence["final_status"] = "alert" if last_exit else "ok"
    if args.evidence:
        p = Path(args.evidence)
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_text(json.dumps(evidence, indent=2, sort_keys=True) + "\n")
    return last_exit


if __name__ == "__main__":
    sys.exit(main())
