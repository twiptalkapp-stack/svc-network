# D12 U2 v2 threat-model-to-test matrix

Status: **TEST DESIGN ONLY. NO TEST IS IMPLEMENTED OR EXECUTED.**
**GO TESTS WERE NOT RUN: THE GO TOOLCHAIN IS NOT AVAILABLE.**
**CARGO IS ALSO UNAVAILABLE.**

This matrix maps every finding in the independent review
(`REPORT-236cb88.md`) to the threat it represents, the specification control
that addresses it, and the tests that would prove the control. Every row is
marked **Specified — not executed**. No row claims a passing result.

The existing PR #63 CI "Unit tests (Go and Rust)" check tests existing code, not
this documentation and not an unimplemented D12 design. It is not evidence for
any row below.

Type legend:

| Type | Meaning |
|---|---|
| `unit` | Deterministic unit test of a function or state transition. |
| `property` | Randomized property test over generated inputs. |
| `fuzz` | Go fuzz target for decoders, amounts and state bytes. |
| `integration` | Multi-block lifecycle with the real app ordering. |
| `migration` | Fixture-based migration test from a known state. |
| `restart` | Process restart / crash injection at a release height. |
| `doc` | Documentation/audit check, not executable protocol behavior. |

Status legend:

| Status | Meaning |
|---|---|
| `Specified — not executed` | The test is defined here; it is not implemented and was not run. |
| `Blocked` | Cannot be executed until a founder decision supplies a parameter. |
| `N/A` | Not applicable to this design. |

---

## 1. Execution status summary

| Area | Tests specified | Tests executed | Reason |
|---|---:|---:|---|
| C1 canonical plan/hash | 8 | 0 | Go unavailable; no D12 code. |
| C2 authority/approval | 12 | 0 | Go unavailable; no D12 code. |
| C3 accounting/supply | 13 | 0 | Go unavailable; no D12 code. |
| C4 state machine/ordering | 16 | 0 | Go unavailable; no D12 code. |
| C5 hard-fork/adoption | 9 | 0 | Go unavailable; no D12 code; testnet not available. |
| C6 migration evidence/chain | 16 | 0 | Go unavailable; no D12 code. |
| H1 timelock | 7 | 0 | Go unavailable; no D12 code. |
| H2 pause/unpause | 11 | 0 | Go unavailable; no D12 code. |
| H3 DoS/bounds | 12 | 0 | Go unavailable; no D12 code. |
| H4 restart/finality | 8 | 0 | Go unavailable; no D12 code. |
| H5 TxFundRewards/distribution | 8 | 0 | Go unavailable; no D12 code. |
| M1-M6, L1-L3 | 26 | 0 | Go unavailable; no D12 code. |
| Edge cases | 30 | 0 | Go unavailable; no D12 code. |
| Property/fuzz | 20 | 0 | Go unavailable; no D12 code. |
| Migration fixtures | 14 | 0 | Go unavailable; no D12 code. |
| Restart/rollback/binary | 14 | 0 | Go unavailable; no D12 code. |

**Total specified: 224. Total executed: 0.** This is a design artifact, not a
test report.

---

## 2. Critical findings C1-C6

### C1 — Canonical plan/hash and hash-only state

| ID | Threat / scenario | Control under test | Type | Status |
|---|---|---|---|---|
| T-C1-01 | Concatenation ambiguity: `start=1,length=23` vs `start=12,length=3` collide. | Length-prefixed canonical encoding; domain tag. | unit | Specified — not executed |
| T-C1-02 | Decimal ambiguity: `"01"` and `"1"` hash differently. | Parse-then-format canonicalization; reject non-canonical. | unit | Specified — not executed |
| T-C1-03 | Hash-only state cannot enforce the schedule. | Full plan stored; hash recomputed at load, propose and activation. | unit | Specified — not executed |
| T-C1-04 | A binary changes compiled constants without changing the hash. | Generic executor; no compiled schedule; startup self-check. | integration | Specified — not executed |
| T-C1-05 | Cross-network approval reuse. | `chain_id`/`network_id` in plan hash and approval record. | unit | Specified — not executed |
| T-C1-06 | Tampered stored plan. | Recomputed hash mismatch fails closed at load/propose/activation. | unit | Specified — not executed |
| T-C1-07 | App hash does not cover the plan. | Full plan is in state; `State.Hash()` changes when the plan changes. | unit | Specified — not executed |
| T-C1-08 | Unsupported plan version or curve. | Startup refuses; propose/activation rejects. | integration | Specified — not executed |

### C2 — Threshold authority and approval binding

| ID | Threat / scenario | Control under test | Type | Status |
|---|---|---|---|---|
| T-C2-01 | Single-key compromise proposes a malicious schedule. | Model A threshold; Model B explicit residual risk plus founder veto. | unit | Specified — not executed |
| T-C2-02 | False "threshold" claim. | Threshold verification requires `M` distinct role keys. | unit | Specified — not executed |
| T-C2-03 | Duplicate signer counted twice. | Duplicate-key rejection. | unit | Specified — not executed |
| T-C2-04 | Wrong-role signer. | Role-scoped key sets. | unit | Specified — not executed |
| T-C2-05 | Cross-chain/domain replay. | Domain, chain and plan-hash binding. | unit | Specified — not executed |
| T-C2-06 | Expired authority transaction. | `expiry_height` required and checked. | unit | Specified — not executed |
| T-C2-07 | Nonce replay. | Per-authority nonce. | unit | Specified — not executed |
| T-C2-08 | Off-chain approval bypass. | Immutable approval registry or genesis/manifest binding. | unit | Specified — not executed |
| T-C2-09 | Authority adds an approval at runtime. | Registry is immutable; no transaction can add/revoke. | unit | Specified — not executed |
| T-C2-10 | Role sets overlap with treasury/operator keys. | Disjointness invariant against allocation and validator keys. | unit | Specified — not executed |
| T-C2-11 | Founder veto is absent in Model B. | Separate founder-veto/cancel role can cancel before activation and pause. | integration | Specified — not executed |
| T-C2-12 | Threshold claim is documented but not enforced. | Threat model and manifest must state the chosen model. | doc | Specified — not executed |

### C3 — Accounting and supply conservation

| ID | Threat / scenario | Control under test | Type | Status |
|---|---|---|---|---|
| T-C3-01 | First release halts because `locked = a.Total` and pool are both counted. | Replace `locked` with `participation_reserved`; exact equation. | unit | Specified — not executed |
| T-C3-02 | Repeated release double counts. | Reserved/released/pool transitions. | unit | Specified — not executed |
| T-C3-03 | `participation_distributed` added separately to supply. | Distributed is inside liquid; not a separate term. | unit | Specified — not executed |
| T-C3-04 | `reward_pool` and `legacy_reward_pool` are two balances. | One storage field; `reward_pool` is a view alias. | unit | Specified — not executed |
| T-C3-05 | Legacy alias pays participation rewards. | Distribution draws only from participation pool. | unit | Specified — not executed |
| T-C3-06 | `participation_reserved + released != ParticipationTotal`. | Invariant A1. | property | Specified — not executed |
| T-C3-07 | `released != pool + distributed`. | Invariant A2. | property | Specified — not executed |
| T-C3-08 | Rounding dust is lost or double paid. | Distribution increments by paid amount; dust stays. | unit | Specified — not executed |
| T-C3-09 | Fees change participation reserve. | Fee conservation test. | unit | Specified — not executed |
| T-C3-10 | Slashing touches participation pool. | Slash conservation test. | unit | Specified — not executed |
| T-C3-11 | Treasury bond principal counted as reward. | Treasury principal separate from participation pool. | unit | Specified — not executed |
| T-C3-12 | Double-count mutation passes silently. | Mutation test intentionally double counts; invariant must fail. | unit | Specified — not executed |
| T-C3-13 | No-mint path. | `MaxSupply` and `total_supply` unchanged. | property | Specified — not executed |

### C4 — State machine and block ordering

| ID | Threat / scenario | Control under test | Type | Status |
|---|---|---|---|---|
| T-C4-01 | Cancel at activation height wins because transactions run first. | Activation in begin phase; cancel rejected at `height >= activation_height`. | integration | Specified — not executed |
| T-C4-02 | Backdated proposal shortens the timelock. | `proposed_at_height` is consensus-set. | unit | Specified — not executed |
| T-C4-03 | Overflow activation wraps to a low height. | Checked add/multiply; reject wrap. | unit | Specified — not executed |
| T-C4-04 | Same-block activation and release. | Skip activation block; `start_epoch > activation_epoch`. | integration | Specified — not executed |
| T-C4-05 | Far-future pending plan blocks proposals. | Maximum pending lifetime and expiry. | integration | Specified — not executed |
| T-C4-06 | One pending plan is replaced without cancellation. | One-pending rule; explicit cancel/expiry. | unit | Specified — not executed |
| T-C4-07 | Pause at activation cancels or delays activation. | Activation proceeds; release blocked. | integration | Specified — not executed |
| T-C4-08 | Unpause at activation is instant. | Unpause request plus eligible-height execution. | integration | Specified — not executed |
| T-C4-09 | Duplicate activation emits two events. | Activation exactly once; `pending_executed`. | unit | Specified — not executed |
| T-C4-10 | Activation after a halt backdates releases. | Anchor at actual activation; no pre-activation catch-up. | integration | Specified — not executed |
| T-C4-11 | Cancel after activation. | Rejected. | unit | Specified — not executed |
| T-C4-12 | Propose with `activation <= height`. | Rejected. | unit | Specified — not executed |
| T-C4-13 | Propose with `activation < timelock_end`. | Rejected. | unit | Specified — not executed |
| T-C4-14 | `start_epoch <= epoch(activation)`. | Rejected at propose and activation. | unit | Specified — not executed |
| T-C4-15 | `start_epoch * epoch_length <= last_released_height`. | Rejected; no overlapping amendment. | unit | Specified — not executed |
| T-C4-16 | Block-phase fixture at the exact activation height with propose/cancel/pause/unpause/release. | Full ordering integration. | integration | Specified — not executed |

### C5 — Hard fork, adoption and rollback

| ID | Threat / scenario | Control under test | Type | Status |
|---|---|---|---|---|
| T-C5-01 | Old binary silently loads the new state. | `DisallowUnknownFields` rejects; hard fork documented. | unit | Specified — not executed |
| T-C5-02 | New binary cannot load the new state. | New decoder accepts v3/v4. | unit | Specified — not executed |
| T-C5-03 | Unsupported schema loads. | Schema gate refuses. | unit | Specified — not executed |
| T-C5-04 | Unsupported plan/curve releases. | Startup and propose/activation gates. | integration | Specified — not executed |
| T-C5-05 | Manifest does not bind binary and plan. | Signed manifest fields. | doc | Specified — not executed |
| T-C5-06 | Minority non-adoption halts or forks. | Coordinated halt and operator signal. | integration | Specified — not executed |
| T-C5-07 | Rollback runbook is not rehearsed. | Whole-home snapshot/restore drill. | restart | Specified — not executed |
| T-C5-08 | Bad activation panics or fails an invariant. | Propose/activation validation; testnet rehearsal. | integration | Specified — not executed |
| T-C5-09 | Startup self-check missing. | Recompute plan hash, approval and invariants at startup. | unit | Specified — not executed |

### C6 — Migration evidence and schema chain

| ID | Threat / scenario | Control under test | Type | Status |
|---|---|---|---|---|
| T-C6-01 | Flag-only misclassification. | Signed evidence bound to state hash and amount. | migration | Specified — not executed |
| T-C6-02 | Migration deadlock on a non-zero pool. | Explicit policy and fail-closed path; founder decision. | migration | Blocked (FD-09) |
| T-C6-03 | Ad-hoc v1 migration. | Migration registry v1→v2→v3→v4. | migration | Specified — not executed |
| T-C6-04 | Incomplete restore. | Whole-home restore with block store, WAL and watermark. | restart | Specified — not executed |
| T-C6-05 | D12/dual-funding wrong order. | Chosen order and combined invariants. | migration | Blocked (FD-13) |
| T-C6-06 | Evidence amount mismatch. | Fail closed. | migration | Specified — not executed |
| T-C6-07 | Evidence state-hash mismatch. | Fail closed. | migration | Specified — not executed |
| T-C6-08 | Evidence chain/decision mismatch. | Fail closed. | migration | Specified — not executed |
| T-C6-09 | Legacy + participation != old pool. | Exact migration equation. | migration | Specified — not executed |
| T-C6-10 | Released derived from legacy. | Reject. | migration | Specified — not executed |
| T-C6-11 | Pending plan at migration without policy. | Reject. | migration | Specified — not executed |
| T-C6-12 | Unknown schema. | Reject. | migration | Specified — not executed |
| T-C6-13 | Output/backup conflict. | Refuse overwrite. | migration | Specified — not executed |
| T-C6-14 | Crash during migration. | No partial output; original untouched. | migration | Specified — not executed |
| T-C6-15 | Current version re-encoded differently. | Byte-identical current version. | migration | Specified — not executed |
| T-C6-16 | Fuzz malformed state bytes. | `FuzzMigrateStateBytes` remains green; new decoder rejects. | fuzz | Specified — not executed |

---

## 3. High findings H1-H5

### H1 — Timelock bounds and pending lifetime

| ID | Threat / scenario | Control under test | Type | Status |
|---|---|---|---|---|
| T-H1-01 | One-block timelock. | `P_MIN_SCHEDULE_TIMELOCK_BLOCKS` enforced. | unit | Blocked (FD-11) |
| T-H1-02 | Far-future pending plan. | `P_MAX_PENDING_PLAN_LIFETIME_BLOCKS` and expiry. | integration | Blocked (FD-11) |
| T-H1-03 | Backdated `proposed_at`. | Consensus-set. | unit | Specified — not executed |
| T-H1-04 | Overflow. | Checked arithmetic. | unit | Specified — not executed |
| T-H1-05 | Halt shortens real-time timelock. | Operator monitoring; wall-clock option. | doc | Blocked (FD-24) |
| T-H1-06 | Expired plan cannot be replaced. | Replacement after expiry. | integration | Specified — not executed |
| T-H1-07 | `timelock_end > activation`. | Reject. | unit | Specified — not executed |

### H2 — Pause/unpause and emergency behavior

| ID | Threat / scenario | Control under test | Type | Status |
|---|---|---|---|---|
| T-H2-01 | Pause does not stop releases. | Release skipped while paused. | unit | Specified — not executed |
| T-H2-02 | Pause cancels or delays activation. | Activation proceeds. | integration | Specified — not executed |
| T-H2-03 | Pause redirects or amends. | No such path; reject. | unit | Specified — not executed |
| T-H2-04 | Pause key unpauses. | Distinct roles; reject. | unit | Blocked (FD-05) |
| T-H2-05 | Instant unpause. | Eligible-height execution. | integration | Blocked (FD-05) |
| T-H2-06 | Unpause authority is undefined. | Explicit unpause role or protocol-upgrade-only. | unit | Blocked (FD-05) |
| T-H2-07 | Pending unpause state missing. | State fields and transitions. | unit | Specified — not executed |
| T-H2-08 | Pause at a due epoch denies that epoch. | Documented behavior and skip event. | integration | Specified — not executed |
| T-H2-09 | Pause also freezes distribution. | Founder chooses scope. | integration | Blocked (FD-06) |
| T-H2-10 | Lost pause key. | Protocol-upgrade recovery documented. | doc | Specified — not executed |
| T-H2-11 | Maximum pause / emergency path. | Optional policy. | integration | Blocked (FD-06) |

### H3 — Denial of service and upgrade bricking

| ID | Threat / scenario | Control under test | Type | Status |
|---|---|---|---|---|
| T-H3-01 | `epoch_length = 0`. | Reject at propose/activation. | unit | Specified — not executed |
| T-H3-02 | `per_epoch_cap = 0`. | Reject. | unit | Specified — not executed |
| T-H3-03 | `start > end`. | Reject. | unit | Specified — not executed |
| T-H3-04 | `total_cap != ParticipationTotal`. | Reject. | unit | Specified — not executed |
| T-H3-05 | `per_epoch_cap > total_cap`. | Reject. | unit | Specified — not executed |
| T-H3-06 | `released > total_cap`. | Reject. | unit | Specified — not executed |
| T-H3-07 | Unbounded catch-up loop. | `P_MAX_CATCH_UP_EPOCHS_PER_BLOCK` bound. | integration | Blocked (FD-12) |
| T-H3-08 | Panic on malformed state. | Non-panicking release path; fuzz. | fuzz | Specified — not executed |
| T-H3-09 | Zero divisor panic. | Validate epoch length before division. | unit | Specified — not executed |
| T-H3-10 | Invariant failure at first release. | Exact accounting; pre-validation. | integration | Specified — not executed |
| T-H3-11 | Bad plan activates. | Propose/activation validation; testnet rehearsal. | integration | Specified — not executed |
| T-H3-12 | Bad plan bricks the chain. | Pause, cancel before activation, amendment/upgrade path. | integration | Specified — not executed |

### H4 — Restart, finality and crash consistency

| ID | Threat / scenario | Control under test | Type | Status |
|---|---|---|---|---|
| T-H4-01 | Restart re-releases an epoch. | Persisted cursor; no re-release. | restart | Specified — not executed |
| T-H4-02 | Crash at a release height. | Deterministic recovery from state/block store. | restart | Specified — not executed |
| T-H4-03 | App state ahead of block store. | Refuse to sign; escalate. | restart | Specified — not executed |
| T-H4-04 | Restore behind signer watermark. | Refuse; double-sign guard. | restart | Specified — not executed |
| T-H4-05 | Rollback after signing. | Forward-fix decision table. | restart | Specified — not executed |
| T-H4-06 | Release event/state mismatch. | Reconciliation on restart. | integration | Specified — not executed |
| T-H4-07 | `FinalizeBlock` accepts a non-advancing height. | Existing height check. | unit | Specified — not executed |
| T-H4-08 | Whole-home restore omits WAL/block store. | Restore checklist. | restart | Specified — not executed |

### H5 — `TxFundRewards` and distribution isolation

| ID | Threat / scenario | Control under test | Type | Status |
|---|---|---|---|---|
| T-H5-01 | `TxFundRewards` credits participation pool. | Reject or legacy-only. | unit | Blocked (FD-14) |
| T-H5-02 | Legacy pool distributed as participation. | Distribution draws only participation pool. | unit | Specified — not executed |
| T-H5-03 | Deprecated transaction breaks old clients. | Fail safely; documented behavior. | integration | Blocked (FD-14) |
| T-H5-04 | Distribution exceeds pool. | Cap/reject. | unit | Specified — not executed |
| T-H5-05 | Distribution increments by pool balance, not paid amount. | Increment by paid amount; dust stays. | unit | Specified — not executed |
| T-H5-06 | Old `SVC-TX/2` semantics change silently. | Domain separation. | unit | Specified — not executed |
| T-H5-07 | Pro-rata return is assumed possible. | Document no contributor data. | doc | Specified — not executed |
| T-H5-08 | Legacy funding after freeze. | Chosen `TxFundRewards` policy. | integration | Blocked (FD-14) |

---

## 4. Medium and low findings M1-M6, L1-L3

| ID | Finding | Test | Type | Status |
|---|---|---|---|---|
| T-M1-01 | Leading-zero amount ambiguity. | Reject non-canonical amounts. | unit | Specified — not executed |
| T-M1-02 | Epoch vs height ambiguity. | `epoch(height) = height / epoch_length`; boundary tests. | unit | Specified — not executed |
| T-M1-03 | Start/end inclusivity. | Boundary tests at start, end and after end. | unit | Specified — not executed |
| T-M1-04 | Off-by-one duplicate release. | `last_released_epoch` boundary. | unit | Specified — not executed |
| T-M2-01 | Cancel authority can block a legitimate plan. | Separate cancel/founder-veto role. | integration | Blocked (FD-18) |
| T-M2-02 | Pending slot griefing. | Expiry/replacement. | integration | Specified — not executed |
| T-M2-03 | No on-chain recourse after compromise. | Founder veto and protocol upgrade. | integration | Blocked (FD-18) |
| T-M3-01 | Event fields insufficient for audit. | Exact event schema. | unit | Specified — not executed |
| T-M3-02 | Event order or duplication. | Deterministic event order. | integration | Specified — not executed |
| T-M3-03 | Event/state mismatch. | Reconciliation test. | integration | Specified — not executed |
| T-M3-04 | No monitoring. | Alert catalog and drill. | doc | Specified — not executed |
| T-M4-01 | Hash not bound in genesis/registry/manifest. | Binding test. | unit | Blocked (FD-15) |
| T-M4-02 | Testnet approval reused on Mainnet. | Chain/network binding. | unit | Specified — not executed |
| T-M4-03 | Cross-network replay. | Domain/hash/approval rejection. | unit | Specified — not executed |
| T-M5-01 | D12/dual-funding order contradiction. | Chosen chain and combined invariants. | migration | Blocked (FD-13) |
| T-M5-02 | Cross-contamination of buckets. | Combined invariant test. | migration | Blocked (FD-13) |
| T-M6-01 | State list omits plan parameters. | Spec review: full plan is stored. | doc | Specified — not executed |
| T-M6-02 | Old-binary behavior misdescribed. | Spec review: hard fork, not rolling. | doc | Specified — not executed |
| T-M6-03 | Legacy alias ambiguity. | Spec review: one field, view alias only. | doc | Specified — not executed |
| T-M6-04 | Cancel/activation ordering inconsistency. | Spec review: begin-phase activation and height rejection. | doc | Specified — not executed |
| T-M6-05 | Migration test source version unclear. | Fixture table names every source version. | migration | Specified — not executed |
| T-L1-01 | Tests not implemented or run. | This matrix; execution status summary. | doc | Specified — not executed |
| T-L2-01 | No external audit. | Audit engagement is a precondition. | doc | Blocked (FD-17) |
| T-L3-01 | `SupplyView` field changes. | New fields plus deprecated aliases. | unit | Specified — not executed |
| T-L3-02 | `StakingView` field changes. | Separate legacy/participation fields. | unit | Specified — not executed |
| T-L3-03 | Old clients break. | Compatibility/deprecation note. | doc | Specified — not executed |

---

## 5. Edge-case catalog

| ID | Edge case | Expected result | Type | Status |
|---|---|---|---|---|
| E-01 | Empty plan hash. | Reject. | unit | Specified — not executed |
| E-02 | `start_epoch = 0`. | Reject. | unit | Specified — not executed |
| E-03 | `start_epoch > end_epoch`. | Reject. | unit | Specified — not executed |
| E-04 | `epoch_length = 0`. | Reject. | unit | Specified — not executed |
| E-05 | `per_epoch_cap = 0`. | Reject. | unit | Specified — not executed |
| E-06 | `per_epoch_cap > total_cap`. | Reject. | unit | Specified — not executed |
| E-07 | `total_cap > ParticipationTotal`. | Reject. | unit | Specified — not executed |
| E-08 | `total_cap < ParticipationTotal`. | Reject. | unit | Specified — not executed |
| E-09 | `released > total_cap`. | Reject. | unit | Specified — not executed |
| E-10 | Paused at activation. | Activation proceeds; release blocked. | integration | Specified — not executed |
| E-11 | Unpause before eligible height. | Reject. | unit | Specified — not executed |
| E-12 | Cancel after activation. | Reject. | unit | Specified — not executed |
| E-13 | Duplicate activation. | Reject or idempotent; one event. | unit | Specified — not executed |
| E-14 | Unknown binary plan hash/version. | Fail closed at startup. | integration | Specified — not executed |
| E-15 | Amount exactly equal to remaining reserve. | Release to zero reserve; invariant holds. | unit | Specified — not executed |
| E-16 | Amount zero due to cap reached. | Skip event; cursor advances. | unit | Specified — not executed |
| E-17 | Release at the last epoch. | One release; no release after end. | unit | Specified — not executed |
| E-18 | Catch-up exactly at the bound. | Deterministic, bounded. | integration | Specified — not executed |
| E-19 | Catch-up beyond the bound. | Remaining epochs processed in later blocks. | integration | Specified — not executed |
| E-20 | Plan change with a different epoch length. | `last_released_height` guard; no overlap. | integration | Specified — not executed |
| E-21 | Plan change with the same total cap. | Allowed if approved and timelocked. | integration | Specified — not executed |
| E-22 | Legacy pool exactly zero. | No evidence required; zero participation. | migration | Specified — not executed |
| E-23 | Legacy pool non-zero and canonical. | Evidence required; fail closed without it. | migration | Specified — not executed |
| E-24 | Legacy pool leading-zero string. | Fail closed. | migration | Specified — not executed |
| E-25 | Legacy pool + participation pool mismatch. | Fail closed. | migration | Specified — not executed |
| E-26 | Pending plan at migration. | Reject unless policy approved. | migration | Blocked (FD-09) |
| E-27 | Backup file exists. | Refuse to overwrite. | migration | Specified — not executed |
| E-28 | Output file exists. | Refuse to overwrite. | migration | Specified — not executed |
| E-29 | Crash after backup before output. | Original untouched. | migration | Specified — not executed |
| E-30 | Restore behind signer watermark. | Refuse. | restart | Specified — not executed |

---

## 6. Property and fuzz tests

| ID | Target | Property | Type | Status |
|---|---|---|---|---|
| P-01 | Supply equation | For any sequence of release/distribute/fee/slash/bond/unbond/legacy-return/burn, the sum equals `MaxSupply`. | property | Specified — not executed |
| P-02 | Participation reserve | `reserved + released == ParticipationTotal` after every operation. | property | Specified — not executed |
| P-03 | Released decomposition | `released == pool + distributed` after every operation. | property | Specified — not executed |
| P-04 | No over-release | `released <= ParticipationTotal`; `amount <= per_epoch_cap`. | property | Specified — not executed |
| P-05 | Monotonic counters | `released`, `distributed`, `last_released_epoch` and `last_released_height` never decrease. | property | Specified — not executed |
| P-06 | Plan hash determinism | Same canonical plan → same hash; distinct canonical plans → distinct hash (bounded collision check). | property | Specified — not executed |
| P-07 | Canonical amount round-trip | Parse-then-format is idempotent; non-canonical input is rejected. | property | Specified — not executed |
| P-08 | Timelock safety | No activation before `proposed_at + min_timelock` for any generated heights. | property | Specified — not executed |
| P-09 | No same-block release | No release at the activation block for any generated activation/start. | property | Specified — not executed |
| P-10 | Idempotent replay | Re-executing the same height does not change state. | property | Specified — not executed |
| P-11 | Migration determinism | Same input and tool version → byte-identical output. | property | Specified — not executed |
| P-12 | Migration conservation | Output satisfies the exact supply equation. | property | Specified — not executed |
| P-13 | Legacy isolation | No generated sequence moves legacy into participation. | property | Specified — not executed |
| F-01 | `FuzzParticipationPlanDecode` | No panic; invalid input rejected. | fuzz | Specified — not executed |
| F-02 | `FuzzParticipationAmount` | No panic; non-canonical rejected. | fuzz | Specified — not executed |
| F-03 | `FuzzParticipationRelease` | No panic; invariants hold or deterministic error. | fuzz | Specified — not executed |
| F-04 | `FuzzParticipationAuthority` | No panic; malformed/duplicate signatures rejected. | fuzz | Specified — not executed |
| F-05 | `FuzzMigrateStateBytes` | Existing target remains green; new versions reject unknown input. | fuzz | Specified — not executed |
| F-06 | `FuzzLegacyClassificationEvidence` | No panic; malformed evidence fails closed. | fuzz | Specified — not executed |
| F-07 | `FuzzParticipationStateDecode` | No panic; unknown fields/versions rejected. | fuzz | Specified — not executed |

---

## 7. Migration fixtures

| ID | Source | Fixture | Expected | Type | Status |
|---|---|---|---|---|---|
| MF-01 | v1 | Valid v1 state, zero pool. | v4 output; invariants hold. | migration | Specified — not executed |
| MF-02 | v1 | Valid v1 state, non-zero classified pool. | v4 output; legacy preserved. | migration | Blocked (FD-09) |
| MF-03 | v2 | Valid v2 state, zero pool. | v3/v4 output; zero release. | migration | Specified — not executed |
| MF-04 | v2 | Valid v2 state, non-zero classified pool. | v3/v4 output; legacy preserved. | migration | Blocked (FD-09) |
| MF-05 | v2 | Non-zero unclassified pool. | Fail closed; original byte-identical. | migration | Specified — not executed |
| MF-06 | v2 | Malformed/negative/leading-zero pool. | Fail closed. | migration | Specified — not executed |
| MF-07 | v2 | Pending plan present (future version fixture). | Reject unless policy approved. | migration | Blocked (FD-09) |
| MF-08 | v3 | D12 state with dual-funding fields. | v4 output; combined invariants. | migration | Blocked (FD-13) |
| MF-09 | v3 | Dual-funding state with D12 fields. | v4 output; combined invariants. | migration | Blocked (FD-13) |
| MF-10 | current | Current version. | Byte-identical. | migration | Specified — not executed |
| MF-11 | unknown | Unknown schema. | Reject. | migration | Specified — not executed |
| MF-12 | any | Output or backup conflict. | Refuse; no overwrite. | migration | Specified — not executed |
| MF-13 | any | Crash injection at each phase. | Original untouched or fully verified output. | migration | Specified — not executed |
| MF-14 | any | Evidence with wrong state hash/amount/chain/decision. | Fail closed. | migration | Specified — not executed |

---

## 8. Restart, rollback and binary compatibility

| ID | Test | Expected | Type | Status |
|---|---|---|---|---|
| RB-01 | Restart after a release. | No duplicate release; cursor persisted. | restart | Specified — not executed |
| RB-02 | Kill the process at a release height. | Deterministic recovery; no double release. | restart | Specified — not executed |
| RB-03 | App state ahead of block store. | Refuse to sign; escalate. | restart | Specified — not executed |
| RB-04 | App state behind block store. | Replay; no manual release. | restart | Specified — not executed |
| RB-05 | Whole-home restore with WAL and block store. | Heights reconcile; invariants hold. | restart | Specified — not executed |
| RB-06 | Restore behind signer watermark. | Refuse; no double-sign. | restart | Specified — not executed |
| RB-07 | Rollback after signing. | Forward-fix; document loss. | restart | Specified — not executed |
| RB-08 | Release event/state reconciliation. | Sums match; mismatch is an incident. | integration | Specified — not executed |
| BC-01 | Old binary loads new state. | Reject unknown fields. | unit | Specified — not executed |
| BC-02 | New binary loads new state. | Accept; invariants hold. | unit | Specified — not executed |
| BC-03 | Unsupported schema/plan/curve. | Refuse to start. | unit | Specified — not executed |
| BC-04 | Manifest binding. | Chain/network/genesis/binary/plan/halt/activation fields present and verified. | doc | Specified — not executed |
| BC-05 | Testnet rehearsal. | Exact binary/genesis/plan; operator evidence. | integration | Specified — not executed |
| BC-06 | Minority non-adoption. | Halt/fork detected; no silent divergence. | integration | Specified — not executed |

---

## 9. Acceptance-criteria mapping

| Acceptance criterion | Primary tests |
|---|---|
| AC-01 zero release default | T-C3-01, T-C3-13, MF-03 |
| AC-02 canonical hash | T-C1-01, P-06 |
| AC-03 decimal rules | T-C1-02, P-07, F-02 |
| AC-04 chain binding | T-C1-05, T-M4-02, T-M4-03 |
| AC-05 full plan stored | T-C1-03, T-C1-06, T-C1-07 |
| AC-06 approval binding | T-C2-08, T-C2-09, T-M4-01 |
| AC-07 threshold | T-C2-02, T-C2-03, F-04 |
| AC-08 activation-height cancel | T-C4-01, T-C4-11 |
| AC-09 activation before txs | T-C4-01, T-C4-16 |
| AC-10 no activation-block release | T-C4-04, P-09 |
| AC-11 no backdating/overflow | T-C4-02, T-C4-03, T-H1-03, T-H1-04 |
| AC-12 timelock bounds | T-H1-01, T-H1-02, T-H1-07 |
| AC-13 expiry | T-C4-05, T-H1-02, T-H1-06 |
| AC-14 one pending/amendment | T-C4-06, T-C4-15 |
| AC-15 pause at activation | T-C4-07, T-H2-02 |
| AC-16 pause cannot amend | T-H2-03 |
| AC-17 no instant unpause | T-C4-08, T-H2-05 |
| AC-18 role separation | T-H2-04, T-C2-04, T-C2-10 |
| AC-19 amount formula | T-C3-06, T-C3-07, P-04 |
| AC-20 bounded catch-up | T-H3-07, E-18, E-19 |
| AC-21 malformed plan rejected | T-H3-01..T-H3-06, E-02..E-09 |
| AC-22 no panic | T-H3-08, T-H3-09, F-03 |
| AC-23 reserve invariant | T-C3-06, P-02 |
| AC-24 released decomposition | T-C3-07, P-03 |
| AC-25 alias semantics | T-C3-04, T-L3-01, T-L3-02 |
| AC-26 legacy separation | T-C3-05, T-H5-02, P-13 |
| AC-27 distribution rules | T-C3-08, T-H5-04, T-H5-05 |
| AC-28 TxFundRewards isolation | T-H5-01, T-H5-03, T-H5-08 |
| AC-29 conservation | P-01, T-C3-09..T-C3-11 |
| AC-30 no mint | T-C3-13, P-01 |
| AC-31 unclassified fails closed | MF-05, MF-06 |
| AC-32 evidence binding | MF-02, MF-04, MF-14 |
| AC-33 migration chain | MF-01, MF-03, MF-08, MF-09, MF-10 |
| AC-34 pending plan at migration | MF-07 |
| AC-35 atomic migration | MF-12, MF-13 |
| AC-36 restart idempotency | RB-01, RB-02 |
| AC-37 whole-home restore | RB-05, RB-06 |
| AC-38 binary compatibility | BC-01, BC-02, BC-03 |
| AC-39 manifest binding | BC-04 |
| AC-40 testnet rehearsal | BC-05 |

---

## 10. What "executed" would require

A future test run must record:

1. the exact commit SHA and branch;
2. Go and Rust toolchain versions;
3. `go test ./... -count=1`, `go test ./... -race -count=1`,
   `go vet ./...` and the Rust equivalent;
4. each fuzz target with its seed corpus, duration and execution count;
5. migration fixture hashes before and after;
6. restart/crash injection logs;
7. testnet rehearsal evidence with independent operators;
8. the exact commands and exit codes in a `CHECKS.txt`-style file.

Until then, every row above remains **Specified — not executed**. No claim of a
passing test is made.

---

## 11. Non-claims

This matrix does not implement or run any test. It does not claim a passing
result. It does not approve any parameter, authority, identity, classification
or activation. It is an internal test design, not an external audit.
