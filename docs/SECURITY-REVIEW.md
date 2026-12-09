# SVC Local Devnet Security Review

Scope: the code and packages in PR #3. This is a review of a local, valueless
development network. It is not a review of a public network and it approves no
production parameters.

## Assets and trust model

Assets: validator private keys, node keys, allocation keys, the genesis
document and the ledger state file. Each operator controls its own host. The
network is loopback or private-address only. No token has value.

Out of scope: public-network economic security, staking, slashing, governance,
light clients, exchange or custody integration.

## Controls verified in code and tests

| Area | Control | Evidence |
|---|---|---|
| Key generation | ed25519 from `crypto/rand` | `internal/keys`, `TestSaveNewAndLoad` |
| Key at rest | 0600 files, 0700 homes, `O_EXCL` so keys are never overwritten | `keys.SaveNew`, `home.secureKeyFiles`, `TestSaveNewAndLoad` |
| Key file loading | refuses group/other-readable files on Unix | `TestLoadRejectsPermissiveMode` |
| Key integrity | address must match the public key | `TestLoadRejectsAddressMismatch` |
| Key exposure | keys are never printed; genesis holds addresses only; logs scanned | C10, `TestGenesisHasNoKeys` |
| Repository hygiene | secret scan and no tracked key material | C11, `scripts/check-repo-safety.sh` |
| Signing | domain-separated canonical bytes `SVC-TX/1`, chain ID bound, sender derived from the public key | `SigningBytes`, `verifySignature`, `TestSigningBytesRejectsNewline` |
| Malleability | newlines rejected in signed fields; strict JSON decoding with trailing-data rejection | `TestDecodeRejectsTrailingData` |
| Replay | chain ID plus strict per-account nonce, persisted in state | C6, C14, `TestClaimVestingBoundaries` |
| Cross-node replay | stale nonce rejected on a node that did not see the original | C14 |
| Transaction set | only `transfer` and `claim`; no mint, admin or governance type | `TestNoMintTransactionType` |
| Supply cap | 10,000,000,000 SVC in base units, allocations must sum exactly to the cap, no code path can increase it | `ValidateGenesis`, `TestApprovedEconomicsConstants`, `TestTotalSupplyStaysAtCapAcrossOperations` |
| Arithmetic | `big.Int` only, decimal strings, 40-digit length cap, no floating point | `internal/ledger/amount.go` |
| Vesting | founder 48 monthly tranches with no cliff, other founders 24, last tranche absorbs the remainder | `TestFoundersGrantVestsOver24Months`, `TestClaimVestingBoundaries` |
| Fee policy | devnet fee must be exactly `"0"`; any other value is rejected | C6, code 9 |
| Genesis identity | devnet profile only, `svc-local-` IDs, duplicate address and key rejection, tamper rejection | C15, `TestRejectsDuplicateAllocationAddress`, `TestBuildRejectsDuplicateValidatorKey` |
| Startup | a node refuses a genesis whose chain ID, profile or allocations do not match its home | C15, `cmdStart` |
| Finality | commits need more than two-thirds of voting power; 2 of 4 validators cannot finalise | C4, C13 |
| Partition | an isolated validator stalls and rejoins to the same app hash | C9 |
| Crash safety | state is written to a temp file, fsynced, renamed, and the directory is fsynced | `State.Save`, C8 |
| Config defaults | RPC unsafe off, CORS empty, gRPC and pprof off, Prometheus off | `home.Init` |
| Network isolation | loopback by default; the harness uses network namespaces; the supervisor rejects non-loopback RPC and non-local seeds for devnet | `home.Init`, `src/config.rs`, C9 |
| Mainnet | fail-closed in the supervisor; the node refuses any non-devnet profile | `src/config.rs`, `ledger.ValidateGenesis` |
| Denial of service | memo limited to 256 bytes, amount strings limited to 40 digits, transaction size bounded by CometBFT defaults | `ledger.validate` |

## Residual risks

1. Keys are unencrypted at rest. This is acceptable only for a valueless local
   network. Production needs passphrase encryption or an external signer (D9).
2. There is no remote signer, HSM or threshold signer; the validator key lives
   on the node host.
3. The state file has no MAC or signature. Integrity relies on host and disk
   controls. A tampered state file is not detected by the application.
4. `addr_book_strict = false` and `allow_duplicate_ip = true` are devnet-only
   settings for many nodes on one host. A public network needs strict address
   book handling and eclipse resistance (D11).
5. The validator set is static and there is no slashing, unbonding or reward
   distribution (D2, D3, D4).
6. Windows does not expose POSIX permission bits, so key protection relies on
   directory ACLs. The supervisor refuses a shared profile root.
7. The multi-validator test runs separate processes and network namespaces on a
   single host. A genuinely multi-host run is documented in
   `docs/TESTNET-EXERCISE.md` but was not executed in this environment.
8. CometBFT is pinned at module v0.38.27; the binary self-reports `0.38.26`.
   Both facts are recorded in the evidence and `BUILD-INFO.txt`.
9. CometBFT consensus parameters are engine defaults with a 500 ms commit
   timeout. Production values require founder approval (D1).

## Reproduce

```bash
(cd node && go vet ./... && go test ./... -count=1)
cargo test --locked --all-targets
python3 scripts/devnet/run_devnet.py --workdir /tmp/svc-devnet --keep
```
