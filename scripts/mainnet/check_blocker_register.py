#!/usr/bin/env python3
"""Check the authoritative Mainnet blocker register for internal consistency.

This is an offline check. It does not contact GitHub, read secrets or change
state. It verifies the fixed denominators, required columns, status counts,
percentage arithmetic and referenced repository paths in
docs/MAINNET-BLOCKER-REGISTER.md.

Exit code 0 means the register is internally consistent. It does not mean any
launch gate is satisfied.
"""
from __future__ import annotations

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
REGISTER = ROOT / "docs" / "MAINNET-BLOCKER-REGISTER.md"
ACTION_PACKAGES = ROOT / "docs" / "MAINNET-BLOCKER-ACTION-PACKAGES.md"
DECISION_REGISTER = ROOT / "docs" / "DECISION-REGISTER.md"
POLICY_DECISION = (
    ROOT
    / "docs"
    / "evidence"
    / "2026-12-13-founder-seven-blocker-policy"
    / "DECISION.md"
)
POLICY_ID = "F-POLICY-2026-12-13"

SOFTWARE_IDS = 25
NON_SOFTWARE_IDS = 13
OPTIONAL_IDS = 10
CLASS_COUNTS = {
    "Founder decision": 6,
    "Repository-admin": 1,
    "Physical/validator": 2,
    "External third-party assurance": 2,
    "Operations": 2,
}
STATUS_COUNTS = {"CLOSED": 0, "PREPARED": 6, "BLOCKED": 7}
BLOCKED_IDS = {"F1", "F2", "F3", "F5", "F6", "E2", "O1"}
PREPARED_IDS = {"F4", "R1", "P1", "P2", "E1", "O2"}
PACKAGE_HEADING_RE = re.compile(r"^### ([FRPEO]\d+)\b", re.MULTILINE)

PATH_RE = re.compile(r"`((?:docs|scripts|node|config)/[^`\s]+)`")


def fail(message: str) -> None:
    print(f"FAIL: {message}", file=sys.stderr)
    raise SystemExit(1)


def split_row(line: str) -> list[str]:
    return [part.strip() for part in line.strip().strip("|").split("|")]


def section(text: str, heading: str, next_heading: str) -> str:
    start = text.index(heading)
    end = text.index(next_heading, start)
    return text[start:end]


def table_rows(text: str, prefix: str) -> list[list[str]]:
    return [
        split_row(line)
        for line in text.splitlines()
        if line.startswith(f"| {prefix}") and "|" in line
    ]


def check_arithmetic(text: str) -> None:
    required = [
        "25 / 25 = 1.0000 = **100.0%**",
        "0 / 13 = 0.0000 = **0.0%**",
        "No composite percentage is claimed",
    ]
    lowered = text.lower()
    for phrase in required:
        if phrase.lower() not in lowered:
            fail(f"missing arithmetic statement: {phrase}")


def check_non_software(rows: list[list[str]]) -> None:
    if len(rows) != NON_SOFTWARE_IDS:
        fail(f"expected {NON_SOFTWARE_IDS} non-software rows, found {len(rows)}")

    class_counts: dict[str, int] = {}
    status_counts = {"CLOSED": 0, "PREPARED": 0, "BLOCKED": 0}
    seen: set[str] = set()
    for row in rows:
        if len(row) != 9:
            fail(f"row {row[0]} has {len(row)} columns, expected 9")
        ident, klass, blocker, acceptance, evidence, dependency, owner, remote, status = row
        if ident in seen:
            fail(f"duplicate id {ident}")
        seen.add(ident)
        if not all((ident, blocker, acceptance, evidence, dependency, owner, remote, status)):
            fail(f"row {ident} has an empty required field")
        if klass not in CLASS_COUNTS:
            fail(f"row {ident} has unknown class {klass!r}")
        class_counts[klass] = class_counts.get(klass, 0) + 1
        upper = status.upper()
        if upper.startswith("CLOSED"):
            status_counts["CLOSED"] += 1
        elif upper.startswith("PREPARED"):
            status_counts["PREPARED"] += 1
        elif upper.startswith("BLOCKED"):
            status_counts["BLOCKED"] += 1
        else:
            fail(f"row {ident} has unknown status {status!r}")
        if not remote.startswith(("Yes", "No", "Partially")):
            fail(f"row {ident} has unclear remotely-executable value {remote!r}")

    if class_counts != CLASS_COUNTS:
        fail(f"class counts {class_counts} != {CLASS_COUNTS}")
    if status_counts != STATUS_COUNTS:
        fail(f"status counts {status_counts} != {STATUS_COUNTS}")


def check_software(rows: list[list[str]]) -> None:
    if len(rows) != SOFTWARE_IDS:
        fail(f"expected {SOFTWARE_IDS} software rows, found {len(rows)}")
    expected = [f"S{i:02d}" for i in range(1, SOFTWARE_IDS + 1)]
    seen = [row[0] for row in rows]
    if seen != expected:
        fail(f"software ids are not S01-S25 in order: {seen}")
    for row in rows:
        if len(row) != 5:
            fail(f"row {row[0]} has {len(row)} columns, expected 5")
        if row[2] != "VERIFIED":
            fail(f"software gate {row[0]} is {row[2]}, expected VERIFIED")
        if not row[3] or not row[4]:
            fail(f"software gate {row[0]} is missing a field")


def check_optional(rows: list[list[str]]) -> None:
    if len(rows) != OPTIONAL_IDS:
        fail(f"expected {OPTIONAL_IDS} optional rows, found {len(rows)}")
    expected = [f"B{i:02d}" for i in range(1, OPTIONAL_IDS + 1)]
    seen = [row[0] for row in rows]
    if seen != expected:
        fail(f"optional ids are not B01-B10 in order: {seen}")
    for row in rows:
        if len(row) != 5:
            fail(f"row {row[0]} has {len(row)} columns, expected 5")
        if not row[2] or not row[3] or not row[4]:
            fail(f"optional item {row[0]} is missing a field")


def check_paths(text: str) -> None:
    missing = []
    for token in PATH_RE.findall(text):
        token = token.rstrip(".,;:")
        if any(ch in token for ch in "*<>{}") or " " in token:
            continue
        if not (ROOT / token).exists():
            missing.append(token)
    if missing:
        fail(f"referenced paths do not exist: {sorted(set(missing))}")


def check_action_packages() -> None:
    if not ACTION_PACKAGES.is_file():
        fail(f"action packages not found: {ACTION_PACKAGES}")
    text = ACTION_PACKAGES.read_text()

    total_row = "| **Total** | **13** | **13** | **6** | **7** |"
    if total_row not in text:
        fail("action packages total row does not show 13 = 6 PREPARED + 7 BLOCKED")

    blocked_section = section(
        text,
        "## 4. Blocked action packages (7)",
        "## 5. Prepared action packages (6)",
    )
    prepared_section = section(
        text,
        "## 5. Prepared action packages (6)",
        "## 6. Remotely executable work in this round",
    )
    blocked = set(PACKAGE_HEADING_RE.findall(blocked_section))
    prepared = set(PACKAGE_HEADING_RE.findall(prepared_section))
    if blocked != BLOCKED_IDS:
        fail(f"blocked action packages {sorted(blocked)} != {sorted(BLOCKED_IDS)}")
    if prepared != PREPARED_IDS:
        fail(f"prepared action packages {sorted(prepared)} != {sorted(PREPARED_IDS)}")

    if "Blocked IDs: `F1, F2, F3, F5, F6, E2, O1`." not in text:
        fail("blocked ID list is missing or does not match the register")
    if "Prepared IDs: `F4, R1, P1, P2, E1, O2`." not in text:
        fail("prepared ID list is missing or does not match the register")


def check_policy_approval() -> None:
    if not POLICY_DECISION.is_file():
        fail(f"policy decision not found: {POLICY_DECISION}")
    policy = POLICY_DECISION.read_text()
    for required in (
        POLICY_ID,
        "Explicit non-approvals",
        "Remaining founder decisions by blocker",
    ):
        if required not in policy:
            fail(f"policy decision missing {required!r}")
    for ident in BLOCKED_IDS:
        if f"### {ident} - remaining" not in policy:
            fail(f"policy decision missing remaining decisions for {ident}")
    lowered = policy.lower()
    for phrase in (
        "does not approve",
        "numeric",
        "custody",
        "genesis time",
        "signing threshold",
        "activation time",
        "production key",
        "deployment",
        "launch",
    ):
        if phrase not in lowered:
            fail(f"policy decision missing non-approval phrase {phrase!r}")

    packages = ACTION_PACKAGES.read_text()
    summary = section(
        packages,
        "## 0. Seven blocked blockers - execution summary",
        "## 1. Count reconciliation",
    )
    rows = (
        table_rows(summary, "F")
        + table_rows(summary, "E")
        + table_rows(summary, "O")
    )
    ids = [row[0] for row in rows]
    if set(ids) != BLOCKED_IDS:
        fail(f"seven-row summary ids {sorted(set(ids))} != {sorted(BLOCKED_IDS)}")
    for row in rows:
        if len(row) != 7:
            fail(f"seven-row summary {row[0]} has {len(row)} columns, expected 7")
        if not all(row[1:]):
            fail(f"seven-row summary {row[0]} has an empty required field")

    register = REGISTER.read_text()
    if "Founder working policy approval (2026-12-13)" not in register:
        fail("register does not record the working policy approval")
    if "docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md" not in register:
        fail("register does not reference the policy decision record")

    decisions = DECISION_REGISTER.read_text()
    if POLICY_ID not in decisions:
        fail("decision register does not record the policy decision ID")
    if "Founder working policy approval (2026-12-13)" not in decisions:
        fail("decision register does not record the working policy approval")


def main() -> int:
    if not REGISTER.is_file():
        fail(f"register not found: {REGISTER}")
    text = REGISTER.read_text()

    check_arithmetic(text)
    blocker_section = section(
        text,
        "## 3. Non-software hard launch blockers",
        "## 4. Software launch-minimum gates",
    )
    software_section = section(
        text,
        "## 4. Software launch-minimum gates",
        "## 5. Optional post-launch items",
    )
    optional_section = section(
        text,
        "## 5. Optional post-launch items",
        "## 6. Current-state reconciliation",
    )
    non_software = []
    for prefix in ("F", "R", "P", "E", "O"):
        non_software.extend(table_rows(blocker_section, prefix))
    check_non_software(non_software)
    check_software(table_rows(software_section, "S"))
    check_optional(table_rows(optional_section, "B"))
    check_action_packages()
    check_policy_approval()
    check_paths(text)

    print("blocker register check PASSED")
    print(f"  software: {SOFTWARE_IDS}/{SOFTWARE_IDS} VERIFIED")
    print(f"  non-software: {NON_SOFTWARE_IDS} rows, 0 CLOSED, 6 PREPARED, 7 BLOCKED")
    print(f"  optional: {OPTIONAL_IDS} rows, excluded from launch readiness")
    print("  action packages: 7 blocked + 6 prepared, IDs match the register")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
