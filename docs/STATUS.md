# SVC Engineering Status

Canonical register: `docs/DELIVERABLES-REGISTER.md`. If this narrative and the
register disagree, the register wins.

Mainnet launch blockers: `docs/MAINNET-BLOCKER-REGISTER.md`. That is the single
authoritative blocker register; this narrative is not a launch-readiness claim.
Owner/prerequisite/step/evidence packages are in
`docs/MAINNET-BLOCKER-ACTION-PACKAGES.md`.

Last updated: 2026-12-13
Scope: private/local devnet engineering toward a credible public-testnet
candidate. Nothing in this register activates a public network, token
economics, real-value transfers or Siviio control.

Current internal review: `docs/INTERNAL-ADVERSARIAL-REVIEW.md` (NO-GO,
fail-closed). Post-quantum evaluation: `docs/POST-QUANTUM-READINESS.md`
(evaluation plus isolated algorithm registry; no consensus code).

## Workstream status

| Workstream | Status | Evidence / notes |
|---|---|---|
| 1. Repository and PR audit | done | Current verified code baseline is `302a1d0` (PR #54 merge). PRs #44-#54 are merged; `docs/DELIVERABLES-REGISTER.md` records the SHAs. PR #1 (Windows supervisor) and PR #2 (whitepaper) are closed. PR #38 (multi-host hardening and 120-minute soak), PR #39 (Windows package ABI and CRLF verification) and PR #43 (Windows dashboard/service preview) remain open drafts; they are not counted as merged evidence. PR #43 passes vet, amd64/arm64 cross-builds and race tests but has no physical Windows GUI/service run and still lets any interactive local user control the node through its named pipe. |
| 2. Multi-host private devnet exercise | partial | Existing harness passes C1-C15 with 4 validators + 1 full node. `docs/evidence/devnet-evidence-20261209.json` used network namespaces; `...pos-m1.json` used loopback. A four-VM QEMU run on one host passed freeze/resume and checkpoint checks (`docs/evidence/2026-12-09-vm-testnet/`). A new SSH orchestration harness (`scripts/multihost/svc_multihost.py`) passes H1-H12 over real SSH on one host, including restart/rejoin and key isolation; that run is orchestration-only (`docs/evidence/2026-12-09-multihost-orchestration/`). `--preflight-only` runs H1 and exits without creating a key or home (`docs/evidence/2026-12-09-multihost-preflight/`). `--require-distinct-machines` now fails preflight unless at least two machine IDs differ and P2P is not loopback; the one-host rehearsal asserts that gate. The 2026-12-11 GO pass ran 8 validators + 1 full node under netns with 80 ms latency and 10% loss (16/16 criteria) and a 5-minute 6-validator soak with 6 restarts and 4 partitions (all 7 nodes converged on one app hash). Both are single-host runs. A true physical multi-host run is still pending founder-operated rehearsal (`docs/MULTI-HOST-HARNESS.md`). |
| 3. Production-grade PoS protocol | implemented, disabled by default | `node/internal/ledger/staking.go`, `tx.go`, `app.go`; explicit genesis configuration only; 28 new Go tests. `max_validators` is an explicit caller-supplied active-set cap with no hardcoded upper bound; it is not an admission allowlist. See `docs/POS-STAKING.md`. Activation blocked on D2-D5. On 2026-12-13 the founder recorded F2 Decision 1 = A2 (treasury-funded, treasury-owned self-bonds) as policy only; two internal fresh-context reviews conclude A2 is not safe to implement now, and the next decision is the initial validator count/self-bond budget. It does not authorize implementation, numeric values or validator identities. |
| 4. Decentralized governance | ledger integration implemented behind approval gate; activation blocked | `node/internal/governance` validates params, tallies votes and enforces a proposal lifecycle. `node/internal/ledger` implements proposal, vote, deposit escrow, bonded-stake snapshot, tally, timelock and text-proposal execution state, and rejects `governance.enabled=true` unless the immutable build approval registry binds the decision ID to a canonical hash of the exact governance parameters and treasury address. That registry is empty. `svc-node governance status` reports `ledger_gate:"approval-required-reject"`, `ledger_integrated:true` and `activation:"blocked"`. Execution cannot change parameters or spend treasury funds. D10/D12 values are unresolved. |
| 5. Production key security | partial | Keys are 0600/0700 and never overwritten. `svc-node validator-key status` reports public identity, custody controls, `signer_mode`, `remote_signer_configured`, `key_at_rest` and `hsm`. CometBFT v0.38.27 signer options are evaluated in `docs/VALIDATOR-KEY-CUSTODY.md`. Wallet keys use encrypted scrypt/AES-GCM keystores. An opt-in scrypt/AES-256-GCM vault encrypts the validator key while the node is stopped and `start` refuses a vault without plaintext. Restore rejects unsafe archive members and forces directories to 0700 and key/state files to 0600. The guard verifies returned and stored signatures, rejects symlinked key paths, and zeroes the file signer on close. CometBFT still reads a plaintext key while running. HTTPS remote and command-backed HSM/TPM/KMS signer adapters now enforce an external watermark, but no physical device was tested; rotation is pending (D9). |
| 6. Light-client support | implemented for private local chains | `svc-node checkpoint create/verify/inspect/hash` produces and verifies a trusted checkpoint against a live chain and genesis. `svc-node light verify` verifies adjacent, non-adjacent and full header chains from a pinned checkpoint with a required, caller-supplied trusting period, trust level and checkpoint maximum age; the trust level must be at least 1/3. Optional publisher enforcement requires an explicit threshold and trusted Ed25519 publisher keys. It refuses mainnet and public-testnet chain IDs. The live smoke has 13 checks, including stale-checkpoint, weak-trust, max-header and target-height guards (`docs/evidence/2026-12-12-light-client/`). Weak-subjectivity values, publisher keys and distribution remain unresolved founder decisions. |
| 7. Testnet readiness | partial | Fail-closed mainnet guards, local-only devnet guards, safety scan and Linux/Windows packages exist. Packages contain real `svc-node` and `cometbft` binaries, not only a supervisor. Operational monitoring (`scripts/ops/svc-monitor.py`), a single-node live smoke and an incident/recovery runbook (`docs/INCIDENT-RUNBOOK.md`) now exist. A local soak harness (`scripts/soak/run_soak.py`) completed a 60-minute run plus two 30-minute runs with restarts and partition/rejoin cycles; PR #38 (open draft) records a 120-minute run. Windows runtime smoke, multi-node alerts, incident drills and a reproducible-package CI check exist. The founder installed and ran the Windows x64 package on a physical Windows 10/11 laptop: checksum matched, node initialized, genesis verified, blocks advanced and queries matched the approved design (`docs/evidence/2026-12-09-windows-physical-laptop/`). Windows firewall, reboot/service, ACL custody and multi-host operation remain untested. True multi-host and a live multi-host incident exercise remain incomplete. The 2026-12-11 final pass at `6aab5af` re-ran vet, unit, race, Rust, 3.1M fuzz executions, 1,000-validator simulation, the 8-validator netns devnet, the 5-minute soak and the launch simulation; all passed, and the verdict remains MAINNET NO-GO (`docs/evidence/2026-12-11-mainnet-go-final/`). PR #54 merged with 16/16 checks, and the 2026-12-12 local rerun passed vet, unit, race, simulation, fuzz and the 13-check light-client smoke (`docs/evidence/2026-12-12-verification/`). No public activation. |

## Physical Windows laptop run (founder-reported, 2026-12-09)

This is the first physical Windows 10/11 evidence. It is founder-reported and
was not re-executed by CI. Full record:
`docs/evidence/2026-12-09-windows-physical-laptop/`.

Completed on physical hardware:

- Windows x64 package installed; archive SHA-256 matched
  `c116e368e11af2f400a3697daaa78ee127ff3eacbb95d7ae70ac33a2a6d61e0b`.
- `svc-node 0.1.0` and CometBFT `0.38.26` executed.
- Local node initialized at `%USERPROFILE%\.svc\node1` with chain/network
  `svc-local-laptops-1`; validator identity created.
- Four allocation key files generated locally; only public addresses were used
  for genesis. No private key content was requested or exposed.
- Genesis verified: `valid=true`, `max_supply=1000000000000000000` base units,
  one validator.
- `doctor` returned `ok=true`, `errors=0`, `warnings=2` (expected devnet P2P
  and pre-start RPC warnings).
- Node produced blocks (`catching_up=false`, heights 336, 555 and 1059),
  validator power 10.
- `query supply` and `query allocation --id treasury` matched the approved
  design exactly; the node stopped normally with Ctrl+C.

Outstanding Windows gaps:

- Firewall rules and external network exposure.
- Reboot recovery, Windows service installation and automatic restart.
- Windows ACL custody audit (`icacls`); key-vault encrypt/decrypt on Windows.
- Signed binaries.
- Multi-host operation and independent operator bootstrap.

Blockers: none for local engineering. Public activation remains blocked on the
founder decisions in the register.

Do not repeat: do not ask the founder to regenerate allocation keys or genesis,
reinstall the package, rerun the physical Windows test, or upload key files.
Preserve `%USERPROFILE%\.svc\node1`.

## Implemented and tested

- Fixed-supply ledger, allocations, 48/24-month vesting, transfers, claims,
  strict nonces, ed25519 signatures, deterministic state hash.
- Parameter-gated PoS: validator registration, self bond and delegation,
  stake-based active set selection, power scaling, epoch updates, rewards and
  commission from an explicitly funded pool, unbonding and maturity, downtime
  jailing/unjailing, double-sign evidence slashing, burn/treasury destination,
  evidence replay protection and supply-conservation invariants.
- ABCI integration: `FinalizeBlock` processes downtime votes and misbehavior
  evidence, returns CometBFT validator updates and fails the block on invariant
  violation.
- Queries: `/staking`, `/staking/params`, `/staking/validator`,
  `/staking/delegations`, `/staking/unbonding`.
- CLI: `tx stake-create|delegate|undelegate|unjail|fund-rewards`,
  `query validators|validator|delegations|unbonding|staking-params`,
  `genesis build --staking-config`.
- Light-client header verification: `svc-node light verify` with checkpoint pin,
  adjacent, non-adjacent and full-chain modes, expiry and maximum-age checks,
  optional publisher threshold, max-header and target-height guards and a
  `svc-local-*`-only chain guard; 13 live checks on a 4-validator loopback
  devnet (`docs/evidence/2026-12-12-light-client/`).
- Governance tally cast-power bound, safe restore archive/mode validation and a
  byte-identical package rebuild check.
- Repository safety scan passes; no key material or build outputs are tracked.

## Test evidence

Environment: Linux x64, Go 1.26.12, CometBFT v0.38.27.

Current full test, race, vet, package, light-client, soak and CI evidence is
maintained in `docs/DELIVERABLES-REGISTER.md` (baseline 17). The latest verified
code baseline is `302a1d0`; PR #54 is merged. PR #38, PR #39 and PR #43 are
open drafts. Run locally with:

```bash
cd node && go vet ./... && go test ./... -count=1 && go test ./... -race -count=1
bash ../scripts/check-repo-safety.sh
python3 ../scripts/check-evidence.py
```


Test packages: `cmd/svc-node`, `internal/app`, `internal/checkpoint`,
`internal/genesis`, `internal/governance`, `internal/home`, `internal/keys`,
`internal/ledger`, `internal/lightclient`, `internal/pqc`, `internal/vesting`.

Query and allocation regression coverage added on 2026-12-10:

- CLI mapping for `balance`, `account`, `allocation`, `supply`, `network`,
  `validators`, `validator`, `delegations`, `unbonding` and `staking-params`;
- app-level query results for balances, accounts, allocations, supply, network
  and disabled staking;
- signed transfer and vesting-claim execution, including replay/nonce,
  insufficient funds, wrong chain ID, tampered signature, zero amount, invalid
  recipient, non-zero fee, locked allocation and over-claim rejection;
- three independent app instances applying identical blocks and producing the
  same state hash, supply view and query results;
- exact approved-design regression for allocation totals, kinds, tranche
  counts, monthly interval, 8 decimals and max supply;
- persisted-state rejection of equal-sum pool swaps, changed tranche counts or
  intervals, split vesting starts and inconsistent `total_claimed`.

Evidence: `docs/evidence/2026-12-10-query-allocation-regression/`.

The staking suite covers:

- rejection of disabled-partial and enabled-empty parameter sets;
- genesis funding, unfunded operator, commission bounds and supply limits;
- validator creation, delegation, epoch selection and rotation by stake;
- unbonding entry creation, premature-maturity rejection and credit on maturity;
- reward-pool distribution, commission and delegator rewards;
- double-sign tombstoning, proportional slashing, burn vs treasury destination
  and evidence replay protection;
- downtime jailing, unjail expiry and re-addition to the active set;
- deterministic hashes across identical histories and persistence reloads;
- v1/v2 signing-domain separation;
- ABCI power-0 updates for misbehavior/downtime and power updates for new
  validators.

## PR #5 review and hardening (2026-12-09)

Deep review of the parameter-gated PoS module found and fixed:

1. **Downtime window off-by-one.** `max_downtime_blocks == downtime_window_blocks`
   could never jail a validator because the window reset before the threshold
   was exceeded. Validation now requires `max_downtime_blocks <
   downtime_window_blocks`, and the genesis window starts at the first
   processed height so a full window of misses can be counted.
2. **Newly added validators accrued downtime.** A validator added at an epoch
   was absent from the previous commit and was counted as missing. Downtime now
   counts only validators present in the previous commit's validator set.
3. **Tampered state could panic the node.** State loading and invariant checks
   now parse every amount first and return an error instead of panicking;
   malformed delegation keys are rejected. `LoadState` and `NewState` now run
   the full invariant check.
4. **Trailing JSON was accepted** after the app state and staking config
   documents. Both decoders now reject trailing data.

Tests added for the downtime boundary, the missing-validator case, malformed
delegation keys, invalid amounts, and tampered state files. Evidence for this
review is the local Go test and race-test runs recorded below; the PR's
multi-node evidence remains loopback multi-process on one host.

## Untested / not yet implemented

- Real separate-host execution. The current evidence is multi-process on one
  host using loopback isolation (this run did not use network namespaces). A
  three-host run must be executed on actual hosts before any multi-host claim.
- Windows firewall rules, external network exposure, reboot/service recovery,
  Windows ACL custody and key-vault encrypt/decrypt on Windows. The physical
  Windows package install, node init, genesis verify, block production and
  queries are founder-reported and recorded; those remaining Windows controls
  were not tested.
- Public testnet operation, public chain ID/genesis/seeds, monitoring,
  validator onboarding for external operators and incident runbooks.
- Governance activation: the ledger state, proposal/vote transactions, deposit
  escrow, snapshot, tally, timelock and text-proposal execution path exist, but
  the immutable approval registry is empty. D10/D12 values, treasury authority and
  a parameter-change executor remain unresolved.
- HSM or remote signer, key rotation/revocation; CometBFT still reads a
  plaintext validator key while the node runs.
- Light-client state proofs and founder-approved weak-subjectivity, freshness
  and publisher values; explicit-policy header verification exists.
- Fee market, inflation policy and any real-value economics.

## Founder decision register (exact blockers)

The detailed options are in `docs/DECISION-REGISTER.md`. The following values
are intentionally absent from the code and are required before activation:

1. **D2** minimum self bond, minimum delegation, maximum active validators,
   commission bounds and epoch length.
2. **D3** double-sign slash fraction, downtime slash fraction, jail duration,
   downtime window/threshold, evidence window and burn-versus-treasury
   destination.
3. **D4** unbonding period and redelegation policy.
4. **D5** validator reward source. The 2026-12-13 founder monetary policy fixes
   the 10,000,000,000 SVC cap and requires validator and participation rewards to
   come from the existing 6,500,000,000 SVC participation allocation, with no
   inflation or minting above the cap. The numeric reward rate, schedule,
   participation release authority and validator commission remain open. The
   implemented module only distributes an explicitly funded reward pool and never
   mints; it does not yet implement the participation-funded path. See
   `docs/evidence/2026-12-13-founder-monetary-policy/DECISION.md`.
5. **D7** network ID, genesis file and published SHA-256. The Mainnet chain ID
   `svc-mainnet-1` is approved (2026-12-13); the testnet chain ID remains open.
6. **D8** allocation addresses and custody model.
7. **D9** key encryption format, unlock flow, signer model (local/HSM/remote).
8. **D10/D12** governance deposit, quorum, approval threshold, voting period,
   timelock, veto authority and treasury execution authority (D10); D12
   participation release authority is approved as **Option A — deterministic
   protocol-enforced schedule** (policy only, 2026-12-13). Numeric release
   amounts/rates/epoch limits/start time/duration/curve, schedule-upgrade and
   pause/unpause authority identities, custodian separation, legacy `RewardPool`
   classification and activation date remain open. A 2026-12-13 review recommends
   a narrow on-chain schedule plan plus an off-chain signed binary release, with
   fail-closed legacy pool isolation. Zero release remains the default. A
   2026-12-13 fresh-context independent security review found the U2 direction
   sound but **NO-GO for design readiness as written** (canonical plan/hash,
   authority enforcement, accounting, state-machine ordering, hard-fork
   adoption and migration evidence); it is an internal review, not an external
   audit. A 2026-12-13 U2 v2 specification addresses those findings at the
   specification level and records the remaining founder decisions in a
   separate register; it is documentation only and does not authorize
   implementation. See
   `docs/evidence/2026-12-13-founder-d12-option-a-policy/DECISION.md`,
   `docs/evidence/2026-12-13-founder-d12-upgrade-timelock-review/D12-UPGRADE-TIMELOCK-REVIEW.md`,
   `docs/evidence/2026-12-13-independent-d12-u2-security-review/REPORT-236cb88.md`
   and `docs/evidence/2026-12-13-d12-u2-v2-specification/`.
9. **D11** public seed operators, DNS names and node IDs.
10. **D13** light-client bootstrap trust model and weak-subjectivity period.

The PoS code is mergeable as disabled-by-default infrastructure, but **no
staking activation, public testnet or mainnet launch is authorized** until the
relevant decisions above are recorded and the corresponding configuration is
reviewed.
