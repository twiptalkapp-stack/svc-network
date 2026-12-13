# F2 Decision 1 — A2 recorded as founder policy

Status: **RECORDED AS FOUNDER POLICY/DECISION ONLY**. No protocol change is
authorized or implemented. F2 remains **BLOCKED**.

- **Decision ID:** `F2-D1-A2-2026-12-13`
- **Decision:** F2 Decision 1 = **A2**, treasury-funded and treasury-owned
  initial validator self-bonds.
- **Source:** explicit founder instruction recorded 2026-12-13 in the SVC
  Mainnet readiness conversation.
- **Scope:** policy/decision record only. This does not approve any numeric
  staking value, validator identity, public key, address, genesis, signature,
  deployment or launch.
- **Implementation:** not authorized. A2 requires protocol/schema changes,
  tests and independent review before any implementation is proposed for
  approval.

## What A2 means

For the initial validator set:

1. Treasury is debited for each initial validator's self-bond.
2. Treasury remains the bond owner and refund recipient.
3. Each validator has a unique operator address and unique consensus key.
4. The operator is the validator operator and receives commission only.
5. Treasury receives the self-bond share of rewards.
6. Treasury can unbond or replace the operator.
7. Treasury bears slashing losses on the treasury-owned bond.
8. The approved allocations and total supply are unchanged: 500M treasury,
   2.5B founder, 500M other founders, 6.5B participation; 10B maximum supply.
9. Chain ID remains `svc-mainnet-1`.

A2 is a structural direction, not an implementation. The current code does not
implement it: `ValidateStakingGenesis` still requires the operator itself to
hold a liquid allocation, and rewards/unbonding still accrue to the operator.

## Why A2 was selected

The current manifest rejects duplicate operator addresses, while staking
genesis requires every positive self-bond to come from a liquid allocation
owned by the operator. Only treasury is liquid. Therefore four to six unique
non-treasury operators cannot self-bond. A2 resolves this without changing the
approved four allocations and without a permanent 100-150M SVC grant to
operators. The full structural analysis is in
`docs/evidence/2026-12-13-f2-proposal-verification/structural-blocker.md`.

## What this decision does not do

- It does not implement A2 or modify `node/internal/ledger` or
  `node/internal/mainnet`.
- It does not change consensus parameters, address encoding or allocations.
- It does not generate or derive production keys, seeds, addresses or genesis.
- It does not sign, deploy, expose an endpoint or launch a network.
- It does not approve the numeric staking values, validator identities or
  self-bond budget.
- It does not authorize merging or retargeting any PR.
- It does not claim an external audit.

## Next gates

1. Independent fresh-context design review of A2 against the current code and
   tests.
2. A written implementation proposal covering schema, validation, reward
   routing, unbonding authority, slashing, manifest, migration/genesis and
   tests.
3. Separate founder authorization before any implementation.
4. Numeric decisions in order, starting with the initial validator count and
   self-bond budget, after their recommendations are verified against the
   implementation and documented assumptions.
