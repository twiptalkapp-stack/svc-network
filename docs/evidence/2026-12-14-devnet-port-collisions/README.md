# Devnet port collisions made two suites report defects that were not there

Evidence class: `REPO`. One Linux host, loopback devnets, ephemeral keys.
Nothing here is real-world evidence and nothing here closes a Mainnet gate.

## What happened

The full adversarial tier at `0d7ea03` reported four failed attack classes:

```text
A01 devnet consensus and liveness   failed
A03 validator-set size and liveness failed
A04 devnet partition and replay     failed
A15 devnet latency and packet loss  failed
{"failed": 4, "passed": 11, "launch_blockers": 7}
```

Every one of them failed on a port, not on behaviour:

```text
error: start ABCI server: listen tcp 127.0.0.1:27628: bind: address already in use
error: start ABCI server: listen tcp 127.0.0.1:27638: bind: address already in use
error: start ABCI server: listen tcp 127.0.0.1:27648: bind: address already in use
```

`scripts/devnet/run_devnet.py` used `BASE_PORT = 27600` for every run, with node
`i` on `base + i*10 + 6..8`. The adversarial classes run their devnets in
parallel, so they claimed the same ports and each one that lost the race died at
startup. The four `launch_blockers` in that run were a consequence: with a dead
devnet, the criteria that depend on it could not pass.

## Second collision, after the first fix

The first fix moved each run to the first free block of `27600 + 50k`. That put
one class on base `27650`, whose node 0 uses ports `27656-27658`, which are the
`svc-node init` defaults. A11 builds a fresh home with `init` and runs `doctor`,
so `doctor` attached to the devnet node on `27657` and reported:

```text
AssertionError: {'rpc_network': 'error'}
```

`doctor` was right to refuse: the endpoint answered with a different network ID
than the home. The check was wrong to depend on what else was running.

## The fix

`scripts/devnet/run_devnet.py`

- A block is usable only when every node port binds on the wildcard address.
- A per-block `flock` is held for the process lifetime. The bind probe alone
  races: two runs can probe the same free block in the same instant.
- No block may cover `27656-27658`, the `svc-node init` defaults.
- `--base-port` pins a block and fails closed when it is taken or out of range.
- The probe sets `SO_REUSEADDR`, so a port left in `TIME_WAIT` by a finished run
  does not look busy.
- `--validators` below 4 is rejected. C2, C8, C9 and C14 need a majority that
  survives one or two stopped validators, so a smaller run could only report
  them as failures.

`scripts/sim/adversarial.py`

- The A11 doctor check gives the home an ephemeral RPC port, so a listener that
  belongs to something else cannot be read as this home's node.

## Verification

```text
scripts/devnet/test_run_devnet_diagnostics.py   17 tests, OK
scripts/sim/test_matrix.py                      OK
scripts/sim/test_adversarial.py                 OK
scripts/sim/test_readiness_verdict.py           OK
```

Full suites at head `228467f`:

```text
matrix.py     --tier all --strict    13 passed, 1 skipped-platform (S14, needs Windows), 0 failed, rc=0
adversarial.py --tier all --strict   15 passed, 0 failed, 3 launch blockers, rc=0
readiness_verdict.py                 {"mainnet_ready": false, "repo_failures": 0, "launch_blockers": 3,
                                      "matrix": {"passed": 13, "skipped-platform": 1},
                                      "adversarial": {"passed": 15, "failed": 0}}
```

Before and after on the same host, same suite:

| Head | Adversarial result |
|---|---|
| `0d7ea03` | 11 passed, 4 failed on `bind: address already in use` |
| `b63c0f6` (port block selection) | 14 passed, 1 failed (A11 foreign node on the default port) |
| `228467f` (default ports excluded, A11 hermetic) | 15 passed, 0 failed |

The three remaining `launch_blockers` are `REAL-WORLD`: an independent audit,
real stake distribution across independent owners, and per-peer load testing.
No repository change can close them, and this evidence does not claim to.

## Files

- `transcripts/A01-bind-failure-at-0d7ea03.log`: the collision as it appeared.
- `transcripts/A11-foreign-node-at-b63c0f6.log`: `doctor` refusing a foreign network.

## Non-claims

- Not evidence about a public network, real validators, real stake or real keys.
- Not a security review. It removes two ways the harness could lie.
- No policy, tokenomics, genesis, key or network identity change.
