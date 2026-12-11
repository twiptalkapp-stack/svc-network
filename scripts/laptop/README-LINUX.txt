SVC Laptop Validator - Linux quick start
=========================================

This package contains real binaries, not a mock:
  bin/svc-node    SVC application + node orchestration
  bin/cometbft    CometBFT consensus node
  bin/svc-wallet  Local SVC wallet address/keystore tool
  bin/svc-launcher Local launch bundle verifier and home preparer

It contains no keys, no genesis, no chain ID and no official network
parameters. Nothing is activated by installing it.

1. Verify and install (no root needed)

   cd <unpacked-package>
   sha256sum -c MANIFEST.sha256
   ./scripts/install.sh --prefix "$HOME/.local"
   export PATH="$HOME/.local/bin:$PATH"

2. Create a disposable private testnet identity on this laptop

   export SVC_HOME="$HOME/.svc/node1"
   svc-node init --home "$SVC_HOME" --moniker laptop-1 \
     --chain-id svc-local-laptops-1 --network-id svc-local-laptops-1 \
     --rpc-host 127.0.0.1 --p2p-host 0.0.0.0 \
     --rpc-port 26657 --p2p-port 26656 --abci-port 26658

   svc-node doctor --home "$SVC_HOME"

3. Exchange only public identity data

   svc-node identity --home "$SVC_HOME"

   Send the resulting JSON (node_id, validator_pubkey, moniker, p2p endpoint)
   to the coordinator. Never send priv_validator_key.json or node_key.json.

4. Build one genesis and distribute it

   The coordinator runs `svc-node genesis build` with every validator public
   key and the required allocation keys, then distributes only genesis.json.
   See docs/PRIVATE-TESTNET.md.

5. Verify a launch bundle and prepare the node

   ./scripts/launch.sh verify --bundle /path/to/bundle
   ./scripts/launch.sh prepare --bundle /path/to/bundle --home "$SVC_HOME" \
     --role join --advertise-host <public-ip> --reuse-home \
     --ack-start-without-quorum --seed "<node_id>@<host>:26656" \
     --handoff-out ./handoff.json

6. Start, inspect and back up

   ./scripts/launch.sh status --home "$SVC_HOME"
   svc-node start --home "$SVC_HOME"
   ./scripts/launch.sh backup --home "$SVC_HOME" --out ./backup.zip

The launcher refuses mainnet preparation until a founder-authorized, signed
mainnet bundle exists. See docs/MAINNET-LAUNCH.md.

Read docs/LAPTOP-VALIDATOR.md and docs/PRIVATE-TESTNET.md before starting.
Windows support is cross-compiled and statically checked only; it is not
validated on a real Windows laptop in this build.
