# Genesis hash pinning (F6) - 2026-12-13

Engineering evidence for the genesis artifact check operators run before a
launch.

## Gap

`verify-genesis` compared a candidate `genesis.json` with the manifest and
printed its SHA-256. It did not compare that hash with the hash the founder
publishes. Two consequences:

- An operator could not fail closed on a structurally valid but different
  genesis file. A file reformatted in transit, or replaced by one built from a
  different manifest that still validates, printed `ok` and a hash nobody
  checked.
- The F6 requirement "the exact genesis SHA-256 is published" had no matching
  verification step, so the published value was advisory.

## Change

| File | Change |
|---|---|
| `node/cmd/svc-node/mainnet_cmd.go` | `verify-genesis` accepts `--expect-sha256`. The value must be 64 hex characters and is compared case-insensitively with the computed file hash. A mismatch fails closed and prints both hashes. The flag is optional, so existing callers keep their behaviour. |
| `node/cmd/svc-node/mainnet_verify_genesis_test.go` | Pinned hash recorded as verified; unpinned run does not claim verification; wrong hash and malformed hashes fail. |
| `docs/MAINNET-MANIFEST.md`, `docs/MAINNET-LAUNCH.md`, `docs/MAINNET-BLOCKER-ACTION-PACKAGES.md` | Document the flag in the command reference, the operator launch step and the F6 steps. |

## Properties the tests pin

- With `--expect-sha256` equal to the file hash, the command prints
  `genesis_sha256_verified: true`.
- Without the flag, no verification is claimed.
- A wrong published hash and a malformed value both exit non-zero.
- The transcript also shows a file with one byte appended: it still passes the
  structural manifest comparison and fails only because of the pinned hash,
  which is the failure mode this flag exists to catch.

## Non-claims

- No production genesis, manifest, key or signature is created.
- The candidate manifest in `node/cmd/svc-node/testdata/` is built from test
  vectors. Its digest and genesis hash approve nothing.
- F6 remains BLOCKED: the Mainnet GO authorization, frozen manifest digest,
  production genesis, release signing, authorized hosts and independent
  deployment verification are founder and real-world items.
