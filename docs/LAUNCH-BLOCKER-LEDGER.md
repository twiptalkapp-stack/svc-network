# Launch blocker ledger

Date: 2026-12-15
Decision basis: `F-POLICY-2026-12-15-LAUNCH`
(`docs/evidence/2026-12-15-founder-launch-policy-clarification/DECISION.md`)

This ledger is the management view of every launch-critical blocker. The
authoritative status and evidence detail stay in `docs/MAINNET-BLOCKER-REGISTER.md`
and `docs/MAINNET-GO-GATE-CHECKLIST.md`; this file adds the fields a launch
decision needs: severity, accountable role, deliverable, an objective closure
test, dependency, evidence location, a target date and an escalation rule.

Checked by `python3 scripts/mainnet/check_launch_ledger.py`, which fails on a
missing field, an open-ended status, a date in the past without a closure, an
`UNASSIGNED` owner without an assignment deadline, or a hard gate downgraded
below `docs/launch-blockers-baseline.txt`.

## Reading rules

- `HARD_GATE` means Mainnet activation is not authorized until the closure test
  passes with evidence in the repository or a signed artifact. `POST_LAUNCH` is
  tracked and dated but does not block activation.
- `UNASSIGNED` means no accountable person exists yet. The row then carries the
  external action needed and an assignment deadline; an unassigned row is never
  treated as in progress.
- Target dates are **proposed** and become commitments only when the accountable
  role accepts them. A row past its target with no closure is escalated the same
  day, not at the next review.
- Closure requires the stated test and a recorded result. Prepared artifacts,
  runbooks, templates, adapters and review prompts are not closure.

## Ledger

| ID | Severity | Requirement (exact) | Owner (role) | Owner state | Assignment deadline | Deliverable | Closure test | Depends on | Evidence location | Target | Escalation | Repository work? | Status |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| F1 | HARD_GATE | Manifest carries the approved chain ID `svc-mainnet-1`, an approved network ID, a genesis time fixed after GO, four real allocation addresses with independent custody, and a published genesis SHA-256; the approved address-format safeguards are implemented and verified | Founder, with founder-designated custodians | ASSIGNED | — | `config/mainnet.toml` with no `REQUIRED_` placeholder, four allocation addresses, network ID and genesis time; `docs/evidence/<date>-f1-manifest-values/` with the command output | `svc-node mainnet verify --manifest config/mainnet.toml` exits 0 with no placeholder; the four addresses equal the founder-supplied list; the published genesis SHA-256 equals `sha256sum genesis.json` | F4, E2 | `docs/evidence/2026-12-13-founder-f1-decision-1-policy/DECISION.md`, `docs/evidence/2026-12-13-founder-f1-decision-2-policy/DECISION.md`, `docs/evidence/2026-12-13-founder-f1-address-format-option-a/DECISION.md`, `docs/MAINNET-ALLOCATION-CUSTODY.md` | 2026-12-18 | Overdue by 1 day: recorded as a launch blocker in the campaign register and the launch decision is marked blocked until it closes | Partial: safeguard implementation and verification are repository work; the addresses, custodians and network ID are founder values | BLOCKED |
| F2 | HARD_GATE | Numeric staking, slashing, unbonding and reward parameters approved; validator identities and operator separation recorded; self-bond funding source approved; staking genesis validates with at least four validators | Founder | ASSIGNED | — | D2-D5 values in `docs/DECISION-REGISTER.md`; `config/mainnet.toml` staking section; `docs/evidence/<date>-f2-values/` | `svc-node mainnet verify --manifest config/mainnet.toml` exits 0; `go test ./node/internal/genesis/...` staking-genesis tests pass with the approved values; four distinct operators in the manifest | F1 | `docs/F2-STAKING-DECISION-PACKAGE.md`, `docs/evidence/2026-12-13-f2-decision-1-a2/DECISION.md`, `docs/evidence/2026-12-13-f2-decision-1-a2/A2-DESIGN-REVIEW.md` | 2026-12-19 | Overdue by 1 day: recorded as a launch blocker; A2 implementation stays unauthorized until the structural design is approved | No for values; A2 implementation is repository work that is not authorized | BLOCKED |
| F3 | HARD_GATE | Governance-disabled launch decision ID, authority and model recorded; treasury and participation spending policy stated; approval registry empty at launch | Founder | ASSIGNED | — | Non-placeholder governance fields in the manifest; `docs/evidence/<date>-f3-governance-decision/` | `svc-node mainnet verify --manifest config/mainnet.toml` exits 0; `governance.enabled=false` in the manifest; the approval registry file is empty; governance-disabled regression tests pass | F1, F2 | `docs/GOVERNANCE.md`, `docs/evidence/2026-12-13-founder-d12-option-a-policy/DECISION.md`, `docs/evidence/2026-12-13-independent-d12-u2-security-review/REPORT-236cb88.md` | 2026-12-18 | Overdue by 1 day: recorded as a launch blocker | No; documentation and tests are already prepared | BLOCKED |
| F4 | HARD_GATE | Cadence **APPROVED 2026-12-16: calendar-month UTC**; 2,500,000,000 founder SVC over 48 monthly tranches, no cliff, and 500,000,000 other-founder SVC over 24 months are approved and not reopened. Binding the cadence into manifest and genesis remains | Founder | ASSIGNED | — | D6/D9 values in `docs/DECISION-REGISTER.md` and the manifest | Manifest cadence equals calendar-month UTC and `go test ./node/internal/vesting/...` passes with month-end and leap-year cases; the tranche count is still 48 | — | `docs/MAINNET-GO-DECISION-PACKAGES.md`, `node/internal/vesting`, `docs/evidence/2026-12-16-founder-f4-cadence/DECISION.md` | 2026-12-17 | Overdue by 1 day: recorded as a launch blocker | Partial: the decision is recorded; the binding is repository work | PREPARED |
| F5 | HARD_GATE | Signed activation authorization over the exact manifest digest, with the founder trust set and threshold approved | Founder | ASSIGNED | — | Signed authorization artifact plus trust set; `docs/evidence/<date>-f5-authorization/` | `svc-node mainnet verify-authorization --manifest <digest>` exits 0; `activation.approved_at` is not in the future; signer count meets the approved threshold | F1, F2, F3, F4, E2 | `node/internal/mainnet/auth.go`, `docs/KEY-MANAGEMENT.md` | 2026-12-20 | Overdue by 1 day: recorded as a launch blocker | No | BLOCKED |
| F6 | HARD_GATE | Reproducible production genesis built from the approved manifest, SHA-256 sidecar published, release bundle signed, deployment explicitly authorized | Founder with release engineer | ASSIGNED | — | Genesis file, sidecar, signed bundle, deployment authorization naming hosts | `svc-node mainnet verify-genesis --expect-digest --expect-sha256` exits 0; a second build reproduces the same SHA-256; the signed bundle verifies against the approved trust set | F1, F2, F3, F4, F5, R1, P1, P2, E2, O1 | `node/cmd/svc-node/mainnet_cmd.go`, `docs/MAINNET-LAUNCH.md` | 2026-12-22 | Overdue by 1 day: recorded as a launch blocker | No | BLOCKED |
| R1 | HARD_GATE | `main` protected: required status checks, no force-push, no deletion, review required, release enforcement | Repository administrator | UNASSIGNED | 2026-12-16 | Active branch protection or ruleset with the exact required contexts | `GET /repos/twiptalkapp-stack/svc-network/branches/main/protection` returns 200 with the required contexts; a direct push to `main` is refused | — | `docs/evidence/2026-12-12-branch-protection/`, `docs/GITHUB-BRANCH-PROTECTION.md` | 2026-12-16 | Overdue by 1 day: the repository administrator action is escalated to the founder, because no administrator is assigned | No; the session lacks admin permission | PREPARED |
| P1 | HARD_GATE | Hardware-backed signer for the mainnet profile, exercised end to end | Founder with physical operator | UNASSIGNED | 2026-12-16 | Device purchase or designation, custody record, signer adapter run against the device | `svc-node signer` with the hardware device produces a signature that `verify-authorization` accepts; the custody record names the device holder and location | F5 | `docs/evidence/2026-12-13-p1-*`, `docs/KEY-MANAGEMENT.md` | 2026-12-19 | Overdue by 1 day: recorded as a launch blocker; no hardware can be substituted by software | No; physical device and human operator | PREPARED |
| P2 | HARD_GATE | Six-host validator kit executed on distinct hosts with documented results | Founder with physical operators | UNASSIGNED | 2026-12-16 | Drill records per host using `docs/templates/DRILL-EVIDENCE-TEMPLATE.md` | Six distinct hosts reach consensus, a validator failure and rejoin are recorded, and the records name host, operator, commit and timestamps | O1, P1 | `docs/evidence/2026-12-13-p2-*`, `docs/templates/DRILL-EVIDENCE-TEMPLATE.md` | 2026-12-20 | Overdue by 1 day: recorded as a launch blocker | No; real hosts and operators | PREPARED |
| E1 | POST_LAUNCH | Optional external audit or endorsement, published for public review | UNASSIGNED | UNASSIGNED | 2026-12-16 | Published audit report or a public review statement, plus the response to any finding | A published report exists and every Critical/High finding has a recorded resolution or an accepted, dated risk note | — | `docs/evidence/2026-12-12-independent-review/`, `docs/AUDIT-SCOPE.md` | 2027-01-31 | Overdue by 7 days: recorded in the campaign register as post-launch assurance lagging | No; external party | OPEN |
| E2 | HARD_GATE | Reproducible release build, published SHA-256 and SBOM, and a signed release bundle under an approved trust set | Founder with release engineer | ASSIGNED | — | Release trust keys and threshold, signed bundle, published checksums and SBOM | Two independent builds from the same commit produce the same archive SHA-256; the published SHA-256 matches the built artifact; the signature verifies against the approved trust set | R1 | `docs/evidence/2026-12-15-validator-bundle-binding/README.md`, `docs/evidence/2026-12-15-release-version-identity/README.md`, `docs/OPERATIONS-READINESS.md` | 2026-12-19 | Overdue by 1 day: recorded as a launch blocker | Partial: reproducibility and bundle checks are repository work; keys and signing are founder work | BLOCKED |
| O1 | HARD_GATE | Public testnet with independent operators, monitoring on distinct hosts, and documented failure, partition and alert-storm drills | Operations owner with founder authorization | UNASSIGNED | 2026-12-16 | Approved testnet chain ID, network ID, genesis and seeds; drill records; monitoring for distinct hosts | A public testnet runs with at least four independent operators; the drill records show a validator failure, a partition and rejoin with timestamps and operators named; monitoring pages a distinct host | F1, R1, P2 | `config/testnet.toml`, `docs/INCIDENT-RUNBOOK.md`, `docs/NETWORKS.md` | 2026-12-20 | Overdue by 1 day: recorded as a launch blocker | Partial: configuration and runbooks exist; infrastructure and operators do not | BLOCKED |
| O2 | HARD_GATE | Production operating capability: on-call rotation, alert routing, retention, incident response exercised | Operations owner | UNASSIGNED | 2026-12-16 | On-call roster, alert routes, retention settings, one exercised incident | An alert reaches the named on-call route within the documented threshold and the incident record shows detection, response and resolution times | O1 | `docs/OPERATIONS-READINESS.md`, `scripts/ops/` | 2026-12-21 | Overdue by 1 day: recorded as a launch blocker | Partial: tooling exists; roster and routing do not | PREPARED |

## Policy approvals recorded 2026-12-16

The consolidated F2 policy, with Part A principles and Part B open parameters, is
`docs/F2-VALIDATOR-STAKING-POLICY.md`.

Approvals constrain the closure test; they do not close a row.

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

## Counts

| Severity | Rows | Closed |
|---|---:|---:|
| HARD_GATE | 12 | 0 |
| POST_LAUNCH | 1 | 0 |
| Total | 13 | 0 |

These are ledger rows and they are the register denominator. `docs/MAINNET-BLOCKER-REGISTER.md`
fixes 13 tracked non-software items: 12 pre-launch hard gates (F1-F6, R1, P1,
P2, E2, O1, O2) and `E1`, which is post-launch. `docs/MAINNET-GO-GATE-CHECKLIST.md`
holds the separate 25 software gates S01-S25, all verified, and none of them is
repeated here. `scripts/mainnet/check_launch_ledger.py` parses the register and
fails if this ledger adds, drops or renames an ID.

## Folded sub-requirements

Four requirements that an earlier revision of this ledger listed as separate
rows are not independent gates. They are folded into their parent so the same
acceptance test is not counted twice.

| Folded ID | Folded into | Why |
|---|---|---|
| S-GOV | F3 | The governance activation values (D10/D12) and the governance-disabled launch decision are one acceptance test: the manifest carries a decision ID, authority and model, and `governance.enabled=false`. |
| S-VEST | F4 | The cadence is exactly F4's test, and it is decided: **calendar-month UTC**, founder decision 2026-12-16. What remains is binding it into the manifest and genesis. The allocation itself (2,500,000,000 founder SVC over 48 monthly tranches, no cliff; 500,000,000 other-founder SVC over 24 months) is approved and not part of this test. `node/internal/vesting/schedule.go` computes both cadences. |
| S-WS | S08 plus B5 | The weak-subjectivity and checkpoint values are software defaults, verified in S08 (`docs/evidence/2026-12-11-light-client-trust-level/`). A public checkpoint publisher policy is B5, a post-launch scope decision; if public light clients ship at launch, B5 becomes a hard gate. |
| S-PQ | out of launch scope | `docs/MAINNET-LAUNCH-MINIMUM.md` puts post-quantum migration out of scope for the launch minimum. A PQ migration is a post-launch project, not a launch gate. If the founder wants PQ at launch, it returns as a hard gate with its own acceptance test. |

No gate was closed or downgraded by this fold: F3 and F4 stay `BLOCKED`, and the
two scope items are recorded with the document that scopes them out.

## Milestones

| Date | Milestone | Rows that must move |
|---|---|---|
| 2026-12-16 | Every `UNASSIGNED` row has a named accountable role, and R1 has an administrator | R1, P1, P2, O1, O2, E1 |
| 2026-12-17 | Allocation and vesting decisions recorded | F4, S-VEST |
| 2026-12-18 | Identity, governance and allocation values in the manifest | F1, F3, S-GOV |
| 2026-12-19 | Staking and light-client values recorded; release bundle signed; hardware signer exercised | F2, S-WS, S-PQ, E2, P1 |
| 2026-12-20 | Public testnet with independent operators; activation authorization signed | O1, P2, F5 |
| 2026-12-21 | Production operating capability exercised | O2 |
| 2026-12-22 | Genesis built, verified, reproducible and deployment authorized | F6 |

No milestone is a review meeting. Each date is the day the row's closure test
must pass, and a missed date is escalated the same day.

## Fastest safe closure path

The critical path is `R1 → E2 → F1 → F2 → F3 → F5 → F6`, with `O1 → O2` and
`P1 → P2` running in parallel and `F4`/`S-VEST` unblocking F1 and F5 early.

1. Assign the administrator and the operator roles (2026-12-16). Nothing on the
   critical path can be enforced without `R1`.
2. Record F4 and S-VEST, because both feed the manifest that F1 and F5 bind.
3. Implement and verify the remaining repository-side work in parallel: bundle
   identity and SBOM binding are already enforced (register 1.78-1.81); the
   address safeguards are implemented and await founder values.
4. Sign the release bundle (E2) before F5, because F5's authorization binds the
   release hash.
5. Run the public testnet and the six-host drill while F1-F3 values are recorded.
6. Build the genesis only after F5 is signed, then verify and publish it.

## What repository work cannot close

`F1`-`F6` values and signatures, `R1` administration, `P1`/`P2` physical
execution, `E1` external assurance, `O1`/`O2` public operations, and the numeric
or policy values in `S-GOV`, `S-WS`, `S-VEST` and `S-PQ`. No repository change
can substitute for any of them, and none is marked closed here.
