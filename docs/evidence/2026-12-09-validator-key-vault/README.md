# Validator key vault evidence

Scope: private/local key custody. The key in this run was a synthetic,
disposable test value, not a real validator key. No key material or passphrase
is stored here.

- `encrypt.json`: `validator-key encrypt --remove-plaintext` result.
- `start-guard.err`: `svc-node start` refuses when only the vault exists.
- `decrypt.json`: decrypt to the original path.
- `tests.log`: unit tests for round trip, wrong passphrase, tampered KDF
  parameters, no-overwrite, short passphrase, start guard, encrypted status and
  public-field loading.
- `evidence.json`: machine-readable summary and SHA-256 values.

Limits: CometBFT reads a plaintext key while running. There is no tested remote
signer, HSM or transparent encrypted `FilePV`. D9 remains open.
