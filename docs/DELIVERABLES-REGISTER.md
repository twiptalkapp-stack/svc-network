# SVC Deliverables Register and Readiness Baseline

Date: 2026-12-12
Status: canonical register for the SVC Maintenance & Readiness Program.
Scope: private/disposable testnet engineering. No public testnet, mainnet,
token, production deployment or Siviio UI work is authorized or included.

This register supersedes conflicting status claims in older documents. Where an
older document says "not started" for wallet, governance, checkpoint or key
custody, this register is the current evidence-based record.

## 1. Repository and PR reconciliation

| Item | State | Evidence |
|---|---|---|
| `main` | `302a1d0` | latest verified code baseline (PR #54 merge). This register update records baseline 17. |
| PR #36 evidence directory hardening | merged | `717831c`; rejects symlinked evidence directories; evidence `docs/evidence/2026-12-09-evidence-dir-hardening/` |
| PR #37 D13 naming disambiguation | merged | `ebdb0d4`; distinguishes decision-register D13 from readiness D13 |
| PR #3 core ledger/devnet | merged | `ffdb4d9` "Add verified local SVC devnet, multi-node harness and readiness audit (#3)" |
| PR #4 build artifact removal | merged | `ac85adb` |
| PR #5 parameter-gated PoS | merged | `8855084`; CI `48247472662` (devnet) and `48247472759` (Windows build) success |
| PR #6 wallet/checkpoint/governance/custody/packages | merged | `50c1f80`; CI run `48253537844` all checks pass |
| PR #7 post-merge deploy evidence | merged | `032fd47`; install/smoke evidence `docs/evidence/2026-12-09-deploy-50c1f80/`; baseline 2 record |
| PR #8 register reconciliation | merged | `1b0897d`; corrected the stale pre-merge `main` pointer; docs-only |
| PR #9 SSH orchestration harness | merged | `632849e`; `scripts/multihost/`; H1-H12 over real SSH on one host; orchestration-only, not multi-host |
| PR #1 Windows supervisor | closed | head `6902830`; supervisor only, not a consensus node; superseded by the laptop package |
| PR #2 whitepaper | closed | head `4e5630e`; docs-only; stale claims that no node existed |
| Operational monitor + runbook | merged | `1094fa0` (PR #10); `scripts/ops/`, `docs/INCIDENT-RUNBOOK.md`; live single-node smoke; multi-node alerting exercised on one host (PR #18); no multi-host incident |
| Local soak harness | merged | `fccea49` (PR #11); `scripts/soak/`, `docs/SOAK.md`; two 30-minute runs and one 60-minute run; single-host only |
| Dependency audit + Go 1.26.12 | merged | `15e5de0` (PR #12); `security-audit` CI job; govulncheck 0 called vulnerabilities; evidence `docs/evidence/2026-12-09-dependency-audit/` |
| Light-client header verification | merged | `a84939b` (PR #13); `node/internal/lightclient`, `svc-node light verify`; 11 live checks after PR #34; local-only; no default trust policy |
| Validator signer evaluation | merged | `ea071d0` (PR #14); CometBFT v0.38.27 signer/remote-signer/at-rest options evaluated; status reports structured fields; no HSM claim; evidence `docs/evidence/2026-12-09-key-custody/` |
| Governance ledger design | merged | `99cdae2` (PR #15); `docs/GOVERNANCE-LEDGER-INTEGRATION.md`; disabled-by-default status helper; no tx, escrow, ledger state or parameter values |
| Preflight-only harness gate | merged | `e73bc2f` (PR #16); `--preflight-only` runs H1 and exits without keys or uploads; orchestration test asserts no home is created; evidence `docs/evidence/2026-12-09-multihost-preflight/` |
| Encrypted validator key vault | merged | `eaeeb89` (PR #17); `node/internal/keys/vault.go`, `validator-key encrypt/decrypt`, start guard, tests and evidence `docs/evidence/2026-12-09-validator-key-vault/`; opt-in, no HSM/remote signer |
| 30-minute local soak and multi-node alerts | merged | `d7f0ae3` (PR #18); 30 min, 174 samples, max height 2142, 9 restarts, 5 partitions, one app hash; alert exercise A1-A6; single-host |
| Package verification and reproducible builds | merged | `a7eec19` (PR #19); `scripts/verify-package.sh` tests; two independent builds; evidence `docs/evidence/2026-12-09-package-eaeeb89/` |
| Vault-aware doctor and backup secret exclusion | merged | `188f7f0` (PR #20); `doctor` checks the vault; backup excludes keys/vault unless `--include-secrets`; test |
| Offline multi-host inventory validation | merged | `0c26efa` (PR #21); `scripts/multihost/test_inventory.py` 8 tests; rejects public chain IDs, duplicate SSH targets and secret fields; no SSH |
| Laptop package CI | merged | `33dd56b` (PR #23); builds and verifies Linux and Windows packages in CI; uploads artifacts |
| Shared SSH target fix | merged | `de5d9ba` (PR #24); duplicate SSH rejected by default; `--allow-shared-ssh-target` only for the one-host smoke; test |
| Live monitor sampling fix | merged | `3d69b6e` (PR #26); 3 cycles at 2 s; avoids a false progress alert |
| Windows runtime smoke, custody and incident drills | merged | `f07f44c` (PR #22); `scripts/laptop/test-windows-smoke.ps1`; `scripts/ops/test-key-custody-drill.sh`; `scripts/ops/test-incident-drill.sh`; Windows CI, custody and incident CI pass; evidence dirs below |
| Evidence checksum CI | merged | `8647fca` (PR #28); `scripts/check-evidence.py`; safety job verifies local SHA-256 manifests; absolute artifact paths reported as external |
| Safe backup restore | merged | `c458eb1` (PR #29); rejects absolute paths, parent traversal, symlinks, hardlinks, devices and FIFOs before extraction; malicious-archive tests |
| Governance cast bound | merged | `b5503ca` (PR #30); `TallyVotes` and `Evaluate` reject cast power above eligible total; boundary and race tests |
| Restore permission tightening | merged | `47ca1e5` (PR #32); `bootstrap.sh restore` sets 0700 directories and 0600 key/state files; backup-vault test asserts modes |
| Reproducible package CI | merged | `6901b82` (PR #33); `scripts/test-reproducible-package.sh`; `package-reproducibility` CI job; linux/amd64 package byte-identical across two builds |
| Light-client negative guards | merged | `1cdd044` (PR #34); live smoke adds max-header and target-height rejection checks; 11 checks |
| Strict multi-host gate | merged | `c9143de` (PR #35); `--require-distinct-machines`; one-host rehearsal asserts rejection before key creation |
| 60-minute local soak | recorded | 352 samples, max height 4338, 11 restarts, 5 partitions, one app hash; evidence `docs/evidence/2026-12-09-soak-60min/`; single-host |
| PR #38 multi-host hardening + 120-minute soak | open draft | head `ca9b8af`; 4 commits, 8 files, +1308/-21; all required CI checks green; not merged because draft; 120-minute single-host soak evidence |
| PR #39 Windows package ABI + CRLF checksum | open draft | head `5ea925f`; `.github/workflows/devnet.yml`; removes duplicate backup secret-exclusion test and verifies PE headers/CRLF manifests; all 14 required CI checks green; not merged because draft |
| PR #43 Windows validator dashboard/service preview | open draft | head `c0265f4`; 79 files, +9542/-32; Windows GUI/service preview plus 6/8-validator scale and soak evidence; 21 CI checks green; separate from this programme; not merged |
| PR #44 PoS safety and validator ceiling | merged | removes the fixed 100-validator genesis limit, adds total voting-power and committed-invariant checks, large-N tests; evidence `docs/evidence/2026-12-11-pos-safety-large-n/` |
| PR #45 deterministic simulation and fuzz | merged | 20-seed/150-block PoS simulation, large-N coverage, fuzz targets for tx/state/genesis/manifest/checkpoint/staking/light policy; `simulation` CI job; evidence `docs/evidence/2026-12-11-pos-simulation-fuzz/` |
| PR #46 signer signature verification | merged | verifies every signer signature against sign bytes and public key before persistence/release, verifies stored signatures, rejects symlinked key paths, zeroes file signer; evidence `docs/evidence/2026-12-11-signer-custody-hardening/` |
| PR #47 mainnet vesting cadence | merged | rejects vesting intervals outside 28-31 days; exact production month rule remains a founder decision; evidence `docs/evidence/2026-12-11-mainnet-vesting-cadence/` |
| PR #48 explicit light-client trust level | merged | requires caller-supplied trust numerator/denominator, rejects weaker than 1/3, records `trust_level`; evidence `docs/evidence/2026-12-11-light-client-trust-level/` |
| PR #49 internal adversarial and post-quantum review | merged | NO-GO verdict, 16 findings, verified properties, governance/upgrade/identity/replay boundaries, PQ options; docs/evidence only; evidence `docs/evidence/2026-12-11-internal-review/` |
| PR #50 physical kits and branch-protection record | merged | Windows 10/11 kit, six-independent-operator kit, attestation template, read-only PowerShell collector, operations matrix; records branch protection inactive (403, empty rulesets); evidence `docs/evidence/2026-12-11-branch-protection/` |
| PR #51 local-first launch bundle | merged | `svc-launcher` bundle verification, mainnet genesis-to-manifest binding, Windows/Linux bootstrap wrappers, founder-failover simulation and packages; evidence `docs/evidence/2026-12-11-launch-simulation/` and `docs/evidence/2026-12-11-launch-packages/`; not physical multi-host validation |
| PR #52 launcher and genesis binding record | merged | `de9ca75` "Record merged launcher and mainnet genesis binding"; docs/evidence only |
| PR #53 final mainnet GO evidence pass | merged | `758339b`; 16/16 CI checks, post-merge devnet `48944768468`, simulation `48944768426`; evidence `docs/evidence/2026-12-11-mainnet-go-final/` |
| PR #54 governance gate and GO gates | merged | `302a1d0`; governance approval gate, checkpoint freshness/publisher policy, explicit light-client trust flags, vesting comparison and isolated PQ registry; evidence `docs/evidence/2026-12-12-light-client/` and `docs/evidence/2026-12-12-branch-protection/` |
| Current software-gate pass | pending PR | governance voting-window and invariant fixes, publisher-policy CLI guard, PQ references, full tests/race/simulation and live light-client smoke; evidence `docs/evidence/2026-12-12-verification/`; not merged, baseline remains 17 |
| Mainnet GO engineering pass | merged in PR #53 | `99f7253` fixed launch bundle path containment (F-17), backup `0600` (F-18), stderr-only harness logs (F-19) and scale-safe C13 (F-20). Final pass `6aab5af` adds founder release trust (F-21/F-24), HTTPS remote and command-backed HSM/TPM/KMS adapters, external-watermark rollback checks (F-05/F-06/F-07), crash-safe unsigned reservations (F-22), 1,000-validator simulation (F-23) and fresh evidence `docs/evidence/2026-12-11-mainnet-go-final/`. Go vet/unit/race, Rust, 3.1M fuzz executions, 8-validator netns devnet (16/16), 5-minute soak, launch simulation (8/8), dependency and safety checks pass. Decision remains MAINNET NO-GO. |
| Physical Windows laptop run | founder-reported | 2026-12-09; package SHA-256 `c116e368...a6d61e0b` matched; `svc-node 0.1.0` and CometBFT `0.38.26`; node `svc-local-laptops-1`; genesis valid, blocks produced, supply/allocation match design; evidence `docs/evidence/2026-12-09-windows-physical-laptop/` |
| Query/allocation regression tests | recorded | 2026-12-10; CLI and app query paths, transfer/claim validation, three-instance consistency, approved-design and persisted-state tamper tests; evidence `docs/evidence/2026-12-10-query-allocation-regression/` |
| govulncheck GO-2026-7052 remediation | this change | `golang.org/x/net` v0.60.0 -> v0.65.0 with `x/crypto`, `x/sys`, `x/term`, `x/text`; `govulncheck` 0 called vulnerabilities; evidence `docs/evidence/2026-12-11-dependency-audit/` |
| `main` branch protection | blocked | `docs/GITHUB-BRANCH-PROTECTION.md` records exact ruleset/classic settings; not enabled because the automation token is a GitHub App installation token without `administration: write` (403) |

Naming note: the decision register uses **D13** for the light-client trust
model. The readiness dimensions below use **D13** for CI, build reproducibility
and dependency/security audit. D4's blocker refers to the decision-register D13,
not to the readiness D13 row.

Reconciliation note: this register was last canonical at baseline 13
(`c9143de`, PR #35). PRs #36, #37, #42 and #44-#54 are merged; `main` is now
`302a1d0` (PR #54). PR #38 (multi-host hardening and 120-minute local soak),
PR #39 (Windows package ABI and CRLF checksum) and PR #43 (Windows
dashboard/service preview) remain open drafts and are not counted as merged
evidence. The mainnet GO engineering passes at `99f7253` and `6aab5af` add F-17 to F-24,
re-runs the full evidence suite and keeps the verdict at MAINNET NO-GO.
The founder completed a physical Windows 10/11 laptop run and a new
query/allocation regression suite was added. PR #54 adds the governance
approval gate, checkpoint freshness/publisher policy and the vesting comparison.
This update resets the weighted baseline to baseline 17. No public activation,
parameter value or production deployment is included.

Overlap decisions:

- Do **not** rebuild PR #3 ledger, genesis, devnet harness or PR #5 staking.
  They are merged and covered by existing tests/evidence.
- Do **not** merge PR #1 as the consensus-node deliverable. It supervises an
  external node. The laptop package in this branch contains `svc-node` and
  `cometbft` themselves.
- PR #2 is closed; do not revive its stale "no consensus node" claims.
- Windows packaging overlaps PR #1's CI pattern; reuse the idea, not the branch.

## 2. Baseline deliverables and weighted progress

Weights are fixed once here and sum to 100. Implementation progress measures
code/config/docs present. Verification progress measures evidence from tests,
CI, artifacts, live runs and independent review. A merged feature is not counted
as verified just because CI built it.

| ID | Deliverable | Weight | Status | Impl % | Verify % | Evidence | Owner | Blocker |
|---|---|---:|---|---:|---:|---|---|---|
| D1 | Core ledger, ABCI node, CometBFT consensus, local devnet harness | 15 | COMPLETE (local scope) | 100 | 95 | PR #3 `ffdb4d9`; `node/internal/ledger`, `internal/app`, `internal/genesis`; 15/15 devnet criteria in `docs/evidence/devnet-evidence-20261209.json` (netns) and `...pos-m1.json` (loopback) | OpenHands | Public network not authorized |
| D2 | Installable consensus-node packages, Linux + Windows | 8 | IMPLEMENTED-VERIFIED (physical Windows install/run; ACL/firewall/reboot open) | 95 | 90 | `scripts/package-laptop.sh`; Linux/Windows packages; 18/18 manifest entries; Linux install smoke; `scripts/laptop/test-windows-smoke.ps1` builds `svc-node.exe`, `svc-wallet.exe`, `cometbft.exe`, creates a wallet, init/genesis, reaches height 2, vault and start guard; Windows CI job passes; package CI #23 builds and verifies both packages; founder installed the Windows x64 package on a physical Windows 10/11 laptop, checksum matched `c116e368...a6d61e0b`, node `svc-local-laptops-1` produced blocks and queries matched the design (`docs/evidence/2026-12-09-windows-physical-laptop/`); Windows ACL, firewall and reboot/service recovery still untested | OpenHands + founder physical | Windows ACL/firewall/reboot; independent operator |
| D3 | Wallet address/key lifecycle | 7 | COMPLETE (address/key lifecycle) | 95 | 85 | `node/internal/wallet`, `node/cmd/svc-wallet`, `docs/WALLET.md`, `docs/MAINNET-ALLOCATION-CUSTODY.md`; encrypted scrypt/AES-GCM keystore; create/inspect/status/address/derive/validate-address/allocation-preflight/import/backup/restore/verify; public-key-only four-allocation preflight; unit + race + CLI E2E | OpenHands | UI/send-receive integration is separate; no public network; production allocation addresses and custody are D8 |
| D4 | Trusted private-testnet checkpoint and light-client bootstrap | 7 | IMPLEMENTED (private/local; policy values open) | 90 | 85 | `node/internal/checkpoint`, `node/cmd/svc-node/checkpoint_cmd.go`, `docs/CHECKPOINTS.md`; `node/internal/lightclient`, `node/cmd/svc-node/light_cmd.go`, `docs/LIGHT-CLIENT.md`; adjacent, non-adjacent and full-chain verification with required caller-supplied trusting period, trust level and checkpoint maximum age; optional publisher threshold with detached Ed25519 signatures; 13 live checks incl. stale checkpoint, max-header cap, target-height rejection, tamper, wrong pin, expiry, weak trust and mainnet/public-testnet refusal (`docs/evidence/2026-12-12-light-client/`); no approved policy values or publisher keys | OpenHands | D13 trust/weak-subjectivity values; publisher custody and checkpoint distribution |
| D5 | True separate-host networking and multi-host validation | 12 | IN PROGRESS (offline validation + one-host SSH + strict gate; physical multi-host open) | 65 | 35 | `scripts/multihost/svc_multihost.py` (SSH preflight, `--preflight-only` no-key gate, `--require-distinct-machines` guard, key isolation, identity/genesis exchange, hash-verified distribution, health, restart/rejoin); `scripts/multihost/test_inventory.py` 8 tests including default duplicate-SSH rejection and the test-only `--allow-shared-ssh-target` case; `scripts/multihost/test-localhost-orchestration.sh` asserts the preflight gate and strict rejection then passes H1-H12 over real SSH on one host; `docs/MULTI-HOST-HARNESS.md`; evidence dirs are orchestration-only. `scripts/laptop/run-vm-testnet.py` still proves 4 VMs on one host. No physical multi-host run | OpenHands + founder-assisted physical hosts | Physical laptops/hosts/network access; firewall/NAT/time sync; founder rehearsal |
| D6 | Governance implementation | 6 | IMPLEMENTED-UNVERIFIED (ledger path behind empty approval gate) | 85 | 80 | `node/internal/governance`, `node/internal/ledger/governance.go`, `node/cmd/svc-node/governance_cmd.go`, `config/governance.template.json`, `docs/GOVERNANCE.md`, `docs/GOVERNANCE-LEDGER-INTEGRATION.md`; disabled-by-default params, tally, lifecycle, proposal/vote tx, deposit escrow, bonded-stake snapshot, timelock and text-proposal execution; genesis, state load, migration and invariants reject `governance.enabled=true` unless an immutable approval binds the decision ID to a canonical hash of the exact parameters and treasury address; approval registry empty; no parameter changes or treasury spending; no parameter values | OpenHands | D10/D12 values and authorization; parameter-change executor and treasury authority; founder approval |
| D7 | PoS module (staking/delegation/slashing) | 7 | COMPLETE (disabled by default) | 100 | 95 | PR #5 `8855084`; `node/internal/ledger/staking.go`; 28 tests; CI `48246742285`; activation gated | OpenHands | D2-D5 activation values |
| D8 | PoS D2-D5 decisions and activation | 5 | BLOCKED | 0 | 0 | `docs/DECISION-REGISTER.md`; no values chosen; staking disabled | Founder | D2 minimum bond/delegation/active set/commission/epoch; D3 slashing/jail; D4 unbonding; D5 reward source |
| D9 | Validator key custody and security | 6 | IMPLEMENTED-UNVERIFIED (encrypted-at-rest option; restore modes; no HSM/remote signer) | 80 | 75 | `docs/VALIDATOR-KEY-CUSTODY.md`, `docs/KEY-MANAGEMENT.md`; 0600/0700, no-overwrite, `validator-key status`, vault-aware `doctor`; wallet encrypted; backup excludes keys and the vault unless `--include-secrets`; restore rejects unsafe archive members before extraction and forces 0700 directories and 0600 key/state files; CometBFT signer options evaluated against v0.38.27 source; opt-in scrypt/AES-256-GCM validator key vault with `validator-key encrypt/decrypt`, start guard against silent key regeneration, encrypted-vault status and tests; evidence `docs/evidence/2026-12-09-validator-key-vault/`; end-to-end custody drill in `docs/evidence/2026-12-09-custody-drill/`; plaintext key still exists while running; no HSM or remote signer tested | OpenHands | D9 signer model; tested remote signer/HSM; independent review |
| D10 | Monitoring, operations and recovery | 7 | IN PROGRESS | 60 | 65 | `scripts/ops/svc-monitor.py` (reachability, network, catching_up, peers, height, progress, spread; JSON + Prometheus textfile + alert command); `scripts/ops/test_svc_monitor.py` 8 tests; live single-node smoke; `scripts/ops/exercise_multinode_alerts.py` A1-A6 alert/recovery exercise (PR #18); `scripts/ops/test-incident-drill.sh` four-validator stop/alert/rejoin drill (PR #22); monitor sampling fix (PR #26); `bootstrap.sh stop --force` for disposable drills; `docs/INCIDENT-RUNBOOK.md`; `svc-node doctor`, logs, backup/restore. Multi-node alerting exercised on one host; no multi-host incident | OpenHands | Multi-host incident exercise; independent operator |
| D11 | Independent audit preparation | 4 | NOT STARTED (external) | 30 | 0 | Threat model, security review, test inventory exist; no audit package, scope, auditor or report | Founder + OpenHands | Budget/auditor selection; audit scope |
| D12 | Sustained testnet soak | 6 | IN PROGRESS (two 30-min and one 60-min run) | 60 | 55 | `scripts/soak/run_soak.py`; PR #18: 30 min, 174 samples, max height 2142, 9 restarts, 5 partitions, one app hash, evidence `docs/evidence/2026-12-09-soak-30min/`; second independent 30-min run: 177 samples, max height 2177, 5 restarts, 2 partitions, evidence `docs/evidence/2026-12-09-soak-30min-second/`; 60-min run: 352 samples, max height 4338, 11 restarts, 5 partitions, one app hash, evidence `docs/evidence/2026-12-09-soak-60min/`; PR #38 (open draft) records a 120-minute run but is not counted until merged; no multi-hour/72h merged run and no multi-host soak | OpenHands | Multi-hour local run; multi-host soak needs hosts |
| D13 | CI, build reproducibility, dependency/security audit | 5 | IMPLEMENTED (govulncheck clean, reproducible package check; external audit open) | 95 | 95 | CI runs `48247472662`, `48247472759`, `48246742285`, `48253537844` success; `go vet`, `go test`, `go test -race`; Linux/Windows package jobs; PR #19 verifier tests and two independent builds; PR #23 laptop package CI builds and verifies both packages and uploads artifacts; PR #28 verifies committed evidence checksums; PR #33 adds a `package-reproducibility` job that rebuilds and compares linux/amd64 packages byte-for-byte; `security-audit` job runs `go mod verify` + `govulncheck v1.10.0`; govulncheck 0 called vulnerabilities on Go 1.26.12, `x/net v0.65.0` after the GO-2026-7052 remediation; evidence `docs/evidence/2026-12-09-dependency-audit/` and `docs/evidence/2026-12-11-dependency-audit/` | OpenHands | External audit; independent Windows ACL/firewall/reboot verification |
| D14 | Operator documentation | 3 | IMPLEMENTED-UNVERIFIED (founder self-run; independent operator open) | 60 | 40 | `docs/LAPTOP-VALIDATOR.md`, `PRIVATE-TESTNET.md`, `WALLET.md`, `CHECKPOINTS.md`, `GOVERNANCE.md`, `VALIDATOR-KEY-CUSTODY.md`; founder completed the physical Windows laptop install/init/genesis/start/query path; not tested by an independent operator | OpenHands + founder-assisted operator | Independent operator rehearsal |
| D15 | Public testnet activation and official parameters | 2 | BLOCKED | 0 | 0 | No approved public testnet chain ID, genesis, seeds, checkpoint or activation; the Mainnet chain ID `svc-mainnet-1` is approved separately | Founder | D7/D11 and explicit public-testnet authorization |

### Windows GUI/dashboard (planned, not implemented)

The Windows package is CLI and PowerShell only. No GUI, MSI/MSIX installer,
background Windows service or updater exists, and none is claimed.
`docs/WINDOWS-GUI-PLAN.md` records the architecture assessment, a five-phase
plan (contracts, service, installer, dashboard, updates) and blockers: no
Windows GUI build/test environment here, no Authenticode signing certificate,
no disposable Windows test VM, and no scheduled security review. The plan keeps
the CLI for developers, keeps key material inside a privileged service, and
leaves mainnet fail-closed.

### Weighted calculation

Implementation:

```
15*1.00 + 8*0.95 + 7*0.95 + 7*0.80 + 12*0.65 + 6*0.50 + 7*1.00
+ 5*0.00 + 6*0.80 + 7*0.60 + 4*0.30 + 6*0.60 + 5*0.95 + 3*0.60 + 2*0.00
= 73.00 / 100
```

Verification/readiness:

```
15*0.95 + 8*0.90 + 7*0.85 + 7*0.80 + 12*0.35 + 6*0.55 + 7*0.95
+ 5*0.00 + 6*0.75 + 7*0.65 + 4*0.00 + 6*0.55 + 5*0.95 + 3*0.40 + 2*0.00
= 65.45 / 100
```

Baseline 14: **73.00% implementation, 65.45% verification/readiness**.

Change from baseline 13: D2 +10 verify (physical Windows install/run); D14 +5
verify (founder physical laptop rehearsal). Implementation is unchanged.
Evidence: `docs/evidence/2026-12-09-windows-physical-laptop/` and
`docs/evidence/2026-12-10-query-allocation-regression/`. PR #38 and PR #39
remain open drafts and are not counted.

Change from baseline 8: D9 implementation 60% -> 65% and verification
40% -> 50% (+0.30 impl, +0.60 verify). The validator key now has an opt-in,
tested encrypted-at-rest vault and a start guard. No remote signer or HSM was
tested, so the gain is bounded and D9 remains open.

Change from baseline 7: D9 implementation 55% -> 60% and verification
35% -> 40% (+0.30 impl, +0.30 verify). The signer options are now evaluated
against CometBFT v0.38.27 source and status reports structured custody fields.
No remote signer, HSM or encrypted-at-rest key was tested, so the gain is
bounded.

Change from baseline 6: D4 implementation 55% -> 75% and verification
70% -> 75% (+1.40 impl, +0.35 verify). The header-chain verifier now covers
adjacent, non-adjacent and full-chain modes with pin, tamper, expiry and
chain-ID guards. It is local-only; the trust policy remains D13, so the gain is
bounded.

The governance ledger design adds no score. It is documentation plus a
disabled-by-default status helper, not an enabled governance path. D6 stays at
45% implementation and 50% verification.

The preflight-only gate adds no score. It hardens the existing harness and
prevents key creation on a bad host; it is not multi-host evidence.

Change from baseline 5: D13 implementation 70% -> 85% and verification
70% -> 80% (+0.75 impl, +0.50 verify). govulncheck found 36 reachable standard
library vulnerabilities on Go 1.25.0; Go 1.26.12 plus `x/net v0.60.0` cleared
them, and CI now runs `go mod verify` and `govulncheck`. External audit remains
open.

Change from baseline 4: D12 implementation 20% -> 50% and verification
10% -> 35% (+1.80 impl, +1.50 verify). A 10-minute local soak completed 9
validator restarts and 4 partition/rejoin cycles with all five nodes converging
on one app hash. It is single-host only; a multi-hour and multi-host soak
remain outstanding, so the gain is bounded.

Change from baseline 3: D10 implementation 35% -> 55% and verification
20% -> 40% (+1.40 impl, +1.40 verify). The monitor, its 8 tests, the live
single-node smoke and the incident runbook are new. Multi-node alerting has
not been exercised live, so the gain stays modest.

Change from baseline 2: D5 implementation 35% -> 55% and verification
15% -> 25% (+2.40 impl, +1.20 verify). The SSH orchestration harness, its
localhost orchestration smoke test and the founder rehearsal procedure are new
and pass H1-H12 over real SSH on one host. The gain is deliberately small:
this is orchestration-only evidence and does not prove physical multi-host.

Change from baseline 1: verification +0.90 points (package verification 55% ->
60%, build/deploy verification 60% -> 70%); implementation unchanged. The
increase is from a post-merge Linux install and four-process smoke test, plus
two byte-identical package builds from `50c1f80`. Windows runtime and true
multi-host are still unverified, so the gain is deliberately small.

This is the first canonical weighted baseline. Older documents used narrative
labels and no stable weights, so no honest prior percentage exists to compare.
The change from the last narrative status is concrete:

- Governance moved from "not started" to a tested disabled library.
- Key security moved from "not started" to implemented file controls, wallet
  encryption and a custody status command.
- Light client moved from "not started" to checkpoint create/verify with live
  evidence; full header verification is still missing.
- Wallet moved from "partial/absent" to a tested address/key lifecycle.
- Packages now contain real Linux and Windows consensus binaries, not only a
  supervisor; Windows runtime is still unverified.
- Multi-host remains unproven; 4 VMs on one host is not multi-host.

## 3. What is complete versus unverified

Complete and evidenced:

- Fixed-supply ledger, allocations, vesting, transfers, claims, nonces,
  signatures, deterministic state hash, supply invariants.
- Parameter-gated PoS module, disabled by default.
- CometBFT devnet with 4 validators + 1 full node, 15/15 criteria, restart,
  partition/rejoin, liveness threshold, tamper rejection.
- Wallet address/key lifecycle with encrypted keystore and CLI E2E.
- Checkpoint create/verify/tamper rejection on local 4-process and 4-VM chains.
- Linux and Windows package build, manifest verification, Linux install smoke,
  Windows PE x64 verification, and Windows CI runtime smoke (build, wallet,
  init/genesis, height 2, vault and start guard). Package CI builds and verifies
  both packages.
- Governance parameter validation, tally, lifecycle, disabled template and a
  cast-power bound against the eligible snapshot.
- Opt-in encrypted validator key vault, start guard, vault-aware doctor, backup
  secret exclusion, safe restore validation and a custody drill.
- SSH orchestration harness: preflight, per-host key generation, public-identity
  exchange, one genesis, hash-verified distribution, health, restart/rejoin and
  key-isolation checks. Passes H1-H12 over real SSH on one host
  (orchestration-only, not multi-host).
- One-host multi-node alert exercise and four-validator incident drill.

Implemented but not verified:

- Windows runtime installation on a physical laptop and install from the
  package on physical hardware. Windows CI runtime is verified.
- True separate-host networking, firewall/NAT, time sync, independent operator
  bootstrap. The SSH harness exists but has only run on one machine.
- Light-client state proofs and a founder-approved weak-subjectivity/trust policy; header-chain verification and negative guards are verified.
- Governance ledger integration (proposal/vote tx, deposit escrow, execution).
- Multi-host monitoring/alert delivery and a multi-host incident exercise;
  one-host alert delivery, the four-validator incident drill and the rule
  engine are verified.
- HSM/remote signer; the opt-in encrypted-at-rest vault is verified, but the
  plaintext key still exists while the node runs.
- A multi-hour/72-hour soak and an independent audit. Two 30-minute and one
  60-minute local soak with 5-11 restarts and 2-5 partition/rejoin cycles are
  verified.

Blocked on founder decisions:

- D2-D5 PoS values and activation.
- D7 network ID/genesis; the Mainnet chain ID `svc-mainnet-1` is approved.
- D9 signer model.
- D10/D12 governance and treasury authority.
- D11 public seeds/operators.
- D13 light-client trust model.
- Explicit public-testnet activation.

## 4. Remaining estimate

Engineering remaining to a reviewable public-testnet candidate, excluding
founder decisions, physical-host validation and external audit:

| Workstream | Engineer-days | Parallelizable |
|---|---:|---|
| Physical multi-host rehearsal and failure injection | 2-3 | founder-assisted |
| Multi-host monitoring/alerting incident exercise | 1-2 | founder-assisted |
| Multi-hour local soak with restart/partition cycles | 1-2 engineering + 3-7 days elapsed | yes |
| Light-client trust policy and distribution | 5-10 | yes |
| Governance ledger integration (disabled) | 4-7 | yes |
| External dependency/security audit | external | founder-assisted |
| Physical Windows laptop validation | 1-2 | founder-assisted |
| Documentation/operator rehearsal | 1-2 | founder-assisted |
| **Total engineering** | **17-31 engineer-days** | |

With one engineer: roughly 4-7 weeks. With two parallel workstreams: roughly
3-5 weeks. These are engineering estimates only.

Public-testnet calendar estimate after all founder decisions: **6-12 weeks**,
with independent audit as the long pole. This is not a launch date and does not
include audit procurement time. Without D2-D5, D7, D9, D10-D13 and audit, public
testnet remains **blocked**, regardless of engineering progress.

## 5. Merges and deployments performed

| Change | Merge | Deployment |
|---|---|---|
| PR #3 core ledger/devnet | `ffdb4d9` | local devnet/netns only; not deployed to a public network |
| PR #5 parameter-gated PoS | `8855084` | not activated; no deployment |
| PR #6 wallet/checkpoint/governance/custody/packages | `50c1f80` | installed into local disposable prefix `/tmp/deploy-50c1f80/prefix`; four-process local smoke pass; rollback by deleting prefix; **not deployed to production or public testnet** |
| PR #17-#26 private hardening | `eaeeb89`..`f07f44c` | CI and local disposable testnets only; no public deployment, token activation or production change |

Post-merge artifact: `svc-laptop-0.1.0-linux-amd64.tar.gz`, SHA-256
`46566e87eb9037118146daacc3b225ca056756700641820be5083392107a8dfb`.
Windows zip SHA-256 `2bf45a2987a06eeb759e2256c09009907b2fe4cddf4cbea645fde90129a2d98c`.
Two independent builds from `50c1f80` produced identical hashes. Evidence:
`docs/evidence/2026-12-09-deploy-50c1f80/`.

## 6. Immediate next tasks

1. Commit and open a focused PR for this milestone; run CI, review, merge if
   clean, then verify the merged result.
2. ~~Add an SSH multi-host harness and a localhost orchestration smoke test.~~
   Done: `scripts/multihost/`, `docs/MULTI-HOST-HARNESS.md`, evidence
   `docs/evidence/2026-12-09-multihost-orchestration/` (orchestration-only).
   Physical multi-host rehearsal remains founder-assisted.
3. ~~Add a monitoring/alerting script and an incident/recovery runbook.~~
   Done: `scripts/ops/`, `docs/INCIDENT-RUNBOOK.md`, evidence
   `docs/evidence/2026-12-09-ops-monitor/`, multi-node alert exercise and
   one-host incident drill. Multi-host incident exercise remains pending.
4. ~~Run a sustained local soak with restart and partition cycles; record evidence.~~
   Done: `scripts/soak/`, `docs/SOAK.md`, two 30-minute runs and one 60-minute
   run, evidence `docs/evidence/2026-12-09-soak-30min/`, `...-second/` and
   `docs/evidence/2026-12-09-soak-60min/`. A multi-hour run and multi-host soak
   remain pending.
5. ~~Add CI for the Linux/Windows laptop package and a dependency audit.~~
   Done: Linux/Windows package jobs and laptop package CI exist;
   `security-audit` runs `go mod verify` + `govulncheck`; 0 called
   vulnerabilities on Go 1.26.12. Evidence
   `docs/evidence/2026-12-09-dependency-audit/`.
   Governance implementation (D6): `docs/GOVERNANCE-LEDGER-INTEGRATION.md` and
   `svc-node governance status`; ledger path behind an empty approval gate,
   disabled by default, no values chosen.
6. ~~Implement header-chain light-client verification with a safe trust guard.~~
   Done: `svc-node light verify`, `docs/LIGHT-CLIENT.md`, 13 live checks in
   `docs/evidence/2026-12-12-light-client/`, including a stale-checkpoint case.
   Approved weak-subjectivity values and publisher custody are still founder
   decisions; no default is invented.
7. ~~Evaluate CometBFT signer, remote-signer and encrypted-at-rest options.~~
   Done: `docs/VALIDATOR-KEY-CUSTODY.md` evaluation table, structured
   `validator-key status` fields, evidence `docs/evidence/2026-12-09-key-custody/`.
   No HSM or remote signer was tested; D9 remains open.
8. Prepare the founder-assisted physical-laptop rehearsal package. Physical
   multi-host, physical Windows laptop and multi-hour soak remain outstanding.

## 7. Evidence index

- `docs/evidence/devnet-evidence-20261209.json` - 15/15, netns.
- `docs/evidence/devnet-evidence-20261209-pos-m1.json` - 15/15, loopback.
- `docs/evidence/2026-12-09-local-checkpoint/bootstrap-output.json` - checkpoint.
- `docs/evidence/2026-12-09-vm-testnet/` - 4 VMs, one host, freeze/resume.
- `docs/evidence/2026-12-09-packages/` - package manifests, PE, install smoke.
- `docs/evidence/2026-12-09-ci/ci-status.txt` - CI run IDs and status.
- `docs/evidence/2026-12-09-deploy-50c1f80/` - post-merge install, smoke and artifact hashes.
- `docs/evidence/2026-12-09-custody-drill/` - encrypted vault, start guard and recovery.
- `docs/evidence/2026-12-09-incident-drill/` - validator stop, majority finality, alert and rejoin.
- `docs/evidence/2026-12-09-multihost-orchestration/` - SSH harness H1-H12 over real SSH on one host; orchestration-only, not multi-host.
- `docs/evidence/2026-12-09-multihost-preflight/` - `--preflight-only` H1 gate with no key/home creation, plus the same-inventory full run; orchestration-only.
- `docs/evidence/2026-12-09-validator-key-vault/` - encrypted vault round trip, wrong-passphrase/tamper rejection, start guard and status evidence; no key material.
- `docs/evidence/2026-12-09-ops-monitor/` - 8 monitor tests and live single-node smoke; Prometheus sample.
- `docs/evidence/2026-12-09-soak/` - 10-minute local soak, 9 restarts, 4 partitions, 110 samples, converged app hash.
- `docs/evidence/2026-12-09-soak-30min/` - PR #18 30-minute soak, 174 samples, max height 2142, 9 restarts, 5 partitions.
- `docs/evidence/2026-12-09-soak-30min-second/` - second independent 30-minute soak, 177 samples, max height 2177, 5 restarts, 2 partitions.
- `docs/evidence/2026-12-09-soak-60min/` - 60-minute soak, 352 samples, max height 4338, 11 restarts, 5 partitions, one app hash.
- `docs/evidence/2026-12-09-alert-exercise/` - A1-A6 multi-node alert and recovery exercise on one host.
- `docs/evidence/2026-12-09-package-eaeeb89/` - reproducible package builds and verification.
- `docs/evidence/2026-12-09-windows-runtime/` - Windows runtime evidence from the package lane.
- `docs/evidence/2026-12-09-dependency-audit/` - govulncheck before/after, `go mod verify`, vet and tests.
- `docs/evidence/2026-12-11-dependency-audit/` - GO-2026-7052 remediation, `x/net v0.65.0`, govulncheck 0 called, vet/tests/race.
- `docs/evidence/2026-12-09-light-client/` - 11/11 live header-chain checks on a 4-validator loopback devnet.
- `docs/evidence/2026-12-09-key-custody/` - local-file and remote-socket status outputs; no private key material.
- `docs/evidence/linux-package-20261209.txt` - earlier package evidence.
