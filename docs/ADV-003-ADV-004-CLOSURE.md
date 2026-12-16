# ADV-003 and ADV-004: what they are, what was measured, what is left

Date: 2026-12-15
Sources of truth: `docs/MAINNET-BLOCKER-REGISTER.md` (denominators and
non-software status), `docs/MAINNET-GO-GATE-CHECKLIST.md` (S01-S25 evidence),
`docs/MAINNET-LAUNCH-MINIMUM.md` (scope), and
`docs/evidence/2026-12-15-founder-launch-policy-clarification/DECISION.md`
(`F-POLICY-2026-12-15-LAUNCH`: "an unresolved critical defect or unverified
essential control stays a hard blocker").

## 1. Classification

| Finding | Hard blocker? | Why | Which gate carries it |
|---|---|---|---|
| ADV-003 resource exhaustion | **Yes**, as an unverified essential control | Liveness and memory are consensus-availability properties. The policy does not allow a low-severity label to waive an essential control. | **O1**. A load test on real infrastructure and the operator decision that mempool and block caps are the intended control are exactly O1's public-testnet drill. |
| ADV-004 Sybil economics | **Yes**, as an unverified essential control | Validator-set capture and self-bond funding decide whether stake-based Sybil resistance holds. | **F2** (numbers, identities, self-bond funding) and **P2** (independent owners). |

Neither is a new gate. Both were missing from S01-S25 and from the 12-item
non-software list, which is why they read as "extra". They are the unverified
halves of O1 and of F2+P2, so counting them as new rows would double count and
adding them to S01-S25 would misreport software completeness. The denominator
stays 25 software + 12 pre-launch non-software + E1 post-launch.

What was wrong before was not the classification but the silence: the ledger did
not say which hard gate absorbs each finding. This document and the matrix now
say it, and the adversarial verdict still reports `mainnet_ready: false` because
the tool cannot tell an absorbed gap from an open one.

## 2. ADV-003 threat model

| Element | Detail |
|---|---|
| Attacker capability | Reach a node's RPC or P2P port; send many connections, many requests, or over-size bodies |
| Target | Node memory, CPU, and the chain's ability to keep producing blocks |
| Existing controls | `mempool.size=1000`, `mempool.max_txs_bytes=8 MiB`, `mempool.max_tx_bytes=64 KiB` written by `home.initConfig` and enforced at mainnet start by `home.CheckMainnetMempoolLimits`; RPC bound to loopback with empty CORS (ADV-002); block size cap from consensus parameters |
| Not present | Per-peer request accounting in the ABCI application |
| Residual after the measurement below | Cap saturation on a fast-committing devnet, and all real-infrastructure behaviour |

## 3. ADV-003 acceptance criteria and measurement

The devnet harness check `C17_load_containment` (`scripts/devnet/run_devnet.py`)
runs two phases against four validators and a full node: a burst of 1,100 signed
transfers, then 1,800 replayed requests over 10 seconds, then 64 bodies of 1 MiB
and one transaction of 100 KiB.

| Criterion | Threshold | Measured (2026-12-15) | Result |
|---|---|---|---|
| Mempool never exceeds its cap | `n_txs <= mempool.size` at every 50 ms sample | cap 1000, max observed 1 | pass |
| One account holds at most one slot | <= 2 slots from a single sender | 1 | pass; 1,099 of 1,100 transfers refused with CheckTx code 3 |
| Liveness under sustained load | >= 3 blocks during the 10 s replay phase | 12 blocks | pass |
| Liveness during the burst | >= 1 block | 13 blocks | pass |
| Over-size transaction refused | JSON-RPC error naming the cap | `Tx too large. Max size is 65536, but got 102400` | pass |
| Oversize bodies refused | no HTTP 200 | 64/64 HTTP 400 | pass |
| Memory bounded | svc-node < 256 MiB, cometbft < 512 MiB growth | svc-node <= 2.6 MiB, cometbft <= 4.4 MiB | pass |
| Drain and recovery | mempool <= 5% of cap within 60 s, chain still advancing | 0 of 1000, advancing | pass |
| Admitted transfers commit | every admitted tx appears in state | 1 admitted, 12 committed across the run | pass |
| No node exits | all four alive | all four alive | pass |

Full result: `docs/evidence/2026-12-15-load-containment/devnet-load.json`.

**Why the cap cannot be filled from one account, and why that is the finding.**
`CheckTx` admits only the exact next nonce (`node/internal/ledger/tx.go`:
`tx.Nonce != want` is rejected). A single sender therefore holds at most one
mempool slot no matter how fast it sends: 1,099 of 1,100 transfers were refused
with code 3 while the chain kept committing. Saturating 1,000 slots needs 1,000
distinct funded accounts with a current nonce, which is an identity and funding
cost rather than a bandwidth cost. `mempool_cap_exercised` stays false, and C17
fails if one account ever holds more than two slots, so a regression in the
nonce rule is caught.

The residual is real but narrow: behaviour at a mempool saturated by many
funded identities, and all real-infrastructure behaviour, which belongs to O1.

## 4. ADV-004 threat model and exploit scenarios

| # | Scenario | Code behaviour | Test that shows it | Still needed |
|---|---|---|---|---|
| 1 | Many identities, each below the minimum self bond, to win slots cheaply | A candidate below `MinSelfBond` is not active | `TestActiveSetCannotExceedMaxValidators`, staking activation tests | The approved `MinSelfBond` value (F2) |
| 2 | One key occupying two validator slots | Duplicate operator rejected at manifest and genesis validation | `manifest.go` duplicate-operator checks; S07 | none |
| 3 | Double sign, then replay the evidence to slash twice | Slashed once; replay rejected; unbonding stake created before the infraction is not slashed | `TestUnbondingStakeIsSlashedForEvidence`, `TestUnbondingCreatedBeforeInfractionIsNotSlashed` | none |
| 4 | Accumulate 1/3 of power to halt, 2/3 to finalise conflicting blocks | BFT threshold; cost is 1/3 or 2/3 of bonded stake | `TestCommittedInvariantsRejectPowerAboveStake`, C4/C13 in the devnet harness | The approved stake distribution and validator count (F2) |
| 5 | One operator funds four validators from one treasury (A2 self-bonds), so "four validators" are one entity | Structurally possible; recorded as the A2 unique-operator blocker | `docs/evidence/2026-12-13-f2-decision-1-a2/A2-DESIGN-REVIEW.md` | Independent owners per validator (P2), and the F2 implementation authorization |
| 6 | Tombstoned validator returns to the active set after being slashed | Refused | `TestTombstonedValidatorCannotReturnToActiveSet` | none |

Scenarios 1, 4 and 5 are the ones that decide Sybil resistance, and each depends
on a founder value or a real operator. No numeric value is proposed here.

## 5. ADV-004 acceptance criteria

ADV-004 is closed when all of the following hold, and not before:

1. F2 records the approved `MinSelfBond`, `MinDelegation`, `MaxValidators`,
   slash fractions, unbonding period and validator identities.
2. P2 records at least four validators with independent owners and signed
   attestations, so the 1/3 and 2/3 quorum costs are not reachable by one party.
3. The quorum cost is computed from the approved genesis, not from a template:
   for the approved distribution, the stake needed to reach 1/3 and 2/3 is
   stated, and the A2 self-bond funding path is shown not to concentrate it.
   `scripts/mainnet/quorum_cost.py` does this arithmetic and
   `docs/F2-QUORUM-COST-WORKSHEET.md` is the one page that records it.
4. Someone other than the implementer reviews 1-3 and records the result.

Steps 1 and 2 are founder and operator actions. Step 3 is arithmetic on
approved values, so it can be produced in one session once 1 and 2 exist. Step 4
is the independent review; under the launch policy the external audit is
post-launch (`E1`), so a recorded fresh-context review is the pre-launch
substitute unless it finds a critical defect.

## 6. What this changes in the registers

- `docs/LAUNCH-BLOCKER-MATRIX.md`: ADV-003 and ADV-004 mapped to O1 and to
  F2+P2, with the evidence above.
- `docs/ADVERSARIAL-SECURITY.md`: the two rows now carry the measured evidence
  and the named residual instead of "none available".
- No denominator change, no gate closed, no severity downgraded.
