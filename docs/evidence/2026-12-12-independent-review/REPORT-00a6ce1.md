# Independent security review — `integration/mainnet-go-2026-12-12`

**Reviewer:** fresh OpenHands conversation; independent of the implementation agent. Review-only: no code edits, commits, pushes, merges, deployments, or production-secret access. Temporary probe tests were created, run, and deleted; the working tree is clean.

**Reviewed SHAs**
- Integration head: `00a6ce1612681f3b49cd3ebbc4663f9ce159262c` (`00a6ce1`), branch `integration/mainnet-go-2026-12-12`.
- Integration code commit: `69da5d2b30c9e999a5cf52dbd4dc1caca0ba736d` (`69da5d2`).
- PR #58 head: `67b42b1d4054b2fba3db63fad06fe2d034dfec94` (`67b42b1`), code commit `6726745`; `git diff origin/pr58 69da5d2 -- node/` is empty, so the node code is identical.
- Stacked: PR #57 head `728ca18fc8513c23c14295fae7f3cf50bf744bfe`; PR #56 head `0fcae0cc673a809111d6c0fc869238b3151380cd`; PR #55 head `652a1b6be0e4d56ccd8177b3f0be58baa6e84235`; PR #43 merge `02991b7b49578593b92c396e2b5d43d9b74d28e5` (head `c0265f4e1236ad869f0cdd11437f0cae75a15b54`).

**Commands run**
- `go vet ./...` in `node/` — PASS.
- `go test ./... -count=1` in `node/` — PASS (all packages).
- Targeted governance escrow, mainnet, launch, checkpoint, app tests — PASS.
- Temporary probes (removed): escrow `slash_destination` halt; `DecodeSignedTx` trailing-data acceptance.
- Evidence checks: `docs/evidence/2026-12-12-escrow-and-trust-hardening/` and `.../2026-12-12-integration-hardening/`; `scripts/check-repo-safety.sh` result in evidence PASS.

**Evidence paths**
- `docs/evidence/2026-12-12-escrow-and-trust-hardening/{README.md,evidence.txt,focused-tests.txt,go-test.txt,repo-safety.txt,trust-tests.txt}`
- `docs/evidence/2026-12-12-integration-hardening/{README.md,commit.txt,diff-stat.txt,focused-tests.txt,go-test.txt,environment.txt}`
- `docs/INTERNAL-ADVERSARIAL-REVIEW.md`, `docs/MAINNET-GO-GATE-CHECKLIST.md`, `docs/MAINNET-MANIFEST.md`

---

## 1. Prior findings

| Prior ID | Status | Evidence |
|---|---|---|
| **H-1** governance escrow transfer/claim chain-halt DoS | **FIXED** | `ledger/tx.go:349-350` rejects `TxTransfer`/`TxClaim` to `GovernanceEscrowAddress()`; `ledger/governance.go:117` rejects treasury == escrow; `ledger/state.go:236,526` reject escrow allocation addresses; `ledger/governance.go:399` enforces exact escrow balance. Tests pass: `TestGovernanceRejectsTransferToEscrow`, `TestGovernanceRejectsClaimToEscrow`, `TestGovernanceEscrowSurplusWouldHaltInvariants`, `TestGovernanceRejectsEscrowTreasury`, `TestGovernanceRejectsEscrowAllocation`, `TestGovernanceRejectsEscrowAllocationInCommittedState`. |
| **P-1** mainnet founder trust duplicate public key | **FIXED** | `mainnet/auth.go:63-66` rejects duplicate decoded public keys (including non-canonical base64); `mainnet/auth.go:106-121` counts distinct raw public keys. `TestDecodeTrustSetRejectsDuplicatePublicKeys`, `TestVerifyAuthorizationRejectsOneKeyUnderTwoIDs` pass. |
| **P-2** release trust non-canonical duplicate bypass | **FIXED** | `launch/trust.go:73-77` compares decoded bytes; `launch/trust.go:128-161` counts distinct raw keys. `TestReleaseTrustRejectsDuplicatePublicKeys` (canonical + non-canonical), `TestReleaseTrustVerifyCountsDistinctPublicKeys` pass. |
| Checkpoint publisher duplicate-key fix | **REAL AND SEPARATE** | `checkpoint/trust.go:43-55` rejects duplicate decoded publisher keys; `:108-142` calls `Validate()` and rejects duplicate KeyIDs; `TestTrustPolicyRejectsOneKeyUnderTwoPublisherIDs` passes. |
| Evidence overclaim | **CORRECTED** | `docs/INTERNAL-ADVERSARIAL-REVIEW.md` F-26/F-28/F-29/F-30 and `docs/MAINNET-GO-GATE-CHECKLIST.md:120-122` explicitly separate `checkpoint.TrustPolicy` from `mainnet.TrustSet` and `launch.ReleaseTrustSet`. Cited tests all exist and pass. |

No new Critical or High finding was found. The prior High H-1 is genuinely fixed on the integration head.

---

## 2. New findings

### N-1 — Medium: governance escrow address accepted as `slash_destination`; deterministic chain halt once governance is enabled

**Trigger.** A genesis with enabled staking and governance sets `staking.params.slash_destination = "treasury:" + GovernanceEscrowAddress()`. `ValidateStakingParams` / `ValidateStakingGenesis` / `mainnet.Validate` / `mainnet.ValidateGenesisDoc` all accept it. A later double-sign or downtime slash credits the escrow account, and the committed governance invariant fails.

**Code.**
- `ledger/staking.go:158-178` `validateSlashDestination` checks only `ValidAddress(addr)`; it does not exclude the escrow address.
- `ledger/staking.go:489-495` `applySlash` credits `accounts[addr].Liquid` for a `treasury:<address>` destination.
- `ledger/governance.go:399-400` requires `s.Liquid(GovernanceEscrowAddress()) == sum(open deposits)`.
- `mainnet/manifest.go:395` `ValidateGenesisDoc` → `ledger.ValidateGenesisEconomics` → `ValidateStakingGenesis` → `ValidateStakingParams`; `mainnet/manifest.go:170` `Validate` also reaches `ValidateAllocationSet`, but not the slash destination.

**Reproduction (confirmed with a temporary test, since removed).** With a governance-enabled fixture:
- `ValidateStakingParams` accepted `treasury:<escrow>`;
- `applySlash(..., 100, ...)` credited `100000000` to escrow;
- `checkCommittedInvariantsWithApprovals` returned:
  `governance escrow account holds 100000000 but open deposits total 0`.

**Impact.** Once governance is enabled, the first admissible slash produces a `FinalizeBlock` invariant error and a deterministic replay halt. It is not permissionless: it requires a misconfigured founder-approved genesis. It is the same class as G-4, and the G-4 evidence does not claim `slash_destination` coverage.

**Smallest safe remediation.** In `validateSlashDestination`, reject `addr == GovernanceEscrowAddress()` (and ideally the burn/module address). Add a regression test such as `TestGovernanceRejectsEscrowSlashDestination` asserting rejection at `ValidateStakingParams`/`ValidateStakingGenesis` and no escrow credit.

---

### N-2 — Low: `DecodeSignedTx` accepts trailing `]` / `}` bytes

**Code.** `ledger/tx.go:262` uses `if dec.More()`. `json.Decoder.More()` returns false when the next non-space byte is `]` or `}`, so `{"type":"transfer"}]` and `{"type":"transfer"}}` decode successfully; `{"type":"transfer"} {"type":"transfer"}` is rejected.

**Impact.** The app ignores the trailing bytes, so one signed transaction has many accepted byte encodings. This is a non-canonical tx-encoding / mempool-dedup amplification vector and an external-tooling divergence risk; it is not a signature bypass or double-spend (the signature covers the `Tx` fields and the nonce still serialises execution).

**Smallest safe remediation.** Replace the `dec.More()` check with:
```go
var extra any
if err := dec.Decode(&extra); err != io.EOF { ... }
```
as used by every other decoder in the repo.

---

### N-3 — Low: devnet `genesis.Validate` retains the G-2 validator-consistency gap, and `InitChain` ignores `req.Validators`/`req.Time`

**Code.** `genesis/genesis.go:153-207` checks count, membership and power but does not reject duplicate `doc.Validators` addresses or missing expected validators, and does not bind `gs.GenesisTime` to `doc.GenesisTime`. `app/app.go:80-116` `InitChain` uses only `req.AppStateBytes` and `req.ChainId`; it ignores `req.Validators` and `req.Time`.

**Mitigation.** The supported devnet start path calls `genesis.Validate` (`cmd/svc-node/start_cmd.go:47`), and the mainnet path is fixed (`mainnet/manifest.go:457-497`). A direct CometBFT start or a hand-edited devnet genesis can still diverge.

**Remediation.** Mirror the G-2 duplicate/missing checks and the genesis-time check in `genesis.Validate`, or have devnet use the same validator-binding routine as mainnet.

---

### N-4 — Low: manifest and genesis disagree on the permitted vesting-month rule

**Code.** `mainnet/manifest.go:170` calls `ledger.ValidateAllocationSet(..., requireInterval=0)` and accepts 28–31 day intervals (`TestValidateAcceptsPositiveProductionVestingInterval`), while `ValidateGenesisDoc` → `ledger.ValidateGenesisEconomics` requires exactly `ledger.MonthSeconds` = 30 days (`ledger/state.go:171,543`). A founder-approved 28/29/31-day manifest cannot produce a genesis that passes `verify-genesis` without a code change.

**Impact.** Fail-closed release/config blocker, not a security bypass. It is documented as a founder decision, but the two validators should agree.

**Remediation.** Carry the approved interval in the manifest and compare it, or make both paths use one explicit value.

---

### N-5 — Low: evidence bundle records the PR #58 branch SHA, not the integration head

`docs/evidence/2026-12-12-integration-hardening/commit.txt` records `6726745` (parent `728ca18`), which is the PR #58 branch commit, not integration head `69da5d2`/`00a6ce1`. The node diff is identical (`git diff origin/pr58 69da5d2 -- node/` empty), the diff stat matches, and the cited tests pass at the integration head, so the results are valid; the recorded SHA is stale for the integration branch. Recommend recording the integration head SHA and re-running the bundle there, or explicitly noting the rebase.

---

### N-6 — Low/Medium release/build risk: Windows preview is outside the main release package and required checks

- `windows/` is a separate Go module; root `go test ./...` does not cover it.
- `windows-gui.yml` jobs are not in the required-check list in `docs/evidence/2026-12-12-branch-protection/README.md`, and branch protection itself is not configured (403; open gate).
- Preview binaries are unsigned and artifact-only (14-day retention), not part of `scripts/build-windows.ps1` / `scripts/package-laptop.sh`.
- `windows/go.mod` declares Go 1.26.0 while `devnet.yml` uses `GO_VERSION: 1.26.12`.
- The service runs as `NT SERVICE\SvcValidator`; the pipe DACL grants `IU` read/write (`windows/internal/ipc/pipe_windows.go:44`). Data/settings ACLs are hardened, mainnet is rejected (`capabilities.mainnet=false`, `ProfileMainnet` rejected), so this is an intentional preview tradeoff, but a local interactive user can control the service and hold the single pipe instance (local GUI DoS).

If the preview is promoted, add it to required checks, align the Go version, and sign/reproduce the binaries.

---

## 3. Additional residual risks / limitations

- Mainnet is not runnable: `cmdStart` requires a devnet profile, `ledger.NewState` rejects non-devnet, and `InitChain` uses app_state only. The mainnet verifier is offline-only.
- Governance is disabled by the empty `approvedGovernanceDecisions()`; H-1 and N-1 are latent until an approved decision is added.
- `ValidateGenesisDoc` does not bind `doc.ConsensusParams`, `doc.InitialHeight`, or the genesis governance decision ID to the manifest. The bundle's signed `genesis_sha256` covers genesis-file integrity, but the manifest does not record consensus params; `gs.Governance` is validated only against the empty approval registry. Future-activation gap.
- `VerifyAuthorization` and `ReleaseTrustSet.Verify` can panic on an in-memory trust set containing a wrong-length public key (`ed25519.Verify` panics); the CLI loaders validate length, so this is API robustness only.
- The governance snapshot counts jailed validators' stake (tombstoned/inactive are excluded). Design/policy choice, not a threshold bypass.
- Migration v1→v2 sets `creation_height=1` on old unbonding entries, making them slashable by any admissible evidence; documented as a production-upgrade constraint.
- The Windows single-instance pipe can be held by a local interactive user, causing local GUI unavailability.

---

## 4. Evidence integrity assessment

- Cited tests are real and passing: full `go test ./...` PASS at `00a6ce1`; focused evidence tests PASS; `scripts/check-repo-safety.sh` PASS.
- The corrected docs accurately distinguish the checkpoint publisher fix (`checkpoint.TrustPolicy`) from the mainnet founder (`mainnet.TrustSet`) and release (`launch.ReleaseTrustSet`) trust sets.
- The only evidence defect is N-5: the integration evidence bundle cites the PR #58 branch commit rather than the integration head, with identical node code and passing results.

---

## 5. Merge recommendation

**REQUEST CHANGES** at `00a6ce1612681f3b49cd3ebbc4663f9ce159262c` (`integration/mainnet-go-2026-12-12`) for N-1 (Medium) and N-2 (Low). The prior findings H-1, P-1, P-2 and the evidence overclaim are fixed; no new Critical/High issue was found. N-1 is a small, one-check fix in the same escrow-hardening area and should be closed before the branch is treated as a release candidate. If the team explicitly accepts N-1 as a documented founder-configuration constraint and tracks N-2, the branch is otherwise mergeable as a software gate.

**MAINNET remains NO-GO. Physical/mainnet testing, founder key custody, D9/D10/D12/D13 decisions, independent audit, branch protection and the physical six-validator test remain outstanding.**