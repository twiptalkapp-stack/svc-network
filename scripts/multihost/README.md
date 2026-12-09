# SVC SSH multi-host orchestration harness

`svc_multihost.py` drives a disposable private SVC testnet across machines you
can already reach over SSH. It performs safe preflight, per-host node-home
init, public-identity exchange, one coordinator-built genesis, hash-verified
distribution, peer configuration, start, health checks and an optional
stop/restart/rejoin check. It writes machine-readable evidence.

This is private/disposable testnet engineering. It embeds no public chain ID,
genesis, seed, checkpoint or economic parameter and starts no public network.

## Safety model

- `svc-node init` generates validator, node and signer keys **on each host**.
  The harness never reads, copies or uploads them.
- Only public artifacts move: identity JSON (public fields), `genesis.json`
  and `peers.txt`. Transfers are rejected if a payload matches a private-key
  filename, suffix or content pattern.
- Every upload is SHA-256 verified on the remote host.
- When all hosts resolve to one machine identity (SSH loopback rehearsal), the
  evidence is marked `orchestration_only: true`, `multi_host: false`. Such a
  run is never multi-host evidence.

## Quick start (founder rehearsal)

1. Put the operator binaries on each host (`svc-node`, `svc-wallet`,
   `cometbft`), or build them locally and pass `--upload-binaries`.
2. Copy `inventory.example.json` and fill in real `ssh` targets, `home`,
   `bin_dir` and a reachable `p2p_advertise` address per host.
3. Run preflight only first (the harness stops before init if preflight fails):

```bash
python3 scripts/multihost/svc_multihost.py \
  --inventory inventory.json \
  --workdir /tmp/svc-rehearsal \
  --transport ssh \
  --ssh-key ~/.ssh/svc-rehearsal \
  --known-hosts ~/.ssh/known_hosts \
  --min-height 3
```

4. Read `WORKDIR/evidence/multihost.json`. Require `status: ok`,
   `scope.multi_host: true` (distinct machine identities) and
   `key_isolation.private_keys_uploaded == 0`.

## Allocation addresses

Genesis needs four public allocation addresses (`treasury`, `founder`,
`founders`, `participation`). Either:

- put them under `allocations` in the inventory, or
- pass `--create-allocations` with `SVC_WALLET_PASSPHRASE` set. The coordinator
  creates encrypted keystores locally, uses only the public addresses and
  records keystore hashes, never contents.

## Options that matter

| Flag | Meaning |
|---|---|
| `--transport ssh\|local` | `ssh` for real hosts; `local` only rehearses orchestration on one machine |
| `--upload-binaries DIR` | upload `svc-node`, `svc-wallet`, `cometbft` to each host |
| `--min-height N` | block height every node must reach |
| `--height-tolerance N` | allowed height spread across nodes |
| `--restart-check` | stop one of four, verify 3-of-4 finality, restart and catch up |
| `--keep` | leave nodes running for inspection |
| `--require-distinct-machines` | fail preflight unless at least two machine IDs differ and P2P is not loopback; use for any run cited as multi-host |
| `--strict-host-key` | `StrictHostKeyChecking` value (default `accept-new`) |

## Orchestration-only rehearsal

```bash
SVC_ORCH_BIN=/path/to/bin scripts/multihost/test-localhost-orchestration.sh
```

This starts a throwaway user-level `sshd` on `127.0.0.1`, points four inventory
hosts at it and runs the whole lifecycle. It is labelled
`ORCHESTRATION-ONLY` and must not be quoted as physical multi-host evidence.
