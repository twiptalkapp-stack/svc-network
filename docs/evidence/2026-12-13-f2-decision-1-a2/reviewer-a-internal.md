# Reviewer A — internal fresh-context A2 review

- **Review type:** internal fresh-context, read-only. **Not an external audit.**
- **Commit reviewed:** `b25247b80cbf3925bc25e59a393c67dbe66ae21f`
- **Conversation:** `794aa1271ab646d9b51350f5a4e14337`
- **Output note:** Reviewer A's final message was truncated by the model output
  limit at the line `**Approval binding:**` in section 4.5. The text below is
  reproduced verbatim up to that point. Reviewer B independently covers the
  remaining implementation-requirements, tests, risks and verdict sections.
- **Scope:** no files, keys, genesis, signatures, deployments or settings were
  changed. Reviewer A reported that it could not run `go test` in its sandbox;
  its test-behaviour claims are source-reading plus the committed evidence
  bundle.

---

# F2 Decision 1 (A2) — Independent Security and Protocol-Design Review

**Repository:** `twiptalkapp-stack/svc-network`  
**Branch:** `readiness/f1-f2-ci-2026-12-13`  
**Commit:** `b25247b80cbf3925bc25e59a393c67dbe66ae21f`  
**Review type:** Internal fresh-context review. This is **not** an external audit, not an independent third-party security assessment, and not a substitute for one.

**Method.** I read the listed docs, ledger, manifest, transaction, genesis, migration and test code at the pinned commit. I did not modify, commit, push, deploy or create keys/genesis/signatures. I could not independently run `go test` because the Go toolchain is not installed in this environment; test-behaviour claims below are from source reading plus the committed evidence bundle (`go-test-*.txt`, `f2-verify-output.txt`). The repository is a shallow clone, so history-dependent claims are limited to the checked-out tree.

---

## 1. Verdict

**No — A2 is not safe to implement now.** It is implementable in principle, but the current protocol and custody model are not ready. A one-word answer would be **conditional**, but the conditions are not minor: they include a recorded founder decision, an enforceable treasury custody model, an operator-accountability mechanism, a replacement procedure, and a schema/migration plan.

A2 becomes safe to implement only after all of the following are true:

1. The founder’s A2 decision is recorded **in this repository** with a decision ID, date, authority and exact semantics. The current tree says the opposite: `docs/evidence/2026-12-13-f2-proposal-verification/founder-decisions.md` records “Recorded approval: none”, and `docs/MAINNET-CANDIDATE-STATUS.md` says F2 is **BLOCKED**.
2. Treasury custody is enforceable. Today treasury is a single ed25519 account (`State.TreasuryAddress()` in `node/internal/ledger/fees.go:46`). The intended 2-of-3 policy is off-chain only. A2 would give that single key unilateral power to unbond all treasury-owned bonds and remove every validator at the next block.
3. An operator-accountability mechanism exists. Under A2 the operator has no principal at risk: slashing hits treasury, not the operator. There is no operator security deposit, no commission escrow, and no operator-level tombstone.
4. Reward and fee routing is corrected. Today the self-bond reward share goes to `v.Operator` (`node/internal/ledger/staking.go:703-738`), and fees go to treasury, not the reward pool. A2 requires the self-bond share to go to the owner and must not silently leave it with the operator.
5. Unbonding, unjail and replacement authority is defined. Today the self-bond branch is keyed on `tx.Sender == v.Operator` (`node/internal/ledger/tx.go:470,726`), unjail is operator-only (`tx.go:505`), and full unbond is blocked while any delegation remains (`tx.go:479-481`).
6. A schema/version/migration plan exists. Adding an owner field changes the genesis and persisted-state schema, and the current code only migrates schema 1→2 (`node/internal/ledger/migrate.go:48-55`).
7. The new tests, property tests, migration tests and independent review are complete.

Until then, implementing A2 would convert a documented structural blocker into an undocumented centralisation and treasury-drain risk.

---

## 2. What the code actually does today

A2 has **no implementation**. The current model is operator-owned:

- `GenesisValidator` has `Operator`, `ConsensusPubKey`, `Moniker`, `CommissionBps`, `SelfBond`, `Delegations` — no owner/funder field (`node/internal/ledger/staking.go:246`).
- `Validator` has `Operator`, `SelfBond`, `Delegated`, status and jail fields — no owner field (`staking.go:178`).
- `ValidateStakingGenesis` requires a **liquid** allocation for `v.Operator` and debits the operator’s liquid account (`node/internal/ledger/state.go:295-299`, `state.go:448-456`).
- `TxCreateValidator` sets `Operator: tx.Sender` and debits `tx.Sender` (`node/internal/ledger/tx.go:667-690`).
- `DistributeRewards` pays commission **and the self-bond share** to `v.Operator` (`staking.go:703-738`).
- `TxUndelegate` treats `tx.Sender == v.Operator` as the self-bond branch (`tx.go:470,726`).
- `TxUnjail` requires `tx.Sender == v.Operator` (`tx.go:505`).
- The ledger does **not** enforce unique operators; the mainnet manifest does (`node/internal/mainnet/manifest.go:255-270`).
- Only treasury is liquid (`state.go:201-204`); the structural blocker is real.

So the docs’ description of the blocker is accurate. What the docs do not fully capture is how much of the A2 security model is missing once the owner field is added.

---

## 3. Findings by severity

### Critical

**C1 — A2 is not authorised in the repository.**
`docs/evidence/2026-12-13-f2-proposal-verification/founder-decisions.md` says “Recorded approval: none” for Decision 1, and `docs/MAINNET-CANDIDATE-STATUS.md` says F2 remains **BLOCKED**. The prompt says the founder recorded A2 externally, but the repository’s own fail-closed process requires a traceable decision record. Implementing a consensus-schema change without that record would violate the project’s stated decision discipline. Required: commit a decision record with an ID (e.g. `F2-D1-2026-12-13`), authority, date, exact A2 semantics, and scope/non-approvals before code changes.

**C2 — Treasury is a single key; the 2-of-3 intent is not protocol-enforceable.**
`State.TreasuryAddress()` returns the treasury allocation address (`fees.go:46`), which is a normal account. `SignedTx` verification is a single ed25519 signature (`tx.go:274-294`). There is no multisig account type, no threshold signature verification and no timelock. `TrustSet`/`VerifyAuthorization` in `node/internal/mainnet/auth.go:15,83` only authorise the **manifest digest**, not treasury transactions. Under A2, one compromised treasury key can:
- unbond every treasury-owned self-bond (`TxUndelegate` sets `PendingUpdate`; `EndBlock` removes the validator immediately),
- remove the entire active set at the next block,
- fund new validators with attacker-controlled consensus keys and operators.

The 21-day unbonding does not prevent the halt, because active-set removal is immediate. This is the single largest reason A2 is not safe now. Required: an on-chain multisig/threshold account, or a timelock plus guardian veto, or an explicit founder acceptance of single-key risk with monitoring and recovery. The 2-of-3 policy must be technically enforced, not procedural.

**C3 — The operator has no principal at risk.**
Under A2, `applySlash` reduces `v.SelfBond` (treasury’s capital) and delegations (`staking.go:433-536`). The operator receives commission only and is not slashed unless it voluntarily delegates. There is no operator security deposit, no commission escrow, and no operator-level tombstone: `TxCreateValidator` rejects a duplicate consensus key (`tx.go:430`) but does not reject an operator whose previous consensus key was tombstoned. An operator can equivocate, cost treasury 5% of the bond, lose only future commission, and later re-register a new consensus key if it can fund `min_self_bond`. This inverts the accountability model of PoS. Required: an operator bond/deposit, a commission escrow with clawback, or a founder decision that A2 is a temporary bootstrap with a defined transition and non-economic operator controls.

**C4 — A partial A2 implementation is a treasury drain.**
If an implementer adds an owner field but does not change the authority and routing paths, the operator keeps:
- the self-bond reward share (`DistributeRewards`, `staking.go:703-738`),
- the right to unbond the self-bond (`TxUndelegate`, `tx.go:470,726`),
- the right to re-bond it (`TxDelegate`, `tx.go:700`),
- the right to unjail (`TxUnjail`, `tx.go:505`).

That would let the operator capture treasury principal and rewards. These four paths must change atomically with the owner field. This is an implementation-blocking design requirement, not a current exploit.

---

### High

**H1 — “Treasury can replace the operator” is not implementable today.**
`TxUndelegate` rejects a full self-bond removal while any delegation remains: `if isZeroAmount(remaining) && !isZeroAmount(v.Delegated) { return fail(...) }` (`tx.go:479-481`). An operator can pre-delegate `min_delegation` to its own validator; any third-party delegation also blocks. There is no operator-change or consensus-key-rotation transaction. The only full-replacement path is: create a new validator with a new consensus key and operator (requires spare treasury liquid), then unbond the old one — and that still fails while delegations remain. The docs’ claim that treasury “can unbond/replace” is therefore incomplete.

**H2 — Treasury cannot unjail an unresponsive operator.**
`TxUnjail` requires `tx.Sender == v.Operator` (`tx.go:505`). If the operator is offline or refuses to sign, treasury cannot unjail. The validator is removed from the active set, and treasury’s capital is stuck in the validator until unbonding. With spare liquid, treasury can add a new validator first, but that procedure is not specified or tested. The operator-only unjail is a liveness and capital-lock gap.

**H3 — The reward/fee economics are misstated for A2.**
Fees are credited to treasury in `Execute` (`tx.go:537-560`); they are **not** routed to `RewardPool`. `DistributeRewards` only distributes `RewardPool` (`staking.go:674`), which is funded explicitly by `TxFundRewards`. Under A2:
- commission goes to the operator,
- the self-bond share goes to treasury,
- delegation rewards go to delegators.

So the proposed 50M SVC / 24-month pool is largely a circular treasury transfer. At 4 validators, each validator share is about 520,833 SVC/month; at 5–20% commission the operator receives about 26,041–104,166 SVC/month, i.e. about **1.25%–5% annual on a 25M SVC bond**, not the 16.67%–25% stated in `docs/F2-STAKING-DECISION-PACKAGE.md` and `docs/evidence/.../economic-security-review.md`. At 6 validators the operator commission is about **0.83%–3.33% annual**. The 16.67–25% figure is the gross self-bond yield that goes to treasury. This is a major founder-decision input and a doc correction.

**H4 — Unique operators are not enforced after genesis.**
The manifest checks unique operators only for the genesis validator list (`manifest.go:255-270`). `executeStaking`/`TxCreateValidator` has no duplicate-operator check (`tx.go:667-690`). Under A2, an operator (or treasury) can create multiple validators with the same operator address post-genesis, weakening the separation guarantee the manifest is supposed to provide. The ledger should enforce uniqueness for active validators, or the manifest guarantee must be explicitly limited to genesis.

**H5 — No schema/version/migration plan.**
Adding `SelfBondOwner` to `Validator` and `GenesisValidator` changes:
- `node/internal/ledger/state.go:19-20` `SchemaVersion = 2` / `PreviousSchemaVersion = 1`,
- `node/internal/ledger/migrate.go:48-55`, which only supports 1→2,
- `node/internal/mainnet/manifest.go:28` `SchemaVersion = 1`,
- `decodeState` and `ValidateGenesis`, which fail closed on version mismatch or unknown fields,
- `ValidateGenesisDoc`’s `reflect.DeepEqual(gs.Staking, m.Staking)`.

Without a version bump and a 2→3 migration (and a manifest schema bump), old states/manifests will fail, or a default could silently produce operator-owned bonds on mainnet. The migration must set `SelfBondOwner = Operator` for legacy v2 validators and classify legacy unbonding entries, then be tested.

**H6 — A2 + `slash_destination = treasury:<owner>` is incoherent.**
`applySlash` credits the slashed amount to the configured treasury address (`staking.go:520-535`). If that address is the bond owner, treasury is made whole and does **not** bear slashing. The proposal says “treasury bears slashing” and recommends burn, but the code allows treasury and there is no validation preventing `slash_destination` from equalling the owner. Required: for A2, either forbid `treasury:<owner>` or explicitly document that treasury destination means the penalty is neutralised.

**H7 — Owner/operator addresses are not validated in committed-state invariants.**
`CheckInvariants` (`staking.go:799-970`) validates consensus address/key, status, amounts, delegation keys, unbonding entries and active set, but not `v.Operator` and not account addresses. `validateAmountFields` (`state.go:1056`) iterates accounts without `ValidAddress`. Under A2, a missing or invalid `SelfBondOwner` could cause `DistributeRewards` to create an empty/invalid account (`staking.go:733`) and misroute rewards. Required: `ValidAddress` for owner and operator in `ValidateStakingGenesis` and `CheckInvariants`; validate account addresses in `validateAmountFields`.

**H8 — The reward pool has no on-chain tranche/vesting.**
`DistributeRewards` distributes the entire `RewardPool` at the next epoch (`staking.go:674`). The proposed “50M over 24 months, funded in tranches” is an off-chain treasury procedure. If treasury funds 50M at once, it distributes at once. The founder must understand this is a trust-based manual schedule, not a protocol timelock.

---

### Medium

**M1 — No transaction expiry or height binding.**
`SigningBytes` binds `chain_id`, `nonce`, `type`, `sender`, `to`, `amount`, `fee`, `memo` and staking fields (`tx.go:158-197`), but there is no `valid_until_height`/`valid_until_time`. A signed treasury unbond/replace can be held and submitted later while the nonce is still current. Add an expiry field and bind it in the signing domain.

**M2 — Treasury actions are not bound to a 2-of-3 approval on-chain.**
`TrustSet`/`VerifyAuthorization` bind only the manifest digest and decision ID (`auth.go:15,83`). There is no on-chain approval object, no signer set, no threshold and no replay-protected approval ID for treasury transactions. The 2-of-3 intent is entirely off-chain.

**M3 — The manifest has no owner field and no `seenOwner` map.**
`validateValidators` only has `seenOperator` (`manifest.go:255-270`). If A2 folds owner into operator, the intended treasury-owned set is rejected. If owner is a separate field, repeated treasury ownership must be allowed and cross-checked; a uniqueness check on owner would be wrong. The manifest must add a separate owner field and cross-check it against staking genesis.

**M4 — The genesis delegation special-case is wrong under A2.**
`initStaking` treats `gd.Delegator == gv.Operator` as self-bond (`state.go:474`). Under A2 the operator is not the owner, so a treasury or operator genesis delegation would be classified differently. The schema should be explicit: `self_bond` is the self-bond; `delegations` are delegations. Remove the implicit special-case or key it on the owner with a clear rule.

**M5 — `TxCreateValidator` cannot create a treasury-owned, operator-separated validator.**
It sets `Operator: tx.Sender` and debits `tx.Sender` (`tx.go:667-690`). A2 needs `owner` (funder) and `operator` (unique) as separate fields, and the consensus registration proof must bind both (`ConsensusRegistrationBytes`, `tx.go:199-226`). Without this, A2 can only work at genesis, not for replacement or post-genesis additions.

**M6 — `TxDelegate` self-bond branch is operator-keyed.**
`if tx.Sender == v.Operator { v.SelfBond += ... }` (`tx.go:700`). Under A2 a treasury top-up would be treated as a delegation (subject to `min_delegation`), not self-bond, so a validator slashed below `min_self_bond` might never reactivate even after treasury tops it up. Key the self-bond branch on the owner.

**M7 — `UnbondingEntry` has no source/refund-owner field.**
It records only `Delegator` (`staking.go:208`). Under A2, refund routing depends on the sender being the owner. Add `Source` (`self_bond`/`delegation`) and/or `RefundTo`, validate it, and make `MatureUnbonding` credit the intended recipient (`staking.go:992-1012`).

**M8 — No operator-level tombstone.**
`TxCreateValidator` checks only duplicate consensus keys (`tx.go:430`), not whether the operator is tombstoned. A tombstoned operator can re-register with a new consensus key if it can fund `min_self_bond`. Under A2 this is the only path by which an operator can re-enter; decide whether to ban operators, not just consensus keys.

**M9 — Genesis validation can panic instead of failing closed.**
`ValidateStakingGenesis` uses `mustAmount(liquid[addr])` in the final spend check (`state.go:344` region). If A2 introduces a funder/owner field and the membership check and spend key diverge, a missing map entry panics. `mustAmount("")` panics by design (`amount.go:26-31`). Use `parseAmount` with an explicit existence check so malformed genesis returns an error.

**M10 — Account addresses are not validated in state invariants.**
`validateAmountFields` (`state.go:1056`) iterates accounts without `ValidAddress`. A2’s owner/operator routing can create accounts with empty or malformed addresses. Add address validation.

**M11 — Governance is disabled, so there is no on-chain recovery.**
`approvedGovernanceDecisions()` returns an empty map (`governance.go:94`), `TxGov*` is rejected, and `GovernanceEnabled` is false (`governance.go:295`). Under A2 there is no on-chain pause, key rotation, ownership transfer or recovery from treasury key loss/compromise. The only recovery is an off-chain coordinated upgrade.

**M12 — Replacement can drop the active set below four.**
`TxUndelegate` sets `PendingUpdate`; `EndBlock` removes the validator at the next block (`staking.go:1014-1044`, `app.go:224`). If treasury unbonds a validator before adding its replacement, a 4-validator set drops to 3, which has zero BFT fault tolerance under the more-than-two-thirds rule. The replacement runbook must be add-before-remove, and the code/tests should enforce or document it.

**M13 — `Assess` does not flag A2 concentration.**
`Assess` reports fewer than four validators, missing peers, disabled staking, time and authorization blockers (`manifest.go:577-611`), but not “all self-bonds are treasury-owned”, “owner == operator”, or “owner is not the treasury allocation address”. These are material review signals for A2. Add blockers/warnings.

**M14 — The package says “fees plus pool” but fees are not a pool source.**
`docs/F2-STAKING-DECISION-PACKAGE.md` section 3 lists “Transaction fees plus an optional fixed treasury-funded pool” as the reward source. In code, fees go to treasury (`tx.go:537-560`) and only `TxFundRewards` fills the pool. Correct the doc or add an automatic fee-to-pool routing decision.

**M15 — Vesting cadence doc/code mismatch (not A2-specific).**
`docs/MAINNET-MANIFEST.md:92` says vesting allocations “must have a 28-31 day monthly cadence”, but `validateVestingCadence` (`manifest.go:238-248`) requires exactly `ledger.MonthSeconds` (30 days). The doc should say exactly 30 days for this build.

---

### Low

- **L1 — Commission is fixed at registration.** No commission-change transaction exists. Under A2 the operator’s only revenue is commission; if costs exceed it, the operator exits. Policy decision.
- **L2 — `min_commission_bps` may be zero.** `ValidateStakingParams` allows it (`staking.go:107-110`). An operator could register with 0 commission. Policy decision.
- **L3 — Reward events lack owner/operator attribution.** The `reward` event reports `amount` and `commission` (`staking.go:740-742`) but not `owner`, `self_bond_reward` or `delegation_rewards`. Add for auditability.
- **L4 — Evidence replay map has no pruning.** Existing issue (`staking.go:615-672`); not A2-specific but relevant to a long-lived network.
- **L5 — “Independent validators” wording.** A2 operators are operationally independent but economically controlled by treasury. Clarify the docs.
- **L6 — No A2 tests; fixtures use treasury as operator.** `newStakingFixture` (`staking_test.go:107`) and `largeStakingState` (`pos_scale_test.go:61`) set every validator’s operator to treasury. They test duplicate-operator ledger behaviour, not unique-operator A2. The verification test source (`verification-test-source.txt`) also uses treasury as operator for all four validators; its supply-conservation case is explicitly a test-only state, not a valid mainnet set.

---

## 4. End-to-end trace

### 4.1 Genesis: treasury debit, ownership, allocation invariants, supply

**Current:** `ValidateStakingGenesis` builds a `liquid` map from `KindLiquid` allocations (`state.go:286-292`), requires `v.Operator` in that map (`state.go:298-299`), accumulates `spend[v.Operator]` (`state.go:322-325`), and rejects aggregate overspend (`state.go:344` region). `initStaking` debits `gv.Operator` (`state.go:448-450`) and sets `Operator: gv.Operator` (`state.go:456`).

**A2 requirement:** add `SelfBondOwner` (one field is safer than separate funder/owner), require it non-empty and valid, require `liquid[SelfBondOwner]`, accumulate spend by owner, debit owner, and set both `SelfBondOwner` and `Operator`. If separate funder and owner fields are used, require `funder == owner` at genesis unless there is a real claim/refund design; otherwise A2 becomes an A1 grant.

**Supply conservation:** `checkInvariantsWithApprovals` sums `liquid + vesting + locked + bonded + unbonding + reward_pool + burned == MaxSupply` (`staking.go:1082-1156`). A treasury debit into bonded preserves this: liquid −X, bonded +X. Slashing to burn: bonded/unbonding −X, burned +X. Slashing to treasury: bonded −X, treasury liquid +X. Unbonding: bonded −X, unbonding +X. Maturity: unbonding −X, liquid +X. The accounting is sound **provided** the debit and refund are attributed to the owner.

**Allocation invariants:** `ValidateAllocationSet` pins the four allocations and treasury as the only liquid one (`state.go:192-264`); `validateApprovedAllocations` re-checks persisted state (`state.go:500-590`). A2 does not need to change either, because the treasury allocation total stays 500M; only its liquid balance falls. That is the correct way to preserve the approved table.

**Main gap:** the code has no owner field, so the treasury debit and ownership/refund attribution do not exist. The docs’ structural-blocker analysis is correct.

### 4.2 Rewards: self-bond share, commission, bounds, rounding, pool/fees

**Current:** `DistributeRewards` computes `share = floor(pool * bonded / activeTotal)`, `commission = floor(share * commission_bps / 10000)`, `remainder = share - commission`, `selfReward = floor(remainder * self_bond / bonded)`, then credits `commission + selfReward` to `v.Operator` and delegation rewards to each delegator (`staking.go:674-748`). Rounding dust stays in the pool.

**A2 requirement:** credit `commission` to `v.Operator` and `selfReward` to `v.SelfBondOwner`. If owner == operator, combine credits once. Add event attributes for owner/operator split. Keep rounding in the pool (treasury bears dust).

**Bounds:** commission is validated at genesis (`state.go:303-305`) and at create (`tx.go:438-440`), bounded by `min/max_commission_bps`. There is no commission-change transaction. Under A2, commission is the operator’s only revenue, so the 5%–20% bounds are an economic decision, not just a code check.

**Pool/fees:** fees go to treasury, not the pool. The pool is funded only by `TxFundRewards`. There is no automatic fee routing and no on-chain tranche/vesting. The docs’ 16.67%–25% yield is the gross self-bond yield to treasury; the operator’s commission is 5%–20% of that, i.e. roughly 0.83%–5% annual on a 25M bond for 4–6 validators. This is the most important economic correction.

### 4.3 Slashing: double-sign, downtime, tombstone, unbonding, burn, invariants

**Current:** `applySlash` reduces `v.SelfBond`, every delegation and every unbonding entry with `CreationHeight >= infractionHeight` (`staking.go:433-536`). It adds the slashed amount to `TotalSlashed`, reduces `TotalBonded` for the bonded part, and either increments `Burned` or credits the configured treasury address. `SlashDoubleSign` tombstones, sets `JailUntil = MaxInt64`, removes from active set and sets `PendingUpdate` (`staking.go:538-550`). `SlashDowntime` jails, sets a jail expiry, resets the counter and removes from active set (`staking.go:552-564`).

**A2 requirement:** the self-bond is treasury-owned, so the slash is economically borne by treasury. That is consistent with A2, but it means the operator bears no direct loss. The unbonding entry refund must go to the owner (`MatureUnbonding`, `staking.go:992-1012`). If `slash_destination` is `treasury:<owner>`, treasury is credited back and does not bear the loss; A2’s stated liability model then fails. The proposal’s burn recommendation is coherent; the code must forbid or clearly document the treasury-destination case.

**Tombstone:** permanent for the consensus key, not the operator. A tombstoned operator can re-register a new consensus key. This is a gap under A2 because the operator has no capital at risk.

**Invariants:** the supply accounting is sound. The missing invariants are owner/operator address validity and owner attribution of self-bond/unbonding entries.

### 4.4 Unbonding and replacement: authority, timelocks, removal, re-bond, active set, jail/unjail

**Current:** `TxUndelegate` chooses the self-bond branch on `tx.Sender == v.Operator` (`tx.go:470,726`). It enforces min self-bond, rejects full removal while delegations remain (`tx.go:479-481`), creates an unbonding entry with `Delegator: tx.Sender`, `CompletionTime: blockTime + UnbondingSeconds`, `CreationHeight`, and sets `PendingUpdate`. `MatureUnbonding` credits `u.Delegator` at/after completion.

**A2 requirement:** key the self-bond branch on `tx.Sender == v.SelfBondOwner`; operator delegations become ordinary delegations. Add a source/refund-owner field to the entry. Decide whether the owner or operator can unjail; operator-only unjail is a liveness gap. Define a replacement procedure: either add a new validator with a new consensus key/operator before unbonding the old one (requires spare treasury liquid), or add an operator/consensus-key rotation transaction. The current full-unbond path is vetoable by any delegation, and removing a validator immediately can drop a 4-validator set to 3.

**Timelock:** the only timelock is the 21-day unbonding. There is no timelock on the decision to remove a validator from the active set; `EndBlock` applies the removal immediately. Under A2, a compromised treasury key can halt the chain immediately.

### 4.5 Treasury custody and authorization

**Current:** treasury is a normal account; transactions are single-signature; `TrustSet`/`VerifyAuthorization` cover only the manifest digest; there is no on-chain 2-of-3, no approval object, no expiry, no timelock, no guardian. The F1 policy’s 2-of-3 is explicitly “intended policy pending technical and security validation” (`docs/MAINNET-ALLOCATION-CUSTODY.md` §1.1).

**A2 requirement:** either implement an on-chain multisig/threshold account or explicitly accept single-key risk. Failure modes:
- **Key loss:** treasury cannot unbond/refund; bonds are stuck, but validators continue. Recovery requires a software/state intervention.
- **Key compromise:** attacker unbonds all bonds, removes all validators, and can install new validators. Chain halt; 21-day unbonding does not prevent the halt.
- **2-of-3 collusion:** same as compromise.
- **Replay:** a signed treasury tx can be held and submitted later while the nonce is current; add expiry.
- **Approval binding:**

---

_End of Reviewer A output. The final message was truncated at this point._
