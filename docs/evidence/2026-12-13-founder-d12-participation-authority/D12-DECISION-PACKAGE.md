# D12 founder decision package: participation reward release authority

Status: **PROPOSED — NOT APPROVED. ZERO RELEASE IS THE DEFAULT.**

This package asks the founder to decide the **authority model** for releasing
validator and participation rewards from the fixed 6,500,000,000 SVC
participation allocation. It does not approve a release schedule, rate,
per-epoch amount, start time, named custodian, threshold or release authority.

## Decision requested

Approve, in a separate explicit founder decision:

1. the authority model for participation reward releases;
2. the numeric release schedule and limits; and
3. the activation and emergency-control rules.

Until that separate decision is recorded, the protocol must remain in
**zero-release mode**: the participation allocation stays fully locked, no
release authority is active, and no participation funds enter the reward pool.

## Context and constraints

- Maximum supply is fixed at 10,000,000,000 SVC. No inflationary minting above
  the cap is permitted.
- Validator and participation rewards must come only from the existing
  6,500,000,000 SVC participation allocation. Releases move reserved allocation
  into circulation; they do not create new coins.
- The participation allocation is protocol-controlled, not
  administrator-controlled.
- Governance is disabled at launch and cannot be presumed available.
- Treasury 500M allocation custody is a separate 2-of-3 custody policy. It must
  not be conflated with authority over participation rewards.
- Treasury-funded validator bond principal remains treasury-owned and is not a
  reward.
- Current code has participation locked with no release transaction. The
  current `RewardPool` is a general pool funded by `TxFundRewards` from any
  liquid account. There is no mint function. Existing general reward-pool funds
  must not be silently reclassified as participation rewards.
- The dual-funding validator design remains review-only and is not implemented
  by this package.

## Options considered

| Option | Description | Security | Flexibility | Works with governance disabled? |
|---|---|---|---|---|
| **A. Deterministic protocol-enforced schedule with bounded epochs** | A fixed schedule in protocol state releases a bounded amount at each epoch. No discretionary per-release signer. | Strong: no release key to compromise; deterministic; rate-limited by code; easy audit. Risk is a bad schedule or upgrade. | Low; changes require a protocol upgrade. | **Yes** |
| **B. Threshold-authorized release instructions** | A threshold authority signs releases. The protocol enforces caps, expiry, fixed destination and replay protection. | Medium: no single key, but signer collusion/compromise, ceremony and operational burden remain. | Medium; can respond within caps. | **Yes**, if protocol-native threshold or an audited off-chain signer is approved. |
| **C. Future governance authorization only after separate explicit activation** | Governance controls releases after a separate activation decision. | Potentially strong legitimacy, but governance is unavailable and capture-resistant design is unproven. | High, but slow and complex. | **No** at launch. |

### Option A — deterministic protocol-enforced schedule

- Protocol state holds a schedule hash and bounded parameters: start epoch,
  epoch length, per-epoch cap, total cap and end condition. No values are
  approved here.
- At each epoch, the protocol releases at most the scheduled amount into the
  participation reward pool. No per-release signature is required.
- The schedule is set at genesis or by a protocol upgrade that binds the exact
  schedule hash. Amendment requires the same upgrade path.
- A pause-only authority may stop releases; it cannot release, redirect,
  amend amounts or unpause without a timelock/upgrade.
- Pros: protocol-controlled, deterministic, no release signer, no replay risk,
  simple audit, works with governance disabled.
- Cons: inflexible; a bad schedule needs a pause/upgrade; no discretionary
  response beyond pause.

### Option B — threshold-authorized release instructions

- A threshold authority signs each release. The protocol verifies the threshold
  on-chain, or an audited off-chain threshold signer produces one signature.
- The release is bounded by per-epoch and cumulative caps, expiry, chain/domain
  binding and a fixed destination (the participation reward pool). It cannot
  redirect funds.
- A separate pause authority can stop releases; it cannot redirect.
- Pros: bounded flexibility; can respond to operational conditions; explicit
  accountability.
- Cons: signer compromise/collusion; key ceremony; replay/domain binding;
  operational burden; a single-key off-chain signer does not enforce the
  threshold on-chain.

### Option C — future governance authorization

- Governance is disabled at launch and text-only today. It cannot spend
  treasury or participation funds.
- Using governance requires a separate D10/D12 activation, parameter approval,
  approval-registry binding, timelock and execution authority. It is not a
  launch-time solution.
- Defer. Do not assume governance is available.

## Recommendation: staged, zero-release-first

### Stage 0 — launch/default: zero release

- Participation remains fully locked.
- No release authority is active.
- No participation funds enter the reward pool.
- Legacy general `RewardPool` remains separate and is not treated as
  participation funds.
- This is the only approved state until a separate founder decision records the
  authority and numeric schedule.

### Stage 1 — deterministic protocol schedule (Option A)

If the founder approves a numeric schedule, use Option A first:

- Schedule values are fixed in protocol state and bound by a schedule hash.
- Releases occur only at bounded epochs, never above the per-epoch cap or the
  6.5B total.
- The destination is hardcoded to the participation reward pool.
- A pause-only authority can stop releases; it cannot release, redirect or
  amend.
- Amendment requires a protocol upgrade with a timelock and a new approved
  schedule hash.

### Stage 2 — bounded threshold releases (Option B), only if needed

Add Option B only if operational flexibility is necessary:

- Protocol-native threshold verification is preferred. An off-chain threshold
  signer is acceptable only if explicitly approved and independently audited;
  it is operational, not on-chain threshold enforcement.
- Per-epoch and cumulative caps, expiry, chain/domain binding and a fixed
  destination are mandatory.
- The release authority is separate from treasury custody and from the pause
  authority.
- A pause authority can stop releases but cannot redirect.

### Stage 3 — governance (Option C), only after explicit activation

- Defer until governance is separately activated and its execution authority is
  approved.
- Do not make launch-time rewards depend on governance.

**Recommendation:** Stage 0 now; Stage 1 (Option A) as the primary release model;
Stage 2 (Option B) only as a bounded fallback; Stage 3 (Option C) deferred.
Option A best matches “protocol-controlled, not administrator-controlled” and
works while governance is disabled.

## Authority, amendment and pause

| Action | Option A | Option B |
|---|---|---|
| Set schedule | Genesis or protocol upgrade binding the exact schedule hash | Same; release caps/rate limits are protocol parameters |
| Amend schedule | Protocol upgrade with timelock and new approved hash | Same |
| Release | Protocol epoch hook; no signer | Threshold authority within caps |
| Pause | Pause-only authority or protocol upgrade | Pause-only authority or protocol upgrade |
| Unpause | Timelock plus same authority or upgrade | Timelock plus same authority or upgrade |
| Redirect funds | Impossible; destination fixed to participation reward pool | Impossible; destination fixed to participation reward pool |
| Change numeric values | Upgrade only | Upgrade only; release authority cannot change caps |

No named custodian, threshold or authority is approved by this package.

## Replay and domain binding

For Option B or a pause transaction:

- New domain, e.g. `SVC-PARTICIPATION-RELEASE/1` and
  `SVC-PARTICIPATION-PAUSE/1` (names illustrative).
- Bind `chain_id`, transaction type, schedule hash, epoch index, amount,
  destination (fixed), nonce, expiry and authority ID.
- Reject replay across chains, epochs and transactions.
- One release per epoch; idempotent epoch handling.
- Threshold signatures must cover the exact canonical bytes; changing amount,
  epoch or destination invalidates the authorization.

For Option A, the epoch index and `LastReleasedEpoch` prevent double release;
no per-release signature exists.

## Audit events

Emit, at minimum:

- `participation_schedule_initialized` / `participation_schedule_amended`
  with schedule hash.
- `participation_released` with epoch, amount, remaining reserved, pool balance
  and authority/schedule ID.
- `participation_distributed` with amount and remaining pool.
- `participation_paused` / `participation_unpaused`.
- `participation_release_rejected` for over-cap, replay, expired or redirected
  attempts.

Events must not contain secrets or private key material.

## Emergency pause and recovery

- Pause stops releases only. It cannot release, redirect, amend amounts or move
  treasury funds.
- Recovery from a bad schedule or compromised authority: pause, rotate authority
  or upgrade the schedule, then unpause after a timelock.
- If invariants fail, the node must fail closed and stop committing state rather
  than releasing inconsistently.
- No emergency path may redirect participation principal to treasury, an
  operator or an arbitrary address.

## Signer and custodian separation

- Participation release authority keys must be distinct from treasury 500M
  custody keys. No shared key, signer, HSM or threshold.
- Treasury 2-of-3 custody cannot release participation rewards.
- Participation release authority cannot move treasury principal or treasury
  bonds.
- If Option A, there is no release signer; the pause authority is still
  separate from treasury custody.
- Named custodians and thresholds remain unapproved.

## Rate limits and inability to redirect

- Per-epoch cap, cumulative cap of 6,500,000,000 SVC, minimum interval and end
  condition.
- No release above the remaining reserve.
- Destination is hardcoded to the participation reward pool; release
  instructions have no arbitrary destination field.
- Distribution follows staking rules only: operator commission, self-bond
  owner share, delegator share.
- No release to treasury, an operator, a founder or an arbitrary address.

## Accounting invariants

1. `ParticipationReserved + ParticipationReleased == 6,500,000,000 SVC`.
2. `ParticipationReleased == ParticipationRewardPool + ParticipationDistributed`
   when the participation pool is the only source.
3. `ParticipationReleased <= ParticipationTotal`.
4. `ParticipationDistributed <= ParticipationReleased`.
5. `ParticipationRewardPool >= 0`; no negative values.
6. No over-release, over-distribution, double counting or replay.
7. `liquid + vesting_unclaimed + participation_reserved +
   participation_reward_pool + bonded + unbonding + burned == 10,000,000,000 SVC`.
8. `total_supply = MaxSupply - Burned`.
9. Fees remain separate from participation rewards; fees do not change
   `MaxSupply` or participation reserve.
10. Treasury bonds and treasury-funded validator principal are separate from
    participation rewards and from `ParticipationRewardPool`.
11. Existing general `RewardPool` is preserved as legacy, separate accounting.
    It is not silently reclassified as participation funds.
12. No minting or inflation path exists.

## Legacy general RewardPool handling

- Current `RewardPool` can be funded by `TxFundRewards` from any liquid account.
  It must not be treated as participation funds.
- Add a separate participation reward pool, or explicitly mark the existing
  pool as legacy/general and prevent it from paying participation rewards.
- Migration must fail closed if a non-zero general `RewardPool` exists and no
  explicit legacy classification is approved. Do not set
  `ParticipationReleased` from the existing pool balance.
- Returning or burning a legacy pool requires a separate approved action.

## Unresolved founder decisions

No values are approved. The founder must separately decide:

- Option A, B or C; recommended A first, B bounded fallback, C deferred.
- Release schedule: start, epoch length, per-epoch cap, total cap, end
  condition and any curve.
- Release authority: none (Option A), threshold signers/threshold (Option B), or
  governance (Option C).
- Pause authority, unpause timelock and emergency recovery.
- Signer/custodian identities and separation from treasury custody.
- Legacy `RewardPool` treatment.
- Whether any release is activated at launch; recommended zero release.
- Numeric validator commission and reward routing values.

## Non-claims

This is a proposal, not an approval. No release schedule, rate, amount, start
time, custodian, threshold, authority or activation is approved. No protocol
code, schema, consensus parameter, genesis, key, signature, release bundle,
deployment, public endpoint or launch was changed. This is an internal review,
not an external audit.
