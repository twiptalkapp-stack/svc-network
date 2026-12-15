#!/usr/bin/env python3
"""Check the launch blocker ledger for management consistency.

Offline. Does not contact GitHub, read secrets or change state.

Fails when a launch-critical row is missing a field, carries an open-ended
status, is UNASSIGNED without an assignment deadline, uses a date that does not
parse, is marked CLOSED without an evidence path that exists, when the counts
table disagrees with the rows, or when a hard gate from
docs/launch-blockers-baseline.txt is downgraded.

Exit code 0 means the ledger is internally consistent. It does not mean any
launch gate is satisfied.
"""
from __future__ import annotations

import argparse
import datetime as dt
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
LEDGER = ROOT / "docs" / "LAUNCH-BLOCKER-LEDGER.md"
BASELINE = ROOT / "docs" / "launch-blockers-baseline.txt"
REGISTER = ROOT / "docs" / "MAINNET-BLOCKER-REGISTER.md"
REGISTER_CLASSES = {
    "Founder decision",
    "Repository-admin",
    "Physical/validator",
    "External third-party assurance",
    "Operations",
}

COLUMNS = [
    "ID",
    "Severity",
    "Requirement (exact)",
    "Owner (role)",
    "Owner state",
    "Assignment deadline",
    "Deliverable",
    "Closure test",
    "Depends on",
    "Evidence location",
    "Target",
    "Escalation",
    "Repository work?",
    "Status",
]
ROW_RE = re.compile(r"^\|\s*((?:F|R|P|E|O)\d+)\s*\|\s*(HARD_GATE|POST_LAUNCH)\s*\|")
DATE_RE = re.compile(r"^\d{4}-\d{2}-\d{2}$")
SEVERITIES = {"HARD_GATE", "POST_LAUNCH"}
OWNER_STATES = {"ASSIGNED", "UNASSIGNED"}
STATUSES = {"OPEN", "PREPARED", "BLOCKED", "CLOSED"}
OPEN_ENDED = ("tbd", "to be decided", "asap", "in progress", "ongoing", "open-ended", "unknown")
def register_ids(path: Path) -> dict[str, str]:
    """The register fixes the denominator; this ledger may not invent an ID."""
    if not path.is_file():
        fail(f"register not found: {path}")
    found: dict[str, str] = {}
    for line in path.read_text().splitlines():
        if not line.startswith("|"):
            continue
        values = cells(line)
        if len(values) < 3 or values[1] not in REGISTER_CLASSES:
            continue
        ident = values[0]
        status = values[-1]
        found[ident] = "POST_LAUNCH" if status.upper().startswith("POST-LAUNCH") else "HARD_GATE"
    if not found:
        fail(f"{path} has no non-software blocker rows")
    return found


def fail(message: str) -> None:
    print(f"FAIL: {message}", file=sys.stderr)
    raise SystemExit(1)


def cells(line: str) -> list[str]:
    return [c.strip() for c in line.strip().strip("|").split("|")]


def parse_date(value: str, field: str, ident: str) -> dt.date:
    if not DATE_RE.match(value):
        fail(f"{ident}: {field} is not YYYY-MM-DD: {value!r}")
    try:
        return dt.date.fromisoformat(value)
    except ValueError:
        fail(f"{ident}: {field} is not a real date: {value!r}")


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description="check the launch blocker ledger")
    parser.add_argument("--ledger", default=str(LEDGER))
    parser.add_argument("--baseline", default=str(BASELINE))
    parser.add_argument("--root", default=str(ROOT))
    parser.add_argument("--register", default=str(REGISTER))
    parser.add_argument(
        "--strict",
        action="store_true",
        help="fail when a row is past its target date and not CLOSED",
    )
    args = parser.parse_args(argv)

    ledger = Path(args.ledger)
    root = Path(args.root)
    if not ledger.is_file():
        fail(f"ledger not found: {ledger}")
    text = ledger.read_text()
    lines = text.splitlines()

    header_date = None
    for line in lines:
        if line.startswith("Date: "):
            header_date = parse_date(line.split(":", 1)[1].strip(), "Date", "ledger")
            break
    if header_date is None:
        fail("ledger has no 'Date: YYYY-MM-DD' line")

    header = next((c for c in lines if c.startswith("| ID | Severity |")), None)
    if header is None:
        fail("ledger has no table header starting with '| ID | Severity |'")
    if cells(header) != COLUMNS:
        fail(f"header columns {cells(header)} != expected {COLUMNS}")

    rows: dict[str, dict[str, str]] = {}
    for line in lines:
        if not ROW_RE.match(line):
            continue
        values = cells(line)
        if len(values) != len(COLUMNS):
            fail(f"{values[0]}: {len(values)} columns, expected {len(COLUMNS)}")
        row = dict(zip(COLUMNS, values))
        ident = row["ID"]
        if ident in rows:
            fail(f"{ident} appears twice")
        rows[ident] = row

    expected = register_ids(Path(args.register))
    if set(rows) != set(expected):
        missing = sorted(set(expected) - set(rows))
        extra = sorted(set(rows) - set(expected))
        fail(f"row set mismatch against the register; missing {missing}, unexpected {extra}")
    for ident, severity in expected.items():
        if rows[ident]["Severity"] != severity:
            fail(f"{ident}: ledger severity {rows[ident]['Severity']} != register {severity}")

    for ident, row in rows.items():
        for column in COLUMNS:
            value = row[column]
            if column == "Depends on":
                continue
            if not value or value == "—":
                if column in {"Owner (role)", "Owner state", "Requirement (exact)",
                              "Deliverable", "Closure test", "Evidence location",
                              "Target", "Escalation", "Repository work?", "Status",
                              "Severity"}:
                    fail(f"{ident}: {column} is empty")
        if row["Severity"] not in SEVERITIES:
            fail(f"{ident}: severity {row['Severity']!r} not in {sorted(SEVERITIES)}")
        if row["Owner state"] not in OWNER_STATES:
            fail(f"{ident}: owner state {row['Owner state']!r} not in {sorted(OWNER_STATES)}")
        if row["Status"] not in STATUSES:
            fail(f"{ident}: status {row['Status']!r} not in {sorted(STATUSES)}")
        lowered = " ".join(row.values()).lower()
        for phrase in OPEN_ENDED:
            if phrase in lowered:
                fail(f"{ident}: contains open-ended wording {phrase!r}")

        target = parse_date(row["Target"], "Target", ident)
        if target < header_date:
            if args.strict and row["Status"] != "CLOSED":
                fail(f"{ident}: past its target {target} and not CLOSED")
            print(f"OVERDUE: {ident} target {target} status {row['Status']}", file=sys.stderr)

        if row["Owner state"] == "UNASSIGNED":
            if not DATE_RE.match(row["Assignment deadline"]):
                fail(f"{ident}: UNASSIGNED without an assignment deadline")
            deadline = parse_date(row["Assignment deadline"], "Assignment deadline", ident)
            if deadline > target:
                fail(f"{ident}: assignment deadline {deadline} is after the target {target}")

        if row["Status"] == "CLOSED":
            paths = re.findall(r"`([^`]+)`", row["Evidence location"])
            if not paths:
                fail(f"{ident}: CLOSED without an evidence path")
            for path in paths:
                if not (root / path).exists():
                    fail(f"{ident}: CLOSED evidence path does not exist: {path}")

    baseline = Path(args.baseline)
    if not baseline.is_file():
        fail(f"baseline not found: {baseline}")
    required_hard = {
        line.strip()
        for line in baseline.read_text().splitlines()
        if line.strip() and not line.startswith("#")
    }
    for ident in sorted(required_hard):
        if ident not in rows:
            fail(f"baseline hard gate {ident} is missing from the ledger")
        if rows[ident]["Severity"] != "HARD_GATE":
            fail(f"baseline hard gate {ident} was downgraded to {rows[ident]['Severity']}")

    hard = sum(1 for r in rows.values() if r["Severity"] == "HARD_GATE")
    post = sum(1 for r in rows.values() if r["Severity"] == "POST_LAUNCH")
    closed = sum(1 for r in rows.values() if r["Status"] == "CLOSED")
    expected_counts = {
        "| HARD_GATE |": hard,
        "| POST_LAUNCH |": post,
        "| Total |": len(rows),
    }
    for prefix, want in expected_counts.items():
        line = next((l for l in lines if l.startswith(prefix)), None)
        if line is None:
            fail(f"counts table has no {prefix!r} row")
        got = cells(line)[1]
        if got != str(want):
            fail(f"counts row {prefix!r} says {got}, rows give {want}")
    closed_line = next((l for l in lines if l.startswith("| Total |")), None)
    if cells(closed_line)[2] != str(closed):
        fail(f"closed count {cells(closed_line)[2]} != {closed}")

    for line in lines:
        if re.match(r"^\| 20\d\d-\d\d-\d\d \|", line):
            parse_date(cells(line)[0], "Milestone date", "milestone")

    print(f"launch ledger: {len(rows)} rows, {hard} hard gates, {post} post-launch, {closed} closed")
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))
