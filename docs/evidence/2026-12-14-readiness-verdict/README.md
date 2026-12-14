# Combined readiness verdict

Date: 2026-12-14. Head `9fede7f`. Evidence class: `REPO`.

`scripts/sim/readiness_verdict.py` combines two artefacts that answer different
questions:

- `docs/evidence/2026-12-14-simulation-matrix/results.json`: 14 Mainnet-like
  scenarios, 13 passed and one `skipped-platform` on a Linux host.
- `docs/evidence/2026-12-14-adversarial-security/slow-tier/findings.json`:
  15 attack classes, all passed, with three findings that no repository change
  can close.

```
$ python3 scripts/sim/readiness_verdict.py \
    --matrix docs/evidence/2026-12-14-simulation-matrix/results.json \
    --adversarial docs/evidence/2026-12-14-adversarial-security/slow-tier/findings.json \
    --out docs/evidence/2026-12-14-readiness-verdict --allow-blockers
{"mainnet_ready": false, "repo_failures": 0, "launch_blockers": 3,
 "matrix": {"passed": 13, "skipped-platform": 1},
 "adversarial": {"passed": 15, "failed": 0, "not_a_pass": 0}}
```

## What the verdict says

- No repository failure: every scenario that can run on this host passed, and
  every attack class passed.
- Three launch blockers remain, all `REAL-WORLD`: ADV-003 (no per-peer request
  rate limiting, untested against real infrastructure), ADV-004 (stake-based
  Sybil resistance, untested across independent owners), ADV-005 (independent
  adversarial review and audit).
- `mainnet_ready: false`.

`--allow-blockers` exists so CI can publish the verdict without pretending the
real-world blockers are gone; it never turns a blocker into a pass, and it still
fails on a repository failure. Without the flag the tool exits non-zero while a
blocker remains, which is the mode a release gate would use.

## What this does not say

A passing matrix and a passing adversarial exercise are `REPO` evidence. They do
not establish validator independence, custody, legal review, an external audit,
an independent verifier or a founder authorization. F1, F2, F3, F5, F6, E2 and
O1 stay blocked. Simulation is never real-world gate closure.
