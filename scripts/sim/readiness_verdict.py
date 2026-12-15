#!/usr/bin/env python3
"""Combine the simulation matrix and the adversarial exercise into one verdict.

The two runs answer different questions. The matrix shows which Mainnet-like
behaviour reproduces on this host; the adversarial exercise shows which attack
classes the code refuses and which findings stay open. Neither closes a gate.

This tool merges both artefacts, keeps `REPO`, `REAL-WORLD` and `FOUNDER-AUTH`
evidence apart, and reports `mainnet_ready` only when no launch blocker remains.

It fails closed on its inputs: an empty matrix or an empty attack list is
rejected instead of read as "nothing failed", and a status this tool does not
know blocks the verdict instead of being ignored.
An `untested` or `external` finding is a launch blocker: a repository change
cannot close it.

Usage:
  python3 scripts/sim/readiness_verdict.py \\
      --matrix results.json --adversarial findings.json --out artifacts/readiness
"""

from __future__ import annotations

import argparse
import json
import sys
import time
from pathlib import Path

# A scenario or attack passes only when it says so. Every other status either
# blocks or is a documented non-pass; a status this file does not know about
# blocks, so a new or misspelled status cannot turn a broken run into a pass.
PASS_STATUS = "passed"
NOT_A_PASS = ("skipped-platform", "skipped-prereq", "partial-prereq", "skipped-tier")


TIERS = ("fast", "slow", "windows")


def tier_coverage(matrix: dict, windows: dict | None = None) -> dict:
    """Name the tiers that actually ran, so a partial verdict cannot be read as a full one.

    `matrix.py` records the tier it was asked for at the top of `results.json`.
    An artifact that records no tier proves no coverage: it may come from a run
    before the field existed, and guessing its tier would let a fast run stand in
    for a strict one.
    """
    ran, unnamed = [], []
    for label, doc in (("matrix", matrix), ("windows matrix", windows)):
        if doc is None:
            continue
        tier = str(doc.get("tier", "")).strip()
        if tier in TIERS:
            ran.append(tier)
        else:
            unnamed.append(label)
    return {
        "tiers_ran": sorted(set(ran)),
        "tiers_missing": [t for t in TIERS if t not in ran],
        "unnamed_artifacts": unnamed,
    }


def is_blocking(status: str) -> bool:
    return status != PASS_STATUS and status not in NOT_A_PASS


def load(path: str) -> dict:
    return json.loads(Path(path).read_text())


def provenance(name: str, doc: dict, expect: str) -> str:
    """Return the commit a matrix came from and refuse a mixed or unknown head.

    The Linux and Windows artefacts of one verdict must come from one commit.
    A verdict that cannot name its commit cannot be attached to a head, so an
    unknown commit is refused whenever the caller asked for a specific one.
    """
    sha = str(doc.get("git_sha", "")).strip()
    if expect:
        if not sha:
            raise ValueError(f"{name} records no git_sha; cannot prove it came from {expect}")
        if sha != expect:
            raise ValueError(f"{name} came from {sha}, not {expect}")
    return sha or "unknown"


def matrix_summary(matrix: dict) -> dict:
    """Read matrix.py results, which list scenarios under `results`."""
    scenarios = matrix.get("scenarios") or matrix.get("results") or []
    if not scenarios:
        raise ValueError("the matrix contains no scenarios; an empty artifact is not a pass")
    counts: dict[str, int] = {}
    for sc in scenarios:
        counts[sc.get("status", "unknown")] = counts.get(sc.get("status", "unknown"), 0) + 1
    windows = [sc for sc in scenarios if sc.get("id", "").startswith("S14")]
    return {
        "scenarios": scenarios,
        "counts": counts,
        "windows": [
            {"id": sc["id"], "status": sc["status"], "detail": scenario_detail(sc)}
            for sc in windows
        ],
    }


WINDOWS_SCENARIO_PREFIX = "S14"


def merge_windows_results(base: dict, windows: dict) -> dict:
    """Fold a Windows runner's matrix into the Linux one, scenario by scenario.

    The Linux run reports a Windows-only scenario as `skipped-platform`. Keeping
    that entry when a real Windows result exists would understate coverage, so a
    scenario present in both is taken from the Windows run.
    """
    scenarios = windows.get("scenarios") or windows.get("results") or []
    if not scenarios:
        raise ValueError("the Windows matrix contains no scenarios")
    if not any(sc.get("id", "").startswith(WINDOWS_SCENARIO_PREFIX) for sc in scenarios):
        raise ValueError(f"the Windows matrix contains no {WINDOWS_SCENARIO_PREFIX} scenario")
    win_ids = {sc["id"] for sc in scenarios}
    base_scenarios = base.get("scenarios") or base.get("results") or []
    merged = [sc for sc in base_scenarios if sc.get("id") not in win_ids]
    merged += [dict(sc, source="windows") for sc in scenarios]
    return {**base, "results": merged, "windows_git_sha": windows.get("git_sha", "")}


def scenario_detail(sc: dict) -> str:
    """Name the steps that did not pass, so the verdict says what is missing."""
    bad = [st.get("name", "?") for st in sc.get("steps", []) if st.get("status") != "passed"]
    return "; ".join(bad) if bad else sc.get("detail", "")


def adversarial_summary(adv: dict) -> dict:
    attacks = adv.get("attacks", [])
    if not attacks:
        raise ValueError("the adversarial results contain no attacks; an empty artifact is not a pass")
    return {
        "attacks": attacks,
        "findings": adv.get("findings", []),
        "launch_blockers": adv.get("launch_blockers", []),
        "counts": {
            "passed": sum(1 for a in attacks if a.get("status") == PASS_STATUS),
            "failed": sum(1 for a in attacks if is_blocking(a.get("status", "unknown"))),
            "not_a_pass": sum(1 for a in attacks if a.get("status") in NOT_A_PASS),
        },
    }


def verdict(matrix: dict, adv: dict) -> dict:
    m = matrix_summary(matrix)
    a = adversarial_summary(adv)
    repo_failures = [sc["id"] for sc in m["scenarios"] if is_blocking(sc.get("status", "unknown"))]
    repo_failures += [f"A{x['id']}" for x in a["attacks"] if is_blocking(x.get("status", "unknown"))]
    blockers = a["launch_blockers"]
    return {
        "matrix": m["counts"],
        "matrix_scenarios": m["scenarios"],
        "windows_package": m["windows"],
        "adversarial": a["counts"],
        "attacks": a["attacks"],
        "findings": a["findings"],
        "repo_failures": repo_failures,
        "launch_blockers": blockers,
        "mainnet_ready": not repo_failures and not blockers,
        "evidence_classes": {
            "REPO": "executed in this repository on this host",
            "REAL-WORLD": "independent validators, external audit, custody or network evidence",
            "FOUNDER-AUTH": "a founder decision or signature",
        },
    }


def write_markdown(path: Path, v: dict) -> None:
    lines = ["# Combined readiness verdict", "",
             "Generated by `scripts/sim/readiness_verdict.py` from the simulation matrix and the "
             "adversarial exercise. Simulation and repository tests only. This is not an audit, not "
             "operator evidence, not custody evidence and not a founder authorization.", "",
             f"`mainnet_ready: {str(v['mainnet_ready']).lower()}`", ""]
    prov = v.get("provenance")
    if prov:
        lines += [f"Commit: `{prov['matrix_git_sha']}`"
                  + (f" (windows `{prov['windows_git_sha']}`)" if prov.get("windows_git_sha") else "")
                  + (f" (adversarial `{prov['adversarial_git_sha']}`)"
                     if prov.get("adversarial_git_sha") not in (None, "", "unknown") else "")
                  + f", generated {prov['generated_utc']}", ""]
    cov = v.get("coverage")
    if cov:
        lines += ["## Tier coverage", ""]
        lines += [f"Tiers that ran: {', '.join(f'`{t}`' for t in cov['tiers_ran']) or 'none'}."]
        if cov["tiers_missing"]:
            lines += [f"Tiers that did not run: {', '.join(f'`{t}`' for t in cov['tiers_missing'])}. "
                      "A tier that did not run is not a pass and is not covered by this verdict."]
        if cov["unnamed_artifacts"]:
            lines += [f"Artifacts that record no tier: {', '.join(cov['unnamed_artifacts'])}. "
                      "An artifact with no tier proves no coverage."]
        if "slow" in cov["tiers_missing"]:
            lines += ["", "The strict tiers (`slow`) run only on `workflow_dispatch`. "
                          "S11, S12 and S13 are therefore absent from a verdict built from a "
                          "pull-request run."]
        lines += [""]
    lines += [
             "## Simulation matrix", "",
             "| Status | Count |", "|---|---|"]
    for status, count in sorted(v["matrix"].items()):
        lines.append(f"| {status} | {count} |")
    lines += ["", "### Windows package scenario", ""]
    src = v.get("windows_matrix")
    if src:
        lines += [f"Merged from a Windows runner: `{src['path']}` "
                  f"({src['scenarios']} scenario(s), {src['passed']} passed).", ""]
    if v["windows_package"]:
        lines += ["| Scenario | Status | Detail |", "|---|---|---|"]
        for sc in v["windows_package"]:
            lines.append(f"| {sc['id']} | {sc['status']} | {sc.get('detail', '')} |")
        if all(sc["status"] in NOT_A_PASS for sc in v["windows_package"]):
            lines += ["", "The Windows package scenario did not run here. It needs a Windows runner; "
                          "a Linux host reports `skipped-platform`, which is not a pass."]
    else:
        lines += ["No Windows scenario was present in the matrix results."]
    lines += ["", "## Adversarial exercise", "",
              "| Status | Count |", "|---|---|"]
    for status, count in sorted(v["adversarial"].items()):
        lines.append(f"| {status} | {count} |")
    lines += ["", "| Attack | Severity | Result |", "|---|---|---|"]
    for atk in v["attacks"]:
        lines.append(f"| {atk['id']} {atk['name']} | {atk['severity']} | {atk['status']} |")
    lines += ["", "## Launch blockers", ""]
    if v["launch_blockers"]:
        lines += ["These stay blockers until real evidence exists. No repository change closes them.", "",
                  "| ID | Severity | Status | Reason | Evidence class |", "|---|---|---|---|---|"]
        for b in v["launch_blockers"]:
            cls = "REAL-WORLD" if b["status"] in ("untested", "external") else "REPO"
            lines.append(f"| {b['id']} | {b['severity']} | {b['status']} | {b['reason']} | {cls} |")
    else:
        lines += ["None recorded by this run. That is not a statement about the network."]
    lines += ["", "## Repository failures", ""]
    if v["repo_failures"]:
        lines += [f"- {f}" for f in v["repo_failures"]]
    else:
        lines += ["None. Every matrix scenario and attack class that ran here passed."]
    lines += ["", "## What this verdict cannot establish", "",
              "- Independent validators and operator separation (`REAL-WORLD`).",
              "- An external security audit and an independent verifier (`REAL-WORLD`).",
              "- Custody, legal and treasury evidence (`REAL-WORLD`).",
              "- Founder signatures, approved parameters and the Mainnet GO (`FOUNDER-AUTH`).",
              "- Any behaviour of a public network: none is running.", ""]
    path.write_text("\n".join(lines))


def main() -> int:
    ap = argparse.ArgumentParser(description="Combine matrix and adversarial evidence")
    ap.add_argument("--matrix", required=True, help="results.json from scripts/sim/matrix.py")
    ap.add_argument("--adversarial", required=True, help="findings.json from scripts/sim/adversarial.py")
    ap.add_argument("--out", default="readiness-verdict", help="output directory")
    ap.add_argument("--allow-blockers", action="store_true",
                    help="exit 0 even while a real-world launch blocker remains")
    ap.add_argument("--windows-matrix", default="",
                    help="results.json from a Windows runner, merged over the base matrix")
    ap.add_argument("--require-windows", action="store_true",
                    help="exit 2 when no Windows scenario is present")
    ap.add_argument("--require-tier", action="append", default=[], choices=TIERS,
                    help="exit 2 unless this tier ran in the supplied artifacts")
    ap.add_argument("--expect-commit", default="",
                    help="exit 2 unless every matrix records this git_sha; also refuses mixed heads")
    args = ap.parse_args()

    matrix = load(args.matrix)
    windows_meta = None
    windows_sha = ""
    if args.windows_matrix:
        try:
            windows = load(args.windows_matrix)
            scenarios = windows.get("scenarios") or windows.get("results") or []
            windows_sha = provenance("the windows matrix", windows, args.expect_commit)
            matrix = merge_windows_results(matrix, windows)
        except (OSError, json.JSONDecodeError, ValueError) as exc:
            print(f"windows matrix unusable: {exc}", file=sys.stderr)
            return 2
        windows_meta = {"path": args.windows_matrix, "scenarios": len(scenarios),
                        "passed": sum(1 for sc in scenarios if sc.get("status") == "passed"),
                        "git_sha": windows_sha}
    if args.require_windows and not windows_meta:
        print("--require-windows needs --windows-matrix", file=sys.stderr)
        return 2

    try:
        matrix_sha = provenance("the matrix", matrix, args.expect_commit)
        if windows_sha and matrix_sha != windows_sha:
            raise ValueError(f"the matrix came from {matrix_sha} and the windows matrix from "
                             f"{windows_sha}; a verdict must not mix heads")
        adv = load(args.adversarial)
        adv_sha = provenance("the adversarial findings", adv, args.expect_commit)
        for name, sha in (("the windows matrix", windows_sha), ("the adversarial findings", adv_sha)):
            if sha not in ("", "unknown") and sha != matrix_sha:
                raise ValueError(f"the matrix came from {matrix_sha} and {name} from {sha}; "
                                 "a verdict must not mix heads")
        v = verdict(matrix, adv)
    except (OSError, json.JSONDecodeError, ValueError) as exc:
        print(f"verdict input unusable: {exc}", file=sys.stderr)
        return 2
    v["provenance"] = {"matrix_git_sha": matrix_sha,
                       "windows_git_sha": windows_sha,
                       "adversarial_git_sha": adv_sha,
                       "expected_git_sha": args.expect_commit,
                       "generated_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())}
    if windows_meta:
        v["windows_matrix"] = windows_meta
    v["coverage"] = tier_coverage(matrix, windows if args.windows_matrix else None)
    absent = [t for t in args.require_tier if t not in v["coverage"]["tiers_ran"]]
    if absent:
        print(f"verdict input incomplete: no {', '.join(absent)} tier in the supplied artifacts; "
              f"tiers that ran: {', '.join(v['coverage']['tiers_ran']) or 'none'}",
              file=sys.stderr)
        return 2
    out = Path(args.out)
    out.mkdir(parents=True, exist_ok=True)
    (out / "READINESS-VERDICT.json").write_text(json.dumps(v, indent=2) + "\n")
    write_markdown(out / "READINESS-VERDICT.md", v)
    print(json.dumps({"mainnet_ready": v["mainnet_ready"],
                      "repo_failures": len(v["repo_failures"]),
                      "launch_blockers": len(v["launch_blockers"]),
                      "tiers_ran": v["coverage"]["tiers_ran"],
                      "tiers_missing": v["coverage"]["tiers_missing"],
                      "matrix": v["matrix"],
                      "adversarial": v["adversarial"]}))
    if v["repo_failures"]:
        return 1
    if v["launch_blockers"] and not args.allow_blockers:
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
