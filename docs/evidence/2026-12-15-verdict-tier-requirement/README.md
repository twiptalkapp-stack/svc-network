# The PR-time verdict must require the tier it reads

Date: 2026-12-15. Branch: `ci/verdict-tier-requirement-2026-12-15`.
Evidence class: `REPO`.

## Defect

Entry 1.67 added `--require-tier` to `scripts/sim/readiness_verdict.py` and the
dispatch-only slow verdict job uses it for `slow` and `windows`. The PR-time job
(`Readiness verdict (fast tier, every push)`) passed `--require-windows` but no
`--require-tier`, so it accepted a matrix artifact that records no tier or
another tier. The verdict still prints "Tiers that did not run: ..." in that
case, but the job exits 0, so a fast-tier artifact that lost its tier field would
have produced a passing readiness verdict with no tier coverage.

Nothing checked the wiring. The flag could be removed from either job and the
only visible change would be a softer verdict.

## Change

- `.github/workflows/devnet.yml`: the PR-time verdict step passes
  `--require-tier fast`.
- `scripts/ci/check-verdict-tiers.py` (new): reads the workflows, never GitHub.
  For every step that runs `readiness_verdict.py` it requires at least one
  `--require-tier`, requires the tier named by the `--matrix` artifact path
  (`sim-fast` -> `fast`), and requires a `--windows-matrix` input to be covered
  by `--require-windows` or `--require-tier windows`. It skips
  `test_readiness_verdict.py`, which is the unit test for the script, not a
  verdict.
- The `Unit tests (Go and Rust)` job runs the new checker and its tests next to
  `check-required-contexts.py`.

## Tests

`scripts/ci/test_check_verdict_tiers.py`, 9 tests, all `OK`: a correct verdict
passes; no `--require-tier` is reported; another tier is reported; an
unrequired Windows matrix is reported; `--require-windows` covers it; a matrix
path that names no tier is reported; the unit-test invocation is not counted; a
workflow with no verdict is unusable; and the repository workflow itself passes
with `fast` required.

`checks.txt` holds the "before" run against the `73a9045` workflow and the
"after" run against this branch.

## Related digest updates

`devnet.yml` is hashed by two older evidence manifests. The digests were
recomputed from the working tree, following the convention set by entries 1.67
and 1.69, so the evidence gate stays green. No historical claim in those
manifests changed; they pin the file as it now is.

## Non-claims

`REPO` evidence. This makes the PR-time verdict fail closed on a missing tier. It
does not make the strict tiers run on a pull request: both strict jobs are still
`workflow_dispatch` only, and their results are still not part of the PR-time
verdict.
