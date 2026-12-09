# Validator Key Custody and Threat Model

Status: engineering controls implemented for the file-based validator key used
by the private/devnet node. This is not a production HSM or remote-signer
design. D9 (key encryption and signer model) remains open.

## Assets

| Asset | Path | Compromise impact |
|---|---|---|
| Validator consensus key | `config/priv_validator_key.json` | Can sign conflicting blocks and cause double-sign slashing once staking is active. |
| Validator last-sign state | `data/priv_validator_state.json` | Replaying stale state can enable double-signing. |
| Node p2p key | `config/node_key.json` | Can impersonate the node's peer identity. |
| Wallet/account key | operator-chosen keystore path | Can move account funds and authorize transactions. |
| Node data | `data/` | Can reveal state, logs and operational metadata. |

## Threat model

In scope:

- Theft or offline copy of a laptop or disk.
- Another local user or process reading key files.
- Accidental commit, chat upload, cloud sync or backup exposure.
- Malicious or compromised build artifact.
- Operator error: wrong network, wrong chain, restored stale state, double
  start, copied keys between hosts.
- Host compromise by a local unprivileged attacker.
- Loss of a key or disk with no backup.

Out of scope for the current build:

- A root-level attacker on a running validator. File permissions do not stop
  root. A production design needs an HSM, remote signer or separate signer host.
- Physical side-channel attacks, memory scraping, cold-boot attacks.
- Supply-chain compromise of the Go toolchain, OS or QEMU.
- Nation-state adversaries and coercion.
- Multi-party approval or threshold signing.

## Implemented controls

1. **No key generation in packages or installers.** The laptop package contains
   binaries only. `svc-node init` and `svc-wallet create` generate keys locally
   on the target machine.
2. **Restrictive permissions.** `svc-node init` creates the home, config and
   data directories with mode 0700 and forces the node key, validator key and
   validator state to 0600 on Unix. `svc-wallet` writes keystores with 0600 and
   refuses group/other-readable files on load.
3. **No key printing.** `svc-node identity`, `svc-node validator-key status`,
   `svc-node doctor`, `svc-wallet inspect/status/address/verify` and
   `svc-node keys address` never print private key material. `keys generate`
   prints only the public address, path and type.
4. **Strict parsing.** Key and keystore files reject unknown fields and trailing
   data. A tampered public field fails AES-GCM authentication.
5. **No overwrite.** Key and keystore creation uses `O_EXCL`. Backups refuse to
   overwrite an existing destination.
6. **Fail-closed networks.** Wallet creation rejects mainnet and non-`svc-local-*`
   chains. Node start refuses a non-devnet profile and a chain-ID mismatch.
7. **Custody status command.** `svc-node validator-key status --home HOME`
   reports public identity plus key-file type, symlink status, permissions,
   directory permissions and signer mode. It never reads the private field.
8. **Backup default excludes secrets.** `bootstrap.sh backup` omits
   `node_key.json`, `priv_validator_key.json` and
   `priv_validator_state.json` unless `--include-secrets` is explicit.
9. **No keys in the repository.** `.gitignore` excludes key files, and the
   packaging script copies only binaries, docs and the staking/governance
   templates.

## Operational controls for a laptop validator

- Use a dedicated OS user for the node. Do not run it as root.
- Enable full-disk encryption (LUKS, FileVault, BitLocker) before generating
  keys. File permissions do not protect an unencrypted disk.
- Generate keys on the validator laptop, not on a shared or coordinator
  machine. Never copy a validator key between laptops.
- Keep the wallet passphrase separate from the encrypted keystore. Do not put
  it in shell history, a repo, a chat or a cloud note. Use a password manager or
  an offline record.
- Do not enable cloud sync, backup agents or indexing on the node home.
- Restrict SSH to key authentication, disable password login, and firewall all
  ports except the p2p port needed by the private testnet. Keep RPC on loopback.
- Verify the package checksum and `BUILD-INFO.txt` before installing.
- Back up the encrypted wallet and, separately, the validator home with
  `--include-secrets` to encrypted offline media. Test a restore on a spare
  machine before relying on it.
- Stop the node before restoring `priv_validator_state.json`. Restoring an old
  state after the node has signed more blocks can cause double-signing.
- Run `svc-node validator-key status` and `svc-node doctor` before every start
  and after any permission or disk change.
- Treat the laptop as a signer, not a general-purpose workstation. Do not
  browse, install unrelated software or open untrusted files on it.
- Keep the OS, Go toolchain (for source builds) and node binaries patched.

## Verification

```bash
svc-node validator-key status --home "$SVC_HOME"
svc-node doctor --home "$SVC_HOME"
stat -c '%a %n' "$SVC_HOME" "$SVC_HOME/config" "$SVC_HOME/data" \
  "$SVC_HOME/config/priv_validator_key.json" \
  "$SVC_HOME/config/node_key.json" \
  "$SVC_HOME/data/priv_validator_state.json"
```

Expected on Unix: directories `700`, key files `600`, and no symlinks.

## Remaining gaps and required decisions

- **No HSM, TPM or remote signer.** The validator key is a plaintext JSON file
  protected by OS permissions and disk encryption. D9 must choose the production
  signer model.
- **No encrypted validator key at rest.** Unlike the wallet keystore, the
  CometBFT validator key has no passphrase-based encryption. This is a material
  gap for production.
- **No key ceremony or multi-party approval.** A single operator can generate,
  copy and start a validator.
- **No threshold or multisig signing.**
- **No automated rotation.** With staking disabled, changing the validator key
  requires a new genesis and coordinated restart. A live rotation process must
  be designed after D10/D12.
- **No secure boot or remote attestation.**
- **No independent audit** of the key lifecycle, host hardening or backup
  procedure.
- **Windows ACLs are not verified.** Windows support is cross-compiled and
  statically checked only; key custody on Windows has not been tested.
- **No secret scanning in CI yet.** A repository-level secret scanner should be
  added before any public collaboration.
- **No key-age or access telemetry.**

These gaps block a production/mainnet validator launch. They do not block a
private, disposable testnet on trusted laptops.
