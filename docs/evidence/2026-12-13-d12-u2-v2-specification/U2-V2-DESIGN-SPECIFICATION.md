# U2 v2 design specification: `ParticipationSchedulePlan`

Status: **DESIGN SPECIFICATION ONLY. NO IMPLEMENTATION AUTHORIZED.**
**ZERO RELEASE REMAINS THE DEFAULT. MAINNET REMAINS NO-GO.**

Applies to: D12 Option A — deterministic protocol-enforced participation
reward release schedule.

Normative terms: **MUST**, **MUST NOT**, **SHOULD** and **MAY** are used in
their usual specification sense. Values written as `PENDING(...)` are
unresolved parameters. They are not defaults and MUST NOT be implemented as
implicit constants. This specification deliberately contains no numeric
schedule, timelock, activation or authority value.

This specification retains the narrow on-chain `ParticipationSchedulePlan`
architecture. It does not add a general protocol-upgrade module, does not
enable governance for D12, does not add an administrator setter, and does not
add any discretionary release, redirect or amend key.

---

## 1. Preserved policy invariants

The following are non-negotiable and are inherited from
`docs/evidence/2026-12-13-founder-d12-option-a-policy/DECISION.md`. They are
restated here so an implementer cannot weaken them by accident.

| ID | Invariant |
|---|---|
| P1 | Zero release is the default. A fresh state releases nothing until a numeric plan and activation are separately approved. |
| P2 | Releases, if authorized, are deterministic protocol epoch releases under a bounded schedule. No transaction releases funds. |
| P3 | Amendments require a timelocked protocol upgrade and the exact approved plan hash. No runtime setter can amend the active plan. |
| P4 | The pause authority is stop-only. It cannot release, redirect, amend amounts, cancel activation, or unpause outside the approved process. |
| P5 | The destination is fixed to the participation reward pool. There is no destination field and no redirect path. |
| P6 | There is no discretionary release, redirect or amend key. |
| P7 | `MaxSupply` remains 10,000,000,000 SVC; no inflation or minting path exists. |
| P8 | Rewards come only from the existing 6,500,000,000 SVC participation allocation. |
| P9 | Treasury bonds, treasury-owned validator principal and fees remain separate from participation rewards. |
| P10 | The legacy general `RewardPool` is never reclassified as participation funds and is never distributed as participation rewards. |
| P11 | `ParticipationReserved + ParticipationReleased == ParticipationTotal` at all times. |
| P12 | The participation reward pool is the only source of participation distribution. |

---

## 2. Architecture

### 2.1 Scope

U2 adds exactly one new protocol surface: a staking-scoped
`ParticipationSchedulePlan` executor. It provides:

1. canonical on-chain plan storage, not hash-only storage;
2. an immutable approval binding for the exact plan hash;
3. an explicit authority model for propose, cancel, pause and unpause;
4. a timelocked proposal/cancel/activation state machine;
5. a deterministic, bounded epoch release executor;
6. exact participation accounting and supply conservation;
7. canonical audit events;
8. a hard-fork adoption and rollback runbook.

It does not provide a general binary upgrade mechanism. The binary release
remains a signed operational process coordinated with a hard fork. The chain
enforces the schedule, not the binary installation.

### 2.2 Current-code baseline

The specification is written against the current code at
`readiness/f1-f2-ci-2026-12-13` and assumes these facts, which were verified by
the independent review:

- `SchemaVersion = 2`, `PreviousSchemaVersion = 1` in
  `node/internal/ledger/state.go`.
- `decodeStateWithApprovals` uses `DisallowUnknownFields()`
  (`node/internal/ledger/state.go:717`). An old binary cannot load a state with
  new fields. This is a hard fork, not a rolling upgrade.
- `MigrateStateBytes` supports only the single previous schema version
  (`node/internal/ledger/migrate.go:54-55`).
- `State.checkInvariantsWithApprovals` counts `locked = a.Total` and one
  `StakingState.RewardPool` (`node/internal/ledger/staking.go:1131,1139,1142-1146`).
- `SupplyView` reports `locked = a.Total` and `reward_pool`
  (`node/internal/ledger/state.go:647,655,668`).
- `TxFundRewards` debits any liquid sender and credits
  `StakingState.RewardPool`; it records no contributor
  (`node/internal/ledger/tx.go:514,768`).
- `DistributeRewards` distributes the whole `RewardPool`
  (`node/internal/ledger/staking.go:674-748`).
- `FinalizeBlock` executes transactions before `EndBlockStaking`
  (`node/internal/app/app.go:205-224`); `Commit` persists state afterwards
  (`node/internal/app/app.go:308-317`).
- Signing domains are `SVC-TX/1`, `SVC-TX/2` and `SVC-TX/3`
  (`node/internal/ledger/tx.go:44-50`); `Tx` has no expiry field.
- Governance is disabled by default and accepts only text proposals
  (`node/internal/governance/params.go`;
  `node/internal/ledger/governance.go:550`).
- `GovernanceParamsHash` already demonstrates the canonical length-prefixed
  encoding pattern (`node/internal/ledger/governance.go:145-160`).
- `parseAmount` accepts leading zeros
  (`node/internal/ledger/amount.go:12-26`); `mustAmount` and `formatAmount`
  panic on malformed or negative values
  (`node/internal/ledger/amount.go:27-42`).

### 2.3 Design choice: generic on-chain plan, not per-schedule binary

The plan is **generic on-chain data**. The binary implements a bounded executor
for a supported plan format version and a supported curve set. It does not
compile a specific schedule into the binary.

This choice is made because:

- hash-only state cannot enforce the schedule (C1);
- a per-schedule binary makes "unsupported hash" mean "new binary required" and
  conflates a schema gap with a schedule gap (C5);
- a generic executor lets the founder approve a plan without shipping a new
  binary for every amendment, while still requiring a protocol upgrade for the
  amendment because the plan is activated through the state machine.

The binary MUST refuse to start if it cannot execute the active plan format
version or curve ID. It MUST NOT release under an unsupported plan. This is the
fail-closed rule for C1/C5.

---

## 3. Canonical plan model

### 3.1 Plan fields

The plan is stored in full on-chain. The hash is derived from the stored plan;
it is never the only representation.

| Field | Type | Rule |
|---|---|---|
| `plan_version` | uint16 | MUST be a supported plan format version. Initial format is `svc-participation-schedule-v1`. |
| `chain_id` | string | MUST equal the state `chain_id`. |
| `network_id` | string | MUST equal the state `network_id`. |
| `denom` | string | MUST equal `asvc`. |
| `allocation_id` | string | MUST equal the participation allocation ID pinned by `ValidateAllocationSet`. |
| `destination_tag` | string | MUST equal `participation_reward_pool`. This is a tag, not an address. |
| `total_cap` | canonical amount | MUST equal `ParticipationTotal` (6,500,000,000 SVC in base units). |
| `start_epoch` | uint64 | First epoch index that may release. MUST be `>= 1`. |
| `end_epoch` | uint64 | Last epoch index that may release, inclusive. MUST be `>= start_epoch` when `end_condition = epoch_index`. |
| `end_condition` | uint8 | `epoch_index` or `total_cap_reached`. |
| `epoch_length_blocks` | uint64 | MUST be `>= P_MIN_EPOCH_LENGTH_BLOCKS` and `> 0`. |
| `per_epoch_cap` | canonical amount | MUST be `> 0` and `<= total_cap`. |
| `curve_id` | uint16 | MUST be a supported curve. Initial supported curve is `constant_per_epoch`. |
| `curve_params` | canonical bytes | MUST be valid for `curve_id`. Empty for `constant_per_epoch`. |

`total_cap` is not a free parameter. It is the approved participation
allocation total. A plan with a smaller cap would strand allocation funds and is
rejected. A plan with a larger cap would over-release and is rejected.

### 3.2 Canonical serialization

The canonical encoding MUST be unambiguous and MUST NOT rely on concatenation
of variable-length strings without lengths. It reuses the pattern already used
by `GovernanceParamsHash` (`node/internal/ledger/governance.go:145-160`).

Encoding primitives:

| Primitive | Encoding |
|---|---|
| `string` | 4-byte big-endian length `n`, then `n` bytes, UTF-8, no NUL terminator. |
| `bytes` | 4-byte big-endian length `n`, then `n` bytes. |
| `uint64` | 8-byte big-endian. |
| `uint16` | 2-byte big-endian. |
| `uint8` | 1 byte. |
| `bool` | 1 byte: `0x00` false, `0x01` true. Any other value is invalid. |

Field order is fixed:

```text
"svc-participation-schedule-v1"
plan_version            uint16
chain_id                string
network_id              string
denom                   string
allocation_id           string
destination_tag         string
total_cap               canonical amount string
start_epoch             uint64
end_epoch               uint64
end_condition           uint8
epoch_length_blocks     uint64
per_epoch_cap           canonical amount string
curve_id                uint16
curve_params            bytes
```

There is no trailing data. A decoder MUST reject:

- an unknown field or an unknown field order;
- a non-canonical length prefix (for example, a shorter re-encoding);
- trailing bytes;
- an unsupported `plan_version`, `end_condition` or `curve_id`;
- a `curve_params` length that does not match the curve's canonical rule.

### 3.3 Decimal rules

Amounts are unsigned decimal integer strings in base units (`asvc`, 8 decimals).
The canonical rules are:

1. non-empty;
2. at most 40 ASCII characters;
3. only ASCII digits `0`-`9`;
4. no sign, whitespace, separators, decimal point or exponent;
5. no leading zero unless the value is exactly `"0"`;
6. the string MUST equal `big.Int.String()` after parsing.

`"01"`, `"001"`, `"+1"`, `"-1"`, `"1.0"`, `"1 "` and `""` are invalid. This is
stricter than the current `parseAmount`
(`node/internal/ledger/amount.go:12-26`), which accepts leading zeros. The plan
decoder MUST add the canonical check; it MUST NOT reuse `parseAmount` as the
canonical validator without the additional rule.

Amounts are hashed in canonical form. The implementation MUST parse, reject
non-canonical input, then format the parsed value; it MUST NOT hash the raw
transaction string.

### 3.4 Hash derivation

```text
plan_hash = lowercase_hex(SHA-256(canonical_plan_bytes))
```

The hash MUST be:

- recomputed from the stored plan on load, at propose, and at activation;
- compared with `ActivePlanHash` / `PendingPlanHash`; a mismatch is a
  fail-closed error;
- included in every proposal, activation, cancellation, expiry, pause,
  unpause, release and skip event;
- covered by the state hash (`State.Hash()`), because the full plan is part of
  the state.

Known-answer test vectors are an implementation deliverable. This specification
does not invent values.

### 3.5 Chain and network binding

`chain_id` and `network_id` are inside the hashed plan. A plan approved for a
testnet therefore has a different hash from the same economic plan on Mainnet.
The transaction domain also binds `chain_id`. The approval registry is
chain-scoped. A cross-network approval or transaction replay MUST be rejected at
three independent layers:

1. the transaction domain and `chain_id`;
2. the plan hash, which includes `chain_id` and `network_id`;
3. the approval record, which includes `chain_id` and `network_id`.

### 3.6 Plan validation

A plan MUST be validated at propose and again at activation. Validation MUST
reject, at minimum:

| Check | Rejection |
|---|---|
| `plan_version` unsupported | reject |
| `chain_id` / `network_id` mismatch | reject |
| `denom != asvc` | reject |
| `allocation_id` not the participation allocation | reject |
| `destination_tag != participation_reward_pool` | reject |
| `total_cap != ParticipationTotal` | reject |
| `epoch_length_blocks == 0` or `< P_MIN_EPOCH_LENGTH_BLOCKS` | reject |
| `start_epoch == 0` | reject |
| `end_condition == epoch_index` and `end_epoch < start_epoch` | reject |
| `per_epoch_cap == 0` or `> total_cap` | reject |
| `curve_id` unsupported | reject |
| `curve_params` invalid for `curve_id` | reject |
| `start_epoch <= epoch(activation_height)` | reject |
| `start_epoch * epoch_length_blocks <= last_released_height` | reject |
| `released > total_cap` | reject |
| any arithmetic overflow | reject |
| any non-canonical amount | reject |

The epoch function is defined in section 9.1.

---

## 4. Immutable approval binding

### 4.1 Requirement

The authority MUST NOT be able to propose an arbitrary hash. The exact hash MUST
be bound to an immutable approval that the authority cannot create, modify or
revoke at runtime. This addresses C2's "off-chain approval bypass".

### 4.2 Preferred form: on-chain approval registry

State (or genesis) contains:

```text
ApprovedParticipationSchedules: map[plan_hash]ParticipationApproval
```

```text
ParticipationApproval {
    decision_id        string
    plan_hash          string
    chain_id           string
    network_id         string
    approved_at_height uint64
    approver_set_hash  string
    scope              string   // e.g. "activation"
}
```

Rules:

1. The registry is immutable at runtime. No transaction can add, modify or
   revoke an entry.
2. Entries are added only by genesis or by a protocol upgrade/migration that
   ships a new state and a new approved decision ID.
3. `TxProposeParticipationSchedule` MUST include `decision_id` and
   `plan_hash`; both MUST match an existing entry.
4. Activation MUST re-check the entry; a missing or mismatched entry fails
   closed.
5. The approval record is chain/network scoped.
6. Revocation is a protocol upgrade, not a transaction.

### 4.3 Fallback form: signed release manifest plus genesis binding

If an on-chain registry is not feasible for the first activation, the exact
hash MUST be bound in both:

- the genesis state (a dedicated approved-plan field), and
- the signed release manifest that also binds the binary hash, genesis hash and
  activation height.

Propose MUST check the genesis-bound hash. Activation MUST re-check it. The
manifest is verified by the existing release trust path
(`node/internal/launch/trust.go`, `node/internal/mainnet/manifest.go`).

This fallback has a documented residual risk: if the schedule authority can
propose a hash that is not genesis-bound, the timelock plus the founder
veto/cancel path is the only on-chain defense. The fallback MUST NOT be
described as equivalent to the registry.

The choice of registry versus manifest/genesis binding is a founder decision
(`FD-15`). This specification requires one of them; it does not choose.

---

## 5. Authority model

### 5.1 Roles

The model has distinct roles. A key MUST hold at most one role.

| Role | May propose | May cancel pending | May pause | May unpause | May release | May redirect | May amend active | May custody treasury |
|---|---|---|---|---|---|---|---|---|
| `schedule` | yes, timelocked | yes, before activation | no | no | no | no | only by a new approved timelocked plan | no |
| `cancel` / `founder_veto` | no | yes, before activation | no | no | no | no | no | no |
| `pause` | no | no | yes | no | no | no | no | no |
| `unpause` | no | no | no | yes, after delay | no | no | no | no |
| `treasury` | no | no | no | no | no | no | no | yes, off-chain custody |
| `operator` / validator | no | no | no | no | no | no | no | no |

`cancel` MAY be the same set as `schedule` only if the founder explicitly
accepts that a compromised schedule key can also block cancellation. The
recommended separation is a distinct `founder_veto`/`cancel` set. The choice is
`FD-18`.

### 5.2 Model A: on-chain threshold (preferred if feasible)

State contains an authority registry:

```text
ParticipationAuthoritySet {
    version        uint32
    schedule_keys  []string   // ed25519 public keys
    cancel_keys    []string
    pause_keys     []string
    unpause_keys   []string
    schedule_threshold uint16
    cancel_threshold   uint16
    pause_threshold    uint16
    unpause_threshold  uint16
}
```

Rules:

1. Each role has its own key set and threshold. The threshold is
   `PENDING(P_SCHEDULE_THRESHOLD)` etc. and MUST satisfy
   `1 <= M <= N` with `N >= 2` and `M > 1` for a true threshold claim.
2. Duplicate keys within a set are rejected.
3. A key in more than one role is rejected.
4. A key that equals any allocation address, validator operator address or
   validator consensus public key is rejected by an invariant.
5. A transaction carries `role`, `authority_set_version`, `nonce`,
   `expiry_height` and a list of `{public_key, signature}` entries.
6. Verification requires `M` distinct keys from the role set, each with a valid
   signature over the exact canonical signing bytes.
7. Unknown keys, wrong-role keys, duplicate keys, expired transactions and
   replayed nonces are rejected.
8. Key rotation and revocation are protocol upgrades. A rotation transaction,
   if desired later, requires its own approved, timelocked design and is out of
   scope for v1. The founder decides the rotation policy (`FD-03`).
9. The registry version is part of the signed bytes. A transaction signed for
   an old version is rejected after rotation.

This model makes "threshold authority" real. It is the recommended model if the
founder approves the operational cost of multiple keys and a rotation process.

### 5.3 Model B: single key with explicit residual risk and founder veto

If the founder chooses a single key per role:

1. The threat model MUST NOT claim threshold security.
2. A separate `founder_veto`/`cancel` authority SHOULD exist, distinct from the
   schedule key, and MUST be able to cancel a pending plan before activation
   and pause releases.
3. The immutable approval binding (section 4) remains mandatory. The schedule
   key can only propose an already approved hash.
4. The timelock is the primary defense. The founder veto is the secondary
   defense.
5. Residual risk MUST be recorded: a compromised schedule key can propose an
   approved plan at an unintended time within the timelock; a compromised veto
   key removes the secondary defense; the remaining recovery is a protocol
   upgrade. A compromised pause key can freeze releases until the unpause path
   or a protocol upgrade. A compromised unpause key can unpause early unless
   the unpause delay is enforced.
6. The model MUST be recorded in the decision register and the Mainnet
   manifest. It MUST NOT be described as "threshold".

The choice between Model A and Model B is `FD-01`. This specification does not
choose it.

### 5.4 Signing domains and replay

New domains, versioned and separate from `SVC-TX/1`, `SVC-TX/2` and
`SVC-TX/3`:

```text
SVC-PARTICIPATION-SCHEDULE/1   propose and cancel
SVC-PARTICIPATION-PAUSE/1      pause, unpause request
```

The canonical signing bytes MUST bind:

- domain tag;
- `chain_id` and `network_id`;
- transaction type;
- role and `authority_set_version`;
- `plan_hash` and `decision_id` (propose);
- `pending_plan_id` and `plan_hash` (cancel);
- `activation_height`, `timelock_end_height` and `proposed_at_height`
  (propose);
- `nonce`;
- `expiry_height`;
- every other authority-relevant field.

`SVC-TX/2` MUST NOT change semantics. Old staking transactions remain valid
under their existing domain. A new authority transaction type is not a staking
transaction and MUST NOT be accepted under `SVC-TX/2`.

The current `Tx` has no expiry field. The authority transaction shape MUST add
one. An authority transaction without an expiry is invalid.

### 5.5 No discretionary release, redirect or amend

There is no transaction type that:

- releases participation funds;
- redirects released funds;
- changes the active plan;
- changes the destination;
- changes `MaxSupply` or `ParticipationTotal`;
- changes the approval registry;
- changes the authority set at runtime.

The only release path is the epoch executor in section 9. The only amendment
path is a new approved, timelocked plan that activates through the state
machine. The only way to change the executor or accounting is a protocol
upgrade/migration.

---

## 6. On-chain state

### 6.1 New state

A dedicated `ParticipationState` is added to `State`. The legacy pool field is
renamed, not aliased.

```text
State.Participation *ParticipationState

ParticipationState {
    plan_format_version        uint16
    authority_set              ParticipationAuthoritySet   // Model A; empty for Model B
    approved_schedules         map[string]ParticipationApproval
    active_plan                *ParticipationSchedulePlan
    active_plan_hash           string
    active_since_height        uint64
    pending_plan               *ParticipationSchedulePlan
    pending_plan_hash          string
    pending_plan_id            string
    pending_proposed_at_height uint64
    pending_timelock_end_height uint64
    pending_activation_height  uint64
    pending_canceled           bool
    pending_executed           bool
    last_released_epoch        uint64
    last_released_height       uint64
    released                   string
    distributed                string
    reward_pool                string
    paused                     bool
    paused_at_height           uint64
    unpause_pending            bool
    unpause_requested_at_height uint64
    unpause_eligible_height    uint64
}

StakingState.LegacyRewardPool string   // renamed from RewardPool
```

There is exactly one storage field for the legacy pool. `reward_pool` in query
views is a deprecated alias of `legacy_reward_pool`, not a second balance.

### 6.2 Derived values

```text
participation_reserved = ParticipationTotal - released
participation_released_total = released
participation_distributed_total = distributed
participation_pool_balance = reward_pool
legacy_pool_balance = StakingState.LegacyRewardPool
```

`reserved` is derived. It MUST NOT be stored as a second independent amount. A
stored copy is permitted only if an invariant proves it equals the derived
value.

### 6.3 Schema and plan versions

- The state `SchemaVersion` is bumped by the migration that adds this state.
- `plan_format_version` is separate from `SchemaVersion`. A binary may support a
  state schema but not a plan format; it must then fail closed.
- The binary exposes `SupportedSchemaVersions`, `SupportedPlanFormatVersions`
  and `SupportedCurveIDs`.
- A state with an unsupported schema or active plan format MUST fail to load.
- A state with an unsupported pending plan format MUST refuse propose and
  activation.

The exact schema version number is an implementation/coordination decision, not
a founder economic parameter. The D12-versus-dual-funding order that determines
whether D12 is v3 or v4 is a founder decision (`FD-13`).

### 6.4 Migration defaults

At the migration that introduces D12 state:

```text
active_plan = nil
active_plan_hash = ""
pending_plan = nil
pending_plan_hash = ""
pending_canceled = false
pending_executed = false
last_released_epoch = 0
last_released_height = 0
released = "0"
distributed = "0"
reward_pool = "0"
paused = true
paused_at_height = 0
unpause_pending = false
unpause_requested_at_height = 0
unpause_eligible_height = 0
legacy_pool = old RewardPool if and only if classification evidence verifies
```

`paused = true` is the zero-release default. It is not a release authorization.
It MUST be cleared only through the approved unpause path. The prior review
noted an inconsistency between "no defaults" and `Paused=true`; this
specification resolves it: the migration MUST set `paused = true` because the
policy default is zero release. The field is explicit, not an implicit default.

---

## 7. State machine

### 7.1 States

| State | Meaning |
|---|---|
| `no_plan` | No active and no pending plan. |
| `pending` | One pending plan, not canceled, not executed, not expired. |
| `pending_canceled` | The pending plan was canceled. It cannot activate. |
| `pending_expired` | The pending plan exceeded its maximum lifetime. It cannot activate. |
| `active` | An active plan exists. Releases occur at due epochs unless paused. |
| `paused` | An active plan exists; releases are stopped. |
| `paused_unpause_pending` | A pause is active and an unpause is requested with an eligible height. |

The active plan and the pending plan are independent. An amendment is a new
pending plan while an active plan exists.

### 7.2 Transition table

| From | Event | Guard | To | Release |
|---|---|---|---|---|
| `no_plan` | propose | approved hash, valid plan, timelock bounds, no pending | `pending` | no |
| `pending` | propose | — | rejected | no |
| `pending` | cancel | `height < pending_activation_height` | `pending_canceled` | no |
| `pending` | cancel | `height >= pending_activation_height` | rejected | no |
| `pending` | expiry | `height > proposed_at + P_MAX_PENDING_PLAN_LIFETIME_BLOCKS` | `pending_expired` | no |
| `pending` | activate | `height >= activation_height`, timelock elapsed, plan valid, hash approved | `active` | **no** |
| `pending_canceled` | propose | no pending | `pending` | no |
| `pending_expired` | propose | no pending | `pending` | no |
| `active` | propose | approved hash, valid plan, no pending | `active` + `pending` | active plan continues |
| `active` | cancel | no pending | rejected | active plan continues |
| `active` | pause | pause authority | `paused` | no release while paused |
| `active` | release | due epoch, not paused, not activation block | `active` | bounded release |
| `paused` | pause | — | rejected (already paused) | no |
| `paused` | request unpause | unpause authority | `paused_unpause_pending` | no |
| `paused` | release | — | skipped | no |
| `paused_unpause_pending` | request unpause | — | rejected (already pending) | no |
| `paused_unpause_pending` | execute unpause | `height >= unpause_eligible_height` | `active` | resumes at next due epoch |
| `paused_unpause_pending` | release | — | skipped | no |
| `active` | activate a pending amendment | at its activation height | `active` with new plan | **no** at that block |

A pending plan may coexist with an active plan. Only one pending plan exists at
a time.

### 7.3 Exact block-phase ordering

The current `FinalizeBlock` has no separate BeginBlock call. The implementation
MUST insert a participation begin-phase at the start of `FinalizeBlock`, before
the transaction loop (`node/internal/app/app.go:205`). The order is:

| Order | Phase | Actions |
|---|---|---|
| 1 | Entry checks | Height must advance; block time must not go backwards (existing checks at `app.go:188-193`). |
| 2 | Participation begin | (a) expire an over-age pending plan; (b) activate a due pending plan; (c) execute a due unpause. All before any transaction. |
| 3 | Transaction execution | propose, cancel, pause, request-unpause. Each sees the post-begin state. |
| 4 | Existing staking end block | `EndBlockStaking` (`app.go:224`). |
| 5 | Participation end block | Bounded epoch release, unless paused or this is the activation block. |
| 6 | Invariants | `CheckCommittedInvariants` (`app.go:239`). |
| 7 | Hash and commit | `State.Hash()`, then `Commit` persists (`app.go:308-317`). |

Activation is in phase 2, before transactions. This is the primary defense
against the activation-height cancel attack. Cancel is also independently
rejected when `height >= activation_height` in phase 3. Both controls are
required; neither alone is sufficient.

Release is in phase 5, after transactions. A pause transaction in the same
block therefore takes effect before the release. Pause is stop-only, so this is
safe. Activation and release are separated by phases, and the activation block
is explicitly skipped.

### 7.4 No backdating and no same-height bypass

The following rules are mandatory:

1. `pending_proposed_at_height` is set from the consensus height at execution,
   never from a transaction field. A transaction-supplied `proposed_at` is
   ignored or must equal the consensus height; a mismatch is rejected.
2. `pending_timelock_end_height = pending_proposed_at_height +
   P_MIN_SCHEDULE_TIMELOCK_BLOCKS`, with checked arithmetic. Overflow is
   rejected.
3. `pending_activation_height >= pending_timelock_end_height` and
   `pending_activation_height > pending_proposed_at_height`.
4. `pending_activation_height <= pending_proposed_at_height +
   P_MAX_PENDING_PLAN_LIFETIME_BLOCKS`, with checked arithmetic. A far-future
   activation is rejected.
5. `start_epoch >= epoch(pending_activation_height) + 1`. The first due epoch is
   strictly after the activation block's epoch.
6. `start_epoch * epoch_length_blocks > last_released_height`, with checked
   arithmetic. A new plan cannot overlap an already released height.
7. Cancel is rejected when `height >= pending_activation_height`, regardless of
   phase order.
8. Activation is processed before transactions.
9. Release is skipped on the activation block and on every block while paused.
10. Unpause is requested by transaction but executed only in a later begin
    phase when `height >= unpause_eligible_height`. No transaction can unpause
    in the same block.
11. No transaction can set `last_released_epoch`, `last_released_height`,
    `released`, `distributed`, `reward_pool`, `active_plan` or
    `active_plan_hash`.
12. All height arithmetic uses checked add/multiply. A wrap is a rejection, not
    a low height.

For the checks in rules 5 and 6, `epoch()` uses the candidate plan's
`epoch_length_blocks` at propose and activation, and the active plan's
`epoch_length_blocks` during release.

If a halt delays activation past the candidate plan's first due epoch, the
candidate plan MUST NOT activate. It is marked expired and emits an expiry
event; a new proposal is required. This prevents retroactive release. The
trade-off is liveness: a delayed activation needs a new approved proposal, not
an automatic catch-up.

### 7.5 Timelock and expiry

| Parameter | Meaning | Status |
|---|---|---|
| `P_MIN_SCHEDULE_TIMELOCK_BLOCKS` | Minimum delay between proposal and activation. | `PENDING(FD-11)` |
| `P_MAX_PENDING_PLAN_LIFETIME_BLOCKS` | Maximum age of a pending plan before expiry. MUST be `> P_MIN_SCHEDULE_TIMELOCK_BLOCKS`. | `PENDING(FD-11)` |
| `P_MIN_UNPAUSE_DELAY_BLOCKS` | Minimum delay between unpause request and execution. | `PENDING(FD-05)` |
| `P_MIN_EPOCH_LENGTH_BLOCKS` | Minimum epoch length. | `PENDING(FD-12)` |
| `P_MAX_CATCH_UP_EPOCHS_PER_BLOCK` | Maximum epochs released in one block. | `PENDING(FD-12)` |
| `P_MAX_PAUSE_DURATION_BLOCKS` | Optional maximum pause before an emergency path. | `PENDING(FD-06)` |

No numeric value is chosen here. A height-based timelock can elapse faster in
real time during a halt. Operators MUST monitor pending plans and activation
heights, and the runbook MUST treat a halt as a timelock-shortening event. The
founder may require a wall-clock component; that is a separate decision.

Expiry is deterministic: an over-age pending plan is marked expired in the begin
phase, emits an event, and cannot activate. A new proposal is then allowed. A
pending plan that is canceled or expired does not block future proposals.

### 7.6 Pause and safe unpause/recovery

Pause is stop-only. It MUST NOT:

- cancel or delay an activation;
- amend the active plan;
- change the destination;
- move funds;
- release funds;
- unpause itself.

Pause state:

```text
paused                     bool
paused_at_height           uint64
unpause_pending            bool
unpause_requested_at_height uint64
unpause_eligible_height    uint64
```

Paths:

1. **Pause:** a `pause`-role transaction sets `paused = true` and
   `paused_at_height = height`. A duplicate pause is rejected. Activation still
   proceeds; releases are blocked.
2. **Unpause request:** an `unpause`-role transaction requires `paused = true`,
   sets `unpause_pending = true`, and sets
   `unpause_eligible_height = height + P_MIN_UNPAUSE_DELAY_BLOCKS` with checked
   arithmetic. A duplicate request is rejected.
3. **Unpause execution:** in the begin phase, when
   `height >= unpause_eligible_height`, clear `paused`, clear the pending
   unpause, and emit an event. Releases resume at the next due epoch, subject to
   the bounded catch-up rule.
4. **Protocol-upgrade-only unpause:** if the founder chooses this option, the
   pending unpause state is unused and a protocol upgrade clears the pause. The
   choice is `FD-05`.
5. **Lost or compromised keys:** a lost pause key means no new pause until a
   protocol upgrade. A lost unpause key means the pause can be cleared only by a
   protocol upgrade. A compromised pause key can freeze releases until the
   unpause path or a protocol upgrade. A compromised unpause key can unpause
   early only after the delay. These residual risks MUST be documented.
6. **Maximum pause:** if `P_MAX_PAUSE_DURATION_BLOCKS` is approved, reaching it
   MAY make an emergency unpause eligible. The mechanism and authority are
   `FD-06`. Without it, a pause can last until the unpause path or a protocol
   upgrade.
7. **Distribution while paused:** the founder must decide whether pause stops
   only new releases or also distribution of already-released pool funds
   (`FD-06`). The recommendation is releases-only, so already-earned rewards are
   not frozen. This is not adopted here.

Pause cannot be used to redirect or release. A pause event is audit evidence,
not an authorization.

### 7.7 Amendment and replacement

An amendment is a new pending plan proposed while an active plan exists. It MUST:

- have an approved hash;
- satisfy the timelock and expiry rules;
- have `start_epoch` strictly after the activation epoch and after
  `last_released_height`;
- have `total_cap == ParticipationTotal`;
- not reduce `released`;
- not release at activation;
- replace the active plan only at its activation height.

The old active plan remains in force until the new plan activates. If the new
plan is canceled or expires, the old plan remains active. There is no gap and no
implicit release.

---

## 8. Accounting and supply invariants

### 8.1 Canonical buckets

Each base unit is in exactly one of:

```text
liquid
vesting_unclaimed
participation_reserved
participation_reward_pool
legacy_reward_pool
bonded
unbonding
burned
```

`participation_distributed` is a cumulative counter, not a separate bucket. It
is already inside `liquid`. `participation_released` is a cumulative counter,
not a separate bucket; the released funds are in the pool or in liquid.
`locked` is a view alias of `participation_reserved`. `reward_pool` is a
deprecated view alias of `legacy_reward_pool`. None of these aliases may be
added to the equation twice.

### 8.2 Exact supply equation

```text
liquid
+ vesting_unclaimed
+ participation_reserved
+ participation_reward_pool
+ legacy_reward_pool
+ bonded
+ unbonding
+ burned
== MaxSupply
```

Where:

```text
participation_reserved = ParticipationTotal - participation_released
participation_released = participation_reward_pool + participation_distributed
participation_distributed is included in liquid
legacy_reward_pool is separate and is never in participation_released
```

The old equation counted `locked = a.Total` and one `reward_pool`
(`staking.go:1131,1139,1142-1146`). The new equation MUST replace `locked` with
`participation_reserved` and replace `reward_pool` with `legacy_reward_pool`.
It MUST NOT count both. It MUST NOT add `participation_distributed` separately.

The review's C3 mitigation equation omitted `legacy_reward_pool`. This
specification includes it because omitting a non-zero legacy balance would
break conservation. This is a specification correction, not a reclassification:
the legacy term is a separate supply bucket, not participation.

### 8.3 Participation invariants

| ID | Invariant |
|---|---|
| A1 | `participation_reserved + participation_released == ParticipationTotal` |
| A2 | `participation_released == participation_reward_pool + participation_distributed` |
| A3 | `participation_released <= ParticipationTotal` |
| A4 | `participation_distributed <= participation_released` |
| A5 | `participation_reward_pool >= 0` |
| A6 | `legacy_reward_pool >= 0` |
| A7 | `legacy_reward_pool` is never added to `participation_released` or `participation_distributed` |
| A8 | `participation_reward_pool` is the only source for participation distribution |
| A9 | `total_supply == MaxSupply - burned` |
| A10 | no minting path increases `MaxSupply`, `liquid`, `participation_reward_pool` or `participation_released` outside the defined transfers |

### 8.4 State transitions that conserve supply

| Action | Debit | Credit | Sum change |
|---|---|---|---|
| Release | `participation_reserved` by `R` | `participation_reward_pool` by `R`; `participation_released` by `R` (counter) | 0 |
| Distribute | `participation_reward_pool` by `D` | `liquid` by `D`; `participation_distributed` by `D` (counter) | 0 |
| Legacy return (separate approved action) | `legacy_reward_pool` by `X` | `liquid` by `X` | 0 |
| Legacy burn (separate approved action) | `legacy_reward_pool` by `X` | `burned` by `X` | 0 |
| Fee | sender liquid by `F` | treasury liquid by `F` | 0 |
| Slash to burn | bonded/unbonding by `S` | `burned` by `S` | 0 |
| Slash to treasury | bonded/unbonding by `S` | treasury liquid by `S` | 0 |
| Treasury bond | treasury liquid by `B` | `bonded` by `B` | 0 |
| Unbond | `bonded` by `U` | `unbonding` by `U` | 0 |

No row changes `MaxSupply`. No row moves legacy funds into participation.

### 8.5 Distribution rules

`DistributeRewards` MUST:

1. draw only from `ParticipationRewardPool`;
2. never draw from `LegacyRewardPool`;
3. increment `ParticipationDistributed` by the amount actually paid, not by the
   pool balance;
4. leave rounding dust in `ParticipationRewardPool`;
5. reject or cap any distribution that would exceed the pool;
6. preserve the existing commission/self-bond/delegator routing;
7. not mint and not change `MaxSupply`.

The current implementation distributes the whole `RewardPool` and subtracts the
paid amount (`staking.go:674-748`). That is the right shape for dust, but the
source and the counter must change.

### 8.6 Query and CLI compatibility

`SupplyView` MUST report:

```text
participation_reserved
participation_released
participation_reward_pool
participation_distributed
legacy_reward_pool
```

`locked` MUST remain as a deprecated alias of `participation_reserved` for one
version, with a documented semantic change. `reward_pool` MUST remain as a
deprecated alias of `legacy_reward_pool` for one version, or be removed with a
documented breaking-change note. It MUST NOT be an alias of the participation
pool. `StakingView` MUST expose `legacy_reward_pool` and
`participation_reward_pool` separately.

Existing tests that assert `locked` or `reward_pool`
(`node/internal/ledger/staking_test.go:643`) MUST be updated when implementation
is approved. This specification does not change tests.

---

## 9. Deterministic release execution

### 9.1 Epoch semantics

For the active plan:

```text
epoch(height) = height / epoch_length_blocks   // integer division
```

`start_epoch` and `end_epoch` are absolute epoch indices on this grid.
`start_epoch` is inclusive; `end_epoch` is inclusive. The due height for epoch
`e` is `e * epoch_length_blocks`. A release for epoch `e` is due in the block
whose `epoch(height) >= e`, after the activation block.

`start_epoch >= 1` is required. `start_epoch >= epoch(activation_height) + 1`
is required. Therefore the first due height is strictly after the activation
block, and no release can occur at the activation block even if the skip rule
were omitted.

When a new plan activates, it may use a different `epoch_length_blocks`. The
cross-plan guard is `last_released_height`, which is a block height, not an
epoch index. `last_released_epoch` is reset to `start_epoch - 1` at activation,
so it is always meaningful for the active plan.

### 9.2 Amount

For each due epoch:

```text
remaining_reserve = ParticipationTotal - participation_released
amount = min(per_epoch_cap, remaining_reserve)
```

`total_cap == ParticipationTotal`, so `total_cap - released` and
`remaining_reserve` are the same. The implementation MUST use checked
arithmetic and MUST reject a negative or malformed result. If `amount == 0`, the
epoch is marked processed and a skip event is emitted; no transfer occurs.

### 9.3 Bounded catch-up

If a halt or pause causes multiple epochs to be due, the executor MUST process at
most `P_MAX_CATCH_UP_EPOCHS_PER_BLOCK` epochs in one block. The loop is:

```text
current = epoch(height)
target = min(current, end_epoch)
start = max(last_released_epoch + 1, start_epoch)
stop = min(target, start + P_MAX_CATCH_UP_EPOCHS_PER_BLOCK - 1)
for e in [start, stop]:
    amount = min(per_epoch_cap, ParticipationTotal - released)
    if amount == 0: mark processed; emit skip; continue
    reserved -= amount; pool += amount; released += amount
    last_released_epoch = e; last_released_height = height
    emit release
```

The loop is bounded by a protocol constant. It MUST NOT loop over all missed
epochs in one block. The bound is `PENDING(FD-12)`. A recommendation of the
smallest possible bound (process one epoch per block) is recorded as an option
only; it is not adopted here.

If the plan reaches `end_epoch`, no further release occurs. Remaining reserve
stays locked until a new approved plan (amendment) releases it. This is a
policy consequence and MUST be visible in the plan and events.

### 9.4 Non-panicking deterministic execution

The release path MUST NOT panic. It MUST:

- use error-returning amount helpers, not `mustAmount` or `formatAmount`;
- validate `epoch_length_blocks > 0` before division;
- avoid `big.Int.Quo` with a zero divisor;
- validate every amount before activation, so a bad plan cannot activate;
- return a typed, deterministic error on any unexpected condition;
- produce identical state and events on every node for the same inputs.

A release-path error is a halt condition requiring operator action. The design
makes it unreachable by validating the plan at propose and activation and by
checking invariants every block. The implementation MUST NOT use `recover` to
hide a bug.

### 9.5 Fixed destination

The release credits `ParticipationRewardPool` and nothing else. There is no
destination field in the plan or the release. A plan with
`destination_tag != participation_reward_pool` is rejected. A transaction cannot
redirect a release. The release event names the destination tag, not an address.

### 9.6 Idempotency

`last_released_epoch`, `last_released_height`, `released`, `distributed` and
`reward_pool` are persisted in app state. Re-executing a height is rejected by
the existing `FinalizeBlock` height check (`app.go:188`). A restart reloads the
persisted cursor and MUST NOT re-release an epoch. A rollback that loses the
cursor is a whole-home restore problem (section 11), not a release-path
shortcut.

---

## 10. Events and audit schema

Events are deterministic. Attribute order is fixed. Every event includes
`height`. Amounts are canonical decimal strings. Hashes are lowercase hex.

| Event type | Attributes |
|---|---|
| `participation_schedule_proposed` | `height`, `plan_hash`, `plan_version`, `decision_id`, `proposed_at_height`, `timelock_end_height`, `activation_height`, `start_epoch`, `end_epoch`, `end_condition`, `epoch_length_blocks`, `per_epoch_cap`, `total_cap`, `curve_id`, `authority_role`, `authority_set_version` |
| `participation_schedule_canceled` | `height`, `plan_hash`, `decision_id`, `authority_role`, `authority_set_version` |
| `participation_schedule_expired` | `height`, `plan_hash`, `proposed_at_height`, `max_lifetime_blocks` |
| `participation_schedule_activated` | `height`, `plan_hash`, `decision_id`, `planned_activation_height`, `actual_activation_height`, `active_since_epoch`, `start_epoch` |
| `participation_release` | `height`, `plan_hash`, `epoch`, `amount`, `remaining_reserved`, `participation_reward_pool`, `participation_released_total`, `participation_distributed_total`, `destination_tag` |
| `participation_release_skipped` | `height`, `plan_hash`, `epoch`, `reason` (`activation_block`, `paused`, `zero_amount`, `after_end`, `catch_up_bound`) |
| `participation_paused` | `height`, `paused_at_height`, `authority_role`, `authority_set_version` |
| `participation_unpause_requested` | `height`, `requested_at_height`, `eligible_height`, `authority_role`, `authority_set_version` |
| `participation_unpaused` | `height`, `paused_at_height`, `unpause_requested_at_height` |
| `participation_authority_rotated` | `height`, `old_version`, `new_version` (protocol upgrade only) |
| `legacy_reward_pool_classified` | `height`, `decision_id`, `amount`, `source_bucket`, `destination_bucket`, `evidence_hash` |
| `participation_migration` | `height`, `from_schema`, `to_schema`, `plan_format_version` |

Operators and auditors MUST be able to reconcile a release event with the state
transition. The event is not the source of truth; the state is. A missing or
duplicated event is an audit finding.

Monitoring and alerts (software, not protocol) SHOULD cover: pending plan
created, activation approaching, activation executed, release executed, release
skipped, pause, unpause request, unpause executed, invariant failure, legacy pool
classification and migration. Alert thresholds are operational decisions.

---

## 11. Binary/version adoption and hard-fork runbook

### 11.1 Hard-fork reality

Adding `ParticipationState` and `LegacyRewardPool` and bumping
`SchemaVersion` is a hard fork. `decodeStateWithApprovals` rejects unknown fields
(`state.go:717`), so an old binary cannot load the new state. Mixed versions can
diverge; every validator must upgrade together. The design MUST NOT describe
this as a rolling upgrade.

### 11.2 Version gates

The binary MUST enforce:

1. `SupportedSchemaVersions` — refuse to load an unknown schema.
2. `SupportedPlanFormatVersions` — refuse to start with an active unsupported
   plan; refuse propose/activation of an unsupported pending plan.
3. `SupportedCurveIDs` — refuse to start with an active unsupported curve;
   refuse propose/activation of an unsupported curve.
4. A startup self-check that recomputes the active plan hash, checks the
   approval binding and runs `CheckCommittedInvariants`. Any failure is a
   startup refusal, not a release under an unknown plan.

### 11.3 Signed release manifest

The release manifest MUST bind at least:

```text
chain_id
network_id
genesis_sha256
binary_sha256
schema_version
plan_format_version
active_plan_hash or pending_plan_hash
min_binary_version
coordinated_halt_height
activation_height
decision_id
release_trust_set_hash
signatures
```

`coordinated_halt_height`, `activation_height`, `min_binary_version` and the
release trust set are `PENDING(FD-16, FD-08, FD-17)`. No value is chosen here.

### 11.4 Activation runbook (documentation only)

Preconditions:

- [ ] Founder mechanism decisions recorded (`FD-01`, `FD-05`, `FD-13`,
  `FD-14`, `FD-15`, `FD-18`).
- [ ] Founder numeric decisions recorded (`FD-07`, `FD-08`, `FD-11`, `FD-12`).
- [ ] Implementation merged with executed unit, property, fuzz, race,
  migration and restart tests.
- [ ] Testnet rehearsal completed with the same binary, genesis and plan.
- [ ] External audit engaged and Critical/High findings closed or explicitly
  accepted.
- [ ] Signed release manifest published and independently verified.
- [ ] Whole-home snapshot taken and verified.

Execution:

1. Publish `coordinated_halt_height` and the signed manifest.
2. Validators stop at the halt height.
3. Verify the binary hash and manifest signature.
4. Run the migration on a copy; verify output invariants and byte-identical
   current-version behavior.
5. Snapshot the whole home before replacing state.
6. Start the new binary; verify schema, plan format, active/pending plan hash,
   approval binding and app hash.
7. Confirm zero release: `paused = true`, `released = 0`, no release event.
8. Propose the approved plan only through the approved authority path.
9. Observe the timelock; do not activate before it elapses.
10. Activation is a separate founder authorization. Activation itself releases
    nothing.
11. Monitor the first due epoch; reconcile the release event with state.
12. Keep the old binary, snapshot and manifest available for the rollback
    decision.

### 11.5 Rollback runbook

| Situation | Action |
|---|---|
| New binary fails before signing any block | Stop. Restore the whole-home snapshot. Restart the old binary. |
| New binary signed blocks and the chain advanced | Forward-fix. Do not roll back app state alone. |
| Migration produced an invalid state | The original is untouched. Restore from `.v<from>.bak` or the home snapshot. |
| Migration produced a valid but wrong state | Stop. Do not sign. Restore only if no validator signed a later height; otherwise forward-fix and document. |
| Signer watermark advanced past the restore point | Do not restore. A rolled-back signer can double-sign. Escalate. |
| Active plan is bad after activation | Pause releases. A cancel cannot apply to an active plan. Prepare a new approved, timelocked amendment or a protocol upgrade. |
| Pending plan is bad before activation | Cancel through the cancel/founder-veto authority before the activation height. |

Rollback after signing is a forward-fix, not a downgrade. `RestoreStateFile`
validates a backup and writes an unchanged copy to a new path
(`migrate.go:315-343`); it is not a whole-home rollback. `docs/UPGRADE-ROLLBACK.md`
already states that app state alone is not a rollback.

### 11.6 Operator adoption

The chain cannot force an operator to install a binary. The design mitigates
non-adoption with:

- a published halt height;
- a minimum binary version in the manifest;
- a signed manifest binding binary and plan hashes;
- a supermajority operator signal before the halt;
- a testnet rehearsal with the exact binary and plan;
- a startup self-check that refuses an unsupported state;
- monitoring for divergent app hashes and halted validators.

The residual risk remains: a minority that does not upgrade halts or forks; a
two-thirds Byzantine set can censor. Supply invariants catch over-release only
if the divergent binary runs the same invariants.

---

## 12. Restart, finality and crash consistency

### 12.1 Persistence

`FinalizeBlock` mutates in-memory state and checks invariants; `Commit` saves
state afterwards (`app.go:239,308-317`). The release cursor is part of the state,
so it is persisted with the state. A crash between `FinalizeBlock` and `Commit`
must be handled by the consensus replay, not by a local release retry.

### 12.2 Restart rules

1. On startup, load state and run `CheckCommittedInvariants`.
2. Reconcile the app state height with the CometBFT block store and WAL.
3. If the app state is ahead of the block store, refuse to sign and escalate.
4. If the app state is behind, replay from the block store; do not re-release
   an epoch because `last_released_epoch` and `released` are in the replayed
   state.
5. Verify the active plan hash and approval binding on every load.
6. Verify the signer watermark before signing. A rolled-back
   `priv_validator_state.json` can double-sign.

### 12.3 Finality

CometBFT finality prevents conflicting committed histories under the standard
assumption. A one-third Byzantine set can halt at a due epoch (liveness); a
two-thirds set can censor. Finality does not protect against a coordinated
rollback after signing. The runbook treats that as a forward-fix.

### 12.4 Whole-home snapshot and restore

A valid rollback covers:

- app state file and `.v<from>.bak`;
- CometBFT block store and state database;
- CometBFT WAL;
- `priv_validator_state.json` (signer watermark);
- validator key material in its approved custody boundary;
- node key, config, genesis and address book;
- migration evidence, checksums and logs.

Restore to a new path, verify checksums, reconcile heights, and never overwrite
live state. Preserve file modes (`0600`/`0700`) and reject unsafe archive
members, consistent with the existing secure-file behavior.

### 12.5 Release ledger reconciliation

The release event stream and the state are two views of the same transition.
On restart and during incident review, reconcile:

```text
sum(release amounts) == participation_released
sum(distribution amounts) == participation_distributed
participation_reward_pool == released - distributed
```

A mismatch is an incident. Do not "fix" it by editing state.

---

## 13. Testable acceptance criteria

Each criterion is testable without choosing a numeric parameter. Tests use
symbolic parameters supplied by a test fixture. The full matrix is in
`THREAT-MODEL-TEST-MATRIX.md`.

| ID | Acceptance criterion |
|---|---|
| AC-01 | A fresh migrated state has `paused = true`, `released = 0`, `distributed = 0`, `reward_pool = 0` and no active or pending plan; no release occurs. |
| AC-02 | The canonical encoder produces a deterministic hash for the same plan and different hashes for different field values, including a start/length field swap. |
| AC-03 | Non-canonical amounts (`"01"`, `"+1"`, `"-1"`, `"1.0"`, empty, over-length) are rejected before hashing. |
| AC-04 | A plan hash for chain A is not valid on chain B; a cross-network proposal is rejected at the domain, hash and approval layers. |
| AC-05 | The full plan is stored on-chain; a tampered stored plan fails the recomputed-hash check at load, propose and activation. |
| AC-06 | A proposal with a hash absent from the approval registry (or genesis/manifest binding) is rejected. |
| AC-07 | A proposal with fewer than the approved threshold of distinct role keys is rejected; a duplicate key is rejected. |
| AC-08 | A cancel at or after the activation height is rejected even when a cancel transaction is included in the activation block. |
| AC-09 | Activation is processed before transaction execution and sets the active plan exactly once. |
| AC-10 | No release occurs in the activation block; the first release occurs at the first due epoch after activation. |
| AC-11 | `proposed_at_height` is consensus-set; a transaction cannot backdate it, and a timelock or activation overflow is rejected. |
| AC-12 | A proposal before the minimum timelock, or with an activation beyond the maximum pending lifetime, is rejected. |
| AC-13 | An over-age pending plan expires deterministically and cannot activate; a replacement can be proposed. |
| AC-14 | Only one pending plan exists at a time; an amendment is allowed only as a new pending plan with an approved hash. |
| AC-15 | A pause at the activation height does not cancel or delay activation; releases are blocked. |
| AC-16 | A pause transaction cannot amend, redirect, release or unpause; a duplicate pause is rejected. |
| AC-17 | An unpause request cannot unpause in the same block; execution occurs only at or after the eligible height. |
| AC-18 | The pause and unpause roles are distinct; a pause key cannot unpause and an unpause key cannot pause. |
| AC-19 | The release amount is `min(per_epoch_cap, remaining_reserve)`; it never exceeds the per-epoch cap, the total cap or the reserve. |
| AC-20 | Catch-up processes at most `P_MAX_CATCH_UP_EPOCHS_PER_BLOCK` epochs per block and is deterministic across nodes. |
| AC-21 | A malformed plan (`epoch_length = 0`, `per_epoch_cap = 0`, `start > end`, `total_cap != ParticipationTotal`, unsupported curve) is rejected at propose and cannot activate. |
| AC-22 | The release path does not panic on malformed state; unexpected conditions return a deterministic error. |
| AC-23 | `participation_reserved + participation_released == ParticipationTotal` holds after every release, distribution, restart and migration. |
| AC-24 | `participation_released == participation_reward_pool + participation_distributed` holds; `participation_distributed` is not added separately to the supply equation. |
| AC-25 | `locked` is an alias of `participation_reserved` and is not double-counted; `reward_pool` is an alias of `legacy_reward_pool` and is not the participation pool. |
| AC-26 | `legacy_reward_pool` is separate and is never included in `participation_released` or `participation_distributed`. |
| AC-27 | `DistributeRewards` draws only from `participation_reward_pool`, increments `participation_distributed` by the amount paid, and leaves dust in the pool. |
| AC-28 | `TxFundRewards` cannot credit the participation pool; if retained, it credits only the legacy pool. |
| AC-29 | Supply conservation holds across release, distribution, fees, slashing, treasury bonds, unbonding, legacy return and legacy burn. |
| AC-30 | No path mints or increases `MaxSupply`; `total_supply == MaxSupply - burned`. |
| AC-31 | A non-zero legacy pool without valid classification evidence fails migration closed and leaves the original untouched. |
| AC-32 | Valid classification evidence binds decision ID, chain/network, pre-migration state hash, exact amount and destination `legacy_reward_pool`; a mismatch fails closed. |
| AC-33 | The migration chain supports v1→v2→v3→v4 and the current version is byte-identical; an unknown schema is rejected. |
| AC-34 | A pending plan at migration is rejected unless an explicit policy is approved. |
| AC-35 | Migration is atomic: a crash or output/backup conflict leaves the original untouched and never overwrites. |
| AC-36 | A restart after a release does not re-release; a crash at a release height recovers deterministically. |
| AC-37 | A whole-home restore reconciles app state, block store, WAL and signer watermark; a restore behind a signed height is refused. |
| AC-38 | An old binary rejects the new state; a new binary loads it; an unsupported schema, plan format or curve fails closed at startup. |
| AC-39 | The signed manifest binds chain/network, genesis hash, binary hash, schema, plan hash, halt height and activation height. |
| AC-40 | A testnet rehearsal with the exact binary, genesis and plan completes before any activation decision. |

---

## 14. Residual risks

1. **Authority identities and thresholds are unapproved.** Model A makes the
   threshold real; Model B does not. The founder must choose (`FD-01`) and
   record identities (`FD-02`).
2. **Numeric parameters are unapproved.** The executor cannot run without
   `FD-07`, `FD-11`, `FD-12` and `FD-08`.
3. **Binary adoption is not enforceable by the chain.** A minority can halt or
   fork. Mitigations are operational.
4. **Legacy classification policy is unapproved.** Migration may block on a
   non-zero pool (`FD-09`, `FD-10`).
5. **Pause can freeze releases until the unpause path or a protocol upgrade.**
   A maximum pause or emergency path is `FD-06`.
6. **A height-based timelock can shorten in real time during a halt.** Operators
   must monitor.
7. **An end-epoch plan can strand reserve if the total cap is not reached.** A
   new approved amendment is required.
8. **Treasury custody is off-chain.** The chain sees a single ed25519 account;
   the 2-of-3 arrangement is operational, not an on-chain invariant.
9. **Governance is not a fallback.** It is disabled and text-only.
10. **No implementation, executed tests or external audit exists.** This is a
    specification, not evidence of correctness.
11. **No external audit.** This document is an internal design record.

---

## 15. Non-claims

This specification does not:

- implement protocol code, schema, tests, genesis, keys, signatures, release
  bundles, deployment, public endpoints or launch;
- approve any authority identity, threshold, custodian, key-recovery policy,
  numeric schedule value, timelock value, activation height or date;
- approve a legacy pool classification, return or burn;
- choose the D12-versus-dual-funding migration order;
- approve a `TxFundRewards` deprecation or retention;
- claim any test passed or any external audit result;
- close any Mainnet blocker.

It is an internal design specification. It is not a third-party external audit
and not a Mainnet GO.
