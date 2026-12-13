# D12 Option A policy evidence (2026-12-13)

Status: **POLICY RECORDED — OPTION A ONLY. ZERO RELEASE REMAINS DEFAULT.**
Mainnet remains **NO-GO**.

This bundle records the founder’s D12 policy decision selecting **Option A —
deterministic protocol-enforced participation reward release schedule**.
It does not approve numeric release values, a pause authority, custodians or an
activation date.

## Files

| File | Purpose |
|---|---|
| `DECISION.md` | Founder policy decision record with exact scope and non-approvals. |
| `TECHNICAL-REVIEW.md` | Read-only Option A review: current gaps, state fields, epoch hook, schedule hash, pause, replay, invariants, tests and migration. |
| `SHA256SUMS` | Checksums for this bundle. |

The earlier proposal package remains at
`docs/evidence/2026-12-13-founder-d12-participation-authority/` and is not
duplicated here.

## What changed

- Added this policy-only evidence bundle.
- Updated `docs/DECISION-REGISTER.md` D12 to record Option A as the approved
  authority model, while keeping numeric schedule, pause authority, custodians
  and activation open.
- Updated `docs/STATUS.md` open-decision item 8 (D10/D12) to distinguish the
  approved Option A model from the still-open numeric/activation decisions.
- Updated `docs/MAINNET-BLOCKER-REGISTER.md` F3 evidence; F3 remains BLOCKED.

No protocol implementation, schema, consensus parameter, genesis, production
key, address, signature, release bundle, deployment, public endpoint or launch
was changed. PR #63 remains open and draft. The ruleset remains disabled; it was
not modified. No merge was performed.

## What is not approved

- Any release amount, rate, per-epoch limit, start time, duration, end
  condition or schedule curve.
- Any pause/unpause authority identity, threshold, signer set or custodian.
- Any activation date or activation authorization.
- Any implementation, schema, consensus parameter, genesis, key, address,
  signature, release bundle, deployment, public endpoint or launch.
- Any change to the 10B cap, allocation totals, treasury custody or treasury
  bond ownership.
- Any treatment of a legacy general `RewardPool` balance.

## Validation

Read-only checks run:

```text
git diff --check
python3 scripts/check-evidence.py
bash scripts/check-repo-safety.sh
python3 scripts/mainnet/check_blocker_register.py
sha256sum -c SHA256SUMS
```

Go tests were **not run**; Go was unavailable in the environment.

## Non-claims

No production genesis, production key, signature, deployment, governance
activation, public endpoint or network launch. No external audit. This is an
internal review and policy record, not an approval of numeric values or a
Mainnet GO.
