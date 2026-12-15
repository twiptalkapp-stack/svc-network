# A2 independent design review and implementation preconditions

Status: **INTERNAL REVIEW COMPLETE; A2 IS NOT SAFE TO IMPLEMENT NOW.**
F2 remains **BLOCKED**. This document records internal reviews, not an external
audit. It authorizes no implementation, parameter, validator identity, key,
genesis, signature, deployment or launch.

- **Decision reviewed:** `F2-D1-A2-2026-12-13` — F2 Decision 1 = A2,
  treasury-funded and treasury-owned initial validator self-bonds. Policy only.
- **Code reviewed:** `b25247b80cbf3925bc25e59a393c67dbe66ae21f`.
- **Reviewer A:** fresh-context, read-only; conversation
  `794aa1271ab646d9b51350f5a4e14337`; full text in
  `reviewer-a-internal.md`. Its final message was truncated at section 4.5 by
  the model output limit.
- **Reviewer B:** second fresh-context, read-only; conversation
  `3ec9f0b9f9c04b67bbe6d81e6c8cc9ef`; full text in
  `reviewer-b-internal.md`. It verified Reviewer A and supplied the complete
  implementation-requirements, tests, risks and verdict sections.
- **Implementer verification:** local `go test ./...`, `go test ./... -race`,
  staking/mainnet suites and a temporary Decision 2 arithmetic test at the same
  code state. Outputs are in this directory. The temporary test was deleted
  after capture; no production code was changed.

## Verdict

**Conditional: not safe to implement now.** A2 is implementable in principle,
but the current protocol, custody model and authority paths are not ready.
Adding only an owner field would create a treasury-principal theft path and an
undocumented centralisation risk.

A2 becomes safe to implement only after all conditions in "Preconditions" below
are met and separately approved.

## Critical findings

1. **The decision was not recorded at the reviewed commit.** The repository
   said "no approval" and F2 was BLOCKED. This branch now records
   `F2-D1-A2-2026-12-13` in `DECISION.md`; that resolves the record gap, but it
   does not authorize implementation.
2. **Treasury is a single ed25519 account.** `State.TreasuryAddress()` returns a
   normal allocation account; transactions use one ed25519 signature. There is
   no on-chain multisig, threshold signature, timelock or guardian. The intended
   2-of-3 treasury policy is off-chain. A compromised treasury key can unbond
   every treasury-owned bond and remove the active set at the next block; the
   21-day unbonding period does not prevent the halt.
3. **The operator has no principal at risk.** Under A2, slashing reduces the
   treasury-owned `SelfBond` and delegations. The operator receives commission
   only; there is no operator deposit, commission escrow or operator-level
   tombstone. An operator can equivocate, cost treasury 5% of the bond, lose
   only future commission, and later re-register a new consensus key.
4. **A partial A2 implementation drains treasury.** The operator-keyed paths
   must change atomically with the owner field:
   - `TxUndelegate` authorizes the self-bond branch on `tx.Sender == v.Operator`;
     the operator can unbond treasury's bond.
   - `UnbondingEntry` records only `Delegator`; `MatureUnbonding` refunds that
     address. The operator would receive treasury principal.
   - `DistributeRewards` pays the self-bond reward share to `v.Operator`.
   - `TxDelegate` credits a top-up to `SelfBond` when the sender is the
     operator.
   - `TxUnjail` requires the operator.

## High findings

- **H1 — Replacement is not implementable today.** Full self-bond removal is
  rejected while any delegation remains; there is no operator-change or
  consensus-key-rotation transaction. "Treasury can replace" is not implemented.
- **H2 — Treasury cannot unjail an unresponsive operator.** `TxUnjail` is
  operator-only. An offline operator can leave treasury's capital locked until
  unbonding.
- **H3 — Reward economics were misstated.** Fees go to treasury, not the reward
  pool. The 16.67–25% figure is the gross self-bond yield to treasury at four to
  six validators; the operator's commission is about 0.83–5% annual on a 25M
  bond at 5–20% commission.
- **H4 — Unique operators are enforced only in the manifest.** The ledger does
  not enforce uniqueness at genesis, in committed-state invariants, or in
  `TxCreateValidator`. One operator key can register multiple validators after
  genesis.
- **H5 — No schema/version/migration plan.** Adding owner/refund fields changes
  the genesis and persisted-state schema. The current migration supports only
  1→2; a 2→3 migration and manifest schema update are required.
- **H6 — `slash_destination = treasury:<owner>` contradicts A2.** It credits the
  slashed amount back to the owner, so treasury does not bear the loss. Use a
  sink distinct from the owner (for example burn) or record the contradiction.
- **H7 — Committed-state invariants omit address validation.** `CheckInvariants`
  does not validate `Operator`, `SelfBondOwner` (absent today), account keys or
  module-account conflicts.
- **H8 — The reward pool has no on-chain tranche/vesting.** `DistributeRewards`
  distributes the whole pool at the next epoch. A 50M pool funded at once is
  drained at once, not over 24 months.
- **B2 — New fields must be bound in both signing encoders.** If
  `SelfBondOwner`/`Operator` are added to a transaction but not to
  `SigningBytes` and `ConsensusRegistrationBytes`, a relayer can change them
  without invalidating the signature.
- **B6 — Module accounts must be rejected as owner/operator.** Otherwise
  rewards or slashes can be credited to the governance escrow/burn address and
  break the exact-deposit invariant.
- **M12 — Replacement can drop a 4-validator set to 3.** There is no protocol
  minimum active set. Add-before-remove is a runbook control, not a protocol
  guard.

## Required protocol changes (proposal only; no implementation authorized)

**Ownership model.** Use one authoritative `SelfBondOwner` field. A2 defines
funder = owner = refund recipient. Separate funder/owner fields create an
ambiguity and mismatch attack; a separate `Funder` may be immutable metadata
only, never authority. A1 (operator-owned grant with clawback) is a different
design and is not approved.

**Schema**

- `ledger.Validator`: add `SelfBondOwner string` (`json:"self_bond_owner"`).
  Keep `Operator`.
- `ledger.GenesisValidator`: add `SelfBondOwner string`.
- `ledger.UnbondingEntry`: add `RefundAddress string`; set it to
  `SelfBondOwner` for a self-bond and to `Delegator` for a delegation.
- `mainnet.Validator`: add `SelfBondOwner string`.
- `Tx`: if post-genesis treasury-owned creation is approved, add
  `SelfBondOwner` and `Operator`, and bind both in `SigningBytes` and
  `ConsensusRegistrationBytes`.
- `StakingParams`: no new parameter is strictly required for minimal A2. A
  timelock or operator deposit requires a separately approved parameter.

**Validation**

- `ValidateStakingGenesis`: require `SelfBondOwner` valid and non-empty; require
  `SelfBondOwner != Operator` for A2; require the owner (not the operator) to
  hold the liquid allocation; debit the owner; reject duplicate operators and
  module accounts.
- `initStaking`: debit `gv.SelfBondOwner`; do not fold an operator genesis
  delegation into `SelfBond` when owner and operator differ; require explicit
  owner top-up semantics.
- `TxUndelegate`: self-bond branch authorized by `v.SelfBondOwner`; delegation
  branch unchanged. Full self-bond removal still requires no remaining
  delegations or a defined partial-unbond rule.
- `TxDelegate`: reject an operator top-up of a treasury-owned self-bond, or
  route it to a separate operator bond. Owner top-up is explicit.
- `TxUnjail`: allow the owner or the operator.
- `TxCreateValidator`: if approved, sender = owner, `Operator` distinct and
  valid, and the consensus proof binds both; otherwise restrict A2 to genesis.
- `CheckInvariants` / `CheckCommittedInvariants`: validate `Operator`,
  `SelfBondOwner` and `RefundAddress`; enforce `Owner != Operator`; reject module
  accounts; enforce operator uniqueness if policy requires it; enforce a
  minimum active set if approved.

**State transitions**

- Genesis: treasury is debited once per validator; `SelfBond` is owned by
  treasury; each unique operator is active with commission only.
- Unbond: the owner initiates; the entry records `RefundAddress`; maturity
  credits the owner.
- Re-bond after slash: the owner may top up; the operator may not.
- Replace/rotate: a new owner-authorized operator/consensus-key transaction, or
  a documented add-before-remove manual process. Without one, "treasury can
  replace" is not implemented.

**Rewards and slashing**

- `DistributeRewards`: commission → `v.Operator`; self-bond share →
  `v.SelfBondOwner`; delegator share → `Delegator`. Default empty owner to
  operator only for legacy/non-A2 state.
- Fees: keep treasury routing or move to the pool only with a separate founder
  decision; do not change silently.
- Reward pool: add per-epoch emission or a tranche/vesting schedule before
  funding 50M.
- `applySlash`: the loss is attributed to the owner. For "treasury bears
  slashing", use `burn` or a sink distinct from the owner and test that
  treasury's total decreases. `treasury:<owner>` makes treasury whole.

**Manifest and migration**

- Add `self_bond_owner` to `mainnet.Validator`; cross-check it against staking
  genesis.
- For A2: require `self_bond_owner == treasury allocation address`, require
  `self_bond_owner != operator`, require unique operators, and do not require
  unique owners (treasury owns all).
- `Assess`: flag any A2 validator whose owner is not treasury, and any active
  set below four.
- Bump `SchemaVersion` to 3; support 1→2→3 and 2→3. The 2→3 migration sets
  `SelfBondOwner = Operator` and `RefundAddress = Delegator` for legacy state,
  then validates the result. Keep verification support for v1/v2/v3.

**Docs**

- Keep this decision record and the decision/blocker registers current.
- Update `docs/POS-STAKING.md`, `docs/MAINNET-MANIFEST.md`,
  `config/staking.template.json` and
  `config/mainnet-launch-bundle.template.json` when implementation is approved.
- Correct the reward-economics wording: gross self-bond yield to treasury is
  16.67–25%; operator commission is about 0.83–5% at 5–20% commission.

## Tests and evidence required before implementation

**Ledger/genesis**

- `TestA2GenesisTreasuryFundsSelfBondOperatorSeparated`
- `TestA2GenesisRejectsOperatorWithoutLiquidAllocation`
- `TestA2GenesisRejectsOwnerEqualsOperator`
- `TestA2GenesisRejectsDuplicateOperator`
- `TestA2GenesisRejectsInvalidOwnerAddress`
- `TestA2GenesisRejectsMissingOwner`
- `TestA2GenesisRejectsOperatorAsModuleAccount`

**Authority and exploit regression**

- `TestA2OperatorCannotUnbondTreasurySelfBond`
- `TestA2OwnerCanUnbondTreasurySelfBond`
- `TestA2OperatorCannotTopUpTreasurySelfBond`
- `TestA2OperatorCannotReBondAfterSlash`
- `TestA2OwnerCanReBondAfterSlash`
- `TestA2UnjailByOwner`
- `TestA2UnjailByOperator`
- `TestA2ThirdPartyCannotUnjail`
- `TestA2OwnerCanReplaceOperator`
- `TestA2ConsensusKeyRotation` (if implemented)
- `TestA2TxSigningBindsOwnerAndOperator` (both signing encoders)

**Rewards, slashing, invariants**

- `TestA2RewardsRouteSelfBondShareToOwner`
- `TestA2CommissionOnlyForOperator`
- `TestA2SlashHitsTreasuryWhenDestinationBurn`
- `TestA2SlashDestinationTreasuryDoesNotMakeOwnerWhole` (or a params rejection)
- `TestA2SupplyConservationUnderOwnerOperations`
- `TestA2InvariantsRejectOwnerOperatorConfusion`
- `TestA2InvariantsRejectInvalidOwnerOperatorRefund`
- `TestA2InvariantsRejectModuleAccountOwner`
- `TestA2MinimumActiveSet` (if a guard is added)

**Migration and manifest**

- `TestA2MigrationV2ToV3`
- `TestA2MigrationV1ToV3`
- `TestA2MigrationRejectsMalformedOwner`
- `TestA2MigrationCurrentStateIsByteIdentical`
- `TestA2MigrationRejectsUnknownVersion`
- `TestA2ManifestRequiresSelfBondOwner`
- `TestA2ManifestRejectsOwnerEqualsOperator`
- `TestA2ManifestRequiresTreasuryOwner`
- `TestA2ManifestCrossChecksStakingGenesisOwner`
- Extend `TestValidateRejectsDuplicateKeysAndOperators`

**Property/fuzz**

- `FuzzA2Genesis`
- `FuzzA2UnbondingRefund`
- `FuzzA2Rewards`
- `FuzzA2TxMalleability`

**Evidence to commit**

- Decision record, review records, `go test` output for ledger/mainnet/all/race,
  migration and manifest output, fuzz corpus/output, Go version, repository
  safety output, `git diff --check`, `SHA256SUMS`, and an explicit statement
  that the review is internal and E2 remains open.

## Preconditions and remaining founder decisions

Priority order:

1. **Treasury key control.** On-chain multisig/threshold or timelock with a
   guardian veto, or explicit acceptance of the single-key risk with
   compensating operational controls. This is the largest residual risk.
2. **Operator principal at risk.** Accept no operator capital at risk, or add an
   operator deposit/escrow that is slashable first, with an operator tombstone.
3. **Slashing destination.** `burn` or a sink distinct from the owner, versus
   `treasury:<owner>` (which makes treasury whole).
4. **Reward policy and pool schedule.** Fees to treasury or pool; 50M size,
   24-month duration, source and per-epoch emission/tranches.
5. **Ownership model.** One authoritative `SelfBondOwner`, operator top-up
   rejected or routed to a separate bond.
6. **Post-genesis treasury-owned creation/replacement.** Genesis-only A2, or new
   transaction fields and a two-signature flow. Decide whether "treasury can
   replace" must work dynamically at launch.
7. **Minimum active set.** Protocol guard versus add-before-remove runbook plus
   a launch check.
8. **Transaction expiry.** Add `ExpiryHeight` and bind it in signing bytes for
   treasury unbond safety.
9. **Ledger-level operator uniqueness.** Enforce in genesis, invariants and
   `TxCreateValidator`, or keep manifest-only.
10. **Schema/migration.** Bump to v3 and support 1→2→3 before any production
    state exists; document that it is devnet-only if applicable.
11. **Commission changes.** Fixed at registration versus a change transaction
    with limits; not an A2 blocker but part of operator economics.
12. **Evidence retention.** The evidence replay map has no pruning; not
    A2-specific but relevant to a long-lived chain.

## Conditions to become safe to implement

A2 becomes safe to implement only when all of the following hold:

- `F2-D1-A2-2026-12-13` is recorded in the repository with the exact founder
  instruction, date, scope and non-approvals, and the decision/blocker registers
  are updated.
- The ownership model is approved: one authoritative `SelfBondOwner`,
  owner-keyed unbond/refund, owner/operator reward split, owner unjail, and a
  defined replace/rotate path.
- The full change set is implemented with the tests above, including
  `TestA2OperatorCannotUnbondTreasurySelfBond`,
  `TestA2TxSigningBindsOwnerAndOperator`, migration tests and fuzz tests.
- The treasury key-control and operator principal-at-risk decisions are
  recorded.
- `go test ./... -race`, migration, fuzz and manifest suites pass; a second
  independent review is complete; evidence is committed. An external audit
  remains required for E2.
- No production key, genesis, signature, deployment or launch occurs before
  F5/F6.

## Non-claims

This is an internal review. It is not an external audit, not a third-party
security assessment, and not a substitute for E2. It does not approve A2, any
parameter, validator identity, key, genesis, signature, deployment or launch. It
does not change consensus parameters or address encoding.
