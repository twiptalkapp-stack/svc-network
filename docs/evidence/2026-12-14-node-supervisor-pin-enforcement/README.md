# Node enforcement of supervisor identity pins

Date: 2026-12-14. Branch: `fix/node-supervisor-pin-enforcement-2026-12-14`.
Evidence class: `REPO`.

## Gap

The Windows control plane starts the node with an identity it already validated:

```rust
// src/ops.rs
command
    .env("SVC_NETWORK", layout.network.as_str())
    .env("SVC_CHAIN_ID", &cfg.chain.chain_id)
    .env("SVC_GENESIS_SHA256", &cfg.chain.genesis_sha256)
    .env("SVC_HOME", &cfg.node.home_dir);
```

`svc-node` never read `SVC_CHAIN_ID` or `SVC_GENESIS_SHA256` (no reference
anywhere in the Go module). The supervisor therefore looked like it pinned the
identity across the gap between `validate` and `start`, but the node started
with whatever the home and genesis files contained. Swapping either file after
`validate` was not detected by the pin.

The node does compare the genesis with its home metadata, so a swap had to be
consistent (both files from the same other network) to start at all. That is
still a cross-network start the supervisor believed it had excluded.

## Change

`loadStartInputs` — the single gate used by `start` and `abci` — now calls
`enforceSupervisorPins` after all existing checks:

| Variable | Rule |
|---|---|
| `SVC_CHAIN_ID` | when non-empty, must equal the node home chain ID |
| `SVC_GENESIS_SHA256` | when non-empty, must equal the SHA-256 of the installed genesis file (case-insensitive) |

An unset or empty variable keeps the previous behaviour, so scripts, devnet
harnesses and the launcher are unaffected. The failure message names the
variable so an operator can see which identity disagreed.

## Reproduction before the fix

With the call removed, both new tests fail on the unfixed code:

```
--- FAIL: TestLoadStartInputsEnforcesSupervisorChainPin
    start_cmd_test.go:244: wrong SVC_CHAIN_ID was accepted: <nil>
--- FAIL: TestLoadStartInputsEnforcesSupervisorGenesisPin
    start_cmd_test.go:256: wrong SVC_GENESIS_SHA256 was accepted: <nil>
```

## Tests

| Test | Property |
|---|---|
| `TestLoadStartInputsEnforcesSupervisorChainPin` | a foreign chain pin refuses the start |
| `TestLoadStartInputsEnforcesSupervisorGenesisPin` | a wrong genesis digest refuses the start |
| `TestLoadStartInputsAcceptsMatchingSupervisorPins` | matching pins (upper-case digest) still start |

Full Go suite, Rust suite, repo safety, evidence checksums and the blocker
register check all pass; see `checks.txt`.

## Non-claims

- No gate is closed. O1 and F6 remain BLOCKED.
- The pins are exact-equality checks on values the operator already configured.
  No identity, policy or parameter is chosen here.
- `SVC_NETWORK` is deliberately not enforced: comparing a profile name with a
  network ID would impose a naming rule that is not approved.
- No keys, genesis, signatures, deployment or activation.
