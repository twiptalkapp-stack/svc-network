# D12 participation reward authority evidence (2026-12-13)

Status: **PROPOSED — NOT APPROVED. ZERO RELEASE IS THE DEFAULT.**
Mainnet remains **NO-GO**.

This bundle prepares the founder decision package for authority to release
validator and participation rewards from the fixed 6,500,000,000 SVC
participation allocation. It does not approve a release schedule, rate,
per-epoch amount, start time, named custodian, threshold or release authority.

## Files

| File | Purpose |
|---|---|
| `D12-DECISION-PACKAGE.md` | Options A/B/C, recommended staged model, authority/pause rules, replay/domain binding, audit events, separation and invariants. |
| `TECHNICAL-PREREQUISITES.md` | Concrete state, transaction, signing, test and migration prerequisites. No implementation is authorized. |
| `SHA256SUMS` | Checksums for this bundle. |

## Recommendation

- **Stage 0:** zero release; participation fully locked; no release authority
  active.
- **Stage 1:** deterministic protocol-enforced schedule with bounded epochs
  (Option A), if a separate founder decision approves the numeric schedule.
- **Stage 2:** bounded threshold-authorized releases (Option B), only if
  operational flexibility is required and separately approved.
- **Stage 3:** future governance (Option C), only after separate explicit
  activation.

Option A is preferred because it is protocol-controlled, deterministic, works
while governance is disabled and does not create a discretionary release key.
Option B is a bounded fallback; Option C is not available at launch.

## What changed

- Added this evidence bundle.
- Updated `docs/DECISION-REGISTER.md` D12 with the proposal-only package and the
  zero-release recommendation.
- Updated `docs/STATUS.md` open-decision item 8 (D10/D12) to include the
  participation release authority and numeric schedule.

No protocol implementation, schema, consensus parameter, genesis, production
key, address, signature, release bundle, deployment, public endpoint or launch
was changed. No merge was performed. The existing PR/branch workflow is kept.

## What is not approved

- Any release schedule, rate, per-epoch amount, start time or end condition.
- Any release authority, named custodian, threshold, signer set or pause
  authority.
- Any activation of releases.
- Any validator commission or reward routing value.
- Any treatment of an existing legacy `RewardPool` balance.
- Any treasury 500M custody change; that remains a separate 2-of-3 policy.
- Any treasury-funded validator bond principal transfer; that remains
  treasury-owned and separate from rewards.

## Validation

Read-only checks run:

```text
git diff --check
python3 scripts/check-evidence.py
bash scripts/check-repo-safety.sh
python3 scripts/mainnet/check_blocker_register.py
```

Go tests were **not run**; Go was unavailable in the environment.

## Non-claims

No production genesis, production key, signature, deployment, governance
activation, public endpoint or network launch. No external audit. This is an
internal review and proposal, not an approval or a Mainnet GO.
