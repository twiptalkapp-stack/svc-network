# Launch blocker matrix: one row per independent acceptance test

Date: 2026-12-15
Base: `readiness/f1-f2-ci-2026-12-13` at `d47cb2a96b913ce8916c7aa9d13f7609345aa789`
Sources of truth, in precedence order:

1. `docs/MAINNET-BLOCKER-REGISTER.md` fixes the denominators and the status of
   every non-software item. If a supporting document disagrees on a count,
   status or denominator, the register wins.
2. `docs/MAINNET-GO-GATE-CHECKLIST.md` holds the detailed evidence for the 25
   software gates S01-S25. If it disagrees with the register on a software
   gate's evidence, the checklist wins.
3. `docs/LAUNCH-BLOCKER-LEDGER.md` is the management view of the register's
   items. It may add fields, and it may not add, drop or rename an ID.
4. `docs/MAINNET-LAUNCH-MINIMUM.md` scopes what is in the launch minimum.

`scripts/mainnet/check_launch_ledger.py` enforces rule 3 by parsing the register
and failing on any extra or missing ID, and `scripts/mainnet/check_blocker_register.py`
enforces the register's own arithmetic.

## 1. The conflict that was found

| Claim | Where | Verdict |
|---|---|---|
| 16 `HARD_GATE` rows, 0 closed | `docs/LAUNCH-BLOCKER-LEDGER.md` before this audit | Wrong denominator. 12 are the register's pre-launch items; the other 4 were invented IDs. |
| "non-software hard-blocker denominator is fixed at **13** items" | `docs/MAINNET-BLOCKER-REGISTER.md` section 0 before 2026-12-15 | Wording error in the highest-precedence document. The register's own section 1 counts 12 pre-launch; 13 is the row count once the post-launch `E1` is included. Section 0 now states 12 counts and 13 rows, and `check_blocker_register.py` fails if the two are confused again. |
| 11 `BLOCKED` + 5 `PREPARED` | ledger row statuses | Wrong by 4 `BLOCKED`: the four invented rows were all `BLOCKED`. The register says 7 `BLOCKED` + 5 `PREPARED`. |
| 25/25 software gates closed | `docs/MAINNET-GO-GATE-CHECKLIST.md` | Correct and unchanged. None of the 12 ledger items is a software gate. |
| 12 pre-launch non-software items, 0 closed | `docs/MAINNET-BLOCKER-REGISTER.md` | Correct and unchanged; this is the denominator. |
| 13 tracked non-software items including E1 | register section 1 | Correct: 12 pre-launch + `E1` post-launch. |

The ledger had added `S-GOV`, `S-WS`, `S-VEST` and `S-PQ` as rows and then
described itself as "the non-software packages plus the software gates that are
not verified". Neither half was true: those four are not software gates (S01-S25
are), and they are not non-software register items either. They were four
sub-requirements of existing gates, so counting them made the launch denominator
16 instead of 12 and made `BLOCKED` 11 instead of 7.

## 2. Corrected matrix

One row per genuinely independent acceptance test. `Evidence` cites what exists
now; `Remaining action` is the single next action.

| ID | Independent acceptance test | Class | Status | Evidence now | Remaining action |
|---|---|---|---|---|---|
| F1 | Manifest carries `svc-mainnet-1`, an approved network ID, genesis time, four real allocation addresses, custody policy and a passing `svc-node mainnet verify` | Founder value | BLOCKED | chain ID, F1 decisions 1-3 and the address-safeguard implementation recorded in `docs/evidence/2026-12-13-founder-chain-id-decision/`, `...-founder-f1-decision-1-policy/`, `...-f1-decision-2-policy/`, `...-f1-address-format-option-a/`, `docs/evidence/2026-12-14-allocation-genesis-binding/`; `config/mainnet.toml` still `REQUIRED_` | Founder records network ID, genesis time and four actual addresses; then a human compares the addresses against the policy |
| F2 | D2-D5 numeric values, validator identities, operator separation and self-bond funding approved; staking genesis validates with at least four validators | Founder value plus authorization | BLOCKED | `docs/F2-STAKING-DECISION-PACKAGE.md`; `docs/evidence/2026-12-13-f2-decision-1-a2/` (policy only, `A2-DESIGN-REVIEW.md` says not safe to implement yet); code-side Sybil properties and the six exploit scenarios are in `docs/ADV-003-ADV-004-CLOSURE.md`, which also carries the ADV-004 half | Founder approves numbers and identities; A2 implementation needs the structural design in that review; then compute the 1/3 and 2/3 quorum cost from the approved genesis |
| F3 | Manifest carries a governance decision ID, authority and model; `governance.enabled=false`; empty approval registry; written treasury and participation spending policy | Founder value | BLOCKED | `docs/evidence/2026-12-13-founder-d12-option-a-policy/` (policy only); `docs/evidence/2026-12-13-independent-d12-u2-security-review/REPORT-236cb88.md` (NO-GO as written, internal) | Founder records the decision ID, authority and treasury policy |
| F4 | Cadence **APPROVED 2026-12-16: calendar-month UTC**; binding it into manifest and genesis is the remaining implementation test. Allocation 2,500,000,000 founder SVC over 48 monthly tranches, no cliff, and 500,000,000 other-founder SVC over 24 months stay as approved | Founder decision recorded; implementation open | PREPARED | `node/internal/vesting/schedule.go` computes both cadences; `manifest.go` still pins fixed 30-day; `docs/evidence/2026-12-16-founder-f4-cadence/DECISION.md` | Implement the versioned calendar-month binding, boundary tests and a genesis rebuild |
| F5 | Signed activation authorization over the exact manifest digest; trust set and threshold approved; `verify-authorization` succeeds | Founder signature | BLOCKED | policy in `docs/evidence/2026-12-13-founder-seven-blocker-policy/`; `node/internal/mainnet/auth.go`; nothing signed | Founder approves trust set and threshold, then signs |
| F6 | Reproducible production genesis, published SHA-256 sidecar, signed release bundle, authorized deployment | Founder signature plus release | BLOCKED | `node/cmd/svc-node/mainnet_cmd.go` implements `build-genesis` and `verify-genesis`; no production genesis exists | After F1-F5, P1, P2, E2: build, sign and authorize |
| R1 | `main` protected with required checks, no force-push or deletion, review required; a failing required check blocks a merge | Repository admin | PREPARED | ruleset `SVC Main Branch Protection` id `29397647` exists but `enforcement: disabled`; `GET /branches/main/protection` returns 403; `docs/GITHUB-BRANCH-PROTECTION.md` | Repository owner enables the ruleset and adds the 16 required contexts |
| P1 | Hardware-backed signer configured, attestation recorded, rollback refused, backup and failover rehearsed, independently checked | Physical | PREPARED | `docs/PRODUCTION-SIGNER.md` (no device); adapters are S20 (software, verified) | Obtain the device, record attestation, run the rollback drill |
| P2 | At least four independent validators on distinct hosts with drills and signed attestations | Physical and operations | PREPARED | `docs/physical/SIX-INDEPENDENT-OPERATOR-KIT.md`; `scripts/multihost/verify_evidence.py`; no evidence directory; operator independence is also the second half of ADV-004 | Recruit operators, run the kit, collect attestations |
| E2 | Reproducible build, published SHA-256 and SBOM, signed release bundle under an approved trust set, second-person verification | Founder signature plus independent verifier | BLOCKED | reproducibility proven in CI; `scripts/release/release_record.py` binds artifact to commit and run (2026-12-15); no release key or signature | Founder approves trust set, signs the bundle; a second person verifies |
| O1 | Public testnet with independent operators, distinct-host monitoring, and recorded failure, partition and alert-storm drills | Operations | BLOCKED | `config/testnet.toml` template only; `docs/NETWORKS.md` says no authoritative testnet parameters; local load containment measured (`docs/evidence/2026-12-15-load-containment/`, check `C17_load_containment`), which is the ADV-003 repository half | Founder authorizes testnet identity; operations repeats the load, partition and alert-storm drills on real hosts |
| O2 | Production monitoring with retention and multi-host targets, paging, named on-call, a real incident exercise with an independent reviewer | Operations | PREPARED | monitor software S18 verified; `docs/OPERATIONS-READINESS.md` lists the gaps | Deploy, page a real route, run the exercise |
| E1 | Optional external audit published for public review | External assurance, post-launch | POST_LAUNCH | none; `docs/AUDIT-PACKAGE.md` says no auditor engaged | Post-launch; not a launch precondition under `F-POLICY-2026-12-15-LAUNCH` |

Totals: 12 pre-launch hard gates, 0 closed, 5 PREPARED, 7 BLOCKED, plus 1
post-launch item. That matches the register exactly.

## 3. Where ADV-003 and ADV-004 sit

Both are hard blockers under `F-POLICY-2026-12-15-LAUNCH` and neither is a new
gate, so the denominator does not move.

| Finding | Absorbed by | Repository half now | External half |
|---|---|---|---|
| ADV-003 resource exhaustion | O1 | measured on a local four-validator devnet: 1,100-transfer burst from one account admitted 1 and refused 1,099 with CheckTx code 3 (exact-next-nonce rule, one mempool slot per account); 12 blocks during a 10 s replay flood of 21,400 requests; over-size transaction refused at the 64 KiB cap; memory bounded; mempool drained (`docs/evidence/2026-12-15-load-containment/`). Global cap saturation needs many funded identities and is not exercised; real-host drills open | load, partition and alert-storm drills on real hosts |
| ADV-004 Sybil economics | F2 and P2 | six exploit scenarios mapped to the tests that cover them (`docs/ADV-003-ADV-004-CLOSURE.md`) | approved numbers, independent owners, quorum-cost computation and a non-implementer review |

## 3a. Founder policy decisions recorded 2026-12-16

The consolidated F2 policy and the full list of open parameters by exact name is
`docs/F2-VALIDATOR-STAKING-POLICY.md`.

They change what the gates require, not whether they are met.

- **GENESIS-TIME RULE (2026-12-16):** the permanent production genesis
  timestamp is UTC and is **set once**, when the final production genesis is
  frozen and approved. It must not be guessed, backdated, or shifted to
  accommodate deployment delays. Any later change requires explicit founder
  approval and regenerated genesis evidence. Recorded in
  `docs/evidence/2026-12-16-founder-f1-genesis-time/DECISION.md`.
- **FOUR VERIFIED DESTINATIONS (2026-12-16):** the production genesis plan must
  carry four separately verified allocation destinations: (1) treasury,
  (2) founder vesting, (3) other founders' vesting, (4) participation
  allocation. Each is independently checked against its intended allocation
  before production genesis approval. Recorded in
  `docs/evidence/2026-12-16-founder-f1-four-destinations/DECISION.md`.
- **TREASURY CUSTODY (2026-12-16):** mandatory 2-of-3 multisig with three
  distinct custodians; no one person may control two signing shares; any two of
  the three may authorize treasury transactions; recovery and signer-replacement
  procedures must be documented and tested before Mainnet; no individual
  administrator may bypass the threshold. Recorded in
  `docs/evidence/2026-12-16-founder-treasury-2of3/DECISION.md`.
- **FOUR INDEPENDENT OPERATORS (2026-12-16):** the initial four validators must
  be controlled by four independent operators with separate ownership and
  operational control; four nodes operated by one organisation do not satisfy
  the requirement. Recorded in
  `docs/evidence/2026-12-16-founder-f2-four-independent-operators/DECISION.md`.
- **NO GEOGRAPHIC QUOTA (2026-12-16):** geography is not a gate. Validators may
  come from anywhere; there is no minimum number of countries or regions and no
  per-location cap. This supersedes a proposed geographic rule that was **not
  approved**; the four-independent-operator requirement stands. Recorded in
  `docs/evidence/2026-12-16-founder-f2-no-geographic-quota/DECISION.md`.
- **PERMISSIONLESS ADMISSION (2026-12-16):** anyone meeting the published,
  objective technical and economic requirements may operate a validator without
  personal approval from the founder or a central administrator. No
  discretionary allowlist and no founder-veto admission mechanism may be
  introduced; objective protocol safety requirements and consensus rules still
  apply. Recorded in
  `docs/evidence/2026-12-16-founder-f2-permissionless-admission/DECISION.md`.
- **UNIFORM BOND (2026-12-16):** every validator faces the same published bond
  requirement, with no founder, insider or other special discount. The amount
  comes from the staking economics review and is not guessed or invented. See
  `docs/evidence/2026-12-16-founder-f2-uniform-bond/DECISION.md`.
- **REWARDS FROM PARTICIPATION (2026-12-16):** validator rewards come
  exclusively from the existing 6,500,000,000 SVC participation allocation, with
  no additional minting and no supply expansion, and the same published rules
  apply to all eligible validators. Reward rates, schedules and release of
  locked participation funds are not authorised. See
  `docs/evidence/2026-12-16-founder-f2-rewards-from-participation/DECISION.md`.
- **DETERMINISTIC PENALTIES (2026-12-16):** penalties and slashing are
  transparent, deterministic, protocol-defined, proportionate, publicly
  documented and applied equally; double-signing and prolonged downtime may
  incur defined penalties under specified rules; there is no discretionary
  founder intervention and no selective exemption. Amounts, evidence windows and
  unbonding durations are not decided. See
  `docs/evidence/2026-12-16-founder-f2-deterministic-penalties/DECISION.md`.
- **UNIFORM UNBONDING (2026-12-16):** all validators follow the same published,
  protocol-defined unbonding period; the duration is selected after evaluating
  security, slashing exposure and liquidity, and no number is invented here. See
  `docs/evidence/2026-12-16-founder-f2-uniform-unbonding/DECISION.md`.
- **PERMISSIONLESS DELEGATION (2026-12-16):** SVC holders may delegate stake to
  validators without running a node, retain ownership of delegated tokens, and
  face rewards and slashing under transparent, deterministic, published rules.
  Commission caps, reward rates, slashing shares and unbonding duration are not
  decided. See
  `docs/evidence/2026-12-16-founder-f2-permissionless-delegation/DECISION.md`.
- **DELEGATOR EXIT RIGHTS (2026-12-16):** delegators may switch validators or
  undelegate at any time, subject only to the same published, protocol-defined
  unbonding period and objective protocol security rules. No discretionary
  permission, founder approval or administrator approval is required. The
  unbonding duration and other numeric parameters remain open. See
  `docs/evidence/2026-12-16-founder-f2-delegator-exit-rights/DECISION.md`.
- **COMMISSION DISCLOSURE (2026-12-16):** validators set their own commission;
  it is publicly visible to delegators before delegation, there are no hidden
  deductions, and changes are announced in advance under a common published rule
  applied to every validator. Caps, notice periods and numeric limits are not
  decided. See `docs/evidence/2026-12-16-founder-f2-commission-disclosure/DECISION.md`.
- **NO PERMANENT VALIDATOR MAXIMUM (2026-12-16):** there is no permanent maximum
  validator count; the set is open-ended on objective requirements, and no
  hard-coded permanent cap or discretionary founder admission may be introduced.
  See `docs/evidence/2026-12-16-founder-f2-no-validator-cap/DECISION.md`.

## 4. Folded sub-requirements

| Folded ID | Folded into | Why it is not independent | Evidence |
|---|---|---|---|
| S-GOV | F3 | Same test: a governance decision ID, authority and model in the manifest with `governance.enabled=false`. | `node/internal/mainnet/manifest.go`; `node/internal/ledger/governance.go` |
| S-VEST | F4 | Same test: one selected vesting rule bound into the manifest and genesis. | `node/internal/vesting/schedule.go` |
| S-WS | S08 (verified) plus B5 (post-launch) | The values are software defaults verified in S08; a public checkpoint publisher policy is B5. | `docs/evidence/2026-12-11-light-client-trust-level/`; `docs/MAINNET-LAUNCH-MINIMUM.md` B5 |
| S-PQ | Out of launch scope | `docs/MAINNET-LAUNCH-MINIMUM.md` puts post-quantum migration out of scope for the launch minimum. | `docs/MAINNET-LAUNCH-MINIMUM.md` "Out of scope for the launch minimum" |

None of these was closed. F3 and F4 stay BLOCKED and PREPARED respectively. If
the founder decides to ship public light clients or post-quantum signatures at
launch, B5 and a PQ migration return as hard gates with their own acceptance
tests; nothing in this document prevents that.

## 5. What is repository-fixable, and what is not

| Class | IDs | Can this repository close it? |
|---|---|---|
| Repository-fixable | none of the 12 remain repository-only | The software half of every gate is done: S01-S25 are verified, the release record binds artifacts to commits, and the start gates refuse an unapproved mainnet config. What is left is a value, a signature, a device, a host, a setting or an operator. |
| Founder value | F1, F2, F3, F4 | No. Each needs one recorded decision; F1 also needs real addresses. |
| Founder signature | F5, F6, E2 | No. Each needs a key ceremony and, for E2, a second person. |
| Repository admin | R1 | No. Needs admin permission on the repository settings. |
| Physical | P1, P2 | No. Needs a device and distinct hosts. |
| Operations | O1, O2 | No. Needs a deployed testnet, a pager and a roster. |

The honest consequence: no further repository work can close a launch gate. The
repository work that remains is depth on unverified controls (ADV-003 load
containment, ADV-004 Sybil economics), which the founder policy keeps as hard
blockers but which cannot be closed by simulation either.

## 6. Corrections applied

- `docs/LAUNCH-BLOCKER-LEDGER.md`: 17 rows to 13, counts 16/1 to 12/1, folded
  table added, denominator paragraph corrected.
- `docs/launch-blockers-baseline.txt`: `S-GOV`, `S-WS`, `S-VEST`, `S-PQ`
  removed; 12 IDs remain, with the reason recorded in the file.
- `scripts/mainnet/check_launch_ledger.py`: parses the register and fails on any
  extra, missing or re-severitied ID, so this inflation cannot recur.
- `scripts/test_check_launch_ledger.py`: 14 cases, including an invented `F7`
  row and an `E1` severity that disagrees with the register.
