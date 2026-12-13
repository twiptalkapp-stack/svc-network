# Governance approval binding fix — 2026-12-12

Status: local software verification only. This evidence does not activate
governance or mainnet and does not choose D10/D12, D13, vesting, post-quantum or
validator-policy values.

## Defect

The independent review of PR #55 (`652a1b6`) found an activation-blocking
governance defect. `ApprovedGovernanceDecisions` was a `map[string]bool`, and
validation checked only that the decision ID was present plus a parameter hash
supplied by the same genesis or state document. An approved decision ID could
therefore enable arbitrary quorum, pass, veto, timelock, deposit and treasury
values.

## Fix

- Approval records now bind a decision ID to a canonical SHA-256 over the exact
  governance parameters and treasury address.
- Genesis validation, state load, v1-to-v2 migration and committed invariants
  all compare the state against the immutable build approval.
- The exported mutable `ApprovedGovernanceDecisions` map is removed. The
  production registry is returned by an unexported function as a fresh empty
  map, so no caller can add an approval at runtime.
- Duplicate checkpoint publisher public keys are rejected so one key registered
  under two IDs cannot satisfy a publisher threshold (F-26). This fix is limited
  to `checkpoint.TrustPolicy`. It does not cover the separate mainnet founder
  trust set (`mainnet.TrustSet`) or launch release trust set
  (`launch.ReleaseTrustSet`), which had independent duplicate-key gaps fixed in
  the 2026-12-12 escrow/trust hardening follow-up.

## Regression tests

`go test ./internal/ledger -run 'TestGovernance|TestDisabledGovernance' -count=1 -v`
covers:

- `TestGovernanceGenesisRequiresApprovedAuthorization` — approved genesis,
  mismatched quorum, treasury substitution, self-supplied approval-hash
  rejection and invalid treasury address.
- `TestGovernanceRejectsUnapprovedStateOnLoad` — production rejection, approved
  load, substituted parameters and substituted treasury.
- `TestGovernanceMigrationBindsApproval` — production migration rejection,
  approved migration, substituted parameters and substituted treasury.
- `TestGovernanceRejectsRuntimeMutation` — parameters, treasury and
  authorization mutation after load fail committed invariants.
- `TestGovernanceApprovalRegistryIsImmutable` — mutating a returned registry
  map does not change a later registry read or production validation.
- `TestGovernanceApprovalHashBindsParamsAndTreasury` — the approval hash changes
  when either the parameters or the treasury address changes.

`go test ./internal/checkpoint ./internal/lightclient -count=1 -v` covers
`TestTrustPolicyRejectsOneKeyUnderTwoPublisherIDs` and the existing signature,
freshness and policy tests.

## Exact commands and results

Run from the repository root unless a command changes directory.

| Command | Result |
|---|---|
| `cd node && go vet ./...` | PASS, exit 0 |
| `cd node && go test ./... -count=1` | PASS, exit 0 |
| `cd node && go test ./... -race -count=1` | PASS, exit 0 |
| `cd node && go test ./internal/ledger -run 'TestGovernance|TestDisabledGovernance' -count=1 -v` | PASS, exit 0 |
| `cd node && go test ./internal/checkpoint ./internal/lightclient -count=1 -v` | PASS, exit 0 |
| `FUZZTIME=2s bash scripts/sim/run-simulations.sh docs/evidence/2026-12-12-governance-approval-binding/sim` | PASS, exit 0 |
| `python3 scripts/light/smoke_light_verify.py --workdir /tmp/svc-light-gov-approval-final --json-out docs/evidence/2026-12-12-governance-approval-binding/light-client-summary.json` | PASS, 13/13 checks |
| `python3 scripts/check-evidence.py` | PASS, 0 failed |
| `bash scripts/check-repo-safety.sh` | PASS |

The simulation bundle includes vet, full tests, deterministic PoS and long-run
simulation, fuzz seeds and ten fuzz targets at two seconds each. The light-client
smoke is a local four-validator loopback devnet.

## Follow-up corrections (2026-12-12)

The independent review of PR #56 at head `0fcae0c` found issues outside or
alongside this approval-binding change. They are fixed in
`docs/evidence/2026-12-12-escrow-and-trust-hardening/`, not in this evidence
bundle:

- **H-1 (High latent, Critical on activation).** The governance escrow was a
  normal liquid account. A funded user could transfer or claim one base unit to
  `GovernanceEscrowAddress()`. The transaction passed `CheckTx` and `Execute`,
  but the exact escrow-balance invariant then failed in `FinalizeBlock` and
  halted the chain permanently. Fixed by rejecting `TxTransfer` and `TxClaim`
  to the escrow address and by rejecting a treasury equal to escrow.
- **P-1 (Medium).** The mainnet founder trust set accepted one public key under
  two IDs, so one signature could satisfy a multi-key threshold. Fixed by
  rejecting duplicate raw public keys at decode and counting distinct raw keys
  during authorization.
- **P-2 (Medium).** The release trust set compared base64 strings, so
  non-canonical encodings of one key bypassed duplicate detection. Fixed by
  comparing decoded bytes and counting distinct raw keys.
- **P-3 (Medium, evidence integrity).** This bundle and related docs overstated
  duplicate-public-key coverage and conflated the checkpoint publisher fix with
  the mainnet founder and release trust sets. Corrected here and in the
  candidate status and internal adversarial review.

The checkpoint publisher duplicate-key fix (F-26) remains correct and separate.

## Limitations

- All runs are disposable local single-host runs. They are not physical
  multi-host, power-loss, disk-full, firewall/NAT, DDoS or public-testnet
  evidence.
- The production approval registry remains empty. No founder decision value is
  recorded by this change.
- D10/D12 governance values, D13 weak-subjectivity and publisher values, the
  vesting month rule, post-quantum scheme and validator policy remain founder
  decisions.
- The checkpoint publisher threshold is optional and unapproved. The duplicate
  key fix removes one way to weaken it; it does not approve a threshold or keys.
- No mainnet genesis, deployment, production secret, release, governance
  activation or launch authorization is created.
- Branch protection and required checks remain an administrator action.

## Verdict

MAINNET remains **NO-GO**. F-25 (governance approval binding) and F-26
(checkpoint publisher duplicate keys) are fixed in software. F-27 (escrow
transfer halt), F-28 (mainnet founder trust duplicate keys) and F-29 (release
trust non-canonical duplicate bypass) are fixed in the 2026-12-12 follow-up.
Governance activation remains blocked because the approval registry is empty and
D10/D12 are unresolved. All local checks remain single-host simulation evidence,
not physical validation.
