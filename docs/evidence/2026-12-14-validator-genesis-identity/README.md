# Validator genesis identity binding

Date: 2026-12-14. Branch: `fix/validator-genesis-identity-2026-12-14`.
Evidence class: `REPO`.

## Gap

`svc-validator` is the Windows control plane an operator runs before the node
starts. Its `validate` step already rejected placeholders, a genesis hash
mismatch, wrong ports, a wrong `network`, a chain or network ID that names the
other profile, and a non-x64 binary.

It did not read the genesis document. A mainnet profile could pin a testnet
genesis file together with that file's own SHA-256 and pass `validate`, because
the hash and the identity both come from the same operator-edited config. The
chain ID cross-token guard only inspects the config strings, so
`chain_id = "svc-mainnet-1"` with a genesis whose internal `chain_id` is
`svc-testnet-1` validated clean. The node refuses at start, so this was not a
path to running the wrong chain, but the preflight reported success for a
cross-network artifact.

The same gap existed in the Go launcher until PR #73. This change closes the
parallel path in the supervisor.

## Change

- New `src/genesis.rs`: a strict, dependency-free reader for the top-level
  `chain_id` of a genesis document. It accepts the CometBFT shape, ignores
  nested `chain_id` keys, takes the last duplicate key (matching
  `encoding/json`), decodes string escapes, and rejects malformed documents,
  trailing data, control characters and excessive nesting instead of guessing.
- `ProfileConfig::validate` compares the genesis `chain_id` with
  `chain.chain_id` and reports `genesis.chain_id_mismatch`, or
  `genesis.chain_id_unreadable` when the document cannot be read. It runs only
  when the configured genesis file exists, so a missing file keeps its existing
  `genesis.missing` error.
- The devnet test fixture now uses its own genesis document, so the devnet
  positive test exercises the binding instead of reusing the testnet genesis.
- `docs/INSTALL-WINDOWS.md` and `docs/DEVNET.md` describe the new check.

## Properties the tests pin

| Test | Property |
|---|---|
| `reads_top_level_chain_id`, `reads_a_cometbft_shaped_document` | a real genesis shape is read |
| `ignores_nested_chain_id` | `app_state.chain_id` cannot shadow the top-level value |
| `last_duplicate_wins` | duplicate keys behave like `encoding/json` |
| `decodes_escapes` | `\u` and quoted escapes decode |
| `rejects_malformed_documents`, `rejects_excessive_nesting` | fail closed on ambiguity |
| `config::tests::rejects_genesis_from_another_network` | a testnet profile with a mainnet genesis fails with `genesis.chain_id_mismatch` |
| `config::tests::rejects_unreadable_genesis_identity` | a genesis without a readable `chain_id` fails with `genesis.chain_id_unreadable` |
| `config::tests::parses_valid_testnet`, `parses_valid_devnet` | matching genesis documents still validate |

The suite was run three times after the fixture fix to confirm the shared
temporary fixture directory no longer races.

## Non-claims

- No gate is closed. O1 and F6 remain BLOCKED on approved testnet identity,
  authorized infrastructure, independent operators, founder authorization and an
  explicit Mainnet GO.
- This does not start, deploy or activate any network, and creates no keys,
  genesis, signatures or funds.
- The check binds the document to the configured chain. It does not prove the
  configured chain is approved.
- The Rust crate is still dependency-free; no parser crate was added.
