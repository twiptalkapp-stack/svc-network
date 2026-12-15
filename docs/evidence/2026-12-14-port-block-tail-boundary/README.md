# The port allocator no longer hands out a block that crosses into the ephemeral range

Date: 2026-12-14
Evidence class: `REPO`
Gates: O1 (testnet runbook and tooling), F6 (multi-node verification)

## How it was found

The `SSH harness orchestration smoke (single host)` check failed on PR #109 head
`dd4aa3f6d9b8` (run `49371131452`, job `151944942005`, step "Test the port
allocator and port probe"):

```
FAIL: test_a_low_ephemeral_boundary_shrinks_the_search_space
  self.assertLess(base + 3 * 10 + 2, 20100)
AssertionError: 20102 not less than 20100
```

The pull request changed a workflow file and documentation, so the failure was
not caused by it. `allocate_block` shuffles its candidates with an unseeded
`random.Random()`, and only one of the eight candidates crosses the boundary, so
the check failed roughly one run in eight.

## Root cause

`scripts/multihost/free_ports.py` bounded the last host's **base** port, not the
last port the block uses:

```python
last_base = high - (hosts - 1) * step          # before
last_base = high - 1 - (hosts - 1) * step - (extra - 1)   # after
```

With `hosts=4, step=10, extra=3` and a boundary of 20100, the old bound allowed
a block starting at 20070, whose last port is 20070 + 3*10 + 2 = 20102. That
port is inside the kernel's ephemeral range, which is exactly the situation the
module exists to prevent: the kernel can hand the port to an outbound connection
between allocation and use, and the node then fails with `address already in
use` mid-run. The module docstring states the invariant the code did not hold.

## The change

- `allocate_block` subtracts the whole span `(hosts-1)*step + (extra-1)` plus
  one, so the highest offered base keeps every port below the boundary.
- The rejection threshold becomes `last_base < low` instead of `<= low`: a range
  where exactly one base fits is usable and no longer rejected.

Tests in `scripts/multihost/test_free_ports.py` (11 -> 13):

| Case | What it pins |
|---|---|
| `test_a_low_ephemeral_boundary_shrinks_the_search_space` | now seeded over 20 seeds with `block_free` stubbed, so it asserts the invariant instead of sampling it |
| `test_the_block_tail_is_never_offered_as_a_base` | records every base offered to `block_free`; 20070 is never offered and every offered block ends below the boundary |
| `test_a_range_that_fits_only_without_the_tail_is_rejected` | boundary 20032: the base port fits, the tail does not, so `ValueError` |

## Verification

```
$ python3 scripts/multihost/test_free_ports.py
Ran 13 tests in 0.188s
OK

$ python3 scripts/multihost/test_probe_ports.py
Ran 3 tests in 0.299s
OK
```

Mutation check: with `free_ports.py` reverted to `high - (hosts-1)*step`, the
suite fails with 2 failures, including `AssertionError: ValueError not raised`
for the new tail case. With the fix restored, 13 tests pass.

`bash scripts/multihost/test-localhost-orchestration.sh` cannot run in this
container (`missing tool: ssh`). CI installs OpenSSH and runs it, so the
orchestration smoke check on this pull request is the check that exercises the
allocator end to end.

## What this does not prove

- The allocator still cannot see a port taken by another host on the network; it
  probes the wildcard address on one host only.
- The strict tiers, the readiness verdict and every `REAL-WORLD` gate are
  untouched. This is a tooling defect that made a CI check flaky and would have
  produced a real bind failure on a busy host.
