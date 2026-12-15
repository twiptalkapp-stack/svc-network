#!/usr/bin/env python3
"""Check that the documented required status checks can actually report.

`docs/GITHUB-BRANCH-PROTECTION.md` tells the repository administrator which
contexts to require on `main` before Mainnet. A context that no pull-request run
produces can never report, and requiring it would block every merge; a renamed
job would silently stop matching. Neither is visible by reading the document,
because the document and the workflows drift apart.

This tool compares the document with the workflows:

  * every documented context must be the `name:` of a job in one of the
    workflows the document names;
  * every documented context must run on `pull_request`, so it reports on a PR;
  * the fenced list and the ruleset JSON payload in the document must agree.

It reads the document, never GitHub, so it runs offline and in CI.

Usage:
  python3 scripts/ci/check-required-contexts.py [--doc PATH] [--json]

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
DEFAULT_DOC = REPO / "docs/GITHUB-BRANCH-PROTECTION.md"

WORKFLOW_HEADING = "### Required status checks"
DOCUMENTED_WORKFLOWS = re.compile(r"`\.github/workflows/([A-Za-z0-9._-]+\.ya?ml)`")
FENCE = re.compile(r"```[a-z]*\n(.*?)```", re.S)
PAYLOAD_CONTEXT = re.compile(r'\{"context":\s*"([^"]+)"\}')


def documented(doc: str) -> tuple[list[str], list[str], list[str]]:
    """Return the fenced context list, the payload contexts and the workflow files."""
    start = doc.find(WORKFLOW_HEADING)
    if start < 0:
        raise ValueError(f"the document has no `{WORKFLOW_HEADING}` section")
    section = doc[start:]
    fence = FENCE.search(section)
    if not fence:
        raise ValueError("the required-status-checks section has no fenced list")
    contexts = [line.strip() for line in fence.group(1).splitlines() if line.strip()]
    workflows = sorted(set(DOCUMENTED_WORKFLOWS.findall(section)))
    if not workflows:
        raise ValueError("the required-status-checks section names no workflow files")
    payload = PAYLOAD_CONTEXT.findall(doc)
    return contexts, payload, workflows


def jobs(path: Path) -> list[dict]:
    """Return each job's name and whether it runs on pull_request."""
    doc = yaml.safe_load(path.read_text()) or {}
    triggers = doc.get(True) if True in doc else doc.get("on")
    if isinstance(triggers, str):
        triggers = [triggers]
    trigger_names = set(triggers or {})
    out = []
    for job_id, job in (doc.get("jobs") or {}).items():
        condition = str(job.get("if", ""))
        # A job gated on a dispatch-only event never reports on a pull request.
        dispatch_only = "workflow_dispatch" in condition and "pull_request" not in condition
        out.append({
            "job_id": job_id,
            "name": job.get("name") or job_id,
            "workflow": path.name,
            "runs_on_pr": "pull_request" in trigger_names and not dispatch_only,
        })
    return out


def check(doc_text: str, workflow_dir: Path) -> dict:
    contexts, payload, workflows = documented(doc_text)
    if not contexts:
        raise ValueError("the documented context list is empty")
    produced: dict[str, list[dict]] = {}
    for name in workflows:
        for job in jobs(workflow_dir / name):
            produced.setdefault(job["name"], []).append(job)
    problems = []
    for context in contexts:
        found = produced.get(context)
        if not found:
            problems.append(f"`{context}` is documented but no job in "
                            f"{', '.join(workflows)} is named that")
        elif not any(j["runs_on_pr"] for j in found):
            problems.append(f"`{context}` is documented but only runs on "
                            f"workflow_dispatch, so it never reports on a pull request")
    missing_from_payload = [c for c in contexts if c not in payload]
    if missing_from_payload:
        problems.append("the ruleset payload is missing: " + ", ".join(missing_from_payload))
    extra_in_payload = [c for c in payload if c not in contexts]
    if extra_in_payload:
        problems.append("the ruleset payload lists undocumented contexts: "
                        + ", ".join(extra_in_payload))
    return {
        "contexts": contexts,
        "payload": payload,
        "workflows": workflows,
        "problems": problems,
    }


def main() -> int:
    ap = argparse.ArgumentParser(description="Check the documented required status checks")
    ap.add_argument("--doc", default=str(DEFAULT_DOC))
    ap.add_argument("--workflow-dir", default=str(REPO / ".github/workflows"))
    ap.add_argument("--json", action="store_true", help="print the result as JSON")
    args = ap.parse_args()

    try:
        result = check(Path(args.doc).read_text(), Path(args.workflow_dir))
    except (OSError, ValueError, yaml.YAMLError) as exc:
        print(f"cannot check the required contexts: {exc}", file=sys.stderr)
        return 2

    if args.json:
        print(json.dumps(result, indent=2, sort_keys=True))
    else:
        print(f"{len(result['contexts'])} documented contexts, "
              f"{len(result['workflows'])} workflows: {', '.join(result['workflows'])}")
        for problem in result["problems"]:
            print(f"  PROBLEM {problem}")
    if result["problems"]:
        return 1
    print("REQUIRED CONTEXT CHECK PASSED")
    return 0


if __name__ == "__main__":
    sys.exit(main())
