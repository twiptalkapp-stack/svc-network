SVC Laptop Validator - Windows quick start
===========================================

Windows binaries are cross-compiled and statically checked only. They are not
validated on a real Windows laptop in this build. Use the Linux package for the
currently validated path.

This package contains real binaries, not a mock:
  bin\svc-node.exe    SVC application + node orchestration
  bin\cometbft.exe    CometBFT consensus node
  bin\svc-wallet.exe  Local SVC wallet address/keystore tool

It contains no keys, no genesis, no chain ID and no official network
parameters. Nothing is activated by installing it.

1. Verify and install (current user, no admin)

   powershell -ExecutionPolicy Bypass -File .\scripts\install.ps1
   $env:Path = "$env:LOCALAPPDATA\SVC\bin;$env:Path"

2. Create a disposable private testnet identity

   $home = "$env:USERPROFILE\.svc\node1"
   svc-node.exe init --home $home --moniker laptop-1 `
     --chain-id svc-local-laptops-1 --network-id svc-local-laptops-1 `
     --rpc-host 127.0.0.1 --p2p-host 0.0.0.0 `
     --rpc-port 26657 --p2p-port 26656 --abci-port 26658

   svc-node.exe identity --home $home
   svc-node.exe doctor --home $home

3. Exchange only public identity data

   Send the identity JSON (node_id, validator_pubkey, moniker) to the
   coordinator. Never send priv_validator_key.json or node_key.json.

4. Join and start

   powershell -ExecutionPolicy Bypass -File .\scripts\bootstrap.ps1 `
     -Command join -Home $home -GenesisFile .\genesis.json `
     -Peers "<node_id>@<host>:26656,..."
   powershell -ExecutionPolicy Bypass -File .\scripts\bootstrap.ps1 `
     -Command start -Home $home

Read docs\LAPTOP-VALIDATOR.md and docs\PRIVATE-TESTNET.md before starting.
