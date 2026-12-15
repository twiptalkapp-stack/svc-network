# Mainnet GO gate checklist

Last verified: 2026-12-13
Baseline: PR #57 head `728ca18fc8513c23c14295fae7f3cf50bf744bfe` plus
PR #58 head `53bbe97da0edd77d65413a615dfa9686f8d1cd00`, against `main` at
`302a1d0e741277706c35633ef7961db37c446154`. The isolated integration
candidate `integration/mainnet-go-2026-12-12` also contains the resolved merge
of PR #43 and carries the same node tree as PR #58. The follow-up is PR #59
(`followup/initchain-binding`) at `ce6959649f0554bbda84922d27df8d1e004c02ea`;
its code tree is `282dac9` (`a7f77e5` -> `786e14c` -> `bbbac5c` -> `282dac9`).
PR #60 (`docs/mainnet-blocker-register-2026-12-13`) is stacked on that head and
adds the authoritative blocker register, action packages and a manifest-string
reconciliation; its code head `d810fcb` passed all five workflows and 19/19
check-runs. Docs-only follow-up commits are CI-verified in PR #60. The prior
heads `45eeb9c7758214fbefcfe2196d9599357526a712` and `ce69596` also passed 19/19.
The minimal protocol release candidate excludes the PR #43 Windows preview.
Verdict: **MAINNET NO-GO**

The single authoritative full blocker register, including founder,
repository-admin, physical, external and operations blockers, is
`docs/MAINNET-BLOCKER-REGISTER.md`. This checklist remains the detailed
software-only register for S01-S25.

This checklist separates evidence that exists from decisions and physical work
that does not. `DONE` means the software or evidence gate is closed, not that
mainnet may be activated. Mainnet activation still requires explicit founder
authorization after every blocking gate is satisfied. The founder decision
options are in `docs/MAINNET-GO-DECISION-PACKAGES.md`. The launch-minimum A/B
assessment is in `docs/MAINNET-LAUNCH-MINIMUM.md`.

## Canonical software-only gate register

This is the single canonical software-only register for the launch-minimum
Mainnet release. The detailed tables below are supporting evidence. If they
disagree with this section, this section wins.

Fixed denominator: **25 software-only launch-minimum gates**. Optional
post-launch features (PQ migration, Windows dashboard, governance activation,
public light-client distribution, legacy migration, advanced dashboards) are
excluded and classified `B` in `docs/MAINNET-LAUNCH-MINIMUM.md`.

| ID | Software-only gate | Status | Evidence |
|---|---|---|---|
| S01 | CI, build and dependency gate | VERIFIED | `main` `302a1d0` push runs `48949605148/48949605151/48949605154/48949605149/48949604992`; `6b65903` 14/14 check-runs success |
| S02 | Linux/Windows package reproducibility | VERIFIED | `docs/evidence/2026-12-11-mainnet-go-final/package-reproducibility.txt`; `6b65903` `Reproducible laptop package` success |
| S03 | Deterministic PoS and fuzz simulation | VERIFIED | `6b65903` simulation `48980639904`; integration `d0be53f` simulation `48980692476` |
| S04 | Local devnet and recovery | VERIFIED | `6b65903` devnet `48980638104`; integration `d0be53f` devnet `48980688168` |
| S05 | Launch bundle and founder failover | VERIFIED | integration `d0be53f` launch `48980690335`; `00a6ce1` launch `48978310746` |
| S06 | Release trust and signer code | VERIFIED | `6b65903` unit/race/fuzz and independent review; `REPORT-00a6ce1` P-2 |
| S07 | Mainnet founder trust duplicate-key rejection | VERIFIED | `REPORT-00a6ce1` P-1 fixed; `6b65903` mainnet tests |
| S08 | Light-client verification code | VERIFIED | `docs/evidence/2026-12-11-light-client-trust-level/`; `6b65903` light-client smoke check-run |
| S09 | Tokenomics invariants | VERIFIED | `6b65903` full suite; approved-design tests |
| S10 | Mainnet genesis verifier hardening (G-1 to G-4) | VERIFIED | `docs/evidence/2026-12-12-integration-hardening/`; `6b65903` |
| S11 | Devnet genesis validation (`genesis.Validate`) | VERIFIED | `53bbe97`; `REPORT-53bbe97`; `6b65903` |
| S12 | Governance ledger behind immutable approval gate | VERIFIED | `6b65903` governance/escrow tests; `REPORT-00a6ce1` H-1 |
| S13 | Checkpoint publisher duplicate-key policy | VERIFIED | `6b65903` checkpoint tests; `REPORT-00a6ce1` |
| S14 | Repository safety scan | VERIFIED | `6b65903` `Secret and safety scan` check-run; `repo-safety.txt` |
| S15 | Independent fresh-context software review | VERIFIED | `REPORT-00a6ce1`, `REPORT-53bbe97`, `REPORT-a7f77e5`; metadata and prompts |
| S16 | Review follow-up N-1/N-2 and N-3 `genesis.Validate` | VERIFIED | `53bbe97`; `REPORT-53bbe97` |
| S17 | `InitChain` direct-start binding (N-3 residual) | VERIFIED | `a7f77e5` plus `InitialHeight == 1` at `282dac9`; `REPORT-a7f77e5`, `REVIEW-786e14c`, `REVIEW-bbbac5c`, `REVIEW-282dac9` APPROVE; exact-head CI `45eeb9c` passed |
| S18 | Monitoring and operations software | VERIFIED | `scripts/ops/` tests; `6b65903` `Ops monitor tests and live smoke` check-run |
| S19 | Upgrade and rollback software | VERIFIED | migration/rollback tests in `6b65903` full suite |
| S20 | Production signer adapters (software) | VERIFIED | signer tests in `6b65903` full suite; physical hardware is a separate blocker |
| S21 | Mainnet runnable profile and start path | VERIFIED | `786e14c` + `282dac9`; gated `start`/`abci` require `--ack-mainnet` and a pinned manifest digest; exact-head CI `45eeb9c` devnet/simulation/launch/ops/Windows passed |
| S22 | Mainnet genesis builder | VERIFIED | `786e14c`; `mainnet build-genesis` requires the pinned digest, writes genesis plus SHA-256 sidecar; `verify-genesis` binds it; `TestMainnetBuildGenesisCommand`; exact-head CI `45eeb9c` passed |
| S23 | Fee and spam-resistance enforcement | VERIFIED | `786e14c`; mainnet fee policy enforced, treasury credit, claim fee withheld; `fee_test.go`; exact-head CI `45eeb9c` passed; final D6 values remain a founder decision |
| S24 | Consensus-parameter binding in manifest/genesis | VERIFIED | `786e14c`; effective consensus params bound into digest, genesis and start checks; `manifest_test.go`; exact-head CI `45eeb9c` passed |
| S25 | Exact-head CI/simulation for the stack tip | VERIFIED | PR #60 `d810fcb`: devnet `49067575297`, simulation `49067575236`, launch `49067575271`, ops `49067575260`, Windows `49068249638`; 19/19 check-runs success. Prior PR #59 `ce69596`: devnet `49003198668`, simulation `49003201226`, launch `49003204087`, ops `49003206602`, Windows `49003209097`; 19/19. Prior head `45eeb9c`: devnet `49001974157`, simulation `49001976307`, launch `49001978643`, ops `49001981015`, Windows `49001983196`; 19/19 |

Status count and arithmetic:

- VERIFIED: 25 (S01-S25)
- IMPLEMENTED but not verified: 0
- INCOMPLETE: 0
- Denominator: 25
- Verified software readiness = 25 / 25 = 1.0000 = **100.0%**
- Exact-head CI for the follow-up code = 1 / 1 (S25)

Blocked outside this software denominator, and therefore not counted as
software readiness:

- Founder: A4 chain identity/genesis/allocations/custody; A5 staking and
  validator/self-bond inputs; A14 governance-disabled launch decision; A15
  vesting-month rule; A16 activation authorization; A17 genesis/signing.
- Repository admin: A10 branch protection and required checks.
- Physical/external: A6 production signer hardware; A7 physical validators for
  the founder-approved active set (at least four; the six-host kit is a
  recommended drill target); A8 public testnet and network drills; A9
  independent third-party audit; A11 signed release and independent artifact
  verification; A12 production on-call/incident operations.

These are classified in detail in `docs/MAINNET-LAUNCH-MINIMUM.md`.


## Current disposition

| Category | Gates |
|---|---|
| Completed software/simulation | CI, build and dependency; Windows launch path; package reproducibility; deterministic PoS and fuzz; local devnet and recovery; launch bundle and failover; release trust and signer code; mainnet founder/release trust duplicate-key rejection; light-client verification code; tokenomics invariants; governance ledger behind approval; governance escrow transfer and allocation guards; mainnet genesis verifier hardening; devnet genesis validation; InitChain direct-start binding; independent security review; review follow-up N-1 to N-3; monitoring and operations software; upgrade and rollback software; production signer adapters (software); repository safety scan |
| In progress | None in the software denominator. S21-S25 are implemented, independently reviewed and exact-head CI verified at PR #60 `d810fcb` (stacked on PR #59 `ce69596`, with prior head `45eeb9c`). N-4 (vesting-month rule) needs a founder decision; N-6 (Windows preview release/build) is a release-process gate; N-5 is a historical evidence-traceability note. |
| Blocked by founder decision | D1-D13 launch inputs: network ID/genesis time/genesis hash (Mainnet chain ID `svc-mainnet-1` approved); allocation addresses and custody; staking parameters, validator identities, operator separation and self-bond funding; fee model; signer model; release trust keys/threshold; seeds/peers; governance-disabled launch decision; exact vesting-month rule; explicit activation authorization |
| Blocked by repository administration | `main` branch protection, required checks, linear history and bypass policy |
| Blocked by physical/external evidence | Physical validator hosts for the founder-approved active set (at least four; six-host kit is a drill target); HSM/TPM/KMS or remote signer with anti-rollback; public testnet operations and network drills; independent third-party audit; signed release and independent artifact verification; production monitoring/on-call and incident response |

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
| Devnet genesis validation | DONE | `node/internal/genesis/genesis.go`, `staking_genesis_test.go`; `a7f77e5` | Binds `app_state.genesis_time` to the genesis document, rejects trailing `app_state` data and rejects duplicate or missing genesis validators. The `InitChain` direct-start residual is closed at `a7f77e5`; see the next row and `docs/evidence/2026-12-12-initchain-binding/` |
| InitChain direct-start binding (N-3 residual) | DONE for the software candidate | `a7f77e5`, `282dac9`, `docs/evidence/2026-12-12-mainnet-s21-s25/REVIEW-282dac9.md` | `InitChain` binds `req.Time` to `app_state.genesis_time_unix`, binds `req.Validators` when staking is enabled and now rejects `InitialHeight != 1`; independent reviews APPROVE; local vet/full/race pass; exact-head CI remains S25 |
| Independent security review | DONE for the software candidate | `docs/evidence/2026-12-12-independent-review/`, `docs/evidence/2026-12-12-mainnet-s21-s25/` | Fresh-context reviews: `00a6ce1` requested changes for N-1/N-2; `53bbe97` approved the fixes; `a7f77e5` approved the N-3 InitChain binding; `786e14c` approved S21-S24 with Low follow-ups; `bbbac5c` approved the follow-ups; `282dac9` approved the final test/comment delta. This is an independent simulation review, not a third-party external audit; physical and custody gates remain open |
| Review follow-up N-1 to N-3 | DONE | `53bbe97`, `a7f77e5`, `docs/evidence/2026-12-12-independent-review-followup/`, `docs/evidence/2026-12-12-initchain-binding/` | Rejects module accounts as slash treasury destinations, rejects all trailing transaction bytes, hardens devnet genesis validation and closes the InitChain direct-start residual; N-4/N-5/N-6 remain open as documented |
| Governance ledger integration behind approval gate | DONE (activation blocked) | `node/internal/ledger/governance.go`, `governance_integration_test.go`, `node/internal/app/app.go`; `docs/evidence/2026-12-12-governance-approval-binding/`, `docs/evidence/2026-12-12-escrow-and-trust-hardening/` | Proposal, vote, escrow, bonded-stake snapshot, tally, timelock and text-proposal execution state; genesis, state load, migration and invariants reject `enabled=true` without an immutable approval that binds the exact parameters and treasury address; registry is not mutable at runtime; user transfers and claims to the escrow account are rejected; treasury and allocation addresses cannot equal escrow; mismatched parameters, treasury substitution and migration are regression-tested |
| Checkpoint publisher threshold | DONE behind explicit policy; values BLOCKED | `node/internal/checkpoint/trust.go`, `trust_test.go` | Publisher trust rejects duplicate public keys, so one key under two IDs cannot satisfy a threshold; threshold and keys remain D13 decisions |
| Repository safety scan | DONE | `Secret and safety scan` CI job; `scripts/check-repo-safety.sh` | Mainnet defaults remain fail-closed |

## Open software and protocol gates

| Gate | Status | Evidence / blocker | Next action |
|---|---|---|---|
| Governance activation (D10/D12) | BLOCKED; ledger path DONE behind approval gate | State, tx, escrow, snapshot, tally, timelock and execution path implemented and tested; the immutable approval registry is empty | Founder records D10/D12 values and authorization; a reviewed change records an approval that binds the decision ID to the exact parameter hash and treasury address |
| Weak-subjectivity and checkpoint policy | DONE behind explicit policy; values BLOCKED | `Policy.Validate` requires trusting period, trust level and checkpoint max age; optional publisher threshold and detached signatures; stale/wrong-publisher tests and live smoke pass | Founder approves period, freshness, publisher threshold and publisher custody |
| Exact vesting-month rule (N-4) | BLOCKED; fixed 30-day path enforced | `node/internal/vesting` computes fixed-30-day and calendar-month UTC with leap-year/month-end tests; no rule selected. The manifest now requires `ledger.MonthSeconds` exactly, matching the genesis verifier | Founder chooses the rule; then add a versioned field, migration and manifest/genesis binding if calendar-month UTC is selected |
| Post-quantum scheme | BLOCKED; evaluation and registry implemented | `docs/POST-QUANTUM-READINESS.md` has scheme sizes and a phased migration plan; `node/internal/pqc` is isolated and not imported by consensus | Founder chooses hybrid, PQ-only or defer from `docs/MAINNET-GO-DECISION-PACKAGES.md`; no consensus change before approval |
| Branch protection and release enforcement (N-6) | BLOCKED (admin permission) | `admin:false`, `maintain:false`; `GET /branches/main/protection` returns HTTP 403; ruleset list empty; raw evidence in `docs/evidence/2026-12-12-branch-protection/`. The Windows preview is a separate module outside the release package and required checks | Repository administrator applies the exact steps in that evidence directory or `docs/GITHUB-BRANCH-PROTECTION.md`; do not promote the Windows preview without required checks, signing and reproducibility |
| Independent security review | DONE for the software candidate; external audit not commissioned | `docs/evidence/2026-12-12-independent-review/`, `docs/evidence/2026-12-12-mainnet-s21-s25/`; fresh-context reviews at `00a6ce1`, `53bbe97`, `a7f77e5`, `786e14c`, `bbbac5c` and `282dac9` | The `00a6ce1` review requested changes for N-1/N-2; `53bbe97` approved the fixes; `a7f77e5` approved the N-3 InitChain binding; `786e14c` approved S21-S24 with Low follow-ups; `bbbac5c` approved the follow-ups; `282dac9` approved the final test/comment-only delta. This is an independent simulation review, not a signed third-party audit |
| Mainnet launch-minimum software gates (S21-S24) | VERIFIED | `docs/MAINNET-LAUNCH-MINIMUM.md`; `786e14c`, `bbbac5c`, `282dac9`; `docs/evidence/2026-12-12-mainnet-s21-s25/` | Gated start path, deterministic genesis builder, fee enforcement and consensus-parameter binding are implemented, independently reviewed and exact-head CI verified at PR #59 `ce69596` (and prior head `45eeb9c`). Founder values A4/A5 remain required for end-to-end network verification |
| Exact-head CI for the follow-up (S25) | VERIFIED | `ce69596` and `45eeb9c`; PR #59; `docs/evidence/2026-12-12-mainnet-s21-s25/` | Current head: devnet `49003198668`, simulation `49003201226`, launch `49003204087`, ops `49003206602`, Windows `49003209097`; 19/19. Prior head: devnet `49001974157`, simulation `49001976307`, launch `49001978643`, ops `49001981015`, Windows `49001983196`; 19/19 |

## Exact-head CI and simulation records

Authoritative workflow-run records checked through the GitHub Actions API on
2026-12-12.

| Head | Runs | Result |
|---|---|---|
| `main` `302a1d0` | devnet `48949605148`, simulation `48949605151`, launch `48949605154`, build-windows `48949605149`, ops `48949604992` | all success |
| PR #55 `652a1b6` | devnet `48956871384` | success |
| PR #56 `0fcae0c` | devnet `48964207561` | success |
| PR #57 `728ca18` | devnet `48975794041`, simulation `48975796633`, launch `48975799117`, ops `48975801876`, Windows build `48975804481` | all success |
| PR #58 `6b65903` | 14/14 check-runs; devnet `48980638104`, simulation `48980639904` | all success |
| PR #58 code `53bbe97` | devnet `48979868687`; simulation `48979870684` | devnet success; simulation cancelled by the newer dispatch |
| Integration `d0be53f` | devnet `48980688168`, launch `48980690335`, simulation `48980692476`, windows-gui `48981482092` | all success; includes PR #43 |
| `00a6ce1` | windows-gui `48977613532`, devnet `48978308500`, launch `48978310746` | all success |
| PR #43 `c0265f4` | windows-gui `48796428014`, devnet `48796428080` | all success; separate preview |
| Follow-up `ce69596` (PR #59 current head) | devnet `49003198668`, simulation `49003201226`, launch `49003204087`, ops `49003206602`, Windows `49003209097` | 19/19 check-runs success; docs-only after `45eeb9c`; code tree identical to `282dac9` |
| Follow-up `45eeb9c` (PR #59 prior head) | devnet `49001974157`, simulation `49001976307`, launch `49001978643`, ops `49001981015`, Windows `49001983196` | 19/19 check-runs success; code tree identical to `282dac9` |
| Follow-up code `282dac9` | covered by `45eeb9c` and `ce69596` | no code change after `282dac9`; local vet/full/race and independent reviews APPROVE |
| N-3 follow-up `a7f77e5` | none | historical local head; superseded by `786e14c` -> `bbbac5c` -> `282dac9` |

The integration branch `d0be53f` contains the PR #43 Windows preview merge and
is not the minimal protocol release candidate. The minimal candidate is the
PR #58 node tree at `6b65903` plus PR #59 (`followup/initchain-binding`),
whose code tree is `282dac9` and whose current exact head is `ce69596`
(docs-only after `45eeb9c`). PR #43 remains a separate Windows preview.

## Recheck (2026-12-14, readiness head `a973381`)

Nothing in the 25-gate software denominator changed state. The recheck confirms
the earlier evidence still holds at the readiness head and records two items
that were open in prose but are now settled or newly constrained:

| Item | Result at `a973381` |
|---|---|
| Exact-head CI | `devnet.yml` `workflow_dispatch` run [`49400308259`](https://github.com/twiptalkapp-stack/svc-network/actions/runs/49400308259) — 20/20 jobs success, including the slow-tier matrix, the strict adversarial set and the combined readiness verdict |
| Combined verdict | `mainnet_ready: false`; matrix 4 passed, adversarial 15 passed / 0 failed, `repo_failures: []`; the only blockers are `ADV-003`, `ADV-004`, `ADV-005`, all `REAL-WORLD` |
| Windows matrix in the verdict | Settled: `windows_package` is populated (`S14-package-lifecycle-windows` passed) and `--require-windows` is enforced in both verdict jobs |
| Linux package reproducibility | Verified: `svc-devnet-0.1.0-linux-x64.tar.gz` is byte-identical across two runs at the same commit (`41f48574…a168c`) |
| Windows package reproducibility | **Regression found**: the two runs produced different zips because MSVC stamped `svc-validator.exe` with the link time and a PDB GUID, and `Compress-Archive` recorded real mtimes. PR #116 links with `/Brepro`, pins zip entry timestamps and adds fail-closed rebuild comparisons |
| Mainnet start guard | Strengthened at `6049ab6` (PR #115): `start` and `start --check-only` now refuse a `config.toml` commit timeout below the 1s mainnet floor, not only `init` |

The `Linux/Windows package reproducibility` row above stays `DONE` for the
laptop package and for the Linux devnet package; the Windows devnet package is
tracked by PR #116 until a green double-build exists.

## Recheck (2026-12-15, readiness head `10df334`)

The head is `10df3346803d081c873ea1881fe5529336c987f2`, after #135
(`d8cb4e43`, the D12 tamper test) and #136 (`10df3346`, the PR-time verdict tier
requirement). Every job of dispatch run `49477796912` passed, including the strict
slow matrix, the strict adversarial exercise and the combined verdict, which still
reports `mainnet_ready: false` with the same three `REAL-WORLD` blockers
(`docs/evidence/2026-12-15-strict-ci-at-10df334/`). The 25-gate software
denominator is unchanged.

## Recheck (2026-12-15, readiness head `73a9045`)

Nothing in the 25-gate software denominator changed state. The recheck records
what the readiness branch has merged since `a973381` and what the strict tiers
report at the current head.

| Item | Result at `73a9045` |
|---|---|
| Exact-head CI for the merged increments | #133 `c926c32` -> `3486b36` and #134 `bf9ae9e` -> `73a9045`, each merged with its expected head SHA after 19 non-skipped checks passed. #134: devnet `49462272742`, simulation `49462272760`, launch `49462272686`, ops `49462272740`. #133: devnet `49461451836`, simulation `49461451850`, launch `49461451835`, ops `49461451840`. |
| Strict slow-tier matrix | Run locally at `73a9045` (the CI job is `workflow_dispatch` only): 3/3 passed — S11 multi-node consensus and failure injection, S12 launch and founder failover, S13 Linux package lifecycle. `docs/evidence/2026-12-15-d12-and-strict-tiers/` |
| Strict adversarial, all tiers | Run locally at `73a9045`: 15 passed, 0 failed, 3 launch blockers `ADV-003` (low), `ADV-004` (medium), `ADV-005` (high), all `REAL-WORLD`; `mainnet_ready: false` in `findings.json`. |
| D12 participation schedule | Implementation matches the approved policy model and nothing more: the allocation is `KindLocked` with no tranches, interval or start time; entry 1.65 rejects every transaction type from the participation address; the new `TestLoadStateRejectsParticipationReclassification` refuses a tampered state that reclassifies it as vesting, gives it tranches, or swaps its total with the treasury. No numeric schedule, activation height, pause authority or release path exists. |
| Query answers | Every ABCI query answer carries `chain_id` and `network_id` (entry 1.71), so a result cannot be read as another chain. |
| Verdict | **MAINNET NO-GO**. The software denominator is unchanged and the blockers are the same three `REAL-WORLD` adversarial items plus every founder and physical gate below. |

Remaining non-software inputs, exactly:

1. `FOUNDER-AUTH` F1: technical/security validation of the 2-of-3 treasury
   arrangement; four production allocation public keys/addresses; named
   custodians; the D7/D8 decisions.
2. `FOUNDER-AUTH` F2: numeric D2-D5 staking parameters; initial validator count
   and self-bond budget; validator identities and operator separation; the
   authorization that would allow A2 to be implemented at all.
3. `FOUNDER-AUTH` F3/D12: governance decision ID and authority; treasury and
   participation spending policy; the numeric D12 schedule (start, epoch length,
   amounts or curve, cumulative cap), activation height, pause authority and
   custodian identities. Zero release stays the default until that approval.
4. `FOUNDER-AUTH` F5: release trust set, signer identities, threshold and the
   signed activation statement.
5. `FOUNDER-AUTH` F6: the explicit Mainnet GO, the frozen manifest digest, the
   production genesis and the signed release.
6. `FOUNDER-AUTH` N-4: the exact vesting-month rule (fixed 30-day or calendar
   month UTC).
7. `REAL-WORLD` O1: real independent validators and operators, a public testnet
   and drills, approved testnet identity, and authorized infrastructure.
8. `REAL-WORLD` E2: an external security audit and an independent verifier of the
   signed release artifacts.
9. `REAL-WORLD` custody/legal: HSM/TPM/KMS or remote signer with anti-rollback,
   custody and legal evidence.
10. Repository administration: `main` branch protection, required checks,
    linear history and bypass policy (the token has `admin:false`).

None of these is a repository change. No simulation closes any of them, and no
simulation result above should be read as one.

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

Fresh-context review conversations covered the `00a6ce1`/`53bbe97` stack.
The first reviewed the integrated candidate at `00a6ce1` and returned REQUEST
CHANGES for N-1 (governance escrow accepted as a slash destination) and N-2
(trailing transaction bytes). The delta review at PR #58 head `53bbe97`
returned APPROVE for the N-1, N-2 and `genesis.Validate` N-3 fixes, with no
regressions. A third review at `a7f77e5` approved the `InitChain` direct-start
binding. For S21-S25, `786e14c` was approved with Low follow-ups, `bbbac5c`
approved those follow-ups, and `282dac9` approved the final test/comment-only
delta. Those reviews did not review later docs-only commits; the node tree is
the same on the integration branch.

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

N-1/N-2 and both parts of N-3 are fixed. The `genesis.Validate` part was
approved at `53bbe97`; the `InitChain` direct-start residual is fixed at
`a7f77e5` and strengthened with the `InitialHeight == 1` gate at `282dac9`.
N-4 is a founder decision: the manifest now requires the fixed 30-day cadence,
matching the genesis verifier. N-5 is a historical evidence-traceability note;
this section and the traceability file record the exact heads. N-6 is a
release-process gate: the Windows preview is a separate module, unsigned and
outside required checks. None of these findings authorizes mainnet.

### 2026-12-12 InitChain direct-start binding (N-3 residual)

Evidence: `docs/evidence/2026-12-12-initchain-binding/` and
`docs/evidence/2026-12-12-mainnet-s21-s25/`.
Code commit: `a7f77e55549b339a2cbc75ebf1c1ae06249a0be1`, parent `6b65903`;
strengthened by `282dac943f4387828863bb52e0b0a9343e7c9f8e`. The branch is
published as PR #59; `a7f77e5` itself had no separate CI run.

`App.InitChain` now rejects a `req.Time` whose Unix seconds differ from
`app_state.genesis_time_unix`. When staking is enabled, it requires the
consensus `req.Validators` to match the staking genesis exactly: address,
power, cardinality, no duplicates, no missing or extra entries, ed25519 keys
only. `ledger.GenesisConsensusPowers` is shared by `genesis.Validate` and
`InitChain`, so the two paths cannot drift.

A fresh-context reviewer reviewed exactly `git diff 6b65903 a7f77e5` and
returned APPROVE. Reviewer conversation `6a53fcdd-4976-428e-8b70-fcad559695c2`;
report `REPORT-a7f77e5.md`; prompt `PROMPT-REVIEW-a7f77e5.md`.

`282dac9` adds the state-machine `InitialHeight == 1` gate and closes the
independent-review follow-ups for S21-S25. Three fresh-context reviews cover the
local follow-up chain: `786e14c` APPROVE, `bbbac5c` APPROVE, `282dac9` APPROVE.
Reports are in `docs/evidence/2026-12-12-mainnet-s21-s25/`.

| Check | Command | Result |
|---|---|---|
| Go vet | `cd node && go vet ./...` | PASS |
| Focused InitChain tests | `cd node && go test ./internal/app -run 'TestInitChain|TestValidateInitChain' -count=1 -v` | PASS, 8/8 |
| Affected packages | `cd node && go test ./internal/app ./internal/genesis ./internal/ledger -count=1` | PASS |
| Full Go suite | `cd node && go test ./... -count=1` | PASS |
| Race on affected packages | `cd node && go test ./internal/app ./internal/genesis ./internal/ledger -race -count=1` | PASS |
| Repository safety | `bash scripts/check-repo-safety.sh` | PASS |
| Evidence checksums | `python3 scripts/check-evidence.py` | PASS, 0 failed |

Exact-head CI for the prior follow-up head `45eeb9c` and the current docs-only
head `ce69596` is complete: all five workflows and 19/19 check-runs succeeded
for both. This closes S25. The code tree is identical to `282dac9`; the only
commits after it are docs/evidence-only.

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
