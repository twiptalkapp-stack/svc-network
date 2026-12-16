# F2 founder decision package: staking, validators and self-bond funding

Status: **PROPOSAL ONLY FOR NUMERIC VALUES; STRUCTURAL POLICY DECISION
RECORDED**. No value in this document is approved. F2 Decision 1 = A2 is
recorded as a founder policy decision only. No numeric value is approved and no
implementation is authorized. No consensus parameter, genesis file, key,
deployment or network was changed. F2 remains **BLOCKED**.

Verification status (2026-12-13): every numeric proposal has been checked
against the current implementation and tests. The structural blocker is
confirmed. See `docs/evidence/2026-12-13-f2-proposal-verification/`. Verification
is evidence only; it approves no value.

## Recorded founder decision (2026-12-13)

**F2 Decision 1 = A2: treasury-funded and treasury-owned initial validator
self-bonds.** Recorded as founder policy/decision only. Treasury is debited and
remains the bond owner/refund recipient; each unique operator is the validator
operator and receives commission only; treasury receives the self-bond share of
rewards and can unbond/replace; treasury bears slashing. Implementation is not
authorized. Numeric values, validator identities and the self-bond budget remain
open. See `docs/evidence/2026-12-13-f2-decision-1-a2/DECISION.md`.

## Independent design review status (2026-12-13)

Two internal fresh-context, read-only reviewers examined A2 against the code at
`b25247b80cbf3925bc25e59a393c67dbe66ae21f`. Both verdicts are **not safe to
implement now**; A2 is conditionally implementable only after the preconditions
below. These are internal reviews, **not an external audit**; E2 remains open.

The reviews confirm the structural blocker and add these implementation-blocking
findings:

- A2 is not implemented. Adding only an owner field is unsafe: the operator-
  keyed `TxUndelegate` path can still unbond the treasury bond, and
  `MatureUnbonding` would refund the operator, transferring treasury principal.
- Treasury is a single ed25519 account. The intended 2-of-3 custody is off-chain
  and not protocol-enforceable. A compromised key can unbond every treasury bond
  and remove the active set immediately; the 21-day unbonding does not prevent
  the halt.
- The operator has no principal at risk under A2. Slashing hits treasury only;
  there is no operator deposit, commission escrow or operator-level tombstone.
- Self-bond rewards, unbonding/refund authority, unjail authority, replacement,
  slashing destination, schema/migration, manifest owner fields and ledger-level
  operator uniqueness are undesigned or unchanged.
- The reward pool has no on-chain tranche/vesting. The current code distributes
  the whole pool at the next epoch, so a 50M pool funded at once is drained at
  once, not over 24 months.
- Any new owner/operator field must be bound in both `SigningBytes` and
  `ConsensusRegistrationBytes`; otherwise a relayer can change the owner or
  operator without invalidating the signature.

Full reviews and the implementation-requirements proposal:
`docs/evidence/2026-12-13-f2-decision-1-a2/A2-DESIGN-REVIEW.md`,
`reviewer-a-internal.md` and `reviewer-b-internal.md`.

## A2 implementation preconditions (not authorized)

A2 must not be implemented until all of these are recorded and separately
approved:

1. The A2 decision record is in the repository (this decision) and the decision
   and blocker registers reflect it.
2. Treasury key control is decided: on-chain threshold/multisig or timelock
   with a guardian veto, or an explicit founder acceptance of the single-key
   risk with compensating operational controls.
3. Operator accountability is decided: accept no operator principal at risk, or
   add an operator deposit/escrow that is slashable first, with an operator
   tombstone.
4. The ownership/authority matrix is approved: one authoritative
   `SelfBondOwner`, owner-keyed unbond/refund, owner/operator reward split,
   owner unjail, operator top-up rejected or routed to a separate bond, and a
   defined replace/rotate path.
5. The slashing destination is approved. To make "treasury bears slashing"
   true, the destination must be a sink distinct from the owner (for example
   burn); `treasury:<owner>` makes treasury whole and contradicts the policy.
6. A schema/migration plan is approved and tested. Adding fields changes the
   genesis and persisted-state schema; a 2->3 migration must set
   `SelfBondOwner = Operator` and `RefundAddress = Delegator` for legacy state.
7. The reward-pool schedule is approved: fees-to-pool or fees-to-treasury, pool
   size, duration and per-epoch emission/tranches. The current code drains the
   whole pool in one epoch.
8. The tests and evidence listed in the design review are committed, including
   the operator-cannot-unbond regression, signing-domain binding, migration,
   manifest and fuzz tests; `go test ./... -race` passes; a second independent
   review is complete. An external audit remains required for E2.
9. No production key, genesis, signature, deployment or launch occurs before
   F5/F6.

## 1. What is already implemented

The staking module is parameter-gated and disabled by default. It has no
fallback economic or consensus values. A partial or zero-value configuration is
rejected.

- Parameters and validation: `node/internal/ledger/staking.go`
  (`StakingParams`, `ValidateStakingParams`). The validator enforces positive
  self-bond and delegation minimums, a positive `max_validators`, commission
  bounds at or below 10,000 bps, `min_commission_bps <= max_commission_bps`, a
  positive epoch length, positive unbonding, a positive power scale, slash
  fractions at or below 10,000 bps, non-negative jail time, a positive downtime
  window, `max_downtime_blocks < downtime_window_blocks`, a positive evidence
  window, and `unbonding_seconds >= evidence_max_age_seconds`.
- Genesis funding: `node/internal/ledger/state.go` (`ValidateStakingGenesis`).
  Every staking operator and delegator must have a **liquid** genesis
  allocation. Self-bonds and genesis delegations are debited from those
  allocations, preserving the 10,000,000,000 SVC supply.
- Active set: `node/internal/ledger/staking.go` (`selectActiveSet`,
  `EndBlockStaking`). Eligible validators are sorted by bonded stake descending
  and consensus address ascending, then capped by `max_validators`. The set is
  recomputed at `height % epoch_blocks == 0`, or when a pending validator
  update exists.
- Slashing and jailing: `node/internal/ledger/staking.go` (`applySlash`,
  `SlashDoubleSign`, `SlashDowntime`, `ProcessDowntime`,
  `ProcessMisbehavior`). Double-sign evidence tombstones the validator and
  removes it from the active set. Downtime jails the validator after the
  configured missed-block threshold. Unbonding entries created at or after the
  infraction height are slashable. Replayed, future, expired and
  unknown-validator evidence is rejected and not recorded.
- Rewards: `node/internal/ledger/staking.go` (`DistributeRewards`). The module
  never mints. Rewards come only from an explicitly funded reward pool.
  Commission is paid to the operator; the remainder is split between self-bond
  and delegations proportionally. Rounding remains in the pool.
- Manifest validation: `node/internal/mainnet/manifest.go`
  (`validateValidators`, `validateGenesisValidators`, `Assess`). Mainnet
  requires staking enabled, unique base64 ed25519 consensus keys, unique valid
  operator addresses, an `hsm`/`remote`/`tpm`/`kms` signer with an external
  watermark, and a staking validator set that matches the manifest validator
  list. Fewer than four validators is recorded as a blocker and makes
  `Assess` return `OK=false`.

Representative tests:

- `node/internal/ledger/staking_test.go`:
  `TestStakingParamsRejectDefaultsAndPartialConfig`,
  `TestStakingGenesisValidation`, `TestCreateValidatorDelegateAndEpochSelection`,
  `TestUndelegateUnbondingAndMaturity`, `TestRewardsCommissionDistribution`,
  `TestDoubleSignSlashTombstoneAndReplay`, `TestSlashDestinationTreasury`,
  `TestDowntimeJailAndUnjail`, `TestDowntimeWindowCountsNonConsecutiveMisses`,
  `TestCreateValidatorRequiresConsensusProof`,
  `TestStakingDisabledRejectsStakingTransactions`,
  `TestMaxValidatorsSelectionRotatesByStake`,
  `TestStakingSupplyConservationUnderAllOperations`,
  `TestDowntimeMaxMustBeLessThanWindow`,
  `TestDowntimeJailsAtWindowBoundary`,
  `TestDowntimeIgnoresValidatorsNotInLastCommit`.
- `node/internal/ledger/staking_slashing_test.go`:
  `TestUnbondingStakeIsSlashedForEvidence`,
  `TestUnbondingCreatedBeforeInfractionIsNotSlashed`,
  `TestExpiredEvidenceIsRejectedAndNotRecorded`,
  `TestFutureEvidenceIsRejected`,
  `TestEvidenceForUnknownValidatorIsRejectedAndNotRecorded`,
  `TestEvidenceWindowMustFitInsideUnbonding`,
  `TestReDelegateReactivatesInactiveValidator`,
  `TestTombstonedValidatorCannotReturnToActiveSet`.
- `node/internal/mainnet/manifest_test.go`:
  `TestValidateAcceptsCompleteCandidate`,
  `TestValidateRejectsDuplicateKeysAndOperators`,
  `TestValidateRequiresStakingGenesis`, `TestAssessRecordsExternalGates`.

## 2. Structural blocker: unique operators versus liquid self-bond funding

This is a launch-blocking decision, not a numeric parameter.

- `node/internal/mainnet/manifest.go` (`validateValidators`) rejects a duplicate
  operator address. Each validator must have its own operator account.
- `node/internal/ledger/state.go` (`ValidateStakingGenesis`) requires every
  staking validator operator to have a **liquid** genesis allocation. The
  self-bond is debited from that allocation.
- The approved four-allocation table has only the treasury bucket liquid.
  Founder and other-founders are vesting; participation is locked. See
  `docs/MAINNET-CANDIDATE-STATUS.md` and `node/internal/ledger/state.go`.
- Therefore a mainnet candidate with four to six **unique** operator addresses
  cannot pass `ValidateStakingGenesis`: those operators have no liquid genesis
  allocation. Using the treasury address for every validator fails the unique
  operator check. Splitting the approved allocations is not permitted without a
  new founder decision.

### Options for founder decision

| Option | What changes | Assessment |
|---|---|---|
| A1. Treasury-funded grant; operator owns the self-bond | Genesis schema/validation: a unique operator receives the self-bond, while an approved liquid funder (treasury) is debited. | Preserves allocations and unique operators, but is a 100-150M SVC grant unless a lock/clawback or enforceable off-chain agreement is added. Not safe without those controls. |
| A2. Treasury-funded, treasury-owned self-bond (recommended) | Genesis schema/validation: treasury is debited and remains bond owner/refund recipient; the unique operator receives commission only; treasury receives the self-bond share of rewards and can unbond/replace. | Preserves allocations and unique operators without a permanent principal transfer. Requires ownership, reward-routing and unbonding-authority changes plus tests/review. Centralises initial validator control in treasury. |
| B. Split treasury into separate liquid operator allocations | The approved allocation table and `ValidateAllocationSet`. | Changes the approved 500M treasury allocation and the four-ID allocation set. Requires a separate allocation decision. Not recommended now. |
| C. Relax unique-operator enforcement | Manifest and/or staking validation. | Weakens operator separation and the manifest's defence against shared control. Not recommended. |
| D. Use the treasury address as every validator operator | No code change. | Fails the current unique-operator check and collapses operator separation. Not recommended. |
| E. Single-validator bootstrap, then add validators post-genesis | No schema or allocation change; uses post-genesis transfers and `TxCreateValidator`. | Violates the four-independent-initial-validator policy and leaves a single-validator launch. Not recommended for mainnet without a founder policy change. |

**Recorded founder decision (2026-12-13):** option A2. It preserves the approved
allocation table and operator separation without transferring treasury principal
to operators. The protocol change adds a self-bond funder/owner field and routes
the funded bond's rewards and refund to the funder. It is a genesis
schema/protocol change and must not be implemented silently. Implementation is
not authorized; it requires the independent design review, a written
implementation proposal, tests and separate founder authorization. Option A1
remains the alternative if the founder later changes direction.

## 3. Recommended numeric values (proposal only)

Units: 1 SVC = 100,000,000 base units.

| Area | Parameter | Recommended value | Base units / notes | Status |
|---|---|---|---|---|
| Self-bond | `min_self_bond` | 10,000,000 SVC | 1,000,000,000,000,000 | Implemented parameter; value proposed |
| Self-bond | Initial self-bond per validator | 25,000,000 SVC | 2,500,000,000,000,000 | Genesis value; proposed |
| Delegation | `min_delegation` | 1,000 SVC | 100,000,000,000 | Implemented parameter; value proposed |
| Active set | `max_validators` | 100 | Initial active-set cap; review at 50 active validators. Not a permanent hardcoded ceiling. | Implemented parameter; value proposed |
| Commission | `min_commission_bps` | 500 (5%) | - | Implemented parameter; value proposed |
| Commission | `max_commission_bps` | 2,000 (20%) | - | Implemented parameter; value proposed |
| Commission | Change limits | Fixed at registration for launch | No commission-change transaction exists. A future change tx should allow at most one change per 30 days, at most 5 percentage points per change, with 7-day notice and the same 5%-20% bounds. | Protocol change required for change limits |
| Epoch | `epoch_blocks` | 86,400 | About 24 hours at a 1-second block time; actual duration depends on block time. | Implemented parameter; value proposed |
| Unbonding | `unbonding_seconds` | 1,814,400 (21 days) | - | Implemented parameter; value proposed |
| Evidence | `evidence_max_age_seconds` | 1,209,600 (14 days) | Must be <= unbonding. Leaves a 7-day buffer before unbonding matures. | Implemented parameter; value proposed |
| Double sign | `slash_double_sign_bps` | 500 (5% of bonded stake) | Permanent tombstone and removal from the active set. | Implemented behaviour; value proposed |
| Downtime | `slash_downtime_bps` | 1 (0.01% of bonded stake) | One slash at jailing, not per missed block. | Implemented behaviour; value proposed |
| Downtime | `jail_seconds` | 86,400 (24 hours) | Manual unjail and re-bond required. | Implemented parameter; value proposed |
| Downtime | `downtime_window_blocks` | 10,000 | About 2.8 hours at 1-second blocks. | Implemented parameter; value proposed |
| Downtime | `max_downtime_blocks` | 2,000 | 20% of the window; more than this triggers the downtime slash and jail. | Implemented parameter; value proposed |
| Slashing | `slash_destination` | `burn` | Neutral destination; avoids directing penalties to a controlled account. | Implemented parameter; value proposed |
| Power | `power_scale` | 1 SVC | 100,000,000 base units per consensus power unit. Total power remains far below the CometBFT limit. | Implemented parameter; value proposed |
| Rewards | Inflation | Zero | No minting. Supply remains capped at 10,000,000,000 SVC. | Proposed policy; D5 approval required |
| Rewards | Reward source | Transaction fees (credited to treasury by the current code) plus an optional fixed treasury-funded reward pool; fees are not automatically routed to the pool | If approved, a fixed 50,000,000 SVC pool over 24 months, funded in approved tranches, with no automatic top-up. | Proposed policy; D5/D6 approval required |

### Initial validators and funding

- At least four independent validators; target six for the operational drill.
  Four is the one-fault-tolerance floor under the more-than-two-thirds quorum
  rule. Six is a drill target, not a protocol minimum.
- Each validator must have a unique operator address, a unique consensus public
  key, a unique host/machine and an independent custody arrangement. The
  manifest enforces unique operator addresses and consensus keys. It does not
  enforce unique hosts or providers; the physical rehearsal and attestation
  must do that.
- Operator separation: the operator account that receives commission and funds
  operations must be separate from the consensus key holder. No shared operator,
  consensus key, host, cloud account or provider failure domain.
- Self-bond funding: use option A2 (treasury-funded, treasury-owned) or A1
  (operator-owned grant with lock/clawback). A budget of 100,000,000 SVC funds
  four validators at 25,000,000 SVC each; 150,000,000 SVC funds six. This is
  20-30% of the 500,000,000 SVC treasury, leaving 400M/350M SVC before the
  optional 50M reward pool, or 350M/300M if that pool is also treasury-funded.
  The founder must approve the exact budget, ownership model and operators.
- Only public consensus keys and operator addresses are collected. No private
  key, seed or passphrase is committed or shared.

### Verification notes (2026-12-13)

- Every numeric value in section 3 passes the current `ValidateStakingParams`
  constraints. The 25,000,000 SVC self-bond produces 25,000,000 consensus power
  with `power_scale = 1 SVC`; six validators produce 150,000,000 power, far
  below CometBFT's `MaxTotalVotingPower`.
- The treasury residual after 100M/150M self-bond is 400M/350M SVC before the
  optional 50M reward pool. If the pool is also treasury-funded, the residual is
  350M/300M. The earlier "350-400M for operations and rewards" wording was
  incomplete.
- Four to six equal validators tolerate one fault, not two. Five or six improve
  redundancy, but seven equal validators are needed for two-fault tolerance.
- The optional 50M/24-month reward pool implies 16.67-25% gross annual yield to
  the treasury on a 25M treasury-owned self-bond at four to six validators. The
  operator receives only commission: about 0.83-5% annual on a 25M bond at
  5-20% commission. It is a policy choice, not a validated market rate.
- Full evidence: `docs/evidence/2026-12-13-f2-proposal-verification/`.

## 4. Safety implications

- **Economic security at launch is limited.** Only the treasury bucket is
  liquid. The recommended self-bond budget bonds 100-150M SVC, which is 1-1.5%
  of total supply. The chain therefore relies on the known initial validator
  set and social consensus as well as stake. A larger self-bond budget would
  increase economic security but reduce treasury liquidity.
- **Four to six equal validators tolerate one fault, not two.** Five or six
  improve redundancy and reduce correlated-failure probability, but do not raise
  the BFT fault-tolerance count above one under equal stake; seven equal
  validators are needed for two faults. Unequal stake changes the percentages.
  The founder-approved physical rehearsal at the target size is still an
  external gate.
- **The optional 50M reward pool implies 16.67-25% gross annual yield to the
  treasury on a 25M treasury-owned self-bond at four to six validators; the
  operator's commission is about 0.83-5% annual at 5-20% commission.** It is
  2,083,333 SVC/month total. This may be a deliberate bootstrap subsidy, but it
  is not a market-validated rate. The founder must approve the size, duration
  and funding source separately.
- **Unbonding versus evidence.** A 21-day unbonding period with a 14-day
  evidence window keeps pending unbonding slashable for the whole window and
  leaves a 7-day buffer. A residual window remains if evidence is included late;
  this is a documented residual risk, not a solved problem.
- **Double-sign versus downtime.** A 5% double-sign slash with permanent
  tombstone is a strong safety penalty. A 0.01% one-time downtime slash plus a
  24-hour jail is a liveness penalty. The current code applies the downtime
  slash once at jailing, not per missed block.
- **Commission is fixed at registration.** There is no commission-change
  transaction. If the founder wants change limits, a new transaction type and
  validation are required. Do not add a change path silently.
- **Evidence replay map has no pruning.** It grows by one key per accepted
  infraction. A retention policy is needed before a long-lived public network.
  Pruning keys older than the evidence window is a possible protocol change, but
  it needs review and a timestamped record.
- **Manifest checks are not a substitute for independent review.** Unique
  operators and keys are schema checks. Host independence, provider
  independence, key custody and anti-rollback require physical evidence.
- **No defaults.** Every value is explicit. A partial configuration fails
  closed. This package does not change that behaviour.

## 5. Exact founder decisions requested

1. **Structural choice:** recorded 2026-12-13 as option A2 (treasury-funded,
   treasury-owned self-bond). This is policy only; implementation is not
   authorized. The remaining numeric and identity decisions are still open.
2. **Numeric values:** approve or change the values in the table in section 3.
   The next numeric decision is the initial validator count and self-bond
   budget (four or six validators; 100M or 150M SVC). See
   `docs/evidence/2026-12-13-f2-decision-1-a2/next-decision-2.md`.
3. **Initial validator set:** approve at least four validators and the target
   six. Identities, public keys and operator addresses are collected after
   approval; no private keys.
4. **Self-bond funding:** approve the treasury-funded budget (100M SVC for four
   validators, 150M SVC for six), the ownership model (A2 treasury-owned or A1
   operator-owned with lock/clawback), and the exact funding source.
5. **Reward policy:** approve zero inflation and either fees only or the fixed
   50M SVC treasury-funded reward pool.
6. **Commission changes:** approve fixed-at-registration for launch, or
   authorise a future commission-change transaction with the proposed limits.
7. **Protocol work:** authorise the code, tests and independent review needed
   for the chosen structural option (A2 or A1) and, if chosen, the
   commission-change transaction and evidence retention policy.

## 6. Validation plan after approval

Do not run these against production data or create production keys.

```bash
cd node
go vet ./...
go test ./internal/ledger -run 'Staking|Slashing|Unbonding|Downtime|Reward' -count=1
go test ./internal/mainnet -count=1
go test ./... -count=1
go test ./... -race -count=1
```

On a non-production manifest, after the founder supplies public keys and
operator addresses:

```bash
svc-node mainnet validate-manifest --manifest <non-production-manifest>
svc-node mainnet verify --manifest <non-production-manifest>
```

The mainnet candidate must also pass the independent review and the physical
validator rehearsal. Those are external gates and are not satisfied by this
document.

## 7. Non-claims

This package does not approve any parameter, create a genesis file, generate or
derive a production key or address, sign an artifact, deploy software, expose an
endpoint or launch a network. It does not change a consensus parameter or the
address encoding. It does not claim an external audit or an independent
security review. The 2026-12-13 verification bundle is evidence only and records
no numeric approval. The 2026-12-13 A2 decision is recorded as policy only and
authorizes no implementation. F2 remains **BLOCKED**.

## Validator policy approved 2026-12-16

These are policies, not numbers. Every numeric parameter below remains open.

- **PERMISSIONLESS ADMISSION (2026-12-16):** anyone meeting the published,
  objective technical and economic requirements may operate a validator without
  personal approval from the founder or a central administrator. No
  discretionary allowlist and no founder-veto admission mechanism may be
  introduced; objective protocol safety requirements and consensus rules still
  apply. Recorded in
  `docs/evidence/2026-12-16-founder-f2-permissionless-admission/DECISION.md`.
- **UNIFORM BOND (2026-12-16):** every validator faces the same published bond
  requirement, with no founder, insider or other special discount. The amount
  comes from the staking economics review and is not guessed or invented. See
  `docs/evidence/2026-12-16-founder-f2-uniform-bond/DECISION.md`.
- **REWARDS FROM PARTICIPATION (2026-12-16):** validator rewards come
  exclusively from the existing 6,500,000,000 SVC participation allocation, with
  no additional minting and no supply expansion, and the same published rules
  apply to all eligible validators. Reward rates, schedules and release of
  locked participation funds are not authorised. See
  `docs/evidence/2026-12-16-founder-f2-rewards-from-participation/DECISION.md`.
- **DETERMINISTIC PENALTIES (2026-12-16):** penalties and slashing are
  transparent, deterministic, protocol-defined, proportionate, publicly
  documented and applied equally; double-signing and prolonged downtime may
  incur defined penalties under specified rules; there is no discretionary
  founder intervention and no selective exemption. Amounts, evidence windows and
  unbonding durations are not decided. See
  `docs/evidence/2026-12-16-founder-f2-deterministic-penalties/DECISION.md`.
- **UNIFORM UNBONDING (2026-12-16):** all validators follow the same published,
  protocol-defined unbonding period; the duration is selected after evaluating
  security, slashing exposure and liquidity, and no number is invented here. See
  `docs/evidence/2026-12-16-founder-f2-uniform-unbonding/DECISION.md`.
- **PERMISSIONLESS DELEGATION (2026-12-16):** SVC holders may delegate stake to
  validators without running a node, retain ownership of delegated tokens, and
  face rewards and slashing under transparent, deterministic, published rules.
  Commission caps, reward rates, slashing shares and unbonding duration are not
  decided. See
  `docs/evidence/2026-12-16-founder-f2-permissionless-delegation/DECISION.md`.
- **DELEGATOR EXIT RIGHTS (2026-12-16):** delegators may switch validators or
  undelegate at any time, subject only to the same published, protocol-defined
  unbonding period and objective protocol security rules. No discretionary
  permission, founder approval or administrator approval is required. The
  unbonding duration and other numeric parameters remain open. See
  `docs/evidence/2026-12-16-founder-f2-delegator-exit-rights/DECISION.md`.
- **COMMISSION DISCLOSURE (2026-12-16):** validators set their own commission;
  it is publicly visible to delegators before delegation, there are no hidden
  deductions, and changes are announced in advance under a common published rule
  applied to every validator. Caps, notice periods and numeric limits are not
  decided. See `docs/evidence/2026-12-16-founder-f2-commission-disclosure/DECISION.md`.
- **NO PERMANENT VALIDATOR MAXIMUM (2026-12-16):** there is no permanent maximum
  validator count; the set is open-ended on objective requirements, and no
  hard-coded permanent cap or discretionary founder admission may be introduced.
  See `docs/evidence/2026-12-16-founder-f2-no-validator-cap/DECISION.md`.
