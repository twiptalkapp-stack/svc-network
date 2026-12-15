# An adversarial artifact names the commit it ran at

Date: 2026-12-15. Branch: `fix/adversarial-provenance-2026-12-15`.
Head under test: `3516524fef943e49f4aa49e2bfaf20797c14bb23` (this branch on
`ad9876ce`, the tier-coverage merge).
Evidence class: `REPO`.

## Gap

The provenance change in `9b74b9b6` (entry 1.63) made a verdict refuse a matrix
from another head, and `--expect-commit` covered the Linux and Windows matrices.
`findings.json` was not covered: `scripts/sim/adversarial.py` wrote `git_sha` only
into `environment.txt`, and `readiness_verdict.py` read `--adversarial` without
looking at its head at all.

So the attack list and the launch blockers in a verdict could come from any
commit, including one that never produced the matrix beside them. The verdict
would still say `Commit: <sha>` at the top, because that line was built from the
matrix alone.

## Change

| File | Change |
|---|---|
| `scripts/sim/adversarial.py` | `build_report()` is extracted from `main()` and writes `git_sha`, `tier`, `platform` and `date_utc` into `findings.json`. |
| `scripts/sim/readiness_verdict.py` | `--expect-commit` now also covers the adversarial artifact: a different head or no head exits 2. A verdict with no expected commit still refuses a mixed head, comparing the adversarial `git_sha` with the matrix `git_sha`. `provenance.adversarial_git_sha` is recorded and printed. |
| `docs/ADVERSARIAL-SECURITY.md` | the provenance section now names all three artifacts. |

## Tests

- `scripts/sim/test_adversarial.py`: 22 -> 24 tests. `build_report()` carries the
  commit and tier, and counts failures from the results rather than from a
  variable computed beside them.
- `scripts/sim/test_readiness_verdict.py`: 31 -> 34 tests. Another head exits 2,
  a missing head exits 2, and a mixed head is refused even with no
  `--expect-commit`.
- `checks.txt` sections 2 to 4 are the real CLI: a fast adversarial run at
  `5b3470c5` is accepted with `--expect-commit 5b3470c5…`, and the same file with
  a different `git_sha` exits 2.

## Non-claims

`REPO` evidence. This binds an artifact to a commit; it does not make the attack
list complete, does not turn a local run into independent verification, and does
not close a gate. The launch blockers in the transcript remain `REAL-WORLD`.
