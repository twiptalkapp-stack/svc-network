# PoS safety, validator admission and economics evidence — 2026-12-11

Scope: Go node module (`node/`) on a disposable local test setup. No economic,
governance, chain-ID, seed or mainnet parameter is chosen or activated. Mainnet
remains fail-closed.

## What this change fixes

1. **Removed an arbitrary fixed validator ceiling.** `node/internal/genesis`
   rejected any genesis with more than 100 validators. That was a hard-coded
   admission cap, not a protocol limit. Genesis construction now rejects only an
   empty set; admission is bounded by the explicit `max_validators` protocol
   parameter, the CometBFT total-voting-power limit and host resources.
2. **Added the consensus voting-power bound.** `MaxTotalVotingPower` mirrors
   CometBFT v0.38 (`types.MaxTotalVotingPower = math.MaxInt64 / 8`). Genesis
   validation, state invariants and committed-state checks reject a validator
   set whose total power exceeds it.
3. **Added committed-state power checks.** `State.CheckCommittedInvariants`
   rejects persisted or committed state where an active validator's power
   exceeds the power derived from its current stake. It is used when state is
   created, migrated, loaded and at the end of `FinalizeBlock`.
4. **Bounded duration arithmetic.** `unbonding_seconds` and `jail_seconds` are
   bounded, and `blockTime+duration` saturates at `math.MaxInt64` instead of
   wrapping. A huge unbonding period can no longer mature immediately through
   integer overflow, and a huge jail period can no longer become an immediate
   unjail.
5. **Literal economics regression test.** The founder-approved values are
   asserted with independent decimal literals, not only package constants:
   10,000,000,000 SVC maximum supply, 8 decimals, treasury 500,000,000, founder
   2,500,000,000 over 48 monthly tranches, other founders 500,000,000 over 24
   monthly tranches, participation 6,500,000,000 locked.

## Test evidence

Environment: Linux x64, Go 1.26.12, CometBFT v0.38.27 module.

- `go-vet.txt` — `go vet ./...` exit 0.
- `go-test.txt` — full `go test ./... -count=1` exit 0.
- `go-race.txt` — full `go test ./... -race -count=1` exit 0.
- `large-validator-genesis.txt` — genesis builds and validates 1, 101, 128,
  256, 512 and 1024 validators.
- `pos-safety-and-economics.txt` — 128- and 256-validator staking genesis,
  unsafe-duration rejection, saturating time arithmetic, active-set and
  consensus-power bounds, committed power bound, and literal approved economics.

## Reproduce

```bash
cd node
go vet ./...
go test ./... -count=1
go test ./... -race -count=1
go test ./internal/genesis -run TestBuildAcceptsLargeValidatorSetsWithoutFixedCeiling -v
go test ./internal/ledger -run 'TestStakingGenesisSupportsLargeValidatorPopulations|TestFounderApprovedEconomicsLiteralValues|TestCommittedInvariants' -v
```

## Residual risks and non-claims

- These are unit and property tests on one host. They do not prove physical
  hardware, real network conditions, multi-host latency or adversarial
  wide-area consensus behaviour.
- `max_validators` remains a founder decision (D2). This change removes the
  hidden hard-coded ceiling; it does not choose a production value.
- The CometBFT total-power constant is mirrored from the pinned module. If the
  consensus engine changes, the constant must be re-verified.
- No HSM, remote signer, mainnet genesis, chain ID, seed or value-bearing
  transaction is involved.
