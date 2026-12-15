#!/usr/bin/env python3
"""Tests for the adversarial exercise's inventory and its gate.

The exercise is only useful if a failed check cannot be reported as a pass and
if an unproven claim cannot be reported as closed. These tests pin both rules.
"""

from __future__ import annotations

import unittest

import adversarial
import matrix


class AttackInventoryTests(unittest.TestCase):
    def test_ids_are_unique_and_numbered(self):
        ids = [a.id for a in adversarial.ATTACKS]
        self.assertEqual(len(ids), len(set(ids)))
        for attack_id in ids:
            self.assertRegex(attack_id, r"^A\d{2}$")

    def test_every_attack_names_a_goal_and_its_limit(self):
        for a in adversarial.ATTACKS:
            self.assertIn(a.severity, adversarial.SEVERITIES, a.id)
            self.assertTrue(a.goal.strip(), a.id)
            self.assertTrue(a.establishes.strip(), a.id)
            self.assertTrue(a.cannot_establish.strip(), a.id)
            self.assertIn(a.tier, (matrix.FAST, matrix.SLOW), a.id)

    def test_every_attack_has_at_least_one_check(self):
        for a in adversarial.ATTACKS:
            self.assertTrue(a.checks, a.id)

    def test_step_logs_fit_the_filesystem(self):
        for a in adversarial.ATTACKS:
            for i, step in enumerate(a.checks, 1):
                name = matrix.log_name(i, step)
                self.assertRegex(name, r"^[A-Za-z0-9._-]+$", a.id)
                self.assertLessEqual(len(name), 64, a.id)

    def test_slow_attacks_are_not_marked_fast(self):
        for a in adversarial.ATTACKS:
            if any("run_devnet.py" in " ".join(c.cmd) for c in a.checks):
                self.assertEqual(a.tier, matrix.SLOW, a.id)


class ReportTests(unittest.TestCase):
    def test_findings_record_the_commit_and_the_tier(self):
        doc = adversarial.build_report("fast", "a" * 40, [], [], [])
        self.assertEqual(doc["git_sha"], "a" * 40)
        self.assertEqual(doc["tier"], "fast")
        self.assertIn("date_utc", doc)
        self.assertIn("platform", doc)

    def test_findings_count_failures_from_the_results(self):
        results = [{"id": "A01", "status": "passed"}, {"id": "A02", "status": "failed"}]
        doc = adversarial.build_report("slow", "b" * 40, results, [], [])
        self.assertEqual(doc["summary"], {"failed": 1, "passed": 1, "launch_blockers": 0})


class FindingTests(unittest.TestCase):
    def test_ids_are_unique(self):
        ids = [f["id"] for f in adversarial.FINDINGS]
        self.assertEqual(len(ids), len(set(ids)))

    def test_every_finding_is_typed(self):
        for f in adversarial.FINDINGS:
            self.assertIn(f["status"], adversarial.FINDING_STATUSES, f["id"])
            self.assertIn(f["severity"], adversarial.SEVERITIES, f["id"])
            self.assertIn(f["attack"], {a.id for a in adversarial.ATTACKS} | {"all"}, f["id"])
            self.assertTrue(f["title"].strip(), f["id"])

    def test_closed_findings_name_evidence_and_a_retest(self):
        for f in adversarial.FINDINGS:
            if f["status"] in ("fixed", "mitigated"):
                self.assertTrue(f.get("evidence", "").strip(), f["id"])
                self.assertTrue(f.get("retest", "").strip(), f["id"])

    def test_unproven_findings_say_why_they_cannot_be_closed(self):
        for f in adversarial.FINDINGS:
            if f["status"] in ("untested", "external"):
                self.assertTrue(f.get("blocking_reason", "").strip(), f["id"])

    def test_a_mitigated_finding_states_its_residual_risk(self):
        for f in adversarial.FINDINGS:
            if f["status"] == "mitigated":
                self.assertTrue(f.get("residual", "").strip(), f["id"])


class ObservedFindingTests(unittest.TestCase):
    def test_a_failed_attack_becomes_an_open_finding(self):
        results = [{"id": "A99", "name": "probe", "severity": "high", "status": "failed",
                    "goal": "g", "checks": [{"name": "c", "status": "failed"}],
                    "establishes": "e", "cannot_establish": "n"}]
        findings = adversarial.observed_findings(results, [])
        self.assertEqual(len(findings), 1)
        self.assertEqual(findings[0]["status"], "open")
        self.assertEqual(findings[0]["severity"], "high")

    def test_a_skipped_tier_is_not_a_finding(self):
        results = [{"id": "A99", "name": "probe", "severity": "high", "status": "skipped-tier",
                    "goal": "g", "checks": [], "establishes": "e", "cannot_establish": "n"}]
        self.assertEqual(adversarial.observed_findings(results, []), [])

    def test_carried_findings_are_not_mutated(self):
        known = [{"id": "ADV-999", "attack": "A01", "severity": "low", "status": "untested",
                  "title": "t", "blocking_reason": "r"}]
        findings = adversarial.observed_findings([], known)
        findings[0]["status"] = "open"
        self.assertEqual(known[0]["status"], "untested")


class GateTests(unittest.TestCase):
    def test_open_high_finding_fails_the_run(self):
        findings = [{"id": "X", "severity": "high", "status": "open"}]
        self.assertEqual(adversarial.gate_exit(findings, ("critical", "high"), 0), 1)

    def test_open_low_finding_does_not_fail_a_high_threshold(self):
        findings = [{"id": "X", "severity": "low", "status": "open"}]
        self.assertEqual(adversarial.gate_exit(findings, ("critical", "high"), 0), 0)

    def test_closed_and_unproven_findings_do_not_fail_the_run(self):
        findings = [
            {"id": "X", "severity": "high", "status": "fixed"},
            {"id": "Y", "severity": "high", "status": "mitigated"},
            {"id": "Z", "severity": "high", "status": "untested"},
            {"id": "W", "severity": "high", "status": "external"},
        ]
        self.assertEqual(adversarial.gate_exit(findings, ("critical", "high"), 0), 0)

    def test_any_failed_check_fails_the_run(self):
        self.assertEqual(adversarial.gate_exit([], ("critical", "high"), 1), 1)

    def test_launch_blockers_include_untested_and_external(self):
        findings = [
            {"id": "FIXED", "severity": "high", "status": "fixed"},
            {"id": "MITIGATED", "severity": "medium", "status": "mitigated"},
            {"id": "UNTESTED", "severity": "medium", "status": "untested"},
            {"id": "EXTERNAL", "severity": "high", "status": "external"},
            {"id": "OPEN", "severity": "high", "status": "open"},
        ]
        ids = [f["id"] for f in adversarial.launch_blockers(findings)]
        self.assertEqual(ids, ["UNTESTED", "EXTERNAL", "OPEN"])

    def test_external_high_review_stays_a_launch_blocker(self):
        """The carried ADV-005 finding is high and external: it cannot pass."""
        findings = [f for f in adversarial.FINDINGS if f["id"] == "ADV-005"]
        self.assertTrue(findings, "ADV-005 must stay in the carried findings")
        self.assertEqual(findings[0]["severity"], "high")
        self.assertEqual(findings[0]["status"], "external")
        self.assertEqual(adversarial.launch_blockers(findings), findings)
        self.assertEqual(adversarial.gate_exit(findings, ("critical", "high"), 0,
                                               require_launch_clear=True), 1)

    def test_untested_medium_stays_a_launch_blocker(self):
        findings = [f for f in adversarial.FINDINGS if f["id"] == "ADV-004"]
        self.assertTrue(findings, "ADV-004 must stay in the carried findings")
        self.assertEqual(findings[0]["severity"], "medium")
        self.assertEqual(findings[0]["status"], "untested")
        self.assertEqual(adversarial.gate_exit(findings, ("critical", "high"), 0,
                                               require_launch_clear=True), 1)

    def test_launch_clear_mode_passes_when_every_finding_is_closed(self):
        findings = [
            {"id": "X", "severity": "high", "status": "fixed"},
            {"id": "Y", "severity": "medium", "status": "mitigated"},
        ]
        self.assertEqual(adversarial.gate_exit(findings, ("critical", "high"), 0,
                                               require_launch_clear=True), 0)

    def test_default_mode_is_not_failed_by_a_real_world_blocker(self):
        findings = [{"id": "X", "severity": "high", "status": "external"}]
        self.assertEqual(adversarial.gate_exit(findings, ("critical", "high"), 0), 0)


if __name__ == "__main__":
    unittest.main(verbosity=2)
