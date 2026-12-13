# Verification evidence (2026-12-12)

Scope: local software and simulation verification for the governance approval
gate and state invariants, checkpoint freshness/publisher policy, vesting
comparison and post-quantum registry. No mainnet genesis, deployment,
production secret or governance activation is included.

Baseline: `main` at `302a1d0e741277706c35633ef7961db37c446154` plus this change.
Go `1.26.12`, Linux amd64.

| Check | Command | Result |
|---|---|---|
| Go vet | `cd node && go vet ./...` | PASS |
| Go tests | `cd node && go test ./... -count=1` | PASS |
| Go race tests | `cd node && go test ./... -race -count=1` | PASS |
| Full simulation and fuzz script | `FUZZTIME=2s bash scripts/sim/run-simulations.sh /tmp/sim-2026-12-12-final3` | PASS |
| Checkpoint fuzz | `cd node && go test ./internal/checkpoint -run=^$ -fuzz='^FuzzCheckpointValidate$' -fuzztime=5s` | PASS |
| Light-client policy fuzz | `cd node && go test ./internal/lightclient -run=^$ -fuzz='^FuzzPolicyValidate$' -fuzztime=5s` | PASS |
| Repository safety scan | `bash scripts/check-repo-safety.sh` | PASS |
| Evidence checksums | `python3 scripts/check-evidence.py` | PASS, 228 verified, 4 external |
| Live light-client smoke | `python3 scripts/light/smoke_light_verify.py --workdir /tmp/svc-light-smoke-2026-12-12-final --json-out docs/evidence/2026-12-12-light-client/summary.json` | PASS, 13/13 checks |

The `sim/` directory contains the captured simulation output. Its
`environment.txt` records the baseline SHA because the script ran before this
change was committed; the test results therefore cover the baseline plus the
working-tree changes in this PR. `sim/SHA256SUMS` covers the captured text
files.

This evidence does not close founder decisions D9, D10, D12 or D13, physical
HSM/multi-host drills, or branch-protection administration.
