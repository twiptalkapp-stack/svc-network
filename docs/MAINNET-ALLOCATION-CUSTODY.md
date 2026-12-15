# Mainnet allocation addresses and key custody

Status: procedure template only. F1 decisions 1 and 2 (`F1-D1-2026-12-13`,
`F1-D2-2026-12-13`) approve the custody policy as policy only. It is **not
approved as an executed procedure**, **not rehearsed** and **not executed**. No
production private key, seed phrase or passphrase was generated, exported,
revealed, stored or activated for this document. No production address, genesis,
signature, deployment or network start exists.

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

## 1.1 Approved custody policy (F1 decisions 1 and 2, 2026-12-13)

Decision IDs `F1-D1-2026-12-13` and `F1-D2-2026-12-13`. This is policy only.
See `docs/evidence/2026-12-13-founder-f1-decision-1-policy/DECISION.md` and
`docs/evidence/2026-12-13-founder-f1-decision-2-policy/DECISION.md`.

- Four separate allocation addresses, wallets and custody authorities, one per
  allocation, with independent custody.
- Treasury 500M: three independent custodians, with at least two approvals
  required for transactions.
- Founder 2.5B: the founder retains control, subject to protocol-enforced
  48-month vesting.
- Other founders 500M: a separate allocation wallet with documented
  distribution authorization.
- Participation 6.5B: controlled by protocol distribution rules, not by an
  administrator.
- No single hot wallet controls the supply.

The 2-of-3 treasury custody and the role assignments are **intended policy
pending technical and security validation**. This document does not approve
actual addresses, public keys, named custodians, providers, backup locations,
attestations, a ceremony or production use.

## 1.2 A2 treasury-owned validator bonds (policy only, 2026-12-13)

F2 Decision 1 = A2 (`F2-D1-A2-2026-12-13`) selects treasury-funded and
treasury-owned initial validator self-bonds. It is policy only and is **not
implemented**.

Under A2, at genesis treasury is debited 25,000,000 SVC per initial validator and
the amount is bonded. Treasury remains the bond owner and refund recipient. The
500,000,000 SVC allocation total is unchanged, but liquid treasury falls to
400,000,000 SVC with four validators or 350,000,000 SVC with six, before the
optional 50,000,000 SVC reward pool (350,000,000 or 300,000,000 SVC after it).
The approved allocation table, the four allocation addresses and the 10B maximum
supply are unchanged.

The 2-of-3 treasury authority must sign any staking transaction that unbonds,
re-bonds, replaces or unjails a treasury-owned validator. The current chain sees
treasury as a single ed25519 account; the 2-of-3 arrangement is off-chain and is
not protocol-enforced. Two internal reviews identify this as the largest A2
risk. No production key, address, genesis or signature is created by this note.
See `docs/evidence/2026-12-13-f2-decision-1-a2/A2-DESIGN-REVIEW.md`.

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

## 2.1 Address-format risk (retained, decision recorded 2026-12-13)

The network-independent, no-checksum format is retained unchanged. It has two
known risks:

- The same key produces the same address on every network, so an address does
  not identify Mainnet by itself.
- Validation is shape-only. A mistyped address can still be shape-valid because
  there is no checksum.

The protocol review is complete and the founder recorded decision
`F1-D3-2026-12-13` (Option A): retain the format and mitigate the retained
residual risk with off-chain safeguards. The risk is therefore no longer
unresolved at the decision level, but it is not eliminated by the encoding.
F1 decision 1 does not approve a checksum, a per-network prefix, a mnemonic
standard or any other consensus address-format change. Wallet and application
code must not invent a different format.

Engineering review: `docs/evidence/2026-12-13-address-format-protocol-review/REVIEW.md`
records the specification, threat model, options and recommended off-chain
controls. Founder decision:
`docs/evidence/2026-12-13-founder-f1-address-format-option-a/DECISION.md`.

Approved off-chain safeguards, required before production use:

1. A checksum-like visual fingerprint that is display-only and never parsed as
   part of the address.
2. Full-address confirmation before signing or sending.
3. A clear active-network banner showing the active network and chain ID.
4. Independently verified allocation addresses: derive from the approved public
   key, compare the full address out of band (two-person verification) and bind
   it to the genesis allowlist.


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

The output carries two values for the independent check in step 7:

- `allocation_digest` is a sha256 over the ID, address, total, kind and tranche
  count of the four allocations in sorted ID order. Two operators who derive
  independently compare this one value. It covers the addresses and shapes, not
  whether the public keys themselves are the right ones.
- `genesis_binding` appears when `--genesis` names a genesis file. The derived
  addresses, totals, kinds and tranche counts must match the genesis allocation
  allowlist byte-for-byte, and the genesis must fund no other allocation. The
  binding reports the genesis chain ID, network ID, profile and file SHA-256. A
  mismatch exits non-zero and prints both full addresses with their display
  fingerprints.

```bash
# Bind the derivation to the genesis allowlist the founder intends to fund.
svc-wallet allocation-preflight \
  --treasury-public-key "<base64 public key>" \
  --founder-public-key "<base64 public key>" \
  --founders-public-key "<base64 public key>" \
  --participation-public-key "<base64 public key>" \
  --genesis /path/to/genesis.json
```

Binding a preflight to a local genesis file is a consistency check. It does not
approve that genesis, its identity or any production use.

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

1. The F1 decision 1 custody policy is recorded, and the actual holders,
   backup count and storage locations are approved.
2. D9 signer model and the approved hardware or custody provider are selected.
3. D7 network ID, genesis time and genesis hash policy are approved.
4. The exact allocation table and the fixed-30-day versus calendar-month
   vesting rule are approved.
5. Legal/treasury authority for each allocation is confirmed.
6. The tool version, source commit and binary hash are frozen and reviewed.
7. The protocol review of the network-independent, no-checksum address format
   is complete and recorded.
8. Written founder authorization for the ceremony exists. This repository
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

- F1 decision 1 policy record `F1-D1-2026-12-13`.
- Signed founder decision approving all four actual addresses and the final
  custody holders.
- A recorded protocol review of the network-independent, no-checksum
  address-format risk.
- Technical and security validation of the multi-party treasury arrangement,
  including the exact approval threshold and role assignments.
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
  account signer. The network-independent, no-checksum address format is
  retained and its risk is unresolved; a protocol review is required before
  production use.
- The exact multi-party treasury arrangement, approval threshold and role
  assignments remain subject to technical and security validation.
- The ledger rejects the governance escrow address as an allocation, but not
  the burn address; this procedure forbids the burn address by policy only.
- The fixed-30-day versus calendar-month vesting rule is still a founder
  decision.
- The actual allocation addresses and custody holders, Mainnet network ID,
  genesis time and genesis hash remain unapproved. The custody policy is
  approved as policy only.
- No production ceremony has been performed or rehearsed.

## 10. Non-claims

This document does not generate, export, reveal, store or activate a production
private key, seed phrase or passphrase. It does not create a production address,
genesis, signature, release artifact, deployment or endpoint, activate
governance or launch a network. It does not approve or change the consensus
address format. It does not claim a physical custody validation or an
independent third-party audit.
