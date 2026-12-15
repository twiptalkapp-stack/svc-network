#!/usr/bin/env python3
"""Tests for the verdict tier requirement check.

The check exists so a verdict job cannot pass on an artifact that records no
tier, or on another tier's artifact. Each test pins one way that could happen.
"""

from __future__ import annotations

import importlib.util
import sys
import tempfile
import textwrap
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

_spec = importlib.util.spec_from_file_location(
    "check_verdict_tiers", Path(__file__).resolve().parent / "check-verdict-tiers.py")
cvt = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(cvt)

REPO = Path(__file__).resolve().parents[2]


def workflow(run: str, name: str = "Combined readiness verdict") -> str:
    return ("on:\n  pull_request: {}\njobs:\n  verdict:\n    name: " + name +
            "\n    runs-on: ubuntu-latest\n    steps:\n      - name: Combine\n"
            "        run: |\n" + textwrap.indent(textwrap.dedent(run).strip(), "          ") + "\n")


def verdict(matrix: str, *extra: str) -> str:
    args = [f'--matrix "{matrix}"', *extra,
            '--adversarial "$RUNNER_TEMP/adv/findings.json"', "--out out"]
    return "python3 scripts/sim/readiness_verdict.py " + " ".join(args)


class CheckTests(unittest.TestCase):
    def run_check(self, files: dict[str, str]) -> dict:
        with tempfile.TemporaryDirectory() as tmp:
            tmp = Path(tmp)
            for name, text in files.items():
                (tmp / name).write_text(text)
            return cvt.check(tmp)

    def test_a_verdict_that_requires_its_tier_passes(self):
        result = self.run_check({"ci.yml": workflow(verdict("$RUNNER_TEMP/sim-fast/results.json",
                                                           "--require-tier fast"))})
        self.assertEqual(result["problems"], [])

    def test_a_verdict_without_any_required_tier_is_reported(self):
        result = self.run_check({"ci.yml": workflow(verdict("$RUNNER_TEMP/sim-fast/results.json"))})
        self.assertEqual(len(result["problems"]), 2)
        self.assertIn("passes no --require-tier", result["problems"][0])

    def test_a_verdict_that_requires_another_tier_is_reported(self):
        result = self.run_check({"ci.yml": workflow(verdict("$RUNNER_TEMP/sim-fast/results.json",
                                                           "--require-tier slow"))})
        self.assertEqual(len(result["problems"]), 1)
        self.assertIn("does not require the `fast` tier", result["problems"][0])

    def test_a_windows_matrix_without_a_requirement_is_reported(self):
        run = verdict("$RUNNER_TEMP/sim-slow/results.json", "--require-tier slow",
                      '--windows-matrix "$RUNNER_TEMP/sim-windows/results.json"')
        result = self.run_check({"ci.yml": workflow(run)})
        self.assertEqual(len(result["problems"]), 1)
        self.assertIn("Windows matrix", result["problems"][0])

    def test_require_windows_covers_the_windows_matrix(self):
        run = verdict("$RUNNER_TEMP/sim-slow/results.json", "--require-tier slow",
                      '--windows-matrix "$RUNNER_TEMP/sim-windows/results.json"',
                      "--require-windows")
        result = self.run_check({"ci.yml": workflow(run)})
        self.assertEqual(result["problems"], [])

    def test_a_matrix_path_without_a_tier_is_reported(self):
        result = self.run_check({"ci.yml": workflow(verdict("$RUNNER_TEMP/results.json",
                                                           "--require-tier fast"))})
        self.assertIn("names a tier", result["problems"][0])

    def test_the_unit_test_invocation_is_not_a_verdict(self):
        run = "python3 scripts/sim/test_readiness_verdict.py\n" + verdict(
            "$RUNNER_TEMP/sim-fast/results.json", "--require-tier fast")
        result = self.run_check({"ci.yml": workflow(run)})
        self.assertEqual(len(result["invocations"]), 1)
        self.assertEqual(result["problems"], [])

    def test_a_workflow_without_a_verdict_is_unusable(self):
        with self.assertRaises(ValueError):
            self.run_check({"ci.yml": "on:\n  pull_request: {}\njobs:\n  a:\n    runs-on: x\n"})

    def test_the_repository_workflow_requires_every_tier_it_reads(self):
        result = cvt.check(REPO / ".github/workflows")
        self.assertEqual(result["problems"], [])
        tiers = {inv["job"]: inv["require_tier"] for inv in result["invocations"]}
        self.assertIn("fast", tiers["Readiness verdict (fast tier, every push)"])


if __name__ == "__main__":
    unittest.main()
