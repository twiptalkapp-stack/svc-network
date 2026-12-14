# Devnet install retry and test-entrypoint guards

Date: 2026-12-14
Campaign: SVC readiness (F6 testnet tooling / O1 reproducible verification)
Base: `readiness/f1-f2-ci-2026-12-13` @ `7f522f3`

## 1. Transient module-proxy error aborted three strict checks

Strict tiers run `49374200490` at head `fbc3db7` failed A01, A03 and A04.
The artifact shows all three failed in the same place, before any node started:

```
[devnet] installing cometbft v0.38.27
[devnet] harness aborted: command failed (1): go install github.com/cometbft/cometbft/cmd/cometbft@v0.38.27
go: ... @v1.0.1: read "https://proxy.golang.org/github.com/cometbft/cometbft/@v/v1.0.1.mod":
stream error: stream ID 41; INTERNAL_ERROR; received from peer
```

This is a transient fetch error from `proxy.golang.org`, not a chain or harness
defect. A single proxy hiccup turned three adversarial checks red, which makes a
real gate noisy and hides genuine failures.

Fix: `scripts/devnet/run_devnet.py` gains `run_retry()` (4 attempts, exponential
backoff) and uses it only for `go install ...@<pinned version>`. `go build` of
`svc-node` stays single-shot because it is deterministic. A persistent failure
still aborts, and the message names the attempt count.

## 2. Two Python test suites were reporting OK with dead test classes

CI runs `scripts/devnet/test_run_devnet_diagnostics.py` and
`scripts/sim/test_matrix.py` directly. Both defined classes *after* their
`if __name__ == "__main__":` block, so those classes never ran:

- `scripts/devnet/test_run_devnet_diagnostics.py`: `ReproducibilityDiagnosticsTests`
  never ran; the file also carried a second, shadowed `BasePortSelectionTests`
  (dead code, a strict subset of the later class).
- `scripts/sim/test_matrix.py`: `EvidenceManifestTests` never ran.

Measured before and after on the same machine:

| suite | before | after |
| --- | --- | --- |
| `test_run_devnet_diagnostics.py` | 16 tests, `ReproducibilityDiagnosticsTests` skipped | 23 tests |
| `test_matrix.py` | 25 tests, `EvidenceManifestTests` skipped | 27 tests |

The `__main__` block now sits at the end of each file and the shadowed class is
deleted (the surviving class already covers both of its tests).

## 3. Guard so it cannot regress

`scripts/check-repo-safety.sh` gains section 9: every `test_*.py` must define all
classes before its `__main__` block and must not reuse a top-level class name.
Both failure modes were injected into a throwaway file to confirm the gate trips,
then removed.

## Reproduction

```
python3 scripts/devnet/test_run_devnet_diagnostics.py   # 23 tests, OK
python3 scripts/sim/test_matrix.py                      # 27 tests, OK
bash scripts/check-repo-safety.sh                       # section 9 ok
python3 scripts/check-evidence.py                       # checksums ok
```

## What this does not establish

Retrying a fetch does not make the adversarial checks pass on a bad network, and
no simulation result here closes a real-world gate. Nothing about mainnet
parameters, keys, or launch state changes.

## 4. A failing launch simulation left no reason in CI

PR #112 run `49377804799` failed `Local-first launch and founder-failover
simulation` after 1m17s. The job log ends at `[devnet] installing cometbft
v0.38.27` and shows only `Process completed with exit code 1`:

- `scripts/launch/simulate_launch.py` prints its report to stdout, and the
  workflow redirects stdout to `$RUNNER_TEMP/launch-simulation.json`, so the
  `error` field never reached the log.
- The evidence upload step had no `if: always()`, so on failure the JSON was
  discarded and no artifact exists for that run.

The same head passes locally (`ok: true`, 8 checks), so the CI failure was
environmental and undiagnosable rather than reproducible.

Fixes:

- `emit(report)` prints the JSON to stdout and, when `ok` is false, the reason
  to stderr as well.
- The launcher `go build` now uses `run_retry`, since it also fetches modules.
- `launch-simulation.yml` uploads the report with `if: always()` and
  `if-no-files-found: warn`.
- `scripts/launch/test_simulate_launch.py` covers the stderr copy and runs in
  the devnet workflow unit job.

Local end-to-end re-run after the refactor: `ok: true`, 8 checks.

## 5. Coverage kept when the shadowed class went

The duplicate `BasePortSelectionTests` had 7 tests; the surviving copy had 8,
and one of those was weaker. `test_two_holders_get_different_blocks` only
asserted that two calls pick different blocks, while the deleted
`test_two_runs_get_different_blocks` also bound a port inside the first block
before asking again. The surviving test now binds that port, so the union of
both copies is kept and nothing that ran before the fix stopped running.

## Manifest maintenance

`SHA256SUMS` pins `.github/workflows/devnet.yml`, a live repository file, so the entry is
refreshed whenever that file changes (this refresh: Windows package reproducibility work).
The manifest therefore attests the file as it exists at the commit that last touched it;
`git log -- .github/workflows/devnet.yml` shows the version this bundle was written against.
