# Signer and key-custody hardening evidence — 2026-12-11

Scope: Go node module (`node/`) on one Linux x64 host. This is unit and race
test evidence, not HSM, remote-signer or physical-host evidence.

## Changes exercised

- `Guard.SignConsensus` verifies every signature returned by the `Signer`
  against the request's exact sign bytes and the configured public key before
  persisting or releasing it.
- `Guard.SignConsensus` verifies a stored signature before returning it after a
  retry, so a corrupted state file cannot inject a well-formed but invalid
  signature.
- `FileSigner.Close` zeroes the in-memory private key and refuses later use.
- `svc-node signer serve` closes the file signer on shutdown.
- `keys.LoadConsensus` rejects symlinks and non-regular key paths before
  reading the key.

## Result

`go vet ./...` and the signer, key and CLI tests exited 0. See
`environment.txt` for the exact git SHA, Go version and timestamp, each `*.txt`
for the command output and `EXIT=` line, and `SHA256SUMS` for the file binding.

## Non-claims

- No HSM, TPM, KMS or external remote-signer adapter was tested.
- The file signer remains devnet-only and holds a plaintext key in process
  memory while running. Zeroing is best-effort; Go may retain copies.
- No Windows ACL or physical-host test was run.
- No mainnet key, genesis, deployment or value-bearing transaction was created.
