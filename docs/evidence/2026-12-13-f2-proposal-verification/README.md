# F2 staking proposal verification — 2026-12-13

Status: **VERIFICATION EVIDENCE ONLY**. No F2 structural option or numeric value
is approved. F2 remains **BLOCKED**. No consensus parameter, genesis file,
production key, signature, deployment or network was created or changed.

## Scope

This bundle verifies the proposal in `docs/F2-STAKING-DECISION-PACKAGE.md`
against the current implementation and tests:

- `node/internal/ledger/staking.go` — `StakingParams`,
  `ValidateStakingParams`, `PowerForBonded`, `selectActiveSet`,
  `applySlash`, `SlashDoubleSign`, `SlashDowntime`, `ProcessDowntime`,
  `ProcessMisbehavior`, `DistributeRewards`.
- `node/internal/ledger/state.go` — `ValidateAllocationSet`,
  `ValidateStakingGenesis`, `initStaking`, `SupplyView`.
- `node/internal/ledger/tx.go` — `TxCreateValidator`, `TxDelegate`,
  `TxUndelegate`, `TxUnjail`, `TxFundRewards`.
- `node/internal/mainnet/manifest.go` — `validateValidators`,
  `validateGenesisValidators`.
- Existing tests in `node/internal/ledger/staking_test.go`,
  `staking_slashing_test.go`, `node/internal/mainnet/manifest_test.go`.

The exact proposed parameter set was also passed through
`ValidateStakingParams`, and the structural cases were passed through
`ValidateStakingGenesis`, using a temporary test-only file. Its source is in
`verification-test-source.txt`; it was deleted after the run and is not part of
the repository. The run used Go 1.26.12 and only deterministic test keys, a
devnet chain ID, and no production data.

## Result summary

1. **Every proposed numeric value satisfies the current validation
   constraints.** The complete proposed parameter set is accepted by
   `ValidateStakingParams`. The 25,000,000 SVC self-bond produces 25,000,000
   consensus power with `power_scale = 1 SVC`; six validators produce
   150,000,000 power, far below CometBFT's `MaxTotalVotingPower`
   (1,152,921,504,606,846,975). See `numeric-verification.md`.
2. **The structural blocker is confirmed.** `ValidateStakingGenesis` requires
   every positive self-bond to be debited from a `KindLiquid` genesis
   allocation owned by the validator operator. `ValidateAllocationSet` pins the
   approved four allocations: treasury is the only liquid one; founder and
   other-founders are vesting; participation is locked. The manifest also
   rejects duplicate operator addresses. Therefore four to six unique operators
   cannot pass: they have no liquid allocation, and reusing treasury as every
   operator is rejected by the manifest. Treasury delegations do not replace
   the operator's positive self-bond liquidity. See `structural-blocker.md`.
3. **Two documentation corrections are needed.**
   - The treasury residual after 100M/150M self-bond is 400M/350M SVC *before*
     the optional 50M reward pool; it is 350M/300M if that pool is also funded
     from treasury. The current package says 350-400M "for operations and
     rewards" without this distinction.
   - Under equal stake, 4-6 validators tolerate one fault, not two. Five or six
     improve redundancy and reduce correlated-failure probability, but do not
     raise the BFT fault-tolerance count above one; seven equal validators are
     needed for two faults. The current package says five or six "improve
     resilience" without this qualification.
4. **The optional 50M SVC / 24-month reward pool is economically aggressive.**
   It is 2,083,333 SVC/month total. At 4 validators that is about 520,833
   SVC/validator/month, or 25% annual on a 25M self-bond before fees and other
   stake; at 6 validators it is about 347,222 SVC/validator/month, or 16.67%
   annual. This is a policy choice, not a validated optimum. See
   `economic-security-review.md`.
5. **Recommended structural decision:** Option A2, a treasury-funded,
   treasury-owned self-bond path for the initial validator set, with unique
   operator addresses, treasury retaining the bonded principal and receiving
   the self-bond share of rewards, and the operator receiving commission only.
   This preserves the approved four allocations and operator separation without
   a permanent 100-150M SVC grant to operators. It is a protocol change and
   must not be implemented until the founder approves it and the code, tests and
   independent review are complete. Option A1 (operator-owned grant with a
   lock/clawback) is the alternative if the founder wants operator capital at
   risk. See `structural-blocker.md` and `founder-decisions.md`.

## Verification commands

The committed evidence was produced with:

```bash
export PATH=/tmp/go-toolchain/go/bin:$PATH
cd node
go test ./internal/ledger -run '^TestF2' -count=1 -v
go test ./internal/mainnet -run 'TestValidateRejectsDuplicateKeysAndOperators|TestValidateAcceptsCompleteCandidate|TestValidateRequiresStakingGenesis' -count=1 -v
go test ./internal/ledger -run 'Staking|Slashing|Unbonding|Downtime|Reward' -count=1
go test ./internal/mainnet -count=1
go test ./... -count=1
```

All commands exited 0. Raw output:

- `f2-verify-output.txt` — exact proposed params and structural cases.
- `manifest-test-output.txt` — duplicate operator and manifest acceptance tests.
- `go-test-ledger.txt`, `go-test-mainnet.txt` — relevant package suites.
- `go-test-all.txt` — full `go test ./...` suite.
- `go-version.txt` — toolchain used.

## Files

- `numeric-verification.md` — every proposed value against code constraints.
- `structural-blocker.md` — exact code paths, test evidence, and options.
- `economic-security-review.md` — budget, voting power, fault tolerance, reward
  yield, treasury residual and residual risks.
- `founder-decisions.md` — precise choices, one at a time. No approval recorded.
- `verification-test-source.txt` — temporary test source, not committed.
- `f2-verify-output.txt`, `manifest-test-output.txt`,
  `go-test-ledger.txt`, `go-test-mainnet.txt`, `go-test-all.txt`,
  `go-version.txt`.
- `register-check.txt`, `repo-safety.txt`, `diff-check.txt`.
- `SHA256SUMS` — checksums for this bundle.

## Non-claims

No F2 value or structural option is approved. No production key, seed, address,
genesis, signature, release artifact, endpoint, deployment or launch was
created. No consensus parameter or address encoding was changed. No external
audit is claimed. F2 remains **BLOCKED**; Mainnet remains **NO-GO**.
