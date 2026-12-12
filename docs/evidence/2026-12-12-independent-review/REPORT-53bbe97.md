# Independent Security Review — Follow-up PR #58 (N-1/N-2/N-3)

**Reviewer:** Fresh-context independent reviewer (did not author the code). Review-only: no edits, commits, pushes, merges, deploys, or production-secret access. I installed Go 1.26.12 under `/tmp` to run tests; the working tree is clean (`git status` empty).

**Reviewed SHA:** `53bbe97da0edd77d65413a615dfa9686f8d1cd00` (branch `fix/mainnet-genesis-allocation-hardening`, HEAD, also `origin/fix/mainnet-genesis-allocation-hardening`).

**Exact diff reviewed** (deepened shallow clone to parent `67b42b1`): 6 files, +119/−3 — `genesis.go`, `staking.go`, `tx.go`, and three test files. No docs/evidence files changed, so no new "fixed" claims were added.

## Commands run (targeted only)
All from `node/` with Go 1.26.12:
- `go vet ./...` → exit 0, no diagnostics.
- `go test ./internal/ledger -run 'TestGovernanceRejectsEscrowSlashDestination|TestDecodeRejectsTrailingData' -count=1 -v` → PASS.
- `go test ./internal/ledger -run 'Slash|TestUnbonding|StakingParams|TestValidateStaking' -count=1` → ok.
- `go test ./internal/ledger -run 'TestGovernance' -count=1` → ok.
- `go test ./internal/genesis -run 'TestValidateRejectsDuplicateGenesisValidator|TestValidateBindsGenesisTimeAndAppStateTrailingData|TestBuildAndValidateDevnetGenesis' -count=1 -v` → PASS.
- `go test ./internal/genesis -count=1` → ok.
- `go test ./internal/app -count=1` → ok.
- `go test ./internal/mainnet -count=1` → ok.

## Findings

### N-1 — FIXED
`node/internal/ledger/staking.go:158-175`. `validateSlashDestination` now rejects a `treasury:` destination equal to a module account (`:170-171`): `GovernanceEscrowAddress()` or `GovernanceBurnAddress()`. These are the only two module addresses (`moduleAddress(...)` is used only in `governance.go:106,111`). A normal treasury address still passes — the test asserts exactly this.
- Test: `node/internal/ledger/governance_integration_test.go:122` `TestGovernanceRejectsEscrowSlashDestination` — rejects escrow and burn, accepts a derived treasury address. PASS.
- Reachability: genesis via `ValidateStakingGenesis` → `ValidateStakingParams` (`state.go:263`); runtime via `StakingState.CheckInvariants` (`staking.go:803`). `slash_destination` is never written after genesis (no governance setter; only reads at `staking.go:493`), so the genesis gate is sufficient.
- No founder value changed. `ValidAddress` (`tx.go:114-124`) accepts only lowercase hex, so there is no case-folding bypass of the exact-string comparison. Slashing to a normal treasury address preserves supply (bonded decreases, liquid increases) and does not touch the escrow exact-balance invariant.

### N-2 — FIXED
`node/internal/ledger/tx.go:256-268`. The weak `dec.More()` check is replaced with a second decode requiring `io.EOF` (`:263-266`), so any trailing value is rejected.
- Test: `node/internal/ledger/ledger_test.go:390` `TestDecodeRejectsTrailingData` now covers `{}`, `]`, `}`, `null`, ` 0`, and confirms trailing whitespace (`\n\t`) is still accepted. PASS.
- No regression: a single valid object and whitespace-only trailing bytes decode to `io.EOF`.

### N-3 (genesis.Validate part) — FIXED; InitChain sub-item remains open
`node/internal/genesis/genesis.go`:
- Trailing `app_state` data rejected in `AppState` (`:151-154`), `io` imported (`:13`).
- Genesis time bound: `gs.GenesisTime != doc.GenesisTime.Unix()` (`:172-174`).
- Duplicate document validator rejected (`:194-199`, error at `:202`).
- Missing staking validator rejected (`:206-210`, error at `:211`). Note: given the equal-count + membership + duplicate checks, this final loop is a redundant safety net (a bijection is already enforced); harmless.
- Tests: `node/internal/genesis/staking_genesis_test.go:119` and `:152`. Both PASS, and `TestBuildAndValidateDevnetGenesis` still passes, so `Build` output is not falsely rejected (Build sets `gs.GenesisTime = opts.GenesisTime.Unix()` and the same second-precision doc time).
- Mainnet already had equivalent checks (`manifest.go:395-495`); devnet now matches.

**Residual (Low):** `App.InitChain` (`node/internal/app/app.go:80-111`) still uses only `req.AppStateBytes` and `req.ChainId`; it does not assert `req.Time` or `req.Validators` against `app_state`. This is the unaddressed half of N-3. File-level binding is enforced because `genesis.Validate` runs at `start_cmd.go:47` (also `init_cmd.go:157`, `doctor_cmd.go:63`, `checkpoint_cmd.go:61`), so this is defense-in-depth, not an exploitable divergence with the trusted in-process CometBFT. The commit message's "bind the devnet genesis validator set and genesis time" should be read as `Validate`-only.

## Regressions in touched paths
None observed. `go vet` clean; ledger (slash, staking params, governance), genesis (build/validate), app (InitChain/FinalizeBlock), and mainnet packages all pass. The diff changes no constants or decision values, only adds rejection branches and an EOF check.

## N-4 / N-5 / N-6 — correctly left open, not falsely claimed fixed
- **N-4 (founder decision):** unchanged. Manifest permits 28–31 days (`manifest.go:225-238`), genesis pins `MonthSeconds = 30*24*60*60` (`state.go:35`), and readiness reports any non-30-day interval as an advisory blocker (`manifest.go:576-577`). Documented as a founder decision (`manifest.go:229-231`; `docs/MAINNET-MANIFEST.md:72-73,91-92`). I did not require a value.
- **N-5 (evidence traceability):** still open. `docs/evidence/2026-12-12-integration-hardening/README.md` and `commit.txt` record code commit `6726745`, not this head `53bbe97` or integration head `00a6ce1`. There is no evidence bundle for this follow-up. The commit message explicitly leaves N-5 as an evidence item.
- **N-6 (release/build):** still open and documented. `docs/DELIVERABLES-REGISTER.md:54` and `:82` record the Windows dashboard/service preview as an open draft, "separate from this programme; not merged," and "not counted as merged."

## Residual risks
1. N-3 `InitChain` still does not bind `req.Time`/`req.Validators` (defense-in-depth gap, Low; `genesis.Validate` at startup covers the file).
2. The N-1 gate is fail-closed at `CheckInvariants`: any pre-existing devnet state carrying a module-account `slash_destination` will now halt on load. Acceptable pre-launch; operators must regenerate such state.
3. N-4/N-5/N-6 remain open as described; evidence for this head is not yet recorded.
4. All results are local single-host software tests. No physical multi-host, power-loss, firewall/NAT, or public-network testing was performed. Physical testing remains outstanding.

## Verdict

**APPROVE** at `53bbe97da0edd77d65413a615dfa9686f8d1cd00`.

The claimed fixes (N-1, N-2, genesis.Validate part of N-3) are implemented correctly and covered by passing targeted tests; no founder decision values changed; no regressions found in the touched paths. N-4, N-5, and N-6 are correctly left open/documented. The `InitChain` binding (remainder of N-3) should be tracked as a follow-up.

**MAINNET remains NO-GO.** Founder decisions (including N-4), evidence traceability (N-5), the Windows preview (N-6), governance enablement, custody/branch-protection gates, and physical testing all remain open.