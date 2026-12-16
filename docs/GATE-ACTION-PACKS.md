# Gate action packs: the shortest exact path for each open gate

Date: 2026-12-15
Denominator: 12 pre-launch hard gates. `E1` is tracked as post-launch, so the
register holds 13 non-software rows: 12 that count, 1 that does not
(`docs/MAINNET-BLOCKER-REGISTER.md` sections 0 and 1, which win on any
disagreement). Nothing here reopens an approved decision.

Each pack names the single next action, the evidence file that proves it, and
the check that must pass. Where the repository can finish the work, it is
already done and named; where it cannot, the pack is written so the authorized
person spends minutes, not hours.

## F1 chain identity, genesis time, addresses, custody

| | |
|---|---|
| Already recorded | `svc-mainnet-1`; four separate allocation addresses with independent custody as policy; four separate wallet authorities with a 2-of-3 treasury intent; F1 decision 3 (address-format residual risk accepted with off-chain safeguards) |
| Still unapproved | network ID value, genesis time, the four **actual** addresses, named custodians |
| Exact action | Fill `config/mainnet.toml` `network_id`, `genesis_time`, four `allocation` addresses and custodians; run `svc-node mainnet verify --manifest config/mainnet.toml` and `svc-wallet allocation-preflight --manifest config/mainnet.toml` |
| Evidence file | `docs/evidence/<date>-f1-values/DECISION.md` plus the verify output |
| Acceptance | `svc-node mainnet verify` reports no identity blocker; `svc-wallet allocation-preflight` reports four distinct addresses with matching public keys; no `REQUIRED_` token remains in `config/mainnet.toml` |
| Repo state | ready: manifest validation rejects placeholders, preflight is public-key only, the active-network banner and genesis allowlist are implemented |
| Recorded policy 2026-12-16 | genesis time is UTC and **set once** at freeze, never guessed, backdated or shifted for deployment delays; four separately verified destinations (treasury, founder vesting, other founders' vesting, participation), each checked against its intended allocation before approval; treasury is a mandatory 2-of-3 multisig with three distinct custodians, no person holding two shares, documented and tested recovery, no administrator bypass (`docs/evidence/2026-12-16-founder-f1-genesis-time/`, `...-f1-four-destinations/`, `...-treasury-2of3/`) |
| Blocking class | founder value; one human comparison of the four addresses |

## F2 staking values, validator identities, self-bond funding

| | |
|---|---|
| Already recorded | at least four independent validators; permissionless participation; Decision 1 = A2 as policy; internal design review of A2 |
| Still unapproved | `MinSelfBond`, `MinDelegation`, `MaxValidators`, slash fractions, unbonding period, evidence max age, validator identities, implementation authorization for A2 |
| Exact action | Record the numbers and the identities; then `svc-node mainnet build-genesis` with the approved manifest. A2 stays unimplemented: `A2-DESIGN-REVIEW.md` says **not safe to implement now** until its preconditions (treasury is a single ed25519 account today) are met and separately approved. |
| Evidence file | `docs/evidence/<date>-f2-values/DECISION.md`; genesis `verify-genesis` output |
| Acceptance | genesis validates with at least four validators, no duplicate operators, and `MinSelfBond` non-zero; ADV-004 scenarios 1, 4 and 5 have a stated cost. A2-funded self-bonds are not required for F2 to close; if they are used, the A2 preconditions apply first. |
| Repo state | ready: no default values exist; every parameter must be supplied and is validated |
| Recorded policy 2026-12-16 | four independent operators with separate ownership and operational control; four nodes under one organisation do not satisfy; **no geographic quota** (geography is not a gate, no minimum countries, no per-location cap) (`docs/evidence/2026-12-16-founder-f2-four-independent-operators/`, `...-f2-no-geographic-quota/`) |
| Recorded policy 2026-12-16 (validator) | permissionless admission with no allowlist or founder veto; uniform bond: every validator faces the same published requirement with no special discount, and the amount comes from the staking economics review; rewards only from the 6,500,000,000 SVC participation allocation, with no additional minting and no supply expansion; transparent, deterministic, proportionate and equal penalties with no discretionary exemption; uniform unbonding: one published, protocol-defined unbonding period for every validator, with the duration still open; permissionless delegation with retained ownership; delegators may switch validators or undelegate at any time subject only to the published unbonding period, with no discretionary approval. No numeric parameter is set by these policies (`docs/evidence/2026-12-16-founder-f2-*`) |
| Recorded policy 2026-12-16 (commission and set size) | validators set their own commission, disclosed before delegation with no hidden deductions and advance notice under a common rule; there is no permanent maximum validator count, and no hard-coded permanent cap or discretionary admission may be introduced |
| Authoritative policy | `docs/F2-VALIDATOR-STAKING-POLICY.md` Part A (settled principles) and Part B (every open parameter by exact name) |
| Blocking class | founder value plus A2 implementation authorization |

## F3 governance decision and treasury policy

| | |
|---|---|
| Already recorded | governance disabled at launch; activation needs separate approval; no unilateral admin control; Option A policy with zero release default |
| Still unapproved | governance decision ID, authority, model in the manifest; treasury and participation spending policy text |
| Exact action | Fill the three manifest governance fields and write the spending policy; keep `governance.enabled=false` and the approval registry empty |
| Evidence file | `docs/evidence/<date>-f3-decision/DECISION.md` |
| Acceptance | `manifest.go` accepts the values (no placeholders); `governance.enabled=false`; registry empty |
| Repo state | ready: `manifest.go` refuses placeholder governance fields |
| Blocking class | founder value |

## F4 vesting cadence

| | |
|---|---|
| Already approved | 2,500,000,000 founder SVC (25%) over **48 monthly tranches, no cliff**; 500,000,000 other-founder SVC over 24 months; participation 65% locked (`docs/DECISION-REGISTER.md`, `docs/MAINNET-GO-DECISION-PACKAGES.md`) |
| Cadence | **APPROVED 2026-12-16: calendar-month UTC**, same day and time each month, clamped to month end (`docs/evidence/2026-12-16-founder-f4-cadence/DECISION.md`). Fixed 30-day UTC is no longer an option; it is only this build's current behaviour until the binding lands |
| Tranche count | 48 monthly tranches, no cliff. The tranche count is not open. |
| Still open | implementation and verification, not a decision: a versioned cadence field in the manifest, rejection of mixed cadences, the cadence bound into the genesis hash, boundary tests for leap year, month end and year boundary, and a rebuilt genesis |
| Exact action | Implement the binding and its boundary tests, then rebuild the genesis and confirm the cadence appears in the manifest digest |
| Evidence file | `docs/evidence/<date>-f4-calendar-month-binding/` with the test output and the manifest field |
| Acceptance | the manifest and genesis carry calendar-month UTC; `go test ./node/internal/vesting/...` passes with leap-year and month-end cases; the tranche count is still 48 and the allocation total unchanged |
| Repo state | decision recorded; `node/internal/vesting` computes both cadences; `manifest.go` still pins fixed 30-day |
| Blocking class | repository implementation, then founder genesis rebuild |

## F5 activation authorization

| | |
|---|---|
| Exact action | Approve the trust set and threshold, then sign the authorization over the exact manifest digest |
| Evidence file | signed authorization plus `svc-node mainnet verify-authorization` output |
| Acceptance | `verify-authorization` succeeds; `activation.approved_at` is not in the future; the digest matches the frozen manifest |
| Repo state | ready: `auth.go` verifies; nothing is signed |
| Blocking class | founder signature |

## F6 genesis build, release, deployment

| | |
|---|---|
| Exact action | After F1-F5, P1, P2 and E2: build the production genesis, publish the SHA-256 sidecar, sign the bundle, authorize deployment |
| Evidence file | genesis, sidecar, signed bundle, deployment authorization |
| Acceptance | `verify-genesis` succeeds on the published file; sidecar digest matches; deployment is explicitly authorized |
| Repo state | ready: `build-genesis` and `verify-genesis` implemented |
| Blocking class | founder signature plus release |

## E2 signed release and independent verification

| | |
|---|---|
| Already done | reproducible packages in CI for Linux and Windows; `scripts/release/release_record.py` binds artifact, SBOM, commit and CI run; the `Reproducible laptop package` job derives and checks a record on the real package |
| Exact action | Approve release trust keys and threshold, sign the record, have a second person rebuild and compare |
| Evidence file | signed record, second-person verification note with the digest they computed |
| Acceptance | the second person's digest equals the published digest and the signature verifies under the approved trust set |
| Blocking class | founder signature plus independent verifier |

## R1 branch protection

Exact required settings, none of which this work changes:

| Setting | Value |
|---|---|
| Ruleset | `SVC Main Branch Protection` (id `29397647`), currently `enforcement: disabled` by founder preference |
| Targets | `~DEFAULT_BRANCH` and `~ALL` |
| Rules | deletion blocked, non-fast-forward blocked, update blocked, linear history, PR required with 3 approvals, last-push approval, thread resolution, code quality, required signatures |
| Missing rule | `required_status_checks` is **absent** from the live ruleset (checked 2026-12-15): the administrator must add that rule, not just enable the ruleset |
| Required status checks | the 16 contexts in `docs/GITHUB-BRANCH-PROTECTION.md` "Required status checks", which `scripts/ci/check-required-contexts.py` verifies against the four PR workflows: Secret and safety scan; Unit tests (Go and Rust); Dependency and vulnerability audit; Multi-node devnet verification; Ops monitor tests and live smoke; SSH harness orchestration smoke (single host); Key custody and start-guard drill; Multi-node incident drill; Light-client smoke (single host); Linux and Windows laptop packages; Reproducible laptop package; Linux x64 operator package; Windows x64 build, tests and package; Multi-node alert and recovery exercise; Deterministic simulation and fuzz smoke; Local-first launch and founder-failover simulation |
| Bypass | `current_user_can_bypass: never` |

The 16 are already decided: they are the pull-request jobs the workflows emit,
and the checker refuses any list that does not match both the workflows and the
ruleset payload. `Adversarial security exercise (fast tier)`, `Mainnet-like
simulation matrix (fast tier)` and `Readiness verdict (fast tier, every push)`
run on pull requests but are **not** required contexts; the slow tiers and the
combined verdict do not report on pull requests at all. The administrator
therefore has no selection to make, only the enablement and the payload to
apply.

| | |
|---|---|
| Exact action | Administrator adds the `required_status_checks` rule with the 16 contexts above, sets `enforcement: active`, and decides the required-signatures path (`required_signatures` is already in the ruleset but inactive while enforcement is off) |
| Evidence file | `GET /branches/main/protection` 200 response, or the ruleset JSON with `enforcement: active` |
| Acceptance | a PR with a failing required check cannot merge; a direct push to `main` is rejected |
| Blocking class | repository administrator |

## P1 hardware signer

| | |
|---|---|
| Exact action | Obtain the device, configure it, record attestation, run the rollback, backup, restore and failover drill |
| Evidence file | `docs/evidence/<date>-p1-signer/` with attestation and drill transcript |
| Acceptance | a rollback attempt is refused; failover produces no double sign; an independent reviewer signs off |
| Repo state | ready: adapters and the watermark path are software-only and tested (S20) |
| Blocking class | physical device and operator |

## P2 independent validators

| | |
|---|---|
| Exact action | Run `docs/physical/SIX-INDEPENDENT-OPERATOR-KIT.md` on distinct hosts with the founder-approved operators |
| Evidence file | one directory per operator with serial/asset tags, signed attestations, one genesis hash, partition/rejoin timestamps |
| Acceptance | `scripts/multihost/verify_evidence.py` exits 0 with `distinct_machines == 6`, `scope.multi_host: true`, H1-H12 passed |
| Blocking class | physical hosts and operators |

## O1 public testnet and load

| | |
|---|---|
| Already done | load containment measured on a local four-validator devnet: 1,100-transfer burst, 21,400 sustained requests, 12 blocks committed during the sustained phase, over-size transaction refused with the configured cap, memory bounded, mempool drained. The burst also proved the nonce rule: 1,099 of 1,100 single-account transfers were refused with code 3, so one account holds one mempool slot and cannot fill the cap alone (`docs/evidence/2026-12-15-load-containment/`) |
| Exact action | Approve testnet chain ID and network ID, stand up the public testnet, repeat the load and partition drills on real hosts, record alert-storm results |
| Evidence file | `docs/evidence/<date>-o1-testnet/` with drill transcripts and monitor exports |
| Acceptance | the C17 criteria pass on real infrastructure; failure, partition and alert-storm drills are recorded with timestamps |
| Blocking class | founder authorization plus operations |

## O2 production operations

| | |
|---|---|
| Exact action | Deploy monitoring with retention, configure paging and escalation, name the on-call rotation, run one real incident exercise |
| Evidence file | `docs/evidence/<date>-o2-operations/` with alert IDs, page transcripts, incident log |
| Acceptance | a page reaches a human; retention is configured; the exercise has a decision log and an independent reviewer |
| Blocking class | operations |

## E1 external audit (post-launch)

Not a launch precondition under `F-POLICY-2026-12-15-LAUNCH`. Engage an auditor
after launch; any Critical/High finding becomes a hard gate at that point.
