# Operational monitor evidence

Date: 2026-12-09
Monitor: `scripts/ops/svc-monitor.py`
Live smoke driver: `scripts/ops/smoke-monitor-live.sh`

## What this is

Two layers of evidence for the operational monitor:

1. **Rule/CLI tests** (`scripts/ops/test_svc_monitor.py`): 8 tests run the rule
   engine and CLI against a real local HTTP JSON-RPC server that speaks the
   CometBFT response shape. Covers reachability, network mismatch,
   `catching_up`, peer rules, stalled height, spread and Prometheus metrics.
2. **Live single-node smoke**: one real `svc-node` + CometBFT produced blocks;
   the monitor polled the real RPC twice and returned exit 0.

## Live result

- `monitor-evidence.json` `final_status: ok`, 2 cycles, node height 5,
  reachable true, peers 0 (single validator with `--min-peers 0`).
- `svc.prom` Prometheus textfile sample from the same run.

This is a disposable local test. It is not a multi-host or public-network run.

## Artifacts

| Artifact | SHA-256 |
|---|---|
| `monitor-evidence.json` | `116ca7355c66eeb0bef39723fe9162de4f52e7a60142f8039aa221ed33e6f73b` |
| `svc.prom` | `3de25a5a32a3d4fc9b344356dfabc7cd61a3d36c719b7d8f6c5d007d79755a90` |
| `svc-monitor.py` | `51b946d30ac258cff07e6f71067719d95280a67c511c728c07b381faceef9924` |
| `test_svc_monitor.py` | `503fea569b34c9eafd9794875a79eba2e6cf9eb6bce048e7928b3efc5c54e6f0` |
| `smoke-monitor-live.sh` | `bac847dd7bb25d7406bfe44be408b3dc70d5748ba3273b48b3c61961878e89e2` |

## Reproduce

```bash
python3 scripts/ops/test_svc_monitor.py
SVC_OPS_BIN=/path/to/bin scripts/ops/smoke-monitor-live.sh
```

## Limitations

- One node; multi-node spread rules are covered by unit tests, not a live
  four-node monitor run yet.
- Alert delivery is operator-supplied (`--alert-command`); no paging provider
  is configured.
- No public network or economic parameter is involved.
