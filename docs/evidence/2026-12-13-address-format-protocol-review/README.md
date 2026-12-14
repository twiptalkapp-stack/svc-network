# F1 address-format protocol review evidence

Date: 2026-12-13
Scope: F1 step 2 protocol review of the network-independent, no-checksum SVC
account-address format.
Status: **engineering review complete; founder decision pending. F1 remains
BLOCKED.**

## Artifacts

| File | Purpose |
|---|---|
| `REVIEW.md` | Specification, findings, threat model, options, recommended off-chain controls, decision required, verification. |
| `address-format-check.txt` | Output of the independent Python specification check. |
| `SHA256SUMS` | Checksums for this directory. |

## What this does and does not do

- It documents the exact address rule and the code paths that implement it.
- It records the residual risks of a 160-bit truncated SHA-256 address with no
  checksum and no network prefix.
- It recommends retaining the format and adding off-chain controls (Option A).
- It does **not** change consensus, ledger, staking, genesis, key, supply,
  vesting, reward, treasury or validator policy.
- It does **not** approve a checksum, network prefix, encoding change,
  production address, key, genesis, signature, deployment or activation.
- It is **not** a founder decision and **not** an independent third-party audit.

## Verification

```bash
python3 scripts/security/address_format_check.py
bash scripts/check-repo-safety.sh
python3 scripts/check-evidence.py
```

The Python check independently reimplements the published rule and pins the RFC
8032 public-key vectors used by `node/internal/wallet/address_test.go`. It does
not call the Go code and does not generate keys.

## Decision recorded (2026-12-13)

The founder recorded decision `F1-D3-2026-12-13` approving Option A: retain the
format and approve the off-chain safeguards in `REVIEW.md` section 6. The exact
record is
`docs/evidence/2026-12-13-founder-f1-address-format-option-a/DECISION.md`.

## Next action

Implement and verify the four approved safeguards in the wallet and custody
tooling, then record the remaining F1 values. F1 remains BLOCKED and no
readiness percentage changes.
