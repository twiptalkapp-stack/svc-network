# Simulation-only economic parameters (non-binding)

Status: **SIMULATION-ONLY. NOT APPROVED. NON-BINDING.**

Every number in this file is a proposal or a value used only to exercise the
code and tests. None is approved, and none may be used to configure a public
network. A value becomes binding **only** when the founder records an explicit
decision that names the value. No such decision exists for any value below.

These numbers were checked for *implementation compatibility* (they satisfy the
current validation rules and tests). Compatibility is not approval.

## Staking and validator parameters

| Parameter | Provisional value | Status |
|---|---|---|
| `min_self_bond` | 10,000,000 SVC | SIMULATION-ONLY — NOT APPROVED |
| Initial self-bond per validator | 25,000,000 SVC | SIMULATION-ONLY — NOT APPROVED |
| Initial self-bond budget | 100,000,000 SVC (4 validators) or 150,000,000 SVC (6) | SIMULATION-ONLY — NOT APPROVED |
| `min_delegation` | 1,000 SVC | SIMULATION-ONLY — NOT APPROVED |
| `max_validators` | 100 | SIMULATION-ONLY — NOT APPROVED |
| `min_commission_bps` | 500 (5%) | SIMULATION-ONLY — NOT APPROVED |
| `max_commission_bps` | 2,000 (20%) | SIMULATION-ONLY — NOT APPROVED |
| `epoch_blocks` | 86,400 | SIMULATION-ONLY — NOT APPROVED |
| `unbonding_seconds` | 1,814,400 (21 days) | SIMULATION-ONLY — NOT APPROVED |
| `evidence_max_age_seconds` | 1,209,600 (14 days) | SIMULATION-ONLY — NOT APPROVED |
| `slash_double_sign_bps` | 500 (5% of bonded stake) | SIMULATION-ONLY — NOT APPROVED |
| `slash_downtime_bps` | 1 (0.01% of bonded stake) | SIMULATION-ONLY — NOT APPROVED |
| `jail_seconds` | 86,400 (24 hours) | SIMULATION-ONLY — NOT APPROVED |
| `downtime_window_blocks` | 10,000 | SIMULATION-ONLY — NOT APPROVED |
| `max_downtime_blocks` | 2,000 | SIMULATION-ONLY — NOT APPROVED |
| `slash_destination` | `burn` | SIMULATION-ONLY — NOT APPROVED |
| `power_scale` | 1 SVC | SIMULATION-ONLY — NOT APPROVED |

## The "1.25M" figure is not an approved operator deposit

A figure of **1,250,000 SVC** appears in the repository only as the arithmetic
result of a **5% double-sign slash on a provisional 25,000,000 SVC self-bond**.
It is **not** an operator deposit, and no operator deposit exists in the code:

- The current staking model has **no operator deposit** and no operator-level
  tombstone.
- Adding an operator deposit is an explicitly open founder decision (see the A2
  design review preconditions).
- Therefore the 1.25M figure is **SIMULATION-ONLY — NOT APPROVED** and must not
  be read as an approved operator deposit or slash amount.

## Participation release and reward pool

| Parameter | Provisional value | Status |
|---|---|---|
| Optional reward pool size | 50,000,000 SVC | SIMULATION-ONLY — NOT APPROVED; superseded by the 2026-12-13 monetary policy |
| Optional reward pool duration | 24 months | SIMULATION-ONLY — NOT APPROVED; superseded by the 2026-12-13 monetary policy |
| Optional monthly pool rate | ≈ 2,083,333 SVC/month | SIMULATION-ONLY — NOT APPROVED |
| D12 release amount / rate / epoch limit / start / duration / curve | unspecified | FOUNDER-ONLY — NOT APPROVED |
| D12 activation date | unspecified | FOUNDER-ONLY — NOT APPROVED |

The 50M/24-month reward pool was a proposal in `docs/F2-STAKING-DECISION-PACKAGE.md`.
It is **superseded** by the 2026-12-13 monetary policy: rewards must come from
the existing 6,500,000,000 SVC participation allocation, with no inflation and no
minting. It is recorded here only so it is not mistaken for an approved value.

## Binding policies that override any provisional number

- Maximum supply is 10,000,000,000 SVC; no inflation; no minting above the cap.
- Rewards come only from the existing 6,500,000,000 SVC participation
  allocation.
- Treasury-funded validator bond principal remains treasury-owned.
- D12 zero release remains the default.
- No unilateral admin minting.

## Rule for future values

A numeric value is binding only if a founder decision record:

1. names the exact value and unit,
2. states the scope (which network, which activation),
3. is dated and attributable to the founder, and
4. is referenced from `docs/DECISION-REGISTER.md`.

Absent all four, treat the value as simulation-only.
