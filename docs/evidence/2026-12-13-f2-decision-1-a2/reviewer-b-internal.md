# Reviewer B — internal fresh-context A2 review

- **Review type:** internal fresh-context, read-only. **Not an external audit.**
- **Commit reviewed:** `b25247b80cbf3925bc25e59a393c67dbe66ae21f`
- **Conversation:** `3ec9f0b9f9c04b67bbe6d81e6c8cc9ef`
- **Scope:** no files, keys, genesis, signatures, deployments or settings were
  changed. Reviewer B verified Reviewer A's findings against the code and added
  implementation-requirements, tests, risks and a verdict.

---

# Reviewer B — Independent fresh-context review

**Scope:** read-only review of `twiptalkapp-stack/svc-network` at `b25247b80cbf3925bc25e59a393c67dbe66ae21f` (`readiness/f1-f2-ci-2026-12-13`). No files, keys, genesis, signatures or settings were changed. **This is an internal fresh-context review, not an external audit; it does not satisfy E2 or any independent-assurance gate.**

---

## 1. Verification of Reviewer A

| Finding | Verdict | Evidence / correction |
|---|---|---|
| C1 A2 not recorded | **Confirmed** | `docs/evidence/2026-12-13-f2-proposal-verification/founder-decisions.md`: “NO APPROVAL RECORDED”; `docs/MAINNET-BLOCKER-REGISTER.md` F2 = BLOCKED; commit message says “recommend”, not “decide”. |
| C2 treasury single key; 2-of-3 off-chain | **Confirmed** | `node/internal/ledger/fees.go:TreasuryAddress` returns `Allocations["treasury"].Address`; `tx.go:ValidAddress` is a single ed25519 pubkey hash. No multisig type or timelock exists. Under A2, one key can unbond every bond if the unbond path is owner-keyed. |
| C3 operator has no principal at risk | **Confirmed** | `staking.go:Validator` has no operator deposit; `applySlash` reduces only `SelfBond`/`Delegated`; `DistributeRewards` pays `v.Operator` commission + self-bond share. No operator tombstone. |
| C4 owner field alone lets operator capture principal | **Confirmed — critical** | Concrete path below (B1). |
| H1 no full self-bond removal while delegated; no operator/consensus rotation tx | **Confirmed** | `tx.go:validateStaking` `TxUndelegate` rejects zero remaining self-bond if `v.Delegated != 0`; `TxCreateValidator` rejects an existing consensus address; no edit/rotate tx. |
| H2 only operator can unjail | **Confirmed** | `tx.go:validateStaking` `TxUnjail`: `if tx.Sender != v.Operator { fail }`. |
| H3 fees to treasury; 0.83–5% commission | **Confirmed** | `tx.go:Execute` credits `TreasuryAddress()`; arithmetic: 5–20% commission × 16.67–25% gross = 0.83–5% of 25M. |
| H4 unique operators only in manifest | **Confirmed and broader** | `mainnet/manifest.go:validateValidators` is the only uniqueness check. `state.go:ValidateStakingGenesis` has no `seenOperator`; `tx.go:TxCreateValidator` allows one operator to register unlimited validators; `staking.go:CheckInvariants` does not check uniqueness. |
| H5 migration only 1→2 | **Confirmed** | `migrate.go:MigrateStateBytes` accepts only `PreviousSchemaVersion` (1). |
| H6 `slash_destination=treasury:<owner>` makes treasury whole | **Confirmed** | `staking.go:applySlash` credits `accounts[addr].Liquid` with the full slashed amount. If treasury is the bond owner, its total is unchanged. |
| H7 committed invariants omit owner/operator/account addresses | **Confirmed** | `staking.go:CheckInvariants` validates unbonding `Delegator` but not `v.Operator`, `v.SelfBondOwner` (absent), account keys, or module-account conflicts. |
| H8 reward pool has no tranche/vesting | **Confirmed and sharper** | `staking.go:DistributeRewards` distributes `s.RewardPool * bonded / activeTotal` for the **whole pool** each call; `EndBlockStaking` calls it every epoch. A 50M pool is drained in **one epoch**, not 24 months. |
| M1 no tx expiry/height binding | **Confirmed** | `tx.go:Tx` has no expiry/height field; `SigningBytes` binds no height. |
| M3 manifest has no owner field | **Confirmed** | `mainnet/manifest.go:Validator` has `Name`, `Operator`, `ConsensusPubKey`, `Signer` only. |
| M4 genesis operator delegation treated as self-bond | **Confirmed** | `state.go:initStaking`: `if gd.Delegator == gv.Operator { v.SelfBond = addAmount(...) }`. |
| M5 `TxCreateValidator` cannot separate owner/operator | **Confirmed** | `tx.go:executeStaking` sets `Operator: tx.Sender`, `SelfBond: tx.Amount` debited from sender. |
| M6 `TxDelegate` self-bond branch operator-keyed | **Confirmed** | `tx.go:executeStaking` `TxDelegate`: `if tx.Sender == v.Operator { v.SelfBond += ... }`. |
| M7 `UnbondingEntry` lacks source/refund owner | **Confirmed** | `staking.go:UnbondingEntry` has only `Delegator`; `staking.go:MatureUnbonding` credits `u.Delegator`. |
| M9 genesis panic via `mustAmount` | **Partially confirmed; mechanism corrected** | Missing `liquid` key is guarded. The real panic is an unvalidated amount string: `app.go:InitChain` → `validateInitChainValidators` → `GenesisConsensusPowers` → `GenesisValidatorBonded` → `addAmount`/`mustAmount` **before** `NewState` validation. A malformed genesis amount panics the node instead of failing closed. `ValidateStakingGenesis` called directly also panics on an empty `Total`. |
| M12 replacement can drop 4→3 | **Confirmed, precise** | `staking.go:EndBlock`/`CheckCommittedInvariants` enforce only `max_validators`, never a minimum. `mainnet.Assess` records <4 only as a blocker. If removal commits in an earlier block than the replacement’s admission, the set can be 3 for an epoch. Add-before-remove is a runbook control, not a protocol guard. |

---

## 2. Additional findings Reviewer B adds

- **B1 (critical, A2 exploit).** Under A2, treasury’s 25M is stored in `Validator.SelfBond`. The operator can send one `TxUndelegate`:
  - `tx.go:validateStaking` `TxUndelegate`: `if tx.Sender == v.Operator` allows unbonding up to `v.SelfBond`; no ownership check.
  - `tx.go:executeStaking`: creates `UnbondingEntry{Delegator: tx.Sender}`.
  - `staking.go:MatureUnbonding`: credits `u.Delegator` after unbonding.
  Result: the operator receives treasury’s principal. A2 cannot be implemented by adding an owner field to `Validator`; the unbond/refund authority must be changed in the same change set.
- **B2 (critical, signature malleability).** `tx.go:SigningBytes` and `ConsensusRegistrationBytes` do not include any owner/funder field. If A2 adds `SelfBondOwner`/`Operator` to `Tx` without adding them to both encoders, an intermediary can change the owner/operator without invalidating the signature. Any new field must be bound in both.
- **B3 (high, fail-closed ordering).** `app.go:InitChain` validates consensus powers before `ledger.NewState`; malformed genesis amounts panic via `mustAmount` (`amount.go:31`). Return errors, and validate amounts before `GenesisConsensusPowers`.
- **B4 (high, reward pool drain).** As H8; a “50M over 24 months” pool needs an explicit per-epoch emission or a vesting schedule. The current code has neither.
- **B5 (high, operator uniqueness).** `TxCreateValidator` permits one operator key to register many validators; the ledger never enforces uniqueness. This undermines the “unique operator” policy after genesis and enables one key to control many active validators.
- **B6 (medium, module-account owner/operator).** `TxCreateValidator` accepts `GovernanceEscrowAddress()`/`GovernanceBurnAddress()` as sender/operator. `DistributeRewards`/`applySlash` would credit a module account, potentially breaking the escrow exact-deposit invariant. Reject module accounts as owner/operator.
- **B7 (medium, slashing attribution).** `applySlash` credits **all** slashed stake, including delegators’ stake, to `slash_destination`. Under A2, `treasury:<treasury>` makes the owner whole and also pays it delegator penalties. Use `burn` (or a sink distinct from the owner) to make “treasury bears slashing” true.
- **B8 (medium, no minimum active set).** No protocol guard for <4 active validators; add-before-remove is operational only. A protocol minimum or a launch-time manifest check is needed if four is a safety floor.
- **B9 (low, exported panic).** `ValidateStakingGenesis` is exported and panics on malformed allocation totals via `mustAmount(liquid[addr])`; return errors for all inputs.

---

## 3. Required A2 protocol changes (proposal only; no implementation authorized)

**Design choice — one field or two?** Use **one authoritative `SelfBondOwner`** field. A2 defines funder = owner = refund recipient, so separate `Funder`/`Owner` fields create an ambiguity and a mismatch attack. If audit provenance is wanted, add `Funder` as immutable metadata and assert `Funder == SelfBondOwner`; never use it for authority. A separate `Funder`/`Owner` pair is only appropriate for A1 (grant + clawback), which is a different design.

**Schema**
- `ledger.Validator`: add `SelfBondOwner string` (`json:"self_bond_owner"`). Keep `Operator`.
- `ledger.GenesisValidator`: add `SelfBondOwner string`.
- `ledger.UnbondingEntry`: add `RefundAddress string` (or `Owner`); set to `SelfBondOwner` for self-bond and `Delegator` for delegations.
- `mainnet.Validator`: add `SelfBondOwner string`.
- `StakingParams`: no new parameter is strictly required for minimal A2. If a timelock is approved, add `TreasuryUnbondDelaySeconds`; if an operator deposit is approved, add `MinOperatorDeposit`.
- `Tx`: if post-genesis treasury-owned creation is approved, add `SelfBondOwner` and `Operator` fields, and bind both in `SigningBytes` and `ConsensusRegistrationBytes`.

**Validation**
- `ValidateStakingGenesis`: require `SelfBondOwner` valid and non-empty; require `SelfBondOwner != Operator` for A2; require the **owner** to have the liquid allocation (not the operator); debit the owner in `initStaking`; reject duplicate operators at the ledger level; reject module accounts.
- `initStaking`: debit `gv.SelfBondOwner`, not `gv.Operator`; do **not** fold an operator genesis delegation into `SelfBond` when `SelfBondOwner != Operator`; require explicit owner top-up semantics.
- `validateStaking`:
  - `TxUndelegate`: self-bond branch authorized by `v.SelfBondOwner`; delegation branch unchanged. Full self-bond removal still requires no remaining delegations, or a defined partial-unbond rule.
  - `TxDelegate`: if `tx.Sender == v.Operator && v.SelfBondOwner != v.Operator`, reject (or route to a separate `OperatorBond`). Owner top-up must be explicit.
  - `TxUnjail`: allow `v.SelfBondOwner` or `v.Operator`.
  - `TxCreateValidator`: if A2 post-genesis creation is approved, sender = owner/funder, `Operator` distinct and valid, consensus proof binds both owner and operator; otherwise restrict to genesis only.
- `CheckInvariants`/`CheckCommittedInvariants`: validate `Operator`, `SelfBondOwner`, `RefundAddress`; enforce A2 `Owner != Operator`; reject module accounts; enforce operator uniqueness if policy requires it; enforce a minimum active set if approved.

**State transitions**
- Genesis: treasury debited once per validator; `SelfBond` owned by treasury; operator active with commission only.
- Unbond: owner initiates; entry records `RefundAddress = SelfBondOwner`; maturity credits the owner.
- Re-bond after slash: owner may top up; operator may not.
- Replace/rotate: either a new `TxSetOperator`/`TxRotateConsensusKey` authorized by the owner (with timelock), or a documented manual process. Without this, “treasury can replace” is not implemented.

**Reward routing**
- `DistributeRewards`: commission → `v.Operator`; self-bond share → `v.SelfBondOwner`; delegator share → `Delegator`. Default empty owner to operator only for non-A2/backward compatibility.
- Fees: keep treasury routing or move to the reward pool only if the founder approves; do not change silently.
- Reward pool: add per-epoch emission or a tranche/vesting schedule before funding 50M; the current code drains it in one epoch.

**Unbonding/refund authority**
- `MatureUnbonding` credits `u.RefundAddress`; add `RefundAddress` to the event.
- `UnbondingEntry` must record the owner at creation, not infer it later.

**Slashing**
- `applySlash` continues to reduce `SelfBond`/`Delegated`; the loss is attributed to the owner.
- For “treasury bears slashing”, set `slash_destination=burn` (or a sink distinct from the owner) and test that treasury’s total decreases. If `treasury:<treasury>` is retained, document that treasury is made whole and A2’s stated policy is not met.
- Add an operator tombstone only if an operator deposit is approved (C3).

**Manifest**
- Add `self_bond_owner` to `mainnet.Validator`; cross-check against `StakingGenesis.Validators[].SelfBondOwner`.
- For A2: require `self_bond_owner == treasury allocation address`; require `self_bond_owner != operator`; require unique operators (existing); do **not** require unique owners (treasury owns all).
- `Assess`: add a blocker if A2 is selected but any validator has `self_bond_owner != treasury`, or if the active set is <4.

**Migration**
- Bump `SchemaVersion` to 3; support 1→2→3 and 2→3. 2→3 defaults `SelfBondOwner = Operator` and `RefundAddress = Delegator` for existing state; validate the result; keep `VerifyStateBytes` support for v1/v2/v3. If no production state exists, document that the migration is devnet-only and still test it.

**Docs**
- Record F2 Decision 1 = A2 in `docs/evidence/<date>-f2-decision-1-a2/DECISION.md` with the exact founder instruction, scope, and explicit non-approvals. Update `docs/DECISION-REGISTER.md`, `docs/MAINNET-BLOCKER-REGISTER.md` F2, `docs/F2-STAKING-DECISION-PACKAGE.md`, `docs/POS-STAKING.md`, `docs/MAINNET-MANIFEST.md`, `config/staking.template.json`, `config/mainnet-launch-bundle.template.json`.

---

## 4. Tests and evidence required before implementation

**Ledger/genesis**
- `TestA2GenesisTreasuryFundsSelfBondOperatorSeparated` — treasury debited 4×25M; each validator `SelfBondOwner=treasury`, unique `Operator`; active set 4; supply conserved.
- `TestA2GenesisRejectsOperatorWithoutLiquidAllocation`, `TestA2GenesisRejectsOwnerEqualsOperator`, `TestA2GenesisRejectsDuplicateOperator`, `TestA2GenesisRejectsInvalidOwnerAddress`, `TestA2GenesisRejectsMissingOwner`.
- `TestA2GenesisRejectsOperatorAsModuleAccount`.

**Authority / exploit regression**
- `TestA2OperatorCannotUnbondTreasurySelfBond` — one `TxUndelegate` from operator; `CodeNotAllowed`; no unbonding entry; treasury balance unchanged.
- `TestA2OwnerCanUnbondTreasurySelfBond` — treasury unbonds; `RefundAddress=treasury`; maturity credits treasury; operator unchanged.
- `TestA2OperatorCannotTopUpTreasurySelfBond`; `TestA2OperatorCannotReBondAfterSlash`; `TestA2OwnerCanReBondAfterSlash`.
- `TestA2UnjailByOwner`; `TestA2UnjailByOperator`; `TestA2ThirdPartyCannotUnjail`.
- `TestA2OwnerCanReplaceOperator` and `TestA2ConsensusKeyRotation` (if implemented).
- `TestA2TxSigningBindsOwnerAndOperator` — mutate owner/operator after signing; signature verification fails; same for `ConsensusRegistrationBytes`.

**Rewards / slashing / invariants**
- `TestA2RewardsRouteSelfBondShareToOwner`; `TestA2CommissionOnlyForOperator`; `TestA2SlashHitsTreasuryWhenDestinationBurn`; `TestA2SlashDestinationTreasuryDoesNotMakeOwnerWhole` (or a params-rejection test); `TestA2SupplyConservationUnderOwnerOperations`.
- `TestA2InvariantsRejectOwnerOperatorConfusion`; `TestA2InvariantsRejectInvalidOwnerOperatorRefund`; `TestA2InvariantsRejectModuleAccountOwner`.
- `TestA2MinimumActiveSet` (if a guard is added).

**Migration**
- `TestA2MigrationV2ToV3`; `TestA2MigrationV1ToV3`; `TestA2MigrationRejectsMalformedOwner`; `TestA2MigrationCurrentStateIsByteIdentical`; `TestA2MigrationRejectsUnknownVersion`.

**Manifest**
- `TestA2ManifestRequiresSelfBondOwner`; `TestA2ManifestRejectsOwnerEqualsOperator`; `TestA2ManifestRequiresTreasuryOwner`; `TestA2ManifestCrossChecksStakingGenesisOwner`; extend `TestValidateRejectsDuplicateKeysAndOperators`.

**Property/fuzz**
- `FuzzA2Genesis` — random allocations/owners/amounts; no panic; error or valid state; invariants hold.
- `FuzzA2UnbondingRefund` — random delegate/undelegate/slash/mature; refund always to recorded owner; no principal capture; supply conserved.
- `FuzzA2Rewards` — random pool/stake/commission; credits sum ≤ distributed; no negative/overflow; pool never negative.
- `FuzzA2TxMalleability` — random mutations of new signed fields; verification rejects.

**Evidence to commit**
- `docs/evidence/<date>-f2-decision-1-a2/`: `DECISION.md` (exact instruction, date, scope, non-approvals), `README.md`, `go-test-ledger.txt`, `go-test-mainnet.txt`, `go-test-all.txt`, `go-test-race.txt`, `migration-test.txt`, `manifest-test.txt`, `fuzz-run.txt`/corpus, `go-version.txt`, `diff-check.txt`, `repo-safety.txt`, `SHA256SUMS`.
- Register updates in `docs/DECISION-REGISTER.md`, `docs/MAINNET-BLOCKER-REGISTER.md`, `docs/F2-STAKING-DECISION-PACKAGE.md`, `docs/POS-STAKING.md`, `docs/MAINNET-MANIFEST.md`.
- A review record stating this is an internal review, not an external audit.

---

## 5. Unresolved risks and founder decisions, priority order

1. **Treasury key control (C2).** Single ed25519 key; 2-of-3 is off-chain. Decide: on-chain multisig/threshold account or a timelock on treasury self-bond unbond, versus accepting the off-chain policy. This is the largest residual risk under A2.
2. **Operator principal at risk (C3).** A2 gives the operator no skin in the game; slashing hits treasury only. Decide: accept, or add an operator deposit/escrow slashable first, with an operator tombstone.
3. **Slashing destination (H6).** `burn` vs `treasury`. A2 “treasury bears slashing” requires a sink distinct from the owner. Record the choice.
4. **Reward policy and pool schedule (H3/H8).** Fees to treasury or reward pool; 50M over 24 months needs an emission/tranche mechanism. Decide size, duration, source and per-epoch rate.
5. **Ownership model (B1).** Single `SelfBondOwner` plus reject operator top-up, versus multiple bond lots. Recommend single owner + reject for minimal A2.
6. **Post-genesis treasury-owned creation/replacement (M5/H1).** Genesis-only A2 (no new treasury-owned validators post-genesis) versus new `TxCreateValidator`/`TxSetOperator` fields and a two-signature flow. Decide whether “treasury can replace” must work dynamically at launch.
7. **Minimum active set (M12).** Protocol guard versus add-before-remove runbook plus launch check. Recommend add-before-remove now; consider a protocol guard later.
8. **Tx expiry (M1).** Add `ExpiryHeight` and bind it in signing bytes; needed for treasury unbond safety.
9. **Ledger-level operator uniqueness (H4/B5).** Enforce in `ValidateStakingGenesis`, `CheckInvariants`, and `TxCreateValidator`, or keep manifest-only. Recommend ledger-level for mainnet.
10. **Schema/migration (H5).** Bump to v3 and support 1→2→3; decide whether a pre-launch bump is acceptable. Low risk if no production state exists, but must be documented and tested.
11. **Commission changes (H3).** Fixed at registration versus a change tx with limits. Not an A2 blocker, but it determines operator economics.
12. **Evidence retention.** The evidence map has no pruning; a long-lived chain needs a retention rule. Not A2-specific.

---

## 6. Final verdict

**Conditional — A2 is not safe to implement now.** The blockers are:

1. A2 is not recorded as an approved founder decision (C1). Implementing it would violate the repository’s fail-closed process.
2. The current operator-keyed unbond/refund path is a direct treasury-principal theft path under A2 (B1/C4). Adding a field alone is unsafe.
3. The ownership/reward/slashing/unjail/replace authority matrix, schema/migration plan, and treasury key-control policy are undesigned and unreviewed.

**A2 becomes safe to implement only when all of the following hold:**
- F2 Decision 1 = A2 is recorded in the repo with the exact founder instruction, date, scope, and explicit non-approvals; the decision and blocker registers are updated.
- The ownership model is approved: one authoritative `SelfBondOwner`, operator top-up rejected (or a separate `OperatorBond`), owner-keyed unbond/refund, owner/operator reward split, owner unjail, and a defined replace/rotate path.
- The full change set is implemented with the tests above, including `TestA2OperatorCannotUnbondTreasurySelfBond`, `TestA2TxSigningBindsOwnerAndOperator`, migration tests, and fuzz tests.
- The treasury key-control decision (on-chain multisig/timelock or accepted off-chain risk) and the operator principal-at-risk decision are recorded.
- `go test ./... -race`, migration, fuzz, and manifest suites pass; a second independent review is completed; evidence is committed. An external audit remains required for mainnet (E2).
- No production keys, genesis, signatures, deployment or launch occur before F5/F6.

**Non-claims:** This review is an internal fresh-context review by Reviewer B. It is not an external audit, does not approve A2 or any parameter, and does not create or change any key, genesis, signature, deployment or setting.
