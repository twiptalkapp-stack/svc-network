# verdict provenance

Date: 2026-12-15. Branch: `fix/verdict-provenance-2026-12-15`.
Evidence class: `REPO`.

## Gap

`scripts/sim/matrix.py` wrote `git_sha` into `environment.txt` only.
`scripts/sim/readiness_verdict.py` merged a Linux matrix and a Windows matrix and
published `READINESS-VERDICT.json` without naming either commit. Nothing stopped
a verdict from combining artifacts of two heads, and nothing let a reader attach
the published verdict to a commit.

## Change

| File | Change |
|---|---|
| `scripts/sim/matrix.py` | `build_report()` writes `git_sha`, `platform` and `date_utc` into `results.json` |
| `scripts/sim/readiness_verdict.py` | records `provenance` in the verdict JSON, prints the commit in the Markdown, and adds `--expect-commit` |
| `.github/workflows/devnet.yml` | both verdict jobs pass `--expect-commit "${{ github.sha }}"`; the combined verdict is appended to the step summary |

`--expect-commit` fails with exit code 2 when an artifact records another commit,
when the Linux and Windows artifacts disagree, or when an artifact records no
commit at all. Fail closed: an artifact that cannot name its head cannot support
a verdict for that head.

## Tests

| Suite | Before | After |
|---|---|---|
| `scripts/sim/test_matrix.py` | 27 | 29 |
| `scripts/sim/test_readiness_verdict.py` | 22 | 26 |
| `scripts/sim/test_adversarial.py` | 22 | 22 |

New verdict tests: `test_cli_records_the_commit_it_was_built_from`,
`test_cli_refuses_a_matrix_from_another_commit`, `test_cli_refuses_mixed_heads`,
`test_cli_refuses_a_matrix_without_a_commit_when_one_is_expected`.
New matrix tests: `test_git_sha_returns_the_repository_head`,
`test_results_report_carries_provenance`.

`checks.txt` runs the CLI on five inputs and shows the exit codes and messages.

## Non-claims

- `REPO` evidence only. The provenance proves which commit produced an artifact;
  it proves nothing about independent validators, audits, custody or the GO.
- No policy, parameter or gate status changed.
