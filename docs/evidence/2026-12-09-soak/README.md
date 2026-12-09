# Sustained local soak evidence — 2026-12-09

Scope: local single-host, loopback only. Not multi-host, not public, not a
production-readiness claim.

## Run

```
python3 scripts/soak/run_soak.py --minutes 10 --sample-interval 5 \
  --restart-every 60 --partition-every 120 \
  --bin-dir /tmp/svc-multihost-bin \
  --workdir /tmp/soak10 --json-out /tmp/soak10/summary.json --keep
```

- Topology: 4 validators + 1 full node, CometBFT v0.38.27, `svc-local-devnet-1`.
- Duration: 602.8 s.
- Samples: 110.
- Restarts: 9 (round-robin validators), all rejoined and caught up.
- Partitions: 4 (`SIGSTOP` of one validator), majority kept producing, isolated
  node did not advance, all rejoined with the same app hash.
- Minimum peers observed: 4.
- Max height: 683; final heights: all 5 nodes at 689.
- Final app hash (all nodes):
  `4C63B0DEDD3ED70845777C11DC3A0BFB279F547DF443960CC9AA3BB353547E6A`.
- Criteria: S1-S6 pass. Failures: none.

## Artifacts

| File | SHA-256 |
|---|---|
| `soak-summary.json` | `c033ab59b2130b8edb5d663014c09e44889c8114830925e44cb05ccae773193a` |
| `soak-samples.jsonl` | `15d52b052d76a1f001e7430b1e344d5bee811822ccf79e526a7daae42262a0e2` |

`soak-summary.json` records `status: pass`, `scope: local-single-host` and
`multi_host: false`. `soak-samples.jsonl` is the raw per-sample stream.

## Limits

- One host; shared CPU and disk.
- Partition is a process freeze, not a network-level drop.
- No firewall/NAT, clock skew or disk-pressure injection.
- No economic, token or mainnet behavior is exercised.
- Physical multi-host rehearsal remains outstanding and founder-assisted.
