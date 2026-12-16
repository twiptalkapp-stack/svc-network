# SVC Mainnet blocker register

Date: 2026-12-15
Prior recheck: 2026-12-13
Verdict: **NO-GO**
Baseline: `main` at `302a1d0e741277706c35633ef7961db37c446154`
Open stack: PR #60 branch docs/mainnet-blocker-register-2026-12-13 (code head
`d810fcbe4c28c9ef6eb054322c41a7b3068d1775`; docs head
`553f54ac7e867bb66a9715c66c9e797592a9238d`); prior PR #59
`followup/initchain-binding` at
`ce6959649f0554bbda84922d27df8d1e004c02ea` (code tree `282dac9`; prior
code-and-docs head `45eeb9c7758214fbefcfe2196d9599357526a712`)
Recheck evidence: `docs/evidence/2026-12-13-blocker-register-recheck/`

This is the single authoritative Mainnet blocker register. It is the entry
point for launch readiness. Two supporting documents remain authoritative for
their own detail:

- `docs/MAINNET-GO-GATE-CHECKLIST.md` is the detailed software-only register
  for S01-S25.
- `docs/MAINNET-LAUNCH-MINIMUM.md` is the launch-minimum definition and A/B
  rationale.

If a supporting document disagrees with this file on a count, status or
denominator, this file wins. If it disagrees on the detailed evidence for a
software gate, the checklist wins and this file must be corrected.

## 0. Reading rules

- Software readiness and physical/operational readiness are separate. They are
  never added together.
- The software denominator is fixed at **25** gates. It is not renumbered,
  expanded or reduced by this register.
- The non-software hard-blocker denominator is fixed at **12** pre-launch
  items. `E1` (external audit) is tracked with the same fields as post-launch
  under `F-POLICY-2026-12-15-LAUNCH`, so the tracked non-software total is
  **13** = 12 pre-launch + 1 post-launch. The 12 is the denominator that
  counts; the 13 is the row count.
- The optional post-launch denominator is fixed at **10** items and is excluded
  from launch readiness.
- No composite launch-readiness percentage is claimed. The only current
  readiness percentages are the two separate fractions in section 1. The
  `80.0%` figure in section 6 is a historical snapshot, not a current claim.
- `VERIFIED` or `CLOSED` requires direct evidence. A runbook, template,
  adapter, review prompt or prepared package is not evidence that the
  acceptance criteria were met.
- A prior task's claim is not evidence. Every status below was rechecked
  against the current source, the GitHub API, or committed evidence on
  2026-12-13, and rechecked again on 2026-12-15 against the readiness branches.
  The 2026-12-15 pass added repository evidence to F2, O1 and P2 without
  changing any status: none of them meets its acceptance criteria yet.
- No physical host, third-party audit, signed release, public testnet
  operation or production key custody is claimed.

## 1. Fixed denominators and arithmetic

| Register | Fixed denominator | Closed with evidence | Prepared, not closed | Blocked, no artifact | Readiness |
|---|---:|---:|---:|---:|---|
| Software launch-minimum gates S01-S25 | 25 | 25 | 0 | 0 | 25 / 25 = 1.0000 = **100.0%** |
| Non-software launch blockers F/R/P/E/O, pre-launch | 12 | 0 | 5 | 7 | 0 / 12 = 0.0000 = **0.0%** |
| Post-launch assurance E1 (optional, tracked) | 1 | 0 | 1 | 0 | excluded from launch readiness |
| Optional post-launch items B01-B10 | 10 | n/a | n/a | n/a | excluded from launch readiness |
| Total hard blockers (software + pre-launch non-software) | 37 | 25 | 5 | 7 | **No composite percentage is claimed** |
| Total tracked non-software items | 13 | 0 | 6 | 7 | 12 pre-launch + 1 post-launch = 13 rows |

The software fraction `25 / 25 = 100.0%` is carried forward unchanged from the
prior canonical software register. It was not recalculated against a different
denominator. Its current evidence is 19/19 successful check-runs at
`45eeb9c`, `ce69596`, PR #60 code head `d810fcb` and PR #60 docs head
`553f54a`, plus the five exact-head workflow runs recorded in section 6.

The non-software fraction `0 / 12 = 0.0%` counts only pre-launch items closed
with direct evidence. Five pre-launch items have prepared artifacts but do not
meet acceptance; seven have no closing artifact. `E1` (optional external audit)
is tracked with the same fields but is post-launch under
`F-POLICY-2026-12-15-LAUNCH`: it does not block activation, and it is not
counted as closed. Prepared artifacts are useful work, not closure.

Re-run the arithmetic and required-field check with
`python3 scripts/mainnet/check_blocker_register.py`. It is an offline check and
does not contact GitHub. Drill records use
`docs/templates/DRILL-EVIDENCE-TEMPLATE.md`; evidence bundles are checked with
`python3 scripts/check-evidence.py`.

## 2. Classification taxonomy

| Class | Meaning | Who can close it |
|---|---|---|
| Founder decision | A value, policy, custody choice or signature that only the founder can authorize. | Founder |
| Repository-admin | A GitHub administration setting that requires repository admin permission. | Repository administrator |
| Physical/validator | A physical device, distinct physical host, human operator or hardware attestation. | Founder plus physical operators |
| External third-party assurance | An independent external reviewer, auditor or artifact verifier. | External party |
| Operations | A deployed public testnet or production operating capability with on-call and incident response. | Operations owner |

`Remotely executable` means this repository session could close the item with
repository, software or documentation work alone. It does not mean the item is
authorized to be executed.

## 2a. Founder policy decisions recorded 2026-12-16

The consolidated F2 validator and staking policy, with settled principles in
Part A and every open numeric parameter named in Part B, is
`docs/F2-VALIDATOR-STAKING-POLICY.md`.

These are approvals, not closures. Every gate they touch stays open until the
addresses, custodians, operators and evidence exist.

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

## 3. Non-software hard launch blockers

### 3.1 Summary and acceptance criteria

| ID | Class | Blocker | Acceptance criteria | Evidence (current) | Dependency | Owner | Remotely executable | Status |
|---|---|---|---|---|---|---|---|---|
| F1 | Founder decision | Chain identity, genesis time, genesis hash, allocation addresses and custody (A4, D7, D8). Mainnet chain ID `svc-mainnet-1`, the working policy, F1 decision 1 and F1 decision 2 are approved 2026-12-13 as policy; actual addresses/custodians, 2-of-3 validation, production implementation of the approved address safeguards, network ID, genesis time and hash remain open; the address-format risk decision is recorded as F1 decision 3. | Manifest records the approved chain ID `svc-mainnet-1`, an approved network ID, genesis time and four actual allocation addresses with no placeholder; the exact genesis SHA-256 is published; the custody policy and named custodians are approved; the address-format protocol review is recorded; `svc-node mainnet verify` reports no identity or allocation blocker. | `docs/evidence/2026-12-13-founder-chain-id-decision/DECISION.md` records the chain ID; `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md` records the working policy; `docs/evidence/2026-12-13-founder-f1-decision-1-policy/DECISION.md` records four separate allocation addresses with independent custody; `docs/evidence/2026-12-13-founder-f1-decision-2-policy/DECISION.md` records four separate wallets/custody authorities and the intended 2-of-3 treasury arrangement; `config/mainnet.toml` and `config/testnet.toml` still contain `REQUIRED_` placeholders; `docs/DECISION-REGISTER.md` D7/D8 partially open; `node/internal/mainnet/manifest.go` rejects placeholders; `svc-wallet derive` and `allocation-preflight` provide public-key-only preflight, but no allocation address is approved; procedure template `docs/MAINNET-ALLOCATION-CUSTODY.md`; `docs/evidence/2026-12-13-address-format-protocol-review/REVIEW.md` records the engineering protocol review, threat model and recommended off-chain controls; `docs/evidence/2026-12-13-founder-f1-address-format-option-a/DECISION.md` records F1 decision 3 (`F1-D3-2026-12-13`, Option A) accepting the retained residual risk with approved off-chain safeguards (implementation and verification still open); `docs/evidence/2026-12-14-allocation-genesis-binding/README.md` records the wallet-side implementation of the display fingerprint, the full-address comparison, the active-network banner and the genesis allowlist binding with a cross-check digest (REPO evidence; the independent human comparison and the founder values remain open). | None for the chain ID and F1 policy decisions; founder, protocol and security input for the remaining values. | Founder | No | BLOCKED (chain ID and F1 policy decisions 1-3 approved; actual addresses/custodians, 2-of-3 validation, address-safeguard implementation, network ID/genesis open) |
| F2 | Founder decision | Staking parameters, validator identities, operator separation and self-bond funding (A5, D2-D5). Working policy approved 2026-12-13: at least four independent initial validators, target six for the operational drill, permissionless participation with no arbitrary permanent validator cap, and numeric parameters validated before separate approval. A proposal-only decision package records recommended values and the unique-operator/liquid-funder structural blocker. On 2026-12-13 the founder recorded Decision 1 = A2 (treasury-funded, treasury-owned initial validator self-bonds) as policy only; implementation, numeric values and validator identities remain open. | D2-D5 values approved; the structural self-bond funding choice recorded; validator identities and operator separation recorded; the source of validator self-bond funding explicitly approved; staking genesis validates with at least four validators. | `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md` records the policy approval; `docs/F2-STAKING-DECISION-PACKAGE.md` records the proposal and structural blocker; `docs/evidence/2026-12-13-f2-proposal-verification/README.md` records the numeric and structural verification (no approval); `docs/evidence/2026-12-13-f2-decision-1-a2/DECISION.md` records the A2 policy decision (no implementation); `docs/evidence/2026-12-13-f2-decision-1-a2/A2-DESIGN-REVIEW.md` records two internal fresh-context reviews (not an external audit) and the implementation preconditions; `docs/DECISION-REGISTER.md` D2-D5 numeric values open; `docs/MAINNET-MANIFEST.md`; only the treasury bucket is liquid at genesis; `node/internal/ledger/state.go` requires a liquid allocation for every staking operator; `node/internal/mainnet/manifest.go` rejects duplicate operators and requires staking enabled; `docs/ADV-003-ADV-004-CLOSURE.md` records six Sybil scenarios and the tests that cover each (REPO; ADV-004 numbers, identities and independent owners open). | F1 for allocation/custody context. | Founder | No | BLOCKED (A2 structural policy recorded; internal design review complete — not safe to implement now; numeric parameters, validator identities, treasury/operator decisions and implementation authorization open) |
| F3 | Founder decision | Governance-disabled launch decision and treasury/participation authority (A14, D10, D12). Working policy approved 2026-12-13: governance disabled at launch, later activation requires separate explicit approval and a verifiable process, and no unilateral Siviio admin control over treasury funds or minting. | Manifest records a non-placeholder governance decision ID, authority and model; `governance.enabled=false`; the immutable approval registry is empty; a written launch decision confirms governance stays disabled and states the treasury/participation spending policy. | `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md` records the policy approval; `node/internal/mainnet/manifest.go` requires non-placeholder governance fields; `node/internal/ledger/governance.go`; `docs/GOVERNANCE.md`; `docs/evidence/2026-12-13-founder-d12-participation-authority/D12-DECISION-PACKAGE.md` (historical options); `docs/evidence/2026-12-13-founder-d12-option-a-policy/DECISION.md` (Option A policy only; zero release default); `docs/evidence/2026-12-13-founder-d12-upgrade-timelock-review/D12-UPGRADE-TIMELOCK-REVIEW.md` (schedule-plan/timelock and legacy pool review; no authority/threshold approved); `docs/evidence/2026-12-13-independent-d12-u2-security-review/REPORT-236cb88.md` (fresh-context independent security review; NO-GO for design readiness as written; not an external audit); `docs/evidence/2026-12-13-d12-u2-v2-specification/` (U2 v2 specification and separate legacy RewardPool migration plan; addresses C1-C6/H1-H5 at specification level; founder decisions remain pending; documentation only); approval registry empty; governance decision ID, authority, model, D12 numeric schedule/schedule-upgrade and pause authority/custodians/legacy pool classification/activation and treasury/participation spending policy remain open. | F1/F2 for the manifest package. | Founder | Partially (prep only) | BLOCKED (policy approved; governance decision/treasury policy open) |
| F4 | Founder decision | Timestamp cadence for the approved vesting schedule (A15, D8) | Approved and not open: 2,500,000,000 founder SVC (25%) over **48 monthly tranches, no cliff**, 500,000,000 other-founder SVC over 24 months, and the cadence **APPROVED 2026-12-16: calendar-month UTC** (same day and time each month, clamped to month end). Still required by the gate: a versioned cadence binding in the manifest and genesis, boundary tests, and a rebuilt genesis. | `node/internal/vesting/schedule.go` computes both cadences; `manifest.go` still pins this build to fixed 30-day and does not bind calendar-month; `docs/evidence/2026-12-16-founder-f4-cadence/DECISION.md`. | F1 for the allocation schedule. | Founder | No | PREPARED (decision recorded 2026-12-16; manifest/genesis binding open) |
| F5 | Founder decision | Explicit founder mainnet activation authorization (A16). Working policy approved 2026-12-13: the signed authorization binds chain ID, genesis hash, release hash and activation time; multi-party signing is preferred. | A signed authorization over the exact manifest digest is attached; the founder trust set and threshold are approved; `svc-node mainnet verify-authorization` succeeds; `activation.approved_at` is not in the future. | `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md` records the policy approval; `manifest.go` reports no signed authorization and requires `verify-authorization`; `node/internal/mainnet/auth.go`; `docs/KEY-MANAGEMENT.md`; trust set, signer identities, threshold and activation time remain open. | F1-F4 and E2. | Founder | No | BLOCKED (policy approved; trust set/threshold/signed authorization open) |
| F6 | Founder decision | Mainnet genesis generation, signing and deployment (A17). Working policy approved 2026-12-13: production genesis and deployment only after all mandatory gates pass and an explicit Mainnet GO authorization. | Genesis is built reproducibly from the approved manifest; a SHA-256 sidecar is published; the release bundle is signed; deployment is explicitly authorized; no production key is generated outside the approved ceremony. | `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md` records the policy approval; `node/cmd/svc-node/mainnet_cmd.go` implements `build-genesis` and `verify-genesis`; no production genesis, signature or deployment exists; `docs/MAINNET-LAUNCH.md`; GO authorization, frozen manifest digest and deployment authorization remain open. | F1-F5, P1, P2, E2. | Founder plus release engineer | No | BLOCKED (policy approved; GO authorization/genesis/release/deployment open) |
| R1 | Repository-admin | `main` branch protection, required checks, linear history and bypass policy (A10) | `GET /branches/main/protection` returns 200 with the 16 required contexts, `strict=true`, force pushes and deletions disabled, linear history and at least one approving review, or an equivalent active ruleset; a test PR with a failing required check cannot merge; a direct push is rejected. | 2026-12-13 recheck: ruleset `SVC Main Branch Protection` (id `29397647`) exists but is `enforcement: disabled` by founder preference; it must not be re-enabled, modified, deleted, bypassed or weakened by this work. When configured it covers `~DEFAULT_BRANCH` and `~ALL`: deletion, non-fast-forward, update, linear history, PR with 3 approvals/last-push approval/thread resolution, code quality and required signatures. No required-status-checks rule. `current_user_can_bypass: never`. `GET /branches/main/protection` returns HTTP 403 and the token has `admin=false`. `docs/GITHUB-BRANCH-PROTECTION.md`; `docs/evidence/2026-12-13-blocker-register-recheck/`. | Repository owner must decide when to re-enable the ruleset, scope linear history/signatures to `main` or exclude feature branches, add the 16 required contexts, and provide a signing path or narrowly scoped bypass. | Repository administrator | No | PREPARED (ruleset disabled by founder preference; required checks missing; R1 open) |
| P1 | Physical/validator | Production signer hardware with external anti-rollback (A6, D9) | A physical HSM, TPM, KMS or remote signer is configured; device attestation is recorded; a watermark rollback attempt is refused; backup, restore and failover are rehearsed without double-signing; an independent reviewer checks the result. | `docs/PRODUCTION-SIGNER.md` states no physical device was validated; `manifest.go` rejects the file signer and flags signer modes as declarations only; signer adapters are software-only S20. | F1/F5 for chain identity and authorization. | Founder plus physical security engineer | No | PREPARED (adapters); no hardware |
| P2 | Physical/validator | Independent physical validators and operators for the founder-approved active set, with drills (A7) | At least four independent validators, the one-fault-tolerance floor under the more-than-two-thirds quorum rule, or the larger founder-approved active set. `docs/physical/SIX-INDEPENDENT-OPERATOR-KIT.md` is the six-host drill target: when six are approved it must show `status: ok`, `scope.multi_host: true`, `scope.orchestration_only: false`, `distinct_machines == 6`, H1-H12 passed, serial/asset tags and signed attestations for every operator, one genesis hash, zero key transfer, no signer watermark regression, partition/rejoin timestamps, verifier exit 0; power-loss, disk-full and clock-skew drills recorded. | Kit and verifier prepared, not executed; `docs/physical/README.md`; `scripts/multihost/verify_evidence.py`; no physical-operator evidence directory; operator independence is also the second half of ADV-004 (`docs/ADV-003-ADV-004-CLOSURE.md`). | F1/F2 for genesis and validator identities; P1 for signer custody. | Founder-approved operators, coordinator and independent reviewer | No | PREPARED (kit); not executed |
| E1 | External third-party assurance | Independent third-party audit with no open Critical/High finding (A9) | An independent auditor is engaged; the scope in `docs/AUDIT-PACKAGE.md` is reviewed; a signed report is delivered; every Critical/High finding is fixed or explicitly accepted by the founder; auditor identity and date are recorded. | `docs/AUDIT-PACKAGE.md` says no auditor is engaged and nothing was transmitted; fresh-context reviews are internal simulation reviews, not a third-party audit; `manifest.go` lists external review as a blocker. | F1-F3 and a funded engagement. | Founder plus external auditor | No | POST-LAUNCH (optional); no auditor |
| E2 | External third-party assurance | Signed release bundle, release trust keys and independent artifact verification (A11). Working policy approved 2026-12-13: signed reproducible release, independent verification and a separate security review; implementer tests are not independent verification. | Release trust keys and threshold are approved; the bundle is signed; the build is reproducible; a second person verifies the published hash and the signed bundle; SBOM and checksums are published. | `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md` records the policy approval; `docs/OPERATIONS-READINESS.md` release gap; no production release key, signed bundle or independent verification exists; `docs/MAINNET-LAUNCH.md`; release trust keys, threshold, signing ceremony and independent verifier remain open. | F1, F5, F6. | Founder plus independent verifier | Partially (prep only) | BLOCKED (policy approved; keys/signing/independent verification open) |
| O1 | Operations | Public testnet operations and real-network drills (A8). Working policy approved 2026-12-13: a real public testnet with independent operators, monitoring, validator-failure drills and documented results is required before Mainnet activation. | Approved testnet chain ID, network ID, genesis and seeds exist; a public testnet runs with firewall/NAT; cross-site latency, DDoS/alert-storm and public incident exercises are recorded; monitoring covers distinct hosts; the founder authorizes public testnet operations. | `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md` records the policy approval; `config/testnet.toml` is a template with `REQUIRED_` placeholders; `docs/NETWORKS.md` states no authoritative testnet parameters exist; `docs/evidence/2026-12-13-blocker-register-recheck/testnet-config-check.txt`; no public testnet evidence; `docs/evidence/2026-12-15-load-containment/` measures local load containment (1,100-transfer burst from one account: 1 admitted, 1,099 refused with CheckTx code 3 because the ledger requires the exact next nonce, so one account holds one mempool slot; 12 blocks during a 10 s replay flood of 21,400 requests; over-size transaction refused at the 64 KiB cap; memory bounded; mempool drained; ADV-003 repository half; global cap saturation needs many funded identities and real infrastructure, both open); testnet identity, infrastructure, operators and drill results remain open. | F1 for identity values; founder authorization; paid or authorized infrastructure. | Operations owner plus founder | Partially (prep only) | BLOCKED (policy approved; testnet identity/infrastructure/drills open) |
| O2 | Operations | Production monitoring, alerting, on-call and incident response (A12) | Monitoring is deployed with real retention and multi-host targets; paging and escalation are configured; a named on-call rotation and service-level targets are approved; a real incident exercise with an independent reviewer and decision log is recorded. | `docs/OPERATIONS-READINESS.md` lists these as gaps; only loopback/single-host exercises exist; monitor software is S18. | O1 for public testnet operations. | Operations owner | Partially (software and runbooks only) | PREPARED (software); no production deployment |

**Founder working policy approval (2026-12-13).** The founder approved the
working policy for all seven BLOCKED items. The exact record is
`docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md`. The policy
approval does not close any item and does not approve numeric parameters,
allocation addresses or custody arrangements, genesis time, signing threshold,
activation time, production keys/genesis/signatures/deployment or launch. The
status counts remain 0 CLOSED, 5 PREPARED and 7 BLOCKED for the
pre-launch items, plus 1 post-launch item (E1).

### 3.2 Hard versus optional

Twelve items in section 3 are hard launch blockers for a secure public Mainnet.
`E1` (optional external audit) is tracked there for continuity but is
post-launch under `F-POLICY-2026-12-15-LAUNCH`
(`docs/evidence/2026-12-15-founder-launch-policy-clarification/DECISION.md`):
an unresolved critical defect or unverified essential control stays a hard
blocker, and the audit classification does not waive one. Items B01-B10 in
section 5 are safely deferrable and are not hard blockers.

The minimum secure launch therefore requires all of the following before any
activation authorization:

1. F1-F6 founder values and signed authorization.
2. R1 active branch protection.
3. P1 production signer hardware and P2 physical operators for the
   founder-approved active set. Four validators is the one-fault-tolerance
   floor under the more-than-two-thirds quorum rule; the six-host kit is a
   recommended drill target, not a protocol hard requirement.
4. E2 signed release plus independent
   artifact verification.
5. O1 public testnet and real-network drills and O2 production operations.

Owner, prerequisite, step and acceptance-evidence packages for all 13 items are
in `docs/MAINNET-BLOCKER-ACTION-PACKAGES.md`.

## 4. Software launch-minimum gates S01-S25

Fixed denominator: **25**. All 25 are `VERIFIED`. Detailed evidence is in
`docs/MAINNET-GO-GATE-CHECKLIST.md`; this table is the authoritative count.

| ID | Software-only gate | Status | Remotely executable | Evidence |
|---|---|---|---|---|
| S01 | CI, build and dependency gate | VERIFIED | Yes (CI) | `main 302a1d0` 19/19 check-runs; PR #59 `ce69596` 19/19; `docs/evidence/2026-12-13-blocker-register-recheck/ci-check-runs.txt` |
| S02 | Linux/Windows package reproducibility | VERIFIED | Yes (CI) | `docs/evidence/2026-12-11-mainnet-go-final/package-reproducibility.txt`; reproducible-package CI job |
| S03 | Deterministic PoS and fuzz simulation | VERIFIED | Yes (CI) | PR #59 simulation `49003201226`; prior `48980639904`; `scripts/sim/run-simulations.sh` |
| S04 | Local devnet and recovery | VERIFIED | Yes (CI) | PR #59 devnet `49003198668`; prior `48980638104` |
| S05 | Launch bundle and founder failover | VERIFIED | Yes (CI) | PR #59 launch-simulation `49003204087`; prior `48980690335` |
| S06 | Release trust and signer code | VERIFIED | Yes (CI) | Signer unit/race/fuzz CI; `docs/evidence/2026-12-12-independent-review/REPORT-00a6ce1.md` P-2; `node/internal/signer` |
| S07 | Mainnet founder trust duplicate-key rejection | VERIFIED | Yes (CI) | `docs/evidence/2026-12-12-independent-review/REPORT-00a6ce1.md` P-1; `node/internal/mainnet/auth.go`; mainnet tests |
| S08 | Light-client verification code | VERIFIED | Yes (CI) | Light-client CI job; `docs/evidence/2026-12-11-light-client-trust-level/`; `node/internal/lightclient` |
| S09 | Tokenomics invariants | VERIFIED | Yes (CI) | Approved-design tests; `node/internal/genesis/approved_design_test.go`; ledger tests |
| S10 | Mainnet genesis verifier hardening (G-1 to G-4) | VERIFIED | Yes (CI) | `docs/evidence/2026-12-12-integration-hardening/`; `node/internal/mainnet/manifest.go` |
| S11 | Devnet genesis validation (`genesis.Validate`) | VERIFIED | Yes (CI) | `53bbe97`; `docs/evidence/2026-12-12-independent-review/REPORT-53bbe97.md`; `node/internal/genesis/genesis.go` |
| S12 | Governance ledger behind immutable approval gate | VERIFIED | Yes (CI) | `node/internal/ledger/governance.go`; `docs/evidence/2026-12-12-independent-review/REPORT-00a6ce1.md` H-1; governance tests |
| S13 | Checkpoint publisher duplicate-key policy | VERIFIED | Yes (CI) | `node/internal/checkpoint/trust.go`; `trust_test.go`; `docs/evidence/2026-12-12-independent-review/REPORT-00a6ce1.md` |
| S14 | Repository safety scan | VERIFIED | Yes | `bash scripts/check-repo-safety.sh` PASS on 2026-12-13; `docs/evidence/2026-12-13-blocker-register-recheck/repo-safety.txt` |
| S15 | Independent fresh-context software review | VERIFIED | Yes (review) | `docs/evidence/2026-12-12-independent-review/`; `docs/evidence/2026-12-12-mainnet-s21-s25/`; not a third-party audit (E1) |
| S16 | Review follow-up N-1/N-2 and N-3 `genesis.Validate` | VERIFIED | Yes (CI) | `53bbe97`; `docs/evidence/2026-12-12-independent-review/REPORT-53bbe97.md` |
| S17 | `InitChain` direct-start binding (N-3 residual) | VERIFIED | Yes (CI) | `a7f77e5` plus `282dac9`; `docs/evidence/2026-12-12-mainnet-s21-s25/REVIEW-282dac9.md` APPROVE; CI at `45eeb9c`/`ce69596` |
| S18 | Monitoring and operations software | VERIFIED | Yes (CI) | `scripts/ops/`; PR #59 ops `49003206602`; `docs/evidence/2026-12-09-ops-monitor/` |
| S19 | Upgrade and rollback software | VERIFIED | Yes (CI) | Migration and rollback tests; `docs/UPGRADE-ROLLBACK.md` |
| S20 | Production signer adapters (software) | VERIFIED | Yes (CI) | Signer tests; `docs/PRODUCTION-SIGNER.md`; physical hardware is P1, not this gate |
| S21 | Mainnet runnable profile and start path | VERIFIED | Yes (CI) | `node/cmd/svc-node/start_cmd.go` requires `--ack-mainnet`; CI at `45eeb9c`/`ce69596` |
| S22 | Mainnet genesis builder | VERIFIED | Yes (CI) | `mainnet build-genesis` and `verify-genesis`; `node/cmd/svc-node/mainnet_cmd.go`; CI |
| S23 | Fee and spam-resistance enforcement | VERIFIED | Yes (CI) | `node/internal/ledger/fees.go`; `fee_test.go`; final D6 values remain F2/founder |
| S24 | Consensus-parameter binding in manifest/genesis | VERIFIED | Yes (CI) | `node/internal/mainnet/manifest.go`; `genesis.go`; CI |
| S25 | Exact-head CI/simulation for the code head | VERIFIED | Yes (CI) | Current PR #60 code head `d810fcb`: 19/19 check-runs; devnet `49067575297`, simulation `49067575236`, launch `49067575271`, ops `49067575260`, Windows `49068249638`. Prior PR #59 head `ce69596`: 19/19; devnet `49003198668`, simulation `49003201226`, launch `49003204087`, ops `49003206602`, Windows `49003209097`. Prior `45eeb9c`: 19/19. |

## 5. Optional post-launch items B01-B10

Fixed denominator: **10**. These are excluded from launch readiness. They are
safe to defer only with the stated rationale.

| ID | Item | Class | Remotely executable | Rationale |
|---|---|---|---|---|
| B01 | Governance activation (D10/D12) | Optional post-launch | Yes, after founder approval | Launch with governance disabled; supply is fixed; treasury spending can use an approved multisig. |
| B02 | Post-quantum migration | Optional post-launch | Yes, after founder approval | Ed25519 is the v1 scheme; the PQ registry is isolated and not imported by consensus. |
| B03 | Windows dashboard/service preview (PR #43) | Optional post-launch | Yes | Separate unsigned module; not needed for consensus; excluded from the minimal protocol release. |
| B04 | Legacy v1-to-v2 unbonding migration fix | Optional post-launch | Yes | A fresh mainnet genesis has no legacy unbonding entries; fix in the first coordinated upgrade. |
| B05 | Public light-client distribution and checkpoint publisher policy (D13) | Optional post-launch | Yes, after founder approval | The chain can launch without public light clients; if they are in the launch scope this becomes a hard blocker. |
| B06 | Advanced operational dashboards, retention and alert polish | Optional post-launch | Yes | Minimum monitor, alerts and runbook exist; production deployment is O2. |
| B07 | Calendar-month vesting comparison | Optional post-launch | Yes | Fixed 30-day is implemented; calendar-month is an alternative only if F4 selects it. |
| B08 | Governance parameter-change executor and treasury authority | Optional post-launch | Yes, after founder approval | Deferred with governance activation. |
| B09 | Windows installer, service and updater polish | Optional post-launch | Yes | The verified Windows CLI/node package is already in the release; an installer/updater is not needed for consensus. |
| B10 | Documentation polish and nonessential roadmap features | Optional post-launch | Yes | Does not affect consensus, funds, recovery or release integrity. |

## 6. Current-state reconciliation

The following contradictions and stale claims were checked against the current
repository and GitHub on 2026-12-13. They are resolved here.

1. **PR #59 head.** The prior docs said the exact head was `45eeb9c`. The
   current PR #59 head is `ce69596`, a docs-only commit after `45eeb9c`. The
   code tree is still `282dac9`. Both heads have 19/19 successful check-runs.
   `ce69596` also has five successful exact-head workflow runs: devnet
   `49003198668`, simulation `49003201226`, launch-simulation `49003204087`,
   ops-alerts `49003206602` and Windows `49003209097`. This register uses
   `ce69596` as the current head and `45eeb9c` as the prior code-and-docs head.
2. **Software denominator.** The fixed software denominator is 25. The current
   status is 25 verified. The earlier 20/25 = 80.0% snapshot was superseded
   when S21-S25 were verified and exact-head CI completed. The 100.0% figure
   is unchanged from the prior canonical register; it was not recalculated
   against a new denominator.
3. **PR stack state.** PR #60 is an open draft from branch
   docs/mainnet-blocker-register-2026-12-13 to main. PR #61 is an open draft
   stacked from branch feat/wallet-mainnet-address-readiness-2026-12-13 to the
   PR #60 branch. Neither was merged or retargeted by this work.
4. **Branch protection.** Rechecked on 2026-12-13: ruleset `29397647` exists
   but is `enforcement: disabled` by founder preference; `GET
   /branches/main/protection` returns HTTP 403 and the automation token reports
   `admin=false`, `maintain=false`. The ruleset must not be re-enabled,
   modified, deleted, bypassed or weakened by this work. R1 remains open. Exact
   UI/API steps are in `docs/GITHUB-BRANCH-PROTECTION.md` and the evidence
   directory.
5. **Prior conversation.** The prior task
   `19c1692c-4e06-41b1-bdad-9df0711bedca` could not be inspected directly:
   this workspace has no local conversation store. The repository artifacts
   and PR stack it left behind were inspected instead.
6. **Testnet configuration.** `config/testnet.toml` is still a template with
   `REQUIRED_TESTNET_CHAIN_ID`, `REQUIRED_TESTNET_NETWORK_ID`,
   `REQUIRED_PATH_TO_OFFICIAL_TESTNET_GENESIS_JSON`,
   `REQUIRED_64_HEX_SHA256_OF_GENESIS_JSON`,
   `REQUIRED_PATH_TO_SVC_VALIDATOR_NODE_EXE` and
   `REQUIRED_NODE_HOME_DIR_UNDER_PROFILE_ROOT`. `docs/NETWORKS.md` states no
   authoritative testnet parameters exist. A testnet start is therefore
   blocked; no testnet process was started and no endpoint was exposed.
7. **Local toolchain.** This container has Python 3.13 but no Go or Rust
   toolchain. Go/Rust test results in this register come from the GitHub
   Actions check-runs, not from a local rerun. The local checks that could run
   were the evidence checksum verifier, the repository safety scan and the
   blocker register checker; all passed.

## 7. Authorization boundary and non-claims

This register and its evidence do not:

- merge, deploy, release or activate any network;
- generate a production genesis or production keys;
- sign an artifact or release bundle;
- activate governance;
- announce a launch;
- provision paid infrastructure;
- start a public testnet or expose a public endpoint;
- claim physical host validation, an external third-party audit, a signed
  release, public testnet operations or production key custody.

The open PR stack was inspected read-only. No PR was merged, closed, reopened
or pushed by this work.

## 8. Smallest next action

The founder has approved the working policy for F1, F2, F3, F5, F6, E2 and O1
(decision `F-POLICY-2026-12-13`) and F1 decisions 1, 2 and 3
(`F1-D1-2026-12-13`, `F1-D2-2026-12-13`, `F1-D3-2026-12-13`). None is closed.
The address-format protocol review is complete and the founder accepted the
retained residual risk with off-chain safeguards. The smallest next action is
still F1: complete the technical/security validation of the 2-of-3 treasury
arrangement and implement and verify the approved address safeguards. Then record the actual four allocation public keys and
canonical addresses, named custodians and backups, the Mainnet network ID, the
genesis time (only after the final GO), the exact genesis file and SHA-256, and
the full D7/D8 decision in `docs/DECISION-REGISTER.md` and the mainnet
manifest.

After F1, the next decisions are F2 numeric staking, commission, slashing and
unbonding values plus validator identities; F3 governance decision ID, authority
and model plus the treasury/participation spending policy; F5 trust set,
threshold and signed authorization; F6 explicit GO plus production genesis and
deployment; E2 release trust keys, threshold, signing and independent
verification; and O1 testnet identity, infrastructure and drills.

The `main` ruleset `29397647` is intentionally disabled by founder preference
while this work proceeds. It must not be re-enabled, modified, deleted, bypassed
or weakened by this work. R1 remains open and is not part of the seven blocked
items tracked here.
