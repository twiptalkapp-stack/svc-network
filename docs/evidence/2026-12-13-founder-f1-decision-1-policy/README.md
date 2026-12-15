# Founder F1 decision 1 evidence (2026-12-13)

Status: policy decision record only. Mainnet remains **NO-GO**. F1 remains
**BLOCKED**.

This bundle records founder approval of F1 decision 1: four separate allocation
addresses with independent custody. The approval is **policy only**. It does not
approve actual addresses, public keys, named custody holders or providers, a
production ceremony, a genesis time or production use. The
network-independent, no-checksum address-format risk remains unresolved and
requires a protocol review before production use.

## Files

- `DECISION.md` - exact decision, scope and explicit non-approvals.
- `policy-scope-audit.txt` - decision ID, approved allocation constants, F1
  status, address-format risk and the blocker-register check output.
- `register-check.txt` - output of `scripts/mainnet/check_blocker_register.py`.
- `repo-safety.txt` - output of `scripts/check-repo-safety.sh`.
- `diff-check.txt` - output of `git diff --check 5491887` (base to working
  tree), including the exit status.
- `evidence-checksums.txt` - output of `scripts/check-evidence.py`. This file is
  generated output and is not listed in `SHA256SUMS`.
- `SHA256SUMS` - checksums for the other local files in this bundle.

The exact-head workflow runs for this branch are recorded in the draft PR. They
are not duplicated here because adding a file would change the head they
validate.

## What changed

- `docs/DECISION-REGISTER.md` records F1 decision 1 under D8 and repeats the
  unresolved address-format risk and non-approvals.
- `docs/MAINNET-BLOCKER-REGISTER.md` records F1 decision 1 in the F1 evidence
  column and keeps F1 `BLOCKED`.
- `docs/MAINNET-BLOCKER-ACTION-PACKAGES.md` records F1 decision 1 and the
  remaining F1 work.
- `docs/MAINNET-ALLOCATION-CUSTODY.md` records the approved custody policy and
  the unresolved address-format risk.
- `docs/WALLET.md` records that the current format is not approved for
  production use until a protocol review.
- `scripts/mainnet/check_blocker_register.py` checks that the F1 decision records
  and the register stay aligned.

## Validation

```text
python3 scripts/mainnet/check_blocker_register.py
bash scripts/check-repo-safety.sh
python3 scripts/check-evidence.py
git diff --check 5491887
```

The exact commands and results are recorded in this bundle.

## Non-claims

No blocker is closed. No actual allocation address, public key, custody holder,
provider, backup, attestation or ceremony is approved. No network ID, genesis
time, genesis file/hash, production key, genesis, signature, release,
deployment, endpoint or launch is approved. No consensus parameter or address
encoding was changed. No external audit or independent verification is claimed.
