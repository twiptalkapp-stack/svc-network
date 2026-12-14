# Evidence verifier chain binding

Date: 2026-12-14. Branch: `fix/verify-evidence-identity-2026-12-14`.
Evidence class: `REPO`.

## Gap

`verify_evidence.py` is the checker that decides whether a multihost evidence
file supports the P2 claim (independent operators, one chain, one genesis). It
enforced host separation, loopback, clock skew, key isolation and criterion
presence, but the chain binding was optional:

```python
network_hash = str((evidence.get("network") or {}).get("genesis_sha256", ""))
if network_hash and genesis_hashes:          # skipped entirely when absent
    need(network_hash in genesis_hashes, ...)
```

`network.chain_id` and `network.network_id` were never read, and nothing
compared a host's recorded public identity to the network. An evidence file
that omitted the network block, or whose hosts reported a different chain,
could pass every remaining check.

## Change

| Requirement | Before | After |
|---|---|---|
| `network.chain_id` present | ignored | required |
| `network.network_id` present | ignored | required |
| `network.genesis_sha256` present and well formed | optional | required |
| genesis hash equals each host's `genesis.json` upload | only if the field existed | always |
| every host `identity.chain_id` equals `network.chain_id` | not checked | required |
| every host `identity.network_id` equals `network.network_id` | not checked | required |

The harness already emits all of these fields (`network` block, per-host
`identity` from `svc-node identity`), so no harness change was needed. The
harness test fixture was updated to include them, which is itself a check that
the fixture matches what the harness produces.

## Tests

Six new cases in `scripts/multihost/test_verify_evidence.py`: missing chain ID,
missing network ID, missing genesis hash, genesis hash mismatch, host identity
mismatch, host identity missing. Reverting the verifier change fails five of
them (`checks.txt`, section 2).

The verifier tests were not previously run in CI; they are now a step in
`.github/workflows/devnet.yml` next to the harness diagnostics tests.

## No previously passing artifact is invalidated

No committed evidence file passes `verify()` today, so requiring more fields
cannot retract a prior acceptance:

| Artifact | Before | After |
|---|---|---|
| `docs/evidence/2026-12-09-vm-testnet/evidence.json` | 18 problems | 19 problems |
| `docs/evidence/2026-12-09-multihost-orchestration/evidence.json` | 8 problems | 8 problems |

## Non-claims

- This does not produce P2 evidence. It makes the checker stricter for the run
  that will eventually produce it.
- `REPO` evidence only. P2 remains BLOCKED on real independent operators.
