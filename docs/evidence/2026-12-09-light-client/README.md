# Light-client header-chain verification evidence — 2026-12-09

Scope: private/disposable `svc-local-devnet-1`, 4 validators, loopback,
single host. No public testnet, mainnet or production deployment.

## Result

`result: PASS`, 9/9 checks, 11.2 s.

```
PASS checkpoint_create: height=5 sha256=d68f37d9...52bfa0e
PASS non_adjacent: mode=non-adjacent headers=1
PASS full_chain: mode=full-chain headers=5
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
- Adjacent verification from height 9 to 10.
- Rejection of a wrong pin, a tampered block hash, an expired 1ns trusting
  period, a mainnet chain ID and a public-testnet chain ID.

## Artifacts

| File | SHA-256 |
|---|---|
| `summary.json` | `89f7c5bc93d18436b6fd7652bbe3dbcf36345c88cf0d48590b1c2aab61c0027d` |
| `svc-node` binary | `fbe8e4bbb1aebf1beffbce1cfc399b51f7cff09801e334059576982ad5356c78` |
| `cometbft` binary | `8a7b1c2d236cadb17f909c6650dc2a6c87834e828d457a3c59a1a615ca78015a` |
| checkpoint file (run-local) | `d68f37d9fa3305087aea30035989f12ad9ffd5c7fb032c8c576a32d4a52bfa0e` |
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
