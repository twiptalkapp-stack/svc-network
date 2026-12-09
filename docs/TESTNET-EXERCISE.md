# Private Multi-Host SVC Devnet Exercise

Status: the procedure below is prepared and its single-host equivalent was
executed. It was **not** executed across separate physical hosts in this
environment. Nothing here creates a public network, publishes seeds or approves
production parameters.

## What was actually executed

`scripts/devnet/run_devnet.py` ran on one Linux host:

- 4 validator processes and 1 full node, each with its own home directory,
  node key, validator key and ledger state;
- one shared genesis with 4 distinct validator public keys and equal power;
- real CometBFT BFT consensus, peer discovery, block and state sync;
- restart, network-namespace partition and rejoin, and a 2-of-4 liveness stall;
- 15 automated checks recorded in `docs/evidence/devnet-evidence-20261209.json`.

That proves multi-process, multi-key behaviour on one host. It does not prove
multi-host networking, clock skew, or WAN latency behaviour.

## Three-host procedure

Roles: host A is the coordinator and runs validator v0; host B runs validator
v1; host C runs validator v2 (or a full node). Hosts must share a private
network (VLAN or WireGuard) or a firewall that allows only the P2P port between
them.

Prerequisites on every host:

- Linux x64, the same `svc-devnet` package, and a verified SHA-256.
- A dedicated service user and `/var/lib/svc` owned by it.
- RPC and ABCI bound to loopback; only the P2P port reachable from peers.

### 1. Initialise each host (private keys never leave the host)

```bash
sudo -u svc /usr/local/bin/svc-node init \
  --home /var/lib/svc/node --moniker v0 \
  --chain-id svc-local-exercise-1 --network-id svc-local-exercise-1 \
  --p2p-host 0.0.0.0 --p2p-port 26656 --rpc-port 26657 --abci-port 26658
```

`--p2p-host 0.0.0.0` is intentional on a private network; restrict it with the
firewall. The RPC host stays at its loopback default.

### 2. Publish only public identity

Each host sends the coordinator:

- `node_id` and `validator_address` (printed by `init`);
- P2P endpoint, for example `10.0.0.2:26656`;
- the base64 validator public key:

```bash
jq -r .pub_key.value /var/lib/svc/node/config/priv_validator_key.json
```

Never send `priv_validator_key.json` or `node_key.json` itself.

### 3. Build genesis on the coordinator from public data only

Allocation keys also stay with their holders; only addresses are shared. The
`genesis build` command accepts public keys and addresses and never reads a
validator or allocation private key:

```bash
svc-node genesis build \
  --chain-id svc-local-exercise-1 --network-id svc-local-exercise-1 \
  --genesis-time "$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  --validator "v0:<b64-pubkey-v0>:10" \
  --validator "v1:<b64-pubkey-v1>:10" \
  --validator "v2:<b64-pubkey-v2>:10" \
  --treasury-address <svc-address> \
  --founder-address <svc-address> \
  --founders-address <svc-address> \
  --participation-address <svc-address> \
  --out genesis.json
```

The output includes the genesis SHA-256 and the validator set. Distribute
`genesis.json` and its SHA-256 out of band (not over chat).

### 4. Install and verify the shared genesis on every host

```bash
sha256sum genesis.json        # must equal the coordinator value
svc-node genesis verify --file genesis.json
install -m 0644 genesis.json /var/lib/svc/node/config/genesis.json
```

### 5. Mesh the peers

On A:

```bash
svc-node config peers --home /var/lib/svc/node \
  --persistent-peers "<v1-node-id>@10.0.0.3:26656,<v2-node-id>@10.0.0.4:26656"
```

On B and C, list the other two. A full node uses one seed instead:

```bash
svc-node config peers --home /var/lib/svc/node --seeds "<v0-node-id>@10.0.0.2:26656"
```

### 6. Run under systemd

```ini
[Unit]
Description=SVC local devnet node
After=network-online.target
Wants=network-online.target

[Service]
User=svc
Group=svc
ExecStart=/usr/local/bin/svc-node start --home /var/lib/svc/node
Restart=on-failure
RestartSec=3
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=/var/lib/svc
LimitNOFILE=65535

[Install]
WantedBy=multi-user.target
```

### 7. Verify consensus and state agreement

```bash
svc-node status --rpc tcp://127.0.0.1:26657
svc-node query network --rpc tcp://127.0.0.1:26657
svc-node query supply --rpc tcp://127.0.0.1:26657
curl -s 'http://127.0.0.1:26657/block?height=10' | jq '.result.block_id.hash, .result.block.header.app_hash'
```

All hosts must report the same chain ID, network ID, genesis SHA-256, block
hash and app hash at the same height. `commit` for a height must contain
signatures from more than two-thirds of voting power.

### 8. Exercise transactions and replay protection

On A:

```bash
svc-node tx transfer --key /var/lib/svc/keys/alice.json \
  --chain-id svc-local-exercise-1 --to <bob-address> --amount 100000000 \
  --rpc tcp://127.0.0.1:26657
```

On B and C, query Bob's balance and confirm it matches. Re-broadcast the same
signed transaction (or a new one with the old nonce) on B: it must be rejected
with code 3 (nonce).

### 9. Restart and partition

- Restart: `systemctl restart svc-node` on one host. It must replay its WAL,
  catch up and reach the same app hash.
- Partition: drop the P2P port from the other hosts on one machine, for
  example `sudo iptables -I INPUT -p tcp --dport 26656 -j DROP`. The isolated
  node must stop committing while the other two continue. Remove the rule and
  confirm it catches up.
- Liveness: stop two of three validators. The remaining validator must not
  finalise. Restart them and confirm production resumes.

### 10. Collect evidence

Record: genesis SHA-256, node IDs, validator public keys, heights, block and
app hashes, commit signature counts, transaction hashes and rejection codes,
and the partition/restart timeline. Keep logs free of key material.

## Firewall rules

- Allow TCP 26656 only from the other hosts.
- Keep 26657 (RPC) and 26658 (ABCI) on loopback.
- Deny all other inbound traffic.

## Limitations

- No public seeds, DNS names or public chain ID exist.
- The validator set is fixed at genesis for this exercise. A parameter-gated
  PoS module exists but is disabled by default and has no approved economic
  parameters; enabling it requires the founder decisions D2-D5. Adding or
  removing a validator in this exercise still means a new genesis and a new
  network.
- Multi-host execution remains to be performed. Until then, the verified
  evidence is the single-host, multi-process run.
