# SVC Network Technical Whitepaper

**Version:** 1.0.0-candidate.1  
**Publication date:** 9 December 2026  
**Document status:** Publication candidate — not final v1.0.0  
**Canonical location:** [`WHITEPAPER.md`](WHITEPAPER.md) at the repository root  
**Repository:** [`twiptalkapp-stack/svc-network`](https://github.com/twiptalkapp-stack/svc-network)  
**Evidence baseline:** `main` at `e606cb8a9dde8bf26056f977a78ac10c81d1a9f8`; implementation branch `build/windows-validator` at `6902830debff7c7659e137b58f97668be19b740d`; CI run [`48223903374`](https://github.com/twiptalkapp-stack/svc-network/actions/runs/48223903374); GitHub prerelease [`validator-v0.1.0`](https://github.com/twiptalkapp-stack/svc-network/releases/tag/validator-v0.1.0)

> **Publication status.** This is the authoritative technical reference for the
> repository state described below, but it is **not** a final v1.0.0 protocol
> whitepaper. The repository does not contain a consensus node, a protocol
> specification for staking, finality, slashing, fees, execution, or governance,
> a genesis file, or verified network parameters. Those are blockers, not
> omissions in this document. Section 0.3 lists them, and Appendix E defines the
> criteria for promoting this document to v1.0.0.

## Quick status

| Question | Answer |
|---|---|
| Is mainnet active? | **No.** Mainnet is fail-closed and is not available for production use. |
| Does this repository contain a consensus node? | **No.** `main` contains only `README.md` and `.gitignore`; the implementation branch contains a validator supervisor, not a consensus node. |
| Is there a Windows validator supervisor? | **Yes, on an unmerged branch.** It is implemented and CI-tested at `build/windows-validator`; a CI workflow artifact and a GitHub prerelease (`validator-v0.1.0`) exist. It is not merged into `main`, not a stable release, and not code-signed. |
| Is the tokenomics allocation approved? | **Yes.** The approved allocation is recorded in Section 6. No token, vesting, or distribution module is present in this repository. |
| Is vesting enforced on-chain? | **Not demonstrated.** The repository contains no token or vesting module. |
| Has an independent security audit been published? | **No evidence in this repository.** |
| Is this document final v1.0.0? | **No.** It is `1.0.0-candidate.1`; see Section 0.3 and Appendix E. |

---

## Table of contents

- [0. Publication status and reader contract](#0-publication-status-and-reader-contract)
- [1. Purpose, principles, scope, and independence](#1-purpose-principles-scope-and-independence)
- [2. Repository and implementation status](#2-repository-and-implementation-status)
- [3. Network architecture and components](#3-network-architecture-and-components)
- [4. Consensus, validator participation, staking, finality, and slashing](#4-consensus-validator-participation-staking-finality-and-slashing)
- [5. Transaction model, accounts, keys, fees, state, and execution](#5-transaction-model-accounts-keys-fees-state-and-execution)
- [6. Supply, allocations, vesting, issuance, and participation](#6-supply-allocations-vesting-issuance-and-participation)
- [7. Governance and protocol upgrades](#7-governance-and-protocol-upgrades)
- [8. Node and validator operations](#8-node-and-validator-operations)
- [9. Networking, peer discovery, bootstrap, chain identity, genesis, and checkpoints](#9-networking-peer-discovery-bootstrap-chain-identity-genesis-and-checkpoints)
- [10. Security model](#10-security-model)
- [11. Testnet and mainnet separation, readiness gates, and launch](#11-testnet-and-mainnet-separation-readiness-gates-and-launch)
- [12. Roadmap and non-goals](#12-roadmap-and-non-goals)
- [13. Glossary](#13-glossary)
- [14. References and source map](#14-references-and-source-map)
- [15. Version history and document control](#15-version-history-and-document-control)
- [16. Disclaimer](#16-disclaimer)
- [Appendix A. Traceability matrix](#appendix-a-traceability-matrix)
- [Appendix B. Configuration reference](#appendix-b-configuration-reference)
- [Appendix C. CI artifact, prerelease, and verification record](#appendix-c-ci-artifact-prerelease-and-verification-record)
- [Appendix D. Unresolved facts and publication blockers](#appendix-d-unresolved-facts-and-publication-blockers)
- [Appendix E. Promotion criteria for v1.0.0](#appendix-e-promotion-criteria-for-v100)

---

## 0. Publication status and reader contract

### 0.1 What this document is

This document is a repository-grounded technical reference for SVC Network. It:

- describes the network's stated purpose, principles, and independence from the
  Siviio application;
- records the exact implementation status of every major component, separating
  what is implemented from what is only specified, planned, or unverified;
- documents the approved token allocation and the limits of what the repository
  proves about vesting, issuance, and distribution;
- documents the Windows validator supervisor that exists on the
  `build/windows-validator` branch, including its controls and its limits;
- records the security model, operational requirements, readiness gates, and
  unresolved facts that prevent a final v1.0.0 publication.

It is written for engineers, validator operators, security reviewers, auditors,
and community members who need an accurate reference rather than marketing
claims.

### 0.2 What this document is not

This document is **not**:

- a mainnet launch announcement or a statement that mainnet is active;
- an offer, solicitation, or investment recommendation;
- a claim that every feature described in the README is implemented;
- a substitute for the official genesis file, network parameters, node binary,
  audit reports, or legal documents;
- a protocol specification where the repository contains no protocol
  specification;
- a guarantee of token listing, market price, liquidity, or return;
- a disclosure of private keys, credentials, or sensitive operational details.

### 0.3 Why this is `1.0.0-candidate.1`, not final `1.0.0`

A final v1.0.0 protocol whitepaper must be a permanent reference for a defined
protocol and a defined network. The repository does not yet support that claim.
The blockers are:

| Blocker | Evidence at the baseline | Consequence |
|---|---|---|
| No consensus node implementation | `main` contains only `README.md` and `.gitignore`; the implementation branch contains the `svc-validator` supervisor, not a consensus node | Consensus behavior cannot be inspected, tested, or documented as implemented |
| No protocol specification for core mechanics | No source or specification for validator selection, staking, delegation, finality, slashing, fees, mempool, state transition, or execution | This document cannot state parameters or mechanics without inventing them |
| No genesis or network identity | No genesis file, chain ID, network ID, genesis hash, seed list, persistent peer list, or checkpoint in the repository or its history | The network cannot be uniquely identified or joined from repository evidence |
| No token, vesting, or governance module | No token contract/module, vesting module, treasury module, proposal system, or voting system in the repository | On-chain enforcement of allocation, vesting, and governance cannot be claimed |
| No independent audit or testnet soak evidence | No audit report, bug bounty record, penetration test, or sustained multi-validator testnet evidence in the repository | Security and readiness cannot be independently verified |
| Mainnet is not active | README states mainnet remains inactive; mainnet profile is fail-closed | Mainnet operation cannot be documented as live |
| Windows supervisor is unmerged and not a stable release | Branch `build/windows-validator` is not merged into `main`; a GitHub prerelease and tag `validator-v0.1.0` exist, but the package is unsigned and built from an unmerged branch; the Actions artifact has 30-day retention | The supervisor cannot be treated as a stable production release |
| Linux and Android deliverables are absent | No Linux package/service unit or Android light-client source/artifact in the repository | Cross-platform validator parity and Android production readiness cannot be claimed |
| Allocation mechanics are incomplete | Tranche rounding, other-founder grant terms, treasury custody, and participation eligibility are not specified in the repository | The allocation cannot be implemented deterministically from this document alone |
| No legal or regulatory review | No legal, compliance, or jurisdictional analysis in the repository | Public distribution and operation cannot be treated as reviewed |

These blockers are described in more detail in Appendix D. Appendix E defines
what must change before a final v1.0.0 can be published.

### 0.4 Evidence labels

Every material claim in this document carries one of the following labels,
either explicitly or through the section context:

| Label | Meaning |
|---|---|
| **Implemented (verified)** | Present in source at the pinned commit and exercised by tests or CI at that commit. This does not imply an independent audit. |
| **Implemented (not independently audited)** | Present and tested, but not reviewed by an external security auditor. |
| **Specified (design intent)** | Stated in the README or repository documentation, with no implementation evidence in the repository. |
| **Planned / required** | A work item implied by the readiness documentation or required by this document's promotion criteria. No schedule or commitment is implied. |
| **Unverified** | Asserted by an external source or by project documentation, but not verifiable from the repository baseline. |
| **Not defined** | No repository evidence. This document supplies no value and does not infer one. |

"Not defined" is a finding, not a gap in the document. Where a value is unknown,
this document says so rather than inventing a plausible number.

### 0.5 How to verify claims

- Appendix A maps important claims to source paths, documentation, tests, and
  CI evidence.
- Links to branch files are pinned to commit
  `6902830debff7c7659e137b58f97668be19b740d`; links to `main` files are pinned to
  commit `e606cb8a9dde8bf26056f977a78ac10c81d1a9f8`.
- Appendix C records the exact CI run, job results, test counts, artifact
  hashes, expiration, and GitHub prerelease asset.
- Commands that reproduce the repository-level checks are listed in Appendix C
  and Appendix A.

---

## 1. Purpose, principles, scope, and independence

### 1.1 Purpose

SVC Network is described in the repository README as an independent,
permissionless Proof-of-Stake blockchain intended to enable secure, transparent,
and borderless value transfer. Its stated aim is to place network security,
governance, and participation in the hands of its community rather than a
central authority.

That is a statement of purpose. The repository does not contain the consensus
node, protocol specification, genesis, or network parameters needed to operate
the network. This document therefore treats the purpose as **specified design
intent**, not as evidence that the network is operational.

### 1.2 Principles

| Principle | Repository statement or evidence | Status |
|---|---|---|
| Security | The README prioritizes security; the supervisor implements strict configuration validation, network separation, and fail-closed mainnet gates; the repository includes a security policy and threat-readiness assessment on the implementation branch | Implemented in the supervisor; not independently audited |
| Transparency | The repository is public; the supervisor source, tests, build scripts, and CI workflow are inspectable; the CI workflow pins third-party actions to commit SHAs | Implemented for the supervisor; the protocol itself is not present |
| Reliability | The supervisor has 17 unit tests and 12 integration tests, all passing on Windows CI; no production track record exists | Implemented and CI-tested; production reliability unverified |
| Decentralization | The README states that governance is designed to be community-driven; no governance module or voting specification is present | Specified design intent; not implemented or verified |
| Permissionless participation | The README describes the network as permissionless; validator admission, selection, and staking rules are not specified in the repository | Specified design intent; not verifiable |
| Independence from Siviio | The README states that SVC operates independently of the Siviio platform and that SVC is not required to use Siviio Marketplace; no Siviio dependency or control path exists in the supervisor source | Specified and consistent with the inspected code; governance arrangements are not documented |
| Fixed maximum supply | The README states a maximum supply of 10 billion SVC with 8 decimal places; the approved allocation is recorded in Section 6 | Specified and approved as an allocation policy; no token module exists in the repository |

### 1.3 Scope

**In scope:** the repository's stated purpose and principles; the implementation
status of the supervisor and CI; the approved token allocation; the security
posture and operational limits of the supervisor; the testnet/mainnet separation
mechanism; readiness gates; unresolved facts; and the traceability of claims to
repository evidence.

**Out of scope:** unverified protocol internals; consensus parameters; network
identity; token price; listing status; legal or regulatory conclusions;
investment analysis; and any feature that exists only in marketing material
outside the repository.

### 1.4 Relationship to Siviio

SVC and Siviio are distinct. SVC is the protocol and network described in this
document. Siviio is the application platform. The project position is:

- SVC protocol and network operation must not be controlled by Siviio.
- Siviio must not control SVC consensus or SVC price.
- Siviio must remain usable without SVC.
- SVC must not require Siviio to function.
- There must be no unilateral Siviio administrator minting.

The repository supports part of this position structurally: the supervisor
contains no Siviio code, no Siviio credentials, no Siviio API calls, and no
Siviio-controlled minting or governance path. The README states the independence
principle directly. However, the repository does not contain the governance
documents, validator ownership arrangements, treasury controls, or legal
agreements that would prove independence at the organizational level. Those
remain **unverified** here.

The repository also contains no price mechanism. Any SVC price is external to
this repository and is not set by any code or parameter described here. No
listing, price, or return is guaranteed.

---

## 2. Repository and implementation status

### 2.1 Repository layout at the evidence baseline

| Path | Branch | What it is | Status |
|---|---|---|---|
| `README.md` | `main` | Project overview, token allocation summary, stated technology direction, network status, independence statement, disclaimer | Present |
| `.gitignore` | `main` | Ignore rules for dependencies, build outputs, secrets, validator data, logs, backups, and release credentials | Present |
| `Cargo.toml`, `Cargo.lock`, `build.rs` | `build/windows-validator` | Rust package for the `svc-validator` supervisor; no third-party Rust dependencies | Implemented on branch |
| `src/main.rs` | `build/windows-validator` | CLI entry point, argument parsing, command dispatch | Implemented on branch |
| `src/config.rs` | `build/windows-validator` | Strict TOML-subset parser and profile validation | Implemented on branch |
| `src/ops.rs` | `build/windows-validator` | Install, validate, show, start, stop, status, logs, backup, doctor | Implemented on branch |
| `src/pe.rs` | `build/windows-validator` | Minimal PE/COFF inspection for x86-64 checks | Implemented on branch |
| `src/sha256.rs` | `build/windows-validator` | Dependency-free SHA-256 (FIPS 180-4) | Implemented on branch |
| `src/util.rs` | `build/windows-validator` | UTC formatting, recursive copy, SHA-256 manifests, secret filename detection | Implemented on branch |
| `tests/cli.rs` | `build/windows-validator` | End-to-end CLI contract tests | Implemented on branch |
| `config/testnet.toml` | `build/windows-validator` | Testnet profile template with `REQUIRED_` placeholders | Template only |
| `config/mainnet.toml` | `build/windows-validator` | Mainnet profile template, fail-closed by default | Template only |
| `docs/INSTALL-WINDOWS.md` | `build/windows-validator` | Windows installation and operation guide | Documentation |
| `docs/KEY-MANAGEMENT.md` | `build/windows-validator` | Key custody and incident-response guidance | Documentation |
| `docs/NETWORKS.md` | `build/windows-validator` | Testnet/mainnet separation and mainnet activation checklist | Documentation |
| `docs/THREAT-READINESS.md` | `build/windows-validator` | Pre-launch threat and readiness assessment | Documentation |
| `docs/VALIDATION-REPORT.md` | `build/windows-validator` | Build validation report; partially stale on latest run and release status (see Appendix C) | Documentation |
| `SECURITY.md` | `build/windows-validator` | Vulnerability reporting and key-handling policy | Documentation |
| `.github/workflows/build-windows.yml` | `build/windows-validator` | Windows CI: secret scan, build/test/package, artifact verification | Implemented on branch |
| `scripts/build-windows.ps1` | `build/windows-validator` | Reproducible MSVC build and package script | Implemented on branch |
| `scripts/install-windows.ps1` | `build/windows-validator` | Package verification and installation script | Implemented on branch |
| `scripts/verify-artifact.ps1` | `build/windows-validator` | Checksum, PE, CLI, and fail-closed verification | Implemented on branch |
| `scripts/check-repo-safety.sh` | `build/windows-validator` | Secret, build-output, placeholder, and mainnet-default safety gate | Implemented on branch |
| Consensus node, genesis, network parameters, token module, governance module, Android client | — | Not present in either branch | **Absent** |

`main` does not contain the supervisor, the CI workflow, the configuration
templates, or the operational documentation. The implementation described in
Section 8 exists only on the unmerged `build/windows-validator` branch at the
pinned commit. This document does not imply that the branch has been merged or
published as a stable release.

### 2.2 Implementation status matrix

| Capability | Status | Evidence | Notes |
|---|---|---|---|
| Consensus node | **Not present** | Repository tree; no consensus modules | The repository contains no block production, block validation, mempool, P2P, or state machine implementation |
| Proof-of-Stake consensus | **Specified only** | README "Proof-of-Stake" | No algorithm, parameters, or implementation in the repository |
| CometBFT consensus infrastructure | **Specified only** | README "CometBFT consensus infrastructure" | No CometBFT dependency, configuration, integration, or node source in the repository |
| Validator selection | **Not defined** | No source or specification | No selection rule, eligibility rule, or randomness mechanism |
| Staking | **Not defined** | No source or specification | No bond, unbond, reward, or stake accounting logic |
| Delegation | **Not defined** | No source or specification | README describes delegated staking as a framework; no implementation |
| Finality | **Not defined** | No source or specification | No finality rule, confirmation depth, or fork-choice rule |
| Slashing | **Not defined** | No source or specification | No offence definitions, penalties, evidence format, or jail rules |
| Transaction model | **Not defined** | No source or specification | No transaction format, signature scheme, nonce, or replay protection |
| Accounts and keys | **Not defined** | No source or specification; supervisor never handles keys | No address format, key curve, derivation path, or account state model |
| Fees | **Not defined** | No source or specification | No fee schedule, gas model, or fee market |
| State transition and execution | **Not defined** | No source or specification | No state database, VM, execution environment, or smart-contract model |
| Genesis and chain identity | **Not present** | No genesis file, chain ID, network ID, or genesis hash in the repository or history | Templates require operator-supplied values |
| Peer discovery and bootstrap | **Not defined** | No P2P implementation, DNS seeds, bootnodes, or peer manager | Supervisor only validates the `nodeid@host:port` format of a seed string |
| Checkpoints | **Not present** | No checkpoint file, format, or trust root | No light-client checkpoint mechanism |
| Supply and allocation | **Approved policy; no token module** | README and Section 6 | The allocation is approved; the repository does not mint or enforce it |
| Vesting | **Policy only; enforcement not demonstrated** | Section 6; no vesting module | Do not describe as on-chain enforced |
| Governance | **Specified design intent only** | README "Designed to support community-driven decision-making" | No proposal, voting, quorum, timelock, or execution mechanism |
| Windows validator supervisor | **Implemented on branch; CI-tested; prerelease** | `Cargo.toml`, `src/`, `tests/cli.rs`, CI run `48223903374`, prerelease `validator-v0.1.0` | 17 unit + 12 integration tests passed on Windows CI; Actions artifact and unsigned GitHub prerelease built |
| Linux validator packaging | **Not provided** | No Linux package, service unit, or CI job | Non-Windows code paths exist but are not a supported deliverable |
| Android light client | **Specified only** | README "Android light-client architecture" | No Android source, SDK, verifier, or artifact |
| Cross-platform validator parity | **Not established** | Only Windows CI | No evidence of parity across Windows, Linux, and Android |
| Mainnet | **Not active; fail-closed** | README; `config/mainnet.toml`; `src/config.rs`; `src/ops.rs` | Requires verified parameters, two flags, environment acknowledgement, and founder approval |
| Testnet | **Profile scaffolding only** | `config/testnet.toml` | No public testnet parameters, endpoints, faucet, explorer, or live-network evidence |
| Independent security audit | **No evidence** | No audit report in the repository | No audit, penetration test, or bug bounty record |
| Stable GitHub Release / signed release | **None** | A GitHub prerelease and tag `validator-v0.1.0` exist; no stable release; no code signing | Prerelease is unsigned; Actions artifact expires after 30 days |
| Block explorer, wallet, SDK | **Not present** | Repository tree | No implementation in either branch |
| Monitoring and alerting | **Not provided** | Supervisor offers `status`, `logs`, and `doctor` only | No metrics endpoint, alerting, dashboards, or log rotation |
| Documentation | **Present** | README, branch docs, this whitepaper | This whitepaper is the canonical technical reference |

### 2.3 What "implemented" means in this document

A component is called **implemented** only when source code for it exists at the
pinned commit and is exercised by tests or CI at that commit. A component is
**specified** when the README or repository documentation states an intent but
no implementation exists. A component is **not defined** when the repository
contains neither an implementation nor a specification.

"Implemented" does not mean "audited," "production-ready," "decentralized," or
"safe." It means the code exists and its tests pass at the pinned commit. The
distinction matters most for consensus, staking, vesting, and governance, where
the repository currently has no implementation to inspect.

---

## 3. Network architecture and components

### 3.1 Component model

```text
+------------------------------------------------------------------+
| Operator, founder, and governance processes                       |
| (off-repository; governance and treasury arrangements unspecified)|
+---------------------------------+--------------------------------+
                                  |
                                  v
+------------------------------------------------------------------+
| Official SVC validator node (external, NOT in this repository)    |
| consensus | mempool | execution | P2P | RPC | state               |
| Unverified: source, binary, parameters, audit status              |
+---------------------------------+--------------------------------+
                                  ^
                                  | launched and supervised
+---------------------------------+--------------------------------+
| svc-validator supervisor (branch build/windows-validator)         |
| profile config | validation | start/stop | logs | backup | doctor |
| No consensus logic | no keys | no network parameters | no P2P      |
+---------------------------------+--------------------------------+
                                  |
                                  v
+------------------------------------------------------------------+
| Operator host                                                     |
| Windows 10/11 x64 for the documented supervisor                   |
| Linux and Android are not supported deliverables in this repository|
+------------------------------------------------------------------+
```

### 3.2 Component responsibilities

| Component | Responsibility | In repository? | Trust boundary |
|---|---|---|---|
| Official SVC validator node | Consensus participation, block production/validation, mempool, state transition, P2P, RPC | **No** | External binary; the supervisor can check its file format but cannot prove its behavior |
| `svc-validator` supervisor | Install profiles, validate configuration, launch/stop the node, report status, tail logs, create local backups, diagnose environment | **Yes, on branch** | Trusted operator tool; it trusts the operator-supplied node binary and configuration after its checks |
| Profile configuration | Declare network identity, genesis path/hash, node binary, data directory, launch command, RPC/P2P listeners, seeds, mainnet gates | **Yes, templates on branch** | Operator-controlled; strict validation reduces accidental cross-network use |
| Build and CI | Build the supervisor with MSVC, run tests, package, checksum, and verify the artifact | **Yes, on branch** | CI trusts GitHub, the Windows runner, the Rust toolchain, and pinned actions |
| Genesis and network identity | Define the canonical chain | **No** | External; must be obtained and verified out-of-band |
| Siviio application | Application platform, separate from SVC | **No** | Must not control SVC consensus or price |
| Android light client | Light-client verification on Android | **No** | Stated architecture only; not implemented in the repository |

### 3.3 What the supervisor does not do

The `svc-validator` supervisor is a control plane, not a blockchain node. It does
not:

- produce or validate blocks;
- participate in consensus or validator selection;
- implement staking, delegation, finality, slashing, fees, or governance;
- generate, store, package, or transmit validator private keys;
- implement peer discovery, gossip, mempool, or state synchronization;
- contain a genesis file, chain ID, network ID, seed list, checkpoint, or
  network parameter;
- proxy or secure the node's RPC endpoint;
- provide a wallet, custody service, explorer, or SDK;
- mint tokens or enforce vesting;
- provide automatic restart, service supervision, metrics, or alerting.

These omissions are deliberate in the current design: the supervisor launches
the official node executable supplied by the operator. They are also the reason
this document cannot describe SVC consensus from repository evidence.

### 3.4 Trust boundaries

The main trust boundaries are:

1. **Operator to configuration.** The operator supplies the chain ID, network
   ID, genesis file and hash, node binary, data directory, listeners, seeds, and
   mainnet flags. The supervisor validates them but cannot know whether they are
   the authentic official values.
2. **Supervisor to node binary.** The supervisor checks that the node binary is
   a Windows x86-64 PE file. It does not verify a signature, publisher, or
   provenance. A malicious PE x64 binary would pass this check.
3. **Node to network.** The node's consensus, P2P, RPC, and state behavior are
   outside the repository. The supervisor cannot make an untrusted node
   trustworthy.
4. **Source to artifact.** CI builds from a pinned commit and verifies checksums
   and PE architecture. The artifact is not code-signed and is not a GitHub
   Release.
5. **Operator host to keys.** Validator keys are outside the repository and are
   never handled by the supervisor. Host compromise, key storage, and access
   control are operator responsibilities.

---

## 4. Consensus, validator participation, staking, finality, and slashing

### 4.1 Status

The README states that SVC uses Proof-of-Stake and "CometBFT consensus
infrastructure." The repository contains no consensus node, no CometBFT
integration, no consensus configuration, no validator-selection algorithm, no
staking module, no delegation module, no finality rule, and no slashing rule.

Therefore:

- Proof-of-Stake is **specified design intent**, not verified implementation.
- CometBFT is **specified design intent**, not verified integration.
- Validator selection, staking, delegation, finality, and slashing are **not
  defined** in this repository.

This document does not supply values for any of them. A reader must not infer a
block time, epoch length, validator count, minimum stake, commission, unbonding
period, slashing percentage, finality threshold, or governance quorum from this
document or from the README.

### 4.2 Consensus and staking parameter status

| Parameter or mechanism | Value in repository | Status |
|---|---|---|
| Consensus family | Proof-of-Stake (README) | Specified only |
| Consensus engine | CometBFT (README) | Specified only |
| Validator selection | No value | Not defined |
| Validator admission / permissioning | No value | Not defined |
| Minimum stake | No value | Not defined |
| Stake delegation | No value; README calls it a framework | Not defined |
| Unbonding period | No value | Not defined |
| Reward / inflation mechanism | README states no inflation by design; no implementation | Specified only; not implemented |
| Finality rule | No value | Not defined |
| Slashing offences and penalties | No value | Not defined |
| Block time | No value | Not defined |
| Epoch length | No value | Not defined |
| Validator set size | No value | Not defined |
| Fork choice / reorg rule | No value | Not defined |
| Light-client verification | No value | Not defined |
| Governance-controlled parameters | No value | Not defined |

### 4.3 Operational validator participation (verified)

The only validator-related workflow that is implemented in the repository is the
supervisor's operational workflow:

```text
install -> validate -> start --dry-run -> start -> status / logs -> stop -> backup
```

The supervisor:

- creates a per-network profile directory tree;
- writes a configuration template with placeholders;
- validates the profile, including network identity, genesis hash, binary
  architecture, data-directory isolation, listener ranges, seed format, and
  mainnet gates;
- launches the operator-supplied node executable;
- records a pid file with network and chain ID;
- reports process state and tails logs;
- stops the process recorded in the pid file;
- creates a local backup with a SHA-256 manifest, excluding secret filenames by
  default.

This is **control-plane participation**, not consensus participation. It does
not make the supervisor a validator, and it does not demonstrate that the
operator will be selected, rewarded, or slashed by the network.

### 4.4 What must be published before consensus claims

Before SVC can be described as an implemented Proof-of-Stake network, the
project must publish, at minimum:

- the consensus node source or a reproducible binary with a verified build;
- a protocol specification covering validator admission and selection, staking,
  delegation, rewards, unbonding, finality, fork choice, slashing, and evidence
  handling;
- the genesis file, chain ID, network ID, and genesis hash;
- seed and persistent-peer lists with authenticity verification;
- test vectors and a sustained multi-validator testnet report;
- an independent security audit and a vulnerability-response process.

Until then, consensus claims remain **unverified**.

---

## 5. Transaction model, accounts, keys, fees, state, and execution

### 5.1 Status

The repository contains no transaction, account, key, fee, mempool, state, or
execution module. The README does not specify these mechanics. This document
therefore records them as **not defined** and does not invent them.

### 5.2 Unknowns

| Area | Question | Status |
|---|---|---|
| Account model | Account-based, UTXO-based, or another model? | Not defined |
| Address format | What encoding, prefix, and length? | Not defined |
| Key curves and signatures | Which curves, signature schemes, and derivation paths? | Not defined |
| Nonce and replay protection | How are transactions ordered and replayed? | Not defined |
| Fee schedule | Fixed fee, gas, fee market, or no fee? | Not defined |
| Gas and metering | Is execution metered? How? | Not defined |
| Mempool | Ordering, eviction, prioritization, and limits? | Not defined |
| State storage | Which database, trie, or state model? | Not defined |
| Execution environment | Native modules, WASM, EVM, or another VM? | Not defined |
| Smart contracts | Supported? Which language and ABI? | Not defined |
| RPC API | Which endpoints, encoding, authentication, and rate limits? | Not defined |
| Event and log format | How are events emitted and indexed? | Not defined |

### 5.3 What the supervisor verifies

The supervisor performs pre-launch checks that are related to, but not a
substitute for, transaction and state validation:

- the genesis file exists and its SHA-256 matches the pinned value;
- the node binary is a Windows x86-64 PE file;
- the node home directory resolves inside the selected profile root;
- the launch command begins with `{binary}` and uses only allowed placeholders;
- the declared RPC and P2P listener ports fall inside the profile's local
  isolation range;
- the seed string, if present, has the `nodeid@host:port` shape;
- the mainnet flags and environment acknowledgement are present for mainnet.

None of these checks validates a transaction, an account, a signature, a fee, a
state transition, or an execution result. They are operator guardrails.

### 5.4 Key handling boundary

The supervisor never generates, stores, packages, or transmits validator private
keys. It does not read key files during build or normal operation. It does not
claim a key format, curve, or derivation path. Key generation is delegated to
the official node tooling, which is not part of this repository.

The configuration file is not a secret store: it contains network parameters,
paths, and gates, not private keys. Backups exclude common secret filenames by
default, including `priv_validator_key.json`, `node_key.json`,
`priv_validator_state.json`, `keyring`, `.env`, `*.pem`, `*.key`, `*.p12`, and
`*.pfx`. `--include-secrets` overrides the exclusion and prints a warning.

This is a narrow, file-name-based protection. It is not encryption, access
control, or a hardware security module. Key custody remains an operator
responsibility described in Section 10.4.

---

## 6. Supply, allocations, vesting, issuance, and participation

### 6.1 Approved allocation

The approved token allocation is:

| Allocation | Amount (SVC) | Share | Approved treatment |
|---|---:|---:|---|
| Treasury | 500,000,000 | 5% | Circulating at genesis |
| Founder | 2,500,000,000 | 25% | Locked and vested in 48 monthly tranches over four years, no cliff |
| Other founders | 500,000,000 | 5% | Initially held in the user's wallet; separate individual 24-month grants |
| Participation | 6,500,000,000 | 65% | Distributed only for meaningful contributions |
| **Total** | **10,000,000,000** | **100%** | Maximum supply |

Additional approved parameters:

- **Maximum supply:** 10,000,000,000 SVC.
- **Precision:** 8 decimal places.
- **Base units at maximum supply:** 10,000,000,000 × 10^8 =
  1,000,000,000,000,000,000 base units.
- **Inflation:** the README states the protocol is designed without inflation.
- **Unilateral administrative minting:** the project position is that there is
  no unilateral Siviio administrator minting. The repository contains no minting
  module, so this document cannot verify enforcement.

The allocation table is an approved allocation policy. It is **not** evidence
that a token contract or genesis state exists. No token module, genesis file,
treasury address, vesting contract, or distribution contract is present in the
repository.

### 6.2 Supply categories

The following categories must not be conflated:

| Measure | Amount | Status and meaning |
|---|---:|---|
| Maximum supply | 10,000,000,000 SVC | The approved cap. It is not the amount circulating at genesis. |
| Genesis circulating amount explicitly identified | 500,000,000 SVC (5%) | The treasury allocation is described as circulating at genesis. This is the only amount explicitly identified as genesis-circulating. |
| Founder locked/vesting balance | 2,500,000,000 SVC (25%) | Locked and vested in 48 monthly tranches over four years, no cliff. It is not circulating at genesis. |
| Other-founder wallet balance | 500,000,000 SVC (5%) | Initially held in the user's wallet, with separate individual 24-month grants. This document does not treat the whole balance as circulating or fully vested. |
| Participation pool | 6,500,000,000 SVC (65%) | Undistributed. It is reserved for meaningful contributions; the distribution mechanism is not defined. |
| Sum of allocations | 10,000,000,000 SVC (100%) | Arithmetic identity of the approved allocation. |

**Critical distinction:** the maximum supply is 10 billion SVC, but the whole
maximum supply is **not** circulating at genesis. The only amount explicitly
identified as circulating at genesis is the 500 million treasury allocation.
The founder allocation is locked/vesting. The participation pool is
undistributed. The other-founder allocation is held in the user's wallet and is
subject to separate 24-month grants; its liquid and vested portions are not
established by repository evidence.

### 6.3 Genesis circulating amount

The approved allocation identifies the treasury's 500,000,000 SVC as circulating
at genesis. That is 5% of the maximum supply.

This document does **not** state that the other-founder 500,000,000 SVC is fully
circulating at genesis. It is initially held in the user's wallet and is subject
to separate individual 24-month grants. The repository contains no wallet
addresses, grant agreements, vesting contracts, or on-chain state that would
establish how much of that balance is liquid or vested at any given time.

This document also does **not** state that the founder's 2,500,000,000 SVC is
circulating. It is locked and vested over 48 monthly tranches.

Accordingly, the defensible statement is:

> At genesis, the approved allocation identifies 500,000,000 SVC (5% of maximum
> supply) as circulating treasury. The remaining 9,500,000,000 SVC is either
> locked/vesting, held in the user's wallet under separate grants, or
> undistributed in the participation pool. The whole 10,000,000,000 SVC maximum
> supply is not circulating at genesis.

### 6.4 Vesting

#### 6.4.1 Founder allocation

The founder allocation is 2,500,000,000 SVC (25% of maximum supply). It is
locked and vested in 48 monthly tranches over four years, with no cliff.

The nominal monthly tranche is:

```text
2,500,000,000 SVC / 48 months = 52,083,333.333333333... SVC per month
```

At 8 decimal places, the founder allocation is 250,000,000,000,000,000 base
units. Dividing by 48 gives:

```text
250,000,000,000,000,000 / 48 = 5,208,333,333,333,333.333... base units
```

That is not an integer number of base units. A deterministic vesting
implementation must define a rounding rule. For example, 47 tranches of
5,208,333,333,333,333 base units (52,083,333.33333333 SVC) plus a final tranche
of 5,208,333,333,333,349 base units (52,083,333.33333349 SVC) sums to the full
allocation. This arithmetic is **illustrative only**. The repository does not
prescribe this rule, and this document does not adopt it as the official
schedule.

#### 6.4.2 Other-founder allocation

The other-founder allocation is 500,000,000 SVC (5% of maximum supply). It is
initially held in the user's wallet, with separate individual 24-month grants.
The aggregate arithmetic is:

```text
500,000,000 SVC / 24 months = 20,833,333.333333333... SVC per month
500,000,000 × 10^8 / 24 = 2,083,333,333,333,333.333... base units
```

This aggregate division is also not an integer number of base units. Individual
grants may use different amounts, schedules, cliffs, or rounding rules. The
repository does not specify the individual grant terms, recipients, cliffs, or
enforcement mechanism.

**Do not infer** that the entire 500,000,000 SVC is immediately circulating or
fully vested. It is held in the user's wallet and is subject to separate grants.

#### 6.4.3 On-chain enforcement status

Vesting is **not demonstrated to be enforced on-chain** by this repository.
There is no token module, vesting module, lock-up contract, genesis allocation,
or on-chain schedule in either branch. The 48-month founder schedule and the
24-month other-founder grants are approved policy statements, not verified
on-chain behavior.

If vesting is enforced off-chain, the legal and operational controls must be
documented and auditable. If it is enforced on-chain, the module, schedule,
rounding rule, and audit must be published. Until then, any statement that
vesting is "on-chain enforced" would be unsupported.

### 6.5 Issuance and minting

- The maximum supply is fixed at 10,000,000,000 SVC.
- Precision is 8 decimal places.
- The README states the protocol is designed without inflation.
- The project position is that there is no unilateral Siviio administrator
  minting.
- The repository contains no minting module, no inflation module, and no
  administrative mint function.
- The actual minted supply at genesis is **unknown** because no genesis file is
  present.
- The maximum supply is a cap, not a statement that all 10 billion SVC are
  minted or circulating at genesis.

The absence of a minting module in this repository is consistent with the
stated no-unilateral-minting policy, but it is not proof that the eventual
protocol cannot mint. Enforcement must be demonstrated in the protocol
implementation and audit.

### 6.6 Participation distribution

The participation allocation is 6,500,000,000 SVC (65% of maximum supply). The
approved policy says it is distributed only for meaningful contributions.

The repository does not define:

- what counts as a meaningful contribution;
- who is eligible;
- how contributions are verified;
- whether distribution is continuous, epoch-based, or grant-based;
- whether participation allocations are vested or immediately liquid;
- which entity or contract controls the pool;
- how distributions are reported or audited.

No distribution module is present. The participation pool is therefore
**undistributed** and its future distribution mechanism is **not defined**.

### 6.7 Treasury and wallet control

- The treasury allocation is 500,000,000 SVC (5%), described as circulating at
  genesis. Its custody, multisignature arrangement, spending policy, and
  governance are not specified in the repository.
- The founder allocation of 2,500,000,000 SVC is locked/vesting. The wallet or
  contract that controls it is not specified in the repository.
- The other-founder allocation of 500,000,000 SVC is initially held in the
  user's wallet, with separate individual 24-month grants. The wallet address,
  grant terms, and custody arrangement are not specified in the repository.
- The participation pool of 6,500,000,000 SVC is undistributed. Its controlling
  entity or contract is not specified in the repository.

The repository contains no wallet addresses, multisignature configurations,
custody procedures, or treasury governance rules. This document does not invent
them and does not claim that any of these balances are decentralized.

### 6.8 Internal consistency checks

| Check | Result |
|---|---|
| Allocations sum to maximum supply | 500,000,000 + 2,500,000,000 + 500,000,000 + 6,500,000,000 = 10,000,000,000 SVC |
| Percentages sum to 100% | 5% + 25% + 5% + 65% = 100% |
| Base units at maximum supply | 10,000,000,000 × 10^8 = 1,000,000,000,000,000,000 |
| Treasury share of maximum supply | 500,000,000 / 10,000,000,000 = 5% |
| Founder share of maximum supply | 2,500,000,000 / 10,000,000,000 = 25% |
| Other-founder share of maximum supply | 500,000,000 / 10,000,000,000 = 5% |
| Participation share of maximum supply | 6,500,000,000 / 10,000,000,000 = 65% |
| Whole maximum supply circulating at genesis | **No**; only the 500,000,000 treasury allocation is explicitly identified as circulating at genesis |
| Founder allocation circulating at genesis | **No**; locked and vested over 48 monthly tranches |
| Participation pool distributed at genesis | **No**; undistributed |

---

## 7. Governance and protocol upgrades

### 7.1 Current state

The README states that governance is "designed to support community-driven
decision-making." That is a design goal. The repository contains:

- no governance module;
- no proposal format or lifecycle;
- no voting mechanism;
- no voting-power definition;
- no quorum or threshold;
- no timelock;
- no execution mechanism;
- no on-chain treasury governance;
- no protocol-upgrade activation mechanism.

The approved project position also states that there is no unilateral Siviio
administrator minting and that governance is decentralized. The repository does
not contain the referenced governance documents or an implementation. This
document therefore treats decentralized governance as **specified design
intent**, not as an implemented or verified property.

### 7.2 Operational gates are not governance

The supervisor's mainnet controls are operational safety gates:

- `security.allow_mainnet = true`;
- `security.mainnet_acknowledged = true`;
- `SVC_MAINNET_ACK=I_ACKNOWLEDGE_MAINNET_RISK`;
- verified non-placeholder network parameters;
- documented founder approval before activation.

These gates are implemented in the supervisor. They are **not** decentralized
governance, token-holder voting, or an on-chain upgrade process. They prevent
accidental mainnet launch; they do not establish legitimate protocol control.

### 7.3 Protocol upgrade process

The repository does not define a protocol upgrade process. It contains no
on-chain upgrade module, no validator signaling mechanism, no versioned
consensus rules, and no rollback procedure.

At the supervisor level, an upgrade is a manual operator action: replace the
supervisor binary and/or the official node binary, verify checksums and PE
architecture, then restart. The supervisor has no automatic update mechanism and
no signed-update channel. This is an operational procedure, not protocol
governance.

Before a protocol upgrade can be described publicly, the project must specify:

- who may propose an upgrade;
- how validators and token holders signal approval;
- the voting-power model and quorum;
- the timelock and activation height;
- how nodes coordinate the switch;
- how a failed upgrade is rolled back;
- what emergency powers exist, who holds them, and how they expire.

No values or mechanisms are supplied by this document.

### 7.4 What must be specified before governance claims

At minimum:

- on-chain versus off-chain governance;
- proposal creation, deposit, voting, and execution;
- voting power (stake, token, or another model);
- quorum, threshold, and veto rules;
- timelock and emergency procedures;
- treasury spending authority;
- parameter-change authority;
- upgrade activation and rollback;
- transparency and audit requirements.

Until then, governance claims remain **unverified**.

---

## 8. Node and validator operations

### 8.1 Windows validator supervisor (implemented on branch)

#### 8.1.1 Status and package identity

The `svc-validator` supervisor is a Rust program on the unmerged
`build/windows-validator` branch. At the evidence baseline it is version
`0.1.0`, edition 2021, minimum Rust version 1.74, and licensed Apache-2.0 in
`Cargo.toml`. `Cargo.lock` contains only the `svc-validator` package: there are
no third-party Rust dependencies.

The supervisor is a **control plane**, not a consensus node. It launches and
supervises the official SVC validator node executable supplied by the operator.
It contains no consensus logic, no key generation, no network parameters, no
genesis file, and no peer-discovery implementation.

Note on terminology: the repository's Rust implementation is the `svc-validator`
supervisor, not a Rust consensus validator. The consensus validator node is
external and is not in the repository. The README's "Rust-based blockchain
components" should not be read as evidence that the consensus node is present
here.

#### 8.1.2 Command set

| Command | Purpose |
|---|---|
| `install` | Create the per-network profile tree and write a configuration template. |
| `validate` | Parse and strictly validate the profile configuration. |
| `show` | Print the effective configuration; no secrets are stored. |
| `start` | Validate, then launch the official node binary. Supports `--dry-run` and `--foreground`. |
| `stop` | Stop the node recorded in the profile pid file. |
| `status` | Show running/stopped state; supports `--json`. |
| `logs` | Print the most recent node log; supports `--tail N`. |
| `backup` | Copy config/data into a timestamped backup with a SHA-256 manifest. |
| `doctor` | Diagnose environment, configuration, binary architecture, and gates. |
| `version` | Print version, target, toolchain, and git identity. |
| `help` | Print usage and network-safety notes. |

Operational commands require `--profile <testnet|mainnet>`. The default root on
Windows is `%ProgramData%\SVC\svc-validator`; the default configuration path is
`<root>\<network>\config\validator.toml`. On non-Windows hosts the default root
is `$HOME/.svc/svc-validator`, but Linux is not a supported deliverable (Section
8.2).

#### 8.1.3 Workflow

```text
install -> edit REQUIRED fields -> validate -> start --dry-run -> start
        -> status / logs -> stop -> backup
```

`install` creates `config`, `data`, `logs`, `run`, and `backups` directories,
writes `install-manifest.txt`, and writes the profile template. It replaces the
`REQUIRED_NODE_HOME_DIR_UNDER_PROFILE_ROOT` placeholder with the concrete data
directory, TOML-escaped. It does not overwrite an existing configuration unless
`--force` is supplied.

#### 8.1.4 Prerequisites

| Requirement | Status |
|---|---|
| Windows 10/11 x64 | Documented target |
| Official SVC validator node executable (Windows x64 PE) | Not bundled; operator must obtain and verify it |
| Verified official network parameters | Not supplied; operator must obtain them out-of-band |
| PowerShell 5.1+ | Required for the install/build/verify scripts |
| Visual Studio 2022 Build Tools with C++ workload | Required only to build from source |
| Rust stable MSVC (`x86_64-pc-windows-msvc`) | Required only to build from source |
| Administrator access | Recommended for installation under `%ProgramFiles%` and for machine `PATH` changes |

#### 8.1.5 Validation rules

The supervisor validates the profile at `validate` and again at `start`. The
rules are:

| Rule | Behavior |
|---|---|
| Schema version | Must be `1`. |
| Network identity | Config `network` must equal the selected `--profile`. |
| Cross-network token guard | A chain ID or network ID containing the opposite network name is rejected. |
| Placeholders | Values starting with `REQUIRED`, `REPLACE`, `CHANGEME`, `TODO`, `EXAMPLE`, containing `YOUR_` or `PLACEHOLDER`, or containing `<`/`>` are rejected. |
| Chain ID format | Maximum 64 characters; ASCII letters, digits, `-`, `.`, `_` only. |
| Genesis file | Must exist and be a file. |
| Genesis hash | Must be 64 hexadecimal characters and match the SHA-256 of the genesis file. |
| Node binary | Must exist and be a Windows PE x86-64 executable. |
| Node home | Must resolve inside the selected profile root. |
| Launch command | Must be non-empty; first element must be exactly `{binary}`; only `{binary}`, `{home}`, `{chain_id}`, `{network}`, and `{config}` are allowed. |
| RPC listener | Must be a `tcp://host:port` endpoint with a port inside the profile range: testnet `26000-26999`, mainnet `36000-36999`. |
| P2P listener | Same port-range rule as RPC. |
| RPC exposure | Binding RPC to `0.0.0.0`, `::`, or `[::]` produces a warning. |
| Seeds | If present, each comma-separated seed must have the `nodeid@host:port` shape; an empty seed list produces a warning. |
| Testnet gates | `allow_mainnet` and `mainnet_acknowledged` must both be false. |
| Mainnet gates | Both flags must be true; `start` additionally requires `SVC_MAINNET_ACK=I_ACKNOWLEDGE_MAINNET_RISK`. |

The port ranges are a **local isolation policy of the supervisor**, not SVC chain
parameters. They keep two profiles on one host from binding the same ports.

#### 8.1.6 What the supervisor enforces, and what it does not

This distinction is critical. The supervisor validates the profile's declared
values; it does not inspect or rewrite the node's own runtime configuration.

| Control | Supervisor action | Runtime guarantee |
|---|---|---|
| Network identity | Compares config `network` to `--profile` | Does not inspect the node's runtime network identity |
| Cross-network guard | String check on chain ID and network ID | Does not prevent a node from connecting elsewhere |
| Port isolation | Validates declared RPC/P2P ports | Does not bind ports or inspect the node's actual sockets |
| Data isolation | Checks `node.home_dir` is inside the profile root | Does not sandbox the node's filesystem access |
| Genesis pinning | Hashes the genesis file and compares to the pinned hash | Does not force the node to use that genesis; the node's own configuration must match |
| Binary sanity | Checks PE x86-64 header | Does not verify a signature, publisher, or provenance |
| Pid ownership | Refuses to stop a live pid file belonging to another network | Does not prevent manual process manipulation |
| Mainnet gate | Requires flags and environment acknowledgement | Operator-controlled; no independent approval enforcement |
| Secret exclusion | Excludes known secret filenames from backups by default | Does not encrypt backups or protect keys on the host |

The shipped launch command template does not include `{config}`, and the
supervisor does not write the node's own configuration files. The supervisor's
`rpc.listen`, `p2p.listen`, `p2p.seeds`, and `network_id` values are validated
and displayed, but they are not written into the node's configuration. The only
values passed automatically are `SVC_NETWORK`, `SVC_CHAIN_ID`,
`SVC_GENESIS_SHA256`, and `SVC_HOME`; `network_id`, listeners, and seeds are not
passed unless the operator includes a supported placeholder in `node.command`
(and `{config}` passes only the supervisor configuration path, which the node
must understand). Operators must ensure that the node's own configuration
matches the validated profile.

#### 8.1.7 Start, stop, status, logs, backup, and doctor

**Start.** `start` loads and validates the profile, enforces the mainnet
environment acknowledgement, creates the profile directories, refuses to start
if the pid file points to a live process, resolves the launch command, creates a
timestamped log file, and spawns the node. On Windows it uses
`DETACHED_PROCESS | CREATE_NEW_PROCESS_GROUP`; on other platforms it uses the
default process behavior. It writes a pid file containing the pid, network,
chain ID, start time, and log path. `--dry-run` prints the exact executable,
argv, home, chain ID, genesis hash, timeout, log path, and environment without
starting. `--foreground` keeps the supervisor attached and waits for the child.

The `node.startup_timeout_secs` field is parsed and displayed but is **not used**
to enforce a startup deadline in the current implementation. `start` does not
confirm that the node reached a ready state; it returns after spawning the
process and writing the pid file.

**Stop.** `stop` reads the pid file. If the process is not alive, it removes a
stale pid file and reports that the validator is not running. If the live
process's pid file belongs to another network, it refuses to stop it. On Windows it runs
`taskkill /PID <pid> /T /F`; on other platforms it sends `SIGTERM`, waits up to
about four seconds, then sends `SIGKILL` if needed. The Windows path is forceful
and does not request a graceful shutdown from the node.

**Status.** `status` reports `running` or `stopped` based on the pid file and a
liveness check. On Windows the liveness check uses `tasklist` filtered by pid.
`--json` emits a compact JSON object. Status reports process liveness, not
synchronization, peer count, block height, or validator health.

**Logs.** `logs` selects the most recently modified `.log` file in the profile's
`logs` directory and prints the last N lines (default 50). There is no log
rotation, compression, or retention policy in the supervisor.

**Backup.** `backup` copies the profile tree to a timestamped destination,
skipping the `backups`, `run`, and `logs` directories and skipping known secret
filenames by default. It writes `MANIFEST.sha256` and `backup-meta.txt`.
`--include-secrets` includes key files and prints a warning. The backup is a
local file copy; it is not encrypted, signed, or uploaded. There is no restore
command; restoration is manual.

**Doctor.** `doctor` prints OS, architecture, version, target, network, profile
root, config path, root existence, configuration issues, node binary
architecture, and the mainnet gate state. It exits with a validation error if it
finds errors.

#### 8.1.8 Build and CI

The build script `scripts/build-windows.ps1` requires a real
`x86_64-pc-windows-msvc` Rust host. It refuses a GNU cross-build. It runs
`cargo test --locked --all-targets`, builds the release binary, verifies the PE
x86-64 header, stages a package, writes `BUILD-INFO.txt`, writes a SHA-256
manifest for every packaged file, creates a zip, and writes `SHA256SUMS.txt` and
`build-report.txt`.

The CI workflow `.github/workflows/build-windows.yml` runs on `windows-latest`
for pushes to `main` and `build/windows-validator` and for manual dispatch. It
has three jobs:

1. **Secret and safety scan** on `ubuntu-latest`, running
   `scripts/check-repo-safety.sh`.
2. **Build native Windows x64 package** on `windows-latest`, running
   `cargo test --locked --all-targets` and `scripts/build-windows.ps1`, then
   uploading the `svc-validator-windows-x64` artifact.
3. **Verify downloaded artifact** on `windows-latest`, re-downloading the
   artifact and running `scripts/verify-artifact.ps1` to check the checksum, PE
   architecture, manifest, CLI version/help, and fail-closed template rejection.

The workflow uses `permissions: contents: read` and pins third-party actions to
commit SHAs. The workflow itself does not publish a GitHub Release, sign the
artifact, or produce SLSA provenance; the existing GitHub prerelease was created
separately.

#### 8.1.9 CI artifact and GitHub prerelease status

At the evidence baseline, CI run
[`48223903374`](https://github.com/twiptalkapp-stack/svc-network/actions/runs/48223903374)
completed successfully for commit
`6902830debff7c7659e137b58f97668be19b740d`. The build job ran 17 unit tests and
12 integration tests on Windows (29 total, 0 failed) and produced the package.
The verify job passed all checks. The Actions artifact is named
`svc-validator-windows-x64` and contains
`svc-validator-0.1.0-windows-x64.zip`, `SHA256SUMS.txt`, and
`build-report.txt`.

There is also a **GitHub prerelease** named `SVC Windows Validator v0.1.0`
with tag `validator-v0.1.0`, targeting the same commit
`6902830debff7c7659e137b58f97668be19b740d`. It was published on
`2026-12-09T03:58:43Z` and is marked `prerelease: true`. Its single asset is
`svc-validator-0.1.0-windows-x64.zip` (194,832 bytes), whose SHA-256
`cf58541ded6a636c847237bcf66b242ca150505f217f94cd6eef890179aefd7a`
is identical to the inner zip produced by CI run `48223903374`. The packaged
binary was built from `git_sha=6902830debff` at `2026-12-09T03:51:17Z` and has
SHA-256 `2567ba9159708f9578c14540090feade6c4fdc53f290125b76714228a196a5ae`.

An earlier CI run, [`48223549020`](https://github.com/twiptalkapp-stack/svc-network/actions/runs/48223549020),
also passed 29 tests for commit `9bdc8a4af915d0bc601d62f1100762bae4b2b7fd`.
The supervisor source is unchanged between `9bdc8a4` and `6902830`; the later
commit updates `docs/VALIDATION-REPORT.md` only. The earlier package zip hash was
`771e7f555f857055507786310502600b0bc6198cb6d8ff53712235a59945f671` and the
earlier exe hash was
`a72c01a7b53384742f473b16a21a87e6b2b0fb58cd6c40efb8798c81c488c45b`.

The GitHub prerelease is **not a stable release**, is **not code-signed**, and
comes from an unmerged branch. PR
[#1](https://github.com/twiptalkapp-stack/svc-network/pull/1) remains open
(base `main` at `e606cb8a9dde8bf26056f977a78ac10c81d1a9f8`, head `6902830`).
The Actions artifact expires on `2027-01-08T03:51:18Z` (30-day retention); the
prerelease asset is a separate GitHub release asset. Exact hashes are recorded
in Appendix C.

#### 8.1.10 Limitations

The Windows supervisor has the following limitations:

- It does not contain the consensus node and cannot operate as a validator on
  its own.
- It ships no network parameters, genesis, chain ID, network ID, seeds, or
  checkpoints.
- It validates declared ports and seeds but does not configure the node's
  runtime P2P/RPC/seed settings.
- It does not enforce `node.startup_timeout_secs`.
- It does not confirm node readiness, synchronization, peer count, or validator
  health after start.
- It is a detached process with a pid file, not a Windows Service; it does not
  automatically restart after a crash or reboot.
- It uses forceful `taskkill /F` on Windows, which may cause an unclean
  shutdown.
- It has no log rotation, metrics endpoint, alerting, or dashboards.
- It does not encrypt backups or provide a restore command.
- It does not verify node binary signatures or provenance.
- It is not code-signed and has no SLSA provenance.
- It is not merged into `main`; it has a GitHub prerelease but no stable release.

### 8.2 Linux full nodes and validators

The repository does not provide a Linux validator package, a systemd unit, an
installation script, a CI job, or a published Linux artifact. The supervisor
source contains non-Windows fallbacks for default paths, process liveness, and
stop signals, but those fallbacks are not a supported, CI-tested deliverable.

A Linux validator deployment would require:

- the official SVC node binary for Linux, which is not in this repository;
- operator-supplied network parameters and genesis;
- an operator-managed service supervisor;
- operator-managed key custody and backups;
- independent verification and monitoring.

This document does **not** claim Linux support, Linux parity, or Linux production
readiness.

### 8.3 Android light clients

The README states that the project uses an "Android light-client architecture."
The repository contains no Android source, Gradle project, SDK, light-client
verifier, trust-root configuration, checkpoint mechanism, or APK/AAB artifact.
Android light-client support is therefore **specified only** and is not
production-ready on the evidence available here.

A production Android light client would require, at minimum:

- a defined light-client verification protocol;
- a trusted checkpoint or validator-set trust root;
- a secure key store and signing model;
- network parameters and bootstrap data;
- an audited implementation;
- a release and update channel.

None of these are present in the repository.

### 8.4 Cross-platform validator parity

Cross-platform validator parity is **not established**. The only CI-tested
deliverable is the Windows x64 supervisor. There is no Linux or Android
validator artifact, no shared conformance suite across platforms, and no
evidence that the operational behavior is identical across platforms.

### 8.5 Operational requirements

The repository does not specify hardware sizing, bandwidth, disk, or uptime
requirements for a validator. Those requirements depend on the official SVC
node, which is not in the repository. The following table records only what the
repository does and does not establish.

| Requirement | Repository status |
|---|---|
| Operating system | Windows 10/11 x64 is the documented supervisor target; Linux and Android are not supported deliverables |
| Architecture | x86-64 for the documented Windows supervisor; the supervisor rejects non-x64 node binaries |
| Official node binary | Not bundled; operator must obtain and verify it |
| Network parameters | Not supplied; operator must obtain them out-of-band |
| Genesis file and hash | Not supplied; operator must pin the hash in the profile |
| Seeds and peers | Not supplied; operator must verify them |
| PowerShell | 5.1+ for scripts |
| Rust/MSVC toolchain | Required only to build from source |
| Administrator access | Recommended for installation and machine `PATH` changes |
| Key custody | Operator responsibility; keys are never handled by the supervisor |
| Backups | Local copy with SHA-256 manifest; secrets excluded by default; no encryption or restore tool |
| Monitoring | `status`, `logs`, and `doctor` only; no metrics or alerting |
| Time synchronization | Not addressed by the supervisor; operator responsibility |
| Firewall and network exposure | RPC bind-all produces a warning; no firewall or TLS configuration is provided |
| Disk sizing and retention | Not specified; logs have no rotation policy |
| High availability | Not provided; no service supervision, clustering, or failover |

### 8.6 Monitoring

The supervisor provides:

- `status`: process liveness and pid/network/chain-ID/log metadata;
- `logs`: tail of the most recent log;
- `doctor`: environment and configuration diagnosis.

It does **not** provide:

- a metrics endpoint;
- Prometheus, OpenTelemetry, or other instrumentation;
- alerting;
- dashboards;
- peer-count, block-height, or sync-status checks;
- log rotation or retention;
- audit logging of operator actions.

Operators must add external monitoring if they need production-grade
observability. Logs may contain operational information and should be protected
and rotated by the operator.

### 8.7 Incident response

The repository provides guidance, not a formal incident-response plan, service
level, or on-call process.

For a suspected key compromise, `docs/KEY-MANAGEMENT.md` recommends:

1. Stop the validator with `svc-validator stop --profile <net>`.
2. Treat the key as compromised and rotate it per the official SVC process.
3. Remove the exposed file from local copies and, if it was committed, from git
   history with explicit approval.
4. Review host access logs.

For a suspected artifact compromise:

1. Do not run the artifact.
2. Compare its SHA-256 with the published checksum.
3. Rebuild from a pinned commit in a trusted environment.
4. Report the issue through the private vulnerability-reporting channel in
   `SECURITY.md`.

For a configuration error:

1. Stop the node.
2. Run `validate` and `doctor`.
3. Correct the configuration.
4. Run `start --dry-run` and inspect the resolved command before starting.

For an accidental mainnet activation attempt, the supervisor's fail-closed gates
should block the start unless both flags and the environment acknowledgement are
present. If they were set in error, unset them and do not start mainnet until the
readiness gates in Section 11 are satisfied.

### 8.8 Audit status

The repository contains no independent security audit report, no penetration
test report, no formal verification, and no bug bounty record. The threat and
readiness document recommends independent audits and a public bug bounty before
mainnet, but those are recommendations, not evidence that they occurred.

No audit claim is made in this document.

---

## 9. Networking, peer discovery, bootstrap, chain identity, genesis, and checkpoints

### 9.1 What is implemented

The supervisor implements only local, pre-launch checks related to networking:

- it validates that `rpc.listen` and `p2p.listen` are `tcp://host:port`
  endpoints with ports inside the profile's local isolation range;
- it warns when RPC binds to all interfaces;
- it validates that each comma-separated seed has the `nodeid@host:port` shape;
- it warns when the seed list is empty;
- it sets `SVC_NETWORK`, `SVC_CHAIN_ID`, `SVC_GENESIS_SHA256`, and `SVC_HOME` in
  the node's environment;
- it can include `{config}` in the launch command if the operator adds it.

It does **not** implement peer discovery, gossip, connection management, DNS
seeds, persistent-peer logic, NAT traversal, checkpoints, or light-client
verification. Those are node-level responsibilities and are not present in this
repository.

### 9.2 What is not defined

| Item | Status |
|---|---|
| Chain ID | Not present |
| Network ID | Not present |
| Genesis file | Not present |
| Genesis SHA-256 | Not present |
| Seed nodes | Not present |
| Persistent peers | Not present |
| DNS seeds | Not present |
| Bootnodes | Not present |
| Checkpoints | Not present |
| Checkpoint trust root | Not present |
| P2P protocol and handshake | Not defined |
| Peer discovery algorithm | Not defined |
| Gossip and block propagation | Not defined |
| Mempool propagation | Not defined |
| RPC API and authentication | Not defined |
| Fork/reorg and finality rules | Not defined |
| Light-client trust model | Not defined |

The repository and its history contain no authoritative values for these items.
The configuration templates use `REQUIRED_` placeholders. Unit tests and
validation examples contain synthetic identifiers such as `svc-testnet-1`,
`svc-mainnet-1`, `seed.example.net`, and `fixture-chain-not-official`. Those are
**test fixtures**, not network parameters, and must not be used to join any
network.

### 9.3 Chain identity and genesis

SVC's canonical identity is not defined by this code repository. It must be
defined by:

- the official genesis file and its SHA-256;
- the official chain ID;
- the official network ID;
- the official seed and persistent-peer set;
- the official checkpoints, if any;
- the official release-signing and announcement channels.

The supervisor can pin a genesis hash and compare it to a local file, but that
only proves the local file matches the configured hash. It does not prove the
hash is the authentic SVC genesis hash. The operator must obtain the hash through
multiple independent official channels and verify it out-of-band.

A fork of this repository can be made to look like SVC. It cannot become the
canonical SVC network without also controlling the canonical genesis, chain ID,
seed set, domains, release signing, and community recognition. Users should
verify official domains, hashes, and announcements before trusting any artifact
or network.

### 9.4 Bootstrap procedure (operator, as evidenced)

The repository supports the following operator procedure, but it does not
provide the values needed to complete it:

1. Obtain the official SVC node binary and network parameters through verified
   official channels.
2. Verify the node binary hash and confirm it is a Windows x64 PE file.
3. Obtain the official genesis file and its SHA-256 through independent
   channels.
4. Fill every `REQUIRED_` field in the profile configuration.
5. Run `svc-validator validate --profile <net>`.
6. Run `svc-validator start --profile <net> --dry-run` and inspect the exact
   launch command.
7. Start the node and check `status` and `logs`.
8. Confirm that the node's own configuration points to the same genesis, chain
   ID, network ID, seeds, and listeners that the supervisor validated.

This procedure is **not** evidence that a live testnet or mainnet exists. It is
the operational sequence the supervisor is designed to support once authentic
values are available.

### 9.5 Checkpoints

The repository contains no checkpoint file, checkpoint format, checkpoint
signing key, checkpoint trust root, or checkpoint verification logic. It
contains no light-client trust model. Checkpoints are **not defined**.

### 9.6 Testnet/mainnet network identity separation

The supervisor enforces local separation between the testnet and mainnet
profiles:

- the profile name must match the configuration `network`;
- chain ID and network ID must not contain the opposite network name;
- listener ports must fall inside the profile's local range;
- the node home must be inside the profile root;
- the genesis hash must match the pinned value;
- the node binary must be x64 PE;
- a live pid file from another network is not stopped.

These are profile-level safeguards. They do not prove that the node is connected
to the intended chain, and they do not replace chain-level domain separation.
The port ranges are local policy, not chain parameters.

---

## 10. Security model

### 10.1 Scope and assets

This security model covers the repository and the `svc-validator` supervisor. It
does not cover the external consensus node, the SVC protocol, Siviio, the
operator's host, or the operator's organizational controls, except where they
interact with the supervisor.

Assets in scope:

| Asset | Why it matters | Where it lives |
|---|---|---|
| Validator private keys | Control validator identity and signing; compromise can lead to slashing or loss of control | Outside the repository; operator-managed |
| Node binary | Executes consensus and network behavior | Outside the repository; operator-supplied |
| Genesis file and hash | Defines the chain the node joins | Outside the repository; operator-supplied and pinned in config |
| Profile configuration | Declares network identity, paths, listeners, seeds, and gates | Operator host; templates in repository |
| Supervisor binary | Controls node lifecycle and backups | Actions artifact, GitHub prerelease, or local build; not code-signed |
| Backups | Recover configuration and data | Operator host or offline storage |
| Logs | Diagnose behavior; may contain operational information | Operator host |
| Release artifact and checksums | Supply-chain integrity | GitHub Actions artifact and GitHub prerelease asset |
| Repository source and CI workflow | Build integrity and reviewability | GitHub public repository |

### 10.2 Trust assumptions

The supervisor's security claims assume:

- the operator obtains the node binary, genesis, chain ID, network ID, seeds,
  and checkpoints from authentic official channels;
- the operator verifies hashes and peer identities out-of-band;
- the operator's host is not compromised;
- the operating system and PowerShell installation are patched and trusted;
- administrator access is restricted and monitored;
- the operator's GitHub account and repository settings are protected;
- the CI runner, Rust toolchain, and pinned GitHub Actions are trusted;
- the node binary, after the PE x64 check, is the authentic official binary;
- the operator understands that the supervisor's checks are guardrails, not a
  sandbox or a consensus proof.

If any assumption fails, the supervisor's controls may be insufficient.

### 10.3 Threat model and mitigations

| Threat | Impact | Implemented mitigation | Residual risk |
|---|---|---|---|
| Cross-network configuration mix-up | Node joins the wrong network or uses the wrong data | Network identity check, cross-token guard, port isolation, data-directory isolation, pid ownership | Operator can still supply a wrong but non-placeholder chain ID or network ID |
| Placeholder launch | Node starts with incomplete parameters | Placeholder rejection; fail-closed validation | Operator can supply plausible but unverified values |
| Wrong node binary | Malicious or incompatible code runs | PE x86-64 header check | No signature, publisher, or provenance verification; a malicious PE x64 binary passes |
| Genesis substitution | Node joins a different chain | Genesis file SHA-256 pinning | The pin itself must be authentic; the supervisor does not verify the official hash |
| Seed poisoning | Node connects to malicious peers | Seed format validation only | No authenticity, reachability, or peer-ID verification |
| Key leakage | Validator identity compromise, slashing, fund loss | No key generation or storage; secret filenames excluded from backups; `.gitignore`; CI secret scan | Keys still live on the host; no HSM integration or encryption by the supervisor |
| Backup leakage | Key or configuration exposure | Secrets excluded by default; warning with `--include-secrets` | Local backups are not encrypted; operator must secure and encrypt them |
| Artifact tampering | Malicious supervisor binary | SHA-256 manifest; CI verify job; pinned actions; no third-party Rust dependencies | No code signing, Authenticode, or SLSA provenance; the Actions artifact is 30-day; the prerelease asset persists but is unsigned |
| Accidental mainnet activation | Premature mainnet operation | Two config flags plus environment acknowledgement; fail-closed defaults | Operator can set the flags; no independent approval enforcement |
| Supply-chain compromise | Malicious build or dependency | No third-party Rust dependencies; actions pinned to SHAs; `contents: read` permissions | Rust toolchain, Windows runner, GitHub, and the operator's build host are trusted |
| Impersonation or fork | Users mistake a fork for SVC | Public source; canonical genesis/chain ID/seed/domain/signing requirements documented | Social engineering, typosquatting, and fake releases remain possible |
| DoS or network partition | Validator downtime or isolation | Not addressed by the supervisor | Node-level and network-level behavior is unknown |
| Privilege abuse | Unauthorized install, PATH change, or process control | Administrator access recommended; explicit commands; pid ownership check | A local administrator can bypass the supervisor entirely |
| Log leakage | Operational information disclosure | Logs are local; no upload | No log rotation or redaction; logs may contain sensitive data |
| Forceful stop | Unclean shutdown, state corruption | None on Windows; `taskkill /F` is used | Node may not flush state gracefully |
| No service supervision | Downtime after crash or reboot | None | Operator must provide external service supervision |
| Stale or wrong status | False sense of health | Status reports process liveness only | No readiness, sync, peer, or validator-health check |
| Backup without restore test | Unrecoverable backup | SHA-256 manifest and metadata | No restore command or restore test |
| Governance capture | Unauthorized protocol changes | Not implemented | Governance mechanism is undefined; cannot be assessed |

### 10.4 Key custody

The repository's key-management guidance is:

- never commit keys;
- never package keys;
- generate keys locally with the official SVC node tooling;
- store key material on an encrypted volume or HSM;
- restrict file permissions to the service account;
- back up offline and encrypted;
- use separate keys and data roots per network;
- treat suspected exposure as compromise and rotate.

The supervisor enforces only a narrow part of this:

- it never generates, stores, packages, or transmits keys;
- it requires `node.home_dir` to be inside the profile root;
- it excludes known secret filenames from backups by default;
- it warns when `--include-secrets` is used.

It does not provide HSM integration, key encryption, access-control policy,
key rotation, or remote attestation. Key custody remains an operator
responsibility.

### 10.5 Backups

The supervisor's backup behavior:

- copies the profile tree to a timestamped destination;
- skips the `backups`, `run`, and `logs` directories;
- skips known secret filenames by default;
- writes `MANIFEST.sha256` with a SHA-256 for each copied file;
- writes `backup-meta.txt` with network, timestamp, source, file count, and
  whether secrets were included;
- supports `--include-secrets` with a warning;
- supports `--out` and `--force`.

It does not encrypt, sign, upload, or restore backups. Operators should treat
backups as sensitive, store them offline and encrypted, and test restoration.

### 10.6 Monitoring

The supervisor provides process liveness and log tailing, not health monitoring.
There is no metrics endpoint, alerting, dashboard, peer-count check, block-height
check, sync check, or validator-health check. Operators must add external
monitoring if they need production-grade observability.

### 10.7 Incident response

See Section 8.7 for the operator steps. The repository provides guidance only;
it does not provide a formal incident-response plan, on-call rotation, service
level, or forensic tooling.

### 10.8 Audit status

No independent audit, penetration test, formal verification, or bug bounty
record is present in the repository. The threat-readiness document recommends
these before mainnet. They have not been verified as completed.

### 10.9 Security disclosure

The branch's `SECURITY.md` asks reporters not to open a public issue for a
vulnerability and to use GitHub's private vulnerability reporting for the
repository. It defines the scope as the supervisor, build scripts, CI workflow,
configuration templates, and documentation, and states that the repository does
not contain the consensus node, genesis files, network parameters, or keys.

The security policy is a process document. It does not by itself guarantee a
response time, a fix, or a disclosure timeline.

---

## 11. Testnet and mainnet separation, readiness gates, and launch

### 11.1 Separation guarantees implemented by the supervisor

| Guarantee | Implementation |
|---|---|
| Identity | Config `network` must equal `--profile`. |
| Cross-token guard | Chain ID or network ID containing the opposite network name is rejected. |
| Port isolation | Listener ports must fall inside the profile's local range: testnet `26000-26999`, mainnet `36000-36999`. |
| Data isolation | `node.home_dir` must resolve inside the selected profile root. |
| Genesis pinning | The SHA-256 of the genesis file must equal the configured hash. |
| Binary sanity | The node executable must be a Windows x64 PE. |
| Pid ownership | `stop` refuses a live pid file that belongs to another network. |
| Mainnet fail-closed | Mainnet requires both security flags and `SVC_MAINNET_ACK=I_ACKNOWLEDGE_MAINNET_RISK`. |
| Testnet flag hygiene | Testnet requires both mainnet flags to be false. |

These guarantees are local profile safeguards. They do not prove that the node
is connected to the intended chain, and they do not replace chain-level domain
separation.

### 11.2 Testnet status

- `config/testnet.toml` is a template with `REQUIRED_` placeholders.
- No testnet chain ID, network ID, genesis file, genesis hash, seed list, or
  persistent-peer list is present in the repository.
- No public testnet endpoint, faucet, explorer, or status page is present in the
  repository.
- No evidence of a live testnet or a sustained multi-validator testnet is
  present in the repository.
- The README states that testnet tokens have no monetary value.

Testnet is therefore **profile scaffolding**, not a live network that can be
joined from repository evidence.

### 11.3 Mainnet status

Mainnet is **not active**. The README states that mainnet remains inactive and is
not available for production use. The mainnet profile is fail-closed by default.
Starting mainnet requires:

1. verified official mainnet chain ID, network ID, genesis file, genesis hash,
   and seeds;
2. `security.allow_mainnet = true`;
3. `security.mainnet_acknowledged = true`;
4. `SVC_MAINNET_ACK=I_ACKNOWLEDGE_MAINNET_RISK`;
5. a completed security review and explicit founder approval, per the repository
   documentation.

The repository does not contain the verified mainnet parameters, genesis,
seeds, audit evidence, operator identities, or key-custody evidence needed to
satisfy these conditions. The supervisor's gates are necessary but not
sufficient for mainnet activation.

### 11.4 Readiness gates

| Gate | Status | Evidence |
|---|---|---|
| Consensus node source or reproducible binary published | **No** | Not in repository |
| Protocol specification published | **No** | Not in repository |
| Genesis file and SHA-256 published | **No** | Not in repository |
| Chain ID and network ID published | **No** | Not in repository |
| Seed and persistent-peer list published and verified | **No** | Not in repository |
| Checkpoints and light-client trust root defined | **No** | Not in repository |
| Staking, delegation, finality, and slashing specified and implemented | **No** | Not in repository |
| Token, vesting, treasury, and participation mechanics implemented or documented | **No** | Not in repository |
| Governance and upgrade process specified | **No** | Not in repository |
| Independent security audit published | **No** | No evidence |
| Public bug bounty established | **No** | No evidence |
| Sustained multi-validator testnet soak | **No** | No evidence |
| DoS and partition testing | **No** | No evidence |
| Windows artifact built and verified | **Partial** | Actions artifact and GitHub prerelease built and verified; unsigned, not a stable release |
| Windows artifact code-signed / SLSA provenance | **No** | No signing or provenance step |
| Linux validator package and service unit | **No** | Not provided |
| Android light client | **No** | Not implemented |
| Cross-platform parity | **No** | Not established |
| Monitoring, alerting, and runbooks | **No** | Guidance only |
| Key custody and HSM arrangements | **No evidence** | Operator responsibility |
| Operator identities and validator set | **No** | Not in repository |
| Independent validation of network parameters | **No** | Not in repository |
| Founder approval for mainnet | **No evidence** | Required but not recorded in repository |
| Legal and regulatory review | **No evidence** | Not in repository |

### 11.5 Launch process

The repository does not define a dated launch process. The evidence supports
only the following sequence of gates:

1. Freeze and publish the official genesis, chain ID, network ID, and seed list.
2. Publish the genesis SHA-256 and release checksums through multiple independent
   official channels.
3. Produce reproducible, signed release artifacts and a verification guide.
4. Complete independent security audits and a sustained multi-validator testnet
   soak.
5. Establish monitoring, incident response, key custody, and operator
   identities.
6. Complete the security review and obtain explicit founder approval.
7. Activate mainnet only after the supervisor's fail-closed gates and the
   independent readiness gates are satisfied.

This is a list of prerequisites, not a schedule or a commitment. No launch date
is stated or implied.

### 11.6 Mainnet must remain disabled until the gates are satisfied

Mainnet must remain disabled and fail-closed pending:

- authentic network parameters;
- an authentic genesis file and verified hash;
- trusted peers and checkpoints;
- identified operator identities;
- secure key custody;
- independent validation and audit.

No statement in this document authorizes mainnet activation.

---

## 12. Roadmap and non-goals

### 12.1 Roadmap: required work items, not commitments

The following work items are required to close the gaps in this document. They
are derived from the repository's own readiness documentation and from the
blockers in Section 0.3. No dates, sequencing commitments, or delivery promises
are implied.

| Work item | Why it is required | Current status |
|---|---|---|
| Publish the consensus node source or reproducible binary | Consensus cannot be verified without it | Not present |
| Publish a protocol specification | Staking, finality, slashing, fees, execution, and governance need defined rules | Not present |
| Publish genesis, chain ID, network ID, and genesis hash | The network needs a canonical identity | Not present |
| Publish verified seed, peer, and checkpoint data | Bootstrap and light-client trust need authenticity | Not present |
| Implement or specify staking, delegation, rewards, unbonding, finality, and slashing | Core Proof-of-Stake mechanics are undefined | Not present |
| Implement or specify token, vesting, treasury, and participation mechanics | Allocation policy needs deterministic enforcement | Not present |
| Implement or specify governance and upgrade processes | Decentralized governance is a stated goal, not an implementation | Not present |
| Complete independent security audits and a public bug bounty | Security claims need external review | No evidence |
| Run a sustained multi-validator testnet soak | Operational readiness needs evidence | No evidence |
| Perform DoS, partition, and upgrade testing | Resilience needs evidence | No evidence |
| Produce signed Windows releases with provenance | The Actions artifact and prerelease are unsigned; no signed stable release exists | Not present |
| Provide Linux packaging and a service unit | Linux operation is not supported today | Not present |
| Implement an Android light client | Android is a stated architecture, not an implementation | Not present |
| Establish cross-platform conformance tests | Parity is not established | Not present |
| Add monitoring, alerting, and runbooks | Production operations need observability | Guidance only |
| Document key custody and HSM arrangements | Key risk is operator-managed and unverified | Guidance only |
| Complete legal and regulatory review | Public distribution and operation need review | No evidence |
| Complete mainnet readiness review and founder approval | Mainnet activation is gated | Not recorded |

### 12.2 Non-goals

This document and the current repository do **not** aim to:

- activate mainnet;
- claim that SVC is production-ready;
- claim that the supervisor is a consensus node;
- claim that Siviio controls or does not control SVC beyond the stated project
  position;
- set or predict SVC price;
- guarantee a token listing, liquidity, or return;
- provide investment, legal, or tax advice;
- disclose private keys, credentials, or sensitive operational details;
- invent consensus parameters, chain IDs, genesis hashes, seed nodes, checkpoint
  hashes, staking yields, fee schedules, block times, validator thresholds,
  slashing rules, governance quorum, or audit results;
- change tokenomics, code, configuration, consensus, secrets, deployment,
  network activation, or release settings;
- create a second canonical whitepaper.

---

## 13. Glossary

| Term | Meaning in this document |
|---|---|
| **SVC** | The SVC Network protocol and token described in this document. |
| **Siviio** | The separate application platform. Siviio must not control SVC consensus or price, and Siviio must remain usable without SVC. |
| **Validator** | A node that participates in consensus under the official SVC protocol. The repository does not contain the consensus node. |
| **Full node** | A node that maintains and validates the chain state. Not implemented in this repository. |
| **Light client** | A client that verifies chain data without storing full state. The README mentions an Android light-client architecture; no implementation is present. |
| **Proof-of-Stake (PoS)** | A consensus family stated in the README. No PoS implementation or parameters are present in the repository. |
| **CometBFT** | A consensus engine named in the README. No integration or configuration is present in the repository. |
| **Genesis** | The initial chain state and identity. No genesis file is present in the repository. |
| **Chain ID** | The identifier of a chain. Not present in the repository. |
| **Network ID** | A network identifier used by the configuration. No authoritative value is present in the repository. |
| **Seed node** | A peer used for initial discovery, in the form `nodeid@host:port`. No authoritative seed list is present. |
| **Persistent peer** | A peer the node keeps connected. Not defined in the repository. |
| **Checkpoint** | A trusted reference point for synchronization or light-client verification. Not defined in the repository. |
| **Finality** | The condition under which a block cannot be reverted. Not defined in the repository. |
| **Slashing** | A penalty applied for protocol violations. Not defined in the repository. |
| **Staking** | Locking tokens to participate in consensus. Not defined in the repository. |
| **Delegation** | Assigning stake to a validator. The README calls it a framework; no implementation is present. |
| **Vesting** | A schedule for releasing locked tokens. The approved policy is 48 monthly founder tranches and separate 24-month other-founder grants; on-chain enforcement is not demonstrated. |
| **Tranche** | A scheduled portion of a vesting allocation. |
| **Cliff** | A period before any vesting occurs. The founder allocation has no cliff; other-founder grants are unspecified. |
| **Treasury** | The 500,000,000 SVC allocation described as circulating at genesis. Custody and governance are unspecified. |
| **Maximum supply** | The approved cap of 10,000,000,000 SVC. It is not the circulating supply. |
| **Circulating supply** | Tokens that are liquid and transferable. The only amount explicitly identified as circulating at genesis is the 500,000,000 SVC treasury allocation. |
| **Base unit** | The smallest unit at 8 decimal places. 1 SVC = 100,000,000 base units. |
| **Profile** | A per-network supervisor configuration (`testnet` or `mainnet`). |
| **Fail-closed** | A design in which the default state is disabled and activation requires explicit, verified conditions. |
| **PE** | Portable Executable, the Windows binary format. The supervisor checks for x86-64 PE. |
| **MSVC** | Microsoft Visual C++ toolchain. The Windows build requires the `x86_64-pc-windows-msvc` target. |
| **SHA-256** | A cryptographic hash function (FIPS 180-4) used for genesis pinning and artifact/backup manifests. |
| **CI** | Continuous integration. The repository uses GitHub Actions. |
| **Artifact** | A build output uploaded by CI or attached to a release. The Windows Actions artifact is not itself a GitHub Release; a separate prerelease exists. |
| **Supervisor** | The `svc-validator` control-plane program. It is not a consensus node. |
| **Placeholder** | A configuration value that has not been replaced with a verified official value, such as `REQUIRED_...`. |

---

## 14. References and source map

### 14.1 Repository and baseline

| Reference | Link |
|---|---|
| Repository | https://github.com/twiptalkapp-stack/svc-network |
| `main` baseline | https://github.com/twiptalkapp-stack/svc-network/tree/e606cb8a9dde8bf26056f977a78ac10c81d1a9f8 |
| Implementation branch baseline | https://github.com/twiptalkapp-stack/svc-network/tree/6902830debff7c7659e137b58f97668be19b740d |
| Open PR #1 | https://github.com/twiptalkapp-stack/svc-network/pull/1 |
| CI run `48223903374` | https://github.com/twiptalkapp-stack/svc-network/actions/runs/48223903374 |
| CI build job | https://github.com/twiptalkapp-stack/svc-network/actions/runs/48223903374/job/148030779265 |
| CI verify job | https://github.com/twiptalkapp-stack/svc-network/actions/runs/48223903374/job/148031103846 |
| CI secret-scan job | https://github.com/twiptalkapp-stack/svc-network/actions/runs/48223903374/job/148030703646 |
| GitHub prerelease `validator-v0.1.0` | https://github.com/twiptalkapp-stack/svc-network/releases/tag/validator-v0.1.0 |
| Prerelease asset | https://github.com/twiptalkapp-stack/svc-network/releases/download/validator-v0.1.0/svc-validator-0.1.0-windows-x64.zip |
| Earlier CI run `48223549020` (historical) | https://github.com/twiptalkapp-stack/svc-network/actions/runs/48223549020 |

### 14.2 `main` documents

| Document | Link |
|---|---|
| `README.md` | https://github.com/twiptalkapp-stack/svc-network/blob/e606cb8a9dde8bf26056f977a78ac10c81d1a9f8/README.md |
| `.gitignore` | https://github.com/twiptalkapp-stack/svc-network/blob/e606cb8a9dde8bf26056f977a78ac10c81d1a9f8/.gitignore |

### 14.3 Implementation branch documents

| Document | Link |
|---|---|
| `README.md` | https://github.com/twiptalkapp-stack/svc-network/blob/6902830debff7c7659e137b58f97668be19b740d/README.md |
| `SECURITY.md` | https://github.com/twiptalkapp-stack/svc-network/blob/6902830debff7c7659e137b58f97668be19b740d/SECURITY.md |
| `docs/INSTALL-WINDOWS.md` | https://github.com/twiptalkapp-stack/svc-network/blob/6902830debff7c7659e137b58f97668be19b740d/docs/INSTALL-WINDOWS.md |
| `docs/KEY-MANAGEMENT.md` | https://github.com/twiptalkapp-stack/svc-network/blob/6902830debff7c7659e137b58f97668be19b740d/docs/KEY-MANAGEMENT.md |
| `docs/NETWORKS.md` | https://github.com/twiptalkapp-stack/svc-network/blob/6902830debff7c7659e137b58f97668be19b740d/docs/NETWORKS.md |
| `docs/THREAT-READINESS.md` | https://github.com/twiptalkapp-stack/svc-network/blob/6902830debff7c7659e137b58f97668be19b740d/docs/THREAT-READINESS.md |
| `docs/VALIDATION-REPORT.md` | https://github.com/twiptalkapp-stack/svc-network/blob/6902830debff7c7659e137b58f97668be19b740d/docs/VALIDATION-REPORT.md |

### 14.4 Implementation source and tests

| Path | Link |
|---|---|
| `Cargo.toml` | https://github.com/twiptalkapp-stack/svc-network/blob/6902830debff7c7659e137b58f97668be19b740d/Cargo.toml |
| `Cargo.lock` | https://github.com/twiptalkapp-stack/svc-network/blob/6902830debff7c7659e137b58f97668be19b740d/Cargo.lock |
| `build.rs` | https://github.com/twiptalkapp-stack/svc-network/blob/6902830debff7c7659e137b58f97668be19b740d/build.rs |
| `src/main.rs` | https://github.com/twiptalkapp-stack/svc-network/blob/6902830debff7c7659e137b58f97668be19b740d/src/main.rs |
| `src/config.rs` | https://github.com/twiptalkapp-stack/svc-network/blob/6902830debff7c7659e137b58f97668be19b740d/src/config.rs |
| `src/ops.rs` | https://github.com/twiptalkapp-stack/svc-network/blob/6902830debff7c7659e137b58f97668be19b740d/src/ops.rs |
| `src/pe.rs` | https://github.com/twiptalkapp-stack/svc-network/blob/6902830debff7c7659e137b58f97668be19b740d/src/pe.rs |
| `src/sha256.rs` | https://github.com/twiptalkapp-stack/svc-network/blob/6902830debff7c7659e137b58f97668be19b740d/src/sha256.rs |
| `src/util.rs` | https://github.com/twiptalkapp-stack/svc-network/blob/6902830debff7c7659e137b58f97668be19b740d/src/util.rs |
| `tests/cli.rs` | https://github.com/twiptalkapp-stack/svc-network/blob/6902830debff7c7659e137b58f97668be19b740d/tests/cli.rs |
| `config/testnet.toml` | https://github.com/twiptalkapp-stack/svc-network/blob/6902830debff7c7659e137b58f97668be19b740d/config/testnet.toml |
| `config/mainnet.toml` | https://github.com/twiptalkapp-stack/svc-network/blob/6902830debff7c7659e137b58f97668be19b740d/config/mainnet.toml |
| `.github/workflows/build-windows.yml` | https://github.com/twiptalkapp-stack/svc-network/blob/6902830debff7c7659e137b58f97668be19b740d/.github/workflows/build-windows.yml |
| `scripts/build-windows.ps1` | https://github.com/twiptalkapp-stack/svc-network/blob/6902830debff7c7659e137b58f97668be19b740d/scripts/build-windows.ps1 |
| `scripts/install-windows.ps1` | https://github.com/twiptalkapp-stack/svc-network/blob/6902830debff7c7659e137b58f97668be19b740d/scripts/install-windows.ps1 |
| `scripts/verify-artifact.ps1` | https://github.com/twiptalkapp-stack/svc-network/blob/6902830debff7c7659e137b58f97668be19b740d/scripts/verify-artifact.ps1 |
| `scripts/check-repo-safety.sh` | https://github.com/twiptalkapp-stack/svc-network/blob/6902830debff7c7659e137b58f97668be19b740d/scripts/check-repo-safety.sh |

### 14.5 Standards and external references

- FIPS 180-4, *Secure Hash Standard (SHS)*, for SHA-256.
- Microsoft PE/COFF specification, for the Windows executable format.
- TOML v1.0.0, for the configuration syntax; the supervisor implements a strict
  subset described in Appendix B.
- GitHub Actions documentation, for workflow semantics and artifact retention.

No external audit report, token listing, price source, or legal document is
referenced because none is present in the repository.

---

## 15. Version history and document control

| Version | Date | Status | Notes |
|---|---|---|---|
| `1.0.0-candidate.1` | 9 December 2026 | Publication candidate | First repository-grounded technical reference. Not final v1.0.0. Records the supervisor, Actions artifact, GitHub prerelease, approved allocation, security posture, readiness gates, and publication blockers. |
| `0.1.0` | Not recorded in this repository | Superseded draft | Earlier draft referenced by the founder. It is not present in this repository's history and was not used as evidence for this document. |

### 15.1 Document control

- **Canonical file:** `WHITEPAPER.md` at the repository root.
- **Supersedes:** the earlier v0.1.0 draft referenced by the founder.
- **Evidence baseline:** `main` at `e606cb8a9dde8bf26056f977a78ac10c81d1a9f8`;
  implementation branch at `6902830debff7c7659e137b58f97668be19b740d`; CI run
  `48223903374`; GitHub prerelease `validator-v0.1.0`.
- **Review status:** not independently reviewed or audited.
- **Approval status:** not approved as final v1.0.0.
- **Change control:** substantive changes require a new version, an updated
  evidence baseline, and an updated traceability appendix. Do not silently edit
  a published version.
- **Duplicate policy:** keep this file as the single canonical whitepaper. Link
  to it from `README.md` and any documentation index; do not create a second
  conflicting whitepaper.

### 15.2 Next review triggers

This candidate should be revised when any of the following occurs:

- a consensus node or protocol specification is published;
- genesis, chain ID, network ID, seeds, or checkpoints are published;
- token, vesting, treasury, or governance modules are published;
- an independent audit or testnet report is published;
- the Windows supervisor is merged, promoted to a stable release, or code-signed;
- Linux or Android deliverables are published;
- mainnet activation is proposed;
- the approved token allocation changes.

---

## 16. Disclaimer

This document is provided for informational purposes only. It is not financial,
investment, legal, tax, or accounting advice, and it is not an offer or
solicitation to buy or sell any token or security.

SVC Network is under development. Mainnet is not active. No mainnet launch,
token listing, market price, liquidity, or investment return is guaranteed.
Testnet tokens have no monetary value.

The repository does not contain a consensus node, protocol specification,
genesis file, verified network parameters, token module, vesting module, or
governance module. Statements about those subjects are limited to what the
repository evidence supports. Where the repository contains no evidence, this
document says so rather than supplying a value.

Forward-looking statements in this document describe required work items and
readiness gates, not commitments or predictions. Actual outcomes may differ.

Do not rely on this document as the sole basis for operating a validator,
joining a network, or making an investment decision. Verify official domains,
release hashes, genesis hashes, and network parameters through multiple
independent official channels.

The supervisor package declares Apache-2.0 in `Cargo.toml`. The repository does
not contain a separate documentation license. Nothing in this document grants
rights beyond those in the applicable repository licenses.

If this document conflicts with a later official specification, genesis file,
audit report, or governance decision, the later official document controls.

---

## Appendix A. Traceability matrix

The following table maps important claims to repository evidence. Paths are
relative to the repository root. Commit `main` is
`e606cb8a9dde8bf26056f977a78ac10c81d1a9f8`; commit `impl` is
`6902830debff7c7659e137b58f97668be19b740d`.

| Claim | Evidence path | Commit | Status |
|---|---|---|---|
| `main` contains only `README.md` and `.gitignore` | `git ls-tree -r --name-only main` | `main` | Verified |
| The supervisor is not merged into `main` | Branch tree; `main` tree | `main`, `impl` | Verified |
| The supervisor is a Rust package named `svc-validator`, version `0.1.0`, edition 2021, MSRV 1.74, Apache-2.0 | `Cargo.toml` | `impl` | Verified |
| The supervisor has no third-party Rust dependencies | `Cargo.lock` contains only `svc-validator` | `impl` | Verified |
| The supervisor contains no consensus logic | `src/main.rs` module doc; module list (`config`, `ops`, `pe`, `sha256`, `util`) | `impl` | Verified |
| The supervisor ships no network parameters | `config/testnet.toml`, `config/mainnet.toml` use `REQUIRED_` placeholders; `docs/NETWORKS.md` states none exist | `impl` | Verified |
| The supervisor supports install, validate, show, start, stop, status, logs, backup, doctor, version, help | `src/main.rs` usage and dispatch | `impl` | Verified |
| The supervisor validates network identity, chain ID format, cross-network tokens, placeholders, genesis existence/hash, node PE x64, data-directory isolation, launch command, port ranges, seeds, and mainnet gates | `src/config.rs` `validate` | `impl` | Verified |
| The supervisor implements SHA-256 for genesis pinning and manifests | `src/sha256.rs`; `src/config.rs` genesis check; `src/util.rs` manifest | `impl` | Verified |
| The supervisor implements PE x86-64 inspection | `src/pe.rs` | `impl` | Verified |
| The supervisor uses local port ranges testnet `26000-26999` and mainnet `36000-36999` | `src/config.rs` `Network::port_range` | `impl` | Verified |
| The supervisor's port ranges are local policy, not chain parameters | `src/config.rs` comment; `docs/NETWORKS.md` | `impl` | Verified |
| Mainnet is fail-closed by default | `config/mainnet.toml`; `src/config.rs`; `src/ops.rs` `cmd_start` | `impl` | Verified |
| Mainnet start requires `SVC_MAINNET_ACK=I_ACKNOWLEDGE_MAINNET_RISK` | `src/ops.rs` `cmd_start` | `impl` | Verified |
| Testnet requires mainnet flags to be false | `src/config.rs` `validate` | `impl` | Verified |
| `start` sets `SVC_NETWORK`, `SVC_CHAIN_ID`, `SVC_GENESIS_SHA256`, `SVC_HOME` | `src/ops.rs` `cmd_start` | `impl` | Verified |
| `start` does not pass `network_id`, RPC/P2P listeners, or seeds directly to the node | `src/ops.rs` `cmd_start`; `src/config.rs` fields; template command | `impl` | Verified |
| `node.startup_timeout_secs` is parsed and displayed but not enforced | `src/config.rs`; `src/ops.rs` `cmd_show` and dry-run only | `impl` | Verified |
| `stop` uses `taskkill /T /F` on Windows | `src/ops.rs` `cmd_stop` | `impl` | Verified |
| `status` checks process liveness, not sync or health | `src/ops.rs` `cmd_status` | `impl` | Verified |
| `backup` excludes known secret filenames by default and writes a SHA-256 manifest | `src/ops.rs` `cmd_backup`; `src/util.rs` `is_secret_filename`; `tests/cli.rs` | `impl` | Verified |
| `doctor` checks environment, config, binary architecture, and mainnet gate | `src/ops.rs` `cmd_doctor` | `impl` | Verified |
| 17 unit tests and 12 integration tests pass on Windows CI | CI run `48223903374` build job log | `impl` | Verified |
| CI runs secret scan, build/test/package, and artifact verification | `.github/workflows/build-windows.yml`; CI run `48223903374` | `impl` | Verified |
| CI pins third-party actions to commit SHAs and uses `contents: read` | `.github/workflows/build-windows.yml` | `impl` | Verified |
| CI produces a Windows x64 artifact with SHA-256 checksums | CI run `48223903374`; artifact `svc-validator-windows-x64`; `SHA256SUMS.txt` | `impl` | Verified |
| A GitHub prerelease and tag `validator-v0.1.0` exist; no stable release exists | GitHub Releases and tags API; release target `6902830`; `prerelease: true` | repository | Verified |
| The prerelease asset is the CI inner zip from run `48223903374` | Asset SHA-256 `cf5854...`; CI `SHA256SUMS.txt`; `BUILD-INFO.txt` | `impl` | Verified |
| The supervisor source is unchanged between `9bdc8a4` and `6902830`; only `docs/VALIDATION-REPORT.md` changed | `git diff --stat 9bdc8a4 6902830` | `impl` | Verified |
| The Actions artifact is unsigned and expires after 30 days; the prerelease asset persists but is unsigned | Workflow has no signing step; artifact expiration `2027-01-08T03:51:18Z`; release asset exists | `impl` | Verified |
| `docs/VALIDATION-REPORT.md` is stale on the latest run and release status | It records the `9bdc8a4` run and says no release was published; run `48223903374` and prerelease `validator-v0.1.0` now exist | `impl` | Verified discrepancy |
| The README states Proof-of-Stake and CometBFT | `README.md` | `main` | Specified only |
| The README states an Android light-client architecture | `README.md` | `main` | Specified only |
| The README states independence from Siviio and no Siviio requirement | `README.md` | `main` | Specified only |
| The README states a maximum supply of 10 billion SVC and 8 decimals | `README.md` | `main` | Specified and approved |
| The approved allocation is 500M treasury, 2.5B founder, 500M other founders, 6.5B participation | `README.md`; founder-approved allocation | `main` | Approved policy |
| The founder allocation is 48 monthly tranches over four years, no cliff | Founder-approved allocation; not in repository code | — | Approved policy; enforcement unverified |
| The other-founder allocation is 500M held in the user's wallet with separate 24-month grants | Founder-approved allocation; not in repository code | — | Approved policy; enforcement unverified |
| The participation allocation is 6.5B for meaningful contributions only | Founder-approved allocation; not in repository code | — | Approved policy; mechanism undefined |
| No token, vesting, treasury, or governance module exists | Repository tree | `main`, `impl` | Verified absence |
| No genesis, chain ID, network ID, genesis hash, seed, or checkpoint exists | Repository tree; templates; `docs/NETWORKS.md` | `main`, `impl` | Verified absence |
| No independent audit or bug bounty record exists | Repository tree; docs recommend but do not report audits | `impl` | Verified absence |
| Mainnet is not active | `README.md`; `config/mainnet.toml`; supervisor fail-closed | `main`, `impl` | Verified |
| Linux and Android implementations are absent | Repository tree | `main`, `impl` | Verified absence |
| No legal or regulatory review is present | Repository tree | `main`, `impl` | Verified absence |

### A.1 Synthetic values in tests

The following values appear in tests or validation examples and are **not**
network parameters:

- `svc-testnet-1`
- `svc-mainnet-1`
- `seed.example.net`
- `fixture-chain-not-official`
- dummy PE headers and dummy genesis files

They exist only to exercise parsing, validation, and fail-closed behavior. Do not
use them to join any network.

### A.2 Reproducing the repository checks

```bash
git clone https://github.com/twiptalkapp-stack/svc-network.git
cd svc-network
git rev-parse HEAD
git ls-tree -r --name-only main
git ls-tree -r --name-only origin/build/windows-validator
```

To reproduce the Windows build and tests, check out
`build/windows-validator` at `6902830debff7c7659e137b58f97668be19b740d` on a
Windows x64 host with the MSVC Rust toolchain and run:

```powershell
cargo test --locked --all-targets
pwsh ./scripts/build-windows.ps1 -OutDir dist
pwsh ./scripts/verify-artifact.ps1 -Path dist/svc-validator-0.1.0-windows-x64.zip
```

The CI run is the authoritative build record for this document.

---

## Appendix B. Configuration reference

### B.1 Profile fields

The supervisor parses a deliberately small TOML subset. The following fields are
read:

| Field | Type | Default | Validation |
|---|---|---|---|
| `schema_version` | integer | `1` | Must equal `1`. |
| `network` | string | empty | Must equal the selected `--profile` (`testnet` or `mainnet`). |
| `chain.chain_id` | string | empty | Required; not a placeholder; maximum 64 characters; ASCII letters, digits, `-`, `.`, `_` only; must not contain the opposite network name. |
| `chain.network_id` | string | empty | Required; not a placeholder; must not contain the opposite network name. No format or length check beyond that. |
| `chain.genesis_file` | string | empty | Required; not a placeholder; must exist and be a file. |
| `chain.genesis_sha256` | string | empty | Required; exactly 64 hexadecimal characters; must match the SHA-256 of the genesis file. |
| `node.binary` | string | empty | Required; not a placeholder; must exist; must be a Windows PE x86-64 executable. |
| `node.home_dir` | string | empty | Required; not a placeholder; must resolve inside the selected profile root. |
| `node.command` | array of strings | empty | Required; non-empty; first element must be exactly `{binary}`; only `{binary}`, `{home}`, `{chain_id}`, `{network}`, `{config}` are allowed. |
| `node.moniker` | string | `svc-validator` | Empty value produces a warning; default is used. |
| `node.startup_timeout_secs` | integer | `30` | Minimum 1; parsed and displayed, but not enforced by `start`. |
| `rpc.listen` | string | empty | Required; `tcp://host:port`; port must be inside the profile range. |
| `p2p.listen` | string | empty | Required; `tcp://host:port`; port must be inside the profile range. |
| `p2p.seeds` | string | empty | Optional; comma-separated `nodeid@host:port`; empty value produces a warning. |
| `security.allow_mainnet` | boolean | `false` | Must be false for testnet; must be true for mainnet. |
| `security.mainnet_acknowledged` | boolean | `false` | Must be false for testnet; must be true for mainnet. |

### B.2 Parser behavior

The parser supports:

- table headers such as `[chain]`, `[node]`, `[rpc]`, `[p2p]`, `[security]`;
- quoted strings with `\"`, `\\`, `\n`, and `\t` escapes;
- literal strings in single quotes, useful for Windows paths;
- integers with optional underscores;
- booleans `true` and `false`;
- arrays of double-quoted strings.

It rejects:

- duplicate keys;
- unterminated strings or arrays;
- invalid table or key names;
- unsupported escapes;
- non-string array items;
- values it cannot parse.

It does not support full TOML: there are no floats, dates, inline tables,
multi-line strings, nested arrays, or inline comments. Unknown keys are parsed
and stored but are not read by the configuration struct; they are not rejected.
A typo in an optional key may therefore go unnoticed if the key is not required.

### B.3 Exit codes

| Code | Meaning |
|---|---|
| `0` | Success. |
| `1` | Runtime failure (for example, process launch or file I/O). |
| `2` | Usage error (missing or invalid argument). |
| `3` | Validation failure (configuration, doctor, or fail-closed gate). |

### B.4 Command options

| Option | Meaning |
|---|---|
| `--profile <testnet\|mainnet>` | Required for operational commands. |
| `--root <dir>` | Installation root. |
| `--config <file>` | Configuration file. |
| `--json` | Machine-readable output for `validate` and `status`. |
| `--dry-run` | Validate and print the launch command without starting. |
| `--foreground` | Keep the supervisor attached to the node process. |
| `--tail <n>` | Number of log lines to print. |
| `--out <dir>` | Backup destination. |
| `--include-secrets` | Include validator key files in a backup (off by default). |
| `--force` | Overwrite an existing config or backup destination. |

### B.5 Default paths

| Platform | Default root |
|---|---|
| Windows | `%ProgramData%\SVC\svc-validator` |
| Non-Windows | `$HOME/.svc/svc-validator` |

The default configuration path is
`<root>\<network>\config\validator.toml` on Windows, with the platform separator
on other systems. Linux is not a supported deliverable even though non-Windows
defaults exist.

---

## Appendix C. CI artifact, prerelease, and verification record

### C.1 Latest run identity

| Item | Value |
|---|---|
| Workflow | `build-windows-validator` |
| Run ID | `48223903374` |
| Run URL | https://github.com/twiptalkapp-stack/svc-network/actions/runs/48223903374 |
| Head branch | `build/windows-validator` |
| Head commit | `6902830debff7c7659e137b58f97668be19b740d` |
| Run status | Completed successfully |
| Created | `2026-12-09T03:50:25Z` |
| Completed | `2026-12-09T03:51:41Z` |

### C.2 Jobs

| Job | Runner | Result | Notes |
|---|---|---|---|
| Secret and safety scan | `ubuntu-latest` | Success | `scripts/check-repo-safety.sh` passed all checks |
| Build native Windows x64 package | `windows-latest` | Success | 17 unit tests + 12 integration tests passed; package built and uploaded |
| Verify downloaded artifact | `windows-latest` | Success | Checksum, PE x86-64, manifest, version, help, and fail-closed template checks passed |

### C.3 Test results

From the build job log:

```text
running 17 tests
test result: ok. 17 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out

running 12 tests
test result: ok. 12 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out
```

Total: **29 unique tests passed, 0 failed** on Windows. The build script repeats
the test run during packaging; the counts above are the unit and integration
test suites, not a sum of repeated runs.

### C.4 Actions artifact identity and hashes

| Item | Value |
|---|---|
| Artifact name | `svc-validator-windows-x64` |
| Artifact ID | `16246748974` |
| Artifact size | 194,239 bytes |
| Artifact digest (GitHub API) | `sha256:7aac524e5188cee5f5523aff502626c3859c6b428e31df512c39525f9d044260` |
| Artifact created | `2026-12-09T03:51:19Z` |
| Artifact expires | `2027-01-08T03:51:18Z` |
| Inner package zip | `svc-validator-0.1.0-windows-x64.zip` |
| Inner package zip size | 194,832 bytes |
| Inner package zip SHA-256 | `cf58541ded6a636c847237bcf66b242ca150505f217f94cd6eef890179aefd7a` |
| `svc-validator.exe` size | 346,112 bytes |
| `svc-validator.exe` SHA-256 | `2567ba9159708f9578c14540090feade6c4fdc53f290125b76714228a196a5ae` |
| Package version | `0.1.0` |
| Build target | `x86_64-pc-windows-msvc` |
| Toolchain | `rustc 1.100.1`, `cargo 1.100.1` |
| Code signing | None |
| SLSA provenance | None |

The Actions artifact contains `svc-validator-0.1.0-windows-x64.zip`,
`SHA256SUMS.txt`, and `build-report.txt`. The inner package contains 13 files
plus `MANIFEST.sha256`: `bin/svc-validator.exe`, `config/testnet.toml`,
`config/mainnet.toml`, `scripts/install-windows.ps1`,
`scripts/verify-artifact.ps1`, `README.md`, `VERSION`, `BUILD-INFO.txt`, and
the branch `docs/` Markdown files.

### C.5 GitHub prerelease identity

| Item | Value |
|---|---|
| Release name | `SVC Windows Validator v0.1.0` |
| Tag | `validator-v0.1.0` |
| Release URL | https://github.com/twiptalkapp-stack/svc-network/releases/tag/validator-v0.1.0 |
| Target commit | `6902830debff7c7659e137b58f97668be19b740d` |
| Draft | No |
| Prerelease | **Yes** (`prerelease: true`) |
| Created | `2026-12-09T03:50:21Z` |
| Published | `2026-12-09T03:58:43Z` |
| Asset | `svc-validator-0.1.0-windows-x64.zip` |
| Asset size | 194,832 bytes |
| Asset SHA-256 | `cf58541ded6a636c847237bcf66b242ca150505f217f94cd6eef890179aefd7a` |
| Asset matches CI inner zip | **Yes**, byte-for-byte by SHA-256 |
| Code signing | None |
| SLSA provenance | None |

The prerelease asset is the same inner zip produced by CI run `48223903374`.
The packaged `BUILD-INFO.txt` records `git_sha=6902830debff`,
`built_utc=2026-12-09T03:51:17Z`, `target=x86_64-pc-windows-msvc`,
`rustc 1.100.1`, and `cargo 1.100.1`. The package `MANIFEST.sha256` lists 13
files and was verified during CI.

### C.6 Verification log summary

From the latest verify job:

```text
Zip SHA-256: cf58541ded6a636c847237bcf66b242ca150505f217f94cd6eef890179aefd7a
PASS  SHA256SUMS.txt matches the package zip
PASS  package contains bin/svc-validator.exe
PASS  binary is PE x86-64
PASS  SHA-256 manifest matches every file
PASS  binary reports version
PASS  binary prints help
PASS  unfilled testnet template is rejected (fail-closed)
VERIFICATION PASSED
```

### C.7 Documentation consistency note

At commit `6902830debff7c7659e137b58f97668be19b740d`, the branch file
`docs/VALIDATION-REPORT.md` records the earlier `9bdc8a4` CI run and states that
no GitHub Release was published. The PR #1 body likewise states that no release
publication is included. Those statements were accurate when written. A later
CI run (`48223903374`) and a GitHub prerelease (`validator-v0.1.0`) now exist.
The prerelease is marked `prerelease: true` and is not a stable release, but it
is a published GitHub release object with an asset. This whitepaper uses the
later evidence and records the discrepancy rather than repeating the stale
"no release" conclusion.

### C.8 Historical run

The earlier run `48223549020` for commit
`9bdc8a4af915d0bc601d62f1100762bae4b2b7fd` also passed all jobs and 29 tests.
Its package differs from the later build because the commit identity embedded
by `build.rs` (`SVC_GIT_SHA`) changed and the packaged validation report changed;
the supervisor source code is otherwise unchanged.

| Item | Earlier run `48223549020` |
|---|---|
| Head commit | `9bdc8a4af915d0bc601d62f1100762bae4b2b7fd` |
| Created | `2026-12-09T03:47:34Z` |
| Completed | `2026-12-09T03:48:51Z` |
| Artifact ID | `16246603584` |
| Artifact size | 194,954 bytes |
| Artifact digest | `sha256:b5781f2810af5c1c8bd3290e0e67108fa6f619c98d98f95ab9d8146446c7fdb4` |
| Artifact expires | `2027-01-08T03:48:27Z` |
| Inner zip SHA-256 | `771e7f555f857055507786310502600b0bc6198cb6d8ff53712235a59945f671` |
| Exe SHA-256 | `a72c01a7b53384742f473b16a21a87e6b2b0fb58cd6c40efb8798c81c488c45b` |

### C.9 Pull request state

| Item | Value |
|---|---|
| PR | [#1](https://github.com/twiptalkapp-stack/svc-network/pull/1) |
| Title | `Add native Windows x64 validator supervisor and CI packaging` |
| State | Open |
| Merged | No |
| Base | `main` at `e606cb8a9dde8bf26056f977a78ac10c81d1a9f8` |
| Head | `build/windows-validator` at `6902830debff7c7659e137b58f97668be19b740d` |
| Mergeable state | `clean` |

### C.10 Artifact limitations

- The Actions artifact is a workflow artifact, not a GitHub Release.
- The Actions artifact is retained for 30 days and expires on
  `2027-01-08T03:51:18Z`.
- The GitHub prerelease asset is a separate release asset; it is not
  code-signed and has no SLSA provenance.
- Both are built from an unmerged branch.
- They contain no consensus node and no network parameters.
- They are not a stable production release and do not authorize mainnet.

---

## Appendix D. Unresolved facts and publication blockers

The following facts are unresolved at the evidence baseline. Each one prevents a
final v1.0.0 publication until it is resolved and recorded in a revised version
of this document.

| ID | Unresolved fact | Why it blocks final publication | Current status |
|---|---|---|---|
| D-01 | Consensus node source or reproducible binary | Consensus behavior cannot be inspected or tested | Not in repository |
| D-02 | Protocol specification for validator selection, staking, delegation, rewards, unbonding, finality, fork choice, slashing, and evidence handling | Core Proof-of-Stake mechanics are undefined | Not in repository |
| D-03 | Genesis file and genesis SHA-256 | The network has no canonical starting state | Not in repository |
| D-04 | Chain ID and network ID | The network has no canonical identity | Not in repository |
| D-05 | Seed, persistent-peer, and checkpoint data | Bootstrap and light-client trust cannot be verified | Not in repository |
| D-06 | Transaction, account, key, fee, mempool, state, and execution specification | The transaction and execution model is undefined | Not in repository |
| D-07 | Token, vesting, treasury, and participation modules or enforceable off-chain agreements | Allocation and vesting cannot be verified as enforced | Not in repository |
| D-08 | Governance and protocol-upgrade specification | Decentralized governance is a stated goal, not an implementation | Not in repository |
| D-09 | Founder tranche rounding rule | 2.5B / 48 is not an integer number of base units | Not specified |
| D-10 | Other-founder individual grant terms, recipients, cliffs, and rounding | 500M aggregate / 24 is not an integer number of base units; individual terms unknown | Not specified |
| D-11 | Treasury custody, multisignature, and spending policy | Treasury control is unknown | Not specified |
| D-12 | Participation eligibility and distribution mechanism | 6.5B distribution is undefined | Not specified |
| D-13 | Independent security audit and penetration test | Security claims lack external review | No evidence |
| D-14 | Public bug bounty | Vulnerability response is unverified | No evidence |
| D-15 | Sustained multi-validator testnet soak | Operational readiness is unverified | No evidence |
| D-16 | DoS, partition, and upgrade testing | Resilience is unverified | No evidence |
| D-17 | Windows release signing and SLSA provenance | The Actions artifact is unsigned and temporary; the GitHub prerelease is unsigned and built from an unmerged branch | Not present |
| D-18 | Linux package and service unit | Linux operation is unsupported | Not present |
| D-19 | Android light-client implementation and release | Android is a stated architecture only | Not present |
| D-20 | Cross-platform conformance tests | Parity is unverified | Not present |
| D-21 | Monitoring, alerting, and runbooks | Production observability is missing | Guidance only |
| D-22 | Key custody and HSM arrangements | Key risk is unverified | Guidance only |
| D-23 | Operator identities and validator set | Network operation is unverified | Not in repository |
| D-24 | Independent validation of network parameters | Parameter authenticity is unverified | Not in repository |
| D-25 | Founder approval for mainnet | Mainnet activation is not authorized | Not recorded |
| D-26 | Legal and regulatory review | Public distribution and operation are unreviewed | No evidence |
| D-27 | Documentation review and approval for this whitepaper | The document is a candidate, not an approved final reference | Candidate only |
| D-28 | Merged supervisor and stable Windows release | PR #1 is open; the only GitHub release is a prerelease from the unmerged branch | Not present |

---

## Appendix E. Promotion criteria for v1.0.0

This document may be promoted from `1.0.0-candidate.1` to final `1.0.0` only
when all of the following are true and recorded in a revised version with an
updated evidence baseline.

### E.1 Protocol and network

- [ ] Consensus node source or a reproducible binary is published.
- [ ] A protocol specification covers validator selection, staking, delegation,
      rewards, unbonding, finality, fork choice, slashing, and evidence handling.
- [ ] Transaction, account, key, fee, mempool, state, and execution mechanics
      are specified.
- [ ] Genesis file, chain ID, network ID, and genesis SHA-256 are published and
      independently verified.
- [ ] Seed, persistent-peer, and checkpoint data are published and authenticated.
- [ ] Test vectors and conformance tests are published.

### E.2 Tokenomics and governance

- [ ] Token, vesting, treasury, and participation mechanics are implemented or
      governed by published, enforceable off-chain agreements.
- [ ] The founder 48-month schedule has a deterministic base-unit rounding rule.
- [ ] Other-founder 24-month grant terms are documented.
- [ ] Treasury custody and spending policy are documented.
- [ ] Participation eligibility and distribution are documented.
- [ ] Governance and protocol-upgrade processes are specified and implemented or
      formally adopted.
- [ ] No unilateral administrative minting is demonstrated by the protocol or
      governance design.

### E.3 Security and operations

- [ ] Independent security audit is published.
- [ ] Penetration test and formal verification, if applicable, are published.
- [ ] Public bug bounty is established.
- [ ] Sustained multi-validator testnet soak is completed and reported.
- [ ] DoS, partition, and upgrade testing are completed and reported.
- [ ] Key custody and HSM arrangements are documented and verified.
- [ ] Monitoring, alerting, and incident-response runbooks are published.
- [ ] Operator identities and validator set are published.

### E.4 Release and platform

- [ ] Windows artifact is built from a merged commit, code-signed, and published
      as a stable release with SLSA provenance or an equivalent attestation.
- [ ] Linux package and service unit are published and tested.
- [ ] Android light client is implemented, audited, and released, if in scope.
- [ ] Cross-platform conformance tests demonstrate parity where claimed.

### E.5 Publication and approval

- [ ] All unresolved facts in Appendix D are resolved or explicitly accepted as
      out of scope with a documented rationale.
- [ ] This whitepaper is updated to the new evidence baseline.
- [ ] The traceability appendix is updated with new source paths, commits, and
      CI evidence.
- [ ] Independent technical review is completed.
- [ ] Founder approval for final publication is recorded.
- [ ] Mainnet activation, if claimed, is separately approved and satisfies the
      readiness gates in Section 11.

Until these criteria are met, this document remains
`1.0.0-candidate.1` and must not be labeled final v1.0.0.

---

*End of document.*
