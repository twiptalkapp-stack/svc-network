# Deterministic PoS simulation and fuzz evidence — 2026-12-11

Scope: Go node module (`node/`) on one Linux x64 host. This is simulation and
fuzzing evidence, not physical hardware or real wide-area network evidence. No
economic, governance, chain-ID, seed, custody or mainnet parameter is chosen or
activated.

## What runs

`scripts/sim/run-simulations.sh` reproduces this directory. It runs:

- `go vet ./...`
- full `go test ./... -count=1`
- `TestDeterministicPoSSimulation`: 20 seeds, 16 validators, 150 blocks each.
  Each block randomizes transfers, delegation, undelegation, validator
  creation, unjail, reward funding, downtime participation and duplicate-vote
  evidence. It asserts `CheckInvariants` after every block and requires the
  final state hash to match when the same seed is replayed.
- `TestPoSSimulationLargeValidatorSet`: 64 and 200 validators, 60 blocks, same
  determinism and invariant checks.
- `TestSimulationRejectsMaliciousTransactions`: wrong chain ID, overspend,
  nonzero fee, below-minimum delegation, duplicate consensus key, forged
  consensus registration and replay are rejected without state mutation.
- `TestSimulationEquivocationIsSlashedOnce`: duplicate-vote evidence tombstones
  and slashes once; replaying the same evidence is idempotent.
- `TestSimulationStateRoundTrip`: canonical encode/decode preserves the state
  hash and committed invariants.
- `TestSimulationStateMigrationIsDeterministic`: v1 to v2 migration is
  byte-identical on replay and sets the conservative creation height.
- `TestAcceleratedPoSSimulationLongRun`: 1,000-block deterministic run at 64
  validators, replayed for the same state hash.
- fuzz seed corpus for all fuzz targets;
- 5-second fuzz campaigns for transaction, state, migration, staking-parameter,
  vesting, genesis, mainnet manifest, trust-set, checkpoint and light-client
  policy decoders.

## Result

Every command exited 0. See `environment.txt` for the exact git SHA, Go version
and timestamp, and each `*.txt` log for the command output and `EXIT=` line.
`SHA256SUMS` binds the evidence files.

## What this does and does not prove

It exercises the ledger's stake, slash, downtime, unbonding, reward and supply
paths with many deterministic random schedules and verifies that the same seed
produces the same state. It found and fixed a simulation-harness nondeterminism
(map iteration consuming RNG), not a ledger nondeterminism.

It does **not** prove:

- real CometBFT consensus safety or liveness under network partitions;
- real hardware, disk, clock or kernel behaviour;
- wide-area latency, packet loss or Byzantine multi-host behaviour;
- HSM or remote-signer behaviour;
- that the fuzz campaigns covered every input class.

Those require the multi-host and physical test kits. No MAINNET GO is claimed.
