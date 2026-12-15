# The launch ledger counted four gates that do not exist

| Field | Value |
|---|---|
| Gate | all 12 non-software hard gates, as a denominator audit |
| Class | `REPO` |
| Base | `readiness/f1-f2-ci-2026-12-13` at `d47cb2a96b913ce8916c7aa9d13f7609345aa789` |

## What was wrong

`docs/LAUNCH-BLOCKER-LEDGER.md` listed 17 rows: 16 `HARD_GATE` and 1
`POST_LAUNCH`, with row statuses 11 `BLOCKED` + 5 `PREPARED`. It described itself
as "the non-software packages plus the software gates that are not verified".

Both halves of that description were false:

- The four extra rows were `S-GOV`, `S-WS`, `S-VEST`, `S-PQ`. They are not in the
  25 software gates S01-S25 (`docs/MAINNET-GO-GATE-CHECKLIST.md`), and they are
  not non-software register items either. They were sub-requirements of F3, F4,
  S08/B5 and the launch-minimum scope.
- No software gate is unverified, so there was nothing to add from that side.

Effect: the launch denominator read 16 instead of 12, and `BLOCKED` read 11
instead of 7. The register was right; the ledger was inflated.

## What was corrected

| File | Change |
|---|---|
| `docs/LAUNCH-BLOCKER-LEDGER.md` | 17 rows to 13; counts 16/1 to 12/1; folded sub-requirements table; denominator paragraph now states that the ledger *is* the register denominator |
| `docs/launch-blockers-baseline.txt` | `S-GOV`, `S-WS`, `S-VEST`, `S-PQ` removed, with the reason in the header; 12 IDs remain |
| `scripts/mainnet/check_launch_ledger.py` | parses `docs/MAINNET-BLOCKER-REGISTER.md`, fails on an extra, missing or re-severitied ID |
| `scripts/test_check_launch_ledger.py` | 14 cases; new ones for an invented `F7` row and for `E1` marked `HARD_GATE` |
| `docs/LAUNCH-BLOCKER-MATRIX.md` | one row per independent acceptance test, with class, evidence and the single next action |
| `docs/MAINNET-BLOCKER-REGISTER.md` | section 3.2 item 4 no longer lists E1 among the pre-launch minimum |

## Verification

```
python3 scripts/mainnet/check_launch_ledger.py       -> 13 rows, 12 hard gates, 1 post-launch, 0 closed
python3 scripts/test_check_launch_ledger.py         -> 14 tests OK
python3 scripts/mainnet/check_blocker_register.py   -> PASSED (25/25 software; 0/12 pre-launch non-software)
python3 scripts/check-evidence.py                   -> PASSED
bash scripts/check-repo-safety.sh                   -> PASSED
```

The checker fails on the exact defect this audit found:

```
FAIL: row set mismatch against the register; missing [], unexpected ['F7']
```

## Non-claims

No gate was closed, waived or downgraded. F3 and F4 stay `BLOCKED` and
`PREPARED`. The four folded requirements are recorded with the document that
scopes or contains them, and each returns as a hard gate if the launch scope
changes.
