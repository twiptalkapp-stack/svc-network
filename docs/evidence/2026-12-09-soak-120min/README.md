# 120-minute local soak evidence

Date: 2026-12-09. Scope: local single-host loopback, four validators and one
full node. This is not a multi-host or production soak.

Command:

```bash
python3 scripts/soak/run_soak.py --minutes 120 --sample-interval 10 \
  --restart-every 300 --partition-every 600 \
  --bin-dir /tmp/svcbin --workdir /tmp/svc-soak-120min \
  --json-out /tmp/soak-120min.json
```

Result: `PASS`, 703 samples over 7205 s (120.1 min), maximum height 8660,
23 restarts (24 nominal) and 11 partitions (12 nominal). All five nodes reached
final height 8672 with one app hash,
`E1C9CFF9E8DACC996BC3A760F5E8EC4DDB267F3D0F826916AA7DA956985D5B9A`.
The summary records `scope: local-single-host`, `multi_host: false` and no
failures. Every restart and partition cycle reported `ok`.

This doubles the prior 60-minute soak. It does not replace a multi-hour
multi-host soak or an independent audit.
