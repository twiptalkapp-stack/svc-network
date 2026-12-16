# F4 cadence decision: calendar-month UTC, approved 2026-12-16

| Field | Value |
|---|---|
| Gate | F4 |
| Decision | Vesting timestamp cadence is **calendar-month UTC**: the same day and time each month, clamped to the end of the month where the day does not exist |
| Decided by | Founder |
| Decided at | 2026-12-16 |
| Recorded by | OpenHands agent, from the founder's written instruction of 2026-12-16 |
| Class | `FOUNDER-AUTH` for the decision; `REPO` for recording it |
| Policy basis | extends `F-POLICY-2026-12-15-LAUNCH`; does not change any approved amount |

## Amounts and durations, preserved exactly

| Allocation | Amount | Schedule |
|---|---:|---|
| Founder | 2,500,000,000 SVC (25%) | 48 monthly tranches, no cliff |
| Other founders | 500,000,000 SVC | 24 months |
| Treasury | 500,000,000 SVC | unchanged, 5% liquid |
| Participation | 6,500,000,000 SVC | 65% locked, unchanged |

No amount, tranche count, duration or cliff changed. The decision fixes only how
"monthly" maps to block timestamps.

## What this does not decide

Implementation and verification. The gate's own definition requires the cadence
to be recorded in the manifest and genesis, and, for calendar-month, a versioned
rule binding with boundary tests. None of that exists yet:

- `manifest.go` still pins this build to fixed 30-day intervals and rejects the
  exact rule as unresolved.
- `node/internal/vesting` computes both cadences but no versioned rule field
  binds one into the manifest or genesis hash.
- No mainnet genesis exists to rebuild.

So F4 stays **PREPARED**. The decision half is closed; the implementation and
verification halves are not.

## Signature

No signature artifact exists. This record is the founder's written instruction
relayed to the agent, which is sufficient to stop treating the cadence as open
but is not a signed artifact. A signed copy, if the founder wants one, belongs
with the F5 trust set.

## Verification after implementation

```
go test ./node/internal/vesting/... -count=1
svc-node mainnet verify --manifest config/mainnet.toml
svc-node mainnet build-genesis --manifest config/mainnet.toml   # founder action, not this repo
```
