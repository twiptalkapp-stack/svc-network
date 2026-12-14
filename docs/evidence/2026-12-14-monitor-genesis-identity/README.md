# Monitor genesis identity

Date: 2026-12-14. Branch: `feat/monitor-genesis-identity-2026-12-14`.
Evidence class: `REPO`.

## Gap

`scripts/ops/svc-monitor.py` checked reachability, network identity, peers,
height, progress and height spread. It did not look at the genesis document at
all. Two nodes started from different genesis files therefore agreed on
`/status` network name while disagreeing on state, and the monitor stayed quiet
until consensus stalled. The multi-host harness binds genesis per host at
preflight time, but the long-running alerting path had no equivalent check.

## Change

| Check | Before | After |
|---|---|---|
| Genesis document read from `/genesis` | not read | read each poll |
| Nodes compared against each other | not compared | `critical` when reachable nodes serve different documents |
| Pinned expectation | none | `--genesis-file` pins the canonical digest; a mismatch is `critical` |
| Genesis `chain_id` vs `/status` network | not compared | `critical` when they disagree |
| Genesis unreadable or uncanonicalisable | not noticed | `warning`, so "unverified" is visible |
| Metrics | none | `svc_node_genesis_present`, `svc_cluster_genesis_consistent` |

The digest is canonical (parsed JSON, sorted keys, no whitespace), not the file
SHA-256: the node serves the document it parsed, so key order and whitespace can
differ from the file on disk. A document containing a float is rejected rather
than hashed, because float text form is not stable.

Two Prometheus rules were added: `SvcClusterGenesisMismatch` and
`SvcNodeGenesisMissing`.

## Tests

`scripts/ops/test_svc_monitor.py` grew from 8 to 19 cases against a real local
JSON-RPC server that now answers `genesis`:

| Test | Asserts |
|---|---|
| `test_genesis_is_sampled_and_consistent` | digest is 64 hex, single node is consistent |
| `test_cross_node_genesis_mismatch_is_critical` | two servers, different documents, `critical` |
| `test_pinned_genesis_mismatch_is_critical` | pinned digest mismatch alerts |
| `test_pinned_genesis_match_is_quiet` | pinned digest match is silent |
| `test_genesis_chain_id_mismatch_is_critical` | genesis vs status chain id |
| `test_genesis_unavailable_is_a_warning` | unreadable genesis is visible |
| `test_float_genesis_has_no_canonical_form` | float rejected |
| `test_canonical_digest_ignores_key_order` | canonicalisation is order-independent |
| `test_genesis_metrics` | metrics emitted |
| `test_cli_pinned_genesis` | end-to-end CLI exit 0 / exit 1 |

Reverting the monitor change fails 11 of 19 (`checks.txt`, section 2).

## Integration

The live paths are exercised by existing CI jobs that run real nodes:
`smoke-monitor-live.sh` asserts the monitor exits 0 and reports `status: ok` on
a live node, and `test-incident-drill.sh` runs four nodes and requires a healthy
exit before the failure drill. Both would fail on a `genesis` warning, so a
wrong RPC shape cannot pass unnoticed.

## Non-claims

- `REPO` evidence only. No public network, no operator infrastructure, no gate
  closed. Monitoring exists; the drills O1 requires are still real-world work.
