# Independent security review — `git diff e2236ff 786e14c`

Reviewer: independent (fresh context), review-only session.
Repository: `/workspace/project/svc-go58`
Delta under review: `e2236ff` → `786e14c` (13 files, 339 insertions, 94 deletions)
- Base SHA: `e2236ff` "fix: let the first vesting claim pay its fee from proceeds"
- Head SHA: `786e14cc99e2143fb6e1ffa11f8ce947decf43ef` "fix: close mainnet start, genesis and fee execution gaps"
- HEAD branch: `followup/initchain-binding`
- Working tree: clean except the untracked `docs/evidence/2026-12-12-mainnet-s21-s25/` directory, which belongs to the implementation session and was **not** read for review purposes and **not** modified.

No tracked file was modified, no commit/push/merge was performed, and no production secret was accessed.
All probe/mutation work was done on throw-away copies under `/tmp/mut/`; nothing was added to the repository.

---

## 1. Environment and commands executed

Go toolchain: `/tmp/go/bin/go version` → `go version go1.26.12 linux/amd64` (module requires `go 1.26.0`).

```
cd /workspace/project/svc-go58/node
export PATH=/tmp/go/bin:$PATH
go vet ./...                 # exit 0, no output
go test ./... -count=1       # exit 0, all packages ok
/tmp/go/bin/gofmt -l .       # no files listed (all formatted)
```

Full test run (from `node/`):

```
?    .../cmd/svc-launcher   [no test files]
ok   .../cmd/svc-node       0.827s
?    .../cmd/svc-wallet     [no test files]
ok   .../internal/app       0.124s
ok   .../internal/checkpoint 0.010s
ok   .../internal/genesis   0.086s
ok   .../internal/governance 0.005s
ok   .../internal/home      0.031s
ok   .../internal/keys      1.776s
ok   .../internal/launch    0.092s
ok   .../internal/ledger    20.763s
ok   .../internal/lightclient 0.020s
ok   .../internal/mainnet   0.033s
ok   .../internal/pqc       0.005s
ok   .../internal/securefile 0.004s
ok   .../internal/signer    0.259s
ok   .../internal/vesting   0.004s
ok   .../internal/wallet    1.976s
```

Targeted run of the new/changed tests (`-run 'Mainnet|Digest|RemoteSigner|Fee|Claim|Vesting|ABCI|AppHash|Staking|ValidateGenesis' -v`) — every new test passes:
`TestLoadStartInputsMainnetRequiresPinnedDigest`, `TestABCIRequiresMainnetGates`, `TestMainnetBuildGenesisCommand`,
`TestValidateRejectsDisabledStaking`, `TestValidateGenesisDocRejectsNonEmptyAppHash`,
`TestValidateRejectsNonBuildableVestingInterval`, `TestValidateRejectsNonMonthlyVestingInterval`,
`TestValidateRejectsDevnetLikeIdentity`, `TestDelegateFeeChargedToTreasury`,
`TestInitMainnetRejectsMalformedRemoteSigner`.

Mutation testing (9+3 mutants, each on a fresh copy of `node/` under `/tmp/mut/`, targeted packages re-run):

| # | Mutation applied to the delta | Result |
|---|---|---|
| M1 | delete the pinned `--manifest-digest` check in `loadStartInputs` | KILLED |
| M2 | revert `cmdABCI` to `home.LoadMeta` (old, ungated path) | KILLED |
| M3 | delete the `app_hash must be empty` check | KILLED |
| M4 | delete the `enabled staking` check in `Validate` | KILLED |
| M5 | widen vesting cadence back to the 28–31 day window | KILLED |
| M6/M6b | delete all 5 `s.refundFee(...)` call sites (compiles clean) | **SURVIVED** |
| M7 | delete the `--manifest-digest` check in `build-genesis` | KILLED |
| M8 | delete `ValidateRemoteSigner` call in `home.Init` | KILLED |
| M9 | delete `home.ValidateRemoteSigner` call in `loadStartInputs` (start) | **SURVIVED** |
| M10 | delete the duplicate-operator check in `validateValidators` | **SURVIVED** |
| M11 | delete the duplicate-consensus-key check in `validateValidators` | SURVIVED (still caught by the second check at `manifest.go:322`) |

Probe tests (in `/tmp/mut/p*`, deleted from the repo copy afterwards; the repository itself never contained them):
`TestProbeFailedUndelegatePartialState`, `TestProbeRefundFeeSelfTreasury`, `TestProbeRemoteSignerForms`,
`TestProbeDuplicateErrors`.

---

## 2. What I verified as correct

### 2.1 Mainnet start / ABCI gates (focus 1)

* `loadStartInputs(home, ack, pinnedDigest)` (`node/cmd/svc-node/start_cmd.go:33`) is now the **single** entry point for both `start` and `abci`. `cmdABCI` no longer calls `home.LoadMeta` directly (`start_cmd.go:207-230`), so the "debugging" path cannot skip the gates. Grep confirms there is no other code path that constructs the ABCI app or execs CometBFT (`app.New(`/`abciserver.NewServer`/`exec.Command(... "start")` occur only in `start_cmd.go`; `svc-launcher` has no mainnet start path).
* Gate order is fail-closed and precedes every side effect: profile check → `--ack-mainnet` → remote signer present → remote signer format → no local `priv_validator_key.json`/`.enc` → genesis load/validate → profile/chain-id/network-id cross-checks → manifest load/`Validate` → `--manifest-digest` present → digest equality → manifest↔home identity → `ValidateGenesisDoc` → genesis `.sha256` sidecar match. `app.New` (which creates/opens the state file) and the CometBFT exec happen only after all of this.
* No bypass through the profile field: a mainnet genesis can never run under a `devnet` home (`gs.Profile != meta.Profile`), and a `devnet` genesis cannot carry a mainnet chain-id (`ledger.ValidateProfileIdentity` requires `svc-local-` prefix for devnet, and `doc.ChainID` must equal `meta.ChainID`).
* `build-genesis` now requires `--manifest-digest` matching the computed digest before writing (`mainnet_cmd.go:141-150`), and `WriteGenesis` → `BuildGenesis` → `ValidateGenesisDoc` binds the produced document to the manifest.
* Digest comparison uses `strings.EqualFold` on the full hex string (no prefix/partial matching); both sides are trimmed.
* Tightening side effects that are intentional and safe: `abci` on a devnet home now also runs `keys.RequirePlaintextIfVault` and the genesis/identity cross-checks. This is a behaviour change for `abci` (previously it started with only `LoadMeta`) but it is a consistent tightening, not a regression, and `go test ./cmd/svc-node` passes.

### 2.2 Genesis binding (focus 2)

* `initial_height == 1` — enforced by `ValidateGenesisDoc` (`manifest.go:408`), pre-existing, still covered by `TestValidateGenesisDocRejectsInitialHeightDrift`; `BuildGenesis` writes 1.
* `app_hash` empty — new check (`manifest.go:411`), covered by `TestValidateGenesisDocRejectsNonEmptyAppHash`, killed by M3.
* enabled staking — new `Validate` check (`manifest.go:178`), killed by M4; `BuildGenesis` keeps its own duplicate guard; `validateGenesisValidators` keeps a third.
* fixed 30-day vesting cadence — `validateVestingCadence` now requires `ledger.MonthSeconds` exactly (`manifest.go:238`), matching `ledger.ValidateAllocationSet(..., MonthSeconds)` in `ledger.NewState` (`state.go:177`, `state.go:550`), `internal/vesting/schedule.go` (`fixedMonthSeconds`) and `internal/genesis/genesis.go:74`. Killed by M5. The removal of the 28–31-day window is a *tightening* that removes an accept-then-fail-at-runtime mismatch; the "founder decision" note is preserved in the error text.
* The genesis↔manifest binding is complete: allocations (deep-equal after ID sort, including `StartTime`/`IntervalSeconds`), staking genesis (`reflect.DeepEqual`), fee policy (`reflect.DeepEqual`), consensus params, validator set + powers, genesis time, denom/decimals/max supply, chain/network id. Mutation M1/M2/M7 confirm the digest gate is load-bearing, and the existing drift tests (`RejectsAllocationDrift`, `RejectsFeePolicyDrift`, `RejectsConsensusParamDrift`) confirm the content binding.

### 2.3 Fee execution (focus 3)

* Claim fee is withheld from proceeds (`tx.go:606-624`): `alloc.Claimed += tx.Amount` (gross), recipient credited `tx.Amount - fee`, treasury credited `fee`. Supply conservation holds (vesting −gross = liquid +net + treasury +fee) and `TestClaimFeeIsWithheldFromProceeds` asserts the net credit, the treasury credit, the gross `Claimed` value and `CheckInvariants()`. `TestClaimBelowFeeIsRejected` covers the `amount < fee` rejection.
* Fee destination is constrained to `treasury` (`FeePolicy.Validate`), `TreasuryAddress()` cannot be the governance escrow (`state.go:243`, `governance.go:118`), so fee credits can never corrupt the escrow invariant.
* `refundFee` cannot double-credit when the sender *is* the treasury: `Execute`'s charge is a debit+credit on the same `*Account`, and the refund is the symmetric credit+debit. Verified empirically (`TestProbeRefundFeeSelfTreasury`): treasury `50000000000000000 → 50000000000000000`, `CheckInvariants() == nil`. It also cannot inflate supply when the treasury is missing, because `feeCharged` is only set after the treasury-existence check.
* `TestDelegateFeeChargedToTreasury` correctly asserts the staking success path (treasury +1000, delegator 89999000, invariants OK).

---

## 3. Findings

### F-01 — `Low` — The rewritten duplicate-validator regression test no longer exercises either duplicate gate

`node/internal/mainnet/manifest_test.go:263-289` (`TestValidateRejectsDuplicateKeysAndOperators`) appends a second validator to `testManifest()`, whose staking params now have `MaxValidators: 1`. Both sub-cases are therefore rejected earlier by `ValidateStakingGenesis` ("staking genesis has 2 validators, more than max_validators 1") and never reach `validateValidators`.

Evidence (probe `TestProbeDuplicateErrors`, run in `/tmp/mut/p1`):

```
duplicate consensus key -> invalid staking genesis: staking genesis has 2 validators, more than max_validators 1
duplicate operator     -> invalid staking genesis: staking genesis has 2 validators, more than max_validators 1
two distinct validators, max_validators=1 -> invalid staking genesis: ... max_validators 1
```

Mutation M10 (delete `seenOperator` check) and M11 (delete `seenKey` check) both survive the `./internal/mainnet` suite. No test anywhere asserts the `reuses operator` message. The duplicate-consensus-key gate is still covered by `TestValidateRejectsNonCanonicalDuplicateConsensusKey` and by the second check at `manifest.go:322`, but the duplicate-operator gate is now entirely untested — and `MaxValidators >= 2` is exactly the shape a real mainnet manifest will have.

Recommendation: set `m.Staking.Params.MaxValidators = 2` in both sub-cases and assert on `"reuses a consensus public key"` / `"reuses operator"` instead of a bare `err != nil`.

### F-02 — `Low` — The new `refundFee` behaviour is untested, currently unreachable, and its doc comment is wrong about the caller contract

* Zero coverage: M6b removes all five `refundFee` call sites and the whole `./internal/ledger` + `./internal/app` suite still passes. No test constructs a post-validation execution failure.
* Unreachable today: every `Execute` failure path after the fee charge is guarded by an equivalent `validate` precondition (`liquid >= amount+fee`, `min_delegation`, `min_self_bond`, validator existence, tombstone/jail state). I could not produce a reachable failure from a validated transaction (`TestProbeReachableExecutionFailure`).
* The comment says "a caller that sees an execution error must not commit the block", but these paths return `fail(CodeState, ...), nil` — the error is `nil`, so `app.FinalizeBlock` (`app.go:209-215`) keeps the block and `Commit` persists it. A caller cannot distinguish these from a normal failed transaction.
* Partial mutations are not rolled back. Probe `TestProbeFailedUndelegatePartialState` (forcing `subBonded` to fail after the delegation mutation):

```
failing undelegate -> code=10 log="insufficient balance: 0 < 10000000" err=<nil>
liquid 89999000 -> 89999000 (fee refunded=true)
validator delegated 10000000 -> 0          <-- delegation destroyed
unbonding entries 0 -> 0                   <-- no unbonding entry created
CheckInvariants -> total_bonded 0 does not match validator sum 10000000000
```

The fee is rolled back but the delegation is not; the only thing standing between this and silent corruption is the end-of-block `CheckCommittedInvariants` (fail-closed halt → liveness, not fund loss). The same ordering hazard pre-exists in `executeGovernance` (`governance.go:618-624`: `from.Liquid` and the escrow are mutated before the proposal-id overflow error), and governance is disabled in this build.

Recommendation (non-blocking): either delete the refund paths as unreachable defensive code, or restructure `Execute` so all fallible work happens before any mutation (e.g. compute the whole transition, then apply), or convert these to real errors returned to ABCI so the block is not committed. Fix the comment either way. Add at least one test that drives a post-fee failure and asserts full rollback + invariants.

### F-03 — `Low` — Start-time remote-signer validation is not covered by tests, and the validated value is not the value CometBFT uses

* M9 (delete `home.ValidateRemoteSigner` in `loadStartInputs`) survives: no test asserts that `start` refuses a mainnet home whose `meta.json` `remote_signer` was edited to a malformed value after `init`. Only `home.Init` (M8, killed) is covered.
* `start` validates `meta.RemoteSigner` but never reads `config.toml`; CometBFT signs according to `priv_validator_laddr` in `config.toml` (`home.go:191`). A hand-edited `config.toml` can therefore point at a different signer than the one that was validated. The impact is contained (removing `priv_validator_laddr` without a key file makes CometBFT exit — `privval.LoadFilePV` errors on a missing key rather than generating one; a *local* key file is refused by the gate), so this is defence-in-depth, not a bypass.
* `ValidateRemoteSigner` accepts several forms CometBFT cannot use (probe `TestProbeRemoteSignerForms`):

```
"tcp://127.0.0.1:26659"    -> ok   (loopback: a "remote" signer can still be a local process)
"tcp://0.0.0.0:26659"      -> ok   (unspecified)
"tcp://:26659"             -> ok   (no host; u.Host is ":26659", so the empty-host check does not fire)
"tcp://host:99999"         -> ok   (port not range-checked)
"tcp://host:26659/extra"   -> ok   (path ignored)
"tcp://user:pw@host:26659" -> ok   (credentials; manifest-level validation rejects these for signer endpoints)
```

The doc comment already discloses that the check does not prove reachability or non-locality, and the loopback default is what `home_test.go` uses, so this is a design limitation rather than a defect — but the mainnet custody story would be stronger if loopback/unspecified/credentialed addresses were rejected for the mainnet profile (as `validateValidators` already does for manifest signer endpoints) and if the port were range-checked.

Recommendation: add a `start` test that tampers `meta.json`'s `remote_signer`; consider parsing `config.toml` at start and requiring `priv_validator_laddr == meta.RemoteSigner` for the mainnet profile.

### F-04 — `Informational` — The pinned digest is a consistency check, not a founder-authenticity proof

`--manifest-digest` is supplied by the same operator who supplies the manifest, and `mainnet.Digest` deliberately strips `Authorization` (`manifest.go:520-527`, asserted by `TestDigestIsDeterministicAndIgnoresAuthorization`). Consequences:

* Anyone who can write the node home can substitute a manifest *and* recompute the digest; the gate protects against accidental drift (wrong home, stale file), not against a malicious operator.
* Two manifests that differ only in the founder signature envelope share the same digest. Since `loadStartInputs` calls `mainnet.Validate` (which does not verify authorization), the pinned digest says nothing about founder sign-off.
* `start` also never calls `mainnet.Assess`, so the "fewer than four validators", "no seeds", "authorization" and review blockers are not evaluated on the start path (the manifest can be started with a single validator). That is consistent with "no mainnet chain is active" but is worth stating explicitly in the docs.

Recommendation: document the digest as a drift/consistency pin (the docs already say "founder-published"; add that the pin does not authenticate the publisher), and consider a second digest that covers the authorization envelope, or requiring `verify-authorization` before `start` once a trust set exists.

### F-05 — `Informational` — Dead blockers in `Assess` after the new `Validate` gates

`AssessWithAuthorization` still emits "staking is disabled in the genesis candidate" (`manifest.go:585`) and "allocation %s uses a %d second vesting interval; the production month rule is a founder decision" (`manifest.go:593`), both of which are now unreachable because `Validate` rejects those manifests first. `Report.StakingEnabled` is now always `true`. The test change in `TestAssessRecordsExternalGates` (dropping the "staking is disabled" expectation) is consistent, but the dead branches should be removed or kept deliberately with a comment.

### F-06 — `Informational` — Initial-height binding lives only in the CLI/manifest layer

`app.InitChain` (`app.go:78`) does not assert `req.InitialHeight == 1`; the only enforcement is `mainnet.ValidateGenesisDoc` plus `BuildGenesis` writing 1. Because the app is only started through `start`/`abci` (which both validate), this is not exploitable, but a consensus-level assertion in `InitChain` would make the binding a property of the state machine rather than of the launcher.

### F-07 — `Informational` — Stale security-status statement outside the delta

`docs/MAINNET-CANDIDATE-STATUS.md:101` still says "The devnet-only startup refusal is unchanged." That is now false: this delta replaces the refusal with the gated start path. `docs/MAINNET-MANIFEST.md` and `cmd/svc-node/main.go`'s usage text were updated, but the candidate-status document was not. Please update it so the published security posture matches the code.

### F-08 — `Informational` — Fee policy: failed execution is free

Refunding the fee on a failed staking/governance/transfer execution means a transaction that passes `validate` but fails in `Execute` costs the sender nothing and does not advance the nonce, i.e. it is replayable for free. Today no such path is reachable (see F-02), so this is a policy question rather than a live spam vector, but it is the opposite of the usual "fees are charged on failure" anti-spam default. If the refunds are kept, add a test proving no reachable free-failure path exists, or charge the fee and document why.

---

## 4. Severity summary

| ID | Severity | Area | Blocking? |
|---|---|---|---|
| F-01 | Low | regression test is vacuous (duplicate operator gate untested) | No |
| F-02 | Low | refundFee untested/unreachable; misleading comment; partial mutations not rolled back | No |
| F-03 | Low | start-time signer validation untested; validated value ≠ CometBFT's value; loose address forms | No |
| F-04 | Informational | digest pin is a drift check, excludes authorization, not used with `Assess` | No |
| F-05 | Informational | dead blockers in `Assess` | No |
| F-06 | Informational | initial-height binding not in `app.InitChain` | No |
| F-07 | Informational | stale `MAINNET-CANDIDATE-STATUS.md` claim | No |
| F-08 | Informational | failed execution is fee-free by design | No |

No finding allows a mainnet-profile node to start without `--ack-mainnet` **and** a matching `--manifest-digest`, no finding breaks supply/treasury/escrow conservation, and no finding bypasses the genesis↔manifest binding. `go vet ./...` and `go test ./... -count=1` both pass on the reviewed SHA.

## 5. Recommendation

**APPROVE** — the delta closes the gaps it claims to close (ABCI gate bypass, pinned-digest binding, empty `app_hash`, enabled staking, 30-day cadence, claim-fee accounting) with no reachable security regression.

Follow-ups I would like to see before the next commit touching this area (none of them block this delta):
1. Fix `TestValidateRejectsDuplicateKeysAndOperators` (set `MaxValidators = 2`, assert the specific errors) — F-01.
2. Either test the `refundFee` paths with full-rollback assertions or remove them, and correct the "must not commit the block" comment — F-02.
3. Add a `start` test for a tampered `meta.json` remote signer; consider requiring `config.toml`'s `priv_validator_laddr` to match, and tightening the accepted address forms — F-03.
4. Update `docs/MAINNET-CANDIDATE-STATUS.md` and clarify that the pinned digest does not authenticate the publisher — F-04, F-07.
