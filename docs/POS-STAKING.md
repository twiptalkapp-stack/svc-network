# SVC Proof-of-Stake Module

Status: implemented and unit/integration tested on the local devnet code path.
Staking is **disabled by default**. No economic or consensus parameter is
approved by this document. Activation requires the founder decisions in
`docs/DECISION-REGISTER.md` (D2-D5) and an explicit genesis configuration.

The module lives in `node/internal/ledger/staking.go`, with transaction
validation/execution in `node/internal/ledger/tx.go` and ABCI integration in
`node/internal/app/app.go`.

F2 Decision 1 = A2 (treasury-funded, treasury-owned initial self-bonds) was
recorded as founder policy on 2026-12-13. It is **not implemented**: the current
code still requires the operator to hold the liquid self-bond and routes the
self-bond reward/refund and unbond/unjail authority to the operator. Two internal
fresh-context reviews conclude A2 is not safe to implement without owner-keyed
authority, treasury key control, operator accountability, schema/migration and
tests. See `docs/evidence/2026-12-13-f2-decision-1-a2/A2-DESIGN-REVIEW.md`.

## Safety model

- `staking.params.enabled` defaults to `false`.
- A disabled configuration must be completely empty. A partial or zero-value
  enabled configuration is rejected.
- Every parameter is supplied explicitly in genesis. The code contains no
  fallback reward rate, minimum stake, epoch length, commission bound,
  unbonding period, slash fraction, validator cap, power scale or evidence
  window.
- There is no fixed validator-count ceiling. `max_validators` is an explicit
  protocol parameter chosen by the founder; admission is otherwise bounded only
  by the consensus engine's total voting power limit
  (`MaxTotalVotingPower = math.MaxInt64 / 8`) and host resources. Genesis
  construction accepts validator sets of any size that satisfy those limits.
- `unbonding_seconds` and `jail_seconds` are bounded to prevent integer
  overflow in `blockTime+duration`; time arithmetic also saturates at
  `math.MaxInt64` rather than wrapping.
- Staking transactions are rejected with ABCI code 7 when staking is disabled.
- The module never mints. Rewards come only from an explicitly funded reward
  pool; slashed funds are burned or credited to an explicitly configured
  treasury address.
- Validator power is `bonded / power_scale` (minimum 1) and is converted to
  CometBFT `ValidatorUpdate` entries at epoch boundaries or when a forced
  removal/re-addition is needed.

## State

`ledger.State.Staking` stores:

| Field | Meaning |
|---|---|
| `params` | Explicit, validated staking parameters. |
| `validators` | Validator registry keyed by uppercase consensus address. |
| `delegations` | Non-self delegations keyed by `delegator|validator`. |
| `unbonding` | Ordered unbonding entries with completion timestamps and the height at which the stake left the bonded set. |
| `reward_pool` | Funds awaiting distribution; never minted. |
| `total_bonded` | Sum of all validator self bonds and delegations. |
| `total_slashed`, `burned` | Cumulative slashing and burn accounting. |
| `active_set`, `active_power` | Last validator set sent to CometBFT. |
| `removed` | Pending power-0 updates for validators removed mid-epoch. |
| `evidence` | Replay-protection keys for double-sign evidence. |

Self bond is tracked separately from delegations. An operator delegation
increases `self_bond`; a non-operator delegation increases `delegated` and a
delegation record.

## Transactions

All staking transactions use signing domain `SVC-TX/2`; transfers and claims
keep `SVC-TX/1`, so existing devnet signatures remain valid.

| Type | Fields | Effect |
|---|---|---|
| `stake_create_validator` | `validator_pubkey`, `consensus_signature`, `moniker`, `commission_bps`, `amount` | Debits the operator's liquid balance and registers a validator. The consensus key must sign the registration message, proving possession and preventing reward redirection. |
| `stake_delegate` | `validator`, `amount` | Debits the sender and adds self bond (operator) or a delegation (other account). |
| `stake_undelegate` | `validator`, `amount` | Moves stake to an unbonding entry; enforces minimum self bond / delegation rules. |
| `stake_unjail` | `validator`, `amount = "0"` | Returns a jailed validator to bonded status after `jail_until`. |
| `stake_fund_rewards` | `amount` | Moves liquid funds into the reward pool; no minting. |

Nonces are strict per account and are incremented exactly once per successful
staking transaction.

## Deterministic transitions

- Validator selection sorts eligible validators by bonded stake descending,
  then by consensus address ascending, and takes at most `max_validators`.
- The active set is recomputed at `height % epoch_blocks == 0`, or when a
  forced removal/re-addition is pending.
- Unbonding entries mature by block time and credit the delegator's liquid
  balance. No wall clock is used.
- Rewards are distributed at epoch boundaries from the reward pool:
  `share = floor(pool * validator_bonded / active_bonded)`,
  `commission = floor(share * commission_bps / 10000)`, and the remainder is
  split between self bond and delegations proportionally. Rounding remains in
  the pool.
- Double-sign evidence is keyed by `type|height|consensus_address`. Replayed
  evidence is ignored. Evidence tombstones the validator and removes it from
  the active set with a power-0 update.
- Evidence is accepted only when it names a registered validator, is not from
  the future, and is no older than `evidence_max_age_seconds`. Rejected
  evidence is not recorded, so it cannot block a later valid item.
- `unbonding_seconds` must be at least `evidence_max_age_seconds`. This keeps
  pending unbonding slashable for the whole evidence window.
- Slashing applies to the bonded self bond, every delegation, and every
  unbonding entry whose `creation_height` is at or after the infraction
  height. Stake that had already left the bonded set before the infraction is
  not slashed. Without this rule a validator could equivocate, undelegate and
  keep the stake before evidence was processed.
- Downtime is measured from `DecidedLastCommit` votes. Only validators present
  in the previous commit's validator set are counted; a validator added at the
  previous epoch had no opportunity to sign and is skipped. Missing more than
  `max_downtime_blocks` inside a window of `downtime_window_blocks` slashes and
  jails the validator. `max_downtime_blocks` must be strictly less than
  `downtime_window_blocks`.
- Slashing reduces self bond, every delegation and the slashable unbonding
  entries proportionally. The slashed amount is burned or credited to
  `slash_destination`; only the bonded part reduces `total_bonded`.
- An operator can restore an inactive validator by delegating at least the
  approved minimum self bond again. Tombstoned validators can never return.
- All map iteration that affects state is sorted first. State hashing uses the
  existing canonical JSON hash.

## Invariants

`State.CheckInvariants` is called after every staking-enabled block and in the
tests. It verifies:

- parameter validity and no partially configured staking state;
- `validator.delegated` equals the sum of its delegation records;
- `total_bonded` equals the sum of all validator bonds;
- active-set entries exist, are bonded, and have positive power;
- the active set does not exceed `max_validators`;
- total active voting power does not exceed the CometBFT consensus limit
  (`MaxTotalVotingPower`);
- unbonding IDs are unique and monotonic, name a registered validator, and
  carry a positive creation height;
- `active_power` keys exactly match `active_set` and `removed` keys name
  registered validators;
- jailed validators have a jail expiry and tombstoned validators have a
  permanent jail;
- evidence and delegation keys are consistent;
- supply conservation:
  `liquid + vesting_unclaimed + locked + bonded + unbonding + reward_pool + burned == max_supply`.

`State.CheckCommittedInvariants` adds a block-boundary check used when state is
created, migrated, loaded or committed: every active validator's power must not
exceed the power derived from its current stake. A delegation may increase
stake before the next epoch, so committed power may be lower than the current
stake-derived value, but it must never be higher.

## Genesis configuration

`svc-node genesis build` accepts `--staking-config <file>`. When present, the
CometBFT genesis validator set is derived from the staking configuration; do
not also pass `--validator` or `--validator-home`.

A disabled schema-only template is at `config/staking.template.json`. It is not a
proposal and cannot be activated until every field is replaced with an approved
value.

The file is a JSON object with this shape. Every `<REQUIRED_*>` value must be
supplied by the operator from an approved decision. The placeholders below are
not values and are not approved.

```json
{
  "params": {
    "enabled": true,
    "min_self_bond": "<REQUIRED_BASE_UNITS>",
    "min_delegation": "<REQUIRED_BASE_UNITS>",
    "max_validators": "<REQUIRED_INTEGER>",
    "min_commission_bps": "<REQUIRED_INTEGER>",
    "max_commission_bps": "<REQUIRED_INTEGER>",
    "epoch_blocks": "<REQUIRED_INTEGER>",
    "unbonding_seconds": "<REQUIRED_INTEGER>",
    "power_scale": "<REQUIRED_BASE_UNITS>",
    "slash_double_sign_bps": "<REQUIRED_INTEGER>",
    "slash_downtime_bps": "<REQUIRED_INTEGER>",
    "jail_seconds": "<REQUIRED_INTEGER>",
    "downtime_window_blocks": "<REQUIRED_INTEGER>",
    "max_downtime_blocks": "<REQUIRED_INTEGER>",
    "slash_destination": "burn | treasury:<SVC_ADDRESS>",
    "evidence_max_age_seconds": "<REQUIRED_INTEGER_NOT_GREATER_THAN_UNBONDING_SECONDS>"
  },
  "validators": [
    {
      "operator": "<SVC_ADDRESS_WITH_LIQUID_GENESIS_ALLOCATION>",
      "consensus_pubkey": "<BASE64_ED25519_PUBKEY>",
      "moniker": "<NAME>",
      "commission_bps": "<REQUIRED_INTEGER>",
      "self_bond": "<REQUIRED_BASE_UNITS>",
      "delegations": [
        {"delegator": "<SVC_ADDRESS>", "amount": "<REQUIRED_BASE_UNITS>"}
      ]
    }
  ]
}
```

Genesis validation requires every staking operator and delegator to be funded
by a **liquid** genesis allocation. Self bonds and genesis delegations are
debited from those allocations, so the fixed 10,000,000,000 SVC supply is
preserved.

## CLI examples

```bash
# Explicitly configured staking genesis. All values come from an approved
# decision; the command refuses a partial configuration.
./bin/svc-node genesis build \
  --chain-id svc-local-staking-1 --network-id svc-local-staking-1 \
  --staking-config ./staking.json \
  --treasury-address <addr> --founder-address <addr> \
  --founders-address <addr> --participation-address <addr> \
  --out genesis.json

./bin/svc-node query validators --rpc tcp://127.0.0.1:27657
./bin/svc-node query validator --validator <CONSENSUS_ADDRESS> --rpc tcp://127.0.0.1:27657
./bin/svc-node query delegations --address <SVC_ADDRESS> --rpc tcp://127.0.0.1:27657
./bin/svc-node query unbonding --rpc tcp://127.0.0.1:27657
./bin/svc-node query staking-params --rpc tcp://127.0.0.1:27657

./bin/svc-node tx stake-create --key operator.json \
  --validator-pubkey <BASE64_ED25519_PUBKEY> --consensus-key priv_validator_key.json \
  --moniker <NAME> --commission-bps <APPROVED_VALUE> --amount <APPROVED_SELF_BOND>
./bin/svc-node tx delegate --key delegator.json --validator <CONSENSUS_ADDRESS> --amount <AMOUNT>
./bin/svc-node tx undelegate --key delegator.json --validator <CONSENSUS_ADDRESS> --amount <AMOUNT>
./bin/svc-node tx unjail --key operator.json --validator <CONSENSUS_ADDRESS>
./bin/svc-node tx fund-rewards --key funder.json --amount <AMOUNT>
```

`--consensus-key` accepts the node's CometBFT `priv_validator_key.json`
(mode 0600). It is read only to sign the registration proof and is never
printed or copied into the transaction.

The client prints the consensus address it is about to act on and refuses a
`--validator` that is not 40 hex characters, before the signing key is loaded.
Pass `--expect-validator <CONSENSUS_ADDRESS>` with the address you verified out
of band; `stake-create` compares it with the address derived from
`--validator-pubkey`, and the other staking commands compare it with
`--validator`. A mismatch refuses to sign.

## Tests

```bash
cd node
go vet ./...
go test ./... -count=1
go test ./... -race -count=1
```

The staking tests cover parameter rejection, genesis funding, consensus-key
proof of possession, registration,
delegation, epoch selection/rotation, unbonding maturity, reward/commission
distribution, double-sign slashing with replay protection, treasury versus burn
destinations, downtime jailing and unjail, deterministic hashing, persistence,
signing-domain separation, supply conservation and ABCI validator updates.

## Known limitations and pre-activation blockers

The module is safe to merge as disabled infrastructure, but these gaps must be
closed before staking is activated on any public network:

- Evidence-height accounting and unbonding slashing are implemented, but the
  exact evidence window and unbonding period are still founder decisions (D3,
  D4). The parameters have no defaults.
- The replay-protection map has no pruning. It grows by one key per accepted
  infraction. D3 must approve a retention policy before a long-lived public
  network; the map is small relative to block storage because infractions are
  rare.
- A residual window remains, as in other BFT chains: stake that finishes
  unbonding before admissible evidence is processed cannot be clawed back.
  Requiring `unbonding_seconds >= evidence_max_age_seconds` bounds it, and
  evidence should be included as soon as it is observed. This is documented as
  a residual risk for the auditor, not as a solved problem.
- Commission is fixed at registration; there is no commission-change
  transaction. Redelegation is not implemented. D2/D4 must approve the policy.
- Slashing and jailing depend on CometBFT evidence and commit data. The module
  trusts the consensus engine to verify signatures and report only valid
  evidence.
- There is no remote signer, HSM or encrypted validator key. D9 must approve the
  signer and key-custody model.
- The multi-node evidence for this module is loopback multi-process on one
  host. It is not a multi-host or laptop validation claim.

## Blocked on founder decisions

The implementation is intentionally parameter-free. The following decisions are
still required before any public activation:

- D2: minimum self bond, maximum active validators, delegation rules,
  commission bounds and epoch length.
- D3: double-sign and downtime slash fractions, jail duration, evidence window,
  and burn-versus-treasury destination.
- D4: unbonding period and redelegation policy.
- D5: whether validators earn only fees, an approved participation grant, or
  another explicitly governed source. This module only distributes an
  explicitly funded pool and never mints.

No public network parameters, chain IDs, genesis files or seeds are created by
this module.
