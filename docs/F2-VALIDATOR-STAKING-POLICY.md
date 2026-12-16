# F2 validator and staking policy: settled principles and open parameters

Date: 2026-12-16
Status: authoritative for F2 policy. The register remains authoritative for the
gate's status and denominator; this document is authoritative for what is
settled and what is not.
Every decision below was approved by the founder on 2026-12-16 and is recorded
in `docs/evidence/2026-12-16-founder-*/DECISION.md`.

**No numeric value in this document is approved.** Where a parameter appears
with a value, that value is either a code placeholder or a technical default
that has not been accepted as economic policy.

## Part A - settled principles

These do not change without a new founder decision.

| # | Principle | Decision record |
|---|---|---|
| A1 | The initial four validators are controlled by four independent operators with separate ownership and operational control. Four nodes under one organisation do not satisfy the requirement. | `...-f2-four-independent-operators/` |
| A2 | No geographic distribution quota. Validators may come from anywhere; no minimum number of countries or regions and no per-location cap. Geography is not a gate. | `...-f2-no-geographic-quota/` |
| A3 | Validator admission is permissionless on published, objective technical and economic requirements. No discretionary allowlist and no founder veto. | `...-f2-permissionless-admission/` |
| A4 | Every validator faces the same published bond requirement. No founder, insider or other special discount. The amount is pending evidence-based review. | `...-f2-uniform-bond/` |
| A5 | Validator rewards come only from the existing 6,500,000,000 SVC participation allocation. No additional minting and no supply expansion. | `...-f2-rewards-from-participation/` |
| A6 | The same published reward rules apply to every eligible validator. | `...-f2-rewards-from-participation/` |
| A7 | Slashing is transparent, deterministic, protocol-defined, proportionate, publicly documented and applied equally. Provable misconduct such as double-signing may incur defined penalties; prolonged downtime may incur proportionate penalties under specified rules. No discretionary founder intervention and no selective exemption. | `...-f2-deterministic-penalties/` |
| A8 | All validators follow the same published, protocol-defined unbonding period. The duration is pending security and liquidity analysis. | `...-f2-uniform-unbonding/` |
| A9 | Delegation is permissionless. Delegators retain ownership of the delegated tokens, and rewards and slashing follow transparent, deterministic, published rules. | `...-f2-permissionless-delegation/` |
| A10 | Delegators may switch validators or undelegate at any time, subject only to the published unbonding period and objective protocol security rules. No discretionary permission and no founder or administrator approval. | `...-f2-delegator-exit-rights/` |
| A11 | Validators set their own commission. It is publicly visible before delegation, with no hidden deductions, and changes are announced in advance under a common published rule applied to every validator. | `...-f2-commission-disclosure/` |
| A12 | There is no permanent maximum validator count. The set is open-ended, and no hard-coded permanent cap or discretionary admission may be introduced. | `...-f2-no-validator-cap/` |
| A13 | D12 stands as approved: a bounded, deterministic epoch schedule, a timelock, and pause-only authority. The numeric schedule and the release conditions remain unresolved, and no participation unlock may occur without the separate approvals they require. | `docs/DECISION-REGISTER.md` D12 |

## Part B - open parameters

The exact names below are the fields in `ledger.StakingParams` and
`mainnet.ConsensusParams`; they are what the code actually reads. "Unset" means
the manifest template holds `0` or a `REQUIRED_` token, so a production manifest
cannot be built until a value is supplied.

### B1. Numeric decisions

| Parameter | Current value / status | Why it is needed | Evidence or analysis required | Depends on | Founder decision |
|---|---|---|---|---|---|
| `MinSelfBond` | `REQUIRED_MIN_SELF_BOND` placeholder | The uniform bond of A4; also the Sybil cost floor | Staking economics review: capital needed for >1/3 and >2/3 with the approved validator count (`scripts/mainnet/quorum_cost.py`) | F2 numbers; treasury policy | Yes |
| `MinDelegation` | `REQUIRED_MIN_DELEGATION` placeholder | Prevents dust delegation spam | Economics review with the delegation policy of A9/A10 | `MinSelfBond` | Yes |
| `MaxValidators` | `0` (unset); A12 forbids a permanent cap | Active-set sizing for consensus and bandwidth | Consensus and validator-set study; must not become a permanent ceiling | Consensus design | Yes, if any value is used |
| `MinCommissionBps` | `0` (unset) | Lower bound on commission, if any | Commission review; A11 forbids inventing a cap | `MaxCommissionBps` | Yes, if a bound is imposed |
| `MaxCommissionBps` | `0` (unset) | Upper bound on commission, if any | Commission review; A11 forbids inventing a cap | `MinCommissionBps` | Yes, if a bound is imposed |
| `EpochBlocks` | `0` (unset) | The D12 bounded deterministic epoch schedule | Schedule design plus simulation of reward and slashing timing | D12 numeric schedule | Yes |
| `UnbondingSeconds` | `0` (unset) | The single unbonding period of A8 | Security and liquidity analysis: slashing exposure window versus delegator liquidity | A7, A8 | Yes |
| `PowerScale` | `REQUIRED_POWER_SCALE` placeholder | Converts stake to voting power without overflow | Technical derivation from `MaxSupply`; needs review, not a preference | Supply constants | Yes (economic consequence) |
| `SlashDoubleSignBps` | `0` (unset) | Defined penalty for double-signing (A7) | Security review: cost of an attack versus the harm | `MinSelfBond` | Yes |
| `SlashDowntimeBps` | `0` (unset) | Proportionate downtime penalty (A7) | Security review with the downtime definition | `DowntimeWindowBlocks` | Yes |
| `JailSeconds` | `0` (unset) | How long a penalised validator stays jailed | Security review | `SlashDowntimeBps` | Yes |
| `DowntimeWindowBlocks` | `0` (unset) | Window over which downtime is measured | Security review | Consensus block time | Yes |
| `MaxDowntimeBlocks` | `0` (unset) | Missed blocks that trigger a penalty | Security review | `DowntimeWindowBlocks` | Yes |
| `SlashDestination` | `REQUIRED_burn_or_treasury_address` placeholder | Where slashed stake goes: burn or treasury | Treasury policy plus supply accounting | Treasury custody policy | Yes |
| `EvidenceMaxAgeSeconds` | `0` (unset) | How long evidence can be submitted | Security review; must be at least the unbonding window | `UnbondingSeconds` | Yes |
| `FeePolicy.MinFee` | `REQUIRED_MIN_FEE` placeholder | Fee floor and spam resistance | Economic review; D6 | Governance parameters | Yes |
| Reward rate and schedule | No staking field; D5 policy | How the 6.5B participation allocation is paid out | Economic review plus the D12 bounded schedule | D12, `EpochBlocks` | Yes |

### B2. Technical parameters with defaults, requiring production sign-off

These are consensus-level values with working defaults in
`mainnet.DefaultConsensusParams()`, validated in `ConsensusParams.Validate()`.
They are not economic policy, but the production values must be reviewed and
accepted before genesis.

| Parameter | Default | Constraint in code |
|---|---|---|
| `BlockMaxBytes` | 22,020,096 | 1 MiB to 32 MiB |
| `BlockMaxGas` | -1 | -1 or positive |
| `EvidenceMaxAgeNumBlocks` | 100,000 | positive, at most 10,000,000 |
| `EvidenceMaxAgeDurationSeconds` | 172,800 | 1 h to 7 d |
| `EvidenceMaxBytes` | 1,048,576 | 1 to 4 MiB |
| `ValidatorPubKeyTypes` | `[ed25519]` | exactly `[ed25519]` in this release |
| `VoteExtensionsEnableHeight` | 0 | must be 0 in this release |

### B3. Implementation and evidence, not parameters

| Item | Why it is open | What closes it |
|---|---|---|
| Four real independent operators (A1) | Policy exists; no operators exist | Named operators, identities, infrastructure separation, P2 attestations |
| Commission disclosure and advance notice (A11) | Not implemented | Protocol rule plus tests showing disclosure before delegation and a change notice |
| Open-ended validator set mechanics (A12) | Consensus design question | Design note showing how the set is bounded per epoch without a permanent cap |
| Delegation, switching and undelegation flows (A9, A10) | Not verified end to end | Tests covering delegate, redelegate, undelegate and the unbonding wait |
| Slashing evidence handling (A7) | Values open and path unverified | Tests for double-sign and downtime evidence with the approved values |
| Quorum and economic assumptions | ADV-004 needs approved numbers | `scripts/mainnet/quorum_cost.py` output once `MinSelfBond` and the validator count are approved |

## What this document does not do

It does not set a value, build a genesis, generate keys, sign, deploy or launch.
It does not change code. It records the founder's policy and lists, by exact
name, what still needs a number and why.
