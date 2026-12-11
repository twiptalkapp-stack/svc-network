SVC Laptop Validator - Windows quick start
===========================================

Windows binaries are cross-compiled and statically checked only. They are not
validated on a real Windows laptop in this build. Use the Linux package for the
currently validated path.

This package contains real binaries, not a mock:
  bin\svc-node.exe    SVC application + node orchestration
  bin\cometbft.exe    CometBFT consensus node
  bin\svc-wallet.exe  Local SVC wallet address/keystore tool
  bin\svc-launcher.exe Local launch bundle verifier and home preparer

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

4. Verify a launch bundle and prepare the node

   powershell -ExecutionPolicy Bypass -File .\scripts\launch.ps1 `
     -Command verify-package
   powershell -ExecutionPolicy Bypass -File .\scripts\launch.ps1 `
     -Command verify -Bundle C:\SVC\bundle
   powershell -ExecutionPolicy Bypass -File .\scripts\launch.ps1 `
     -Command prepare -Bundle C:\SVC\bundle -Home $home -Role join `
     -AdvertiseHost <public-ip> -RpcPort 26657 -P2pPort 26656 -AbciPort 26658 `
     -AckStartWithoutQuorum -Seed "<node_id>@<host>:26656" `
     -HandoffOut .\handoff.json

5. Start, inspect and back up

   powershell -ExecutionPolicy Bypass -File .\scripts\launch.ps1 -Command start -Home $home
   powershell -ExecutionPolicy Bypass -File .\scripts\launch.ps1 -Command status -Home $home
   powershell -ExecutionPolicy Bypass -File .\scripts\launch.ps1 -Command backup -Home $home -Out .\backup.zip

The launcher refuses mainnet preparation until a founder-authorized, signed
mainnet bundle exists. See docs\MAINNET-LAUNCH.md.

Read docs\LAPTOP-VALIDATOR.md and docs\PRIVATE-TESTNET.md before starting.
