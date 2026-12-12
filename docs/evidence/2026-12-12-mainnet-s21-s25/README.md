# Mainnet S21-S25 evidence

Date: 2026-12-12
Repository: `twiptalkapp-stack/svc-network`
Branch: `followup/initchain-binding` (PR #59)
Final code head: `282dac943f4387828863bb52e0b0a9343e7c9f8e`
Pushed exact head: `45eeb9c7758214fbefcfe2196d9599357526a712`
Go: `go1.26.12 linux/amd64`

This directory records the minimum safe software work for S21-S25. It does not
merge, deploy, generate a production genesis, access production secrets, sign a
release, activate governance or authorize mainnet.

## Scope

| Gate | Status | Implementation |
|---|---|---|
| S21 mainnet runnable profile/start path | VERIFIED | `786e14c`; `start` and `abci` require `--ack-mainnet` plus a pinned manifest digest, remote signer checks, genesis sidecar and manifest binding |
| S22 deterministic mainnet genesis builder | VERIFIED | `786e14c`; `mainnet build-genesis` requires the pinned digest, writes genesis plus SHA-256 sidecar; `verify-genesis` binds it |
| S23 fee/spam-resistance enforcement | VERIFIED | `786e14c`; mainnet fee policy, treasury credit, claim-fee withholding and below-minimum rejection |
| S24 consensus-parameter binding | VERIFIED | `786e14c`; effective consensus params bound into digest, genesis and start checks |
| S25 exact-head evidence and independent review | VERIFIED | PR #59 exact head `45eeb9c`; devnet `49001974157`, simulation `49001976307`, launch `49001978643`, ops `49001981015`, Windows `49001983196`; 19/19 check-runs success; three independent reviews APPROVE |

Follow-up commits after the implementation:

- `786e14c` — implementation head; independent review APPROVE with Low follow-ups.
- `bbbac5c` — test/comment follow-ups plus `InitChain` `InitialHeight == 1` gate; independent review APPROVE.
- `282dac9` — pins the duplicate-key gate and clarifies the refund comment; independent review APPROVE.

## Independent reviews

All reviews used fresh-context reviewer conversations and read-only instructions.
The reviewer reports are actual files, not reconstructed summaries.

| Head | Report | Recommendation | Reviewer conversation |
|---|---|---|---|
| `786e14c` | `REVIEW-786e14c.md` | APPROVE; F-01/F-02/F-03 Low, F-04..F-08 Informational | `df475142-4720-4438-bb17-44b468591681` |
| `bbbac5c` | `REVIEW-bbbac5c.md` | APPROVE; R-01 Low residual | `cc17da72-5ada-4924-8f05-c135c4bfe558` |
| `282dac9` | `REVIEW-282dac9.md` | APPROVE; test/comment-only | `1176fb85-6405-48f8-8d09-bc31177b2f1c` |

The earlier PR #58 reviews remain unchanged: `00a6ce1` requested changes,
`53bbe97` approved the fixes, and `a7f77e5` approved the N-3 InitChain binding.
Those reports are under `docs/evidence/2026-12-12-independent-review/` and
`docs/evidence/2026-12-12-initchain-binding/`. Reviewer conversation IDs and
context-separation notes are in `REVIEW-METADATA.txt`. The consolidated verdict
and blocker list are in `S25-CLOSEOUT.md`.

## Local verification at `282dac9`

| Command | Result | Log |
|---|---|---|
| `cd node && go vet ./...` | PASS | `logs/go-vet.txt` |
| `cd node && go test ./... -count=1` | PASS | `logs/go-test.txt` |
| `cd node && go test -race ./... -count=1` | PASS | `logs/go-race.txt` |
| Focused mainnet/start/fee/InitChain tests | PASS | `logs/focused.txt` |
| Deterministic PoS and adversarial simulation | PASS | `sim/simulation.txt` |
| Ten fuzz targets, 2s each | PASS | `sim/fuzz-*.txt`, `sim/fuzz-seeds.txt` |

`logs/environment.txt` and `sim/environment.txt` record the exact head and Go
version. `sim/SHA256SUMS` records the simulation artifacts.

## Exact-head CI

PR #59 exact head `45eeb9c` passed devnet, simulation, launch-simulation,
ops-alerts and Windows workflows: 19/19 check-runs success. Its code tree is
identical to `282dac9`; the only difference is the final docs/evidence commit.
No separate remote run exists for the intermediate heads `bbbac5c`, `786e14c`,
`a7f77e5`, `d3856de` or `60ad3b1`; they are ancestors of the tested head.
Historical PR #58 and integration records are in
`pr-and-workflow-verification.md`.

PR #43 remains a separate Windows preview at `c0265f4`; it is not mixed into
the protocol release candidate without an explicit scope decision.

## Release boundary

This evidence supports a software candidate only. It does not close founder
decisions (chain identity, allocations, validator identities, D1/D6 values,
activation authorization), physical custody, external audit, branch protection,
signed release, production monitoring or deployment. Mainnet remains NO-GO.
