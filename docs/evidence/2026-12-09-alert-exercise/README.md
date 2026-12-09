# Multi-node alert exercise evidence

Date: 2026-12-09. Scope: local single-host loopback, four validators and one
full node. Not multi-host.

Command:

```bash
python3 scripts/ops/exercise_multinode_alerts.py \
  --workdir /tmp/svc-alert-run --json-out /tmp/alert-evidence.json --keep
```

Result: `passed: true`, all six criteria A1-A6 pass. A2/A3 show a critical
reachability alert and alert-command delivery after a validator stops. A4/A5
show restart, catch-up and alert clear. A6 shows a height-spread alert during
an ABCI application stall and rejoin after resume. Evidence records
`scope: local-single-host` and `multi_host: false`.
