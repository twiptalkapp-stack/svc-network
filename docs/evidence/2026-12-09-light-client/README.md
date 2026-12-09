# Light-client header-chain verification evidence — 2026-12-09

Scope: private/disposable `svc-local-devnet-1`, 4 validators, loopback,
single host. No public testnet, mainnet or production deployment.

## Result

`result: PASS`, 11/11 checks, 11.1 s.

```
PASS checkpoint_create: height=5 sha256=e70cd00e...54d0f4
PASS non_adjacent: mode=non-adjacent headers=1
PASS full_chain: mode=full-chain headers=5
PASS max_headers_enforced: full-chain verification needs more than max_headers=3 headers
PASS target_not_above_checkpoint_rejected: target height 5 must be greater than checkpoint height 5
PASS adjacent: mode=adjacent headers=1
PASS wrong_pin_rejected
PASS tampered_block_rejected: checkpoint block_hash does not match the trusted header
PASS expired_trust_rejected
PASS mainnet_refused: refusing a mainnet chain_id "svc-mainnet-1"
PASS public_testnet_refused: chain_id "svc-testnet-1" is not a private/disposable svc-local-* chain
```

## What was exercised

- `svc-node checkpoint create` at heights 5 and 9 against a live chain.
- SHA-256 pinning of the checkpoint file.
- `light.VerifyNonAdjacent` from height 5 to 10.
- `light.VerifyAdjacent` for every header 6-10 (`--full-chain`, 5 headers).
- `--max-headers 3` rejection on the 5-header full chain.
- Rejection of a target height at or below the checkpoint.
- Adjacent verification from height 9 to 10.
- Rejection of a wrong pin, a tampered block hash, an expired 1ns trusting
  period, a mainnet chain ID and a public-testnet chain ID.

## Artifacts

| File | SHA-256 |
|---|---|
| `summary.json` | `7abf5c42a92c6bb830627d6e59599e59ff617f8540c4a7aea393ba52fc7b65ea` |
| `svc-node` binary | `623d743c9ba3b4dcb4b1f4892fe05a7b7c88b9d56f4a8ab66a3edb749d36f58e` |
| `cometbft` binary | `6bd90c453bc2639d08e1413cf2cf59afbd9a8d89917ef52d35fb409963043a44` |
| checkpoint file (run-local) | `e70cd00ea9004fbf0eefd28248b305ea9410321852d171d82906439ae654d0f4` |
| `govulncheck.txt` | `cd603802373c0ab24cb1e859ec21635183b92cc81aeb083b21f3061103e3822f` |

## Dependency note

The HTTP light provider pulls `github.com/gorilla/websocket` into the build
graph. `govulncheck` v1.10.0 flagged GO-2026-6278 at v1.5.3, reachable through
the CometBFT RPC client. It is bumped to
`v1.5.4-0.20240701034025-d67f41855da4`; the post-bump scan reports 0 called
vulnerabilities (`govulncheck.txt`).

The checkpoint file itself is disposable test data and is not committed.

## Limits

- Single host, loopback. It does not prove multi-host or WAN behaviour.
- CometBFT v0.38.27, default 1/3 trust level.
- The trusting period (24h) is an explicit test input, not an approved SVC
  parameter. Weak subjectivity remains founder decision D13.
- The run does not settle whether the light client should trust a checkpoint
  from a public source; the pin is supplied locally.
