# Second 30-minute local soak evidence

Date: 2026-12-09. Scope: local single-host loopback, four validators and one
full node. This is not a multi-host or production soak.

Command:

```bash
python3 scripts/soak/run_soak.py --minutes 30 --sample-interval 10 \
  --restart-every 300 --partition-every 600 \
  --json-out /tmp/soak30/summary.json --bin-dir /tmp/svcbin-eaeeb89 --keep
```

Result: `PASS`, 177 samples, maximum height 2177, 5 restarts and 2 partitions.
All five nodes converged to one app hash. This independently repeats the
30-minute run recorded in `docs/evidence/2026-12-09-soak-30min/`; it does not
replace the still-outstanding multi-hour and multi-host soaks.
