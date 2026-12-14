#!/usr/bin/env python3
"""Simulate a local-first SVC launch and founder-laptop failover.

The founder bootstrap node is prepared from a verified launch bundle, then
three independent validator nodes join from public handoff files. The founder
node is stopped and the remaining validators must keep finalising. No hosted
service is used.

This is a loopback/local simulation. It is not a physical multi-host run and
does not create a mainnet, production keys or value-bearing transactions.
"""
from __future__ import annotations

import importlib.util
import json
import os
import shutil
import subprocess
import sys
import tempfile
import time
from pathlib import Path

REPO = Path(__file__).resolve().parents[2]
DEVNET = REPO / "scripts" / "devnet" / "run_devnet.py"


def load_devnet():
    spec = importlib.util.spec_from_file_location("svc_devnet", DEVNET)
    mod = importlib.util.module_from_spec(spec)
    sys.modules["svc_devnet"] = mod
    spec.loader.exec_module(mod)
    return mod


def run(cmd, cwd=None, timeout=600):
    return subprocess.run(
        [str(x) for x in cmd], cwd=str(cwd) if cwd else None,
        capture_output=True, text=True, timeout=timeout,
    )


def must(cmd, cwd=None, timeout=600):
    proc = run(cmd, cwd=cwd, timeout=timeout)
    if proc.returncode != 0:
        raise RuntimeError(
            f"command failed: {' '.join(map(str, cmd))}\n"
            f"{proc.stdout[-2000:]}\n{proc.stderr[-2000:]}"
        )
    return proc


def emit(report: dict) -> None:
    """Write the JSON report to stdout, and any failure reason to stderr.

    The workflow redirects stdout to the evidence file, so without the stderr
    copy a failed run shows only an exit code in the job log.
    """
    print(json.dumps(report, indent=2))
    if not report.get("ok"):
        print(f"launch simulation failed: {report.get('error', 'unknown error')}",
              file=sys.stderr, flush=True)


def main() -> int:
    devnet = load_devnet()
    workdir = Path(tempfile.mkdtemp(prefix="svc-launch-sim-")).resolve()
    report = {"harness": "svc-launch-sim", "workdir": str(workdir), "checks": []}
    nodes = []
    try:
        for sub in ["nodes", "keys", "logs", "build"]:
            (workdir / sub).mkdir(parents=True, exist_ok=True)
        build = workdir / "build"
        svc, comet = devnet.build_binaries(build)
        launcher = build / "svc-launcher"
        devnet.run_retry(
            ["go", "build", "-trimpath", "-buildvcs=false", "-o", str(launcher), "./cmd/svc-launcher"],
            cwd=REPO / "node")

        keys = devnet.make_keys(workdir, svc)
        nodes = devnet.init_nodes(workdir, svc, 4, 0, "loopback")
        genesis, genesis_info = devnet.build_genesis(workdir, svc, nodes, keys)
        chain_id = devnet.CHAIN_ID
        bundle_dir = workdir / "bundle"
        must([
            launcher, "bundle", "create", "--out", str(bundle_dir),
            "--chain-id", chain_id, "--network-id", chain_id,
            "--genesis", str(genesis), "--node-binary", str(svc),
            "--comet-binary", str(comet), "--min-validators", "4",
            "--allow-single-validator", "--note", "bootstrap waits for quorum",
        ])
        verified = json.loads(must([launcher, "verify", "--bundle", str(bundle_dir)]).stdout)
        report["checks"].append({"name": "bundle_verify", "passed": True, "details": verified})

        handoffs = workdir / "handoffs"
        handoffs.mkdir()
        for i, node in enumerate(nodes):
            role = "bootstrap" if i == 0 else "join"
            cmd = [
                launcher, "prepare", "--bundle", str(bundle_dir), "--home", str(node.home),
                "--role", role, "--moniker", node.name, "--advertise-host", node.p2p_host,
                "--reuse-home", "--ack-start-without-quorum",
                "--handoff-out", str(handoffs / f"{node.name}.json"),
            ]
            if i > 0:
                cmd += ["--seed", f"{nodes[0].node_id}@{nodes[0].p2p_host}:{nodes[0].p2p_port}"]
            must(cmd)
            h = json.loads((handoffs / f"{node.name}.json").read_text())
            if any(k in json.dumps(h).lower() for k in ("priv_key", "private_key", "node_key", "secret")):
                raise RuntimeError(f"{node.name} handoff contains secret material")
        report["checks"].append({
            "name": "handoff_public_only", "passed": True,
            "details": {"handoffs": sorted(p.name for p in handoffs.iterdir())},
        })

        status0 = json.loads(must([launcher, "status", "--home", str(nodes[0].home)]).stdout)
        if status0["quorum_ready"] or status0["height"] != 0:
            raise RuntimeError(f"fresh bootstrap node is already quorum-ready: {status0}")
        report["checks"].append({"name": "bootstrap_waits_for_quorum", "passed": True, "details": status0})

        nodes[0].start(svc, comet)
        devnet.wait_port(nodes[0].rpc_port, timeout=45, host=nodes[0].rpc_host)
        time.sleep(4)
        if nodes[0].height() > 0:
            raise RuntimeError("bootstrap node finalised without a quorum")
        report["checks"].append({
            "name": "single_bootstrap_no_finality", "passed": True,
            "details": {"height": nodes[0].height()},
        })

        for node in nodes[1:]:
            node.start(svc, comet)
            devnet.wait_port(node.rpc_port, timeout=45, host=node.rpc_host)
        devnet.wait_until(lambda: all(n.height() >= 5 for n in nodes), 120, "quorum to finalise")
        h0 = nodes[0].committed_height()
        report["checks"].append({
            "name": "quorum_finality", "passed": True,
            "details": {"height": h0, "node_heights": {n.name: n.height() for n in nodes}},
        })

        nodes[0].stop()
        devnet.wait_until(lambda: all(n.height() >= h0 + 4 for n in nodes[1:]), 90,
                          "remaining validators to continue after founder loss")
        stopped_height = nodes[0].committed_height()
        if stopped_height > h0 + 1:
            raise RuntimeError(f"stopped founder node advanced from {h0} to {stopped_height}")
        report["checks"].append({
            "name": "founder_laptop_loss", "passed": True,
            "details": {"height_at_stop": h0, "stopped_height": stopped_height,
                        "remaining_heights": {n.name: n.height() for n in nodes[1:]}},
        })

        nodes[0].start(svc, comet)
        devnet.wait_port(nodes[0].rpc_port, timeout=45, host=nodes[0].rpc_host)
        devnet.wait_until(lambda: nodes[0].height() >= min(n.height() for n in nodes[1:]) - 1, 120,
                          "founder node to catch up")
        h = min(n.height() for n in nodes) - 1
        hashes = {n.name: n.rpc.block(h)["block"]["header"]["app_hash"] for n in nodes}
        if len(set(hashes.values())) != 1:
            raise RuntimeError(f"app hash differs after founder restart: {hashes}")
        report["checks"].append({
            "name": "founder_restart_convergence", "passed": True,
            "details": {"height": h, "app_hash": hashes[nodes[0].name]},
        })

        backup = workdir / "backup.zip"
        backup_result = json.loads(must([
            launcher, "backup", "--home", str(nodes[0].home), "--out", str(backup),
        ]).stdout)
        if backup_result["excluded_secrets"] < 2:
            raise RuntimeError(f"backup did not exclude secrets: {backup_result}")
        report["checks"].append({"name": "backup_excludes_secrets", "passed": True, "details": backup_result})

        report["ok"] = True
        report["genesis_sha256"] = genesis_info.get("sha256", "")
        report["bundle_digest"] = verified.get("digest", "")
        report["network_dependency"] = "none: loopback processes and local files only"
        report["executed"] = "local simulation only; no physical multi-host or mainnet activation"
    except Exception as exc:  # noqa: BLE001
        report["ok"] = False
        report["error"] = str(exc)
        report["checks"].append({"name": "failure", "passed": False, "details": str(exc)})
    finally:
        for node in nodes:
            try:
                node.stop(timeout=10)
            except Exception:
                pass
        if os.environ.get("KEEP_LAUNCH_SIM") != "1":
            shutil.rmtree(workdir, ignore_errors=True)
        emit(report)
    return 0 if report.get("ok") else 1


if __name__ == "__main__":
    sys.exit(main())
