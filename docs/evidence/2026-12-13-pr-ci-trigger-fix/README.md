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

A stacked PR whose base is a feature, docs or integration branch therefore
receives no automatic PR check-runs. This is why the current stacked PRs (#60,
#61 and the docs branch) did not trigger the PR workflows. The workflows were
available through `workflow_dispatch`, which is what prior heads used.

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

## Non-claims

This is not an external audit. It does not enable, modify, delete, bypass or
weaken ruleset `29397647` or any other repository setting. It does not merge a
PR, deploy software, create a production key/genesis/signature, expose an
endpoint or launch a network.
