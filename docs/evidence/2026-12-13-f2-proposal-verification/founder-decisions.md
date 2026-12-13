# F2 founder decisions — one at a time

Status: **NO APPROVAL RECORDED**. Every item below is a question for the
founder. Do not treat any line as approved. F2 remains **BLOCKED**.

## Decision 1 — Structural self-bond funding

**Question:** Which structural option should the initial validator set use?

- **A2 (recommended):** treasury-funded, treasury-owned self-bond. The treasury
  is debited and remains the bond owner/refund recipient; the unique operator
  receives commission only; treasury receives the self-bond share of rewards and
  can unbond/replace the operator.
- **A1:** treasury-funded grant; the unique operator owns the self-bond. This
  requires an on-chain lock and clawback/refund rules, or an enforceable
  off-chain agreement, to protect treasury principal.
- **B:** split treasury into per-operator liquid allocations. This changes the
  approved allocation table and requires a separate allocation decision.
- **C:** relax unique-operator enforcement. Not recommended; weakens operator
  separation.
- **D:** use treasury as every validator operator. Not recommended; fails the
  current unique-operator check and collapses separation.
- **E:** single-validator bootstrap, then add validators post-genesis. Not
  recommended for mainnet; violates the four-validator policy.

**Recommended answer:** approve A2 as the structural direction, with the
explicit ownership/reward/unbonding semantics above. No code is implemented
until this is approved and reviewed.

**Recorded approval:** none.

## Decision 2 — Initial validator count and self-bond budget

**Question:** Start with four validators (100,000,000 SVC self-bond, 20% of
treasury) or six (150,000,000 SVC, 30% of treasury), at 25,000,000 SVC each?

- Four is the one-fault-tolerance floor.
- Six improves redundancy but does not raise BFT fault tolerance above one
  under equal stake; seven is needed for two faults.
- The budget must fit the approved 500,000,000 SVC treasury and leave operating
  and reward reserves.

**Recorded approval:** none. No count or budget is approved.

## Decision 3 — Minimum self-bond

**Question:** Approve `min_self_bond = 10,000,000 SVC` (1% of supply), or choose
another value?

This is an economic barrier to permissionless participation, not a protocol
cap. Assess it against the decentralisation goal and expected token price.

**Recorded approval:** none.

## Decision 4 — Minimum delegation

**Question:** Approve `min_delegation = 1,000 SVC`, or choose another value?

**Recorded approval:** none.

## Decision 5 — Active-set cap

**Question:** Approve `max_validators = 100`, or choose another value?

This is a per-epoch active-set cap, not a permanent hardcoded ceiling. The
"review at 50 active validators" note is policy, not code.

**Recorded approval:** none.

## Decision 6 — Commission bounds and change policy

**Question:** Approve `min_commission_bps = 500` and
`max_commission_bps = 2,000` (5%-20%), or choose other bounds?

**Question:** Keep commission fixed at registration for launch, or authorise a
future commission-change transaction with one change per 30 days, at most 5
percentage points per change, and 7-day notice? The change transaction does not
exist today and requires protocol work.

**Recorded approval:** none.

## Decision 7 — Epoch length and block-time assumption

**Question:** Approve `epoch_blocks = 86,400`, or choose another value?

At a 1-second block time this is about 24 hours. The actual duration depends on
the production block time. Confirm the assumed block time.

**Recorded approval:** none.

## Decision 8 — Unbonding and evidence windows

**Question:** Approve `unbonding_seconds = 1,814,400` (21 days) and
`evidence_max_age_seconds = 1,209,600` (14 days), or choose other values?

The code requires `unbonding >= evidence`; the proposal leaves a 7-day buffer.
Late evidence beyond 14 days is rejected even if unbonding is still pending.

**Recorded approval:** none.

## Decision 9 — Slashing and jailing values

**Question:** Approve:

- `slash_double_sign_bps = 500` (5% of bonded stake, permanent tombstone)
- `slash_downtime_bps = 1` (0.01%, one slash at jailing)
- `jail_seconds = 86,400` (24 hours)
- `downtime_window_blocks = 10,000`
- `max_downtime_blocks = 2,000` (20% of the window)

or choose other values? The 5% double-sign penalty is moderate; the code
supports up to 100%. The downtime slash is small; the jail and lost rewards are
the main liveness penalty.

**Recorded approval:** none.

## Decision 10 — Slash destination

**Question:** Approve `slash_destination = burn`, or direct slashed funds to a
treasury address?

Burn reduces total supply and avoids crediting a controlled account. Treasury
would return the funds to the treasury. The code supports both; the treasury
address must not be a module account.

**Recorded approval:** none.

## Decision 11 — Power scale

**Question:** Approve `power_scale = 1 SVC` (100,000,000 base units per power
unit), or choose another value?

At 25M SVC self-bond, this yields 25M power per validator and 150M total for
six, far below CometBFT's limit.

**Recorded approval:** none.

## Decision 12 — Inflation

**Question:** Confirm zero inflation, or approve a different monetary policy?

The code never mints. Rewards come only from fees and an explicitly funded
reward pool. Supply remains capped at 10,000,000,000 SVC.

**Recorded approval:** none.

## Decision 13 — Reward source and optional pool

**Question:** Approve fees only, or fees plus a fixed treasury-funded reward
pool?

If a pool is approved, decide:

- size: the proposal is 50,000,000 SVC;
- duration: the proposal is 24 months;
- tranche schedule and funding source;
- whether the pool can be renewed.

50M over 24 months implies 16.67-25% annual on a 25M self-bond before fees and
other stake. That may be intentional, but it is not a validated market rate.

**Recorded approval:** none.

## Decision 14 — Validator identities and operator separation

**Question:** After the structural and numeric decisions, approve the initial
validator identities, public consensus keys and unique operator addresses.

The founder must supply public keys and operator addresses only. No private
key, seed or passphrase is collected or committed. Each validator must have a
unique operator, unique consensus key, independent host/machine and independent
custody arrangement. The manifest enforces unique keys and operators; it does
not enforce host/provider independence.

**Recorded approval:** none. No keys or addresses are recorded here.

## Decision 15 — Protocol work authorisation

**Question:** Authorise the code, tests and independent review needed for the
chosen structural option (A2 or A1), and, if chosen, the commission-change
transaction and evidence-retention policy?

No consensus parameter change may be implemented before this authorisation.
No production key, genesis, signature, deployment or launch is authorised by
this package.

**Recorded approval:** none.

## Current status

- F2: **BLOCKED**.
- Structural choice: **not approved**.
- Numeric values: **not approved**.
- Validator identities: **not provided**.
- Self-bond funding source: **not approved**.
- Mainnet: **NO-GO**.
