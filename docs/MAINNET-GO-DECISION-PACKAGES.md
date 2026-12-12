# Mainnet GO decision packages

Status: decision support only. No option below is approved, implemented in
consensus or activated. These are the smallest founder decisions that block
otherwise-actionable software work. Values are proposals, not defaults.

## 1. Weak-subjectivity and checkpoint policy

### What the code already enforces

- `svc-node light verify` requires an explicit trusting period, trust
  numerator and denominator. There is no default.
- The trust level must be at least `1/3`; weaker values are rejected.
- The checkpoint file must match a pinned SHA-256, the genesis SHA-256, chain
  ID, height, block hash, app hash, validator-set hash and timestamp.
- A checkpoint fetched from the same RPC endpoint it protects is not treated
  as a trust anchor.
- Mainnet and public-testnet chain IDs are still rejected by this build.

### What is not decided

The code accepts any positive trusting period. It does not approve a period,
a maximum checkpoint age, a publisher key or a distribution channel. Those are
policy, not implementation details.

| Option | Advantages | Risks / costs |
|---|---|---|
| 14-day trusting period | Faster recovery after a bad checkpoint; shorter operator wait | Narrower safety margin; clients must refresh more often |
| 21-day trusting period, aligned with D4 unbonding | Standard conservative shape; unbonding covers the weak-subjectivity window | Requires unbonding >= 21 days and checkpoint distribution every few days |
| 28-day trusting period | Larger safety margin | Longer exposure to a bad checkpoint; slower client recovery |

**Proposed for review:** 21-day trusting period, aligned with a 21-day
unbonding period; checkpoint freshness no older than 7 days; at least two
independent publishers sign the checkpoint hash; clients pin the publisher
keys out of band.

**Decision required:** approve or change the trusting period, maximum
checkpoint age, publisher threshold and publisher custody. Until then the gate
is BLOCKED.

**Implementation after approval:** add a checkpoint policy object with required
freshness and publisher threshold, signed checkpoint verification, tests for
expired/stale checkpoints and wrong publisher keys, and a client bootstrap
fixture. No consensus change is needed.

## 2. Exact vesting-month rule

The approved design is 2.5B founder SVC over 48 monthly tranches and 500M
other-founder SVC over 24 monthly tranches. The code enforces the totals,
tranche counts and a 28-31 day cadence for mainnet manifests. It does not
choose the exact month rule.

| Option | Advantages | Risks / costs |
|---|---|---|
| Fixed 30-day intervals from genesis | Simple, deterministic, no calendar or leap-year logic; already used by devnet | 48 tranches = 1,440 days, about 21 days shorter than four calendar years |
| Calendar-month UTC, same day/time each month, clamp to month end | Matches ordinary "monthly" expectations; 48 tranches spans four calendar years | Needs calendar arithmetic, month-end handling and new schedule tests; changes claim timing and state hash |
| Fixed 28-day intervals | Simple and conservative | 48 tranches = 1,344 days, visibly shorter than four years; not recommended |

**Proposed for review:** fixed 30-day UTC intervals for v1, with the schedule
published as exact Unix timestamps at genesis. Choose calendar-month UTC only
if legal, investor or founder expectations require calendar alignment.

**Decision required:** choose one rule and confirm that the first tranche vests
at the end of month 1, with no cliff. Until then the gate is BLOCKED.

**Implementation after approval:** add a versioned month-rule field, compute
the full schedule deterministically, reject mixed rules, add boundary tests for
leap years and month ends if calendar mode is chosen, and record the rule in the
mainnet manifest and genesis hash.

## 3. Post-quantum signature scheme

Current state: Ed25519 for accounts, validator consensus keys and node identity.
No post-quantum code, vectors, benchmarks or HSM integration exists. This is an
assessment, not a claim that SVC is post-quantum ready.

| Option | Advantages | Costs / risks |
|---|---|---|
| Hybrid Ed25519 + ML-DSA-65 (FIPS 204) | Keeps classical security; adds a PQ path; can be versioned and benchmarked before activation | Public key about 1,984 bytes and signature about 3,373 bytes per hybrid key; wallet, address, transaction and consensus changes; HSM support immature |
| PQ-only ML-DSA-65 | Removes the classical dependency | No fallback if the PQ implementation is flawed; larger keys/signatures; address and tooling breakage; HSM availability uncertain |
| PQ-only SLH-DSA-SHA2-128s (FIPS 205) | Conservative hash-based assumption; small public key | Signatures around 7,856 bytes; high CPU and bandwidth cost; poor fit for every validator vote |
| Defer to a later fork | No immediate engineering cost | Long-lived founder, treasury and validator keys remain exposed; migration gets harder |

**Proposed for review:** hybrid Ed25519 + ML-DSA-65 for account and validator
signatures in a new versioned signature/address scheme. Keep the current
Ed25519 scheme for the first mainnet version, then migrate through an explicit
coordinated upgrade. Do not put PQ signatures in every CometBFT vote until
block-size and latency benchmarks are available.

**Decision required:** choose hybrid, PQ-only, defer or reject; approve the
migration stage and whether the first mainnet genesis includes a PQ
address/version field. Until then the gate is BLOCKED.

**Implementation after approval:** isolate signature and address derivation
behind interfaces, add a version byte, add isolated PQ verification vectors,
benchmark key/signature sizes and CPU, design validator key rotation, and
rehearse a coordinated upgrade. This is consensus- and address-breaking.

## 4. Governance activation values

The disabled ledger gate is implemented, but governance cannot be enabled
until the founder supplies every value below. No value is inferred.

| Required value | Why it matters |
|---|---|
| Proposal deposit and escrow refund/burn rule | Spam resistance and supply conservation |
| Voting period and timelock | Capture resistance and execution safety |
| Quorum, pass threshold and veto threshold | Legitimacy and minority protection |
| Voting-power snapshot rule | Flash-stake and vote-buying resistance |
| Governable parameter allowlist | Prevents arbitrary execution or treasury spending |
| Execution authority and guardian/veto role | Separation of powers |
| Treasury and participation spending controls | Custody and monetary policy |

**Decision required:** approve the full governance parameter set and execution
authority. Until then `governance.enabled=true` is rejected and every
governance transaction fails closed.

## 5. Activation package

Even after the above decisions, activation needs one explicit package:

- final chain ID, network ID, genesis time and genesis SHA-256;
- allocation addresses and custody;
- validator identities, operator separation and self-bond funding;
- seeds, persistent peers and checkpoint publishers;
- release trust keys, threshold and signed launch bundle;
- branch protection active and required checks green;
- physical multi-host and production-signer evidence;
- a written founder activation authorization.

No mainnet genesis, production secret, deployment or activation is created by
these decision packages.
