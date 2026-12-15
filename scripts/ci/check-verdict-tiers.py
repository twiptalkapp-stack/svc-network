#!/usr/bin/env python3
"""Check that every readiness verdict requires the tier it was built from.

`scripts/sim/readiness_verdict.py` records which tiers ran and can refuse a
verdict whose inputs lack a tier (`--require-tier`). That flag is only useful if
the workflow passes it: a verdict job that downloads `sim-fast/results.json` and
does not require `fast` will pass on an artifact that records no tier or another
one, and the combined verdict then reads as coverage it does not have.

This tool reads the workflows, never GitHub, so it runs offline and in CI:

  * every step that runs `readiness_verdict.py` must pass `--require-tier`;
  * the tier of the `--matrix` artifact must be one of the required tiers;
  * a `--windows-matrix` input must be required, either by `--require-tier
    windows` or by `--require-windows`.

Usage:
  python3 scripts/ci/check-verdict-tiers.py [--workflow-dir DIR] [--json]

Exit codes: 0 consistent, 1 inconsistent, 2 the check could not run.
"""

from __future__ import annotations

import argparse
import json
import re
import sys
from pathlib import Path

try:
    import yaml
except ModuleNotFoundError:  # pragma: no cover - the message is the test
    print("needs PyYAML (pip install pyyaml); the matrix scripts already require it",
          file=sys.stderr)
    raise SystemExit(2)

REPO = Path(__file__).resolve().parents[2]
# `test_readiness_verdict.py` is the unit test for the script, not a verdict.
VERDICT = re.compile(r"(?<!test_)readiness_verdict\.py")
TIER_IN_PATH = re.compile(r"sim-([a-z]+)")
ARG = {
    "matrix": re.compile(r"--matrix\s+(\S+)"),
    "windows_matrix": re.compile(r"--windows-matrix\s+(\S+)"),
    "require_tier": re.compile(r"--require-tier\s+(\S+)"),
}


def invocations(path: Path) -> list[dict]:
    """Return every readiness_verdict.py invocation in a workflow file."""
    doc = yaml.safe_load(path.read_text()) or {}
    out = []
    for job_id, job in (doc.get("jobs") or {}).items():
        for step in job.get("steps") or []:
            run = step.get("run")
            if not isinstance(run, str) or not VERDICT.search(run):
                continue
            joined = re.sub(r"\\\s*\n\s*", " ", run)
            out.append({
                "workflow": path.name,
                "job": job.get("name") or job_id,
                "matrix": (ARG["matrix"].search(joined) or [None, ""])[1],
                "windows_matrix": (ARG["windows_matrix"].search(joined) or [None, ""])[1],
                "require_tier": ARG["require_tier"].findall(joined),
                "require_windows": "--require-windows" in joined,
            })
    return out


def tier_of(artifact: str) -> str:
    """Return the tier an artifact path names, or an empty string."""
    for part in artifact.split("/"):
        found = TIER_IN_PATH.fullmatch(part)
        if found:
            return found.group(1)
    return ""


def check(workflow_dir: Path) -> dict:
    found = []
    for path in sorted(workflow_dir.glob("*.y*ml")):
        found.extend(invocations(path))
    if not found:
        raise ValueError(f"no step in {workflow_dir} runs readiness_verdict.py")
    problems = []
    for inv in found:
        where = f"{inv['workflow']} job `{inv['job']}`"
        if not inv["require_tier"]:
            problems.append(f"{where} passes no --require-tier, so a verdict can "
                            f"pass on an artifact that records no tier")
        tier = tier_of(inv["matrix"])
        if not tier:
            problems.append(f"{where} has no --matrix path that names a tier")
        elif tier not in inv["require_tier"]:
            problems.append(f"{where} does not require the `{tier}` tier of the "
                            f"artifact it reads")
        if inv["windows_matrix"]:
            windows_tier = tier_of(inv["windows_matrix"])
            if not (inv["require_windows"] or windows_tier in inv["require_tier"]):
                problems.append(f"{where} reads a Windows matrix but requires neither "
                                f"--require-windows nor --require-tier {windows_tier or 'windows'}")
    return {"invocations": found, "problems": problems}


def main() -> int:
    ap = argparse.ArgumentParser(description="Check the verdict tier requirements")
    ap.add_argument("--workflow-dir", default=str(REPO / ".github/workflows"))
    ap.add_argument("--json", action="store_true", help="print the result as JSON")
    args = ap.parse_args()

    try:
        result = check(Path(args.workflow_dir))
    except (OSError, ValueError, yaml.YAMLError) as exc:
        print(f"cannot check the verdict tiers: {exc}", file=sys.stderr)
        return 2

    if args.json:
        print(json.dumps(result, indent=2, sort_keys=True))
    else:
        for inv in result["invocations"]:
            print(f"{inv['workflow']} job `{inv['job']}`: matrix "
                  f"`{tier_of(inv['matrix']) or 'none'}`, required "
                  f"{', '.join(inv['require_tier']) or 'nothing'}")
        for problem in result["problems"]:
            print(f"  PROBLEM {problem}")
    if result["problems"]:
        return 1
    print("VERDICT TIER CHECK PASSED")
    return 0


if __name__ == "__main__":
    sys.exit(main())
