# Devnet port block locks are released when the probe fails

Date: 2026-12-14
Campaign: SVC readiness (O1 reproducible verification / F6 testnet tooling)
Base: `readiness/f1-f2-ci-2026-12-13` @ `1bb31b9`

## Defect

`choose_base_port` in `scripts/devnet/run_devnet.py` takes an advisory lock on a
candidate block, then probes the block by binding every port it needs. When the
probe failed because another run already used the block, the loop skipped to the
next candidate **without releasing the lock**:

```python
if hold and _lock_block(base) is False:
    continue
if block_free(base, total):
    return base
# lock kept even though this process never uses the block
```

`_PORT_LOCKS` was a plain list of file descriptors, so nothing could identify
which block a descriptor belonged to. The skipped block stayed reserved for the
lifetime of the process. A long-lived caller (the multihost harness, a CI job
that runs several devnets, an operator shell) could therefore exhaust the
candidate list and fail with `no free devnet port block` even though the block it
was reserving had been idle for minutes. The same leak applied to the pinned
`--base-port` path, which raised without releasing.

## Fix

- `_PORT_LOCKS` becomes `{base: fd}` so a single block can be dropped.
- `_lock_block` returns the descriptor (or `False` when another process holds
  the block, `None` when `fcntl` is unavailable, i.e. Windows).
- `_release_block(base)` closes one descriptor; `release_blocks()` now reuses it.
- The scan loop and the pinned path call `_release_block` when the bind probe
  fails.

Locking behaviour is otherwise unchanged: a run still holds its chosen block
until it exits, and the pinned path still fails closed.

## Tests

`scripts/devnet/test_port_blocks.py` (new, wired into the devnet workflow unit
job) covers the leak with real sockets and a real second process:

| test | asserts |
| --- | --- |
| occupied block skipped | the skipped base is not in `_PORT_LOCKS`; a separate process can `flock` its lock file |
| pinned occupied block | the failed pin releases the lock; another process can lock it |
| `release_blocks()` | the map empties and another process can lock the released block |

Mutation check: removing the two `_release_block` calls makes the first two
tests fail (`FAILED (failures=2)`); restoring them returns `OK`.

```
python3 scripts/devnet/test_port_blocks.py           # 3 tests, OK
python3 scripts/devnet/test_run_devnet_diagnostics.py # unchanged suite, OK
```

## What this does not establish

This is harness hygiene. It changes no chain behaviour, no port range, no
mainnet parameter, and closes no readiness gate. Port allocation remains
best-effort across hosts, as documented in the earlier block-boundary fix.

## Manifest maintenance

This increment edits `scripts/devnet/run_devnet.py` and
`.github/workflows/devnet.yml`, both of which are hashed by
`docs/evidence/2026-12-14-devnet-install-retry-and-test-entrypoints/SHA256SUMS`.
Those two entries are re-pinned here, as the evidence checker requires, and no
other file in that directory changes.
