# tx chain confirmation

Date: 2026-12-14. Branch: `feat/tx-chain-confirmation-2026-12-14`.
Evidence class: `REPO`.

## Gap

`svc-node tx` signed whatever `--chain-id` it was given and only learned that
the endpoint belonged to a different network from the node's rejection
(`CodeChainID`, code 6) after the signature was produced. The default
`--chain-id svc-local-devnet-1` also made it easy to point `--rpc` at another
network and never notice.

## Change

| Path | Before | After |
|---|---|---|
| `tx <kind>` against an endpoint | signed first, learned about a chain mismatch from the node | reads `node_info.network` and refuses before signing when it differs from `--chain-id` |
| `--dry-run --nonce N` (offline) | no endpoint contact | unchanged: no confirmation is possible, so none is claimed |
| `--dry-run` output | `tx`, `tx_hex`, `address`, `nonce` | adds `chain_id` |
| broadcast output | `hash`, `height`, `check_code`, `code`, `log`, `sender`, `nonce` | adds `chain_id` |

The node-side `CodeChainID` check is unchanged, so this is defence in depth: the
client refuses earlier, the node still refuses independently.

## Tests

`node/cmd/svc-node/tx_cmd_test.go` (new) runs the real command against a
`httptest` JSON-RPC server:

| Test | Asserts |
|---|---|
| `TestTxRefusesChainIDMismatch` | mismatch is refused and nothing is broadcast |
| `TestTxConfirmsChainIDBeforeBroadcast` | matching chain id broadcasts exactly once |
| `TestTxOfflineDryRunNeedsNoEndpoint` | `--dry-run --nonce` works with an unreachable RPC URL |
| `TestTxReportsChainIDInOutput` | dry-run output carries `chain_id` |

Reverting the `tx_cmd.go` change fails `TestTxRefusesChainIDMismatch`
(`checks.txt`, section 2).

## Harness impact

The devnet harness's `C6_invalid_transaction_rejection` case used to prove the
node rejects a foreign chain id by submitting through the client. The client
now refuses earlier, so that case signs offline (`--dry-run --nonce`) with
`svc-local-other-1` and broadcasts the bytes directly, still expecting
`check_tx` code 6. The online path is asserted separately to refuse with
`does not match endpoint chain`. The first CI run of this branch failed exactly
there, which is how the gap was found; the harness change is in the same PR.

## Compatibility

Every in-repo caller already passes a chain id that matches the node it talks
to (`scripts/devnet/run_devnet.py` uses `svc-local-devnet-1` throughout), so no
script changes were needed. The full Go suite passes.

## Non-claims

- `REPO` evidence only. No network was started, no funds moved, no policy
  changed. This does not close any real-world gate.
