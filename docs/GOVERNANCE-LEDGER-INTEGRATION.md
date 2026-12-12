# Governance ledger integration — disabled gate implemented, activation blocked

Status: **phase 1 disabled gate implemented; state and execution not
implemented**. Governance remains disabled. The ledger now recognizes
`gov_submit_proposal` and `gov_vote`, rejects them before any nonce or state
change, and rejects `governance.enabled=true` in genesis. There is still no
proposal, vote, deposit-escrow, voting-power snapshot, tally-in-state,
timelock or execution path.

This document proposes the remaining integration shape so it can be reviewed
before any founder decision. It does **not** choose a deposit, quorum,
threshold, voting period, timelock, treasury rule or execution authority.

No value in this document is an SVC parameter. Field names are illustrative.
D10 and D12 remain open.

## 1. Current state

Implemented and tested:

- `node/internal/governance/params.go`: strict parameter parsing with no
  defaults; a disabled config must be empty, an enabled config must set every
  field.
- `node/internal/governance/tally.go`: duplicate-voter rejection, option and
  power validation, quorum/pass/veto evaluation.
- `node/internal/governance/proposal.go`: lifecycle state machine.
- `config/governance.template.json`: `{"enabled": false}`.
- `svc-node governance validate` and `svc-node governance status`;
- `gov_submit_proposal` and `gov_vote` transaction types, rejected before
  nonce, signature or state access;
- a genesis gate that accepts absent or `enabled:false` and rejects
  `enabled:true`;
- regression tests proving a rejected governance transaction leaves the nonce
  and state hash unchanged.

Not implemented:

- proposal, vote or deposit state and escrow;
- voting-power snapshots;
- tally-in-state, timelock execution or parameter changes;
- treasury spending;
- governance queries;
- any enabled governance path.

`svc-node governance status` reports `ledger_integrated: false`,
`ledger_gate: "disabled-reject"` and `activation: blocked`.

## 2. Hard constraints

1. **Disabled by default.** Absent genesis governance config means disabled.
   A disabled config must be empty. No implicit enable path.
2. **No invented values.** The module must reject missing parameters rather
   than substitute defaults. Activation requires explicit D10/D12 values.
3. **Fail closed.** If governance is disabled, every governance transaction is
   rejected before any state read or write. It must not consume a nonce, move
   funds or emit a success event.
4. **No treasury spending in v1.** The first integration should change only
   allowlisted protocol parameters. Spending treasury funds is a separate
   decision with separate controls.
5. **Deterministic and replay-safe.** Signatures bind chain ID, nonce, type and
   payload. Governance state must be part of the deterministic app hash.
6. **No silent migration.** Enabling governance changes genesis and state
   layout; it needs a new genesis hash and an explicit migration note.

## 3. Proposed transaction envelope

Reuse the existing signed transaction envelope so nonce, chain ID, signature
domain and replay handling stay uniform. Two new types are proposed:

| Type | Purpose | Key payload fields |
|---|---|---|
| `gov_submit_proposal` | Create a proposal and escrow its deposit | title, summary, payload kind, payload hash, deposit |
| `gov_vote` | Cast one vote per account per proposal | proposal ID, option |

Illustrative payloads (not implemented):

```json
{
  "type": "gov_submit_proposal",
  "chain_id": "<chain>",
  "sender": "<address>",
  "pubkey": "<base64>",
  "nonce": 1,
  "amount": "<deposit>",
  "fee": "0",
  "memo": "",
  "title": "<text>",
  "summary": "<text>",
  "payload_kind": "<parameter_change|text>",
  "payload_hash": "<sha256>"
}
```

```json
{
  "type": "gov_vote",
  "chain_id": "<chain>",
  "sender": "<address>",
  "pubkey": "<base64>",
  "nonce": 2,
  "amount": "0",
  "fee": "0",
  "proposal_id": "<id>",
  "option": "<yes|no|abstain|veto>"
}
```

Open questions before implementation:

- Whether the deposit is a field separate from `amount` or reuses `amount`.
- Whether proposal text lives on chain, off chain with a hash, or both.
- Whether a new signature domain (`SVC-TX/3`) is needed for the new fields.
- Whether votes may be changed before the voting period ends.
- Whether the proposer may cancel and recover the deposit.

## 4. Proposed state schema

State must be serializable, deterministic and included in the app hash.

```
GovernanceState
  params              Params (validated; no defaults)
  next_proposal_id    uint64
  proposals           map[uint64]Proposal
  votes               map[uint64]map[address]Vote
  escrow              map[uint64]Escrow
  executed            map[uint64]bool
```

```
Proposal
  id, proposer, title_hash, payload_kind, payload_hash
  submit_height, voting_end_height, timelock_end_height
  status              deposit|voting|passed|rejected|vetoed|executed|expired
  yes_power, no_power, abstain_power, veto_power
  snapshot_height
```

Design choices still open:

- **Voting-power snapshot.** Options: power at proposal creation, power at
  voting start, or a checkpointed historical query. The choice affects flash
  stake and vote buying. It must be deterministic and available to every node.
- **Escrow account.** Options: a module address derived from the chain ID, or
  a per-proposal address. Either must be excluded from circulating supply in
  the same way as other module balances, or supply accounting must explicitly
  include it.
- **Proposal ID.** Monotonic counter, or hash-derived ID. Monotonic is simpler
  but must survive export/import.

## 5. Deposit escrow options

No deposit amount is chosen here. The design must support:

- debit the proposer at submit time and record the escrow;
- refund on rejection, veto or expiry, if the founder-approved rule says so;
- burn or treasury-transfer on rejection, if the founder-approved rule says so;
- prevent double refund and refund-after-execution;
- keep total supply and module balances reconciled.

The first implementation should support **refund on every terminal state** as
the least destructive default **only if** that is explicitly approved. Until
then, no escrow code should ship.

## 6. Tally and lifecycle

The existing `TallyVotes` and `Evaluate` logic can be reused once state exists.
The integration must define:

- when the snapshot is taken and which height it represents;
- whether abstain counts toward quorum;
- whether veto is a share of total power or of votes cast;
- what happens when turnout is below quorum;
- how the timelock is counted (blocks vs time) and whether it pauses on
  consensus halt;
- how a passed proposal is executed exactly once.

All numeric values stay in the founder-approved `Params`; none are hard-coded.

## 7. Execution authority

Version 1 should execute only an allowlist of protocol parameter keys. The
allowlist must be explicit, typed and reviewed. It must not execute arbitrary
transactions, transfers, code or treasury spending.

Proposed execution record:

```
ExecutionRecord
  proposal_id, executed_height, parameter_key, old_value_hash, new_value_hash
```

The record is written before or atomically with the parameter change, and a
second execution of the same proposal must fail.

Open decisions:

- which parameter keys are governable;
- whether the founder holds a veto or guardian role;
- whether execution is automatic or requires a multisig;
- whether a failed execution consumes the proposal.

## 8. Disabled gate

```
genesis.app_state.governance absent        -> disabled
genesis.app_state.governance.enabled=false -> disabled, all fields empty
genesis.app_state.governance.enabled=true  -> rejected in this build
```

When disabled:

- `gov_submit_proposal` and `gov_vote` return a fixed disabled error;
- the sender nonce is not incremented;
- no funds move;
- no event claims success;
- queries return no proposals and no votes;
- `governance status` reports `enabled: false`, `ledger_integrated: false`.

This build should keep rejecting `enabled: true` until the activation checklist
is complete, even if the transaction plumbing lands first.

## 9. Invariants

1. Total supply is unchanged by submit, vote, refund or execution, except for
   an explicitly approved burn.
2. Escrow balances equal the sum of open proposal deposits.
3. A voter cannot vote twice with the same weight; a changed vote replaces the
   prior weight exactly.
4. Voting power used for tally is the recorded snapshot, not live stake.
5. A proposal executes at most once.
6. No execution before the timelock ends.
7. Disabled governance changes no state.
8. App hash is identical across nodes for the same transaction order.

## 10. Test plan

- disabled rejection for submit and vote, including nonce and state-hash checks
  (implemented in `node/internal/ledger/governance_gate_test.go`);
- enabled fixture tests using test-only values, never exported as defaults;
- escrow debit/refund/burn conservation;
- double vote, vote change and invalid option;
- quorum, pass, veto and below-quorum outcomes;
- snapshot behaviour across delegation changes;
- timelock boundary and double execution;
- replay across chain ID and nonce;
- app-hash determinism with two nodes;
- migration/export-import of governance state.

## 11. Threat model

| Risk | Mitigation direction |
|---|---|
| Proposal spam | explicit deposit, open-proposal cap, fee policy if approved |
| Flash-stake voting | snapshot at a decided height, not live stake |
| Vote buying | public auditability, optional delegation rules, monitoring |
| Proposal griefing | deposit at risk, cancellation rules, cap |
| Parameter capture | allowlist, timelock, guardian/multisig if approved |
| Replay | chain ID and nonce in the signed payload |
| Silent activation | empty disabled config, explicit enabled rejection |
| Treasury drain | no treasury spending in v1 |

## 12. Activation checklist

1. Founder records D10/D12 values in `docs/DECISION-REGISTER.md`.
2. Governance config is enabled with every field explicit.
3. Ledger state, tx types, escrow and execution pass the test plan.
4. Supply and escrow invariants pass under fuzzing and restart.
5. Genesis hash, migration notes and operator docs are updated.
6. Independent review and security audit complete.
7. Private testnet dry run with the real parameters.
8. Separate approval for any public activation.

Until every item is complete, the correct state is disabled.

## 13. Non-goals

- No public testnet or mainnet activation.
- No treasury spending.
- No on-chain proposal text storage decision.
- No governance parameter values.
- No UI.
