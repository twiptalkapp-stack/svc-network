#!/usr/bin/env python3
"""Tests for the simulation matrix runner's bookkeeping.

These do not run any scenario. They check the properties that decide whether a
result can be recorded at all and whether it can be trusted: unique ids, a log
name that fits on every filesystem, and a report that cannot turn a skip into a
pass.
"""

from __future__ import annotations

import json
import os
import shutil
import tempfile
import unittest
from pathlib import Path
from unittest import mock

import matrix


class LogNameTests(unittest.TestCase):
    def test_go_test_selector_fits_in_a_file_name(self):
        step = matrix.Step(
            name="go-test-.-internal-ledger-TestFounderApprovedEconomicsLiteralValues"
                 "-TestApprovedAllocationSumIsExactMaxSupply-TestApprovedTrancheSchedulesSumExactly"
                 "-TestTotalSupplyStaysAtCapAcrossOperations-TestGenesisRejectsUnapprovedSupply",
            cmd=["go", "test"],
        )
        name = matrix.log_name(3, step)
        self.assertLessEqual(len(name), 64)
        self.assertRegex(name, r"^[A-Za-z0-9._-]+$")
        self.assertTrue(name.endswith(".log"))
        self.assertTrue(name.startswith("03-"))

    def test_names_are_unique_when_slugs_collide(self):
        base = "go-test-.-internal-ledger-" + "A" * 60
        first = matrix.Step(name=base + "-one", cmd=["go", "test"])
        second = matrix.Step(name=base + "-two", cmd=["go", "test"])
        self.assertNotEqual(matrix.log_name(1, first), matrix.log_name(1, second))

    def test_name_is_stable_for_the_same_step(self):
        step = matrix.Step(name="bash scripts/ops/test-svc-monitor.sh", cmd=["bash"])
        self.assertEqual(matrix.log_name(2, step), matrix.log_name(2, step))

    def test_name_has_a_fallback_for_symbol_only_names(self):
        step = matrix.Step(name="***", cmd=["true"])
        self.assertRegex(matrix.log_name(0, step), r"^00-step-[0-9a-f]{8}\.log$")


class GoRequirementTests(unittest.TestCase):
    def test_named_tests_are_required_by_name(self):
        req = matrix.go_requirements("TestA|TestB")
        self.assertIn(r"--- PASS: TestA", req)
        self.assertIn(r"--- PASS: TestB", req)

    def test_substring_selector_still_requires_a_pass(self):
        self.assertEqual(matrix.go_requirements("Migrate|Migration"), (r"--- PASS: ",))

    def test_package_wide_run_has_no_output_requirement(self):
        self.assertEqual(matrix.go_requirements(""), ())

    def test_go_step_is_verbose_so_pass_lines_appear(self):
        self.assertIn("-v", matrix.go("./internal/ledger", "TestA").cmd)


@unittest.skipUnless(shutil.which("go"), "needs a Go toolchain")
class SelectorFailClosedTests(unittest.TestCase):
    def test_selector_that_matches_nothing_fails_the_step(self):
        with tempfile.TemporaryDirectory() as tmp:
            result = matrix.run_step(
                matrix.go("./internal/ledger", "TestThisNameDoesNotExistAnywhere"),
                Path(tmp), 1)
        self.assertEqual(result["status"], "failed", result)
        self.assertFalse(all(a["ok"] for a in result["assertions"]))


class StepWorkingDirectoryTests(unittest.TestCase):
    def test_go_steps_run_in_the_node_module(self):
        step = matrix.go("./internal/ledger", "TestX")
        self.assertEqual(step.cwd, matrix.NODE)
        self.assertTrue((step.cwd / "go.mod").exists())

    def test_every_go_step_in_the_matrix_runs_in_the_node_module(self):
        for sc in matrix.SCENARIOS:
            for step in sc.steps:
                if step.cmd[:2] == ["go", "test"]:
                    self.assertEqual(step.cwd, matrix.NODE, f"{sc.id}: {step.name}")

    def test_bash_steps_run_at_the_repository_root(self):
        step = matrix.bash("true", "noop")
        self.assertIsNone(step.cwd)


class StepShellTests(unittest.TestCase):
    def test_windows_steps_run_through_pwsh(self):
        step = matrix.Step(name="windows smoke", shell="pwsh",
                           cmd=["./scripts/laptop/test-windows-smoke.ps1"], needs=("pwsh",))
        argv = matrix.build_command(step)
        self.assertEqual(argv[:4], ["pwsh", "-NoProfile", "-NonInteractive", "-File"])
        self.assertEqual(argv[4], "./scripts/laptop/test-windows-smoke.ps1")

    def test_bash_shell_steps_are_quoted(self):
        step = matrix.Step(name="q", shell="bash", cmd=["echo", "a b", "$HOME"])
        argv = matrix.build_command(step)
        self.assertEqual(argv[:4], ["bash", "-euo", "pipefail", "-c"])
        self.assertEqual(argv[4], "echo 'a b' '$HOME'")

    def test_exec_steps_pass_through(self):
        step = matrix.Step(name="g", cmd=["go", "test", "./..."])
        self.assertEqual(matrix.build_command(step), ["go", "test", "./..."])

    def test_unknown_shell_is_rejected(self):
        step = matrix.Step(name="bad", shell="zsh", cmd=["true"])
        with self.assertRaises(ValueError):
            matrix.build_command(step)

    def test_steps_receive_the_evidence_directory(self):
        """A step that writes an artefact must not write it into the repository."""
        import tempfile
        with tempfile.TemporaryDirectory() as tmp:
            log_dir = Path(tmp)
            step = matrix.Step(name="echo evidence",
                               cmd=["bash", "-c", 'echo "E=$SVC_STEP_EVIDENCE"'])
            result = matrix.run_step(step, log_dir, 1)
            self.assertEqual(result["status"], "passed", result)
            log = (log_dir / result["log"]).read_text()
        self.assertIn(f"E={log_dir.resolve()}", log)

    def test_a_declared_artefact_must_exist(self):
        """A step that prints success but leaves no transcript must fail."""
        with tempfile.TemporaryDirectory() as tmp:
            log_dir = Path(tmp)
            step = matrix.Step(name="claims a transcript", cmd=["true"],
                               expect_files=("$SVC_STEP_EVIDENCE/missing.json",))
            result = matrix.run_step(step, log_dir, 1)
        self.assertEqual(result["status"], "failed", result)
        self.assertEqual(result["artefacts"], [])

    def test_a_declared_artefact_is_recorded_with_its_digest(self):
        with tempfile.TemporaryDirectory() as tmp:
            log_dir = Path(tmp)
            step = matrix.Step(
                name="writes a transcript",
                cmd=["bash", "-c", 'mkdir -p "$SVC_STEP_EVIDENCE/run" && printf %s ok > "$SVC_STEP_EVIDENCE/run/summary.json"'],
                expect_files=("$SVC_STEP_EVIDENCE/run/summary.json",))
            result = matrix.run_step(step, log_dir, 1)
            written = log_dir / "run" / "summary.json"
            body = written.read_bytes()
            digest = matrix.sha256(written)
        self.assertEqual(result["status"], "passed", result)
        self.assertEqual(len(result["artefacts"]), 1)
        self.assertEqual(result["artefacts"][0]["sha256"], digest)
        self.assertEqual(result["artefacts"][0]["bytes"], len(body))

    def test_a_step_without_declared_artefacts_records_none(self):
        with tempfile.TemporaryDirectory() as tmp:
            result = matrix.run_step(matrix.Step(name="plain", cmd=["true"]), Path(tmp), 1)
        self.assertNotIn("artefacts", result)

    def _commit_verdict(self, body: str, env: dict | None = None) -> dict:
        with tempfile.TemporaryDirectory() as tmp:
            log_dir = Path(tmp)
            target = log_dir / "run" / "summary.json"
            target.parent.mkdir()
            target.write_text(body)
            step = matrix.Step(name="transcript", cmd=["true"],
                               commit_file="$SVC_STEP_EVIDENCE/run/summary.json")
            with mock.patch.dict(os.environ, env or {}, clear=False):
                if env is not None:
                    for key in ("GITHUB_SHA", "CI"):
                        if key not in env:
                            os.environ.pop(key, None)
                return matrix.commit_assertion(step.commit_file, step, log_dir)

    def test_a_transcript_from_this_head_passes(self):
        verdict = self._commit_verdict(json.dumps({"commit": matrix.git_sha()}), env={})
        self.assertTrue(verdict["ok"], verdict)

    def test_a_transcript_from_another_head_fails(self):
        verdict = self._commit_verdict(json.dumps({"commit": "0" * 40}), env={})
        self.assertFalse(verdict["ok"], verdict)
        self.assertEqual(verdict["observed"], "0" * 40)

    def test_a_local_transcript_is_refused_inside_ci(self):
        verdict = self._commit_verdict(json.dumps({"commit": "local"}),
                                       env={"GITHUB_SHA": "abc123"})
        self.assertFalse(verdict["ok"], verdict)

    def test_a_local_transcript_is_accepted_outside_ci(self):
        verdict = self._commit_verdict(json.dumps({"commit": "local"}), env={})
        self.assertTrue(verdict["ok"], verdict)

    def test_a_transcript_without_a_commit_fails(self):
        verdict = self._commit_verdict(json.dumps({"status": "ok"}), env={})
        self.assertFalse(verdict["ok"], verdict)
        self.assertIsNone(verdict["observed"])

    def test_the_windows_smoke_transcript_resolves_inside_the_evidence_dir(self):
        """The declared path must resolve under the run, not under a runner temp dir."""
        step = [s for sc in matrix.SCENARIOS if sc.tier == matrix.WINDOWS
                for s in sc.steps if "windows-smoke" in " ".join(s.cmd)][0]
        with tempfile.TemporaryDirectory() as tmp:
            log_dir = Path(tmp)
            self.assertEqual(matrix.expect_paths(step.expect_files[0], step, log_dir), [])
            target = log_dir / "win-smoke" / "windows-smoke.json"
            target.parent.mkdir()
            target.write_text('{"status": "ok"}\n')
            self.assertEqual(matrix.expect_paths(step.expect_files[0], step, log_dir), [target])

    def test_the_windows_smoke_requires_its_runtime_transcript(self):
        windows = [sc for sc in matrix.SCENARIOS if sc.tier == matrix.WINDOWS]
        smoke = [step for sc in windows for step in sc.steps
                 if "windows-smoke" in " ".join(step.cmd)]
        self.assertTrue(smoke, "no windows smoke step found")
        for step in smoke:
            self.assertTrue(step.expect_files, f"{step.name} does not require a transcript")
            self.assertEqual(step.commit_file, step.expect_files[0],
                             f"{step.name} does not bind its transcript to the commit")
            self.assertIn("WINDOWS SMOKE PASSED", " ".join(step.require))

    def test_every_pwsh_step_declares_the_pwsh_prerequisite(self):
        for sc in matrix.SCENARIOS:
            for step in sc.steps:
                if step.shell == "pwsh":
                    self.assertIn("pwsh", step.needs, f"{sc.id}: {step.name}")


class ScenarioInventoryTests(unittest.TestCase):
    def test_ids_are_unique(self):
        ids = [sc.id for sc in matrix.SCENARIOS]
        self.assertEqual(len(ids), len(set(ids)))

    def test_ids_name_the_gate_they_cover(self):
        for sc in matrix.SCENARIOS:
            self.assertRegex(sc.id, r"^S\d{2}-[a-z0-9-]+$")
            self.assertRegex(sc.area, r"^[A-Z]\d$")

    def test_every_scenario_states_what_it_cannot_prove(self):
        for sc in matrix.SCENARIOS:
            self.assertTrue(sc.cannot_prove.strip(), f"{sc.id} claims too much")
            self.assertTrue(sc.proves.strip(), f"{sc.id} proves nothing")

    def test_every_scenario_has_steps(self):
        for sc in matrix.SCENARIOS:
            self.assertTrue(sc.steps, f"{sc.id} has no steps")

    def test_tier_labels_are_known(self):
        for sc in matrix.SCENARIOS:
            self.assertIn(sc.tier, {matrix.FAST, matrix.SLOW, matrix.WINDOWS})

    def test_step_names_are_filesystem_safe_after_slugging(self):
        for sc in matrix.SCENARIOS:
            for i, step in enumerate(sc.steps, 1):
                name = matrix.log_name(i, step)
                self.assertRegex(name, r"^[A-Za-z0-9._-]+$", f"{sc.id} step {i}")
                self.assertLessEqual(len(name), 64, f"{sc.id} step {i}")


class ArtefactPathTests(unittest.TestCase):
    """A step that writes a file must write it under SVC_STEP_EVIDENCE.

    sim-devnet.json once landed in the repository root because the devnet step
    named a relative output path, and it was committed by accident.
    """

    TOKENS = ("--json-out", "--evidence-dir", "--out")

    def test_no_step_writes_a_repository_relative_artefact(self):
        offenders = []
        for sc in matrix.SCENARIOS:
            for step in sc.steps:
                for i, arg in enumerate(step.cmd):
                    if arg not in self.TOKENS:
                        continue
                    value = step.cmd[i + 1] if i + 1 < len(step.cmd) else ""
                    if not (value.startswith(("/", "$")) or "SVC_STEP_EVIDENCE" in value):
                        offenders.append(f"{sc.id}: {arg} {value}")
        self.assertEqual(offenders, [])




class ProvenanceTests(unittest.TestCase):
    """results.json must name the commit, or a verdict cannot be attached to a head."""

    def test_git_sha_returns_the_repository_head(self):
        sha = matrix.git_sha()
        self.assertRegex(sha, r"^([0-9a-f]{40}|unknown)$")

    def test_results_report_carries_provenance(self):
        report = matrix.build_report("fast", True, [{"id": "S01", "status": "passed"},
                                                    {"id": "S02", "status": "failed"}])
        self.assertRegex(report["git_sha"], r"^([0-9a-f]{40}|unknown)$")
        self.assertTrue(report["platform"])
        self.assertRegex(report["date_utc"], r"^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$")
        self.assertEqual(report["summary"], {"failed": 1, "passed": 1})
        self.assertEqual(report["scenario_count"], 2)


class EvidenceManifestTests(unittest.TestCase):
    """A manifest written on Windows must verify on Linux and the reverse."""

    def test_manifest_paths_use_posix_separators(self):
        with tempfile.TemporaryDirectory() as tmp:
            evidence = Path(tmp)
            nested = evidence / "S14-package-lifecycle-windows"
            nested.mkdir()
            (nested / "01-windows-installer-tests.log").write_text("ok\n")
            (evidence / "results.json").write_text("{}\n")

            matrix.write_manifest(evidence)

            text = (evidence / "SHA256SUMS").read_text()
            self.assertNotIn("\\", text)
            self.assertIn("S14-package-lifecycle-windows/01-windows-installer-tests.log", text)
            for line in text.splitlines():
                want, name = line.split("  ", 1)
                self.assertEqual(matrix.sha256(evidence / name), want, name)

    def test_manifest_excludes_itself(self):
        with tempfile.TemporaryDirectory() as tmp:
            evidence = Path(tmp)
            (evidence / "results.json").write_text("{}\n")
            matrix.write_manifest(evidence)
            self.assertNotIn("SHA256SUMS", (evidence / "SHA256SUMS").read_text())


if __name__ == "__main__":
    unittest.main(verbosity=2)
