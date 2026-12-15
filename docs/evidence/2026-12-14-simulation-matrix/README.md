# Mainnet-like simulation matrix

Date: 2026-12-14. Branch: `feat/simulation-matrix-2026-12-14`.
Evidence class: `REPO` (simulation).

## Why

Readiness review needed a single reproducible place where each area of the
intended Mainnet configuration is exercised, with explicit assertions and an
honest statement of what a passing row does and does not prove. Existing suites
(Go unit and fuzz tests, local devnet C1-C16, launch simulation, package tests,
monitor tests) were strong but scattered: no artefact said which scenario covers
which gate, and no artefact recorded that a scenario was skipped for a missing
toolchain.

## What was added

- `scripts/sim/matrix.py`: 14 scenarios across F1, F2, F3, F5, F6, E2 and O1,
  each with `proves` and `cannot_prove` text and assertions beyond `exit==0`.
- Statuses `passed`, `failed`, `skipped-prereq`, `partial-prereq`,
  `skipped-platform`. A skip is never a pass. `--strict` (used in CI) turns a
  missing prerequisite into a failure.
- Evidence per run: `environment.txt`, per-step logs, `results.json` with each
  assertion and log hash, and `SHA256SUMS`.
- A CI job `simulation-matrix` running the fast tier with `--strict` and
  uploading the evidence directory.
- `docs/SIMULATION-MATRIX.md`: scenario table, mapping to the founder's
  scenario list, and the list of things simulation cannot establish.

## Result at head `9fede7f` (Go installed)

```
$ python3 scripts/sim/matrix.py --tier all --strict --evidence-dir /tmp/matrix-final
{"passed": 13, "skipped-platform": 1}
rc=0
```

Thirteen scenarios passed with real assertions, including the four that start a
local devnet (S11 multi-node consensus, S12 launch and founder failover, S13
package lifecycle) and S09, which now re-verifies every evidence manifest after
this run's own files were written. S14 is `skipped-platform`: it needs a Windows
runner, and a skip is not a pass. Its CI counterpart runs inside the Windows
job.

`results.json` in this directory is the machine-readable record: each scenario,
each step, each assertion, and the hash of every log.

## Local result on this host without Go

This host has no Go or Rust toolchain, so every Go-based step is
`skipped-prereq` here and the fast tier cannot pass locally. That is the
intended behaviour and is recorded in `checks.txt`: the runner reports the skip
and its reason rather than a green row. The full fast tier runs in CI with Go
installed.

S09 and S10 were used to validate the runner end to end: five bash/Python steps
executed with real assertions, and the missing `scripts/laptop/test-install.sh`
(not yet merged from #87) and the missing `go` toolchain were reported as skips,
not failures.

## Non-claims

Simulation only. No production key, genesis, signature, deployment, public
testnet or Mainnet activation. Operator independence, custody, external
infrastructure, independent verification and founder authorization remain
outside what any row here can establish.
