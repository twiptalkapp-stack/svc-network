# SVC operations scripts

Dependency-free operational tooling for a disposable private SVC testnet. No
service, paid infrastructure or public network is required.

## `svc-monitor.py`

Polls one or more CometBFT RPC endpoints and evaluates operational rules:
reachability, expected network, `catching_up`, peer count, minimum height,
height progress between polls and cross-node height spread.

```bash
# One-shot health check of a four-node private testnet
python3 scripts/ops/svc-monitor.py \
  --node n1=http://127.0.0.1:26657 \
  --node n2=http://127.0.0.1:26757 \
  --node n3=http://127.0.0.1:26857 \
  --node n4=http://127.0.0.1:26957 \
  --chain-id svc-local-ops-1 \
  --min-peers 1 --min-height 5 --height-tolerance 50 \
  --cycles 1 --evidence /tmp/svc-monitor.json
```

Watch mode and Prometheus textfile metrics:

```bash
python3 scripts/ops/svc-monitor.py \
  --node n1=http://127.0.0.1:26657 \
  --cycles 0 --interval 5 \
  --metrics-file /var/lib/node_exporter/textfile/svc.prom
```

Genesis identity is checked from `/genesis`. The monitor hashes the parsed
document canonically (sorted keys, no whitespace) and:

- alerts `critical` when two reachable nodes serve different genesis documents;
- alerts `critical` when `--genesis-file` names a genesis the node does not
  serve;
- alerts `critical` when a node's genesis `chain_id` differs from the network it
  reports in `/status`;
- alerts `warning` when the genesis document cannot be read or canonicalised,
  unless `--genesis-file` pins a digest: then an unreadable document is
  `critical`, because the check the operator asked for did not run.

```bash
# Pin the genesis the operator believes in
python3 scripts/ops/svc-monitor.py   --node n1=http://127.0.0.1:26657 --chain-id svc-local-ops-1   --genesis-file work/devnet/genesis.json --cycles 1
```

The canonical digest is deliberately not the file SHA-256: the node serves the
document it parsed, so key order and whitespace may differ from the file. A
genesis document containing a float has no stable canonical form and is
rejected rather than hashed.

Exit codes: `0` healthy, `1` at least one alert, `2` usage error. Alerts are
JSON with `node`, `rule`, `severity` and `message`. `--alert-command` receives
the alert snapshot JSON on stdin; use it to page through an operator-chosen
channel. Nothing is sent anywhere by default.

RPC is bound to loopback on each validator, so run the monitor on the same host
or reach it through an SSH tunnel. Do not expose RPC publicly.

## Tests

```bash
python3 scripts/ops/test_svc_monitor.py
```

The tests run the rule engine and CLI against a real local HTTP JSON-RPC
server that speaks the CometBFT response shape.

## Drills

```bash
# Key custody: encrypt, start guard, decrypt hash equality, restart
SVC_CUSTODY_KEEP=1 bash scripts/ops/test-key-custody-drill.sh

# Four-validator incident: stop one, majority finality, alert, rejoin, checkpoint
SVC_INCIDENT_KEEP=1 bash scripts/ops/test-incident-drill.sh
```

Both write a JSON summary and keep their temporary work directory when the
`*_KEEP=1` variable is set. They are single-host local drills, not multi-host
or public-network evidence.

## Runbook

See `docs/INCIDENT-RUNBOOK.md`.
