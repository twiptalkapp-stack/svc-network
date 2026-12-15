# The required-check list cannot drift from the workflows

Date: 2026-12-15. Branch: `fix/required-contexts-check-2026-12-15`.
Evidence class: `REPO`.

## Gap

R1 is the branch-protection blocker. The founder has to enable the ruleset, and
`docs/GITHUB-BRANCH-PROTECTION.md` tells the administrator which 16 contexts to
require on `main`.

Nothing checked that those 16 contexts can actually report. A renamed job, a job
newly gated on `workflow_dispatch`, or a context typed by hand would leave the
ruleset requiring a check that never appears — and a required check that never
appears blocks every merge. The document already warns about exactly this for
`build-windows-validator`; the warning was the only defence.

The list is currently consistent: all 16 contexts are job `name:` values in
`devnet.yml`, `ops-alerts.yml`, `simulation.yml` and `launch-simulation.yml`, and
none of those jobs is dispatch-only.

## Change

| File | Change |
|---|---|
| `scripts/ci/check-required-contexts.py` | reads the document, extracts the fenced list, the ruleset payload and the four workflow files, and fails when a context matches no job, when the matching job does not run on `pull_request`, or when the payload and the list disagree. Exit 0 consistent, 1 inconsistent, 2 unusable input. |
| `scripts/ci/test_check_required_contexts.py` | 8 tests: a consistent document, a context no job produces, a dispatch-only context, a workflow without a `pull_request` trigger, a payload missing a context, a payload with an undocumented context, a document without the section, and the real repository document against the real workflows. |
| `.github/workflows/devnet.yml` | the `Unit tests (Go and Rust)` job runs the tests and the check. The job name is unchanged, so the required context stays valid. |
| `docs/GITHUB-BRANCH-PROTECTION.md` | names the check and says it runs in CI. |

## Tests

`checks.txt` sections 2 to 4 are the real CLI: the repository passes; a document
with an extra context and a workflow copy with one renamed job both exit 1 with
the exact context named.

## Non-claims

- `REPO` evidence. This makes the R1 instruction verifiable; it does not enable
  the ruleset, does not add required checks, and does not change branch
  protection. The automation token has no admin rights and none were used.
- R1 stays `BLOCKED` until the founder authorizes re-enabling the ruleset with
  these contexts.
- A matching name does not prove a check is meaningful, only that it can report.
