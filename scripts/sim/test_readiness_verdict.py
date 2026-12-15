#!/usr/bin/env python3
"""Tests for the combined readiness verdict. No devnet, no node start."""

import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

HERE = Path(__file__).resolve().parent
SCRIPT = HERE / "readiness_verdict.py"
sys.path.insert(0, str(HERE))

import readiness_verdict as rv  # noqa: E402


def matrix_doc(statuses: dict[str, str], windows: str = "skipped-platform") -> dict:
    scenarios = [{"id": k, "status": v, "area": "A1", "detail": ""} for k, v in statuses.items()]
    scenarios.append({"id": "S14-package-lifecycle-windows", "status": windows,
                      "area": "L2", "detail": "requires windows"})
    return {"scenarios": scenarios}


def matrix_run(statuses: dict[str, str], windows: str = "skipped-platform") -> dict:
    """The shape matrix.py actually writes: scenarios under `results`."""
    results = [{"id": k, "status": v, "area": "A1", "steps": []} for k, v in statuses.items()]
    results.append({"id": "S14-package-lifecycle-windows", "status": windows, "area": "E2",
                    "steps": [{"name": "windows package lifecycle", "status": windows}]})
    return {"results": results, "summary": {"passed": 1}}


def adv_doc(attacks: list[dict], blockers: list[dict], git_sha: str = "") -> dict:
    findings = [{"id": b["id"], "severity": b["severity"], "status": b["status"],
                 "title": b["title"], "attack": "all", "blocking_reason": b["reason"]}
                for b in blockers]
    doc = {"attacks": attacks, "findings": findings, "tier": "fast",
           "launch_blockers": blockers, "mainnet_ready": not blockers}
    if git_sha:
        doc["git_sha"] = git_sha
    return doc


PASSED_ATTACK = {"id": "A01", "name": "replay", "severity": "high", "status": "passed"}

EXTERNAL = {"id": "ADV-005", "severity": "high", "status": "external",
            "title": "independent adversarial review", "reason": "REAL-WORLD: external audit."}
UNTESTED = {"id": "ADV-004", "severity": "medium", "status": "untested",
            "title": "sybil resistance", "reason": "REAL-WORLD: real validators."}


class VerdictTests(unittest.TestCase):
    def test_all_green_but_external_review_keeps_mainnet_not_ready(self):
        v = rv.verdict(matrix_doc({"S01-a": "passed"}),
                       adv_doc([{"id": "A01", "name": "n", "severity": "high", "status": "passed"}],
                               [EXTERNAL, UNTESTED]))
        self.assertEqual(v["repo_failures"], [])
        self.assertFalse(v["mainnet_ready"])
        self.assertEqual([b["id"] for b in v["launch_blockers"]], ["ADV-005", "ADV-004"])

    def test_mainnet_ready_only_when_no_blocker_and_no_failure(self):
        v = rv.verdict(matrix_doc({"S01-a": "passed"}),
                       adv_doc([{"id": "A01", "name": "n", "severity": "high", "status": "passed"}], []))
        self.assertTrue(v["mainnet_ready"])

    def test_failed_scenario_is_a_repository_failure(self):
        v = rv.verdict(matrix_doc({"S01-a": "failed"}),
                       adv_doc([{"id": "A01", "name": "n", "severity": "high", "status": "passed"}], []))
        self.assertEqual(v["repo_failures"], ["S01-a"])
        self.assertFalse(v["mainnet_ready"])

    def test_failed_attack_is_a_repository_failure(self):
        v = rv.verdict(matrix_doc({"S01-a": "passed"}),
                       adv_doc([{"id": "A03", "name": "n", "severity": "high", "status": "failed"}], []))
        self.assertEqual(v["repo_failures"], ["AA03"])

    def test_skipped_platform_windows_is_not_a_pass(self):
        v = rv.verdict(matrix_doc({"S01-a": "passed"}, windows="skipped-platform"),
                       adv_doc([PASSED_ATTACK], []))
        self.assertEqual(v["windows_package"][0]["status"], "skipped-platform")
        self.assertIn("skipped-platform", v["matrix"])

    def test_empty_matrix_is_rejected(self):
        with self.assertRaises(ValueError):
            rv.verdict({"scenarios": []}, adv_doc([PASSED_ATTACK], []))

    def test_empty_adversarial_results_are_rejected(self):
        with self.assertRaises(ValueError):
            rv.verdict(matrix_doc({"S01-a": "passed"}), adv_doc([], []))

    def test_unknown_scenario_status_blocks(self):
        v = rv.verdict(matrix_doc({"S01-a": "crashed"}), adv_doc([PASSED_ATTACK], []))
        self.assertFalse(v["mainnet_ready"])
        self.assertIn("S01-a", v["repo_failures"])

    def test_unknown_attack_status_blocks(self):
        v = rv.verdict(matrix_doc({"S01-a": "passed"}),
                       adv_doc([{"id": "A07", "name": "n", "severity": "high", "status": "error"}], []))
        self.assertFalse(v["mainnet_ready"])
        self.assertIn("AA07", v["repo_failures"])

    def test_skipped_tier_is_not_a_repository_failure(self):
        v = rv.verdict(matrix_doc({"S01-a": "passed"}),
                       adv_doc([{"id": "A02", "name": "n", "severity": "high", "status": "skipped-tier"}], []))
        self.assertEqual(v["repo_failures"], [])

    def test_matrix_results_shape_is_counted(self):
        """matrix.py writes `results`, not `scenarios`; a mismatch silently read zero."""
        v = rv.verdict(matrix_run({"S01": "passed", "S02": "failed"}),
                       adv_doc([{"id": "A01", "name": "n", "severity": "high", "status": "passed"}],
                               [EXTERNAL]))
        self.assertEqual(v["matrix"], {"passed": 1, "failed": 1, "skipped-platform": 1})
        self.assertIn("S02", v["repo_failures"])
        self.assertEqual(v["windows_package"][0]["id"], "S14-package-lifecycle-windows")
        self.assertEqual(v["windows_package"][0]["detail"], "windows package lifecycle")

    def test_windows_detail_falls_back_to_the_scenario_detail(self):
        doc = matrix_run({"S01": "passed"})
        doc["results"][-1]["steps"] = []
        doc["results"][-1]["detail"] = "requires windows"
        v = rv.verdict(doc, adv_doc([PASSED_ATTACK], [EXTERNAL]))
        self.assertEqual(v["windows_package"][0]["detail"], "requires windows")

    def test_markdown_states_mainnet_not_ready_and_lists_blockers(self):
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp)
            v = rv.verdict(matrix_doc({"S01-a": "passed"}), adv_doc([PASSED_ATTACK], [EXTERNAL]))
            rv.write_markdown(out / "V.md", v)
            text = (out / "V.md").read_text()
        self.assertIn("`mainnet_ready: false`", text)
        self.assertIn("ADV-005", text)
        self.assertIn("REAL-WORLD", text)
        self.assertIn("not a founder authorization", text)

    def test_cli_exits_non_zero_while_a_blocker_remains(self):
        with tempfile.TemporaryDirectory() as tmp:
            tmp = Path(tmp)
            (tmp / "m.json").write_text(json.dumps(matrix_doc({"S01-a": "passed"})))
            (tmp / "a.json").write_text(json.dumps(adv_doc([PASSED_ATTACK], [EXTERNAL])))
            strict = subprocess.run([sys.executable, str(SCRIPT), "--matrix", str(tmp / "m.json"),
                                     "--adversarial", str(tmp / "a.json"), "--out", str(tmp / "o")],
                                    capture_output=True, text=True, timeout=60)
            self.assertEqual(strict.returncode, 1, strict.stderr)
            relaxed = subprocess.run([sys.executable, str(SCRIPT), "--matrix", str(tmp / "m.json"),
                                      "--adversarial", str(tmp / "a.json"), "--out", str(tmp / "o"),
                                      "--allow-blockers"], capture_output=True, text=True, timeout=60)
            self.assertEqual(relaxed.returncode, 0, relaxed.stderr)
            self.assertTrue((tmp / "o" / "READINESS-VERDICT.md").exists())

    def test_cli_fails_on_a_repository_failure_even_when_blockers_allowed(self):
        with tempfile.TemporaryDirectory() as tmp:
            tmp = Path(tmp)
            (tmp / "m.json").write_text(json.dumps(matrix_doc({"S01-a": "failed"})))
            (tmp / "a.json").write_text(json.dumps(adv_doc([PASSED_ATTACK], [])))
            res = subprocess.run([sys.executable, str(SCRIPT), "--matrix", str(tmp / "m.json"),
                                  "--adversarial", str(tmp / "a.json"), "--out", str(tmp / "o"),
                                  "--allow-blockers"], capture_output=True, text=True, timeout=60)
            self.assertEqual(res.returncode, 1)


class WindowsMergeTests(unittest.TestCase):
    """A Linux `skipped-platform` must not survive a real Windows result."""

    def test_windows_result_replaces_the_linux_placeholder(self):
        base = matrix_run({"S11-a": "passed"}, windows="skipped-platform")
        win = {"results": [{"id": "S14-package-lifecycle-windows", "status": "passed",
                            "area": "E2", "steps": [{"name": "lifecycle", "status": "passed"}]}]}
        v = rv.verdict(rv.merge_windows_results(base, win), adv_doc([PASSED_ATTACK], []))
        self.assertEqual(v["windows_package"][0]["status"], "passed")
        self.assertEqual(v["windows_package"][0]["id"], "S14-package-lifecycle-windows")
        self.assertEqual(v["matrix"], {"passed": 2})

    def test_a_failed_windows_result_is_a_repository_failure(self):
        base = matrix_run({"S11-a": "passed"})
        win = {"results": [{"id": "S14-package-lifecycle-windows", "status": "failed",
                            "area": "E2", "steps": [{"name": "uninstall", "status": "failed"}]}]}
        v = rv.verdict(rv.merge_windows_results(base, win), adv_doc([PASSED_ATTACK], []))
        self.assertIn("S14-package-lifecycle-windows", v["repo_failures"])
        self.assertFalse(v["mainnet_ready"])

    def test_empty_windows_matrix_is_rejected(self):
        with self.assertRaises(ValueError):
            rv.merge_windows_results(matrix_run({"S11-a": "passed"}), {"results": []})

    def test_windows_matrix_without_an_s14_scenario_is_rejected(self):
        with self.assertRaises(ValueError):
            rv.merge_windows_results(matrix_run({"S11-a": "passed"}),
                                     {"results": [{"id": "S01-a", "status": "passed"}]})

    def test_cli_records_the_windows_source_and_requires_it_when_asked(self):
        with tempfile.TemporaryDirectory() as tmp:
            tmp = Path(tmp)
            (tmp / "m.json").write_text(json.dumps(matrix_run({"S11-a": "passed"})))
            (tmp / "w.json").write_text(json.dumps(
                {"results": [{"id": "S14-package-lifecycle-windows", "status": "passed",
                              "steps": []}]}))
            (tmp / "a.json").write_text(json.dumps(adv_doc([PASSED_ATTACK], [])))
            ok = subprocess.run([sys.executable, str(SCRIPT), "--matrix", str(tmp / "m.json"),
                                 "--adversarial", str(tmp / "a.json"),
                                 "--windows-matrix", str(tmp / "w.json"),
                                 "--require-windows", "--out", str(tmp / "o")],
                                capture_output=True, text=True, timeout=60)
            self.assertEqual(ok.returncode, 0, ok.stderr)
            data = json.loads((tmp / "o" / "READINESS-VERDICT.json").read_text())
            self.assertEqual(data["windows_matrix"]["passed"], 1)
            self.assertEqual(data["windows_package"][0]["status"], "passed")
            self.assertIn("Merged from a Windows runner", (tmp / "o" / "READINESS-VERDICT.md").read_text())

            missing = subprocess.run([sys.executable, str(SCRIPT), "--matrix", str(tmp / "m.json"),
                                      "--adversarial", str(tmp / "a.json"),
                                      "--require-windows", "--out", str(tmp / "o2")],
                                     capture_output=True, text=True, timeout=60)
            self.assertEqual(missing.returncode, 2, missing.stderr)
            self.assertIn("--require-windows needs --windows-matrix", missing.stderr)

    def test_cli_rejects_an_empty_matrix_with_exit_2(self):
        with tempfile.TemporaryDirectory() as tmp:
            tmp = Path(tmp)
            (tmp / "m.json").write_text(json.dumps({"scenarios": []}))
            (tmp / "a.json").write_text(json.dumps(adv_doc([PASSED_ATTACK], [])))
            res = subprocess.run([sys.executable, str(SCRIPT), "--matrix", str(tmp / "m.json"),
                                  "--adversarial", str(tmp / "a.json"), "--out", str(tmp / "out")],
                                 capture_output=True, text=True)
            self.assertEqual(res.returncode, 2, res.stderr)
            self.assertIn("no scenarios", res.stderr)

    def test_cli_records_the_commit_it_was_built_from(self):
        with tempfile.TemporaryDirectory() as tmp:
            tmp = Path(tmp)
            base = matrix_run({"S11-a": "passed"})
            base["git_sha"] = "a" * 40
            win = matrix_run({"S14-package-lifecycle-windows": "passed"}, windows="passed")
            win["git_sha"] = "a" * 40
            (tmp / "m.json").write_text(json.dumps(base))
            (tmp / "w.json").write_text(json.dumps(win))
            (tmp / "a.json").write_text(json.dumps(adv_doc([PASSED_ATTACK], [], git_sha="a" * 40)))
            res = subprocess.run([sys.executable, str(SCRIPT), "--matrix", str(tmp / "m.json"),
                                  "--windows-matrix", str(tmp / "w.json"),
                                  "--adversarial", str(tmp / "a.json"),
                                  "--expect-commit", "a" * 40,
                                  "--out", str(tmp / "o")],
                                 capture_output=True, text=True, timeout=60)
            self.assertEqual(res.returncode, 0, res.stderr)
            data = json.loads((tmp / "o" / "READINESS-VERDICT.json").read_text())
            self.assertEqual(data["provenance"]["matrix_git_sha"], "a" * 40)
            self.assertEqual(data["provenance"]["windows_git_sha"], "a" * 40)
            self.assertEqual(data["provenance"]["adversarial_git_sha"], "a" * 40)
            self.assertEqual(data["provenance"]["expected_git_sha"], "a" * 40)
            self.assertIn("Commit: `" + "a" * 40 + "`", (tmp / "o" / "READINESS-VERDICT.md").read_text())

    def test_cli_refuses_a_matrix_from_another_commit(self):
        with tempfile.TemporaryDirectory() as tmp:
            tmp = Path(tmp)
            base = matrix_run({"S11-a": "passed"})
            base["git_sha"] = "b" * 40
            (tmp / "m.json").write_text(json.dumps(base))
            (tmp / "a.json").write_text(json.dumps(adv_doc([PASSED_ATTACK], [])))
            res = subprocess.run([sys.executable, str(SCRIPT), "--matrix", str(tmp / "m.json"),
                                  "--adversarial", str(tmp / "a.json"),
                                  "--expect-commit", "c" * 40,
                                  "--out", str(tmp / "o")],
                                 capture_output=True, text=True, timeout=60)
            self.assertEqual(res.returncode, 2, res.stderr)
            self.assertIn("not " + "c" * 40, res.stderr)

    def test_cli_refuses_mixed_heads(self):
        with tempfile.TemporaryDirectory() as tmp:
            tmp = Path(tmp)
            base = matrix_run({"S11-a": "passed"})
            base["git_sha"] = "a" * 40
            win = matrix_run({"S14-package-lifecycle-windows": "passed"}, windows="passed")
            win["git_sha"] = "b" * 40
            (tmp / "m.json").write_text(json.dumps(base))
            (tmp / "w.json").write_text(json.dumps(win))
            (tmp / "a.json").write_text(json.dumps(adv_doc([PASSED_ATTACK], [])))
            res = subprocess.run([sys.executable, str(SCRIPT), "--matrix", str(tmp / "m.json"),
                                  "--windows-matrix", str(tmp / "w.json"),
                                  "--adversarial", str(tmp / "a.json"),
                                  "--out", str(tmp / "o")],
                                 capture_output=True, text=True, timeout=60)
            self.assertEqual(res.returncode, 2, res.stderr)
            self.assertIn("must not mix heads", res.stderr)

    def test_cli_refuses_a_matrix_without_a_commit_when_one_is_expected(self):
        with tempfile.TemporaryDirectory() as tmp:
            tmp = Path(tmp)
            (tmp / "m.json").write_text(json.dumps(matrix_run({"S11-a": "passed"})))
            (tmp / "a.json").write_text(json.dumps(adv_doc([PASSED_ATTACK], [])))
            res = subprocess.run([sys.executable, str(SCRIPT), "--matrix", str(tmp / "m.json"),
                                  "--adversarial", str(tmp / "a.json"),
                                  "--expect-commit", "d" * 40,
                                  "--out", str(tmp / "o")],
                                 capture_output=True, text=True, timeout=60)
            self.assertEqual(res.returncode, 2, res.stderr)
            self.assertIn("records no git_sha", res.stderr)

    def test_coverage_names_the_tiers_that_ran(self):
        base = matrix_run({"S01-a": "passed"})
        base["tier"] = "fast"
        win = matrix_run({"S14-package-lifecycle-windows": "passed"}, windows="passed")
        win["tier"] = "windows"
        cov = rv.tier_coverage(base, win)
        self.assertEqual(cov["tiers_ran"], ["fast", "windows"])
        self.assertEqual(cov["tiers_missing"], ["slow"])
        self.assertEqual(cov["unnamed_artifacts"], [])

    def test_an_artifact_without_a_tier_proves_no_coverage(self):
        cov = rv.tier_coverage(matrix_run({"S01-a": "passed"}))
        self.assertEqual(cov["tiers_ran"], [])
        self.assertEqual(cov["tiers_missing"], ["fast", "slow", "windows"])
        self.assertEqual(cov["unnamed_artifacts"], ["matrix"])

    def test_markdown_says_the_strict_tier_did_not_run(self):
        base = matrix_run({"S01-a": "passed"})
        base["tier"] = "fast"
        v = rv.verdict(base, adv_doc([PASSED_ATTACK], []))
        v["coverage"] = rv.tier_coverage(base)
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp) / "V.md"
            rv.write_markdown(out, v)
            text = out.read_text()
        self.assertIn("Tiers that ran: `fast`", text)
        self.assertIn("Tiers that did not run: `slow`, `windows`", text)
        self.assertIn("run only on `workflow_dispatch`", text)

    def test_cli_requires_a_tier_that_did_not_run(self):
        with tempfile.TemporaryDirectory() as tmp:
            tmp = Path(tmp)
            base = matrix_run({"S01-a": "passed"})
            base["tier"] = "fast"
            (tmp / "m.json").write_text(json.dumps(base))
            (tmp / "a.json").write_text(json.dumps(adv_doc([PASSED_ATTACK], [])))
            res = subprocess.run([sys.executable, str(SCRIPT), "--matrix", str(tmp / "m.json"),
                                  "--adversarial", str(tmp / "a.json"),
                                  "--require-tier", "slow", "--out", str(tmp / "o")],
                                 capture_output=True, text=True, timeout=60)
            self.assertEqual(res.returncode, 2, res.stderr)
            self.assertIn("no slow tier", res.stderr)
            self.assertIn("tiers that ran: fast", res.stderr)

    def test_cli_accepts_a_required_tier_that_ran(self):
        with tempfile.TemporaryDirectory() as tmp:
            tmp = Path(tmp)
            base = matrix_run({"S11-a": "passed"})
            base["tier"] = "slow"
            (tmp / "m.json").write_text(json.dumps(base))
            (tmp / "a.json").write_text(json.dumps(adv_doc([PASSED_ATTACK], [])))
            res = subprocess.run([sys.executable, str(SCRIPT), "--matrix", str(tmp / "m.json"),
                                  "--adversarial", str(tmp / "a.json"),
                                  "--require-tier", "slow", "--out", str(tmp / "o")],
                                 capture_output=True, text=True, timeout=60)
            self.assertEqual(res.returncode, 0, res.stderr)
            data = json.loads((tmp / "o" / "READINESS-VERDICT.json").read_text())
            self.assertEqual(data["coverage"]["tiers_ran"], ["slow"])
            self.assertIn("tiers_ran", json.loads(res.stdout))

    def test_cli_refuses_adversarial_findings_from_another_commit(self):
        with tempfile.TemporaryDirectory() as tmp:
            tmp = Path(tmp)
            base = matrix_run({"S01-a": "passed"})
            base["git_sha"] = "a" * 40
            (tmp / "m.json").write_text(json.dumps(base))
            (tmp / "a.json").write_text(json.dumps(adv_doc([PASSED_ATTACK], [], git_sha="b" * 40)))
            res = subprocess.run([sys.executable, str(SCRIPT), "--matrix", str(tmp / "m.json"),
                                  "--adversarial", str(tmp / "a.json"),
                                  "--expect-commit", "a" * 40,
                                  "--out", str(tmp / "o")],
                                 capture_output=True, text=True, timeout=60)
            self.assertEqual(res.returncode, 2, res.stderr)
            self.assertIn("the adversarial findings came from " + "b" * 40, res.stderr)

    def test_cli_refuses_adversarial_findings_without_a_commit(self):
        with tempfile.TemporaryDirectory() as tmp:
            tmp = Path(tmp)
            base = matrix_run({"S01-a": "passed"})
            base["git_sha"] = "a" * 40
            (tmp / "m.json").write_text(json.dumps(base))
            (tmp / "a.json").write_text(json.dumps(adv_doc([PASSED_ATTACK], [])))
            res = subprocess.run([sys.executable, str(SCRIPT), "--matrix", str(tmp / "m.json"),
                                  "--adversarial", str(tmp / "a.json"),
                                  "--expect-commit", "a" * 40,
                                  "--out", str(tmp / "o")],
                                 capture_output=True, text=True, timeout=60)
            self.assertEqual(res.returncode, 2, res.stderr)
            self.assertIn("adversarial findings records no git_sha", res.stderr)

    def test_cli_refuses_a_mixed_adversarial_head_without_an_expectation(self):
        with tempfile.TemporaryDirectory() as tmp:
            tmp = Path(tmp)
            base = matrix_run({"S01-a": "passed"})
            base["git_sha"] = "a" * 40
            (tmp / "m.json").write_text(json.dumps(base))
            (tmp / "a.json").write_text(json.dumps(adv_doc([PASSED_ATTACK], [], git_sha="b" * 40)))
            res = subprocess.run([sys.executable, str(SCRIPT), "--matrix", str(tmp / "m.json"),
                                  "--adversarial", str(tmp / "a.json"),
                                  "--out", str(tmp / "o")],
                                 capture_output=True, text=True, timeout=60)
            self.assertEqual(res.returncode, 2, res.stderr)
            self.assertIn("must not mix heads", res.stderr)


    def test_cli_rejects_an_unusable_windows_matrix(self):
        with tempfile.TemporaryDirectory() as tmp:
            tmp = Path(tmp)
            (tmp / "m.json").write_text(json.dumps(matrix_run({"S11-a": "passed"})))
            (tmp / "w.json").write_text(json.dumps({"results": []}))
            (tmp / "a.json").write_text(json.dumps(adv_doc([PASSED_ATTACK], [])))
            res = subprocess.run([sys.executable, str(SCRIPT), "--matrix", str(tmp / "m.json"),
                                  "--adversarial", str(tmp / "a.json"),
                                  "--windows-matrix", str(tmp / "w.json"),
                                  "--out", str(tmp / "o")],
                                 capture_output=True, text=True, timeout=60)
            self.assertEqual(res.returncode, 2, res.stderr)
            self.assertIn("windows matrix unusable", res.stderr)


if __name__ == "__main__":
    unittest.main(verbosity=2)
