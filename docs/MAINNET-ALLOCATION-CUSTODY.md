# Mainnet allocation addresses and key custody

Status: procedure template only. It is **not approved**, **not rehearsed** and
**not executed**. No production private key, seed phrase or passphrase was
generated, exported, revealed, stored or activated for this document. No
production genesis, signature, deployment or network start exists.

This procedure covers the four genesis allocation addresses. It does not cover
validator consensus keys, which are governed by
`docs/VALIDATOR-KEY-CUSTODY.md` and `docs/PRODUCTION-SIGNER.md`.

## 1. Fixed allocation table

| ID | Total (base units) | SVC | Kind | Tranches |
|---|---|---|---|---|
| `treasury` | `50000000000000000` | 500,000,000 | liquid | 0 |
| `founder` | `250000000000000000` | 2,500,000,000 | vesting | 48 |
| `founders` | `50000000000000000` | 500,000,000 | vesting | 24 |
| `participation` | `650000000000000000` | 6,500,000,000 | locked | 0 |

The sum is exactly `1000000000000000000` base units (10,000,000,000 SVC).
`ledger.ValidateAllocationSet` enforces these IDs, totals, kinds, tranche
counts, unique addresses, the max-supply sum and the governance-escrow
exclusion.

## 2. Address derivation and validation rules

The only canonical account address rule is:

```
address = "svc" + lowercase_hex( SHA-256(ed25519_public_key)[:20] )
```

- The result is 43 characters: `svc` plus 40 lowercase hex characters.
- `svc` is a global protocol prefix, not a Mainnet/testnet marker.
- There is no per-network prefix and no address checksum.
- The same ed25519 public key produces the same address on a devnet, private
  testnet or Mainnet.
- The approved Mainnet chain ID `svc-mainnet-1` does not change derivation.
  Chain ID and network ID bind a keystore and transactions, not the address.
- Validation is shape-only. A shape-valid address can still be a typo.
- The authoritative bindings are the founder-approved genesis allocation list
  and, for a keystore, the authenticated public fields (AAD).
- The four allocation addresses must be distinct and must not equal the
  governance escrow address. The ledger does not reject the governance burn
  address as an allocation address; policy forbids using it.
- No production address is approved by this document.

## 3. Public-key-only tooling

Use the wallet only for public-key derivation and preflight:

```bash
# Derive one address from a base64 ed25519 public key.
svc-wallet derive --public-key "<base64 public key>"

# Validate the shape of one address.
svc-wallet validate-address --address "<svc address>"

# Derive and validate all four allocations.
svc-wallet allocation-preflight \
  --treasury-public-key "<base64 public key>" \
  --founder-public-key "<base64 public key>" \
  --founders-public-key "<base64 public key>" \
  --participation-public-key "<base64 public key>"
```

`allocation-preflight` is a dry run. It uses a synthetic timestamp only to call
the existing `ledger.ValidateAllocationSet`; it creates no genesis, key,
signature or network authorization. It exits non-zero on a malformed key, a
duplicate address, a wrong total/kind/tranche count or the escrow address.

Do **not** use `svc-wallet create --network mainnet`. This build refuses it.
Mainnet keystore creation remains fail-closed until the founder approves D8/D9
and a production custody path. A public-key-only address is not a keystore and
does not authorize a transfer.

## 4. Roles and separation

| Role | Responsibility |
|---|---|
| Founder | Approves the addresses, custody model, holders and activation. Does not unilaterally generate every key. |
| Ceremony coordinator | Runs the public-key collection and preflight; never sees private keys. |
| Allocation custodians | One accountable holder for each allocation. Generate and retain their own key in the approved custody system. |
| Independent witness | Observes generation, backup sealing and restore rehearsal; signs the public attestation. |
| Security reviewer | Reviews the procedure, tool hashes, evidence and separation of duties. |

At least two people must be present for each key generation and backup. No
single person may generate, hold and approve all four allocation keys.

## 5. Preconditions

Do not start the ceremony until all of these are recorded:

1. D8 custody model, holders, backup count and storage locations are approved.
2. D9 signer model and the approved hardware or custody provider are selected.
3. D7 network ID, genesis time and genesis hash policy are approved.
4. The exact allocation table and the fixed-30-day versus calendar-month
   vesting rule are approved.
5. Legal/treasury authority for each allocation is confirmed.
6. The tool version, source commit and binary hash are frozen and reviewed.
7. Written founder authorization for the ceremony exists. This repository
   grants none.

## 6. Ceremony steps (future, after authorization)

1. Freeze this procedure, the tool commit, the binary SHA-256 and the witness
   list. Record them in the ceremony log.
2. Prepare one dedicated, network-isolated host per custodian with a trusted
   operating-system image and no remote-access service.
3. Each custodian generates one ed25519 key using the approved tool. The
   private key stays in the approved custody boundary and is never copied to
   the coordinator, chat, ticket, log or repository.
4. Each custodian exports only the base64 public key and records the tool
   version, host identity, date and witness.
5. The coordinator receives the four public keys over an approved out-of-band
   channel and derives the four addresses with `svc-wallet derive`.
6. The coordinator runs `svc-wallet allocation-preflight` with all four public
   keys. Require `status: ok`, the exact 10,000,000,000 SVC sum, four distinct
   addresses and no escrow/burn address.
7. A second person independently recomputes each address with a separate tool
   or a manual SHA-256 check and compares all four values.
8. Each custodian seals three backups on separate media held by separate
   people. Record media serial numbers and storage locations, never the private
   key or passphrase.
9. Rehearse restore on a spare host and compare the public key and address.
   Destroy the rehearsal copy under witness.
10. Record the public handoff, preflight output, tool hashes, attestations and
    reviewer note. Do not include private key material.
11. Only after the founder signs the full F1/D8 decision may the coordinator
    put these public addresses into a manifest and request a genesis build.
    `svc-node mainnet build-genesis` remains blocked until then.

## 7. Public handoff schema

The coordinator accepts only this public data:

```json
{
  "schema": "svc-mainnet-allocation-handoff-v1",
  "chain_id": "svc-mainnet-1",
  "allocations": [
    {"id": "treasury", "public_key": "<base64>", "address": "svc..."},
    {"id": "founder", "public_key": "<base64>", "address": "svc..."},
    {"id": "founders", "public_key": "<base64>", "address": "svc..."},
    {"id": "participation", "public_key": "<base64>", "address": "svc..."}
  ]
}
```

Reject any handoff containing a private key, seed phrase, passphrase, unknown
field or an address that does not match its public key. The coordinator must
recompute every address; never trust a supplied address.

## 8. Acceptance evidence for D8

- Signed founder decision approving all four addresses and the custody model.
- Four public keys and four distinct canonical addresses.
- `svc-wallet allocation-preflight` exit 0 with the exact sum.
- Independent recomputation of all four addresses.
- Custody attestations, backup serial numbers, locations and restore rehearsal.
- Independent security reviewer note.
- Evidence that no private key, seed or passphrase entered the repository,
  logs, chat or CI.

## 9. Known gaps

- Mainnet keystore creation is disabled; there is no approved production
  account-signing path.
- There is no mnemonic, address checksum, multisig account type or HSM-backed
  account signer.
- The ledger rejects the governance escrow address as an allocation, but not
  the burn address; this procedure forbids the burn address by policy only.
- The fixed-30-day versus calendar-month vesting rule is still a founder
  decision.
- The Mainnet network ID, genesis time, genesis hash and full allocation
  custody model remain unapproved.
- No production ceremony has been performed or rehearsed.

## 10. Non-claims

This document does not generate, export, reveal, store or activate a production
private key, seed phrase or passphrase. It does not create a production genesis,
sign an artifact, deploy software, expose an endpoint, activate governance or
launch a network. It does not claim a physical custody validation or an
independent third-party audit.
