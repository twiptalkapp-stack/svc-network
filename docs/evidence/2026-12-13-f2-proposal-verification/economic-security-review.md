# F2 economic and security assumptions

Status: **REVIEW ONLY**. No numeric value is approved. F2 remains **BLOCKED**.

## Supply and allocation baseline

- Maximum supply: 10,000,000,000 SVC.
- Treasury: 500,000,000 SVC, liquid.
- Founder: 2,500,000,000 SVC, vesting.
- Other founders: 500,000,000 SVC, vesting.
- Participation: 6,500,000,000 SVC, locked.
- Only treasury is liquid at genesis. This is why the structural self-bond
  funding issue exists; see `structural-blocker.md`.

## Self-bond budget

| Initial validators | Self-bond each | Total budget | Share of treasury | Share of supply | Treasury residual before reward pool |
|---|---:|---:|---:|---:|---:|
| 4 | 25,000,000 SVC | 100,000,000 SVC | 20% | 1.0% | 400,000,000 SVC |
| 6 | 25,000,000 SVC | 150,000,000 SVC | 30% | 1.5% | 350,000,000 SVC |

If the optional 50,000,000 SVC reward pool is also funded from treasury, the
residual becomes:

| Initial validators | Treasury residual after self-bond + 50M reward pool |
|---|---:|
| 4 | 350,000,000 SVC |
| 6 | 300,000,000 SVC |

The current `docs/F2-STAKING-DECISION-PACKAGE.md` says 350-400M remains "for
operations and rewards". That is correct only before the optional 50M pool. The
package should distinguish the two cases.

## Voting power

`power_scale = 1 SVC` means one consensus power unit per 1 SVC bonded.

| Initial validators | Self-bond power each | Total power | CometBFT limit |
|---|---:|---:|---:|
| 4 | 25,000,000 | 100,000,000 | 1,152,921,504,606,846,975 |
| 6 | 25,000,000 | 150,000,000 | 1,152,921,504,606,846,975 |

The proposed set is far below the consensus limit. The limit is not the binding
security constraint at this size.

## Fault tolerance

CometBFT finality requires more than two-thirds of voting power.

Under equal stake:

| Validators | One fault remaining | Two faults remaining | Result |
|---|---:|---:|---|
| 4 | 75.00% | 50.00% | Tolerates one fault, not two. |
| 5 | 80.00% | 60.00% | Tolerates one fault, not two. |
| 6 | 83.33% | 66.67% | Tolerates one fault, not two; 4/6 is exactly two-thirds, not more. |
| 7 | 85.71% | 71.43% | Tolerates two faults. |

Therefore:

- Four is the one-fault-tolerance floor.
- Five or six improve redundancy and reduce the probability of a correlated
  failure, but do not raise the BFT fault-tolerance count above one under equal
  stake.
- Seven equal validators are needed for two-fault tolerance.
- Unequal self-bonds or delegations change the percentages. The proposal does
  not specify initial delegations, so this assessment assumes self-bond-only
  power.

The current package's statement that five or six "improve resilience" is true
in a redundancy sense but should not be read as an increase in BFT fault
tolerance.

## Reward pool economics

Proposed optional pool: 50,000,000 SVC over 24 months, treasury-funded, no
automatic top-up.

```text
50,000,000 / 24 = 2,083,333.33 SVC/month total
4 validators: 520,833.33 SVC/validator/month
              = 6,250,000 SVC/validator/year
              = 25.00% annual on a 25,000,000 SVC self-bond
6 validators: 347,222.22 SVC/validator/month
              = 4,166,666.67 SVC/validator/year
              = 16.67% annual on a 25,000,000 SVC self-bond
```

These yields are before transaction fees and before any other stake. If
treasury delegations or third-party delegations are added, the self-bond share
falls because `DistributeRewards` splits the remainder pro rata across
self-bond and delegations. The operator also receives commission first.

Assessment:

- 16.67-25% annual on self-bond is high for a bootstrap subsidy. It may be
  intentional to attract operators, but it is not a market-validated rate.
- The pool is 10% of treasury and 0.5% of supply. It is affordable once, but it
  has no automatic top-up; operators must not assume it repeats.
- If fee volume is low, the pool is the main operator revenue. If fee volume is
  high, the pool may overpay.
- The founder should approve the pool size, duration, tranche schedule and
  funding source separately. No number is recommended here.

## Slashing economics

- Double sign: 5% of bonded stake, permanent tombstone. On a 25M self-bond,
  the direct slash is 1.25M SVC. The validator also loses future rewards and
  commission and is removed from the active set. Whether 5% is a sufficient
  deterrent depends on the expected profit from equivocation and the
  social/legal consequences. The code supports up to 100% (`10000` bps).
- Downtime: 0.01% of bonded stake, one slash at jailing, plus 24-hour jail and
  removal from the active set. On a 25M self-bond, the direct slash is 2,500
  SVC. The main penalty is lost rewards/commission and the jail, not the slash.
- Slash destination `burn`: burned stake reduces total supply; it does not
  credit a controlled account. This is neutral but deflationary. A treasury
  destination would return the stake to treasury; that is a separate policy
  choice.

## Minimum self-bond and decentralisation

`min_self_bond = 10,000,000 SVC` is 1% of supply. It is an economic barrier to
permissionless participation, not a protocol cap. The working policy says
"permissionless participation with no arbitrary permanent validator cap"; a
high minimum self-bond can still limit participation in practice. The founder
should assess it against the decentralisation goal and the expected token price.
No alternative value is recommended here.

## Commission

- Bounds 5%-20% are within the code's allowed range.
- Commission is fixed at registration; there is no commission-change
  transaction. Operators cannot adjust it without a new protocol transaction.
- The proposed future change limits (one change per 30 days, at most 5
  percentage points, 7-day notice) are **not implemented**. They require a new
  transaction type and validation.
- Whether 5%-20% is sufficient to cover operator costs depends on the reward
  pool and fee volume. The founder should approve the bounds and the change
  policy separately.

## Unbonding and evidence

- 21-day unbonding and 14-day evidence window leave a 7-day buffer.
- `ValidateStakingParams` enforces `unbonding >= evidence`.
- Pending unbonding entries created at or after the infraction height remain
  slashable; entries created before the infraction are not.
- Late evidence beyond 14 days is rejected even if unbonding is still pending.
  This is a documented residual risk, not a solved problem.

## Epoch and block time

`epoch_blocks = 86,400` is about 24 hours at a 1-second block time. The actual
duration depends on the production block time, which is not fixed by this
parameter. The founder should confirm the assumed block time before approving
the epoch length.

## Key residual risks

1. Initial economic security is low relative to total supply: 100-150M SVC
   bonded is 1.0-1.5% of supply. The chain relies on the known initial validator
   set, operator separation, custody and social consensus, not stake alone.
2. Treasury-owned bonds (Option A2) centralise initial validator control in the
   treasury. Operator-owned grants (Option A1) transfer principal to operators
   unless locked/clawed back. Both are founder policy choices.
3. The reward pool can overpay if fees grow or underpay if fees are low; it is a
   fixed subsidy with no automatic adjustment.
4. The evidence replay map has no pruning; it grows by one key per accepted
   infraction. A retention policy is needed before a long-lived public network.
5. Manifest checks enforce unique keys/operators, but not host, provider or
   custody independence. Physical evidence and independent review are still
   required.
6. No external audit or independent security review has been performed for this
   proposal.

## Non-claims

No parameter is approved. No production key, genesis, signature, deployment,
endpoint or launch was created. No consensus parameter or address encoding was
changed. F2 remains **BLOCKED**; Mainnet remains **NO-GO**.
