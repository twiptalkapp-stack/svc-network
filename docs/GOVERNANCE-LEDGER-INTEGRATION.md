# Governance ledger integration — implemented behind an approval gate

Status: **ledger state and transaction path implemented; activation blocked**.
Governance remains disabled in every production path. Genesis, state load,
migration and invariants reject `governance.enabled=true` unless a reviewed
build records an immutable approval that binds the founder's D10/D12 decision
ID to a canonical hash of the exact governance parameters and treasury address.
The production registry is intentionally empty. No deposit, quorum, threshold, voting period, timelock,
treasury or execution-authority value is chosen by this work.

D10 and D12 remain open. This document records what is implemented and what is
still a founder or physical gate.

## 1. Current state

Implemented and tested:

- `node/internal/governance/params.go`: strict parameter validation with no
  defaults. A disabled config must be all-zero; an enabled config must set
  denom, minimum deposit, voting period, timelock, quorum, pass threshold, veto
  threshold, open-proposal cap and deposit outcome.
- `node/internal/governance/tally.go`: duplicate-voter rejection, option and
  power validation, quorum/pass/veto evaluation.
- `node/internal/governance/proposal.go`: lifecycle state machine.
- `node/internal/ledger/governance.go`: deterministic proposal, vote, escrow,
  snapshot and execution state.
- `node/internal/ledger/state.go`: `GovernanceGenesis`, authorization binding,
  genesis validation with an explicit approval set, state load with the same
  gate, and governance state in the app hash.
- `node/internal/ledger/tx.go`: `gov_submit_proposal` and `gov_vote` validation
  and execution, rejected before nonce or state changes when governance is
  disabled.
- `node/internal/app/app.go`: `EndBlockGovernance` finalizes expired proposals
  and executes passed text proposals after the timelock, then runs committed
  invariants.
- `svc-node governance validate` and `svc-node governance status`.

Activation is blocked:

- The immutable approval registry is empty, so production genesis cannot enable
  governance.
- No production parameter values, treasury address or decision ID are recorded.
- Proposal execution is text-only: it marks the proposal executed and settles
  the deposit. It does not change protocol parameters, spend treasury funds or
  execute arbitrary transactions.
- No governance query API or UI exists.
- No private-testnet dry run with real parameters has happened.

`svc-node governance status` reports `enabled: false`,
`ledger_integrated: true`, `ledger_gate: "approval-required-reject"`,
`state_path: "implemented"` and `activation: blocked`.

## 2. Hard constraints

1. **Disabled by default.** Absent genesis governance config means disabled.
   A disabled config must be empty. No implicit enable path.
2. **No invented values.** The module rejects missing parameters rather than
   substituting defaults. Activation requires explicit D10/D12 values.
3. **Fail closed.** If governance is disabled, every governance transaction is
   rejected before any nonce change, funds movement or success event. The gate
   reads only the immutable enabled flag.
4. **No treasury spending.** Text proposals do not spend treasury funds. Any
   future spending authority is a separate decision with separate controls.
5. **Deterministic and replay-safe.** Signatures bind chain ID, nonce, type and
   payload. Governance state is part of the deterministic app hash.
6. **No silent migration.** Enabling governance changes genesis and state
   layout; it needs a new genesis hash and an explicit migration note.

## 3. Transaction envelope

The existing signed transaction envelope is reused, so nonce, chain ID,
signature domain and replay handling stay uniform.

| Type | Purpose | Payload fields |
|---|---|---|
| `gov_submit_proposal` | Create a text proposal and escrow its deposit | `title`, `summary`, `payload_kind=text`, `payload_hash`, `amount=deposit` |
| `gov_vote` | Cast one vote per account per proposal | `proposal_id`, `option` |

Implemented rules:

- Only `payload_kind=text` is accepted. Parameter-change proposals are rejected
  until an allowlist and execution authority are approved.
- `payload_hash` must be a 32-byte hex SHA-256.
- The deposit is the transaction `amount` and must be at least the approved
  `min_deposit`.
- A vote must come from an address present in the proposal snapshot.
- A second vote by the same address is rejected. Vote changes are not enabled.
- Governance transactions use amount `"0"` except the proposal deposit.

## 4. State schema

```
GovernanceState
  params              Params (validated; no defaults)
  authorization       decision_id, approval_sha256
  treasury_address    approved SVC address
  next_proposal_id    uint64, starts at 1
  proposals           map[uint64]Proposal
  votes               map[uint64]map[address]Vote
  escrow              map[uint64]amount
  executed            map[uint64]bool
```

```
Proposal
  id, kind=text, title, summary, payload_kind, payload_hash
  proposer, deposit, submit_height, voting_start_height, voting_end_height
  timelock_end_height, execution_height
  status              voting|passed|rejected|vetoed|executed
  snapshot_total, snapshot map[address]amount
  yes_power, no_power, abstain_power, veto_power
```

Design choices implemented:

- **Voting-power snapshot.** Bonded stake is recorded at proposal creation from
  eligible (non-tombstoned, non-inactive) validator self-bonds and delegations.
  Live stake is never used for tally, which blocks flash-stake voting.
- **Escrow account.** A deterministic module address,
  `GovernanceEscrowAddress()`, holds open deposits. It is a normal liquid
  account, so total supply accounting is unchanged.
- **Burn address.** `GovernanceBurnAddress()` is a deterministic address with
  no known key. A burn outcome preserves fixed supply.
- **Proposal ID.** Monotonic counter, included in state and validated on load.

## 5. Deposit escrow

The deposit outcome is an explicit parameter. The implementation supports:

- `refund`: return the deposit to the proposer;
- `burn`: move the deposit to the burn address;
- `treasury`: move the deposit to the approved treasury address.

The implementation debits the proposer at submit time, records the escrow,
settles exactly once on a terminal outcome, and keeps the escrow account equal
to the sum of open deposits. No default outcome is assumed.

## 6. Tally and lifecycle

- A proposal records `submit_height` at the transaction height, starts voting
  at `submit_height+1`, and accepts votes through
  `voting_start_height + voting_period_blocks - 1`.
- `EndBlockGovernance` finalizes proposals strictly after the voting end
  height, using the recorded snapshot and the approved quorum/pass/veto rules.
- A passed proposal gets `timelock_end_height = finalize_height +
  timelock_blocks`.
- A passed proposal executes at or after the timelock end. Execution marks the
  proposal `executed`, records the execution height, settles the deposit and
  emits an event exactly once.
- Rejected, no-quorum and vetoed proposals settle the deposit according to the
  approved outcome.
- Tally is deterministic: votes are sorted by voter before evaluation.

## 7. Execution authority

Version 1 executes **text proposals only**. Execution is a lifecycle transition
and deposit settlement, not a protocol parameter change. It cannot transfer
treasury funds, change consensus parameters, run code or execute arbitrary
transactions.

A future parameter-change executor needs:

- an explicit, typed allowlist of governable keys;
- old/new value hashes in the execution record;
- a timelock and guardian/veto decision;
- an atomic write and a second-execution guard;
- separate founder approval.

## 8. Activation gate

```
genesis.app_state.governance absent        -> disabled
genesis.app_state.governance.enabled=false -> disabled, all fields empty
genesis.app_state.governance.enabled=true  -> rejected unless:
  - params validate and params.enabled=true
  - staking is enabled
  - the immutable build approval registry contains authorization.decision_id
  - the approval record binds the decision ID to the canonical parameter hash
    and the exact treasury address
  - authorization.approval_sha256 matches the canonical hash of those exact
    parameters and treasury address
  - treasury_address is a valid SVC address
  - state load, migration and committed invariants re-check the same binding
```

The same approval gate is applied when loading state from disk. A state file
with enabled governance cannot be loaded by a build that does not approve the
recorded decision.

When disabled:

- `gov_submit_proposal` and `gov_vote` return a fixed disabled error;
- the sender nonce is not incremented;
- no funds move;
- no event claims success;
- queries return no proposals and no votes;
- `governance status` reports `enabled: false`.

## 9. Invariants

1. Total supply is unchanged by submit, vote, refund, burn-address transfer or
   execution. The burn address is a normal account with no known key.
2. Escrow balances equal the sum of open proposal deposits.
3. A voter cannot vote twice; the snapshot power is recorded once.
4. Voting power used for tally is the recorded snapshot, not live stake.
5. A proposal executes at most once.
6. No execution before the timelock ends.
7. Disabled governance changes no state.
8. App hash is identical across nodes for the same transaction order.
9. `next_proposal_id` is above every stored proposal ID.
10. Every vote matches the snapshot power for that voter.

## 10. Test evidence

Implemented tests include:

- disabled rejection for submit and vote, including nonce and state-hash checks
  (`node/internal/ledger/governance_gate_test.go`);
- genesis approval gate, parameter-hash mismatch, treasury substitution,
  self-supplied approval-hash rejection, invalid treasury address and
  disabled-with-parameters rejection (`governance_integration_test.go`);
- state load rejects substituted parameters and treasury addresses;
- v1 migration rejects unapproved, parameter-substituted and
  treasury-substituted state, and accepts a valid approved state;
- runtime mutation of parameters, treasury or authorization fails committed
  invariants; the approval registry cannot be mutated at runtime; and the
  approval hash changes with either parameters or treasury;
- proposal submit, deposit debit, snapshot, vote, double-vote rejection,
  non-snapshot voter rejection, finalize, timelock boundary and execution;
- refund, burn and treasury deposit outcomes; the same terminal rule applies to
  passed, rejected and vetoed proposals, so a differentiated veto rule is still
  a D10 decision;
- flash-stake rejection after proposal creation;
- state load rejection without approval and successful load with approval;
- deterministic app hash across two identical runs;
- escrow mismatch invariant failure;
- text-only proposal enforcement.

Local verification for the 2026-12-12 change:

```
go test ./... -count=1                 PASS
go test ./... -race -count=1           PASS
go test ./internal/ledger -run 'TestGovernance' -count=1   PASS
```

## 11. Threat model

| Risk | Mitigation |
|---|---|
| Proposal spam | explicit deposit, open-proposal cap, fee policy if approved |
| Flash-stake voting | snapshot at proposal creation, not live stake |
| Vote buying | public auditability, optional delegation rules, monitoring |
| Proposal griefing | deposit at risk, open-proposal cap |
| Parameter capture | text-only execution; future allowlist, timelock, guardian |
| Replay | chain ID and nonce in the signed payload |
| Silent activation | empty disabled config, approval set and parameter hash |
| Treasury drain | no treasury spending in v1 |


## 12. Activation checklist

1. Founder records D10/D12 values in `docs/DECISION-REGISTER.md`.
2. A reviewed change records an immutable approval that binds the decision ID
   to the exact parameter hash and treasury address in
   `approvedGovernanceDecisions()`.
3. Governance genesis sets every field explicitly and a valid treasury address.
4. Ledger state, tx types, escrow and execution pass the test plan.
5. Supply and escrow invariants pass under fuzzing and restart.
6. Genesis hash, migration notes and operator docs are updated.
7. Independent review and security audit complete.
8. Private testnet dry run with the real parameters.
9. Separate approval for any public activation.

Until every item is complete, the correct state is disabled.

## 13. Non-goals

- No public testnet or mainnet activation.
- No treasury spending.
- No parameter-change execution.
- No governance parameter values.
- No UI.
