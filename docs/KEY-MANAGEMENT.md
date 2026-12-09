# Validator key management

This package never generates, stores, packages or transmits validator private
keys. Builds and archives contain no keys. Keep it that way.

## Rules

1. **Never commit keys.** `priv_validator_key.json`, `node_key.json`,
   `*.pem`, `*.key`, keyrings and `.env` files are excluded by `.gitignore`
   and by the default backup mode.
2. **Never package keys.** Do not add key files to a build artifact, zip or
   release asset.
3. **Generate locally.** Create validator and node keys on the validator host,
   using the official SVC node tooling, after the node binary is verified.
4. **Restrict access.** Store key material on an encrypted volume. Limit file
   permissions to the service account that runs the node.
5. **Back up offline.** Use `svc-validator backup --include-secrets` only when
   you can move the result to encrypted offline storage. The default backup
   excludes keys.

## Generating keys locally (guidance)

The exact key-generation command depends on the official SVC validator node,
which is not part of this repository. Use the node's documented command, for
example:

```powershell
# Illustrative only - use the command published with the official node.
& "C:\Program Files\SVC\node\svc-node.exe" keys add validator --home "C:\ProgramData\SVC\svc-validator\testnet\data"
```

Verify the node binary hash and the documented command before running it. Do
not copy keys between testnet and mainnet hosts. Each network uses distinct
keys and distinct data directories.

## What the supervisor protects

- The node home must live inside the per-network profile root.
- A testnet profile cannot be started against a mainnet data directory.
- Backups exclude key files unless `--include-secrets` is passed explicitly.
- The build never runs key generation and never reads key files.

## Incident response

If a key may have leaked:

1. Stop the validator: `svc-validator stop --profile <net>`.
2. Treat the key as compromised and rotate per the official SVC process.
3. Remove the exposed file from any local copy and from git history if it was
   committed (rewrite history and force-push only with explicit approval).
4. Review access logs on the host.
