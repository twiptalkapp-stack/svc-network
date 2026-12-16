# The chain keeps finalising while it is flooded, and one account cannot fill the mempool

| Field | Value |
|---|---|
| Gate | O1 (load half of ADV-003) |
| Class | `REPO` for the harness and the measurement; `REAL-WORLD` for closure |
| Run | `scripts/devnet/run_devnet.py --validators 4 --full-nodes 1 --network-mode loopback` |
| Result | 17/17 devnet criteria passed, including `C17_load_containment` |
| Toolchain | Go 1.27.5 (CI pins 1.26.12), cometbft v0.38.27 |

## What was measured

| Phase | Load | Result |
|---|---|---|
| Burst, one account | 1,100 signed transfers with sequential nonces, 16 keep-alive connections | 1 admitted, 1,099 refused with CheckTx code 3 (wrong nonce); 13 blocks committed |
| Sustained | 21,400 replays over 10 s | 12 blocks committed |
| Over-size transaction | one 100 KiB transaction | refused: `Tx too large. Max size is 65536, but got 102400` |
| Over-size bodies | 64 bodies of 1 MiB | 64/64 HTTP 400 |
| Recovery | mempool drain within 60 s | 0 of 1,000 remaining, chain still advancing |
| Memory | resident growth over the run | svc-node <= 2.6 MiB, cometbft <= 4.4 MiB |

## The finding that changes ADV-003

`CheckTx` admits only the exact next nonce (`tx.go`: `tx.Nonce != want` is
rejected). One account therefore occupies at most **one** mempool slot, however
fast it sends: 1,099 of 1,100 transfers were refused with code 3 while the chain
kept committing. Filling a 1,000-slot mempool needs 1,000 distinct funded
accounts whose next nonce is current, which is an identity and funding cost, not
a bandwidth cost.

That is why `mempool_cap_exercised` is false, and it is now a measured property
rather than an untested gap. C17 fails if one account ever holds more than two
slots, so a regression in the nonce rule is caught.

## Two harness defects found while measuring

1. `cometbft_child_pid` matched the `svc-node` parent, because its command line
   carries `--cometbft <path>`. Every "cometbft" memory reading was the parent's,
   and C9/C16 stopped the parent instead of the consensus engine. Fixed to search
   descendants only; C9, C16 and C17 pass.
2. `broadcast_tx_async` returns before `CheckTx` runs, so an async flood reports
   "accepted" for transactions that are then dropped. The superseded async run
   claimed 1,100 accepted while only 13 committed. The check now uses
   `broadcast_tx_sync`, whose CheckTx code is the only honest admission signal,
   and asserts that every admitted transfer commits.

The superseded raw measurement is kept unedited as
`devnet-load-async-superseded.json`, with a `superseded` block naming the reason
and the replacement. It is history, not a current result.

## What this does not show

Real network paths, an operator's firewall, or a mempool saturated by many
funded identities. Those belong to `O1` and are listed there.

## Reproduce

```
python3 scripts/devnet/run_devnet.py --validators 4 --full-nodes 1 \
  --network-mode loopback --json-out /tmp/devnet-load.json
```
