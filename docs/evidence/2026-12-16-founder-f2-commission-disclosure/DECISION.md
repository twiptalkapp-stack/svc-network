# Validators set commissions; disclosure is mandatory

| Field | Value |
|---|---|
| Gate | F2 |
| Decided by | Founder |
| Decided at | 2026-12-16 |
| Recorded by | OpenHands agent, from the founder's written instruction of 2026-12-16 |
| Class | `FOUNDER-AUTH` for the policy; `REPO` for recording it |

Validators may set their own commission rates. Commission must be publicly
visible to delegators before delegation. There are no hidden deductions.
Commission changes must be announced in advance under a common published
protocol rule, and the same transparency and change rules apply to every
validator.

## What is not decided here

Commission caps, notice periods and every numeric limit. Those are left to
evidence-based economic and security review, with approval where consequential.

## Implementation note

`ledger.StakingParams` already carries `MinCommissionBps` and `MaxCommissionBps`.
Both are unset (0) in the manifest template, and the approved policy forbids
inventing a cap, so any bound requires a separate decision. Disclosure and
advance-notice are not implemented in this repository yet.

## Not authorised

Production implementation, fund movement, production keys or genesis, signing,
deployment or launch.
