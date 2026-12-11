# Mainnet GO engineering pass — 2026-12-11

This directory records one engineering and review pass on
`twiptalkapp-stack/svc-network`. It is evidence about a local, disposable
devnet, not a mainnet launch. The decision at the end is **NO-GO** because
production decisions and physical multi-host evidence are still missing.

- Code commit: `99f7253ee3cb3ab78ab38a895aa0c11f66a337c8`
- Parent: `de9ca75` (merge of PR #52 on `main`)
- Working tree during every run: clean (`git_dirty=0`)
- Host: one Linux x64 machine, 4 CPUs, network namespaces and loopback only
- Toolchain: Go 1.26.12, Rust/cargo 1.100.1, Python 3.13.15
- CometBFT module v0.38.27, harness binary reports 0.38.26

## 1. Fixes in this pass

1. **Launch bundle path containment.** `VerifyBundle` and `Prepare` joined
   bundle-supplied file names directly. A bundle could name an absolute path, a
   `../` path or a symlink that escaped the bundle and make the launcher hash or
   copy a file outside it. `bundleFile` now rejects absolute, parent-traversal
   and symlink-escape paths before hashing, loading or copying. Regression tests
   cover `../`, `/etc/passwd`, `sub/../../` and a symlink escape.
2. **Backup permissions.** `svc-launcher backup --include-secrets` created the
   zip with the process umask, normally `0644`, so a backup containing validator
   keys was readable by other local users. The archive is now created `0600`
   (with the platform ACL helper) and non-regular files are skipped. The test
   checks both the secret and non-secret archives.
3. **Scale-safe liveness criterion.** Devnet criterion C13 always stopped two
   validators. That is correct for four validators but wrong for any other
   count: with eight, six survivors still have more than two-thirds and should
   keep finalising. C13 now stops `n - floor(2n/3)` equal-power validators and
   requires finality to halt, then requires the same app hash after restart.
4. **Valid JSON evidence.** The shared harness logged build progress to stdout.
   The launch-simulation workflow redirects stdout to `launch-simulation.json`,
   so the uploaded artifact was not valid JSON. Progress now goes to stderr.

## 2. Verification results

| Check | Command | Result | Artifact |
|---|---|---|---|
| Go vet | `cd node && go vet ./...` | exit 0 | `go-vet.txt` |
| Go tests | `go test ./... -count=1` | 14 packages pass, 2 have no tests, exit 0 | `go-test.txt` |
| Go race | `go test ./... -race -count=1` | 14 packages pass, exit 0 | `go-race.txt` |
| Rust tests | `cargo test --locked --all-targets` | 22 unit + 14 CLI tests pass, exit 0 | `rust-test.txt` |
| Dependency scan | `govulncheck ./...` | 0 called vulnerabilities; 2 in required modules are not called | `govulncheck.txt` |
| Repository safety | `bash scripts/check-repo-safety.sh` | all 6 checks pass | `repo-safety.txt` |
| Evidence checksums | `python3 scripts/check-evidence.py` | 121 verified, 4 external, 0 failed | `evidence-check.txt` |

## 3. Simulation and devnet evidence

These runs are **simulation or single-host kernel isolation**. They are not
physical multi-host evidence.

### Deterministic PoS simulation

`go test ./internal/ledger -run 'TestDeterministicPoSSimulation|TestPoSSimulationLargeValidatorSet|TestSimulation|TestAcceleratedPoSSimulationLongRun' -v`

- 20 seeds × 150 blocks, all pass (`TestDeterministicPoSSimulation`).
- 64-validator and 200-validator sets pass (`TestPoSSimulationLargeValidatorSet`).
- 64 validators × 1000 blocks run twice with the same result
  (`TestAcceleratedPoSSimulationLongRun`, 16.2 s).
- Malicious transactions, one-time equivocation slashing, state round-trip and
  deterministic state migration pass.
- Artifact: `simulation-large-n.txt`.

### Eight-validator devnet with latency and loss

```
python3 scripts/devnet/run_devnet.py --validators 8 --full-nodes 1 \
  --network-mode netns --latency-ms 80 --loss-percent 10 \
  --workdir /tmp/devnet-ev2 --json-out devnet-8-latency-loss.json
```

- 8 validators + 1 full node, Linux network namespaces, 80 ms delay and 10%
  loss on one validator.
- 16 of 16 criteria pass in 50.3 s.
- C13 stops `v5`, `v6`, `v7`; the remaining 5 of 8 cannot finalise; the chain
  resumes at the next height after they return, with a matching app hash.
- C16 keeps the impaired validator in sync; the majority finalises and the node
  recovers to the same state.
- C9 isolates one validator, finalises without it, and rejoins to the same
  app hash.
- Artifacts: `devnet-8-latency-loss.json`, `devnet-8-latency-loss.log`.

### Six-validator soak with restarts and partitions

```
python3 scripts/soak/run_soak.py --validators 6 --minutes 5 \
  --sample-interval 5 --restart-every 45 --partition-every 60 \
  --json-out soak-6-5min.json --workdir /tmp/soak-ev2
```

- 6 validators + 1 full node, 5 minutes, 52 samples.
- 6 restarts and 4 partition/rejoin cycles completed.
- Maximum observed height 329; every node finished at height 335 with the same
  app hash `BA02D5832E252A127C57B472EB170A7D995B5350796EFDFE43F6802ABFDBCBD9`.
- 0 failures.
- Artifacts: `soak-6-5min.json`, `soak-6-5min.jsonl`, `soak-6-5min.log`.

### Launch and founder-laptop failover simulation

`python3 scripts/launch/simulate_launch.py`

- 8 of 8 checks pass: bundle verify, public-only handoff, bootstrap waits for
  quorum, single bootstrap has no finality, four-node finality, founder laptop
  loss, founder restart convergence, and backup excludes secrets.
- This is loopback. It does not prove physical host failure or multi-host
  operation.
- Artifacts: `launch-simulation.json`, `launch-simulation.log`.

### Fuzz campaign

`FUZZTIME=15s ./scripts/sim/run-simulations.sh sim-evidence`

- 10 targets for 15 s each: signed transactions, state decode, state migration,
  staking params, vesting, genesis app state, mainnet manifest, trust set,
  checkpoint and light-client policy.
- 18,157,187 executions, 0 failures.
- Seed corpus run passes.
- Artifacts: `sim-evidence/` (per-target logs and `SHA256SUMS`).

## 4. Windows and PR #43 status

The Windows validator GUI/service preview in draft PR #43 (head `c0265f4`) was
inspected in a worktree. Its `windows/` module passes `go vet`, amd64 and arm64
cross-builds, and race tests on Linux. It remains **open, draft and conflicting**
with `main`. It was not merged because:

- no physical Windows run of the GUI or service was performed in this pass;
- the named-pipe control channel allows any interactive local user to control
  the node, and per-user pipe ACLs are not implemented;
- the author marked the PR "do not merge";
- its devnet scale changes are superseded by the C13 fix on `main`.

The existing Linux and Windows validator packages and the founder-reported
single-node Windows 10/11 laptop run remain the only Windows runtime evidence.
That run is single-host and was not re-executed here.

## 5. New adversarial findings

| ID | Finding | Severity | Status |
|---|---|---|---|
| F-17 | Launch bundle file names were not contained to the bundle; absolute, `../` and symlink escapes could hash or copy outside files. | Medium | Fixed in `99f7253`; tests added. |
| F-18 | A launcher backup that included validator keys was created with default umask permissions, normally `0644`. | High | Fixed in `99f7253`; archives are `0600` and non-regular files are skipped; test added. |
| F-19 | Launch-simulation stdout was polluted by harness logs, so the JSON evidence artifact was invalid. | Medium | Fixed in `99f7253`; logs go to stderr. |
| F-20 | Devnet C13 stopped a fixed two validators, so it was only correct for four-validator runs. | Medium | Fixed in `99f7253`; the stop count now follows the one-third threshold. |
| F-21 | A launch bundle's Ed25519 signature is verified with a key carried inside the bundle. This proves integrity, not founder authorization. `prepare` still refuses mainnet, so there is no activation path. | Medium | Open. The release trust anchor is a founder custody decision (D9). |

## 6. Decision: MAINNET NO-GO

The engineering work within this repository's authority is complete for this
pass: vet, unit, race, Rust, simulation, fuzz, eight-validator netns devnet,
soak, launch simulation, dependency scan and repository safety all pass. That
does **not** make mainnet safe to activate.

Blocking failures, with no invented workaround:

1. **Founder decisions D1–D13 remain unresolved.** Production consensus
   confirmation, staking/slashing/unbonding, rewards/fees, chain ID, network ID,
   genesis hash, allocation addresses, custody, governance, seeds, treasury
   authority and light-client scope are not chosen. See
   `docs/DECISION-REGISTER.md`. Choosing them here would invent consensus,
   economic, identity or custody parameters.
2. **No production signer or anti-rollback custody.** F-05, F-06 and F-07 stay
   open. The file signer holds a plaintext key in memory; a VM snapshot rollback
   defeats the persisted watermark; no HSM, TPM, KMS or remote signer has been
   tested.
3. **No physical multi-host run.** F-13 and F-14 stay open. All runs in this
   directory are one Linux host using namespaces or loopback. Six independent
   operators on distinct hosts, with real power loss, disk-full, firewall/NAT,
   DDoS and incident drills, have not run.
4. **Branch protection is inactive.** F-15 stays open; the automation token
   cannot apply the ruleset. Required checks and review are not enforced on
   `main`.
5. **No anchored, signed release.** F-21 and the release/SBOM gate stay open.
   The bundle signature is self-asserted; the founder release key and
   distribution trust set are not approved.
6. **Governance and post-quantum claims are not implemented.** F-09 and F-10
   stay open. Governance is a disabled library, not ledger-integrated, and no
   post-quantum signature scheme is in consensus.

Until these are resolved, the only defensible decision is **NO-GO,
fail-closed**. No production secret, live value-bearing genesis, deployment or
mainnet activation was created by this pass.
