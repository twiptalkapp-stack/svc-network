# The Windows runtime proof now carries its transcript

Date: 2026-12-15. Branch: `test/windows-smoke-transcript-2026-12-15`.
Evidence class: `REPO`.

## Gap

`scripts/laptop/test-windows-smoke.ps1` already runs a real Windows node: it
builds `svc-node.exe`, `svc-wallet.exe` and `cometbft.exe`, starts a chain,
hard-kills the process, recovers to a higher height, encrypts the validator key
into a vault, and proves the vault-only start guard blocks. That is a genuine
runtime proof on one disposable Windows runner.

The transcript of that proof, `windows-smoke.json`, was written to
`%RUNNER_TEMP%\svc-win-smoke\windows-smoke.json`. That directory is not the
matrix evidence directory, so the file was never uploaded with the run and never
covered by the run's `SHA256SUMS`. Only the stdout line `WINDOWS SMOKE PASSED`
survived in the job log, and nothing asserted that the line and the file agreed.

## Change

| File | Change |
|---|---|
| `scripts/laptop/test-windows-smoke.ps1` | After writing the summary, the smoke copies `windows-smoke.json` to `$SVC_STEP_EVIDENCE\win-smoke\` when the matrix set that variable, so the transcript lands inside the evidence bundle and is checksummed by `write_manifest`. Only the summary is copied: the work directory itself holds built binaries and a throwaway chain and stays in temp. |
| `scripts/sim/matrix.py` | `Step.expect_files` declares files a step must leave behind. After the step, each pattern is resolved (`$SVC_STEP_EVIDENCE` expands to the scenario's evidence directory) and a pattern that matches no file adds a failed assertion, so a step that prints success but produces no artefact cannot pass. Matches are recorded in `results.json` as `artefacts` with `path`, `sha256` and `bytes`. |
| `scripts/sim/matrix.py` (S14) | The Windows smoke step now requires `WINDOWS SMOKE PASSED` in its output and declares `$SVC_STEP_EVIDENCE/win-smoke/windows-smoke.json`. |
| `scripts/sim/test_matrix.py` | Four new tests: a missing declared file fails the step, a present one is recorded with its digest and size, a step without declarations records no `artefacts` key, and the S14 declaration resolves under the evidence directory. |

`artefact-record.json` is the record shape for a step that produces the
transcript, captured from `matrix.run_step`.

## Checks

`checks.txt` shows `python3 scripts/sim/test_matrix.py` (32 tests),
`python3 scripts/sim/test_readiness_verdict.py` (22 tests),
`python3 scripts/sim/matrix.py --tier fast --strict` (10 of 10 scenarios),
`scripts/check-evidence.py` and `scripts/check-repo-safety.sh`.

## Non-claims

- `REPO` evidence only. This increment makes the transcript collectable and
  fail-closed; it does not run the Windows tier. The runtime proof still needs a
  Windows runner, and this host is Linux.
- One Windows runner is not operator evidence, not a multi-host proof and not a
  gate closure. S14 continues to say so.
