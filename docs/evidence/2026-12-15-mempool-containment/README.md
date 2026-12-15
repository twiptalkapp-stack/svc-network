# The mempool containment limits are checked at mainnet start

Date: 2026-12-15. Evidence class: `REPO`. Base:
`7264457780c79bf1474278b1ee3fd077df3648c2`.

## What was wrong

`scripts/sim/adversarial.py` records ADV-003: the application does no per-peer
request accounting, so containment is "CometBFT mempool limits and the block size
cap". The block size cap is genesis-bound and validated in
`internal/mainnet/consensus.go` (1-32 MiB, `TestConsensusParams`). The mempool
limits were written by `home.Init` and never read again. A mainnet operator whose
`config.toml` lost those keys, or whose limits were raised, ran with the CometBFT
defaults (`size = 5000`, `max_txs_bytes = 1 GiB`) and nothing failed closed.

## What changed

- `home.CheckMainnetMempoolLimits` parses `[mempool]` and requires `size`,
  `max_txs_bytes` and `max_tx_bytes`, bounded by the values `init` writes
  (`1000`, `8 MiB`) and by `ledger.MaxTxBytes` (64 KiB), with
  `max_tx_bytes <= max_txs_bytes`.
- `svc-node start` calls it next to `CheckMainnetConsensusConfig` for the mainnet
  profile, so the refusal happens before the node starts.
- The ADV-003 detail now names the check, so the finding and the code agree.
- `svc-node doctor` reports the same verdict as `mempool_limits`: an error on a
  mainnet home, a warning on a devnet home, which start does not gate.

Lowering a limit stays allowed. No consensus, economic, governance or identity
parameter changed.

## Parser edge cases

The check reads `config.toml` itself, so the tests pin the forms a valid TOML
file may take and the forms that are ambiguous:

| Input | Result |
|---|---|
| inline comment (`size = 1000 # ceiling`) | accepted |
| digit separators (`8_388_608`) | accepted |
| no spaces around `=`, padded keys, CRLF | accepted |
| `[ mempool ] # containment` | accepted |
| duplicate key inside `[mempool]` | refused: `appears more than once` |
| `[mempool]` defined twice | refused: `defines [mempool] more than once` |
| quoted value (`size = "1000"`) | refused: `is a quoted string, not an integer` |
| `[[mempool]]`, hex or fractional values | refused; the keys count as missing |

A repeated table or key is refused rather than resolved, because CometBFT's
decoder and this check must agree on which value is in force.

## Tests

`internal/home`: five new cases (init values accepted, lowered values accepted,
raised values refused for each key, missing or commented-out keys refused, other
sections ignored). `cmd/svc-node`: `TestStartRefusesARaisedMainnetMempoolLimit`
raises `max_txs_bytes` to 1 GiB in a real mainnet home, requires
`start --check-only` to refuse it, restores the file and requires the same
command to pass.

`checks.txt` holds the commands and their output.

## What this does not close

ADV-003 stays `untested`. It still needs a load test against real infrastructure
and an operator decision that mempool and block caps are the intended control.
Those are `REAL-WORLD`; this change only removes the repository-side gap where the
containment could be weakened silently.
