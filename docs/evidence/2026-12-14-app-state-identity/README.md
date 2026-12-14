# App state identity refusal

Date: 2026-12-14. Branch: `fix/app-state-identity-2026-12-14`.
Evidence class: `REPO`.

## Gap

`App.InitChain` runs only when the state is empty (`state.Height == 0`). After
the first block, nothing compared the persisted app state to the genesis the
node was starting with. A home assembled from a restored backup, or a home whose
genesis was replaced after the first run, would therefore start and apply new
blocks to state that belongs to a different chain.

The start gate already compared the genesis document, the mainnet manifest, the
SHA-256 sidecar and the home metadata. The one persisted artifact it never read
was `data/svc-app-state.json`.

## Change

`verifyAppStateIdentity` runs inside `loadStartInputs`, so `start`, `abci` and
`start --check-only` all use it.

| Condition | Result |
|---|---|
| no app state file | start proceeds (fresh chain) |
| state matches genesis chain ID, network ID and profile | start proceeds |
| state exists with a different chain ID, network ID or profile | `refuse to start: app state belongs to chain ... but this home is ...` |
| state file unreadable or invalid | `refuse to start: app state ... is unreadable: ...` |

The state is loaded through `ledger.LoadState`, so schema version, unknown
fields and ledger invariants are enforced before the identity comparison.

## Tests

| Test | Property |
|---|---|
| `TestStartAcceptsAppStateFromTheSameChain` | a matching state does not block a rehearsal |
| `TestStartRejectsForeignAppState` | chain ID and network ID mismatches are refused |
| `TestStartRejectsUnreadableAppState` | a corrupt state file is refused, not ignored |

Negative case: removing the call makes the foreign-state subtests accept with
`<nil>` (`checks.txt`, section 2).

## Scope note

A restored *devnet* state dropped into a mainnet home is refused one layer
earlier by the ledger's profile invariants (`mainnet chain_id "svc-local-..."
looks like a local, devnet or testnet identity`). This change covers the
well-formed-but-foreign case — another mainnet chain, another network ID — that
only an explicit identity comparison can catch.

## Non-claims

- No gate closed. This is one more refusal in the existing start gate.
- O1 and F6 remain BLOCKED; no production state, genesis or key is involved.
