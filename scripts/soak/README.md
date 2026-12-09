# Local soak harness

`run_soak.py` runs a real 4-validator + full-node CometBFT devnet on one host
and repeats restart, partition and rejoin cycles while sampling health. It
writes a JSONL sample stream and a summary JSON with pass/fail criteria.

Local single-host only. It is not multi-host and not a public network.

```bash
# Short engineering run (~3 minutes)
python3 scripts/soak/run_soak.py --minutes 3 \
  --restart-every 45 --partition-every 70 \
  --json-out /tmp/soak/summary.json --keep

# Sustained run (~60 minutes)
python3 scripts/soak/run_soak.py --minutes 60 \
  --sample-interval 10 --restart-every 300 --partition-every 600 \
  --json-out /tmp/soak60/summary.json
```

Use `--bin-dir DIR` to reuse prebuilt `svc-node` and `cometbft`. Without it the
harness builds both.

## Criteria

| ID | Meaning |
|---|---|
| S1 | Cluster reached height >= 5 |
| S2 | Height advanced across the run; no stall longer than `--stall-seconds` |
| S3 | Sampling cadence maintained (at least half the nominal rate) |
| S4 | Every attempted restart rejoined and caught up |
| S5 | Every partition kept a majority producing, froze the isolated node, and rejoined with the same app hash |
| S6 | All nodes end at the same app hash; heights converge |

Exit code `0` means every criterion passed and there were no recorded failures.

## Evidence

- `<json-out>`: summary (`status`, `criteria`, `restarts`, `partitions`, heights, app hashes).
- `<json-out without .json`: `.jsonl`: one JSON object per sample.

The summary records `scope: local-single-host` and `multi_host: false`.

## Limits

- One host, loopback. It does not prove firewall/NAT, real network partitions,
  clock skew or independent operators.
- Partition is a `SIGSTOP` of the CometBFT child, not a network-level drop.
- A multi-hour run is possible but is not evidence of production readiness.
