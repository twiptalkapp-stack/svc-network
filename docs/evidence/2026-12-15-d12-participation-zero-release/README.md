# D12 participation: zero release pinned by a test

Date: 2026-12-15. Branch: `test/d12-participation-zero-release-2026-12-15`.
Evidence class: `REPO`.

## Question

Is the D12 participation release schedule implemented and tested, or only
specified?

## Answer

Only specified, and that is the approved state. D12 Option A approves a
protocol-enforced release schedule as policy but approves no numeric amounts,
rates, epoch limits, start time, duration, curve, authority identities or
activation date. Zero release is the default until a separate explicit approval.
The build therefore has no release path at all:

- `ParticipationTotal` is a `KindLocked` allocation
  (`node/internal/ledger/state.go:204`). A locked allocation never vests and has
  no `Claimable` path: `Claimable` returns `"0"` for anything that is not
  `KindVesting`.
- There is no `ParticipationSchedule`, `participation_schedule` or
  `ParticipationPlan` type, field or transaction anywhere in the Go or Rust
  sources.
- Governance execution is text-only, so a passed proposal cannot release
  participation funds.

Implementing a release path now would invent the founder decisions that D12
leaves open, so this increment does not implement one.

## What this increment adds

`node/internal/ledger/participation_release_test.go` pins the current state so a
release path cannot be added silently:

| Assertion | Catches |
|---|---|
| the participation address is not a vesting allocation | a schedule added to the address |
| kind is `KindLocked`, total is `ParticipationTotal`, no tranches/interval/start | a schedule added to the allocation |
| `Claimable` is `"0"` at six block times up to 2200-01-01 | any vesting curve |
| all nine transaction types fail `CheckTx` and `Execute` from the participation address | a new debit path |
| liquid balance stays `0`, locked supply stays `ParticipationTotal`, invariants hold | value leaking out of the allocation |

`checks.txt` shows the test passing, a probe that gives the allocation a 48-month
schedule and makes the test fail, and the full `go test ./...` run.

## Non-claims

- `REPO` evidence only. This is not the D12 implementation and does not close
  F3. The founder still supplies the numeric schedule, the schedule hash, the
  authorities and the activation decision.
- An independent review found U2 NO-GO for design readiness; this test does not
  change that finding.
