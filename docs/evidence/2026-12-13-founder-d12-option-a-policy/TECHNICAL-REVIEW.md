# Option A technical review: deterministic participation release schedule

Status: **READ-ONLY REVIEW. NO IMPLEMENTATION IS AUTHORIZED.**

This review covers the Option A policy only. It does not repeat the A/B/C
comparison in
`docs/evidence/2026-12-13-founder-d12-participation-authority/D12-DECISION-PACKAGE.md`.
It records the current-code gaps and the prerequisites for a deterministic
protocol epoch release schedule.

## 1. Current code state

- `MaxSupply`, `ParticipationTotal`, `KindLocked` and `Allocation` are in
  `node/internal/ledger/state.go`.
- `ValidateAllocationSet` and `validateApprovedAllocations` pin the four
  allocation totals/kinds and the max-supply sum.
- `newStateWithApprovals` creates liquid accounts only for `KindLiquid`; the
  participation allocation is locked and has no liquid balance.
- `State.CheckInvariants` counts `locked = a.Total` and enforces
  `liquid + vesting_unclaimed + locked + bonded + unbonding + reward_pool +
  burned == MaxSupply`.
- `State.SupplyView` reports `locked = a.Total` and
  `total_supply = MaxSupply - burned`.
- `TxFundRewards` (`node/internal/ledger/tx.go`) debits any liquid sender and
  adds to `StakingState.RewardPool`.
- `StakingState.DistributeRewards` (`node/internal/ledger/staking.go`)
  distributes `RewardPool` proportionally; no mint.
- `EndBlockStaking` (`staking.go`) handles epoch/active-set updates. It has no
  participation release hook.
- There is no participation schedule, schedule hash, pause flag,
  `LastReleasedEpoch`, participation reward pool or release event.
- There is no on-chain protocol-upgrade or timelock mechanism for a schedule
  change. The governance timelock is disabled and text-only.

## 2. Option A implementation shape

Add, with no defaults:

- `ParticipationScheduleHash string`
- `ParticipationStartEpoch uint64`
- `ParticipationEpochLength uint64`
- `ParticipationPerEpochCap string`
- `ParticipationTotalCap string` (must equal 6,500,000,000 SVC)
- `ParticipationEndEpoch uint64` or equivalent end condition
- `ParticipationPaused bool`
- `ParticipationLastReleasedEpoch uint64`
- `ParticipationReleased string`
- `ParticipationDistributed string`
- `ParticipationRewardPool string`
- `ParticipationReserved` derived as `ParticipationTotal - ParticipationReleased`
- `LegacyRewardPool string` or an explicit legacy flag for the existing
  general `RewardPool`

At each due epoch, the protocol releases:

```text
amount = min(per_epoch_cap, total_cap - released, reserved)
```

The release moves `amount` from `ParticipationReserved` to
`ParticipationRewardPool`. It does not change `MaxSupply` or total supply. It
does not create a liquid balance and does not pay an operator directly.

No numeric values are approved.

## 3. Schedule hash and upgrade path

- The exact schedule must be canonically encoded and hashed. The hash must bind
  start epoch, epoch length, per-epoch cap, total cap, end condition and any
  curve.
- The hash must be recorded in genesis or protocol state and covered by the
  release event.
- A schedule change must require a protocol upgrade with a timelock and a new
  approved hash.
- Current code has no on-chain upgrade/timelock mechanism. The “protocol upgrade
  with timelock” is therefore an operational release process plus a state
  migration, unless a new upgrade module is built. This must be explicit in the
  activation decision; it cannot be represented as an existing ledger feature.
- No runtime administrator setter may change the schedule.

## 4. Pause-only authority

- Add a pause flag and a pause/unpause transaction or protocol-native control.
- The pause authority may set `paused = true`; it may not release, redirect,
  amend amounts or unpause outside the approved process.
- Unpause requires a timelock and the approved authority or a protocol upgrade.
- Pause/unpause authority identities, threshold and custodian separation are
  **not approved**.
- The pause authority must be separate from treasury 500M custody.

## 5. Replay and double-release protection

- `ParticipationLastReleasedEpoch` prevents a second release for the same epoch.
- The schedule hash prevents using a different schedule with the same state.
- Release events include epoch, amount, remaining reserve, pool balance and
  schedule hash.
- There is no per-release signature in Option A, so transaction replay does not
  apply to releases; pause/unpause transactions need nonce, chain/domain binding
  and expiry.
- A state rollback or restart must not re-release an already released epoch;
  the persisted `LastReleasedEpoch` and released amount are authoritative.

## 6. Bounds and destination

- Per-epoch cap, total cap of 6,500,000,000 SVC, remaining reserve and end
  condition are enforced before release.
- Destination is fixed to the participation reward pool. There is no arbitrary
  destination field.
- No release to treasury, an operator, a founder or an arbitrary address.
- No release above the remaining reserve; no negative values.

## 7. Accounting invariants

1. `ParticipationReserved + ParticipationReleased == 6,500,000,000 SVC`.
2. `ParticipationReleased == ParticipationRewardPool + ParticipationDistributed`
   when the participation pool is the only source.
3. `ParticipationReleased <= ParticipationTotal`.
4. `ParticipationDistributed <= ParticipationReleased`.
5. `ParticipationRewardPool >= 0`; no negative values.
6. No over-release, over-distribution, double release or double counting.
7. `liquid + vesting_unclaimed + participation_reserved +
   participation_reward_pool + bonded + unbonding + burned == 10,000,000,000 SVC`.
8. `total_supply = MaxSupply - Burned`.
9. Fees remain separate; fees do not change `MaxSupply` or participation
   reserve.
10. Treasury bonds and treasury-funded validator principal remain separate from
    participation rewards.
11. Existing general `RewardPool` remains legacy and separate; it is never
    counted as participation released or distributed.
12. No minting or inflation path.

## 8. Legacy RewardPool

- Current `RewardPool` is a general pool funded by `TxFundRewards` from any
  liquid account.
- It must not be treated as participation funds.
- Migration must fail closed if a non-zero general `RewardPool` exists and no
  explicit legacy classification is approved.
- Do not set `ParticipationReleased` from the existing pool balance.
- Returning or burning a legacy pool requires a separate approved action.
- `DistributeRewards` must not pay participation rewards from the legacy pool.

## 9. Tests

- `TestZeroReleaseDefault`
- `TestParticipationScheduleHashBinding`
- `TestParticipationReleaseAtEpoch`
- `TestParticipationReleaseNotBeforeStart`
- `TestParticipationReleasePerEpochCap`
- `TestParticipationReleaseTotalCap`
- `TestParticipationReleaseRemainingReserve`
- `TestParticipationDoubleReleaseRejected`
- `TestParticipationPauseStopsRelease`
- `TestParticipationPauseCannotRedirect`
- `TestParticipationUnpauseRequiresTimelock`
- `TestParticipationScheduleChangeRequiresUpgradeHash`
- `TestLegacyRewardPoolNotParticipation`
- `TestMigrationFailsClosedOnNonZeroRewardPool`
- `TestSupplyConservationWithParticipation`
- `TestNoMintPath`
- `TestFeesSeparateFromParticipation`
- `TestTreasuryBondSeparateFromParticipation`
- `FuzzParticipationSchedule`

## 10. Migration and compatibility

- Add the participation fields to state and, if needed, `Allocation`.
- Coordinate with the dual-funding schema bump; one versioned migration is
  safer than two.
- Migration defaults: `Released=0`, `Reserved=ParticipationTotal`,
  `ParticipationRewardPool=0`, `ParticipationDistributed=0`,
  `LastReleasedEpoch=0`, `Paused=true` (zero release), schedule hash empty or
  zero.
- Preserve legacy `RewardPool`; fail closed if non-zero and unclassified.
- Update `State.CheckInvariants`, `CheckCommittedInvariants`, `SupplyView`,
  `ValidateAllocationSet` and `validateApprovedAllocations`.
- Update CLI/query tests that assert `locked` or `reward_pool`.
- Pause/unpause transactions need new signing domains and chain/domain binding.
- No genesis, key, consensus parameter or allocation total changes are
  authorized by this review.

## 11. Limitations

- This is an internal review, not an external audit.
- Go tests were not run; Go was unavailable in the prior environment.
- No numeric schedule, rate, amount, start time, duration, curve, pause
  authority, custodian or activation date is approved.
- No protocol code, schema, consensus parameter, genesis, key, signature,
  release bundle, deployment, public endpoint or launch was changed.
