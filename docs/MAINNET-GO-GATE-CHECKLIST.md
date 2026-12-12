# Mainnet GO gate checklist

Last verified: 2026-12-12
Baseline: `main` at `758339be53510736359efcc946abce13cce7d2b1`
Verdict: **MAINNET NO-GO**

This checklist separates evidence that exists from decisions and physical work
that does not. `DONE` means the software or evidence gate is closed, not that
mainnet may be activated. Mainnet activation still requires explicit founder
authorization after every blocking gate is satisfied. The founder decision
options are in `docs/MAINNET-GO-DECISION-PACKAGES.md`.

## Closed software and simulation gates

| Gate | Status | Evidence | Notes |
|---|---|---|---|
| CI, build and dependency gate | DONE | PR #53 head `53b7545`, 16/16 checks; post-merge devnet `48944768468`; simulation `48944768426` | Includes Go/Rust tests, race, fuzz, devnet, packages, custody, light client, dependency audit and safety scan |
| Windows cross-platform launch path | DONE | `53b7545`; Windows job `150535483388`; post-merge Windows job `150537894013` | Rejects rooted paths such as `/etc/passwd` and volume-qualified paths before joining the bundle directory |
| Linux/Windows package reproducibility | DONE | `docs/evidence/2026-12-11-mainnet-go-final/package-reproducibility.txt`; CI `Reproducible laptop package` | Byte-identical rebuilds; no production release was cut |
| Deterministic PoS and fuzz | DONE | Simulation run `48944004071`; `docs/evidence/2026-12-11-mainnet-go-final/` | 1,000-validator coverage, partition/restart/long-run scenarios, fuzz targets |
| Local devnet and recovery | DONE | Devnet run `48944004041`; post-merge `48944768468`; soak evidence | Single-host/netns evidence only; not physical multi-host |
| Launch bundle and founder failover | DONE | Launch run `48944004045`; `docs/evidence/2026-12-11-mainnet-go-final/launch-simulation.*` | Local simulation only |
| Release trust and signer code | DONE | `29689a1`, `6aab5af`; unit/race/fuzz CI | Founder keys, custody ceremony and physical HSM remain open |
| Light-client verification code | DONE | `node/internal/lightclient`, adversarial tests, light-client CI job | Trust level is explicit and at least 1/3; policy values remain open |
| Tokenomics invariants | DONE | `node/internal/genesis/approved_design_test.go`, ledger tests | 10B SVC, 8 decimals, 500M treasury, 2.5B founder/48, 500M other founders/24, 6.5B participation locked |
| Governance disabled ledger gate | DONE in this change | `node/internal/ledger/governance_gate_test.go`, `tx.go`, `state.go` | Recognizes governance tx types, rejects them before nonce/state, rejects `governance.enabled=true`; no proposal/vote/escrow/execution state |
| Repository safety scan | DONE | `Secret and safety scan` CI job; `scripts/check-repo-safety.sh` | Mainnet defaults remain fail-closed |

## Open software and protocol gates

| Gate | Status | Evidence / blocker | Next action |
|---|---|---|---|
| Full governance ledger integration | IN PROGRESS | Disabled gate only; no proposal/vote/deposit state, snapshot, tally-in-state or execution | Implement state and tx path behind explicit D10/D12 parameters, then test escrow, snapshot, timelock and app-hash determinism |
| Weak-subjectivity and checkpoint policy | IN PROGRESS | `Policy.Validate` requires explicit trusting period and trust level >= 1/3; no approved period, freshness or publisher policy | Founder chooses period/freshness/publisher model from `docs/MAINNET-GO-DECISION-PACKAGES.md` |
| Exact vesting-month rule | BLOCKED | Devnet uses fixed 30 days; manifest rejects intervals outside 28-31 days and flags the exact rule as unresolved | Founder chooses fixed 30-day or calendar-month UTC; then implement schedule and migration |
| Post-quantum scheme | BLOCKED | Assessment only; no PQ code, vectors or hardware | Founder chooses hybrid, PQ-only or defer from `docs/MAINNET-GO-DECISION-PACKAGES.md`; no consensus change before approval |
| Branch protection and release enforcement | BLOCKED | `admin:false`, `maintain:false`; `GET /branches/main/protection` returns HTTP 403; ruleset list empty | Repository administrator applies `docs/GITHUB-BRANCH-PROTECTION.md`; automation cannot |
| Independent security review | ACCEPTED RESIDUAL | Founder accepted the internal review as substitute; `docs/INTERNAL-ADVERSARIAL-REVIEW.md` | Revisit if the founder changes the acceptance decision |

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
