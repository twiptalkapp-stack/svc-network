# Founder decision record: F1 decision 2 - allocation wallets and custody authorities

Decision ID: `F1-D2-2026-12-13`
Date: 2026-12-13
Status: **APPROVED - policy only**
Applies to: F1 / D8

## Decision

The founder approves F1 decision 2 as policy:

- Use four separate allocation wallets and custody authorities, one for each
  allocation:
  - Treasury 500,000,000 SVC: three independent custodians, with at least two
    approvals required for transactions.
  - Founder 2,500,000,000 SVC: the founder retains control, subject to
    protocol-enforced 48-month vesting.
  - Other founders 500,000,000 SVC: a separate allocation wallet with
    documented distribution authorization.
  - Participation 6,500,000,000 SVC: protocol-controlled distribution, not
    administrator-controlled.
- No single hot wallet controls the supply.
- Preserve the approved allocations exactly: 500,000,000 treasury,
  2,500,000,000 founder, 500,000,000 other founders and 6,500,000,000
  participation SVC; total 10,000,000,000 SVC.

The 2-of-3 treasury custody and the role assignments are **intended policy
pending technical and security validation**. This decision does not approve an
executed custody arrangement, a provider, a signer implementation or a
production ceremony.

## Address-format risk: unresolved

The current consensus address format is retained unchanged: `svc` plus the
lowercase hex of the first 20 bytes of `SHA-256(ed25519_public_key)`. It is
network-independent, has no per-network prefix and has no checksum. Validation
is shape-only, so a mistyped address can still be shape-valid. This risk
remains **unresolved** and requires a protocol review and recorded decision
before production use. No checksum, prefix or encoding change is approved.

## Explicit non-approvals

This decision does not approve:

- any production private key, seed phrase or passphrase;
- any production allocation address, wallet, keystore or public key;
- named custodians, a custody provider, backup locations or attestations;
- a production key ceremony or restore rehearsal;
- the Mainnet network ID, genesis time, genesis file or genesis SHA-256;
- any production genesis, signature, release bundle, deployment or endpoint;
- any change to the consensus address format, prefix, checksum or encoding;
- production use of the current address format before protocol review;
- closure of F1 or any other blocker.

## Remaining F1 work

1. Protocol review of the network-independent, no-checksum address-format risk,
   with a recorded decision before production use.
2. Technical and security validation of the 2-of-3 treasury arrangement,
   including signer implementation, role separation, recovery and audit
   evidence.
3. Founder-supplied public keys and canonical addresses for the four separate
   allocations, after the protocol review. Public keys and addresses only; no
   private key material.
4. Named custodians or providers, backup count and locations, public
   attestations and a restore rehearsal for each allocation.
5. Public-key-only `svc-wallet allocation-preflight` exit 0, four distinct
   canonical addresses, the exact 10,000,000,000 SVC sum and independent
   recomputation of every address.
6. Mainnet network ID, post-GO genesis time, exact genesis file and published
   SHA-256.
7. The full D7/D8 founder decision and written authorization for the production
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

## Non-claims

F1 remains **BLOCKED**. No production key, seed, address, wallet, keystore,
genesis, signature, release, deployment, endpoint or network start was created.
No consensus parameter or address encoding was changed. No external audit or
independent verification is claimed.
