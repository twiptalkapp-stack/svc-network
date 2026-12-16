"""F4 is the cadence only. The allocation is approved and must not drift.

The approved founder allocation is 2,500,000,000 SVC (25%) over 48 monthly
tranches with no cliff, and 500,000,000 other-founder SVC over 24 months. F4
remains open only for the cadence that turns "monthly" into block timestamps:
fixed 30-day UTC or calendar-month UTC. Every document that states F4 must say
so, and none may quietly propose a different tranche count.
"""

import sys
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent

DOCS = [
    "docs/MAINNET-BLOCKER-REGISTER.md",
    "docs/LAUNCH-BLOCKER-MATRIX.md",
    "docs/LAUNCH-BLOCKER-LEDGER.md",
    "docs/MAINNET-GO-DECISION-PACKAGES.md",
    "docs/GATE-ACTION-PACKS.md",
]

CONFLICTING_COUNTS = ["36 monthly", "60 monthly", "72 monthly"]


class F4Consistency(unittest.TestCase):
    def test_every_f4_document_states_the_approved_allocation(self) -> None:
        for name in DOCS:
            text = (ROOT / name).read_text()
            self.assertIn("48 monthly", text, f"{name} does not state the approved 48 monthly tranches")

    def test_every_f4_document_names_the_cadence_as_the_open_choice(self) -> None:
        for name in DOCS:
            text = (ROOT / name).read_text()
            self.assertIn("calendar-month", text, f"{name} does not name the calendar-month cadence")
            self.assertIn("30-day", text, f"{name} does not name the fixed 30-day cadence")

    def test_the_action_pack_says_the_tranche_count_is_not_open(self) -> None:
        text = (ROOT / "docs/GATE-ACTION-PACKS.md").read_text()
        self.assertIn("The tranche count is not open", text)
        self.assertIn("Do not re-open the 48-tranche allocation", text)

    def test_no_document_proposes_a_different_tranche_count(self) -> None:
        for name in DOCS:
            text = (ROOT / name).read_text()
            for phrase in CONFLICTING_COUNTS:
                self.assertNotIn(phrase, text, f"{name} appears to reopen the approved tranche count: {phrase}")

    def test_the_other_founder_vesting_is_24_months(self) -> None:
        text = (ROOT / "docs/MAINNET-BLOCKER-REGISTER.md").read_text()
        self.assertIn("500,000,000 other-founder SVC over 24 months", text)


if __name__ == "__main__":
    sys.exit(unittest.main())
