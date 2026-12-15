# SVC End-to-End Validator Readiness Audit

Canonical register: `docs/DELIVERABLES-REGISTER.md`. If this audit and the
register disagree, the register wins.

Date: 2026-12-09
Branch: `readiness/end-to-end-validator-20261209-r1`
Base: `build/windows-validator` at `6902830` (PR #1), tag `validator-v0.1.0`

This document separates verified facts from proposals. It is an engineering
audit, not a launch announcement. No public network parameters were chosen.

Status note: this audit is a historical snapshot from the PR #1 branch. The
canonical register now records baseline 13 at `c9143de`; PR #1 and PR #2 are
closed, and header-chain light-client verification exists. Use the register for
current status.

## 1. Repository audit (facts)

Verified with `git ls-remote`, the GitHub API and a local clone:

| Item | State |
|---|---|
| Branches | `main`, `build/windows-validator`, `docs/whitepaper-v1.0.0-candidate.1` |
| Tags | `validator-v0.1.0` |
| PR #1 | open, draft, `build/windows-validator` -> `main`, head `6902830`, "Add native Windows x64 validator supervisor and CI packaging" |
| PR #2 | open, draft, `docs/whitepaper-v1.0.0-candidate.1` -> `main`, head `4e5630e`, "docs: add SVC technical whitepaper v1.0.0-candidate.1" |
| Node/protocol implementation on `main` | implemented | `node/` Go module at `8855084`; ledger, ABCI app, genesis, devnet harness and disabled PoS module |
| Windows supervisor on `main` | none (only on PR #1 branch) |
| Chain ID, network ID, genesis, seeds on `main` | none; templates contain `REQUIRED_` placeholders |
| Whitepaper | candidate only (PR #2), not final v1.0.0 |

Before this branch, the repository contained a Windows validator supervisor
(Rust, dependency-free), build/install/verify PowerShell scripts, CI packaging
workflows, security policy and documentation templates. It did not contain a
blockchain node, consensus, P2P, ledger, genesis builder or transaction
execution.

Consequence: the earlier claim of an "SVC test network" could not have been
true, because no node implementation existed. This branch adds one and verifies
it, but only as a local devnet.

## 2. Component and evidence matrix

Status values: implemented, partial, docs-only, absent, unverified.

| Component | Status | Evidence |
|---|---|---|
| Node implementation | implemented | `node/` Go module; `go build ./...`; 30 Go tests pass |
| Consensus (BFT) | implemented | CometBFT v0.38.27; harness C4: 4/4 signatures, 40/40 voting power, commit linked by the next block; C13: 2 of 4 validators cannot finalise |
| P2P and discovery | implemented | CometBFT PEX; harness C2: each validator has 4 peers; the full node found 3 peers beyond its single seed |
| Block sync | implemented | harness C3: block hash and app hash identical across 5 nodes at a common height, heights keep advancing; C8 catch-up after restart |
| Transaction execution and validation | implemented | transfers and vesting claims; harness C5, C6, C7, C14; 30 Go tests including deterministic state hash |
| Mempool | implemented | CometBFT mempool with ABCI `CheckTx`; harness C6 rejects 8 invalid transaction classes |
| Wallet and key management | partial | `svc-wallet` encrypted keystore, address lifecycle, backup/restore and status implemented and tested; validator key is still plaintext at rest, no HSM/remote signer (D9) |
| Genesis, chain ID, network ID | partial | shared genesis builder, public-key genesis assembly, devnet identity `svc-local-devnet-1`; tamper rejection (C15); Mainnet chain ID `svc-mainnet-1` approved, public network ID/genesis absent (D7) |
| Staking and validator selection | implemented, disabled | PR #5 `8855084`; validator registration, self bond, delegation, epoch selection and rotation; activation blocked on D2-D5 |
| Slashing, unbonding, rewards | implemented, disabled | PR #5; double-sign evidence, downtime jailing, unbonding and reward-pool distribution; activation blocked on D3-D5 |
| Governance | implemented behind approval gate, disabled | `node/internal/governance` params, tally and lifecycle library; `node/internal/ledger` proposal/vote transaction, deposit escrow, bonded-stake snapshot, timelock and text-proposal execution state; genesis/state load reject `enabled=true` without an approved decision and matching parameter hash; approval set empty (D10/D12) |
| Token issuance, vesting, treasury | partial | approved economics encoded at genesis: 10,000,000,000 SVC cap, 8 decimals, treasury 5% liquid, founder 25% over 48 monthly tranches, other founders 5% over 24 months, participation 65% locked; claim and supply invariants tested; both fixed-30-day and calendar-month UTC schedules are computed and tested but no rule is selected; no ongoing issuance and no treasury spending authority (D8, D12) |
| RPC and API | implemented | CometBFT RPC plus ABCI queries `/balance`, `/account`, `/allocation`, `/supply`, `/network`; every answer carries `chain_id` and `network_id` so a result cannot be read as another chain; used by the harness |
| Windows supervisor | open draft | PR #1 `6902830`; Rust `svc-validator` supervisor only; 3/3 checks success; not merged |
| Linux/Windows consensus-node packaging | implemented, Windows runtime unverified | `scripts/package-laptop.sh`; Linux tar.gz and Windows zip contain `svc-node`, `svc-wallet`, `cometbft`; 18/18 manifest entries OK; Linux install smoke pass; Windows PE x64 verified but not executed |
| Light client | implemented for private local chains | checkpoint create/verify/inspect/hash implemented and tested on local and 4-VM chains; header-chain verifier requires explicit trusting period, trust level and checkpoint maximum age, with optional publisher threshold; approved policy values and public distribution absent (D13) |
| Whitepaper | docs-only, candidate | PR #2 untouched; implementation status recorded here instead of editing the candidate to avoid conflicting changes |

## 3. What this branch implements

- `node/`: Go module using CometBFT v0.38.27 as the BFT consensus, P2P, mempool
  and RPC layer.
  - `internal/ledger`: fixed-supply ledger, allocations, 48/24 monthly vesting,
    transfers, claims, strict nonces, ed25519 signatures, chain-ID binding,
    deterministic state hash, supply invariants.
  - `internal/app`: ABCI application (`Info`, `InitChain`, `CheckTx`,
    `DeliverTx`, `FinalizeBlock`, `Commit`, `Query`).
  - `internal/keys`: ed25519 key generation and loading with 0600 permissions.
  - `internal/home`: CometBFT config generation, P2P peer editing, secure
    permissions.
  - `internal/genesis`: shared genesis builder, validator set, app state,
    validation and SHA-256.
  - `cmd/svc-node`: `init`, `keys`, `genesis`, `config peers`, `tx`, `query`,
    `start`, `abci`, `status`, `version`.
- `scripts/devnet/run_devnet.py`: multi-node integration harness (4 validators
  plus 1 full node) with real network-namespace partitioning.
- `scripts/package-devnet.sh`: reproducible Linux x64 operator package.
- `config/devnet.toml`: supervisor devnet profile with local-only enforcement.
- Supervisor changes: `Network::Devnet`, devnet port range 27000-27999,
  cross-network token guard for all three profiles, loopback RPC requirement,
  loopback/private seed requirement, `svc-local-` chain/network ID requirement.
- Tests: 30 Go tests and 36 Rust tests.

## 4. Verification evidence

Environment: Linux x64, Go 1.27.5, CometBFT module v0.38.27.

### Unit and CLI tests

```
cd node && go vet ./... && go test ./... -count=1     # 11 tests pass
cargo test --locked --all-targets                      # 22 unit + 14 CLI tests pass
```

### Multi-node integration run

`docs/evidence/devnet-evidence-20261209.json` records a run at commit
`d23cdcb` with a clean working tree, 4 validators and 1 full node:

| Check | Result |
|---|---|
| C1 shared genesis identity | pass; byte-identical genesis SHA-256 `0447ee97e42b380561fc79080874527f495222554604cea8d317d4d479150d2b`; 5 nodes, 4 validators with distinct node IDs, addresses, validator keys and processes |
| C2 peer discovery | pass; 4 peers per validator; the full node found 3 peers beyond its single seed |
| C3 block sync and state | pass; block `BD29365B6E75…` and app hash `CD4535A24AAF…` identical on all 5 nodes at height 7, all at height 10 |
| C4 BFT commit finality | pass; height 9, 4/4 signatures, 40/40 voting power, commit linked by the next block |
| C5 transaction | pass; transfer committed at height 12; alice 1,000,000,000 asvc; balances and supply identical on every node |
| C6 invalid transactions | pass; codes 1, 2, 3, 4, 6, 7 and 9 enforced, plus malformed JSON |
| C7 monthly vesting claim | pass; exactly one 48-tranche tranche of 5,208,333,333,333,333 asvc; circulating 55,208,333,333,333,333 asvc; supply invariant holds |
| C8 restart and recovery | pass; validator stopped at height 13, restarted, caught up to 18, app hash `05EE6487…` |
| C9 partition and rejoin | pass; real netns isolation froze the node at 19, majority finalised with 3 signatures, node rejoined at 23 with app hash `239F65FE…` |
| C10 key safety | pass; 16 key files at 0600, homes 0700, genesis has no keys, 5 logs scanned clean |
| C11 repository secret scan | pass; safety script passes, 0 tracked key files |
| C12 reproducible build | pass; second `-trimpath -buildvcs=false` build is byte-identical (`24de508f…`) |
| C13 liveness threshold | pass; stopping v2 and v3 stalled all survivors at committed height 26; production resumed to 27 when they returned |
| C14 cross-node replay and execution | pass; stale nonce rejected on v2 with code 3; a fresh transfer through v2 committed at height 29 and bob reached 300,000,000 asvc on every node |
| C15 genesis tamper rejection | pass; altered treasury total, max supply and chain ID rejected; a node with a mismatched genesis refused to start |

C9 uses real network namespaces by default. If the host cannot create them, the
harness falls back to `--network-mode loopback`, which freezes the consensus
process instead, and records the mode in the evidence JSON.

### Packaging

`scripts/package-devnet.sh` builds `svc-devnet-0.1.0-linux-x64.tar.gz` with:

- `bin/svc-node`, `bin/cometbft`
- `config/devnet.toml`, `docs/DEVNET.md`, `docs/READINESS-AUDIT.md`,
  `docs/DECISION-REGISTER.md`, `scripts/devnet/run_devnet.py`
- `MANIFEST.sha256` (per-file), `BUILD-INFO.txt` (git SHA, Go version, both
  binary hashes, CometBFT module version)

The script extracts the archive, verifies every manifest entry and runs both
binaries before printing the archive SHA-256. Two independent builds of the same commit produce an identical archive
SHA-256. The exact hash, size, source commit and both binary hashes are
recorded in `docs/evidence/linux-package-20261209.txt`, which is not part of
the archive. The Windows package is built by
`scripts/package-devnet.ps1` with the same manifest and checksum scheme.

Note: the CometBFT module is v0.38.27 while the binary self-reports `0.38.26`.
Both facts are recorded in `BUILD-INFO.txt` and the evidence JSON; the module
version is the pinned dependency.

## 5. Verdict

- **Can a user run an SVC node today?** Yes, on Linux x64 or Windows x64, from
  this branch or its packages, as a local devnet node.
- **Can a user connect to an SVC testnet?** No. No public testnet exists. The
  Mainnet chain ID `svc-mainnet-1` is approved, but no public network ID,
  genesis hash or seed nodes are approved (D7, D11). Nothing in this branch
  creates or joins one.
- **Can a user participate in consensus?** Yes on a local devnet they run
  themselves; the harness proves four independent validators reach BFT finality
  and survive restart and partition. No on any public network, because none
  exists and staking, slashing and governance are disabled and not activated.
- **Is SVC a public blockchain?** No. This is a verified local devnet and a
  Windows supervisor, not a public network.

## 6. Founder decision gates

The shortest safe path to a public testnet needs explicit approval of:

1. **D1** production consensus engine and finality rule.
2. **D7** network ID, genesis file and published SHA-256. The Mainnet chain ID
   `svc-mainnet-1` is approved; the testnet chain ID remains open.
3. **D8** genesis allocation addresses and custody model.
4. **D11** public seed operators, DNS names and node IDs.

A permissionless network additionally needs **D2** (staking and validator
selection), **D3/D4** (slashing, unbonding), **D5/D6** (inflation and fees),
**D9** (key encryption and signer model), **D10/D12** (governance and treasury
authority) and **D13** (Android light client).

All items, with recommended options, trade-offs and security implications, are
in `docs/DECISION-REGISTER.md`. None are activated.

## 7. Security posture

- No keys, seeds or private material in source, tests, CI, logs or this branch.
- Key files 0600, homes 0700, keys never overwritten.
- Devnet refuses non-local chain/network IDs, non-loopback RPC and non-local
  seeds; mainnet remains fail-closed in the supervisor.
- No funds and no public endpoints are used.
- The harness fails closed: a failed check aborts dependent phases and exits
  non-zero. No check was weakened to make CI pass.
- The full control inventory, including residual risks, is in
  `docs/SECURITY-REVIEW.md`.

## 8. Reproduce

```bash
# Unit tests
(cd node && go vet ./... && go test ./... -count=1)
cargo test --locked --all-targets

# Full multi-node devnet verification
python3 scripts/devnet/run_devnet.py --workdir /tmp/svc-devnet --keep \
  --json-out artifacts/devnet-evidence.json

# Linux operator package
VERSION=0.1.0 OUT=dist ./scripts/package-devnet.sh
```

## 9. Limitations

- Validator set is static and defined at genesis; there is no on-chain staking.
- Transactions are transfers and vesting claims only; no smart contracts.
- Fee policy is fixed at zero for deterministic tests.
- Wallet keys are encrypted at rest; the CometBFT validator key is plaintext at
  rest by design for a valueless local network and remains a production gap.
- The Windows supervisor launches `svc-node.exe`; it does not add consensus.
- The Android light client does not exist.
- Multi-host execution was not performed in this environment. The verified run
  is multi-process on one host with network namespaces; the three-host
  procedure is in `docs/TESTNET-EXERCISE.md`.
