# `svc-node start --check-only`

Date: 2026-12-14. Branch: `fix/start-check-only-2026-12-14`.
Evidence class: `REPO`.

## Gap

`svc-node start` performs the whole mainnet gate — profile, `--ack-mainnet`,
pinned manifest digest, manifest/genesis identity, genesis sidecar, supervisor
pins, remote signer — but the only way to run it was to start a node. An
operator rehearsing a mainnet home therefore discovered a problem at start
time, with a CometBFT process already spawned, and `svc-node doctor` cannot
help because it is deliberately devnet-only (it errors on a non-`svc-local-`
chain ID and a non-devnet profile).

## Change

`start` and `abci` accept `--check-only`. It runs immediately after
`loadStartInputs`, so every existing refusal fires first, and then prints the
resolved identity as JSON and exits without:

- opening or creating the app state file;
- binding the ABCI port;
- locating or executing the CometBFT binary.

Because the branch sits after the shared gate and before any side effect, the
rehearsal cannot pass where a real start would fail.

```json
{"ok":true,"check_only":true,"home":"...","profile":"mainnet",
 "chain_id":"svc-mainnet-1","network_id":"...","genesis_sha256":"...",
 "rpc_port":26657,"p2p_port":26656,"abci_port":26658,"remote_signer":"..."}
```

## Tests

| Test | Property |
|---|---|
| `TestStartCheckOnlyPassesWithoutStarting` | succeeds with no CometBFT binary and creates no app state |
| `TestStartCheckOnlyKeepsTheMainnetGates` | still refuses without the ack, without the digest, and with a wrong digest |
| `TestABCICheckOnlyPassesWithoutStarting` | same for `abci` |

Negative case: replacing the branch with `if false && *checkOnly` makes the
positive test fail with `exec: "cometbft": executable file not found in $PATH`,
which is exactly the old behaviour.

## Non-claims

- No gate closed. The check proves a home would pass the start gate; it does
  not prove a network, a genesis or a launch.
- O1 and F6 remain BLOCKED. No production manifest, genesis, key or endpoint
  is created.
