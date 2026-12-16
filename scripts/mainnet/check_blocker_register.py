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
F1_D1_DECISION = (
    ROOT
    / "docs"
    / "evidence"
    / "2026-12-13-founder-f1-decision-1-policy"
    / "DECISION.md"
)
F1_D2_DECISION = (
    ROOT
    / "docs"
    / "evidence"
    / "2026-12-13-founder-f1-decision-2-policy"
    / "DECISION.md"
)
F1_D1_ID = "F1-D1-2026-12-13"
F1_D2_ID = "F1-D2-2026-12-13"
F1_D3_DECISION = (
    ROOT
    / "docs"
    / "evidence"
    / "2026-12-13-founder-f1-address-format-option-a"
    / "DECISION.md"
)
F1_D3_ID = "F1-D3-2026-12-13"
CUSTODY_DOC = ROOT / "docs" / "MAINNET-ALLOCATION-CUSTODY.md"
WALLET_DOC = ROOT / "docs" / "WALLET.md"
F2_PACKAGE = ROOT / "docs" / "F2-STAKING-DECISION-PACKAGE.md"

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
STATUS_COUNTS = {"CLOSED": 0, "PREPARED": 5, "BLOCKED": 7, "POST-LAUNCH": 1}
BLOCKED_IDS = {"F1", "F2", "F3", "F5", "F6", "E2", "O1"}
PREPARED_IDS = {"F4", "R1", "P1", "P2", "O2"}
POST_LAUNCH_IDS = {"E1"}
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
        "0 / 12 = 0.0000 = **0.0%**",
        "No composite percentage is claimed",
    ]
    lowered = text.lower()
    for phrase in required:
        if phrase.lower() not in lowered:
            fail(f"missing arithmetic statement: {phrase}")


def check_denominator_wording(text: str) -> None:
    """The 12 and the 13 must never be confused again.

    Twelve pre-launch items are the hard-blocker denominator; thirteen is the
    row count once the post-launch E1 is included. A previous revision said the
    denominator was fixed at 13, which contradicted section 1, the ledger, the
    matrix and the action packs.
    """
    required = [
        "The non-software hard-blocker denominator is fixed at **12** pre-launch",
        "the tracked non-software total is\n  **13** = 12 pre-launch + 1 post-launch",
    ]
    for phrase in required:
        if phrase not in text:
            fail(f"missing denominator statement: {phrase!r}")
    if "non-software hard-blocker denominator is fixed at **13**" in text:
        fail("the register calls 13 the hard-blocker denominator; 12 is the denominator, 13 is the row count")


def check_non_software(rows: list[list[str]]) -> None:
    if len(rows) != NON_SOFTWARE_IDS:
        fail(f"expected {NON_SOFTWARE_IDS} non-software rows, found {len(rows)}")

    class_counts: dict[str, int] = {}
    status_counts = {"CLOSED": 0, "PREPARED": 0, "BLOCKED": 0, "POST-LAUNCH": 0}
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
        elif upper.startswith("POST-LAUNCH"):
            status_counts["POST-LAUNCH"] += 1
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

    total_row = "| **Total** | **13** | **13** | **5** | **7** | **1** |"
    if total_row not in text:
        fail("action packages total row does not show 13 = 5 PREPARED + 7 BLOCKED + 1 POST-LAUNCH")

    blocked_section = section(
        text,
        "## 4. Blocked action packages (7)",
        "## 5. Prepared action packages (5)",
    )
    prepared_section = section(
        text,
        "## 5. Prepared action packages (5)",
        "## 6. Post-launch action packages (1)",
    )
    post_section = section(
        text,
        "## 6. Post-launch action packages (1)",
        "## 7. Remotely executable work in this round",
    )
    blocked = set(PACKAGE_HEADING_RE.findall(blocked_section))
    prepared = set(PACKAGE_HEADING_RE.findall(prepared_section))
    if blocked != BLOCKED_IDS:
        fail(f"blocked action packages {sorted(blocked)} != {sorted(BLOCKED_IDS)}")
    if prepared != PREPARED_IDS:
        fail(f"prepared action packages {sorted(prepared)} != {sorted(PREPARED_IDS)}")
    post = set(PACKAGE_HEADING_RE.findall(post_section))
    if post != POST_LAUNCH_IDS:
        fail(f"post-launch action packages {sorted(post)} != {sorted(POST_LAUNCH_IDS)}")

    if "Blocked IDs: `F1, F2, F3, F5, F6, E2, O1`." not in text:
        fail("blocked ID list is missing or does not match the register")
    if "Prepared IDs: `F4, R1, P1, P2, O2`." not in text:
        fail("prepared ID list is missing or does not match the register")
    if "Post-launch IDs: `E1`." not in text:
        fail("post-launch ID list is missing or does not match the register")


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


def check_f1_decisions() -> None:
    for path, ident in (
        (F1_D1_DECISION, F1_D1_ID),
        (F1_D2_DECISION, F1_D2_ID),
    ):
        if not path.is_file():
            fail(f"F1 decision not found: {path}")
        text = path.read_text()
        normalized = " ".join(text.split()).lower()
        if ident not in text:
            fail(f"F1 decision missing ID {ident}")
        for phrase in (
            "policy only",
            "four separate allocation",
            "500,000,000",
            "2,500,000,000",
            "500,000,000",
            "6,500,000,000",
            "no single hot wallet",
            "address-format",
            "network-independent",
            "no checksum",
            "unresolved",
            "protocol review",
            "does not approve",
            "production",
        ):
            if phrase.lower() not in normalized:
                fail(f"{ident} missing phrase {phrase!r}")
        if re.search(r"\bsvc[0-9a-f]{40}\b", text):
            fail(f"{ident} contains a production-shaped address")

    d1 = " ".join(F1_D1_DECISION.read_text().split()).lower()
    for phrase in (
        "multi-party custody",
        "protocol-vested",
        "distribution authority",
        "protocol distribution",
    ):
        if phrase.lower() not in d1:
            fail(f"{F1_D1_ID} missing custody phrase {phrase!r}")

    d2 = " ".join(F1_D2_DECISION.read_text().split()).lower()
    for phrase in (
        "three independent custodians",
        "at least two approvals",
        "48-month vesting",
        "documented distribution authorization",
        "protocol-controlled distribution",
        "not administrator-controlled",
        "2-of-3",
        "intended policy",
        "technical and security validation",
    ):
        if phrase.lower() not in d2:
            fail(f"{F1_D2_ID} missing custody phrase {phrase!r}")

    decisions = " ".join(DECISION_REGISTER.read_text().split())
    for required in (
        F1_D1_ID,
        F1_D2_ID,
        "F1 decision 1",
        "F1 decision 2",
        "three independent custodians",
        "at least two approvals",
        "unresolved",
        "protocol review",
    ):
        if required not in decisions:
            fail(f"decision register missing F1 decision phrase {required!r}")

    packages = " ".join(ACTION_PACKAGES.read_text().split())
    for required in (
        F1_D1_ID,
        F1_D2_ID,
        "three independent custodians",
        "at least two approvals",
        "address-format",
    ):
        if required not in packages:
            fail(f"action packages missing F1 decision phrase {required!r}")

    register = REGISTER.read_text()
    f1_rows = [line for line in register.splitlines() if line.startswith("| F1 |")]
    if not f1_rows:
        fail("register has no F1 row")
    f1_row = f1_rows[0]
    for required in ("F1 decision 1", "F1 decision 2", "BLOCKED"):
        if required not in f1_row:
            fail(f"F1 register row missing {required!r}")

    custody = " ".join(CUSTODY_DOC.read_text().split()).lower()
    for required in (
        "three independent custodians",
        "at least two approvals",
        "2-of-3",
        "address-format risk",
        "unresolved",
        "protocol review",
    ):
        if required.lower() not in custody:
            fail(f"custody doc missing F1 phrase {required!r}")

    wallet = " ".join(WALLET_DOC.read_text().split()).lower()
    for required in ("Unresolved risk", "protocol review"):
        if required.lower() not in wallet:
            fail(f"wallet doc missing address-format phrase {required!r}")


def check_f1_address_decision() -> None:
    if not F1_D3_DECISION.is_file():
        fail(f"F1 address-format decision not found: {F1_D3_DECISION}")
    text = F1_D3_DECISION.read_text()
    normalized = " ".join(text.split()).lower().replace("*", "")
    if F1_D3_ID not in text:
        fail(f"F1 address-format decision missing ID {F1_D3_ID}")
    for phrase in (
        "option a",
        "policy only",
        "retain",
        "no checksum",
        "off-chain safeguards",
        "visual fingerprint",
        "full-address confirmation",
        "active-network banner",
        "independently verified allocation addresses",
        "does not approve",
        "protocol or address encoding",
        "f1 remains blocked",
        "not eliminated",
        "no composite percentage is claimed",
    ):
        if phrase not in normalized:
            fail(f"{F1_D3_ID} missing phrase {phrase!r}")
    if re.search(r"\bsvc[0-9a-f]{40}\b", text):
        fail(f"{F1_D3_ID} contains a production-shaped address")

    decisions = " ".join(DECISION_REGISTER.read_text().split())
    if F1_D3_ID not in decisions or "F1 decision 3" not in decisions:
        fail("decision register does not record F1 decision 3")

    packages = " ".join(ACTION_PACKAGES.read_text().split())
    if F1_D3_ID not in packages:
        fail("action packages do not record F1 decision 3")

    for doc, label in ((CUSTODY_DOC, "custody doc"), (WALLET_DOC, "wallet doc")):
        if F1_D3_ID not in " ".join(doc.read_text().split()):
            fail(f"{label} does not record {F1_D3_ID}")

    register = REGISTER.read_text()
    f1_rows = [line for line in register.splitlines() if line.startswith("| F1 |")]
    if not f1_rows or "F1 decision 3" not in f1_rows[0]:
        fail("F1 register row does not record F1 decision 3")


def check_f2_package() -> None:
    if not F2_PACKAGE.is_file():
        fail(f"F2 decision package not found: {F2_PACKAGE}")
    text = F2_PACKAGE.read_text()
    normalized = " ".join(text.split()).lower().replace("*", "")
    for required in (
        "proposal only",
        "no value in this document is approved",
        "f2 remains blocked",
        "structural blocker",
        "unique operator",
        "liquid",
        "self-bond funder",
        "min_self_bond",
        "unbonding_seconds",
        "evidence_max_age_seconds",
        "slash_double_sign_bps",
        "slash_downtime_bps",
        "jail_seconds",
        "downtime_window_blocks",
        "max_downtime_blocks",
        "power_scale",
        "epoch_blocks",
        "commission",
        "zero inflation",
    ):
        if required not in normalized:
            fail(f"F2 package missing {required!r}")
    if re.search(r"\bsvc[0-9a-f]{40}\b", text):
        fail("F2 package contains a production-shaped address")

    packages = " ".join(ACTION_PACKAGES.read_text().split())
    if "docs/F2-STAKING-DECISION-PACKAGE.md" not in packages:
        fail("action packages do not reference the F2 decision package")
    register = REGISTER.read_text()
    f2_rows = [line for line in register.splitlines() if line.startswith("| F2 |")]
    if not f2_rows:
        fail("register has no F2 row")
    if "docs/F2-STAKING-DECISION-PACKAGE.md" not in f2_rows[0]:
        fail("F2 register row does not reference the decision package")
    if "BLOCKED" not in f2_rows[0]:
        fail("F2 register row is not BLOCKED")


def main() -> int:
    if not REGISTER.is_file():
        fail(f"register not found: {REGISTER}")
    text = REGISTER.read_text()

    check_arithmetic(text)
    check_denominator_wording(text)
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
    check_f1_decisions()
    check_f1_address_decision()
    check_f2_package()
    check_paths(text)

    print("blocker register check PASSED")
    print(f"  software: {SOFTWARE_IDS}/{SOFTWARE_IDS} VERIFIED")
    print(f"  non-software: {NON_SOFTWARE_IDS} rows, 0 CLOSED, 5 PREPARED, 7 BLOCKED, 1 POST-LAUNCH")
    print(f"  optional: {OPTIONAL_IDS} rows, excluded from launch readiness")
    print("  action packages: 7 blocked + 5 prepared + 1 post-launch, IDs match the register")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
