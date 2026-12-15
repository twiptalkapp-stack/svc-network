# Mainnet founder authorization pack

Status: **PREPARATION ONLY. NOT AN AUTHORIZATION. NO PRODUCTION ACTION TAKEN.**

This pack tells the founder, the release engineer and any independent reviewer
exactly what is still missing before a Mainnet activation authorization can be
signed, who has to supply each item, and where the result is recorded. It
contains no addresses, no keys, no operators, no signers and no approved
numbers. Every such value is a `REQUIRED_` placeholder until the founder
records it.

Authoritative sources, in order:

1. `docs/MAINNET-BLOCKER-REGISTER.md` - the 13 hard blockers and their counts.
2. `docs/MAINNET-BLOCKER-ACTION-PACKAGES.md` - the step and acceptance package
   for each blocker.
3. `docs/DECISION-REGISTER.md` - decisions D1-D12 and what each one binds.
4. `docs/evidence/2026-12-13-readiness-campaign/CAMPAIGN-REGISTER.md` - the
   evidence log with exact commit and check identifiers.

This pack adds no authority. Where it disagrees with the register, the register
wins.

## 1. Three kinds of evidence

Nothing below is closed by an engineering change alone. Every blocker needs one
of three evidence classes, and each class has a different owner.

| Class | Who can produce it | What it looks like | Can a simulation substitute it |
|---|---|---|---|
| REPO | This repository, CI, or a reviewer reading code | Code, tests, a green check on an exact SHA, a committed evidence file | Not applicable - REPO evidence is the real thing |
| FOUNDER-AUTH | The founder, in writing, naming exact values | A dated decision record under `docs/evidence/`, a signed manifest, a signed GO authorization | No. A simulation can only rehearse the format |
| REAL-WORLD | Independent third parties, real operators, real hardware, a public network | Signed audit report, signed attestations, hardware serials, public chain data, independent verification transcript | No. Local loops, single-host runs and simulation output are never real-world closure |

The distinction matters because a green CI run on this repository proves REPO
properties only. It cannot prove that a validator exists, that an auditor was
engaged, or that a key was held in hardware.

## 2. Blocker register by evidence owner

Counts are unchanged from the register: **13 hard blockers, 0 CLOSED, 6
PREPARED, 7 BLOCKED.** "Founder input needed" lists the exact values a person
must decide. "Third-party evidence needed" lists what no repository change can
produce.

| ID | Blocker | Founder input needed | Third-party evidence needed | Repo state |
|---|---|---|---|---|
| F1 | Chain identity, allocation addresses and custody | Network ID; genesis time; four allocation addresses with custody owners; confirmation that the 2-of-3 treasury arrangement is actually established | Bank/exchange or custodian confirmation that each address is controlled as declared; independent check that no two addresses share a custodian | `svc-wallet derive`, `allocation-preflight`, manifest validation, address-safeguard implementation |
| F2 | Staking parameters, validator identities, operator separation, self-bond funding | Numeric values for 16 parameters; four (target six) validator identities; operator separation model; the funding source under decision A2 and the structural design that makes it acceptable | Operator identity attestations; independent confirmation that operators are distinct legal/technical entities | Staking ledger, A2 design review (internal, not external), parameter validation |
| F3 | Governance-disabled launch and treasury authority | Governance decision ID, authority and model strings; the treasury and participation spending policy; the U2 upgrade timelock authority and threshold if any | Independent security review of the U2 specification as implemented (the existing review is fresh-context internal, NO-GO as written) | Governance fail-closed code, approval registry, U2 v2 specification |
| F4 | Vesting-month rule | Fixed 30-day UTC or calendar-month UTC | None | Both rules implemented and tested; build pinned to fixed 30-day |
| F5 | Signed activation authorization | Trust set (key IDs and public keys), threshold, activation time, the signed authorization itself | Independent verification that the signature set meets the approved threshold over the exact manifest digest | `mainnet verify-authorization`, signer guard, authorization statement format |
| F6 | Genesis build, signing and deployment | The GO authorization, the frozen manifest digest, the deployment window | Independent reproduction of the genesis hash from the published manifest | `mainnet build-genesis`, `verify-genesis`, `preflight` |
| R1 | `main` branch protection and required checks | Whether to re-enable ruleset `29397647` and which checks are required | None | Ruleset exists but is disabled by founder preference; must not be touched by engineering |
| P1 | Production signer hardware | Which device class and vendor; who holds it | Device attestation; an independent reviewer witnessing a rollback attempt being refused | Software signer adapters only |
| P2 | Independent physical validators and operators | Which operators, and the approved active-set size | Six-host drill evidence with serials, attestations, partition/rejoin timestamps, verifier exit 0 | Kit and verifier prepared, never executed |
| E1 | Independent third-party audit | Engagement decision and budget | Signed audit report with no open Critical/High finding | Audit package prepared, nothing transmitted |
| E2 | Signed release bundle and independent artifact verification | Release trust keys and threshold; who signs | A second person independently rebuilding and verifying the published hash and signed bundle | Reproducible package build, `verify-package.sh` |
| O1 | Public testnet and real-network drills | Testnet chain ID, network ID, genesis, seeds; authorization to operate publicly | Real cross-site latency, DDoS and incident exercises with independent observers | Testnet config template, devnet and launch simulation tooling |
| O2 | Production monitoring, alerting, on-call | On-call rotation, escalation policy, service-level targets | A real incident exercise with an independent reviewer and decision log | Monitor, alert rules, incident drill script |

## 3. Order of authorization

The order is forced by dependencies, not preference. Each step is a separate
founder decision; none can be inferred from a later one.

1. **F1 identity and custody.** Network ID, genesis time, four allocation
   addresses. Everything else embeds these.
2. **F2 and F3 values.** Numeric staking parameters, validator identities,
   governance decision fields, treasury policy.
3. **F4 vesting rule.** Small, but it changes genesis.
4. **Build the manifest, then freeze its digest.** From this point the digest
   is the object every signature binds.
5. **E1 audit and the independent reviews.** Fix findings, re-freeze.
6. **E2 release keys, signing ceremony and independent verification.**
7. **F5 signed activation authorization** over the frozen digest.
8. **F6 GO authorization, genesis build, deployment window.**
9. **P1/P2 hardware and operators** in place before the activation time.
10. **O1/O2 testnet and operations** completed before step 7 is signed.

Steps 5, 6, 9 and 10 need people outside this repository. Engineering cannot
compress them, and reporting a simulation as if it satisfied one of them would
be a false claim.

## 4. What the founder has to hand over

Each item lands in a named place. The templates in `docs/templates/` show the
shape; they hold no values.

| Handover | Lands in | Template |
|---|---|---|
| Four allocation addresses with custody owners | `docs/templates/allocation-wallet-register.json` shape, then the manifest `allocations` | `allocation-wallet-register.json` |
| Treasury 2-of-3 custodian identities and the validation method | `treasury-custodian-register.json` shape, then the F3 decision record | `treasury-custodian-register.json` |
| Validator names, operators, consensus public keys, signer endpoints | `validator-operator-register.json` shape, then manifest `validators` | `validator-operator-register.json` |
| Release signer key IDs, public keys, threshold | `release-signer-register.json` shape, then the E2 decision record | `release-signer-register.json` |
| Signed review of the frozen manifest | `production-manifest-review-checklist.md` | `production-manifest-review-checklist.md` |
| Final GO authorization | `final-go-authorization.md` | `final-go-authorization.md` |

Rules that apply to all six:

- A public key or address may be recorded. A private key, seed phrase, password
  or recovery share may never be recorded, transmitted through this repository,
  or pasted into a review document.
- Every identity is recorded as an identifier plus the evidence that ties the
  identifier to a real custodian. An identifier alone is not custody evidence.
- Nothing is filled in by an engineer. A blank field stays blank until the
  founder names the value.

## 5. Numerical parameters

The 16 staking parameters and the non-parameter numbers are listed in
`docs/MAINNET-PARAMETERS-IMPLEMENTED-VS-PROPOSED.md`, with the code location,
the validation rule, the test that covers it and the approval status. Summary:

- **Implemented and tested:** every parameter is read, validated and enforced.
- **Approved:** none of the numeric values. The only approved numbers are the
  10,000,000,000 SVC supply cap and the allocation tranche policy recorded in
  the F1 decisions.
- **Proposed:** the values in `docs/F2-STAKING-DECISION-PACKAGE.md` section 3.
  They are compatible with the code. Compatibility is not approval.

No document in this repository may present a proposed value as a default that
applies if the founder stays silent.

## 6. What this pack does not authorize

Reserved actions that remain prohibited until the founder signs the relevant
decision, and that no engineering change can perform:

- generating production keys, production genesis or a production manifest;
- signing a genesis, a release bundle or an activation authorization;
- deploying to any public network, opening ports, publishing seeds;
- activating a chain, moving funds, contacting applicants or operators;
- merging to `main`, re-enabling branch protection, or declaring Mainnet GO.

Simulation output - including every run recorded in
`docs/evidence/2026-12-13-readiness-campaign/CAMPAIGN-REGISTER.md` - is REPO
evidence. It must never be presented as real-world gate closure.

## 7. Founder questions

Answer these in writing, one decision record each. Until then the register
stays at 0 CLOSED.

1. **F1:** What network ID and genesis time are approved, and which four
   custodians hold the four allocation addresses? Has the 2-of-3 treasury
   arrangement been established in practice, and who validated it?
2. **F2:** Which numeric values do you approve for the 16 staking parameters,
   and which four (or six) operators are the initial active set? Under A2, is
   the treasury-funded self-bond a temporary bootstrap with a defined
   transition, and who controls the operators meanwhile?
3. **F3:** What governance decision ID, authority and model strings are
   approved, and what is the treasury and participation spending policy at
   launch? Is the U2 upgrade timelock in scope for launch or deferred?
4. **F4:** Fixed 30-day UTC or calendar-month UTC for the vesting rule?
5. **E1:** Is an independent audit engaged, with what scope and budget? Should
   launch wait for it, or is a documented residual-risk acceptance intended?
6. **E2/F5:** Who are the release and activation signers, what is the
   threshold, and who independently verifies the artifacts?
7. **P1/P2:** Which signer hardware and which operators, and who is the
   independent reviewer for the drills?
8. **O1/O2:** Is a public testnet approved, with which identity and
   infrastructure, and who is on call for the drills?
9. **R1:** When should ruleset `29397647` be re-enabled, and which checks
   become required?
10. **F6:** What is the earliest date you would sign a GO authorization, given
    that steps 5, 6, 9 and 10 need third parties?

## 8. Reviewer checklist

A reviewer asked to confirm "is this ready" should be able to answer all of the
following from committed evidence, without trusting a summary:

- Every row of section 2 names a FOUNDER-AUTH or REAL-WORLD item that is still
  open, and no row is marked closed by a REPO artifact.
- `svc-node mainnet verify` and `mainnet preflight` fail on the current
  templates. A pass would mean a placeholder leaked into a production path.
- `python3 scripts/mainnet/check_authorization_pack.py` passes: templates hold
  no values and no key material.
- `python3 scripts/mainnet/check_blocker_register.py` reports 13 rows, 0
  CLOSED, and matching action-package IDs.
- The campaign register records the exact SHA of every claim it makes.
