# Gate action packs: the shortest exact path for each open gate

Date: 2026-12-15
Denominator: 12 pre-launch hard gates plus `E1` post-launch
(`docs/LAUNCH-BLOCKER-MATRIX.md`). Nothing here reopens an approved decision.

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
| Blocking class | founder value; one human comparison of the four addresses |

## F2 staking values, validator identities, self-bond funding

| | |
|---|---|
| Already recorded | at least four independent validators; permissionless participation; Decision 1 = A2 as policy; internal design review of A2 |
| Still unapproved | `MinSelfBond`, `MinDelegation`, `MaxValidators`, slash fractions, unbonding period, evidence max age, validator identities, implementation authorization for A2 |
| Exact action | Record the numbers and the identities; authorize A2 only with the structural design in `A2-DESIGN-REVIEW.md`; then `svc-node mainnet build-genesis` with the approved manifest |
| Evidence file | `docs/evidence/<date>-f2-values/DECISION.md`; genesis `verify-genesis` output |
| Acceptance | genesis validates with at least four validators, no duplicate operators, and `MinSelfBond` non-zero; ADV-004 scenarios 1, 4 and 5 have a stated cost |
| Repo state | ready: no default values exist; every parameter must be supplied and is validated |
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

## F4 vesting rule

| | |
|---|---|
| Exact action | Select fixed 30-day UTC or calendar-month UTC, one word |
| Evidence file | `docs/evidence/<date>-f4-rule/DECISION.md` |
| Acceptance | the selected rule is in the manifest and genesis; if calendar-month, the versioned binding and boundary tests exist |
| Repo state | ready: both rules implemented and tested; build pins fixed 30-day until changed |
| Blocking class | founder value |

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
| Required status checks | the 16 checks that pass on every pull request: Adversarial security exercise (fast tier); Dependency and vulnerability audit; Deterministic simulation and fuzz smoke; Key custody and start-guard drill; Light-client smoke (single host); Linux and Windows laptop packages; Linux x64 operator package; Local-first launch and founder-failover simulation; Mainnet-like simulation matrix (fast tier); Multi-node alert and recovery exercise; Multi-node devnet verification; Multi-node incident drill; Ops monitor tests and live smoke; Readiness verdict (fast tier, every push); Reproducible laptop package; SSH harness orchestration smoke (single host); Secret and safety scan; Unit tests (Go and Rust); Windows x64 build, tests and package |
| Bypass | `current_user_can_bypass: never` |

Note: the list above is 19 names; the register's requirement is "the 16 required
contexts". The three that also appear as skipped on pull requests — Adversarial
security exercise (slow tier, strict), Mainnet-like simulation matrix (slow
tier, strict), Combined readiness verdict — are excluded, leaving 19 candidates.
The administrator selects the 16 and records the chosen set; this document does
not decide it.

| | |
|---|---|
| Exact action | Administrator enables the ruleset, adds the 16 contexts, decides the signing path |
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
| Already done | load containment measured on a local four-validator devnet: 1,100 accepted transfers, 1,800 replays, 12 blocks committed during the sustained phase, over-size transaction refused with the configured cap, memory bounded, mempool drained (`docs/evidence/2026-12-15-load-containment/`) |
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
