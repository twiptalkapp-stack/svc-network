# Internal adversarial review — 2026-12-11

Status: internal engineering review, not an independent external audit. The
founder has not required a paid external audit. This document records what was
reviewed, what was fixed, and what remains unproven. It is not a launch
announcement.

**Verdict: NO-GO for mainnet.** Mainnet remains fail-closed. No mainnet chain
ID, genesis, seed, validator set, custody model, release or value-bearing
transaction is created or activated by this review.

## 1. Scope and method

Reviewed on `main` plus the focused open PR branches:

- consensus safety: double-sign guard, watermark, evidence window, slashing,
  unbonding, active-set selection and finality threshold;
- staking parameter validation and validator admission;
- genesis supply and allocation invariants;
- signer/key custody, plaintext exposure, symlink handling and recovery;
- transaction replay, chain-ID binding and cross-node nonce handling;
- light-client header verification and trust parameters;
- governance and upgrade boundaries;
- fuzz/property, simulation, partition/restart and reproducibility tests;
- branch-protection and operational readiness.

Method: line-by-line review of the Go and Python paths, adversarial test
additions, `go vet`, unit tests, race tests, fuzz seeds, the deterministic
simulation, the local devnet harness and the existing evidence bundles. No HSM,
remote signer, public testnet, mainnet or physical multi-host system was
available or used.

## 2. Findings and status

| ID | Finding | Severity | Status |
|---|---|---|---|
| F-01 | The light client called CometBFT `VerifyNonAdjacent` with an implicit 1/3 trust level. The caller could not see or change a security-critical parameter. | High | Fixed in PR #48: trust numerator/denominator are required, must be at least 1/3, and are recorded in the result. |
| F-02 | The signer guard persisted and returned a signature without verifying it against the request bytes and public key. A faulty or malicious signer adapter could poison the watermark. | High | Fixed in PR #46: every returned signature is verified before persistence/release, and stored signatures are verified on retry. |
| F-03 | A mainnet manifest accepted any positive vesting interval, including one second, although the approved allocation is 48/24 monthly tranches. | Medium | Fixed in PR #47: intervals outside the 28-31 day calendar-month range are rejected. The exact production month length remains a founder decision. |
| F-04 | Genesis `Build` rejected more than 100 validators, an arbitrary fixed ceiling that would block permissionless admission. | High | Found on `main` and fixed in PR #44: the fixed 100 is removed; admission is bounded by explicit protocol parameters, the consensus engine's total voting-power limit and host resources. `max_validators` remains an explicit caller-supplied active-set cap, not an allowlist. |
| F-05 | The file signer holds a plaintext ed25519 key in process memory while running. `Close` zeroing is best-effort. | High | Mitigated for mainnet in `29689a1`: the manifest rejects the file signer and `signer serve` refuses it for non-local chains. The file signer remains devnet-only; no production key was created. |
| F-06 | Restoring a VM snapshot can roll the signer watermark back and defeat double-sign protection. | Critical | Mitigated in code in `29689a1`: an external signer watermark is required, checked at startup and before/after every signature, and an unsigned crash reservation is resumed safely. Physical HSM/TPM/KMS anti-rollback is still unvalidated. |
| F-07 | No HSM, TPM, KMS or remote-signer adapter exists or has been tested. | Critical | Partially fixed in `29689a1`: HTTPS remote and command-backed HSM/TPM/KMS adapters exist with signature and watermark checks. No physical device or vendor helper was tested. |
| F-08 | No validator key rotation transaction or custody ceremony exists. | High | Open. Key rotation and backup holders are founder decisions under D9. |
| F-09 | Governance activation is unapproved; an enabled ledger path could create monetary or upgrade authority without founder values. | High for governance claims | Partially fixed in PR #54: proposal, vote, deposit escrow, bonded-stake snapshot, tally, timelock and text-proposal execution state exist behind an empty approval set. Activation remains open by design; D10/D12 values are unresolved. |
| F-10 | No post-quantum signature scheme is implemented or tested in consensus. | Medium (long-term) | Open by design. PR #54 adds an isolated algorithm registry and a phased plan in `docs/POST-QUANTUM-READINESS.md`; no consensus/address code is wired. Changing the scheme requires a founder decision. |
| F-11 | The exact production vesting month rule (30 days versus calendar months) is not decided. | Medium | Open founder decision. PR #54 computes and tests both fixed-30-day and calendar-month UTC schedules but does not choose a rule. |
| F-12 | Weak-subjectivity period, light-client trust level and checkpoint distribution are not approved. | High for light-client security | Partially fixed in PR #54: the CLI requires trusting period, trust level and checkpoint maximum age, and supports a publisher threshold. Approved values, publisher keys and distribution remain open. |
| F-13 | No real multi-host, partition, latency, packet-loss, power-loss or disk-full run has been executed. CI loopback and netns runs are not physical validation. | Critical | Open. The six-operator kit is prepared, not executed. |
| F-14 | No public testnet operations, DDoS exercise, firewall/NAT test or incident response under real load. | High | Open. |
| F-15 | The repository's main branch protection is not active because the automation token lacks administration permission. The exact ruleset is documented but not applied. | High | Open. An administrator must apply `docs/GITHUB-BRANCH-PROTECTION.md`. |
| F-16 | No independent external audit. | Medium | Accepted by the founder as not required. This internal review is the substitute; residual risk is recorded. |
| F-17 | Launch bundle file names were not contained to the bundle. Absolute, parent-traversal and symlink-escape names could make the launcher hash or copy a file outside the bundle. | Medium | Fixed in `99f7253`: `bundleFile` rejects escaping paths before hashing, loading or copying; regression tests cover `../`, absolute, nested traversal and symlink escape. |
| F-18 | A launcher backup that included validator keys was created with default umask permissions, normally `0644`, so other local users could read it. | High | Fixed in `99f7253`: archives are created `0600` with the platform ACL helper, non-regular files are skipped, and the test checks both archive modes. |
| F-19 | Harness progress logs went to stdout, so the launch-simulation workflow's `launch-simulation.json` artifact was not valid JSON. | Medium | Fixed in `99f7253`: progress goes to stderr and stdout stays machine-readable. |
| F-20 | Devnet C13 always stopped two validators, so it only tested the one-third finality threshold for four-validator runs. | Medium | Fixed in `99f7253`: C13 stops `n - floor(2n/3)` equal-power validators and requires the chain to halt and then resume at the same app hash. |
| F-21 | A launch bundle's Ed25519 signature is verified with a key carried inside the bundle. It proves integrity, not founder authorization. | Medium | Fixed in `29689a1`/`6aab5af`: mainnet bundles are verified against a founder release trust set and threshold, a bundle-embedded key is not trusted by itself, and duplicate release-trust public keys are rejected. The original duplicate check compared base64 strings; the 2026-12-12 escrow/trust hardening follow-up compares decoded bytes and counts distinct public keys. The actual founder release keys and custody ceremony remain D9. |
| F-24 | Two release-trust key IDs sharing one public key could satisfy a multi-key threshold with one signature. | Medium | Partially fixed in `6aab5af`: duplicate public keys were rejected at decode time by comparing encoded strings. Non-canonical base64 could encode the same key, and verification counted key IDs. Fixed in the 2026-12-12 escrow/trust hardening follow-up: `DecodeReleaseTrust` compares decoded bytes and `ReleaseTrustSet.Verify` counts distinct raw public keys. Regression tests `TestReleaseTrustRejectsDuplicatePublicKeys` and `TestReleaseTrustVerifyCountsDistinctPublicKeys`. |
| F-25 | Governance approval was `map[string]bool`: a decision ID plus a self-supplied parameter hash was enough. An approved decision ID could enable arbitrary quorum, pass, veto and timelock values, and substitute an attacker treasury address. | High (activation-blocking) | Fixed in this change: the approval registry is immutable and each record binds the decision ID to a canonical hash of the exact parameters and treasury address. Genesis validation, state load, migration and committed invariants all compare against that approval. Regression tests cover mismatched parameters, treasury substitution, genesis, state load, v1 migration, runtime mutation and registry immutability. |
| F-26 | Checkpoint publisher trust counted distinct key IDs, not distinct public keys. One key registered under two IDs could satisfy a publisher threshold of two. | Medium | Fixed in this change: duplicate publisher public keys are rejected by `TrustPolicy.Validate`, with a regression test. Publisher threshold values and keys remain a D13 founder decision. This fix is limited to `checkpoint.TrustPolicy`; it is separate from the mainnet founder and release trust sets. |
| F-27 | The governance escrow was a normal liquid account with no transfer guard. Once governance is enabled, any funded user could send one base unit to the publicly derivable escrow address. The transfer passed `CheckTx` and `Execute`, then every node failed the exact escrow-balance invariant in `FinalizeBlock`, halting the chain permanently. | High latent; Critical on activation | Fixed in the 2026-12-12 escrow/trust hardening follow-up: `TxTransfer` and `TxClaim` reject the escrow destination; an approved treasury cannot equal the escrow address; genesis and persisted-state allocation validation reject the escrow address. Regression tests `TestGovernanceRejectsTransferToEscrow`, `TestGovernanceRejectsClaimToEscrow`, `TestGovernanceEscrowSurplusWouldHaltInvariants`, `TestGovernanceRejectsEscrowTreasury`, `TestGovernanceRejectsEscrowAllocation` and `TestGovernanceRejectsEscrowAllocationInCommittedState`. |
| F-28 | Mainnet founder authorization counted distinct key IDs. One public key registered under two IDs could satisfy a multi-key founder threshold. | Medium | Fixed in the 2026-12-12 escrow/trust hardening follow-up: `DecodeTrustSet` rejects duplicate raw public keys and `VerifyAuthorization` counts distinct raw public keys. Regression tests `TestDecodeTrustSetRejectsDuplicatePublicKeys` and `TestVerifyAuthorizationRejectsOneKeyUnderTwoIDs`. |
| F-29 | Release-trust duplicate detection compared base64 strings, so non-canonical encodings of one key bypassed it; verification also counted key IDs. | Medium | Fixed in the 2026-12-12 escrow/trust hardening follow-up: decode compares decoded bytes and verification counts distinct raw public keys. Regression tests `TestReleaseTrustRejectsDuplicatePublicKeys` and `TestReleaseTrustVerifyCountsDistinctPublicKeys`. |
| F-30 | The candidate status and internal review claimed duplicate-public-key rejection for the mainnet founder and release trust sets before the code covered it, and conflated that claim with the separate checkpoint publisher fix. | Medium (evidence integrity) | Corrected in the 2026-12-12 escrow/trust hardening follow-up. The checkpoint publisher duplicate-key fix (F-26) is separate from the mainnet founder (F-28) and release (F-29) trust sets. |
| F-31 | Mainnet genesis verification decoded `app_state` without checking for trailing JSON, and validator-set comparison did not reject duplicate genesis validator addresses or bind manifest operators to staking genesis. A genesis document could carry hidden trailing data, duplicate one validator and omit another, or describe a different operator than the bonded staking record. | Medium (defense in depth) | Fixed in the 2026-12-12 integration hardening follow-up: `ValidateGenesisDoc` rejects trailing `app_state`; `validateGenesisValidators` rejects duplicate and missing addresses; `validateValidators` compares decoded consensus keys and requires manifest operators to match staking genesis. Regression tests `TestValidateGenesisDocRejectsTrailingAppState`, `TestValidateGenesisValidatorsRejectsDuplicateAddress` and `TestValidateRejectsNonCanonicalDuplicateConsensusKey`. |
| F-22 | A crash after an unsigned signer reservation made the guard reject its own restart because the external device was one step behind. | Medium | Fixed in `29689a1`: an unsigned reservation may resume when the device is not ahead; a device ahead still indicates local rollback and is rejected. Test `TestGuardResumesUnsignedReservationWithExternalBehind`. |
| F-23 | The simulation fixture reused consensus keys above 255 validators, so a 1,000-validator run could not start. | Low (test only) | Fixed in `29689a1`: validator fixture keys are unique by index; `TestPoSSimulationLargeValidatorSet/1000_validators` passes. |

## 3. Verified properties (with evidence)

These are engineering checks, not a production security guarantee.

- **Supply and allocation.** `MaxSupply` is exactly 10,000,000,000 SVC with 8
  decimals. Treasury is 500,000,000 liquid; founder is 2,500,000,000 over 48
  tranches; other founders are 500,000,000 over 24 tranches; participation is
  6,500,000,000 locked. The four IDs, totals, kinds, tranche counts, unique
  addresses and sum are regression-locked in `node/internal/genesis` and
  `node/internal/ledger`. The mainnet manifest uses the same validator.
- **Staking parameter validation.** `ValidateStakingParams` rejects missing,
  zero, negative, out-of-range and inconsistent values. It has no default
  economic values. `max_validators` is explicit and has no hardcoded upper
  bound; PR #44 removes the separate fixed 100-validator genesis limit.
- **Consensus safety.** The guard uses a persisted monotonic
  `(height, round, step)` watermark, two-phase reservation and idempotent retry.
  It refuses equivocation and regression, verifies signatures, and rejects
  chain/key mismatches. Race tests cover concurrent same-watermark requests.
- **Replay protection.** Transactions bind chain ID, sender, nonce, type and
  payload. A stale nonce is rejected across nodes (devnet C14). A node refuses a
  chain-ID mismatch at start.
- **Light client.** Checkpoint pinning, genesis pinning, adjacent, full-chain
  and non-adjacent verification, wrong-pin, tampered-block, expired-trust and
  weak-trust rejection are covered. The trust level is now explicit.
- **Fuzz and simulation.** PR #45 adds deterministic PoS simulation (20 seeds,
  150 blocks), 64- and 200-validator sets, a deterministic 64-validator ×
  1000-block long run, and fuzz targets for transaction, state, genesis,
  manifest, trust-set, checkpoint and light-client policy decoding. The
  2026-12-11 GO pass ran 10 fuzz targets for 15 seconds each: 18,157,187
  executions, 0 failures. PR #44 adds the large-N staking/evidence tests.
- **Partition and recovery.** The devnet harness covers restart/catch-up,
  one-validator isolation/rejoin, an 8-validator netns run with 80 ms latency
  and 10% loss, and a liveness check that stops `n - floor(2n/3)` validators.
  A 5-minute, 6-validator soak completed 6 restarts and 4 partition/rejoin
  cycles, with all 7 nodes converging on one app hash. These are
  single-host/loopback or netns tests, not physical hosts.
- **Reproducibility and scanning.** `-trimpath`, `-buildvcs=false`,
  `CGO_ENABLED=0`, fixed `SOURCE_DATE_EPOCH`, byte-identical rebuild checks,
  `go mod verify` and `govulncheck` are in CI. A real release has not been cut.

## 4. Governance, upgrades and chain identity

- **Governance.** `node/internal/governance` implements strict parameter
  parsing with no defaults, tally and lifecycle. It is disabled and not wired
  into the ledger. Activating it requires D10/D12 values and a new genesis hash.
- **Upgrades.** State schema v2 adds unbonding creation heights. Migration is
  versioned, strict, deterministic, backs up the original and writes atomically.
  `state rollback` only writes a validated copy to a new path. After a validator
  signs a later height, rollback is unsafe; the documented action is
  forward-fix. There is no on-chain upgrade signalling or coordinated-upgrade
  protocol.
- **Chain identity.** No mainnet chain ID, network ID, genesis time, seed or
  validator set is chosen. The mainnet manifest rejects placeholders, devnet
  identities, loopback peers and missing founder authorization. The genesis
  hash is pinned out of band.
- **Replay.** The transaction signature domain includes the chain ID. Cross-node
  stale-nonce replay is tested. Governance transactions, if added, must reuse
  the same envelope and domain.
- **Light client.** The checkpoint hash is the root of trust. The trusting
  period, trust level and distribution method are caller-supplied; no default
  is approved. Only `svc-local-*` chains are accepted.

## 5. What would change the verdict

All of the following, with evidence, are required before any GO claim:

1. Founder decisions D2-D13: chain ID, genesis, staking/slashing/unbonding,
   fees/rewards, allocation addresses, custody, governance, seeds and
   activation authority.
2. A production HSM or remote signer with tested anti-rollback, backup, restore
   and rotation; no plaintext production key.
3. Six independent operators on distinct physical Windows 10/11 or Linux hosts,
   non-loopback addresses, partition/latency/loss/power-loss/disk-full drills,
   signed evidence and independent verification.
4. A public testnet exercise with real firewall/NAT, monitoring, incident
   response and DDoS behaviour.
5. Branch protection active with required checks, review and no force pushes.
6. A reproducible signed release with SBOM/checksums and dependency scan
   evidence.
7. Resolution of every open finding above, or an explicit founder acceptance of
   the residual risk.

Until then, the only defensible status is **NO-GO / fail-closed**.

## 6. 2026-12-11 mainnet GO pass

A fresh pass at `6aab5af` re-ran vet, unit, race, Rust, dependency and
repository checks; a 20-seed deterministic simulation; 64-, 200- and
1,000-validator sets; a 64-validator × 1000-block long run; an 8-validator
network-namespace devnet with 80 ms latency and 10% loss (16/16 criteria); a
5-minute 6-validator soak with 6 restarts and 4 partitions; the
launch/founder-failover simulation (8/8 checks); and 10 fuzz targets for
10 seconds each (3,088,477 executions, 0 failures). All passed. Evidence is in
`docs/evidence/2026-12-11-mainnet-go-final/`.

Draft PR #43 (Windows GUI/service preview, head `c0265f4`) was inspected. The
integrated branch `efafe4a` adds per-user pipe ACLs and its Windows module
passes vet, amd64/arm64 cross-builds and race tests. It was not merged into this
hardening change: it remains draft, has no physical Windows GUI/service run,
and is outside the release-trust/signer scope. Main already carries the Linux
and Windows validator packages and launcher scripts; PR #43 is the optional GUI
preview.

The verdict is unchanged: **MAINNET NO-GO**. The hardening passes fixed F-17 to
F-30 in software. F-27 is latent while the production approval registry is
empty; it would become Critical on governance activation. The blocking failures
are F-13/F-14 (no physical multi-host or public operations), F-15 (branch
protection inactive), F-07 (no physical HSM/TPM/KMS validation), F-21's founder
key custody (D9), F-09 (governance activation unapproved), and founder decisions
D1–D13. None of these can be resolved by inventing parameters or by another
single-host simulation.

## 7. 2026-12-12 independent review follow-up

Two fresh-context independent review conversations were run after the internal
F-17 to F-30 pass. They are recorded in
`docs/evidence/2026-12-12-independent-review/`.

Review 1 at integrated head `00a6ce1` confirmed H-1, P-1 and P-2 fixed and the
checkpoint publisher duplicate-key fix real. It returned REQUEST CHANGES for:

- **N-1 (Medium).** `validateSlashDestination` accepted
  `treasury:<governance escrow>` as the staking slash destination. A later slash
  credited the escrow without a matching deposit, so
  `GovernanceState.CheckInvariants` failed in `FinalizeBlock` and every node
  halted. This is latent while governance is disabled but would be
  deterministic after activation.
- **N-2 (Low).** `DecodeSignedTx` used `json.Decoder.More()`, which accepted a
  trailing `]` or `}`. It now requires a second decode to return `io.EOF`.
- **N-3 (Low).** Devnet `genesis.Validate` did not bind the genesis time or
  reject duplicate/missing validators, and `genesis.AppState` accepted trailing
  bytes. The `Validate`/`AppState` parts are fixed; `app.InitChain` still does
  not bind `req.Time` or `req.Validators`, which is a defense-in-depth residual
  because the supported `svc-node start` path validates the file first.
- **N-4 (Low, founder decision).** The manifest accepts any positive vesting
  interval, while the genesis verifier requires exactly 30 days. A founder
  choice of 28, 29 or 31 days cannot pass `verify-genesis` without a code
  change. This fails closed; no value was chosen.
- **N-5 (Low, evidence).** The integration hardening bundle records a PR #58
  branch commit rather than the integration commit. The node tree is identical;
  the traceability file now records both heads and this distinction.
- **N-6 (Low/Medium, release process).** The Windows preview is a separate Go
  module, is not covered by the root `go test ./...`, is not in the required
  checks, is unsigned and its pipe grants interactive-user access. Mainnet is
  rejected by the preview. Do not promote it without required checks, signing
  and reproducibility.

Review 2 at PR #58 head `53bbe97` verified N-1, N-2 and the `genesis.Validate`
part of N-3 fixed, found no regressions in the touched paths, and returned
APPROVE. It confirmed N-4, N-5 and N-6 remain open and did not require a founder
value.

Regression tests: `TestGovernanceRejectsEscrowSlashDestination`,
`TestDecodeRejectsTrailingData`, `TestValidateRejectsDuplicateGenesisValidator`,
`TestValidateBindsGenesisTimeAndAppStateTrailingData`. Evidence:
`docs/evidence/2026-12-12-independent-review-followup/`.

The independent review is complete for the software candidate, but it is a
simulation review, not a signed third-party audit. MAINNET remains **NO-GO**.
Physical multi-host, power-loss, disk-full, firewall/NAT, DDoS, public-testnet,
HSM/TPM/KMS custody, branch protection, governance activation and the physical
six-validator test remain outstanding.
