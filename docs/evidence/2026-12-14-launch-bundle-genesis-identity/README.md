# Launch bundle genesis identity binding

Date: 2026-12-14. Branch: `fix/launch-bundle-genesis-identity-2026-12-14`.
Evidence class: `REPO`.

## Gap

`launch.VerifyBundle` checked the genesis file only against the SHA-256 recorded
in the bundle. For the `local-sim` profile the genesis was never parsed, so a
bundle whose `chain_id`/`network_id` was `svc-local-*` could carry a genesis
whose `chain_id` was `svc-mainnet-1` and still report `ok`. The same applied to
a testnet genesis or to a genesis whose `app_state.network_id` belonged to a
different network. Only a mainnet-profile bundle was bound to its manifest.

Reproduced before the fix: a bundle created by `CreateBundle` for
`svc-local-repro-1`, with `genesis.json` replaced by a document whose
`chain_id` and `app_state.chain_id`/`network_id` were `svc-mainnet-1` and the
bundle `genesis_sha256` re-pinned, verified successfully:

```
GAP CONFIRMED: bundle chain_id=svc-local-repro-1 verified with a genesis whose chain_id is svc-mainnet-1
```

The node would have refused to start later (`start` compares the genesis
`chain_id` with the home metadata), so this was not a path to running a mainnet
chain. It was a verification path that reported success for an artifact that
was not the network it claimed to be, which is the failure mode O1 has to rule
out for testnet configuration.

## Change

`verifyBundle` now loads the genesis after the hash check and calls
`checkGenesisIdentity` for every profile:

- genesis `chain_id` must equal the bundle `chain_id`;
- genesis `app_state.network_id` must equal the bundle `network_id`;
- a bundle whose profile is not `mainnet` must not carry a genesis whose
  `app_state.profile` is `mainnet`;
- a genesis the node cannot load fails closed.

`Verified` now reports `GenesisChainID` and `GenesisNetworkID`, and
`svc-launcher verify` prints them as `genesis_chain_id` and
`genesis_network_id` so an operator can compare the genesis identity with the
published network instead of trusting the bundle header.

Mainnet bundles still get the full manifest binding through
`mainnet.ValidateGenesisDoc`; that check is unchanged and now runs on the
already-loaded document.

## Properties the tests pin

- `TestBundleRejectsGenesisFromAnotherNetwork`: a `svc-local-*` bundle carrying
  an `svc-mainnet-1` genesis is rejected on `chain_id`.
- `TestBundleRejectsGenesisNetworkIDMismatch`: matching `chain_id` but a
  different `app_state.network_id` is rejected on `network_id`.
- `TestBundleRejectsMainnetGenesisProfile`: a `svc-local-*` genesis whose
  `app_state.profile` is `mainnet` is rejected.
- `TestBundleRejectsUnloadableGenesis`: a genesis the node cannot decode is
  rejected.
- `TestVerifyReportsGenesisIdentity`: a valid bundle reports genesis identity
  equal to the bundle identity.
- `TestBundleVerifyAndTamperRejection` and the prepare/signature/trust tests
  still pass unchanged.

The test fixture `makeBundle` now writes the genesis with `doc.SaveAs`, the
same encoder the CLI uses, because CometBFT reads 64-bit fields as strings and
`encoding/json` writes them as numbers.

## Verification

`checks.txt` records the focused regression tests, the package tests, `go vet`
and the full Go suite.

## Non-claims

- No gate is closed. O1 and F6 remain BLOCKED on founder authorization,
  approved testnet identity, authorized infrastructure and independent
  operators.
- This does not start, deploy or activate a testnet or Mainnet, and does not
  create production keys or genesis.
- The binding proves the genesis file belongs to the bundle identity. It does
  not prove the identity itself is approved; that is a founder decision.
