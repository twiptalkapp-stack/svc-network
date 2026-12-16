"""F4 is decided; what remains is implementation, not a choice.

The approved allocation is 2,500,000,000 founder SVC (25%) over 48 monthly
tranches with no cliff, and 500,000,000 other-founder SVC over 24 months. The
founder approved the cadence on 2026-12-16: calendar-month UTC. Fixed 30-day
intervals are no longer an option; they survive only as this build's behaviour
until the manifest binds the approved cadence.

Every document that states F4 must say all of that, and none may reopen it.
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
    "docs/DECISION-REGISTER.md",
]

CONFLICTING_COUNTS = ["36 monthly", "60 monthly", "72 monthly"]

# A document that still offers the cadence as a choice has not recorded the
# 2026-12-16 decision.
STALE_OPEN_CHOICE = [
    "founder selects the cadence",
    "fixed 30-day intervals from genesis, or calendar-month",
    "or calendar-month UTC with month-end clamping",
]


class F4Consistency(unittest.TestCase):
    def test_every_f4_document_states_the_approved_allocation(self) -> None:
        for name in DOCS:
            text = (ROOT / name).read_text()
            self.assertIn("48 monthly", text, f"{name} does not state the approved 48 monthly tranches")
            self.assertIn("500,000,000", text, f"{name} does not state the other-founder allocation")

    def test_every_f4_document_records_the_approved_cadence(self) -> None:
        for name in DOCS:
            text = (ROOT / name).read_text()
            self.assertIn("calendar-month UTC", text, f"{name} does not record the approved cadence")
            self.assertIn("2026-12-16", text, f"{name} does not record the decision date")

    def test_no_document_still_offers_the_cadence_as_an_open_choice(self) -> None:
        for name in DOCS:
            text = (ROOT / name).read_text()
            for phrase in STALE_OPEN_CHOICE:
                self.assertNotIn(phrase, text, f"{name} still treats the cadence as open: {phrase}")

    def test_the_f4_pack_has_no_unapproved_cadence_left(self) -> None:
        text = (ROOT / "docs/GATE-ACTION-PACKS.md").read_text()
        start = text.index("## F4")
        end = text.index("## F5")
        section = text[start:end]
        self.assertNotIn("Still unapproved", section, "the F4 pack still lists an unapproved cadence")
        self.assertIn("calendar-month UTC", section)

    def test_the_action_pack_says_the_tranche_count_is_not_open(self) -> None:
        text = (ROOT / "docs/GATE-ACTION-PACKS.md").read_text()
        self.assertIn("The tranche count is not open", text)

    def test_no_document_proposes_a_different_tranche_count(self) -> None:
        for name in DOCS:
            text = (ROOT / name).read_text()
            for phrase in CONFLICTING_COUNTS:
                self.assertNotIn(phrase, text, f"{name} appears to reopen the approved tranche count: {phrase}")

    def test_the_decision_evidence_exists_and_names_the_gate(self) -> None:
        text = (ROOT / "docs/evidence/2026-12-16-founder-f4-cadence/DECISION.md").read_text()
        self.assertIn("Gate | F4", text)
        self.assertIn("calendar-month UTC", text)
        self.assertIn("48 monthly tranches, no cliff", text)


if __name__ == "__main__":
    sys.exit(unittest.main())
