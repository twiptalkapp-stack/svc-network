# Governance Infrastructure

Status: parameter-gated library, validation, tally, lifecycle and ledger state
path implemented and tested. Governance is **disabled by default**. Genesis and
state load reject `governance.enabled=true` unless the immutable build approval
registry binds the recorded D10/D12 decision ID to a canonical hash of the exact
governance parameters and treasury address; that registry is intentionally
empty. No economic or governance parameter values are
chosen. D10 and D12 remain unresolved.

This is not an activated governance system. The ledger can create a text
proposal, escrow a deposit, snapshot bonded stake, accept one vote per account,
tally, timelock and mark a passed proposal executed. It cannot change protocol
parameters, spend treasury funds or execute arbitrary transactions. The code
exists so those paths can be reviewed and tested before any founder decision
activates them.

`docs/GOVERNANCE-LEDGER-INTEGRATION.md` records the implemented state and the
remaining activation checklist without choosing any value. `svc-node governance
status` reports `enabled:false`, `ledger_integrated:true`,
`ledger_gate:"approval-required-reject"` and `activation:"blocked"`.

## Why a disabled module first

The decision register leaves the proposal deposit, quorum, pass threshold, veto
threshold, voting period, timelock, execution authority and treasury controls
unresolved (D10/D12). Shipping guessed values would silently create monetary and
control policy. Instead, the module enforces three invariants:

1. A disabled configuration must be empty. `{"enabled": false}` is valid;
   `{"enabled": false, "quorum_bps": 3340}` is rejected.
2. An enabled configuration must set every field explicitly. Missing fields,
   zero thresholds, zero voting period and zero timelock are rejected. There are
   no defaults anywhere in the package.
3. An enabled configuration must carry an approved decision ID and a matching
   parameter hash. This build has no approved decision, so the gate stays
   closed even if a caller supplies parameters.

The shipped template is `config/governance.template.json`:

```json
{
  "enabled": false
}
```

Validate it without activating anything:

```bash
svc-node governance validate --file config/governance.template.json
```

## Parameter shape

| Field | Meaning | Status |
|---|---|---|
| `enabled` | Master gate. Always `false` in this build. | must remain false until approval |
| `denom` | Deposit denomination. | unresolved |
| `min_deposit` | Minimum proposal deposit in base units. | unresolved |
| `voting_period_blocks` | Voting window length. | unresolved |
| `timelock_blocks` | Delay between passing and execution. Must be positive. | unresolved |
| `quorum_bps` | Quorum in basis points, 1..10000. | unresolved |
| `pass_threshold_bps` | Approval threshold in basis points, 1..10000. | unresolved |
| `veto_threshold_bps` | Veto threshold in basis points, 1..10000. | unresolved |
| `max_open_proposals` | Open proposal cap. | unresolved |
| `deposit_outcome` | Terminal deposit rule: `refund`, `burn` or `treasury`. | unresolved |

No field has a default. The test fixture values are test-only and are not
exported as defaults.

## Tally convention (proposal, not approved rule)

`TallyVotes` rejects duplicate voters, invalid options, empty voters,
non-positive power and cast power above the eligible total. `Evaluate` rejects
the same cast-power inconsistency. This keeps a malformed snapshot or vote
payload from manufacturing quorum. `Evaluate` uses this convention:

- `cast = yes + no + abstain + no_with_veto`.
- Quorum is `cast / eligible_total >= quorum_bps`.
- Veto is `no_with_veto / cast >= veto_threshold_bps`.
- Approval is `yes / (yes + no + no_with_veto) >= pass_threshold_bps`.
- Abstain counts toward quorum and is excluded from the approval denominator.

This convention must be confirmed under D10. It is documented here so reviewers
can challenge it before activation, not because it is an approved rule.

## Lifecycle

```
deposit -> voting -> passed -> executed
                  -> rejected
                  -> vetoed
```

- `BeginVoting` requires enabled, fully specified params, a positive deposit at
  or above `min_deposit`, and a non-zero height.
- `Finalize` only runs after `voting_end_height`; it records passed, rejected or
  vetoed and never executes.
- `Execute` only runs after the timelock and only marks the proposal executed.
  It does **not** apply a parameter change. A separate audited execution path is
  required before that can happen.
- Height arithmetic is checked for overflow.

## Safety boundaries

- No treasury spend, mint, burn, supply, allocation, vesting or staking
  parameter is defined here.
- No transaction type, ABCI handler, genesis field or state key is added.
- No chain ID, public testnet or mainnet setting is created.
- No governance value is activated by this package or its CLI.
- Proposal kinds are limited to text, parameter change and software upgrade.
  Treasury spend and minting are intentionally absent.

## Tests

```bash
cd node
go test ./internal/governance/... -count=1
go test ./internal/governance/... -race -count=1
go test ./cmd/svc-node/ -run Governance -count=1
```

Covered: disabled config with hidden values, enabled config with missing fields,
parameter bounds, strict JSON, no defaults, duplicate votes, invalid options,
zero power, quorum, veto, abstain exclusion, large values, lifecycle
transitions, below-minimum deposits, invalid proposal kinds, timelock and height
overflow.

## Next steps, all gated on D10/D12

1. Approve every parameter and the tally convention.
2. Add deposit escrow with an audited custody path.
3. Add proposal and vote transactions with replay protection.
4. Snapshot voting power at a fixed height.
5. Define execution authority, timelock enforcement and upgrade authorization.
6. Add treasury controls only after monetary policy is approved.
7. Commission an independent review before any activation.
