# Mainnet manifest: fail-closed readiness package

Status: validator and tooling implemented and locally tested. The Mainnet chain
ID `svc-mainnet-1` is approved as a founder decision. No Mainnet network ID,
genesis time, genesis file/hash, validator set, seed, staking parameter,
governance rule or activation is approved. `svc-node` has a gated mainnet start
path: `start` and `abci` require `--ack-mainnet` plus a pinned
founder-published `--manifest-digest`, and refuse a local validator key. No
mainnet chain is active.

## Purpose

The manifest is the single reviewable input for a future mainnet candidate. It
collects the founder decisions that the code must not invent, and it reuses the
approved supply and allocation rules from `node/internal/ledger`. A template
full of placeholders is emitted for discussion and fails validation by design.

The manifest is not a genesis document and does not create a network. It records
what a genesis would contain so it can be reviewed, hashed and signed before any
activation work.

## Commands

```bash
# Print a placeholder template. It fails validation until every decision is made.
svc-node mainnet template > mainnet.manifest.json

# Validate a completed manifest and print its deterministic digest.
svc-node mainnet digest --manifest mainnet.manifest.json

# Validate, attach the verification clock, and print blockers.
svc-node mainnet verify --manifest mainnet.manifest.json --now 2030-01-01T00:00:00Z

# Print the exact bytes a founder signs for this manifest (read-only).
svc-node mainnet authorization-statement \
  --manifest mainnet.manifest.json \
  --out authorization-statement.txt

# Verify the genesis against the frozen manifest and the published hashes.
svc-node mainnet verify-genesis --manifest mainnet.manifest.json --genesis genesis.json \
  --expect-digest <published-manifest-digest> --expect-sha256 <published-sha256>
svc-node mainnet verify-authorization \
  --manifest mainnet.manifest.json \
  --trust founder-trust-set.json

# Build a candidate genesis only for a manifest pinned by its published digest.
svc-node mainnet build-genesis \
  --manifest mainnet.manifest.json \
  --manifest-digest <published-sha256> \
  --out genesis.json

# Start or run ABCI only for the same pinned manifest. Both require ack-mainnet.
svc-node start --home <dir> --ack-mainnet --manifest-digest <published-sha256>
svc-node abci  --home <dir> --ack-mainnet --manifest-digest <published-sha256>
```

`verify-genesis` recomputes the manifest digest and the genesis file hash.
Passing `--expect-digest` and `--expect-sha256` compares them with the published
values, so a structurally valid but different manifest or genesis file fails
closed. Both pins are optional and accept upper or lower case.

`mainnet verify` exits non-zero when the manifest has any blocker. That includes
gates that code cannot satisfy, such as the physical validator rehearsal for the
founder-approved active set and the independent review. A zero exit means every
blocker is closed; until then the network is not activatable.

## Required decisions

| Manifest field | Decision register |
| --- | --- |
| `chain_id`, `network_id` | D7 |
| `genesis_time` | D7 |
| `allocations[].address` and custody | D8 |
| `staking.params.*` | D2, D3, D4, D5 |
| `staking.validators[]` | D2 |
| `validators[].signer.mode` and `endpoint` | D9 |
| `seeds`, `persistent_peers` | D11 |
| `governance.*` | D10, D12 |
| `activation.*` | D7, D10 |

The Mainnet chain ID is approved as `svc-mainnet-1` in
`docs/evidence/2026-12-13-founder-chain-id-decision/DECISION.md`. The manifest
template still uses `REQUIRED_MAINNET_CHAIN_ID` and fails validation because
the network ID, genesis time, allocation addresses and custody model remain
unapproved.

The validator checks the shape and consistency of these values. It does not
choose them, and it does not claim that a declared HSM exists.

## Validation rules

Hard failures, all fail closed:

- schema version must be `1` and profile must be `mainnet`;
- `chain_id` and `network_id` must be explicit and not devnet or testnet
  identities;
- placeholder markers such as `REQUIRED`, `TBD`, `TODO` and `CHANGEME` are
  rejected in every required string;
- `genesis_time` and `activation.approved_at` must be RFC3339;
- denom, decimals and maximum supply must match the approved economics exactly;
- the four approved allocations must match their IDs, totals, kinds, tranche
  counts and unique valid addresses, and must sum to 10,000,000,000 SVC;
- vesting allocations must use exactly the 30-day devnet month (`MonthSeconds`)
  in this build and start at genesis; a 28-31 day production month rule remains
  a founder decision and is not implemented;
- staking genesis is required and must pass the same staking validator used by
  devnet genesis;
- validators must have unique base64 ed25519 consensus keys, unique valid
  operator addresses, and an `hsm` or `remote` signer with a non-placeholder
  endpoint (the file signer is rejected);
- when staking is enabled, the staking validator set and the manifest validator
  list must contain the same consensus keys;
- seeds and persistent peers must be `nodeid@host:port` with a 40-hex node ID
  and must not be loopback or unspecified addresses;
- governance and activation blocks must name an explicit decision and authority.

Advisory blockers, reported but not schema errors:

- fewer than four validators;
- no seeds or persistent peers;
- staking disabled at genesis;
- genesis time already in the past;
- vesting interval different from the devnet 30-day value (the production month
  rule is a founder decision);
- no signed founder authorization attached;
- signer hardware and external watermark support are declarations only;
- independent review and the physical validator rehearsal for the
  founder-approved active set are external gates. The six-host kit is a
  recommended drill target, not a protocol minimum; four validators is the
  one-fault-tolerance floor under the more-than-two-thirds quorum rule.

Each validator entry carries a signer declaration:

```json
{
  "mode": "remote",
  "endpoint": "https://signer.example.com",
  "external_watermark": true,
  "command": "/usr/local/libexec/svc-hsm-signer"
}
```

`mode` must be `hsm`, `remote`, `tpm` or `kms`; the file signer is rejected for
mainnet. `external_watermark` must be true, because a signer without independent
monotonic state cannot detect a restored snapshot. A `remote` endpoint must be a
bare HTTPS URL on a non-loopback host with no embedded credentials. An optional
`command` must be an absolute path. These are policy checks on declarations.
They do not prove that the device exists, is correctly configured or has been
independently validated.

One structural finding is worth calling out: under the approved allocations only
the treasury bucket is liquid at genesis. A multi-validator genesis therefore
needs an explicit founder decision on how operator self-bonds are funded. The
manifest validator does not invent a split of the treasury or participation
bucket; it rejects a staking genesis that spends funds an operator does not
hold.

A2 policy (`F2-D1-A2-2026-12-13`) selects treasury-funded and treasury-owned
initial self-bonds. The manifest schema and staking ledger do not implement an
owner field yet: the current validator requires unique operator addresses and
requires the operator itself to hold the liquid allocation. A2 would require a
separate `self_bond_owner` field, a cross-check against staking genesis and a
schema bump. That is a proposal only; no code change is authorized.

## Deterministic digest and authorization

`Digest` hashes a canonical JSON encoding of the manifest with the
`authorization` envelope removed, prefixed with `svc-mainnet-manifest-v1\n`.
Field order and map order therefore do not affect the digest. The digest is a
content pin, not proof of publisher identity: anyone who can rewrite the
manifest can recompute it. Founder authenticity comes from
`verify-authorization` with a separately distributed trust set. Founders sign
the exact message:

```
svc-mainnet-authorization-v1
<hex digest>
```

The trust set is an explicit founder decision:

```json
{
  "threshold": 2,
  "keys": [
    {"id": "founder-1", "public_key": "<base64 ed25519>"},
    {"id": "founder-2", "public_key": "<base64 ed25519>"},
    {"id": "founder-3", "public_key": "<base64 ed25519>"}
  ]
}
```

`verify-authorization` prints `verified_key_ids`, `unknown_key_ids` and
`invalid_signature_key_ids` with the counts, so a ceremony record shows which
approved keys signed and which entries were rejected, not only pass or fail. It
counts distinct trusted public keys with valid
signatures. A key registered under two IDs counts once, and duplicate signatures
from one key count once. The trust-set decoder rejects duplicate public keys,
including non-canonical base64 encodings that decode to the same bytes.
Untrusted, malformed or non-verifying signatures are ignored, so the threshold
fails closed. The authorization decision ID must match
`activation.decision_id`. Signing is done with the founders' own tooling; this
repository never handles founder private keys.

`svc-node mainnet authorization-statement --manifest <file>` prints the digest,
the exact statement bytes, their SHA-256 and the byte length, and creates no
signature. `--out <file>` writes the bytes verbatim and refuses to overwrite an
existing file. Signers must sign the file byte for byte: `echo`, editors and
copy/paste commonly add a trailing newline or change line endings, which breaks
verification. Signers should compare the printed `statement_sha256` with the
hash of the file they sign, and `verify-authorization` then confirms the
signature over the same bytes.

## What this does not do

- It does not write a CometBFT genesis document unless an operator supplies an
  approved manifest and its pinned digest; the template always fails validation.
- It does not approve or start a mainnet chain. `start` and `abci` are gated by
  `--ack-mainnet` and a pinned manifest digest, and no approved manifest exists.
- It does not approve a network ID, genesis time, genesis file/hash, validator
  identity, staking parameter, seed, governance rule, founder signature or
  custody arrangement. The chain ID approval is recorded separately in D7; this
  template does not substitute it and still fails closed.
- It does not claim an auditor is engaged or that an independent audit happened.

## Tests

```bash
cd node
go test ./internal/mainnet -count=1 -v
```

Covered: template fails closed, complete candidate validates, placeholder
rejection, devnet identity rejection, file signer rejection, duplicate keys and
operators, loopback peers, modified economics, missing staking genesis, advisory
blockers, deterministic digest, threshold signature verification, duplicate
signature rejection, duplicate public key rejection (including non-canonical
base64), one key registered under two IDs, tampering, unknown fields and
trailing data.
