# A non-positive validator power no longer defeats the genesis voting-power preflight

Date: 2026-12-14
Evidence class: `REPO`
Gate: F2 (genesis preflight, fail-closed checks)

## The gap

`genesis verify` checked that the total voting power stays under
`cmttypes.MaxTotalVotingPower` by accumulating into an `int64` and comparing
each entry against `MaxTotalVotingPower - total`. Nothing required an entry to
be positive, and CometBFT's own `GenesisDoc.ValidateAndComplete` only rejects
`Power == 0`.

A negative entry therefore lowered the running total and gave the next validator
more headroom than the maximum allows:

| validator | power | running total after | overflow check |
|---|---|---|---|
| v1 | -1000 | -1000 | passes |
| v2 | 2109714831 (`MaxTotalVotingPower + 500`) | 2109713831 | `2109714831 > Max - (-1000)` is false, so it passes |

Reproduced against the pre-fix code with a devnet genesis (staking disabled, so
the staking-power comparison does not run):

```
staking enabled: false
Validate result: <nil>
```

The document reached node startup, where CometBFT builds the validator set and
the arithmetic it relies on no longer holds. The preflight existed to catch that
class of document before keys and peers are set up.

## The change

`checkValidatorSet` in `node/internal/genesis/genesis.go` rejects
`v.Power <= 0` with `genesis validator <addr> has non-positive voting power <n>`
before the overflow comparison. With every entry positive the accumulated total
is monotonic and the existing comparison is exact.

## Tests

| Case | File |
|---|---|
| `TestValidateRejectsNonPositiveValidatorPower` (0, -1, `-MaxTotalVotingPower`) | `node/internal/genesis/genesis_test.go` |
| `TestValidateNegativePowerCannotMaskVotingPowerOverflow` (the table above) | `node/internal/genesis/genesis_test.go` |
| `TestGenesisVerifyRejectsNonPositiveValidatorPower` (CLI: `genesis verify --file`) | `node/cmd/svc-node/init_cmd_test.go` |

Mutation check — with the new guard removed, both genesis tests fail:

```
--- FAIL: TestValidateRejectsNonPositiveValidatorPower
    genesis_test.go:195: validator power 0 was accepted
--- FAIL: TestValidateNegativePowerCannotMaskVotingPowerOverflow
    genesis_test.go:229: a negative power masked a total above the consensus maximum
```

With the guard restored:

```
$ cd node && gofmt -l ./cmd ./internal && go vet ./... && go test ./...
ok  github.com/twiptalkapp-stack/svc-network/node/internal/genesis
ok  github.com/twiptalkapp-stack/svc-network/node/cmd/svc-node
... (full suite ok)
```

## What this does not prove

- It does not validate the production genesis: no production genesis exists and
  none may be generated here.
- CometBFT still performs its own checks at startup; this only moves the failure
  to the operator-facing preflight.
- No blocker changed state, and F2 remains blocked on the founder-authorized
  genesis and the independent review.
