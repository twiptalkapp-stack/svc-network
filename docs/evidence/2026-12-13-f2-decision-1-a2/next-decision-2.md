# F2 Decision 2 — initial validator count and self-bond budget

Status: **AWAITING FOUNDER DECISION. NOT APPROVED.**
This is a numeric/policy decision only. It authorizes no implementation, key,
address, genesis, signature, deployment or launch. A2 implementation is still
unauthorized and remains blocked on the conditions in `A2-DESIGN-REVIEW.md`.

- **Decision ID:** `F2-D2-2026-12-13` (proposed identifier; not yet recorded as
  approved).
- **Depends on:** `F2-D1-A2-2026-12-13` (A2 policy recorded).
- **Question:** how many initial validators, and therefore how much treasury
  self-bond budget, should Mainnet start with?

## Verified options

All values use 25,000,000 SVC (2,500,000,000,000,000 base units) per validator,
the recommended self-bond in `docs/F2-STAKING-DECISION-PACKAGE.md`. Treasury has
500,000,000 SVC. The optional 50,000,000 SVC reward pool is shown separately
because it is a separate founder decision.

| Initial validators | Self-bond budget | Treasury residual before reward pool | Treasury residual after 50M pool | One-fault quorum | Two-fault quorum |
|---:|---:|---:|---:|---:|---:|
| 4 | 100,000,000 SVC | 400,000,000 SVC | 350,000,000 SVC | 75.00% | 50.00% |
| 6 | 150,000,000 SVC | 350,000,000 SVC | 300,000,000 SVC | 83.33% | 66.67% |

Both options tolerate one fault. Neither tolerates two faults under equal stake:
6 validators leave exactly 66.67% after two faults, which is not greater than
the two-thirds quorum threshold. Seven equal validators would be needed for
two-fault tolerance; that is outside the approved working policy of "at least
four, target six."

## Verification against the implementation

Temporary test (not committed; deleted after capture):
`node/internal/ledger/f2_decision2_verify_test.go`, run with
`go test ./internal/ledger -run '^TestF2Decision2' -count=1 -v`.

Output (`f2-decision2-output.txt`):

```text
=== RUN   TestF2Decision2ValidatorCountAndBudget
    f2_decision2_verify_test.go:91: 4 validators: budget=100000000 SVC, treasury residual=400000000 SVC, total power=100000000, one-fault quorum=75.00%, two-fault quorum=50.00%
    f2_decision2_verify_test.go:91: 6 validators: budget=150000000 SVC, treasury residual=350000000 SVC, total power=150000000, one-fault quorum=83.33%, two-fault quorum=66.67%
    f2_decision2_verify_test.go:105: 4 validators: gross self-bond yield to treasury=25.00% APR; operator commission 5%=1.25%, 20%=5.00% APR on 25M
    f2_decision2_verify_test.go:105: 6 validators: gross self-bond yield to treasury=16.67% APR; operator commission 5%=0.83%, 20%=3.33% APR on 25M
--- PASS: TestF2Decision2ValidatorCountAndBudget (0.00s)
PASS
ok      github.com/twiptalkapp-stack/svc-network/node/internal/ledger   0.005s
```

The test also called `ValidateStakingGenesis` with four and six validators and
25M SVC each; both passed the ledger's genesis validation using the proposed
parameters. The manifest still rejects duplicate operators, so a real A2 set
requires unique operators plus the not-yet-implemented owner field.

## Assumptions checked

- `min_self_bond = 10,000,000 SVC`; the 25M SVC self-bond is above it.
- `min_delegation = 1,000 SVC`; no genesis delegation is assumed.
- `max_validators = 20` in the proposal (100 in the verification test); 4 and 6
  are below both.
- `power_scale = 1 SVC`; 25M SVC produces 25,000,000 consensus power.
- Total active power is 100,000,000 (4 validators) or 150,000,000 (6), far below
  CometBFT `MaxTotalVotingPower` (9,223,372,036,854,775,807 / 8 =
  1,152,921,504,606,846,975).
- Only the treasury allocation is liquid; A2 would debit treasury for the
  self-bond and keep treasury as owner. The four approved allocation totals and
  the 10B maximum supply are unchanged.
- The 50M reward pool is optional and separately unapproved. If funded, the
  treasury residual falls by 50M.
- The reward-pool yield is gross to treasury. Operator commission is 5–20% of
  that gross yield, i.e. about 0.83–5% annual on a 25M bond at four to six
  validators. Fees currently go to treasury, not the reward pool.

## Recommendation

**Recommend six initial validators at 25,000,000 SVC each: 150,000,000 SVC
self-bond budget, 350,000,000 SVC treasury residual before the optional 50M
reward pool (300,000,000 SVC after it).**

Reasons:

- Six is the approved operational drill target and gives more redundancy than
  four without changing the one-fault tolerance count.
- It remains a small, auditable initial set and leaves 350M SVC (70% of
  treasury) liquid before any reward pool.
- Four is the acceptable minimum if physical/operational capacity is not ready;
  it leaves 400M SVC liquid but has less redundancy.

This recommendation is not an approval. The founder must choose four or six (or
another count at or above four) and record the budget.

## What this decision does not decide

- Operator identities, operator addresses or consensus keys.
- Commission values (5–20% is a proposed range, not approved).
- Reward-pool size, duration, source or emission schedule.
- Slashing destination, treasury custody, operator accountability or
  replacement authority.
- Schema, migration or any A2 code change.
- Any production key, address, genesis, signature, deployment or launch.

## Exact founder action requested

Record one of:

- **D2-A:** four initial validators, 25M SVC self-bond each, 100M SVC budget.
- **D2-B:** six initial validators, 25M SVC self-bond each, 150M SVC budget.

Or state a different count at or above four and the per-validator self-bond.
No default is applied. F2 remains **BLOCKED** until this and the other
preconditions are approved.
