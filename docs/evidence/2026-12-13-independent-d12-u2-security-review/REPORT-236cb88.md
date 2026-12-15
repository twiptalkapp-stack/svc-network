# Independent security review — D12 U2 `ParticipationSchedulePlan` and legacy `RewardPool` migration

Status: **INDEPENDENT INTERNAL REVIEW — NO-GO FOR DESIGN READINESS.**
**NO IMPLEMENTATION AUTHORIZED. MAINNET REMAINS NO-GO.**

- **Review task:** fresh-context, read-only independent security review. This is
  a new reviewer task, not the design author context.
- **Reviewed code head:** `236cb8886b29c21395cc600b60b0384bad802b5d`
  (`readiness/f1-f2-ci-2026-12-13`, PR #63 head). The reviewed commit is
  documentation/evidence-only; it changes no protocol code, schema, consensus
  parameter, genesis, key, signature, deployment or release state.
- **Reviewed design evidence:**
  - `docs/evidence/2026-12-13-founder-d12-upgrade-timelock-review/`
    (`D12-UPGRADE-TIMELOCK-REVIEW.md`, `LEGACY-REWARDPOOL-MIGRATION.md`,
    `TEST-MATRIX.md`, `README.md`).
  - `docs/evidence/2026-12-13-founder-d12-option-a-policy/`
    (`DECISION.md`, `TECHNICAL-REVIEW.md`, `README.md`).
  - Prior context: `docs/evidence/2026-12-13-founder-d12-participation-authority/`
    and `docs/evidence/2026-12-13-founder-monetary-policy/`.
- **Scope of this review:** design sufficiency and security readiness only. It
  verifies the design's claims against the current code, identifies concrete
  attack scenarios and mitigations, and states GO/NO-GO. It does not implement,
  approve numeric values, approve authority identities/thresholds, approve a
  migration classification policy, or authorize activation.
- **Independence / audit distinction:** this is an independent internal review,
  not a third-party external audit. No external auditor is engaged. It is not
  an approval of Mainnet, a release, or any production key/signature.

---

## 1. Executive verdict

**NO-GO for design readiness as written.** The proposed U2 architecture — a
narrow, staking-scoped on-chain `ParticipationSchedulePlan` plus an off-chain
signed binary release — is the right direction and should be retained. It is
strictly better than U3/U4 (general upgrade or governance software-upgrade) and
U5 (administrator setter). However, the current specification is **not
implementation-ready** and is **not sufficient** to enforce the founder-approved
Option A policy without a substantial specification redesign.

The legacy `RewardPool` strategy (L1: freeze and isolate as legacy, fail closed
if non-zero and unclassified, never reclassify as participation) is directionally
sound. Its implementation is also **NO-GO** until the classification evidence
format, accounting buckets, schema chain and restore procedure are specified.

**What is preserved and must not be weakened:**

- zero release remains the default;
- destination is fixed to the participation reward pool;
- the schedule is deterministic and bounded by epoch and cumulative caps;
- amendments only through a timelocked protocol upgrade with an exact approved
  schedule hash;
- the pause authority is stop-only and cannot release, redirect or amend;
- the legacy pool is never reclassified as participation;
- no discretionary administrator release key;
- the fixed 10B cap and 6.5B participation allocation are unchanged.

**What blocks design readiness:** the canonical schedule plan/hash is not
defined or stored, the "threshold authority" is not protocol-enforced, the
supply accounting can double count, the proposal/cancel/activation state machine
has block-ordering and validation gaps, the hard-fork/adoption path is not
designed, and the migration classification evidence and version chain are
underspecified. Details follow.

**GO/NO-GO summary**

| Question | Verdict | Basis |
|---|---|---|
| U2 design readiness | **NO-GO** | Findings C1-C6 and H1-H5 |
| Implementation authorization | **NO-GO** | No code, no executed tests, no external audit, founder decisions open |
| Legacy migration implementation | **NO-GO** | Findings C6, H5 and the accounting findings |
| Mainnet / activation | **NO-GO** | All of the above; E1 external audit not engaged |
| Continue design work on U2 | **GO** | Narrow scope is sound; redesign the specification, not the architecture |
| U1 operational fallback | **Conditional only** | Not protocol-enforced; must be recorded as an explicit exception, not as Option A compliance |
| PR #63 | **Keep open and draft; no merge** | Current state; this review does not change it |
| External audit | **Required before activation** | Not engaged; this review is not an audit |

---

## 2. What the design proposes

The design proposes U2:

- Add participation schedule state to the ledger (`Active...Hash`,
  `Pending...Hash`, activation/timelock/proposal heights, canceled/executed
  flags, pause flag, last released epoch, released/distributed/pool amounts,
  legacy pool).
- Add authority-authorized propose/cancel transactions and a pause-only
  transaction, plus a timelocked unpause.
- Activate the pending schedule at an activation height; do not release at
  activation; release at due epochs under per-epoch and cumulative caps.
- Separate schedule authority, pause authority and treasury custody.
- Use new signing domains for schedule and pause transactions.
- Freeze a legacy general `RewardPool` into `LegacyRewardPool`; start
  `ParticipationRewardPool` at zero; fail closed on a non-zero unclassified
  legacy balance; never reclassify legacy funds as participation.
- Sequence the D12 state change with the dual-funding schema bump.

This review accepts the architectural direction and tests whether the
specification is complete enough to implement safely.

---

## 3. Verification of the design's current-code claims

The design's factual claims about the current code were checked directly. They
are accurate, with two important qualifications noted below.

| Design claim | Verified? | Current code reference |
|---|---|---|
| No general on-chain protocol-upgrade module | Yes | No upgrade module in `node/internal/ledger`; governance is text-only. |
| Governance accepts only text proposals | Yes | `node/internal/ledger/governance.go:550` rejects non-text payloads. |
| Governance is disabled by default | Yes | `node/internal/governance/params.go` `Disabled()` and fail-closed `Validate()`. |
| `KindSoftwareUpgrade` exists but is not executable | Yes | `node/internal/governance/proposal.go`; ledger text-only gate. |
| Schema is 2; previous is 1 | Yes | `node/internal/ledger/state.go:19-20`. |
| Migration supports only the single previous version | Yes | `node/internal/ledger/migrate.go:54-55`. |
| `RewardPool` is a general pool | Yes | `node/internal/ledger/staking.go:228`. |
| `TxFundRewards` debits any liquid sender and credits `RewardPool` | Yes | `node/internal/ledger/tx.go:514,768`. |
| `TxFundRewards` records no contributors | Yes | No contributor field or source record. |
| `DistributeRewards` distributes the whole pool | Yes | `node/internal/ledger/staking.go:674-748`. |
| Participation is `KindLocked` with no release path | Yes | `state.go` allocation validation; `Claimable` returns zero for non-vesting. |
| Invariants count the full locked participation total and one `RewardPool` | Yes | `node/internal/ledger/staking.go:1131,1139,1142-1146`. |
| `SupplyView` reports `locked = a.Total` and `reward_pool` | Yes | `node/internal/ledger/state.go:647,655,668`. |
| No expiry field in current transaction signing bytes | Yes | `node/internal/ledger/tx.go:158-193`; `Tx` has no expiry field. |
| Domains are `SVC-TX/1`, `SVC-TX/2`, `SVC-TX/3` | Yes | `node/internal/ledger/tx.go:44-50`. |
| Mainnet manifest threshold is off-chain, not on-chain | Yes | `node/internal/mainnet/auth.go:83` verifies a manifest envelope. |
| Old binaries reject unknown state fields | Yes | `state.go:717` uses `DisallowUnknownFields()`. |

**Qualification 1.** The design says old binaries "reject unknown active
schedule hashes and must not release." In practice an old binary cannot load a
new-schema state at all because of `DisallowUnknownFields()`. That is safe
(fail-closed) but it is a hard fork, not a rolling upgrade. See C5.

**Qualification 2.** The design's state list does not contain the schedule
parameters (start epoch, epoch length, per-epoch cap, total cap, end condition,
curve). The hash is stored, but the release hook needs the parameters. The
design does not say whether they are on-chain data or compiled into the binary.
See C1.

---

## 4. Findings

Severity definitions used here:

- **Critical:** design-blocking; implementation before resolution would create
  an unsafe or unenforceable system.
- **High:** must be resolved before implementation; may be a specification or
  operational gap rather than a code defect.
- **Medium:** should be resolved before activation; can be handled in a v2
  specification.
- **Low:** documentation/process/test hygiene.

### C1 — Critical: canonical schedule plan and hash are underspecified; hash-only state cannot enforce the schedule

**Issue.** U2 stores `ActiveParticipationScheduleHash` and
`PendingParticipationScheduleHash` but the state list in
`D12-UPGRADE-TIMELOCK-REVIEW.md` §4.1 does not store the schedule parameters
that the release hook must use: start epoch, epoch length, per-epoch cap, total
cap, end condition, curve. The design says the hash "binds the canonical
schedule" but does not define the canonical encoding, field order, version tag,
decimal normalization, chain/network binding, or how a binary maps a hash to
parameters. The Option A technical review §3 correctly requires canonical
encoding but supplies no specification. The existing `GovernanceParamsHash`
(`node/internal/ledger/governance.go:145-160`) already demonstrates the needed
pattern: version tag, length-prefixed fields, explicit bool/uint encodings. U2
does not reuse or extend it.

**Concrete attack scenarios.**

1. **Concatenation ambiguity.** If fields are concatenated without length
   prefixes, `start=1, length=23` and `start=12, length=3` can produce the same
   bytes. An approver signs hash H for one schedule; the chain interprets H as a
   different effective schedule.
2. **Decimal ambiguity.** `parseAmount` (`node/internal/ledger/amount.go:12`)
   accepts leading zeros. `per_epoch_cap="01"` and `"1"` are the same amount but
   different raw strings. If the hash covers raw strings, the approved hash and
   the executed schedule can diverge; if the binary canonicalizes but the
   approver does not, the same confusion occurs socially.
3. **Hash-only state / compiled constants.** If the binary compiles the
   schedule and stores only a hash, a binary update can change the constants
   without changing the hash, or a hash can be accepted that the binary does not
   actually implement. The release hook then uses values that were never
   approved.
4. **Cross-network approval reuse.** A hash approved for a testnet schedule can
   be confused with a mainnet schedule. `chain_id` in the transaction prevents
   transaction replay, but it does not bind the schedule approval itself.

**Impact.** The founder-approved "exact schedule hash" is not verifiable, and
the protocol cannot prove that the executed schedule equals the approved
schedule. This defeats the core Option A control.

**Mitigation.** Define a versioned canonical plan:

- domain tag, e.g. `svc-participation-schedule-v1`;
- length-prefixed fields (or the existing canonical encoder pattern);
- canonical decimal normalization (parse then format; reject non-canonical
  input);
- bind `chain_id`, `network_id`, `denom`, allocation ID, fixed destination,
  total cap, start/end condition, epoch length, per-epoch cap, curve ID and
  curve parameters, and a plan version;
- store the canonical plan (or canonical bytes) on-chain, not only the hash;
- derive and re-check the hash from the stored plan at propose and activation;
- include the hash in the activation/release events and in the app hash;
- if any compiled constants remain, add a startup self-check that the binary's
  constants match the active hash.

This review does not approve numeric values or a specific hash. It requires the
representation and verification rules to be specified before implementation.

### C2 — Critical: the "threshold authority" is not protocol-enforced, and founder approval is not bound on-chain

**Issue.** The design says schedule/pause transactions are "authority-authorized"
and the threat model claims "Threshold authority" as a mitigation. But the
design adds no authority-set state, no threshold, no multi-signature fields and
no verification function. Current on-chain transactions verify one ed25519
signature per transaction (`node/internal/ledger/tx.go`), and
`node/internal/mainnet/auth.go:83` verifies an off-chain manifest threshold, not
an on-chain transaction. The only immutable on-chain approval registry,
`approvedGovernanceDecisions()`, is for governance and is empty. Therefore, if
the schedule authority is a single key, a compromise can propose a malicious
schedule. The timelock and cancellation window are the only defenses, and
cancellation is also authority-authorized — possibly by the same key.

**Concrete attack scenarios.**

1. **Single-key compromise.** A compromised schedule key proposes a malicious
   schedule with an activation just after the minimum timelock. If the same key
   is the cancel authority, it blocks cancellation. If the founder has no
   on-chain veto, the malicious schedule activates. The fixed destination and
   caps limit theft, but the attacker controls the release rate and timing
   within the 6.5B allocation — an economic/governance attack and a denial of
   the founder's policy.
2. **False mitigation.** An operator or auditor reads the threat table, sees
   "Threshold authority," and assumes M-of-N is enforced. It is not. This is a
   security-review failure, not just a documentation issue.
3. **Off-chain approval bypass.** Even if the founder approves a hash off-chain,
   the on-chain authority can propose a different hash. The timelock is the only
   chance to react; if the authority is the only cancel path, the founder cannot
   enforce the approval on-chain.

**Impact.** The stated threat mitigation is not real, and the founder-approved
hash is not cryptographically enforced.

**Mitigation.** Choose one explicit model and document it:

- **(a) On-chain threshold.** Add an authority registry with distinct keys,
  threshold M-of-N, duplicate-key rejection, per-key signatures over the
  canonical schedule/pause bytes, domain/chain binding, and rotation. Add
  invariants that schedule, pause, unpause, treasury and operator key sets are
  disjoint.
- **(b) Single-key with explicit residual risk.** If the founder chooses a
  single founder-controlled key, state that the timelock plus a separate
  founder veto/cancel authority is the only safeguard, and remove the
  "threshold" claim from the threat model. This is a founder decision, not a
  reviewer approval.

Additionally, bind the exact approved schedule hash to an immutable on-chain
approval registry (analogous to `approvedGovernanceDecisions`) or to the signed
release manifest, so the authority can only propose an approved hash. This
review does not approve any identity, threshold or custodian.

### C3 — Critical: accounting and supply conservation are ambiguous and risk double counting

**Issue.** Current `State.checkInvariantsWithApprovals` computes
`locked = a.Total` for `KindLocked` (`node/internal/ledger/staking.go:1131`) and
`rewardPool = s.Staking.RewardPool` (`:1139`), then sums
`liquid + vesting + locked + bonded + unbonding + rewardPool + burned`
(`:1142-1146`). `SupplyView` similarly reports `locked = a.Total` and
`reward_pool` (`node/internal/ledger/state.go:647,655,668`). The design adds
`ParticipationReserved = ParticipationTotal - ParticipationReleased`,
`ParticipationRewardPool`, `ParticipationDistributed` and `LegacyRewardPool`, and
says invariants include `participation_reserved + participation_reward_pool +
legacy_reward_pool`.

There are three concrete ambiguities:

1. If `locked` remains `a.Total` (6.5B) while `participation_reserved` is also
   counted, released amounts are double counted.
2. If `ParticipationDistributed` is added to the supply equation while
   distributed rewards are already in `liquid`, they are double counted.
3. If `RewardPool` is kept as a "legacy alias" and `LegacyRewardPool` is added,
   the same balance can be counted twice or diverge between the two fields.

**Concrete attack scenarios.**

1. **First-release halt.** After a release R, `locked` is still 6.5B and
   `participation_pool` is R. The supply equation sees `6.5B + R + ...`, exceeds
   `MaxSupply`, `CheckCommittedInvariants` fails, `FinalizeBlock` returns an
   error (`node/internal/app/app.go:239-241`), and the chain halts at the first
   release.
2. **Under-count / over-release.** If the implementer "fixes" the halt by
   excluding `participation_pool` from the equation, released funds disappear
   from supply accounting and the cap check can be bypassed.
3. **Legacy alias abuse.** If `RewardPool` and `LegacyRewardPool` are aliases,
   `DistributeRewards` can pay legacy funds as participation, violating the
   founder policy, or the same balance can be counted twice.

**Impact.** A deterministic chain halt at the first release, or a supply
accounting error that permits over-release or misclassification. This is a
design-blocking accounting ambiguity, not a cosmetic issue.

**Mitigation.** Define one canonical bucket set and one exact equation:

- `participation_reserved = 6.5B - participation_released`;
- `participation_reward_pool` is the current balance;
- `participation_distributed` is cumulative and is already inside `liquid`;
- `legacy_reward_pool` is a separate balance, never inside
  `participation_released`;
- supply equation:
  `liquid + vesting_unclaimed + participation_reserved +
  participation_reward_pool + bonded + unbonding + burned == MaxSupply`;
- do **not** add `participation_distributed` separately;
- `participation_released == participation_reward_pool +
  participation_distributed`;
- remove `locked`/`reward_pool` from the equation or define them as strict
  aliases with an invariant that they are zero/consistent;
- update `SupplyView`, `StakingView`, CLI/query tests and every existing test
  that asserts `locked` or `reward_pool`;
- add tests for release, distribution, rounding dust, legacy separation, fees,
  slashing and treasury bonds.

This review does not approve the final equation; it requires exactly one
equation and executed tests.

### C4 — Critical: proposal/cancel/activation state machine has block-ordering and validation gaps

**Issue.** `FinalizeBlock` executes transactions (`node/internal/app/app.go:205-220`)
before `EndBlockStaking` (`:224`). If activation is implemented in
`EndBlockStaking`, a cancel transaction at the activation height executes first
and can cancel a plan at the moment it should activate, contradicting "Cancel is
invalid at or after activation." A pause/unpause transaction at the activation
height also executes before activation. The design says "do not release at
activation; release begins only at the next due epoch," but if activation and
release are in the same `EndBlockStaking`, the release hook can release in the
same block unless it explicitly skips. `PendingScheduleProposedAtHeight` is
listed but not defined as protocol-set; if it is transaction-supplied, a
proposer can backdate it and shorten the timelock. No checked-overflow rule is
specified for `PendingScheduleActivationHeight` or
`PendingScheduleTimelockEndHeight`. There is no pending-plan expiry/replacement,
no `PendingScheduleID`/version, and no pending unpause state
(`ParticipationPaused` is only a bool).

**Concrete attack scenarios.**

1. **Cancel at activation height.** The authority (or a compromised key)
   submits cancel in the block at `activationHeight`. Transactions run before
   `EndBlockStaking`, so the cancel wins and the timelock is defeated.
2. **Backdated proposal.** If `proposedAt` is transaction-supplied, the
   proposer sets it to zero and `activation` to a small height, bypassing the
   minimum delay.
3. **Overflow activation.** `activation = proposedAt + delay` overflows to a low
   height, causing immediate activation.
4. **Same-block release.** Activation at a due epoch releases and distributes in
   the activation block, contradicting the stated "next due epoch" rule and
   potentially surprising the founder/operators.
5. **Pending-plan occupancy.** A far-future pending plan blocks new proposals;
   if the authority key is lost, there is no cancel path.

**Impact.** Timelock bypass, activation/cancellation races, premature release, or
an uncancelable pending plan. Any of these undermines the Option A controls.

**Mitigation.** Specify an explicit state machine and phase ordering:

- process activation in `BeginBlock` before transactions, or reject cancel when
  `height >= activationHeight` regardless of hook order;
- set `proposedAt` from the consensus height, not from the transaction;
- derive `timelockEnd = proposedAt + delay` with checked arithmetic;
- require `activation >= timelockEnd` and `activation >= proposedAt + minDelay`;
- skip release on the activation block and set `lastReleasedEpoch`
  deterministically;
- add a pending-plan expiry/replacement rule and a `PendingScheduleID`/version;
- add pending unpause state or make unpause protocol-upgrade-only;
- validate all fields at propose and activation;
- add ordering tests at the exact activation height (cancel, pause, unpause,
  propose, release).

### C5 — Critical: hard-fork compatibility and node-operator adoption are not designed

**Issue.** `decodeStateWithApprovals` uses `DisallowUnknownFields()`
(`node/internal/ledger/state.go:717`), so an old v2 binary cannot load a v3
state with new fields. `MigrateStateBytes` accepts only
`PreviousSchemaVersion` (`node/internal/ledger/migrate.go:54-55`).
`docs/UPGRADE-ROLLBACK.md` already states that mixed versions can diverge and
every validator must upgrade together. The design says old binaries "must reject
unknown active schedule hashes and must not release" and "if the running binary
does not support the active hash, fail closed," but it defines no binary version
gate, no coordinated halt height, no operator adoption threshold, and no
testnet rehearsal. It also does not resolve whether schedules are compiled per
binary or generic on-chain data: "binary supports the active hash" implies a
compiled registry, while the proposed state fields imply on-chain data.

**Concrete attack/operational scenarios.**

1. **Minority non-adoption.** Some operators do not upgrade. At the first v3
   block they halt or produce a different app hash. The chain stalls or forks.
2. **Malicious minority.** A modified binary ignores caps or release rules. With
   more than one-third it can halt/fork; with more than two-thirds it can
   finalize a divergent history (supply invariants may still catch over-release,
   but only if the divergent binary runs the same invariants).
3. **Bad activation.** A bad schedule activates and the release hook panics or
   fails an invariant. The chain halts at the due epoch and requires another
   hard fork to recover.
4. **Ambiguous support model.** If the binary compiles schedules, a new schedule
   needs a new binary; if the binary is generic, "unsupported hash" means only a
   schema/feature gap. The current design conflates the two.

**Impact.** Liveness failure, chain split, or an unrecoverable bad activation.
The design's "the chain cannot force node operators to install a new binary"
residual risk is acknowledged but not mitigated.

**Mitigation.** Pick one model (recommended: canonical on-chain plan plus a
generic bounded executor; no per-schedule binary). Add:

- a minimum binary/schema version gate;
- a coordinated halt height and a signed release manifest that binds the
  schedule hash and binary hash;
- a supermajority operator signal and a testnet rehearsal;
- a whole-home snapshot/rollback runbook (see H4);
- a startup self-check that the binary supports the active schema/hash.

If per-schedule binaries are chosen, add a hash-to-plan registry, a propose-time
check that the current and next binary support the hash, and a coordinated
upgrade height. This review does not approve a version number or halt height.

### C6 — Critical: legacy `RewardPool` classification evidence and schema chain are underspecified

**Issue.** `MigrateStateBytes` supports only v1 to v2
(`node/internal/ledger/migrate.go:54-55`); `SchemaVersion` is 2 and
`PreviousSchemaVersion` is 1 (`node/internal/ledger/state.go:19-20`). The
migration algorithm in `LEGACY-REWARDPOOL-MIGRATION.md` reads v2 and sets v3,
but the test matrix includes `TestMigrationV1ToV3`; no version-chain
implementation exists. The "explicit migration classification flag or signed
migration evidence" has no format, authority, or binding to the pre-migration
state hash, exact legacy amount, chain ID or decision ID. A local operator flag
is not evidence. `MigrateStateFile` backs up only the app state
(`migrate.go:166-221`); `RestoreStateFile` writes an unchanged backup
(`:315-343`); `docs/UPGRADE-ROLLBACK.md` says app state alone is not a rollback.
The Option A technical review §10 says "one versioned migration is safer than
two," while `TEST-MATRIX.md` phase 5 says dual-funding is a separate migration.
`TestMigrationRejectsPendingSchedulePlanWithoutPolicy` presupposes a v3 source
with D12 fields, but the algorithm migrates v2 to v3; the source version is
unclear.

**Concrete attack/operational scenarios.**

1. **Flag-only misclassification.** A malicious or mistaken operator sets the
   classification flag and moves a large general pool into `LegacyRewardPool`.
   If a later return/burn action is approved, the wrong ownership may be
   assumed.
2. **Migration deadlock.** A non-zero unclassified pool blocks migration. If the
   founder cannot decide the classification policy, the network cannot migrate.
3. **Ad-hoc v1 migration.** An operator at v1 cannot use the supported path and
   runs an ad-hoc migration that breaks invariants or loses the unbonding
   creation-height fix.
4. **Incomplete restore.** Restoring an app-state backup without the block
   store, WAL or signer watermark can cause divergence or double-signing.
5. **D12/dual-funding ordering.** A two-step migration in the wrong order can
   leave a v3 state that the next migration cannot decode, or can double count
   treasury/participation buckets.

**Impact.** Misclassification of funds, migration deadlock, broken invariants,
or an unrecoverable node after restore.

**Mitigation.**

- Define a signed, canonical classification evidence format: decision ID,
  chain ID, pre-migration state hash, exact legacy amount, source bucket,
  destination bucket (`LegacyRewardPool` only), and authority signatures.
- Verify the evidence before migration; fail closed by default.
- Require the founder to approve the classification policy; this review does
  not.
- Implement a migration chain/registry (v1 to v2 to v3, later v4) with tests for
  every source version and byte-identical current version.
- Pick one order for D12 and dual-funding and document it; define combined
  invariants.
- Make `RestoreStateFile` part of a whole-home restore runbook; never overwrite
  live state; preserve `.v<from>.bak`; test crash/backup/output conflicts.

### H1 — High: timelock bounds and pending-plan lifetime are missing

**Issue.** The design only requires `TimelockEnd <= Activation`. There is no
minimum delay, no maximum pending lifetime and no expiry. `proposedAt` is listed
but not protocol-set. A height-based timelock can also elapse without
wall-clock coordination during a halt.

**Attack.** A compromised or mistaken authority proposes a one-block timelock,
or a far-future activation that blocks future proposals. A lost authority key
leaves the pending plan uncancelable. A halt can make a height-based timelock
shorter in real time than operators expect.

**Mitigation.** Enforce a protocol minimum delay (value unapproved), a maximum
pending lifetime/expiry, protocol-set `proposedAt`, checked arithmetic, and a
replacement rule for expired pending plans. Document height vs wall-clock and
add operator alerts. Founder decides the values.

### H2 — High: pause/unpause and emergency behavior are incomplete

**Issue.** `ParticipationPaused` is only a bool; there is no `PausedAtHeight`,
`UnpauseEligibleHeight`, pending unpause or unpause authority. The design says
unpause "requires timelock and approved authority or a protocol upgrade; no
instant unpause," but does not define the state or authority. It also does not
say whether pause stops distribution of already-released funds. The pause
authority cannot unpause, so a compromised pause key can freeze rewards until a
hard fork; if unpause is a transaction, a single unpause key can unpause
instantly unless a timelock state exists.

**Attack.** Pause key compromise causes an indefinite reward freeze (liveness);
pause just before a due epoch denies rewards; pause at activation blocks
releases; if pause also stops distribution, already-released rewards may be
stuck. If the pause and unpause authorities are the same, the "pause-only"
separation is violated; if different, the design must define them.

**Mitigation.** Add explicit pause state (`PausedAtHeight`,
`UnpauseEligibleHeight`, pending unpause or protocol-upgrade-only), define
whether distribution stops, separate pause and unpause authorities, add
monitoring/alerts, and consider a protocol-enforced maximum pause duration or an
emergency unpause path. Ensure pause cannot cancel/delay activation or amend the
schedule. Founder decides identities/thresholds and the unpause path.

### H3 — High: denial-of-service and upgrade-bricking paths

**Issue.** The design mentions `TestNoCatchUpOrBoundedCatchUp` but does not
specify a bound. If the release hook loops over missed epochs, a long halt plus a
short epoch length can exceed block time. `mustAmount`/`formatAmount` panic on
malformed or negative values (`node/internal/ledger/amount.go:27-42`);
`big.Int.Quo` panics on a zero divisor. A bad schedule (`epochLength=0`,
`perEpochCap=0`, `start>end`, `totalCap>6.5B`) can panic or fail an invariant in
`FinalizeBlock`. An invariant failure returns an error
(`node/internal/app/app.go:239-241`), which halts the node.

**Attack.** A compromised authority proposes `epochLength=1`; after a long halt,
catch-up loops thousands of epochs and times out the block. A malformed
schedule/state causes a panic at the due epoch. An overflow activates a bad plan
immediately.

**Mitigation.** Validate all schedule fields at propose and activation:
`epochLength >= min`, `perEpochCap > 0`, `start <= end`, `totalCap == 6.5B`,
`perEpochCap <= totalCap`, `released <= totalCap`, no negative/malformed
amounts. Bound catch-up to at most one release per block or N epochs. Use
checked arithmetic and non-panicking release code. Add fuzz/property tests and a
testnet rehearsal. Founder decides min epoch length/catch-up.

### H4 — High: rollback/restart/finality and app-state crash consistency

**Issue.** `Commit` saves state after `FinalizeBlock`
(`node/internal/app/app.go:308-317`); `FinalizeBlock` mutates in-memory state and
checks invariants (`:239`). If the app saves state but CometBFT does not persist
the block, or if the state file is restored without the block store/WAL/signer
watermark, app and consensus state can diverge. `RestoreStateFile` only writes
the app state (`node/internal/ledger/migrate.go:315-343`).
`docs/UPGRADE-ROLLBACK.md` already warns that app state alone is not a rollback
and that a rolled-back signer can double-sign.

**Attack/operational scenarios.** A crash/restore after a release can cause a
replay/halt, or a validator can double-sign if `priv_validator_state.json` is
restored. A release ledger that is not reconciled with the block store may
double-release or lose a release. A one-third Byzantine set can halt at a due
epoch (liveness) but cannot steal; a two-thirds set can censor.

**Mitigation.** Define a whole-home snapshot/restore runbook (app state,
CometBFT block store, WAL, `priv_validator_state`, config, keys). Reconcile app
height/hash with CometBFT before signing. Add a release ledger/audit event. Test
crash/restart at a release height. Document that rollback after signing is a
forward-fix, not a downgrade. This is largely pre-existing, but D12 raises the
stakes; it should be a precondition for activation.

### H5 — High: legacy `TxFundRewards` and distribution semantics are ambiguous

**Issue.** `TxFundRewards` debits any liquid sender and credits
`StakingState.RewardPool` (`node/internal/ledger/tx.go:514,768`);
`DistributeRewards` distributes the whole `RewardPool`
(`node/internal/ledger/staking.go:674-748`). The design says `TxFundRewards`
"must be restricted or deprecated for validator rewards. If retained, it must
fund only the legacy pool, not the participation pool" and `DistributeRewards`
"must draw only from ParticipationRewardPool; it must reject or ignore
LegacyRewardPool." It does not define whether `RewardPool` is renamed, removed
or aliased, how old clients behave, or whether `DistributeRewards` still
distributes legacy funds.

**Attack/operational scenarios.** A legacy pool funded by arbitrary senders is
distributed as validator rewards, contradicting "legacy frozen"; a migration
alias double counts; old clients break when `stake_fund_rewards` changes; no
contributor tracking means return-to-funders is impossible.

**Mitigation.** Choose one schema: rename `RewardPool` to `LegacyRewardPool`
(with migration) and add `ParticipationRewardPool`, or keep `RewardPool` as
legacy-only and make `DistributeRewards` participation-only. Reject or
explicitly deprecate `TxFundRewards`. Add tests that legacy is never distributed
as participation and that old transaction types fail safely. Founder decides
deprecation/return/burn.

### M1 — Medium: canonical decimal and epoch semantics

**Issue.** `parseAmount` accepts leading zeros
(`node/internal/ledger/amount.go:12-26`); `formatAmount` canonicalizes. The
design does not specify normalization, or whether "start epoch" is a block
height or an epoch index; `LastReleasedEpoch` is an epoch index while
`ActivationHeight` is a block height.

**Attack.** Off-by-one or duplicate release; a non-canonical amount produces a
different hash than the approved one.

**Mitigation.** Reject non-canonical decimals or canonicalize before hashing.
Define epoch as `height / epochLength` or as an absolute height, and define
start/end inclusivity. Add boundary tests.

### M2 — Medium: cancellation and proposal griefing

**Issue.** Cancel is authority-authorized and immediate; one pending plan at a
time. A compromised or mistaken authority can cancel a legitimate plan or occupy
the pending slot. If the same key is compromised, the founder has no on-chain
recourse except a protocol upgrade.

**Mitigation.** Separate cancel/veto authority; cancellation timelock or founder
veto; proposal replacement/expiry; events/monitoring.

### M3 — Medium: event/audit schema and monitoring are not specified

**Issue.** The design mentions activation and release events but no exact
fields. Without canonical events (schedule hash, epoch, amount, remaining
reserve, pool balance, last released epoch, transaction hash), operators and
auditors cannot reconcile releases.

**Mitigation.** Define the event schema and require it in tests. Add monitoring
and alerts for pause, pending plan, activation, release and invariant failure.

### M4 — Medium: genesis/approval binding and cross-network separation

**Issue.** The design says the hash is recorded "in genesis or protocol state"
but does not choose. `mainnet.Manifest` has `Activation`/`Authorization` but no
schedule field; `launch.ReleaseTrustSet` verifies release artifacts. A schedule
approved for testnet could be confused with mainnet; `chain_id` in the
transaction helps but the schedule hash itself may not include `chain_id`.

**Mitigation.** Include `chain_id`/`network_id` in the canonical schedule. Bind
the hash in genesis and/or the signed release manifest. Separate
testnet/mainnet approvals. Add cross-chain replay/approval tests.

### M5 — Medium: dual-funding sequencing contradiction

**Issue.** The Option A technical review §10 says "one versioned migration is
safer than two"; `TEST-MATRIX.md` phase 5 says dual-funding is a separate
migration. The current migration supports only one previous version. The order
is unresolved.

**Mitigation.** Choose one order; implement a migration chain; define combined
invariants; test v1/v2/v3/v4 paths; keep D12 and dual-funding buckets separate.

### M6 — Medium: documentation inconsistencies to reconcile before implementation

The following are not separate security defects, but they must be reconciled in
a v2 specification:

- `D12-UPGRADE-TIMELOCK-REVIEW.md` §4.1 says "Add, with no defaults"; the Option
  A `TECHNICAL-REVIEW.md` §10 says migration default `Paused=true`.
- `D12-UPGRADE-TIMELOCK-REVIEW.md` §4.7 says old binaries reject unknown active
  hashes; in practice they reject the whole v3 state.
- `LEGACY-REWARDPOOL-MIGRATION.md` §3 says "set RewardPool = 0 (or keep it as a
  legacy alias)"; an alias is ambiguous and risks double counting.
- `D12-UPGRADE-TIMELOCK-REVIEW.md` §4.6 says cancel is invalid at or after
  activation; `FinalizeBlock` ordering makes this non-trivial.
- `TEST-MATRIX.md` includes `TestMigrationRejectsPendingSchedulePlanWithoutPolicy`
  for a v2-to-v3 migration, but v2 has no pending plan; the source version is
  unclear.
- The state list in U2 omits the schedule parameters that the release hook
  needs; the Option A technical review lists them.

### L1 — Low: tests are not implemented or run

The test matrix is a good start, but it is not executed. It is missing cases for
overflow, block-phase ordering, canonicalization, duplicate authority keys,
on-chain threshold verification, pause/unpause state, crash/restart, v1-to-v3
and v3-to-v4, malformed classification evidence, legacy alias, and
`TxFundRewards` deprecation. Go is unavailable in this environment, so no Go
tests were run locally. PR #63 CI reports "Unit tests (Go and Rust)" passing at
the reviewed head, but that tests existing code, not the unimplemented D12
design.

### L2 — Low: no external audit

`docs/AUDIT-PACKAGE.md` says no auditor is engaged. D12 is value-bearing; an
external audit is required before activation. This review is not an audit.

### L3 — Low: CLI/query compatibility

`SupplyView` and `StakingView` expose `locked` and `reward_pool`; tests assert
them (`node/internal/ledger/staking_test.go:643`). Changing `locked` semantics
will break clients/tests. The design mentions updating CLI/query tests but not a
compatibility/deprecation plan.

---

## 5. Threat-model assessment

The design's threat table is a useful start, but several mitigations are not
actually enforced by the proposed design. Residual risk after the design as
written:

| Threat | Design mitigation | Independent assessment | Residual risk |
|---|---|---|---|
| Compromised schedule authority proposes a malicious schedule | Threshold authority, timelock, public hash, cancellation window, independent review | Threshold is not on-chain; cancellation may be the same authority; approval is not bound on-chain | **High** |
| Compromised pause key halts releases | Pause is stop-only; unpause requires timelock; monitoring; separate authority | Unpause state/authority undefined; pause can freeze until a hard fork | **High** |
| Replay of schedule/pause transaction | Chain/domain binding, nonce, expiry, one pending plan | No expiry field in `Tx`; must add and bind; otherwise design is sound | **Medium** |
| Double release after restart/reorg | `LastReleasedEpoch`, persisted released amount, deterministic epoch | Good, but app/consensus crash consistency and rollback are not addressed | **Medium** |
| Schedule hash mismatch / unsupported binary | Fail closed; no release under unknown hash | Fail closed means halt; no adoption/rollback plan; plan/hash model ambiguous | **High** |
| Migration misclassifies legacy pool | Freeze/isolate; fail closed if unclassified | Classification evidence format/authority missing; flag is operator-controlled | **High** |
| Over-release | Per-epoch/total/remaining caps and invariants | Caps are good, but accounting double-count, overflow, zero-length epoch and catch-up are unresolved | **Medium** |
| Treasury/participation authority confusion | Separate keys, authorities and accounting | Separation is policy-only; no on-chain disjointness invariant | **Medium** |
| Governance capture | Governance not used for D12 | Correct; governance is disabled/text-only | **Low** |
| Admin key abuse | No discretionary release/amend key; schedule authority cannot release | Correct, but the schedule authority can still propose a malicious schedule | **Medium** |
| Rollback replay | Backup/restore procedure; no automatic downgrade; activation height persisted | App state alone is not a rollback; signer watermark and block store must be included | **High** |

The design's "Security assumptions" section is mostly reasonable, but two
assumptions are too strong as written:

- "Schedule hash canonicalization is unambiguous" — not specified (C1).
- "The schedule-upgrade authority threshold and custodian separation are
  independently approved and audited" — not protocol-enforced and not approved
  (C2). Approval/audit does not replace on-chain enforcement if the threat model
  claims threshold security.

---

## 6. Authority separation and custody assessment

The required separation is clear in policy but not enforced by the design.
The following matrix states the **required** separation; it does not approve any
identity, threshold or custodian.

| Authority | Propose/amend schedule | Cancel pending | Pause | Unpause | Release | Redirect | Amend active | Treasury custody |
|---|---|---|---|---|---|---|---|---|
| Schedule-upgrade | Yes (timelocked) | Yes (before activation) | No | No | No | No | Only by new timelocked proposal | No |
| Pause-only | No | No | Yes | No | No | No | No | No |
| Unpause (undefined) | No | No | No | Yes (timelocked) | No | No | No | No |
| Treasury 500M custody | No | No | No | No | No | No | No | Yes |
| Operator/validator | No | No | No | No | No | No | No | No |

**Gaps:**

1. There is no on-chain authority registry, so the matrix is not enforceable.
2. The unpause authority is undefined. If unpause requires a protocol upgrade,
   the matrix should say so; if it is a transaction, it needs a state and
   timelock.
3. "No single key may hold both schedule-upgrade and treasury custody" is an
   operational policy, not an invariant. Add a key-set disjointness check if the
   authority registry is on-chain, or explicitly accept the operational control
   and audit it.
4. Key rotation, revocation and recovery are not addressed. A lost schedule key
   means no new schedule without a protocol upgrade; a lost pause key means no
   pause; a lost unpause key can freeze rewards.
5. Operator/validator keys are not checked against authority keys. Add an
   invariant or a documented off-chain check.

**Custody assumptions.** The design assumes an approved threshold and custodian
separation. Those are founder decisions and are not approved by this review. The
design should not claim threshold security until the mechanism is specified and
tested.

---

## 7. Proposal/cancel/activation state machine and timelock

The design needs an explicit state table. The following is the minimum required
behavior; it is not a code specification.

| State | Allowed transitions | Release | Cancel | Pause |
|---|---|---|---|---|
| No plan | Propose (one pending) | No | No | Allowed |
| Pending, not canceled | Activate at/after activation; cancel before activation | No | Allowed before activation | Allowed; must not cancel/delay activation |
| Pending, canceled | Propose a new plan (subject to expiry/replacement) | No | No | Allowed |
| Activated | Active hash set; only a new timelocked proposal can change it | At due epochs, not the activation block | Rejected at/after activation | Allowed; stops releases |
| Paused | Unpause after timelock or protocol upgrade | Stopped | Per state | — |
| Unpausing (missing) | Resume after timelock | Resumes at next due epoch | — | — |

**Timelock constraints required:**

| Constraint | Current design | Required |
|---|---|---|
| `proposedAt` | Listed, source unspecified | Protocol-set at execution height |
| `timelockEnd` | Separate field | Derived from `proposedAt + delay`, checked |
| `activation` | `>= timelockEnd` | `>= timelockEnd` and `>= proposedAt + minDelay` |
| Minimum delay | None | Protocol minimum (value unapproved) |
| Maximum pending | None | Expiry/replacement rule |
| Cancel window | Before activation | Reject when `height >= activationHeight`, phase-aware |
| Release timing | Next due epoch | Skip activation block; idempotent |
| Overflow | Not specified | Checked arithmetic |
| Pause at activation | Not specified | Activation proceeds; release blocked |

**Key ordering finding.** `FinalizeBlock` runs transactions before
`EndBlockStaking` (`node/internal/app/app.go:205-224`). Activation must be
processed in `BeginBlock`, or cancel must be rejected at/after the activation
height independently of the hook. Otherwise the activation-height cancel attack
is real.

---

## 8. Accounting and supply conservation

The required accounting model, stated as an exact proposal for the v2
specification (not an approval of values):

| Bucket | Current code | Proposed treatment | Invariant |
|---|---|---|---|
| `liquid` | Sum of account balances | Includes distributed participation rewards | Sum |
| `vesting_unclaimed` | Allocation remainder | Unchanged | Sum |
| `participation_reserved` | `locked = a.Total` | `6.5B - released` | `reserved + released == 6.5B` |
| `participation_reward_pool` | None | Current balance | `>= 0` |
| `participation_distributed` | None | Cumulative, already in `liquid` | `released == pool + distributed` |
| `legacy_reward_pool` | None | Old `RewardPool` | Separate; never in `released` |
| `bonded`, `unbonding` | Staking | Unchanged | Sum |
| `burned` | Staking | Unchanged | Sum |
| Total | `MaxSupply` | `MaxSupply` | Exact |

**Critical correction:** the current equation uses `locked = a.Total`. The D12
equation must replace `locked` with `participation_reserved`; it must not count
both. It must not add `participation_distributed` separately because
distribution credits `liquid`. It must not keep a `RewardPool` alias and a
`LegacyRewardPool` field as two independent balances. `DistributeRewards` must
increment `participation_distributed` by the amount actually paid, not by the
pool balance, and must leave rounding dust in the pool. `SupplyView` must report
the new buckets and either remove `locked`/`reward_pool` or define them as
strict aliases.

**Tests required:** first release, repeated release, cap, remaining reserve,
distribution, rounding dust, legacy separation, fees, slashing, treasury bonds,
no-mint, restart after release, and invariant failure on a double-counted
bucket.

---

## 9. Migration, schema chain and restore

**Current state.** `MigrateStateBytes` supports only v1 to v2
(`node/internal/ledger/migrate.go:54-55`). `MigrateStateFile` creates a
`.v<from>.bak` with `O_EXCL`, writes the output atomically, and refuses to
overwrite (`:166-221`). `RestoreStateFile` validates a backup and writes an
unchanged copy to a new path (`:315-343`). `docs/UPGRADE-ROLLBACK.md` correctly
says app state alone is not a rollback and that a rolled-back signer can
double-sign.

**Required migration chain:**

| Step | Current | Required |
|---|---|---|
| v1 to v2 | Supported | Keep; preserve unbonding creation-height behavior |
| v2 to v3 | Not supported | Add D12 fields, zero-release default, legacy classification |
| v3 to v4 | Not supported | Dual-funding fields, if approved |
| Backup | App state only | Whole-home snapshot for rollback |
| Restore | Copy only | Whole-home restore plus signer watermark |
| Classification | Flag/evidence undefined | Signed canonical evidence, bound to state hash and amount |
| Fail closed | Yes | Preserve |

**Sequencing contradiction.** The Option A technical review says one migration
is safer than two; the test matrix says dual-funding is a separate migration.
The design must choose one order. If D12 is v3 and dual-funding is v4, the v4
migration must handle v3 with D12 fields; if dual-funding is v3 and D12 is v4,
the D12 migration must handle v3 with dual-funding fields. A single combined v3
is simpler but couples two founder decisions. Either way, the migration registry
and combined invariants must be explicit.

**Classification evidence.** The design's "explicit flag or signed evidence" is
not sufficient as written. A local flag is operator-controlled. The evidence
should bind:

- decision ID and chain ID;
- pre-migration state SHA-256;
- exact legacy amount and source bucket;
- destination bucket (`LegacyRewardPool` only);
- authority signatures and threshold;
- migration tool version.

Without this, the "never reclassify as participation" policy is not
cryptographically enforced. This review does not approve the policy or the
authority; it requires the format and fail-closed verification.

**Malformed/nonzero classification cases required:**

- non-zero `RewardPool` without valid evidence: fail closed;
- negative, empty, non-decimal, over-length or leading-zero-ambiguous amount:
  reject or canonicalize, then fail closed if not canonical;
- `LegacyRewardPool + ParticipationRewardPool != pre-migration RewardPool`: fail
  closed;
- `ParticipationReleased` derived from legacy: reject;
- `DistributeRewards` uses legacy: reject;
- pending schedule plan at migration: reject unless an explicit policy is
  approved;
- unknown schema: reject;
- output/backup conflict: refuse to overwrite.

---

## 10. Binary compatibility, node-operator adoption and rollback

**Hard-fork reality.** Adding fields to `State` and bumping `SchemaVersion` is a
hard fork because `decodeStateWithApprovals` rejects unknown fields
(`node/internal/ledger/state.go:717`). Old binaries cannot load v3 state. The
design's phrase "old binaries must reject unknown active schedule hashes" is
true but understates the effect: they reject the whole state and halt. The
`docs/UPGRADE-ROLLBACK.md` warning that mixed versions can diverge and every
validator must upgrade together applies directly.

**Required adoption design:**

- a coordinated halt height for the binary/schema upgrade;
- a minimum supported binary version in the release manifest;
- a signed release manifest binding the binary hash and the schedule hash;
- an operator signal/threshold and a testnet rehearsal;
- a rollback/forward-fix decision table (the existing `UPGRADE-ROLLBACK.md`
  table is a good basis);
- a whole-home snapshot (app state, CometBFT block store, WAL,
  `priv_validator_state`, config, keys);
- a startup self-check that the binary supports the active schema/hash.

**Rollback/finality.** A one-third Byzantine set can halt at a due epoch
(liveness); a two-thirds set can censor. Finality prevents conflicting committed
histories under the assumption, but a coordinated rollback after signing is
dangerous. The design should state that post-activation rollback is a
forward-fix, not an automatic downgrade, and that a release ledger must be
reconciled before any restore.

**Restart.** `LastReleasedEpoch` and persisted amounts are the right idempotency
mechanism, but they are only as good as the state persistence. The app state
file and CometBFT block store must be reconciled on startup; the current
`FinalizeBlock` height check (`req.Height <= a.state.Height`) will error if the
app state is ahead. This is pre-existing, but D12 release accounting makes it
value-bearing. Add a crash/restart test at a release height and a documented
recovery procedure.

---

## 11. Denial-of-service and upgrade-bricking

Concrete risks and required mitigations:

| Risk | Scenario | Mitigation |
|---|---|---|
| Unbounded catch-up | `epochLength=1`, long halt, loop over thousands of epochs | Bound catch-up to one release per block or N epochs; minimum epoch length |
| Zero/negative/oversized fields | `epochLength=0`, `perEpochCap=0`, `start>end`, `totalCap>6.5B` | Validate at propose and activation |
| Overflow | `proposedAt + delay` wraps to a low height | Checked arithmetic |
| Panic in release hook | Malformed amount, zero divisor, negative result | Non-panicking code; validate state; fuzz |
| Invariant failure at first release | Double-counted accounting | Exact accounting equation and tests (C3) |
| Pending-plan occupancy | Far-future activation blocks new proposals | Expiry/replacement; founder recovery |
| Pause freeze | Compromised pause key, no unpause | Separate unpause path; max pause; monitoring |
| Hard-fork non-adoption | Minority old binaries halt/fork | Coordinated halt height; version gate; rehearsal |
| Bad activation | Bad plan activates and panics | Propose/activation validation; testnet rehearsal; pause/cancel before activation |

**Upgrade-bricking assessment.** The design has the right fail-closed instinct:
no release under an unknown schedule, no automatic downgrade, no discretionary
release key. But fail-closed can also mean "chain halts." A value-bearing release
schedule needs a recovery path that does not require an ad-hoc hard fork for
every bad schedule. The pending-plan cancel, pause-only stop, and protocol
upgrade are the intended paths; they must be specified and rehearsed.

---

## 12. Is the narrow on-chain `ParticipationSchedulePlan` sufficient?

**Architecture:** U2 is the correct narrow scope. It avoids the overbreadth and
capture risk of a general upgrade module (U3), the unavailability of governance
software-upgrade (U4), and the policy violation of an admin setter (U5). It
should be retained.

**Specification:** U2 as written is **not sufficient**. It is a good skeleton,
but it does not yet define the schedule representation, authority enforcement,
state-machine ordering, accounting, migration evidence or upgrade coordination.
The correct next step is a **v2 specification of U2**, not a different
architecture and not implementation.

**What a v2 specification must add:**

1. Canonical plan struct and encoding, on-chain plan storage, hash derivation,
   chain/network/destination binding, decimal normalization, versioning.
2. On-chain authority registry with threshold and disjointness, or an explicit
   single-key residual-risk decision with a founder veto.
3. Immutable founder approval binding for the exact hash.
4. Complete state machine with BeginBlock activation, activation-height cancel
   rejection, next-epoch release, pending expiry, pending unpause.
5. Exact accounting buckets and supply equation, with tests.
6. Migration chain and signed classification evidence, with dual-funding order.
7. Hard-fork adoption, version gate, rollback/restore runbook.
8. DoS bounds, checked arithmetic, non-panicking release code, fuzz tests.
9. Event/audit schema and monitoring.
10. Executed tests, testnet rehearsal and external audit.

**U1 fallback.** If the founder chooses U1 (operational-only timelock), it is
smaller but **not protocol-enforced**. It must be recorded as an explicit
exception and must not be described as satisfying Option A's "timelocked
protocol upgrade" requirement. This review does not recommend U1 for a
value-bearing launch.

**U3/U4/U5.** Reject for D12. U3 is overbroad; U4 is unavailable (governance is
text-only/disabled); U5 violates the no-discretionary-admin-key policy.

---

## 13. Unresolved founder decisions

The following are founder decisions. This review does not approve any of them.

| # | Decision | Why it matters | Blocking? |
|---|---|---|---|
| 1 | Schedule-upgrade authority identity, threshold, signer set, custody | Determines whether "threshold" is real | Yes |
| 2 | Whether threshold is on-chain or operational | C2; affects the threat model | Yes |
| 3 | Pause authority identity/threshold | Liveness and separation | Yes |
| 4 | Unpause authority/path and whether pause stops distribution | H2; avoids permanent freeze | Yes |
| 5 | Key rotation, revocation and recovery | Lost/compromised keys | Yes |
| 6 | Numeric schedule: start epoch, epoch length, per-epoch cap, total cap, end condition, curve | Core Option A values | Yes |
| 7 | Activation date and authorization | Release timing | Yes |
| 8 | Legacy `RewardPool` classification policy and migration authority | C6; migration may block | Yes |
| 9 | Whether the legacy pool is zero at migration; return/burn decision | C6/H5 | Yes |
| 10 | Binary upgrade coordination: halt height, minimum version, operator adoption | C5 | Yes |
| 11 | Minimum timelock and maximum pending lifetime/expiry | H1 | Yes |
| 12 | Whether the schedule hash is bound in genesis and/or an immutable approval registry | C1/C2/M4 | Yes |
| 13 | D12 vs dual-funding migration order and whether they share one migration | M5 | Yes |
| 14 | Whether `TxFundRewards` is deprecated or retained as legacy-only | H5 | Yes |
| 15 | Whether `ParticipationRewardPool` distributes immediately each epoch or accumulates | Accounting/behavior | Yes |
| 16 | Whether schedule parameters are on-chain data or compiled per binary | C1/C5 | Yes |
| 17 | Chain/network binding of schedule approval (testnet vs mainnet) | M4 | Yes |
| 18 | Whether to add a founder veto/cancel authority separate from the schedule authority | C2/M2 | Yes |
| 19 | Maximum release per block/catch-up policy | H3 | Yes |
| 20 | External audit scope, auditor and budget | E1 | Yes |
| 21 | Whether pause may stop distribution of already-released funds | H2 | Yes |
| 22 | Whether slashed participation rewards are clawed back | Policy/accounting | No (can be post-launch) |

---

## 14. Conditions for a future design-readiness GO

A future review can move U2 to design-ready only when all of the following are
true:

1. The canonical plan/hash specification is complete and testable (C1).
2. The authority/threshold model is either on-chain and tested, or explicitly
   single-key with a founder veto and a recorded residual risk (C2).
3. The exact accounting equation and bucket set are specified and tested (C3).
4. The state machine and block-phase ordering are specified and tested (C4).
5. The hard-fork adoption, version gate and rollback/restore runbook are
   specified (C5/H4).
6. The migration chain and signed classification evidence are specified and
   tested (C6).
7. Timelock bounds, pending expiry and pause/unpause state are specified
   (H1/H2).
8. DoS bounds, checked arithmetic and non-panicking release code are specified
   (H3).
9. The founder decisions in §13 that block design are recorded (not necessarily
   the numeric values; the mechanism decisions).
10. A test plan is executed on a branch with Go available, including fuzz/race,
    and the outputs are recorded.
11. An external audit is engaged for the value-bearing release path before
    activation (E1).

Until then: **NO-GO**.

---

## 15. Checks run and evidence

Safe, read-only checks run in this review:

| Check | Result |
|---|---|
| `git diff --check` | exit 0 |
| `python3 scripts/check-evidence.py` | PASS: 485 verified, 4 external, 0 failed |
| `bash scripts/check-repo-safety.sh` | PASS: all 6 checks |
| `python3 scripts/mainnet/check_blocker_register.py` | PASS: 25/25 software verified; 13 non-software rows, 0 CLOSED, 6 PREPARED, 7 BLOCKED; 10 optional; action packages 7 blocked + 6 prepared |
| `sha256sum -c` D12 upgrade-timelock bundle | PASS: 4/4 OK |
| `sha256sum -c` D12 Option A policy bundle | PASS: 3/3 OK |
| Go toolchain | **Not available in this environment. Go tests were not run locally.** |
| PR #63 state | OPEN, draft, head `236cb88`, base `5491887`, mergeable CLEAN, mergedAt null |
| PR #63 checks | All 14 reported checks pass at the reviewed head (CI), including "Unit tests (Go and Rust)"; this tests existing code, not the unimplemented D12 design |

Exact outputs are in `CHECKS.txt` and `REVIEWED-HEAD.txt`.

**Scope note.** The reviewed head is documentation/evidence-only. The code
references in this report describe current behavior, not a D12 implementation.
No D12 code exists to test.

---

## 16. Non-claims

This review:

- does not modify protocol code, schemas, consensus parameters, tests, genesis,
  production keys, signatures, deployment, release activation or numeric
  schedule parameters;
- does not approve authority identities, thresholds, custodians, a pause
  authority, a migration classification policy, numeric schedule values or an
  activation date;
- does not approve a Mainnet GO, a release or an external audit result;
- preserves the zero-release default, fixed destination, deterministic bounded
  epoch schedule, timelocked-upgrade amendment rule, pause-only authority
  restriction, and the rule that the legacy pool is never reclassified as
  participation;
- is an independent internal review, not a third-party external audit;
- leaves PR #63 open and draft; no merge was performed.

The design direction is sound. The specification is not yet safe to implement.
