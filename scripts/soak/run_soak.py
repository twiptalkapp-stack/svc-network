#!/usr/bin/env python3
"""Sustained local soak with restart, partition and rejoin cycles.

Runs a real 4-validator + full-node CometBFT devnet on one host and repeatedly:

- samples height, peers and catching_up for every node;
- restarts a validator and verifies it rejoins and catches up;
- isolates a validator (SIGSTOP) to simulate a partition, verifies the
  majority keeps producing, then restores it and verifies convergence.

Writes machine-readable evidence: a JSONL sample stream and a summary JSON.
This is a LOCAL SINGLE-HOST soak. It is not multi-host and not a public
network. It never changes economic parameters, keys or mainnet behavior.

Usage:
    python3 scripts/soak/run_soak.py --minutes 60 --json-out /tmp/soak.json
"""

from __future__ import annotations

import argparse
import importlib.util
import json
import signal
import sys
import tempfile
import time
from pathlib import Path

REPO = Path(__file__).resolve().parents[2]
DEVNET = REPO / "scripts" / "devnet" / "run_devnet.py"

spec = importlib.util.spec_from_file_location("svc_devnet", DEVNET)
devnet = importlib.util.module_from_spec(spec)
sys.modules["svc_devnet"] = devnet
spec.loader.exec_module(devnet)


def now() -> str:
    return time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())


class Soak:
    def __init__(self, args, nodes, svc, comet, evidence_path: Path):
        self.args = args
        self.nodes = nodes
        self.validators = [n for n in nodes if n.validator]
        self.svc = svc
        self.comet = comet
        self.evidence_path = evidence_path
        self.samples_path = evidence_path.with_suffix(".jsonl")
        self.samples = 0
        self.restarts = []
        self.partitions = []
        self.failures = []
        self.max_height = 0
        self.last_progress = time.time()
        self.min_peers = None
        self.restart_idx = 0
        self.partition_idx = 0
        self.last_restart = time.time()
        self.last_partition = time.time()

    def fail(self, reason: str) -> None:
        self.failures.append({"ts_utc": now(), "reason": reason})
        print(f"[soak] FAIL {reason}", flush=True)

    def sample(self) -> dict:
        snap = {"ts_utc": now(), "t": round(time.time(), 3), "nodes": {}}
        for n in self.nodes:
            entry = {"validator": n.validator}
            try:
                status = n.rpc.status()
                entry["height"] = int(status["sync_info"]["latest_block_height"])
                entry["catching_up"] = bool(status["sync_info"]["catching_up"])
                try:
                    entry["peers"] = int(n.rpc.net_info().get("n_peers", "0"))
                except Exception as exc:  # noqa: BLE001
                    entry["peers"] = -1
                    entry["peers_error"] = str(exc)
                entry["reachable"] = True
            except Exception as exc:  # noqa: BLE001
                entry["reachable"] = False
                entry["error"] = str(exc)
            snap["nodes"][n.name] = entry
        return snap

    def check_sample(self, snap: dict) -> None:
        heights = []
        for name, e in snap["nodes"].items():
            if not e.get("reachable"):
                continue
            heights.append(e["height"])
            peers = e.get("peers")
            if peers is not None and peers >= 0:
                self.min_peers = peers if self.min_peers is None else min(self.min_peers, peers)
            if e.get("catching_up"):
                self.fail(f"{name} catching_up at height {e['height']}")
        if heights:
            peak = max(heights)
            if peak > self.max_height:
                self.max_height = peak
                self.last_progress = time.time()
        if time.time() - self.last_progress > self.args.stall_seconds:
            self.fail(f"cluster height stuck at {self.max_height} for "
                      f">{self.args.stall_seconds}s")

    def record(self, snap: dict) -> None:
        self.samples += 1
        with self.samples_path.open("a") as fh:
            fh.write(json.dumps(snap, sort_keys=True) + "\n")

    def restart_one(self) -> None:
        if len(self.validators) < 2:
            return
        victim = self.validators[self.restart_idx % len(self.validators)]
        self.restart_idx += 1
        target = max(n.height() for n in self.nodes if n is not victim)
        t0 = time.time()
        event = {"ts_utc": now(), "node": victim.name, "target_height": target}
        try:
            victim.stop()
            time.sleep(self.args.restart_pause)
            victim.start(self.svc, self.comet)
            devnet.wait_port(victim.rpc_port, timeout=60, host=victim.rpc_host)
            devnet.wait_until(lambda: not victim.rpc.status()["sync_info"]["catching_up"]
                              and victim.height() >= target, self.args.rejoin_timeout,
                              f"{victim.name} rejoin after restart")
            event["rejoined_height"] = victim.height()
            event["seconds"] = round(time.time() - t0, 2)
            event["ok"] = True
            print(f"[soak] restart {victim.name} -> height {victim.height()}", flush=True)
        except Exception as exc:  # noqa: BLE001
            event["ok"] = False
            event["error"] = str(exc)
            self.fail(f"restart {victim.name} failed: {exc}")
        self.restarts.append(event)

    def partition_one(self) -> None:
        if len(self.validators) < 3:
            return
        victim = self.validators[self.partition_idx % len(self.validators)]
        self.partition_idx += 1
        others = [n for n in self.nodes if n is not victim]
        h0 = victim.committed_height()
        event = {"ts_utc": now(), "node": victim.name, "height_before": h0}
        try:
            victim.isolate("loopback")
            devnet.wait_until(lambda: all(n.height() >= h0 + self.args.partition_blocks
                                          for n in others), self.args.partition_timeout,
                              "majority to keep producing while one validator is isolated")
            time.sleep(2)
            h1 = victim.committed_height()
            if h1 > h0 + 1:
                raise devnet.CheckFailed(f"isolated validator advanced {h0} -> {h1}")
            event["height_while_isolated"] = h1
        except Exception as exc:  # noqa: BLE001
            event["ok"] = False
            event["error"] = str(exc)
            self.fail(f"partition {victim.name} failed: {exc}")
        finally:
            try:
                victim.restore("loopback")
            except Exception as exc:  # noqa: BLE001
                self.fail(f"restore {victim.name} failed: {exc}")
        try:
            target = min(n.height() for n in others)
            devnet.wait_until(lambda: not victim.rpc.status()["sync_info"]["catching_up"]
                              and victim.height() >= target - 1, self.args.rejoin_timeout,
                              f"{victim.name} rejoin after partition")
            h = min(n.height() for n in self.nodes) - 1
            hashes = {n.name: n.rpc.block(h)["block"]["header"]["app_hash"] for n in self.nodes}
            if len(set(hashes.values())) != 1:
                raise devnet.CheckFailed(f"app hash differs after rejoin: {hashes}")
            event["rejoined_height"] = victim.height()
            event["app_hash"] = hashes[victim.name]
            event["ok"] = True
            print(f"[soak] partition {victim.name} rejoined at {victim.height()}", flush=True)
        except Exception as exc:  # noqa: BLE001
            event["ok"] = False
            event["error"] = str(exc)
            self.fail(f"rejoin {victim.name} failed: {exc}")
        self.partitions.append(event)

    def run(self) -> dict:
        start = time.time()
        deadline = start + self.args.minutes * 60
        print(f"[soak] start {self.args.minutes} min, {len(self.nodes)} nodes", flush=True)
        while time.time() < deadline:
            snap = self.sample()
            self.check_sample(snap)
            self.record(snap)
            if self.args.restart_every > 0 and time.time() - self.last_restart >= self.args.restart_every:
                self.last_restart = time.time()
                self.restart_one()
            if self.args.partition_every > 0 and time.time() - self.last_partition >= self.args.partition_every:
                self.last_partition = time.time()
                self.partition_one()
            time.sleep(self.args.sample_interval)
        return self.summary(start)

    def summary(self, start: float) -> dict:
        final_heights = {}
        final_hashes = {}
        for n in self.nodes:
            try:
                final_heights[n.name] = n.height()
            except Exception as exc:  # noqa: BLE001
                final_heights[n.name] = -1
                self.fail(f"final height {n.name}: {exc}")
        if len(final_heights) >= 2:
            h = min(v for v in final_heights.values() if v > 0) - 1
            try:
                final_hashes = {n.name: n.rpc.block(h)["block"]["header"]["app_hash"]
                                for n in self.nodes}
            except Exception as exc:  # noqa: BLE001
                self.fail(f"final app hash: {exc}")
        if len(set(final_hashes.values())) > 1:
            self.fail(f"final app hashes differ: {final_hashes}")
        expected_restarts = 0
        expected_partitions = 0
        if self.args.restart_every > 0:
            expected_restarts = int((time.time() - start) // self.args.restart_every)
        if self.args.partition_every > 0:
            expected_partitions = int((time.time() - start) // self.args.partition_every)
        criteria = [
            {"id": "S1_height", "passed": self.max_height >= 5,
             "details": {"max_height": self.max_height}},
            {"id": "S2_progress", "passed": self.max_height >= 5 and not any(
                f["reason"].startswith("cluster height stuck") for f in self.failures),
             "details": {"max_height": self.max_height}},
            # Restart/partition operations block the sampling loop, so require
            # at least half the nominal cadence rather than every tick.
            {"id": "S3_samples", "passed": self.samples >= max(2, int(
                ((time.time() - start) / self.args.sample_interval) * 0.5)),
             "details": {"samples": self.samples}},
            # Cycles are skipped when a previous operation blocks past the
            # cadence, so require at least one completed cycle when enabled
            # rather than the nominal count.
            {"id": "S4_restarts",
             "passed": (self.args.restart_every <= 0 or len(self.restarts) > 0)
             and all(r.get("ok") for r in self.restarts),
             "details": {"attempted": len(self.restarts), "nominal": expected_restarts}},
            {"id": "S5_partitions",
             "passed": (self.args.partition_every <= 0 or len(self.partitions) > 0)
             and all(p.get("ok") for p in self.partitions),
             "details": {"attempted": len(self.partitions), "nominal": expected_partitions}},
            {"id": "S6_convergence", "passed": len(set(final_hashes.values())) <= 1,
             "details": {"heights": final_heights, "app_hashes": final_hashes}},
        ]
        ok = all(c["passed"] for c in criteria) and not self.failures
        return {
            "schema_version": 1,
            "scope": "local-single-host",
            "multi_host": False,
            "started_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime(start)),
            "finished_utc": now(),
            "duration_seconds": round(time.time() - start, 2),
            "config": {
                "minutes": self.args.minutes,
                "sample_interval": self.args.sample_interval,
                "restart_every": self.args.restart_every,
                "partition_every": self.args.partition_every,
                "validators": len(self.validators),
                "nodes": len(self.nodes),
            },
            "samples": self.samples,
            "max_height": self.max_height,
            "min_peers": self.min_peers,
            "restarts": self.restarts,
            "partitions": self.partitions,
            "failures": self.failures,
            "criteria": criteria,
            "status": "pass" if ok else "fail",
        }


def main() -> int:
    ap = argparse.ArgumentParser(description="Sustained local SVC devnet soak")
    ap.add_argument("--minutes", type=float, default=3.0)
    ap.add_argument("--sample-interval", type=float, default=5.0)
    ap.add_argument("--restart-every", type=float, default=60.0, help="0 disables")
    ap.add_argument("--partition-every", type=float, default=90.0, help="0 disables")
    ap.add_argument("--partition-blocks", type=int, default=4)
    ap.add_argument("--partition-timeout", type=float, default=90.0)
    ap.add_argument("--rejoin-timeout", type=float, default=180.0)
    ap.add_argument("--restart-pause", type=float, default=2.0)
    ap.add_argument("--stall-seconds", type=float, default=60.0)
    ap.add_argument("--validators", type=int, default=4)
    ap.add_argument("--full-nodes", type=int, default=1)
    ap.add_argument("--workdir", default="")
    ap.add_argument("--bin-dir", default="", help="reuse prebuilt svc-node/cometbft")
    ap.add_argument("--json-out", default="")
    ap.add_argument("--keep", action="store_true")
    args = ap.parse_args()

    workdir = Path(args.workdir or tempfile.mkdtemp(prefix="svc-soak-"))
    workdir.mkdir(parents=True, exist_ok=True)
    (workdir / "logs").mkdir(parents=True, exist_ok=True)
    out = Path(args.json_out) if args.json_out else workdir / "soak-summary.json"
    out.parent.mkdir(parents=True, exist_ok=True)
    if out.with_suffix(".jsonl").exists():
        out.with_suffix(".jsonl").unlink()

    if args.bin_dir:
        svc = Path(args.bin_dir) / "svc-node"
        comet = Path(args.bin_dir) / "cometbft"
    else:
        svc, comet = devnet.build_binaries(workdir / "bin")

    nodes = devnet.init_nodes(workdir, svc, args.validators, args.full_nodes, "loopback")
    keys = devnet.make_keys(workdir, svc)
    devnet.build_genesis(workdir, svc, nodes, keys)
    soak = Soak(args, nodes, svc, comet, out)

    def cleanup(*_):
        for n in nodes:
            try:
                n.stop()
            except Exception:  # noqa: BLE001
                pass

    signal.signal(signal.SIGTERM, cleanup)
    signal.signal(signal.SIGINT, cleanup)
    try:
        devnet.start_nodes(nodes, svc, comet, wait_height=3)
        summary = soak.run()
    finally:
        cleanup()
    out.write_text(json.dumps(summary, indent=2, sort_keys=True) + "\n")
    print(f"[soak] {summary['status'].upper()} samples={summary['samples']} "
          f"max_height={summary['max_height']} restarts={len(summary['restarts'])} "
          f"partitions={len(summary['partitions'])}", flush=True)
    print(f"[soak] evidence {out}", flush=True)
    print(f"[soak] workdir {workdir}", flush=True)
    return 0 if summary["status"] == "pass" else 1


if __name__ == "__main__":
    sys.exit(main())
