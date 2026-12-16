# SVC Decision Register

Status: open items requiring founder approval. Nothing in this document is
activated in code. The local devnet uses fixed local-only values and must not be
read as a proposal for public parameters.

## Delegated routine decision register (2026-12-13)

A documentation-only register records the routine technical, design and
operational choices made under a narrow delegation for F1, F2, F3, F5, F6, E2,
O1 and D12/A2, with rationale:
`docs/evidence/2026-12-13-delegated-founder-decision-register/DELEGATED-DECISION-REGISTER.md`.
It also marks every numeric economic parameter as simulation-only and
non-binding:
`docs/evidence/2026-12-13-delegated-founder-decision-register/SIMULATION-ONLY-PARAMETERS.md`.

That register approves nothing. It preserves the policies below (chain ID
`svc-mainnet-1`, 10B cap with no inflation, rewards only from the 6.5B
participation allocation, treasury-owned bond principal, four allocation roles
with intended 2-of-3 treasury custody, governance disabled at launch, D12
zero-release default, pause-only authority, legacy `RewardPool` never silently
reclassified, and no unilateral admin minting). D12 Option A and A2 remain
policy only. No gate is closed by documentation.

Approved economics (founder direction, recorded here for traceability):

| Bucket | Amount (SVC) | Share | Genesis treatment |
|---|---:|---:|---|
| Maximum supply | 10,000,000,000 | 100% | fixed, no inflation assumed |
| Treasury | 500,000,000 | 5% | liquid at genesis |
| Founder | 2,500,000,000 | 25% | 48 monthly tranches, no cliff |
| Other founders | 500,000,000 | 5% | separate 24-month grants |
| Participation | 6,500,000,000 | 65% | locked, released for meaningful contribution |

Decimals: 8. Base unit: `asvc` (1 SVC = 100,000,000 asvc).
SVC is an independent, permissionless chain. Siviio must remain usable without
SVC, and Siviio must have no unilateral minting authority or price control.

Each item below lists the recommended option, alternatives and trade-offs, the
security implications, and the exact approval needed. Items marked **blocking**
prevent a public testnet or mainnet launch.

## Founder working policy approval (2026-12-13)

Decision ID `F-POLICY-2026-12-13`. The founder approved the working policy for
the seven blocked Mainnet hard blockers F1, F2, F3, F5, F6, E2 and O1. The exact
record is
`docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md`.

This is a policy approval only. It does not approve any numeric staking,
commission, slashing or unbonding parameter; any allocation address, custody
holder or custody arrangement; the genesis time; the signing threshold or
signer set; the activation time; any production key, genesis, signature,
release, deployment or launch; a testnet identity or operation; or an external
audit. Every one of the seven items remains **BLOCKED** until its remaining
founder decision and required evidence exist.

| ID | Approved working policy | Still not approved |
|---|---|---|
| F1 | Preserve `svc-mainnet-1` and the 500M/2.5B/500M/6.5B allocations; set genesis time only after final GO; separately and independently secured allocation custody with no single hot wallet controlling supply. F1 decision 1 (2026-12-13) approves four separate allocation addresses with independent custody as policy; F1 decision 2 (2026-12-13) approves four separate allocation wallets/custody authorities, with 2-of-3 treasury custody as intended policy; F1 decision 3 (2026-12-13) approves retaining the address format with off-chain safeguards; see below. | Actual public keys/addresses, named custodians/providers, 2-of-3 technical/security validation, independent human verification of the approved address safeguards (the wallet-side tooling exists), network ID, genesis time, genesis file/hash, full D7/D8 decision. |
| F2 | At least four independent initial validators; target six for the operational drill; permissionless participation with no arbitrary permanent validator cap; validate numeric staking/commission/slashing/unbonding parameters before separate founder approval. | All numeric parameters, validator identities, operator separation, self-bond funding source. |
| F3 | Governance disabled at launch; later activation requires separate explicit approval and a verifiable process; no unilateral Siviio admin control over treasury funds or minting. | Governance decision ID/authority/model, written launch decision, treasury/participation spending policy and authority. |
| F5 | Signed authorization binds chain ID, genesis hash, release hash and activation time; multi-party signing preferred. | Trust set, signer identities, threshold, exact activation statement, signatures and independent verification. |
| F6 | Production genesis and deployment only after all mandatory gates pass and explicit Mainnet GO authorization. | GO authorization, frozen manifest digest, production genesis, sidecar, signed release, deployment authorization, deployment evidence. |
| E2 | Signed reproducible release, independent verification and separate security review; implementer tests are not independent verification. | Release trust keys/threshold, signing ceremony, signed bundle, SBOM/checksums, independent rebuild/verification, separate security review. |
| O1 | Real public testnet with independent operators, monitoring, validator-failure drills and documented results before Mainnet activation. | Testnet identity/genesis/seeds, public-operation authorization, infrastructure/endpoints, drills and evidence. |

The policy approval does not change the fixed denominators or the status
counts: the non-software register remains 0 CLOSED, 5 PREPARED and 7 BLOCKED
pre-launch, plus 1 post-launch item (E1) under `F-POLICY-2026-12-15-LAUNCH`.

## F1 decision 1 - allocation addresses and custody policy (2026-12-13)

Decision ID `F1-D1-2026-12-13`. The founder approved F1 decision 1 as policy
only. The exact record is
`docs/evidence/2026-12-13-founder-f1-decision-1-policy/DECISION.md`.

Approved custody policy:

- Four separate allocation addresses, one for each allocation.
- Treasury: multi-party custody.
- Founder: separately controlled and protocol-vested.
- Other founders: separately controlled, with documented distribution
  authority.
- Participation: controlled by protocol distribution rules.
- No single hot wallet controls the supply.
- Preserve the exact allocations: 500,000,000 treasury, 2,500,000,000 founder,
  500,000,000 other founders and 6,500,000,000 participation SVC; total
  10,000,000,000 SVC.

This does not approve actual public keys or addresses, custody holders or
providers, a production ceremony, the genesis time, or production use. F1
remains **BLOCKED**.

The current address format is retained unchanged: `svc` plus the lowercase hex
of the first 20 bytes of `SHA-256(ed25519_public_key)`. It is
network-independent, has no per-network prefix and has no checksum. Validation
is shape-only, so a mistyped address can still be valid. The residual risk is
retained and was accepted by founder decision `F1-D3-2026-12-13` (Option A)
after the protocol review, with off-chain safeguards; see below. The risk is not
unresolved any more at the decision level, but it is not eliminated by the
encoding. No checksum, prefix or encoding change is approved.

## F1 decision 2 - allocation wallets and custody authorities (2026-12-13)

Decision ID `F1-D2-2026-12-13`. The founder approved F1 decision 2 as policy
only. The exact record is
`docs/evidence/2026-12-13-founder-f1-decision-2-policy/DECISION.md`.

Approved custody authorities:

- Four separate allocation wallets and custody authorities, one per allocation.
- Treasury 500,000,000 SVC: three independent custodians, with at least two
  approvals required for transactions.
- Founder 2,500,000,000 SVC: the founder retains control, subject to
  protocol-enforced 48-month vesting.
- Other founders 500,000,000 SVC: a separate allocation wallet with documented
  distribution authorization.
- Participation 6,500,000,000 SVC: protocol-controlled distribution, not
  administrator-controlled.
- No single hot wallet controls the supply.

The 2-of-3 treasury custody and the role assignments are **intended policy
pending technical and security validation**. This decision does not approve
named custodians, a provider, a signer implementation, actual addresses, a
production ceremony or production use. F1 remains **BLOCKED**.

## F1 decision 3 - address format, Option A (2026-12-13)

Decision ID `F1-D3-2026-12-13`. The founder approved Option A for the wallet
address format as policy only. The exact record is
`docs/evidence/2026-12-13-founder-f1-address-format-option-a/DECISION.md`.

Approved policy:

- Retain the existing canonical address format unchanged: `svc` plus the
  lowercase hex of the first 20 bytes of `SHA-256(ed25519_public_key)`.
- Do not add a checksum, a per-network prefix, a mnemonic standard or any other
  protocol or encoding change.
- Mitigate the retained residual risk with off-chain safeguards, approved as
  requirements before production use:
  1. a checksum-like visual fingerprint that is display-only and never parsed as
     part of the address;
  2. full-address confirmation before signing or sending;
  3. a clear active-network banner showing the active network and chain ID;
  4. independently verified allocation addresses (two-person comparison and
     genesis allowlist binding).

Rationale: derivation is deterministic and consistent across implementations,
the 160-bit truncated digest is collision resistant for this use, and the real
risk is a wrong-but-shape-valid address from a typo, copy/paste error,
compromised display or cross-network confusion. A checksum, prefix or encoding
change would alter the consensus address format, break every existing address
and genesis, and require a migration. The engineering analysis is
`docs/evidence/2026-12-13-address-format-protocol-review/REVIEW.md`.

The residual risk is accepted, not eliminated: validation stays shape-only and a
mistyped address can still be shape-valid. This decision does not approve
production keys, production addresses, custodians, the 2-of-3 technical and
security validation, the network ID, the genesis time or hash, any production
genesis, signature, release, deployment or activation, or Mainnet GO. F1
remains **BLOCKED** for those items.

Safeguard tooling status (2026-12-14, `REPO` only): `svc-wallet` prints the
display-only fingerprint and the active-network banner, `validate-address` and
`allocation-preflight` compare full addresses with `--expect-*`,
`allocation-preflight --genesis FILE` binds the derived allocation set to the
genesis allowlist, and `allocation_digest` gives two operators one value to
compare. The independent human comparison, the send-path confirmation and every
founder value remain open. See
`docs/evidence/2026-12-14-allocation-genesis-binding/README.md`.

## Implementation status (2026-12-09)

The PoS module now exists in `node/internal/ledger/staking.go` and is wired into
ABCI validator updates. It is **disabled by default** and contains no fallback
economic or consensus values. Genesis must supply every parameter explicitly;
partial or zero-value enabled configurations are rejected. This implements the
mechanics needed by D2-D5 but does **not** approve any value in them.

- D2: registry, self bond, delegation, stake-based selection, max validator cap
  and epoch updates are implemented. Minimum values, commission bounds, epoch
  length and the cap remain **blocking**.
- D3: double-sign evidence, downtime tracking, proportional slashing, jailing,
  unjailing, tombstoning, evidence replay protection and burn/treasury
  destinations are implemented. Slash fractions, jail duration and evidence
  window remain **blocking**.
- D4: unbonding entries and maturity are implemented. The unbonding duration
  and redelegation policy remain **blocking**.
- D5: a reward pool and proportional reward/commission distribution are
  implemented, but the pool is funded only by explicit transfers and the module
  never mints. The reward source and any inflation policy remain **blocking**.

Governance (D10/D12) and the light client (D13) now have implemented paths
behind explicit approval gates; encrypted keys (D9) are partly implemented.
None is activated or approved. Public network identities (D7/D8/D11) and fee
policy (D6) are not implemented or not approved. See `docs/STATUS.md` for the
current workstream matrix.

## D1. Consensus engine and finality rule

- **Recommendation:** keep CometBFT v0.38.x BFT consensus (already integrated
  and verified on the local devnet). Finality is a commit certificate with
  signatures from more than two-thirds of voting power; there is no
  probabilistic confirmation and no fork choice.
- **Alternatives:** a custom BFT implementation (high cost, high risk), or a
  different engine such as Tendermint 0.34 (end of life).
- **Trade-offs:** CometBFT is mature and audited, but the validator set is
  application-controlled, so staking and slashing must be implemented by SVC,
  not inherited.
- **Security:** finality requires a correctly weighted validator set. Any bug in
  voting-power accounting is a safety bug.
- **Approval needed:** confirm CometBFT v0.38.x as the production consensus
  engine and confirm one-block BFT finality as the finality guarantee.
- **Status:** engine choice exercised on devnet; production confirmation
  **blocking**.
- **Devnet-only settings (not approved):** CometBFT default consensus params,
  500 ms commit timeout, empty blocks enabled, equal power 10 per validator.
  Public values need explicit approval.

## D2. Validator selection and staking model

- **Recommendation:** bonded proof-of-stake with an on-chain validator registry:
  minimum self-bond, delegation, commission bounds, maximum validator count, and
  a per-epoch active set selected by stake. Genesis validators stay static until
  staking ships.
- **Alternatives:** static permissioned validator set (simple, not
  permissionless), or proof-of-authority (rejected by founder direction).
- **Trade-offs:** bonded PoS adds unbonding, slashing and delegation accounting
  complexity. A static set is safe but contradicts permissionless intent.
- **Security:** minimum stake must make a 51% attack economically costly;
  validator count and voting-power caps limit centralisation.
- **Approved working policy (2026-12-13):** at least four independent initial
  validators; target six for the operational drill; permissionless
  participation with no arbitrary permanent validator cap. Numeric values remain
  open and require a separate founder approval. See
  `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md`.
- **Approval needed:** minimum self-bond, maximum active validators, delegation
  rules, commission bounds, and epoch length. **Blocking.**
- **Proposal package (2026-12-13):** `docs/F2-STAKING-DECISION-PACKAGE.md`
  records recommended values and the unique-operator/liquid-funder structural
  blocker. No value is approved.
- **Verification (2026-12-13):** every proposed numeric value was checked
  against the implementation and tests; see
  `docs/evidence/2026-12-13-f2-proposal-verification/`. The structural blocker
  is confirmed. Verification approves no value.
- **Founder decision 1 (2026-12-13):** A2 recorded as policy:
  treasury-funded and treasury-owned initial validator self-bonds. Policy only;
  no implementation, numeric value or validator identity is approved. See
  `docs/evidence/2026-12-13-f2-decision-1-a2/DECISION.md`.
- **Independent design review (2026-12-13):** two internal fresh-context,
  read-only reviews of A2 are complete. Both conclude A2 is **not safe to
  implement now** and is conditionally implementable only after treasury key
  control, operator accountability, owner-keyed authority, schema/migration,
  signing-domain binding and the required tests are approved and recorded. The
  reviews are not an external audit; E2 remains open. See
  `docs/evidence/2026-12-13-f2-decision-1-a2/A2-DESIGN-REVIEW.md`.
- **Next numeric decision (2026-12-13):** initial validator count and self-bond
  budget. Verified options are four validators at 25M SVC each (100M budget) or
  six at 25M SVC each (150M budget). Recommendation: six. Awaiting founder
  decision `F2-D2-2026-12-13`; no value is approved. See
  `docs/evidence/2026-12-13-f2-decision-1-a2/next-decision-2.md`.

## D3. Slashing, jailing and evidence

- **Recommendation:** slash for double-signing (evidence-based, e.g. 5% of
  bonded stake, tombstoned) and jail for downtime (e.g. 0.01% of bonded stake,
  slashed once at jailing, not per missed block). Parameters are examples only
  and are **not** approved values.
- **Alternatives:** downtime slashing only, or no slashing (weakens safety).
- **Trade-offs:** aggressive slashing punishes operational mistakes; weak
  slashing weakens accountability.
- **Security:** slashing must be deterministic and replay-safe; evidence must be
  verifiable by light clients.
- **Approved working policy (2026-12-13):** numeric slashing and jailing
  parameters must be validated before a separate founder approval. No numeric
  value is approved by the policy. See
  `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md`.
- **Approval needed:** slash fractions, jail duration, evidence window, and
  whether slashed funds are burned or sent to the treasury. **Blocking.**
- **Proposal package (2026-12-13):** `docs/F2-STAKING-DECISION-PACKAGE.md`
  proposes numeric slashing, jailing and evidence-window values. No value is
  approved.

## D4. Unbonding period and redelegation

- **Recommendation:** 21-day unbonding, no instant redelegation, unbonding
  entries processed at epoch boundaries.
- **Alternatives:** 14 or 28 days; longer is safer for light clients.
- **Trade-offs:** long unbonding reduces liquidity; short unbonding weakens
  security guarantees for light clients.
- **Security:** unbonding must exceed the weak-subjectivity period assumed by
  the Android light client.
- **Approved working policy (2026-12-13):** numeric unbonding and redelegation
  parameters must be validated before a separate founder approval. No numeric
  value is approved by the policy. See
  `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md`.
- **Approval needed:** unbonding duration and redelegation policy. **Blocking**
  for staking launch.
- **Proposal package (2026-12-13):** `docs/F2-STAKING-DECISION-PACKAGE.md`
  proposes a 21-day unbonding period and a 14-day evidence window. No value is
  approved.

## D5. Rewards, inflation and fee policy

- **Recommendation:** zero inflation; validators earn transaction fees and
  approved participation grants only. Supply stays at 10,000,000,000 SVC.
- **Alternatives:** fixed annual inflation funded from the participation pool
  (requires a governance-controlled release schedule).
- **Trade-offs:** no inflation keeps the supply promise but may under-incentivise
  validators until fee volume grows.
- **Security:** any minting path is monetary policy and must be governance-gated
  with a timelock.
- **Approved working policy (2026-12-13):** numeric staking and reward
  parameters must be validated before a separate founder approval. No numeric
  value or inflation policy is approved by the policy. See
  `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md`.
- **Founder monetary policy (2026-12-13):** fixed maximum supply of
  10,000,000,000 SVC; no additional inflationary issuance or minting above the
  cap; validator and participation rewards must be distributed from the existing
  6,500,000,000 SVC participation allocation, moving reserved allocation into
  circulation rather than increasing total supply; treasury-funded validator
  bond principal remains treasury-owned and is not a reward. Policy only; no
  reward rate, schedule, validator commission or issuance amount is approved.
  See `docs/evidence/2026-12-13-founder-monetary-policy/DECISION.md`.
- **Approval needed:** approve the numeric reward rate/schedule, participation
  release authority and custody, validator commission bounds, and the fee
  market design (D6). **Blocking** before public launch.
- **Proposal package (2026-12-13):** `docs/F2-STAKING-DECISION-PACKAGE.md`
  proposes zero inflation and an optional fixed treasury-funded reward pool. The
  treasury-funded reward-pool proposal is superseded by the 2026-12-13 monetary
  policy; no value is approved.

## D6. Transaction fees

- **Recommendation:** start with a flat minimum fee per transaction, paid in
  SVC, burned or sent to a treasury module (decision required); devnet enforces
  zero fees to keep tests deterministic.
- **Alternatives:** gas-metered fees (more work), or zero fees (spam risk).
- **Trade-offs:** flat fees are simple but do not price state growth; gas
  metering is fairer but needs a gas schedule.
- **Security:** zero-fee public networks are cheap to spam.
- **Approval needed:** fee model, minimum fee, and burn-versus-treasury split.
  **Blocking.**

## D7. Public chain ID, network ID and genesis hash

- **Approved founder decision (2026-12-13):** the permanent SVC Mainnet chain
  ID is `svc-mainnet-1`. The exact decision is recorded in
  `docs/evidence/2026-12-13-founder-chain-id-decision/DECISION.md`. This
  approves the chain ID only. It does not approve a network ID, genesis time,
  genesis file, genesis SHA-256 or activation.
- **Approved working policy (2026-12-13):** preserve `svc-mainnet-1` and set the
  genesis time only after the final Mainnet GO decision. This is policy only;
  the network ID, genesis time, genesis file and SHA-256 remain open. See
  `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md`.
- **Still open:** Mainnet network ID, genesis time, exact genesis file and
  published SHA-256. Publish the genesis and SHA-256 before launch and pin the
  hash in the supervisor profile.
- **Testnet:** `svc-testnet-1` remains an unapproved candidate. This decision
  does not approve a testnet identity.
- **Recommendation for the remaining values:** choose a network ID and genesis
  time, publish the exact genesis file and its SHA-256, and pin the hash.
- **Alternatives:** versioned IDs (`svc-testnet-2`, ...) after a reset.
- **Trade-offs:** IDs are permanent and cannot be reused safely after launch.
- **Security:** a published genesis hash is the root of trust for nodes and
  light clients. An unpinned genesis enables network splitting.
- **Approval needed:** network ID, genesis time, genesis file and SHA-256.
  **Blocking.**
- **Status:** Mainnet chain ID APPROVED; remaining D7 values BLOCKING.

## D8. Genesis allocations, custody and addresses

- **Recommendation:** publish the four allocation addresses and the genesis file
  before launch. Treasury and participation pools held by multisig or on-chain
  modules, never a single hot key.
- **Alternatives:** on-chain vesting modules (already implemented in the ledger
  for founder tranches) versus off-chain custody.
- **Trade-offs:** on-chain vesting is transparent and auditable; off-chain
  custody is simpler but less verifiable.
- **Security:** genesis keys are the highest-value target. Require multisig,
  documented key ceremonies and no keys in CI or source.
- **Approved working policy (2026-12-13):** preserve the approved
  500M/2.5B/500M/6.5B allocations; allocation custody must be separately and
  independently secured, with no single hot wallet controlling supply.
  Addresses, custody holders and the custody arrangement remain open. See
  `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md`.
- **F1 decision 1 - approved custody policy (2026-12-13):** four separate
  allocation addresses with independent custody. Treasury is multi-party
  custody; founder is separately controlled and protocol-vested; other founders
  are separately controlled with documented distribution authority;
  participation is controlled by protocol distribution rules. No single hot
  wallet controls supply. This is policy only: actual public keys, addresses,
  holders, providers, backups, attestations and ceremony are not approved. See
  `docs/evidence/2026-12-13-founder-f1-decision-1-policy/DECISION.md`.
- **F1 decision 2 - approved custody authorities (2026-12-13):** four separate
  allocation wallets and custody authorities. Treasury 500M: three independent
  custodians with at least two approvals for transactions. Founder 2.5B:
  founder retains control subject to protocol-enforced 48-month vesting. Other
  founders 500M: separate allocation wallet with documented distribution
  authorization. Participation 6.5B: protocol-controlled distribution, not
  administrator-controlled. The 2-of-3 treasury custody is now **approved mandatory policy**
  (2026-12-16): three distinct custodians, no person controlling two signing
  shares, any two authorizing treasury transactions, documented and tested
  recovery and signer replacement before Mainnet, and no administrator bypass.
  The technical and security validation, the named custodians and the custody
  evidence are still outstanding. See
  `docs/evidence/2026-12-13-founder-f1-decision-2-policy/DECISION.md`.
- **Genesis-time rule - APPROVED 2026-12-16:** the permanent production genesis
  timestamp is UTC and is set once, when the final production genesis is frozen
  and approved. It must not be guessed, backdated or shifted to accommodate
  deployment delays; a later change needs explicit founder approval and
  regenerated genesis evidence. See
  `docs/evidence/2026-12-16-founder-f1-genesis-time/DECISION.md`.
- **Four verified destinations - APPROVED 2026-12-16:** treasury, founder
  vesting, other founders' vesting and participation allocation are four
  separately verified destinations, each checked against its intended
  allocation before production genesis approval. See
  `docs/evidence/2026-12-16-founder-f1-four-destinations/DECISION.md`.
- **Treasury custody - APPROVED 2026-12-16:** mandatory 2-of-3 multisig with
  three distinct custodians, no person controlling two shares, any two
  authorizing, recovery and signer replacement documented and tested before
  Mainnet, no administrator bypass. See
  `docs/evidence/2026-12-16-founder-treasury-2of3/DECISION.md`.
- **Four independent operators - APPROVED 2026-12-16:** the initial four
  validators must be run by four independent operators with separate ownership
  and operational control; four nodes under one organisation do not satisfy the
  requirement. See
  `docs/evidence/2026-12-16-founder-f2-four-independent-operators/DECISION.md`.
- **No geographic quota - APPROVED 2026-12-16:** geography is not a gate;
  validators may come from anywhere, with no minimum number of countries or
  regions and no per-location cap. This supersedes a proposed geographic rule
  that was not approved. See
  `docs/evidence/2026-12-16-founder-f2-no-geographic-quota/DECISION.md`.
- **PERMISSIONLESS ADMISSION (2026-12-16):** anyone meeting the published,
  objective technical and economic requirements may operate a validator without
  personal approval from the founder or a central administrator. No
  discretionary allowlist and no founder-veto admission mechanism may be
  introduced; objective protocol safety requirements and consensus rules still
  apply. Recorded in
  `docs/evidence/2026-12-16-founder-f2-permissionless-admission/DECISION.md`.
- **UNIFORM BOND (2026-12-16):** every validator faces the same published bond
  requirement, with no founder, insider or other special discount. The amount
  comes from the staking economics review and is not guessed or invented. See
  `docs/evidence/2026-12-16-founder-f2-uniform-bond/DECISION.md`.
- **REWARDS FROM PARTICIPATION (2026-12-16):** validator rewards come
  exclusively from the existing 6,500,000,000 SVC participation allocation, with
  no additional minting and no supply expansion, and the same published rules
  apply to all eligible validators. Reward rates, schedules and release of
  locked participation funds are not authorised. See
  `docs/evidence/2026-12-16-founder-f2-rewards-from-participation/DECISION.md`.
- **DETERMINISTIC PENALTIES (2026-12-16):** penalties and slashing are
  transparent, deterministic, protocol-defined, proportionate, publicly
  documented and applied equally; double-signing and prolonged downtime may
  incur defined penalties under specified rules; there is no discretionary
  founder intervention and no selective exemption. Amounts, evidence windows and
  unbonding durations are not decided. See
  `docs/evidence/2026-12-16-founder-f2-deterministic-penalties/DECISION.md`.
- **UNIFORM UNBONDING (2026-12-16):** all validators follow the same published,
  protocol-defined unbonding period; the duration is selected after evaluating
  security, slashing exposure and liquidity, and no number is invented here. See
  `docs/evidence/2026-12-16-founder-f2-uniform-unbonding/DECISION.md`.
- **PERMISSIONLESS DELEGATION (2026-12-16):** SVC holders may delegate stake to
  validators without running a node, retain ownership of delegated tokens, and
  face rewards and slashing under transparent, deterministic, published rules.
  Commission caps, reward rates, slashing shares and unbonding duration are not
  decided. See
  `docs/evidence/2026-12-16-founder-f2-permissionless-delegation/DECISION.md`.
- **DELEGATOR EXIT RIGHTS (2026-12-16):** delegators may switch validators or
  undelegate at any time, subject only to the same published, protocol-defined
  unbonding period and objective protocol security rules. No discretionary
  permission, founder approval or administrator approval is required. The
  unbonding duration and other numeric parameters remain open. See
  `docs/evidence/2026-12-16-founder-f2-delegator-exit-rights/DECISION.md`.
- **COMMISSION DISCLOSURE (2026-12-16):** validators set their own commission;
  it is publicly visible to delegators before delegation, there are no hidden
  deductions, and changes are announced in advance under a common published rule
  applied to every validator. Caps, notice periods and numeric limits are not
  decided. See `docs/evidence/2026-12-16-founder-f2-commission-disclosure/DECISION.md`.
- **NO PERMANENT VALIDATOR MAXIMUM (2026-12-16):** there is no permanent maximum
  validator count; the set is open-ended on objective requirements, and no
  hard-coded permanent cap or discretionary founder admission may be introduced.
  See `docs/evidence/2026-12-16-founder-f2-no-validator-cap/DECISION.md`.
- **Address-format risk (retained, 2026-12-13):** the consensus address format
  remains `svc` plus the first 20 bytes of `SHA-256(ed25519_public_key)` in
  lowercase hex. It is network-independent, has no per-network prefix and has no
  checksum, so validation is shape-only and a mistyped address can still be
  valid. This residual risk is retained and was **accepted by founder decision
  `F1-D3-2026-12-13` (Option A)** after the protocol review, with approved
  off-chain safeguards: a display-only visual fingerprint, full-address
  confirmation, an active-network banner and independently verified allocation
  addresses. The risk is not eliminated by the encoding. No checksum, prefix or
  encoding change is approved. See
  `docs/evidence/2026-12-13-founder-f1-address-format-option-a/DECISION.md`.
- **Approval needed:** actual allocation public keys and addresses, named
  custodians/providers, technical and security validation of the 2-of-3
  treasury arrangement, production implementation and verification of the
  approved address safeguards, and the published genesis SHA-256. **Blocking.**
- **Devnet implementation detail:** the approved 5% for other founders is
  currently one 24-month vesting pool, not per-person grants. Splitting it into
  separate grants needs approval; the total and schedule are unchanged.
- **Tooling status (2026-12-13):** `svc-wallet derive` and
  `svc-wallet allocation-preflight` accept public keys only and validate the
  four fixed allocations through `ledger.ValidateAllocationSet`. They do not
  generate keys, create Mainnet keystores, build genesis or approve addresses.
  The custody and address-generation procedure template is
  `docs/MAINNET-ALLOCATION-CUSTODY.md`. D8 remains open.
- **Vesting-month rule - APPROVED 2026-12-16: calendar-month UTC.** The founder
  selected calendar-month UTC: the same day and time each month, clamped to the
  end of the month where the day does not exist. The amounts and durations are
  unchanged: 2,500,000,000 founder SVC over 48 monthly tranches with no cliff,
  500,000,000 other-founder SVC over 24 months. Fixed 30-day intervals remain
  only the behaviour of this build and of the devnet until the binding lands.
  `node/internal/vesting` computes both cadences deterministically, including
  leap-year and month-end clamping. What remains is implementation and
  verification, not a decision: a versioned cadence field in the manifest,
  rejection of mixed cadences, the cadence bound into the genesis hash,
  boundary tests, and a rebuilt genesis. Recorded in
  `docs/evidence/2026-12-16-founder-f4-cadence/DECISION.md`.
  **Implementation blocking; decision closed.**

## D9. Cryptographic formats and key management

- **Recommendation:** ed25519 for accounts, validator keys and node identity
  (already used by the devnet and CometBFT). Encrypt account keys at rest with a
  passphrase (scrypt/argon2) before any public use; support HSM or remote signer
  for validators.
- **Alternatives:** secp256k1 (Ethereum tooling compatibility) or sr25519.
- **Trade-offs:** ed25519 is fast and simple; secp256k1 has broader wallet
  tooling. Changing later breaks addresses.
- **Security:** unencrypted keys on disk are unacceptable for public networks.
  The devnet stores 0600 files by design and is local-only.
- **Implemented, not approved:** an opt-in AES-256-GCM/scrypt vault for a
  stopped validator key, a guarded signer watermark that refuses equivocation
  and regression, and a `file-dev-only` signer. The guard now verifies every
  signature returned by the key and every signature replayed from its state
  file, and the file signer zeroes its in-memory key on close.
- **Still open:** physical HSM/TPM/KMS validation, custody ceremony, backup
  holders and rotation policy. HTTPS remote and command-backed signer adapters
  exist, but no physical device was tested.
- **Approved working policy (2026-12-13):** multi-party signing is preferred for
  the activation authorization. The signer set, signing threshold, key-holder
  identities and custody arrangement remain open. See
  `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md`.
- **Approval needed:** signature scheme, address derivation, key encryption
  format, and validator signer model. **Blocking.**
- **Post-quantum decision:** hybrid, PQ-only or defer. Options and migration
  stages are in `docs/MAINNET-GO-DECISION-PACKAGES.md` section 3 and
  `docs/POST-QUANTUM-READINESS.md`. An isolated, non-consensus algorithm
  registry exists in `node/internal/pqc`; no ledger, wallet, signer, address or
  consensus code imports it.

## D10. Governance

- **Recommendation:** on-chain proposals with deposit, quorum, pass threshold,
  timelock and veto. Suggested starting point: 5% deposit, 33% quorum, 50% pass,
  7-day timelock. These are examples, not approved values.
- **Alternatives:** off-chain signalling with multisig execution (faster to
  ship, less legitimate).
- **Trade-offs:** on-chain governance is transparent but slow and vulnerable to
  low turnout; off-chain is fast but concentrates power.
- **Security:** governance controls monetary policy and upgrades; thresholds
  must resist capture and flash-delegation.
- **Implemented behind an approval gate, not approved:** deterministic
  proposal, vote, deposit escrow, bonded-stake snapshot, tally, timelock and
  text-proposal execution state. Genesis and state load reject `enabled=true`
  unless the immutable build approval registry binds the recorded decision ID to
  a canonical hash of the exact parameters and treasury address; that registry
  is empty. Execution cannot change
  parameters or spend treasury funds.
- **Approved working policy (2026-12-13):** governance is disabled at launch.
  Later activation requires a separate explicit founder approval and a
  verifiable process. No unilateral Siviio administrative control over treasury
  funds or minting is permitted. Numeric governance parameters and the
  activation decision remain open. See
  `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md`.
- **Approval needed:** proposal deposit, quorum, pass threshold, timelock, veto
  authority, deposit outcome, and which parameters are governance-controlled.
  **Blocking.**

## D11. Peer bootstrap and seed identities

- **Recommendation:** publish at least three independent seed nodes with stable
  DNS names and pinned node IDs; no single operator controls discovery.
- **Alternatives:** a permissioned seed list (weaker permissionless claim).
- **Trade-offs:** public seeds are a DoS target; private seeds reduce
  permissionlessness.
- **Security:** seed compromise can eclipse nodes. Require multiple operators
  and sentry architecture.
- **Approval needed:** seed operators, DNS names and node IDs. **Blocking** for
  public testnet.
- **Devnet-only settings (not approved):** `addr_book_strict = false` and
  `allow_duplicate_ip = true` so many nodes can share one host. A public network
  needs strict address-book handling, sentries and eclipse protection.

## D12. Treasury and participation disbursement authority

- **Approved policy (2026-12-13):** **Option A — deterministic
  protocol-enforced participation reward release schedule.** Releases, if later
  authorized, are protocol epoch releases under a bounded schedule; there is no
  discretionary administrator release key. Schedule changes require a protocol
  upgrade with timelock and the exact approved schedule hash. A pause-only
  authority may stop releases but cannot release, redirect, amend amounts or
  unpause outside the approved process. Destination is fixed to the
  participation reward pool; bounded epoch/cumulative limits and
  replay/double-release protections are required. No numeric amounts, rates,
  epoch limits, start time, duration, curve, pause/unpause authority identities,
  custodians or activation date are approved. Zero release remains the default
  until a separate explicit approval of the numeric schedule and activation.
  See `docs/evidence/2026-12-13-founder-d12-option-a-policy/DECISION.md`.
- **Alternatives:** foundation multisig with published policy; threshold
  release instructions; future governance after separate activation.
- **Trade-offs:** governance approval is slow; unilateral control contradicts
  the founder direction.
- **Security:** any unilateral mint or transfer path is a centralisation and
  security defect.
- **Current implementation:** governance execution is text-only. It cannot
  change protocol parameters or spend treasury funds. Deposit escrow settles
  only to the proposer, the burn address or the approved treasury address.
- **Approved working policy (2026-12-13):** no unilateral Siviio administrative
  control over treasury funds or minting. The signer set, threshold, timelock
  and published spending policy remain open and require a separate founder
  approval. See
  `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md`.
- **Proposal package (2026-12-13, historical):** options A/B/C for
  validator/participation reward release authority. Option A is now the
  approved policy model; the package remains the record of the alternatives and
  technical prerequisites. See
  `docs/evidence/2026-12-13-founder-d12-participation-authority/D12-DECISION-PACKAGE.md`.
- **Upgrade-timelock review (2026-12-13, proposal only):** recommended a
  narrow on-chain `ParticipationSchedulePlan` plus an off-chain signed binary
  release to enforce the pending schedule hash, timelock, cancellation and
  activation height without a general upgrade module or governance activation.
  Schedule-upgrade authority, pause authority and treasury custody remain
  separate. A pre-existing general `RewardPool` must be frozen/isolated as
  legacy, never reclassified as participation rewards, and migration must fail
  closed if the balance cannot be safely classified. No authority identities,
  thresholds or numeric values are approved. See
  `docs/evidence/2026-12-13-founder-d12-upgrade-timelock-review/D12-UPGRADE-TIMELOCK-REVIEW.md`.
- **Independent security review (2026-12-13, review only):** a fresh-context,
  read-only review found U2 directionally sound but **NO-GO for design
  readiness as written**. Blocking gaps include an underspecified canonical
  schedule plan/hash, a not-protocol-enforced "threshold" authority, ambiguous
  supply accounting, proposal/cancel/activation block-ordering and validation
  gaps, an undesigned hard-fork/adoption path, and underspecified legacy
  classification evidence and schema chaining. No implementation, authority
  identity/threshold, custodian, classification policy, numeric value or
  activation is approved. This is an independent internal review, not an
  external audit. See
  `docs/evidence/2026-12-13-independent-d12-u2-security-review/REPORT-236cb88.md`.
- **U2 v2 specification (2026-12-13, specification only):** the v2 design
  specification addresses C1-C6/H1-H5 at the specification level. It retains
  the narrow on-chain `ParticipationSchedulePlan`, stores the full canonical
  plan on-chain, binds the exact approved hash to an immutable approval, defines
  an on-chain threshold or an explicit single-key-plus-founder-veto model,
  fixes the begin/end block-phase ordering, specifies one exact supply
  equation, bounds catch-up, adds the event/audit schema and the hard-fork
  adoption/rollback runbook. A separate legacy `RewardPool` migration plan
  keeps the legacy general pool distinct from participation funds, requires
  independently verifiable classification evidence, and defines an atomic
  migration chain coordinated with dual-funding. A dependency/decision register
  separates engineering choices from the founder decisions still required. No
  implementation, authority identity/threshold, custodian, classification
  policy, numeric value, migration order or activation is approved. Zero
  release remains the default; F3 remains BLOCKED. This is documentation only,
  not an external audit. See
  `docs/evidence/2026-12-13-d12-u2-v2-specification/`.
- **Approval needed:** numeric release amounts/rates/epoch limits/start
  time/duration/curve, schedule-upgrade and pause/unpause authority identities
  and thresholds, custodian separation, legacy `RewardPool` classification
  policy, and activation date. Zero release remains the default. **Blocking.**

## D13. Light client (Android) scope

- **Recommendation:** ship a verifying light client (CometBFT light client
  protocol) with trusted height/hash bootstrap and weak-subjectivity period
  aligned with D4.
- **Alternatives:** remote RPC wallet (trusted, not a light client).
- **Trade-offs:** light clients are complex but required for a credible
  permissionless network.
- **Security:** a light client that trusts a single RPC endpoint provides no
  security benefit.
- **Implemented behind explicit policy, not approved:** `svc-node light
  verify` requires a trusting period, trust level and checkpoint maximum age;
  optional publisher enforcement requires an explicit threshold and trusted
  publisher keys. No approved values exist.
- **Approval needed:** scope, supported Android versions, bootstrap trust
  model, trusting period, checkpoint freshness and publisher threshold.
  **Blocking** for the Android deliverable.
- **Decision package:** `docs/MAINNET-GO-DECISION-PACKAGES.md` section 1.
