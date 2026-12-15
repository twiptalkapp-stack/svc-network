# Devnet harness fails closed when a node is gone

Date: 2026-12-14. Branch `fix/devnet-harness-fail-closed-2026-12-14`.
Evidence class: `REPO`.

## Why

An intermittent C9 failure reported
`'NoneType' object has no attribute 'pid'`. That message names neither the node
nor the reason: `Node.isolate`, `Node.restore`, `comet_pid` and the C1
process-identity check all read `self.proc.pid` directly, so a node that was
never started, was already stopped, or had died produced an `AttributeError`
from inside the harness instead of a check failure that says which node failed.

The same shape of failure hid in `committed_height`: a missing or truncated
`data/svc-app-state.json` raised `FileNotFoundError` or `JSONDecodeError`, so the
scenario looked like a harness crash rather than "this node has no committed
state".

## Change

- `Node.running_pid()` is the single way to read a pid. It raises `CheckFailed`
  with the node name, and either "node is not running (never started or already
  stopped)" or "node exited with status N; see <log path>".
- `isolate`, `restore`, `comet_pid` and the C1 process-identity check use it.
- `committed_height()` reports a missing file, invalid JSON and a missing or
  non-integer height as `CheckFailed` naming the node and the path.

No timeout was raised and no check was relaxed. A node that is gone still fails
the scenario; it now fails with a diagnosis.

## Verification

| Check | Result |
|---|---|
| `python3 scripts/devnet/test_run_devnet_diagnostics.py` | 10 tests, OK (3 existing, 7 new) |
| `python3 scripts/devnet/run_devnet.py --workdir /tmp/devnet-harness-check` | rc=0, 16 of 16 criteria passed (C1-C16) |

The end-to-end run matters: the change touches the pid path used by C1, C8, C9
and C13, so a green C1-C16 run is the proof it did not alter behaviour.

## Boundaries

`REPO`. Local devnet on loopback with ephemeral identities. Not operator
evidence, not multi-host, not a gate closure.
