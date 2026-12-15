# Delegated founder decision register (2026-12-13)

Status: **DOCUMENTATION ONLY. NOT AN APPROVAL. NO GATE IS CLOSED.**

This bundle records the routine technical, design and operational choices that
ChatGPT (the AI assistant) made under an explicit delegation limited to routine
work, for the open founder items **F1, F2, F3, F5, F6, E2, O1** and for
**D12/A2**. It also records, in one place, every numeric economic value that is
still simulation-only and non-binding.

It exists so a reader can tell three things apart without guessing:

1. what this repository can prove by inspection (repo-verifiable work),
2. what can only be proven by real-world evidence (hardware, independent
   operators, external audit, public testnet, deployment), and
3. what requires an explicit founder authorization that has not been given.

## What is in this bundle

| File | Purpose |
|---|---|
| `DELEGATED-DECISION-REGISTER.md` | The per-item register: delegated routine choices with rationale, the founder-only items that were *not* delegated, and the evidence class of each. |
| `SIMULATION-ONLY-PARAMETERS.md` | Every numeric economic parameter, marked simulation-only and non-binding, including the provisional 25M self-bond, 1.25M slash, 21-day unbonding and 50M/24-month release pool. |
| `SHA256SUMS` | Checksums for the two documents above. |

## Delegation boundary (short form)

- **Delegated:** routine technical, design and operational choices that do not
  change monetary policy, custody authority, activation, or authorization.
- **Not delegated:** any economic value, allocation, address, custodian,
  threshold, signer set, genesis, signature, deployment, activation, Mainnet GO,
  or protocol/consensus change. Those remain founder-only.

## Non-claims

- This bundle does not approve any implementation, numeric value, address,
  custodian, signer, threshold, schedule, activation or launch.
- **D12 Option A** and **A2** are recorded here as **policy only**, not as
  implementation approvals.
- The provisional figures (25M self-bond, 1.25M slash, 21-day unbonding,
  50M/24-month release pool, and any other number) are **simulation-only and
  non-binding**.
- Documentation existing in the repository does **not** close any gate. F1, F2,
  F3, F5, F6, E2 and O1 remain **BLOCKED**.
- No production key, genesis, signature, release bundle, deployment, public
  endpoint, merge, protocol activation or Mainnet GO was produced or is claimed.

## Authoring note

This record was written by an AI agent (OpenHands) on behalf of the repository
owner. The delegated choices it records are technical/documentation choices. It
does not manufacture founder intent beyond the founder decisions already
recorded under `docs/evidence/2026-12-13-founder-*`.
