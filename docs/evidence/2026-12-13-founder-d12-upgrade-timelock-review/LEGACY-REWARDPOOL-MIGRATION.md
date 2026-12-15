# Legacy general RewardPool migration and classification

Status: **DESIGN/REVIEW ONLY. NO IMPLEMENTATION AUTHORIZED.**

The founder-approved policy requires participation rewards to come only from the
6.5B participation allocation. A pre-existing general `RewardPool` must never be
silently reclassified as participation funds.

## 1. Current state

- `StakingState.RewardPool` is a general pool
  (`node/internal/ledger/staking.go`).
- `TxFundRewards` debits any liquid sender and adds to `RewardPool`
  (`node/internal/ledger/tx.go`).
- `TxFundRewards` does not record contributors or source.
- `DistributeRewards` distributes the whole general pool
  (`node/internal/ledger/staking.go`).
- There is no participation-specific reward pool, released amount or
  participation schedule.
- There is no way to attribute an existing `RewardPool` balance to treasury,
  participation, a founder or arbitrary funders.

## 2. Options

| Option | Description | Safety | Assessment |
|---|---|---|---|
| **L1. Freeze and isolate as legacy** | Move the old `RewardPool` to `LegacyRewardPool`; start `ParticipationRewardPool` at zero; never distribute legacy funds as participation rewards | High; preserves funds; no misclassification | **Recommended** with explicit classification and fail-closed default |
| **L2. Fail closed unless zero** | Refuse migration if `RewardPool != 0` until an operator zeroes it through an approved path | Highest; may block migration | Acceptable fallback; operationally harder |
| **L3. Return to contributors** | Return pro rata to original funders | Cannot be done with current data | Reject; no contributor tracking |
| **L4. Burn** | Burn the legacy pool | Irreversible; needs explicit founder approval | Not a default; separate decision |
| **L5. Reclassify as participation** | Treat the old pool as participation rewards | Violates policy; silently changes ownership | **Forbidden** |

## 3. Recommended strategy: L1 + fail-closed classification

1. Add `LegacyRewardPool string` and `ParticipationRewardPool string` to staking
   state.
2. On migration, inspect the old `RewardPool`:
   - If zero: set `LegacyRewardPool = 0`, `ParticipationRewardPool = 0`,
     `ParticipationReleased = 0`, `ParticipationDistributed = 0`.
   - If non-zero: require an explicit migration classification flag or signed
     migration evidence stating “this is the legacy general pool; it is not
     participation funds.” Without that, **fail closed** and leave the original
     state untouched.
3. On explicit classification:
   - set `LegacyRewardPool = old RewardPool`;
   - set `RewardPool = 0` (or keep it as a legacy alias, but do not use it for
     participation);
   - set `ParticipationRewardPool = 0`;
   - set `ParticipationReleased = 0`;
   - never increase `ParticipationReleased` from the legacy balance.
4. `DistributeRewards` must draw only from `ParticipationRewardPool`; it must
   reject or ignore `LegacyRewardPool`.
5. `TxFundRewards` must be restricted or deprecated for validator rewards. If
   retained, it must fund only the legacy pool, not the participation pool.
6. A later separate founder decision may authorize returning or burning the
   legacy pool. This migration does not.
7. `SupplyView` and query output must show `legacy_reward_pool` and
   `participation_reward_pool` separately.
8. Invariants include `legacy_reward_pool` in supply conservation but exclude it
   from `ParticipationReleased` and `ParticipationDistributed`.

## 4. Migration algorithm

```text
read v2 state
if staking.reward_pool == 0:
    legacy = 0
    participation_pool = 0
    released = 0
    distributed = 0
else:
    require explicit legacy classification
    legacy = staking.reward_pool
    participation_pool = 0
    released = 0
    distributed = 0
    staking.reward_pool = 0
set schema_version = 3
validate supply conservation:
    liquid + vesting_unclaimed + participation_reserved
    + participation_reward_pool + legacy_reward_pool
    + bonded + unbonding + burned == MaxSupply
validate participation invariants
write atomically; keep backup; never overwrite on failure
```

## 5. Failure cases

- Non-zero `RewardPool` without explicit classification: **fail closed**.
- Negative or malformed `RewardPool`: fail closed.
- `LegacyRewardPool + ParticipationRewardPool` not equal to the pre-migration
  reward-pool total: fail closed.
- `ParticipationReleased` derived from legacy balance: reject.
- `DistributeRewards` attempts to use legacy pool: reject.
- Migration output fails invariants: no output, original untouched.
- Existing output/backup conflict: refuse to overwrite.
- Pending schedule plan at migration: reject unless an explicit policy is
  approved.
- Unknown schema version: reject.

## 6. Tests

- `TestMigrationNonZeroRewardPoolUnclassifiedFailsClosed`
- `TestMigrationClassifiesLegacyRewardPool`
- `TestLegacyRewardPoolNotParticipation`
- `TestLegacyRewardPoolNotDistributed`
- `TestSupplyViewLegacyRewardPoolSeparate`
- `TestMigrationV2ToV3WithLegacyPool`
- `TestMigrationV1ToV3`
- `TestMigrationV3ByteIdentical`
- `TestMigrationRejectsMalformedRewardPool`
- `TestMigrationRejectsPendingSchedulePlanWithoutPolicy`
- `FuzzLegacyRewardPoolMigration`

## 7. Security assumptions

- The explicit classification is reviewed and signed by the approved migration
  authority; it is not inferred automatically.
- No contributor-level data exists, so returning funds pro rata is impossible
  without a separate accounting reconstruction.
- Legacy funds remain frozen until a separate approved action.
- No path reclassifies legacy funds as participation.
- Supply conservation is checked before commit.

## 8. Non-claims

No legacy pool is returned, burned or reclassified by this review. No numeric
values, authority identities or migration flags are approved. No protocol code,
schema, consensus parameter, genesis, key, signature, deployment or launch was
changed.
