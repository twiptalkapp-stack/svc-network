# Mainnet candidate status and GO/NO-GO

Date: 2026-12-10
Branch: `fix/pos-unbonding-evidence-window`
Base: `main` at `ebdb0d4`
Head: local commits `a42c7d1`, `757d987`, `cc6fd63`, `96aaa3c` plus this
document's commit

## 2026-12-12 update (current baseline)

Current `main` is `302a1d0e741277706c35633ef7961db37c446154` (PR #54 merge).
The verdict below is unchanged: **NO-GO for mainnet**. This section supersedes
the old branch/head metadata for current status only; the historical snapshot
is kept below.

Current engineering advances, none of which activate mainnet:

- The Low N-3 residual is closed in the local follow-up chain through
  `282dac9` (`a7f77e5` -> `786e14c` -> `bbbac5c` -> `282dac9`):
  `App.InitChain` binds the ABCI genesis time and validator set, and rejects
  `InitialHeight != 1`. Fresh-context independent reviews approved `a7f77e5`,
  `786e14c`, `bbbac5c` and `282dac9`. The branch is published as PR #59; the
  exact head `45eeb9c` passed all five workflows and 19/19 check-runs. Evidence:
  `docs/evidence/2026-12-12-initchain-binding/` and
  `docs/evidence/2026-12-12-mainnet-s21-s25/`.
- The launch-minimum A/B assessment and the canonical 25-gate software
  register are in `docs/MAINNET-LAUNCH-MINIMUM.md` and
  `docs/MAINNET-GO-GATE-CHECKLIST.md`. The software readiness is now
  25/25 = 100.0%. S21-S24 (mainnet start path, genesis builder,
  fee/spam-resistance enforcement and consensus-parameter binding) are
  implemented, independently reviewed and exact-head CI verified at `45eeb9c`;
  S25 evidence closeout is complete. This closes the software denominator, not
  the launch: founder, physical, administrative, external and operational gates
  remain open, so mainnet is still NO-GO.
- Governance ledger state, transaction, deposit escrow, bonded-stake snapshot,
  tally, timelock and text-proposal execution path implemented behind an empty
  approval registry. Genesis, state load, migration and invariants reject
  `enabled=true` without an approval that binds the exact parameters and
  treasury address.
- Light-client verification requires an explicit checkpoint maximum age and
  supports an explicit publisher threshold with detached Ed25519 signatures.
  Stale, weak-trust, wrong-pin and tampered-checkpoint cases are tested.
- Both fixed-30-day and calendar-month UTC vesting schedules are computed and
  tested; no rule is selected.
- Post-quantum evaluation and a phased migration plan exist, plus an isolated
  algorithm registry. No PQ code is wired into consensus, ledger or wallets.
- Branch protection remains blocked by missing repository admin permission;
  raw evidence and exact administrator steps are in
  `docs/evidence/2026-12-12-branch-protection/`.

Focused PRs with their own evidence:

- PR #44 (merged): removes the fixed 100-validator genesis ceiling and adds
  total voting-power and committed-invariant checks.
- PR #45 (merged): deterministic PoS simulation, large-N coverage and fuzz
  targets.
- PR #46 (merged): signer signature verification and key-custody hardening.
- PR #47 (merged): rejects non-monthly mainnet vesting cadence (exact month
  rule remains a founder decision).
- PR #48 (merged): requires an explicit light-client trust level no weaker
  than 1/3.
- PR #49 (merged): internal adversarial and post-quantum readiness review
  (NO-GO).
- PR #50 (merged): Windows 10/11 and six-independent-operator kits, operations
  matrix, canonical register refresh, and branch-protection evidence.
- PR #51 (merged): local-first launch bundle, Windows/Linux bootstrap wrappers,
  manifest-bound genesis verification and founder-failover simulation.
- PR #52 (merged): records the merged launcher and mainnet genesis binding.
- PR #53 (merged): release trust threshold, signer custody hardening and NO-GO
  evidence.
- PR #54 (merged): governance disabled ledger gate, decision packages,
  checkpoint freshness/publisher policy, vesting comparison and PQ registry.
- Mainnet GO engineering pass (`99f7253`): launch bundle path containment,
  `0600` backups, stderr-only harness logs and scale-safe C13; full evidence in
  `docs/evidence/2026-12-11-mainnet-go-hardening/`. Verdict remains NO-GO.
- Final hardening candidate (`6aab5af`): founder release trust threshold for
  mainnet bundles, HTTPS remote and command-backed HSM/TPM/KMS signer adapters,
  external-watermark rollback checks, 1,000-validator deterministic simulation
  and a crash-safe unsigned signer reservation. Fresh evidence in
  `docs/evidence/2026-12-11-mainnet-go-final/`: 16/16 devnet criteria, 5-minute
  soak with 6 restarts and 4 partitions, 8/8 launch checks, 3,088,525 fuzz
  executions and all Go/Rust/race/vet checks pass. Verdict remains NO-GO.

Still blocking GO: founder decisions D1-D13, a physically tested HSM/TPM/KMS or
remote signer with anti-rollback, six distinct physical hosts with independent
operators, public testnet operations, an active branch-protection ruleset, an
anchored signed release and independent verification. Branch protection is
**not active**; the automation token receives HTTP 403 and the ruleset list is
empty.

The old line "No GitHub Actions ... was invoked" describes the historical
snapshot below, not the current PRs. Current PRs use CI and their check results
are linked from each PR.

## 2026-12-13 update (policy and proposal only)

- F1 decisions 1 and 2 are recorded as **policy only**:
  `F1-D1-2026-12-13` approves four separate allocation addresses with
  independent custody; `F1-D2-2026-12-13` approves four separate wallets and
  custody authorities, including an intended 2-of-3 treasury arrangement.
  Actual public keys/addresses, named custodians/providers, the 2-of-3
  technical and security validation, the address-format protocol review, the
  network ID and the genesis time/file/hash remain open. F1 is still
  **BLOCKED**.
- `docs/F2-STAKING-DECISION-PACKAGE.md` records a proposal-only numeric staking
  package and a structural blocker: the manifest requires unique operator
  addresses, while staking genesis requires every operator to have a liquid
  allocation; only treasury is liquid. The founder recorded the structural
  choice as A2 on 2026-12-13; F2 is still **BLOCKED** pending numeric approval,
  validator identities and implementation authorization.
- `docs/evidence/2026-12-13-f2-proposal-verification/` verifies every proposed
  numeric value against the implementation and tests and confirms the
  structural blocker. It recommends option A2 (treasury-funded, treasury-owned
  self-bond) as the structural direction, but records no approval. F2 remains
  **BLOCKED**.
- `docs/evidence/2026-12-13-f2-decision-1-a2/DECISION.md` records the founder's
  2026-12-13 Decision 1 = A2 as policy only. It authorizes no implementation,
  numeric value, validator identity, key, genesis, signature, deployment or
  launch. F2 remains **BLOCKED**.
- `docs/evidence/2026-12-13-f2-decision-1-a2/A2-DESIGN-REVIEW.md` records two
  internal fresh-context reviews. Both conclude A2 is **not safe to implement
  now**; conditions include treasury key control, operator accountability,
  owner-keyed unbond/refund/reward/unjail authority, schema/migration, signing
  binding and the required tests. The reviews are internal, not an external
  audit; E2 remains open. F2 remains **BLOCKED**.
- `docs/evidence/2026-12-13-f2-decision-1-a2/next-decision-2.md` presents the
  next numeric decision: four or six initial validators at 25M SVC each
  (100M or 150M budget). The arithmetic is verified against the implementation;
  no value is approved.
- The four PR workflows now also run for `pull_request` events targeting
  `integration/**` and `readiness/**`, in addition to `main`. Required checks
  and the disabled ruleset `29397647` were not changed. Stacked PRs whose base
  is another feature branch still need `workflow_dispatch` or owner-approved
  retargeting.
- No mainnet genesis, production key/seed, signature, release artifact,
  deployment, public endpoint or network activation was created.

## Verdict

**NO-GO for mainnet.** SVC is not a minimum-safe-mainnet candidate yet. The
remaining gates require an independent auditor, real HSM or remote-signer
hardware, distinct physical machines for the founder-approved active set (at
least four), founder decisions and real-world network operations. None of those
can be satisfied by code or local tests.

**GO for a private validator rehearsal**, using the devnet profile and the file
signer, following `docs/SIX-VALIDATOR-LAN-RUNBOOK.md`. Six laptops is the
recommended rehearsal size, not a protocol requirement. The one-fault-tolerance
floor is four validators under the more-than-two-thirds quorum rule; adapt the
rehearsal to the founder-approved active-set size. That rehearsal is still a
disposable test network, not a public testnet or mainnet.

The devnet-only startup refusal was replaced by a gated mainnet candidate
start path. A mainnet home still cannot start without both `--ack-mainnet` and
a pinned manifest digest. `svc-node start --check-only` (and the same flag on
`abci`) runs every one of those checks and prints the resolved identity without
starting anything, so an operator can rehearse a mainnet start on the real home
without a CometBFT binary or a running chain. The start gate also refuses an
app state file whose chain ID, network ID or profile belongs to a different
chain, because `InitChain` only runs on an empty state and a restored backup
would otherwise be applied to foreign state. The Mainnet chain ID `svc-mainnet-1` is approved as a
founder decision, but no mainnet genesis, network ID, seed, validator set or
economic parameter was created or activated.

## Local-first launch architecture (2026-12-11)

The founder-laptop launch path is implemented and exercised in local
simulation. `svc-launcher` verifies a launch bundle (genesis, binaries, chain
identity, optional Ed25519 signature), prepares a local node home from a
public handoff, refuses mainnet preparation until a founder-authorized signed
bundle exists, and creates backups that exclude keys by default. A local
four-validator run proves that a bootstrap node cannot finalise alone, three
independent validators can join from handoffs, and the remaining three keep
finalising after the founder node is stopped. The founder node catches up to
the same app hash when restarted. See `docs/MAINNET-LAUNCH.md` and
`docs/evidence/2026-12-11-launch-simulation/`.

This is not a mainnet activation and does not replace the physical Windows
multi-laptop gate. The founder chain identity, allocation custody, staking
parameters, signing key, public seeds and explicit activation authorization
remain required.

## Implemented and locally verified

| Change | Evidence |
|---|---|
| Evidence slashing follows stake into unbonding entries created at or after the infraction height | `TestUnbondingStakeIsSlashedForEvidence`, `TestUnbondingCreatedBeforeInfractionIsNotSlashed` |
| Future, expired and unknown-validator evidence is rejected and not recorded, so it cannot mask valid evidence | `TestExpiredEvidenceIsRejectedAndNotRecorded`, `TestFutureEvidenceIsRejected`, `TestEvidenceForUnknownValidatorIsRejectedAndNotRecorded` |
| `evidence_max_age_seconds` is required and cannot exceed `unbonding_seconds` | staking parameter tests |
| Schema v2 adds unbonding creation heights, with a deterministic migration, backup and atomic write | `go test ./internal/ledger -run 'Migrate|Restore'` |
| State restore is a validated copy to a new path; live state is never overwritten | `TestRestore*` |
| Guarded signer boundary with a monotonic watermark, two-phase reservation and idempotent retry | `go test ./internal/signer -race` |
| CometBFT `privval` adapter signs canonical vote and proposal bytes | `privval_test.go` |
| A mainnet launch genesis must match the approved manifest exactly; drift in allocations, supply, staking or validator power is rejected | `TestValidateGenesisDocRejectsAllocationDrift`, `svc-node mainnet verify-genesis` |
| `svc-node signer status/serve` works end to end with a throwaway local key | manual local CLI run, state file mode 0600 |
| Fail-closed mainnet manifest with placeholder rejection, approved economics, validator/signer/peer checks and deterministic digest | `go test ./internal/mainnet` |
| Ed25519 founder authorization threshold; duplicate key IDs, signatures and public keys count once | `TestVerifyAuthorizationThreshold`, `TestVerifyAuthorizationRejectsOneKeyUnderTwoIDs`, `TestDecodeTrustSetRejectsDuplicatePublicKeys` |
| Encoded transaction limit of 64 KiB enforced before JSON decode in `CheckTx` and `FinalizeBlock` | `TestOversizedTransactionIsRejected` |
| Bounded RPC, mempool and P2P defaults in generated config | `TestInitCreatesSecureHome` |
| Multihost evidence verifier rejects orchestration-only, loopback, duplicate-machine, duplicate-operator, key-transfer, missing-restart and clock-skew evidence | `python3 -m unittest scripts/multihost/test_verify_evidence.py` |
| Secret-free audit package builder uses tracked files only and refuses tracked key-like names | manual local build, 311 files, no sensitive names |
| Six-laptop runbook and upgrade/rollback boundaries | docs only; not executed |

Local commands run:

```bash
cd node
go build ./...
go vet ./...
go test ./... -count=1
go test ./internal/signer -race -count=1
cd ..
bash scripts/check-repo-safety.sh
python3 -m unittest scripts/multihost/test_verify_evidence.py
```

All passed at the head commit. Logs are in the conversation record, not committed
as evidence files.

## Prepared but needs physical or external validation

- Six-validator physical run: `docs/SIX-VALIDATOR-LAN-RUNBOOK.md`. The harness,
  evidence verifier and acceptance criteria exist. No six-laptop run happened.
- HSM or remote signer: HTTPS remote and command-backed HSM/TPM/KMS adapters
  exist and enforce an external watermark. No physical device, vendor helper or
  anti-rollback hardware was tested. `docs/PRODUCTION-SIGNER.md` labels
  physical hardware validation as external.
- Independent review: `docs/AUDIT-PACKAGE.md` and
  `scripts/audit/make-audit-package.sh` prepare a package. No auditor is engaged
  and no package was transmitted.
- Partition, power loss, disk-full and clock-skew drills are described but not
  executed on physical hosts.

## Blocked by founder decision

No value below is chosen by this work. The decision register remains open.

- Network ID (D7); the Mainnet chain ID `svc-mainnet-1` is approved.
- Genesis time and the genesis file/hash (D7).
- Validator identities, count and operator separation (D2, D7).
- Staking parameters: minimums, commission bounds, epoch length, active-set cap
  (D2).
- Slash fractions, jail duration, evidence window and slash destination (D3).
- Unbonding period and redelegation policy (D4).
- Reward source and inflation policy (D5).
- Fees (D6).
- Genesis allocation addresses and custody (D8).
- Signer custody model, backups, holders and rotation policy (D9).
- Governance rules and treasury/participation authority (D10, D12).
- Seed and peer identities (D11).
- Activation authorization and the founder trust set (D7, D10).

One structural finding from the manifest validator: only the treasury bucket is
liquid at genesis. A multi-validator genesis therefore needs an explicit founder
decision on how operator self-bonds are funded. The code does not split the
treasury or participation bucket.

## Blocked by independent auditor or external hardware

- Independent security review of the consensus, slashing, staking and signer
  paths.
- Real HSM or remote-signer integration, with attestation and a tested
  anti-rollback mechanism.
- Physical validator rehearsal at the founder-approved active-set size (six
  laptops recommended), with distinct machine identities, non-loopback
  addresses, separate operators and signed attestation.
- Public testnet operations: firewall/NAT, cross-site latency, monitoring,
  incident response and DDoS behaviour.

## Unresolved consensus-critical questions

These are blockers, not passing tests:

1. The v1 to v2 migration marks unknown unbonding creation heights as height 1.
   That is conservative for evidence but can over-slash old stake. A production
   upgrade must run with staking disabled or with an approved snapshot.
2. `evidenceFrom` only forwards CometBFT duplicate-vote evidence. Light-client
   attack evidence is ignored. Whether that is acceptable is a decision, not a
   settled safety property.
3. Slashing a validator that has fully unbonded depends on the validator entry
   remaining in the registry. The current code does not delete entries, but this
   must be preserved by any future pruning change and reviewed.
4. Reward conservation under simultaneous delegation, commission, slashing and
   unbonding has unit coverage but no independent review.
5. Signer watermark rollback (VM snapshot restore) is mitigated in code by
   requiring an external signer watermark, but the physical device's
   anti-rollback behaviour is unproven. Only a tested HSM/TPM/KMS or an
   independent append-only record removes this risk.
6. No validator key rotation transaction exists.

## No-spend and CI status (2026-12-13)

The 2026-12-10 local assessment did not use a paid service, auditor, cloud VM,
hosted build or CI. That historical statement is preserved here for the earlier
snapshot. On 2026-12-13, repository CI was used on the readiness branch:

- `devnet` push run `49092187224` — success, including secret/safety scan, unit
  tests, devnet, key-custody, light-client and package jobs.
- `ops-alerts` push run `49092187242` — success.
- `simulation` workflow_dispatch run `49092189991` — success.
- `launch-simulation` workflow_dispatch run `49092191956` — success.

No paid service, external auditor or cloud VM was used. No key, secret, user
data or audit material was transmitted. Documentation and evidence were
committed to the repository; no production key, seed, address, genesis or
signature was created. No merge, deployment, release, network activation or
real-value transaction was performed. No key was created outside throwaway
local test homes, and those were deleted.

## Next actions, in order

1. Founder fills the decision register and the mainnet manifest template.
2. Founder records F2 Decision 2 (initial validator count and self-bond
   budget) and approves the A2 preconditions; A2 is already recorded as policy
   only.
3. Run the physical validator rehearsal at the founder-approved size (six
   laptops recommended) and commit verified evidence.
4. Engage an independent reviewer using the prepared package (separate budget
   and consent decision).
5. Integrate a real HSM or remote signer and rehearse backup, restore and
   rotation.
6. Re-run this assessment. Only then can the verdict move from NO-GO.
