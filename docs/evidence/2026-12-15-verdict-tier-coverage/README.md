# A verdict says which tiers it covers

Date: 2026-12-15. Branch: `fix/verdict-tier-coverage-2026-12-15`.
Evidence class: `REPO`.

## Gap

`READINESS-VERDICT.md` was the artifact a reader consults to decide whether the
software is ready. It listed scenario counts, the Windows scenario, the attacks
and the launch blockers, but not which tiers produced those numbers.

The strict tier runs only on `workflow_dispatch`. So the verdict that every pull
request produces was built from the `fast` and `windows` tiers, while its
headline counts looked exactly like the counts of a run that included `S11`
multinode consensus, `S12` launch and founder failover and `S13` Linux package
lifecycle. Nothing in the artifact said those three scenarios were absent, and
nothing stopped a caller from publishing a verdict without them.

## Change

| File | Change |
|---|---|
| `scripts/sim/readiness_verdict.py` | `tier_coverage()` reads the `tier` field `matrix.py` writes into `results.json` and records `coverage.tiers_ran`, `coverage.tiers_missing` and `coverage.unnamed_artifacts`. `READINESS-VERDICT.md` gains a "Tier coverage" section that names both lists and states that the strict tier runs only on `workflow_dispatch`. `--require-tier <tier>` (repeatable) exits 2 when a requested tier did not run. The summary line now prints `tiers_ran` and `tiers_missing`. |
| `.github/workflows/devnet.yml` | the combined verdict job passes `--require-tier slow --require-tier windows`, so a dispatch run whose artifacts are missing either tier fails instead of publishing. |
| `docs/ADVERSARIAL-SECURITY.md` | documents the coverage fields and the `--require-tier` gate. |

An artifact that records no `tier` claims nothing: it is reported as unnamed
rather than assumed to be `fast`. Guessing would let a fast run stand in for a
strict one, which is the defect being fixed.

## Tests

`python3 scripts/sim/test_readiness_verdict.py`: 26 -> 31 tests, all `OK`. The new
cases cover a fast plus windows pair reporting `slow` as missing, an artifact with
no tier claiming no coverage, the Markdown text, `--require-tier` rejecting a tier
that did not run with exit 2, and accepting one that did.

`checks.txt` sections 3 to 5 are the real CLI on real fast-tier artifacts: the
verdict reports `tiers_ran: ["fast"]` and names `slow` as absent, and the same
artifacts with `--require-tier slow` exit 2.

## Non-claims

- `REPO` evidence only. This makes a partial verdict honest and gateable; it does
  not run the strict tier on a pull request.
- Whether the strict tier must run before every merge is an operational policy
  decision left open in the campaign register, with the cost stated: the slow
  tier is a 90-minute job on a shared runner.
- No gate is closed. The launch blockers in the transcript are `REAL-WORLD`.
