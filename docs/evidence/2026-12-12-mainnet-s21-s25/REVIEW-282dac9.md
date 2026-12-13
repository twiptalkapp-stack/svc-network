# Independent review — `282dac9` (follow-up to APPROVE of `bbbac5c`)

Reviewer: independent, read-only. No tracked file was edited, nothing committed/pushed,
`docs/evidence/2026-12-12-mainnet-s21-s25/` was not touched.

## Reviewed range

| Role | SHA |
|---|---|
| Base (previously APPROVEd) | `bbbac5c` — test: close independent review follow-ups for mainnet gates |
| Head (under review) | `282dac9` — test: pin duplicate-key gate and clarify refund rollback limits |
| Branch | `followup/initchain-binding` (local only) |

Scope: exactly `git diff bbbac5c 282dac9`.

## Claimed scope vs. actual diff

```
$ git diff --stat bbbac5c 282dac9
 node/internal/ledger/tx.go             | 5 +++--
 node/internal/mainnet/manifest_test.go | 5 ++++-
 2 files changed, 7 insertions(+), 3 deletions(-)
```

```
$ git diff --name-status bbbac5c 282dac9
M	node/internal/ledger/tx.go
M	node/internal/mainnet/manifest_test.go
```

Exactly two files, both inside the claimed scope. No unrelated file, no generated
artifact, no dependency/manifest change, no doc change in the commit.

## Commands run and results

| Command | Result |
|---|---|
| `git diff --stat bbbac5c 282dac9` | 2 files, +7 / −3 (as above) |
| `git diff --check bbbac5c 282dac9` | exit 0, no whitespace errors |
| `gofmt -l node/internal/ledger/tx.go node/internal/mainnet/manifest_test.go` | no output (both formatted) |
| `go test ./internal/mainnet ./internal/ledger -count=1` | `ok mainnet 0.023s`, `ok ledger 19.820s` |
| `go test ./... -count=1` (extra regression sweep) | all packages `ok` |
| `go build ./...` / `go vet ./internal/mainnet ./internal/ledger` | clean |
| Comment-only proof for `tx.go` | both revisions stripped of `//` lines are byte-identical (`diff` empty → `CODE-IDENTICAL-IGNORING-COMMENTS`) |
| Non-comment changed lines across the whole diff | exactly one (the assertion string); every other `+`/`-` line is a `//` comment |

## Findings

### 1. `node/internal/ledger/tx.go` — comment only, no behavior change

The whole hunk is the `refundFee` doc comment. Proof beyond reading: after deleting
`//`-prefixed lines from both revisions the files are identical, so no statement,
expression, literal, build tag or signature changed.

Comment accuracy checked against the code (all three sentences verified):

* "rolls back only the fee" — `refundFee` touches only `s.Accounts[sender].Liquid`
  and the treasury account; nothing else (tx.go:649-662).
* "Partial state mutations from a failed execution are not rolled back" — correct and
  materially better than the old wording (which asserted the opposite invariant
  without any enforcement). There is no snapshot/revert layer in `State.Execute`;
  e.g. `TxUndelegate` mutates `v.SelfBond`/`d.Amount`/`v.Delegated` and only then calls
  `st.subBonded`, whose error returns after those mutations have landed.
* "the end-of-block invariant check is the backstop" — real: `app.go:239` calls
  `a.state.CheckCommittedInvariants()` in `FinalizeBlock` after execution and
  `EndBlockStaking`/`EndBlockGovernance`, returning
  `state invariant violation: ...` on failure. That check recomputes
  liquid/vesting/locked/bonded/unbonding/reward-pool/burned totals and conservation
  (`staking.go:1082-1142`), so leaked fee/bond mutations are caught before commit.
* "The treasury debit is skipped if it would underflow" — matches
  `if next, err := subAmount(t.Liquid, fee); err == nil { t.Liquid = next }`.

No production behavior change, and the new text is factually tighter than the old one.

### 2. `node/internal/mainnet/manifest_test.go` — assertion strengthened, not weakened

```diff
-	if err := validateValidators(m); err == nil || !strings.Contains(err.Error(), "reuses a consensus public key") {
+	// Call the inner validator directly: testAddr(2) has no liquid genesis
+	// allocation, so the public Validate path would stop at self-bond funding
+	// before reaching the duplicate-key gate.
+	if err := validateValidators(m); err == nil || !strings.Contains(err.Error(), "validators[1] reuses a consensus public key") {
```

* `err == nil` guard is unchanged, so the "accepted at all" branch is still fatal;
  the substring is only made more specific. Strictly stronger.
* The pinned string is unique to the manifest-level gate
  (`manifest.go:276`, `fmt.Errorf("%s reuses a consensus public key", prefix)` where
  `prefix = "validators[%d]"`). The other duplicate-key message,
  `manifest.go:322` → `"staking validator %s reuses a consensus public key"`, and the
  state-level one, `state.go:318` → `"staking validator %d reuses ..."`, can no longer
  satisfy this assertion. The test now really pins the manifest-level `seenKey` gate.
* Comment claim verified empirically (scratch copy, temp edit only in `/tmp`): swapping
  `validateValidators(m)` for `Validate(m)` in this test fails with
  `invalid staking genesis: staking validator 1 operator svc0202… has no liquid genesis
  allocation to fund its self bond`. `testAddr(2)` is the founder **vesting** allocation
  (`manifest_test.go:53`) and `Validate` runs `ledger.ValidateStakingGenesis` at
  `manifest.go:181` before `validateValidators` at `manifest.go:193`, so the stated
  reason for calling the inner validator directly is exactly right.
* Duplicate-key coverage through the public `Validate` path is not lost:
  `TestValidateRejectsNonCanonicalDuplicateConsensusKey` (manifest_test.go:313) still
  exercises `Validate`, and the duplicate-operator half of this test still uses
  `Validate`.

### 3. Mutation check — the tightened assertion now kills the mutant (requested check)

Done in a throwaway copy (`/tmp/mut-node`), never in the workspace:

1. Baseline: `go test ./internal/mainnet -run TestValidateRejectsDuplicateKeysAndOperators` → PASS.
2. Delete the manifest-level gate (`seenKey := …`, the `if seenKey[cons] { return … }`
   block, and `seenKey[cons] = true`; `cons` becomes unused, so the assignment was
   changed to `_, err := …` to keep the mutant compiling) →
   **FAIL**: `manifest_test.go:279: duplicate consensus key was accepted: staking
   validator validator-2 reuses a consensus public key`.
3. Same mutant with the **old** loose assertion restored (`"reuses a consensus public key"`)
   → **PASS**, i.e. the pre-`282dac9` assertion silently accepted a build with no
   manifest-level duplicate-key gate (the staking-level gate's message satisfied it).

So the follow-up closes a genuine mutation-survival hole rather than just rewording:
deleting the manifest-level `seenKey` gate now fails the duplicate-key test, and the
failure surfaces at the manifest-level gate specifically.

## Minor observations (non-blocking)

* The `refundFee` comment's "backstop" wording is accurate but scoped: the end-of-block
  invariant check catches conservation/supply-class drift, not every possible semantic
  partial mutation. The wording does not overclaim (it says "backstop", not "all
  mutations are detected"), so no change requested.
* Working tree note (not part of this commit, not caused by this review): at review time
  `git status` also shows uncommitted modifications to
  `docs/MAINNET-CANDIDATE-STATUS.md`, `docs/MAINNET-LAUNCH-MINIMUM.md`,
  `docs/MAINNET-MANIFEST.md` (mtime during this session, i.e. written by a concurrent
  session) plus the pre-existing untracked `docs/evidence/2026-12-12-mainnet-s21-s25/`.
  None of that is in `282dac9`, and this reviewer changed nothing. Whoever lands those
  doc edits should review them separately; note `docs/MAINNET-LAUNCH-MINIMUM.md` now
  cites `282dac9` as the reviewed head, so the doc edits should be committed only after
  this review lands.
* The two code files in the working tree are identical to `282dac9` (no uncommitted
  code drift), so the test results above describe the commit under review.

## Verdict

**APPROVE.**

* No production behavior change: `tx.go` is provably comment-only (comment-stripped
  files are identical), `go build ./...` and the full test suite are green.
* No weakened assertion: the only non-comment line change strengthens the check from
  `reuses a consensus public key` to `validators[1] reuses a consensus public key`, and
  the mutation check shows it now detects removal of the manifest-level `seenKey` gate
  that the old assertion missed.
* No accidental unrelated edit: two files, two hunks (one per file), all in the
  declared test/comment scope; `gofmt` clean, `git diff --check` clean.
