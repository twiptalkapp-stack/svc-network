#!/usr/bin/env python3
"""Authorized adversarial security exercise for the SVC simulation harness.

This runs a defensive exercise, not an attack on a live system. Every check
executes against this repository's own test suites, simulation matrix and
ephemeral identities on loopback. Nothing here contacts a public network, a
third-party system, a real wallet, a production key or production
infrastructure, and nothing here is a penetration test of someone else's
service.

Each entry names an attacker goal and the checks that must hold for the goal to
be unmet. A check that fails produces an open finding with the severity of the
attack class, and the run exits non-zero at or above the `--fail-on` threshold.
A check that cannot run is reported as `skipped-prereq`; it is never counted as
a pass, and `--strict` turns it into a failure.

The verdict distinguishes three evidence classes:

  REPO          proven here by executing code in this repository
  REAL-WORLD    needs independent operators, an external audit or custody
                evidence that no simulation can supply
  FOUNDER-AUTH  needs a founder decision or signature

A passing exercise closes no gate by itself. It shows which attack classes the
code refuses today and which assumptions remain untested.
"""

from __future__ import annotations

import argparse
import json
import platform
import subprocess
import sys
import time
from concurrent.futures import ThreadPoolExecutor
from dataclasses import dataclass, field
from pathlib import Path

from matrix import FAST, REPO, SLOW, Step, bash, go, run_step, sha256

SEVERITIES = ("critical", "high", "medium", "low", "info")
# A finding is open when the exercise observed the weakness, and closed when a
# change removed it or an operator control contains it.
FINDING_STATUSES = ("open", "fixed", "mitigated", "untested", "external")


@dataclass
class Attack:
    id: str
    name: str
    goal: str
    severity: str
    checks: list[Step]
    establishes: str
    cannot_establish: str
    tier: str = FAST


def rpc_surface_check() -> Step:
    """Generate a node home, run doctor and require the RPC rows to be safe.

    The home gets an ephemeral RPC port. With the default port, doctor attaches
    to whatever else listens there, and a devnet node running beside this check
    made rpc_network report a foreign chain. The check must not depend on what
    else is running.
    """
    script = (
        "set -euo pipefail; "
        'w=$(mktemp -d); trap \'rm -rf "$w"\' EXIT; '
        'cd node; go build -o "$w/svc-node" ./cmd/svc-node; '
        'port=$(python3 -c \'import socket;s=socket.socket();s.bind(("127.0.0.1",0));'
        'print(s.getsockname()[1]);s.close()\'); '
        '"$w/svc-node" init --home "$w/h" --chain-id svc-local-adversarial-1 '
        '--rpc-port "$port" >/dev/null; '
        '("$w/svc-node" doctor --home "$w/h" || true) | python3 -c \''
        "import json,sys\n"
        "text=sys.stdin.read()\n"
        "obj,end=json.JSONDecoder().raw_decode(text)\n"
        'rows={c["name"]: c["status"] for c in obj["checks"]}\n'
        'bad={k: v for k, v in rows.items() if k.startswith("rpc_") and v != "ok"}\n'
        'assert not bad, bad\n'
        'print("ok: rpc surface defaults")\'\n'
    )
    # doctor exits non-zero on a fresh home because no genesis is assembled yet;
    # this check reads the RPC rows, not the readiness verdict.
    return bash(script, "doctor rpc surface on a generated home",
                require=("ok: rpc surface defaults",), needs=("go", "python3"),
                timeout=600)


ATTACKS: list[Attack] = [
    Attack(
        id="A01",
        name="consensus-manipulation-and-liveness",
        goal="Steer block production or stall finality with a subset of validators.",
        severity="high",
        checks=[
            go("./internal/ledger",
               "TestDeterministicPoSSimulation|TestPoSSimulationLargeValidatorSet|"
               "TestSimulationEquivocationIsSlashedOnce"),
            bash("python3 scripts/devnet/run_devnet.py --validators 4 --full-nodes 1 --json-out "
                 "$SVC_STEP_EVIDENCE/adv-devnet.json", "devnet consensus and liveness",
                 require=("C1_shared_genesis_identity", "C13", "C16"), timeout=1800, needs=("go",)),
        ],
        establishes="The simulated chain finalises with a quorum and survives one validator stopping.",
        cannot_establish="That a real quorum of independent operators behaves this way under load.",
        tier=SLOW,
    ),
    Attack(
        id="A02",
        name="sybil-equivocation-and-double-sign",
        goal="Register many identities, or sign two blocks at one height, without being slashed.",
        severity="high",
        checks=[
            go("./internal/ledger",
               "TestDoubleSignSlashTombstoneAndReplay|TestCreateValidatorDelegateAndEpochSelection"),
            go("./internal/mainnet",
               "TestDecodeTrustSetRejectsDuplicatePublicKeys|TestVerifyAuthorizationRejectsOneKeyUnderTwoIDs"),
            go("./internal/signer", "TestGuard|TestPrivValidator"),
        ],
        establishes="A double sign is slashed once, a replay cannot slash twice, and one key cannot fill two "
                    "authorization slots.",
        cannot_establish="That stake is distributed across independent owners; that a real key is not shared.",
    ),
    Attack(
        id="A03",
        name="fifty-one-percent-control-assumptions",
        goal="Take over consensus by holding a majority of stake or of signing keys.",
        severity="high",
        checks=[
            bash("python3 scripts/devnet/run_devnet.py --validators 4 --full-nodes 1 --json-out "
                 "$SVC_STEP_EVIDENCE/adv-51.json", "validator-set size and liveness threshold",
                 require=("C13",), timeout=1800, needs=("go",)),
        ],
        establishes="The harness exercises a validator set larger than one and a liveness threshold that "
                    "the chain reports.",
        cannot_establish="That the live stake distribution resists a majority holder. No simulation can "
                         "establish this; it is an economic and governance property.",
        tier=SLOW,
    ),
    Attack(
        id="A04",
        name="partition-eclipse-and-cross-chain-replay",
        goal="Split the network, isolate a node, or replay a transaction from another chain.",
        severity="high",
        checks=[
            go("./internal/ledger", "TestRejectsNonLocalNetworkID|TestSimulationRejectsMaliciousTransactions"),
            bash("python3 scripts/devnet/run_devnet.py --validators 4 --full-nodes 1 --json-out "
                 "$SVC_STEP_EVIDENCE/adv-partition.json", "devnet partition and cross-node replay",
                 require=("C9", "C14", "C16"), timeout=1800, needs=("go",)),
        ],
        establishes="A partition heals, a replay from another node is refused, and a foreign chain ID is "
                    "refused at the ledger.",
        cannot_establish="Resistance to a real network-level adversary on a real topology.",
        tier=SLOW,
    ),
    Attack(
        id="A05",
        name="transaction-and-mempool-abuse",
        goal="Push a transaction the ledger should refuse, or one that changes state twice.",
        severity="medium",
        checks=[
            go("./internal/ledger",
               "TestMemoAndAmountFormatLimits|TestDecodeRejectsTrailingData|TestNoMintTransactionType"),
            go("./internal/mainnet", "^Fuzz", ["-v"]),
        ],
        establishes="Oversized memos, malformed amounts, trailing bytes and an invented mint type are "
                    "refused before state changes.",
        cannot_establish="Behaviour of a real mempool under sustained load.",
    ),
    Attack(
        id="A06",
        name="malformed-input-and-parser-fuzzing",
        goal="Crash or confuse a decoder with a crafted block, transaction, genesis or checkpoint.",
        severity="medium",
        checks=[
            go("./internal/ledger", "^Fuzz", ["-v"]),
            go("./internal/mainnet", "^Fuzz", ["-v"]),
            go("./internal/genesis", "^Fuzz", ["-v"]),
            go("./internal/checkpoint", "^Fuzz", ["-v"]),
            go("./internal/lightclient", "^Fuzz", ["-v"]),
        ],
        establishes="The seeded corpora do not panic or accept malformed input on any decoder in the tree.",
        cannot_establish="That an unseeded search would find nothing; sustained fuzzing is separate work.",
    ),
    Attack(
        id="A07",
        name="signing-threshold-bypass",
        goal="Produce an authorization that appears to meet the threshold without distinct signers.",
        severity="high",
        checks=[
            go("./internal/mainnet",
               "TestVerifyAuthorizationThreshold|TestAuthorizationStatementFailsClosed|"
               "TestVerifyAuthorizationReportRejectsMissingEnvelope"),
            go("./internal/signer", "TestGuard|TestRemoteSigner|TestCommandSigner"),
        ],
        establishes="Threshold counting requires distinct keys, the statement is bound to the payload, and "
                    "the signer guard refuses a repeated or regressed height.",
        cannot_establish="That real custodians are independent, or that a real ceremony happened.",
    ),
    Attack(
        id="A08",
        name="unauthorized-mint-treasury-and-vesting",
        goal="Mint beyond the cap, move locked or vesting balance, or redirect fees and slashes.",
        severity="high",
        checks=[
            go("./internal/ledger",
               "TestGovernanceTransactionsFailClosedWithoutStateChange|"
               "TestVestingAndLockedBalancesCannotBeTransferredBeforeClaim|"
               "TestFeeEnforcedAndCreditedToTreasury|TestSlashDestinationTreasury|"
               "TestNoMintTransactionType|TestTotalSupplyStaysAtCapAcrossOperations"),
            go("./internal/governance"),
            go("./internal/vesting"),
        ],
        establishes="Disabled governance changes nothing, locked balance cannot move early, and fees and "
                    "slashes land in the treasury with supply held at the cap.",
        cannot_establish="That treasury custodians follow the approved spending policy.",
    ),
    Attack(
        id="A09",
        name="chain-id-and-genesis-confusion",
        goal="Make a node accept a devnet or foreign genesis as the intended network.",
        severity="high",
        checks=[
            go("./internal/ledger", "TestRejectsNonLocalNetworkID|TestGenesisRejectsUnapprovedSupply"),
            go("./internal/mainnet",
               "TestValidateRejectsDevnetIdentity|TestValidateRejectsDevnetLikeIdentity|"
               "TestValidateGenesisDocRejectsAllocationDrift|TestValidateGenesisDocRejectsNonEmptyAppHash"),
            bash("python3 scripts/ops/test_svc_monitor.py", "monitor genesis identity",
                 require=("OK",), needs=("python3",)),
        ],
        establishes="A devnet-like identity, a drifted allocation and a non-empty app hash are refused, and "
                    "the monitor alarms on a genesis mismatch.",
        cannot_establish="That the pinned production genesis is the approved one; that is FOUNDER-AUTH.",
    ),
    Attack(
        id="A10",
        name="state-corruption-and-recovery",
        goal="Corrupt persisted state so a node loads a forged or truncated ledger.",
        severity="medium",
        checks=[
            go("./internal/ledger",
               "TestStatePersistence|TestSimulationStateRoundTrip|"
               "TestSimulationStateMigrationIsDeterministic"),
            go("./internal/checkpoint"),
            go("./internal/securefile"),
        ],
        establishes="A corrupt or truncated state file is refused, and migration is deterministic.",
        cannot_establish="Recovery from real disk failure or from a compromised host.",
    ),
    Attack(
        id="A11",
        name="rpc-and-api-surface",
        goal="Reach a node RPC interface that is unauthenticated, permissive or rate-limit free.",
        severity="medium",
        checks=[
            go("./cmd/svc-node",
               "TestRpcConfigChecks|TestRpcLaddrIsLoopback|TestCorsAllowsAnyOrigin|TestTomlLookup"),
            rpc_surface_check(),
        ],
        establishes="A generated node binds RPC to loopback with empty CORS and unsafe mode off, and the "
                    "doctor reports a permissive config as an error whatever its formatting.",
        cannot_establish="That a real deployment is firewalled. CometBFT RPC has no authentication and no "
                         "rate limiting, so containment is an operator control.",
    ),
    Attack(
        id="A12",
        name="supply-chain-and-package-tampering",
        goal="Ship a package with an added, removed, modified or unlisted file.",
        severity="high",
        checks=[
            Step(name="go build ./...", cmd=["go", "build", "./..."], needs=("go",), cwd=REPO / "node"),
            Step(name="go mod verify", cmd=["go", "mod", "verify"], needs=("go",), cwd=REPO / "node"),
            bash("bash scripts/test-verify-package.sh", "package verifier",
                 require=("ok:",), needs=("sha256sum",)),
            bash("bash scripts/laptop/test-install.sh", "installer manifest coverage",
                 require=("ok:",), needs=("sha256sum",),
                 files=("scripts/laptop/test-install.sh",)),
            bash("bash scripts/check-repo-safety.sh", "repository safety scan",
                 require=("PASSED",), needs=("bash",)),
        ],
        establishes="Module hashes match go.sum, and a package with an extra, missing, modified or "
                    "non-regular entry is refused before install.",
        cannot_establish="That the publisher is the real publisher; that a human reviewed the build.",
    ),
    Attack(
        id="A13",
        name="peer-discovery-abuse",
        goal="Poison the address book or join a node to a foreign peer set.",
        severity="medium",
        checks=[
            go("./internal/home"),
            go("./internal/mainnet", "TestValidateRejectsDevnetIdentity"),
        ],
        establishes="Generated peer settings keep strict address-book and duplicate-IP rules, and the "
                    "doctor flags the devnet-only relaxations.",
        cannot_establish="Resistance to a real eclipse attempt on a public network.",
    ),
    Attack(
        id="A14",
        name="upgrade-and-migration-abuse",
        goal="Roll state back or force a migration that changes balances.",
        severity="medium",
        checks=[
            go("./internal/ledger", "Migrate|Migration|TestSimulationStateMigrationIsDeterministic"),
            go("./internal/checkpoint"),
        ],
        establishes="Migration is deterministic and a regressed state or checkpoint is refused.",
        cannot_establish="A real on-chain upgrade vote and operator rollout.",
    ),
    Attack(
        id="A15",
        name="resource-exhaustion",
        goal="Exhaust node memory, disk or CPU with oversized or repeated requests.",
        severity="medium",
        checks=[
            go("./internal/ledger", "TestMemoAndAmountFormatLimits|TestDecodeRejectsTrailingData"),
            bash("python3 scripts/devnet/run_devnet.py --validators 4 --full-nodes 1 --json-out "
                 "$SVC_STEP_EVIDENCE/adv-load.json", "devnet latency and packet loss",
                 require=("C16", "C17"), timeout=1800, needs=("go",)),
        ],
        establishes="Size limits are enforced at decode, an over-size transaction is refused with the "
                    "configured cap, and under a signed-transaction burst plus a sustained replay flood the "
                    "chain keeps finalising with bounded memory (C17).",
        cannot_establish="Saturation of the mempool cap on this devnet, because it commits faster than the "
                         "burst fills it, and any load behaviour on real infrastructure or per-peer rate "
                         "limiting, which the application does not implement.",
        tier=SLOW,
    ),
]

# Findings the exercise carries forward. `open` findings are observed weaknesses;
# `fixed` and `mitigated` name the change and the retest that shows it; `untested`
# and `external` name what no simulation here can establish.
FINDINGS: list[dict] = [
    {
        "id": "ADV-001",
        "attack": "A11",
        "severity": "medium",
        "status": "fixed",
        "title": "doctor reported a permissive RPC config as safe",
        "detail": "The RPC checks searched the config text for literal strings, so unsafe=true, "
                  "cors_allowed_origins = [\"*\", \"https://a.example\"] and a multiline list containing "
                  "\"*\" all reported ok.",
        "evidence": "PR #91, docs/evidence/2026-12-14-doctor-rpc-config",
        "retest": "go test ./cmd/svc-node -run TestRpcConfigChecks",
    },
    {
        "id": "ADV-002",
        "attack": "A11",
        "severity": "medium",
        "status": "mitigated",
        "title": "CometBFT RPC has no authentication and no rate limiting",
        "detail": "The RPC endpoint cannot be authenticated or throttled by the node itself. Containment "
                  "is a network control.",
        "mitigation": "Generated config binds 127.0.0.1 with empty CORS; doctor errors on unsafe or "
                      "permissive CORS and warns on a non-loopback bind (PR #91); the operator runbook "
                      "requires a firewall in front of any exposed RPC.",
        "residual": "An operator who exposes RPC and misconfigures the firewall is exposed. No repository "
                    "check can see their network.",
        "evidence": "PR #91, docs/evidence/2026-12-14-doctor-rpc-config",
        "retest": "go test ./cmd/svc-node -run TestRpcConfigChecks",
    },
    {
        "id": "ADV-003",
        "attack": "A15",
        "severity": "low",
        "status": "untested",
        "title": "no per-peer request rate limiting in the application",
        "detail": "The ABCI application relies on CometBFT mempool limits and the block size cap; it does "
                  "not count requests per peer. The start gate now refuses a mainnet config.toml whose "
                  "mempool.size, max_txs_bytes or max_tx_bytes is missing, raised above the values init "
                  "writes, or inconsistent with the ledger transaction cap (home.CheckMainnetMempoolLimits), "
                  "so the containment this finding names cannot be weakened by a hand edit or a restored "
                  "config.",
        "blocking_reason": "REAL-WORLD: needs a load test against real infrastructure and an operator "
                           "decision on whether mempool limits are the intended control.",
    },
    {
        "id": "ADV-004",
        "attack": "A02",
        "severity": "medium",
        "status": "untested",
        "title": "Sybil resistance is stake-based only and is not simulated",
        "detail": "The simulation uses ephemeral identities with synthetic stake. It cannot show that "
                  "stake is held by independent owners.",
        "blocking_reason": "REAL-WORLD: needs real validators and an independent review of the staking "
                           "economics.",
    },
    {
        "id": "ADV-005",
        "attack": "all",
        "severity": "high",
        "status": "external",
        "title": "novel exploits and adversarial review by an independent party",
        "detail": "A defensive exercise over known attack classes cannot stand in for an external "
                  "security audit.",
        "blocking_reason": "REAL-WORLD: external audit and independent verifier, not a repository change.",
    },
]


def launch_blockers(findings: list[dict]) -> list[dict]:
    """Findings that keep Mainnet from launching and cannot be closed here.

    A `fixed` or `mitigated` finding counts as closed: it names the change and
    the retest. `open`, `untested` and `external` do not, so they stay launch
    blockers even when the repository gate passes.
    """
    return [f for f in findings if f["status"] in ("open", "untested", "external")]


def gate_exit(findings: list[dict], fail_on: tuple[str, ...], check_failures: int,
              require_launch_clear: bool = False) -> int:
    """Decide the process exit code.

    The repository gate fails on an observed check failure or an `open` finding
    at or above `fail_on`. `--require-launch-clear` additionally fails while any
    launch blocker remains, which is the mode the combined readiness verdict
    uses. It is not the default: a real-world blocker such as the external audit
    would otherwise keep every pull-request run red forever.
    """
    if check_failures:
        return 1
    if any(f["status"] == "open" and f["severity"] in fail_on for f in findings):
        return 1
    if require_launch_clear and launch_blockers(findings):
        return 1
    return 0


def run_attack(attack: Attack, evidence: Path, strict: bool, tier: str) -> dict:
    log_dir = evidence / attack.id
    log_dir.mkdir(parents=True, exist_ok=True)
    checks = attack.checks
    if tier == "fast" and attack.tier != FAST:
        return {"id": attack.id, "name": attack.name, "severity": attack.severity,
                "status": "skipped-tier", "goal": attack.goal, "checks": [],
                "establishes": attack.establishes,
                "cannot_establish": attack.cannot_establish}

    results = [run_step(step, log_dir, i) for i, step in enumerate(checks, 1)]
    statuses = [r["status"] for r in results]
    if "failed" in statuses:
        status = "failed"
    elif all(s == "skipped-prereq" for s in statuses):
        status = "skipped-prereq"
    elif "skipped-prereq" in statuses:
        status = "partial-prereq"
    else:
        status = "passed"
    if strict and status in ("skipped-prereq", "partial-prereq"):
        status = "failed"
    return {"id": attack.id, "name": attack.name, "severity": attack.severity,
            "status": status, "goal": attack.goal, "checks": results,
            "establishes": attack.establishes, "cannot_establish": attack.cannot_establish}


def observed_findings(results: list[dict], known: list[dict]) -> list[dict]:
    """Turn failed checks into open findings, keeping the carried-forward list."""
    findings = [dict(f) for f in known]
    for res in results:
        if res["status"] != "failed":
            continue
        findings.append({
            "id": f"ADV-{res['id']}",
            "attack": res["id"],
            "severity": res["severity"],
            "status": "open",
            "title": f"{res['name']} check failed",
            "detail": "; ".join(f"{c['name']}: {c['status']}" for c in res["checks"]),
            "evidence": f"logs under {res['id']}/",
            "retest": f"python3 scripts/sim/adversarial.py --only {res['id']}",
        })
    return findings


def write_verdict(path: Path, results: list[dict], findings: list[dict], matrix: dict | None) -> None:
    lines = ["# Adversarial security verdict", "",
             "Generated by `scripts/sim/adversarial.py`. This is a defensive exercise against this "
             "repository's own simulation and test harness with ephemeral identities. It is not an audit, "
             "not a penetration test of any live service, and it closes no gate.", "",
             "## Attack classes exercised", "",
             "| Attack | Goal | Severity | Result | Evidence class |",
             "|---|---|---|---|---|"]
    for r in results:
        cls = "REPO" if r["status"] == "passed" else "REPO (incomplete)"
        lines.append(f"| {r['id']} {r['name']} | {r['goal']} | {r['severity']} | {r['status']} | {cls} |")
    lines += ["", "## Findings", "",
              "| ID | Attack | Severity | Status | Title |", "|---|---|---|---|---|"]
    for f in findings:
        lines.append(f"| {f['id']} | {f['attack']} | {f['severity']} | {f['status']} | {f['title']} |")
    lines += ["", "## What the exercise cannot establish", ""]
    for r in results:
        lines.append(f"- **{r['id']}**: {r['cannot_establish']}")
    lines += ["", "## Evidence classes", "",
              "- `REPO`: executed here; logs and hashes are in this directory.",
              "- `REAL-WORLD`: independent validators, external audit, custody or network evidence. "
              "Blocked until that evidence exists.",
              "- `FOUNDER-AUTH`: a founder decision or signature. Nothing here substitutes for it.", ""]
    if matrix:
        lines += ["## Combined with the simulation matrix", "",
                  f"Matrix results: {matrix.get('summary', 'see results.json')}", ""]
    blockers = launch_blockers(findings)
    lines += ["## Launch blockers that this exercise cannot close", ""]
    if blockers:
        lines += ["`mainnet_ready: false`. No repository change closes these findings, so they stay "
                  "blockers in the combined readiness verdict.", "",
                  "| ID | Severity | Status | Blocker |", "|---|---|---|---|"]
        for f in blockers:
            reason = f.get("blocking_reason") or f.get("residual") or f.get("detail", "")
            lines.append(f"| {f['id']} | {f['severity']} | {f['status']} | {reason} |")
    else:
        lines += ["`mainnet_ready: true` for the findings this run carried. That statement covers "
                  "this repository's findings only, not the network.", ""]
    lines += ["", "## Verdict", "",
              "The attack classes that can be executed in this repository are listed above with their "
              "result. Findings marked `open` are weaknesses the exercise observed and did not close. "
              "Findings marked `mitigated` depend on an operator control that the repository cannot "
              "verify. `untested` and `external` are not passes: they name work that needs real-world "
              "evidence or a founder decision, and they remain launch blockers until that evidence "
              "exists.", ""]
    path.write_text("\n".join(lines))


def build_report(tier: str, git_sha: str, results: list[dict], findings: list[dict],
                 blockers: list[dict]) -> dict:
    """Build findings.json. The commit is recorded so a verdict can refuse another head."""
    return {"tier": tier, "git_sha": git_sha, "platform": platform.platform(),
            "date_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
            "attacks": results, "findings": findings,
            "launch_blockers": [{"id": b["id"], "severity": b["severity"], "status": b["status"],
                                 "title": b["title"],
                                 "reason": b.get("blocking_reason") or b.get("residual") or b.get("detail", "")}
                                for b in blockers],
            "mainnet_ready": not blockers,
            "summary": {"failed": sum(1 for r in results if r["status"] == "failed"),
                        "passed": sum(1 for r in results if r["status"] == "passed"),
                        "launch_blockers": len(blockers)}}


def main() -> int:
    ap = argparse.ArgumentParser(description="Run the authorized adversarial security exercise")
    ap.add_argument("--only", default="", help="comma-separated attack ids")
    ap.add_argument("--tier", choices=[FAST, "all"], default=FAST)
    ap.add_argument("--strict", action="store_true", help="a missing prerequisite is a failure")
    ap.add_argument("--fail-on", default="critical,high", help="severities that fail the run")
    ap.add_argument("--require-launch-clear", action="store_true",
                    help="also fail while an open, untested or external finding remains")
    ap.add_argument("--jobs", type=int, default=4, help="attacks to run concurrently")
    ap.add_argument("--evidence-dir", default="")
    ap.add_argument("--matrix-results", default="", help="results.json from scripts/sim/matrix.py")
    ap.add_argument("--json-out", default="")
    ap.add_argument("--list", action="store_true")
    args = ap.parse_args()

    if args.list:
        for a in ATTACKS:
            print(f"{a.id}  {a.name:44s} {a.severity:8s} {a.tier:5s} {a.goal}")
        return 0

    selected = ATTACKS
    if args.only:
        wanted = {s.strip() for s in args.only.split(",") if s.strip()}
        selected = [a for a in ATTACKS if a.id in wanted]
        missing = wanted - {a.id for a in selected}
        if missing:
            print(f"unknown attack ids: {', '.join(sorted(missing))}", file=sys.stderr)
            return 2

    evidence = Path(args.evidence_dir) if args.evidence_dir else Path("adversarial-evidence")
    evidence.mkdir(parents=True, exist_ok=True)
    sha = subprocess.run(["git", "-C", str(REPO), "rev-parse", "HEAD"],
                         capture_output=True, text=True).stdout.strip()
    (evidence / "environment.txt").write_text(
        f"git_sha={sha}\nplatform={platform.platform()}\npython={platform.python_version()}\n"
        f"tier={args.tier}\nstrict={args.strict}\nattacks={len(selected)}\n"
        f"date_utc={time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())}\n")

    if args.jobs > 1:
        with ThreadPoolExecutor(max_workers=args.jobs) as pool:
            results = list(pool.map(lambda a: run_attack(a, evidence, args.strict, args.tier),
                                    selected))
    else:
        results = [run_attack(a, evidence, args.strict, args.tier) for a in selected]

    findings = observed_findings(results, FINDINGS)
    failures = sum(1 for r in results if r["status"] == "failed")
    matrix = None
    if args.matrix_results:
        matrix = json.loads(Path(args.matrix_results).read_text())
        passed = sum(1 for s in matrix.get("scenarios", []) if s.get("status") == "passed")
        matrix = {"summary": f"{passed} passed of {len(matrix.get('scenarios', []))}"}

    write_verdict(evidence / "SECURITY-VERDICT.md", results, findings, matrix)
    blockers = launch_blockers(findings)
    report = build_report(args.tier, sha, results, findings, blockers)
    (evidence / "findings.json").write_text(json.dumps(report, indent=2) + "\n")

    sums = evidence / "SHA256SUMS"
    entries = []
    for path in sorted(evidence.rglob("*")):
        if path.is_file() and path != sums:
            entries.append(f"{sha256(path)}  {path.relative_to(evidence)}")
    sums.write_text("\n".join(entries) + "\n")

    for r in results:
        print(f"== {r['id']} {r['name']} ({r['severity']})")
        print(f"   {r['status']}")
        for c in r["checks"]:
            print(f"   - {c['name']}: {c['status']}")
    print(json.dumps(report["summary"]))
    print(f"evidence: {evidence}")

    return gate_exit(findings, tuple(s.strip() for s in args.fail_on.split(",")), failures,
                     args.require_launch_clear)


if __name__ == "__main__":
    sys.exit(main())
