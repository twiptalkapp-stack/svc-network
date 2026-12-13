# Founder seven-blocker policy approval evidence (2026-12-13)

Status: policy decision record only. Mainnet remains **NO-GO**. All seven
blocked items (`F1`, `F2`, `F3`, `F5`, `F6`, `E2`, `O1`) remain **BLOCKED** on
their remaining founder decisions, physical infrastructure, external assurance
or production authorization.

This bundle records the founder approval of the working policy for the seven
blocked non-software Mainnet hard blockers. It does not record approval of any
numeric parameter, custody address or arrangement, genesis time, signing
threshold, activation time, production key, genesis, signature, deployment or
launch.

## Files

- `DECISION.md` - exact policy decision, scope and explicit non-approvals.
- `policy-scope-audit.txt` - policy references, explicit non-approvals,
  approved allocation constants, chain ID, fail-closed network flags, ruleset
  state and the register-check output.
- `seven-blocker-status.txt` - the seven-row status used in the action packages.
- `register-check.txt` - output of `scripts/mainnet/check_blocker_register.py`.
- `repo-safety.txt` - output of `scripts/check-repo-safety.sh`.
- `base-ci-runs.txt` - five `workflow_dispatch` runs and 19 jobs on the PR #61
  base commit `9640e00`, all successful.
- `base-commit.txt` - the base commit and subject this branch is stacked on.
- `evidence-checksums.txt` - output of `scripts/check-evidence.py`. This file is
  generated output and is not listed in `SHA256SUMS`.
- `SHA256SUMS` - checksums for the other local files in this bundle.

The exact-head workflow runs for this branch are recorded in PR #62. They are
not duplicated here because adding a file would change the head they validate.

## What changed

- `docs/DECISION-REGISTER.md` records the policy approval against D2-D5, D7,
  D8, D9, D10 and D12, and repeats the explicit non-approvals.
- `docs/MAINNET-BLOCKER-REGISTER.md` records the policy approval in the
  evidence column of F1, F2, F3, F5, F6, E2 and O1. Their status stays
  `BLOCKED`.
- `docs/MAINNET-BLOCKER-ACTION-PACKAGES.md` gains a seven-row execution
  summary and records the policy approval and remaining founder decisions in
  each of the seven packages.
- `scripts/mainnet/check_blocker_register.py` checks that the policy decision
  record and the seven-row summary stay present and aligned.

## Validation

```text
python3 scripts/mainnet/check_blocker_register.py
bash scripts/check-repo-safety.sh
python3 scripts/check-evidence.py
git diff --check
```

The exact commands and results are recorded in this bundle.

## Non-claims

No blocker is closed. No numeric staking, commission, slashing or unbonding
value is approved. No allocation address, custody holder or custody arrangement
is approved. No genesis time, signing threshold, activation time, production
key, genesis, signature, release, deployment, public testnet operation or launch
is approved. No external audit or independent verification is claimed.
