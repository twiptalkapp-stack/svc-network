# Founder F1 decision 2 evidence (2026-12-13)

Status: policy decision record only. Mainnet remains **NO-GO**. F1 remains
**BLOCKED**.

This bundle records founder approval of F1 decision 2: four separate allocation
wallets and custody authorities. Treasury 500M uses three independent custodians
with at least two approvals for transactions. Founder 2.5B retains founder
control subject to protocol-enforced 48-month vesting. Other founders 500M use a
separate allocation wallet with documented distribution authorization.
Participation 6.5B is protocol-controlled distribution, not
administrator-controlled.

The 2-of-3 treasury custody and the role assignments are **intended policy
pending technical and security validation**. This is policy only. It does not
approve named custodians, a provider, a signer implementation, actual addresses,
a production ceremony or production use. F1 remains blocked until the
address-format protocol risk and the remaining technical requirements are
reviewed.

## Files

- `DECISION.md` - exact decision, scope and explicit non-approvals.
- `policy-scope-audit.txt` - decision ID, custody policy phrases, approved
  allocation constants, F1 status, address-format risk and the
  blocker-register check output.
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

- `docs/DECISION-REGISTER.md` records F1 decision 2 under D8 and repeats the
  unresolved address-format risk and non-approvals.
- `docs/MAINNET-BLOCKER-REGISTER.md` records F1 decision 2 in the F1 evidence
  column and keeps F1 `BLOCKED`.
- `docs/MAINNET-BLOCKER-ACTION-PACKAGES.md` records F1 decision 2, the
  remaining F1 work and the 2-of-3 validation requirement.
- `docs/MAINNET-ALLOCATION-CUSTODY.md` records the approved custody authorities
  and the intended 2-of-3 treasury arrangement.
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

No blocker is closed. No actual allocation address, public key, named custodian,
provider, backup, attestation or ceremony is approved. No production key,
genesis, signature, release, deployment, endpoint or launch is created or
approved. No consensus parameter or address encoding was changed. No external
audit or independent verification is claimed. The 2-of-3 treasury arrangement
has not been technically or security validated.
