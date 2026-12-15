# Mainnet launch-minimum assessment

Date: 2026-12-12
Verdict: **NO-GO**
Single authoritative full blocker register: `docs/MAINNET-BLOCKER-REGISTER.md`.
Canonical software-only register: `docs/MAINNET-GO-GATE-CHECKLIST.md`,
section "Canonical software-only gate register".

This assessment answers one question: what is the smallest secure,
operationally coherent Mainnet release that could be authorized, and which
remaining items are hard launch blockers versus safely deferrable upgrades.
It reuses the existing tests, reviews and simulations. It does not merge,
deploy, generate a mainnet genesis, access production keys, sign a release,
activate governance or authorize mainnet.

## 1. Candidate SHAs and exact-head evidence

| Item | Exact SHA / run | State |
|---|---|---|
| `main` | `302a1d0e741277706c35633ef7961db37c446154` | Baseline. Push runs success: devnet `48949605148`, simulation `48949605151`, launch-simulation `48949605154`, build-windows-validator `48949605149`, ops-alerts `48949604992` |
| PR #55 | `652a1b6be0e4d56ccd8177b3f0be58baa6e84235` | Devnet run `48956871384` success |
| PR #56 | `0fcae0cc673a809111d6c0fc869238b3151380cd` | Devnet run `48964207561` success |
| PR #57 | `728ca18fc8513c23c14295fae7f3cf50bf744bfe` | Devnet `48975794041`, simulation `48975796633`, launch `48975799117`, ops `48975801876`, Windows build `48975804481` all success |
| PR #58 code head | `53bbe97da0edd77d65413a615dfa9686f8d1cd00` | Devnet `48979868687` success; simulation `48979870684` cancelled by the newer dispatch |
| PR #58 docs head | `6b659039658835a3e1e03a00026409a56a322785` | 14/14 check-runs success; devnet `48980638104` and simulation `48980639904` success; docs/evidence-only after `53bbe97` |
| Integration branch | `d0be53f1eb7d6cc306068ce87b4e89add16e9497` | Devnet `48980688168`, launch `48980690335`, simulation `48980692476`, windows-gui `48981482092` success. Contains the PR #43 merge `02991b7`; not the minimal protocol release candidate |
| PR #43 Windows preview | `c0265f4e1236ad869f0cdd11437f0cae75a15b54` | windows-gui `48796428014`, devnet `48796428080` success. Separate preview; excluded from the protocol launch minimum |
| S21-S25 follow-up | `ce6959649f0554bbda84922d27df8d1e004c02ea` | PR #59 (`followup/initchain-binding`), stacked on PR #58 head `6b65903`; code tree `282dac9`; docs-only after prior head `45eeb9c7758214fbefcfe2196d9599357526a712`. Current head: devnet `49003198668`, simulation `49003201226`, launch `49003204087`, ops `49003206602`, Windows `49003209097`; 19/19 check-runs success. Prior head: devnet `49001974157`, simulation `49001976307`, launch `49001978643`, ops `49001981015`, Windows `49001983196`; also 19/19. Independent reviews APPROVE at `786e14c`, `bbbac5c` and `282dac9` |

PR stack dependencies:

- PR #55 targets `main`.
- PR #56 targets `main` and contains PR #55 head `652a1b6`.
- PR #57 targets `fix/gov-approval-binding` at `0fcae0c`.
- PR #58 targets `fix/gov-escrow-and-trust-duplicates` at `728ca18`.
- The integration branch combines #55-#58 and the resolved PR #43 merge.
- The minimal protocol release candidate is the PR #58 node tree at `6b65903`
  (code `53bbe97`) plus PR #59 (`followup/initchain-binding`), whose code tree
  is `282dac9` and current exact head is `ce69596` (docs-only after `45eeb9c`).
  PR #43 is not part of that minimum.

Both `45eeb9c` and `ce69596` passed devnet, simulation, launch-simulation,
ops-alerts and Windows workflows, 19/19 check-runs each. No code changed after
`282dac9`; later commits are docs/evidence-only.

## 2. Launch-minimum definition

The smallest secure, operationally coherent Mainnet release is:

- a public SVC chain with the fixed 10,000,000,000 SVC supply and approved
  allocations;
- CometBFT v0.38.x BFT consensus with one-block finality;
- ed25519 account, validator and node keys;
- PoS staking enabled with founder-approved D2-D5 parameters, validator
  identities, operator separation and self-bond funding;
- a fee/spam-resistance policy (a zero-fee public chain is not acceptable);
- a mainnet runnable node and a reproducible mainnet genesis built from the
  approved manifest;
- governance **disabled** at launch, with activation deferred;
- a production signer with an external anti-rollback watermark;
- physical validators for the founder-approved active set (at least four, the
  one-fault-tolerance floor; the six-host kit is a recommended drill target),
  public-testnet operations and real network drills;
- branch protection, a signed release bundle and independent artifact
  verification;
- explicit founder activation authorization.

Out of scope for the launch minimum: governance activation, post-quantum
migration, the Windows dashboard/service preview, nonessential GUI polish,
legacy-state migration, and advanced operational dashboards.

## 3. A/B classification

`A` means a hard launch blocker for consensus safety, funds/supply integrity,
validator operation, recovery, release integrity or key custody. `B` means
safely deferrable to a post-launch upgrade with the stated rationale.

| ID | Item / PR / finding | Class | Rationale | Evidence | Closure owner |
|---|---|---|---|---|---|
| A1 | Mainnet profile and start path | A | Gated mainnet start/ABCI path implemented: `--ack-mainnet` plus a pinned manifest digest, remote signer checks, genesis sidecar and manifest binding. Exact-head CI at `ce69596` and prior `45eeb9c` passed. | `node/cmd/svc-node/start_cmd.go`, `start_cmd_test.go` | Software + founder values |
| A2 | Mainnet genesis builder | A | `mainnet build-genesis` builds a deterministic genesis from a validated manifest, requires the pinned manifest digest and writes a SHA-256 sidecar; `verify-genesis` checks the result. Exact-head CI at `ce69596` and prior `45eeb9c` passed. | `node/cmd/svc-node/mainnet_cmd.go`, `node/internal/mainnet/genesis.go` | Software + founder values |
| A3 | Fee and spam-resistance policy | A | Fee policy is enforced for mainnet transactions, credited to treasury, withheld from vesting claims and covered by regression tests. Founder must still choose the final minimum fee and any rate limits. | `node/internal/ledger/tx.go`, `fee_test.go`; D6 | Software + founder |
| A4 | Chain ID, network ID, genesis time, genesis hash, allocation addresses and custody | A | The Mainnet chain ID `svc-mainnet-1` is approved (2026-12-13). The network ID, genesis time, genesis hash, allocation addresses and custody are not approved; the manifest and network profiles remain placeholders. | D7/D8; `docs/evidence/2026-12-13-founder-chain-id-decision/DECISION.md`; `docs/NETWORKS.md`; `docs/MAINNET-MANIFEST.md` | Founder |
| A5 | Staking parameters, validator identities, operator separation and self-bond funding | A | PoS is required by the manifest. D2-D5 values are undecided, and only the treasury bucket is liquid at genesis. | `docs/DECISION-REGISTER.md`; `docs/MAINNET-MANIFEST.md` | Founder |
| A6 | Production signer custody | A | Mainnet rejects the file signer and requires an HSM/remote/TPM/KMS signer with an external watermark. No physical device was tested. | `node/internal/mainnet/manifest.go:279,585`; D9 | Founder + physical |
| A7 | Physical validators/operators for the founder-approved active set | A | The kit is prepared but not executed. No signed attestations, no distinct physical hosts, no power-loss or partition drill. At least four validators is the one-fault-tolerance floor; the six-host kit is a recommended drill target, not a protocol requirement. | `docs/physical/README.md`; `docs/physical/SIX-INDEPENDENT-OPERATOR-KIT.md` | Physical |
| A8 | Public testnet and real-network drills | A | No public testnet, firewall/NAT, cross-site latency, DDoS or public incident exercise exists. | `docs/MAINNET-CANDIDATE-STATUS.md`; `docs/OPERATIONS-READINESS.md` | Physical/external |
| A9 | Independent third-party audit | B | Reclassified by `F-POLICY-2026-12-15-LAUNCH`: an optional external audit or endorsement is not a universal pre-launch gate. An unresolved critical defect or unverified essential control stays an A item under its own entry. Public review of the source, SBOM and published checksums can start at launch. | `docs/evidence/2026-12-15-founder-launch-policy-clarification/DECISION.md`; `docs/AUDIT-SCOPE.md`; `docs/evidence/2026-12-12-independent-review/` | Post-launch / external |
| A10 | Branch protection and required checks | A | `main` protection is not active; the automation identity receives HTTP 403 and the ruleset list is empty. | `docs/evidence/2026-12-12-branch-protection/` | Repository admin |
| A11 | Signed release bundle, release trust keys and independent artifact verification | A | No production release key, signed bundle or independent artifact check exists. | `docs/MAINNET-LAUNCH.md`; `docs/OPERATIONS-READINESS.md` | Founder + external |
| A12 | Production monitoring, alerting, on-call and incident response | A | Only loopback/single-host exercises exist. No pager, retention, on-call rotation or real incident exercise. | `docs/OPERATIONS-READINESS.md` | Operational |
| A13 | Consensus parameters (D1) approved and bound | A | Manifest records consensus parameters; effective values are bound into the digest, genesis document and start checks. Founder must still approve the final D1 values. | D1; `node/internal/mainnet/manifest.go`, `genesis.go` | Founder + software |
| A14 | Governance launch decision (disabled) | A | The manifest requires a non-placeholder governance decision ID, authority and model even when governance is disabled. This is a paper decision, not activation. | `node/internal/mainnet/manifest.go:188-194`; D10/D12 | Founder |
| A15 | Exact vesting-month rule | A | The founder must choose fixed 30-day or calendar-month UTC. The fixed 30-day path is already implemented; calendar-month needs a versioned binding. | D8; `docs/MAINNET-GO-DECISION-PACKAGES.md` section 2; `node/internal/vesting` | Founder |
| A16 | Explicit founder mainnet activation authorization | A | Required before any genesis, deployment or activation. Not created here. | `docs/MAINNET-GO-DECISION-PACKAGES.md` section 5 | Founder |
| A17 | Mainnet genesis generation, signing and deployment | A | Explicitly outside this session and not authorized. | `docs/MAINNET-LAUNCH.md`; `docs/NETWORKS.md` | Founder |
| B1 | Governance activation (D10/D12) | B | Launch with governance disabled. The supply is fixed, no minting path exists, and treasury spending can use off-chain multisig. The participation pool stays locked until a post-launch governance upgrade. | `node/internal/ledger/governance.go`; empty approval registry; `docs/GOVERNANCE.md` | Post-launch |
| B2 | Post-quantum migration | B | Ed25519 is the v1 scheme. The PQ registry is isolated and not imported by consensus, ledger, wallet or signer. | `docs/POST-QUANTUM-READINESS.md`; `node/internal/pqc` | Post-launch |
| B3 | Windows dashboard/service preview (PR #43) | B | Separate module, unsigned, outside the required-check list, not needed for consensus. Do not promote without signing and reproducibility. | PR #43 body; N-6 in `docs/evidence/2026-12-12-independent-review/` | Post-launch |
| B4 | Legacy v1-to-v2 unbonding migration fix | B | A fresh mainnet genesis has no legacy unbonding entries. Fix in the first coordinated upgrade. | independent-review residual risk; migration tests | Post-launch |
| B5 | Public light-client distribution and checkpoint publisher policy (D13) | B | The chain can launch without public light clients. If public light clients are in the launch, this becomes A. | `docs/MAINNET-GO-DECISION-PACKAGES.md` section 1; `node/internal/lightclient` | Post-launch / scope decision |
| B6 | Advanced operational dashboards, retention and alert polish | B | The minimum monitor, alert rules and runbook exist. Production deployment is A; dashboards and retention tuning are B. | `scripts/ops/`; `docs/OPERATIONS-READINESS.md` | Post-launch |
| B7 | Calendar-month vesting comparison | B | Fixed 30-day is already implemented. Calendar-month is an alternative only if the founder chooses it. | `node/internal/vesting`; D8 | Post-launch / founder choice |
| B8 | Governance parameter-change executor and treasury authority | B | Deferred with governance activation. | `docs/GOVERNANCE-LEDGER-INTEGRATION.md` | Post-launch |
| B9 | Windows installer, service and updater polish | B | The verified Windows CLI/node package is already in the release. An MSI/MSIX installer, background service or updater is not needed for consensus or validator operation. | PR #55/#58 CI; `docs/WINDOWS-GUI-PLAN.md` | Post-launch / optional |
| B10 | Documentation polish and nonessential roadmap features | B | Does not affect consensus, funds, recovery or release integrity. | repository docs | Post-launch |

Closed findings, listed for completeness and not remaining blockers:

- H-1 governance escrow transfer/claim chain halt: fixed and independently
  verified at `00a6ce1`.
- P-1 mainnet founder trust duplicate key: fixed and verified.
- P-2 release trust non-canonical duplicate: fixed and verified.
- F-25/F-26 governance approval binding and checkpoint publisher duplicate
  keys: fixed.
- F-27/F-28/F-29/F-30 escrow halt, founder/release trust duplicates and
  evidence overclaim: fixed.
- G-1..G-4 genesis trailing data, duplicate/missing validators, manifest
  consensus/operator binding, escrow allocation: fixed.
- N-1 module-account slash destination: fixed at `53bbe97`.
- N-2 trailing transaction bytes: fixed at `53bbe97`.
- N-3 `genesis.Validate` part: fixed at `53bbe97`; `InitChain` residual fixed
  at `a7f77e5`, strengthened with `InitialHeight == 1` at `282dac9`, and
  independently approved.
- N-5 evidence traceability: resolved by
  `docs/evidence/2026-12-12-release-candidate-traceability/`; the historical
  bundle is not rewritten.

## 4. Hard blocker detail

### A1/A2 — Mainnet start and genesis builder

The gated mainnet start path and deterministic genesis builder are implemented,
locally tested and exact-head CI verified at `ce69596` (and prior `45eeb9c`).
A mainnet node still
cannot start without `--ack-mainnet` and a founder-published manifest digest,
and the builder requires the same digest before writing a genesis plus SHA-256
sidecar. `start --check-only` runs the identical gate and reports the resolved
identity without starting a process or touching app state, so the rehearsal
cannot pass where a real start would fail. The chain ID `svc-mainnet-1` is approved. Founder values for the
network ID, genesis time, allocations, staking parameters, validator identities
and self-bond funding are still required before a real genesis can be built.

### A3 — Fees

The ledger enforces the manifest fee policy for mainnet transactions, credits
the fee to treasury, withholds the fee from vesting-claim proceeds and rejects
below-minimum fees. Regression tests cover the mainnet paths. The founder must
still approve the final minimum fee and any additional rate limits.

### A4/A5/A14/A15/A16 — Founder inputs

The manifest validator rejects placeholders in chain identity, allocations,
staking, validators, seeds, governance and activation. It does not choose
values. The only liquid genesis bucket is the treasury, so the founder must
also decide how validator self-bonds are funded. These are founder actions,
not software defaults.

### A6/A7/A8 — Custody and physical operations

The mainnet manifest rejects the file signer. HSM, remote, TPM and KMS modes
are declarations in the current code; no physical device, attestation or
anti-rollback test exists. The six-operator kit is prepared but not executed;
there are no signed operator attestations, no distinct physical hosts and no
power-loss, partition or disk-full drill. Loopback, VM and netns runs are not
substitutes.

### A9/A10/A11 — Independent audit, branch protection, signed release

The fresh-context reviews are useful independent software reviews, but they are
not a signed third-party audit. Branch protection is not active. No production
release key exists and no signed bundle or independent artifact verification
was performed. These are external/admin release-integrity gates.

### A12/A13 — Operations and consensus parameters

Production monitoring, paging, retention and on-call are not in place. The
manifest records consensus parameters and the effective set is bound into the
digest, genesis and start checks; the founder must still approve the final D1
values. Both are launch blockers for a secure public network.

## 5. What can be closed today entirely in software

Closed today:

- N-3 `InitChain` direct-start binding: `a7f77e5` plus the `InitialHeight == 1`
  gate at `282dac9`; independent review APPROVE, exact-head CI at `ce69596`
  (and prior `45eeb9c`) passed.
- N-5 evidence traceability: exact heads recorded in the traceability file.

Software-verified but not release-closed:

- A1 mainnet runnable profile and start path.
- A2 mainnet genesis builder.
- A3 fee/spam-resistance enforcement.
- A13 consensus-parameter binding in the manifest/genesis.

These four are implemented, unit-tested and exact-head CI verified at
`ce69596` (and prior `45eeb9c`). They cannot be verified end-to-end until the founder supplies the
values in A4/A5, and they cannot be released until the physical, admin and
external gates are closed.

Requires founder decision:

- Chain ID, network ID, genesis time, genesis hash.
- Allocation addresses and custody.
- Staking parameters D2-D5.
- Validator identities, operator separation and self-bond funding.
- Fee model, minimum fee and fee destination.
- Signer model and release trust keys/threshold.
- Seeds and persistent peers.
- Governance decision/model/authority for a disabled launch.
- Exact vesting-month rule.
- Explicit activation authorization.

Requires repository administrator:

- `main` branch protection, required checks, linear history and bypass policy.

Requires physical/external operations:

- HSM/TPM/KMS or remote signer with a tested anti-rollback watermark.
- Physical hosts and signed operator attestations for the founder-approved
  active set (at least four; the six-host kit is a recommended drill target).
- Public testnet, firewall/NAT, cross-site latency, DDoS and public incident
  response.
- Independent third-party audit and independent artifact verification.
- Signed release ceremony.

## 6. Shortest blocker list and fastest safe path

Shortest mandatory list:

1. Founder records the launch inputs in A4/A5/A14/A15 and authorizes the
   software work.
2. Software closes A1, A2, A3 and A13 with regression tests, exact-head CI and
   an independent delta review.
3. Production signer hardware is procured, configured, tested and independently
   reviewed (A6).
4. Physical validators for the founder-approved active set (at least four) and
   a public testnet exercise the network, including power-loss, partition,
   disk-full, firewall/NAT and restart drills (A7/A8/A12). The six-host kit is
   a recommended drill target, not a protocol requirement.
5. No unresolved critical defect or unverified essential control remains. An
   optional external audit (A9) is post-launch and is not a precondition.
6. Branch protection is active, the release is reproducible and signed, and a
   second person verifies the artifact (A10/A11).
7. The founder generates and signs the genesis and release bundle, then issues
   explicit mainnet authorization (A16/A17). These steps are outside this
   session and require separate authorization.

Fastest safe path is therefore not "today". The software work in step 2 can
start immediately, but steps 1 and 3-7 require founder, admin, physical or
external action. A realistic schedule depends on audit and hardware lead
times; no date is claimed here.

## 7. Verdict

**NO-GO.**

The software candidate is substantially complete for the local/devnet and
reviewed protocol paths, but the launch-minimum Mainnet release is not
demonstrably satisfied. The hard blockers are:

- mainnet profile/start path, mainnet genesis builder, fee enforcement and
  consensus-parameter binding (software, plus founder values);
- founder decisions for chain identity, allocations/custody, staking, fees,
  signer model, release trust, seeds, governance-disabled launch, vesting rule
  and activation authorization;
- production signer hardware with anti-rollback;
- physical validators for the founder-approved active set (at least four) and
  public-testnet operations;
- branch protection, signed release and independent artifact verification
  (post-launch: an optional independent third-party audit);
- explicit founder mainnet authorization.

None of these is waived. No physical evidence is claimed. No simulated host is
treated as a real independent production validator.

## 8. Non-claims

- No merge, deployment, mainnet genesis, production key access, release
  signing, governance activation or mainnet authorization occurred.
- The integration branch `d0be53f` is not the minimal protocol release
  candidate; it includes the PR #43 Windows preview.
- The fresh-context reviews are independent simulation reviews, not a signed
  third-party audit.
- The follow-up through `282dac9` is exact-head CI verified at PR #59
  `ce69596` (docs-only after `45eeb9c`); evidence includes local tests,
  simulation and independent reviews.
- MAINNET remains **NO-GO**.
