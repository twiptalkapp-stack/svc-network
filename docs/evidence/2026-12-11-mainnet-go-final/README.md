# Mainnet GO engineering pass — 2026-12-11 (final)

This directory records the final engineering pass on
`twiptalkapp-stack/svc-network`. It contains code fixes, reproducible
simulation and single-host runtime evidence. It is **not** a mainnet launch,
does not contain production secrets or a live value-bearing genesis, and does
not activate any network.

- Code commit: `6aab5af60f61652525b2f7fffab3b9b57500c5e8` (`fix/mainnet-go-final`,
  based on `dc7c1cf` / `99f7253` on top of `main` at `de9ca75`)
- Base hardening commit: `29689a1`. `git diff 29689a1 6aab5af -- node`
  shows only the duplicate-public-key trust check and its test.
- Working tree during devnet and soak runs: clean (`git_dirty=false`)
- Host: one Linux x64 machine, network namespaces and loopback only
- Toolchain: Go 1.26.12, Rust/cargo 1.85.1, Python 3.13.15
- CometBFT module v0.38.27

## Correction (2026-12-12)

The release-trust statement below was accurate only for byte-identical base64
strings. Non-canonical base64 encodings of the same public key bypassed the
duplicate check, and verification counted key IDs rather than distinct keys.
This is fixed in the 2026-12-12 escrow/trust hardening follow-up
(`docs/evidence/2026-12-12-escrow-and-trust-hardening/`): decode compares
decoded bytes and verification counts distinct raw public keys. The checkpoint
publisher duplicate-key fix is a separate trust set and is not affected.

## 1. Fixes in this pass

1. **Founder release trust.** Mainnet launch bundles are verified against a
   founder-approved release trust set and threshold. A signature made with a
   key embedded in the bundle no longer proves authorization by itself. Two
   trust entries that share one public key are rejected so one signature cannot
   satisfy a multi-key threshold.
   `svc-launcher verify --trust` loads the trust set; mainnet `verify` without
   one fails closed. Duplicate signatures from one key count once.
2. **Production signer boundary.** Added an HTTPS remote signer and a
   command-backed HSM/TPM/KMS adapter. Both return a public key and an
   independent watermark. The guard requires the watermark to match the local
   state, rejects a device that is ahead (local rollback), and verifies the
   returned signature and the advanced watermark.
3. **Crash-safe reservation.** A process that crashes after an unsigned
   watermark reservation can restart when the external device is one step
   behind. A device that is ahead still indicates local rollback and is
   rejected. Regression test:
   `TestGuardResumesUnsignedReservationWithExternalBehind`.
4. **Mainnet manifest policy.** `external_watermark` is required, the file
   signer is rejected, signer modes are limited to `hsm|remote|tpm|kms`, remote
   endpoints must be bare HTTPS URLs on non-loopback hosts, and an optional
   command must be an absolute path.
5. **Large-N simulation.** The deterministic simulation now covers 64, 200 and
   1,000 validators. The fixture previously reused consensus keys above 255
   validators; keys are now unique by index.
6. **Docs.** `docs/PRODUCTION-SIGNER.md`, `docs/MAINNET-MANIFEST.md`,
   `docs/MAINNET-LAUNCH.md`, `docs/INTERNAL-ADVERSARIAL-REVIEW.md`,
   `docs/MAINNET-CANDIDATE-STATUS.md` and `docs/STATUS.md` describe the new
   trust and signer boundary and keep the remaining gates open.

## 2. Verification results

| Check | Command | Result | Artifact |
|---|---|---|---|
| Go vet | `cd node && go vet ./...` | exit 0 | `go-vet.txt` |
| Go tests | `go test ./... -count=1` | all packages pass | `go-test.txt` |
| Go race | `go test ./... -race -count=1` | all packages pass | `go-race.txt` |
| Rust tests | `cargo test --locked --all-targets` | 22 unit + 14 CLI tests pass | `rust-test.txt` |
| Dependency scan | `govulncheck ./...` | 0 called vulnerabilities | `govulncheck.txt` |
| Repository safety | `bash scripts/check-repo-safety.sh` | all 6 checks pass | `repo-safety.txt` |
| Evidence checksums | `python3 scripts/check-evidence.py` | 187 verified, 4 external, 0 failed | `evidence-check.txt` |
| Windows cross-build | `GOOS=windows GOARCH=amd64/arm64 go build ./...` | exit 0 | `windows-cross-build.txt` |
| Package reproducibility | `./scripts/test-reproducible-package.sh linux/amd64` and `windows/amd64` | both byte-identical | `package-reproducibility.txt` |
| Mainnet fail-closed | `svc-node mainnet template`; mainnet/trust/signer tests | exit 0, REQUIRED placeholders only | `mainnet-fail-closed.txt` |
| Signer/trust tests | signer, manifest, launch, CLI | all pass | `signer-trust.txt` |
| Tokenomics tests | supply, allocation, tranches, conservation | all pass | `tokenomics.txt` |
| Light-client tests | checkpoint and adversarial policy | all pass | `lightclient-adversarial.txt` |

## 3. Simulation evidence

These runs are deterministic or single-host. They are not physical multi-host
evidence.

### Deterministic PoS simulation

`go test ./internal/ledger -run 'TestDeterministicPoSSimulation|TestPoSSimulationLargeValidatorSet|TestSimulation|TestAcceleratedPoSSimulationLongRun' -v -count=1`

- 20 seeds × 150 blocks, each run twice, identical state hashes.
- 64-, 200- and 1,000-validator sets, each run twice, identical state hashes.
- 64 validators × 1,000 blocks, run twice, identical state hashes (14.0 s).
- Malicious transaction rejection, one-time equivocation slashing, state
  round-trip and deterministic migration pass.
- Artifact: `simulation.txt`.

### Fuzz campaign

`FUZZTIME=10s ./scripts/sim/run-simulations.sh docs/evidence/2026-12-11-mainnet-go-final`

- 10 targets: signed transactions, state decode, state migration, staking
  params, vesting, genesis app state, mainnet manifest, trust set, checkpoint
  and light-client policy.
- 3,088,477 executions, 0 failures. Seed corpus run passes.
- Artifacts: `fuzz-*.txt`, `fuzz-seeds.txt`, `SHA256SUMS`.

### Eight-validator devnet with latency and loss

```
python3 scripts/devnet/run_devnet.py --validators 8 --full-nodes 1 \
  --network-mode netns --latency-ms 80 --loss-percent 10 \
  --workdir /tmp/svc-final-devnet8 --json-out /tmp/svc-final-devnet8.json
```

- 8 validators + 1 full node, Linux network namespaces, 80 ms delay and 10%
  loss on one validator.
- 16 of 16 criteria pass in 62.9 s, `repo_commit=6aab5af`, `git_dirty=false`.
- C4: 8 of 8 validators signed, 80/80 power.
- C9: one validator isolated, majority finalised, rejoin to the same app hash.
- C13: stopping `v5`, `v6`, `v7` (5 of 8 remaining) halted finality at height
  38; the chain resumed at height 39 when they returned.
- C16: impaired validator kept up under 80 ms/10% loss; all 9 nodes recovered
  to the same state.
- Artifacts: `devnet-8-latency-loss.json`, `devnet-8-latency-loss.log`.

### Five-minute six-validator soak with restarts and partitions

```
python3 scripts/soak/run_soak.py --validators 6 --minutes 5 \
  --sample-interval 5 --restart-every 45 --partition-every 60 \
  --workdir /tmp/svc-final-soak6 --json-out /tmp/svc-final-soak6.json
```

- 6 validators + 1 full node, 5 minutes, 52 samples.
- 6 restarts and 4 partition/rejoin cycles completed.
- Maximum observed height 331; at the final sample all 7 nodes reported the
  same app hash `050F4A693CEFCEB676F40D652766AC113D08D95F65AEF6C199C4EE0EC39D3D6F`
  at heights 337-338.
- 0 failures. `multi_host=false`.
- Artifacts: `soak-6-5min.json`, `soak-6-5min.log`.

### Launch and founder-laptop failover simulation

`python3 scripts/launch/simulate_launch.py`

- 8 of 8 checks pass: bundle verify, public-only handoff, bootstrap waits for
  quorum, single bootstrap has no finality, four-node finality, founder laptop
  loss, founder restart convergence, and backup excludes secrets.
- Loopback only. It does not prove physical host failure or multi-host
  operation.
- Artifacts: `launch-simulation.json`, `launch-simulation.log`.

## 4. Windows and PR #43

Main carries the Linux and Windows validator packages and launcher scripts.
Draft PR #43 (`feature/windows-validator-gui-preview`, head `c0265f4`) is the
optional Windows GUI/service preview. The integrated branch `efafe4a` adds
per-user pipe ACLs; its `windows/` module passes vet, amd64/arm64 cross-builds
and race tests. It was not merged into this hardening branch because it remains
draft, has no physical Windows GUI/service run, and is outside the
release-trust/signer scope. The founder-reported physical Windows laptop run in
`docs/evidence/2026-12-09-windows-physical-laptop/` remains single-host
evidence.

## 5. New adversarial findings

| ID | Finding | Severity | Status |
|---|---|---|---|
| F-21 | A bundle's Ed25519 signature was verified with a key carried inside the bundle. | Medium | Fixed in `6aab5af`: founder release trust set and threshold; bundle key is not self-trusting. Founder key custody remains D9. |
| F-22 | A crash after an unsigned signer reservation made the guard reject its own restart. | Medium | Fixed in `6aab5af`; device-ahead rollback is still rejected. |
| F-23 | Simulation fixture consensus keys collided above 255 validators. | Low (test only) | Fixed in `6aab5af`; 1,000-validator case passes. |
| F-05/F-06/F-07 | File signer plaintext key, snapshot rollback, no physical HSM/TPM/KMS. | High/Critical | Code mitigated: file signer rejected for mainnet, external watermark required, remote/command adapters added. Physical device validation remains open. |

## 6. Decision: MAINNET NO-GO

The engineering work in this branch passes every check that can run on one
host. That is not enough to activate mainnet. The specific blocking failures
are:

1. **No physical multi-host evidence (F-13/F-14).** Six independent operators
   on distinct physical hosts, with power loss, disk-full, firewall/NAT, DDoS
   and incident drills, have not run. The devnet and soak above use Linux
   network namespaces on one machine.
2. **No physically tested production signer (F-07).** Remote and command
   adapters exist, but no HSM, TPM, KMS or vendor helper was exercised, and no
   device anti-rollback behaviour was proven.
3. **Founder decisions D1–D13 remain unresolved.** Chain ID, network ID,
   genesis time/hash, allocation addresses, staking/slashing/unbonding,
   rewards/fees, custody, governance, seeds and activation authority are not
   chosen. This pass did not invent them.
4. **Release trust keys are not chosen (D9).** The verification code is in
   place; the founder release keys, threshold and custody ceremony are not.
5. **Branch protection is not active (F-15).** Required checks and review are
   not enforced on `main`.
6. **Governance is not ledger-integrated (F-09),** and no independent external
   audit was performed (F-16, accepted residual risk).

No production secret, live value-bearing genesis, deployment or mainnet
activation was created. The correct decision is **MAINNET NO-GO, fail-closed**.
