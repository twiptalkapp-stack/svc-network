# D12 U2 v2 dependency and decision register

Status: **REGISTER ONLY. NO DECISION BELOW IS APPROVED UNLESS EXPLICITLY MARKED.**
**ALL FOUNDER DECISIONS ARE PENDING. NO VALUE IS CHOSEN HERE.**

This register separates two different things that the earlier documents mixed:

- **Engineering design choices** — implementation-shaping decisions that this
  specification makes so the design is testable. They are not founder economic
  or custody approvals, and they do not authorize implementation.
- **Founder decisions still required** — policy, authority, custody, numeric
  and activation choices that this specification deliberately does not make.

A reader must not treat a Part A row as a founder approval, and must not treat a
Part B recommendation as adopted.

Status legend:

| Status | Meaning |
|---|---|
| `SPECIFIED` | The engineering design is fixed in this bundle. Implementation is still not authorized. |
| `PENDING` | A founder decision is required. No value or identity is chosen. |
| `BLOCKING` | The item blocks implementation, activation or Mainnet readiness. |
| `NON-BLOCKING` | Can be decided after activation without weakening the core policy. |

---

## Part A — Engineering design choices (specified, not founder approvals)

These are design choices made to close C1-C6 and H1-H5 at the specification
level. They preserve the Option A policy. They are not approvals of any numeric
or authority value.

| ID | Engineering choice | Rationale | Reference | Status |
|---|---|---|---|---|
| E-01 | Store the full canonical plan on-chain; derive the hash from the stored plan. | Hash-only state cannot enforce the schedule (C1). | Design spec §3, §6 | `SPECIFIED` |
| E-02 | Use a versioned, length-prefixed canonical encoding with a domain tag. | Prevents concatenation ambiguity; reuses the `GovernanceParamsHash` pattern. | Design spec §3.2 | `SPECIFIED` |
| E-03 | Canonicalize amounts by parse-then-format; reject leading zeros and other non-canonical forms. | Prevents hash/execution divergence (C1, M1). | Design spec §3.3 | `SPECIFIED` |
| E-04 | Bind `chain_id`, `network_id`, `denom`, allocation ID and destination tag inside the plan hash. | Prevents cross-network approval reuse (C1, M4). | Design spec §3.5 | `SPECIFIED` |
| E-05 | Use a generic on-chain plan executor; no per-schedule binary. | Keeps "unsupported" a schema/curve gap, not a binary-per-schedule problem (C5). | Design spec §2.3 | `SPECIFIED` |
| E-06 | Require an immutable approval binding: on-chain registry preferred, genesis plus signed manifest as fallback. | Prevents the authority from proposing an unapproved hash (C2). | Design spec §4 | `SPECIFIED` |
| E-07 | Define explicit roles: schedule, cancel/founder-veto, pause, unpause, treasury, operator. | Makes separation testable (C2, H2). | Design spec §5.1 | `SPECIFIED` |
| E-08 | Support an on-chain M-of-N threshold registry as the preferred authority model. | Makes "threshold" real (C2). | Design spec §5.2 | `SPECIFIED` |
| E-09 | Support a single-key model only with explicit residual risk and a separate founder veto. | Honest fallback if the founder rejects multiple keys (C2). | Design spec §5.3 | `SPECIFIED` |
| E-10 | Use new signing domains for schedule and pause transactions; keep `SVC-TX/2` unchanged. | Domain separation and replay resistance (C2, C4). | Design spec §5.4 | `SPECIFIED` |
| E-11 | Process activation, expiry and unpause in a begin phase before transactions; process release in an end phase. | Prevents the activation-height cancel attack and same-block release (C4). | Design spec §7.3 | `SPECIFIED` |
| E-12 | Set `proposed_at_height` from consensus, derive `timelock_end`, and use checked arithmetic. | Prevents backdating and overflow (C4, H1). | Design spec §7.4 | `SPECIFIED` |
| E-13 | Reject cancel at or after the activation height independently of phase order. | Defence in depth against the cancel race (C4). | Design spec §7.3, §7.4 | `SPECIFIED` |
| E-14 | Skip release on the activation block and require `start_epoch > activation_epoch`. | Prevents same-block release (C4). | Design spec §9.1 | `SPECIFIED` |
| E-15 | Use a height watermark (`last_released_height`) across plan changes and an epoch cursor within the active plan. | Keeps idempotency and prevents overlapping amendments (C4, H4). | Design spec §9.1, §9.6 | `SPECIFIED` |
| E-16 | Bound catch-up to a protocol constant and process at most that many epochs per block. | Prevents unbounded loop / block-time DoS (H3). | Design spec §9.3 | `SPECIFIED` |
| E-17 | Use non-panicking, error-returning release code and validate all plan fields before activation. | Prevents panic halts and bad activations (H3). | Design spec §9.4 | `SPECIFIED` |
| E-18 | Fix the release destination to the participation reward pool; no destination field. | Preserves P5 and prevents redirect (C3). | Design spec §9.5 | `SPECIFIED` |
| E-19 | Adopt one exact supply equation and one bucket set; `locked` and `reward_pool` are views, not buckets. | Prevents double counting and first-release halt (C3). | Design spec §8; Migration plan §4 | `SPECIFIED` |
| E-20 | Define a canonical event schema for propose, cancel, expire, activate, release, skip, pause, unpause and migration. | Makes audit and reconciliation possible (M3). | Design spec §10 | `SPECIFIED` |
| E-21 | Implement a migration registry with explicit v1→v2→v3→v4 steps and byte-identical current version. | Removes the single-previous-version limit (C6, M5). | Migration plan §10 | `SPECIFIED` |
| E-22 | Require signed classification evidence bound to decision, chain, state hash, amount and destination. | Replaces an operator flag with independently verifiable evidence (C6). | Migration plan §5 | `SPECIFIED` |
| E-23 | Fail closed on unknown, ambiguous or malformed legacy state. | Preserves the never-reclassify rule (C6, H5). | Migration plan §6 | `SPECIFIED` |
| E-24 | Rename `RewardPool` to `LegacyRewardPool`; no second legacy balance. | Prevents alias double counting (C3, H5). | Migration plan §1 | `SPECIFIED` |
| E-25 | Make `DistributeRewards` participation-pool-only and increment the distributed counter by the amount paid. | Prevents legacy distribution and double counting (H5). | Migration plan §7 | `SPECIFIED` |
| E-26 | Require a whole-home backup and restore, not app state alone. | Prevents rollback divergence and double-signing (H4). | Migration plan §9 | `SPECIFIED` |
| E-27 | Require a startup self-check of schema, plan format, curve, plan hash, approval binding and invariants. | Fail closed on unsupported state (C5). | Design spec §11.2 | `SPECIFIED` |
| E-28 | Keep zero release as the migrated default (`paused = true`, `released = 0`). | Preserves P1. | Design spec §6.4 | `SPECIFIED` |

Part A choices are **not** implementation authorization. They become
implementation requirements only after the Part B decisions that block design
are recorded and a separate implementation authorization exists.

---

## Part B — Founder decisions still required

Every row is `PENDING`. A recommendation is an option, not an approval. No
identity, threshold, custodian, numeric value, activation height, classification
policy or migration order is chosen.

### B.1 Authority and custody

| ID | Decision | Why it matters | Options / safe recommendation | Dependencies | Blocking? | Status |
|---|---|---|---|---|---|---|
| FD-01 | Choose Model A (on-chain M-of-N threshold) or Model B (single key with explicit residual risk and founder veto). | Determines whether "threshold" is real (C2). | Recommend Model A if the founder can operate multiple keys; otherwise Model B with a distinct founder veto and an explicit residual-risk record. No identity or threshold chosen. | — | `BLOCKING` | `PENDING` |
| FD-02 | Authority identities, public keys, thresholds, signer sets and custody for schedule, cancel/founder-veto, pause and unpause. | Determines who can propose, cancel, pause and unpause. | Founder supplies keys and thresholds. Recommend distinct keys per role and a threshold with `M > 1` and `N > M` if Model A; exact values pending. | FD-01 | `BLOCKING` | `PENDING` |
| FD-03 | Key rotation, revocation, loss and recovery policy. | Lost or compromised keys can freeze or capture the path. | Recommend protocol-upgrade rotation with a published ceremony and tested recovery; no runtime rotation key. Exact policy pending. | FD-01, FD-02 | `BLOCKING` | `PENDING` |
| FD-04 | Pause authority identity and threshold. | Pause is a liveness control. | Recommend a distinct pause role, disjoint from schedule, unpause, treasury and operator keys. Identity/threshold pending. | FD-01, FD-02 | `BLOCKING` | `PENDING` |
| FD-05 | Unpause authority/path and minimum unpause delay. | A pause without a safe unpause can freeze rewards indefinitely (H2). | Options: separate timelocked unpause authority, or protocol-upgrade-only unpause. Recommend a separate timelocked unpause role plus a protocol-upgrade fallback. Delay pending. | FD-01, FD-02 | `BLOCKING` | `PENDING` |
| FD-06 | Pause scope and maximum pause: does pause stop only new releases or also distribution of already-released funds; is there a maximum pause or emergency unpause? | Defines whether earned rewards can be frozen (H2). | Recommend releases-only, so already-released funds can still distribute; add a maximum pause/emergency path only if the founder accepts it. Exact choice pending. | FD-04, FD-05 | `BLOCKING` | `PENDING` |
| FD-18 | Whether to add a separate founder veto/cancel authority distinct from the schedule authority. | Gives the founder an on-chain response to a compromised schedule key (C2, M2). | Recommend a distinct founder-veto/cancel role that can cancel before activation and pause, but cannot release, redirect or amend. Identity/threshold pending. | FD-01, FD-02 | `BLOCKING` | `PENDING` |

### B.2 Schedule, timelock and activation

| ID | Decision | Why it matters | Options / safe recommendation | Dependencies | Blocking? | Status |
|---|---|---|---|---|---|---|
| FD-07 | Numeric schedule: start epoch, end epoch or end condition, epoch length, per-epoch cap, curve ID and curve parameters. | Core Option A values; without them the executor cannot run. | Founder supplies all values. No recommendation on amounts, rates, epochs, start or end. The only structural constraints are those in the design spec. | FD-01, FD-15, FD-21 | `BLOCKING` | `PENDING` |
| FD-08 | Activation height/date and activation authorization. | Releases cannot begin without it. | Founder supplies the height/date and a separate signed authorization after all gates pass. No date or height chosen. | FD-07, FD-16, FD-17 | `BLOCKING` | `PENDING` |
| FD-11 | Minimum schedule timelock and maximum pending-plan lifetime/expiry. | Prevents a one-block timelock and far-future occupancy (H1). | Founder supplies both. Structural rule: maximum lifetime must exceed the minimum timelock. No numeric recommendation. | FD-01 | `BLOCKING` | `PENDING` |
| FD-12 | Minimum epoch length and maximum catch-up epochs per block. | Prevents unbounded catch-up and zero-length epochs (H3). | Founder supplies both. Recommend the smallest catch-up bound that avoids a release burst; exact value pending. | FD-07 | `BLOCKING` | `PENDING` |
| FD-24 | Whether the timelock needs a wall-clock component in addition to block height. | A height-based timelock can shorten in real time during a halt (H1). | Options: height-only with operator monitoring, or height plus a wall-clock minimum. Recommend documenting the halt risk at minimum. Choice pending. | FD-11 | `BLOCKING` | `PENDING` |

### B.3 Approval binding, migration and legacy pool

| ID | Decision | Why it matters | Options / safe recommendation | Dependencies | Blocking? | Status |
|---|---|---|---|---|---|---|
| FD-09 | Legacy `RewardPool` classification policy and the authority/threshold that signs classification evidence. | A non-zero legacy pool can block migration; a flag-only classification is unsafe (C6). | Founder approves the policy, the evidence authority and the threshold. Recommend the signed evidence format in the migration plan and fail-closed default. Policy/authority pending. | FD-02 | `BLOCKING` | `PENDING` |
| FD-10 | Whether a classified legacy pool is returned, burned or left frozen. | Ownership-changing and irreversible for burn. | Options: leave frozen, return (requires accounting reconstruction; no contributor data exists), or burn. Recommend leave frozen until a separate decision. Choice pending. | FD-09 | `BLOCKING` | `PENDING` |
| FD-13 | D12 versus dual-funding migration order and whether they share one migration. | Determines the schema chain and combined invariants (C6, M5). | Options: D12 then dual-funding, dual-funding then D12, or a combined migration. Recommend separate steps in a version chain to keep decisions decoupled; the order itself is pending. | FD-09, dual-funding decision | `BLOCKING` | `PENDING` |
| FD-14 | `TxFundRewards` treatment: deprecate/reject, retain as legacy-only, or return/burn. | Determines old-client behavior and legacy funding (H5). | Recommend deprecate/reject after migration if the legacy pool is frozen; otherwise retain as legacy-only. Choice pending. | FD-09, FD-10 | `BLOCKING` | `PENDING` |
| FD-15 | Approval binding location: on-chain registry, or genesis plus signed manifest. | Determines how the exact approved hash is enforced (C2, M4). | Recommend the on-chain registry; the genesis-plus-manifest fallback must document its residual risk. Choice pending. | FD-01 | `BLOCKING` | `PENDING` |
| FD-21 | Confirm the generic on-chain plan executor model (no per-schedule binary). | Determines upgrade cadence and the meaning of "unsupported plan" (C1, C5). | Recommend the generic executor specified in this bundle. Founder acknowledgment pending. | — | `BLOCKING` | `PENDING` |

### B.4 Adoption, audit and operations

| ID | Decision | Why it matters | Options / safe recommendation | Dependencies | Blocking? | Status |
|---|---|---|---|---|---|---|
| FD-16 | Coordinated halt height, minimum binary version and operator adoption threshold. | A hard fork requires coordinated adoption (C5). | Founder and operators supply the halt height, minimum version and adoption signal. No value chosen. | FD-13, FD-21 | `BLOCKING` | `PENDING` |
| FD-17 | External audit scope, auditor, budget and acceptance of findings. | D12 is value-bearing; an external audit is required before activation (L2). | Engage an independent auditor; scope includes the U2 executor, accounting, migration and authority. No auditor engaged. | Implementation and test evidence | `BLOCKING` | `PENDING` |
| FD-19 | Participation distribution cadence: distribute immediately each epoch or accumulate in the pool. | Affects validator reward timing and pool accounting. | Options: distribute at each due epoch, or accumulate and distribute on a separate cadence. Recommend distributing at each due epoch to match the existing staking epoch behavior, but this is pending. | FD-07 | `BLOCKING` | `PENDING` |
| FD-22 | Network identity and separate testnet/Mainnet approval process. | A testnet approval must not be reusable on Mainnet (M4). | Founder supplies the network ID and approves a separate approval record per network. No identity chosen. | F1 network identity | `BLOCKING` | `PENDING` |
| FD-20 | Whether slashed participation rewards are clawed back. | Policy/accounting edge case. | Options: no clawback (simplest), or a defined clawback. Can be decided after activation without weakening the core policy. | FD-07 | `NON-BLOCKING` | `PENDING` |
| FD-23 | Monitoring retention, alert thresholds and on-call ownership for D12 events. | Operational detection of pause, activation, release and invariant failure. | Operations owner supplies thresholds and retention. Does not change protocol behavior. | FD-16 | `NON-BLOCKING` | `PENDING` |

---

## Part C — Dependency order

The safe order is:

```text
FD-01 (authority model)
  -> FD-02 (identities/thresholds)
     -> FD-03 (rotation/recovery)
     -> FD-04 (pause)
     -> FD-05 (unpause)
     -> FD-06 (pause scope)
     -> FD-18 (founder veto)

FD-01 + FD-15 (approval binding)
  -> FD-07 (numeric schedule)
     -> FD-08 (activation)
     -> FD-12 (epoch/catch-up)
     -> FD-19 (distribution cadence)
     -> FD-24 (wall-clock timelock)

FD-09 (legacy classification)
  -> FD-10 (return/burn/freeze)
  -> FD-14 (TxFundRewards)
  -> FD-13 (migration order)
     -> FD-16 (halt/version/adoption)

FD-21 (generic executor)
  -> FD-07, FD-16

FD-17 (external audit)
  -> FD-08 (activation)
```

No implementation should start before `FD-01`, `FD-07`, `FD-09`, `FD-13`,
`FD-15`, `FD-18` and `FD-21` are recorded, because those choices change the
state shape, authority checks and migration chain. Numeric values can be
supplied later for test fixtures, but the mechanism decisions cannot be deferred
without rework.

---

## Part D — Explicit non-decisions

This bundle does **not** choose:

- any authority identity, public key, threshold, signer set or custodian;
- any key rotation, revocation or recovery policy;
- any pause or unpause authority;
- any numeric release amount, rate, per-epoch cap, epoch length, start, end,
  duration, curve parameter or total release;
- any timelock minimum, maximum pending lifetime, unpause delay, minimum epoch
  length, catch-up bound or maximum pause;
- any activation height or date;
- any legacy balance classification, return or burn;
- any D12-versus-dual-funding migration order;
- any `TxFundRewards` deprecation or retention;
- any approval binding location;
- any halt height, minimum binary version or operator adoption threshold;
- any external auditor or audit result;
- any genesis, production key, signature, release, deployment, public endpoint
  or Mainnet GO.

If a future document appears to decide one of these without an explicit founder
decision ID, it is a defect and must be corrected.

---

## Part E — How decisions must be recorded

Each approved founder decision must record:

1. a decision ID and date;
2. the exact scope and the options considered;
3. explicit non-approvals (what the decision does not authorize);
4. the evidence or rationale;
5. the affected documents and state fields;
6. the residual risk accepted.

Required recording locations:

- `docs/DECISION-REGISTER.md` D12;
- `docs/STATUS.md` open-decision item 8 (D10/D12);
- `docs/MAINNET-BLOCKER-REGISTER.md` F3 evidence (F3 remains `BLOCKED` until
  the governance decision ID, treasury/participation policy and remaining
  decisions are recorded);
- the Mainnet manifest, for network identity, authority model and approval
  binding;
- a new evidence bundle with `SHA256SUMS`.

A decision recorded only in chat, a commit message or an unsigned text file is
not a recorded decision.

---

## Part F — Non-claims

This register does not approve any Part B item. It does not implement any Part A
item. It does not authorize tests, schema changes, protocol code, genesis, keys,
signatures, release, deployment, public endpoints or Mainnet launch. It is an
internal design record, not an external audit.
