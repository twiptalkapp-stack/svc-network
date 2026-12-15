# Founder decision record: D12 participation release authority — Option A

Decision ID: `D12-OPTION-A-POLICY-2026-12-13`
Date: 2026-12-13
Status: **APPROVED — policy only**
Applies to: `D12` participation reward release authority

## Decision

The founder selects **Option A — deterministic protocol-enforced participation
reward release schedule**.

Exact scope:

- **Authority model selected:** Option A.
- Releases, if later authorized, are **deterministic protocol epoch releases**
  under a bounded schedule. There is **no discretionary administrator release
  key**.
- Schedule changes only through a **protocol upgrade with timelock and exact
  approved schedule hash**.
- A **pause-only authority** may stop releases but cannot release, redirect,
  amend amounts or unpause outside the approved process.
- **Destination fixed** to the participation reward pool; bounded epoch and
  cumulative limits and replay/double-release protections are required.
- This choice does **NOT** approve numeric release amounts, rates, epoch limits,
  start time, duration, schedule curve, pause/unpause authority identities,
  custodians or activation date.
- **Zero release remains the default** until a separate explicit approval of the
  numeric schedule and activation.
- Preserve the fixed **10,000,000,000 SVC cap** and **no inflation**.
- Rewards come only from the existing **6,500,000,000 SVC participation
  allocation**.
- Treasury bonds and fees remain separate.
- The legacy general `RewardPool` must not be silently reclassified as
  participation funds.
- No protocol changes, schema/consensus changes, production keys/addresses,
  genesis, signatures, release bundle, merge, deployment, public endpoints or
  Mainnet GO/launch are authorized.

## What this resolves

This records the D12 **authority model** decision only:

1. Option A is the selected authority model.
2. Releases, if later authorized, are protocol epoch releases under a bounded
   schedule.
3. No discretionary administrator release key is permitted.
4. Schedule changes require a protocol upgrade with timelock and an exact
   approved schedule hash.
5. Pause is stop-only; it cannot release, redirect, amend or unpause outside the
   approved process.
6. Destination is fixed to the participation reward pool.
7. Zero release remains the default.

## What this does not approve

- Any numeric release amount, rate, per-epoch limit, start time, duration, end
  condition or schedule curve.
- Any pause/unpause authority identity, threshold, signer set or custodian.
- Any activation date or activation authorization.
- Any implementation, schema, consensus parameter, genesis, key, address,
  signature, release bundle, deployment, public endpoint or launch.
- Any change to the fixed 10B cap, allocation totals, treasury custody or
  treasury bond ownership.
- Any treatment of a pre-existing legacy `RewardPool` balance.

## Relationship to prior evidence

- Proposal and options: `docs/evidence/2026-12-13-founder-d12-participation-authority/D12-DECISION-PACKAGE.md`.
- Technical prerequisites: `docs/evidence/2026-12-13-founder-d12-participation-authority/TECHNICAL-PREREQUISITES.md`.
- Monetary policy: `docs/evidence/2026-12-13-founder-monetary-policy/DECISION.md`.
- Option A implementation review: `TECHNICAL-REVIEW.md` in this bundle.

The proposal package remains the record of the alternatives. This decision
selects Option A; it does not repeat or supersede the proposal’s technical
prerequisite list.

## Recorded in

- `docs/DECISION-REGISTER.md` D12.
- `docs/STATUS.md` open-decision item 8 (D10/D12).
- `docs/MAINNET-BLOCKER-REGISTER.md` F3 evidence.
- This evidence bundle.

## Non-claims

No release schedule, rate, amount, start time, custodian, threshold, pause
authority or activation is approved. No protocol code, schema, consensus
parameter, genesis, production key, address, signature, release bundle,
deployment, public endpoint or launch was changed. This is a policy record and
internal review, not an external audit or a Mainnet GO.
