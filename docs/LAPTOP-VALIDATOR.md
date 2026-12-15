# SVC Laptop Validator Guide

Status: Linux x64 package built and smoke-tested on one host. Windows x64 is
cross-compiled and statically checked only. Multi-laptop validation has not yet
been completed; do not claim laptop-ready or multi-host validated until it is.

This guide is for a disposable private testnet. It does not activate a public
testnet or mainnet and embeds no official chain ID, genesis, seed or economic
parameter.

## 1. What the package is

The laptop package contains real executables:

| File | Purpose |
|---|---|
| `bin/svc-node` | SVC application, node lifecycle, genesis, queries, `doctor` |
| `bin/cometbft` | CometBFT consensus node |
| `bin/svc-wallet` | Local SVC wallet address and encrypted keystore |
| `bin/svc-launcher` | Verifies a launch bundle and prepares a local node home |
| `sbom.json` | Dependency inventory read from `node/go.mod`, `node/go.sum` and `Cargo.lock`, plus the SHA-256 of each binary in `bin/`; `BUILD-INFO.txt` records its SHA-256 |

It contains no keys and no network parameters. Installation creates no wallet
and no validator key. Keys are generated only when the operator runs `init` or
`svc-wallet create`.

## 2. Requirements

- Linux x64 (validated) or Windows x64 (cross-compiled, not validated).
- 2 CPU cores, 2 GB RAM, 10 GB free disk per validator. A 4-validator private
  testnet is recommended so one validator can fail while more than two thirds
  still sign.
- A stable network path between laptops. Direct LAN, WireGuard or Tailscale are
  suitable. Do not expose RPC to the internet.
- No root or administrator rights are required for the user-level install.

## 3. Install

Linux:

```bash
# Verify the archive before extracting it.
sha256sum -c SHA256SUMS
scripts/verify-package.sh svc-laptop-0.1.0-linux-amd64.tar.gz  # from the repository checkout
# verify-package.sh also rejects any archive member missing from MANIFEST.sha256,
# so an added shim or stale binary cannot ride along.
tar -xzf svc-laptop-0.1.0-linux-amd64.tar.gz
cd svc-laptop-0.1.0-linux-amd64
sha256sum -c MANIFEST.sha256
./scripts/install.sh --prefix "$HOME/.local"
export PATH="$HOME/.local/bin:$PATH"
svc-node version
svc-wallet version
cometbft version
```

`MANIFEST.sha256` is written by whoever packs the archive, so on its own it only
shows the archive is internally consistent. The bundle therefore describes
itself: `sbom.json` names the SHA-256 of every binary in `bin/`,
`BUILD-INFO.txt` names the SHA-256 of `sbom.json` and of each binary, and both
`verify-package.sh` and `install.sh` refuse a bundle where those disagree. A
swapped binary with a freshly written manifest fails as
`artifact digest mismatch: bin/<name>`.

The laptop bundle ships a fixed set of four binaries, so the SBOM may not add or
drop one even when the manifest and `BUILD-INFO.txt` were rewritten to match. A
bundle that ships `bin/svc-wallet` or `bin/svc-launcher` is a laptop bundle, so
relabelling the product inside `BUILD-INFO.txt` or renaming the archive does not
opt out of the SBOM check. A repeated key, a line that is not a key/value pair,
and `package` together with `product` are refused rather than resolved, so the
verifier and the installer cannot read one file two ways. Archive members that
are not regular files are refused, because every digest check follows links.

A bundle also names exactly one release: `VERSION`, `version` in
`BUILD-INFO.txt` and the version in the archive name must agree, and a laptop
bundle must carry `VERSION`. A bundle that claims two releases is refused.

If the release notes publish `sbom_sha256`, pass it to pin the release you
expect. This is the only check that a repacked bundle cannot satisfy on its own:

```bash
scripts/verify-package.sh svc-laptop-0.1.0-linux-amd64.tar.gz \
  --expect-sbom-sha256 <the digest from the release notes>
```

`sbom.json` is inventory, not attestation. It lists the Go modules, the Go
checksums, the Rust crates and the shipped binaries the build claims, and it is
byte-identical for one commit and one set of binaries on any host, so two
builders can compare `sbom_sha256` from `BUILD-INFO.txt`. It does not prove the
binaries were built from those dependencies: that needs a signed release, which
is still blocked.

The document also records the SHA-256 of the three lock files it read
(`inputs`) and `working_tree`, which is `clean`, `dirty` or `unavailable`. The
package build runs `sbom.py --require-clean`, so packaging fails when
`node/go.mod`, `node/go.sum` or `Cargo.lock` differ from `HEAD`, instead of
stamping an inventory onto a commit that does not contain those files. A
`dirty` value in a hand-built SBOM means the file content is not in the named
commit.

Windows (CI runtime-tested; physical laptop rehearsal still pending):

```powershell
# Verify the zip against SHA256SUMS before extracting.
$zip = "svc-laptop-0.1.0-windows-amd64.zip"
$expected = ((Get-Content .\SHA256SUMS) -split '  ')[0]
$actual = (Get-FileHash $zip -Algorithm SHA256).Hash.ToLower()
if ($expected -ne $actual) { throw "zip sha256 mismatch" }
Expand-Archive $zip -DestinationPath .
cd svc-laptop-0.1.0-windows-amd64
powershell -ExecutionPolicy Bypass -File .\scripts\install.ps1
$env:Path = "$env:LOCALAPPDATA\SVC\bin;$env:Path"
```

The installer verifies `MANIFEST.sha256` before copying, and refuses a package
that contains any file the manifest does not list. It never creates keys.

## 4. Create a node home

Choose a disposable `svc-local-*` chain ID. It is not an official chain ID.

Linux:

```bash
export SVC_HOME="$HOME/.svc/node1"
svc-node init --home "$SVC_HOME" --moniker laptop-1 \
  --chain-id svc-local-laptops-1 --network-id svc-local-laptops-1 \
  --rpc-host 127.0.0.1 --p2p-host 0.0.0.0 \
  --rpc-port 26657 --p2p-port 26656 --abci-port 26658
svc-node doctor --home "$SVC_HOME"
```

The home contains:

```
config/config.toml            CometBFT config
config/genesis.json           installed later by the coordinator
config/svc-node.json          local profile metadata
config/node_key.json          p2p identity, private
config/priv_validator_key.json validator signing key, private
data/priv_validator_state.json last-sign state, private
data/svc-app-state.json       application state
svc-node.log                  runtime log
```

`node_key.json`, `priv_validator_key.json` and `priv_validator_state.json` are
private. Never send them to another laptop, a chat, a repository or a server.
Only `svc-node identity` output is public.

## 5. Wallet address

Create a local testnet wallet:

```bash
export SVC_WALLET_PASSPHRASE='use-a-long-unique-passphrase'
svc-wallet create --out "$HOME/.svc/wallet-testnet.json" \
  --network testnet --chain-id svc-local-laptops-1
svc-wallet status --key "$HOME/.svc/wallet-testnet.json" \
  --network testnet --chain-id svc-local-laptops-1
svc-wallet address --key "$HOME/.svc/wallet-testnet.json" \
  --network testnet --chain-id svc-local-laptops-1
```

The address is `svc` plus lowercase hex of SHA-256(ed25519 public key)[:20].
Mainnet wallet creation is refused. See `docs/WALLET.md`.

## 6. Start, stop and inspect

```bash
svc-node start --home "$SVC_HOME"     # foreground
# or, from the package helper:
./scripts/bootstrap.sh start --home "$SVC_HOME"
./scripts/bootstrap.sh status --home "$SVC_HOME"
./scripts/bootstrap.sh doctor --home "$SVC_HOME"
./scripts/bootstrap.sh stop --home "$SVC_HOME"
tail -f "$SVC_HOME/svc-node.log"
```

`doctor` checks the home, chain ID boundary, genesis hash and identity, key
permissions, RPC safety, peers, sync state and validator address. A stopped node
is reported as a warning, not a hard failure.

## 7. Ports and network

| Port | Use | Exposure |
|---|---|---|
| 26656 | CometBFT P2P | reachable by the other validators |
| 26657 | RPC | loopback only; never public |
| 26658 | ABCI | loopback only |
| 26660 | Prometheus | disabled by default |

For laptops on different networks, use a free private overlay such as WireGuard
or Tailscale, or forward only the P2P port. Do not forward RPC. The devnet
config sets `addr_book_strict=false` and `allow_duplicate_ip=true`; these are
devnet-only settings and must not be used for a public network.

## 8. Add or remove a validator

Staking is disabled by default and no economic parameters are approved. The
validator set is therefore static: adding or removing a validator requires a
new genesis and a coordinated restart, not a live transaction. Do not use the
staking transactions to change the set until D2-D5 are approved and genesis is
explicitly configured.

## 9. Backup and recovery

Back up the encrypted wallet and the validator home:

```bash
./scripts/bootstrap.sh backup --home "$SVC_HOME" --out "$HOME/svc-backup.tar.gz" --include-secrets
chmod 600 "$HOME/svc-backup.tar.gz"
```

Without `--include-secrets`, the archive omits the three private files. That is
safer to copy but cannot restore a signing validator. Keep any secret-bearing
archive offline and encrypted. Losing `priv_validator_key.json` loses the
validator identity; restoring an old `priv_validator_state.json` after the node
has signed more blocks can cause double-signing. Stop the node before restoring
state.

## 10. Failure and recovery checklist

| Symptom | Check | Safe action |
|---|---|---|
| No blocks | `doctor`, logs, peers, clocks | Fix peers or time; do not delete state. |
| `doctor` RPC warning | node stopped or wrong port | Start node or pass `--rpc`. |
| Wrong genesis | `genesis hash`, `doctor` | Reinstall the coordinator's exact genesis. |
| Wrong chain ID | `svc-node.json`, genesis | Re-init with the coordinator's ID. |
| Peer count zero | P2P port, firewall, VPN, peer string | Open only P2P; verify `node_id@host:port`. |
| Disk full | `df -h`, logs | Free space; never prune keys. |
| Key permission error | `ls -l` | `chmod 600` the key files, `chmod 700` home. |
| Node was down | `doctor`, height | Restart and let it catch up; check whether the set still has >2/3. |

## 11. Local-first launch

The package includes `svc-launcher` and `scripts/launch.ps1` / `launch.sh`.
They verify a launch bundle, prepare a node home from a public handoff, write
public-only handoffs, report height and create a backup that excludes keys by
default. The first bootstrap node waits for quorum instead of finalising alone.

The launcher deliberately refuses mainnet preparation until a founder-
authorized, signed mainnet bundle exists. See `docs/MAINNET-LAUNCH.md`.

## 12. Current limits

- No multi-laptop execution has been completed yet. Single-host loopback and
  local multi-process runs are not multi-host evidence.
- Windows is cross-compiled and statically checked only; the Windows launcher
  wrapper is not physically executed in this build.
- No HSM, remote signer or encrypted validator key. Validator keys are files
  protected by OS permissions. Production custody requires D9.
- No public testnet, mainnet, token activation, staking activation or economic
  parameter is included.
- No light-client checkpoint is generated by this guide; see the checkpoint
  workstream before installing one in a wallet.
- No production Authenticode certificate or mainnet bundle signing key exists.
