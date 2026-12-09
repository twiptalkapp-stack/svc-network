# 60-minute local soak evidence

Date: 2026-12-09. Scope: local single-host loopback, four validators and one
full node. This is not a multi-host or production soak.

Command:

```bash
python3 scripts/soak/run_soak.py --minutes 60 --sample-interval 10 \
  --restart-every 300 --partition-every 600 \
  --json-out /tmp/soak60/summary.json --bin-dir /tmp/svcbin-b5503ca
```

Result: `PASS`, 352 samples, maximum height 4338, 11 restarts (12 nominal) and
5 partitions (6 nominal). All five nodes reached final height 4351 with one
app hash, `66C2D26C72282C1F9640AF240BBF02E55718A9AA97A19F7882AB3D0CA4DA14A7`.
The summary records `scope: local-single-host`, `multi_host: false` and no
failures.

The run doubles the duration of the two 30-minute soaks. It does not replace a
multi-hour (2h+) run, a multi-host soak or an independent audit.
