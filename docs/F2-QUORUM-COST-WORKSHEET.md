# F2 quorum-cost worksheet: arithmetic on approved values, no proposals

Date: 2026-12-15
Status: **blank by design.** Every number below is a founder decision that has
not been recorded. Nothing here suggests a value.

## Why this exists

ADV-004 (Sybil economics) closes only when the approved staking values imply a
quorum cost that one party cannot reach cheaply. That is arithmetic, not
judgement, but it can only be computed once F2 has numbers. This worksheet is
the one page that turns those numbers into a closure argument.

## Step 1: fill the approved values

| Parameter | Approved value | Recorded in |
|---|---|---|
| Number of active validators | | F2 decision |
| Voting power per validator | | F2 decision |
| `MinSelfBond` | | F2 decision |
| `MinDelegation` | | F2 decision |
| `MaxValidators` | | F2 decision |
| Double-sign slash fraction | | F2 decision |
| Downtime slash fraction | | F2 decision |
| Unbonding period | | F2 decision |
| Evidence max age | | F2 decision |

## Step 2: compute the cost

```
python3 scripts/mainnet/quorum_cost.py --genesis <approved-genesis.json> --json
python3 scripts/mainnet/quorum_cost.py --validator-stake <p> ... --min-self-bond <b>
```

The tool reports, with strict thresholds (>1/3 to halt, >2/3 to finalise
conflicting blocks):

| Output | Meaning |
|---|---|
| `stake_for_one_third_plus_one` | capital that can stop finality |
| `stake_for_two_thirds_plus_one` | capital that can finalise a conflicting chain |
| `validators_for_two_thirds` | how many of the approved validators that takes |
| `largest_share_bps` | whether one approved validator is already at a threshold |
| `min_bond_validators_for_two_thirds` | slots needed if every validator bonds only the minimum |

`min_bond_validators_for_two_thirds` assumes stake equals self bond. If
delegation is allowed, replace it with the approved delegation distribution
before using the number.

## Step 3: the A2 question

A2 would let the treasury fund validator self-bonds. Answer these, in order:

1. Does the approved design let one operator receive bonds for more than one
   validator? (`A2-DESIGN-REVIEW.md` says the current protocol cannot prevent
   this, which is why A2 is **not safe to implement now**.)
2. If yes, how many slots can one operator hold, and does that reach
   `validators_for_two_thirds`?
3. If it can, A2 must not be implemented until the review's preconditions are
   met. F2 can still close with independently funded self-bonds.

## Step 4: record the conclusion

Write the filled table and the tool output to
`docs/evidence/<date>-f2-quorum-cost/README.md` with a `SHA256SUMS`, then have
someone other than the implementer check the arithmetic. That review is the
ADV-004 closure evidence, unless it finds a critical defect, in which case the
defect becomes a hard gate.
