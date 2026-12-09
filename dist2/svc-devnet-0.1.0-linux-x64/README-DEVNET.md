# SVC local devnet package

This package runs a private, loopback-only SVC development network. Devnet
tokens have no value. It is not a public testnet and must never be used for
mainnet.

Quick start (Linux x64):

```bash
cd svc-devnet-<version>-linux-x64
./bin/svc-node keys generate --out ./keys/treasury.json
./bin/svc-node keys generate --out ./keys/founder.json
./bin/svc-node keys generate --out ./keys/founders.json
./bin/svc-node keys generate --out ./keys/participation.json
./bin/svc-node init --home ./nodes/v0 --moniker v0 \
  --chain-id svc-local-devnet-1 --network-id svc-local-devnet-1 \
  --rpc-port 27657 --p2p-port 27656 --abci-port 27658
./bin/svc-node genesis build --chain-id svc-local-devnet-1 \
  --network-id svc-local-devnet-1 --genesis-time "$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  --validator-home ./nodes/v0 --treasury-key ./keys/treasury.json \
  --founder-key ./keys/founder.json --founders-key ./keys/founders.json \
  --participation-key ./keys/participation.json --out ./genesis.json
cp ./genesis.json ./nodes/v0/config/genesis.json
./bin/svc-node start --home ./nodes/v0
```

The multi-node harness in `scripts/devnet/run_devnet.py` builds and verifies a
complete four-validator devnet, including partition and recovery tests.

Full instructions: `docs/DEVNET.md`.
