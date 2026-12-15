#!/usr/bin/env python3
"""Tests for scripts/mainnet/check_launch_ledger.py.

Each case copies the real ledger and baseline, breaks one rule, and asserts the
checker refuses. Nothing is mocked: the checker runs as a subprocess against
real files.
"""
from __future__ import annotations

import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
CHECKER = ROOT / "scripts" / "mainnet" / "check_launch_ledger.py"
LEDGER = ROOT / "docs" / "LAUNCH-BLOCKER-LEDGER.md"
BASELINE = ROOT / "docs" / "launch-blockers-baseline.txt"


class LedgerCheck(unittest.TestCase):
    def setUp(self) -> None:
        self.tmp = Path(tempfile.mkdtemp())
        self.ledger = self.tmp / "LEDGER.md"
        self.baseline = self.tmp / "baseline.txt"
        shutil.copy(LEDGER, self.ledger)
        shutil.copy(BASELINE, self.baseline)

    def tearDown(self) -> None:
        shutil.rmtree(self.tmp, ignore_errors=True)

    def run_checker(self, *extra: str) -> subprocess.CompletedProcess[str]:
        return subprocess.run(
            [
                sys.executable,
                str(CHECKER),
                "--ledger",
                str(self.ledger),
                "--baseline",
                str(self.baseline),
                "--root",
                str(ROOT),
                *extra,
            ],
            capture_output=True,
            text=True,
        )

    def edit(self, old: str, new: str) -> None:
        text = self.ledger.read_text()
        self.assertIn(old, text)
        self.ledger.write_text(text.replace(old, new, 1))

    def test_real_ledger_passes(self) -> None:
        result = self.run_checker()
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("hard gates", result.stdout)

    def test_missing_field_fails(self) -> None:
        self.edit("| 2026-12-17 | Overdue by 1 day: recorded as a launch blocker | No | PREPARED |",
                  "|  | Overdue by 1 day: recorded as a launch blocker | No | PREPARED |")
        result = self.run_checker()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("Target is empty", result.stderr)

    def test_downgrading_a_baseline_gate_fails(self) -> None:
        self.edit("| F2 | HARD_GATE |", "| F2 | POST_LAUNCH |")
        result = self.run_checker()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("was downgraded", result.stderr)

    def test_unassigned_without_deadline_fails(self) -> None:
        self.edit("| UNASSIGNED | 2026-12-16 |", "| UNASSIGNED | — |")
        result = self.run_checker()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("without an assignment deadline", result.stderr)

    def test_assignment_deadline_after_target_fails(self) -> None:
        self.edit("| UNASSIGNED | 2026-12-16 |", "| UNASSIGNED | 2027-06-01 |")
        result = self.run_checker()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("is after the target", result.stderr)

    def test_open_ended_wording_fails(self) -> None:
        self.edit("Overdue by 1 day: recorded as a launch blocker | No | BLOCKED |",
                  "TBD | No | BLOCKED |")
        result = self.run_checker()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("open-ended wording", result.stderr)

    def test_bad_date_fails(self) -> None:
        self.edit("| 2026-12-19 | Overdue by 1 day: recorded as a launch blocker; A2 implementation",
                  "| 19/12/2026 | Overdue by 1 day: recorded as a launch blocker; A2 implementation")
        result = self.run_checker()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("is not YYYY-MM-DD", result.stderr)

    def test_closed_without_evidence_fails(self) -> None:
        self.edit("| No; physical device and human operator | PREPARED |",
                  "| No; physical device and human operator | CLOSED |")
        result = self.run_checker()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("does not exist", result.stderr)

    def test_counts_mismatch_fails(self) -> None:
        self.edit("| HARD_GATE | 16 | 0 |", "| HARD_GATE | 15 | 0 |")
        result = self.run_checker()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("counts row", result.stderr)

    def test_unknown_status_fails(self) -> None:
        self.edit("| No | BLOCKED |", "| No | IN PROGRESS |")
        result = self.run_checker()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("status", result.stderr)

    def test_strict_mode_fails_on_overdue(self) -> None:
        # The ledger date is fixed; a target in the past with a non-CLOSED status
        # is overdue under --strict.
        self.edit("| 2026-12-17 | Overdue by 1 day: recorded as a launch blocker | No | PREPARED |",
                  "| 2026-12-14 | Overdue by 1 day: recorded as a launch blocker | No | PREPARED |")
        ok = self.run_checker()
        self.assertEqual(ok.returncode, 0, ok.stderr)
        self.assertIn("OVERDUE", ok.stderr)
        strict = self.run_checker("--strict")
        self.assertNotEqual(strict.returncode, 0)

    def test_missing_row_fails(self) -> None:
        text = self.ledger.read_text()
        lines = [l for l in text.splitlines() if not l.startswith("| S-PQ |")]
        self.ledger.write_text("\n".join(lines) + "\n")
        result = self.run_checker()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("row set mismatch", result.stderr)


if __name__ == "__main__":
    unittest.main(verbosity=2)
