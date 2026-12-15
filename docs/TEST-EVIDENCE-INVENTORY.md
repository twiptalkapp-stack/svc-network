# Test evidence inventory

Date: 2026-12-15
Purpose: state what has actually been tested, where the evidence is, and what
each test cannot establish. Requested by the founder as the basis of the launch
decision (`F-POLICY-2026-12-15-LAUNCH`).

Every row below names a test that **has run**. Nothing here is a plan. A test
that has not run is listed under "Gaps" instead.

## 1. Exact-head CI, `workflow_dispatch` run 49535285479

Head `4f72ee7607bc3cae3475ca4f81667561616f671c` (PR #145), workflow `devnet.yml`,
event `workflow_dispatch`, 19 jobs, 19 success. Environment: GitHub-hosted
`ubuntu-latest` and `windows-latest` runners, one job per row, no production
infrastructure.

| Job | Scope | Result | What it cannot establish |
|---|---|---|---|
| Secret and safety scan | `scripts/check-repo-safety.sh` over the tree: no production keys, no mainnet defaults, no placeholder secrets | success | That no secret exists outside the repository |
| Unit tests (Go and Rust) | `go test ./...` with race detector where configured, `cargo test` for the supervisor | success | Behaviour under real network conditions |
| Windows x64 build, tests and package | Windows build, unit tests and package, transcript names the commit | success | Signed Windows distribution; the preview is outside the release bundle |
| Adversarial security exercise (fast tier) | Attack scenarios against a local devnet: forged signatures, replayed transactions, malformed blocks, unauthorised governance calls | success | Resistance to a funded, adaptive adversary on a public network |
| Adversarial security exercise (slow tier, strict) | The same scenarios with longer runs and strict assertions | success | Same limitation; longer exposure, still local |
| Mainnet-like simulation matrix (fast tier) | Mainnet-profile parameters, multi-node consensus, restart and catch-up | success | Real hardware, real latency, real operators |
| Mainnet-like simulation matrix (slow tier, strict) | The same matrix with slow-tier timings and strict verdict | success | Same limitation |
| Multi-node devnet verification | Four-node devnet: block production, sync, restart | success | Cross-site network behaviour |
| Multi-node incident drill | Kill a node, observe degraded monitoring, restart, verify checkpoint continuity | success | Physical host failure and operator response |
| Key custody and start-guard drill | Start guards refuse an unacknowledged or unpinned mainnet start; key handling stays offline | success | Hardware-backed custody (P1) |
| Light-client smoke (single host) | Light client verifies headers and a checkpoint against a local node | success | Light client against a public network with adversarial peers |
| Reproducible laptop package | Two builds from the same commit produce the same archive SHA-256 | success | That a second person performed the rebuild (E2) |
| Linux and Windows laptop packages | Package build, manifest, SBOM and version identity on both targets | success | Code signing of the packages |
| Linux x64 operator package | Operator package build and verification | success | Deployment on a real host |
| SSH harness orchestration smoke (single host) | Harness drives a node over SSH and collects evidence | success | Multi-host orchestration |
| Ops monitor tests and live smoke | Monitor unit tests plus a live smoke against a local node; alert rules fire | success | Paging to a real on-call route (O2) |
| Dependency and vulnerability audit | `go mod verify`, `govulncheck`, dependency review | success | Absence of unknown vulnerabilities |
| Readiness verdict (fast tier, every push) | Aggregates the fast-tier jobs into one verdict | success | Anything the inputs cannot establish |
| Combined readiness verdict (matrix + adversarial) | Requires both strict slow-tier jobs and the fast tier | success | Same limitation |

Pull-request runs at the same head executed the same jobs except the two strict
slow-tier jobs and the combined verdict, which are `workflow_dispatch` only by
design (`if: github.event_name == 'workflow_dispatch'`). Runs: `devnet`
49534042860, `build-windows-validator` 49534043438, `simulation` 49534042846,
`launch-simulation` 49534042896, `ops-alerts` 49534042849.

## 2. Repository test suites

| Suite | Command | Scope | Evidence |
|---|---|---|---|
| Go unit and integration | `go test ./...` in `node/` | ledger, genesis, mainnet manifest and verifier, auth, checkpoint, light client, vesting, staking genesis, governance gate, fees, migration | CI `Unit tests (Go and Rust)`; `docs/MAINNET-GO-GATE-CHECKLIST.md` S01-S25 |
| Rust supervisor | `cargo test` | supervisor state machine and restart behaviour | same CI job |
| Bundle verifier | `python3 scripts/test_check_bundle.py` | manifest coverage, symlinks, ambiguous keys, SBOM binding, version identity | local and CI |
| Package verification | `bash scripts/test-verify-package.sh` | archive name, checksum, SBOM and manifest agreement | local and CI |
| Laptop installer | `bash scripts/laptop/test-install.sh` | install, refusal on tampered manifest, refusal on tampered artifact, overwrite rules | local and CI |
| Laptop stop path | `bash scripts/laptop/test-bootstrap-stop.sh` | graceful stop, refusal to signal a foreign pid, force escalation | local and CI |
| Ledger consistency | `python3 scripts/mainnet/check_launch_ledger.py` | blocker fields, dates, owners, baseline downgrade | local and CI |
| Register consistency | `python3 scripts/mainnet/check_blocker_register.py` | denominators, counts, required fields, decision IDs | local and CI |
| Evidence bundles | `python3 scripts/check-evidence.py` | SHA-256 of every evidence file | local and CI |
| Repo safety | `bash scripts/check-repo-safety.sh` | no production keys, no mainnet defaults in the tree | local and CI |

## 3. Recorded reviews

- `docs/evidence/2026-12-12-independent-review/` and
  `docs/evidence/2026-12-12-mainnet-s21-s25/`: fresh-context reviews of the
  mainnet candidate. These are internal simulation reviews by an independent
  context, not a third-party audit, and they are recorded as such.
- `docs/evidence/2026-12-13-independent-d12-u2-security-review/REPORT-236cb88.md`:
  review of the governance-disabled design.
- `docs/evidence/2026-12-13-f2-decision-1-a2/A2-DESIGN-REVIEW.md`: review that
  concludes treasury-funded A2 bonds are not safe to implement yet.

## 4. Gaps that repository work cannot close

| Gap | Why it cannot be closed here | Gate |
|---|---|---|
| Real hardware signer | Requires a device and a human holder | P1 |
| Six distinct physical hosts | Requires hardware and operators | P2 |
| Public testnet with independent operators | Requires infrastructure, authorization and other people | O1 |
| Paging to a real on-call route | Requires a paging provider and a roster | O2 |
| Second-person rebuild and signed release | Requires trust keys and a second person | E2 |
| Production genesis and activation signature | Requires founder keys and authorization | F5, F6 |
| Mainnet-profile load and latency on real links | Requires real networks and hosts | O1 |

## 5. What the evidence supports

The software candidate is exercised by 19 CI jobs on a fixed commit, including
adversarial and mainnet-like simulations in strict slow-tier mode, plus the
repository suites above. That supports a statement about software behaviour
under simulation. It does not support a statement about real operators, real
hardware, real networks or production custody, and no such statement is made.
