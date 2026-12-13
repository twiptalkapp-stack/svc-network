#!/usr/bin/env python3
"""Live smoke test for the SVC light-client header-chain verifier.

Starts a real 4-validator CometBFT devnet on loopback, creates a pinned
checkpoint with svc-node, and runs svc-node light verify in adjacent,
non-adjacent and full-chain modes. Negative checks cover a tampered checkpoint,
a wrong pin, an expired trusting period, a max-headers cap, a target that does
not advance past the checkpoint and mainnet/public chain refusal.

This is a LOCAL SINGLE-HOST test. It does not prove multi-host behaviour and
does not activate a public testnet or mainnet.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import shutil
import subprocess
import sys
import time
from pathlib import Path

REPO = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(REPO / "scripts" / "devnet"))
import run_devnet as devnet  # noqa: E402


def sha256_file(path: Path) -> str:
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def run(cmd: list[str], timeout: int = 180) -> subprocess.CompletedProcess:
    return subprocess.run(cmd, capture_output=True, text=True, timeout=timeout)


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--workdir", default="/tmp/svc-light-smoke")
    ap.add_argument("--bin-dir", default="")
    ap.add_argument("--json-out", default=str(REPO / "docs/evidence/2026-12-09-light-client/summary.json"))
    ap.add_argument("--keep", action="store_true")
    args = ap.parse_args()

    workdir = Path(args.workdir)
    if workdir.exists():
        shutil.rmtree(workdir)
    workdir.mkdir(parents=True)

    started = time.time()
    checks: list[dict] = []
    nodes = []
    result = "FAIL"
    error = ""

    def record(name: str, ok: bool, detail: str) -> None:
        checks.append({"name": name, "pass": ok, "detail": detail})
        print(f"[light] {'PASS' if ok else 'FAIL'} {name}: {detail}", flush=True)

    try:
        if args.bin_dir:
            bin_dir = Path(args.bin_dir)
            svc = bin_dir / "svc-node"
            comet = bin_dir / "cometbft"
            if not svc.exists() or not comet.exists():
                raise RuntimeError(f"--bin-dir {bin_dir} lacks svc-node or cometbft")
        else:
            bin_dir = workdir / "bin"
            svc, comet = devnet.build_binaries(bin_dir)

        (workdir / "logs").mkdir(parents=True, exist_ok=True)
        nodes = devnet.init_nodes(workdir, svc, validators=4, full_nodes=0, mode="loopback")
        keys = devnet.make_keys(workdir, svc)
        genesis, _ = devnet.build_genesis(workdir, svc, nodes, keys)
        devnet.start_nodes(nodes, svc, comet, wait_height=5)
        devnet.wait_until(lambda: nodes[0].height() >= 12, 90, "height 12 for the light target")
        rpc = f"http://127.0.0.1:{nodes[0].rpc_port}"

        cp_path = workdir / "checkpoint.json"
        cp = run([str(svc), "checkpoint", "create", "--rpc", rpc,
                  "--chain-id", devnet.CHAIN_ID, "--genesis", str(genesis),
                  "--height", "5", "--out", str(cp_path)])
        if cp.returncode != 0:
            raise RuntimeError(f"checkpoint create failed: {cp.stderr.strip()}")
        cp_sha = sha256_file(cp_path)
        record("checkpoint_create", True, f"height=5 sha256={cp_sha}")

        def verify(target: int, extra: list[str], checkpoint: Path = cp_path, pin: str = cp_sha) -> subprocess.CompletedProcess:
            return run([str(svc), "light", "verify",
                        "--checkpoint", str(checkpoint),
                        "--checkpoint-sha256", pin,
                        "--rpc", rpc,
                        "--trusting-period", "24h",
                        "--trust-numerator", "1",
                        "--trust-denominator", "3",
                        "--checkpoint-max-age", "168h",
                        "--target-height", str(target),
                        "--json"] + extra)

        def parsed(proc: subprocess.CompletedProcess) -> dict:
            if proc.returncode != 0:
                raise RuntimeError(f"light verify failed: {proc.stderr.strip()}")
            return json.loads(proc.stdout)

        non_adj = parsed(verify(10, []))
        record("non_adjacent", non_adj["mode"] == "non-adjacent"
               and non_adj["trusted_height"] == 5 and non_adj["target_height"] == 10,
               f"mode={non_adj['mode']} headers={non_adj['headers_verified']}")

        full = parsed(verify(10, ["--full-chain"]))
        record("full_chain", full["mode"] == "full-chain" and full["headers_verified"] == 5,
               f"mode={full['mode']} headers={full['headers_verified']}")

        capped = verify(10, ["--full-chain", "--max-headers", "3"])
        record("max_headers_enforced", capped.returncode != 0 and "max_headers" in capped.stderr,
               capped.stderr.strip().splitlines()[-1] if capped.stderr.strip() else "no stderr")

        behind = verify(5, [])
        record("target_not_above_checkpoint_rejected",
               behind.returncode != 0 and "must be greater" in behind.stderr,
               behind.stderr.strip().splitlines()[-1] if behind.stderr.strip() else "no stderr")

        cp9_path = workdir / "checkpoint-9.json"
        cp9 = run([str(svc), "checkpoint", "create", "--rpc", rpc,
                   "--chain-id", devnet.CHAIN_ID, "--genesis", str(genesis),
                   "--height", "9", "--out", str(cp9_path)])
        if cp9.returncode != 0:
            raise RuntimeError(f"checkpoint create 9 failed: {cp9.stderr.strip()}")
        cp9_sha = sha256_file(cp9_path)
        adj = parsed(verify(10, [], cp9_path, cp9_sha))
        record("adjacent", adj["mode"] == "adjacent" and adj["headers_verified"] == 1,
               f"mode={adj['mode']} headers={adj['headers_verified']}")

        bad_pin = verify(10, [], cp_path, "00" * 32)
        record("wrong_pin_rejected", bad_pin.returncode != 0 and "does not match pinned" in bad_pin.stderr,
               bad_pin.stderr.strip().splitlines()[-1] if bad_pin.stderr.strip() else "no stderr")

        tampered = json.loads(cp_path.read_text())
        tampered["block_hash"] = "AA" * 32
        tampered_path = workdir / "checkpoint-tampered.json"
        tampered_path.write_text(json.dumps(tampered))
        tampered_sha = sha256_file(tampered_path)
        bad_block = verify(10, [], tampered_path, tampered_sha)
        record("tampered_block_rejected", bad_block.returncode != 0 and "block_hash" in bad_block.stderr,
               bad_block.stderr.strip().splitlines()[-1] if bad_block.stderr.strip() else "no stderr")

        stale_doc = json.loads(cp_path.read_text())
        stale_doc["created_at"] = "2020-01-01T00:00:00Z"
        stale_path = workdir / "checkpoint-stale.json"
        stale_path.write_text(json.dumps(stale_doc))
        stale_sha = sha256_file(stale_path)
        stale = verify(10, [], stale_path, stale_sha)
        record("stale_checkpoint_rejected", stale.returncode != 0 and "stale" in stale.stderr,
               stale.stderr.strip().splitlines()[-1] if stale.stderr.strip() else "no stderr")

        expired = run([str(svc), "light", "verify",
                       "--checkpoint", str(cp_path), "--checkpoint-sha256", cp_sha,
                       "--rpc", rpc, "--trusting-period", "1ns",
                       "--trust-numerator", "1", "--trust-denominator", "3",
                       "--checkpoint-max-age", "168h",
                       "--target-height", "10", "--json"])
        record("expired_trust_rejected", expired.returncode != 0 and "expired" in expired.stderr,
               expired.stderr.strip().splitlines()[-1] if expired.stderr.strip() else "no stderr")

        weak = run([str(svc), "light", "verify",
                    "--checkpoint", str(cp_path), "--checkpoint-sha256", cp_sha,
                    "--rpc", rpc, "--trusting-period", "24h",
                    "--trust-numerator", "1", "--trust-denominator", "4",
                    "--checkpoint-max-age", "168h",
                    "--target-height", "10", "--json"])
        record("weak_trust_rejected", weak.returncode != 0 and "1/3" in weak.stderr,
               weak.stderr.strip().splitlines()[-1] if weak.stderr.strip() else "no stderr")

        for label, chain in (("mainnet_refused", "svc-mainnet-1"), ("public_testnet_refused", "svc-testnet-1")):
            forged = json.loads(cp_path.read_text())
            forged["chain_id"] = chain
            forged_path = workdir / f"checkpoint-{chain}.json"
            forged_path.write_text(json.dumps(forged))
            forged_sha = sha256_file(forged_path)
            proc = verify(10, [], forged_path, forged_sha)
            record(label, proc.returncode != 0 and ("mainnet" in proc.stderr or "svc-local-" in proc.stderr),
                   proc.stderr.strip().splitlines()[-1] if proc.stderr.strip() else "no stderr")

        result = "PASS" if all(c["pass"] for c in checks) else "FAIL"
    except Exception as exc:  # noqa: BLE001
        error = str(exc)
        print(f"[light] ERROR {error}", flush=True)
    finally:
        for n in nodes:
            try:
                n.stop()
            except Exception:  # noqa: BLE001
                pass

    summary = {
        "schema": "svc-light-smoke/1",
        "scope": "local-single-host",
        "multi_host": False,
        "public_network": False,
        "chain_id": devnet.CHAIN_ID,
        "result": result,
        "error": error,
        "checks": checks,
        "started_at": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime(started)),
        "elapsed_seconds": round(time.time() - started, 1),
        "artifacts": {
            "svc_node_sha256": sha256_file(Path(args.bin_dir) / "svc-node") if args.bin_dir else None,
            "cometbft_sha256": sha256_file(Path(args.bin_dir) / "cometbft") if args.bin_dir else None,
        },
    }
    out = Path(args.json_out)
    out.parent.mkdir(parents=True, exist_ok=True)
    out.write_text(json.dumps(summary, indent=2) + "\n")
    print(f"[light] {result} checks={len(checks)} evidence={out}", flush=True)
    if not args.keep:
        shutil.rmtree(workdir, ignore_errors=True)
    return 0 if result == "PASS" else 1


if __name__ == "__main__":
    sys.exit(main())
