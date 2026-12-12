# Mainnet GO gate checklist

Last verified: 2026-12-12
Baseline: PR #57 head `728ca18fc8513c23c14295fae7f3cf50bf744bfe` plus
PR #58 head `53bbe97da0edd77d65413a615dfa9686f8d1cd00`, against `main` at
`302a1d0e741277706c35633ef7961db37c446154`. The isolated integration
candidate `integration/mainnet-go-2026-12-12` also contains the resolved merge
of PR #43 and carries the same node tree as PR #58.
Verdict: **MAINNET NO-GO**

This checklist separates evidence that exists from decisions and physical work
that does not. `DONE` means the software or evidence gate is closed, not that
mainnet may be activated. Mainnet activation still requires explicit founder
authorization after every blocking gate is satisfied. The founder decision
options are in `docs/MAINNET-GO-DECISION-PACKAGES.md`.

## Current disposition

| Category | Gates |
|---|---|
| Completed software/simulation | CI, build and dependency; Windows launch path; package reproducibility; deterministic PoS and fuzz; local devnet and recovery; launch bundle and failover; release trust and signer code; mainnet founder/release trust duplicate-key rejection; light-client verification code; tokenomics invariants; governance ledger behind approval; governance escrow transfer and allocation guards; mainnet genesis verifier hardening; devnet genesis validation; independent security review; review follow-up N-1 to N-3; repository safety scan |
| In progress | No software gate is actively in progress in this change. N-4 (vesting-month rule) needs a founder decision; N-6 (Windows preview release/build) is a release-process gate; N-5 is a historical evidence-traceability note. |
| Blocked by founder decision | D9 post-quantum scheme; D10/D12 governance values and authorization; D13 weak-subjectivity/freshness/publisher policy values; exact vesting-month rule (N-4) |
| Blocked by repository administration | `main` branch protection and required checks |
| Blocked by physical/external evidence | Six independent physical hosts; HSM/TPM/KMS or remote signer with anti-rollback; public testnet operations; physical six-validator test |

## Closed software and simulation gates

| Gate | Status | Evidence | Notes |
|---|---|---|---|
| CI, build and dependency gate | DONE | PR #54 merge `302a1d0`, 16/16 checks success; PR #53 post-merge devnet `48944768468` and simulation `48944768426` | Includes Go/Rust tests, race, fuzz, devnet, packages, custody, light client, dependency audit and safety scan; PR #54 added the governance gate and checkpoint policy |
| Windows cross-platform launch path | DONE | `53b7545`; Windows job `150535483388`; post-merge Windows job `150537894013` | Rejects rooted paths such as `/etc/passwd` and volume-qualified paths before joining the bundle directory |
| Linux/Windows package reproducibility | DONE | `docs/evidence/2026-12-11-mainnet-go-final/package-reproducibility.txt`; CI `Reproducible laptop package` | Byte-identical rebuilds; no production release was cut |
| Deterministic PoS and fuzz | DONE | Simulation run `48944004071`; `docs/evidence/2026-12-11-mainnet-go-final/` | 1,000-validator coverage, partition/restart/long-run scenarios, fuzz targets |
| Local devnet and recovery | DONE | Devnet run `48944004041`; post-merge `48944768468`; soak evidence | Single-host/netns evidence only; not physical multi-host |
| Launch bundle and founder failover | DONE | Launch run `48944004045`; `docs/evidence/2026-12-11-mainnet-go-final/launch-simulation.*` | Local simulation only |
| Release trust and signer code | DONE | `29689a1`, `6aab5af`, this change; unit/race/fuzz CI | Release trust rejects duplicate public keys, including non-canonical base64, and counts distinct raw keys; founder keys, custody ceremony and physical HSM remain open |
| Mainnet founder trust duplicate keys | DONE | `node/internal/mainnet/auth.go`, `manifest_test.go` | Founder authorization counts distinct raw public keys; one key under two IDs cannot satisfy a threshold; founder keys and custody remain D9 |
| Light-client verification code | DONE | `node/internal/lightclient`, `node/internal/checkpoint/trust.go`, adversarial tests, light-client CI job | Trusting period, trust level and checkpoint maximum age are explicit; optional publisher threshold with detached Ed25519 signatures; approved policy values and publisher keys remain open |
| Tokenomics invariants | DONE | `node/internal/genesis/approved_design_test.go`, ledger tests | 10B SVC, 8 decimals, 500M treasury, 2.5B founder/48, 500M other founders/24, 6.5B participation locked |
| Mainnet genesis verifier hardening | DONE | `node/internal/mainnet/manifest.go`, `manifest_test.go` | Rejects trailing `app_state` JSON, duplicate/missing genesis validator addresses, non-canonical duplicate consensus keys and manifest/staking operator mismatch |
| Devnet genesis validation | DONE | `node/internal/genesis/genesis.go`, `staking_genesis_test.go` | Binds `app_state.genesis_time` to the genesis document, rejects trailing `app_state` data and rejects duplicate or missing genesis validators; `InitChain` direct-start binding remains a Low residual |
| Independent security review | DONE for the software candidate | `docs/evidence/2026-12-12-independent-review/` | Two fresh-context review conversations: `00a6ce1` requested changes for N-1/N-2; `53bbe97` approved the fixes with no regressions. This is an independent simulation review, not a third-party external audit; physical and custody gates remain open |
| Review follow-up N-1 to N-3 | DONE | `53bbe97`, `docs/evidence/2026-12-12-independent-review-followup/` | Rejects module accounts as slash treasury destinations, rejects all trailing transaction bytes, and hardens devnet genesis validation; N-4/N-5/N-6 remain open as documented |
| Governance ledger integration behind approval gate | DONE (activation blocked) | `node/internal/ledger/governance.go`, `governance_integration_test.go`, `node/internal/app/app.go`; `docs/evidence/2026-12-12-governance-approval-binding/`, `docs/evidence/2026-12-12-escrow-and-trust-hardening/` | Proposal, vote, escrow, bonded-stake snapshot, tally, timelock and text-proposal execution state; genesis, state load, migration and invariants reject `enabled=true` without an immutable approval that binds the exact parameters and treasury address; registry is not mutable at runtime; user transfers and claims to the escrow account are rejected; treasury and allocation addresses cannot equal escrow; mismatched parameters, treasury substitution and migration are regression-tested |
| Checkpoint publisher threshold | DONE behind explicit policy; values BLOCKED | `node/internal/checkpoint/trust.go`, `trust_test.go` | Publisher trust rejects duplicate public keys, so one key under two IDs cannot satisfy a threshold; threshold and keys remain D13 decisions |
| Repository safety scan | DONE | `Secret and safety scan` CI job; `scripts/check-repo-safety.sh` | Mainnet defaults remain fail-closed |

## Open software and protocol gates

| Gate | Status | Evidence / blocker | Next action |
|---|---|---|---|
| Governance activation (D10/D12) | BLOCKED; ledger path DONE behind approval gate | State, tx, escrow, snapshot, tally, timelock and execution path implemented and tested; the immutable approval registry is empty | Founder records D10/D12 values and authorization; a reviewed change records an approval that binds the decision ID to the exact parameter hash and treasury address |
| Weak-subjectivity and checkpoint policy | DONE behind explicit policy; values BLOCKED | `Policy.Validate` requires trusting period, trust level and checkpoint max age; optional publisher threshold and detached signatures; stale/wrong-publisher tests and live smoke pass | Founder approves period, freshness, publisher threshold and publisher custody |
| Exact vesting-month rule (N-4) | BLOCKED; comparison implemented | `node/internal/vesting` computes fixed-30-day and calendar-month UTC with leap-year/month-end tests; no rule selected. The manifest accepts any positive interval, while the genesis verifier requires `ledger.MonthSeconds`; this is fail-closed | Founder chooses the rule; then add a versioned field, migration and manifest/genesis binding |
| Post-quantum scheme | BLOCKED; evaluation and registry implemented | `docs/POST-QUANTUM-READINESS.md` has scheme sizes and a phased migration plan; `node/internal/pqc` is isolated and not imported by consensus | Founder chooses hybrid, PQ-only or defer from `docs/MAINNET-GO-DECISION-PACKAGES.md`; no consensus change before approval |
| Branch protection and release enforcement (N-6) | BLOCKED (admin permission) | `admin:false`, `maintain:false`; `GET /branches/main/protection` returns HTTP 403; ruleset list empty; raw evidence in `docs/evidence/2026-12-12-branch-protection/`. The Windows preview is a separate module outside the release package and required checks | Repository administrator applies the exact steps in that evidence directory or `docs/GITHUB-BRANCH-PROTECTION.md`; do not promote the Windows preview without required checks, signing and reproducibility |
| Independent security review | DONE for the software candidate; external audit not commissioned | `docs/evidence/2026-12-12-independent-review/`; two fresh-context reviews at `00a6ce1` and `53bbe97` | The `00a6ce1` review requested changes for N-1/N-2; the `53bbe97` delta review approved with no regressions. This is an independent simulation review, not a signed third-party audit |

## Change evidence (2026-12-12)

Local verification with Go `1.26.12`. The baseline `main` is
`302a1d0e741277706c35633ef7961db37c446154`; the governance approval fix is
based on PR #55 head `652a1b6`.

| Check | Command | Result |
|---|---|---|
| Go vet | `cd node && go vet ./...` | PASS |
| Full Go suite | `cd node && go test ./... -count=1` | PASS |
| Race suite | `cd node && go test ./... -race -count=1` | PASS |
| Deterministic PoS and long-run simulation | `go test ./internal/ledger -run 'TestDeterministicPoSSimulation|TestPoSSimulationLargeValidatorSet|TestSimulation|TestAcceleratedPoSSimulationLongRun' -v -count=1` | PASS |
| Full simulation/fuzz script | `FUZZTIME=2s bash scripts/sim/run-simulations.sh /tmp/sim-2026-12-12-final3` | PASS, including 20-seed PoS, 1,000-validator and long-run cases |
| Checkpoint fuzz smoke | `go test ./internal/checkpoint -run=^$ -fuzz='^FuzzCheckpointValidate$' -fuzztime=5s` | PASS |
| Light-client policy fuzz smoke | `go test ./internal/lightclient -run=^$ -fuzz='^FuzzPolicyValidate$' -fuzztime=5s` | PASS |
| Live light-client smoke | `python3 scripts/light/smoke_light_verify.py --workdir /tmp/svc-light-smoke-2026-12-12-final --json-out docs/evidence/2026-12-12-light-client/summary.json` | PASS, 13/13 checks, including stale checkpoint rejection |
| Branch protection permission probe | `GET /repos/twiptalkapp-stack/svc-network/branches/main/protection` | HTTP 403; evidence in `docs/evidence/2026-12-12-branch-protection/` |
| Captured verification bundle | `docs/evidence/2026-12-12-verification/` | Commands and simulation logs for the checks above |

This evidence closes software checks only. It does not satisfy D9, D10, D12,
physical-host drills, HSM custody or branch-protection administration.

### 2026-12-12 governance approval binding fix

Evidence: `docs/evidence/2026-12-12-governance-approval-binding/`.
Code commit: `457e589574cfd80f69ac443e50c067a6914970ae` on
`fix/gov-approval-binding`, based on PR #55 head `652a1b6`.

| Check | Command | Result |
|---|---|---|
| Go vet | `cd node && go vet ./...` | PASS |
| Full Go suite | `cd node && go test ./... -count=1` | PASS |
| Race suite | `cd node && go test ./... -race -count=1` | PASS |
| Governance approval tests | `cd node && go test ./internal/ledger -run 'TestGovernance|TestDisabledGovernance' -count=1 -v` | PASS |
| Checkpoint and light-client tests | `cd node && go test ./internal/checkpoint ./internal/lightclient -count=1 -v` | PASS |
| Simulation and fuzz | `FUZZTIME=2s bash scripts/sim/run-simulations.sh docs/evidence/2026-12-12-governance-approval-binding/sim` | PASS, including 10 fuzz targets |
| Light-client smoke | `python3 scripts/light/smoke_light_verify.py --workdir /tmp/svc-light-gov-approval-final --json-out docs/evidence/2026-12-12-governance-approval-binding/light-client-summary.json` | PASS, 13/13 |
| Evidence checksums | `python3 scripts/check-evidence.py` | PASS, 0 failed |
| Repository safety | `bash scripts/check-repo-safety.sh` | PASS |

This fixes F-25 (governance approval binding) and F-26 (duplicate checkpoint
publisher keys). The escrow/trust hardening follow-up fixes F-27 (permissionless
escrow transfer halt), F-28 (mainnet founder trust duplicate public keys), F-29
(release trust non-canonical base64 duplicate bypass) and corrects F-30 (evidence
overclaim). It does not approve D10/D12 or D13 values, create genesis, deploy,
activate governance/mainnet or satisfy any physical/external gate. All runs are
local single-host runs.

### 2026-12-12 escrow and trust hardening follow-up

Evidence: `docs/evidence/2026-12-12-escrow-and-trust-hardening/`.
Branch: `fix/gov-escrow-and-trust-duplicates`, based on PR #56 head
`0fcae0cc673a809111d6c0fc869238b3151380cd`.

| Check | Command | Result |
|---|---|---|
| Go vet | `cd node && go vet ./...` | PASS |
| Full Go suite | `cd node && go test ./... -count=1` | PASS |
| Race suite | `cd node && go test ./... -race -count=1` | PASS |
| Governance and escrow tests | `cd node && go test ./internal/ledger -run 'TestGovernance|TestDisabledGovernance' -count=1 -v` | PASS |
| Mainnet and launch trust tests | `cd node && go test ./internal/mainnet ./internal/launch -count=1 -v` | PASS |
| Simulation and fuzz | `FUZZTIME=2s bash scripts/sim/run-simulations.sh docs/evidence/2026-12-12-escrow-and-trust-hardening/sim` | PASS, including 10 fuzz targets |
| Evidence checksums | `python3 scripts/check-evidence.py` | PASS |
| Repository safety | `bash scripts/check-repo-safety.sh` | PASS |

The checkpoint publisher duplicate-key fix (F-26) covers
`checkpoint.TrustPolicy` only. The mainnet founder trust set
(`mainnet.TrustSet`) and release trust set (`launch.ReleaseTrustSet`) are
separate and are fixed in this follow-up.

### 2026-12-12 independent review and follow-up

Evidence: `docs/evidence/2026-12-12-independent-review/` and
`docs/evidence/2026-12-12-independent-review-followup/`.

Two fresh-context review conversations were run. The first reviewed the
integrated candidate at `00a6ce1` and returned REQUEST CHANGES for N-1
(governance escrow accepted as a slash destination) and N-2 (trailing
transaction bytes). The delta review at PR #58 head `53bbe97` returned APPROVE
for the N-1, N-2 and `genesis.Validate` N-3 fixes, with no regressions. The
second review did not review later docs-only commits; the node tree is the same
on the integration branch.

| Check | Command | Result |
|---|---|---|
| Go vet | `cd node && go vet ./...` | PASS |
| Full Go suite | `cd node && go test ./... -count=1` | PASS |
| Race suite | `cd node && go test ./... -race -count=1` | PASS |
| Escrow slash destination | `cd node && go test ./internal/ledger -run 'TestGovernanceRejectsEscrowSlashDestination' -count=1 -v` | PASS |
| Trailing transaction data | `cd node && go test ./internal/ledger -run 'TestDecodeRejectsTrailingData' -count=1 -v` | PASS |
| Devnet genesis binding | `cd node && go test ./internal/genesis -run 'TestValidateRejectsDuplicateGenesisValidator|TestValidateBindsGenesisTimeAndAppStateTrailingData' -count=1 -v` | PASS |
| Mainnet founder trust duplicate keys | `cd node && go test ./internal/mainnet -run 'TestDecodeTrustSetRejectsDuplicatePublicKeys|TestVerifyAuthorizationRejectsOneKeyUnderTwoIDs' -count=1 -v` | PASS |
| Release trust duplicate keys | `cd node && go test ./internal/launch -run 'TestReleaseTrustRejectsDuplicatePublicKeys|TestReleaseTrustVerifyCountsDistinctPublicKeys' -count=1 -v` | PASS |
| Checkpoint publisher duplicate keys | `cd node && go test ./internal/checkpoint -run 'TestTrustPolicyRejectsOneKeyUnderTwoPublisherIDs' -count=1 -v` | PASS |
| Fuzz smoke | `cd node && go test ./internal/ledger -run=^$ -fuzz='^FuzzDecodeSignedTx$' -fuzztime=5s` and the state/manifest/app-state targets | PASS |
| Evidence checksums | `python3 scripts/check-evidence.py` | PASS, 0 failed |
| Repository safety | `bash scripts/check-repo-safety.sh` | PASS |

N-1/N-2 and the `genesis.Validate` part of N-3 are fixed. N-3's `InitChain`
direct-start binding remains a Low residual. N-4 is a founder decision: the
manifest accepts any positive vesting interval, while the genesis verifier
requires 30 days; this fails closed. N-5 is a historical evidence-traceability
note; this section and the traceability file record the exact heads. N-6 is a
release-process gate: the Windows preview is a separate module, unsigned and
outside required checks. None of these findings authorizes mainnet.

## Blocked on founder decisions

These are not engineering defaults. No value below is chosen by this work.

- Chain ID, network ID, genesis time, genesis hash and activation authorization.
- Validator identities, count, operator separation and self-bond funding.
- Minimum self-bond, minimum delegation, active-set cap, commission bounds and epoch length.
- Slash fractions, jail duration, evidence window and slash destination.
- Unbonding period, redelegation policy and weak-subjectivity period.
- Reward source, inflation, fee model and treasury/participation authority.
- Allocation addresses and custody.
- Signer custody, backups, holders, rotation and release trust keys.
- Governance deposit, quorum, pass, veto, timelock and execution authority.
- Seed operators, DNS names and node IDs.

## Blocked on physical or external evidence

- Six distinct physical hosts with independent operators, non-loopback
  addressing, power-loss, disk-full and clock-skew drills.
- Public testnet operations: firewall/NAT, cross-site latency, monitoring,
  incident response and DDoS behaviour.
- Physical HSM/TPM/KMS or remote signer with proven anti-rollback.
- Validator key rotation and custody ceremony.
- Public checkpoint distribution and an independent publisher key.

## Activation boundary

No mainnet genesis, production secret, validator identity, deployment, release
or launch authorization is created by this checklist or the accompanying code.
Mainnet remains fail-closed until the founder explicitly authorizes activation.
