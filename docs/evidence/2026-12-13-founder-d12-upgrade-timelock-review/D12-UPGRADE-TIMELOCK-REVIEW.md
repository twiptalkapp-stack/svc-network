# D12 upgrade-timelock architecture review

Status: **DESIGN/REVIEW ONLY. NO IMPLEMENTATION AUTHORIZED.**
Applies to: D12 Option A — deterministic protocol-enforced participation
reward release schedule.

This review resolves the upgrade-timelock architecture needed for Option A and
defines a fail-closed strategy for a pre-existing general `RewardPool`. It does
not approve numeric schedule values, release amounts/rates, authority
identities, thresholds, custodians or activation.

## 1. Current implementation facts

### Upgrade and governance paths

- There is no general on-chain protocol-upgrade module.
- `node/internal/governance/proposal.go` defines `KindSoftwareUpgrade`, but the
  ledger accepts only text proposals:
  `node/internal/ledger/governance.go` rejects non-text payloads with
  “only text proposals are supported in this build.”
- Governance is disabled by default; `node/internal/governance/params.go`
  rejects enabled governance without explicit approved parameters.
- The governance timelock is part of the disabled governance lifecycle, not a
  general upgrade timelock.
- `node/internal/ledger/migrate.go` is a forward-only state-file migration
  path; it is not an on-chain upgrade scheduler.
- `node/internal/mainnet/manifest.go` has `Activation` and `Authorization`
  fields and `node/internal/mainnet/auth.go` verifies an off-chain manifest
  threshold. These bind a release/activation manifest, not an on-chain schedule
  change.

### Signing paths

- Domains are `SVC-TX/1`, `SVC-TX/2` for staking and `SVC-TX/3` for governance
  (`node/internal/ledger/tx.go`).
- `SigningBytes` binds type, chain ID, sender, pubkey, nonce, to, amount, fee,
  memo and staking/governance fields.
- `ConsensusRegistrationBytes` uses `SVC-CONSENSUS-REG/1` and binds chain ID,
  operator, validator pubkey, moniker, commission and amount.
- There is no expiry field in the current transaction signing bytes.
- Any new schedule/pause transaction must use a new domain and bind every
  authority-relevant field.

### Migration paths

- `SchemaVersion` is 2; `PreviousSchemaVersion` is 1
  (`node/internal/ledger/state.go`).
- `MigrateStateBytes` supports only the single previous version; it is
  forward-only, creates a backup and validates invariants.
- `RestoreStateFile` validates a backup but never overwrites live state.
- There is no multi-step migration chain (1→2→3) yet.

### Reward-pool paths

- `StakingState.RewardPool` is a general pool (`node/internal/ledger/staking.go`).
- `TxFundRewards` debits any liquid sender and adds to `RewardPool`
  (`node/internal/ledger/tx.go`).
- `DistributeRewards` distributes `RewardPool` at staking epochs
  (`node/internal/ledger/staking.go`).
- The participation allocation is `KindLocked` and has no release path.
- `State.CheckInvariants` and `State.SupplyView` count the full locked
  participation total and a single general `RewardPool`.
- `TxFundRewards` does not record contributors, so an existing pool cannot be
  returned pro rata without new accounting.

## 2. Problem statement

Option A requires:

- deterministic protocol epoch releases;
- amendments only through a timelocked protocol upgrade with an exact approved
  schedule hash;
- a pause-only authority that cannot release, redirect, amend or unpause outside
  the approved process;
- zero release by default.

Current code has no on-chain upgrade/timelock and no schedule state. The design
must therefore choose between an operational release process and a narrow
on-chain schedule-plan module.

## 3. Viable upgrade-timelock designs

| Design | Enforcement | Authority | Complexity | Assessment |
|---|---|---|---|---|
| **U1. Operational release timelock** | Schedule hash is bound in the signed release/manifest and genesis; a published delay precedes activation; the chain verifies the active hash at load/start | Release engineering plus founder approval; no on-chain amendment key | Smallest | **Minimum-change fallback.** The timelock is operational, not protocol-enforced. Must be labeled as such. |
| **U2. Narrow on-chain `ParticipationSchedulePlan` + off-chain binary release** | On-chain plan enforces a pending schedule hash, timelock, cancellation and activation height; the binary upgrade remains operational | Dedicated schedule-upgrade authority (threshold/identity unapproved) | Medium | **Recommended target** if the timelock must be enforced by protocol code. |
| **U3. General on-chain upgrade module** | Full proposal, deposit, voting, timelock, binary hash, upgrade handler | Governance or a broad upgrade authority | Large | Reject for D12; overbroad and high risk. |
| **U4. Governance software-upgrade proposal** | Use governance `KindSoftwareUpgrade` | Governance | Large, unavailable | Reject at launch; governance is disabled/text-only. |
| **U5. Administrator setter** | A key can change the schedule | Admin key | Small | **Reject.** Violates “no discretionary administrator release key” and protocol-controlled policy. |

### Recommendation

**Adopt U2: a narrow, staking-scoped `ParticipationSchedulePlan`, not a general
upgrade module.**

- It enforces the schedule hash, timelock, cancellation and activation height
  on-chain.
- It does not attempt to upgrade the binary; the binary release remains an
  operational, signed process.
- It avoids enabling governance and avoids a broad upgrade authority.
- If the founder accepts an operational-only timelock, U1 is the smaller
  fallback, but it does **not** satisfy protocol-enforced timelock and must be
  recorded as an explicit exception.

## 4. U2 design

### 4.1 State

Add, with no defaults:

- `ActiveParticipationScheduleHash string`
- `PendingParticipationScheduleHash string`
- `PendingScheduleActivationHeight uint64`
- `PendingScheduleTimelockEndHeight uint64`
- `PendingScheduleProposedAtHeight uint64`
- `PendingScheduleCanceled bool`
- `PendingScheduleExecuted bool`
- `ParticipationPaused bool`
- `ParticipationLastReleasedEpoch uint64`
- `ParticipationReleased string`
- `ParticipationDistributed string`
- `ParticipationRewardPool string`
- `ParticipationReserved` derived as `ParticipationTotal - ParticipationReleased`
- `LegacyRewardPool string`

The schedule hash binds the canonical schedule: start epoch, epoch length,
per-epoch cap, total cap, end condition and any curve. No numeric values are
approved.

### 4.2 Transactions

- `TxProposeParticipationSchedule`
  - authority-authorized;
  - sets one pending hash and activation/timelock heights;
  - rejects if a pending plan already exists, if activation is before the
    timelock, or if the hash is empty/invalid.
- `TxCancelParticipationSchedule`
  - authority-authorized;
  - allowed only before activation;
  - marks pending canceled; no release or redirect.
- `TxPauseParticipationRewards`
  - pause-only authority;
  - sets `paused = true`; cannot release, redirect or amend.
- `TxUnpauseParticipationRewards`
  - requires timelock and approved authority or a protocol upgrade;
  - no instant unpause.

Authority identities, threshold and custodian separation are **not approved**.

### 4.3 Activation

At `PendingScheduleActivationHeight`:

- if the plan is not canceled and the timelock has elapsed, set
  `ActiveParticipationScheduleHash = PendingParticipationScheduleHash`;
- mark the plan executed;
- emit an activation event;
- do not release at activation; release begins only at the next due epoch under
  the active schedule;
- if the running binary does not support the active hash, **fail closed**:
  do not commit a release under an unknown schedule.

### 4.4 Authority boundaries

- **Schedule-upgrade authority:** can propose/cancel a schedule; cannot release,
  redirect, pause or unpause.
- **Pause-only authority:** can pause; cannot propose/amend/cancel a schedule,
  release, redirect or unpause outside the approved process.
- **Treasury 500M custody:** completely separate; cannot propose schedules or
  release participation rewards.
- **Operator/validator keys:** cannot propose schedules, release, redirect or
  pause.
- No single key may hold both schedule-upgrade and treasury custody authority.
- No authority can change the fixed 10B cap or the 6.5B participation total.

### 4.5 Replay and domain binding

- New domain, e.g. `SVC-PARTICIPATION-SCHEDULE/1` (illustrative).
- Bind `chain_id`, type, current active hash, pending hash, activation height,
  timelock end, nonce, expiry and authority ID.
- Reject replay across chains, heights and transactions.
- One pending plan at a time; duplicate propose/cancel is rejected.
- Cancel is invalid at or after activation.
- Pause/unpause uses a separate domain, e.g. `SVC-PARTICIPATION-PAUSE/1`.
- No release transaction exists in Option A; epoch idempotency is enforced by
  `LastReleasedEpoch`.

### 4.6 Delay, cancellation and emergency pause

- Minimum delay: `PendingScheduleTimelockEndHeight <=
  PendingScheduleActivationHeight`; both explicit and unapproved.
- Cancellation: allowed before activation; after activation, only a new
  protocol upgrade/state migration can change the active hash.
- Emergency pause: immediate pause stops releases; it does not cancel a pending
  plan or redirect funds.
- Recovery: cancel pending plan before activation, or pause releases and
  coordinate a new signed release/state migration.
- No emergency path may redirect participation principal.

### 4.7 Rollback and upgrade compatibility

- Pre-activation: cancel or restore the previous state from a validated backup.
- Post-activation: rollback requires restoring the pre-activation state and
  running the previous binary; this is a coordinated operational rollback, not
  an automatic downgrade.
- Old binaries must reject unknown active schedule hashes and must not release.
- New binaries must support the active hash and the migration.
- State backups are validated by `RestoreStateFile`; no live overwrite.
- Migration must fail closed on an unknown pending plan unless an explicit
  migration policy is approved.

## 5. Threat model

| Threat | Mitigation |
|---|---|
| Compromised schedule authority proposes a malicious schedule | Threshold authority, timelock, public schedule hash, cancellation window, independent review |
| Compromised pause key halts releases | Pause is stop-only; unpause requires timelock; monitoring; separate authority |
| Replay of schedule/pause transaction | Chain/domain binding, nonce, expiry, one pending plan |
| Double release after restart/reorg | `LastReleasedEpoch` and persisted released amount; deterministic epoch |
| Schedule hash mismatch / unsupported binary | Fail closed; no release under unknown hash |
| Migration misclassifies legacy pool | Freeze/isolate; fail closed if unclassified |
| Over-release | Per-epoch/total/remaining caps and invariants |
| Treasury/participation authority confusion | Separate keys, authorities and accounting |
| Governance capture | Governance not used for D12 |
| Admin key abuse | No discretionary release/amend key; schedule authority cannot release |
| Rollback replay | Backup/restore procedure; no automatic downgrade; activation height persisted |

## 6. Security assumptions

- CometBFT finality prevents conflicting committed histories.
- Persisted `LastReleasedEpoch`, `ParticipationReleased` and active hash are
  authoritative across restarts.
- Schedule hash canonicalization is unambiguous.
- The schedule-upgrade authority threshold and custodian separation are
  independently approved and audited.
- The pause authority is separate from treasury custody and schedule authority.
- The binary release process is signed, reviewed and timelocked.
- No mint path exists.
- Legacy `RewardPool` is never silently reclassified.
- External audit is required before activation.

## 7. Remaining risks

- The on-chain plan module does not exist; it is a new protocol surface.
- The binary upgrade remains operational; the chain cannot force node operators
  to install a new binary.
- Authority identities/thresholds are unapproved.
- Timelock/cancellation values are unapproved.
- Migration from schema 2 to 3 and the legacy pool classification are not
  implemented.
- The current migration path supports only one previous schema version.
- Governance cannot be used as a fallback.
- No external audit.

## 8. Non-claims

No numeric schedule, release amount, rate, start time, duration, curve,
authority identity, threshold, custodian or activation is approved. No protocol
code, schema, consensus parameter, genesis, key, signature, release bundle,
deployment, public endpoint or launch was changed. This is an internal design
review, not an external audit or a Mainnet GO.
