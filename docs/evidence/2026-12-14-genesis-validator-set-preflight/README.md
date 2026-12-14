# Genesis preflight rejects an unusable validator set

Date: 2026-12-14
Evidence class: `REPO`
Gates: F2 (genesis preflight), F1 (reproducible verification)

## The gap

`svc-node genesis verify`, `svc-node start`, `svc-node doctor` and
`svc-node checkpoint verify` all call `genesis.Validate`. That function checked
duplicate consensus keys only inside the staking branch, so a genesis with the
same ed25519 consensus key listed twice passed the preflight when the validator
set was declared directly:

```
$ /tmp/svc-node genesis verify --file case.json   # validators[1] = validators[0]
{"valid": true, ...}                              # rc=0
```

Two entries on one address make address-keyed lookups (proposer selection,
vote counting, `ValidatorByAddress`) ambiguous. CometBFT does not reject the
duplicate when it parses the document; the failure surfaces later, after keys
and peers are configured.

A second gap came from the same blind spot. CometBFT caps total voting power at
`MaxTotalVotingPower` (2^60-1) and reports an overflow only when it builds the
validator set at startup. The preflight accepted `power = 9223372036854775807`:

```
$ /tmp/svc-node genesis verify --file case.json   # power = MaxInt64
{"valid": true, ...}                              # rc=0
```

## The change

`internal/genesis/genesis.go` gains one helper, `checkValidatorSet`, called from
both `Build` and `Validate`:

- a consensus address that appears twice is an error naming the address;
- a running total above `cmttypes.MaxTotalVotingPower` is an error naming the
  limit. The comparison is written as `v.Power > max-total` so the sum cannot
  overflow before the check.

`Build` previously tracked duplicate *public keys* by base64 string; the shared
helper compares consensus addresses, which is the value CometBFT indexes by, and
it now also bounds total power. The staking branch keeps its own mapping check
(validator must exist in the staking genesis, power must match) and drops its
now-redundant duplicate test.

After the change:

```
$ /tmp/svc-node genesis verify --file dup.json
error: genesis validator 761C5EC87DCC144EC273892945E24B8D5E299BFD is duplicated   # rc=1
$ /tmp/svc-node genesis verify --file maxint.json
error: genesis total voting power exceeds the consensus maximum 1152921504606846975  # rc=1
$ /tmp/svc-node genesis verify --file genesis.json
{"valid": true, ...}                                                               # rc=0
```

Boundary checked through the CLI: a single validator with
`power = 1152921504606846975` builds and verifies, `1152921504606846976` is
rejected by `genesis build`.

## Tests

| Test | Location | What it protects |
|---|---|---|
| `TestValidateRejectsDuplicateValidatorKey` | `internal/genesis/genesis_test.go` | a clean genesis passes, one key twice fails with "duplicated" |
| `TestValidateRejectsTotalVotingPowerOverflow` | same | exactly at the limit passes, one over fails |
| `TestBuildRejectsTotalVotingPowerOverflow` | same | build cannot emit an overflowing set |
| `TestGenesisVerifyRejectsDuplicateConsensusKey` | `cmd/svc-node/init_cmd_test.go` | the operator-facing `genesis verify` path rejects it |
| `TestValidateRejectsDuplicateGenesisValidator` | pre-existing | staking path still rejects duplicates |

```
$ go test ./internal/genesis/ ./cmd/svc-node/
ok   .../internal/genesis   0.098s
ok   .../cmd/svc-node       0.552s
$ go test ./...          # node module, all packages: no failures
$ go vet ./internal/genesis/ ./cmd/svc-node/
$ gofmt -l .             # no output
```

## What this does not prove

- It does not show the validator set is *correct*: an operator can still list
  the wrong keys, and a genesis with one validator verifies by design for the
  devnet profile.
- It does not change the devnet-only restriction on `genesis build`, the
  approved allocations, or any protocol parameter.
- No gate moved. F2 still needs the founder-supplied mainnet values, and E2
  still needs the signed release and the independent verifier.
