#!/usr/bin/env python3
"""Verify that a multihost evidence file supports the claim it is cited for.

The harness can label a run multi_host from machine IDs and P2P addresses. That
is necessary but not sufficient for a six-validator readiness claim. This
checker rejects orchestration-only, loopback, single-machine, duplicate-target,
missing-restart, missing-cleanup and key-transfer evidence.

It also requires an upload digest for each operator binary on every host and a
single build across hosts, so "H2_binaries passed" cannot stand for a run where
one host used a different binary.

It cannot prove that six distinct physical laptops were used. Physicality and
independent operator action remain a human attestation and an external gate.
"""

from __future__ import annotations

import argparse
import ipaddress
import json
import sys
from pathlib import Path

REQUIRED_CRITERIA = [
    "H1_preflight",
    "H2_binaries",
    "H3_init",
    "H4_identity",
    "H5_genesis",
    "H6_distribute",
    "H7_doctor",
    "H8_start",
    "H9_health",
    "H10_restart",
    "H11_key_isolation",
    "H12_cleanup",
]


OPERATOR_BINARIES = ("svc-node", "svc-wallet", "cometbft")

SECRET_LABELS = {
    "priv_validator_key.json",
    "node_key.json",
    "priv_validator_state.json",
    "id_rsa",
    "id_ed25519",
    "id_ecdsa",
    "id_dsa",
}
SECRET_SUFFIXES = (".pem", ".key", ".p12", ".pfx", ".jks", ".keystore", ".ppk")
HEX_DIGITS = set("0123456789abcdef")


def is_sha256_hex(value: str) -> bool:
    text = value.strip().lower()
    return len(text) == 64 and all(c in HEX_DIGITS for c in text)


def is_secret_label(label: str) -> bool:
    base = Path(label.strip()).name.lower()
    return base in SECRET_LABELS or base.endswith(SECRET_SUFFIXES)


def is_loopback_host(value: str) -> bool:
    host = value.strip()
    if not host:
        return True
    if host.lower() in {"localhost", "localhost.localdomain"}:
        return True
    try:
        addr = ipaddress.ip_address(host)
        return addr.is_loopback or addr.is_unspecified
    except ValueError:
        return False


def host_part(target: str) -> str:
    value = target.strip()
    if "@" in value:
        value = value.rsplit("@", 1)[1]
    if value.startswith("["):
        return value[1:].split("]", 1)[0]
    if value.count(":") == 1:
        return value.split(":", 1)[0]
    return value


def verify(evidence: dict, expect_validators: int, max_clock_skew: int,
           allow_orchestration: bool = False) -> list[str]:
    problems: list[str] = []

    def need(condition: bool, message: str) -> None:
        if not condition:
            problems.append(message)

    need(evidence.get("status") == "ok", "evidence status is not ok")
    need(evidence.get("schema_version") is not None, "evidence has no schema_version")

    scope = evidence.get("scope") or {}
    if not allow_orchestration:
        need(scope.get("multi_host") is True, "scope.multi_host is not true")
        need(scope.get("orchestration_only") is False, "scope.orchestration_only is not false")
    hosts = evidence.get("hosts") or []
    need(len(hosts) == expect_validators,
         f"evidence has {len(hosts)} hosts, expected {expect_validators}")
    need(scope.get("distinct_machines") == len(hosts),
         f"scope.distinct_machines {scope.get('distinct_machines')} != {len(hosts)} hosts")

    network = evidence.get("network") or {}
    chain_id = str(network.get("chain_id", "")).strip()
    network_id = str(network.get("network_id", "")).strip()
    network_hash = str(network.get("genesis_sha256", "")).strip()
    need(bool(chain_id), "evidence has no network.chain_id")
    need(bool(network_id), "evidence has no network.network_id")
    need(is_sha256_hex(network_hash), "network.genesis_sha256 is missing or malformed")

    host_names = [str(h.get("name", "")) for h in hosts]
    need(all(host_names), "a host has no name")
    need(len(set(host_names)) == len(host_names), "host names are not distinct")

    machine_ids = [str((h.get("facts") or {}).get("machine_id", "")) for h in hosts]
    need(all(m and m != "unknown" for m in machine_ids), "a host has no machine_id")
    need(len(set(machine_ids)) == len(machine_ids), "machine IDs are not distinct")

    targets = [str(h.get("target", "")) for h in hosts]
    need(all(t for t in targets), "a host has no SSH target")
    need(len(set(targets)) == len(targets), "SSH targets are not distinct; operators are not separated")
    if not allow_orchestration:
        for h in hosts:
            need(not is_loopback_host(host_part(str(h.get("target", "")))),
                 f"host {h.get('name')} uses a loopback SSH target")

    for h in hosts:
        ident = h.get("identity") or {}
        need(str(ident.get("chain_id", "")) == chain_id,
             f"host {h.get('name')} identity chain_id {ident.get('chain_id')!r} != network {chain_id!r}")
        need(str(ident.get("network_id", "")) == network_id,
             f"host {h.get('name')} identity network_id {ident.get('network_id')!r} != network {network_id!r}")

    advertised = [str(h.get("p2p_advertise", "")) for h in hosts]
    need(all(a for a in advertised), "a host has no p2p_advertise address")
    need(len(set(advertised)) == len(advertised), "p2p_advertise addresses are not distinct")
    for h in hosts:
        need(not is_loopback_host(host_part(str(h.get("p2p_advertise", "")))),
             f"host {h.get('name')} advertises a loopback P2P address")

    raw_checks = evidence.get("checks") or []
    check_ids = [str(c.get("id", "")) for c in raw_checks]
    need(all(check_ids), "a check has no id")
    duplicate_ids = sorted({cid for cid in check_ids if check_ids.count(cid) > 1})
    need(not duplicate_ids, f"duplicate check ids: {duplicate_ids}")
    checks = {cid: c for cid, c in zip(check_ids, raw_checks)}
    for prefix in REQUIRED_CRITERIA:
        matches = [c for cid, c in checks.items() if cid == prefix or cid.startswith(prefix + "_")]
        need(bool(matches), f"missing criterion {prefix}")
        need(all(c.get("passed") is True for c in matches), f"criterion {prefix} did not pass")

    isolation = evidence.get("key_isolation") or {}
    need(isolation.get("private_keys_uploaded") == 0, "private keys were uploaded")
    need(isolation.get("private_keys_downloaded") == 0, "private keys were downloaded")
    need(not isolation.get("violations"), "key isolation reported violations")

    transfers = evidence.get("transfers") or []
    for t in transfers:
        label = str(t.get("label", ""))
        need(not is_secret_label(label), f"transfer label {label!r} looks like secret key material")
        digest = str(t.get("sha256", ""))
        if digest:
            need(is_sha256_hex(digest), f"transfer {label!r} has a malformed sha256")
    genesis_hashes = set()
    for h in hosts:
        name = h.get("name")
        found = [t for t in transfers
                 if t.get("host") == name and t.get("label") == "genesis.json"
                 and t.get("direction") == "upload"]
        need(bool(found), f"host {name} has no genesis.json upload record")
        for t in found:
            digest = str(t.get("sha256", ""))
            need(is_sha256_hex(digest), f"host {name} genesis hash is malformed")
            genesis_hashes.add(digest)
    need(len(genesis_hashes) <= 1, "hosts received different genesis documents")

    # H2_binaries passed only says the upload worked. Require the digest per
    # host and one build across hosts so the criterion cannot stand for a run
    # where a host used a different binary.
    binary_digests: dict[str, set[str]] = {label: set() for label in OPERATOR_BINARIES}
    for h in hosts:
        name = h.get("name")
        for label in OPERATOR_BINARIES:
            found = [t for t in transfers
                     if t.get("host") == name and t.get("label") == label
                     and t.get("direction") == "upload"]
            need(bool(found), f"host {name} has no {label} upload record")
            for t in found:
                digest = str(t.get("sha256", ""))
                if not is_sha256_hex(digest):
                    need(False, f"host {name} {label} hash is malformed")
                    continue
                binary_digests[label].add(digest)
    for label, digests in binary_digests.items():
        need(len(digests) <= 1,
             f"hosts ran different {label} builds: {sorted(digests)}")
    if genesis_hashes:
        need(network_hash in genesis_hashes, "network genesis hash does not match host transfers")

    clocks = []
    for h in hosts:
        try:
            clocks.append(int((h.get("facts") or {}).get("clock", "0")))
        except (TypeError, ValueError):
            problems.append(f"host {h.get('name')} has no numeric clock")
    if clocks:
        need(max(clocks) - min(clocks) <= max_clock_skew,
             f"host clock spread {max(clocks) - min(clocks)}s exceeds {max_clock_skew}s")

    return problems


def main() -> int:
    ap = argparse.ArgumentParser(description="Verify multihost evidence")
    ap.add_argument("--evidence", required=True)
    ap.add_argument("--expect-validators", type=int, default=6)
    ap.add_argument("--max-clock-skew", type=int, default=60)
    ap.add_argument("--allow-orchestration", action="store_true",
                    help="for self-tests only; does not certify multi-host")
    args = ap.parse_args()

    try:
        evidence = json.loads(Path(args.evidence).read_text())
    except (OSError, json.JSONDecodeError) as exc:
        print(json.dumps({"ok": False, "problems": [f"read evidence: {exc}"]}, indent=2))
        return 2

    problems = verify(evidence, args.expect_validators, args.max_clock_skew,
                      args.allow_orchestration)
    report = {
        "ok": not problems,
        "claim": "multi-host six-validator evidence" if not problems else "not sufficient",
        "evidence": args.evidence,
        "expect_validators": args.expect_validators,
        "physicality": "not provable from software evidence; human attestation required",
        "problems": problems,
    }
    print(json.dumps(report, indent=2, sort_keys=True))
    return 0 if not problems else 1


if __name__ == "__main__":
    sys.exit(main())
