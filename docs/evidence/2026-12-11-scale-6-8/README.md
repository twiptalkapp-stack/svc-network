# Devnet scale and soak evidence (6 and 8 validators)

Date: 2026-12-11
Commit: `d88949a` (`feature/windows-validator-gui-preview`, draft PR #43)
Host: single Linux container, loopback networking (`--network-mode loopback`)
CometBFT: v0.38.27
Go: 1.26

These runs prove the harness and the node protocol are not limited to four
validators. They do **not** prove multi-host operation, network isolation by
namespaces, or a public network. The CI workflow now repeats the 6- and
8-validator runs and a 6-validator soak on GitHub-hosted runners.

## Commands

```bash
python3 scripts/devnet/run_devnet.py \
  --validators 6 --full-nodes 1 --network-mode loopback \
  --workdir /tmp/svc-devnet6b --json-out devnet-6.json --keep

python3 scripts/devnet/run_devnet.py \
  --validators 8 --full-nodes 1 --network-mode loopback \
  --workdir /tmp/svc-devnet8 --json-out devnet-8.json --keep

python3 scripts/soak/run_soak.py \
  --validators 6 --full-nodes 1 --minutes 2 --sample-interval 3 \
  --restart-every 45 --partition-every 60 \
  --bin-dir /tmp/svc-devnet8/build \
  --workdir /tmp/svc-soak6 --json-out soak-6.json --keep
```

## Results

| Run | Duration | Result |
|---|---|---|
| `devnet-6.json` | 42.4s | 15/15 criteria passed |
| `devnet-8.json` | 44.5s | 15/15 criteria passed |
| `soak-6.json` | 127.2s | 6/6 criteria passed, 2 restarts, 2 partitions, 37 samples |

C13 stops `n - floor(2n/3)` validators so the survivors hold at most two
thirds of voting power. For 6 validators that is 2 stopped; for 8 it is 3.
Finality halted, then resumed after the stopped validators restarted and
caught up, with identical app hashes on every node.

The soak run reached height 136, restarted `v0` and `v1`, partitioned and
rejoined both, and ended with all seven nodes at height 143 and one app hash.

## What remains

- Multi-host (six independent machines/operators) is a physical-world step;
  `docs/SIX-VALIDATOR-LAN-RUNBOOK.md` and the SSH harness cover the procedure.
- Namespace isolation was not exercised in this container; CI can run it when
  the runner permits `ip netns`.
- These are disposable local chains, not testnet or mainnet.
