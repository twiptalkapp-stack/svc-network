# Verifier binary binding

Date: 2026-12-14. Branch: `fix/verifier-binary-binding-2026-12-14-v2`.
Evidence class: `REPO`.

## Gap

`scripts/multihost/verify_evidence.py` checked host separation, genesis identity,
key isolation, clocks and the H1-H12 criteria. It never looked at which
*binary* each host ran.

`H2_binaries` passing means the harness uploaded the three operator binaries and
their checksums matched on the host. That is a statement about the transfer, not
about the run: evidence could carry `H2_binaries: passed` while a host's upload
record showed a different `svc-node` digest, and the verifier would still accept
it. For a six-operator claim, "everyone ran the same build" is part of the claim.

## Change

| Rule | Before | After |
|---|---|---|
| Per-host upload record for `svc-node`, `svc-wallet`, `cometbft` | not checked | required |
| Digest well-formed | not checked | required, 64 lowercase hex |
| Same digest across hosts | not checked | required per binary |

The transfer digests are already produced by `svc_multihost.py`
(`put_public`/`upload_binaries` record `sha256` per upload), so no harness
change was needed and no evidence format changed.

## Tests

`scripts/multihost/test_verify_evidence.py` grew from 22 to 25 cases:

| Test | Asserts |
|---|---|
| `test_missing_binary_upload_fails` | a host without a `svc-node` upload record fails |
| `test_different_binary_build_fails` | one host on a different `svc-node` digest fails |
| `test_malformed_binary_hash_fails` | a non-hex digest fails |

The fixture now records the three binaries per host, and
`test_genesis_mismatch_fails` selects the transfer by host and label instead of
by list index, so adding transfers cannot silently retarget it.

Reverting the verifier change fails exactly the three new cases
(`checks.txt`, section 2).

## Compatibility

Both committed harness evidence files
(`2026-12-09-multihost-orchestration`, `2026-12-09-multihost-preflight`) already
carry `svc-node`, `svc-wallet` and `cometbft` uploads, and the new rule adds no
problem to either (`checks.txt`, section 3). They remain rejected as multi-host
claims for their existing reasons: they are single-machine orchestration runs.

## Non-claims

- `REPO` evidence only. The verifier can show that recorded evidence is
  self-consistent; it cannot show that six physical machines and six independent
  people were used. That stays a human attestation and an external gate.
- This does not close F2, O1 or any other gate.
