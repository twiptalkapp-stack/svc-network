# Manifest digest pinning (F6) - 2026-12-13

Engineering evidence for the frozen-manifest half of the F6 check.

## Gap

F6 step 1 freezes the approved manifest and records its digest, and
`build-genesis` refuses to build without that digest. Verification had no such
pin. `verify-genesis` recomputed the manifest digest, printed it, and compared
only the genesis file with the manifest it was given. An operator who was handed
a different, internally consistent manifest and genesis pair saw `ok` with a
digest nobody compared with the frozen value, so the freeze step could be
bypassed at verification time.

## Change

| File | Change |
|---|---|
| `node/cmd/svc-node/mainnet_cmd.go` | `verify-genesis` accepts `--expect-digest`. Both `--expect-digest` and `--expect-sha256` are parsed by one helper that requires 64 hex characters and lowercases the value, so upper case input is accepted and malformed input fails closed. The digest is compared with the recomputed value and a mismatch prints both. `manifest_digest_verified` is set only when the pin was supplied and matched. |
| `node/cmd/svc-node/mainnet_verify_genesis_test.go` | Pinned digest recorded as verified; both pins together; unpinned run makes no claim; wrong and malformed digests rejected; upper case pins accepted. |
| `docs/MAINNET-MANIFEST.md`, `docs/MAINNET-LAUNCH.md`, `docs/MAINNET-BLOCKER-ACTION-PACKAGES.md` | Command reference, operator launch step and F6 steps. |

## Properties the tests pin

- Both pins matching produce `manifest_digest_verified: true` and
  `genesis_sha256_verified: true`.
- Either pin alone is enough to be checked; neither is set without the flag.
- A wrong digest fails with both values printed, and a malformed value fails
  before any file is read.
- The digest covers the canonical manifest without the signature fields, which
  is the same value founders sign and `build-genesis` requires.

## Non-claims

- No production manifest, genesis, key or signature is created.
- The fixture manifest is built from test vectors; its digest and genesis hash
  approve nothing.
- F6 remains BLOCKED: Mainnet GO authorization, the founder-frozen production
  digest, production genesis, release signing, authorized hosts and independent
  verification are founder and real-world items.
