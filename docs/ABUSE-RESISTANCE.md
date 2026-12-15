# Abuse resistance and exposure boundaries

Status: private testnet only. No public RPC, P2P seed or validator endpoint is
published by this repository. Nothing here is a production DDoS guarantee.

## Implemented defaults

`svc-node init` writes these CometBFT settings:

| Boundary | Value | Why |
|---|---|---|
| RPC listen | `127.0.0.1` by default | RPC is an operator interface, not a public API |
| `rpc.unsafe` | `false` | No unsafe RPC methods |
| CORS | empty | No browser cross-origin access |
| `rpc.max_open_connections` | 64 | Bounds local RPC sockets |
| `rpc.max_subscriptions_per_client` | 5 | Bounds event subscriptions |
| `mempool.size` | 1000 | Bounds queued transactions |
| `mempool.max_txs_bytes` | 8 MiB | Bounds mempool memory |
| `mempool.max_tx_bytes` | 64 KiB | Bounds one transaction |
| `p2p.max_num_inbound_peers` | 16 | Bounds inbound peer sockets |
| `p2p.max_num_outbound_peers` | 8 | Bounds outbound dials |
| `p2p.send_rate` / `recv_rate` | 2 MiB/s | Bounds per-peer bandwidth |

The mempool rows are enforced, not only written. `svc-node start` refuses a
mainnet home whose `[mempool]` is missing `size`, `max_txs_bytes` or
`max_tx_bytes`, raises any of them above the values above, or sets
`max_tx_bytes` above `mempool.max_txs_bytes` or `ledger.MaxTxBytes`
(`home.CheckMainnetMempoolLimits`). An operator may lower a limit and may not
raise it. `svc-node doctor` reports the same verdict as a `mempool_limits`
check: an error on a mainnet home, a warning on a devnet home, which start does
not gate. This is the containment ADV-003 names; it does not replace the
real-infrastructure load test that finding still needs.

The ABCI app also rejects an encoded transaction larger than
`ledger.MaxTxBytes` (64 KiB) in both `CheckTx` and `FinalizeBlock`. The check is
deterministic and happens before JSON decoding, so a node cannot be made to
allocate an unbounded transaction body and all nodes agree on the rejection.

Transaction validation already enforces: supported type, chain ID, valid sender
and recipient addresses, memo length, zero-fee policy for devnet, staking
enabled for staking transactions, positive amount, signature, exact account
nonce, sufficient liquid balance or claimable vesting amount, and staking
specific rules.

## Devnet-only permissive settings

`home.Init` sets `p2p.allow_duplicate_ip = true`, `p2p.addr_book_strict = false`
and PEX enabled so several nodes can share `127.0.0.1`. These are devnet
conveniences and must not be carried into a production profile:

- production must set `allow_duplicate_ip = false`;
- production must use strict address books and explicit persistent peers;
- production must not enable PEX on a permissioned bootstrap set without an
  approved peer-discovery decision (D11).

No production config writer exists in this build. The mainnet manifest records
the intended peers, and startup remains fail-closed.

## Minimum monitoring and alerts

Use `scripts/ops/svc-monitor.py` and `scripts/ops/prometheus-svc-rules.yml`.
Minimum signals for any private testnet:

| Signal | Alert condition | Runbook |
|---|---|---|
| RPC reachable | one scrape fails twice | 5.1 process down |
| Peer count | `n_peers == 0` for 60s | 5.2 no peers |
| Height progress | cluster height unchanged for 30s | 5.3 no finality |
| Catching up | `catching_up` true for 5 minutes | 5.4 node behind |
| Height spread | spread over 100 blocks | 5.4 / 5.7 |
| Genesis/network | chain or genesis hash mismatch | 5.5 wrong chain |
| Validator identity | expected validator address missing | 5.6 wrong identity |
| Disk | free space below 1 GiB | disk pressure |
| Signer watermark | `reserved` true without `signature_present` | signer incident |

Thresholds are operator choices for a disposable network, not chain
parameters. A production candidate needs approved thresholds and a paging
policy.

## Not implemented

- Per-IP rate limiting or authentication on RPC. The mitigation is to keep RPC
  loopback and put an authenticated proxy in front of it if remote access is
  ever needed.
- Transaction fees, priority or spam pricing. The devnet fee is fixed at zero
  and a fee schedule is founder decision D6.
- P2P peer scoring, ban lists or eclipse-resistant discovery. CometBFT provides
  the transport; an approved peer-discovery and ban policy does not exist.
- DDoS scrubbing, anycast or public ingress. No public endpoint is exposed.
- Authenticated metrics. Prometheus is disabled by default; enabling it must be
  bound to a private interface.

## Incident classes

Severity and first actions are in `docs/INCIDENT-RUNBOOK.md`. The classes that
matter for abuse resistance are: no finality, partition, validator key
compromise, equivocation, crash loop, disk full and upgrade failure. A suspected
key compromise is SEV1: stop the signer, preserve the watermark and logs, and do
not restart until the founder decides.
