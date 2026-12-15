# Founder decision record: F1 decision 1 - allocation addresses and custody policy

Decision ID: `F1-D1-2026-12-13`
Date: 2026-12-13
Status: **APPROVED - policy only**
Applies to: F1 / D8

## Decision

The founder approves F1 decision 1 as policy:

- Use four separate allocation addresses, one for each allocation:
  treasury, founder, other founders and participation.
- Each allocation address is independently controlled. No single hot wallet
  controls the supply.
- Treasury allocation: multi-party custody.
- Founder allocation: separately controlled and protocol-vested.
- Other-founders allocation: separately controlled, with documented
  distribution authority.
- Participation allocation: controlled by protocol distribution rules.
- Preserve the approved allocations exactly:
  - treasury: 500,000,000 SVC;
  - founder: 2,500,000,000 SVC;
  - other founders: 500,000,000 SVC;
  - participation: 6,500,000,000 SVC;
  - total: 10,000,000,000 SVC.

This is a custody-policy approval. It does not approve actual addresses, public
keys, custody holders or providers, a ceremony, a genesis time or production
use.

F1 decision 2 (`F1-D2-2026-12-13`) adds the approved custody authorities and
the intended 2-of-3 treasury arrangement. See
`docs/evidence/2026-12-13-founder-f1-decision-2-policy/DECISION.md`.

## Address-format risk: unresolved

The current consensus address format is retained unchanged:

```
address = "svc" + lowercase_hex( SHA-256(ed25519_public_key)[:20] )
```

It is 43 characters: `svc` plus 40 lowercase hex characters. The format is
network-independent: `svc` is a global prefix, not a Mainnet/testnet marker.
There is no per-network prefix and no checksum. Validation is shape-only, so a
mistyped address can still be shape-valid.

This is an **unresolved protocol risk**. The same key produces the same address
on every network, and the format provides no typo detection. F1 decision 1 does
not approve a checksum, a per-network prefix, a mnemonic standard or any other
consensus address-format change. A protocol review must record the risk
decision before any production use. Wallet or application code must not invent
a different format in the meantime.

## Explicit non-approvals

This decision does not approve:

- any production public key, private key, seed phrase or passphrase;
- any production allocation address or keystore;
- any custody holder, custody provider, backup location or attestation;
- any production key ceremony or restore rehearsal;
- the Mainnet network ID, genesis time, genesis file or genesis SHA-256;
- any production genesis, signature, release artifact, deployment or endpoint;
- any change to the consensus address format, prefix, checksum or encoding;
- production use of the current address format before protocol review;
- closure of F1 or any other blocker.

## Remaining F1 work

1. Protocol review of the network-independent, no-checksum address-format risk,
   with a recorded decision before production use.
2. Founder-supplied public keys and canonical addresses for the four separate
   allocations, after the protocol review. Public keys and addresses only; no
   private key material.
3. Named custody holders or providers, backup count and locations, public
   attestations and a restore rehearsal for each allocation.
4. Public-key-only `svc-wallet allocation-preflight` exit 0, four distinct
   canonical addresses, the exact 10,000,000,000 SVC sum and independent
   recomputation of every address.
5. Mainnet network ID, post-GO genesis time, exact genesis file and published
   SHA-256.
6. The full D7/D8 founder decision and written authorization for the production
   ceremony.

## Source and signature status

The decision was received as a founder instruction in the OpenHands session on
2026-12-13. No cryptographic signature was supplied with the instruction. This
record is documentation evidence for the policy dimension only. It is not a
signed activation authorization and does not satisfy F5.

## Recorded in

- `docs/DECISION-REGISTER.md`
- `docs/MAINNET-BLOCKER-REGISTER.md`
- `docs/MAINNET-BLOCKER-ACTION-PACKAGES.md`
- `docs/MAINNET-ALLOCATION-CUSTODY.md`
- `docs/WALLET.md`

## Non-claims

F1 remains **BLOCKED**. No production key, seed, address, keystore, genesis,
signature, release, deployment, endpoint or network start was created. No
consensus parameter or address encoding was changed. No external audit or
independent verification is claimed.
