# Private Testnet Bootstrap

This document describes a disposable private testnet across independent
laptops. It does not publish or approve an official testnet. Every chain ID,
genesis and key below is local to the operator's group.

## Roles

- **Coordinator**: collects public identities, chooses disposable allocation
  addresses, builds one genesis and distributes it out of band.
- **Validator operator**: runs one laptop, keeps its private keys local and
  shares only public identity data.

## 1. Coordinator creates allocation addresses

The genesis allocates the four protocol pools. For a private testnet, generate
fresh local addresses and keep the matching encrypted keystores offline:

```bash
export SVC_WALLET_PASSPHRASE='a-long-unique-passphrase'
for name in treasury founder founders participation; do
  svc-wallet create --out "$HOME/.svc/$name.json" \
    --network testnet --chain-id svc-local-laptops-1
  svc-wallet inspect --key "$HOME/.svc/$name.json"
done
```

Only the public `address` values are given to the coordinator. The keystores
stay with the founder/treasury custodian.

## 2. Each validator initialises a home and exports public identity

```bash
svc-node init --home "$HOME/.svc/node1" --moniker laptop-1 \
  --chain-id svc-local-laptops-1 --network-id svc-local-laptops-1 \
  --rpc-host 127.0.0.1 --p2p-host 0.0.0.0 \
  --rpc-port 26657 --p2p-port 26656 --abci-port 26658
svc-node identity --home "$HOME/.svc/node1" \
  --public-host "<this-laptop-public-ip-or-vpn-ip>:26656" \
  > laptop-1.identity.json
```

Send only `laptop-1.identity.json` to the coordinator. It contains the node ID,
validator public key, moniker, chain ID, network ID and ports. It contains no
private key.

## 3. Coordinator builds one genesis

Put all identity files in one directory, then:

```bash
./scripts/laptop/bootstrap.sh genesis \
  --chain-id svc-local-laptops-1 \
  --network-id svc-local-laptops-1 \
  --identities ./identities \
  --treasury-address svc... \
  --founder-address svc... \
  --founders-address svc... \
  --participation-address svc... \
  --out genesis.json
svc-node genesis verify --file genesis.json
svc-node genesis hash --file genesis.json
```

The script refuses identity files whose chain ID or network ID does not match.
It uses only public keys and public allocation addresses. Four validators are
recommended so that one failure leaves more than two thirds signing.

Distribute `genesis.json` and its SHA-256 out of band. Do not distribute any
node home, key file or app state.

## 4. Each validator joins

```bash
svc-node genesis verify --file genesis.json
sha256sum genesis.json
cp genesis.json "$HOME/.svc/node1/config/genesis.json"
chmod 600 "$HOME/.svc/node1/config/genesis.json"
svc-node config peers --home "$HOME/.svc/node1" \
  --persistent-peers "<node_id>@<host>:26656,<node_id>@<host>:26656,..."
svc-node doctor --home "$HOME/.svc/node1"
```

The coordinator should give every validator the same peer list. Each validator
must be reachable on its P2P port from the others. Use a private overlay network
(WireGuard/Tailscale) or forward only P2P.

## 5. Start and verify

Start all validators, then check:

```bash
./scripts/laptop/bootstrap.sh start --home "$HOME/.svc/node1"
./scripts/laptop/bootstrap.sh status --home "$HOME/.svc/node1"
./scripts/laptop/bootstrap.sh doctor --home "$HOME/.svc/node1"
```

Acceptance criteria for the private testnet:

- every node reports the same chain ID and genesis SHA-256;
- every node reaches the same block height within a small window;
- `doctor` reports the expected peers and validator address;
- a transfer between two local wallets is committed and queryable;
- stopping one validator (with four validators) does not stop finality;
- restarting it catches up and re-joins;
- no private key appears in logs, archives sent to others, or the repository.

Record the evidence template in `docs/TESTNET-EXERCISE.md` or a new dated file.
Do not call a loopback multi-process run multi-host.

## 6. Failure and reset

- If a node cannot peer, check the P2P port and VPN before changing genesis.
- If genesis differs, reinstall the coordinator's exact file and hash.
- If the validator set must change, build a new genesis and restart the group.
  Staking is disabled and no economic parameters are approved, so there is no
  safe live add/remove path yet.
- To reset a disposable node, move the home aside:

```bash
./scripts/laptop/bootstrap.sh reset --home "$HOME/.svc/node1" --yes
```

This moves, not deletes, the old home.

## 7. What this is not

This is not a public testnet, mainnet, token launch, staking activation or
production deployment. It does not publish official chain IDs, genesis, seeds
or endpoints. It does not replace an independent security audit.
