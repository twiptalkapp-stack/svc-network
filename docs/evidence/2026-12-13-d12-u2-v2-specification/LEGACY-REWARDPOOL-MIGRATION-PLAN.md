# Legacy general `RewardPool` migration plan

Status: **MIGRATION DESIGN ONLY. NO IMPLEMENTATION AUTHORIZED.**
**NO LEGACY FUNDS ARE CLASSIFIED, RETURNED, BURNED OR RELEASED BY THIS PLAN.**
**MAINNET REMAINS NO-GO.**

This plan is separate from the U2 v2 design specification. It addresses the
pre-existing general `StakingState.RewardPool` only. It does not authorize a
participation release and does not convert legacy funds into participation
funds.

---

## 1. Definitions and non-aliasing rule

| Term | Meaning | Relationship |
|---|---|---|
| Legacy general `RewardPool` | The existing `StakingState.RewardPool`, funded by `TxFundRewards` from any liquid sender (`node/internal/ledger/tx.go:514,768`), with no contributor record. | Becomes `LegacyRewardPool`. Never participation. |
| `LegacyRewardPool` | The post-migration storage field for the old general pool. | A separate supply bucket. Never distributed as participation. |
| `ParticipationRewardPool` | The new pool funded only by deterministic participation releases from the 6.5B participation allocation. | The only source for participation distribution. |
| `ParticipationReserved` | `ParticipationTotal - ParticipationReleased`. Derived, not a second stored amount. | Locked participation allocation not yet released. |
| `ParticipationReleased` | Cumulative amount moved from reserve to `ParticipationRewardPool`. | `= ParticipationRewardPool + ParticipationDistributed`. |
| `ParticipationDistributed` | Cumulative amount paid from `ParticipationRewardPool` to validators/delegators. | Already inside `liquid`; not a separate supply bucket. |

Non-aliasing rules:

1. `LegacyRewardPool` and `ParticipationRewardPool` are two distinct storage
   fields with distinct semantics.
2. `RewardPool` is renamed to `LegacyRewardPool`; it is not kept as a second
   independent balance.
3. `reward_pool` in query views is a deprecated alias of `legacy_reward_pool`.
   It is never an alias of `participation_reward_pool`.
4. No migration path sets `ParticipationReleased`, `ParticipationDistributed` or
   `ParticipationRewardPool` from a legacy balance.
5. No distribution path draws from `LegacyRewardPool`.
6. A legacy balance is not "reclassified", "converted", "swept" or "reused" as
   participation funds. Any future return or burn is a separate, explicitly
   approved action with its own evidence.

---

## 2. Current state facts

- `StakingState.RewardPool` is a general pool
  (`node/internal/ledger/staking.go:228`).
- `TxFundRewards` debits any liquid sender and credits `RewardPool`; it records
  no contributor or source (`node/internal/ledger/tx.go:514,768`).
- `DistributeRewards` distributes the whole `RewardPool`
  (`node/internal/ledger/staking.go:674-748`).
- `State.checkInvariantsWithApprovals` counts one `RewardPool` in the supply
  equation (`node/internal/ledger/staking.go:1139,1142-1146`).
- `SupplyView` reports `reward_pool` (`node/internal/ledger/state.go:668`).
- There is no contributor-level data. Pro-rata return to original funders is
  impossible without a separate accounting reconstruction.
- `MigrateStateBytes` supports only the single previous schema version
  (`node/internal/ledger/migrate.go:54-55`).
- `MigrateStateFile` creates a `.v<from>.bak` with `O_EXCL`, writes output
  atomically and refuses to overwrite (`migrate.go:166-221`).
- `RestoreStateFile` validates a backup and writes an unchanged copy to a new
  path; it does not overwrite live state (`migrate.go:315-343`).
- `docs/UPGRADE-ROLLBACK.md` states that app state alone is not a rollback and
  that a rolled-back signer can double-sign.

---

## 3. Migration principles

1. **Never silently reclassify.** A non-zero legacy pool is not participation
   funds and is not moved into participation accounting.
2. **Fail closed by default.** Unknown, ambiguous, malformed or unapproved state
   blocks migration and leaves the original untouched.
3. **Evidence, not a flag.** A local operator flag is not evidence. A
   classification requires independently verifiable, signed evidence bound to
   the pre-migration state and the exact amount.
4. **One canonical accounting model.** Each base unit is in exactly one supply
   bucket. Aliases are views, not second balances.
5. **Atomic and reversible.** A failed migration produces no output and no
   partial state. The original and its backup remain.
6. **Whole-home rollback.** App state alone is not a rollback. A restore covers
   the block store, WAL, signer watermark, config and keys.
7. **Version chain.** Every supported source version migrates through explicit,
   tested steps. No ad-hoc migration.
8. **No participation release.** This migration creates a zero-release
   participation state. It does not release, distribute or activate anything.

---

## 4. Exact accounting model

### 4.1 Canonical buckets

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

Counters, not buckets:

```text
participation_released      = cumulative reserve -> pool
participation_distributed   = cumulative pool -> liquid
```

Views, not buckets:

```text
locked       = participation_reserved
reward_pool  = legacy_reward_pool   (deprecated alias)
```

### 4.2 Exact supply equation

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

This is the only supply equation. It replaces the old equation that used
`locked = a.Total` and `reward_pool`
(`node/internal/ledger/staking.go:1131,1139,1142-1146`). It MUST NOT contain both
`locked` and `participation_reserved`, both `reward_pool` and
`legacy_reward_pool`, or `participation_distributed` as a separate term.

### 4.3 Participation equations

```text
participation_reserved = ParticipationTotal - participation_released
participation_released = participation_reward_pool + participation_distributed
0 <= participation_released <= ParticipationTotal
0 <= participation_distributed <= participation_released
participation_reward_pool >= 0
legacy_reward_pool >= 0
```

`participation_distributed` is already inside `liquid`. Adding it again would
double count. `participation_released` is represented by the pool plus the
distributed amount; adding it again would double count.

### 4.4 Why each double count is rejected

| Double count | Symptom | Rule that prevents it |
|---|---|---|
| `locked` (old `a.Total`) plus `participation_reserved` | Supply exceeds `MaxSupply` after the first release; `FinalizeBlock` halts | Replace `locked` with `participation_reserved`; `locked` is only a view alias. |
| `participation_distributed` plus `liquid` | Supply exceeds `MaxSupply` after distribution | `participation_distributed` is a counter inside `liquid`, never a separate term. |
| `reward_pool` plus `legacy_reward_pool` | The same legacy balance is counted twice or diverges | One storage field; `reward_pool` is a view alias of `legacy_reward_pool`. |
| `participation_released` plus `participation_reward_pool` | Released funds are counted twice | `participation_released` is a counter; the pool is the bucket. |
| `legacy_reward_pool` inside `participation_released` | Legacy funds become participation | Explicit invariant A7 and distribution isolation. |

### 4.5 Conservation transitions

| Action | Debit | Credit | Sum change |
|---|---|---|---|
| Participation release `R` | `participation_reserved` | `participation_reward_pool`; `participation_released` counter | 0 |
| Participation distribution `D` | `participation_reward_pool` | `liquid`; `participation_distributed` counter | 0 |
| Legacy return `X` (separate approval) | `legacy_reward_pool` | `liquid` | 0 |
| Legacy burn `X` (separate approval) | `legacy_reward_pool` | `burned` | 0 |
| Fee `F` | sender liquid | treasury liquid | 0 |
| Slash to burn `S` | bonded/unbonding | `burned` | 0 |
| Slash to treasury `S` | bonded/unbonding | treasury liquid | 0 |
| Treasury bond `B` | treasury liquid | `bonded` | 0 |
| Unbond `U` | `bonded` | `unbonding` | 0 |

No transition changes `MaxSupply`. No transition moves legacy funds into
participation.

### 4.6 Migration accounting equation

Let `old_pool` be the pre-migration `StakingState.RewardPool` and
`new_legacy` the post-migration `LegacyRewardPool`. Let
`new_participation_pool` be the post-migration participation pool, which MUST
start at zero.

Required:

```text
new_legacy + new_participation_pool == old_pool
new_participation_pool == 0
new_legacy == old_pool
participation_released == 0
participation_distributed == 0
```

The first equation is the general form for future migrations; at the first D12
migration it reduces to `new_legacy == old_pool`. A mismatch fails closed.

---

## 5. Classification evidence

### 5.1 Policy prerequisite

A non-zero legacy pool is classified only if **both** conditions hold:

1. an independently verifiable evidence object verifies; and
2. an explicitly approved classification policy authorizes the classification.

Neither condition alone is sufficient. The policy is `PENDING(FD-09)`. The
destination is fixed to `LegacyRewardPool`; any other destination is rejected.
A return or burn is a separate decision (`FD-10`).

### 5.2 Evidence format

The evidence is a canonical, signed object. It MUST bind:

```text
evidence_version        string
decision_id             string
chain_id                string
network_id              string
pre_migration_state_sha256 string
legacy_amount           canonical decimal string
source_bucket           "staking.reward_pool"
destination_bucket      "staking.legacy_reward_pool"
migration_tool_version  string
created_at_height       uint64
authority_role          string
signer_set_hash         string
signatures              []{public_key, signature}
```

Rules:

1. The canonical encoding follows the same length-prefixed rules as the U2 plan
   (section 3.2 of the design specification). No concatenation ambiguity.
2. `legacy_amount` uses the canonical decimal rules: digits only, no leading
   zero unless `"0"`, at most 40 characters, no sign.
3. `pre_migration_state_sha256` is the SHA-256 of the exact pre-migration state
   bytes that the operator is migrating.
4. `source_bucket` MUST be the legacy general pool. `destination_bucket` MUST be
   `staking.legacy_reward_pool`.
5. The signatures MUST satisfy the approved migration threshold. The threshold,
   identities and custodian policy are `PENDING(FD-02, FD-09)`.
6. The decision ID MUST be in the approved decision registry or the signed
   release manifest.
7. The evidence hash is recorded in state and in the
   `legacy_reward_pool_classified` event.

### 5.3 Verification procedure

Before any state mutation:

1. Read the exact pre-migration bytes; compute SHA-256.
2. Verify the evidence signature set against the approved migration authority.
3. Verify `decision_id` is approved.
4. Verify `chain_id` and `network_id` match the state.
5. Verify `pre_migration_state_sha256` matches.
6. Verify `legacy_amount` equals the parsed `RewardPool` exactly.
7. Verify `source_bucket` and `destination_bucket` exactly.
8. Verify `new_legacy + new_participation_pool == old_pool`.
9. Reject if any check fails.

A local flag may point to the evidence file, but the flag alone is never
sufficient. A flag with no valid evidence fails closed.

### 5.4 Independently verifiable

"Independently verifiable" means a second party can recompute the state hash,
reparse the amount, verify the signatures and compare the decision ID without
trusting the operator's assertion. A screenshot, a chat message, an unsigned
text file or an operator-controlled boolean is not evidence.

---

## 6. Fail-closed rules

Migration MUST fail closed, leaving the original untouched, on any of:

| Condition | Result |
|---|---|
| `RewardPool == 0` | Proceed; legacy = 0, participation pool = 0, released = 0, distributed = 0. |
| `RewardPool > 0` with no evidence | Fail closed. |
| `RewardPool > 0` with invalid signature, decision, chain, state hash or amount | Fail closed. |
| `RewardPool` negative, empty, non-decimal, over-length or leading-zero ambiguous | Fail closed. |
| `new_legacy + new_participation_pool != old_pool` | Fail closed. |
| `ParticipationReleased` or `ParticipationDistributed` derived from legacy | Reject. |
| `DistributeRewards` would use the legacy pool | Reject. |
| Pending participation plan at migration without an approved policy | Reject. |
| Unknown schema version | Reject. |
| Output path exists or backup path exists | Refuse to overwrite. |
| Invariant failure after transformation | No output; original untouched. |
| Crash or I/O error during write | No partial output; original untouched. |
| Evidence file missing, unreadable or malformed | Fail closed. |
| Chain/network mismatch | Fail closed. |
| Amount canonicalization changes the value | Fail closed. |

"Ambiguous" includes a value that parses but is not in canonical form, a value
that could be interpreted as either the legacy pool or participation funds, or a
state that contains both an old `RewardPool` and a new `LegacyRewardPool` field.

---

## 7. `TxFundRewards` treatment and distribution isolation

### 7.1 Options

The founder must choose one (`FD-14`). This plan does not choose.

| Option | Behavior | Consequence |
|---|---|---|
| `deprecate_reject` | `TxFundRewards` is rejected after migration. | Legacy pool is frozen; no new legacy funding; old clients fail safely. Recommended if the pool is intended to stay frozen. |
| `retain_legacy_only` | `TxFundRewards` credits only `LegacyRewardPool`, never `ParticipationRewardPool`. | Legacy funding remains possible but is never distributed as participation. Requires a clear client deprecation notice. |
| `return_or_burn` | A separate approved action returns or burns the legacy pool; `TxFundRewards` is then deprecated. | Irreversible or ownership-changing; requires explicit founder approval and evidence. |

### 7.2 Mandatory isolation rules

Regardless of the option:

1. `TxFundRewards` MUST NOT credit `ParticipationRewardPool`.
2. `TxFundRewards` MUST NOT increase `ParticipationReleased` or
   `ParticipationDistributed`.
3. `DistributeRewards` MUST draw only from `ParticipationRewardPool`.
4. `DistributeRewards` MUST NOT draw from `LegacyRewardPool`.
5. `DistributeRewards` MUST increment `ParticipationDistributed` by the amount
   actually paid and leave dust in the participation pool.
6. A legacy balance MUST NOT be distributed as validator or participation
   rewards.
7. Old clients that submit `stake_fund_rewards` MUST either fail safely or
   credit only the legacy pool, never participation.
8. A transaction type change MUST use a new signing domain or a versioned
   transaction shape; `SVC-TX/2` semantics MUST NOT change silently.

### 7.3 Contributor and return limitation

`TxFundRewards` records no contributor. A pro-rata return to original funders is
not possible from current data. Any return requires a separate accounting
reconstruction and an explicit founder decision. This plan does not approve a
return.

---

## 8. Atomic migration algorithm

```text
1. Read the state file bytes.
2. Probe schema_version.
3. If current version: verify invariants and return byte-identical bytes.
4. If unsupported version: fail closed.
5. For each step from source to target:
   a. Decode with strict unknown-field rejection for that version.
   b. Transform in memory only.
   c. Validate the target-version invariants, including the exact supply
      equation and the participation equations.
   d. Encode canonical JSON.
6. Before writing output:
   a. Create `.v<from>.bak` with O_EXCL. If it exists, refuse.
   b. Write the output to a temporary file in the same directory.
   c. fsync the temporary file.
   d. Atomic rename to the output path. Refuse to overwrite an existing output.
   e. fsync the directory.
7. On any error before the rename: remove the temporary file, leave the original
   and the backup untouched.
8. After the rename: re-read the output, verify the schema, hash and invariants.
9. Record the migration event and the evidence hash.
```

The existing `MigrateStateFile` already uses a backup with `O_EXCL` and an
atomic write (`migrate.go:166-221`). The implementation MUST extend it to the
version chain and MUST preserve the no-overwrite rule. It MUST NOT weaken the
existing atomicity.

### 8.1 Deterministic output

The canonical JSON encoder MUST sort map keys and normalize optional fields, as
the current state writer does. The same input and tool version MUST produce
byte-identical output on every node. A non-deterministic migration is a
consensus risk.

### 8.2 Current-version byte identity

Migrating a state that is already at the current version MUST return the input
bytes unchanged (after verification), not a re-encoded copy. This is required so
that a no-op migration cannot change the app hash.

---

## 9. Backup and restore: all relevant durable state

### 9.1 What a backup covers

| Item | Why |
|---|---|
| App state file | The migrated ledger. |
| `.v<from>.bak` | Pre-migration app state. |
| CometBFT block store | Blocks later than the app state can exist. |
| CometBFT state database | Consensus state. |
| CometBFT WAL | Uncommitted consensus messages. |
| `priv_validator_state.json` | Signer watermark; prevents double-signing. |
| Validator key material | In its approved custody boundary; never copied to an untrusted host. |
| Node key and config | Network identity and peers. |
| Genesis file and SHA-256 | Chain identity. |
| Migration evidence and checksums | Audit and reproducibility. |
| Logs | Incident reconstruction. |

App state alone is not a rollback. This is already stated in
`docs/UPGRADE-ROLLBACK.md`.

### 9.2 Restore rules

1. Stop the node before restoring.
2. Restore to a new path; never overwrite live state in place.
3. Verify checksums and file modes (`0600`/`0700`).
4. Reconcile the app state height with the block store and WAL.
5. Verify the signer watermark. If the watermark is ahead of the restore point,
   do not sign; escalate.
6. Run `CheckCommittedInvariants` and the plan/approval self-check before
   starting consensus.
7. If any validator signed a later height, a rollback is a forward-fix, not a
   downgrade.
8. Preserve the backup and the snapshot until the incident is closed.

### 9.3 Crash consistency

Test a crash at each of: before backup, after backup before output, during
output write, after rename before verification, and after verification before
commit. In every case, either the original state or a fully verified output
exists; no partial state is accepted.

---

## 10. Schema-version chain coordinated with dual-funding

### 10.1 Current chain

```text
v1 -> v2   supported (unbonding creation heights)
v2 -> v3   not supported today
v3 -> v4   not supported today
```

### 10.2 Required registry

`MigrateStateBytes` MUST become a registry of explicit steps:

```text
migrations = {
  1: migrateV1ToV2,
  2: migrateV2ToV3,
  3: migrateV3ToV4,
  ...
}
```

`MigrateStateBytes` MUST apply every step from the source version to the current
version, validating after each step. `VerifyStateBytes` MUST accept every
supported version and report the source version. The current version MUST be
byte-identical.

### 10.3 D12 versus dual-funding order

The order is a founder decision (`FD-13`). This plan does not choose. The viable
orders are:

| Order | v3 | v4 | Implication |
|---|---|---|---|
| D12 first | D12 participation and legacy fields | dual-funding fields | The D12 migration handles v2. The dual-funding migration handles v3 with D12 fields. |
| Dual-funding first | dual-funding fields | D12 participation and legacy fields | The dual-funding migration handles v2. The D12 migration handles v3 with dual-funding fields. |
| Combined | D12 plus dual-funding | — | Simpler chain, larger blast radius, couples two founder decisions. |

For every order:

1. Each step MUST have tests from every supported source version.
2. Combined invariants MUST be defined for the intermediate and final versions.
3. D12 and dual-funding buckets MUST remain separate. Treasury-owned bond
   principal is not a participation reward and is not in
   `ParticipationRewardPool`.
4. A state produced by one order MUST NOT be decodable as the other order.
5. The signed manifest MUST name the schema version and the migration order.

### 10.4 Required test paths

```text
v1 -> v2 -> v3 -> v4
v2 -> v3 -> v4
v3 -> v4
v4 -> v4 (byte-identical)
unknown -> reject
```

The test fixtures must cover: zero legacy pool, non-zero classified legacy
pool, non-zero unclassified legacy pool, malformed amounts, pending plan,
unknown schema, output conflict, backup conflict and crash injection.

---

## 11. Compatibility and version gates

The binary MUST enforce:

1. **Schema gate:** refuse to load an unknown `SchemaVersion`.
2. **Migration gate:** refuse to migrate from an unsupported source version.
3. **Plan gate:** refuse to start with an unsupported participation plan format
   or curve.
4. **Evidence gate:** refuse a non-zero legacy pool without valid classification
   evidence.
5. **Manifest gate:** the signed release manifest names the schema version, plan
   hash, binary hash, genesis hash, halt height and migration order.
6. **Minimum binary version:** the manifest names the minimum binary; an older
   binary refuses the new state.
7. **Old-client gate:** `stake_fund_rewards` either fails safely or credits only
   the legacy pool; it never credits participation.
8. **Query gate:** `SupplyView` and `StakingView` expose the new buckets and
   deprecated aliases with documented semantics.

The exact version numbers, halt height and minimum binary version are
`PENDING(FD-16)`. They are not chosen here.

---

## 12. Staged rollout

| Stage | Work | Gate | Status |
|---|---|---|---|
| 0 | Record founder mechanism decisions (classification policy, order, `TxFundRewards`, evidence authority). | Founder approval; no code. | `PENDING` |
| 1 | Implement the migration registry and v1→v2→v3→v4 chain. | Migration tests; current version byte-identical. | Not started |
| 2 | Add D12 state, zero-release default and legacy field rename. | D12 invariants; fail-closed tests. | Not started |
| 3 | Add classification evidence verification. | Evidence tests; malformed evidence fails closed. | Not started |
| 4 | Add the participation plan, authority, state machine and release executor. | Authority, ordering, release and cap tests. | Not started |
| 5 | Add dual-funding fields, if approved, in the chosen order. | Combined invariants; no cross-contamination. | Not started |
| 6 | Devnet rehearsal. | Full lifecycle, restart, crash and rollback tests. | Not started |
| 7 | Testnet rehearsal with the exact binary, genesis and plan. | Independent operator evidence. | Not started |
| 8 | External audit. | Critical/High findings closed or explicitly accepted. | Not engaged |
| 9 | Signed release manifest, coordinated halt and upgrade. | Independent verification; founder GO. | Not started |
| 10 | Activation decision. | Separate founder authorization; zero release until then. | Not started |

No stage authorizes production keys, genesis, signatures, deployment, public
endpoints or Mainnet launch.

---

## 13. Testable acceptance criteria (migration-specific)

| ID | Criterion |
|---|---|
| M-01 | A zero legacy pool migrates with `legacy = 0`, participation pool = 0, released = 0, distributed = 0. |
| M-02 | A non-zero legacy pool without valid evidence fails closed and the original is byte-identical. |
| M-03 | Valid evidence binds decision ID, chain/network, pre-migration state hash, exact amount and `legacy_reward_pool`; a mismatch fails closed. |
| M-04 | A malformed, negative, empty, over-length or leading-zero amount fails closed. |
| M-05 | `new_legacy + new_participation_pool == old_pool` is enforced; a mismatch fails closed. |
| M-06 | `ParticipationReleased` and `ParticipationDistributed` are never derived from legacy. |
| M-07 | `DistributeRewards` never draws from `LegacyRewardPool`. |
| M-08 | `TxFundRewards` never credits `ParticipationRewardPool`. |
| M-09 | A pending plan at migration is rejected unless an explicit policy is approved. |
| M-10 | An unknown schema is rejected. |
| M-11 | The migration chain supports v1→v2→v3→v4 and the current version is byte-identical. |
| M-12 | Output and backup conflicts are refused; no overwrite. |
| M-13 | A crash at any migration phase leaves the original untouched or a fully verified output. |
| M-14 | A whole-home restore reconciles app state, block store, WAL and signer watermark. |
| M-15 | The exact supply equation holds after migration and after every conservation transition. |
| M-16 | `locked` and `reward_pool` are views, not second buckets, and are not double-counted. |
| M-17 | The chosen D12/dual-funding order has combined invariants and no cross-contamination. |
| M-18 | Treasury-owned bond principal is not in `ParticipationRewardPool` or `ParticipationDistributed`. |

---

## 14. Residual risks

1. The classification policy, evidence authority and threshold are unapproved.
2. The D12-versus-dual-funding order is unapproved.
3. The `TxFundRewards` treatment and any return/burn are unapproved.
4. A non-zero legacy pool can block migration indefinitely if the founder does
   not approve a policy.
5. There is no contributor data, so pro-rata return is impossible without a
   separate reconstruction.
6. A local operator can still attempt a flag-only migration; the verifier must
   reject it, and monitoring must detect the attempt.
7. Whole-home restore is operational and can fail if the block store, WAL or
   signer watermark is omitted.
8. The binary adoption risk from the U2 specification applies equally here.
9. No implementation, executed tests or external audit exists.

---

## 15. Non-claims

This plan does not classify, return, burn, release, distribute or reclassify any
legacy funds. It does not approve a classification policy, evidence authority,
threshold, custodian, migration order, `TxFundRewards` treatment, numeric value,
schema version, halt height, activation or deployment. It does not implement
code, schema, tests, genesis, keys, signatures or a release. It is an internal
design record, not an external audit and not a Mainnet GO.
