# F2 structural blocker: unique operators versus liquid self-bond funding

Status: **CONFIRMED**. This is a launch-blocking structural decision, not a
numeric parameter. No option is approved. No code was changed.

## Exact current behaviour

### 1. The manifest rejects duplicate operator addresses

`node/internal/mainnet/manifest.go`, `validateValidators`:

```go
seenOperator := map[string]bool{}
...
if seenOperator[v.Operator] {
    return fmt.Errorf("%s reuses operator %s", prefix, v.Operator)
}
seenOperator[v.Operator] = true
```

The staking genesis is then cross-checked against the manifest validator list:
the staking validator's `Operator` must equal the manifest validator's
`Operator`. `TestValidateRejectsDuplicateKeysAndOperators` passes and asserts
`reuses operator`.

### 2. Genesis staking requires a positive self-bond from a liquid operator allocation

`node/internal/ledger/state.go`, `ValidateStakingGenesis`:

```go
liquid := map[string]string{}
for _, a := range allocations {
    if a.Kind == KindLiquid {
        liquid[a.Address] = a.Total
    }
}
...
if _, ok := liquid[v.Operator]; !ok {
    return fmt.Errorf("staking validator %d operator %s has no liquid genesis allocation to fund its self bond", i, v.Operator)
}
...
if _, err := parseAmount(v.SelfBond); err != nil || isZeroAmount(v.SelfBond) {
    return fmt.Errorf("staking validator %d self bond must be a positive base-unit amount", i)
}
if cmpAmount(v.SelfBond, sg.Params.MinSelfBond) < 0 {
    return fmt.Errorf("staking validator %d self bond is below min_self_bond", i)
}
```

`initStaking` then debits the operator's liquid account:

```go
op := s.ensureAccount(gv.Operator)
if cmpAmount(op.Liquid, gv.SelfBond) < 0 {
    return fmt.Errorf("validator %s operator %s has %s liquid, needs %s", cons, gv.Operator, op.Liquid, gv.SelfBond)
}
op.Liquid, _ = subAmount(op.Liquid, gv.SelfBond)
```

Delegations are also debited from a liquid delegator. A treasury delegation can
fund additional stake, but it cannot satisfy the validator's **positive
self-bond** requirement. `TestF2TreasuryDelegationDoesNotReplaceSelfBondLiquidity`
confirms this: four unique operators with the minimum 10M SVC self-bond and 15M
SVC treasury delegation are rejected with
`operator ... has no liquid genesis allocation to fund its self bond`.

### 3. Only treasury is liquid

`node/internal/ledger/state.go`, `ValidateAllocationSet`, pins exactly four
allocation IDs and kinds:

| ID | Kind | Amount |
|---|---|---|
| `treasury` | `KindLiquid` | 500,000,000 SVC |
| `founder` | `KindVesting` | 2,500,000,000 SVC |
| `founders` | `KindVesting` | 500,000,000 SVC |
| `participation` | `KindLocked` | 6,500,000,000 SVC |

Founder and other-founder allocations are vesting; participation is locked.
They are not in the `liquid` map. Therefore a unique operator that is not the
treasury address cannot fund a positive self-bond.

### 4. The ledger does not enforce unique operators; the manifest does

`ValidateStakingGenesis` alone accepts four validators that share the treasury
operator, because the ledger has no duplicate-operator check. The temporary
test `TestF2TreasuryOperatorPassesLedgerButViolatesManifestSeparation` confirms
this. The mainnet manifest then rejects the same set with `reuses operator`.
This means the blocker is at the mainnet manifest boundary, not only in the
ledger.

## Test evidence

Raw output is in `f2-verify-output.txt` and `manifest-test-output.txt`.

```text
TestF2UniqueOperatorsNeedLiquidAllocation
  expected rejection: staking validator 0 operator svc... has no liquid genesis
  allocation to fund its self bond

TestF2TreasuryDelegationDoesNotReplaceSelfBondLiquidity
  expected rejection: staking validator 0 operator svc... has no liquid genesis
  allocation to fund its self bond

TestF2TreasuryOperatorPassesLedgerButViolatesManifestSeparation
  ledger ValidateStakingGenesis accepts four validators sharing treasury operator;
  manifest validateValidators rejects duplicate operators

TestF2TreasuryFundedSelfBondSupplyConservation
  treasury-funded 4x25M self-bond: bonded=10000000000000000
  circulating=40000000000000000 total_supply=1000000000000000000
```

The supply-conservation case is a test-only devnet state with a duplicate
treasury operator. It proves the accounting, not a valid mainnet validator set.

## Why the obvious workarounds fail

| Workaround | Why it fails |
|---|---|
| Use the treasury address for every validator | `validateValidators` rejects duplicate operators; it collapses operator separation. |
| Use treasury delegations only, with zero operator self-bond | `ValidateStakingGenesis` requires a positive self-bond and a liquid operator allocation; zero is rejected. |
| Use treasury delegations plus a minimum operator self-bond | The operator still has no liquid allocation for the positive self-bond; `TestF2TreasuryDelegationDoesNotReplaceSelfBondLiquidity` rejects it. |
| Use founder or other-founder vesting allocations | They are `KindVesting`, not liquid; staking genesis rejects them. Changing their kind would change the approved allocation policy and vesting. |
| Use participation locked allocations | They are `KindLocked`, not liquid. |
| Split treasury into per-operator liquid allocations | This changes the approved four-ID allocation table and `ValidateAllocationSet`; it requires a separate founder allocation decision and is outside the "no allocation change" constraint. |
| Bootstrap with one treasury validator and add validators after genesis | No schema change, but it violates the approved "at least four independent initial validators" policy and leaves a single-validator launch; not a mainnet launch fix without a founder policy change. |

## Safe options without changing allocations or creating keys/genesis

All options below preserve the approved four allocations and total supply. They
are protocol/schema changes and must not be implemented before founder approval.

### Option A1 — Treasury-funded grant, operator owns the self-bond

Add a `self_bond_funder` field to staking genesis. The funder (treasury) is
debited; the unique operator owns the self-bond for rewards, unbonding and
slashing. The operator must be unique.

- **Pros:** smallest semantic change; existing reward, unbonding and slashing
  paths work; no allocation change; unique operators preserved.
- **Cons:** it is a 100-150M SVC permanent grant unless a lock/clawback is
  added. The operator can unbond after any lock and keep the principal. Without
  an on-chain lock or enforceable off-chain agreement, this is **not safe** for
  the treasury.
- **Required if chosen:** an on-chain minimum bond duration, clawback/refund
  rules for proven misbehavior, and independent legal/technical review. These
  are not implemented.

### Option A2 — Treasury-funded, treasury-owned self-bond (recommended)

Add `self_bond_funder` and `self_bond_owner` (or one field with explicit owner
semantics). The treasury is debited and remains the bond owner/refund
recipient. The unique operator is the validator operator and receives
commission only. The treasury receives the self-bond share of rewards and can
unbond/replace the operator.

- **Pros:** preserves the approved four allocations and unique operators; no
  permanent 100-150M grant; treasury bears the slashing risk it funds; treasury
  can recover the principal; no production key or genesis is needed for the
  decision.
- **Cons:** changes reward routing and unbonding authority; the operator has no
  principal at risk, so accountability depends on commission, reputation and
  replacement; the initial set is treasury-bonded, which is a centralisation
  trade-off the founder must approve.
- **Code impact:** `GenesisValidator` and `Validator` fields; `ValidateStakingGenesis`
  and `initStaking` debit/ownership; `TxUndelegate` authority; `DistributeRewards`
  self-bond routing; manifest cross-check; new tests for unique operators,
  treasury ownership, slashing, unbonding, reward routing and supply
  conservation. No allocation or address-encoding change.
- **Why recommended:** it is the only assessed option that preserves both the
  approved allocation table and operator separation without transferring
  treasury principal to operators.

### Option B — Split treasury into per-operator liquid allocations

Change `ValidateAllocationSet` to allow treasury sub-allocations or new
allocation IDs, preserving the 500M total.

- **Pros:** no staking schema change; operators own their bonds.
- **Cons:** changes the approved allocation table and four-ID set; requires a
  separate founder allocation decision. It is outside the "no allocation
  change" constraint for this assessment. Not recommended now.

### Option C — Relax unique-operator enforcement

Allow multiple validators with one operator.

- **Cons:** weakens operator separation and the manifest's defence against
  shared control; a single compromised operator could control several
  validators. Not recommended.

### Option D — Use treasury as every validator operator

- **Cons:** fails the current unique-operator check; if relaxed, collapses
  operator separation. Not recommended.

### Option E — Single-validator bootstrap, then add validators post-genesis

Launch with the treasury operator as the only validator; treasury transfers
liquid funds to independent operator addresses after genesis, and they create
validators.

- **Pros:** no schema or allocation change; uses existing `TxCreateValidator`
  and `TxDelegate`.
- **Cons:** violates the approved "at least four independent initial validators"
  policy; a single validator is a liveness and centralisation risk; it is a
  launch-policy change, not a mainnet fix. Not recommended without explicit
  founder approval and a transition plan.

## Recommendation

**Approve Option A2** as the structural direction: treasury-funded,
treasury-owned self-bond for the initial validator set, with unique operator
addresses, treasury retaining principal and self-bond rewards, and the operator
receiving commission only. This is a protocol change; it must not be
implemented until the founder approves it and the code, tests and independent
review are complete. If the founder prefers operator-owned bonds, choose
Option A1 only with a lock/clawback and separate approval.

No option is approved by this document. F2 remains **BLOCKED**.
