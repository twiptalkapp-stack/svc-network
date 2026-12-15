#!/usr/bin/env python3
"""Run the Mainnet-like simulation matrix.

Each scenario names the commands that exercise one area of the intended Mainnet
configuration, the assertions that decide pass or fail, and the claims the
scenario cannot support. A scenario that cannot run because a prerequisite is
missing is reported as `skipped`, never as passed, and `--strict` turns a
missing prerequisite into a failure so CI cannot silently lose coverage.

This is a simulation. It uses ephemeral identities, loopback networking and
zero-value or synthetic balances. It proves that the code paths behave as
specified under the injected conditions. It does not prove operator
independence, custody, external infrastructure or production authorization.
"""

from __future__ import annotations

import argparse
import glob
import hashlib
import json
import os
import platform
import re
import shlex
import shutil
import subprocess
import sys
import time
from dataclasses import dataclass, field
from pathlib import Path

REPO = Path(__file__).resolve().parents[2]
NODE = REPO / "node"

# Scenario tiers. `fast` runs on every pull request; `slow` needs minutes and
# real processes; `windows` only runs on a Windows runner.
FAST, SLOW, WINDOWS = "fast", "slow", "windows"


@dataclass
class Step:
    name: str
    cmd: list[str]
    require: tuple[str, ...] = ()
    forbid: tuple[str, ...] = ()
    timeout: int = 900
    needs: tuple[str, ...] = ()
    files: tuple[str, ...] = ()
    shell: str = "exec"  # exec | bash | pwsh
    cwd: Path | None = None  # default: repository root
    # Files the step must leave behind, e.g. a runtime transcript. A declared
    # file that is missing fails the step, so a run that printed "passed" but
    # produced no artefact cannot pass. `$SVC_STEP_EVIDENCE` expands to the
    # scenario's evidence directory.
    expect_files: tuple[str, ...] = ()
    # A JSON artefact that must name the commit it was produced from. A
    # transcript from another head cannot be attached to this verdict.
    commit_file: str = ""


@dataclass
class Scenario:
    id: str
    area: str
    intent: str
    proves: str
    cannot_prove: str
    steps: list[Step]
    tier: str = FAST
    platform: str = "linux"


def go_requirements(run: str) -> tuple[str, ...]:
    """Require the selected tests to actually run and pass.

    `go test -run` exits 0 when the selector matches nothing, so a renamed test
    would silently remove coverage while the step still reported passed.
    """
    if not run:
        return ()
    names = [n for n in run.split("|") if re.fullmatch(r"(?:Test|Fuzz)[A-Za-z0-9_]+", n)]
    # A selector is a prefix match in Go, so `TestGuard` covers `TestGuardSigns`.
    if names:
        return tuple(rf"--- PASS: {re.escape(n)}" for n in names)
    return (r"--- PASS: ",)


def go(pkg: str, run: str = "", extra: list[str] | None = None, timeout: int = 900) -> Step:
    cmd = ["go", "test", pkg, "-count=1"]
    if run:
        cmd += ["-run", run]
    if "-v" not in (extra or []):
        cmd += ["-v"]
    if extra:
        cmd += extra
    return Step(name=f"go-test {pkg} {run}".strip(), cmd=cmd, needs=("go",),
                require=go_requirements(run), timeout=timeout, cwd=NODE)


def bash(script: str, name: str, require: tuple[str, ...] = (), timeout: int = 900,
         needs: tuple[str, ...] = (), files: tuple[str, ...] = ()) -> Step:
    return Step(name=name, cmd=["bash", "-c", script], shell="exec",
                require=require, timeout=timeout, needs=needs, files=files)


SCENARIOS: list[Scenario] = [
    Scenario(
        id="S01-supply-and-allocations",
        area="F1",
        intent="The approved 10B supply, allocation tranches and vesting schedules are the ones the "
               "code enforces, and no operation mints beyond the cap.",
        proves="Arithmetic and constants match the approved economics; supply stays at the cap across "
               "transfers, fees, claims and staking.",
        cannot_prove="That the approved numbers are the founder's intended numbers; that no one with "
                     "key control can propose a different genesis.",
        steps=[
            go("./internal/ledger",
               "TestFounderApprovedEconomicsLiteralValues|TestApprovedAllocationSumIsExactMaxSupply|"
               "TestApprovedTrancheSchedulesSumExactly|TestTotalSupplyStaysAtCapAcrossOperations|"
               "TestGenesisRejectsUnapprovedSupply|TestApprovedEconomicsConstants"),
            go("./internal/genesis", "", timeout=600),
        ],
    ),
    Scenario(
        id="S02-wallet-address-format",
        area="F1",
        intent="Wallet addresses follow the approved format and network handling, including the "
               "network-independent encoding from F1-D3.",
        proves="Address derivation and encoding round-trip, and the wallet refuses a mismatched network.",
        cannot_prove="That a user checks the address they paste; that the founder accepted the residual "
                     "risk of a checksum-free format.",
        steps=[go("./internal/wallet"), go("./cmd/svc-wallet")],
    ),
    Scenario(
        id="S03-vesting-treasury-governance-controls",
        area="F3",
        intent="Vesting tranches cannot be claimed early, fees and slashes land in the treasury, and "
               "governance transactions fail closed while governance is disabled.",
        proves="Vesting boundaries hold; treasury accounting is exact; disabled governance cannot change "
               "state.",
        cannot_prove="Who the treasury custodians are; that the spending policy is the approved one.",
        steps=[
            go("./internal/ledger",
               "TestVestingClaims|TestClaimVestingBoundaries|TestClaimValidationMatrix|"
               "TestVestingAndLockedBalancesCannotBeTransferredBeforeClaim|TestFeeEnforcedAndCreditedToTreasury|"
               "TestSlashDestinationTreasury|TestGovernanceGenesisIsDisabledOnly|"
               "TestGovernanceTransactionsFailClosedWithoutStateChange|TestGovernanceSigningBindsPayload"),
            go("./internal/vesting"),
            go("./internal/governance"),
        ],
    ),
    Scenario(
        id="S04-validator-join-leave-and-slashing",
        area="F2",
        intent="A validator can be created, delegated to, jailed and unjailed; undelegation unbonds; a "
               "double sign is slashed once and a replay cannot slash twice.",
        proves="The staking state machine and slashing path behave as specified, including idempotence.",
        cannot_prove="That real operators run distinct machines; that the numeric staking parameters are "
                     "approved values.",
        steps=[
            go("./internal/ledger",
               "TestCreateValidatorDelegateAndEpochSelection|TestUndelegateUnbondingAndMaturity|"
               "TestRewardsCommissionDistribution|TestDoubleSignSlashTombstoneAndReplay|"
               "TestDowntimeJailAndUnjail|TestStakingParamsRejectDefaultsAndPartialConfig|"
               "TestStakingGenesisValidation"),
        ],
    ),
    Scenario(
        id="S05-malformed-and-malicious-inputs",
        area="E2",
        intent="Malformed, oversized, replayed and malicious transactions are rejected without state "
               "change, and the fuzz corpus does not crash the decoder.",
        proves="Decoders reject trailing data and the ledger rejects unauthorized or malformed operations.",
        cannot_prove="Resistance to a determined adversary with a novel exploit; that is what an external "
                     "review is for.",
        steps=[
            go("./internal/ledger",
               "TestSimulationRejectsMaliciousTransactions|TestSimulationEquivocationIsSlashedOnce|"
               "TestDecodeRejectsTrailingData|TestMemoAndAmountFormatLimits|TestNoMintTransactionType"),
            go("./internal/ledger", "^Fuzz", ["-v"]),
            go("./internal/mainnet", "^Fuzz", ["-v"]),
            go("./internal/genesis", "^Fuzz", ["-v"]),
            go("./internal/checkpoint", "^Fuzz", ["-v"]),
        ],
    ),
    Scenario(
        id="S06-identity-mismatch-fails-closed",
        area="F6",
        intent="A devnet or foreign identity cannot be mistaken for the intended network: chain ID, "
               "network ID and genesis identity mismatches are refused.",
        proves="Genesis and monitor checks reject a different chain/network ID and a drifted genesis.",
        cannot_prove="That the production chain ID is the approved one; that the pinned genesis is the "
                     "production genesis.",
        steps=[
            go("./internal/ledger", "TestRejectsNonLocalNetworkID|TestGenesisRejectsUnapprovedSupply"),
            go("./internal/genesis"),
            go("./internal/mainnet", "TestValidateRejectsDevnetIdentity|TestValidateRejectsDevnetLikeIdentity|"
                                     "TestValidateGenesisDocRejectsAllocationDrift|"
                                     "TestValidateGenesisDocRejectsInitialHeightDrift|"
                                     "TestValidateGenesisDocRejectsNonEmptyAppHash"),
            bash("python3 scripts/ops/test_svc_monitor.py",
                 "monitor genesis identity tests", require=("OK",), needs=("python3",)),
        ],
    ),
    Scenario(
        id="S07-upgrade-migration-and-restart",
        area="O1",
        intent="State survives a restart, migrates deterministically, and a corrupt or truncated state "
               "file is refused instead of silently loaded.",
        proves="Persistence, migration determinism and corrupt-state rejection.",
        cannot_prove="A real on-chain upgrade vote or a production rollback run by operators.",
        steps=[
            go("./internal/ledger",
               "TestSimulationStateMigrationIsDeterministic|TestStatePersistence|TestDeterministicStateHash|"
               "TestSimulationStateRoundTrip"),
            go("./internal/ledger", "Migrate|Migration"),
            go("./internal/checkpoint"),
            go("./internal/securefile"),
        ],
    ),
    Scenario(
        id="S08-signing-threshold-and-watermark",
        area="F5",
        intent="With ephemeral test keys, the authorization threshold needs distinct keys, one key cannot "
               "count twice, and the signer guard refuses a double sign, a rollback or a corrupt state.",
        proves="Threshold counting, statement binding, watermark monotonicity and crash recovery.",
        cannot_prove="That the founder's real keys exist, that signers are independent custodians, or that "
                     "a real ceremony took place.",
        steps=[
            go("./internal/mainnet",
               "TestVerifyAuthorizationThreshold|TestVerifyAuthorizationRejectsOneKeyUnderTwoIDs|"
               "TestAuthorizationStatementMatchesSignedMessage|TestAuthorizationStatementFailsClosed|"
               "TestVerifyAuthorizationReportListsSigners|TestDecodeTrustSetRejectsDuplicatePublicKeys|"
               "TestVerifyAuthorizationReportRejectsMissingEnvelope"),
            go("./internal/signer",
               "TestGuard|TestPrivValidator|TestFileSigner|TestRemoteSigner|TestCommandSigner"),
        ],
    ),
    Scenario(
        id="S09-manifest-and-evidence-integrity",
        area="E2",
        intent="A package with an extra, missing, modified or unlisted file is refused, and evidence "
               "whose checksums or clock skew do not hold is refused.",
        proves="Manifest coverage, checksum enforcement and evidence verification fail closed.",
        cannot_prove="That a human reviewed the evidence; that the publisher is the real publisher.",
        steps=[
            bash("bash scripts/test-verify-package.sh", "package verifier tests",
                 require=("ok:",), needs=("sha256sum",)),
            bash("bash scripts/laptop/test-install.sh", "installer manifest coverage tests",
                 require=("ok:",), needs=("sha256sum",), files=("scripts/laptop/test-install.sh",)),
            bash("python3 scripts/check-evidence.py", "campaign evidence checksums",
                 require=("PASSED",), needs=("python3",)),
            bash("python3 scripts/multihost/test_verify_evidence.py", "multihost evidence verifier tests",
                 require=("OK",), needs=("python3",)),
            bash("bash scripts/check-repo-safety.sh", "repository safety scan",
                 require=("PASSED",), needs=("bash",)),
        ],
    ),
    Scenario(
        id="S10-monitoring-and-incident-drill",
        area="O1",
        intent="The monitor detects a stalled node, a genesis mismatch and a height divergence, and the "
               "incident drill produces a decision record.",
        proves="Alert rules and monitor logic fire on the injected conditions.",
        cannot_prove="That a human was paged; that the alert reached a real on-call rotation.",
        steps=[
            bash("python3 scripts/ops/test_svc_monitor.py", "monitor unit tests",
                 require=("OK",), needs=("python3",)),
            bash("python3 -c \"import yaml,sys; [yaml.safe_load(open(p)) for p in "
                 "['scripts/ops/prometheus-svc-rules.yml']]; print('rules parse')\"",
                 "prometheus rules parse", require=("rules parse",), needs=("python3",)),
            bash("bash scripts/ops/test-incident-drill.sh", "incident drill",
                 require=(r'"status": "ok"', r'"checkpoint_verified": true',
                          r'"degraded_monitor_exit": 1'),
                 needs=("bash", "go"), files=("scripts/ops/test-incident-drill.sh",)),
        ],
    ),
    Scenario(
        id="S11-multinode-consensus-and-failure-injection",
        area="O1",
        intent="Four real consensus nodes with one full node share one genesis, finalise blocks, reject a "
               "tampered genesis, survive a restart, a partition and injected latency/loss, and refuse a "
               "cross-node replay.",
        proves="BFT finality, peer discovery, state agreement, restart recovery, partition rejoin and "
               "replay rejection on real processes.",
        cannot_prove="Operator independence: all nodes are on one host under one coordinator.",
        tier=SLOW,
        steps=[bash("python3 scripts/devnet/run_devnet.py --validators 4 --full-nodes 1 "
                    "--json-out \"$SVC_STEP_EVIDENCE/devnet.json\"", "local devnet C1-C16",
                    require=("C1_shared_genesis_identity", "C16"), timeout=1800, needs=("go",))],
    ),
    Scenario(
        id="S12-launch-and-founder-failover",
        area="O1",
        intent="A launch bundle is verified, the founder node is prepared, three validators join from "
               "public handoff files, and finality continues after the founder node stops.",
        proves="The launch lifecycle and failover path work end to end with ephemeral identities.",
        cannot_prove="That independent operators ran it; that a real launch bundle was published.",
        tier=SLOW,
        steps=[bash("python3 scripts/launch/simulate_launch.py", "launch simulation",
                    require=("ok",), timeout=1800, needs=("go",))],
    ),
    Scenario(
        id="S13-package-lifecycle-linux",
        area="O1",
        intent="The Linux laptop package builds, verifies, installs into a private prefix, reports doctor "
               "status, starts, stops and uninstalls without leaving state behind.",
        proves="The shipped artefact is self-consistent and the documented install lifecycle works.",
        cannot_prove="That it installs on a real validator laptop; that a human followed the README.",
        tier=SLOW,
        steps=[
            bash("set -euo pipefail; "
                 "work=$(mktemp -d); trap 'rm -rf \"$work\"' EXIT; "
                 "bash scripts/package-laptop.sh --out \"$work/dist\" --targets linux/amd64; "
                 "pkg=$(ls \"$work\"/dist/svc-laptop-*-linux-amd64.tar.gz); "
                 "bash scripts/verify-package.sh \"$pkg\"; "
                 "mkdir -p \"$work/extract\" \"$work/prefix\"; "
                 "tar -xzf \"$pkg\" -C \"$work/extract\"; "
                 "src=$(find \"$work/extract\" -maxdepth 2 -name install.sh -printf '%h\n' | head -1); "
                 "bash \"$src/install.sh\" --prefix \"$work/prefix\" >/dev/null; "
                 "\"$work/prefix/bin/svc-node\" version; "
                 "bash \"$src/uninstall.sh\" --prefix \"$work/prefix\" >/dev/null; "
                 "test ! -e \"$work/prefix/bin/svc-node\"; "
                 "echo 'ok: package lifecycle install-uninstall'",
                 "linux package lifecycle", require=("ok: package lifecycle",),
                 timeout=2400, needs=("go", "tar")),
        ],
    ),
    Scenario(
        id="S14-package-lifecycle-windows",
        area="O1",
        intent="The Windows package builds, installs into a private prefix, passes doctor, and uninstalls.",
        proves="The Windows artefact and installer scripts work on a real Windows runner.",
        cannot_prove="That it installs on a real validator laptop; that a human followed the README.",
        tier=WINDOWS,
        platform="windows",
        steps=[
            Step(name="windows installer tests", shell="pwsh",
                 cmd=["./scripts/laptop/test-install.ps1"], needs=("pwsh",)),
            Step(name="windows smoke", shell="pwsh",
                 cmd=["./scripts/laptop/test-windows-smoke.ps1"], needs=("pwsh",), timeout=1200,
                 require=(r"WINDOWS SMOKE PASSED",),
                 expect_files=("$SVC_STEP_EVIDENCE/win-smoke/windows-smoke.json",),
                 commit_file="$SVC_STEP_EVIDENCE/win-smoke/windows-smoke.json"),
        ],
    ),
]


def sha256(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as fh:
        for chunk in iter(lambda: fh.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def build_report(tier: str, strict: bool, results: list[dict]) -> dict:
    """The results document, including the provenance a verdict needs."""
    return {"tier": tier, "strict": strict,
            "git_sha": git_sha(),
            "platform": platform.platform(),
            "date_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
            "scenario_count": len(results), "results": results,
            "summary": {s: sum(1 for r in results if r["status"] == s)
                        for s in sorted({r["status"] for r in results})}}


def git_sha() -> str:
    """The commit the run was produced from, recorded in results.json too.

    A verdict that cannot name its commit cannot be attached to a head.
    """
    out = subprocess.run(["git", "-C", str(REPO), "rev-parse", "HEAD"],
                         capture_output=True, text=True)
    return out.stdout.strip() or "unknown"


def write_manifest(evidence: Path) -> None:
    """Write SHA256SUMS with POSIX separators so any host can verify it."""
    entries = [f"{sha256(p)}  {p.relative_to(evidence).as_posix()}"
               for p in sorted(evidence.rglob("*"))
               if p.is_file() and p.name != "SHA256SUMS"]
    (evidence / "SHA256SUMS").write_text("".join(e + "\n" for e in entries))


def have(tool: str) -> bool:
    return shutil.which(tool) is not None


def log_name(index: int, step: Step) -> str:
    """Name a step log without risking the filesystem limit on file names.

    A Go test selector can run to hundreds of bytes; using it verbatim made the
    matrix fail with ENAMETOOLONG instead of reporting the scenario. Keep a
    short readable slug and a digest that still separates two steps whose slug
    prefixes collide.
    """
    slug = re.sub(r"[^a-z0-9]+", "-", step.name.lower()).strip("-")[:40].strip("-")
    digest = hashlib.sha256(step.name.encode()).hexdigest()[:8]
    return f"{index:02d}-{slug or 'step'}-{digest}.log"


def build_command(step: Step) -> list[str]:
    """Turn a step into the argv the operating system can execute.

    A Windows step names a .ps1 script, and CreateProcess cannot run that
    directly: without the interpreter prefix the step fails with a spawn error
    instead of exercising the installer.
    """
    if step.shell == "pwsh":
        return ["pwsh", "-NoProfile", "-NonInteractive", "-File", *step.cmd]
    if step.shell == "bash":
        return ["bash", "-euo", "pipefail", "-c", " ".join(shlex.quote(c) for c in step.cmd)]
    if step.shell == "exec":
        return list(step.cmd)
    raise ValueError(f"unknown shell {step.shell!r} for step {step.name!r}")


def run_step(step: Step, log_dir: Path, index: int = 0) -> dict:
    missing = [t for t in step.needs if not have(t)]
    missing += [f for f in step.files if not (REPO / f).exists()]
    if missing:
        return {"name": step.name, "status": "skipped-prereq",
                "detail": f"missing {', '.join(missing)}", "assertions": []}

    log_path = log_dir / log_name(index, step)
    started = time.time()
    argv = build_command(step)
    env = {**os.environ, "SVC_STEP_EVIDENCE": str(log_dir.resolve())}
    try:
        proc = subprocess.run(argv, cwd=str(step.cwd or REPO), capture_output=True,
                              text=True, timeout=step.timeout, env=env)
        out, code = (proc.stdout or "") + (proc.stderr or ""), proc.returncode
    except subprocess.TimeoutExpired as exc:
        out = (exc.stdout or "") if isinstance(exc.stdout, str) else ""
        out += f"\nTIMEOUT after {step.timeout}s\n"
        code = 124
    except FileNotFoundError as exc:
        out, code = f"{exc}\n", 127
    elapsed = round(time.time() - started, 1)
    where = "" if (step.cwd or REPO) == REPO else f" (cwd {step.cwd.relative_to(REPO)})\n"
    log_path.write_text(f"$ {' '.join(argv)}\n{where}exit={code} elapsed={elapsed}s\n\n{out}")

    assertions = [{"assert": f"exit==0", "ok": code == 0, "observed": code}]
    for pattern in step.require:
        hit = re.search(pattern, out) is not None
        assertions.append({"assert": f"stdout matches {pattern!r}", "ok": hit})
    for pattern in step.forbid:
        hit = re.search(pattern, out) is not None
        assertions.append({"assert": f"stdout does not match {pattern!r}", "ok": not hit})

    captured = []
    for pattern in step.expect_files:
        hits = expect_paths(pattern, step, log_dir)
        assertions.append({"assert": f"file present {pattern!r}", "ok": bool(hits)})
        captured += [{"path": str(p), "sha256": sha256(p), "bytes": p.stat().st_size}
                     for p in hits]

    if step.commit_file:
        assertions.append(commit_assertion(step.commit_file, step, log_dir))

    ok = all(a["ok"] for a in assertions)
    record = {"name": step.name, "status": "passed" if ok else "failed",
              "log": log_path.name, "sha256": sha256(log_path), "elapsed_s": elapsed,
              "assertions": assertions}
    if step.expect_files:
        record["artefacts"] = captured
    return record


def commit_assertion(pattern: str, step: Step, log_dir: Path) -> dict:
    """Require the transcript to name the commit the run was produced from.

    A local run records "local" because it has no checkout sha; that is accepted
    outside CI and refused inside it, where the runner always exports one.
    """
    recorded = None
    for path in expect_paths(pattern, step, log_dir):
        try:
            body = json.loads(path.read_text())
        except (OSError, ValueError):
            continue
        value = body.get("commit") if isinstance(body, dict) else None
        if isinstance(value, str) and value:
            recorded = value
            break
    want = git_sha()
    in_ci = bool(os.environ.get("GITHUB_SHA") or os.environ.get("CI"))
    ok = recorded == want or (recorded == "local" and not in_ci)
    return {"assert": f"{Path(pattern).name} commit == {want[:12]}",
            "ok": ok, "observed": recorded}


def expect_paths(pattern: str, step: Step, log_dir: Path) -> list[Path]:
    """Resolve a declared artefact pattern to the files it matched."""
    expanded = pattern.replace("$SVC_STEP_EVIDENCE", str(log_dir.resolve()))
    expanded = os.path.expandvars(os.path.expanduser(expanded))
    path = Path(expanded)
    if not path.is_absolute():
        path = (step.cwd or REPO) / path
    return sorted(Path(p) for p in glob.glob(str(path), recursive=True) if Path(p).is_file())


def run_scenario(sc: Scenario, evidence: Path, strict: bool) -> dict:
    log_dir = evidence / sc.id
    log_dir.mkdir(parents=True, exist_ok=True)

    if sc.platform != platform.system().lower() and sc.platform != "linux":
        return {"id": sc.id, "area": sc.area, "status": "skipped-platform",
                "detail": f"requires {sc.platform}", "steps": []}

    steps = [run_step(step, log_dir, i) for i, step in enumerate(sc.steps, 1)]
    statuses = [s["status"] for s in steps]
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
    return {"id": sc.id, "area": sc.area, "status": status, "intent": sc.intent,
            "proves": sc.proves, "cannot_prove": sc.cannot_prove, "steps": steps}


def main() -> int:
    ap = argparse.ArgumentParser(description="Run the Mainnet-like simulation matrix")
    ap.add_argument("--tier", choices=[FAST, SLOW, WINDOWS, "all"], default=None)
    ap.add_argument("--only", default="", help="comma-separated scenario ids")
    ap.add_argument("--evidence-dir", default="")
    ap.add_argument("--strict", action="store_true",
                    help="treat a missing prerequisite as a failure")
    ap.add_argument("--list", action="store_true")
    args = ap.parse_args()

    selected = SCENARIOS
    if args.only:
        wanted = {s.strip() for s in args.only.split(",") if s.strip()}
        selected = [s for s in SCENARIOS if s.id in wanted or s.area in wanted]
        unknown = wanted - {s.id for s in SCENARIOS} - {s.area for s in SCENARIOS}
        if unknown:
            print(f"unknown scenario id(s): {', '.join(sorted(unknown))}", file=sys.stderr)
            return 2
    tier = args.tier or (None if args.list else FAST)
    if tier not in (None, "all") and not args.only:
        selected = [s for s in selected if s.tier == tier]

    if args.list:
        for s in selected:
            print(f"{s.id:46} {s.area:3} {s.tier:7} {s.platform:7} {s.intent}")
        return 0

    evidence = Path(args.evidence_dir) if args.evidence_dir else REPO / "artifacts" / f"sim-{args.tier or FAST}"
    evidence.mkdir(parents=True, exist_ok=True)
    (evidence / "environment.txt").write_text(
        f"git_sha={git_sha()}\n"
        f"platform={platform.platform()}\n"
        f"python={platform.python_version()}\n"
        f"go={subprocess.run(['go', 'version'], capture_output=True, text=True).stdout.strip() if have('go') else 'absent'}\n"
        f"date_utc={time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())}\n"
        f"tier={args.tier or FAST} strict={args.strict}\n"
    )

    results = []
    for sc in selected:
        print(f"== {sc.id} ({sc.area})", flush=True)
        result = run_scenario(sc, evidence, args.strict)
        results.append(result)
        print(f"   {result['status']}", flush=True)
        for step in result["steps"]:
            print(f"   - {step['name']}: {step['status']}", flush=True)
            for a in step["assertions"]:
                if not a["ok"]:
                    print(f"     FAILED {a['assert']} observed={a.get('observed')}", flush=True)

    report = build_report(args.tier or FAST, args.strict, results)
    (evidence / "results.json").write_text(json.dumps(report, indent=2, sort_keys=True) + "\n")
    write_manifest(evidence)

    print(json.dumps(report["summary"], sort_keys=True))
    print(f"evidence: {evidence}")
    return 0 if report["summary"].get("failed", 0) == 0 else 1


if __name__ == "__main__":
    sys.exit(main())
