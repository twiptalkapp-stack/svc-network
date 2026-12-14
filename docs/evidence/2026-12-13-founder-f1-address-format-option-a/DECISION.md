# Founder decision record: F1 decision 3 - address format (Option A)

Decision ID: `F1-D3-2026-12-13`
Date: 2026-12-13
Status: **APPROVED - policy only**
Applies to: F1 / D7 / D8
Evidence class: `FOUNDER-AUTH` for the decision; `REPO` for the review and checks
recorded here; no `REAL-WORLD` evidence exists.

## Decision

The founder approves **Option A** for the F1 wallet address format:

- Retain the existing canonical account-address format unchanged:
  `svc` + lowercase hex of the first 20 bytes of `SHA-256(ed25519_public_key)`.
- The format keeps no checksum and no per-network prefix; do not add a
  checksum, a network prefix, a mnemonic standard or any other encoding change.
- Mitigate the retained residual risk with off-chain safeguards, not with a
  protocol change.

Approved off-chain safeguards. These are requirements for the wallet, custody
procedure and release user interface before production use:

1. **Checksum-like visual fingerprint.** Show a locally computed display
   fingerprint next to the full address so a human can compare it out of band.
   It is a display aid only and is never parsed as part of the address.
2. **Full-address confirmation.** Show the complete 43-character destination
   address and require explicit confirmation before signing or sending.
3. **Clear active-network banner.** Display the active network and chain ID next
   to the address, because the address itself does not encode the network.
4. **Independently verified allocation addresses.** Derive each allocation
   address from the founder-approved public key, compare the full address
   independently (two-person verification), and bind it to the genesis allowlist
   so the manifest and genesis agree byte-for-byte.

## Rationale

- Derivation is deterministic and consistent across the wallet, key and ledger
  implementations, and is regression-tested.
- The 160-bit truncated digest is collision resistant for this use; the real
  risk is a wrong-but-shape-valid address caused by a typo, copy/paste error,
  compromised display or cross-network confusion.
- Adding a checksum, a per-network prefix or a different encoding would change
  the consensus address format, break every existing address and genesis, and
  require a migration. That cost is not justified for a user-interface risk that
  off-chain controls address directly.
- The engineering analysis is
  `docs/evidence/2026-12-13-address-format-protocol-review/REVIEW.md`.

## Scope and explicit non-approvals

This decision is policy only. It does **not** approve or change:

- the protocol or address encoding, a checksum, a per-network prefix, a
  mnemonic standard, consensus, ledger, genesis validation or any on-chain
  behavior;
- any production private key, seed phrase or passphrase;
- any production allocation address, wallet, keystore or public key;
- named custodians, a custody provider, backups or attestations;
- technical and security validation of the 2-of-3 treasury arrangement;
- the Mainnet network ID, genesis time, genesis file or genesis SHA-256;
- any production genesis, signature, release bundle, deployment, endpoint or
  public testnet operation;
- any fund movement, protocol activation or Mainnet GO;
- closure of F1 or any other blocker.

The residual risk is accepted, not eliminated: validation stays shape-only and a
mistyped address can still be shape-valid. Mitigation is entirely off-chain.

## Gate effect

The F1 acceptance criterion "the address-format protocol review is recorded" is
satisfied by the engineering review plus this decision. F1 remains **BLOCKED**
for the actual allocation public keys and addresses, named custodians, the
technical and security validation of the 2-of-3 treasury arrangement, the
network ID, the genesis time and the genesis file/hash.

Status counts are unchanged: non-software `0 CLOSED`, `6 PREPARED`,
`7 BLOCKED`; software `25 / 25 VERIFIED`. No composite percentage is claimed.

## Verification performed

| Check | Class | Result |
|---|---|---|
| `python3 scripts/security/address_format_check.py` | REPO | PASS |
| `go test ./internal/wallet/...` cross-implementation agreement tests | REPO | PASS in PR CI |
| `bash scripts/check-repo-safety.sh` | REPO | PASS |
| `python3 scripts/check-evidence.py` | REPO | PASS |
| Founder decision statement below | FOUNDER-AUTH | Recorded 2026-12-13 |
| Physical hardware, external audit, deployment, operator drills | REAL-WORLD | None; not claimed |

## Founder instruction recorded

> Founder decision: I approve Option A for F1 wallet address format. Retain the
> existing `svc` + lowercase hex(SHA-256(ed25519 public key)[:20]) address
> format. Record this as a founder policy decision only in the appropriate
> decision register and PR #65/readiness documentation, including the rationale
> and the approved off-chain safeguards: checksum-like visual fingerprint,
> full-address confirmation, clear active-network banner, and independently
> verified allocation addresses. Do NOT change protocol/address encoding,
> consensus, network prefix, or on-chain behavior. Do NOT generate production
> keys or genesis, sign, deploy, activate any network, move funds, or declare
> Mainnet GO. Preserve all existing gates and outstanding real-world
> prerequisites.

## Next action

Implement and test the four approved safeguards in the wallet and custody
tooling, then record the remaining F1 values (actual public keys and addresses,
named custodians, 2-of-3 validation, network ID, genesis time and hash) in
`docs/DECISION-REGISTER.md` and the Mainnet manifest.
