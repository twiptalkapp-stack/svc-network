# Founder decision record: working policy for the seven blocked Mainnet hard blockers

Decision ID: `F-POLICY-2026-12-13`
Date: 2026-12-13
Status: **APPROVED - working policy only**
Applies to: `F1`, `F2`, `F3`, `F5`, `F6`, `E2`, `O1`

## Decision

The founder approves the following working policy for the seven blocked
non-software Mainnet hard blockers. This is a policy approval. It does not
approve any numeric parameter, custody address or arrangement, genesis time,
signing threshold, activation time, production key, genesis, signature,
deployment or launch.

### F1 - chain identity, genesis time and allocation custody policy

- Preserve the approved Mainnet chain ID `svc-mainnet-1`.
- Preserve the approved allocations:
  - treasury: 500,000,000 SVC;
  - founder: 2,500,000,000 SVC;
  - other founders: 500,000,000 SVC;
  - participation: 6,500,000,000 SVC;
  - total: 10,000,000,000 SVC.
- Set the genesis time only after a final Mainnet GO decision.
- Allocation custody must be separately and independently secured. No single
  hot wallet may control the supply.

### F2 - staking, validator and parameter policy

- At least four independent initial validators.
- Target six validators for the operational drill.
- Permissionless participation, with no arbitrary permanent validator cap.
- Numeric staking, commission, slashing and unbonding parameters must be
  validated before a separate founder approval.

### F3 - governance policy

- Governance is disabled at launch.
- Later activation requires a separate explicit founder approval and a
  verifiable process.
- No unilateral Siviio administrative control over treasury funds or minting.

### F5 - activation authorization policy

- The signed authorization must bind the chain ID, genesis hash, release hash
  and activation time.
- Multi-party signing is preferred.

### F6 - production genesis and deployment policy

- Production genesis generation and deployment occur only after every mandatory
  gate passes and the founder issues an explicit Mainnet GO authorization.

### E2 - release assurance policy

- The release must be signed and reproducible.
- Independent verification and a separate security review are required.
- Implementer-run tests are not independent verification.

### O1 - public testnet policy

- A real public testnet with independent operators, monitoring,
  validator-failure drills and documented results is required before Mainnet
  activation.

## Explicit non-approvals

This decision does not approve:

- any numeric staking, commission, slashing or unbonding parameter;
- any allocation address, custody holder or custody arrangement;
- the genesis time;
- the signing threshold, signer set or key-holder identities;
- the activation time;
- any production key, seed, genesis, signature, release bundle, deployment,
  public endpoint or launch;
- a testnet chain ID, network ID, genesis, seeds, infrastructure or public
  operation;
- an external auditor, audit engagement or audit result;
- a claim that the seven blockers are closed.

## Remaining founder decisions by blocker

### F1 - remaining

1. Mainnet network ID.
2. Genesis time, only after the final GO.
3. Exact genesis file and published SHA-256.
4. The four allocation public keys and canonical addresses.
5. The allocation custody model: holders, separation, backup count, storage
   locations, restore rehearsal and attestations.
6. A founder decision record approving the remaining D7/D8 values.

### F2 - remaining

1. Numeric staking values: minimum self-bond, minimum delegation, active-set
   cap or selection rule, commission bounds and epoch length.
2. Numeric slashing values: double-sign fraction, downtime fraction, jail
   duration, downtime window and threshold, evidence window and burn-versus-
   treasury destination.
3. Numeric unbonding values: unbonding duration and redelegation policy.
4. Reward source and inflation policy, and the fee model where it affects
   staking.
5. Public consensus keys and operator addresses for the initial validator set
   (at least four; target six for the drill).
6. Operator-separation policy and the self-bond funding source.

### F3 - remaining

1. The governance-disabled launch decision ID, authority and model.
2. A written launch decision confirming governance stays disabled.
3. The treasury and participation spending policy and authority, including the
   signer set, threshold, timelock and published policy.
4. Confirmation that the immutable approval registry remains empty at launch.

### F5 - remaining

1. The founder trust set, signer identities and signing threshold.
2. The exact activation statement: chain ID, genesis hash, release hash and
   activation time.
3. Signatures over the exact manifest digest by the approved trust set in the
   approved ceremony.
4. Independent verification that the signer set matches the trust set and the
   threshold is met.

### F6 - remaining

1. Every mandatory gate passes, including F1-F5, P1, P2, E1, E2, R1, O1 and O2
   as applicable.
2. An explicit founder Mainnet GO authorization.
3. The frozen approved manifest digest and the production genesis build.
4. The published genesis SHA-256 sidecar and `verify-genesis` exit 0.
5. A signed release bundle and an explicit deployment authorization naming the
   authorized hosts.
6. Deployment logs, artifact hashes and independent verification.

### E2 - remaining

1. The release trust keys, threshold and key-holder identities.
2. A reproducible build from the frozen candidate.
3. A signed release bundle, SBOM, checksums and signatures.
4. A second person's independent rebuild, hash comparison and verification
   statement.
5. A separate security review that is not an implementer test run.

### O1 - remaining

1. The approved testnet chain ID, network ID, genesis and seeds.
2. Founder authorization for public testnet operations.
3. Authorized infrastructure and public endpoints.
4. A running public testnet with independent operators.
5. Firewall/NAT, cross-site latency, DDoS/alert-storm, partition/rejoin and
   validator-failure drills with documented results.
6. Monitoring and alert records for distinct hosts, an incident log and an
   independent review.

## Source and signature status

The decision was received as a founder instruction in the OpenHands session on
2026-12-13. No cryptographic signature was supplied with the instruction. This
record is documentation evidence for the policy dimension only. It is not a
signed activation authorization and does not satisfy F5.

## Recorded in

- `docs/DECISION-REGISTER.md`
- `docs/MAINNET-BLOCKER-REGISTER.md`
- `docs/MAINNET-BLOCKER-ACTION-PACKAGES.md`

## Non-claims

No blocker is marked closed. No numeric parameter, custody address or
arrangement, genesis time, signing threshold, activation time, production key,
genesis, signature, release, deployment, public testnet operation or launch is
approved by this record. No external audit or independent verification is
claimed.
