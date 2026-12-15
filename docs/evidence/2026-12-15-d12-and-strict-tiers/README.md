# D12 participation reclassification refused, and the strict tiers at 73a9045

Date: 2026-12-15. Branch: `test/d12-participation-tamper-2026-12-15`.
Evidence class: `REPO`.

## What D12 approves, and what the code must therefore refuse

`docs/DECISION-REGISTER.md` D12 approves Option A: a deterministic,
protocol-enforced participation reward release schedule with no discretionary
administrator release key. No numeric schedule, epoch limit, start time or pause
authority is approved, so **zero release is the default**. The participation
allocation is `KindLocked` with no tranches, interval or start time, and entry
1.65 pinned that no transaction type can move it.

One path was untested. `decodeState` accepts a state file that a host operator
can edit, and its `validateApprovedAllocations` check is what stops such a file
from redefining the approved economics. The tamper table in
`state_design_test.go` covered the founder, founders and treasury allocations but
not the participation allocation, so nothing proved that a forged state file
cannot give participation a vesting schedule — which is exactly the "release path
without an approved schedule" defect D12 names.

## Change

`TestLoadStateRejectsParticipationReclassification` in
`node/internal/ledger/state_design_test.go` adds three tampered states, each
built by `tamperedState` (write a valid state, edit the JSON, write it back):

| Case | Mutation | Expected refusal |
|---|---|---|
| becomes a vesting allocation | `kind=vesting`, founder tranches/interval/start | `allocation participation kind must be locked` |
| carries tranches while locked | `tranches=1`, kind unchanged | `allocation participation tranches must be 0` |
| swaps its total with the treasury | participation `total` = treasury total, treasury `total` = participation total | `allocation participation total must be 650000000000000000` |

Each case asserts that the error mentions `participation`, so a refusal from an
unrelated check cannot stand in for the D12 rule. The sum stays at the cap in the
third case, so supply conservation alone would not catch it.

### The determinism the third case needs

The first CI run of this branch failed on `swaps its total with the treasury`:
`validateApprovedAllocations` ranged over `s.Allocations`, a map, so with two bad
allocations the refusal named whichever the runtime visited first. The message
varied between loads, and so did the reason an operator would read.

`validateApprovedAllocations` now iterates the allocation ids in sorted order.
The test loads the tampered state 20 times and requires the exact refusal each
time, and with the sorted iteration stashed it fails on an early run (run 12 in
the recorded transcript). This is a determinism fix in the validator, not a
policy change: the same states are accepted and refused, and only the reported
reason becomes stable.

No policy, parameter or protocol identity changed, and no release path was
added.

## Strict tiers at the same head

The two strict jobs in `.github/workflows/devnet.yml` run only on
`workflow_dispatch`, so a pull request never executes them. They were run
locally at `73a9045`:

| Run | Command | Result |
|---|---|---|
| Slow matrix | `scripts/sim/matrix.py --tier slow --strict` | 3/3 passed: S11 multi-node consensus and failure injection, S12 launch and founder failover, S13 Linux package lifecycle |
| Adversarial, all tiers | `scripts/sim/adversarial.py --tier all --strict --jobs 1` | 15 passed, 0 failed, 3 launch blockers |

The three launch blockers are the same ones the fast tier reports and are all
`REAL-WORLD`: `ADV-003` (no per-peer request rate limiting, low), `ADV-004`
(stake-based Sybil resistance is not simulated, medium) and `ADV-005` (novel
exploits need an independent party, high). `mainnet_ready` is `false` in the
artifact.

`checks.txt` holds the transcripts and the verbatim `results.json` and
`findings.json` fields.

## Non-claims

- `REPO` evidence from one Linux host, not a testnet or mainnet run, and not an
  independent audit.
- A passing adversarial tier means the simulated attacks listed in
  `scripts/sim/adversarial.py` did not succeed. It does not mean no attack
  succeeds against a real deployment.
- The D12 test proves a tampered state file is refused at load. It does not
  approve a schedule, and it does not close D12: the numeric schedule,
  activation height, pause authority and the release path itself still need an
  explicit founder decision.
