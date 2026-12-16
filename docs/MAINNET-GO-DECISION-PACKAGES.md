# Mainnet GO decision packages

Status: decision support only. No option below is approved, implemented in
consensus or activated. These are the smallest founder decisions that block
otherwise-actionable software work. Values are proposals, not defaults.

## 1. Weak-subjectivity and checkpoint policy

### What the code already enforces or requires

- `svc-node light verify` requires an explicit trusting period, trust
  numerator, trust denominator and checkpoint maximum age. There is no default.
- The trust level must be at least `1/3`; weaker values are rejected.
- The checkpoint must not be older than the configured maximum age and must not
  be created in the future. Freshness is checked before any RPC fetch.
- Optional publisher enforcement requires an explicit threshold and trusted
  publisher keys. Detached Ed25519 signatures must meet the threshold, use
  distinct trusted keys and verify over the canonical checkpoint hash.
- The checkpoint file must match a pinned SHA-256 and, when `--genesis` is
  supplied, the genesis SHA-256. It binds chain ID, height, block hash, app
  hash, validator-set hash and timestamp.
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

**Example proposal only; not approved:** 21-day trusting period, aligned with
a 21-day unbonding period; checkpoint freshness no older than 7 days; at least
two independent publishers sign the checkpoint hash; clients pin the publisher
keys out of band.

**Decision required:** approve or change the trusting period, maximum
checkpoint age, publisher threshold and publisher custody. Until then the gate
is BLOCKED.

**Implementation after approval:** the policy object, required freshness,
optional publisher threshold, signed checkpoint verification and
stale/wrong-publisher tests are implemented. Remaining work is to record the
approved values and publisher custody, then run a private-testnet bootstrap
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

**Approved and not open:** 2,500,000,000 founder SVC over 48 monthly tranches
with no cliff, and 500,000,000 other-founder SVC over 24 months. The cadence is
also decided: **APPROVED 2026-12-16, calendar-month UTC** (same day and time each
month, clamped to month end), recorded in
`docs/evidence/2026-12-16-founder-f4-cadence/DECISION.md`.

Fixed 30-day UTC is no longer an open option. It remains the behaviour of this
build and of the devnet until the manifest binds calendar-month UTC, so it is
documented above as the current implementation, not as a candidate.

**Remaining work, not a decision:** add a versioned cadence field to the
manifest, reject mixed cadences, bind the choice into the genesis hash, and
extend the boundary tests to the calendar-month cases (leap year, month end,
year boundary). Until that lands, F4 stays PREPARED.

**Implementation after approval:** `node/internal/vesting` now computes both
rules deterministically and has boundary tests for leap years, month ends and
year boundaries. It does not select a rule or change consensus. After approval,
add a versioned month-rule field, reject mixed rules, and record the rule in the
mainnet manifest and genesis hash.

## 3. Post-quantum signature scheme

Current state: Ed25519 for accounts, validator consensus keys and node identity.
`node/internal/pqc` now records the FIPS 203/204/205 algorithm identifiers and
exact encoded lengths with tests. It is not imported by consensus, ledger,
wallet, signer or address code. No PQ key generation, signing, verification,
vectors, benchmarks or HSM integration exists. This is an assessment plus
non-consensus groundwork, not a claim that SVC is post-quantum ready.

| Option | Advantages | Costs / risks |
|---|---|---|
| Hybrid Ed25519 + ML-DSA-65 (FIPS 204) | Keeps classical security; adds a PQ path; can be versioned and benchmarked before activation | Public key about 1,984 bytes and signature about 3,373 bytes per hybrid key; wallet, address, transaction and consensus changes; HSM support immature |
| PQ-only ML-DSA-65 | Removes the classical dependency | No fallback if the PQ implementation is flawed; larger keys/signatures; address and tooling breakage; HSM availability uncertain |
| PQ-only SLH-DSA-SHA2-128s (FIPS 205) | Conservative hash-based assumption; small public key | Signatures around 7,856 bytes; high CPU and bandwidth cost; poor fit for every validator vote |
| Defer to a later fork | No immediate engineering cost | Long-lived founder, treasury and validator keys remain exposed; migration gets harder |

**Example proposal only; not approved:** hybrid Ed25519 + ML-DSA-65 for account
and validator signatures in a new versioned signature/address scheme. Keep the
current Ed25519 scheme for the first mainnet version, then migrate through an
explicit coordinated upgrade. Do not put PQ signatures in every CometBFT vote
until block-size and latency benchmarks are available.

**Decision required:** choose hybrid, PQ-only, defer or reject; approve the
migration stage and whether the first mainnet genesis includes a PQ
address/version field. Until then the gate is BLOCKED.

**Implementation after approval:** isolate signature and address derivation
behind interfaces, add a version byte, add isolated PQ verification vectors,
benchmark key/signature sizes and CPU, design validator key rotation, and
rehearse a coordinated upgrade. The algorithm registry and size limits are
already isolated in `node/internal/pqc`; everything else is consensus- and
address-breaking. The full phased plan is in `docs/POST-QUANTUM-READINESS.md`.

## 4. Governance activation values

The ledger state, transaction, escrow, snapshot, tally and timelock path is
implemented behind an approval gate, but governance cannot be enabled until the
founder supplies every value below. No value is inferred. Genesis and state load
reject `enabled=true` unless the immutable build approval registry binds the
recorded decision ID to a canonical hash of the exact parameters and treasury
address.

| Required value | Why it matters |
|---|---|
| Proposal deposit and escrow refund/burn rule | Spam resistance and supply conservation. The current implementation applies one terminal rule to passed, rejected and vetoed proposals; a differentiated veto rule is not implemented. |
| Voting period and timelock | Capture resistance and execution safety |
| Quorum, pass threshold and veto threshold | Legitimacy and minority protection |
| Voting-power snapshot rule | Flash-stake and vote-buying resistance. The current implementation records bonded stake at proposal creation; changing the rule is code work, not a parameter. |
| Governable parameter allowlist | Prevents arbitrary execution or treasury spending |
| Execution authority and guardian/veto role | Separation of powers |
| Treasury and participation spending controls | Custody and monetary policy |

**Decision required:** approve the full governance parameter set and execution
authority. Until then `governance.enabled=true` is rejected, every governance
transaction fails closed, and the approval registry stays empty.

## 5. Activation package

Even after the above decisions, activation needs one explicit package:

- approved chain ID `svc-mainnet-1`, final network ID, genesis time and
  genesis SHA-256;
- allocation addresses and custody;
- validator identities, operator separation and self-bond funding;
- seeds, persistent peers and checkpoint publishers;
- release trust keys, threshold and signed launch bundle;
- branch protection active and required checks green;
- physical multi-host and production-signer evidence;
- a written founder activation authorization.

No mainnet genesis, production secret, deployment or activation is created by
these decision packages.
