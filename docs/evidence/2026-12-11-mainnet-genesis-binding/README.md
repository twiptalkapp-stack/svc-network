# Mainnet genesis-to-manifest binding evidence

Date: 2026-12-11
Base: `main` at `421d4bbdde2d679444bb511deec1b95c84c1b094` (PR #51 merged)
Scope: verification only. No mainnet genesis, chain ID, key or activation was
created.

## What is checked

`mainnet.ValidateGenesisDoc` first applies the full mainnet manifest validator,
then requires the candidate genesis document to match the manifest:

- chain ID, network ID and genesis time;
- denom, decimals and max supply (`10,000,000,000` SVC, 8 decimals);
- the exact approved allocation set: treasury `500,000,000` liquid, founder
  `2,500,000,000` over 48 monthly tranches, other founders `500,000,000` over
  24 monthly tranches, participation `6,500,000,000` locked;
- staking state, including every parameter;
- genesis validator consensus addresses and powers derived from staking.

`svc-launcher` calls this check for a `mainnet` launch bundle after the manifest
and genesis hashes are verified. The offline command is:

```text
svc-node mainnet verify-genesis --manifest mainnet-manifest.json --genesis genesis.json
```

## Test run

Command:

```text
cd node
go test ./internal/mainnet -run TestValidateGenesisDocRejectsAllocationDrift -v -count=1
```

Output:

```text
=== RUN   TestValidateGenesisDocRejectsAllocationDrift
--- PASS: TestValidateGenesisDocRejectsAllocationDrift (0.00s)
PASS
ok      github.com/twiptalkapp-stack/svc-network/node/internal/mainnet  0.010s
```

The test changes one allocation address while keeping a valid checksum and
requires validation to fail. Other rejection paths share the same exact-match
code.

## Non-claims

This does not prove HSM custody, physical multi-host operation, public testnet
behaviour, governance, or a founder-approved mainnet genesis. Those remain
separate gates. Mainnet preparation stays fail-closed.
