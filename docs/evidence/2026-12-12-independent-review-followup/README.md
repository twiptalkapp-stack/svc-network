# Independent review follow-up — N-1 to N-3

Date: 2026-12-12
Branch: `fix/mainnet-genesis-allocation-hardening` (PR #58)
Commit: `53bbe97da0edd77d65413a615dfa9686f8d1cd00`
Parent: `67b42b1d4054b2fba3db63fad06fe2d034dfec94`
Base stack: PR #56 `0fcae0c` → PR #57 `728ca18` → PR #58

This bundle records the code and test changes made after the fresh-context
independent review at integration head `00a6ce1`. That review confirmed the
prior H-1, P-1 and P-2 fixes and raised six new findings. This follow-up closes
N-1, N-2 and the `genesis.Validate` part of N-3. N-4, N-5 and N-6 remain open
or are release-process items.

MAINNET remains **NO-GO**. Physical multi-host testing, founder key custody,
D9/D10/D12/D13 decisions, branch protection and the physical six-validator test
remain outstanding. No founder decision value was changed, governance remains
disabled, no mainnet genesis was generated and nothing was deployed.

## N-1 — governance escrow accepted as a slash destination

**Fixed.** `ledger/staking.go` now rejects the governance escrow and governance
burn addresses in `treasury:<address>` slash destinations. Before this change a
genesis could set `staking.params.slash_destination` to the escrow address. A
later double-sign or downtime slash credited that module account, so
`GovernanceState.CheckInvariants` saw escrow funds with no matching open
deposits and returned an invariant error in `FinalizeBlock`. Every node would
then halt at the same height.

The check runs in `ValidateStakingParams`, which is reached by
`ValidateStakingGenesis`, `ledger.ValidateGenesis`, `mainnet.Validate` and
`mainnet.ValidateGenesisDoc`. A normal treasury address is still accepted.

Regression: `TestGovernanceRejectsEscrowSlashDestination` in
`node/internal/ledger/governance_integration_test.go`.

## N-2 — signed transaction decoder accepted trailing bytes

**Fixed.** `ledger.DecodeSignedTx` used `json.Decoder.More()`, which returns
false for a trailing `]` or `}`. It now performs a second decode and requires
`io.EOF`, matching the other decoders. Trailing whitespace is still accepted;
any trailing JSON value, bracket or other byte is rejected.

Regression: `TestDecodeRejectsTrailingData` in
`node/internal/ledger/ledger_test.go` now covers `{}`, `]`, `}`, `null`, ` 0`
and trailing whitespace.

## N-3 — devnet genesis validation and `InitChain`

**Partially fixed.** `genesis.AppState` now rejects trailing bytes after
`app_state`. `genesis.Validate` now binds `app_state.genesis_time` to the
genesis document time and rejects duplicate or missing genesis validators,
matching the mainnet G-2 checks. The supported `svc-node start` path calls this
validator.

`app.InitChain` still consumes only `app_state` and `chain_id`; it does not
independently bind `req.Validators` or `req.Time`. A direct CometBFT start that
bypasses `svc-node start` remains an unsupported path and a documented residual
risk. The mainnet path is offline verification only.

Regressions: `TestValidateRejectsDuplicateGenesisValidator` and
`TestValidateBindsGenesisTimeAndAppStateTrailingData` in
`node/internal/genesis/staking_genesis_test.go`.

## Open findings

### N-4 — vesting-month rule mismatch (founder decision)

`mainnet.Validate` accepts any positive vesting interval in the manifest, while
`ValidateGenesisDoc` requires exactly `ledger.MonthSeconds` (30 days). A
founder-approved 28, 29 or 31 day manifest cannot produce a genesis that passes
`verify-genesis` without a code change. This is fail-closed, not a security
bypass. Choosing the production month rule is a founder decision; no value was
changed here. The manifest should eventually carry the approved interval and
both validators should compare the same value.

### N-5 — integration evidence commit traceability

`docs/evidence/2026-12-12-integration-hardening/commit.txt` records the PR #58
branch commit, not the integration branch commit. The node code is identical
(`git diff` between the PR #58 code and the integration code is empty) and the
tests pass at both heads. `docs/evidence/2026-12-12-release-candidate-traceability/`
records the integration head and this distinction. The historical bundle was
not rewritten.

### N-6 — Windows preview release/build risk

`windows/` is a separate Go module and is not covered by the root `go test
./...`. Its workflow is not in the required-check list, branch protection is
still not configured, preview binaries are unsigned and artifact-only, and the
service pipe grants interactive-user read/write. Mainnet is rejected by the
preview and its data/settings ACLs are hardened, so this is an intentional
preview tradeoff. Do not promote the preview into the release package without
required checks, signing and reproducibility.

## Trust-set distinction

The checkpoint publisher duplicate-key fix is in `checkpoint.TrustPolicy` and
is separate from the two mainnet trust sets:

- Mainnet founder authorization uses `mainnet.TrustSet` and counts distinct
  decoded public keys. Fixed in PR #57.
- Release authorization uses `launch.ReleaseTrustSet` and counts distinct
  decoded public keys. Fixed in PR #57.
- Checkpoint publisher policy uses `checkpoint.TrustPolicy`. It was fixed
  separately and is not evidence for the founder or release trust sets.

This follow-up re-runs those regressions and does not change their code.

## Test evidence

- `go vet ./...` — PASS (`go-vet.txt`).
- `go test ./... -count=1` — PASS (`go-test.txt`).
- `go test ./... -race -count=1` — PASS (`go-race.txt`).
- Focused governance, genesis, mainnet, launch and checkpoint tests — PASS
  (`focused-*.txt`).
- `FuzzDecodeSignedTx`, `FuzzDecodeState`, `FuzzDecodeManifest` and
  `FuzzAppState` — PASS, 5s each (`fuzz-*.txt`).
- `scripts/check-repo-safety.sh` — PASS (`repo-safety.txt`).
- Evidence checksum check — recorded in `SHA256SUMS` and the PR body.

Environment: Go 1.26.12, Linux amd64 (`environment.txt`). Local single-host
software tests only.

## Remaining limitations

- MAINNET is NO-GO and physical testing is outstanding.
- Governance is disabled; N-1 is latent until an approved decision exists.
- `InitChain` direct-start binding remains open (N-3 residual).
- N-4 needs a founder decision.
- N-5 is a historical evidence traceability note.
- N-6 is a release-process gate.
- `ValidateGenesisDoc` still does not bind consensus params, initial height or
  the governance decision ID to the manifest.
- `VerifyAuthorization` and `ReleaseTrustSet.Verify` can panic on a malformed
  in-memory trust set with a wrong-length public key; CLI loaders validate
  length.
- Migration v1→v2 sets `creation_height=1` on old unbonding entries.
- The Windows preview pipe can be held by a local interactive user.
