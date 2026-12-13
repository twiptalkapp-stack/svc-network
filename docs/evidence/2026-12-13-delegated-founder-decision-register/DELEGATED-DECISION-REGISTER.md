# Delegated founder decision register

Decision ID: `DELEGATED-ROUTINE-2026-12-13`
Date: 2026-12-13
Status: **DOCUMENTATION ONLY — NO IMPLEMENTATION, NO APPROVAL, NO GATE CLOSED**
Delegate: ChatGPT (AI assistant)
Delegated scope: routine technical, design and operational choices only

## 1. Purpose and delegation boundary

The founder has retained every economic, custody, activation and authorization
decision. A narrow delegation covers **routine technical, design and operational
choices**: how a check is expressed, which repository artifact records a fact,
how a tool is wired, how a fail-closed default is preserved, and how evidence is
classified. This document records those delegated choices for F1, F2, F3, F5,
F6, E2, O1 and D12/A2, with the rationale for each.

Three labels are used throughout:

| Label | Meaning |
|---|---|
| `POLICY-BINDING` | An existing founder-approved policy. Preserved here; not re-decided and not delegated. |
| `DELEGATED-ROUTINE` | A routine technical/design/operational choice made under delegation. Documentation-level only. |
| `FOUNDER-ONLY` | A decision reserved to the founder. **Not delegated and not approved by this document.** |

Three evidence classes are used for every remaining gate:

| Class | Meaning | Can repository content satisfy it? |
|---|---|---|
| `REPO` | Verifiable by reading code/docs/tests or running a command in this repository. | Yes. |
| `REAL-WORLD` | Requires physical hardware, independent operators, an external audit, a public network or an actual deployment. | No. |
| `FOUNDER-AUTH` | Requires a recorded, explicit founder authorization. | No. |

A gate is only closable when its required class is actually satisfied. A document
that says a gate is described is **not** a gate that is closed.

## 2. Preserved policies (binding, not delegated)

These are fixed for this record and are **not** reopened:

1. Mainnet chain ID is `svc-mainnet-1`.
2. Maximum supply is 10,000,000,000 SVC; there is no inflation and no minting
   above the cap.
3. Rewards are distributed only from the existing 6,500,000,000 SVC participation
   allocation; they move reserved allocation into circulation and do not
   increase total supply.
4. Treasury-funded validator bond principal remains treasury-owned; it is not a
   reward and is not a grant to operators.
5. Four separate allocation roles are preserved (treasury 500,000,000; founder
   2,500,000,000; other founders 500,000,000; participation 6,500,000,000). The
   intended treasury custody is 2-of-3 across independent custodians, pending
   technical and security validation.
6. Governance is disabled at launch.
7. D12 zero release is the default until a separate explicit approval.
8. A pause-only authority can stop releases but cannot release, redirect, amend
   amounts, or unpause outside the approved process.
9. A pre-existing legacy `RewardPool` is never silently reclassified as
   participation funds; classification must be independently evidenced and the
   migration must fail closed if it cannot be.
10. There is no unilateral Siviio/admin minting authority and no unilateral
    control of treasury funds.

## 3. Per-item register

### F1 — chain identity, genesis time/hash, allocation addresses and custody

**Delegated routine choices (`DELEGATED-ROUTINE`, `REPO`):**

- Keep `config/mainnet.toml` and `config/testnet.toml` fail-closed with
  `REQUIRED_` placeholders rather than filling any value. Rationale: a
  placeholder cannot be mistaken for an approved parameter, and
  `scripts/check-repo-safety.sh` enforces that the placeholders remain.
- Retain the current address format (`svc` + first 20 bytes of
  `SHA-256(ed25519_pubkey)`) **unchanged** until a recorded protocol review.
  Rationale: changing encoding is a protocol change and is out of the delegated
  scope; leaving it unchanged avoids a silent identity change.
- Keep address handling public-key-only via `svc-wallet derive` and
  `allocation-preflight`. Rationale: no private key, seed or production key is
  needed to prepare allocation addresses.

**Preserved policy (`POLICY-BINDING`):** chain ID `svc-mainnet-1`; the four
allocation amounts; four separate allocation roles with intended 2-of-3 treasury
custody.

**Founder-only (`FOUNDER-ONLY`, `REAL-WORLD`/`FOUNDER-AUTH`):** actual public
keys/addresses, named custodians/providers, technical/security validation of the
2-of-3 arrangement, any address-format protocol change, network ID, genesis time,
genesis file and SHA-256.

**Status:** **BLOCKED.** Nothing above supplies an address or custodian.

### F2 — staking/validator parameters, identities, operator separation, self-bond funding

**Delegated routine choices (`DELEGATED-ROUTINE`, `REPO`):**

- Keep staking parameter-gated, disabled by default, with no fallback economic
  values, and reject partial or zero-value enabled configurations. Rationale: a
  missing value must fail closed, never silently default to a number.
- Enforce unique operator addresses and unique consensus keys in the manifest.
  Rationale: operator separation is a schema-checkable safety property.
- Record A2 as a structural policy direction only and **do not implement it**.
  Rationale: A2 requires schema, reward-routing, unbonding-authority and slashing
  changes plus migration and tests; implementing it silently would exceed the
  delegated scope.

**Preserved policy (`POLICY-BINDING`):** at least four independent initial
validators, target six for the drill, permissionless participation with no
arbitrary permanent validator cap; A2 is treasury-funded and treasury-owned as
policy only.

**Founder-only (`FOUNDER-ONLY`, `FOUNDER-AUTH`/`REAL-WORLD`):** all numeric
staking values, validator identities, the self-bond budget, the ownership
matrix, the slashing destination, the operator-principal/operator-deposit
decision, migration approval, and implementation authorization.

**Status:** **BLOCKED.**

### A2 — treasury-funded, treasury-owned initial validator self-bonds

**Delegated routine choices (`DELEGATED-ROUTINE`, `REPO`):**

- Treat A2 as **policy only**; add no owner field, no reward-routing change, no
  unbonding-authority change and no operator deposit. Rationale: a partial A2
  implementation is unsafe (the operator-keyed unbond path could move treasury
  principal) and is not authorized.
- Preserve the internal design review and its preconditions as the record of what
  must be approved before any implementation. Rationale: keeps the safety
  analysis attached to the decision.

**Founder-only (`FOUNDER-ONLY`, `FOUNDER-AUTH`/`REAL-WORLD`):** implementation
authorization, treasury key-control model, operator accountability/operator
deposit, ownership/authority matrix, slashing destination, schema/migration,
reward-pool schedule, numeric values.

**Status:** **BLOCKED.** A2 is not an implementation approval.

### F3 — governance-disabled launch decision and treasury/participation authority

**Delegated routine choices (`DELEGATED-ROUTINE`, `REPO`):**

- Keep `governance.enabled=false`, keep governance execution text-only, and keep
  the immutable approval registry empty. Rationale: no unilateral path may
  spend treasury funds or change parameters.
- Keep D12 Option A as policy only and keep zero release as the default with no
  release code activated. Rationale: no discretionary release key and no release
  without a separate approval.
- Keep the legacy `RewardPool` isolated; never reclassify it silently. Rationale:
  a reclassification would be an unauthorized transfer of meaning and value.

**Preserved policy (`POLICY-BINDING`):** governance disabled at launch; no
unilateral admin control; D12 zero-release default; pause-only authority; legacy
`RewardPool` never silently reclassified.

**Founder-only (`FOUNDER-ONLY`, `FOUNDER-AUTH`):** governance decision ID,
authority and model; treasury/participation spending policy; any numeric release
schedule; activation.

**Status:** **BLOCKED.**

### F5 — signed Mainnet activation authorization

**Delegated routine choices (`DELEGATED-ROUTINE`, `REPO`):**

- Require `svc-node mainnet verify-authorization` to bind chain ID, genesis hash,
  release hash and activation time, and keep any authorization absent/unverified
  until a founder decision. Rationale: authorization must be cryptographically
  bound to exact artifacts, not to a prose statement.
- Keep multi-party signing as the preferred policy. Rationale: reduces
  single-key compromise.

**Founder-only (`FOUNDER-ONLY`, `FOUNDER-AUTH`/`REAL-WORLD`):** trust set, signer
identities, threshold, exact activation statement, signatures and independent
verification.

**Status:** **BLOCKED.**

### F6 — Mainnet genesis generation, signing and deployment

**Delegated routine choices (`DELEGATED-ROUTINE`, `REPO`):**

- Keep `build-genesis`/`verify-genesis` reproducible from the manifest and keep
  placeholder rejection. Rationale: a reproducible, fail-closed genesis is
  checkable; an ad-hoc genesis is not.
- Generate no production genesis, signature or deployment. Rationale: those are
  founder-authorized actions, not routine work.

**Preserved policy (`POLICY-BINDING`):** genesis time is set only after the final
GO; production genesis and deployment require explicit GO.

**Founder-only (`FOUNDER-ONLY`, `FOUNDER-AUTH`/`REAL-WORLD`):** GO authorization,
frozen manifest digest, production genesis, SHA-256 sidecar, signed release,
deployment authorization and deployment evidence.

**Status:** **BLOCKED.**

### E2 — signed release bundle, release trust keys, independent verification

**Delegated routine choices (`DELEGATED-ROUTINE`, `REPO`):**

- Keep reproducible-build tooling (`scripts/test-reproducible-package.sh`) and
  independent package verifiers (`scripts/verify-package.sh`,
  `scripts/test-verify-package.sh`) as the software evidence. Rationale:
  reproducibility is a prerequisite for independent verification.
- Treat implementer tests as **not** independent verification. Rationale: the
  separation is the point of E2.

**Preserved policy (`POLICY-BINDING`):** signed reproducible release, independent
verification, and a separate security review.

**Founder-only (`FOUNDER-ONLY`, `FOUNDER-AUTH`/`REAL-WORLD`):** release trust
keys and threshold, signing ceremony, signed bundle, SBOM/checksums publication,
an independent rebuild/verification, and an external audit.

**Status:** **BLOCKED.**

### O1 — public testnet operations and real-network drills

**Delegated routine choices (`DELEGATED-ROUTINE`, `REPO`):**

- Keep `config/testnet.toml` a `REQUIRED_` placeholder template. Rationale: no
  fabricated testnet identity.
- Provide local/single-host drill harnesses and runbooks, but operate no public
  network and expose no public endpoint. Rationale: public operation is a
  founder-authorized, real-world action.

**Preserved policy (`POLICY-BINDING`):** a real public testnet with independent
operators, monitoring, validator-failure drills and documented results is
required before Mainnet activation.

**Founder-only (`FOUNDER-ONLY`, `FOUNDER-AUTH`/`REAL-WORLD`):** testnet identity,
genesis, seeds, infrastructure/endpoints, public-operation authorization, and
drill evidence from independent hosts.

**Status:** **BLOCKED.**

### D12 — treasury and participation disbursement authority

**Delegated routine choices (`DELEGATED-ROUTINE`, `REPO`):**

- Keep Option A as policy only: deterministic protocol epoch releases under a
  bounded schedule, no discretionary administrator release key, destination
  fixed to the participation reward pool. Rationale: no unilateral release.
- Keep the pause authority stop-only: it cannot release, redirect, amend amounts
  or unpause outside the approved process. Rationale: pause must not become a
  release path.
- Keep the U2 v2 work at specification level and keep the legacy `RewardPool`
  migration fail-closed. Rationale: implementation and migration order are
  founder-only and security-sensitive.

**Preserved policy (`POLICY-BINDING`):** Option A authority model; zero-release
default; pause-only authority; legacy `RewardPool` never silently reclassified;
no unilateral admin minting.

**Founder-only (`FOUNDER-ONLY`, `FOUNDER-AUTH`):** numeric release
amounts/rates/epoch limits/start time/duration/curve, schedule-upgrade and
pause/unpause authority identities and thresholds, custodian separation, legacy
classification policy, migration order, and activation date.

**Status:** **BLOCKED.** D12 Option A is a policy choice, not an implementation
approval.

## 4. What this register does not do

- It does not implement A2, D12, governance, staking, release signing, genesis,
  deployment or any protocol/consensus change.
- It does not approve any numeric economic value; see
  `SIMULATION-ONLY-PARAMETERS.md`.
- It does not approve any address, custodian, signer, threshold, schedule,
  activation or launch.
- It does not close, downgrade or reclassify any blocker in
  `docs/MAINNET-BLOCKER-REGISTER.md`.

## 5. How to verify the repo-verifiable claims

These commands inspect the repository only. They cannot and do not substitute
for `REAL-WORLD` or `FOUNDER-AUTH` evidence.

```bash
# Fail-closed defaults and REQUIRED placeholders are preserved.
bash scripts/check-repo-safety.sh

# Staking is parameter-gated and rejects partial configuration.
grep -n "func ValidateStakingParams" node/internal/ledger/staking.go
grep -n "TestStakingParamsRejectDefaultsAndPartialConfig" node/internal/ledger/staking_test.go

# Manifest enforces unique operators and consensus keys.
grep -n "reuses operator\|duplicated" node/internal/mainnet/manifest.go

# Governance fields are placeholder-gated in the manifest.
grep -n "Governance\|governance\." node/internal/mainnet/manifest.go | head

# No A2 / D12 implementation was added by this record.
git diff --stat HEAD -- node/
```

## 6. Remaining blockers (unchanged)

F1, F2, F3, F5, F6, E2 and O1 remain **BLOCKED**. D12 and A2 remain policy-only.
The smallest real next actions are founder decisions and real-world evidence, not
more documentation:

- F1: address-format protocol review, actual addresses, named custodians, 2-of-3
  technical/security validation.
- F2: numeric parameters, validator identities, self-bond budget, operator
  accountability, implementation authorization.
- F3/D12: governance decision ID/authority/model, spending policy, and any
  numeric release schedule.
- F5/F6: trust set/threshold/signed authorization and explicit GO.
- E2: release trust keys, signing ceremony and independent verification.
- O1: testnet identity, infrastructure, independent operators and drill results.
