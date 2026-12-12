I have completed the review. Below is my report.

---

# Independent Security Review — a7f77e5 (InitChain genesis-time / staking-validator binding)

**Reviewer context:** Fresh OpenHands conversation acting as an independent security reviewer. I did **not** author the code under review and am not the implementation agent. The untracked `docs/evidence/2026-12-12-initchain-binding/` directory in the worktree is being produced by a separate concurrent OpenHands session (a second tmux session in this repo); it is **not** my output and I left it untouched. I created no files.

**Reviewed commit:** `a7f77e55549b339a2cbc75ebf1c1ae06249a0be1` (`a7f77e5`, branch `followup/initchain-binding`)
**Parent / base:** `6b659039658835a3e1e03a00026409a56a322785` (`6b65903`)
**Delta reviewed:** exactly `git diff 6b65903 a7f77e5` (7 files: `app.go`, `genesis.go`, `ledger/staking.go` + tests).

## Commands run (from `/workspace/project/svc-go58`)
```
export PATH=/tmp/go/bin:$PATH; cd node
go vet ./...                                             # exit 0, clean
go test ./internal/app ./internal/genesis ./internal/ledger -count=1   # all ok
go test ./internal/app ./internal/genesis ./internal/ledger -race -count=1  # all ok
go test ./internal/app -run 'TestInitChain|TestValidateInitChain' -v -count=1 # 8/8 PASS
```
Plus `git diff`/file inspection of the touched paths and CometBFT v0.38.27 source in the module cache.

## 1. Does the change close the residual? (exact evidence)

**Genesis time — closed.** `node/internal/app/app.go:99-101`:
```
if gs.GenesisTime != req.Time.Unix() { ... reject ... }
```
`gs.GenesisTime` is `int64` unix seconds (`ledger/state.go:82`); `req.Time.Unix()` is timezone-independent and second-granular, matching the existing `genesis.Validate` comparison at `genesis.go:171`.

**Staking validator set — closed (staking enabled).** `app.go:102` calls `validateInitChainValidators` (`app.go:124-159`):
- `app.go:125-128` derives the expected set via `ledger.GenesisConsensusPowers`; `nil` ⇒ staking disabled ⇒ no binding.
- `app.go:132` exact cardinality (`len(updates) != len(expected)`).
- `app.go:137-139` requires `*cmtprotocrypto.PublicKey_Ed25519` with exactly `ed25519.PublicKeySize` bytes.
- `app.go:140-148` membership + duplicate rejection (`seen` map, `"duplicated"`).
- `app.go:150-152` exact power equality.
- `app.go:153-157` missing-validator rejection.
Address derivation is identical on both sides: `ledger.ConsensusAddress` (`staking.go:272-275`) is used by `GenesisConsensusPowers`→`ConsensusAddressFromB64` (`staking.go:277-281`) and by the update loop (`app.go:140`), both uppercase `sha256(pub)[:20]`.

**Shared helper — confirmed.** `genesis.go:178-183` and `app.go:125` both call `ledger.GenesisConsensusPowers` (`staking.go:1231-1251`). The helper also rejects duplicate consensus addresses (`staking.go:1247`), so InitChain catches duplicates before `ledger.NewState`.

**Direct-start binding confirmed against CometBFT.** In v0.38.27, `consensus/replay.go:322-337` builds `RequestInitChain{Time: genDoc.GenesisTime, Validators: TM2PB.ValidatorUpdates(NewValidatorSet(genDoc.Validators))}`. A direct `cometbft start` with a validator set/time different from `app_state` is now rejected. `TM2PB.ValidatorUpdates` preserves each validator's `VotingPower` and emits ed25519 proto keys, and `NewValidatorSet` neither merges nor rescales distinct validators — so a legitimate devnet request matches exactly.

## 2. Adversarial edge cases
- **Staking disabled:** `GenesisConsensusPowers` returns `(nil,nil)` ⇒ validators unbound. This is by design, not a divergence: when staking is off the app emits **no** validator updates (`FinalizeBlock` gates them on `a.state.StakingEnabled()` at `app.go:196,220`), so the consensus set is solely the genesis doc's, and `genesis.Validate` likewise cross-checks nothing. **Accepted limitation, noted below.**
- **Non-ed25519 key:** rejected at `app.go:137-139`; devnet is ed25519-only end-to-end (`genesis.go:105-108`, `staking.go:277-280`). A hand-crafted secp256k1 direct start is fail-closed.
- **Duplicate / extra / missing / wrong power:** all rejected (`app.go:132,142,147,150,153`). Duplicate in app_state also rejected at `staking.go:1247`.
- **Time units/timezone:** both sides use `.Unix()`; TZ-independent, seconds granularity consistent with `genesis.Validate`.
- **Zero time:** `req.Time{}` → `Unix()=-62135596800` ≠ positive `genesis_time_unix`; and `validateGenesisEconomics` requires `GenesisTime > 0` (`state.go`), so fail-closed. `genesis.Build` also refuses zero time.
- **Chain-id:** still enforced (`app.go:96`).
- **No staking / nil app_state / nil staking:** empty app_state fails JSON decode; `staking:null`/absent → skip; all still pass through `ledger.NewState` validation.
- **Cannot initialize mainnet-equivalent genesis:** `NewState`→`validateGenesisWithApprovals` requires `ProfileDevnet` and `svc-local-` chain/network IDs (`state.go:122-135`), unchanged. No mainnet path exists here.
- **Legitimate devnet not rejected:** `genesis.Build` derives doc validator powers via `GenesisValidatorBonded`+`PowerForBonded` (`genesis.go:84-85`), the same primitives used by the helper and by state's `validatorPower`; CometBFT replays those exact powers/time, so `InitChain` passes (confirmed by `TestInitChainAcceptsMatchingStakingValidators`).

## 3. Regression checks (touched paths)
- **`genesis.Validate`:** behavior preserved (equivalent guard); the helper is strictly stricter on duplicates, which `ValidateGenesis` already rejected first — no valid genesis newly rejected.
- **Ledger power derivation:** `GenesisConsensusPowers` uses the same `PowerForBonded`/`GenesisValidatorBonded` as `initStaking`/`validatorPower` and `Build` — no drift.
- **Devnet start (`cmd/svc-node/start_cmd.go`):** `genesis.Validate` at `:47` then `exec.Command(comet, "start", ...)` at `:95`; the CometBFT-generated request matches app_state → no false rejection.
- **Callers:** the only production caller of `InitChain` is CometBFT; all in-repo test callers now use `initChainRequest` (grep confirmed).
- **Tests:** `go vet`, targeted tests, and `-race` all pass; the 8 new/related InitChain tests pass individually.

## 4. Founder / governance / mainnet / secrets
- Delta changes **no constants or decision values**; the only `PowerScale` string is inside a new test fixture (`initchain_test.go`).
- `approvedGovernanceDecisions()` returns an empty map (`governance.go:94-96`, untouched) ⇒ governance remains disabled.
- No mainnet genesis, deployment, production secret, or authorization is created. The mainnet command uses `mainnet.ValidateGenesisDoc` (`mainnet_cmd.go:134`), not the changed `genesis.Validate`; mainnet stays fail-closed.
- Worktree: no files created/modified by me; only the other session's untracked evidence dir remains.

## Residual risks
1. **Low / by design:** With staking disabled (or `staking:null`), `InitChain` does not bind `req.Validators`. There is no app_state validator set to bind to and the app emits no validator updates in that mode, so this is not an app_state divergence — but the consensus set is then trusted solely from the genesis doc.
2. **Informational:** Time binding is second-granularity only (consistent with `genesis.Validate`); sub-second differences are ignored.
3. **Test quality (minor):** `TestInitChainAcceptsMatchingStakingValidators` builds its expected request via the same `PowerForBonded`/`GenesisValidatorBonded` helpers production uses (slightly circular); the rejection tests (time, power, missing, extra, invalid key, duplicate) are independent and meaningful.
4. **Pre-existing, out of scope:** `InitChain`'s re-init guard only blocks when `state.Height > 0`; a second `InitChain` before block 1 would re-run. CometBFT does not call it twice in normal operation.
5. No physical/network or multi-node CometBFT run was performed; verification is static + unit/integration.

## Verdict

**APPROVE** — reviewed SHA `a7f77e55549b339a2cbc75ebf1c1ae06249a0be1` (parent `6b65903`).

The delta correctly closes the remaining N-3 residual for staking-enabled genesis: `InitChain` now rejects any `req.Time` whose Unix seconds differ from `genesis_time_unix` (`app.go:99-101`) and, when staking is enabled, requires the consensus validator updates to match the staking genesis addresses and powers exactly (`app.go:124-159`), with non-ed25519/duplicate/missing/extra/wrong-power all rejected. `genesis.Validate` and `InitChain` share `ledger.GenesisConsensusPowers`, so they cannot drift. No founder decision value changed, governance remains disabled, and no mainnet genesis/deployment/secret/authorization was created. `go vet`, targeted tests, and `-race` are clean.

**MAINNET remains NO-GO, and physical/network testing is outstanding.**