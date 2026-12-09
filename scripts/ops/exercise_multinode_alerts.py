#!/usr/bin/env python3
"""Exercise monitor alerting against a real local multi-node devnet.

Starts four validators and one full node, then proves that the monitor:

- reports the healthy cluster as ok;
- raises a critical reachability alert when a validator stops;
- delivers the alert payload to an operator alert command;
- clears the alert after the validator restarts and catches up;
- raises a height-spread alert while one validator is isolated.

This is a LOCAL SINGLE-HOST exercise. It is not multi-host and not a public
network. It never changes keys, economics or mainnet behavior.
"""

from __future__ import annotations

import argparse
import importlib.util
import json
import os
import signal
import subprocess
import sys
import tempfile
import time
from pathlib import Path

REPO = Path(__file__).resolve().parents[2]
DEVNET = REPO / "scripts" / "devnet" / "run_devnet.py"
MONITOR = REPO / "scripts" / "ops" / "svc-monitor.py"


def load(path: Path, name: str):
    spec = importlib.util.spec_from_file_location(name, path)
    mod = importlib.util.module_from_spec(spec)
    sys.modules[name] = mod
    spec.loader.exec_module(mod)
    return mod


devnet = load(DEVNET, "svc_devnet")


def now() -> str:
    return time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())


def run_monitor(workdir: Path, nodes, extra: list[str]) -> tuple[int, dict]:
    evidence = workdir / f"monitor-{time.time_ns()}.json"
    cmd = [sys.executable, str(MONITOR)]
    for n in nodes:
        cmd += ["--node", f"{n.name}=http://{n.rpc_host}:{n.rpc_port}"]
    cmd += ["--chain-id", devnet.CHAIN_ID, "--cycles", "1", "--quiet",
            "--evidence", str(evidence)] + extra
    proc = subprocess.run(cmd, capture_output=True, text=True, timeout=90)
    if not evidence.exists():
        raise RuntimeError(f"monitor wrote no evidence: {proc.stderr[:400]}")
    return proc.returncode, json.loads(evidence.read_text())


def alerts(doc: dict) -> list[dict]:
    return doc["cycles"][-1]["alerts"]


class Exercise:
    def __init__(self, workdir: Path, svc: Path, comet: Path, nodes):
        self.workdir = workdir
        self.svc = svc
        self.comet = comet
        self.nodes = nodes
        self.validators = [n for n in nodes if n.validator]
        self.criteria = []
        self.evidence = []

    def check(self, cid: str, description: str, fn) -> bool:
        try:
            detail = fn()
            self.criteria.append({"id": cid, "description": description,
                                  "passed": True, "details": detail})
            return True
        except Exception as exc:  # noqa: BLE001
            self.criteria.append({"id": cid, "description": description,
                                  "passed": False, "details": {"error": str(exc)}})
            return False

    def baseline(self):
        code, doc = run_monitor(self.workdir, self.nodes, [])
        if code != 0:
            raise RuntimeError(f"healthy monitor exit {code}: {alerts(doc)}")
        if alerts(doc):
            raise RuntimeError(f"healthy cluster had alerts: {alerts(doc)}")
        return {"status": doc["cycles"][-1]["status"], "nodes": len(self.nodes)}

    def stop_victim(self):
        victim = self.validators[-1]
        victim.stop()
        deadline = time.time() + 30
        while time.time() < deadline:
            try:
                victim.rpc.status()
            except Exception:  # noqa: BLE001
                break
            time.sleep(0.5)
        self.evidence.append({"event": "validator_stopped", "node": victim.name, "ts_utc": now()})
        return {"node": victim.name}

    def alert_on_stop(self):
        victim = self.validators[-1]
        alert_file = self.workdir / "last-alert.json"
        command = f"cat > {alert_file}"
        code, doc = run_monitor(self.workdir, self.nodes, ["--alert-command", command])
        got = alerts(doc)
        if code != 1:
            raise RuntimeError(f"monitor exit {code}, want 1")
        reach = [a for a in got if a["node"] == victim.name and a["rule"] == "reachable"]
        if not reach or reach[0]["severity"] != "critical":
            raise RuntimeError(f"no critical reachability alert: {got}")
        if not alert_file.exists():
            raise RuntimeError("alert command received no payload")
        payload = json.loads(alert_file.read_text())
        if not any(a["rule"] == "reachable" for a in payload["alerts"]):
            raise RuntimeError("alert command payload missing reachability alert")
        return {"node": victim.name, "alerts": got, "alert_command_delivered": True}

    def restart_victim(self):
        victim = self.validators[-1]
        victim.start(self.svc, self.comet)
        devnet.wait_port(victim.rpc_port, timeout=45, host=victim.rpc_host)

        def caught_up():
            target = max(n.height() for n in self.nodes if n is not victim)
            status = victim.rpc.status()["sync_info"]
            return victim.height() >= target - 2 and not status.get("catching_up")

        devnet.wait_until(caught_up, 180, f"{victim.name} catch-up")
        self.evidence.append({"event": "validator_restarted", "node": victim.name,
                              "height": victim.height(), "ts_utc": now()})
        return {"node": victim.name, "height": victim.height()}

    def recovered(self):
        code, doc = run_monitor(self.workdir, self.nodes, [])
        if code != 0 or alerts(doc):
            raise RuntimeError(f"post-restart monitor exit {code}: {alerts(doc)}")
        return {"status": "ok"}

    def spread_alert(self):
        victim = self.validators[-1]
        # Freeze the ABCI application, not CometBFT, so RPC stays reachable
        # while the victim stops advancing. This is an app-stall, not a
        # network partition.
        os.kill(victim.proc.pid, signal.SIGSTOP)
        start = victim.height()
        target = start + 6
        devnet.wait_until(lambda: max(n.height() for n in self.validators if n is not victim) >= target,
                          120, "majority advance")
        code, doc = run_monitor(self.workdir, self.nodes, ["--height-tolerance", "1"])
        got = alerts(doc)
        spread = [a for a in got if a["rule"] == "height_spread"]
        os.kill(victim.proc.pid, signal.SIGCONT)
        if code != 1 or not spread:
            raise RuntimeError(f"no height spread alert: exit {code} {got}")
        self.evidence.append({"event": "app_stall_restored", "node": victim.name,
                              "spread": spread[0]["message"], "ts_utc": now()})
        devnet.wait_until(lambda: victim.height() >= target - 2, 120,
                          f"{victim.name} rejoin")
        code, doc = run_monitor(self.workdir, self.nodes, [])
        if code != 0:
            raise RuntimeError(f"post-rejoin monitor exit {code}: {alerts(doc)}")
        return {"spread": spread[0]["message"], "rejoined": True}


def main() -> int:
    ap = argparse.ArgumentParser(description="Exercise multi-node monitor alerting")
    ap.add_argument("--workdir", default="")
    ap.add_argument("--validators", type=int, default=4)
    ap.add_argument("--full-nodes", type=int, default=1)
    ap.add_argument("--json-out", default="")
    ap.add_argument("--keep", action="store_true")
    args = ap.parse_args()

    workdir = Path(args.workdir or tempfile.mkdtemp(prefix="svc-alert-exercise-")).resolve()
    for sub in ["nodes", "keys", "logs", "build"]:
        (workdir / sub).mkdir(parents=True, exist_ok=True)
    os.chmod(workdir / "keys", 0o700)

    nodes = []
    started = time.time()
    exercise = None
    try:
        svc, comet = devnet.build_binaries(workdir / "build")
        nodes = devnet.init_nodes(workdir, svc, args.validators, args.full_nodes, "loopback")
        devnet.setup_topology(nodes, "loopback")
        keys = devnet.make_keys(workdir, svc)
        devnet.build_genesis(workdir, svc, nodes, keys)
        devnet.start_nodes(nodes, svc, comet, wait_height=1)
        exercise = Exercise(workdir, svc, comet, nodes)

        ok = True
        ok &= exercise.check("A1_healthy_cluster", "All five nodes report ok", exercise.baseline)
        ok &= exercise.check("A2_stopped_validator_alert", "Stopped validator raises a critical reachability alert", exercise.stop_victim)
        ok &= exercise.check("A3_alert_command", "Alert command receives the alert payload", exercise.alert_on_stop)
        ok &= exercise.check("A4_restart_recovery", "Restarted validator catches up and clears the alert", exercise.restart_victim)
        ok &= exercise.check("A5_clear_after_recovery", "Monitor returns ok after recovery", exercise.recovered)
        ok &= exercise.check("A6_height_spread", "Isolated validator raises a height-spread alert and rejoins", exercise.spread_alert)
    except Exception as exc:  # noqa: BLE001
        if exercise is None:
            exercise = Exercise(workdir, Path(""), Path(""), nodes)
        exercise.criteria.append({"id": "harness", "description": "exercise completed",
                                  "passed": False, "details": {"error": str(exc)}})
        ok = False
    finally:
        for n in nodes:
            try:
                n.stop()
            except Exception:  # noqa: BLE001
                pass

    evidence = {
        "harness": "svc-multinode-alert-exercise",
        "generated_at": now(),
        "duration_seconds": round(time.time() - started, 1),
        "workdir": str(workdir),
        "chain_id": devnet.CHAIN_ID,
        "criteria": exercise.criteria if exercise else [],
        "events": exercise.evidence if exercise else [],
        "passed": bool(ok and exercise and all(c["passed"] for c in exercise.criteria)),
        "scope": "local-single-host",
        "multi_host": False,
        "tokens_have_no_value": True,
    }
    out = Path(args.json_out) if args.json_out else workdir / "alert-evidence.json"
    out.parent.mkdir(parents=True, exist_ok=True)
    out.write_text(json.dumps(evidence, indent=2) + "\n")
    print(json.dumps({"passed": evidence["passed"], "criteria": [
        {"id": c["id"], "passed": c["passed"]} for c in evidence["criteria"]]}, indent=2))
    if not args.keep and not args.workdir:
        import shutil
        shutil.rmtree(workdir, ignore_errors=True)
    return 0 if evidence["passed"] else 1


if __name__ == "__main__":
    sys.exit(main())
