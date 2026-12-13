# D12 upgrade-timelock and legacy RewardPool review (2026-12-13)

Status: **DESIGN/REVIEW ONLY. NO IMPLEMENTATION AUTHORIZED.**
Mainnet remains **NO-GO**.

This bundle resolves the upgrade-timelock architecture for the founder-approved
Option A policy and defines a fail-closed strategy for a pre-existing general
`RewardPool`. It preserves zero release by default and does not approve numeric
schedule values, release amounts/rates, authority identities, thresholds,
custodians or activation.

## Files

| File | Purpose |
|---|---|
| `D12-UPGRADE-TIMELOCK-REVIEW.md` | Alternatives, recommended narrow on-chain schedule plan, authority boundaries, replay/domain binding, delay/cancel/pause, rollback and threat model. |
| `LEGACY-REWARDPOOL-MIGRATION.md` | Freeze/isolate strategy, fail-closed classification, migration algorithm and tests. |
| `TEST-MATRIX.md` | Acceptance and failure-mode tests, plus sequencing with the dual-funding schema migration. |
| `SHA256SUMS` | Checksums for this bundle. |

## Recommendation

**Adopt U2: a narrow, staking-scoped `ParticipationSchedulePlan` plus an
off-chain signed binary release.**

- On-chain enforcement of the pending schedule hash, timelock, cancellation and
  activation height.
- No general upgrade module; no governance activation; no discretionary release
  key.
- Schedule authority, pause authority and treasury custody are separate.
- Zero release remains default; activation requires a separate founder
  decision.
- U1 (operational-only timelock) is the smaller fallback but is not
  protocol-enforced and must be recorded as an explicit exception.
- U3/U4 (general upgrade module or governance software-upgrade) are rejected for
  D12. U5 (admin setter) is forbidden.

For a legacy `RewardPool`:

- Freeze and isolate it as `LegacyRewardPool`; start
  `ParticipationRewardPool` at zero.
- Require explicit classification for a non-zero legacy balance.
- Fail closed if migration cannot safely classify the balance.
- Never reclassify legacy funds as participation rewards.
- Returning or burning the legacy pool requires a separate approved action.

## What changed

- Added this evidence bundle.
- Updated `docs/DECISION-REGISTER.md` D12 with the upgrade-timelock review and
  legacy pool strategy; authority/threshold values remain open.
- Updated `docs/STATUS.md` open-decision item 8 (D10/D12) to include the
  schedule-upgrade authority and legacy pool classification.
- Updated `docs/MAINNET-BLOCKER-REGISTER.md` F3 evidence; F3 remains BLOCKED.

No protocol implementation, schema, consensus parameter, genesis, production
key, address, signature, release bundle, deployment, public endpoint or launch
was changed. PR #63 remains open and draft. The ruleset remains disabled; it was
not modified. No merge was performed.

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
internal design review, not an approval of numeric values or a Mainnet GO.
