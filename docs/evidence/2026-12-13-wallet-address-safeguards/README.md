# Wallet address safeguards (F1 decision 3) - 2026-12-13

Engineering evidence for the tooling parts of founder decision
`F1-D3-2026-12-13` (`docs/evidence/2026-12-13-founder-f1-address-format-option-a/DECISION.md`).
The decision retains the address format and requires four off-chain safeguards.

## What changed

| File | Change |
|---|---|
| `node/internal/wallet/fingerprint.go` | New `Fingerprint(address)` helper. It validates the address shape and returns the first 4 bytes of `SHA-256("svc-address-fingerprint-v1\|" + address)` as `xxxx-xxxx`. The domain string keeps it separate from every other hash in the protocol. |
| `node/internal/wallet/fingerprint_test.go` | Determinism, display shape, rejection of non-canonical addresses and distinctness across three RFC 8032 test-vector addresses. |
| `node/cmd/svc-wallet/main.go` | `derive`, `validate-address` and `allocation-preflight` print `fingerprint`; `validate-address` gains `--expect ADDR`; `allocation-preflight` gains `--expect-{treasury,founder,founders,participation}-address`; all address outputs print `network_banner`, including `address` and `verify` for keystore-bound networks. |
| `node/cmd/svc-wallet/main_test.go` | Tests for the fingerprint fields, the fail-closed `--expect` comparison (match, mismatch, non-canonical expected value), the allocation fingerprints, the fail-closed allocation expectation and the banner text. |
| `docs/WALLET.md` | Documents the four safeguards, the flags and the non-checksum nature of the fingerprint. |

## Safeguard mapping

1. Display-only fingerprint: `fingerprint` in `derive`, `validate-address`,
   `allocation-preflight`.
2. Full-address confirmation: `validate-address --expect`,
   `allocation-preflight --expect-<id>-address`, both fail closed.
3. Active-network banner: `network_banner` in `derive`, `validate-address`,
   `allocation-preflight`, `address`, `verify`.
4. Independently verified allocation addresses: full address plus fingerprint
   per allocation, plus the `--expect-<id>-address` comparison for recorded
   values.

## Verification

- `node/internal/wallet` and `node/cmd/svc-wallet` test suites pass
  (see `wallet-address-safeguards-check.txt`).
- Full `go test ./...` in `node/` passes locally with Go 1.27.5 (CI uses the
  pinned toolchain).
- The CLI transcript in `wallet-address-safeguards-check.txt` shows a matching
  `--expect` confirmation and a failing mismatch that exits non-zero.

## Non-claims

- The address format, validation, consensus, genesis, supply and vesting are
  unchanged. No checksum, prefix or encoding was added.
- The addresses in the transcript are derived from the RFC 8032 test-vector
  public keys in the existing tests. They are not production allocation
  addresses and approve nothing.
- No keystore, private key, seed, genesis, signature, deployment, activation or
  network authorization is created.
- F1 remains BLOCKED for the actual allocation keys/addresses, custodians, the
  2-of-3 technical/security validation, the network ID and the genesis. The
  human two-person comparison is a process control and is not evidenced here.
