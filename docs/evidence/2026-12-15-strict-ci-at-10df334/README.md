# The strict tiers and the combined verdict, in CI, at the merged head

Date: 2026-12-15. Evidence class: `REPO` (CI-class).
Run: `49477796912`, `workflow_dispatch`, head
`10df3346803d081c873ea1881fe5529336c987f2`.

## Why this evidence exists

Entry 1.67 made `readiness_verdict.py` name the tiers that ran, and entry 1.73 made
the PR-time verdict require `fast`. Neither changed which tiers CI runs. Both strict
jobs (`simulation-matrix-slow`, `adversarial-security-slow`) and the combined verdict
are still `if: github.event_name == 'workflow_dispatch'`, so a pull request runs the
fast tier only and nothing on a PR exercises S11-S13 with the strict flag.

The way to get that evidence is a dispatch on the branch head, which is what this
run is. It is the merged head after #135 (`d8cb4e43`) and #136 (`10df3346`), so the
D12 tamper test and the verdict-tier checker are both in the tree under test.

## Result

| Job | Result |
|---|---|
| Mainnet-like simulation matrix (slow tier, strict) | success |
| Adversarial security exercise (slow tier, strict) | success |
| Combined readiness verdict (matrix + adversarial) | success, `mainnet_ready: false` |

The verdict JSON: `repo_failures: 0`, `launch_blockers: 3`,
`tiers_ran: ["slow", "windows"]`, `matrix: {"passed": 4}`,
`adversarial: {"passed": 15, "failed": 0, "not_a_pass": 0}`.

`checks.txt` holds the job table and the verdict lines as the run printed them.

## What this does not establish

- Not a `REAL-WORLD` gate. The three launch blockers (`ADV-003` low, `ADV-004`
  medium, `ADV-005` high) are unchanged and each needs evidence from outside this
  repository.
- Not the only route to strict evidence on a pull request. Entry 1.49 added
  `.github/workflows/strict-tiers.yml`, which runs both tiers on a PR head when a
  maintainer applies the `strict-tiers` label. This dispatch is the route that also
  produces the combined verdict, because the verdict needs the Windows tier from the
  same run.
- Not a founder decision. `mainnet_ready: false` is the verdict's own output.
