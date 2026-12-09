# SVC Engineering Status

Last updated: 2026-12-09
Scope: private/local devnet engineering toward a credible public-testnet
candidate. Nothing in this register activates a public network, token
economics, real-value transfers or Siviio control.

## Workstream status

| Workstream | Status | Evidence / notes |
|---|---|---|
| 1. Repository and PR audit | done | `main` is a squashed snapshot containing the PR #1, #3 and #4 tree content. PR #4 was already merged at 2026-12-09T05:35:49Z before this work; its branch was not touched. PR #1 and PR #2 are open drafts; PR #1 modifies `README.md`, PR #2 modifies `README.md` and adds `WHITEPAPER.md`. This milestone does not touch either branch. |
| 2. Multi-host private devnet exercise | partial | The existing harness passed C1-C15 with 4 validators + 1 full node at commit `6c20633`; evidence: `docs/evidence/devnet-evidence-20261209-pos-m1.json`. This run used loopback multi-process isolation, not separate hosts or network namespaces. A separate-host SSH harness and runbook are not yet executed; no real multi-host claim is made. |
| 3. Production-grade PoS protocol | implemented, disabled by default | `node/internal/ledger/staking.go`, `tx.go`, `app.go`; explicit genesis configuration only; 28 new Go tests. See `docs/POS-STAKING.md`. Activation blocked on D2-D5. |
| 4. Decentralized governance | not started | No proposal/vote/timelock module yet. D10 and D12 values are unresolved. No mint/admin path will be added. |
| 5. Production key security | not started | Existing keys are 0600/0700 and never overwritten, but are unencrypted at rest. Encrypted keystore, unlock flow, backup/recovery and rotation are pending (D9). |
| 6. Light-client support | not started | No verifiable header/commit or state-proof client yet. D13 bootstrap trust model unresolved. |
| 7. Testnet readiness | partial | Fail-closed mainnet guards, local-only devnet guards, safety scan and packaging exist. Monitoring/health, public operator runbooks, genesis reproducibility and incident runbooks are incomplete. No public activation. |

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
- Repository safety scan passes; no key material or build outputs are tracked.

## Test evidence

Environment: Linux x64, Go 1.25.0, CometBFT module v0.38.27.

```bash
cd node
go vet ./...                       # pass
go test ./... -count=1             # 58 tests pass, 0 failures
go test ./... -race -count=1       # 58 tests pass, 0 failures
bash ../scripts/check-repo-safety.sh  # pass
go build -trimpath -buildvcs=false -o /tmp/svc-node ./cmd/svc-node
sha256sum /tmp/svc-node            # 6dd14c6ebc9444529529677893728e0a312876bbcee70191c0e05d4943ea275c
```

GitHub Actions `devnet` run [48242621159](https://github.com/twiptalkapp-stack/svc-network/actions/runs/48242621159) at commit `7935c47` passed safety, Go/Rust unit tests, Windows build/tests/package, multi-node devnet and Linux packaging.

Test packages: `cmd/svc-node`, `internal/app`, `internal/genesis`,
`internal/home`, `internal/keys`, `internal/ledger`.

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
- Public testnet operation, public chain ID/genesis/seeds, monitoring,
  validator onboarding for external operators and incident runbooks.
- Governance lifecycle, proposal deposits, quorum, approval threshold, voting
  period, timelock and treasury execution authority.
- Encrypted validator/account keys, HSM/remote signer, key rotation/revocation.
- Light-client header verification and state proofs.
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
4. **D5** validator reward source. The implemented module only distributes an
   explicitly funded reward pool and never mints; it does not choose a reward
   rate or inflation.
5. **D7** public chain ID, network ID, genesis file and published SHA-256.
6. **D8** allocation addresses and custody model.
7. **D9** key encryption format, unlock flow, signer model (local/HSM/remote).
8. **D10/D12** governance deposit, quorum, approval threshold, voting period,
   timelock, veto authority and treasury execution authority.
9. **D11** public seed operators, DNS names and node IDs.
10. **D13** light-client bootstrap trust model and weak-subjectivity period.

The PoS code is mergeable as disabled-by-default infrastructure, but **no
staking activation, public testnet or mainnet launch is authorized** until the
relevant decisions above are recorded and the corresponding configuration is
reviewed.
