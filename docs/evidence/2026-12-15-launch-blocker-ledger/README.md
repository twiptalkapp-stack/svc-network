# The blocker register is now managed by a checked ledger

| Field | Value |
|---|---|
> Superseded denominator: this bundle records the ledger as it stood on
> 2026-12-15. Its 17 rows counted `S-GOV`, `S-WS`, `S-VEST` and `S-PQ` as
> separate gates. `docs/evidence/2026-12-15-ledger-denominator-audit/README.md`
> shows they are sub-requirements, and the current denominator is 12 pre-launch
> hard gates plus `E1` post-launch. The output lines below are kept as the
> historical record.

| Gate | F1-F6, R1, P1, P2, E1, E2, O1, O2, S-GOV, S-WS, S-VEST, S-PQ |
| Class | `REPO` |
| Decision basis | `F-POLICY-2026-12-15-LAUNCH` |

## Why

The register recorded status and evidence but not who is accountable, what the
closure test is, or when a row is late. `F-POLICY-2026-12-15-LAUNCH` requires
those fields for every launch-critical blocker, and requires that a missing owner
is written as `UNASSIGNED` with an assignment deadline rather than left as an
open-ended "in progress".

## What exists now

- `docs/LAUNCH-BLOCKER-LEDGER.md`: 17 rows, one per launch-critical item
  (13 non-software packages plus the 4 software gates that are not verified).
  Each row carries severity, requirement, accountable role, owner state,
  assignment deadline, deliverable, closure test, dependency, evidence location,
  target date, escalation rule and status.
- `docs/launch-blockers-baseline.txt`: the 16 rows that must stay `HARD_GATE`.
  `E1` is deliberately absent because the optional external audit is post-launch.
- `scripts/mainnet/check_launch_ledger.py`: offline consistency check.
- `scripts/test_check_launch_ledger.py`: 12 cases against real files.

## What the checker refuses

| Input | Result |
|---|---|
| an empty required field | `FAIL: <id>: <column> is empty` |
| a row past its target in `--strict` | `FAIL: <id>: past its target ... and not CLOSED` |
| `UNASSIGNED` without an assignment deadline | `FAIL: <id>: UNASSIGNED without an assignment deadline` |
| an assignment deadline after the target | `FAIL: <id>: assignment deadline ... is after the target` |
| open-ended wording (`TBD`, `in progress`, `ongoing`, `ASAP`) | `FAIL: <id>: contains open-ended wording` |
| a non-date target | `FAIL: <id>: Target is not YYYY-MM-DD` |
| `CLOSED` with an evidence path that does not exist | `FAIL: <id>: CLOSED evidence path does not exist` |
| a counts row that disagrees with the rows | `FAIL: counts row ... says X, rows give Y` |
| an unknown status | `FAIL: <id>: status ... not in [...]` |
| a missing row | `FAIL: row set mismatch` |
| a baseline hard gate downgraded to `POST_LAUNCH` | `FAIL: baseline hard gate <id> was downgraded` |

## Count reconciliation

The earlier discrepancy was two different denominators, not a drift:

| Document | Rows | BLOCKED | PREPARED | POST-LAUNCH | Closed |
|---|---:|---:|---:|---:|---:|
| `docs/MAINNET-BLOCKER-ACTION-PACKAGES.md` | 13 | 7 | 5 | 1 (E1) | 0 |
| `docs/MAINNET-BLOCKER-REGISTER.md` | 12 | 7 | 5 | 0 (E1 tracked separately) | 0 |
| `docs/LAUNCH-BLOCKER-LEDGER.md` | 17 | — | — | 1 | 0 |

The action-package document counts `R1`; the gate table does not, because `R1`
is a repository setting rather than a launch gate row. Before
`F-POLICY-2026-12-15-LAUNCH`, `E1` was in the PREPARED set, which is where the
`7 blocked / 6 prepared` figure came from; it is now post-launch, which is where
`7 / 5 / 1` comes from. Both are recorded, and `check_blocker_register.py`
enforces the current one.

## Verification

```
python3 scripts/mainnet/check_launch_ledger.py     -> 17 rows, 16 hard gates, 1 post-launch, 0 closed
python3 scripts/test_check_launch_ledger.py        -> 12 tests OK
python3 scripts/mainnet/check_blocker_register.py  -> PASSED, 25/25 software, 5 PREPARED + 7 BLOCKED + 1 POST-LAUNCH
python3 scripts/check-evidence.py                  -> PASSED
bash scripts/check-repo-safety.sh                  -> PASSED
```

## Non-claims

No gate is closed. No owner is invented: the six `UNASSIGNED` rows name the role
that must be assigned and a deadline of 2026-12-16. The target dates are
proposals for the accountable role to accept, not commitments the founder has
made.
