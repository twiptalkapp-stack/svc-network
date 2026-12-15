# D12 technical prerequisites: participation release authority

Status: **READ-ONLY DESIGN REVIEW. NO IMPLEMENTATION IS AUTHORIZED.**

This file lists the concrete protocol, signing, test and migration work needed
before any D12 release authority can be activated. It builds on
`docs/evidence/2026-12-13-founder-monetary-policy/TECHNICAL-REVIEW.md`.

## 1. Current code paths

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
- `applySlash` (`staking.go`) burns or credits `slash_destination`; no mint.
- `FeePolicy` (`node/internal/ledger/fees.go`) credits fees to treasury; no
  mint.
- There is no participation release transaction, no participation schedule, no
  participation pause flag and no participation-specific reward pool.

## 2. Required state and parameters

Add, with no defaults:

- `ParticipationScheduleHash string`
- `ParticipationStartEpoch uint64`
- `ParticipationEpochLength uint64`
- `ParticipationPerEpochCap string`
- `ParticipationTotalCap string` (must equal 6,500,000,000 SVC)
- `ParticipationEndEpoch uint64` or equivalent total-cap end condition
- `ParticipationPaused bool`
- `ParticipationLastReleasedEpoch uint64`
- `ParticipationReleased string`
- `ParticipationDistributed string`
- `ParticipationRewardPool string`
- `ParticipationReserved` derived as `ParticipationTotal - ParticipationReleased`
- `LegacyRewardPool string` or explicit legacy flag for the existing general
  `RewardPool`

Do not supply numeric values in this package.

## 3. Transaction and epoch hooks

### Option A — deterministic schedule

- Add an epoch hook in `EndBlockStaking` / `EndBlock` to release the scheduled
  amount when the epoch is due.
- Enforce `ParticipationLastReleasedEpoch` to prevent double release.
- Enforce per-epoch cap, total cap, remaining reserve and pause flag.
- Move funds from `ParticipationReserved` to `ParticipationRewardPool`.
- No per-release signature.

### Option B — threshold-authorized releases

- Add `TxReleaseParticipationRewards` with:
  - `ScheduleHash`
  - `EpochIndex`
  - `Amount`
  - `Destination` (fixed to participation reward pool; reject any other)
  - `Nonce`
  - `ExpiryHeight`/`ExpiryTime`
  - `AuthorityID` and threshold signatures
- Verify threshold on-chain or use an explicitly approved audited off-chain
  threshold signer. An off-chain single signature does not enforce the threshold
  on-chain.
- Reject replay by epoch, nonce and chain/domain.
- Enforce per-epoch and total caps; reject redirect.

### Pause transaction

- Add `TxPauseParticipationRewards` / `TxUnpauseParticipationRewards` or an
  equivalent protocol-native pause flag.
- Pause-only authority cannot release, redirect, amend amounts or move treasury
  funds.
- Unpause requires a timelock and the approved authority or a protocol upgrade.

## 4. Signing domains and binding

- New domain for Option B, e.g. `SVC-PARTICIPATION-RELEASE/1` (illustrative).
- New domain for pause/unpause, e.g. `SVC-PARTICIPATION-PAUSE/1`.
- Bind `chain_id`, type, schedule hash, epoch index, amount, fixed destination,
  nonce, expiry and authority ID.
- Threshold signatures must cover the exact canonical bytes.
- Do not silently change `SVC-TX/2` semantics; keep it for legacy transactions.
- Any unbound field is a signature-malleability bug.

## 5. Supply and participation invariants

1. `ParticipationReserved + ParticipationReleased == ParticipationTotal`.
2. `ParticipationReleased == ParticipationRewardPool + ParticipationDistributed`
   when the participation pool is the only source.
3. `ParticipationReleased <= ParticipationTotal`.
4. `ParticipationDistributed <= ParticipationReleased`.
5. `ParticipationRewardPool >= 0`.
6. No over-release, over-distribution, negative value, double count or replay.
7. `liquid + vesting_unclaimed + participation_reserved +
   participation_reward_pool + bonded + unbonding + burned == MaxSupply`.
8. `total_supply = MaxSupply - Burned`.
9. Fees do not change `MaxSupply` or participation reserve.
10. Treasury bonds and treasury-funded validator principal are separate from
    participation rewards.
11. Existing general `RewardPool` remains legacy and separate; it is never
    counted as participation released or distributed.
12. No minting path.

## 6. Legacy RewardPool migration

- Do not set `ParticipationReleased` from an existing `RewardPool`.
- If `RewardPool > 0` at migration and no explicit legacy classification is
  approved, migration must fail closed.
- Options for an approved legacy action: leave it as a separate
  `LegacyRewardPool`, return it to its funders, or burn it under a separate
  decision. None is approved here.
- `DistributeRewards` must not pay participation rewards from the legacy pool.
- Tests must prove legacy funds are not reclassified.

## 7. Tests

- `TestZeroReleaseDefault`
- `TestParticipationReservedReleasedInvariant`
- `TestParticipationReleasedEqualsPoolPlusDistributed`
- `TestReleaseCannotExceedReserved`
- `TestReleaseCannotExceedPerEpochCap`
- `TestReleaseCannotExceedTotalCap`
- `TestReleaseCannotRedirect`
- `TestReleaseReplayRejected`
- `TestReleaseDomainBinding`
- `TestReleaseScheduleHashBinding`
- `TestReleaseExpiryRejected`
- `TestPauseStopsRelease`
- `TestPauseCannotRedirect`
- `TestUnpauseRequiresTimelock`
- `TestThresholdReleaseRequiresThreshold` (Option B)
- `TestThresholdReleaseRejectsSingleSigner` (Option B)
- `TestLegacyRewardPoolNotParticipation`
- `TestMigrationFailsClosedOnNonZeroRewardPool`
- `TestSupplyConservationWithParticipation`
- `TestNoMintPath`
- `TestFeesSeparateFromParticipation`
- `TestTreasuryBondSeparateFromParticipation`
- `FuzzParticipationRelease`

## 8. Migration and compatibility

- Add the participation fields to state and, if needed, `Allocation`.
- Coordinate with the dual-funding schema bump; one versioned migration is
  safer than two.
- Migration defaults: `Released = 0`, `Reserved = ParticipationTotal`,
  `ParticipationRewardPool = 0`, `ParticipationDistributed = 0`,
  `Paused = true` (zero release).
- Preserve legacy `RewardPool`; fail closed if non-zero and unclassified.
- Update `State.CheckInvariants`, `CheckCommittedInvariants`, `SupplyView`,
  `ValidateAllocationSet` and `validateApprovedAllocations`.
- Update CLI/query tests that assert `locked` or `reward_pool`.
- No genesis, key, consensus parameter or allocation total changes are
  authorized by this review.

## 9. Limitations

- This is an internal review, not an external audit.
- Go tests were not run; Go was unavailable in the prior environment.
- No numeric schedule, rate, amount, custodian, threshold or authority is
  approved.
- No protocol code, schema, consensus parameter, genesis, key, signature,
  release bundle, deployment, public endpoint or launch was changed.
