# Mainnet genesis and escrow allocation hardening (2026-12-12)

Code commit under test: `6726745`, based on PR #57 head
`728ca18fc8513c23c14295fae7f3cf50bf744bfe`. The base includes PR #55, PR #56
and the escrow/trust-set follow-up.

Traceability note (N-5): this bundle records the PR #58 branch commit. The
isolated integration branch carries the same node tree at `3f06104` after the
N-1 to N-3 follow-up. Exact heads are recorded in
`docs/evidence/2026-12-12-release-candidate-traceability/`; this historical
bundle is not rewritten.

This is a focused follow-up from the repo-wide Mainnet GO gap audit. It adds
defense-in-depth checks that were missing after PR #56 and PR #57. It does not
change any founder decision value, enable governance, create mainnet genesis,
deploy anything or authorize mainnet.

## Defects

### G-1: trailing data in the genesis `app_state`

`mainnet.ValidateGenesisDoc` decoded `doc.AppState` with
`DisallowUnknownFields`, but it did not check that the decoder consumed the
whole byte slice. A genesis document could append a second JSON value after the
validated `app_state`. The verifier accepted the prefix that matched the
manifest and ignored the suffix. CometBFT and the node could later disagree
about the effective app state.

Fix: reject any non-EOF trailing value after decoding `ledger.GenesisState`.
Regression test: `TestValidateGenesisDocRejectsTrailingAppState`.

### G-2: duplicate or missing genesis validator addresses

`validateGenesisValidators` checked that every document validator was in the
staking set and that the counts matched. It did not reject duplicate addresses
in the document. With equal counts, a document could list one validator twice
and omit another. The duplicate passed both the membership and power checks.
This is a genesis-consistency gap even though `ValidateStakingGenesis` rejects
duplicate staking keys.

Fix: track seen addresses, reject duplicates and require every expected staking
validator to appear. Regression test:
`TestValidateGenesisValidatorsRejectsDuplicateAddress`.

### G-3: manifest consensus keys and operators were not bound to staking genesis

The manifest validator check compared base64 strings, so two non-canonical
encodings of one consensus key could pass. It also checked only that each
staking key appeared somewhere in the manifest, not that the manifest operator
matched the bonded staking operator. A manifest could describe a different
signer/operator than the genesis bond.

Fix: compare decoded consensus addresses, reject duplicate decoded keys, and
require each manifest validator's operator to match the staking genesis
validator with the same consensus key. Regression tests:
`TestValidateRejectsNonCanonicalDuplicateConsensusKey`; existing duplicate-key
and operator tests continue to pass.

### G-4: governance escrow address accepted in genesis or persisted allocations

The H-1 fix rejected ordinary transfers and claims to the escrow account and
rejected a treasury equal to escrow. It did not reject the escrow address as a
genesis allocation address or as an allocation address in a persisted state
file. Such an allocation would create a non-deposit escrow balance and fail the
same exact-balance invariant, or leave a corrupted state that the approved
allocation check did not detect.

Fix: `ValidateAllocationSet` and `validateApprovedAllocations` reject the
governance escrow address, invalid addresses and duplicate addresses.
Regression tests: `TestGovernanceRejectsEscrowAllocation` and
`TestGovernanceRejectsEscrowAllocationInCommittedState`.

## Commands and results

All commands were run from the repository root unless noted. Go was 1.26.12.

| Check | Command | Result |
|---|---|---|
| Go vet | `cd node && go vet ./...` | PASS, exit 0 |
| Full Go suite | `cd node && go test ./... -count=1` | PASS, exit 0 |
| Race suite | `cd node && go test ./... -race -count=1` | PASS, exit 0 |
| Focused regressions | `cd node && go test ./internal/mainnet ./internal/ledger -run 'TestValidateGenesisDocRejectsTrailingAppState\|TestValidateGenesisValidatorsRejectsDuplicateAddress\|TestValidateRejectsNonCanonicalDuplicateConsensusKey\|TestGovernanceRejectsEscrowAllocation\|TestGovernanceRejectsEscrowAllocationInCommittedState' -count=1 -v` | PASS, exit 0 |
| Manifest fuzz | `cd node && go test ./internal/mainnet -run=^$ -fuzz=FuzzDecodeManifest -fuzztime=3s` | PASS, 25,365 execs |
| State fuzz | `cd node && go test ./internal/ledger -run=^$ -fuzz=FuzzDecodeState -fuzztime=3s` | PASS, 21,820 execs |

Logs are in this directory. `SHA256SUMS` covers every file except `evidence.txt`,
which is the checksum-check output.

## Changed files

- `node/internal/mainnet/manifest.go`
- `node/internal/mainnet/manifest_test.go`
- `node/internal/ledger/state.go`
- `node/internal/ledger/governance_integration_test.go`
- `docs/INTERNAL-ADVERSARIAL-REVIEW.md`
- `docs/MAINNET-GO-GATE-CHECKLIST.md`

## Limitations

- All runs are local, single-host software tests. No physical multi-host,
  power-loss, disk-full, firewall/NAT, DDoS or public-testnet test was run.
- Governance remains disabled and the production approval registry is empty.
- No founder decision value changed. D10/D12, D13, vesting, post-quantum and
  validator-policy values remain founder decisions.
- No mainnet genesis was generated, nothing was deployed, no production secret
  was accessed and mainnet was not authorized.
- The independent review at `00a6ce1` found N-1/N-2/N-3 in later code, not in
  G-1 to G-4; those follow-up fixes and the delta review are recorded in
  `docs/evidence/2026-12-12-independent-review/` and
  `docs/evidence/2026-12-12-independent-review-followup/`.
- Physical testing remains outstanding.

## Verdict

G-1 through G-4 are fixed in software with regression tests. MAINNET remains
**NO-GO** because the physical, custody, branch-protection,
governance-approval and founder-decision gates remain open.
