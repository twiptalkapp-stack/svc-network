# Founder decision record: SVC monetary policy — fixed supply and participation-funded rewards

Decision ID: `D5-MONETARY-POLICY-2026-12-13`
Date: 2026-12-13
Status: **APPROVED — policy only**

## Decision

The founder approves the following SVC monetary policy:

- Fixed maximum supply of **10,000,000,000 SVC**.
- **No additional inflationary issuance or minting above the cap.**
- Validator and participation rewards must be distributed from the existing
  **6,500,000,000 SVC participation allocation**, moving reserved allocation
  into circulation rather than increasing total supply.
- Treasury-funded validator bond principal remains **treasury-owned** and is
  **not a reward**.

Exact founder instruction:

> The founder has now explicitly approved this SVC monetary policy: fixed
> maximum supply of 10,000,000,000 SVC; no additional inflationary issuance or
> minting above the cap; validator and participation rewards must be distributed
> from the existing 6,500,000,000 SVC participation allocation, moving reserved
> allocation into circulation rather than increasing total supply;
> treasury-funded validator bond principal remains treasury-owned and is not a
> reward.

## Scope

This is a **policy-only** decision. It does not authorize or implement any code,
schema, consensus parameter, genesis, production key, signature, deployment or
launch change.

It does **not** approve:

- any reward rate, emission schedule, per-epoch amount, release cadence or
  issuance amount;
- any validator commission value or commission-change rule;
- the participation release authority, signer set, threshold, timelock or
  custody arrangement;
- the treasury bond budget, per-validator cap, treasury custody model or
  treasury authorization mechanism;
- the fee policy or fee destination;
- numeric staking, slashing, unbonding, jail or validator-count parameters;
- any allocation address, validator identity, key, genesis, signature,
  deployment, public endpoint or Mainnet activation.

D5, D6, D12, F2 and F3 remain **BLOCKED** on the remaining numeric and authority
decisions. No Mainnet GO is authorized.

## What this resolves

This records the founder’s monetary-policy direction:

1. The 10,000,000,000 SVC maximum supply is fixed.
2. There is no inflation or minting above the cap.
3. Validator and participation rewards are funded by releasing the existing
   participation allocation into circulation.
4. Treasury-funded validator bond principal is treasury property and is not a
   reward.

## What remains open

- The reward rate, emission schedule, release cadence and per-epoch amount.
- The participation release authority and custody/authorization model.
- Validator commission bounds and any commission-change rule.
- The fee policy and fee destination.
- Treasury bond budget, per-validator/per-operator caps and treasury
  authorization.
- Slashing fractions, jail duration, evidence window and slashing destination.
- Unbonding period and redelegation policy.
- Numeric staking and validator-count parameters.
- Allocation addresses, validator identities and custody arrangements.
- External audit, signed release, deployment and Mainnet activation.

## Current implementation status

The current code already has a fixed `MaxSupply` and no minting function. It does
**not** yet implement the approved participation-funded reward path:

- `RewardPool` is funded by `TxFundRewards` from any liquid account
  (`node/internal/ledger/tx.go`), not specifically from the participation
  allocation.
- The participation allocation is `KindLocked` and has no release transaction;
  its full total is counted as locked in `State.CheckInvariants` and
  `State.SupplyView` (`node/internal/ledger/state.go`,
  `node/internal/ledger/staking.go`).
- `StakingState.DistributeRewards` distributes the pool but does not track
  participation reserved, released or distributed amounts
  (`node/internal/ledger/staking.go`).
- Treasury-funded bond principal and rewards are not separated in the current
  validator model.

The exact required changes, invariants, tests and migration implications are in
`TECHNICAL-REVIEW.md` in this bundle. This decision does not authorize their
implementation.

## Recorded in

- `docs/DECISION-REGISTER.md` D5.
- `docs/STATUS.md` founder decision register item 4 (D5).
- This evidence bundle.

## Non-claims

No production key, seed, address, genesis, signature, release, deployment,
public endpoint or network launch was created or authorized. No consensus
parameter, address encoding, allocation total or protocol implementation was
changed. No reward rate, schedule, commission or issuance amount is approved.
No external audit was performed. This is a policy record, not a signed
activation authorization and not a Mainnet GO.
