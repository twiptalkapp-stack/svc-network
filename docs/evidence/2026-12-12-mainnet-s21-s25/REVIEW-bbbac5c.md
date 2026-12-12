# Independent review — follow-up commit `bbbac5c`

Reviewer: independent (fresh context, did not author the code).
Repository: `/workspace/project/svc-go58`
Delta under review: `git diff 786e14c bbbac5c` (6 files, +74 / −6)

| Item | Value |
|---|---|
| Base SHA | `786e14c` (fix: close mainnet start, genesis and fee execution gaps) |
| Head SHA | `bbbac5c1ea9d00ed831cf8d877836f59b9f75e63` (test: close independent review follow-ups for mainnet gates) |
| Commit author | `openhands <openhands@all-hands.dev>` (single commit, `HEAD -> followup/initchain-binding`) |
| Prior review | `docs/evidence/2026-12-12-mainnet-s21-s25/REVIEW-786e14c.md` (APPROVE, F-01/F-02/F-03 Low, F-04..F-08 Informational) |

Scope confirmation: `git diff --stat 786e14c bbbac5c -- docs/` is empty; the untracked
`docs/evidence/2026-12-12-mainnet-s21-s25/` directory was only read, never modified.
Nothing in the working tree was edited, staged, committed or pushed during this review.

## 1. What the delta actually changes

| File | Nature | Lines |
|---|---|---|
| `node/internal/app/app.go` | **production**: new `req.InitialHeight != 1` gate in `InitChain` | +3 |
| `node/internal/ledger/tx.go` | **comment only** (verified: no code line changed) | 2 → 2 |
| `node/internal/mainnet/manifest_test.go` | test rewrite (`MaxValidators = 2`, message assertions) | +6 / −4 |
| `node/internal/app/initchain_test.go` | helper sets `InitialHeight: 1`; new negative test | +17 |
| `node/internal/ledger/fee_test.go` | new `TestRefundFeeRestoresSenderAndTreasury` | +26 |
| `node/cmd/svc-node/start_cmd_test.go` | new `TestLoadStartInputsRejectsMalformedRemoteSigner` | +20 |

So exactly one behavioural change ships in this commit (`app.InitChain`); everything else is
test coverage plus a comment. That matches the "follow-up" framing.

## 2. Commands run

All commands were run at `bbbac5c` in `/workspace/project/svc-go58/node` with
`export PATH=/tmp/go/bin:$PATH` (go1.26.12).

```
go vet ./...                                                    -> clean (no output)
go test ./... -count=1                                          -> PASS (all 18 packages)
go test -race ./internal/app ./internal/ledger ./internal/mainnet ./cmd/svc-node -count=1
    ok internal/app      1.329s
    ok internal/ledger 102.873s
    ok internal/mainnet  1.170s
    ok cmd/svc-node      4.509s
gofmt -l <6 changed files>                                      -> clean
go test -run '<the four touched tests>' -v -count=1              -> all four RUN and PASS (none skipped)
```

Mutation work was done on a throwaway copy (`cp -a node /tmp/mut`, deleted afterwards) so the
workspace was never modified.

## 3. Claim-by-claim verification

### F-01 — duplicate key / duplicate operator gates — **met in substance, one assertion still ambiguous**

* `m.Staking.Params.MaxValidators = 2` is now set in both sub-cases ✔ (previously both sub-cases
  died at `ValidateStakingGenesis`'s `max_validators 1` check and never reached a duplicate gate).
* Duplicate **operator** sub-case now runs through the full `Validate` and asserts
  `"reuses operator"` ✔. Mutation **M10** (delete the `seenOperator` gate in `validateValidators`)
  → `--- FAIL: TestValidateRejectsDuplicateKeysAndOperators … duplicate operator was accepted: <nil>`.
  The gate is now genuinely covered (it was untested before).
* Duplicate **consensus key** sub-case now asserts `"reuses a consensus public key"`, but it calls
  `validateValidators(m)` instead of `Validate(m)`. The narrowing is *justified* — I reproduced why
  with a probe on the unmutated code:

  ```
  Validate(m)        -> invalid staking genesis: staking validator 1 operator svc0202…0202
                        has no liquid genesis allocation to fund its self bond
  validateValidators -> validators[1] reuses a consensus public key
  ```

  (the fixture's second operator `testAddr(2)` has no *liquid* allocation — it is the founder
  *vesting* address — so the public entry point cannot reach the manifest-level gate with this
  fixture).
* **Residual (Low):** the asserted substring is emitted by three different gates
  (`validateValidators` manifest loop, `validateValidators` staking loop at `manifest.go:322`,
  and `ledger.ValidateStakingGenesis` at `state.go:318`). Mutation **M11** (delete the manifest-level
  `seenKey` gate) **survives the whole `go test ./...` suite**, because the staking sub-loop then
  produces `staking validator validator-2 reuses a consensus public key`, which still contains the
  asserted substring:

  ```
  # after M11
  validateValidators -> staking validator validator-2 reuses a consensus public key
  go test ./... -> all packages ok
  ```

  Impact is defence-in-depth only (a manifest with a duplicated consensus key is still rejected, by
  the staking loop), but the follow-up's stated goal — *assert the specific error* so the gate is
  pinned — is only partly achieved. Fix: assert `"validators[1] reuses a consensus public key"`
  (the `validators[i]` prefix pins the manifest loop), or give the second operator a liquid
  allocation so `Validate` can reach the gate. Minor naming nit: a test named
  `TestValidateRejects…` whose first sub-case bypasses `Validate` reads misleadingly; a one-line
  comment explaining the `validateValidators` call would remove the ambiguity.

### F-02 — refundFee comment + test — **comment fixed, unit test added and discriminating; end-to-end rollback still untested**

* The misleading sentence ("a caller that sees an execution error must not commit the block") is
  gone. The replacement is accurate on the caller contract: `Execute` returns
  `fail(CodeState, …), nil` — `err == nil` — and `app.FinalizeBlock` (`app.go:210-217`) records the
  failed `ExecTxResult` and the block is committed. "callers still report the transaction as failed"
  is correct.
* The new `TestRefundFeeRestoresSenderAndTreasury` is discriminating in **both** directions; I
  verified three mutations of `refundFee` are killed:
  * no-op (`if true { return }`) → `sender liquid = 99000, want 100000`
  * sender credit deleted → `sender liquid = 99000, want 100000`
  * treasury debit deleted → `treasury liquid = 49999999999901000, want 49999999999900000`
  It also asserts `CheckInvariants()` after the refund. Good.
* Caveats (all Informational, none blocking):
  1. The original recommendation was *"add at least one test that drives a post-fee failure and
     asserts full rollback + invariants"*. This test does not drive a post-fee failure; it pokes
     `st.Accounts[...]` directly to simulate the charge, then calls the private helper. That is a
     legitimate white-box unit test (and the review itself established that no reachable post-fee
     failure exists today), but end-to-end rollback through `Execute` remains uncovered.
  2. The new comment asserts *"a failed execution must not mutate other state before returning"* as
     if it were an invariant, and the code does not enforce it: in `executeStaking` the
     `TxUndelegate` branch mutates `v.SelfBond`/`v.Delegated`/`st.NextUnbondingID` **before**
     `st.subBonded` can fail (`tx.go:722-746`). That ordering hazard was already documented in the
     base review (unreachable from a validated tx today, fail-closed by the end-of-block
     `CheckCommittedInvariants`), so the wording over-claims rather than mis-describes. Suggest
     wording like "partial mutations are *not* rolled back; the end-of-block invariant check is the
     backstop" instead of "must not".
  3. Dropping the word "best-effort" loses an accurate caveat: the treasury debit is silently
     skipped when `subAmount` errors (`if next, err := …; err == nil`), i.e. supply inflation is
     only caught downstream by the invariant check.
  4. Zero-fee early return and the sender-is-treasury case are still untested (both were probed, not
     asserted, in the base review).

### F-03 — start-path regression test for a malformed `remote_signer` — **met**

* New `TestLoadStartInputsRejectsMalformedRemoteSigner` rewrites `meta.json` with
  `RemoteSigner = "http://127.0.0.1:26659"` and asserts the exact `home.ValidateRemoteSigner`
  message `"remote signer address must use tcp:// or unix://"` (via `strings.Contains`, error path
  only — correct polarity).
* Mutation **M9** (delete the `home.ValidateRemoteSigner(meta.RemoteSigner)` call in
  `loadStartInputs`) → `--- FAIL: TestLoadStartInputsRejectsMalformedRemoteSigner … malformed remote
  signer: <nil>`. The previously surviving mutation is now killed.
* No over-rejection introduced: the success path (`start_cmd_test.go:119`) still starts a home with
  `tcp://127.0.0.1:26659`.
* Out of scope of this claim and still open from F-03: `config.toml`'s `priv_validator_laddr` is not
  cross-checked against `meta.RemoteSigner`, and `ValidateRemoteSigner` still accepts
  loopback/unspecified/host-less/out-of-range-port/credentialed forms.

### F-06 — `app.InitChain` bound to `InitialHeight == 1` — **met**

* `app.go:96-98` rejects any `InitialHeight != 1` before the chain-id / genesis-time / validator
  checks, so the binding is now a property of the state machine, not only of the launcher.
* `TestInitChainRejectsInitialHeightNotOne` covers `0` and `2` and asserts the specific message.
  Mutations killed:
  * gate deleted → `initial_height 0 was accepted: <nil>`
  * gate weakened to `< 1` → `initial_height 2 was accepted: <nil>`
* Reachability/consistency checked: `mainnet.BuildGenesis` and the devnet builder both write
  `InitialHeight: 1`; `mainnet.ValidateGenesisDoc` requires 1; CometBFT v0.38.27 passes
  `state.InitialHeight` (from the genesis doc, defaulted to 1 by `GenesisDoc.Validate`) into
  `RequestInitChain`, so the gate only fires on a drifted/hand-edited genesis — exactly the intent.
* Behaviour change worth recording in release notes: a devnet `genesis.json` with
  `initial_height != 1` (which `internal/genesis.Validate` does not check) now aborts at `InitChain`
  with `init_chain initial_height must be 1, got N` instead of starting. Clear, fail-fast, no test
  regressions; I consider it the intended tightening, not a regression.
* `initChainRequest` now sets `InitialHeight: 1`, so all existing `InitChain` tests keep exercising
  the success path — verified by the full suite and by the `-race` run.

## 4. Regression / weakened-assertion sweep

* No assertion in the delta was loosened: the F-01 rewrite changed `err == nil` into
  `err == nil || !strings.Contains(...)` (strictly stronger), every other change is an addition.
* Only narrowing found is the F-01 `validateValidators` call discussed above (justified, but it
  weakens *which* gate the assertion pins — see F-01 residual).
* `tx.go` diff is comment-only; no fee/refund semantics changed in this commit.
* `go vet` clean, `gofmt` clean, full suite + `-race` on the four packages green; the four touched
  tests all run (not skipped) and pass.

## 5. Findings from this review

| ID | Severity | Finding |
|---|---|---|
| R-01 | Low | F-01 duplicate-consensus-key assertion is not gate-specific: `"reuses a consensus public key"` is produced by three gates, and deleting the manifest-level `seenKey` gate (`manifest.go:275`) still passes the entire suite. Assert `"validators[1] reuses a consensus public key"` (or fund the second operator) to pin the gate. No security impact — the staking loop still rejects the manifest. |
| R-02 | Informational | `refundFee`'s new comment claims "a failed execution must not mutate other state before returning", but `executeStaking`'s `TxUndelegate` branch mutates self-bond/delegation/`NextUnbondingID` before `subBonded` can fail. Unreachable from a validated tx today and fail-closed by the end-of-block invariant check, but the comment over-claims; also the removed "best-effort" caveat (treasury debit skipped on `subAmount` error) was accurate. |
| R-03 | Informational | F-02's original ask — one test driving a *post-fee* failure through `Execute` with full-rollback + invariant assertions — is still not satisfied; the new test exercises the private helper only. |
| R-04 | Informational | Release-note item: `InitChain` now rejects `initial_height != 1` for every profile, including devnet homes whose `genesis.json` was hand-edited. |
| R-05 | Informational | Test named `TestValidateRejectsDuplicateKeysAndOperators` calls `validateValidators` in its first sub-case; a one-line comment explaining why (the fixture's second operator has no liquid allocation) would prevent a future reader from "fixing" it back to `Validate` and silently losing the gate coverage. |

Carried over, unchanged and out of scope of this delta: F-03 second half (`priv_validator_laddr`
cross-check, loose address forms), F-04 (digest is a drift pin, not authenticity), F-05 (dead
`Assess` blockers), F-07 (stale `docs/MAINNET-CANDIDATE-STATUS.md:101`), F-08 (failed execution is
free).

## 6. Recommendation

**APPROVE.**

All four follow-up claims are met at `bbbac5c` in substance: the duplicate-operator gate is now
genuinely exercised and mutation-killed, the `refundFee` comment's false caller contract is fixed and
the helper has a discriminating unit test, the start path has a real tampered-`meta.json` regression
test that kills the previously surviving mutation, and the initial-height binding is now enforced by
the state machine with mutation-killed regression tests. `go vet`, the full `go test ./...` suite and
`-race` on `internal/app`, `internal/ledger`, `internal/mainnet`, `cmd/svc-node` all pass, formatting
is clean, no tracked file outside the six was touched, and no existing assertion was weakened.

The only substantive residual (R-01, Low) is that the duplicate-consensus-key assertion is not
specific enough to pin the manifest-level gate — worth a two-line follow-up, but it does not block:
the manifest is still rejected by the staking-level gate, so there is no security or correctness gap.
R-02/R-03 are comment/test-completeness nits on code paths the base review already characterised as
unreachable defensive code.
