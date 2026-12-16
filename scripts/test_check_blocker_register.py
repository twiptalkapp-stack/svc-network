"""The register must never call 13 the hard-blocker denominator.

Twelve pre-launch items are the denominator; thirteen is the row count once the
post-launch E1 is added. A revision that said "fixed at 13" contradicted the
register's own section 1, the ledger, the matrix and the action packs.
"""

import io
import sys
import unittest
from contextlib import redirect_stderr
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent / "mainnet"))

import check_blocker_register as register  # noqa: E402


def register_text() -> str:
    return register.REGISTER.read_text()


class DenominatorWording(unittest.TestCase):
    def test_the_current_register_passes(self) -> None:
        register.check_denominator_wording(register_text())

    def test_calling_thirteen_the_denominator_fails(self) -> None:
        broken = register_text().replace(
            "- The non-software hard-blocker denominator is fixed at **12** pre-launch",
            "- The non-software hard-blocker denominator is fixed at **13** items.\n"
            "- The non-software hard-blocker denominator is fixed at **12** pre-launch",
        )
        stderr = io.StringIO()
        with redirect_stderr(stderr), self.assertRaises(SystemExit):
            register.check_denominator_wording(broken)
        self.assertIn("12 is the denominator", stderr.getvalue())

    def test_dropping_the_row_count_statement_fails(self) -> None:
        broken = register_text().replace(
            "the tracked non-software total is\n  **13** = 12 pre-launch + 1 post-launch",
            "the tracked non-software total is not stated",
        )
        with redirect_stderr(io.StringIO()), self.assertRaises(SystemExit):
            register.check_denominator_wording(broken)

    def test_the_register_date_is_not_the_superseded_recheck_date(self) -> None:
        first = register_text().splitlines()[0:4]
        self.assertIn("Date: 2026-12-15", first)
        self.assertTrue(any(line.startswith("Prior recheck: 2026-12-13") for line in first))


if __name__ == "__main__":
    unittest.main()
