# Read-only technical review: enforcing the fixed cap and participation-funded rewards

Status: **READ-ONLY REVIEW. NO CODE OR PROTOCOL CHANGE IS AUTHORIZED.**
This review records what the current implementation does, what must change to
enforce the 2026-12-13 monetary policy, and which invariants and tests are
required. No file, code, schema, genesis, key or consensus parameter was
changed by this review.

## 1. Current implementation

### Fixed supply and no minting

- `MaxSupply = "1000000000000000000"` (10,000,000,000 SVC) is a constant in
  `node/internal/ledger/state.go`.
- `ParticipationTotal = "650000000000000000"` (6,500,000,000 SVC) and
  `KindLocked` are also defined in `state.go`.
- `ValidateAllocationSet` (`state.go`) pins the four allocation IDs, totals,
  kinds, tranche counts and the max-supply sum. `validateApprovedAllocations`
  re-checks the same design on persisted state.
- `newStateWithApprovals` creates a liquid account only for `KindLiquid`
  allocations. The participation allocation is `KindLocked` and receives no
  liquid balance.
- There is no mint function. `StakingState.DistributeRewards`
  (`node/internal/ledger/staking.go`) moves `RewardPool` funds to accounts; it
  does not create new supply.
- `applySlash` (`staking.go`) burns slashed funds or credits
  `slash_destination`; it does not mint.
- `FeePolicy` (`node/internal/ledger/fees.go`) credits fees to the treasury
  allocation address; it does not mint.

### Current reward funding path

- `TxFundRewards` is a staking transaction (`node/internal/ledger/tx.go`). It
  debits the sender's liquid balance and adds the amount to
  `StakingState.RewardPool`.
- Any liquid account can fund the pool. The transaction does not require the
  funds to come from the participation allocation.
- The participation allocation is locked and has no release transaction.
  Therefore the current code cannot fund validator rewards from the
  participation allocation.
- `DistributeRewards` distributes the whole pool at an epoch, proportionally to
  active validators; commission goes to the operator and the remainder is
  split between self-bond and delegations. Rounding remains in the pool.
- There is no `ParticipationReserved`, `ParticipationReleased`,
  `ParticipationDistributed` or `ParticipationRewardPool` state.

### Current supply accounting

`State.CheckInvariants` (`staking.go`, `checkInvariantsWithApprovals`) computes:

```text
liquid + vesting_unclaimed + locked + bonded + unbonding + reward_pool + burned
  == MaxSupply
```

For `KindLocked`, `locked` is the full `a.Total`. `State.SupplyView` reports
`locked = a.Total`, `reward_pool = Staking.RewardPool`, and
`total_supply = MaxSupply - burned`.

This accounting cannot represent a participation release: moving value from
`locked` to `reward_pool` would double-count unless `locked` is reduced by the
released amount.

## 2. Required changes

### 2.1 Participation reserve and circulation accounting

Add an explicit released amount to the participation allocation or a separate
participation state:

- `Allocation.Released string` for `KindLocked` (or a dedicated
  `ParticipationState`).
- `ParticipationReserved = ParticipationTotal - Released`.
- `ParticipationReleased` = cumulative amount moved from the locked reserve to
  the reward pool.
- `ParticipationDistributed` = cumulative amount moved from the reward pool to
  validator/delegator accounts.
- `ParticipationRewardPool` = released but undistributed participation rewards.
  If the existing `RewardPool` is retained, it must be participation-sourced
  only; otherwise add a separate pool and stop using the general pool for
  validator rewards.

Required semantics:

- A participation release moves `amount` from the locked reserve to the
  participation reward pool. It does not change `MaxSupply` or total supply.
- Reward distribution moves `amount` from the participation reward pool to
  liquid accounts. It does not change `MaxSupply` or total supply.
- A release cannot exceed `ParticipationReserved`.
- Distribution cannot exceed `ParticipationRewardPool`.
- `ParticipationReserved + ParticipationReleased == ParticipationTotal`.
- `ParticipationRewardPool + ParticipationDistributed == ParticipationReleased`
  if the participation pool is the only source.
- No negative amounts.

### 2.2 Participation release transaction

Add a dedicated transaction, for example `TxReleaseParticipationRewards`:

- `allocation_id = "participation"` or an explicit participation source.
- `amount`.
- `expiry`/`valid_until`.
- Authorization by the approved participation release authority. That authority
  is **not approved** by this decision; D12 remains open.
- Move `amount` from `ParticipationReserved` to `ParticipationRewardPool`.
- Emit an event with the released amount and remaining reserve.
- Use a new signing domain and bind `allocation_id`, `amount`, `expiry`,
  `chain_id`, sender and nonce.
- Do not mint. Do not credit treasury or any operator directly.

The existing `TxFundRewards` must be restricted, repurposed or deprecated for
validator rewards. A treasury-funded reward pool contradicts the approved
policy that validator and participation rewards come from the participation
allocation. If a general reward pool is retained for another purpose, it must
not be used to pay validator rewards.

### 2.3 Reward distribution

- `DistributeRewards` must draw only from the participation reward pool.
- It must reject or cap any distribution that would exceed
  `ParticipationRewardPool`.
- Commission goes to the operator; the self-bond share goes to
  `SelfBondOwner`; delegation shares go to delegators.
- Rounding remains in the pool.
- No minting, no negative pool, no distribution from treasury liquid or fees.

### 2.4 Fees

- Current fees go to treasury and do not mint.
- The approved policy does not authorize fee-funded validator rewards. Keep fees
  separate from the participation reward pool unless a separate founder decision
  changes the fee destination.
- Invariant: a fee credit increases treasury liquid; it does not change
  `MaxSupply`, `ParticipationReserved` or `ParticipationRewardPool`.

### 2.5 Slashing

- `applySlash` must continue to burn or credit a neutral destination; it must
  not mint.
- `Burned` increases only by the slashed amount actually removed from supply.
- A treasury-destination slash credits treasury liquid; supply conservation
  remains `MaxSupply`.
- For treasury-owned bonds, use `burn` or a neutral sink, not
  `treasury:<owner>`; the latter makes treasury whole and contradicts
  “treasury bears the loss.”
- Slashing reduces principal, not participation rewards. It must not credit the
  operator or the participation reward pool.

### 2.6 Treasury bond principal versus rewards

Under the proposed dual-funding model:

- Treasury-funded `SelfBond` is treasury-owned principal. It is not a reward and
  is not counted in `ParticipationRewardPool`.
- Self-funded `SelfBond` is operator-owned principal.
- Validator rewards for both funding modes come from the participation reward
  pool.
- Commission goes to the operator; the self-bond share goes to
  `SelfBondOwner`; delegation shares go to delegators.
- Unbonding maturity returns principal to `RefundAddress` (treasury or
  operator). It is not a reward.
- Slashing reduces the owner’s principal and/or unbonding amount; it does not
  create a reward.
- `TreasuryBonded`/`TreasuryBondUnbonding` must be separate from
  `ParticipationRewardPool` and `ParticipationDistributed`.

## 3. Required invariants

1. `MaxSupply` is the fixed 10,000,000,000 SVC constant; no code path can
   increase it or mint above it.
2. `total_supply = MaxSupply - Burned`.
3. `liquid + vesting_unclaimed + participation_reserved +
   participation_reward_pool + bonded + unbonding + burned == MaxSupply`.
4. `ParticipationReserved + ParticipationReleased == ParticipationTotal`.
5. `ParticipationRewardPool + ParticipationDistributed == ParticipationReleased`
   when the participation pool is the only source.
6. `ParticipationReleased <= ParticipationTotal`.
7. `ParticipationDistributed <= ParticipationReleased`.
8. `ParticipationRewardPool >= 0`; no negative amounts.
9. `Burned <= MaxSupply`.
10. Fees credit treasury liquid and do not change `MaxSupply` or participation
    reserve.
11. Slashing burns or credits a neutral destination; it does not mint.
12. Treasury-funded `SelfBond` principal is not a reward and is not included in
    `ParticipationRewardPool`.
13. `TreasuryBonded` equals the sum of treasury-owned self-bonds; it is separate
    from participation reward accounting.
14. Reward distribution never exceeds `ParticipationRewardPool`.
15. Rounding remains in the participation reward pool.
16. No distribution or release can create a negative reserve or pool.

## 4. Tests

### Cap and minting
- `TestMaxSupplyConstantUnchanged`
- `TestNoMintPathInRewards`
- `TestNoMintPathInFees`
- `TestNoMintPathInSlashing`
- `TestTotalSupplyNeverExceedsMaxSupply`

### Participation release and circulation
- `TestParticipationReleaseMovesLockedToRewardPool`
- `TestParticipationReleaseCannotExceedReserved`
- `TestParticipationReservedReleasedInvariant`
- `TestParticipationRewardPoolDistributionInvariant`
- `TestParticipationReleaseDoesNotChangeTotalSupply`
- `TestParticipationDistributionDoesNotChangeTotalSupply`
- `TestParticipationReleaseRequiresApprovedAuthority`
- `TestParticipationReleaseRejectsExpiredInstruction`

### Reward distribution
- `TestRewardDistributionCannotExceedParticipationPool`
- `TestRewardDistributionRoundingStaysInPool`
- `TestCommissionAndSelfBondRewardRouting`
- `TestTreasuryBondRewardComesFromParticipationPool`
- `TestSelfFundedBondRewardComesFromParticipationPool`

### Fees and slashing
- `TestFeesDoNotMint`
- `TestSlashingBurnConservesSupply`
- `TestSlashingTreasuryDestinationConservesSupply`
- `TestTreasuryBondPrincipalSlashIsNotReward`
- `TestSlashDoesNotCreditParticipationPool`

### Treasury bond separation
- `TestTreasuryBondPrincipalNotInRewardPool`
- `TestTreasuryUnbondRefundIsPrincipalNotReward`
- `TestTreasuryBondRewardAndPrincipalSeparateAccounting`

### Migration and compatibility
- `TestMigrationV2ToV3ParticipationAccounting`
- `TestMigrationRejectsNonParticipationRewardPool` (or explicit legacy
  handling)
- `TestSupplyViewParticipationFields`
- `TestGenesisParticipationReleasedIsZero`
- `FuzzParticipationRewards`

## 5. Migration and compatibility

- Add the participation fields to `Allocation`, `State` or a dedicated
  participation state. Bump `SchemaVersion` (coordinate with the dual-funding
  v3 change; one coordinated schema bump is safer than two).
- 2→3 migration: `Released = 0`, `ParticipationReserved = ParticipationTotal`,
  `ParticipationRewardPool = 0`, `ParticipationDistributed = 0`; validate.
- Existing `RewardPool` must not be silently reclassified as participation
  funds. If it is non-zero, fail closed or move it to an explicit legacy or
  treasury bucket under a separate approved action. A migration that treats
  treasury-funded rewards as participation would violate the policy.
- `State.CheckInvariants`, `CheckCommittedInvariants`, `SupplyView`,
  `ValidateAllocationSet` and `validateApprovedAllocations` must understand the
  new fields.
- `TxFundRewards` semantics change. Use a new signing domain for the
  participation release transaction; keep `SVC-TX/2` for legacy. Bind
  `allocation_id`, `amount`, `expiry`, `chain_id`, sender and nonce.
- Existing CLI/query tests that assert `locked` or `reward_pool` values must be
  updated when implementation is approved.
- No genesis, key, consensus parameter or allocation total changes are
  authorized by this review.

## 6. Tests run / results

- Go tests: **not run**; Go was unavailable in the environment.
- Read-only arithmetic check: 10,000 illustrative random cases,
  `invariant_failures = 0` for
  `reserved + released == total`,
  `reward_pool + distributed == released`, and
  `accounted == max_supply`.
- No repository files were modified by the review itself.

## 7. Remaining risks

- The participation release authority, schedule and amount are unapproved.
- A treasury-funded reward pool is not compliant with the new policy and must
  be restricted or migrated explicitly.
- Existing `RewardPool` state may contain treasury-funded rewards; migration
  must not silently reclassify them.
- The fixed cap is only as strong as the invariant checks and the absence of a
  mint path; tests must cover every credit path.
- Treasury bond principal and participation rewards are separate accounting
  domains; mixing them would create an ownership or minting defect.
- This is an internal review, not an external audit.
