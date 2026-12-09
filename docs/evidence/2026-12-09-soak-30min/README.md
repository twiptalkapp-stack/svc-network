# 30-minute local soak evidence

Date: 2026-12-09. Scope: local single-host loopback, four validators and one
full node.

Command:

```bash
python3 scripts/soak/run_soak.py --minutes 30 --sample-interval 10 \
  --restart-every 180 --partition-every 300 \
  --workdir /tmp/svc-soak-30 --json-out /tmp/soak-30.json
```

Result: `PASS`, 174 samples, maximum height 2142, 9 restarts and 5 partitions.
All nodes converged to one app hash. This is not a multi-hour, multi-host or
production soak.
