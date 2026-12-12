# InitChain direct-start binding (N-3 residual)

Code commit under test: `a7f77e55549b339a2cbc75ebf1c1ae06249a0be1`
(`a7f77e5`), parent `6b659039658835a3e1e03a00026409a56a322785`
(`6b65903`, the PR #58 docs/evidence head). Branch:
`followup/initchain-binding`.

This closes the Low residual left by the independent review at `53bbe97`:
`App.InitChain` used only `req.AppStateBytes` and `req.ChainId`, so a direct
CometBFT start could use a genesis time or validator set that differed from
`app_state`. The supported `svc-node start` path calls `genesis.Validate`, but
the ABCI application did not defend the direct-start case.

## Change

- `node/internal/app/app.go`: `InitChain` rejects a `req.Time` whose Unix
  seconds differ from `app_state.genesis_time_unix`.
- `node/internal/app/app.go`: when staking is enabled, `InitChain` requires the
  consensus `req.Validators` to match the staking genesis exactly: address,
  power, cardinality, no duplicates, no missing or extra entries, ed25519 keys
  only.
- `node/internal/ledger/staking.go`: new `GenesisConsensusPowers` derives the
  consensus address to power map once. `genesis.Validate` and `InitChain` both
  use it, so the two paths cannot drift.
- Regression tests: `node/internal/app/initchain_test.go`, plus updated
  existing app test callers.

No founder decision value changed. Governance remains disabled. No mainnet
genesis, deployment, production secret or authorization was created.

## Commands and results

Environment: Go 1.26.12, Linux amd64. Logs are in this directory.

| Check | Command | Result | Log |
|---|---|---|---|
| Go vet | `cd node && go vet ./...` | PASS, exit 0 | `go-vet.txt` |
| Focused InitChain tests | `cd node && go test ./internal/app -run 'TestInitChain|TestValidateInitChain' -count=1 -v` | PASS, 8/8 | `go-test-focused.txt` |
| Affected packages | `cd node && go test ./internal/app ./internal/genesis ./internal/ledger -count=1` | PASS | `go-test-affected.txt` |
| Full Go suite | `cd node && go test ./... -count=1` | PASS | `go-test-all.txt` |
| Race on affected packages | `cd node && go test ./internal/app ./internal/genesis ./internal/ledger -race -count=1` | PASS | `go-race.txt` |
| Repository safety | `bash scripts/check-repo-safety.sh` | PASS | `repo-safety.txt` |
| Evidence checksums | `python3 scripts/check-evidence.py` | PASS, 0 failed | `evidence-check.txt` |

## Independent review

A fresh-context OpenHands conversation reviewed only the delta
`git diff 6b65903 a7f77e5`. It did not author the code and did not modify the
worktree.

- Conversation: `6a53fcdd-4976-428e-8b70-fcad559695c2`
- Reviewed SHA: `a7f77e55549b339a2cbc75ebf1c1ae06249a0be1`
- Recommendation: **APPROVE**
- Report: `REPORT-a7f77e5.md`
- Prompt: `PROMPT-REVIEW-a7f77e5.md`

The reviewer confirmed the time and staking-validator binding, checked the
CometBFT v0.38.27 `RequestInitChain` construction, and found no regressions in
`genesis.Validate`, ledger power derivation, the devnet start path or the
existing app/genesis/ledger tests.

## Residual risks

1. With staking disabled, `InitChain` does not bind `req.Validators`. There is
   no app_state validator set to bind to and the app emits no validator updates
   in that mode. This is a documented design limitation, not an app_state
   divergence.
2. Time binding is second-granularity, consistent with `genesis.Validate`.
3. The positive test builds its request with the same production power helpers;
   the rejection tests are independent.
4. `InitChain`'s re-init guard only blocks when `state.Height > 0`. CometBFT
   does not call `InitChain` twice in normal operation.
5. No physical, network or multi-host CometBFT run was performed. All results
   are local single-host software tests.

MAINNET remains **NO-GO**. Physical multi-host testing, production signer
custody, founder decisions, an independent third-party audit, branch
protection and a signed release remain outstanding.
