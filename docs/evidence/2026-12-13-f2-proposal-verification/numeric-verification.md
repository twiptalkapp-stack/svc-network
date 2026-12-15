# F2 numeric verification

Every value below is a **proposal**, not an approval. The exact proposed set was
accepted by `ValidateStakingParams` in the temporary verification test. Existing
tests also cover the parameter and genesis paths. Units: 1 SVC = 100,000,000
base units; 1 bps = 0.01%.

## Staking and validator parameters

| Area | Proposed value | Base units / derived | Code constraint and evidence | Result |
|---|---|---|---|---|
| `min_self_bond` | 10,000,000 SVC | 1,000,000,000,000,000 | `ValidateStakingParams` requires a positive base-unit amount. `Active` requires `SelfBond >= MinSelfBond`. | Valid; 1.0% of 10B supply. It is an economic barrier, not a validator cap. |
| Initial self-bond per validator | 25,000,000 SVC | 2,500,000,000,000,000 | `ValidateStakingGenesis` requires positive `self_bond` and `>= min_self_bond`. `PowerForBonded` with `power_scale=1 SVC` yields 25,000,000 power. | Valid; 2.5x the proposed minimum. |
| `min_delegation` | 1,000 SVC | 100,000,000,000 | `ValidateStakingParams` requires a positive amount. Genesis and transaction paths enforce it. | Valid; very low relative to supply. |
| `max_validators` | 100 | — | `ValidateStakingParams` requires `> 0`. `selectActiveSet` caps the active set at this value; there is no hardcoded upper bound. Genesis requires all initial validators to fit. | Valid; 4-6 initial validators fit. The "review at 50" note is policy, not code. |
| `min_commission_bps` | 500 (5%) | — | `ValidateStakingParams` requires `min <= max <= 10000`. Genesis validator commission must be in `[min,max]`. | Valid. |
| `max_commission_bps` | 2,000 (20%) | — | Same as above. | Valid. |
| Commission change limits | Fixed at registration; future change tx proposed at one change/30 days, 5 percentage points/change, 7-day notice | — | No commission-change transaction exists in `tx.go`. `TxCreateValidator` sets commission once. The proposed limits are not implemented. | **Protocol change required.** Do not treat the limits as active. |
| `epoch_blocks` | 86,400 | ~24 hours at a 1-second block time | `ValidateStakingParams` requires `> 0`. `EndBlockStaking` distributes rewards at `height % epoch_blocks == 0`; `EndBlock` recomputes the active set at the same boundary or on a pending update. | Valid. Actual duration depends on block time; the founder must confirm the assumed block time. |
| `power_scale` | 1 SVC | 100,000,000 | `ValidateStakingParams` requires a positive amount. `PowerForBonded` returns at least 1 for any positive bond. 25M SVC -> 25M power; 6 validators -> 150M power, far below `MaxTotalVotingPower` = 1,152,921,504,606,846,975. | Valid; no consensus-limit risk at the proposed size. |

## Slashing, jailing and evidence

| Area | Proposed value | Derived | Code constraint and evidence | Result |
|---|---|---|---|---|
| `slash_double_sign_bps` | 500 (5% of bonded stake) | 1.25M SVC on a 25M self-bond | `ValidateStakingParams` allows `<= 10000`. `applySlash` applies `mulBps` to self-bond, delegations and slashable unbonding entries. `SlashDoubleSign` tombstones the validator and removes it from the active set. | Valid; permanent tombstone is implemented. Whether 5% is a sufficient deterrent is an economic policy choice, not a code constraint. |
| `slash_downtime_bps` | 1 (0.01% of bonded stake) | 2,500 SVC on a 25M self-bond | `ValidateStakingParams` allows `<= 10000`. `ProcessDowntime` slashes once when `MissedBlocks > MaxDowntimeBlocks`; `SlashDowntime` jails and resets the counter. | Valid; one slash at jailing, not per missed block. |
| `jail_seconds` | 86,400 (24 hours) | — | `ValidateStakingParams` requires `>= 0` and bounds overflow. `TxUnjail` requires `blockTime >= JailUntil`, operator authority and `SelfBond >= MinSelfBond`. | Valid. |
| `downtime_window_blocks` | 10,000 | ~2.8 hours at 1-second blocks | `ValidateStakingParams` requires `> 0`. `ProcessDowntime` resets the window at `height - WindowStart >= DowntimeWindowBlocks`. | Valid. |
| `max_downtime_blocks` | 2,000 | 20% of the window | `ValidateStakingParams` requires `> 0` and `< downtime_window_blocks`. | Valid; 20% threshold verified by the temporary test. |
| `evidence_max_age_seconds` | 1,209,600 (14 days) | — | `ValidateStakingParams` requires `> 0` and `<= UnbondingSeconds`. `ProcessMisbehavior` rejects evidence older than this. | Valid. |
| `unbonding_seconds` | 1,814,400 (21 days) | 7-day buffer over the 14-day evidence window | `ValidateStakingParams` requires `> 0`, bounds overflow, and `>= EvidenceMaxAgeSeconds`. `TxUndelegate` creates an entry at `blockTime + UnbondingSeconds`; `MatureUnbonding` credits the delegator at or after completion. | Valid; buffer = 604,800 seconds. Late-evidence residual risk remains documented. |
| `slash_destination` | `burn` | — | `validateSlashDestination` accepts `burn`; `applySlash` increments `Burned`. `SupplyView` subtracts burned from total supply while keeping `MaxSupply` at 10B. | Valid; no controlled-account credit. |

## Rewards and inflation

| Area | Proposed value | Derived | Code constraint and evidence | Result |
|---|---|---|---|---|
| Inflation | Zero | Supply cap 10,000,000,000 SVC | `DistributeRewards` never mints; it pays only from `RewardPool`. `TxFundRewards` moves liquid tokens into the pool. `checkInvariantsWithApprovals` requires liquid + vesting + locked + bonded + unbonding + reward pool + burned = `MaxSupply`. | Valid; zero inflation is compatible with the code. D5 approval still required. |
| Reward source | Transaction fees plus optional fixed treasury-funded pool | — | Fees are credited to the treasury under `FeeDestinationTreasury`. `TxFundRewards` requires a liquid sender and explicit amount; there is no automatic top-up. | Valid as a mechanism. The 50M pool is a policy choice, not a code default. |
| Optional reward pool | 50,000,000 SVC over 24 months | 5,000,000,000,000,000 base units | `TxFundRewards` can fund it in tranches. `DistributeRewards` distributes pro rata to bonded stake, with commission to the operator and the remainder split between self-bond and delegations. | Mechanically valid. Economically aggressive: see `economic-security-review.md`; no value approved. |

## Arithmetic checks

The temporary test asserted:

```text
25,000,000 SVC self-bond -> 25,000,000 consensus power
6 validators -> 150,000,000 power; CometBFT limit 1,152,921,504,606,846,975
unbonding - evidence = 604,800 seconds (7 days)
max_downtime / downtime_window = 20%
4 validators: self-bond budget 100,000,000 SVC = 20% treasury, 1.0% supply
6 validators: self-bond budget 150,000,000 SVC = 30% treasury, 1.5% supply
4 validators: one fault 75.00% (> 66.67%), two faults 50.00% (not > 66.67%)
6 validators: one fault 83.33% (> 66.67%), two faults 66.67% (not > 66.67%)
50M / 24 months = 2,083,333.33 SVC/month total
4 validators: 520,833.33 SVC/month each = 25.00% annual on 25M self-bond
6 validators: 347,222.22 SVC/month each = 16.67% annual on 25M self-bond
treasury residual after self-bond + 50M pool: 350M SVC (4 validators), 300M SVC (6 validators)
```

## Findings requiring correction or founder attention

1. **Treasury residual wording.** `docs/F2-STAKING-DECISION-PACKAGE.md` says the
   100M/150M self-bond leaves 350-400M SVC "for operations and rewards". That is
   true before the optional 50M reward pool. If the pool is also funded from
   treasury, the residual is 300-350M SVC. The package should state both cases.
2. **Fault-tolerance wording.** Four to six equal validators tolerate one
   fault, not two. Five or six improve redundancy and reduce the chance of a
   correlated failure, but do not raise the BFT fault-tolerance count above one.
   Seven equal validators are needed for two faults. The package should say this.
3. **Reward pool size.** 50M over 24 months implies 16.67-25% annual on the
   proposed 25M self-bond before fees and other stake. That may be intentional
   bootstrap subsidy, but it is not a validated market rate. The founder should
   approve the pool size, duration and funding source separately.
4. **Double-sign penalty.** 5% is a moderate penalty, not a maximal one. The
   code supports up to 100% (`10000` bps). The founder should decide whether 5%
   is enough deterrence given the tombstone and social/legal consequences.
5. **Minimum self-bond.** 10M SVC is 1% of supply. It is an economic barrier to
   permissionless participation, not a protocol cap. The founder should assess
   it against the decentralisation goal.
6. **Commission change path.** Fixed-at-registration is the only implemented
   behaviour. The proposed change limits require a new transaction type and
   validation; do not describe them as active.
