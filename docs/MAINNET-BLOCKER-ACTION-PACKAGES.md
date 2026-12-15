# Mainnet blocker action packages (2026-12-13)

Status: planning and evidence preparation only. No blocker is marked complete by
this document. Mainnet remains **NO-GO**. The authoritative register is
`docs/MAINNET-BLOCKER-REGISTER.md`.

This document gives each non-software hard blocker an accountable owner,
prerequisites, ordered steps and the exact acceptance evidence required to close
it. A package is not evidence. An item moves to `CLOSED` only when the acceptance
evidence exists, its verifier exits 0, and any required independent review is
recorded.

## 0. Seven blocked blockers - execution summary

The founder approved the working policy for all seven blocked items on
2026-12-13 (`F-POLICY-2026-12-13`,
`docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md`), F1
decision 1 on 2026-12-13 (`F1-D1-2026-12-13`,
`docs/evidence/2026-12-13-founder-f1-decision-1-policy/DECISION.md`) and F1
decision 2 on 2026-12-13 (`F1-D2-2026-12-13`,
`docs/evidence/2026-12-13-founder-f1-decision-2-policy/DECISION.md`) and F1
decision 3 on 2026-12-13 (`F1-D3-2026-12-13`,
`docs/evidence/2026-12-13-founder-f1-address-format-option-a/DECISION.md`). The
approvals do not close any item and do not approve numeric parameters, actual
allocation addresses or custody holders, genesis time, signing threshold,
activation time, production keys/genesis/signatures/deployment or launch. All
seven remain **BLOCKED**.

| ID | Blocker | Evidence already complete | Remaining work and exact founder decision | OpenHands can execute now? | Exact user action | Evidence / PR |
|---|---|---|---|---|---|---|
| F1 | Chain identity, genesis time, allocation addresses and custody (D7/D8) | `svc-mainnet-1` approved; 500M/2.5B/500M/6.5B allocations approved and enforced by `ledger.ValidateAllocationSet`; policy: genesis time only after final GO, separate independently secured custody, no single hot wallet controlling supply; F1 decision 1 approved 2026-12-13: four separate allocation addresses with independent custody; F1 decision 2 approved 2026-12-13: four separate allocation wallets/custody authorities, treasury 3 independent custodians with at least 2 approvals, founder control subject to protocol-enforced 48-month vesting, other founders separate wallet with documented distribution authorization, participation protocol-controlled, not administrator-controlled; F1 decision 3 approved 2026-12-13: retain the address format (Option A) and mitigate the retained residual risk with approved off-chain safeguards; engineering protocol review recorded; public-key-only `svc-wallet derive` / `allocation-preflight`; custody procedure template; manifest rejects placeholders. | Production implementation and verification of the approved address safeguards (display fingerprint, full-address confirmation, active-network banner, independent allocation verification); 2-of-3 treasury technical/security validation; actual allocation public keys and canonical addresses; named custodians/providers, backups, attestations and restore rehearsal; Mainnet network ID; genesis time (only after final GO); exact genesis file and SHA-256; full D7/D8 decision. | No. Founder values, protocol review, security validation and production custody are required. A founder-supplied public-key handoff can be validated now that the address-format decision is recorded. | Approve the 2-of-3 treasury validation; provide the four allocation public keys/addresses and named custodians; record the network ID, post-GO genesis time and genesis file/hash; approve the full D7/D8 decision; then run `svc-wallet allocation-preflight` and `svc-node mainnet verify` on a non-production manifest. | `docs/evidence/2026-12-13-founder-chain-id-decision/DECISION.md`; `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md`; `docs/evidence/2026-12-13-founder-f1-decision-1-policy/DECISION.md`; `docs/evidence/2026-12-13-founder-f1-decision-2-policy/DECISION.md`; `docs/evidence/2026-12-13-founder-f1-address-format-option-a/DECISION.md`; `docs/MAINNET-ALLOCATION-CUSTODY.md`; PR #61; PR #65. |
| F2 | Staking parameters, validator identities, operator separation and self-bond funding (D2-D5) | PoS implemented and disabled by default; D2-D5 options documented; policy: at least four independent initial validators, target six for the operational drill, permissionless participation with no arbitrary permanent validator cap; four-validator quorum floor reconciled; manifest requires staking and at least four validators; proposal package `docs/F2-STAKING-DECISION-PACKAGE.md` records recommended numeric values and the unique-operator/liquid-funder structural blocker; A2 (treasury-funded, treasury-owned self-bonds) recorded as policy only on 2026-12-13; two internal fresh-context reviews (not an external audit) conclude A2 is not safe to implement now and record the preconditions. | Numeric staking values (self-bond, delegation, active-set rule/cap, commission bounds, epoch length); initial validator count and self-bond budget (four or six; 100M or 150M SVC); numeric slashing values; numeric unbonding values; reward/inflation and fee policy; public consensus keys and operator addresses; treasury key control, operator accountability and slashing destination; A2 implementation (owner-keyed authority, schema/migration, tests); self-bond funding source. | No. Numeric values, validator identities, treasury/operator decisions and implementation authorization require founder approval. Internal reviews are done; implementation is not authorized. | Record F2 Decision 2 (four or six validators; 100M or 150M SVC); approve treasury key control, operator accountability, slashing destination, reward pool and post-genesis creation/replacement; approve numeric staking/slashing/unbonding values; provide public consensus keys and operator addresses; authorize A2 implementation and a non-production staking-genesis validation. | `docs/DECISION-REGISTER.md` D2-D5; `docs/F2-STAKING-DECISION-PACKAGE.md`; `docs/MAINNET-MANIFEST.md`; `node/internal/mainnet/manifest.go`; `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md`; `docs/evidence/2026-12-13-f2-decision-1-a2/`; PR #63. |
| F3 | Governance-disabled launch decision and treasury/participation authority (D10/D12) | Governance ledger is behind an immutable approval gate; the approval registry is empty; `governance.enabled=false` is enforced; policy: governance disabled at launch, later activation requires separate explicit approval and a verifiable process, no unilateral Siviio admin control over treasury funds or minting. | Governance-disabled launch decision ID, authority and model; written launch decision; treasury/participation spending policy and authority, including signer set, threshold and timelock; confirmation the approval registry stays empty at launch. | Partially. Documentation and regression tests can be prepared; the decision is founder-only. | Approve the governance-disabled launch decision ID/authority/model and the treasury/participation spending policy; then a reviewer records them and runs `validate-manifest` plus the governance-disabled regression tests. | `node/internal/ledger/governance.go`; `docs/GOVERNANCE.md`; `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md`. |
| F5 | Explicit founder Mainnet activation authorization (A16) | `verify-authorization` implemented; trust-set duplicate-key rejection; manifest requires a signed authorization; policy: the signature binds chain ID, genesis hash, release hash and activation time; multi-party signing preferred. | Founder trust set, signer identities and threshold; exact activation statement and activation time; signatures over the exact manifest digest; `verify-authorization` exit 0; independent verification of the signer set and threshold. | No. Founder private keys and the signing ceremony are required. | Approve the trust set, signer identities and threshold; sign `svc-mainnet-authorization-v1\n<digest>` with the approved keys; provide the public authorization artifact for independent verification. | `node/internal/mainnet/auth.go`; `docs/KEY-MANAGEMENT.md`; `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md`. |
| F6 | Mainnet genesis generation, signing and deployment (A17) | `build-genesis` and `verify-genesis` implemented and CI-verified (S22); deterministic manifest digest; SHA-256 sidecar; `verify-genesis --expect-digest --expect-sha256` pins the frozen manifest and the published genesis; policy: production genesis and deployment only after every mandatory gate passes and an explicit Mainnet GO authorization. | Explicit Mainnet GO authorization; frozen approved manifest digest; production genesis and published sidecar; signed release bundle; deployment authorization naming authorized hosts; deployment logs and independent verification. | No. Production genesis, keys, signing and deployment authorization are required. | Issue the Mainnet GO authorization after all gates pass; approve the frozen manifest digest and authorized hosts; authorize the production genesis build, release signing and deployment; designate an independent verifier. | `node/cmd/svc-node/mainnet_cmd.go`; `docs/MAINNET-LAUNCH.md`; `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md`. |
| E2 | Signed release bundle, release trust keys and independent artifact verification (A11) | Reproducible build/package CI; `go mod verify` and `govulncheck`; checksums and package evidence; policy: signed reproducible release, independent verification and a separate security review; implementer tests are not independent verification. | Release trust keys, threshold and key-holder identities; signing ceremony and signed bundle; SBOM and checksums; a second person's independent rebuild and hash comparison; a separate security review. | Partially. Reproducible build and verification can be prepared; signing requires approved keys and a separate reviewer. | Approve release trust keys, threshold and signing ceremony; designate an independent verifier and a separate security reviewer; authorize signing. | `docs/OPERATIONS-READINESS.md`; `docs/MAINNET-LAUNCH.md`; `docs/evidence/2026-12-11-mainnet-go-final/package-reproducibility.txt`; `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md`. |
| O1 | Public testnet operations and real-network drills (A8) | Testnet profile template; local devnet and network-drill tooling; monitoring and incident runbooks; policy: a real public testnet with independent operators, monitoring, validator-failure drills and documented results before Mainnet activation. | Approved testnet chain ID, network ID, genesis and seeds; founder authorization for public operations; authorized infrastructure and endpoints; independent operators; firewall/NAT, cross-site latency, DDoS/alert-storm, partition/rejoin and validator-failure drills with documented results; monitoring for distinct hosts and an independent review. | Partially. Configuration and runbooks can be prepared; infrastructure and public operation require authorization. | Approve the testnet identity and public-operation authorization; provide authorized hosts/endpoints and independent operators; then the operations owner runs and documents the drills. | `config/testnet.toml`; `docs/NETWORKS.md`; `docs/INCIDENT-RUNBOOK.md`; `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md`. |

## 1. Count reconciliation

Fixed non-software denominator: **13** tracked items. Reported split:
**5 PREPARED + 7 BLOCKED pre-launch = 12**, plus **1 POST-LAUNCH (E1)**.
`E1` moved to post-launch under `F-POLICY-2026-12-15-LAUNCH`
(`docs/evidence/2026-12-15-founder-launch-policy-clarification/DECISION.md`):
an optional external audit is not a universal pre-launch gate, while an
unresolved critical defect stays a hard blocker.

| Class | IDs | Count | PREPARED | BLOCKED | POST-LAUNCH |
|---|---|---:|---:|---:|---:|
| Founder decision | F1-F6 | 6 | 1 (F4) | 5 (F1, F2, F3, F5, F6) | 0 |
| Repository-admin | R1 | 1 | 1 (R1) | 0 | 0 |
| Physical/validator | P1-P2 | 2 | 2 (P1, P2) | 0 | 0 |
| External third-party assurance | E1-E2 | 2 | 0 | 1 (E2) | 1 (E1) |
| Operations | O1-O2 | 2 | 1 (O2) | 1 (O1) | 0 |
| **Total** | **13** | **13** | **5** | **7** | **1** |

Prepared IDs: `F4, R1, P1, P2, O2`.

Post-launch IDs: `E1`.

Blocked IDs: `F1, F2, F3, F5, F6, E2, O1`.

No percentage is claimed for this denominator. `0 / 12` pre-launch remains the
closed count; `E1` is tracked post-launch and is not counted as closed.

## 2. Status and evidence rules

- `CLOSED` requires a repository path to the evidence, the command or verifier
  output, and the named independent reviewer where the register requires one.
- `PREPARED` means the package, runbook or software exists. It does not mean the
  physical, administrative, external or founder action happened.
- `BLOCKED` means at least one prerequisite is unavailable: a founder value, an
  administrator right, physical hardware, an external auditor, production
  secrets, paid infrastructure or explicit authorization.
- Do not mark an item complete from a plan, a template, a local loopback run or a
  simulation. Those are preparation, not closure.
- Do not generate production genesis, production keys, signatures or a live
  network while executing a package. Use non-production test values for
  validation until the founder explicitly authorizes the production ceremony.

Remote-executability values used in the register:

- `Yes`: an authorized automation can execute the whole item.
- `Partially`: software, documentation or validation can be prepared remotely;
  closure needs a founder, administrator, physical or external action.
- `No`: closure needs a founder, physical, external or production action.

## 3. Six-validator reconciliation

Six validators is **not** a protocol hard requirement. The architecture and
quorum evidence support four as the one-fault-tolerance floor:

- `docs/MAINNET-LAUNCH.md` states that consensus safety and liveness use
  CometBFT's more-than-two-thirds voting-power rule. The launch `min_validators`
  value is an operational readiness gate, not a consensus parameter.
- With four equal validators, three signers are 75% of voting power, which is
  greater than two-thirds. The set tolerates one faulty validator.
- With three equal validators, two signers are exactly two-thirds, which is not
  greater than two-thirds. The set does not tolerate one faulty validator.
- With six equal validators, five signers are 83.3% and four are 66.7%. Six
  tolerates one faulty validator but not two; it does not add a second fault
  tolerance over four.
- `node/internal/mainnet/manifest.go` reports fewer than four validators as an
  advisory blocker. `docs/MAINNET-MANIFEST.md` records the same four-validator
  floor. The launch simulation uses `min_validators: 4`.

Therefore P2 requires the founder-approved active set with a floor of four
validators. The six-host kit in
`docs/physical/SIX-INDEPENDENT-OPERATOR-KIT.md` is a recommended drill target,
not a protocol requirement. If the founder approves six or another size, the
kit's role counts and acceptance criteria are adapted to that size.

## 4. Blocked action packages (7)

### F1 - Chain identity, genesis time, allocation addresses and custody

- **Owner:** Founder (accountable); release engineer (executor); independent
  reviewer (evidence check).
- **Partial founder decision (2026-12-13):** the permanent Mainnet chain ID is
  `svc-mainnet-1`. The exact record is
  `docs/evidence/2026-12-13-founder-chain-id-decision/DECISION.md`. This
  approves the chain ID only; F1 remains blocked on the remaining values.
- **Approved working policy (2026-12-13):** preserve `svc-mainnet-1` and the
  500M/2.5B/500M/6.5B allocations; set the genesis time only after the final
  Mainnet GO decision; allocation custody must be separately and independently
  secured, with no single hot wallet controlling supply. Exact record:
  `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md`. This is
  policy only; the remaining values are not approved.
- **F1 decision 1 - approved custody policy (2026-12-13,
  `F1-D1-2026-12-13`):** four separate allocation addresses with independent
  custody. Treasury is multi-party custody; founder is separately controlled and
  protocol-vested; other founders are separately controlled with documented
  distribution authority; participation is controlled by protocol distribution
  rules. No single hot wallet controls supply. This is policy only: actual public
  keys, addresses, holders, providers, backups, attestations and ceremony are not
  approved. See
  `docs/evidence/2026-12-13-founder-f1-decision-1-policy/DECISION.md`.
- **F1 decision 2 - approved custody authorities (2026-12-13,
  `F1-D2-2026-12-13`):** four separate allocation wallets and custody
  authorities. Treasury 500M: three independent custodians with at least two
  approvals for transactions. Founder 2.5B: founder retains control subject to
  protocol-enforced 48-month vesting. Other founders 500M: separate allocation
  wallet with documented distribution authorization. Participation 6.5B:
  protocol-controlled distribution, not administrator-controlled. The 2-of-3
  treasury custody and role assignments are intended policy pending technical
  and security validation. See
  `docs/evidence/2026-12-13-founder-f1-decision-2-policy/DECISION.md`.
- **Address-format risk (retained, decision recorded 2026-12-13):** the
  consensus address format remains `svc` plus the first 20 bytes of
  `SHA-256(ed25519_public_key)` in lowercase hex. It is network-independent, has
  no per-network prefix and has no checksum, so validation is shape-only and a
  mistyped address can still be valid. The residual risk is retained and was
  accepted by founder decision `F1-D3-2026-12-13` (Option A) after the protocol
  review, with approved off-chain safeguards: a display-only visual fingerprint,
  full-address confirmation, an active-network banner and independently verified
  allocation addresses. No checksum, prefix or encoding change is approved.
  Engineering review:
  `docs/evidence/2026-12-13-address-format-protocol-review/REVIEW.md`; founder
  decision:
  `docs/evidence/2026-12-13-founder-f1-address-format-option-a/DECISION.md`.
- **Remaining founder decisions:** Mainnet network ID; genesis time (only after
  the final GO); exact genesis file and SHA-256; the four actual allocation
  public keys and canonical addresses; named custodians/providers, backups,
  attestations and restore rehearsal; technical and security validation of the
  2-of-3 treasury arrangement; full D7/D8 decision. The address-format decision
  is recorded; implementing and verifying the approved safeguards is repository
  work, not a founder decision.
- **Prerequisites:** remaining D7/D8 values; approved allocation table; custody
  provider and account-control evidence; treasury/legal confirmation;
  implemented and verified off-chain address safeguards;
  technical/security validation of the 2-of-3 treasury arrangement; no
  production key generation before the approved ceremony.
- **Steps:**
  1. Record the approved chain ID `svc-mainnet-1`, the F1 decision 1 and 2
     custody policies, the network ID, genesis time, genesis hash policy, actual
     allocation addresses and named custodians in `docs/DECISION-REGISTER.md`.
  2. Implement and verify the approved off-chain address safeguards (display
     fingerprint, full-address confirmation, active-network banner, independent
     allocation verification). The protocol review and risk decision are
     recorded as `F1-D3-2026-12-13`.
  3. Complete technical and security validation of the 2-of-3 treasury
     arrangement, including signer implementation, role separation, recovery and
     audit evidence.
  4. Fill the mainnet manifest template with the approved values; keep all
     production placeholders until the founder signs the full decision.
  5. Validate allocation sums, unique addresses, tranche counts and vesting
     starts with `svc-node mainnet validate-manifest` on a non-production
     manifest and `svc-wallet allocation-preflight` on the four public keys.
  6. Record the custody attestation and the account-control procedure in
     `docs/MAINNET-ALLOCATION-CUSTODY.md`.
  7. Obtain independent review of the values, the address-format decision, the
     2-of-3 validation and the validation output.
- **Acceptance evidence:** founder decision record for the chain ID; F1
  decision 1 and 2 policy records; founder decisions for the remaining values;
  protocol review of the address format; 2-of-3 technical/security validation;
  completed manifest fields; `validate-manifest` exit 0; `allocation-preflight`
  exit 0; allocation total exactly 10,000,000,000 SVC; four unique valid
  addresses; custody attestation; reviewer note. No production genesis, key or
  signature is required or permitted for this package.
- **Dependencies:** chain ID and F1 decision 1/2 policies complete; remaining
  values, the address-format review and the 2-of-3 validation depend on founder,
  protocol and security input; F2-F6 depend on full F1.
- **Remote executability:** No. **Status:** BLOCKED (chain ID and F1 policy
  decisions approved; actual addresses, named custodians, 2-of-3 validation,
  address-format review, network ID and genesis open).

### F2 - Staking parameters, validator identities, operator separation and self-bond funding

- **Owner:** Founder (parameters and funding); validator operations lead
  (identities); independent reviewer.
- **Approved working policy (2026-12-13):** at least four independent initial
  validators; target six for the operational drill; permissionless
  participation with no arbitrary permanent validator cap; validate numeric
  staking, commission, slashing and unbonding parameters before a separate
  founder approval. Exact record:
  `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md`.
- **Founder decision 1 (2026-12-13):** A2 recorded as policy only:
  treasury-funded and treasury-owned initial validator self-bonds. No
  implementation, numeric value or validator identity is approved. Record:
  `docs/evidence/2026-12-13-f2-decision-1-a2/DECISION.md`.
- **Internal design review (2026-12-13):** two fresh-context, read-only reviews
  conclude A2 is **not safe to implement now**. They record treasury key
  control, operator accountability, owner-keyed unbond/refund/reward/unjail
  authority, schema/migration, signing binding and required tests as
  preconditions. These are internal reviews, not an external audit; E2 remains
  open. Record: `docs/evidence/2026-12-13-f2-decision-1-a2/A2-DESIGN-REVIEW.md`.
- **Founder decision package (proposal only, 2026-12-13):**
  `docs/F2-STAKING-DECISION-PACKAGE.md` proposes numeric staking values, the
  initial validator requirements and the A2 ownership model. No numeric value
  is approved. F2 remains blocked on numeric approval, validator identities and
  implementation authorization.
- **Next numeric decision (2026-12-13):** initial validator count and self-bond
  budget. Verified options are four validators at 25M SVC each (100M budget) or
  six at 25M SVC each (150M budget). Recommendation: six. Record:
  `docs/evidence/2026-12-13-f2-decision-1-a2/next-decision-2.md`.
- **Remaining founder decisions:** initial validator count and self-bond budget;
  numeric staking values (self-bond, delegation, active-set rule/cap, commission
  bounds, epoch length); numeric slashing values (fractions, jail duration,
  windows, destination); numeric unbonding values; reward/inflation and fee
  policy; public consensus keys and operator addresses for the initial set;
  treasury key control; operator accountability; post-genesis
  creation/replacement; A2 implementation authorization.
- **Prerequisites:** F1; A2 policy record; A2 preconditions approved; D2-D5
  values; candidate validator list; public consensus and operator keys;
  operator-separation policy; approved source of self-bond funds.
- **Steps:**
  1. Record D2-D5: staking enablement, `max_validators`, unbonding and other
     approved staking values, and the founder-approved active-set size.
  2. Record F2 Decision 2 and approve the A2 preconditions. Implement A2
     owner-keyed authority, schema/migration and the required tests only after
     separate implementation authorization; obtain independent review before
     use.
  3. Collect only public consensus keys and operator addresses. Do not commit
     private keys.
  4. Validate unique consensus keys and unique operator addresses, and confirm
     the manifest validator list matches staking genesis.
  5. Confirm the active set is at least four validators, or the larger
     founder-approved size, and record why.
  6. Record the self-bond funding source (treasury under A2) and the
     operator-separation arrangement.
  7. Implement A2, run the required tests and staking genesis validation on
     non-production data, and obtain independent review.
- **Acceptance evidence:** signed D2-D5 record; A2 decision and review record;
  F2 Decision 2 record; A2 implementation tests and migration evidence; staking
  genesis validation exit 0; unique keys and operators; manifest/staking set
  match; funding-source approval; active-set decision with the four-validator
  floor; reviewer note. An external audit remains required for E2.
- **Dependencies:** F1.
- **Remote executability:** No. **Status:** BLOCKED (A2 policy recorded;
  internal design review complete — not safe to implement now; numeric values,
  validator identities, treasury/operator decisions and implementation
  authorization open).

### F3 - Governance-disabled launch decision

- **Owner:** Founder (decision); protocol reviewer (manifest check).
- **Approved working policy (2026-12-13):** governance is disabled at launch;
  later activation requires a separate explicit founder approval and a
  verifiable process; no unilateral Siviio administrative control over treasury
  funds or minting. Exact record:
  `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md`.
- **Remaining founder decisions:** governance-disabled launch decision ID,
  authority and model; written launch decision; treasury/participation spending
  policy and authority, including signer set, threshold and timelock.
- **Prerequisites:** F1/F2 context; governance code and approval-registry review.
- **Steps:**
  1. Record the explicit decision that governance is disabled at launch.
  2. Set the manifest governance block to disabled with the decision ID and
     approval reference.
  3. Confirm activation requires a separate approved decision and cannot be
     enabled by a self-supplied hash.
  4. Run the manifest validation and the governance-disabled regression tests on
     the candidate tree.
  5. Record independent review of the decision and the test output.
- **Acceptance evidence:** signed founder decision; manifest governance block
  disabled with a decision ID; `validate-manifest` exit 0; regression test
  showing governance cannot be enabled without approval; reviewer note. No
  governance activation is permitted.
- **Dependencies:** F1, F2.
- **Remote executability:** Partially (documentation and tests); the decision is
  founder-only. **Status:** BLOCKED (policy approved; governance decision and
  treasury policy open).

### F5 - Signed activation authorization

- **Owner:** Founder; release trust key holders; independent verifier.
- **Approved working policy (2026-12-13):** the signed authorization binds the
  chain ID, genesis hash, release hash and activation time; multi-party signing
  is preferred. Exact record:
  `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md`.
- **Remaining founder decisions:** trust set, signer identities and threshold;
  exact activation statement and activation time; signatures over the exact
  manifest digest; independent verification of the signer set and threshold.
- **Prerequisites:** F1-F4; approved release trust set and threshold; P1 signer
  custody; E2 release process.
- **Steps:**
  1. Define the activation statement: chain identity, genesis hash, manifest
     digest, release hash and the authorized activation time.
  2. Approve the trust set and threshold, and record the key-holder identities.
  3. Generate the exact statement bytes with
     `svc-node mainnet authorization-statement --manifest <file> --out <file>`,
     check the printed `statement_sha256`, and sign those bytes with the
     approved keys in the approved ceremony.
  4. Verify the signatures with `svc-node mainnet verify-authorization` and
     record the exit code plus `verified_key_ids`, `unknown_key_ids` and
     `invalid_signature_key_ids` from the report.
  5. Obtain independent verification that the signer set matches the approved
     trust set and the threshold is met.
- **Acceptance evidence:** signed authorization artifact; `verify-authorization`
  exit 0; threshold and signer identities match; founder decision record;
  independent verifier note. No production signing outside the approved
  ceremony.
- **Dependencies:** F1-F4, P1, E2.
- **Remote executability:** No. **Status:** BLOCKED (policy approved; trust
  set/threshold/signed authorization open).

### F6 - Mainnet genesis generation, signing and deployment

- **Owner:** Founder (authorization); release engineer (build); independent
  verifier (artifact check); operations owner (deployment).
- **Approved working policy (2026-12-13):** production genesis generation and
  deployment occur only after every mandatory gate passes and the founder issues
  an explicit Mainnet GO authorization. Exact record:
  `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md`.
- **Remaining founder decisions:** explicit Mainnet GO authorization; frozen
  approved manifest digest; production genesis and published sidecar; signed
  release bundle; deployment authorization naming authorized hosts; independent
  deployment verification.
- **Prerequisites:** F1-F5; P1; P2; E2; explicit deployment authorization.
- **Steps:**
  1. Freeze the approved manifest and record its SHA-256 digest.
  2. Build the genesis with `svc-node mainnet build-genesis` using the pinned
     digest; publish the genesis and SHA-256 sidecar.
  3. Verify the genesis with `svc-node mainnet verify-genesis
     --expect-digest <published> --expect-sha256 <published>` so a structurally
     valid but different manifest or genesis file fails closed.
  4. Sign the release bundle and record the signatures and trust threshold.
  5. Deploy only to the authorized hosts and record the deployment log and
     hashes.
  6. Obtain independent verification of the genesis hash, bundle signature and
     deployed artifact before any activation.
- **Acceptance evidence:** reproducible genesis hash; sidecar hash match;
  `verify-genesis` exit 0; signed bundle; independent verifier note; deployment
  log; explicit activation authorization. No production key generation outside
  the approved ceremony.
- **Dependencies:** F1-F5, P1, P2, E2.
- **Remote executability:** No. **Status:** BLOCKED (policy approved; GO
  authorization/genesis/release/deployment open).

### E2 - Signed release bundle, release trust keys and independent artifact verification

- **Owner:** Founder (trust keys and threshold); release engineer (build and
  sign); independent verifier (artifact check).
- **Approved working policy (2026-12-13):** the release must be signed and
  reproducible; independent verification and a separate security review are
  required; implementer-run tests are not independent verification. Exact
  record: `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md`.
- **Remaining founder decisions:** release trust keys, threshold and key-holder
  identities; signing ceremony and signed bundle; SBOM and checksums; a second
  person's independent rebuild and hash comparison; a separate security review.
- **Prerequisites:** approved release trust model; reproducible build; signing
  keys and ceremony; SBOM and checksum publication process.
- **Steps:**
  1. Record release trust keys, threshold and key-holder identities.
  2. Build the release artifacts reproducibly from the frozen candidate.
  3. Sign the bundle and publish the SBOM, checksums and signatures.
  4. Have a second person rebuild and compare the hashes independently.
  5. Record the verification statement and any exceptions.
- **Acceptance evidence:** signed bundle; reproducible hash match; independent
  verifier statement; SBOM and checksums; trust threshold and signer identities;
  no unsigned artifact in the release.
- **Dependencies:** F1, F5, F6.
- **Remote executability:** Partially (build and verification can be remote;
  signing requires the approved keys). **Status:** BLOCKED (policy approved;
  keys/signing/independent verification open).

### O1 - Public testnet operations and real-network drills

- **Owner:** Operations owner (execution); founder (public-operation
  authorization).
- **Approved working policy (2026-12-13):** a real public testnet with
  independent operators, monitoring, validator-failure drills and documented
  results is required before Mainnet activation. Exact record:
  `docs/evidence/2026-12-13-founder-seven-blocker-policy/DECISION.md`.
- **Remaining founder decisions:** approved testnet chain ID, network ID,
  genesis and seeds; founder authorization for public operations; authorized
  infrastructure and endpoints; independent operators; drill results and an
  independent review.
- **Prerequisites:** approved testnet chain ID, network ID, genesis and seeds;
  authorized infrastructure; public-endpoint authorization; monitoring and
  incident runbooks; no production secrets.
- **Steps:**
  1. Record the approved testnet configuration and keep production values
     separate.
  2. Deploy the testnet on authorized infrastructure and publish only the
     approved endpoints.
  3. Run firewall/NAT, cross-site latency, DDoS/alert-storm, partition/rejoin and
     public incident exercises.
  4. Collect monitoring, alert and incident evidence for distinct hosts.
  5. Obtain independent review and founder authorization for continued public
     testnet operations.
- **Acceptance evidence:** approved testnet config; running public testnet;
  drill evidence with timestamps; monitoring and alert records; incident log;
  founder authorization. No mainnet and no production keys.
- **Dependencies:** F1, F2, founder authorization, authorized infrastructure.
- **Remote executability:** Partially (config and runbooks); public
  infrastructure needs authorization. **Status:** BLOCKED (policy approved;
  testnet identity/infrastructure/drills open).

## 5. Prepared action packages (5)

### F4 - Vesting-month rule

- **Owner:** Founder. **Prerequisites:** D8 allocation context.
- **Steps:** choose calendar month or fixed 30-day month; record the rule in the
  decision register; validate the manifest vesting cadence on non-production
  data; obtain review.
- **Acceptance evidence:** signed decision; manifest cadence validation; reviewer
  note. **Status:** PREPARED (decision template); not decided.

### R1 - Branch protection and required checks

- **Owner:** Repository administrator. **Prerequisites:** admin rights.
- **Partial state (2026-12-13):** ruleset `SVC Main Branch Protection`
  (id `29397647`) exists but is `enforcement: disabled` by founder preference.
  It must not be re-enabled, modified, deleted, bypassed or weakened by this
  work. When configured it covers `~DEFAULT_BRANCH` and `~ALL` and enforces
  deletion, non-fast-forward, update, linear history, a PR with three approvals
  and last-push approval, code quality and required signatures. It does not
  enforce the 16 required status checks. `current_user_can_bypass` is `never`.
  The automation token has `admin=false`, so it cannot change the ruleset.
- **Steps:** wait for the founder to authorize re-enabling the ruleset; scope
  linear history and signatures to `main` or exclude feature branches; add the
  16 PR contexts to the ruleset in `docs/GITHUB-BRANCH-PROTECTION.md`; enable
  strict status checks; decide the automation signing or human-commit path; test
  with a failing-check PR and a direct push.
- **Acceptance evidence:** active ruleset with 16 required contexts;
  failing-check PR cannot merge; direct push rejected; signed or approved
  publication path recorded; audit-log or screenshot evidence. **Status:**
  PREPARED (ruleset disabled by founder preference; required checks missing;
  R1 open).

### P1 - Production signer hardware

- **Owner:** Founder; physical security engineer. **Prerequisites:** selected
  HSM/TPM/KMS or remote signer; anti-rollback watermark.
- **Steps:** configure the device; record attestation; attempt a watermark
  rollback and confirm refusal; rehearse backup, restore and failover without
  double-signing; independent review.
- **Acceptance evidence:** device attestation; rollback-refusal log; backup and
  failover records; independent reviewer note. **Status:** PREPARED (adapters);
  no hardware.

### P2 - Physical validators and operators

- **Owner:** Founder-approved operators; coordinator; independent reviewer.
- **Prerequisites:** founder-approved active set (at least four); distinct
  physical hosts; signed operator attestations.
- **Steps:** assign roles; verify host independence; run the six-host kit if six
  are approved, otherwise adapt it to the approved size; run power-loss,
  partition/rejoin, disk-full and clock-skew drills; run
  `scripts/multihost/verify_evidence.py`; obtain review.
- **Acceptance evidence:** `status: ok`; multi-host and non-orchestration-only
  scope; distinct machines matching the approved size; signed attestations; one
  genesis hash; zero key transfer; partition/rejoin timestamps; verifier exit 0;
  drill records. **Status:** PREPARED (kit); not executed.

### O2 - Production monitoring, alerting, on-call and incident response

- **Owner:** Operations owner. **Prerequisites:** O1 or authorized production
  infrastructure; monitoring stack; paging provider.
- **Steps:** deploy monitoring with real retention and multi-host targets;
  configure paging and escalation; approve a named on-call rotation and service
  levels; run a real incident exercise with an independent reviewer and decision
  log.
- **Acceptance evidence:** monitoring deployment record; paging and escalation
  configuration; approved rotation and service levels; incident exercise record;
  reviewer note. **Status:** PREPARED (software); no production deployment.

## 6. Post-launch action packages (1)

### E1 - Optional external audit

- **Class:** post-launch assurance under `F-POLICY-2026-12-15-LAUNCH`.
  Not a pre-launch gate; tracked with an owner state and a target date in
  `docs/LAUNCH-BLOCKER-LEDGER.md`.
- **Owner:** Founder; external auditor. **Owner state:** UNASSIGNED until a
  named external party exists.
- **Prerequisites:** funded engagement; audit scope; candidate freeze.
- **Steps:** engage the auditor; review `docs/AUDIT-PACKAGE.md`; deliver the
  scope; receive a signed report; fix or explicitly accept every Critical/High
  finding; record auditor identity and date.
- **Acceptance evidence:** signed audit report; finding disposition; founder
  acceptance for any residual risk; auditor identity and date.
- **Status:** POST-LAUNCH (optional); no auditor. Public review of the
  published source, SBOM and checksums can start at launch; see
  `docs/AUDIT-SCOPE.md`.

## 7. Remotely executable work in this round

Completed without founder, administrator, physical, auditor, production-secret
or paid-infrastructure access:

- reconciled the 13-row denominator and the 5 PREPARED / 7 BLOCKED / 1
  POST-LAUNCH split;
- added the action packages above and the seven-row execution summary;
- corrected the six-validator wording so the register uses the
  founder-approved active set with a four-validator one-fault-tolerance floor;
- recorded the founder working-policy approval `F-POLICY-2026-12-13` in the
  decision register, the blocker register and these packages;
- extended the offline register checker to verify the action-package coverage,
  the policy decision record and the seven-row summary;
- recorded the validation output in
  `docs/evidence/2026-12-13-founder-seven-blocker-policy/`.

No hard blocker was closed. No numeric parameter, custody address or
arrangement, genesis time, signing threshold, activation time, production key,
genesis, signature, deployment or launch was approved. No software readiness
percentage changed.

## 8. Non-claims

This document does not claim physical host validation, external third-party
audit, signed release, public testnet operation, production key custody,
production genesis, deployment or launch. No merge, governance activation,
paid infrastructure or public endpoint is authorized by this document.
