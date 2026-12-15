# The chain keeps finalising while it is flooded

| Field | Value |
|---|---|
| Gate | O1 (load half of ADV-003) |
| Class | `REPO` for the harness and the measurement; `REAL-WORLD` for closure |
| Run | `scripts/devnet/run_devnet.py --validators 4 --full-nodes 1 --network-mode loopback` |
| Result | 17/17 devnet criteria passed, including the new `C17_load_containment` |

## What was measured

| Phase | Load | Result |
|---|---|---|
| Burst | 1,100 signed transfers from one funded key, broadcast as fast as eight workers could | 1,100 accepted, 0 refused, 14 blocks committed |
| Sustained | 1,800 replays over 10 s | 12 blocks committed |
| Over-size transaction | one 100 KiB transaction | refused: `Tx too large. Max size is 65536, but got 102400` |
| Over-size bodies | 64 bodies of 1 MiB | 64/64 HTTP 400 |
| Recovery | mempool drain within 60 s | 0 of 1,000 remaining, chain still advancing |
| Memory | resident growth over the run | svc-node <= 2.4 MiB, cometbft <= 39 MiB |

## Two defects found in the harness while doing this

1. `cometbft_child_pid` matched the `svc-node` parent, because its command line
   carries `--cometbft <path>`. Every memory reading for "cometbft" was really
   the svc-node reading, and C9/C16 were stopping the parent instead of the
   consensus engine. Fixed by searching descendants only; C9 and C16 still pass.
2. The first version of C17 asserted ">= 3 blocks during the flood" against a
   burst that lasted under two seconds, and failed for that reason alone. The
   check now separates a burst phase from a sustained phase and asserts liveness
   on the sustained phase.

## What this does not show

`mempool_cap_exercised: false`. On this devnet, block production drains the
mempool faster than 1,100 transactions can fill 1,000 slots, so the run does not
prove behaviour at a saturated mempool. It also says nothing about real
infrastructure, real network paths or an operator's firewall. Both belong to
`O1` and are listed there.

## Reproduce

```
export PATH=/path/to/go/bin:$PATH
python3 scripts/devnet/run_devnet.py --validators 4 --full-nodes 1 \
  --network-mode loopback --json-out /tmp/devnet-load.json
```

Local Go was 1.27.5; CI pins 1.26.12. The result file records the toolchain.
