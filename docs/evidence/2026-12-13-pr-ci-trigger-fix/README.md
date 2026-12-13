# PR CI trigger fix evidence (2026-12-13)

Status: workflow-trigger change only. Mainnet remains **NO-GO**. No ruleset,
required check, branch protection, merge, deployment or network change was made.

## Problem

The PR workflows only matched `pull_request` events whose **base branch** was
`main`:

- `.github/workflows/devnet.yml`
- `.github/workflows/ops-alerts.yml`
- `.github/workflows/simulation.yml`
- `.github/workflows/launch-simulation.yml`

A stacked PR whose base is a feature or docs branch therefore receives no
automatic PR check-runs. This is why the current stacked PRs #61 and #62 and the
docs branch used `workflow_dispatch`. PR #60 targets `main`, so it did receive
automatic `pull_request` runs.

## Change

The four workflows now also run on `pull_request` targeting `integration/**`
and `readiness/**` in addition to `main`:

```yaml
  pull_request:
    branches:
      - main
      - integration/**
      - readiness/**
```

`build-windows-validator` is intentionally unchanged. It still has no
`pull_request` trigger, so its jobs are not required contexts on a PR.

This change broadens where CI runs. It does **not** add, remove, rename or
weaken a required status check. The required-check list in
`docs/GITHUB-BRANCH-PROTECTION.md` remains scoped to `main`.

## Remaining limitation

A PR whose base is another feature branch still does not match these filters.
Use `workflow_dispatch` on the exact head, or retarget to the documented
integration branch with the owner's approval. Existing stacked PRs are not
retargeted by this change.

## Validation

- All five workflow files parse as YAML with PyYAML.
- `bash scripts/check-repo-safety.sh` passes.
- `python3 scripts/mainnet/check_blocker_register.py` passes.
- `python3 scripts/check-evidence.py` passes.
- `git diff --check` passes.

Exact workflow runs for the branch head are recorded in the draft PR. No
required check was changed, so no branch-protection state was modified.

## Workflow runs (head `33a304f`)

All five `workflow_dispatch` runs completed successfully:

- devnet: https://github.com/twiptalkapp-stack/svc-network/actions/runs/49078301375
- simulation: https://github.com/twiptalkapp-stack/svc-network/actions/runs/49078303683
- launch-simulation: https://github.com/twiptalkapp-stack/svc-network/actions/runs/49078305733
- ops-alerts: https://github.com/twiptalkapp-stack/svc-network/actions/runs/49078308058
- build-windows-validator: https://github.com/twiptalkapp-stack/svc-network/actions/runs/49078310293

The push-triggered devnet and ops-alerts runs were initially cancelled by the
`workflow_dispatch` concurrency group. Both were rerun and passed:
`49078282469` (devnet) and `49078282521` (ops-alerts). PR #63 shows 14/14
check-runs passing.

## Non-claims

This is not an external audit. It does not enable, modify, delete, bypass or
weaken ruleset `29397647` or any other repository setting. It does not merge a
PR, deploy software, create a production key/genesis/signature, expose an
endpoint or launch a network.
