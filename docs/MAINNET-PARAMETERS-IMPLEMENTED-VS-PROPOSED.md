# Mainnet staking parameters: implemented versus proposed

Status: **NO NUMERIC VALUE IN THIS FILE IS APPROVED.**
This document records what the code enforces, which test proves it, and what
value the repository merely proposes. A value becomes binding only when a
founder decision record names it. Until then every number below is
SIMULATION-ONLY.

Approved today, and not part of the open set:

- Total supply cap `10,000,000,000 SVC`, enforced by
  `node/internal/ledger/state.go` and covered by
  `TestStakingSupplyConservationUnderAllOperations`.
- The four-allocation, separate-custody policy and the 2-of-3 treasury
  arrangement, approved as policy in
  `docs/evidence/2026-12-13-founder-f1-decision-1-policy/DECISION.md` and
  `docs/evidence/2026-12-13-founder-f1-decision-2-policy/DECISION.md`.
- Governance disabled at launch, approved as policy in
  `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md`.

Units: 1 SVC = 100,000,000 base units.

## 1. The 16 staking parameters

Validation lives in `ValidateStakingParams` (`node/internal/ledger/staking.go`,
lines 84-155). The table gives the rule the code enforces, the test that
covers it, and the proposal.

| # | Parameter | Code rule | Test | Proposed value | Approval |
|---|---|---|---|---|---|
| 1 | `min_self_bond` | positive base-unit amount; a bonded validator below it is not `Active` (`staking.go:198`, `:505`) | `TestStakingParamsRejectDefaultsAndPartialConfig`, `TestStakingGenesisValidation` | 10,000,000 SVC | NOT APPROVED |
| 2 | `min_delegation` | positive base-unit amount; delegation and undelegation reject below it (`tx.go`) | `TestCreateValidatorDelegateAndEpochSelection` | 1,000 SVC | NOT APPROVED |
| 3 | `max_validators` | positive; active set is the top `max_validators` by stake (`staking.go:338`) | `TestMaxValidatorsSelectionRotatesByStake` | 100 | NOT APPROVED |
| 4 | `min_commission_bps` | `<= max_commission_bps`, `max_commission_bps <= 10000` | `TestRewardsCommissionDistribution` | 500 (5%) | NOT APPROVED |
| 5 | `max_commission_bps` | `<= 10000` | `TestRewardsCommissionDistribution` | 2000 (20%) | NOT APPROVED |
| 6 | `epoch_blocks` | positive; selection runs when `height % epoch_blocks == 0` (`staking.go:353`) | `TestCreateValidatorDelegateAndEpochSelection` | 86,400 | NOT APPROVED |
| 7 | `unbonding_seconds` | positive and `<= maxStakingDurationSeconds`; must be `>= evidence_max_age_seconds` | `TestUndelegateUnbondingAndMaturity` | 1,814,400 (21 days) | NOT APPROVED |
| 8 | `power_scale` | positive base-unit amount; consensus power = bonded / power_scale (`staking.go:303`) | `TestStakingGenesisValidation`, `TestPoSSimulationLargeValidatorSet` | 1 SVC | NOT APPROVED |
| 9 | `slash_double_sign_bps` | `<= 10000`; applied once, then a permanent tombstone (`staking.go:543`) | `TestDoubleSignSlashTombstoneAndReplay` | 500 (5%) | NOT APPROVED |
| 10 | `slash_downtime_bps` | `<= 10000`; applied once at jailing (`staking.go:557`) | `TestDowntimeJailAndUnjail` | 1 (0.01%) | NOT APPROVED |
| 11 | `jail_seconds` | `>= 0` and `<= maxStakingDurationSeconds` | `TestDowntimeJailAndUnjail` | 86,400 (24 hours) | NOT APPROVED |
| 12 | `downtime_window_blocks` | positive | `TestDowntimeWindowCountsNonConsecutiveMisses`, `TestDowntimeJailsAtWindowBoundary` | 10,000 | NOT APPROVED |
| 13 | `max_downtime_blocks` | positive and strictly less than `downtime_window_blocks` | `TestDowntimeMaxMustBeLessThanWindow` | 2,000 | NOT APPROVED |
| 14 | `slash_destination` | required when any slash fraction is non-zero; `burn` or `treasury:<account>` (`staking.go:31-32`, `:159`) | `TestSlashDestinationTreasury` | `burn` | NOT APPROVED |
| 15 | `evidence_max_age_seconds` | positive; `unbonding_seconds >= evidence_max_age_seconds` | `TestStakingParamsRejectDefaultsAndPartialConfig` | 1,209,600 (14 days) | NOT APPROVED |
| 16 | `enabled` | when false, all other parameters must be zero and every staking transaction is rejected | `TestStakingDisabledRejectsStakingTransactions` | `true` at launch | NOT APPROVED |

Two rules are worth calling out because they constrain the choices rather than
just validating them:

- **Unbonding must cover the evidence window.** `unbonding_seconds >=
  evidence_max_age_seconds` exists so a validator cannot unbond and escape a
  slash for an infraction that is still inside the evidence window. Choosing
  21 days and 14 days satisfies it with a 7-day buffer. Choosing 21 days and
  30 days fails validation.
- **Downtime maximum must be strictly inside the window.**
  `max_downtime_blocks < downtime_window_blocks` prevents a configuration
  where every validator is jailed at once by a window equal to the threshold.

## 2. Numbers outside the parameter set

| Item | Current state | Approval |
|---|---|---|
| Supply cap | 10,000,000,000 SVC, enforced | APPROVED (policy) |
| Initial self-bond per validator | genesis value; 25,000,000 SVC proposed | NOT APPROVED |
| Initial self-bond budget | 100,000,000 SVC for four validators, 150,000,000 for six | NOT APPROVED |
| Allocation split and vesting tranches | implemented and tested; the specific split is a founder decision | PARTLY APPROVED (policy only) |
| Inflation | zero; no minting path exists (`TestNoMintTransactionType`) | PROPOSED POLICY (D5) |
| Fee destination | treasury, per current code | PROPOSED POLICY (D5) |
| Reward pool | none funded; a fixed pool is proposed | NOT APPROVED |
| Commission change limits | no commission-change transaction exists at all | NOT IMPLEMENTED |
| Operator deposit | does not exist in the code; the "1.25M SVC" figure is only 5% of a provisional 25M self-bond | NOT IMPLEMENTED |

## 3. Risks per parameter group

**Self-bond and delegation minimums (1, 2, 16).** These set who can join. Under
decision A2 the treasury funds and owns the initial self-bonds, so
`min_self_bond` is not an economic barrier for the initial set. It only binds
later, permissionless entrants. Setting it high enough to matter economically
also excludes small operators; setting it low makes a sybil set cheap. The code
enforces whatever value is chosen; the choice is economic policy.

**Active-set cap (3).** The cap is a parameter, not a protocol constant, so it
can be raised without a code change. The risk is a cap so low that the set is
captured, or so high that block times degrade. The proposal's note to review at
50 active validators is a policy statement, not an enforced rule.

**Commission bounds (4, 5).** Only registration-time values are enforced.
There is no commission-change transaction, so the bounds cannot be evaded today
and also cannot be corrected after registration without a protocol change. A
validator that registers at the minimum keeps it forever, which may be
unattractive to operators. This is a design gap, not a parameter value.

**Epoch and unbonding (6, 7, 15).** Long epochs make stake changes slow; short
epochs cost more computation. Unbonding must dominate the evidence window. Both
are enforced; the trade-off is policy.

**Slashing (9-14).** The double-sign slash is applied once and followed by a
permanent tombstone, and a replay cannot slash twice
(`TestDoubleSignSlashTombstoneAndReplay`). `burn` avoids directing penalties to
a controlled account. The known structural gap is that under A2 a slash burns
treasury capital, not operator capital, and an operator can re-register with a
new consensus key. That gap is recorded in
`docs/evidence/2026-12-13-f2-decision-1-a2/reviewer-a-internal.md` and is a
founder decision, not a parameter value.

**Power scale (8).** `1 SVC` per power unit keeps total voting power far below
the CometBFT `int64` limit for the approved supply. A much smaller scale would
risk overflow at large bonds; a much larger one would reduce voting resolution.

## 4. What may be recommended

Only this, and only as a proposal already on record:

- The values in section 1 are **compatible with the implementation**: they pass
  `ValidateStakingParams`, the staking genesis validator and the full test
  suite. That is the whole claim.
- Where the approved policy already constrains a value, the constraint is
  stated as a rule, not a number: unbonding at least the evidence window,
  downtime threshold strictly inside the window, governance disabled, supply
  capped, zero inflation.
- No default applies if the founder stays silent. `config/staking.template.json`
  is empty and `ValidateStakingParams` rejects an empty enabled configuration
  (`TestStakingParamsRejectDefaultsAndPartialConfig`).

## 5. Verification commands

```
cd node && go test ./internal/ledger -run 'TestStaking|TestDowntime|TestDoubleSign|TestMaxValidators|TestSlashDestination|TestRewardsCommission|TestUndelegate' -count=1
cd node && go test ./internal/genesis -run TestStakingGenesis -count=1
cd node && go test ./internal/mainnet -run 'TestValidate|TestManifest' -count=1
python3 scripts/mainnet/check_authorization_pack.py
```

A passing run proves the code enforces the rules in section 1. It proves
nothing about the chosen numbers.
