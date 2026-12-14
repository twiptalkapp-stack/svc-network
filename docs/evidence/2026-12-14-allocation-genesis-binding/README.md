# Allocation preflight binds the genesis allowlist

Date: 2026-12-14
Evidence class: `REPO`
Gates: F1 (allocation addresses), E2 (artifact consistency)

## The gap

`F1-D3-2026-12-13` requires "independently verified allocation addresses": derive
each address from the approved public key, compare the full address with a second
person, and bind it to the genesis allowlist so the manifest and genesis agree
byte-for-byte.

The wallet tooling covered the first half. `svc-wallet allocation-preflight`
derived the four addresses, validated the totals and shapes, and could compare a
full address passed on the command line with `--expect-<id>-address`. It could
not compare the derivation with the genesis file that would actually fund those
addresses, and it printed no single value two independent operators could
compare. A preflight that agreed with itself therefore proved nothing about the
genesis.

## The change

- `--genesis FILE` loads the genesis, validates it with `genesis.Validate`,
  and requires the derived allocation set to match the genesis allocation
  allowlist by ID: same address, total, kind and tranche count. The genesis must
  fund no allocation the preflight does not derive. A mismatch exits non-zero
  and prints both full addresses with their display fingerprints. The output
  reports the genesis chain ID, network ID, profile and file SHA-256 under
  `genesis_binding`.
- `allocation_digest` is a sha256 over `id|address|total|kind|tranches` for the
  four allocations in sorted ID order (`ledger.AllocationSetDigest`). Two
  operators who derive independently compare this one value.

Neither value changes the address format, validation, consensus, genesis
validation or any protocol parameter.

## Demonstration

Four RFC 8032 public keys were derived, a devnet genesis was built with the
derived addresses, and the preflight was run against it:

```
$ svc-wallet allocation-preflight --treasury-public-key ... --genesis genesis.json
ok  rc=0
digest 0ef6fbdc3dd1054f9118ce44e8f69a420d056bc9e6e1febfcf2290a2d1b9af4e
{
 "chain_id": "svc-local-binding-demo",
 "network_id": "svc-local-binding-demo",
 "profile": "devnet",
 "matched_allocations": 4,
 "sha256": "f504d653744aae78cf1677549321be7d2306cda91df719c25b404c8d9fc6145f"
}
```

A second genesis with the treasury and founder addresses swapped is refused:

```
$ svc-wallet allocation-preflight ... --genesis genesis-swapped.json
svc-wallet: genesis binding: treasury address mismatch: genesis svc39f713d0...9d08
  (fingerprint 6674-ea42), derived svc21fe31df...ed4b (fingerprint abf1-25ff)
rc=1
```

## Tests

| Test | Location | What it protects |
|---|---|---|
| `TestAllocationPreflightBindsGenesisAllowlist` | `cmd/svc-wallet/main_test.go` | a matching genesis reports four bound allocations, its identity and its sha256, and a 64-hex digest |
| `TestAllocationPreflightRejectsGenesisAddressMismatch` | same | a swapped allocation address fails closed and names both fingerprints |
| `TestAllocationPreflightRejectsPartialGenesisBinding` | same | a preflight that derives fewer allocations than the genesis funds is refused |
| `TestAllocationSetDigestIsOrderIndependent` | `internal/ledger/allocation_digest_test.go` | the digest does not depend on slice order and is a hex sha256 |
| `TestAllocationSetDigestTracksAddressChanges` | same | an address change changes the digest |

```
$ go test ./cmd/svc-wallet ./internal/ledger -count=1
ok   .../cmd/svc-wallet
ok   .../internal/ledger
```

## What this does not prove

- It does not prove the public keys are the right keys. The digest and the
  binding compare what was derived; the founder-approved keys and named
  custodians are still F1 items.
- It does not approve a genesis, its chain ID, network ID, genesis time or
  hash, and it creates no production genesis.
- F1 stays **BLOCKED**: actual allocation addresses, named custodians, 2-of-3
  validation, network ID, genesis time and hash remain open. No count changed.
