# Query answers name the chain they came from

Date: 2026-12-15. Branch: `feat/query-chain-identity-2026-12-15`.
Evidence class: `REPO`.

## Gap

`svc-node query balance --address <addr> --rpc tcp://<host>:27657` returns an
amount. Nothing in the answer says which chain produced it.

The wallet already prints a network banner beside every address (`docs/WALLET.md`,
active-network banner), and `svc-node tx` confirms the recipient before it signs. The query path had no equivalent: an operator who points
`--rpc` at the wrong host reads a treasury balance, an allocation or a validator
set that looks exactly like the right one. Addresses carry no checksum and no
network prefix, which is the residual risk F1-D3 records, so the chain identity
has to come from somewhere else.

## Change

`App.Query` funnels every answer through one `respond` closure. That closure now
merges two fields into the payload:

```go
func withChainIdentity(st *ledger.State, v any) (any, error) {
        // map payloads are merged by reflection, anything else is wrapped as "result"
        // a payload that carries a different chain_id or network_id is an error
}
```

- Every path (`/balance`, `/account`, `/allocation`, `/supply`, `/network`,
  `/staking`, `/staking/validator`, `/staking/delegations`,
  `/staking/unbonding`, `/staking/params`) gets the fields, including paths added
  later, because the stamp is in the shared closure.
- A payload that carries a *different* identity is refused with code 1 instead of
  being overwritten. That cannot happen in the current code, and if it ever does
  the answer is wrong rather than merely incomplete.
- Payloads that are typed maps (`SupplyView` returns `map[string]string`) are
  merged, not nested. Reflection copies values unchanged, so no number is
  round-tripped through `float64`.

The change is additive for JSON consumers: `scripts/devnet/run_devnet.py`,
`scripts/laptop/run-vm-testnet.py`, `scripts/ops/svc-monitor.py` and the Windows
collector read named keys and ignore the new ones.

## Tests

- `TestEveryQueryAnswerNamesTheChain`: seven query paths against a live app state
  each carry the state's `chain_id` and `network_id`.
- `TestQueryIdentityDisagreementIsRefused`: an agreeing payload passes, three
  disagreeing payloads (wrong chain id, wrong network id, non-string) are
  refused, and a typed map is merged with its fields intact.
- `go test ./...` clean; `scripts/devnet` and `scripts/ops` Python tests 43 OK.
- `checks.txt` section 4 is a live transcript from
  `scripts/laptop/test-local-bootstrap.sh`: four node homes, one genesis, blocks
  produced, then `query network`, `query supply` and `query balance` against a
  running node.

## Non-claims

- `REPO` evidence from a local single-host devnet, not a testnet or mainnet run.
- The identity is whatever the node's own state says. A node with a forged state
  file would report the forged identity; `LoadState` rejects such a file only
  when it breaks the committed invariants.
- This does not close the F1-D3 residual risk. The founder still owns the
  address-format decision; this only makes a query answer say which chain it
  describes.
