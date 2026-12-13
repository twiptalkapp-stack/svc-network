# Escrow and trust-set hardening evidence (2026-12-12)

Code commit under test: `47cd669` (branch
`fix/gov-escrow-and-trust-duplicates`), based on PR #56 head
`0fcae0cc673a809111d6c0fc869238b3151380cd`.

This bundle records the fix for the independent review's H-1 finding and the
two duplicate-public-key gaps in the mainnet founder and release trust sets. It
also records the evidence correction for claims that conflated those trust sets
with the separate checkpoint publisher duplicate-key fix.

## Defects

### H-1: permissionless governance escrow credit halts the chain

At `0fcae0c`, `GovernanceEscrowAddress()` is a deterministic, publicly
derivable address (`node/internal/ledger/governance.go:106`). It is a normal
liquid account. The transfer/claim validation at
`node/internal/ledger/tx.go:342` only checks that the recipient is a valid SVC
address; it does not exclude the escrow address. `Execute` then credits any
valid recipient at `node/internal/ledger/tx.go:529`.

The governance invariant at `node/internal/ledger/governance.go:390` requires
the escrow account's liquid balance to equal the sum of open proposal deposits
exactly. `FinalizeBlock` calls `CheckCommittedInvariants` at
`node/internal/app/app.go:189` and returns an error on mismatch.

Trigger, once governance is enabled:

1. A funded account signs a normal `transfer` (or a `claim` from a vesting
   allocation) with `to = GovernanceEscrowAddress()` and amount `1` base unit.
2. `CheckTx` accepts it: the recipient is valid and the sender has funds.
3. `Execute` credits the escrow account. No escrow entry is created, because
   this is not a governance deposit transaction.
4. `FinalizeBlock` runs the committed invariant. The escrow balance is now one
   base unit larger than the sum of open deposits, so every node returns an
   error and refuses the block.
5. Restart and replay do not repair the state: the extra credit is part of the
   block's state transition, so replay deterministically fails the same
   invariant again. Recovery requires state surgery or a coordinated rollback.

The defect is latent while the production governance approval registry is empty
and governance cannot be enabled. It becomes activation-critical as soon as an
approved governance configuration is installed.

Fix:

- `node/internal/ledger/tx.go` rejects `TxTransfer` and `TxClaim` whose
  destination is `GovernanceEscrowAddress()`.
- `node/internal/ledger/governance.go` rejects a treasury address equal to the
  escrow address in approval creation, genesis validation and committed
  invariants. A treasury equal to escrow would otherwise settle a deposit by
  subtracting and re-crediting the same account while deleting the escrow
  entry, producing the same permanent mismatch.

Regression tests:

- `TestGovernanceRejectsTransferToEscrow`
- `TestGovernanceRejectsClaimToEscrow`
- `TestGovernanceEscrowSurplusWouldHaltInvariants` (directly creates the
  one-base-unit surplus and asserts the exact invariant failure)
- `TestGovernanceRejectsEscrowTreasury`

### P-1: mainnet founder trust accepted one key under two IDs

`mainnet.TrustSet` decoded duplicate key IDs, but it did not reject two IDs
that carried the same public key. `VerifyAuthorization` counted distinct key
IDs, so one founder key registered twice could satisfy a multi-key threshold.

Fix:

- `node/internal/mainnet/auth.go` `DecodeTrustSet` rejects duplicate raw public
  keys, including non-canonical base64 encodings of the same key.
- `VerifyAuthorization` counts distinct raw public keys.

Regression tests:

- `TestDecodeTrustSetRejectsDuplicatePublicKeys`
- `TestVerifyAuthorizationRejectsOneKeyUnderTwoIDs`

### P-2: release trust non-canonical base64 duplicate bypass

`launch.ReleaseTrustSet` rejected duplicate public keys by comparing the
base64 text. Non-canonical base64 can encode the same 32 bytes with a different
final character. Verification also counted key IDs. One key could therefore
satisfy a multi-key release threshold.

Fix:

- `node/internal/launch/trust.go` `DecodeReleaseTrust` compares decoded bytes.
- `ReleaseTrustSet.Verify` counts distinct raw public keys.

Regression tests:

- `TestReleaseTrustRejectsDuplicatePublicKeys`
- `TestReleaseTrustVerifyCountsDistinctPublicKeys`

### Relationship to the checkpoint publisher fix

The checkpoint publisher duplicate-key fix is real and remains correct, but it
is limited to `checkpoint.TrustPolicy`. It does not cover
`mainnet.TrustSet` or `launch.ReleaseTrustSet`. PR #56's evidence and the
candidate status overstated the coverage by implying all trust sets were
covered. The corrected documents now name each trust set separately.

## Commands and results

All commands were run from the repository root unless noted. `go` was Go
1.26.12, matching CI.

| Check | Command | Result |
|---|---|---|
| Go vet | `cd node && go vet ./...` | PASS, exit 0 |
| Full Go suite | `cd node && go test ./... -count=1` | PASS, exit 0 |
| Race suite | `cd node && go test ./... -race -count=1` | PASS, exit 0 |
| Governance tests | `cd node && go test ./internal/ledger -run 'TestGovernance|TestDisabledGovernance' -count=1 -v` | PASS |
| Mainnet and launch tests | `cd node && go test ./internal/mainnet ./internal/launch -count=1 -v` | PASS |
| Checkpoint and light-client tests | `cd node && go test ./internal/checkpoint ./internal/lightclient -count=1 -v` | PASS |
| Simulation and fuzz | `FUZZTIME=2s bash scripts/sim/run-simulations.sh docs/evidence/2026-12-12-escrow-and-trust-hardening/sim` | PASS, all 10 fuzz targets exit 0 |
| Evidence checksums | `python3 scripts/check-evidence.py` | PASS |
| Repository safety | `bash scripts/check-repo-safety.sh` | PASS |

Selected fuzz results at 2 seconds per target:

| Target | Executions | Result |
|---|---:|---|
| `FuzzDecodeSignedTx` | 81,874 | PASS |
| `FuzzDecodeState` | 1,354 | PASS |
| `FuzzMigrateStateBytes` | 89,054 | PASS |
| `FuzzValidateStakingParams` | 4,907 | PASS |
| `FuzzVestedAmount` | 89,591 | PASS |
| `FuzzAppState` | 18,576 | PASS |
| `FuzzDecodeManifest` | 18,144 | PASS |
| `FuzzDecodeTrustSet` | 12,815 | PASS |
| `FuzzCheckpointValidate` | 135,893 | PASS |
| `FuzzPolicyValidate` | 9,453 | PASS |

The full logs are in this directory and `sim/`. `sim/SHA256SUMS` covers the
simulation logs. The top-level `SHA256SUMS` covers the remaining files except
`evidence.txt`, which is the output of the checksum check itself.

## Changed files

- `node/internal/ledger/governance.go`
- `node/internal/ledger/tx.go`
- `node/internal/ledger/governance_integration_test.go`
- `node/internal/mainnet/auth.go`
- `node/internal/mainnet/manifest_test.go`
- `node/internal/launch/trust.go`
- `node/internal/launch/launch_test.go`
- `docs/INTERNAL-ADVERSARIAL-REVIEW.md`
- `docs/MAINNET-CANDIDATE-STATUS.md`
- `docs/MAINNET-GO-GATE-CHECKLIST.md`
- `docs/MAINNET-MANIFEST.md`
- `docs/evidence/2026-12-11-mainnet-go-final/README.md`
- `docs/evidence/2026-12-12-governance-approval-binding/README.md`

## Limitations

- All tests are local, single-host software tests. No physical multi-host,
  power-loss, disk-full, firewall/NAT, DDoS or public-testnet testing was done.
- Governance remains disabled. The production approval registry is empty. H-1
  is latent until a founder-approved governance configuration exists.
- No founder decision value changed. D10/D12, D13, vesting, post-quantum and
  validator-policy values remain founder decisions.
- No mainnet genesis was generated, nothing was deployed, no production secret
  was accessed and mainnet was not authorized.
- This follow-up has not itself received an independent security review.
- CI results are recorded in the pull request after the branch is pushed; this
  local bundle predates that run.

## Verdict

H-1, P-1 and P-2 are fixed in software with regression tests. The evidence
overclaim is corrected. MAINNET remains **NO-GO** because the physical,
custody, branch-protection, governance-approval and founder-decision gates
remain open.
