# Authorization statement tooling (F5) - 2026-12-13

Engineering evidence for the exact-bytes signing statement required by F5.

## Gap

`verify-authorization` verifies signatures over `svc-mainnet-authorization-v1\n<digest>`.
Until now the bytes existed only inside `mainnet.AuthorizationMessage`, so a
signer had to rebuild them by hand. The common ways to do that (`echo`,
copy/paste, editors) add a trailing newline or change line endings, and the
signature then fails verification for a reason unrelated to the key or the
decision. There was also no way to check the bytes two independent signers
would use.

## Change

| File | Change |
|---|---|
| `node/internal/mainnet/auth.go` | New `AuthorizationStatement(m)` returning the canonical digest and the exact statement bytes. It validates the manifest and reuses `Digest` and `AuthorizationMessage`, so the bytes cannot drift from the verifier. |
| `node/internal/mainnet/auth_test.go` | Statement equals the verification message; stable across calls; attached authorization does not change it; a manifest change does; nil and placeholder manifests fail closed. |
| `node/cmd/svc-node/mainnet_cmd.go` | New read-only `mainnet authorization-statement` subcommand printing digest, statement, `statement_sha256` and byte length. `--out` writes the bytes with `O_EXCL` and mode 0600 and refuses to overwrite. |
| `node/cmd/svc-node/mainnet_cmd_test.go` | Exact-bytes output, SHA-256 and byte-count agreement, one-shot file write, missing flag and placeholder template fail closed. Uses the checked-in candidate fixture `node/cmd/svc-node/testdata/authorization-manifest.json`. |
| `docs/MAINNET-MANIFEST.md`, `docs/MAINNET-BLOCKER-ACTION-PACKAGES.md` | Document the command, the byte-exact signing rule and the `statement_sha256` check in the F5 steps. |
| `node/internal/mainnet/auth.go` | New `VerifyAuthorizationReport` returning which trusted keys verified, which signature entries were unknown and which were invalid. `VerifyAuthorization` delegates to it, so the pass/fail behaviour is unchanged. |
| `node/internal/mainnet/auth_test.go` | Report lists the signers, lists an untrusted key id and an invalid signature, records the shortfall below threshold and returns no report without an envelope. |
| `node/cmd/svc-node/mainnet_cmd.go` | `verify-authorization` prints the report fields and still exits non-zero when the threshold is not met. |

## Properties the tests pin

- The printed statement is exactly `svc-mainnet-authorization-v1\n<digest>` with
  no trailing newline.
- `statement_sha256` is the SHA-256 of those exact bytes, so two signers can
  compare hashes before signing.
- The command creates no signature and reports `signature_created: false`.
- An attached authorization envelope does not change the statement, matching
  the verifier, which strips it before hashing.
- Writing twice to the same path fails instead of replacing a statement someone
  may already have signed.

## Ceremony report

`verify-authorization` previously printed only `ok`, `digest`, `threshold` and
`decision_id`. It now also prints `valid_keys`, `verified_key_ids`,
`unknown_key_ids` and `invalid_signature_key_ids`. A ceremony record therefore
shows which approved keys signed and which entries were rejected, while the exit
code still fails closed when the threshold is not met.

## Non-claims

- No founder key, signature, trust set, threshold, activation time or
  authorization artifact is created or approved.
- The fixture manifest is a candidate built from test vectors. It is not an
  approved manifest and its digest approves nothing.
- F5 remains BLOCKED: the trust set, signer identities and threshold, the
  activation statement and time, the signatures and the independent
  verification are founder and real-world items.
