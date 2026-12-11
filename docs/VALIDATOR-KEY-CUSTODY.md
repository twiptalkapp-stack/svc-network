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
   data. A tampered public field fails AES-GCM authentication. Consensus key
   loading rejects symlinks and non-regular files before reading the key.
5. **No overwrite.** Key and keystore creation uses `O_EXCL`. Backups refuse to
   overwrite an existing destination.
6. **Fail-closed networks.** Wallet creation rejects mainnet and non-`svc-local-*`
   chains. Node start refuses a non-devnet profile and a chain-ID mismatch.
7. **Custody status command.** `svc-node validator-key status --home HOME`
   reports public identity plus key-file type, symlink status, permissions,
   directory permissions and signer mode. It never reads the private field.
8. **Backup default excludes secrets.** `bootstrap.sh backup` omits
   `node_key.json`, `priv_validator_key.json`,
   `priv_validator_key.json.enc` and `priv_validator_state.json` unless
   `--include-secrets` is explicit.
9. **No keys in the repository.** `.gitignore` excludes key files, and the
   packaging script copies only binaries, docs and the staking/governance
   templates.
10. **Safe restore.** `bootstrap.sh restore` validates every archive member
    before extraction and rejects absolute paths, parent traversal, symlinks,
    hardlinks, device nodes and FIFOs. It then sets directories to `0700` and
    known key/state files to `0600`, even if the archive carried looser modes.
    This prevents a crafted backup from writing outside the restore home or
    leaving keys group/world-readable.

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

## Evaluated signer options (CometBFT v0.38.27)

Checked against the pinned CometBFT source, not vendor claims:

| Option | Support in v0.38.27 | Compatibility | At-rest protection | Status in SVC |
|---|---|---|---|---|
| Local `priv_validator_key.json` (`FilePV`) | Default when `priv_validator_laddr` is empty | Native | None beyond file mode and OS disk encryption | Current devnet path |
| OS full-disk encryption (LUKS, FileVault, BitLocker) | Outside CometBFT | No code change | Protects a powered-off disk; not a running host | Recommended for laptops; operator-controlled |
| Remote signer via `priv_validator_laddr` | `config/config.go` reads the address; `node/node.go` dials a socket signer when set | Keeps the CometBFT consensus protocol; signer must speak the socket protocol | Depends on the signer host | Detected by `validator-key status`; not tested here |
| External signer such as tmkms | Speaks the CometBFT socket protocol | Should remain compatible; not verified in this repo | Depends on the signer and its key store | Not installed or tested |
| HSM / TPM | No native support in v0.38.27 | Only through a remote signer that uses the HSM | Depends on the device | No evidence; do not claim HSM security |
| Encrypted validator key file | Not built in; `FilePV` writes JSON | `svc-node validator-key encrypt/decrypt` provides an operator-assisted vault around the same JSON file | Protects the key while the node is stopped; plaintext exists while running | Implemented as an opt-in operator workflow; not transparent to CometBFT |

Source references:

- `config/config.go` (`PrivValidatorListenAddr`, mapstructure
  `priv_validator_laddr`).
- `node/node.go` (`createAndStartPrivValidatorSocketClient` when the address is
  non-empty).
- `privval/file.go` (`FilePV` JSON key and state files).

The socket transport uses CometBFT's secret connection, which protects traffic
in transit. It is **not** encryption at rest.

`validator-key status` now reports:

```json
{
  "signer_mode": "local-file",
  "remote_signer_configured": false,
  "key_at_rest": "plaintext-json",
  "hsm": false
}
```

`key_at_rest` is one of `plaintext-json`, `encrypted-vault`,
`plaintext-and-vault` or `missing`. `remote_signer_configured` only means the
config names a socket address. It does not prove the signer is running,
correctly isolated or backed by an HSM.

## Encrypted-at-rest operator vault

`svc-node validator-key encrypt` writes an AES-256-GCM vault with a scrypt
KDF. The vault is a separate file next to the key and is created with mode
0600. It never overwrites an existing vault. The command decrypts its own
output in memory and compares it with the source before reporting success.

```bash
export SVC_VALIDATOR_KEY_PASSPHRASE='use-a-password-manager-not-shell-history'
svc-node validator-key encrypt --home "$SVC_HOME" --remove-plaintext
svc-node validator-key status --home "$SVC_HOME"
```

To start the node, decrypt to the original path, then start:

```bash
export SVC_VALIDATOR_KEY_PASSPHRASE='...'
svc-node validator-key decrypt \
  --in "$SVC_HOME/config/priv_validator_key.json.enc" \
  --out "$SVC_HOME/config/priv_validator_key.json"
svc-node start --home "$SVC_HOME"
```

The passphrase is read only from `SVC_VALIDATOR_KEY_PASSPHRASE`. It is never
accepted as a command-line flag and never printed. `decrypt` refuses to
overwrite an existing key. If a vault exists and the plaintext key is absent,
`svc-node start` refuses to run instead of letting CometBFT generate a new
validator key. `svc-node doctor` reports a vault-only home as a warning, not an
error, and checks vault permissions.

Limits, stated plainly:

- This is not a remote signer or HSM. The decrypted key exists in memory and on
  disk while the node runs.
- The passphrase and vault on the same host do not protect against a
  compromised host or root attacker.
- A crash after decrypt leaves a plaintext key. Check `validator-key status`
  after an unclean shutdown and re-encrypt when the node is stopped.
- The vault is not part of the CometBFT key format and does not change the
  consensus protocol. D9 still decides the production signer model.

## Custody drill

`scripts/ops/test-key-custody-drill.sh` runs the operator path end to end on a
disposable local node:

1. start the node and reach height 3;
2. stop it, encrypt the key with `--remove-plaintext`;
3. verify `validator-key status` reports `encrypted-vault`;
4. verify `svc-node start` refuses a vault-only start;
5. decrypt, compare the key SHA-256 with the original, restore it;
6. restart and reach a higher height.

Evidence: `docs/evidence/2026-12-09-custody-drill/`. This proves the current
Linux operator path, not an HSM, remote signer or Windows ACL policy.

## Remaining gaps and required decisions

- **No tested HSM, TPM or remote signer.** The validator key is a plaintext JSON
  file protected by OS permissions and disk encryption. A remote socket signer
  is supported by CometBFT and detected by status, but it has not been deployed
  or tested here. D9 must choose the production signer model.
- **Encrypted at rest is operator-assisted, not native.** The opt-in vault
  protects a stopped node, but CometBFT still reads a plaintext JSON key while
  running. There is no tested remote signer, HSM or transparent encrypted
  `FilePV`. D9 must choose the production model.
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
