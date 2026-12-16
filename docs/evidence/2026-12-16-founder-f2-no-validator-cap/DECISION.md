# No permanent maximum validator count

| Field | Value |
|---|---|
| Gate | F2 |
| Decided by | Founder |
| Decided at | 2026-12-16 |
| Recorded by | OpenHands agent, from the founder's written instruction of 2026-12-16 |
| Class | `FOUNDER-AUTH` for the policy; `REPO` for recording it |

There is no permanent maximum validator count. The validator set remains
open-ended: anyone who meets the objective protocol technical and economic
requirements may join, subject to the protocol consensus rules.

## What this forbids

No hard-coded permanent validator cap and no discretionary founder admission may
be introduced.

## Implementation note

`ledger.StakingParams.MaxValidators` is unset (0) in the manifest template. The
policy means any value used there must not become a permanent ceiling, and it may
not be used as an admission gate. The technical question of how an open-ended set
is bounded per block or per epoch is a consensus design matter, not an economic
policy value.

## Not authorised

Protocol parameter changes or launch.
