# Findings closure verdict: D12 U2 v2 specification

Status: **INTERNAL DESIGN VERDICT. NOT AN EXTERNAL AUDIT.**
**IMPLEMENTATION, ACTIVATION AND MAINNET REMAIN NO-GO.**

This document states, finding by finding, whether the v2 specification closes
the independent review's C1-C6 and H1-H5 findings. It distinguishes three
different claims:

1. **Specification-level closure** — the design now defines a testable control
   that addresses the finding.
2. **Conditional specification-level closure** — the control is defined, but its
   exact behavior depends on a founder decision that is still pending.
3. **Evidence-level closure** — the control is implemented, tested, rehearsed
   and audited. **No finding has evidence-level closure.**

No finding is claimed to be fully closed. No test was run. No external audit
was performed.

---

## 1. Overall verdict

The v2 specification **closes C1-C6 and H1-H5 at the specification level**, with
C2, C6, H1, H2 and H5 **conditional** on founder mechanism decisions. It does
**not** close them at the implementation, test, rehearsal or audit level.

The narrow U2 architecture is retained. The Option A policy is preserved. The
zero-release default, fixed destination, deterministic bounded schedule,
timelocked-upgrade amendment rule, pause-only authority and legacy-pool
separation are not weakened.

The correct next step is **not** implementation authorization. It is:

1. record the founder mechanism decisions that change the state shape or
   authority checks;
2. implement on a branch with Go available;
3. execute the test matrix, including fuzz, race, migration and restart tests;
4. rehearse on a testnet;
5. engage an external auditor;
6. commission another fresh-context independent review of the implemented
   design and evidence.

Until then, the design is better specified but still **NO-GO**.

---

## 2. Per-finding verdict

| Finding | Specification-level verdict | Basis in this bundle | Remaining risk | Condition to reach evidence-level closure |
|---|---|---|---|---|
| **C1** canonical plan/hash; hash-only state | **Closed at specification level** | Full on-chain plan, length-prefixed encoding, canonical decimals, chain/network binding, hash recomputation at load/propose/activation, startup self-check (design spec §3, §6, §11.2). | No known-answer vectors or implementation; a bug in the encoder could still collide. | Implement encoder/decoder; add KAT vectors; property/fuzz tests; independent review of the vectors. |
| **C2** threshold authority; approval binding | **Conditionally closed** | Model A on-chain M-of-N and Model B single-key-plus-founder-veto are fully specified; immutable approval registry or genesis/manifest fallback; role separation; signing domains (design spec §4, §5). | Model choice, identities, thresholds and custody are unapproved (`FD-01`, `FD-02`, `FD-15`, `FD-18`). Model B retains single-key residual risk. | Founder records model, identities and thresholds; implementation verifies M-of-N; duplicate/wrong-role/replay tests pass; manifest states the chosen model. |
| **C3** accounting double counting | **Closed at specification level** | One exact bucket set and supply equation; `locked` and `reward_pool` are views; `distributed` is inside liquid; `legacy_reward_pool` is separate; release/distribution conservation table (design spec §8; migration plan §4). | No implementation; existing tests still assert old `locked`/`reward_pool` semantics. | Implement the equation and views; first-release, repeated-release, distribution, dust, fee, slash and treasury-bond tests pass; update CLI/query tests. |
| **C4** state machine, ordering, backdating | **Closed at specification level** | Begin-phase activation/expiry/unpause before transactions; end-phase release; cancel rejected at/after activation; consensus-set `proposed_at`; checked arithmetic; activation-block skip; one pending plan; expiry/replacement (design spec §7, §9). | No integration test at the exact activation height; a future app refactor could reintroduce ordering risk. | Implement the phases; run the activation-height fixture with propose/cancel/pause/unpause/release; overflow/backdating tests pass. |
| **C5** hard-fork compatibility and adoption | **Closed at specification level** | Version gates, startup self-check, signed manifest binding binary/plan/genesis, coordinated halt, testnet rehearsal, rollback/forward-fix runbook (design spec §11). | Halt height, minimum binary version and adoption threshold are unapproved (`FD-16`); no testnet rehearsal; chain cannot force adoption. | Founder/operators record halt and version; testnet rehearsal evidence; rollback drill; manifest independently verified. |
| **C6** legacy classification evidence and schema chain | **Conditionally closed** | Signed canonical evidence bound to decision/chain/state hash/amount/destination; fail-closed rules; migration registry v1→v2→v3→v4; atomic write and whole-home backup (migration plan §4-§10). | Classification policy/authority and migration order are unapproved (`FD-09`, `FD-13`); a non-zero pool can block migration. | Founder records policy/authority/order; implement evidence verifier and migration chain; fixtures for every source version pass. |
| **H1** timelock minimum/expiry | **Conditionally closed** | Minimum delay, maximum pending lifetime, expiry, consensus-set `proposed_at`, checked arithmetic and replacement rule specified symbolically (design spec §7.5). | Numeric values and wall-clock choice are unapproved (`FD-11`, `FD-24`); a halt can shorten real-time timelock. | Founder records values; boundary/overflow/expiry tests pass; operator monitoring documented. |
| **H2** pause/unpause and emergency | **Conditionally closed** | Explicit pause state, pending unpause, eligible height, distinct roles, protocol-upgrade fallback, recovery and monitoring specified (design spec §7.6). | Unpause authority/path, pause scope and maximum pause are unapproved (`FD-05`, `FD-06`); a pause can still freeze releases until unpause or upgrade. | Founder records unpause path and pause scope; pause/unpause integration tests pass; recovery drill. |
| **H3** unbounded catch-up and panics | **Closed at specification level** | Bounded catch-up, full plan validation before activation, non-panicking error-returning release path, zero-divisor and overflow guards (design spec §9.3, §9.4). | Catch-up bound is unapproved (`FD-12`); no fuzz execution. | Founder records bound; implement; fuzz/property tests pass; testnet rehearsal. |
| **H4** restart/finality/crash consistency | **Closed at specification level** | Whole-home snapshot/restore, app/block-store/WAL reconciliation, signer watermark, forward-fix rule, release-ledger reconciliation (design spec §12; migration plan §9). | Runbook not executed; no crash-injection test. | Execute crash/restart and restore drills; record evidence. |
| **H5** `TxFundRewards` and distribution isolation | **Conditionally closed** | Three explicit options; mandatory isolation rules; distribution participation-pool-only; counter increment by paid amount; domain separation (migration plan §7). | Treatment (deprecate/retain/return/burn) is unapproved (`FD-14`). | Founder records treatment; implementation and old-client tests pass; legacy-never-distributed test passes. |
| **M1** decimal/epoch semantics | **Closed at specification level** | Canonical decimals; `epoch(height) = height / epoch_length`; start/end inclusivity; boundary tests (design spec §3.3, §9.1; matrix T-M1). | No implementation. | Unit/boundary tests pass. |
| **M2** cancellation/proposal griefing | **Conditionally closed** | Separate cancel/founder-veto role, expiry/replacement, events (design spec §5, §7.5). | Founder veto identity is unapproved (`FD-18`). | Founder records role; griefing tests pass. |
| **M3** event/audit schema | **Closed at specification level** | Exact event types and fields; determinism; reconciliation (design spec §10). | No implementation; monitoring not deployed. | Event tests pass; monitoring drill. |
| **M4** genesis/approval binding and network separation | **Conditionally closed** | Chain/network in plan hash and approval; registry or genesis/manifest binding; separate approvals per network (design spec §3.5, §4). | Binding location and network identity are unapproved (`FD-15`, `FD-22`). | Founder records binding and network; cross-network tests pass. |
| **M5** dual-funding sequencing | **Conditionally closed** | Three explicit order options and combined-invariant requirements; no order chosen (migration plan §10.3). | Order is unapproved (`FD-13`). | Founder records order; combined migration tests pass. |
| **M6** documentation inconsistencies | **Closed at specification level** | State list now includes plan parameters; old-binary behavior described as a hard fork; no legacy alias; cancel/activation ordering defined; migration source versions named; `paused=true` rationale recorded. | Documents must stay consistent as implementation proceeds. | A fresh-context doc consistency review confirms no contradiction. |
| **L1** tests not implemented or run | **Not closed** | Test matrix is specified, but every row is *Specified — not executed*; Go is unavailable. | No evidence of correctness. | Run the matrix on a Go-enabled branch; record exact outputs. |
| **L2** no external audit | **Not closed** | Audit is a precondition; no auditor engaged. | Value-bearing release path is unaudited. | Engage an independent auditor; close or explicitly accept Critical/High findings. |
| **L3** CLI/query compatibility | **Conditionally closed** | Deprecated alias plan and separate fields specified (design spec §8.6). | No implementation; old clients not tested. | Implement and test old/new client behavior; document deprecation. |

---

## 3. Summary counts

| Verdict | Count | Findings |
|---|---:|---|
| Closed at specification level | 9 | C1, C3, C4, C5, H3, H4, M1, M3, M6 |
| Conditionally closed at specification level | 9 | C2, C6, H1, H2, H5, M2, M4, M5, L3 |
| Not closed | 2 | L1, L2 |
| Evidence-level closed | 0 | — |

The conditional findings are not defects in the specification. They are
decisions the founder has not made. The specification defines the mechanism and
the test; it does not choose the value or identity.

---

## 4. What is still missing

### 4.1 Founder mechanism decisions

Implementation should not start until these are recorded, because they change
the state shape, authority checks or migration chain:

- `FD-01` authority model;
- `FD-02` identities and thresholds;
- `FD-05` unpause path;
- `FD-06` pause scope;
- `FD-09` legacy classification policy and authority;
- `FD-13` D12/dual-funding order;
- `FD-14` `TxFundRewards` treatment;
- `FD-15` approval binding location;
- `FD-18` founder veto;
- `FD-21` generic executor confirmation.

### 4.2 Founder numeric decisions

These can be supplied later for test fixtures, but not for activation:

- `FD-07` numeric schedule;
- `FD-08` activation height/date;
- `FD-11` timelock and pending lifetime;
- `FD-12` minimum epoch length and catch-up bound;
- `FD-16` halt height and minimum binary version;
- `FD-19` distribution cadence;
- `FD-24` wall-clock timelock.

### 4.3 Evidence

- Implementation on a branch with Go available.
- Executed unit, property, fuzz, race, migration and restart tests.
- Testnet rehearsal with the exact binary, genesis and plan.
- Whole-home rollback drill.
- External audit.

### 4.4 Documentation

- Update `docs/DECISION-REGISTER.md` D12, `docs/STATUS.md` item 8 and
  `docs/MAINNET-BLOCKER-REGISTER.md` F3 as decisions are recorded.
- Update the Mainnet manifest with the chosen authority model, approval binding
  and network identity.
- Keep F3 `BLOCKED` until the governance decision ID, treasury/participation
  policy and remaining decisions are recorded.

---

## 5. Conditions for another fresh-context review

A future review should be a new, read-only, fresh-context task, not the design
author. It should be commissioned only when:

1. The Part B mechanism decisions (`FD-01`, `FD-02`, `FD-05`, `FD-06`,
   `FD-09`, `FD-13`, `FD-14`, `FD-15`, `FD-18`, `FD-21`) are recorded with
   decision IDs and explicit non-approvals.
2. The numeric parameters (`FD-07`, `FD-08`, `FD-11`, `FD-12`, `FD-16`,
   `FD-19`, `FD-24`) are recorded or supplied as test fixtures.
3. The implementation exists on a branch with Go available.
4. The test matrix has been executed, including fuzz, race, migration and
   restart tests, with exact commands and outputs recorded.
5. A testnet rehearsal has completed with independent operators.
6. A whole-home rollback drill has been executed.
7. The Mainnet manifest and threat model state the chosen authority model
   honestly.
8. An external auditor is engaged for the value-bearing release path, or the
   review explicitly records that activation remains blocked without one.

The reviewer should verify, at minimum:

- the canonical encoding against known-answer vectors;
- the approval binding against a forged proposal;
- the threshold verification against duplicate and wrong-role signers;
- the exact supply equation against a double-count mutation;
- the activation-height ordering against a cancel transaction;
- the catch-up bound against a long halt;
- the migration evidence against a forged flag;
- the whole-home restore against a signer watermark;
- the binary version gate against an old binary;
- that no test is claimed without an execution record.

The reviewer should not treat this internal verdict as an external audit, and
should not accept a "specified" row as "executed".

---

## 6. GO/NO-GO

| Question | Verdict | Basis |
|---|---|---|
| U2 design readiness | **Conditional — improved, not yet implementation-ready** | All C1-C6/H1-H5 have specification-level controls; conditional findings need founder decisions. |
| Implementation authorization | **NO-GO** | Founder mechanism decisions, implementation and executed tests are missing. |
| Legacy migration implementation | **NO-GO** | Classification policy, authority and order are missing. |
| Mainnet / activation | **NO-GO** | All of the above; external audit not engaged. |
| Continue design work | **GO** | The narrow architecture is retained and the specification is now testable. |
| Another fresh-context review | **GO after the conditions in §5** | The current review is internal and the evidence is incomplete. |
| External audit | **Required before activation; not engaged** | Value-bearing release path. |
| PR #63 | **Keep open and draft; no merge** | Current state; this bundle does not change it. |

---

## 7. Non-claims

This verdict:

- does not implement, test, deploy or activate anything;
- does not approve any authority, identity, threshold, custodian, numeric value,
  classification, migration order or activation date;
- does not claim any test passed;
- does not claim external audit coverage;
- does not close any Mainnet blocker;
- is an internal design verdict, not a third-party audit and not a Mainnet GO.

The specification is materially stronger than the version reviewed at
`236cb88`. It is still not evidence of a safe implementation.
