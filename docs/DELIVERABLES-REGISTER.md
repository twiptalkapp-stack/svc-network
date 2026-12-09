# SVC Deliverables Register and Readiness Baseline

Date: 2026-12-09
Status: canonical register for the SVC Maintenance & Readiness Program.
Scope: private/disposable testnet engineering. No public testnet, mainnet,
token, production deployment or Siviio UI work is authorized or included.

This register supersedes conflicting status claims in older documents. Where an
older document says "not started" for wallet, governance, checkpoint or key
custody, this register is the current evidence-based record.

## 1. Repository and PR reconciliation

| Item | State | Evidence |
|---|---|---|
| `main` | `eaeeb89` | latest verified `origin/main`; PR #17 encrypted validator key vault merged |
| PR #3 core ledger/devnet | merged | `ffdb4d9` "Add verified local SVC devnet, multi-node harness and readiness audit (#3)" |
| PR #4 build artifact removal | merged | `ac85adb` |
| PR #5 parameter-gated PoS | merged | `8855084`; CI `48247472662` (devnet) and `48247472759` (Windows build) success |
| PR #6 wallet/checkpoint/governance/custody/packages | merged | `50c1f80`; CI run `48253537844` all checks pass |
| PR #7 post-merge deploy evidence | merged | `032fd47`; install/smoke evidence `docs/evidence/2026-12-09-deploy-50c1f80/`; baseline 2 record |
| PR #8 register reconciliation | merged | `1b0897d`; corrected the stale pre-merge `main` pointer; docs-only |
| PR #9 SSH orchestration harness | merged | `632849e`; `scripts/multihost/`; H1-H12 over real SSH on one host; orchestration-only, not multi-host |
| PR #1 Windows supervisor | open draft | head `6902830`; supervisor only, not a consensus node; 3/3 checks success |
| PR #2 whitepaper | open draft | head `4e5630e`; docs-only; no checks; stale claims that no node exists |
| Operational monitor + runbook | merged | `1094fa0` (PR #10); `scripts/ops/`, `docs/INCIDENT-RUNBOOK.md`; live single-node smoke; multi-node alerting not yet exercised |
| Local soak harness | merged | `fccea49` (PR #11); `scripts/soak/`, `docs/SOAK.md`; 10-minute run with 9 restarts/4 partitions; single-host only |
| Dependency audit + Go 1.26.12 | merged | `15e5de0` (PR #12); `security-audit` CI job; govulncheck 0 called vulnerabilities; evidence `docs/evidence/2026-12-09-dependency-audit/` |
| Light-client header verification | merged | `a84939b` (PR #13); `node/internal/lightclient`, `svc-node light verify`; 9 live checks; local-only; no default trust policy |
| Validator signer evaluation | merged | `ea071d0` (PR #14); CometBFT v0.38.27 signer/remote-signer/at-rest options evaluated; status reports structured fields; no HSM claim; evidence `docs/evidence/2026-12-09-key-custody/` |
| Governance ledger design | merged | `99cdae2` (PR #15); `docs/GOVERNANCE-LEDGER-INTEGRATION.md`; disabled-by-default status helper; no tx, escrow, ledger state or parameter values |
| Preflight-only harness gate | merged | `e73bc2f` (PR #16); `--preflight-only` runs H1 and exits without keys or uploads; orchestration test asserts no home is created; evidence `docs/evidence/2026-12-09-multihost-preflight/` |
| Encrypted validator key vault | merged | `eaeeb89` (PR #17); `node/internal/keys/vault.go`, `validator-key encrypt/decrypt`, start guard, tests and evidence `docs/evidence/2026-12-09-validator-key-vault/`; opt-in, no HSM/remote signer |
| Key custody drill | local evidence | `scripts/ops/test-key-custody-drill.sh`; encrypt/remove, status, start-guard block, decrypt hash match, restart; `docs/evidence/2026-12-09-custody-drill/` |
| Incident drill | local evidence | `scripts/ops/test-incident-drill.sh`; 4 validators, monitor, validator stop, majority finality, alert, rejoin, checkpoint; `docs/evidence/2026-12-09-incident-drill/` |

Reconciliation note: the baseline-2 text was authored on
`readiness/post-merge-deploy-50c1f80` before PR #7 merged, so its `main` row
still pointed at `8855084` (PR #5) and described itself as in-flight work. The
verified `origin/main` is now `032fd47` (PR #7 merged). This change fixes only
that pointer and the merge table; it adds no new engineering and does not
change baseline-2 percentages.

Overlap decisions:

- Do **not** rebuild PR #3 ledger, genesis, devnet harness or PR #5 staking.
  They are merged and covered by existing tests/evidence.
- Do **not** merge PR #1 as the consensus-node deliverable. It supervises an
  external node. The laptop package in this branch contains `svc-node` and
  `cometbft` themselves.
- Do **not** merge PR #2 until its "no consensus node" statements are updated.
- Windows packaging overlaps PR #1's CI pattern; reuse the idea, not the branch.

## 2. Baseline deliverables and weighted progress

Weights are fixed once here and sum to 100. Implementation progress measures
code/config/docs present. Verification progress measures evidence from tests,
CI, artifacts, live runs and independent review. A merged feature is not counted
as verified just because CI built it.

| ID | Deliverable | Weight | Status | Impl % | Verify % | Evidence | Owner | Blocker |
|---|---|---:|---|---:|---:|---|---|---|
| D1 | Core ledger, ABCI node, CometBFT consensus, local devnet harness | 15 | COMPLETE (local scope) | 100 | 95 | PR #3 `ffdb4d9`; `node/internal/ledger`, `internal/app`, `internal/genesis`; 15/15 devnet criteria in `docs/evidence/devnet-evidence-20261209.json` (netns) and `...pos-m1.json` (loopback) | OpenHands | Public network not authorized |
| D2 | Installable consensus-node packages, Linux + Windows | 8 | IMPLEMENTED-UNVERIFIED (Windows runtime) | 90 | 60 | `scripts/package-laptop.sh`; artifacts `svc-laptop-0.1.0-linux-amd64.tar.gz`, `...windows-amd64.zip`; 18/18 manifest entries OK both; Linux install smoke pass; Windows PE x64 verified; Windows execution not run | OpenHands | Windows runtime validation needs Windows host/CI |
| D3 | Wallet address/key lifecycle | 7 | COMPLETE (address/key lifecycle) | 95 | 85 | `node/internal/wallet`, `node/cmd/svc-wallet`, `docs/WALLET.md`; encrypted scrypt/AES-GCM keystore; create/inspect/status/address/import/backup/restore/verify; unit + race + CLI E2E | OpenHands | UI/send-receive integration is separate; no public network |
| D4 | Trusted private-testnet checkpoint and light-client bootstrap | 7 | IMPLEMENTED (private/local; weak-subjectivity open) | 75 | 75 | `node/internal/checkpoint`, `node/cmd/svc-node/checkpoint_cmd.go`, `docs/CHECKPOINTS.md`; `node/internal/lightclient`, `node/cmd/svc-node/light_cmd.go`, `docs/LIGHT-CLIENT.md`; adjacent, non-adjacent and full-chain verification with a required caller-supplied trusting period; 9 live checks incl. tamper, wrong pin, expiry and mainnet/public-testnet refusal (`docs/evidence/2026-12-09-light-client/`); no default trust policy | OpenHands | D13 trust/weak-subjectivity policy; checkpoint distribution |
| D5 | True separate-host networking and multi-host validation | 12 | IN PROGRESS | 55 | 25 | `scripts/multihost/svc_multihost.py` (SSH preflight, `--preflight-only` no-key gate, key isolation, identity/genesis exchange, hash-verified distribution, health, restart/rejoin); `scripts/multihost/test-localhost-orchestration.sh` asserts the preflight gate then passes H1-H12 over real SSH on one host; `docs/MULTI-HOST-HARNESS.md`; `docs/evidence/2026-12-09-multihost-orchestration/` and `...-preflight/` are orchestration-only. `scripts/laptop/run-vm-testnet.py` still proves 4 VMs on one host. No physical multi-host run | OpenHands + founder-assisted physical hosts | Physical laptops/hosts/network access; firewall/NAT/time sync; founder rehearsal |
| D6 | Governance implementation | 6 | IMPLEMENTED-UNVERIFIED (not ledger-integrated; design documented) | 45 | 50 | `node/internal/governance`, `node/cmd/svc-node/governance_cmd.go`, `config/governance.template.json`, `docs/GOVERNANCE.md`, `docs/GOVERNANCE-LEDGER-INTEGRATION.md`; disabled-by-default params, tally, lifecycle, tests, `governance status`; no proposal/vote tx, deposit escrow or ledger state; no parameter values | OpenHands | D10/D12 values; ledger integration implementation; founder approval |
| D7 | PoS module (staking/delegation/slashing) | 7 | COMPLETE (disabled by default) | 100 | 95 | PR #5 `8855084`; `node/internal/ledger/staking.go`; 28 tests; CI `48246742285`; activation gated | OpenHands | D2-D5 activation values |
| D8 | PoS D2-D5 decisions and activation | 5 | BLOCKED | 0 | 0 | `docs/DECISION-REGISTER.md`; no values chosen; staking disabled | Founder | D2 minimum bond/delegation/active set/commission/epoch; D3 slashing/jail; D4 unbonding; D5 reward source |
| D9 | Validator key custody and security | 6 | IMPLEMENTED-UNVERIFIED (encrypted-at-rest option; no HSM/remote signer) | 65 | 60 | `docs/VALIDATOR-KEY-CUSTODY.md`, `docs/KEY-MANAGEMENT.md`; 0600/0700, no-overwrite, `validator-key status`, `doctor`; wallet encrypted; CometBFT signer options evaluated against v0.38.27 source; opt-in scrypt/AES-256-GCM validator key vault with `validator-key encrypt/decrypt`, start guard against silent key regeneration, encrypted-vault status and tests; evidence `docs/evidence/2026-12-09-validator-key-vault/`; end-to-end custody drill in `docs/evidence/2026-12-09-custody-drill/`; plaintext key still exists while running; no HSM or remote signer tested | OpenHands | D9 signer model; tested remote signer/HSM; independent review |
| D10 | Monitoring, operations and recovery | 7 | IN PROGRESS | 55 | 55 | `scripts/ops/svc-monitor.py` (reachability, network, catching_up, peers, height, progress, spread; JSON + Prometheus textfile + alert command); `scripts/ops/test_svc_monitor.py` 8 tests; live single-node smoke; `scripts/ops/test-incident-drill.sh` four-validator stop/alert/rejoin drill; `docs/INCIDENT-RUNBOOK.md`; `svc-node doctor`, logs, `bootstrap.sh` backup/restore. Multi-node alerting exercised on one host; no multi-host incident | OpenHands | Operational soak and multi-node incident exercise |
| D11 | Independent audit preparation | 4 | NOT STARTED (external) | 30 | 0 | Threat model, security review, test inventory exist; no audit package, scope, auditor or report | Founder + OpenHands | Budget/auditor selection; audit scope |
| D12 | Sustained testnet soak | 6 | IN PROGRESS (10-min run, 9 restarts/4 partitions) | 50 | 35 | `scripts/soak/run_soak.py`; 602.8 s, 110 samples, max height 683, all 5 nodes at 689 with one app hash; evidence `docs/evidence/2026-12-09-soak/`; no multi-hour/72h run and no multi-host soak | OpenHands | Longer local run; multi-host soak needs hosts |
| D13 | CI, build reproducibility, dependency/security audit | 5 | IMPLEMENTED (govulncheck clean; external audit open) | 85 | 80 | CI runs `48247472662`, `48247472759`, `48246742285`, `48253537844` success; `go vet`, `go test`, `go test -race`; Linux/Windows package jobs; two independent builds from `50c1f80` produced identical hashes; `security-audit` job runs `go mod verify` + `govulncheck v1.10.0`; govulncheck 0 called vulnerabilities on Go 1.26.12 with `x/net v0.60.0`; evidence `docs/evidence/2026-12-09-dependency-audit/` | OpenHands | External audit; independent Windows runtime verification |
| D14 | Operator documentation | 3 | IMPLEMENTED-UNVERIFIED | 60 | 35 | `docs/LAPTOP-VALIDATOR.md`, `PRIVATE-TESTNET.md`, `WALLET.md`, `CHECKPOINTS.md`, `GOVERNANCE.md`, `VALIDATOR-KEY-CUSTODY.md`; not tested by an independent operator | OpenHands + founder-assisted operator | Real laptop rehearsal |
| D15 | Public testnet activation and official parameters | 2 | BLOCKED | 0 | 0 | No public chain ID, genesis, seeds, checkpoint or activation | Founder | D7/D11 and explicit public-testnet authorization |

### Weighted calculation

Implementation:

```
15*1.00 + 8*0.90 + 7*0.95 + 7*0.75 + 12*0.55 + 6*0.45 + 7*1.00
+ 5*0.00 + 6*0.65 + 7*0.55 + 4*0.30 + 6*0.50 + 5*0.85 + 3*0.60 + 2*0.00
= 68.40 / 100
```

Verification/readiness:

```
15*0.95 + 8*0.60 + 7*0.85 + 7*0.75 + 12*0.25 + 6*0.50 + 7*0.95
+ 5*0.00 + 6*0.60 + 7*0.55 + 4*0.00 + 6*0.35 + 5*0.80 + 3*0.35 + 2*0.00
= 57.50 / 100
```

Baseline 10: **68.40% implementation, 57.50% verification/readiness**.

Change from baseline 9: D9 verification 50% -> 60% (+0.60) and D10
verification 40% -> 55% (+1.05). The encrypted vault drill proves the start
guard and decrypt/recovery path; the incident drill proves four-validator
majority finality, monitor alerting and rejoin on one host. Neither is
multi-host or an independent audit.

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
  Windows PE x64 verification.
- Governance parameter validation, tally, lifecycle, disabled template.
- SSH orchestration harness: preflight, per-host key generation, public-identity
  exchange, one genesis, hash-verified distribution, health, restart/rejoin and
  key-isolation checks. Passes H1-H12 over real SSH on one host
  (orchestration-only, not multi-host).

Implemented but not verified:

- Windows runtime installation and node start.
- True separate-host networking, firewall/NAT, time sync, independent operator
  bootstrap. The SSH harness exists but has only run on one machine.
- Full light-client header-chain verification and weak-subjectivity policy.
- Governance ledger integration (proposal/vote tx, deposit escrow, execution).
- Multi-node monitoring/alert delivery and a live incident exercise; the rule
  engine and a single-node live smoke are verified.
- HSM/remote signer or encrypted CometBFT validator key.
- A multi-hour/72-hour soak and an independent audit. A 10-minute local soak
  with 9 restarts and 4 partition/rejoin cycles is verified.

Blocked on founder decisions:

- D2-D5 PoS values and activation.
- D7 public chain ID/network ID/genesis.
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
| Multi-host SSH harness + orchestration smoke test | 2-3 | yes |
| Monitoring/alerting + incident runbook | 2-3 | yes |
| Sustained local soak with restart/partition cycles | 1-2 engineering + 3-7 days elapsed | yes |
| Light-client header-chain verifier | 5-10 | yes |
| Governance ledger integration (disabled) | 4-7 | yes |
| CI package workflow + dependency audit | 1-2 | yes |
| Windows runtime validation | 1-2 | founder-assisted |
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
   `docs/evidence/2026-12-09-ops-monitor/`. Multi-node alerting still pending.
4. ~~Run a sustained local soak with restart and partition cycles; record evidence.~~
   Done: `scripts/soak/`, `docs/SOAK.md`, 10-minute run with 9 restarts and 4
   partitions, evidence `docs/evidence/2026-12-09-soak/`. A multi-hour run and
   multi-host soak remain pending.
5. ~~Add CI for the Linux/Windows laptop package and a dependency audit.~~
   Done: Linux/Windows package jobs exist; `security-audit` runs `go mod
   verify` + `govulncheck`; 0 called vulnerabilities on Go 1.26.12. Evidence
   `docs/evidence/2026-12-09-dependency-audit/`.
   Governance design (D6): `docs/GOVERNANCE-LEDGER-INTEGRATION.md` and
   `svc-node governance status`; disabled by default, no values chosen.
6. ~~Implement header-chain light-client verification with a safe trust guard.~~
   Done: `svc-node light verify`, `docs/LIGHT-CLIENT.md`, 9 live checks in
   `docs/evidence/2026-12-09-light-client/`. Weak-subjectivity policy is still
   a founder decision; no default is invented.
7. ~~Evaluate CometBFT signer, remote-signer and encrypted-at-rest options.~~
   Done: `docs/VALIDATOR-KEY-CUSTODY.md` evaluation table, structured
   `validator-key status` fields, evidence `docs/evidence/2026-12-09-key-custody/`.
   No HSM or remote signer was tested; D9 remains open.
8. Prepare the founder-assisted physical-laptop rehearsal package.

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
- `docs/evidence/2026-12-09-dependency-audit/` - govulncheck before/after, `go mod verify`, vet and tests.
- `docs/evidence/2026-12-09-light-client/` - 9/9 live header-chain checks on a 4-validator loopback devnet.
- `docs/evidence/2026-12-09-key-custody/` - local-file and remote-socket status outputs; no private key material.
- `docs/evidence/linux-package-20261209.txt` - earlier package evidence.
