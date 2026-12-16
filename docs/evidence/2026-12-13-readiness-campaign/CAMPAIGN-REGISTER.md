# SVC readiness campaign register

Date: 2026-12-13
Purpose: durable resume point for the iterative readiness campaign across F1,
F2, F3, F5, F6, E2 and O1.

Authoritative sources (this file does not override them):

- `docs/MAINNET-BLOCKER-REGISTER.md` — single authoritative blocker register.
- `docs/MAINNET-BLOCKER-ACTION-PACKAGES.md` — per-gate owner/prerequisite/
  step/evidence packages.
- `docs/DECISION-REGISTER.md` — decision records.
- `docs/DELIVERABLES-REGISTER.md` — engineering deliverables.

No gate is closed by this campaign register. No composite readiness percentage
is claimed. The software denominator and status counts in the authoritative
register are unchanged.

## 0. Evidence classes

Every claim below is tagged with the class of evidence that supports it.

| Class | Meaning | Satisfied by repository content? |
|---|---|---|
| `REPO` | Verifiable by reading code, docs or tests, or by running a command in this repository. | Yes |
| `REAL-WORLD` | Requires physical hardware, independent operators, an external audit, a public network or an actual deployment. | No |
| `FOUNDER-AUTH` | Requires a recorded, explicit founder authorization. | No |

Simulation, a local devnet run, a prepared runbook or an implementer test is
`REPO` evidence. None of them is `REAL-WORLD` evidence, and none closes a gate.

## 1. Completed increments

### 1.1 PR #64 — C3 liveness polling plus timeout diagnostics

| Item | Value |
|---|---|
| Branch | `fix/devnet-c3-timing-and-delegated-decisions-2026-12-13` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`770bf6f`) |
| Commits | `c0d063d` (advance poll, reach budget, delegated decision register), `bc914c337974c1f0d7cbb0e01e3cf59d10430ad7` (timeout diagnostics) |
| Change | `c3_sync` replaces the fixed `time.sleep(2.0)` height sample with a poll until every node advances beyond the pre-sample heights (60 s budget, hard failure on timeout), moves the reach-height-8 budget from 120 s to 180 s, and on timeout reports baseline heights, safely gathered latest heights (an unreachable node is recorded as `None`) and the last predicate error. No retry, monotonic check or assertion was removed. |
| Root cause | Base `770bf6f` devnet run `49153695026` failed `C3_block_sync_and_state_consistency` with `heights did not advance` at height 8 on a contended shared runner. |
| Test | `scripts/devnet/test_run_devnet_diagnostics.py` (3 tests, run in the `unit` CI job); real multi-node harness job `151246885786` logged `PASS C3_block_sync_and_state_consistency`. |
| CI | 16/16 check-runs success on PR merge commit `2cb459b` (`bc914c3` merged into `770bf6f`); devnet `49166298116`, simulation `49166298128`, launch-simulation `49166298185`, ops-alerts `49166298130`. |
| Review | Independent fresh-context review posted on PR #64 (2026-12-13): no blocking findings. |
| Evidence class | `REPO` |
| Merge | **Merged** into `readiness/f1-f2-ci-2026-12-13` as `80b4d92af5dd77db7a85d35e5fa9ab92b3c425d8` with expected head `bc914c3`. Not merged to `main`. |

### 1.2 F1 address-format protocol review (preparation only)

| Item | Value |
|---|---|
| Branch | `docs/f1-address-format-protocol-review-2026-12-13` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`770bf6f`) |
| PR | #65 |
| Commits | `39e35d7ca58b8b77fcc81025801178cc6808ad1c`, `f65113fea04ce1837d32577c4bf373ce02080880` |
| Artifact | `docs/evidence/2026-12-13-address-format-protocol-review/` |
| Change | Engineering review of the network-independent, no-checksum address format; threat model; options; recommended off-chain controls. Independent Python spec check pinned to the Go test vectors. |
| Gate effect | F1 step 2 preparation advanced. **F1 remains BLOCKED** pending the remaining values. No protocol change. |
| Local checks | `python3 scripts/security/address_format_check.py` PASS; `bash scripts/check-repo-safety.sh` PASS; `python3 scripts/check-evidence.py` PASS. |
| CI | 16/16 check-runs success on PR merge commit `723c3ae` (`f65113f` merged into `770bf6f`); devnet `49168700507`, simulation `49168700473`, launch-simulation `49168700488`, ops-alerts `49168700491`; the safety job ran `ADDRESS FORMAT CHECK PASSED`. |
| Evidence class | `REPO` |

### 1.3 Founder decision F1-D3-2026-12-13 — address format Option A

| Item | Value |
|---|---|
| Decision ID | `F1-D3-2026-12-13` |
| Record | `docs/evidence/2026-12-13-founder-f1-address-format-option-a/DECISION.md` |
| Decision | Retain the existing address format `svc` + lowercase hex of the first 20 bytes of `SHA-256(ed25519_public_key)` unchanged. Add no checksum, no per-network prefix and no encoding change. Mitigate the retained residual risk with approved off-chain safeguards. |
| Approved safeguards | Checksum-like display fingerprint (display-only, never parsed as part of the address); full-address confirmation before signing or sending; clear active-network banner showing network and chain ID; independently verified allocation addresses with genesis allowlist binding. |
| Rationale | Deterministic, cross-implementation consistent and collision resistant; the real risk is a wrong-but-shape-valid address from a typo, copy/paste error, compromised display or cross-network confusion; an encoding change would break every address and genesis and require a migration. |
| Not approved | Production keys/seeds, production addresses/wallets/keystores, custodians/providers, 2-of-3 technical and security validation, network ID, genesis time/file/hash, production genesis, signatures, release, deployment, activation, public testnet, fund movement, Mainnet GO. |
| Gate effect | The F1 acceptance criterion "the address-format protocol review is recorded" is satisfied. **F1 remains BLOCKED** for actual addresses/custodians, 2-of-3 validation, safeguard implementation and verification, network ID and genesis. Counts unchanged: 0 CLOSED / 6 PREPARED / 7 BLOCKED; software 25/25. |
| Verification | `python3 scripts/mainnet/check_blocker_register.py` verifies the decision record, its required phrases, the absence of any production-shaped address, and its references in the decision register, action packages, custody doc, wallet doc and blocker register. |
| Evidence class | `FOUNDER-AUTH` for the decision; `REPO` for the review, record and checks; no `REAL-WORLD` evidence. |
| Merge | Recorded through PR #65, merged as `b96db1e` into `readiness/f1-f2-ci-2026-12-13`. The reviewed head `f65113f` was followed by the decision-register commit `b96db1e`; exact-head CI on `b96db1e` was 16/16. Not merged to `main`. |

### 1.4 Wallet address safeguards (F1 decision 3 tooling)

| Item | Value |
|---|---|
| Branch | `feat/wallet-address-safeguards-2026-12-13` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`e653206`) |
| Change | New `wallet.Fingerprint` (display-only, domain-separated 4-byte second hash). `derive`, `validate-address` and `allocation-preflight` print `fingerprint`. `validate-address --expect` and `allocation-preflight --expect-<id>-address` compare the full address and fail closed. `derive`, `validate-address`, `allocation-preflight`, `address` and `verify` print a `network_banner` that names the bound network/chain ID or states that no network is bound. |
| Tests | New `node/internal/wallet/fingerprint_test.go` (determinism, display shape, non-canonical rejection, distinctness) and five new `node/cmd/svc-wallet` tests (fingerprint fields, `--expect` match/mismatch/non-canonical, allocation fingerprints, fail-closed allocation expectation, banner text). Full `go test ./...` in `node/` passes locally. |
| Evidence | `docs/evidence/2026-12-13-wallet-address-safeguards/` with the reproducible test and CLI transcript. |
| Gate effect | Implements the tooling parts of the approved safeguards. The human two-person comparison and the actual allocation keys/addresses are not evidenced. **F1 remains BLOCKED**; counts unchanged. |
| Evidence class | `REPO` |
| Merge | Merged as `d38e9b5` (PR #66) into `readiness/f1-f2-ci-2026-12-13`. Not for `main`. |

### 1.5 Authorization ceremony tooling (F5)

| Item | Value |
|---|---|
| Branch | `feat/f5-authorization-statement-2026-12-13` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`d38e9b5`) |
| Change | New `mainnet.AuthorizationStatement` and read-only `svc-node mainnet authorization-statement` that prints the exact bytes a founder signs, their SHA-256 and length, and writes them once with `O_EXCL`. New `mainnet.VerifyAuthorizationReport`; `verify-authorization` prints `valid_keys`, `verified_key_ids`, `unknown_key_ids` and `invalid_signature_key_ids` and still fails closed below the threshold. |
| Tests | Statement equals the verification message, is stable, ignores an attached envelope, changes with the manifest and fails closed on nil/placeholder manifests. Report lists signers, an untrusted key id and an invalid signature, records the below-threshold shortfall and returns no report without an envelope. CLI tests pin the exact bytes, hash, byte count, one-shot write and fail-closed paths. |
| Evidence | `docs/evidence/2026-12-13-authorization-statement-tooling/`. |
| Gate effect | Removes a byte-exactness failure mode and gives the ceremony an auditable signer report. No key, signature, trust set, threshold, activation time or manifest is created. **F5 remains BLOCKED**; counts unchanged. |
| Evidence class | `REPO` |
| Merge | Merged as `c8789e9` (PR #67) into `readiness/f1-f2-ci-2026-12-13`. Not for `main`. |

### 1.6 Genesis hash pinning (F6)

| Item | Value |
|---|---|
| Branch | `feat/genesis-hash-pinning-2026-12-13` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`d38e9b5`) |
| Change | `svc-node mainnet verify-genesis --expect-sha256 <published>` compares the candidate genesis file hash with the founder-published hash and fails closed on a mismatch or a malformed value. Optional, so existing callers are unchanged. |
| Tests | Pinned hash recorded as verified, unpinned run makes no claim, wrong and malformed hashes rejected. Transcript shows a one-byte-appended file that passes the structural check and fails only the pinned hash. |
| Evidence | `docs/evidence/2026-12-13-genesis-hash-pinning/`. |
| Gate effect | Gives the published genesis SHA-256 a matching verification step. No production genesis or approval is created. **F6 remains BLOCKED**; counts unchanged. |
| Evidence class | `REPO` |
| Merge | Code and tests merged as `c8789e9` (PR #67); that head also carried the F6 changes, so the F5 review covers them. This entry's evidence README, checksums and register rows land in PR #68. Not for `main`. |

### 1.7 Manifest digest pinning (F6)

| Item | Value |
|---|---|
| Branch | `feat/manifest-digest-pin-2026-12-13` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`a9c1dd3`) |
| Change | `svc-node mainnet verify-genesis --expect-digest <published>` compares the recomputed manifest digest with the frozen published value and fails closed on a mismatch or a malformed value. `--expect-sha256` and `--expect-digest` share one 64-hex parser that accepts upper case. Optional, so existing callers are unchanged. |
| Tests | Both pins recorded as verified; unpinned run makes no claim; wrong and malformed digests rejected; upper case pins accepted. |
| Evidence | `docs/evidence/2026-12-13-manifest-digest-pin/`. |
| Gate effect | Gives the frozen manifest digest a verification step, so a different but internally consistent manifest/genesis pair cannot pass. No production manifest, genesis or approval is created. **F6 remains BLOCKED**; counts unchanged. |
| Evidence class | `REPO` |
| Merge | Merged as `c8c004d` (PR #69) into `readiness/f1-f2-ci-2026-12-13` with expected head `168025a`. Not for `main`. |

### 1.8 Mainnet CLI help and dispatch

| Item | Value |
|---|---|
| Branch | `fix/mainnet-help-2026-12-13` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`c8c004d`) |
| Change | Help and both usage errors are driven by one `mainnetSubcommands` list that now includes `authorization-statement` and `verify-authorization`; an unknown subcommand error names the input. |
| Tests | Every subcommand appears in the help text and in the usage error; an unknown subcommand is rejected and named. |
| Evidence | `docs/evidence/2026-12-13-mainnet-cli-help/`. |
| Gate effect | Discoverability and operator error reporting only. No command behaviour or gate change. |
| Evidence class | `REPO` |
| Merge | Merged as `0a1461f` (PR #70) into `readiness/f1-f2-ci-2026-12-13` with expected head `1cd1325`. Not for `main`. |

### 1.9 Agent guide and campaign status refresh

| Item | Value |
|---|---|
| Branch | `docs/agents-guide-2026-12-13` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`0a1461f`) |
| Change | `AGENTS.md` records branch policy, the checks to run, the evidence convention, the evidence classes and the authority boundaries, and points at this register for resuming. The gate table now cites merged commits instead of pending branches. |
| Tests | Not applicable; docs only. The evidence, safety and blocker-register checks pass. |
| Evidence | `AGENTS.md`; this register. |
| Gate effect | None. Every gate still reads BLOCKED. |
| Evidence class | `REPO` |
| Merge | Merged as `4c68968` (PR #71) into `readiness/f1-f2-ci-2026-12-13` with expected head `06f207e`. Not for `main`. |

### 1.10 Launch bundle genesis identity binding (O1 separation)

| Item | Value |
|---|---|
| Branch | `fix/launch-bundle-genesis-identity-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`aee80f5`) |
| Gap | `VerifyBundle` compared the genesis file only to the hash in the bundle. A `local-sim` bundle could carry an `svc-mainnet-1` genesis, or a genesis from another network, and still verify. Reproduced: a `svc-local-repro-1` bundle verified with a genesis whose `chain_id` was `svc-mainnet-1`. |
| Change | The genesis is loaded after the hash check and bound to the bundle identity for every profile: `chain_id` must match, `app_state.network_id` must match, a non-mainnet bundle must not carry a `mainnet` app-state profile, and an unloadable genesis fails closed. `Verified` and `svc-launcher verify` report `genesis_chain_id` and `genesis_network_id`. |
| Tests | Five new tests in `node/internal/launch/launch_test.go`; full Go suite, `go vet` and `gofmt` clean. |
| Evidence | `docs/evidence/2026-12-14-launch-bundle-genesis-identity/` (README, transcript, SHA256SUMS). |
| Gate effect | None. O1 and F6 remain BLOCKED on approved testnet identity, authorized infrastructure, independent operators, founder authorization and an explicit Mainnet GO. |
| Evidence class | `REPO` |
| Merge | Merged as `f7d61ea` (PR #73) into `readiness/f1-f2-ci-2026-12-13` with expected head `632ab5b`; 16/16 checks passed. Not for `main`. |

### 1.11 Shipped launch bundle template guard

| Item | Value |
|---|---|
| Branch | `test/launch-bundle-template-guard-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`f7d61ea`, after PR #73) |
| Gap | `config/mainnet-launch-bundle.template.json` had no test or check. A routine edit that filled in the approved chain ID, a hash or a signature would have shipped a bundle document describing a specific network. |
| Change | `TestShippedLaunchBundleTemplateStaysAPlaceholder` decodes the shipped file with the strict bundle decoder and requires every identity, hash, bootstrap-note and signature field to stay `REQUIRED`; it also asserts `VerifyBundle` rejects the file. `check-repo-safety.sh` section 7 enforces the same placeholders in shell. |
| Tests | The guard test, its negative case (chain ID replaced with `svc-mainnet-1` fails both guards), the full Go suite and the repository checks. |
| Evidence | `docs/evidence/2026-12-14-launch-bundle-template-guard/`. |
| Gate effect | None. Populating the template remains a founder release action; O1 and F6 remain BLOCKED. |
| Evidence class | `REPO` |
| Merge | Merged as `14ddf7c` (PR #74) with expected head `a5f7c31`; 16/16 checks passed. Not for `main`. |

### 1.12 Validator genesis identity binding (O1 separation)

| Item | Value |
|---|---|
| Branch | `fix/validator-genesis-identity-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`14ddf7c`, after PR #74) |
| Gap | `svc-validator validate` (Windows control plane) hashed the genesis file and compared the hash with the config, but never read the document. A mainnet profile could pin a testnet genesis plus that file's hash, because both come from the same operator-edited config, and `validate` reported success. The node refuses at start, so no wrong chain ran; the preflight was wrong. |
| Change | New dependency-free `src/genesis.rs` reads the top-level `chain_id` (CometBFT shape, nested keys ignored, duplicate key = last, escapes decoded, malformed/trailing/over-nested input rejected). `ProfileConfig::validate` reports `genesis.chain_id_mismatch` or `genesis.chain_id_unreadable`. Devnet fixture now has its own genesis so the positive devnet test exercises the binding. |
| Tests | 8 module tests, `rejects_genesis_from_another_network`, `rejects_unreadable_genesis_identity`, plus `parses_valid_testnet`/`parses_valid_devnet`; suite run 3x after removing a shared-fixture race; 0 build warnings. |
| Evidence | `docs/evidence/2026-12-14-validator-genesis-identity/`. |
| Gate effect | None. O1 and F6 remain BLOCKED. The check binds the document to the configured chain; it does not prove the chain is approved. |
| Evidence class | `REPO` |
| Merge | Merged as `319b22f` (PR #75) with expected head `bdae0d3`; 16/16 checks passed after one rerun of a flaky `H10_restart` job. Not for `main`. |

### 1.13 Node enforcement of supervisor identity pins

| Item | Value |
|---|---|
| Branch | `fix/node-supervisor-pin-enforcement-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`319b22f`, after PR #75) |
| Gap | `src/ops.rs` exports `SVC_CHAIN_ID` and `SVC_GENESIS_SHA256` when it launches the node, but no Go code read either variable. The pin looked enforced and was not: a home or genesis swapped between supervisor `validate` and node `start` started under the new identity. |
| Reproduction | With the new call removed, `TestLoadStartInputsEnforcesSupervisorChainPin` and `...GenesisPin` fail with `wrong SVC_CHAIN_ID was accepted: <nil>` and the same for the digest. |
| Change | `loadStartInputs` (used by `start` and `abci`) calls `enforceSupervisorPins`: a non-empty `SVC_CHAIN_ID` must equal the home chain ID, a non-empty `SVC_GENESIS_SHA256` must equal the installed genesis SHA-256 (case-insensitive). Empty keeps prior behaviour, so harnesses and the launcher are unaffected. `SVC_NETWORK` is deliberately not enforced because profile-to-network-ID naming is not approved policy. |
| Tests | Three new tests (wrong chain pin, wrong digest, matching pins), full Go and Rust suites, repo checks. |
| Evidence | `docs/evidence/2026-12-14-node-supervisor-pin-enforcement/`. |
| Gate effect | None. O1 and F6 remain BLOCKED. |
| Evidence class | `REPO` |
| Merge | Merged as `1296415` (PR #76) with expected head `3c60ef6`; 16/16 checks passed. Not for `main`. |

### 1.14 Known CI flake: H10_restart on the single-host SSH harness

| Item | Value |
|---|---|
| Observed | PR #75 first run: `SSH harness orchestration smoke (single host)` failed at `H10_restart` with `recovered=False`; the unchanged rerun passed and the full PR finished 16/16. |
| Assessment | Not caused by the diff (the harness sets no `SVC_*` variables and the diff touched no supervisor or node start code). Four nodes on one runner, stop/restart with a fixed `health_timeout`. |
| Follow-up | Implemented in `chore/h10-restart-diagnostics-2026-12-14` (section 1.15): frozen target, last observed height, poll count, last RPC error and the victim log tail are now recorded. |
| Evidence class | `REPO` |

### 1.15 H10 restart diagnostics and single-criterion evidence

| Item | Value |
|---|---|
| Branch | `chore/h10-restart-diagnostics-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`1296415`, after PR #76) |
| Gap | The PR #75 flake reported only `recovered=False`, which cannot distinguish "still syncing" from "RPC never came back". The failure path also appended a second `H10_restart` criterion, and `verify_evidence.py` rejects duplicate ids, so the real reason was hidden behind a duplicate-id problem. |
| Change | New `poll_for_height` helper returns `(recovered, last_height, polls, last_error)`; the criterion detail now carries `frozen`, `last_height`, `polls` and the last RPC error, and the restarted node's log tail is attached on failure. `restart_check` records exactly one `H10_restart` criterion on every path. |
| Tests | New `scripts/multihost/test_restart_poll.py` (6 cases: early recovery, stuck height, dead RPC, error-then-recovery, error truncation, unexpected payload) wired into the `unit` job next to the inventory tests. |
| Evidence | `docs/evidence/2026-12-14-h10-restart-diagnostics/`. |
| Gate effect | None. Better diagnosis of an existing gate; no pass criterion changed. O1 and F6 remain BLOCKED. |
| Evidence class | `REPO` |
| Merge | Merged as `c4a8bb1` (PR #77) with expected head `fff3edb`; 16/16 checks passed. Not for `main`. |

### 1.16 Side-effect-free launch rehearsal (`start --check-only`)

| Item | Value |
|---|---|
| Branch | `fix/start-check-only-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`c4a8bb1`, after PR #77) |
| Gap | The mainnet start gate could only be exercised by starting a node, so a rehearsal failed after CometBFT was spawned; `svc-node doctor` is deliberately devnet-only and errors on a mainnet home. |
| Change | `start` and `abci` accept `--check-only`, which returns immediately after `loadStartInputs` — after every refusal, before `app.New`, the ABCI listener or `findCometBFT` — and prints the resolved identity as JSON. It reads an existing app state file but never creates one. |
| Why it cannot drift | The branch is inside the same function that decides a real start, so a rehearsal cannot pass where a real start would fail. |
| Tests | `TestStartCheckOnlyPassesWithoutStarting`, `TestStartCheckOnlyKeepsTheMainnetGates` (ack, digest, wrong digest), `TestABCICheckOnlyPassesWithoutStarting`. Negative case: `if false && *checkOnly` makes the positive test fail with the missing-CometBFT error. |
| Evidence | `docs/evidence/2026-12-14-start-check-only/`. |
| Gate effect | None. It exercises the existing gate; it does not close it. O1 and F6 remain BLOCKED. |
| Evidence class | `REPO` |
| Merge | Merged as `188de08` (PR #78) with expected head `24f1eb1`; 16/16 checks passed. Not for `main`. |

### 1.17 Refuse to start over app state from another chain

| Item | Value |
|---|---|
| Branch | `fix/app-state-identity-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`188de08`, after PR #78) |
| Gap | `App.InitChain` only runs on an empty state, so a home whose app state came from another chain (a restored backup, or a genesis swapped after the first run) would start and apply new blocks to foreign state. The start gate compared genesis, manifest, sidecar and home identity, but never the persisted app state. |
| Change | `verifyAppStateIdentity` runs inside `loadStartInputs`: if the app state exists it is loaded with `ledger.LoadState` (schema and invariant checks) and its `chain_id`, `network_id` and `profile` must equal the genesis identity. An unreadable state is refused rather than ignored. |
| Tests | `TestStartAcceptsAppStateFromTheSameChain`, `TestStartRejectsForeignAppState` (chain ID, network ID), `TestStartRejectsUnreadableAppState`. Negative case: removing the call accepts foreign state with `<nil>`. |
| Scope note | A restored *devnet* state is already refused one layer earlier by the ledger's profile invariants; this check covers the well-formed-but-foreign case that only the identity comparison can catch. |
| Evidence | `docs/evidence/2026-12-14-app-state-identity/`. |
| Gate effect | None. Tightens an existing refusal; O1 and F6 remain BLOCKED. |
| Evidence class | `REPO` |
| Merge | Merged as `db7c7e7` (PR #79) with expected head `1d17731`; 16/16 checks passed. Not for `main`. |

### 1.18 Bind multihost evidence to one chain in the verifier

| Item | Value |
|---|---|
| Branch | `fix/verify-evidence-identity-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`db7c7e7`, after PR #79) |
| Gap | `verify_evidence.py` treated the network block as optional: `network.genesis_sha256` was compared only when present, and `network.chain_id`/`network_id` were never read, so evidence from another chain could be cited for a P2 drill. |
| Change | Requires `network.chain_id`, `network.network_id` and a well-formed `network.genesis_sha256`; always binds that hash to every host's `genesis.json` upload; requires every host `identity` to carry the same chain and network ID. |
| Tests | Six new cases (missing chain ID, missing network ID, missing genesis hash, genesis mismatch, host identity mismatch, host identity missing); reverting the change fails five. `test_verify_evidence.py` is now a CI step. |
| Regression scope | No committed evidence file passes `verify()` today, so no prior acceptance is retracted (18→19 and 8→8 problems on the two committed artifacts). |
| Evidence | `docs/evidence/2026-12-14-verifier-chain-binding/`. |
| Gate effect | None. Strictly harder verification; P2 remains BLOCKED on real operators. |
| Evidence class | `REPO` |
| Merge | Merged as `a5b80da` (PR #80) with expected head `885981e`; 16/16 check-runs passed. Not for `main`. |

### 1.19 Confirm the endpoint chain before signing a transaction

| Item | Value |
|---|---|
| Branch | `feat/tx-chain-confirmation-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`a5b80da`, after PR #80) |
| Gap | `svc-node tx` signed for whatever `--chain-id` it was given and learned about a wrong network only from the node's `CodeChainID` rejection after signing; the devnet default made an unintended target easy to miss. |
| Change | Reads `node_info.network` from the endpoint and refuses to sign when it differs from `--chain-id`; `--dry-run` with an explicit `--nonce` stays offline (no confirmation is claimed); `chain_id` is printed in dry-run and broadcast output. |
| Tests | `tx_cmd_test.go`: mismatch refused with no broadcast, match broadcasts once, offline dry run needs no endpoint, output carries `chain_id`. Reverting the change fails the mismatch test. Devnet `C6` now signs a foreign-chain-ID tx offline and broadcasts it directly to keep proving node-side rejection (code 6), and asserts the client refuses in the online path. |
| Gate effect | None. Defence in depth; the node's own chain-ID check is unchanged. |
| Evidence | `docs/evidence/2026-12-14-tx-chain-confirmation/`. |
| Evidence class | `REPO` |
| Merge | Merged as `21e2a07` (PR #81) with expected head `ebb2d44`; 16/16 check-runs passed. Not for `main`. |

### 1.20 Require complete evidence checksum coverage

| Item | Value |
|---|---|
| Branch | `fix/evidence-coverage-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`21e2a07`, after PR #81) |
| Gap | `scripts/check-evidence.py` verified the manifests it found but ignored evidence directories without one, and never noticed files added after the checksums were written. 13 directories had no manifest and 51 files were unlisted, so those artifacts were not integrity-checked at all. |
| Change | Every evidence directory must carry `SHA256SUMS`, the manifest must list every file in the directory (including nested ones), and stale or malformed entries still fail. Existing directories were backfilled: 13 manifests created, 51 entries appended. |
| Tests | `scripts/test_check_evidence.py` (new, 9 cases) covers full coverage, missing manifest, unlisted file, digest mismatch, stale entry, nested file, empty directory, external entry and missing evidence root; wired into CI. |
| Numbers | 552 local digests verified, 4 external artifacts reported, 0 failures. |
| Gate effect | None. Integrity of the evidence record only; no gate state changes. |
| Evidence | `docs/evidence/2026-12-14-evidence-coverage/`. |
| Evidence class | `REPO` |
| Merge | Merged as `10f9712` (PR #82) with expected head `52a2414`; 16/16 check-runs passed. Not for `main`. |

### 1.21 Genesis identity in the long-running monitor

| Item | Value |
|---|---|
| Branch | `feat/monitor-genesis-identity-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`10f9712`, after PR #82) |
| Gap | The ops monitor checked reachability, network name, peers, height, progress and spread, but never read the genesis document. Two nodes started from different genesis files agreed on `/status` network while disagreeing on state, and the monitor stayed quiet until consensus stalled. Multi-host preflight binds genesis per host; the alerting path had no equivalent check. |
| Change | Samples `/genesis`, hashes the parsed document canonically (sorted keys, no whitespace; floats rejected), alerts `critical` when reachable nodes differ, when `--genesis-file` does not match, or when genesis `chain_id` differs from `/status`; `warning` when genesis cannot be read. Adds `svc_node_genesis_present`, `svc_cluster_genesis_consistent` and two Prometheus rules. |
| Tests | `test_svc_monitor.py` 8 -> 19 cases against a local JSON-RPC server that now answers `genesis`: cross-node mismatch, pinned mismatch/match, chain-id mismatch, unavailable genesis, float rejection, canonicalisation, metrics, CLI exit codes. Reverting the monitor change fails 11 of 19. |
| Integration | `smoke-monitor-live.sh` (real node, requires `status: ok`) and `test-incident-drill.sh` (four nodes, healthy monitor must exit 0) run in CI and would fail on a genesis warning. |
| Gate effect | None. O1 still needs a real testnet, independent operators and recorded drills. |
| Evidence | `docs/evidence/2026-12-14-monitor-genesis-identity/`. |
| Evidence class | `REPO` |
| Merge | Merged as `c69cbe4` (PR #83) with expected head `02583a1`; 16/16 check-runs passed, including the live monitor smoke and the four-node incident drill. Not for `main`. |

### 1.22 Bind operator binary digests in the multihost evidence verifier

| Item | Value |
|---|---|
| Branch | `fix/verifier-binary-binding-2026-12-14-v2` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`c69cbe4`, after PR #83) |
| Gap | The verifier checked host separation, genesis identity, key isolation, clocks and H1-H12, but never which binary each host ran. `H2_binaries: passed` records that the upload worked, so evidence with a divergent `svc-node` digest on one host was still accepted. |
| Change | Require an upload record with a well-formed SHA-256 for `svc-node`, `svc-wallet` and `cometbft` on every host, and one digest per binary across hosts. No harness or evidence-format change: the digests were already recorded. |
| Tests | `test_verify_evidence.py` 22 -> 25: missing upload record, divergent build, malformed digest. The genesis-mismatch test now selects by host and label instead of list index. Reverting the verifier fails exactly the three new cases. |
| Compatibility | Both committed harness evidence files already carry the three binary uploads and gain no new problem; they stay rejected as multi-host claims because they are single-machine orchestration runs. |
| Gate effect | None. F2/O1 still need real operators, real hosts and recorded drills. |
| Evidence | `docs/evidence/2026-12-14-verifier-binary-binding/`. |
| Evidence class | `REPO` |
| Merge | **Merged** as `11b9a7f` (PR #84). Not merged to `main`. |

### 1.23 Validator recruitment package and intake checker

| Item | Value |
|---|---|
| Branch | `docs/validator-recruitment-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`c69cbe4`) |
| Gap | The repository could run and verify a six-operator drill but had no way to find or screen operators. F2 and O1 both need real independent operators; the existing kit starts after acceptance. |
| Change | `docs/VALIDATOR-RECRUITMENT.md` (eligibility, independence screening, infrastructure questionnaire, private-testnet onboarding, key-handling rules, application handling, non-claims), `config/operator-intake.example.json`, and `scripts/ops/check_operator_intake.py` which rejects missing or unknown fields, placeholders, key material, unacknowledged statements, `example: true` records, and duplicate operator/asset/machine/SSH identity across records. Shared provider/region is a warning. |
| Tests | `test_check_operator_intake.py` 16 cases, wired into the `unit` CI job. Mutation checks: disabling semantic checks fails 6, disabling cross-record uniqueness fails 2. |
| Boundaries | No outreach, no publishing, no applicant data. No reward, token, Mainnet role or funds offered or implied. No keys, genesis, signing, deployment or activation. |
| Gate effect | None. F2/O1 stay BLOCKED; a package is not an operator. |
| Evidence | `docs/evidence/2026-12-14-validator-recruitment-package/`. |
| Evidence class | `REPO` |
| Merge | **Merged** as `2a9d805` (PR #85). Not merged to `main`. |

### 1.24 Package verifier requires MANIFEST.sha256 to cover the archive

| Item | Value |
|---|---|
| Branch | `fix/package-manifest-coverage-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`11b9a7f`) |
| Gap | `scripts/verify-package.sh` checked that manifest-listed files matched their hashes but never that every archive member was listed. An added `bin/svc-node.sh`, a shadowing DLL, a stale binary or a file beside the package directory passed verification. The archive hash only helps if the operator got `SHA256SUMS` out of band, so the manifest is the remaining per-file check. |
| Change | `check_manifest_covers_archive` walks the extracted archive and fails on any regular file absent from `MANIFEST.sha256`, including files outside the manifest's directory; `MANIFEST.sha256` itself is exempt; manifest paths normalised for both packager layouts. |
| Tests | `test-verify-package.sh`: unlisted tar member, unlisted zip member, file beside the package root, manifest member missing from the archive. Removing the coverage call fails the first case. Existing CI jobs run the verifier on real devnet and laptop packages, so the rule is exercised on genuine output. |
| Boundaries | No change to archive hashes, forbidden-file rules, PE checks, packaging or release parameters. |
| Gate effect | None. Strengthens E2 verification; release signing and independent verification remain open. |
| Evidence | `docs/evidence/2026-12-14-package-manifest-coverage/`. |
| Merge | **Merged** as `5ed7c8a` (PR #86). Not merged to `main`. |
### 1.25 Installers refuse unlisted archive members

| Item | Value |
|---|---|
| Branch | `fix/installer-manifest-coverage-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`11b9a7f`) |
| Gap | `verify-package.sh` rejects unlisted members, but the documented operator flow runs the packaged installer instead, and on Windows that is the only native check. `install.sh` and `install.ps1` hashed only the files the manifest named, then copied binaries into the user prefix. Neither installer had any test. |
| Change | `install.sh` gains `verify_manifest`, `install.ps1` gains the same rule in `Verify-Manifest`: hash every listed file, require every manifest entry to exist, and reject any file the manifest does not list, before the prefix is created. Paths normalised for `./`, `\` and CRLF. Review added a bash rule that also refuses an entry which is neither a regular file nor a directory, such as a symlink, because `find -type f` cannot see it and the manifest cannot describe it. |
| Tests | New `scripts/laptop/test-install.sh` (six cases, including the symlink case) in the `unit` job and `scripts/laptop/test-install.ps1` (five cases, Windows fixture PE) in the Windows job. Disabling the coverage comparison fails the unlisted case; disabling the non-regular-entry check fails the symlink case. |
| Boundaries | No change to install targets, permissions, key handling or package contents. |
| Gate effect | None. Strengthens the operator-facing verification path; release signing and independent verification remain open. |
| Evidence | `docs/evidence/2026-12-14-installer-manifest-coverage/`. |
| Evidence class | `REPO` |
| Merge | **Merged** as `cf80a99` (PR #87). Not merged to `main`. |

### 1.26 Intake checker rejects personal and network data

| Item | Value |
|---|---|
| Branch | `fix/intake-personal-data-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`5ed7c8a`) |
| Gap | The recruitment package tells candidates to keep names, email addresses, phone numbers and public IPs out of the intake record, and that record is committed. The checker did not enforce it: `operator_id: alice@example.com` and `host.provider: 203.0.113.7` both passed with no errors, so a candidate who ignored the guidance published personal data with `"ok": true`. |
| Change | `_looks_personal` rejects email addresses, IPv4 addresses, phone numbers and IPv6 addresses (compressed or eight-group) in any string value, including drill-window list items. Octets are range-checked so build numbers like `10.0.22631` pass, IPv6 needs `::` or eight groups so clock times pass, and a phone number needs 9-15 digits with `+`, parentheses or spaces and no `YYYY-MM-DD` date, so ISO dates and numeric asset tags pass. |
| Tests | Eight cases added (24 total). Disabling the check fails the five rejection cases and leaves 19 passing. The first phone rule was rejected in review for matching `2026-01-10` inside any value; the probe is recorded in the evidence. |
| Boundaries | No change to schema, required fields, independence rules, outreach or handling policy. |
| Gate effect | None. Protects candidates from publishing personal data; F2/O1 stay BLOCKED. |
| Evidence | `docs/evidence/2026-12-14-intake-personal-data/`. |
| Evidence class | `REPO` |
| Merge | **Merged** as `e4a98c3` (PR #88). Not merged to `main`. |

### 1.27 Intake record enforces documented minimums and two drill windows

| Item | Value |
|---|---|
| Branch | `fix/intake-minimums-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`5ed7c8a`) |
| Gap | `docs/LAPTOP-VALIDATOR.md` documents 2 cores, 2 GB RAM and 10 GB free disk per validator. The intake record had no CPU field and the checker accepted any positive integer for memory and disk, so a 1 GB host passed. One drill window was also accepted for work the runbook schedules as two drills. |
| Change | `host.cpu_cores` required; `cpu_cores < 2`, `mem_gb < 2`, `disk_free_gb < 10` rejected with the minimum named; at least two distinct drill windows required; `schema_version` 2 so a v1 record is refused instead of read with a missing CPU field. |
| Tests | Four cases added. Removing the minimum check fails one; removing the window rules fails two. |
| Boundaries | Uses the package's own documented minimums. No protocol or tokenomics parameter. |
| Gate effect | None. F2/O1 still need real hosts; a declaration is not verification. |
| Evidence | `docs/evidence/2026-12-14-intake-minimums/`. |
| Evidence class | `REPO` |
| Merge | Merged into `readiness/f1-f2-ci-2026-12-13` as `5451c5d` (PR #89). Not `main`. |

### 1.28 Mainnet-like simulation matrix

| Item | Value |
|---|---|
| Branch | `feat/simulation-matrix-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`5ed7c8a`) |
| Gap | The suites that exercise the intended Mainnet configuration existed but were scattered: no artefact said which scenario covers which gate, what assertion decides pass, or that a scenario was skipped because a toolchain was absent. A skipped step could read as coverage. |
| Change | `scripts/sim/matrix.py` with 14 scenarios across F1, F2, F3, F5, F6, E2 and O1. Each scenario carries `proves` and `cannot_prove` text and assertions beyond `exit==0`. Statuses `passed`/`failed`/`skipped-prereq`/`partial-prereq`/`skipped-platform`; `--strict` (used by CI) turns a missing prerequisite into a failure. Per-run evidence: `environment.txt`, per-step logs, `results.json` with each assertion and log hash, `SHA256SUMS`. New CI job `simulation-matrix` runs the fast tier and uploads the evidence. |
| Tiers | `fast` on every PR; `slow` covers the local devnet C1-C16 (consensus, partition, latency/loss, replay, genesis tamper), launch failover and the Linux package install/uninstall lifecycle; `windows` covers the Windows installer and smoke tests on a Windows runner. |
| Tests | `scripts/sim/test_matrix.py` (18 tests) covers log naming, scenario ids, tier labels, claim fields, step working directories and the fail-closed selector rule, and runs in the unit job. On a host with Go 1.26.12 the fast tier runs end to end; the first runs exposed four runner defects (log names over the filesystem limit, Go steps run at the repository root, an incident-drill assertion that expected a line the drill never prints, and `go test -run` passing when a selector matches nothing). After the fixes all 10 fast scenarios pass with `-v` pass assertions on every named test. |
| Boundaries | Simulation only. Ephemeral identities, loopback networking, synthetic balances. No production key, genesis, signature, deployment, testnet or Mainnet activation. |
| Gate effect | None of F1, F2, F3, F5, F6, E2 or O1 closes. The matrix records which code-level assertions pass; operator independence, custody, external infrastructure, independent verification and founder authorization stay blocked. |
| Evidence | `docs/evidence/2026-12-14-simulation-matrix/`, `docs/SIMULATION-MATRIX.md`. |
| Evidence class | `REPO` |
| Merge | Merged into `readiness/f1-f2-ci-2026-12-13` as `5867001` (PR #90). Not `main`. |

### 1.29 Doctor RPC checks fail closed

| Item | Value |
|---|---|
| Branch | `fix/doctor-rpc-config-hardening-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`e4a98c3`) |
| Finding | `svc-node doctor` judged the RPC configuration with whole-file substring searches. `unsafe=true`, `cors_allowed_origins = ["*", "https://a.example"]` and a multiline list containing `"*"` all reported `ok`, and a key in another section reported `error`. Severity: medium. The generated config is safe, so the defect bites on hand-edited or third-party configs, which is when `doctor` is trusted. |
| Change | `node/cmd/svc-node/rpc_config.go` reads the config by section and key, compares booleans semantically, splits CORS lists into elements, and strips comments without cutting a `#` inside a string. New `rpc_bind` warning when `[rpc] laddr` is not loopback, because CometBFT RPC has no authentication or rate limiting. |
| Tests | `rpc_config_test.go`: 8 tests covering section scoping, comments, multiline lists, CORS elements, loopback forms, generated defaults and every formatting variant. Mutation with the old substring logic fails two tests. |
| Verification | `go test ./cmd/svc-node/` passes. A generated node home shows `laddr = tcp://127.0.0.1:26657`, `cors_allowed_origins = []` and doctor rows `rpc_unsafe ok`, `rpc_cors ok`, `rpc_bind ok`. |
| Boundaries | No policy or default change. The new check is a warning; an operator may still expose RPC behind a firewall. Simulation cannot show a real deployment is firewalled. |
| Evidence | `docs/evidence/2026-12-14-doctor-rpc-config/`. |
| Evidence class | `REPO` |
| Merge | Merged into `readiness/f1-f2-ci-2026-12-13` (PR #91). Not `main`. |


### 1.30 Adversarial security exercise with a fail-closed verdict

| Item | Value |
|---|---|
| Branch | `feat/adversarial-security-exercise-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`5867001`, with PR #91) |
| Gap | Security evidence was spread across suites with no artefact naming the attacker goal, the check that decides pass, or what the exercise cannot establish. A skipped scenario could read as coverage, and there was no place to record a known weakness and its status. |
| Change | `scripts/sim/adversarial.py`: 15 attack classes (consensus, Sybil, 51%, partition/replay, mempool, parsers, signing threshold, mint/treasury/vesting, chain-ID, state corruption, RPC, supply chain, peer discovery, upgrade, resource exhaustion). Each carries `goal`, `establishes`, `cannot_establish`, severity and tier. Findings carry `open`/`fixed`/`mitigated`/`untested`/`external`; a `fixed` or `mitigated` finding must name evidence and a retest, an `untested` or `external` one must say why it cannot be closed. Exit is 1 on any failed check or any `open` finding at or above `--fail-on`. Reports `SECURITY-VERDICT.md`, `findings.json`, per-check logs and `SHA256SUMS`. |
| Findings recorded | ADV-001 A11 doctor RPC substring match (fixed in PR #91, retested); ADV-002 CometBFT RPC has no auth or rate limiting (mitigated by loopback bind and a doctor warning); ADV-003 no per-peer rate limiting (untested, needs load test); ADV-004 stake-only Sybil resistance (untested, needs real stake distribution); ADV-005 novel exploits and independent review (external). |
| Tests | `scripts/sim/test_adversarial.py` (17 tests) pins unique ids, the claim fields, log-name safety, the finding vocabulary, the rule that a closed finding names evidence, the rule that a failed attack becomes an open finding, and the gate arithmetic. CI job `adversarial-security` runs the fast tier and uploads the evidence. |
| Verification | Fast tier on this host: 11 passed, 4 `skipped-tier`, 0 failed. The first run failed A11 with the fail-closed selector rule because `TestRpcConfigChecks` did not exist before PR #91, which is the rule working as intended. |
| Boundaries | Simulation only. Ephemeral identities, loopback networking, synthetic balances. No production key, genesis, signature, deployment, public testnet or activation. |
| Gate effect | None. The exercise records which attack classes the code refuses today; an independent audit, real validators and founder authorization remain required. |
| Evidence | `docs/evidence/2026-12-14-adversarial-security/`, `docs/ADVERSARIAL-SECURITY.md`. |

### 1.31 Orchestration smoke port collision (O1 tooling defect)

| Item | Value |
|---|---|
| Branch | `fix/orchestration-port-alloc-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`28d9c83`) |
| Observed failure | CI run `49284961216`, job `151637983583`, head `c5dd481`: `H8_start` failed on `orch-node1` with `listen tcp 0.0.0.0:48820: bind: address already in use`; `H9_health` then failed because node 1 never joined while nodes 2-4 reached height 209. |
| Root cause | The smoke picked the port block by binding `127.0.0.1:0` and rounding up into the ephemeral range. A node binds `0.0.0.0`, and any socket held on the port by another local address (a runner's outbound connection on its private IP) blocks the wildcard bind while the loopback probe reports the port free. Reproduced locally: `10.8.53.7:42252` leaves `127.0.0.1:42252` bindable and `0.0.0.0:42252` unbindable. The harness preflight had the same blind spot: `port_in_use` listed listeners only. |
| Change | `scripts/multihost/free_ports.py` probes the wildcard address for every port the hosts need and allocates below the ephemeral range; the smoke script uses it. `port_in_use` now reads `/proc/net/tcp` and `/proc/net/tcp6` so a bound socket on any local address counts as used, with `ss -tan` and `netstat -ant` fallbacks. |
| Tests | `scripts/multihost/test_free_ports.py` (7 tests: wildcard probe sees a bound socket, the loopback probe misses it, block rejection, allocation, ephemeral-range bound, CLI) and `scripts/multihost/test_probe_ports.py` (3 tests: free port, listener, socket connected on a private address). Both run in the `orchestration-smoke` job before the smoke. |
| Verification | Local: 7 + 3 + 13 harness tests OK; allocator returns a base below 32768 whose 12 ports bind. CI: the `orchestration-smoke` job on this head is the end-to-end proof. |
| Boundaries | `REPO`. The smoke remains `orchestration_only=true`, `multi_host=false`. Not physical multi-host, operator or gate evidence. |
| Gate effect | None. O1 still needs real independent operators, authorized infrastructure and founder authorization. |
| Evidence | `docs/evidence/2026-12-14-orchestration-port-collision/`. |
| Evidence class | `REPO` |
| Merge | Merged into `readiness/f1-f2-ci-2026-12-13` as `7048dd9` (PR #93, head `c2dfdd0`, 17 checks passed). Not `main`. |

### 1.32 Adversarial exercise: real-world findings stay launch blockers

| Item | Value |
|---|---|
| Branch | `feat/adversarial-security-exercise-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` |
| Defect | `gate_exit` failed only on an `open` finding. ADV-005 (high, `external`) and ADV-004 (medium, `untested`) were printed in the verdict and then ignored by the exit code, so a run could look clean while a launch blocker was known. |
| Change | `launch_blockers()` collects `open`, `untested` and `external`; `SECURITY-VERDICT.md` and `findings.json` report them with `mainnet_ready: false`; `--require-launch-clear` fails the exit code while any remain. Not the default: the external audit would keep every pull-request run red. |
| Runner defects fixed | `matrix.py` ignored `step.shell`, so the Windows scenario tried to spawn a `.ps1` directly and failed instead of skipping; steps now receive `SVC_STEP_EVIDENCE` so a devnet artefact lands in the evidence directory, not the repository root. |
| Result | `--tier all --strict` at head `9fede7f`: 15 of 15 attack classes passed, 0 failed, 3 launch blockers, rc=0. The four devnet-backed classes (A01, A03, A04, A15) ran for real: quorum finality and one-validator stop, four-validator threshold, partition heal with foreign chain ID and replay refused, finality under latency and loss. |
| Verification | `test_adversarial.py` 22 tests, `test_matrix.py` 24 tests (one skipped), `test_readiness_verdict.py` 10 tests. CI: fast tier in `adversarial-security` with the unit tests in front, dispatch-only slow tier, and the Windows tier inside the Windows job. |
| Boundaries | `REPO`. Ephemeral identities, loopback devnet, synthetic balances. No audit, no live system, no production key or genesis. |
| Gate effect | None. The three blockers are `REAL-WORLD`. |
| Evidence | `docs/evidence/2026-12-14-adversarial-security/` (fast tier) and `slow-tier/` (full run). |
| Merge | **Merged** through PR #92 as `944434a`. Not merged to `main`. |

### 1.33 Combined readiness verdict

| Item | Value |
|---|---|
| Branch | `feat/adversarial-security-exercise-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` |
| Change | `scripts/sim/readiness_verdict.py` merges the matrix `results.json` and the adversarial `findings.json` into one verdict, keeps `REPO`, `REAL-WORLD` and `FOUNDER-AUTH` apart, and reports `mainnet_ready` only when no repository failure and no launch blocker remain. A CI job combines the two dispatch-only slow runs. |
| Defect found and fixed | The tool read `scenarios` while `matrix.py` writes `results`, so the matrix section came out empty and the verdict would have read zero scenarios as zero failures. Fixed, with a regression test for the real shape. |
| Result at head `9fede7f` | `{"mainnet_ready": false, "repo_failures": 0, "launch_blockers": 3, "matrix": {"passed": 13, "skipped-platform": 1}, "adversarial": {"passed": 15, "failed": 0}}`. |
| Verification | Full matrix `--tier all --strict`: 13 passed, 1 `skipped-platform` (S14 needs Windows), 0 failed, rc=0. `--allow-blockers` publishes the verdict in CI without turning a blocker into a pass; it still fails on a repository failure. |
| CI wiring | `readiness-verdict-fast` runs on every push after the fast matrix and the fast adversarial job and publishes the verdict in the job summary; `readiness-verdict` combines the two dispatch-only slow runs. |
| Boundaries | `REPO`. A green verdict is not operator, custody, audit or founder evidence. |
| Evidence | `docs/evidence/2026-12-14-simulation-matrix/`, `docs/evidence/2026-12-14-readiness-verdict/`. |
| Merge | **Merged** through PR #92 as `944434a`. Not merged to `main`. |

### 1.34 Devnet harness fails closed when a node is gone

| Item | Value |
|---|---|
| Branch | `fix/devnet-harness-fail-closed-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`7048dd9`) |
| Observed failure | An intermittent C9 run failed with `'NoneType' object has no attribute 'pid'`. The message names neither the node nor the reason, so the failure could not be attributed without rerunning. |
| Root cause | `Node.isolate`, `Node.restore`, `comet_pid` and the C1 process-identity check read `self.proc.pid` directly. A node that was never started, was stopped, or had died raised `AttributeError` inside the harness instead of a check failure. `committed_height()` had the same shape: a missing or truncated `data/svc-app-state.json` raised `FileNotFoundError` or `JSONDecodeError`. |
| Change | `Node.running_pid()` is the only pid read. It raises `CheckFailed` naming the node and either "node is not running" or "node exited with status N; see <log path>". `committed_height()` reports a missing file, invalid JSON and a missing or non-integer height as `CheckFailed` naming the path. No timeout was raised and no check was relaxed. |
| Tests | `scripts/devnet/test_run_devnet_diagnostics.py` grows from 3 to 10 tests: never started, exited with status, running, isolate and restore on a stopped node, missing state file, non-integer height, invalid JSON. |
| Verification | Local devnet `--workdir /tmp/devnet-harness-check`: rc=0, 16 of 16 criteria (C1-C16) passed, so the pid path used by C1, C8, C9 and C13 behaves as before. CI: the `devnet` job runs the same harness on this head. |
| Boundaries | `REPO`. Loopback devnet, ephemeral identities. Not operator evidence, not multi-host, not a gate closure. |
| Gate effect | None. O1 still needs real independent operators, authorized infrastructure and founder authorization. |
| Evidence | `docs/evidence/2026-12-14-devnet-harness-fail-closed/`. |
| Evidence class | `REPO` |
| Merge | **Merged** as `23bec93` (PR #94). Not merged to `main`. |

### 1.35 Devnet port collisions made suites report defects that were not there

| Item | Value |
|---|---|
| Branch | `feat/adversarial-security-exercise-2026-12-14` (carries PR #96 and PR #94) |
| Base | `readiness/f1-f2-ci-2026-12-13` |
| Observed failure | `adversarial.py --tier all --strict` at `0d7ea03` reported `{"failed": 4, "passed": 11, "launch_blockers": 7}`. A01, A03, A04 and A15 each failed with `start ABCI server: listen tcp 127.0.0.1:27628: bind: address already in use`. |
| Root cause | `run_devnet.py` used `BASE_PORT = 27600` for every run. The adversarial classes run devnets in parallel, so they claimed the same ports and the losers died at startup. The criteria that depend on those devnets could not pass, which produced four false `launch_blockers`. |
| Second collision | The first fix selected the first free block of `27600 + 50k`, which put one class on base `27650`. That block covers `27656-27658`, the `svc-node init` defaults, so A11's fresh-home `doctor` attached to a devnet node and failed with `{'rpc_network': 'error'}`. `doctor` was right; the check was not isolated. |
| Change | `run_devnet.py`: a block is usable only when every node port binds on the wildcard address; a per-block `flock` is held for the process lifetime so two runs cannot pick the same block in the probe race; no block may cover the `init` defaults; the probe sets `SO_REUSEADDR`; `--base-port` pins and fails closed; `--validators` below 4 is rejected because C2, C8, C9 and C14 need a majority that survives stopped validators. `adversarial.py`: the A11 home gets an ephemeral RPC port. |
| Tests | `scripts/devnet/test_run_devnet_diagnostics.py` 17 tests, including the block probe, the pinned-block failure, the default-port exclusion for 1 to 10 nodes and the validator floor. |
| Verification at `228467f` | matrix `--tier all --strict`: 13 passed, 1 `skipped-platform` (S14, Windows), 0 failed, rc=0. adversarial `--tier all --strict`: 15 passed, 0 failed, 3 launch blockers, rc=0. Combined verdict: `{"mainnet_ready": false, "repo_failures": 0, "launch_blockers": 3}`. |
| Before and after | `0d7ea03`: 11 passed, 4 failed on bind. `b63c0f6`: 14 passed, 1 failed on the default port. `228467f`: 15 passed, 0 failed. |
| Boundaries | `REPO`. One Linux host, loopback devnets, ephemeral keys, synthetic balances. Removes two ways the harness could lie; it is not a security review. |
| Gate effect | None. The three remaining blockers are `REAL-WORLD`: independent audit, real stake across independent owners, per-peer load testing. |
| Evidence | `docs/evidence/2026-12-14-devnet-port-collisions/`. |
| Evidence class | `REPO` |
| Merge | **Merged** through PR #92 as `944434a`, with PR #96 and PR #94 merged into that branch. Not merged to `main`. |

### 1.36 The Windows tier ran in CI, on `windows-latest`, at the merged head

| Item | Value |
|---|---|
| Branch | `feat/adversarial-security-exercise-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` |
| Gap | The Windows scenarios existed only as a local `--tier windows` run. `build-windows.yml` has no `pull_request` trigger, so a PR could merge without any Windows job exercising the package or the node. |
| Change | `devnet.yml` gains the `windows-latest` steps `Windows installer tests`, `Windows consensus-node runtime smoke` and `Run the Windows-tier simulation scenario`, and uploads `svc-simulation-matrix-windows` and `svc-windows-runtime-evidence`. |
| Verification | `pull_request` run 49314432408, job 151740597441, runner label `windows-latest`, steps 7-11 all success. `workflow_dispatch` run 49315082763, job 151742966622, same steps success. |
| Artifact evidence | `svc-simulation-matrix-windows` digest `sha256:812a8e94…`, `results.json` `S14-package-lifecycle-windows` `passed`; `svc-windows-runtime-evidence` digest `sha256:eb292018…`, `status: ok`, platform `Microsoft Windows NT 10.0.26100.0`. |
| Exact head | `78cb81d918865ae43dc830cd25fc3ab3bf1df4d5`; 38 check-runs success, 3 skipped (the dispatch-only strict tiers). |
| Boundaries | `REPO`. One disposable Windows runner. Not operator evidence. |
| Evidence | `docs/evidence/2026-12-14-windows-tier-and-strict-tiers/`. |
| Merge | Squashed as `944434a081fb911c0712b0692ac281435ba8ac9c` into `readiness/f1-f2-ci-2026-12-13`. Not `main`. |

### 1.37 The Windows lifecycle test now asserts uninstall and hard-kill recovery

| Item | Value |
|---|---|
| Branch | `fix/windows-lifecycle-recovery-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`7048dd9`) |
| Gap | The Windows installer test stopped at an upgrade. Nothing checked that uninstall removes the binaries, that a second uninstall succeeds, or that a node restarted after a hard kill reaches its pre-kill height. A package could install cleanly and still leave files behind or lose committed state. |
| Change | `test-install.ps1` uninstalls, requires the three binaries and the share directory to be gone, and requires the second uninstall to exit 0. `test-windows-smoke.ps1` kills the node, restarts it from the same home and requires `latest_block_height >= pre-kill height` within 90 seconds, then records `recovered_after_hard_kill`, `height_before_kill` and `height_after_recovery`. |
| Verification | Run 49299544839 job 151687957866 and run 49315082763 job 151742966622, both `windows-latest`, steps 7 and 8 success. `windows-smoke.json` sha256 `7dfe0967…` (run 49299544839) and `21214488…` (run 49315082763) both `recovered_after_hard_kill: true`. |
| Exact head | `7d6c34fa4b7b0894340178cc0b33db295ddae035`; 17 of 17 check-runs success. |
| Boundaries | `REPO`. A 3-second pause before restart lets the killed process release its port; if it does not, the check fails closed rather than retrying silently. |
| Evidence | `docs/evidence/2026-12-14-windows-tier-and-strict-tiers/`. |
| Merge | Squashed as `906195a5fbaf3ed40250f3773b0d301faa204af7` into `readiness/f1-f2-ci-2026-12-13`. Not `main`. |

### 1.38 A Windows runner wrote evidence manifests that only Windows could verify

| Item | Value |
|---|---|
| Branch | `fix/sim-evidence-posix-manifest-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`23bec93`) |
| Observed | `sha256sum -c SHA256SUMS` inside `svc-simulation-matrix-windows` reported `'S14-package-lifecycle-windows\01-windows-installer-tests-fe5fa85c.log': No such file or directory` for two entries, while the two top-level entries verified. |
| Root cause | `matrix.py` and `adversarial.py` wrote `str(path.relative_to(evidence))`, which uses the host separator. The manifest therefore verified only on the host that produced it, and `check-evidence.py` would report a missing file rather than an unportable path. |
| Change | A shared `write_manifest()` writes `as_posix()` paths; `check-evidence.py` rejects a backslash entry with `non-portable path separator` instead of `missing`. |
| Tests | `scripts/sim/test_matrix.py` gains 2 tests (posix separators, manifest excludes itself); `scripts/test_check_evidence.py` gains 1 (backslash rejected). |
| Verification | 27 matrix tests OK, 12 evidence tests OK, `python3 scripts/check-evidence.py` 667 verified, 0 failed. |
| Boundaries | `REPO`. A portability defect in the evidence format, not a protocol change. |
| Merge | **Merged** as `d2e8383` (PR #97). Not merged to `main`. |

### 1.39 A C12 rebuild mismatch is now attributable

| Item | Value |
|---|---|
| Branch | `fix/c12-reproducible-diagnostics-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`906195a`) |
| Observed | The first concurrent run at `78cb81d` failed A03 with `C12_reproducible_build: rebuild differs: da0f5ca7… != e6e94c31…`. Two hashes cannot distinguish an environment difference from a nondeterministic build. |
| Investigation | Sixteen concurrent `go build -trimpath -buildvcs=false` runs in one tree were byte-identical (`e6e94c31…`); builds at `46d9c53`, `23bec93` and `78cb81d` were byte-identical, so no source difference explains it. Two later runs at the same head passed (matrix 13 passed, adversarial 15 passed). |
| Change | On a mismatch C12 builds a third time, writes `c12-reproducibility.json` with the three hashes, which build matches which, `go version`, the build environment (`GOFLAGS`, `GOOS`, `GOARCH`, `CGO_ENABLED`, `GOAMD64`, `GOEXPERIMENT`, `GOFIPS140`, `GODEBUG`) and `go version -m` for the first and rebuilt binaries, and names the report path in the failure. |
| Tests | `scripts/devnet/test_run_devnet_diagnostics.py` grows to 18 tests: the report content and the failure path that writes it. |
| Verification | `python3 scripts/devnet/run_devnet.py --workdir /tmp/devnet-c12`: rc=0, `PASS C12_reproducible_build`. |
| Honest status | The original mismatch stays **unexplained**. The next occurrence will name its cause instead of leaving two hashes. It is not represented as resolved. |
| Merge | **Merged** as `ed91276` (PR #99), exact head `041e8169c3b2`. Not merged to `main`. |

### 1.40 The founder authorization pack records what only the founder can supply

| Item | Value |
|---|---|
| Branch | `docs/founder-authorization-pack-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`906195a`) |
| Content | `docs/MAINNET-FOUNDER-AUTHORIZATION-PACK.md` classifies all 13 hard blockers as `REPO`, `FOUNDER-AUTH` or `REAL-WORLD`, gives the forced authorization order, the handover table, the reserved actions and 10 founder questions. `docs/MAINNET-PARAMETERS-IMPLEMENTED-VS-PROPOSED.md` lists the 16 staking parameters with the enforced rule, the covering test, the proposal and `NOT APPROVED`. |
| Templates | Six empty record shapes under `docs/templates/`: allocation wallets, treasury custodians, validator operators, release signers, manifest review, final GO. |
| Guard | `scripts/mainnet/check_authorization_pack.py` fails if a template gains a value, an `svc…` address, a 40+ hex string, a PEM block or a non-structural number; `scripts/test_check_authorization_pack.py` has 7 tests, each mutating a copy. Both run in the `unit` job and in `scripts/check-repo-safety.sh`. |
| Gate effect | None. The pack states 0 CLOSED, 6 PREPARED, 7 BLOCKED, unchanged. |
| Boundaries | `FOUNDER-AUTH` preparation only. No value, key, address or parameter is approved by this work. |
| Merge | **Merged** as `9df3278` (PR #98), exact head `87e2597dec3f`. Not merged to `main`. |

### 1.41 The Windows tier and the strict tiers are recorded at the merged head

| Item | Value |
|---|---|
| Branch | (docs branch, merged as `fa7a5095ba4c`) |
| Base | `readiness/f1-f2-ci-2026-12-13` |
| Head | `1323bcb57f1b` |
| Change | Records the exact run, job, artifact and hash IDs for the three Windows jobs and the strict slow tiers at the merged head, and names the portability defect the Windows runner exposed. |
| Evidence | `docs/evidence/2026-12-14-windows-tier-and-strict-tiers/` (`README.md`, `checks.txt`, `SHA256SUMS`); this register and its manifest. |
| CI | Exact head `1323bcb57f1b`: 22 check-runs, 19 success, 3 skipped by design (combined verdict and the two strict slow tiers, which run on schedule or dispatch). |
| Evidence class | `REPO` (a record of CI runs). No `REAL-WORLD` claim. |
| Merge | **Merged** as `fa7a5095ba4c` (PR #100). Not merged to `main`. |

### 1.42 The combined verdict now fails when the Windows tier is missing

| Item | Value |
|---|---|
| Branch | `fix/verdict-include-windows-tier-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` |
| Head | `92bc7124c5b8` |
| Defect | The combined verdict ran on ubuntu, where the Windows scenario is skipped-platform, so it reported that no Windows scenario was present even when a Windows runner had passed it. A tier could disappear without failing the verdict. |
| Change | `scripts/sim/readiness_verdict.py` merges Windows results by scenario id and the CI verdict jobs require them; a missing Windows scenario fails the verdict. |
| Tests | `scripts/sim/test_readiness_verdict.py` (+70 lines). |
| CI | Exact head `92bc7124c5b8`: 22 check-runs, 19 success, 3 skipped by design. |
| Evidence class | `REPO` |
| Gate effect | None. Verification coverage only. |
| Merge | **Merged** as `c612c4776591` (PR #101). Not merged to `main`. |

### 1.43 Launcher verify pins the published bundle digest and genesis hash

| Item | Value |
|---|---|
| Branch | `feat/launcher-verify-pins-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` |
| Head | `45ebb51e4097` |
| Defect | `svc-launcher verify` printed the bundle digest and genesis hash; the operator had to compare them with the publication by eye, and a near-miss would pass. |
| Change | `--expect-digest` and `--expect-genesis-sha256` reject a malformed pin before the bundle is read and fail closed on a mismatch. `node/internal/launch/pins.go` holds the comparison. |
| Tests | `node/internal/launch/pins_test.go` (both pins: match, mismatch, short, long, non-hex, placeholder), `node/cmd/svc-launcher/main_test.go`. |
| Docs | `docs/MAINNET-LAUNCH.md` shows the pinned invocation. |
| CI | Exact head `45ebb51e4097`: 22 check-runs, 19 success, 3 skipped by design. |
| Evidence class | `REPO` |
| Gate effect | None. F6/E2 preparation only; no release, signature or GO. |
| Merge | **Merged** as `e6a9bdf6c433` (PR #102). Not merged to `main`. |

### 1.44 The supervisor now pins the node executable hash

| Item | Value |
|---|---|
| Branch | `fix/supervisor-binary-pin-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`e6a9bdf`) |
| Head | `2fe7815968f8` |
| Defect | The Windows profile pinned the genesis file (`chain.genesis_sha256`) but `svc-validator start` launched whatever file sat at `node.binary`, so a replaced `svc-node.exe` ran with the validator key in its environment while `validate` printed `OK`. |
| Change | New optional `node.binary_sha256`. A configured pin is checked on `validate`, `doctor` and `start` (all load through `load_checked`): malformed pin -> `node.binary.sha256`, mismatch -> `node.binary.hash_mismatch` with both hashes printed, absent pin -> `node.binary.unpinned` warning. `show`, `doctor` and `start --dry-run` print the pin state. Templates mark the pin required for testnet/mainnet and optional for devnet; `docs/INSTALL-WINDOWS.md` documents it and adds a troubleshooting row. |
| Tests | `src/config.rs` +4: matching pin accepted, mismatch rejected with both hashes in the message, malformed pins rejected (`abc`, 64 non-hex, `REQUIRED_...`), absent pin warns without failing. `cargo test --locked --all-targets`: 36 + 14 pass. |
| CLI verification | Fixture PE and genesis: wrong pin -> `[ERROR] node.binary.hash_mismatch ... pins aaaa..., file is 8c2a...` rc 3; correct pin -> `OK` rc 0; empty pin -> `[WARN] node.binary.unpinned` rc 0; `doctor` with a wrong pin -> `error: doctor found 1 error(s)` rc 3. |
| Local checks | `bash scripts/check-repo-safety.sh` PASS, `python3 scripts/check-evidence.py` PASS, clippy clean apart from two pre-existing warnings (`src/ops.rs:661`, `src/util.rs:48`). `cargo fmt` was not run globally because HEAD is not rustfmt-clean. |
| Evidence class | `REPO` |
| Gate effect | None. Release-integrity preparation (F6/E2); no policy, parameter or protocol change. |
| Merge | **Merged** as `b196410` (PR #103), exact head `2fe7815968f8`. Not merged to `main`. |

### 1.45 The laptop package now carries a deterministic dependency inventory

| Item | Value |
|---|---|
| Branch | `feat/sbom-inventory-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` |
| Head | `15bb7880db52` |
| Defect | The E2 action package lists an SBOM as a release prerequisite; the repository produced none, so two builders could not compare the dependency set. |
| Change | `scripts/sbom.py` reads `node/go.mod`, `node/go.sum` and `Cargo.lock` into a sorted, timestamp-free `sbom.json` with `--expect-sha256` pinning; `scripts/package-laptop.sh` writes it into the package stage and records `sbom_sha256` in `BUILD-INFO.txt`. |
| Tests | `scripts/test_sbom.py`, 15 cases, wired into the `unit` job. Re-run locally at the exact head: 15 tests OK; two consecutive renders byte-identical (`sha256=6244f992e98d`). |
| Boundaries | Inventory, not attestation. No signed release, no binding of the SBOM to a launch bundle, no standard format (SPDX/CycloneDX) yet. |
| Evidence class | `REPO` |
| Gate effect | None. E2 stays BLOCKED on release keys, the signing ceremony, the independent verifier and the separate security review. |
| Merge | **Merged** as `3f6fefb` (PR #105), exact head `15bb7880db52`. Not merged to `main`. |

### 1.46 Genesis preflight rejects an unusable validator set

| Item | Value |
|---|---|
| Branch | `fix/genesis-validator-set-checks-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` |
| Head | `8f7dd5cfcf93` |
| Defect | `genesis.Validate` checked duplicate consensus keys only in the staking branch, so a directly declared validator set with the same ed25519 key twice passed `genesis verify`, `start`, `doctor` and `checkpoint verify`. Total voting power above the CometBFT maximum was accepted too and only failed when the validator set was built at startup. |
| Change | One `checkValidatorSet` helper, called from `Build` and `Validate`: duplicate consensus address -> error naming the address; running total above `cmttypes.MaxTotalVotingPower` -> error naming the limit, written as `v.Power > max-total` so the sum cannot overflow. The staking branch keeps its own mapping/power checks. |
| Tests | `internal/genesis` +3 (`Validate` duplicate, `Validate` overflow boundary, `Build` overflow), `cmd/svc-node` +1 operator-facing `genesis verify` duplicate case. Re-run locally at the exact head: both packages pass; a duplicated `validators[1]` yields rc=1 `error: genesis validator 72CD6E84... duplicated`. |
| Evidence class | `REPO` |
| Gate effect | None. F2 still needs founder values; this only makes the preflight fail closed. |
| Merge | **Merged** as `a1e27b0` (PR #106), exact head `8f7dd5cfcf93`. Not merged to `main`. |

### 1.47 The allocation preflight is bound to the genesis allowlist

| Item | Value |
|---|---|
| Branch | `feat/f1-allocation-genesis-binding-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`a1e27b0`) |
| Head | see the PR; commit `feat(wallet): bind the allocation preflight to the genesis allowlist` |
| Defect | F1 decision 3 requires "independently verified allocation addresses ... and genesis allowlist binding". `allocation-preflight` derived and validated the four addresses but never compared them with the genesis that funds them, so a self-consistent preflight proved nothing about the genesis. |
| Change | `--genesis FILE` requires the derived set to match the genesis allocation allowlist by ID, address, total, kind and tranche count and to leave no genesis allocation un-derived; `genesis_binding` reports chain ID, network ID, profile and file SHA-256; `allocation_digest` gives two operators one value to compare (`ledger.AllocationSetDigest`). |
| Tests | `cmd/svc-wallet` +3 (binding matches, swapped address refused with both fingerprints, partial derivation refused), `internal/ledger` +2 (digest order-independent, address-sensitive). `go test ./...` passes. |
| Evidence | `docs/evidence/2026-12-14-allocation-genesis-binding/` (`README.md`, `SHA256SUMS`). |
| Boundaries | `REPO` only. No key, address, custodian, network ID, genesis time or hash is approved; no production genesis. |
| Gate effect | None. F1 stays BLOCKED; the human two-person comparison and every founder value remain open. |
| Merge | **Merged** as `3619075` (PR #107), exact head `64099462b972`. Not merged to `main`. |

### 1.48 The SBOM names the lock files it read and packaging refuses a dirty tree

| Item | Value |
|---|---|
| Branch | `feat/sbom-input-binding-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`3619075`) |
| Defect | The SBOM stamped `git rev-parse HEAD` but read the lock files from the working tree, so an edited `go.mod` produced an inventory attributed to a commit that does not contain it, while the digest still looked reproducible. |
| Change | `inputs` records the SHA-256 of `node/go.mod`, `node/go.sum` and `Cargo.lock`; `working_tree` is `clean`, `dirty` or `unavailable`; `--require-clean` fails with rc 4 unless clean. `scripts/package-laptop.sh` passes `--require-clean` and no longer hides stderr. |
| Tests | `scripts/test_sbom.py` 15 -> 20 cases. Verified on the tree: clean rc 0 (`sha256=48781efa3cda`), edited `go.mod` rc 4 `the dependency inputs do not match HEAD (working tree: dirty)`, plain run rc 0 with the warning. |
| Boundaries | Still inventory, not attestation; no bundle or signature binding; no gate moved. |
| Evidence | `docs/evidence/2026-12-14-sbom-input-binding/`. |
| Merge | **Merged** as `ae7d28d` (PR #108), exact head `bd33452a7c22`. Not merged to `main`. |

### 1.49 The strict tiers run on a pull request head via a label

| Item | Value |
|---|---|
| Branch | `ci/strict-tiers-label-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`ae7d28d`) |
| Defect | The slow matrix and full adversarial tiers were gated on `workflow_dispatch`, so every PR reported them `skipped` and entries 1.44-1.48 merged with the strict tiers unrun in CI. |
| Change | `.github/workflows/strict-tiers.yml` runs both tiers on `pull_request: types: [labeled]` when the label is `strict-tiers`, checked out at `head.sha`, and uploads both evidence artifacts. Same-repo PRs only. Opt-in; the sixteen expected check-runs and the dispatch-only combined verdict are unchanged. |
| Live run | Run `49368016491` on head `c10e47acf6b2`: matrix `{"passed": 3}` (S11, S12, S13), adversarial `{"failed": 0, "passed": 15, "launch_blockers": 3}`, summary success. Artifacts `16796343913`, `16797468883`. |
| Boundaries | `REPO` evidence for one head. Not a dispatch run, not the combined verdict, not any `REAL-WORLD` gate. `launch_blockers: 3` is the suite reporting the real-world blockers it cannot close. |
| Evidence | `docs/evidence/2026-12-14-strict-tiers-on-pr/`. |
| Merge | PR #109, head `fbc3db75`, squash-merged as `1bb31b90` into `readiness/f1-f2-ci-2026-12-13` after the label run `49377134363` passed on that head. Not for `main`. |

### 1.50 A genesis with a non-positive validator power is rejected

| Item | Value |
|---|---|
| Branch | `fix/genesis-nonpositive-power-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` |
| Defect | `genesis.Validate` accepted a validator entry whose `power` was zero or negative, so a genesis could name a validator that can never sign and the node would still start. |
| Change | `node/internal/genesis/genesis.go` rejects a non-positive power with the offending validator named; `genesis_test.go` covers zero and negative power. |
| Evidence class | `REPO` (unit tests). No gate changes state. |
| Merge | PR #111, squash-merged as `7f522f35` into `readiness/f1-f2-ci-2026-12-13`. Not for `main`. |

### 1.51 The cometbft install is retried and no test class hides behind `__main__`

| Item | Value |
|---|---|
| Branch | `fix/devnet-install-retry-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`7f522f35`) |
| Defect | Strict tiers run `49374200490` at head `fbc3db7` failed A01, A03 and A04 at the same line: `go install github.com/cometbft/cometbft/cmd/cometbft@v0.38.27` hit a transient `proxy.golang.org` stream error before any node started. Separately, `scripts/devnet/test_run_devnet_diagnostics.py` and `scripts/sim/test_matrix.py` defined classes after their `__main__` block, so `ReproducibilityDiagnosticsTests` and `EvidenceManifestTests` never ran while the suites still printed `OK`. |
| Change | `run_retry()` (4 attempts, backoff, fails closed with the attempt count) wraps the cometbft install only; both `__main__` blocks moved to the end of their files; the shadowed duplicate `BasePortSelectionTests` removed with its held-port case folded into the surviving test; `check-repo-safety.sh` section 9 fails on either pattern. |
| Local verification | devnet suite 23 tests OK (was 16 executed), sim matrix 27 OK (was 25), repo safety PASSED, evidence checksums PASSED. Mutation checks: single-shot install fails the transient test; a class after `__main__` or a duplicate class name trips section 9. |
| Evidence class | `REPO`. The strict-tier failure was environmental; this makes it attributable and retried, not proven absent. |
| Merge | PR #112, head `7a098bd6`, squash-merged as `836c3e10` into `readiness/f1-f2-ci-2026-12-13`. Not for `main`. |

### 1.52 A failed launch simulation now names its reason, and devnet port locks are released

| Item | Value |
|---|---|
| Branch | `fix/devnet-port-lock-leak-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`836c3e10`) |
| Defect A | Run `49377804799` failed `Local-first launch and founder-failover simulation` with only `exit code 1`: `simulate_launch.py` prints its report to stdout (redirected to the evidence file) and `launch-simulation.yml` uploaded that file only on success, so the failure reason was discarded. |
| Defect B | `choose_base_port` locked a candidate block, skipped it when the bind probe failed, and kept the lock until process exit. A long-lived caller could reserve every candidate and then report `no free devnet port block` while those blocks were idle. The pinned `--base-port` path leaked the same way. |
| Change | `emit(report)` mirrors a failure to stderr; the launcher `go build` uses `run_retry`; the report uploads with `if: always()`; `_PORT_LOCKS` maps base to fd with `_release_block(base)` called on a failed probe in both paths; new `scripts/devnet/test_port_blocks.py` and `scripts/launch/test_simulate_launch.py` wired into CI. |
| Local verification | Port tests 3 OK (2 fail with the release calls removed); emit tests 3 OK; full launch simulation end-to-end `ok: true`, 8 checks; devnet suite 23 OK; repo safety and evidence checksums PASSED. |
| Evidence class | `REPO`. Harness hygiene; no chain behaviour, parameter or gate changes. |
| Merge | PR #113, head `f31618ff`, squash-merged as `5678ab62` into `readiness/f1-f2-ci-2026-12-13`. Not for `main`. |

### 1.53 A mainnet start re-checks the commit-timeout floor instead of trusting init

| Item | Value |
|---|---|
| Branch | `fix/mainnet-start-commit-timeout-2026-12-15` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`a973381`) |
| Defect | `init --network mainnet` rejected a commit timeout below 1s, but `start` and `start --check-only` loaded `config.toml` without re-checking it, so editing the file after `init` reached the node path with a sub-second timeout and no error. |
| Change | `node/cmd/svc-node/start_cmd.go` re-loads the consensus commit timeout through the same mainnet floor used at init and fails closed when it is missing, unparseable or below 1s; regression tests cover both the plain and the `--check-only` path. |
| Local verification | Focused `go test ./cmd/svc-node/ -run Commit` and the full Go suite pass; `go vet` clean; repo safety PASSED. |
| Exact-head CI | PR #115 head `cb3a2555`; 22/22 check-runs success (strict tiers `skipped` by label design, verified separately in 1.54). |
| Evidence class | `REPO`. No policy, parameter, genesis or release change. |
| Merge | PR #115, head `cb3a2555441a5b7d8313ae1ecc67bfb5949a88e6`, squash-merged as `6049ab601a7fda74e0ee0aa67c7602afb466b5a9` into `readiness/f1-f2-ci-2026-12-13`. Not for `main`. |

### 1.54 Strict tiers and package hashes at `a973381`, and the Windows package is not reproducible

| Item | Value |
|---|---|
| Evidence | `docs/evidence/2026-12-14-strict-run-and-package-hashes/` |
| Strict run | `devnet.yml` `workflow_dispatch` run `49400308259` at `a973381`: 20/20 jobs success, including `Mainnet-like simulation matrix (slow tier, strict)`, `Adversarial security exercise (slow tier, strict)` and `Combined readiness verdict`. Verdict artifact `16814335146`: `mainnet_ready: false`, matrix 4 passed, adversarial 15 passed / 0 failed / 0 not_a_pass, `repo_failures: []`, blockers `ADV-003`, `ADV-004`, `ADV-005`. |
| Settled open item | `windows_package` is now populated in the verdict (`S14-package-lifecycle-windows` passed) and `--require-windows` is enforced in both verdict jobs. |
| Package hashes | Two runs at the same commit: `49398200312` and `49400308259`. Linux tarball identical (`41f4857497e66b0b8cea88f76628c94de1621d177b0946a95481b3e71baa168c`). Windows zip differs (`fa383331…090488` vs `47cf1566…410618a`). |
| Root cause | `bin/svc-validator.exe` differs in 24 bytes: the PE COFF `TimeDateStamp` (link clock) and the 16-byte `RSDS` PDB GUID. `MANIFEST.sha256` follows it. `Compress-Archive` also records real mtimes, so identical inputs could not produce an identical zip. |
| Local control | `scripts/package-devnet.sh` twice → `92d014b37da1688b675269acb8930fa9ec695a2f33ff30a662183572dfd6d819` both times. |
| Evidence class | `REPO`. A reproducibility defect, not a gate change; `E2` stays BLOCKED. |
| Follow-up | PR #116: `/Brepro`, fixed zip entry timestamps, direct `System.IO.Compression` archive writer, and fail-closed double-build comparison steps in the Windows and Linux package jobs. |

### 1.55 Launch inputs, gate recheck and a consolidated GO/NO-GO report

| Item | Value |
|---|---|
| Branch | `docs/launch-inputs-go-report-2026-12-14` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`6049ab6`) |
| Change | New `docs/LAUNCH-INPUTS-REQUIRED.md` maps every `REQUIRED_` manifest field to its gate, decision ID, accepted format and the exact command that proves acceptance, plus the operator/infrastructure inputs. `docs/MAINNET-GO-GATE-CHECKLIST.md` gains a dated recheck at `a973381` (no status changes; Windows reproducibility constrained). `docs/evidence/2026-12-14-go-no-go-report/` states the verdict and the 0-of-13 non-software fraction. |
| Local verification | `scripts/check-evidence.py` PASSED (691 verified, 4 external, 0 failed); `scripts/mainnet/check_blocker_register.py` PASSED (25/25 software, 13 non-software: 0 CLOSED, 6 PREPARED, 7 BLOCKED). Command flags in the new page were checked against `mainnet_cmd.go` and the wallet CLI. |
| Evidence class | `REPO`. Documentation only; no gate status changed. |
| Merge | PR #117. |

### 1.56 The Windows devnet package is byte-reproducible, confirmed on a real Windows runner

| Item | Value |
|---|---|
| Branch | `fix/windows-package-reproducibility-2026-12-15`, head `b3698426`, merged as `178a3ff1` (PR #116) |
| Change | `/Brepro` linker flag for the MSVC supervisor, fixed `SOURCE_DATE_EPOCH` stamped zip entries, direct `System.IO.Compression` archive writer, and two fail-closed comparison steps (`Verify the supervisor binary is reproducible`, `Verify the package is reproducible`). |
| Confirmation | `devnet.yml` run `49402849903`, job `Windows x64 build, tests and package`: both comparison steps `success`; package `babbe036a979841c0eec45028880aa900a849e25cfd6a237fef28b378d91353c` from two builds. |
| Observed detail | `BUILD-INFO.txt` records `cometbft_module=v0.38.27` beside `cometbft_binary_version=0.38.26`; the CometBFT v0.38.27 binary self-reports the older constant. The package records both. |
| Evidence class | `REPO`. Reproducibility is not a signed release and not independent verification; `E2` stays BLOCKED. |

### 1.57 The native Windows laptop build is reproducible, and the claim is now tested

| Item | Value |
|---|---|
| Branch | `fix/windows-laptop-build-reproducibility-2026-12-14`, head `3a269d24`, merged as `718cca14` (PR #118) |
| Defect | `docs/INSTALL-WINDOWS.md` called `scripts/build-windows.ps1` "the reproducible native build". It wrote `built_utc`, `runner_os`, `os_version` and `powershell` into `BUILD-INFO.txt` inside the package, linked without `/Brepro` and zipped with `Compress-Archive`. |
| Change | Fixed `SOURCE_DATE_EPOCH` stamped files and zip entries, `/Brepro`, a direct archive writer, host detail moved to `build-report.txt` outside the package, `-TargetDir` so the comparison build forces a relink, and a `pull_request` path filter for the packaging scripts. |
| Confirmation | `build-windows.yml` run `49404785750`: `supervisor 1 = supervisor 2 = 6184c3051730cd7345fcfa1ebc5c65c9a4761a7610dc2bd1f018d1928a709b52`, `package 1 = package 2 = 3d01b74e9200189d7273d36ffc4afba7dc668d4dc7f6cf5cf1e4383eb4e22014`. |
| First attempt was weak | The first version of the check reused cargo's cache, so it compared a cached binary with itself. The `-TargetDir target-again` commit fixed the check, not just the build. |
| Evidence class | `REPO`. No signed release, no release key, no independent verifier. |

### 1.58 The readiness verdict fails closed on empty artifacts and unknown statuses

| Item | Value |
|---|---|
| Branch | `fix/verdict-fail-closed-2026-12-14`, head `5ef8f1e3`, merged as `ae8179da` (PR #119) |
| Defect | `scripts/sim/readiness_verdict.py` computed `mainnet_ready` from a blocklist that only counted `failed`. An empty `results.json`, an empty attack list, or a status such as `error`/`crashed`/`timeout` produced `repo_failures: []`. |
| Change | Pass must be stated (`status == "passed"`); the four documented `skipped-*`/`partial-prereq` statuses stay non-blocking; everything else blocks. Empty matrix or empty attack list exits 2 with a reason. |
| Tests | `scripts/sim/test_readiness_verdict.py`: 16 -> 22 tests, `OK`. Added: empty matrix rejected, empty attack list rejected, unknown scenario status blocks, unknown attack status blocks, `skipped-tier` still non-blocking, CLI exits 2. |
| Compatibility | The same stored artifacts (`2026-12-14-simulation-matrix`, `2026-12-14-adversarial-security/slow-tier`) still yield `mainnet_ready: false`, 13 passed / 1 skipped-platform, 15 attacks passed, 3 blockers. |
| Evidence class | `REPO`. `mainnet_ready` stays `false`; no gate changed. |

### 1.59 Launch inputs, genesis checklist and the consolidated GO/NO-GO report

| Item | Value |
|---|---|
| Branch | `docs/launch-inputs-go-report-2026-12-14`, head `a897b7f1`, merged as `605fa483` (PR #117) |
| Change | `docs/LAUNCH-INPUTS-REQUIRED.md` maps every `REQUIRED_` manifest field to its gate, decision ID, accepted format and the command that proves acceptance, and lists the operator/infrastructure inputs. `docs/GENESIS-VERIFICATION-CHECKLIST.md` is new: the two-operator frozen-manifest procedure, digest comparison and what each step does not prove. `docs/MAINNET-GO-GATE-CHECKLIST.md` gains a dated recheck with no status changes. `docs/evidence/2026-12-14-go-no-go-report/` states the verdict and the 0-of-13 non-software fraction. |
| Exact-head CI | Head `a897b7f1`: 19 non-skipped checks `success` (run `49408390558` for the main suite; `49408390552` fuzz, `49408390560` launch simulation, `49408390522` alerts). Three platform-gated checks `skipped` as designed. Merged with `--match-head-commit`. |
| Local verification | `scripts/check-evidence.py` PASSED; `scripts/mainnet/check_blocker_register.py` PASSED (25/25 software, 13 non-software: 0 CLOSED, 6 PREPARED, 7 BLOCKED). Command flags in the new pages were checked against `mainnet_cmd.go` and the wallet CLI. |
| Review challenge | Diff is documentation only and keeps every gate BLOCKED; no numeric parameter, no policy statement and no claim of real-world evidence was added. |
| Evidence class | `REPO`. Documentation only; no gate status changed. |

### 1.60 A pinned genesis digest that cannot be read is critical in the ops monitor

| Item | Value |
|---|---|
| Branch | `fix/monitor-pinned-genesis-fail-closed-2026-12-14`, head `ba5d7f68`, merged as `fad1d352` (PR #121) |
| Defect | `scripts/ops/svc-monitor.py` compared the pinned digest only when the node returned one (`expected_genesis and got_genesis and ...`), and an unreadable `/genesis` raised only a `warning`. With `--genesis-file` pinned, the identity check the operator asked for could stop running and nobody would page. |
| Change | Pinned plus unreadable is now `critical` with the reason in the message; the `warning` stays for the unpinned case, where nothing was promised. |
| Tests | `scripts/ops/test_svc_monitor.py`: 19 -> 20 tests, `OK`, against a real local JSON-RPC server. Added `test_pinned_genesis_that_cannot_be_read_is_critical`; `test_genesis_unavailable_is_a_warning` still pins the unpinned behaviour. |
| Exact-head CI | Head `ba5d7f68`: 19 non-skipped checks `success` (run `49409187266`; `49409187286` fuzz, `49409187304` launch simulation, `49409187234` alerts). Merged with `--match-head-commit`. |
| Evidence class | `REPO`. Monitoring behaviour only; no gate changed. |

### 1.61 The tx signing path confirms the recipient before it signs

| Item | Value |
|---|---|
| Branch | `feat/tx-recipient-confirmation-2026-12-14`, head `fc165c6f`, merged as `5599647c` (PR #120) |
| Defect | `F1-D3-2026-12-13` keeps the `svc` + 40 hex format and requires off-chain safeguards. `svc-wallet` implemented them; `svc-node tx transfer/claim` signed whatever `--to` held, printed no destination, and let the node reject a typo after signing. An address has no checksum and no network prefix, so a typo and a devnet address are both valid mainnet addresses. |
| Change | `confirmRecipient` validates `--to` against `wallet.ValidateAddress`, prints the full address, its display-only fingerprint and the chain ID to stderr before signing, and compares `--expect-to` (full 43 characters) when supplied, failing closed with both fingerprints. Node-side `CodeInvalidFormat` is unchanged, so this is defence in depth. |
| Tests | `node/cmd/svc-node/tx_cmd_test.go` 8 -> 12 tests; `internal/ledger` gains `TestTransferRejectsMalformedRecipient` so the node's own recipient check stays covered on a correctly signed transfer. `checks.txt` section 2 removes the call and shows three tests failing. Full `go test ./...` and `go vet ./...` clean. |
| Harness | `scripts/devnet/run_devnet.py` `C6_invalid_transaction_rejection` expected node code 1 for `--to svcdeadbeef`; the client now refuses first. The case asserts the refusal names the reason and the treasury balance is unchanged, and the node-side proof moved to the Go test. The first run on an earlier head (`49408920897`) failed exactly there; that failure is what found the gap. |
| Exact-head CI | Head `fc165c6f`: 19 non-skipped checks `success` (run `49411611011`; `49411610893` fuzz, `49411610928` launch simulation, `49411610886` alerts). Merged with `--match-head-commit`. |
| Evidence class | `REPO`. No address-format decision, no tokenomics, no network, no funds. F1's founder-only items remain open. |

### 1.62 A staking transaction names the validator before it signs

| Item | Value |
|---|---|
| Branch | `feat/staking-validator-confirmation-2026-12-14`, head `8bd0929b`, merged as `4a077a3c` (PR #123) |
| Defect | `tx stake-create` signed whatever `--validator-pubkey` held and printed nothing; `tx delegate`, `tx undelegate` and `tx unjail` signed any `--validator` value and let the node reject a typo after the key was used. A consensus address is 40 hex characters with no checksum. |
| Change | The signing path derives and prints the consensus address before signing, refuses a malformed value before the key is loaded, and adds `--expect-validator`, which compares the derived address (`stake-create`) or `--validator` and fails closed with both values. Node-side validation is unchanged, so this is defence in depth. |
| Tests | `node/cmd/svc-node/tx_cmd_test.go` covers the refusal and the match for all four commands; `docs/evidence/2026-12-14-staking-validator-confirmation/` records the transcript. |
| Exact-head CI | Head `8bd0929b`: 19 non-skipped checks `success` (run `49450864522`). Merged with the expected head SHA. |
| Evidence class | `REPO`. No policy, tokenomics or network change. |

### 1.63 A readiness verdict names the commit it was built from

| Item | Value |
|---|---|
| Branch | `fix/verdict-provenance-2026-12-15`, head `8f33d876` (rebased onto `0d5df5a4`), merged as `9b74b9b6` (PR #124) |
| Defect | The combined verdict merged a matrix artifact and a Windows artifact by path only. A verdict built from an artifact of another commit, or from one matrix and a Windows run on a different head, looked identical to a valid one. |
| Change | `scripts/sim/matrix.py` writes `git_sha`, `platform` and `date_utc` into `results.json`; `scripts/sim/readiness_verdict.py` records `provenance`, prints the commit, and adds `--expect-commit`, which exits 2 when an artifact records another commit or no commit; both verdict jobs in `.github/workflows/devnet.yml` pass `--expect-commit "${{ github.sha }}"`. |
| Tests | `scripts/sim/test_matrix.py` and `scripts/sim/test_readiness_verdict.py` gain the provenance cases, including the mixed-head refusal; `docs/evidence/2026-12-15-verdict-provenance/` holds the transcript. |
| Exact-head CI | Head `8f33d876`: 19 non-skipped checks `success` (run `49454453908`). The rebase onto `0d5df5a4` was needed because #125 and #127 changed the same evidence manifest; the manifest digests were recomputed and `check-evidence.py` passed before the push. Merged with the expected head SHA. |
| Evidence class | `REPO`. A verdict is still `REPO` evidence; it does not close a gate. |

### 1.64 The shipped templates must stay refused, and `config/` must carry no address

| Item | Value |
|---|---|
| Branch | `fix/shipped-template-regression-2026-12-15`, head `32dc9096`, merged as `660bb0b4` (PR #125) |
| Defect | Nothing loaded `config/mainnet.toml`, `config/testnet.toml` and `config/devnet.toml` through `ProfileConfig::load` plus `validate`, so a template that lost its `REQUIRED_` placeholders would only be noticed by an operator on a real host. The safety check passed when a real address was added beside the placeholders. |
| Change | `src/config.rs` loads each embedded template and asserts it is refused, and asserts the messages still name `REQUIRED`; section 10 of `scripts/check-repo-safety.sh` fails when `config/*.toml` or `config/*.json` contains a production-shaped `svc` + 40 hex address. The scan covers `config/` only, so test fixtures and evidence keep their synthetic addresses. |
| Tests | `cargo test --bin svc-validator`: 36 -> 38 tests. `docs/evidence/2026-12-15-shipped-template-guard/` records a filled document fed to the same assertion (fails) and an address appended to `config/mainnet.toml` (safety check fails, file restored). |
| Exact-head CI | Head `32dc9096`: 19 non-skipped checks `success` (run `49452159315`). Merged with the expected head SHA. |
| Evidence class | `REPO`. The guard rejects a shape, not an approved value; the founder still supplies the addresses. |

### 1.65 The participation allocation has no release path, and a test now says so

| Item | Value |
|---|---|
| Branch | `test/d12-participation-zero-release-2026-12-15`, head `b08f8b92`, merged as `0d5df5a4` (PR #126) |
| Finding | `D12` approves a protocol-enforced participation release schedule as policy but approves no numeric values, so zero release is the default. Reading `node/internal/ledger` (`tx.go`, `staking.go`, `governance.go`, `state.go`) found no release path at all: `ParticipationTotal` is `KindLocked` and `Claimable` is only computed for `KindVesting`, so a participation allocation can never be claimed, at any block time. |
| Change | `node/internal/ledger/participation_release_test.go` pins it: the participation kind is locked, `Claimable` is zero at every sampled block time, and every release-type transaction from the participation address is rejected. A negative probe that flips the allocation to `KindVesting` makes the test fail, so the pin is not vacuous. |
| Tests | `go test ./...` clean; `docs/evidence/2026-12-15-d12-participation-zero-release/` records the grep proofs and the probe. |
| Exact-head CI | Head `b08f8b92`: 19 non-skipped checks `success` (run `49452814229`). Merged with the expected head SHA. |
| Evidence class | `REPO`. This is a safety pin on the current behaviour, not the D12 schedule; the numeric schedule stays a founder decision. |

### 1.66 The Windows runtime proof now carries its transcript

| Item | Value |
|---|---|
| Branch | `test/windows-smoke-transcript-2026-12-15`, head `384fd3da` (rebased onto `9b74b9b6`), merged as `5b3470c5` (PR #127) |
| Defect | `scripts/laptop/test-windows-smoke.ps1` proves a Windows node starts, survives a hard kill, recovers to a higher height, encrypts its key into a vault and blocks a vault-only start, but the transcript went to `%RUNNER_TEMP%\svc-win-smoke\windows-smoke.json`. The matrix scenario that runs it left the file outside its evidence directory, so the scenario manifest covered only the stdout log, and nothing asserted the file existed. |
| Change | The smoke copies the summary into `$SVC_STEP_EVIDENCE\win-smoke\` when the matrix sets that variable (only the summary: the work directory holds built binaries and a throwaway chain and stays in temp). `scripts/sim/matrix.py` gains `Step.expect_files`: a declared pattern that matches no file adds a failed assertion, and matches are recorded in `results.json` as `artefacts` with `path`, `sha256` and `bytes`. S14 requires `WINDOWS SMOKE PASSED` and declares the transcript. |
| Tests | `python3 scripts/sim/test_matrix.py` 28 -> 32 tests, including a missing declared file, a recorded digest, and the S14 path resolving under the evidence directory; fast tier 10 of 10 with `--strict`; `check-evidence.py` and `check-repo-safety.sh` pass. |
| Runtime proof | The real Windows job on this head (`49455522250`, job `152239491757`) ran S14 and passed, and the uploaded `svc-simulation-matrix-windows` artifact contains `S14-package-lifecycle-windows/win-smoke/windows-smoke.json` (sha256 `cc48fdd51f89f88082a84d05d6924358496aeb047b654648d651dc56cad70481`) listed in the bundle's `SHA256SUMS`, with `status: ok`, height 3, recovery to 4, `platform: Microsoft Windows NT 10.0.26100.0`. |
| Exact-head CI | Head `384fd3da`: 19 non-skipped checks `success`, 3 skipped (slow tiers, combined verdict). Merged with the expected head SHA. |
| Evidence class | `REPO`. One disposable Windows runner is not operator evidence and not a gate closure; S14 keeps saying so. |

### 1.67 A verdict names the tiers that ran

| Item | Value |
|---|---|
| Branch | `fix/verdict-tier-coverage-2026-12-15`, head `be9c293a`, merged as `ad9876ce` (PR #129) |
| Defect | `READINESS-VERDICT.md` listed scenario counts, the Windows scenario, the attacks and the launch blockers, but not which tiers produced them. The strict tier runs only on `workflow_dispatch`, so the verdict every pull request produced was built from `fast` and `windows` while its headline counts looked the same as a run that included S11 multinode consensus, S12 launch and founder failover and S13 Linux package lifecycle. |
| Change | `readiness_verdict.py` gains `tier_coverage()`, which reads the `tier` field `matrix.py` writes and records `coverage.tiers_ran`, `coverage.tiers_missing` and `coverage.unnamed_artifacts`; the Markdown gains a "Tier coverage" section; `--require-tier <tier>` exits 2 when a requested tier did not run, and the combined dispatch job passes `--require-tier slow --require-tier windows`. An artifact that records no tier claims nothing instead of being assumed `fast`. |
| Tests | `test_readiness_verdict.py` 26 -> 31 tests. `docs/evidence/2026-12-15-verdict-tier-coverage/` records the fast-tier CLI transcript and the `--require-tier slow` refusal. |
| Exact-head CI | Head `be9c293a`: 19 non-skipped checks `success` (devnet run `49457637773`; simulation `49457637763`, ops `49457637761`, launch `49457637928`). Merged with the expected head SHA. |
| Evidence class | `REPO`. Whether the strict tier must run before every merge stays an open operational decision with its cost stated: 90 minutes on a shared runner. |

### 1.68 The adversarial artifact names the commit it ran at

| Item | Value |
|---|---|
| Branch | `fix/adversarial-provenance-2026-12-15`, head `8abf268b`, merged as `2772c078` (PR #130) |
| Defect | Entry 1.63 made a verdict refuse a matrix from another head and covered the Linux and Windows matrices, but `findings.json` carried `git_sha` only inside `environment.txt`, and `readiness_verdict.py` read `--adversarial` without inspecting its head. A verdict could print `Commit: <matrix sha>` while its attack list and launch blockers came from a different commit. |
| Change | `adversarial.py` builds `findings.json` in `build_report()`, which records `git_sha`, `tier`, `platform` and `date_utc`; the verdict applies `--expect-commit` to the adversarial artifact too, refuses a mixed head even with no expectation, and records `provenance.adversarial_git_sha`. |
| Tests | `test_adversarial.py` 22 -> 24 tests, `test_readiness_verdict.py` 31 -> 34 tests. `docs/evidence/2026-12-15-adversarial-provenance/` holds a fast run at `3516524f`, the accepted verdict (`tiers_ran: ["fast"]`, `tiers_missing: ["slow","windows"]`) and the same file with a foreign `git_sha` exiting 2. |
| Exact-head CI | Head `8abf268b`: 19 non-skipped checks `success` (devnet run `49459331041`; simulation `49459331016`, ops `49459331042`, launch `49459331023`). Merged with the expected head SHA. |
| Evidence class | `REPO`. Binds an artifact to a commit; it does not make the attack list complete and does not close a gate. |

### 1.69 The documented required checks must be able to report

| Item | Value |
|---|---|
| Branch | `fix/required-contexts-check-2026-12-15`, head `95e1a3f2`, merged as `01eeac49` (PR #131) |
| Defect | R1 asks the founder to enable a ruleset with 16 contexts listed in `docs/GITHUB-BRANCH-PROTECTION.md`, and nothing checked that those contexts exist. A renamed job, a job newly gated on `workflow_dispatch`, or a hand-typed context would leave the ruleset requiring a check that never reports, which blocks every merge. The document warned about this for `build-windows-validator`; the warning was the only defence. |
| Change | `scripts/ci/check-required-contexts.py` reads the document, the ruleset payload and the four named workflows, and fails when a context matches no job, when the matching job does not run on `pull_request`, or when the payload and the list disagree. It runs in the `Unit tests (Go and Rust)` job, whose name is unchanged. |
| Tests | `scripts/ci/test_check_required_contexts.py`, 8 tests, including the real document against the real workflows. `docs/evidence/2026-12-15-required-context-check/` records the pass, an extra context exiting 1, and a renamed job exiting 1. |
| Exact-head CI | Head `95e1a3f2`: 19 non-skipped checks `success` (devnet run `49458967990`; simulation `49458967998`, ops `49458967993`, launch `49458967997`). Merged with the expected head SHA. |
| Evidence class | `REPO`. The 16 contexts are consistent today; the ruleset stays disabled and R1 stays `BLOCKED` until the founder authorizes it. |

### 1.70 The repository safety gate tests itself

| Item | Value |
|---|---|
| Branch | `test/repo-safety-self-test-2026-12-15`, head `13092931`, merged as `c98f56f2` (PR #132) |
| Defect | Every section of `scripts/check-repo-safety.sh` is a `grep` pattern, a `judge` call or an inline Python program, and nothing tested that they still fire. A pattern with a typo or an inverted `judge` would leave the first CI job green forever. `scripts/test_check_evidence.py` already tests the evidence gate this way; the safety gate had no equivalent. |
| Change | `scripts/test_check_repo_safety.py` clones the tree into a temporary directory, copies the tracked files from the tree under test (uncommitted edits included), and introduces one violation per rule, requiring the gate to exit 1 and name that rule. The unit job runs it. |
| Tests | 8 tests, all `OK`. Replacing `judge()` with `ok "$1"` in a copy of the tree fails four of them; the three rules that call `fail` directly still fired. The suite's first version was itself flagged by the gate for carrying a literal private-key header, which is recorded in `docs/evidence/2026-12-15-repo-safety-self-test/` as a defect it found. |
| Exact-head CI | Head `13092931`: 19 non-skipped checks `success` (devnet run `49460110728`; simulation `49460112356`, ops `49460110726`, launch `49460110794`). Merged with the expected head SHA. |
| Evidence class | `REPO`. Proves the rules fire on the constructed violations; it is not an external audit and does not prove the patterns catch every secret. |

### 1.71 Every query answer names the chain it came from

| Item | Value |
|---|---|
| Branch | `feat/query-chain-identity-2026-12-15`, head `bf9ae9e390906968ce4737222eddba248d1d2fa6`, merged as `73a904559317cf3a4bab7ad366549b2f1fcac133` (PR #134) |
| Defect | `svc-node query balance --address <addr> --rpc tcp://<host>:27657` returned an amount with nothing saying which chain produced it. The wallet prints a network banner beside every address and `svc-node tx` confirms the recipient before signing; the query path had no equivalent. An operator who points `--rpc` at the wrong host reads a treasury balance, an allocation or a validator set that looks exactly like the right one, and the address format carries no checksum or network prefix (the F1-D3 residual risk), so the identity has to come from elsewhere. |
| Change | `App.Query` already funnelled every answer through one `respond` closure. The closure now merges `chain_id` and `network_id` into the payload through `withChainIdentity`, which refuses a payload that carries a different identity rather than overwriting it, and merges typed maps by reflection so `SupplyView` values are copied unchanged instead of round-tripped through `float64`. Every current path and any path added later is stamped. Additive for JSON consumers: `run_devnet.py`, `run-vm-testnet.py`, `svc-monitor.py` and the Windows collector read named keys. |
| Tests | `TestEveryQueryAnswerNamesTheChain` (seven paths), `TestQueryIdentityDisagreementIsRefused` (agreeing payload, three disagreeing payloads, typed map). `go test ./...` 18 packages ok; `scripts.devnet` and `scripts.ops` Python tests 43 ok. Live transcript from the four-node local bootstrap in `docs/evidence/2026-12-15-query-chain-identity/`. |
| Exact-head CI | Head `bf9ae9e3`: 19 non-skipped checks `success` (devnet run `49462272742`, simulation `49462272760`, launch `49462272686`, ops `49462272740`). Merged with the expected head SHA. |
| Evidence class | `REPO`. Proves a query answer names the chain its node state describes. A forged state file that passes the committed invariants would report the forged identity, and the F1-D3 residual risk stays with the founder. |

### 1.72 A forged state cannot give participation a vesting schedule

| Item | Value |
|---|---|
| Branch | `test/d12-participation-tamper-2026-12-15`, head `7bbcbb93b21b3260ea9d04679a04b2a5915d4551`, merged as `d8cb4e43aac10e3611d9f3dd7258ae6fefe44eda` (PR #135) |
| Defect | D12 approves a protocol-enforced participation release schedule as policy with no numeric values, so zero release is the default and the allocation is `KindLocked` with no tranches, interval or start time. Entry 1.65 pinned that no transaction can move it. `decodeState` still accepts a state file a host operator can edit, and `validateApprovedAllocations` is the only thing that stops such a file from redefining the approved economics. Its tamper table covered the founder, founders and treasury allocations but not participation, so nothing proved a forged state cannot give participation a vesting schedule — the "release path without an approved schedule" defect D12 names. |
| Change | `TestLoadStateRejectsParticipationReclassification` in `node/internal/ledger/state_design_test.go` adds three tampered states: participation reclassified as vesting with the founder schedule, participation given tranches while locked, and participation's total swapped with the treasury's (which keeps the sum at the cap, so supply conservation alone would not catch it). Each case asserts the refusal names `participation`, so an unrelated check cannot stand in. Test-only change; no policy, parameter or release path changed. |
| Tests | The three cases pass with the exact refusal asserted; `go test ./internal/ledger/ -count=1` passes; the same test name does not exist at `73a9045`, so the coverage is new. |
| Defect found by the first CI run | `validateApprovedAllocations` ranged over the `s.Allocations` map, so with two bad allocations the refusal named whichever the runtime visited first. The third case failed on CI for that reason. The loop now iterates sorted ids and the test loads the tampered state 20 times requiring the same message; with the sorted iteration stashed the test fails. Same states accepted and refused, stable reported reason. |
| Strict tiers at the same head | Run locally at `73a9045` because both strict jobs are `workflow_dispatch` only: `matrix.py --tier slow --strict` 3/3 passed (S11, S12, S13) and `adversarial.py --tier all --strict --jobs 1` 15 passed / 0 failed / 3 launch blockers (`ADV-003` low, `ADV-004` medium, `ADV-005` high, all `REAL-WORLD`), `mainnet_ready: false`. Transcripts in `docs/evidence/2026-12-15-d12-and-strict-tiers/`. |
| Evidence class | `REPO`. Proves a tampered state file is refused at load. It does not approve a schedule and does not close D12: the numeric schedule, activation height, pause authority and the release path itself still need an explicit founder decision. |

### 1.73 The PR-time verdict requires the tier it reads

| Item | Value |
|---|---|
| Branch | `ci/verdict-tier-requirement-2026-12-15` (this increment) |
| Defect | Entry 1.67 added `--require-tier` to `readiness_verdict.py` and the dispatch-only slow verdict uses it, but the PR-time verdict passed only `--require-windows`. It therefore accepted a matrix artifact that records no tier or another tier and exited 0, printing the missing tier only as prose. Removing the flag from either job would have been invisible. |
| Change | The PR-time verdict step passes `--require-tier fast`. `scripts/ci/check-verdict-tiers.py` reads the workflows and fails when a verdict step passes no `--require-tier`, when it does not require the tier named by its `--matrix` artifact path, or when it reads a `--windows-matrix` that neither `--require-windows` nor `--require-tier windows` covers. It skips `test_readiness_verdict.py`, which is a unit test, not a verdict. The unit job runs the checker and its tests. |
| Tests | `scripts/ci/test_check_verdict_tiers.py`: 9 tests, `OK`, including one that checks the repository workflow itself. Before the workflow change the checker reports two problems for the PR-time job and exits 1; after it, it passes. `docs/evidence/2026-12-15-verdict-tier-requirement/` holds both transcripts. |
| Evidence class | `REPO`. Proves the PR-time verdict now refuses an artifact that does not record the `fast` tier. It does not make the strict tiers run on a pull request; both strict jobs remain `workflow_dispatch` only. |

### 1.74 The strict tiers and the verdict, in CI, at the merged head

| Item | Value |
|---|---|
| Run | `49477796912`, `workflow_dispatch`, head `10df3346803d081c873ea1881fe5529336c987f2` on `readiness/f1-f2-ci-2026-12-13`, after #135 (`d8cb4e43aac10e3611d9f3dd7258ae6fefe44eda`) and #136 (`10df3346803d081c873ea1881fe5529336c987f2`) |
| Result | 19/19 jobs success, including `Mainnet-like simulation matrix (slow tier, strict)`, `Adversarial security exercise (slow tier, strict)` and `Combined readiness verdict (matrix + adversarial)`. Verdict: `repo_failures: 0`, `launch_blockers: 3`, `tiers_ran: ["slow", "windows"]`, `matrix.passed: 4`, `adversarial: 15 passed / 0 failed / 0 not_a_pass`, `mainnet_ready: false`. |
| Why a dispatch | Both strict jobs and the combined verdict are `if: github.event_name == 'workflow_dispatch'`, so no pull request produces this evidence. The head is the merged branch head, so the tree under test contains #135 and #136. |
| Evidence class | `REPO` (CI-class). Transcript in `docs/evidence/2026-12-15-strict-ci-at-10df334/`. The three launch blockers stay `REAL-WORLD`; no repository change closes them. |
| Strict tiers on a pull request | They already exist: entry 1.49 added `.github/workflows/strict-tiers.yml`, which runs both tiers on `pull_request: types: [labeled]` with the `strict-tiers` label, checked out at `head.sha`, same-repo PRs only. This dispatch is therefore not the only route to CI strict evidence; it is the route that also produces the combined verdict, because that verdict needs the Windows tier from the same run. Requiring the strict contexts in the `main` ruleset is still an administrator decision. |

### 1.75 The mempool containment limits are enforced at mainnet start

| Item | Value |
|---|---|
| Branch | `fix/mainnet-mempool-limits-2026-12-15`, base `7264457780c79bf1474278b1ee3fd077df3648c2` |
| Gap | ADV-003 records that request containment rests on the CometBFT mempool limits and the genesis block cap, because the application does no per-peer accounting. The block cap is genesis-bound and validated (`internal/mainnet/consensus.go`). The mempool limits were written by `home.Init` and never read again, so a hand edit, a restored backup or a copied template could run a mainnet node at the CometBFT defaults (`size = 5000`, `max_txs_bytes = 1 GiB`) and nothing failed closed. |
| Change | `home.CheckMainnetMempoolLimits` requires `mempool.size`, `mempool.max_txs_bytes` and `mempool.max_tx_bytes`, bounded by the values `init` writes (`1000`, `8 MiB`) and by `ledger.MaxTxBytes` (64 KiB), with `max_tx_bytes <= max_txs_bytes`. `svc-node start` calls it for the mainnet profile beside `CheckMainnetConsensusConfig`. Lowering a limit stays allowed; no consensus, economic, governance or identity value changed. |
| Tests | `internal/home`: init values accepted, lowered values accepted, each raised key refused, missing or commented-out keys refused, other sections ignored, inline comments, digit separators, CRLF and padded headers accepted, duplicate keys and tables refused, quoted, hex and fractional values refused. `cmd/svc-node`: `TestStartRefusesARaisedMainnetMempoolLimit` raises the limit in a real mainnet home, requires `start --check-only` to refuse it, restores the file and requires the same command to pass; `TestDoctorReportsTheMainnetMempoolVerdict` and `TestDoctorWarnsOnADevnetMempoolWithoutFailingIt` pin the doctor verdict. |
| Evidence | `docs/evidence/2026-12-15-mempool-containment/`. The ADV-003 `detail` in `scripts/sim/adversarial.py` now names the check, `docs/ADVERSARIAL-SECURITY.md` section 8 states each launch blocker's precondition, component and remediation, and `docs/ABUSE-RESISTANCE.md` says the mempool rows are enforced and that doctor reports the same verdict. |
| Gate effect | None. ADV-003 stays `untested`: the load test and the operator decision are `REAL-WORLD`. The change removes the repository-side gap where the containment could be weakened silently. |
| Merge | PR #139, head `57d89ed3e25a9940e12c72092a7c57173140ca7c`, squash merge `d7244378eb2d904cc2db31d3c29d5df7ee2fbb1a` into `readiness/f1-f2-ci-2026-12-13`. The first head, `98f79eb5f07b044e90840098610e5d6b9285abf4`, had passed dispatch `49493990428` (19/19) but was cut from `10df334` and conflicted with the campaign branch, so it was rebased onto `7264457` and the exact-head runs below were made at the rebased head. |
| CI at `57d89ed` | `pull_request` runs `49496052102` (devnet, 16 executed jobs success and the 3 dispatch-only strict jobs skipped by design), `49496052111` (simulation), `49496052101` (launch-simulation), `49496052105` (ops-alerts), all success. `workflow_dispatch` run `49498827263`: 19/19 jobs success, including the strict slow-tier matrix, the strict adversarial exercise and the combined verdict. |

## 2. Gate status and next action

Status values are copied from the authoritative register; this campaign did not
close any gate.

| Gate | Class | Status | Evidence class of the remaining work | External / authority prerequisite | Next safe action |
|---|---|---|---|---|---|
| F1 | Founder decision | BLOCKED | `FOUNDER-AUTH` + `REAL-WORLD` | Technical/security validation of the 2-of-3 treasury arrangement; four production public keys/addresses; named custodians; network ID; genesis time/hash; full D7/D8 decision | Address-safeguard tooling merged as `d38e9b5` (PR #66), the format decision F1-D3 is recorded, and `allocation-preflight --genesis` binds the derivation to the genesis allowlist with a cross-check digest (PR #107). The two-person comparison, the actual allocation keys/addresses and the remaining values still need the founder. |
| F2 | Founder decision | BLOCKED | `FOUNDER-AUTH` | Numeric D2-D5 values; initial validator count/self-bond budget; validator identities/operator separation; A2 implementation authorization | Await F2 Decision 2 and A2 preconditions. Do not implement A2 without authorization. |
| F3 | Founder decision | BLOCKED | `FOUNDER-AUTH` | Governance decision ID/authority/model; treasury/participation spending policy; D12 numeric schedule; pause authority/custodians | Keep governance disabled and the approval registry empty. Prepare only documentation and regression tests. |
| F5 | Founder decision | BLOCKED | `FOUNDER-AUTH` | Trust set, signer identities, threshold, activation statement/time, signatures | Ceremony tooling merged as `c8789e9` (PR #67): exact statement bytes and an auditable signer report. Await founder keys, trust set and signing ceremony. |
| F6 | Founder decision | BLOCKED | `FOUNDER-AUTH` + `REAL-WORLD` | Explicit Mainnet GO; frozen manifest digest; production genesis; signed release; deployment authorization | Pinning tooling merged: `verify-genesis --expect-sha256` (`c8789e9`, PR #67) and `--expect-digest` (`c8c004d`, PR #69). Await GO and release authorization. Do not build production genesis or keys. |
| E2 | External third-party assurance | BLOCKED | `FOUNDER-AUTH` + `REAL-WORLD` | Release trust keys/threshold; signing ceremony; independent verifier; separate security review | Prepare reproducible-build evidence only. Implementer tests are not independent verification. The SBOM gap is closed on the repository side: deterministic `sbom.json` (`3f6fefb`, PR #105), binding of the laptop bundle's binaries to it (entry 1.77, `f4397a6f`), and one stated version per bundle (entry 1.78). The validator bundle is not bound yet, and the signed release and independent verifier remain open. |
| O1 | Operations | BLOCKED | `FOUNDER-AUTH` + `REAL-WORLD` | Approved testnet identity; authorized infrastructure; independent operators; public drills; founder authorization | Prepare configuration and runbooks only. Bundle verification now binds the genesis identity to the bundle identity (entry 1.10), so a testnet or local artifact cannot be verified as another network. Do not start a public testnet or expose endpoints. |

### 1.76 Windows transcript binds to the commit it came from

| Field | Value |
|---|---|
| Gate | O1, E2 |
| Class | `REPO` |
| Status | merged in the campaign branch; the binding is exercised by the Windows runner on the first run after merge |
| Change | `matrix.Step.commit_file` names a JSON artefact that must carry the commit the run was produced from. The Windows smoke step declares `windows-smoke.json`, which `test-windows-smoke.ps1` already stamps with `$env:GITHUB_SHA`. A transcript from another head now fails the step instead of being attached to this verdict. A local run records `local`; that is accepted outside CI and refused inside it, where the runner always exports a sha. |
| Tests | `scripts/sim/test_matrix.py`: a transcript from this head passes, from another head fails, `local` is refused inside CI and accepted outside it, a transcript with no commit fails, and the Windows smoke step must declare the binding. |
| Evidence | `docs/evidence/2026-12-15-windows-transcript-binding/`. |
| Merge | PR #140, head `81bab32982db18eb39dbfc3c8790ecfffa7c1af8`, squash merge `6aa45e423b343f996342fb38e736030038d1f458` into `readiness/f1-f2-ci-2026-12-13`. |
| CI at `81bab32` | `pull_request` run `49502036433` (devnet): 16 executed jobs success, 3 dispatch-only strict jobs skipped; the `Windows x64 build, tests and package` job passed, and its `Run the Windows-tier simulation scenario` step passed with the binding active, which is the assertion being exercised. `49502036627` (simulation), `49502036445` (launch-simulation), `49502036493` (ops-alerts) success. `workflow_dispatch` run `49504659565`: 19/19 jobs success. |

### 1.77 The release bundle binds its binaries to its SBOM

| Field | Value |
|---|---|
| Gate | E2 |
| Class | `REPO` |
| Status | merged in the campaign branch; E2 stays BLOCKED because the signing ceremony, the signer threshold and the independent verifier are `FOUNDER-AUTH` and `REAL-WORLD` |
| Gap | `sbom.py` described the dependency set but not the binaries it shipped beside; `BUILD-INFO.txt` recorded `sbom_sha256` and each binary digest and nothing compared them; the three verifiers checked `MANIFEST.sha256`, which the packer regenerates, so a swapped binary with a fresh manifest installed cleanly. There is no `sbm_sha256` spelling in the repository; the key is `sbom_sha256` in all four producers. |
| Change | `sbom.py --artifacts DIR` records a sorted `artifacts` map and refuses a symlink, a subdirectory or an empty directory. `package-laptop.sh` passes the staged `bin/`. `verify-package.sh`, `install.sh` and `install.ps1` require `BUILD-INFO.txt` to name the shipped SBOM, the SBOM to hash to that value, every `bin/` file to be named in `artifacts` and match, and `BUILD-INFO.txt`'s per-binary rows to agree with both. `verify-package.sh --expect-sbom-sha256` pins a digest obtained out of band. A laptop package must declare an SBOM; another product prints `sbom=not-declared` instead of implying a check it did not run. |
| Tests | `scripts/test_sbom.py` (29 tests): artefact digests, byte stability, change detection, missing, empty, symlinked and nested directories. `scripts/test-verify-package.sh`: swapped binary, rewritten SBOM, missing SBOM, laptop bundle without an SBOM, SBOM that omits a binary, `not-declared` devnet shape, pin match and pin mismatch, repeated key, `package` plus `product`, malformed line, relabelled product under both a laptop and a neutral archive name, artifact path outside `bin/`, unknown schema, extra binary, symlink member, devnet-format `BUILD-INFO.txt`. `scripts/laptop/test-install.sh` and `test-install.ps1`: the same refusals before any file is copied, plus the installed `sbom.json`. |
| Review | Adversarial review of the built archive found three defects, all fixed on the branch: a relabelled product (and a renamed archive) opted out of the SBOM requirement; a `key=value` row with a colon in the value was split at the colon, which the real devnet `build_epoch_utc=2026-12-15T00:00:00Z` row triggers; a tar member could be a symlink and still hash consistently. Repeated keys, `package` plus `product`, malformed lines, non-hex `sbom_sha256`, unknown `schema`, paths outside `bin/` and extra binaries are now refused. |
| Reproduction | Two builds of one tree produced the same archive, so the artefact digests did not cost reproducibility: `9b24c58a4f786a95bba93b2a6340cdee3f6b3a8241f4d77cab1b249135b638b9` after the review fixes. `verify-package.sh` reports `manifest=ok sbom=ok` on it and the unmodified bundle installs. Swapping `bin/svc-wallet` and regenerating `MANIFEST.sha256` gives `artifact digest mismatch: bin/svc-wallet` from both the verifier and the installer, and the installer exits 1 without creating a prefix. Relabelling the product and renaming the archive gives `laptop package does not declare sbom_sha256`; a second `sbom_sha256` gives `repeats the key sbom_sha256`; `product:` beside `package:` gives `declares both package and product`; an added `bin/svc-helper` gives `SBOM names binaries a laptop bundle does not ship: svc-helper`; a symlinked binary gives `package contains a non-regular entry: bin/svc-wallet`. |
| Evidence | `docs/evidence/2026-12-15-sbom-bundle-binding/`. |
| Gate effect | None. The digests prove internal consistency and let an operator pin an expected SBOM; they do not prove authorship. E2 stays BLOCKED. |

### 1.78 A bundle states exactly one version

| Field | Value |
|---|---|
| Gate | E2 |
| Class | `REPO` |
| Status | repository evidence only; E2 stays BLOCKED on the signing ceremony, the signer threshold and the independent verifier |
| Gap | A package names its release three times — the archive name an operator pins, `VERSION` inside the bundle, and `version` in `BUILD-INFO.txt` — and nothing compared them. A bundle could ship `VERSION=0.2.0` with `version=0.1.0` and be published as `svc-laptop-0.9.9-...tar.gz`, and `verify-package.sh`, `install.sh` and `install.ps1` all accepted it. A frozen digest (F6) would identify bytes that name no release. |
| Change | `verify-package.sh` gains `check_version_identity`; `install.sh` and `install.ps1` perform the same comparison before copying a file. `BUILD-INFO.txt` must state `version` once; `VERSION` must equal it when present, and a bundle shipping `bin/svc-wallet` or `bin/svc-launcher` must carry `VERSION`, so deleting it cannot skip the check; a `major.minor.patch` token in the archive or directory name must equal it too. The failure names the disagreement. |
| Tests | `test-verify-package.sh`: disagreeing `VERSION`, laptop bundle with `VERSION` removed, archive renamed for another release — all refused; the devnet fixture is renamed to the real `svc-devnet-0.1.0-linux-x64.tar.gz` and still verifies. `test-install.sh` and `test-install.ps1`: the same three refusals before any file is copied. |
| Reproduction | Real bundle `sha256=a8dffed51806935d6490e71313b3be3b8e603293635ac3de1e1c60f9682091e0` verifies `manifest=ok sbom=ok`; with `VERSION` rewritten to `0.2.0` and the manifest regenerated it reports `VERSION says 0.2.0, BUILD-INFO.txt says 0.1.0`; with `VERSION` deleted it reports `laptop package has no VERSION file`; republished as `svc-laptop-0.9.9-linux-amd64.tar.gz` it reports `archive name says 0.9.9, BUILD-INFO.txt says 0.1.0`. |
| Evidence | `docs/evidence/2026-12-15-release-version-identity/`. |
| Gate effect | None. A bundle now names one release; nothing here authenticates it. |

### 2026-12-15 session (ninth continuation)

- Live state at session start: campaign branch at `7264457`, `main` at
  `302a1d0e741277706c35633ef7961db37c446154` and untouched.
- PR #139 was reviewed at its then-head `98f79eb5`: exact-head dispatch
  `49493990428` was 19/19, but no `pull_request` run existed for that head, and
  GitHub reported the PR `CONFLICTING` because the branch had been cut from
  `10df334` rather than the campaign head. It was rebased onto `7264457` with the
  same tree, force-pushed as `57d89ed3`, and verified again at that head
  (`49496052102` and `49498827263`) before the squash merge `d7244378`.
- The TOML review requested before merging produced the parser hardening in entry
  1.75: inline comments, digit separators, CRLF, padded keys and headers are
  accepted; a repeated `[mempool]` table or key, a quoted value, `[[mempool]]`,
  hex and fractional values are refused. A repeated table or key is refused
  rather than resolved, because CometBFT's decoder and this check must agree on
  the value in force.
- ADV-003 stays `untested`. The start gate is `REPO` evidence; a
  real-infrastructure load test and an operator acceptance of the limits remain
  `REAL-WORLD`, and nothing here says otherwise.
- `pull_request` triggering is not reliable in this repository: PR #139's `opened`
  event produced no run at all (only `workflow_dispatch` covered its head), while
  the force-push `synchronize` event started `49496052102` and PR #140's `opened`
  event started `49502036433`. The strict slow-tier jobs are `workflow_dispatch`
  only by design (`if: github.event_name == 'workflow_dispatch'`), so a
  PR-triggered run can never contain them. Verify each head for itself; do not
  assume either event fires.
- Entry 1.76 closes the gap where a Windows transcript only had to exist. The
  runner's `windows-smoke.json` now has to name the commit it came from, and the
  Windows job passed with that assertion active.
- PR #141 (`62a764ee`, `pull_request` run `49506493499` 16 executed jobs success
  and 3 dispatch-only strict jobs skipped) merged as `d54dc67`, which is the
  campaign head at the end of this session.
- Nothing was merged to `main`; no key, genesis, signature, deployment, network
  activation or policy change happened.

### 1.79 The validator bundle binds its binary to its SBOM

| Field | Value |
|---|---|
| Gate | E2 |
| Class | `REPO` |
| Status | repository evidence only; verified by `build-windows.yml` on the PR head; E2 stays BLOCKED |
| Gap | `build-windows.ps1` wrote the binary, `BUILD-INFO.txt` and `MANIFEST.sha256`, and `verify-artifact.ps1` compared the package with that manifest — a manifest written by the same script as the archive, so the pair only proved the package agreed with itself. The validator bundle carried no `sbom.json`, so it never stated the binary it ships. This is the fail-open class entry 1.77 closed for the laptop bundle. |
| Change | `scripts/check_bundle.py` is the single implementation of what a bundle says about itself (BUILD-INFO parsing with earliest separator and repeated-key refusal, manifest coverage including strays beside the package root, version identity, binary-to-SBOM binding). `verify-package.sh` calls it instead of inline copies, `build-windows.ps1` writes `sbom.json` plus `sbom_sha256` and `svc_validator_sha256` rows and ships the checker, `verify-artifact.ps1` runs it, and `build-windows.yml` adds a step that rewrites the SBOM digest, makes BUILD-INFO and the manifest agree with it, and requires the verifier to fail. |
| Tests | `scripts/test_check_bundle.py` (12 tests, run in `devnet.yml`): laptop binding, a validator bundle written with BOM and CRLF, an extra validator binary, `not-declared` versus `ok`, a relabelled product, a repeated key, a colon in a value, a swapped binary with a fresh manifest, a stray member, an expected-digest mismatch and `./` manifest entries. `test-verify-package.sh` keeps its full case list on the shared module. |
| Reproduction | `python3 scripts/test_check_bundle.py` → 12 tests OK; `verify-package.sh` on the laptop bundle prints `manifest=ok sbom=ok`; the Windows path is proven by the `build-windows-validator` workflow on the PR head, including the tamper step. |
| Evidence | `docs/evidence/2026-12-15-validator-bundle-binding/`. |
| Gate effect | None. The bundle names its binary and a verifier can refuse a package that only agrees with itself; nothing here signs or authenticates the release. |

### 2026-12-15 session (tenth continuation)

- Live state at session start, re-read rather than assumed: `main` at
  `302a1d0e741277706c35633ef7961db37c446154` and untouched; PR #64 (`bc914c33`)
  and PR #65 (`b96db1e7`) were already merged into the readiness branch as
  `80b4d92a` and `e653206d` on 2026-12-14, so the review action those heads
  carried was closed and nothing was re-merged.
- PR #143 was reviewed at `0fd9a962` and merged into
  `readiness/f1-f2-ci-2026-12-13` as `f4397a6f` with the expected head SHA.
  `pull_request` runs `49517601166`, `49517601262`, `49517601229` and
  `49517601235` all succeeded at that head, and `workflow_dispatch` run
  `49519546126` was 19/19 jobs success with none skipped.
- Entry 1.78 closes a gap the SBOM work exposed: a bundle could name three
  different versions and every verifier accepted it.
- Nothing was merged to `main`; no key, genesis, signature, deployment, network
  activation or policy change happened.

#### Next actionable increment

Entry 1.79 gave the Linux verifier and the Windows verifier one implementation,
but the two installers still carry their own copies of the same rules in bash and
PowerShell: `scripts/laptop/install.sh` and `scripts/laptop/install.ps1`. They
already disagree in shape — the PowerShell copy normalises `$fields`, the bash
copy greps row by row — and every rule added since entry 1.77 had to be written
three times. The smallest safe change is to have both installers call
`scripts/check_bundle.py` on the extracted package and keep only the
install-specific checks (prefix layout, overwrite rules, forbidden secrets) in
the shell, with `test-install.sh` and `test-install.ps1` proving the refusals
still happen before any file is copied. That is `REPO` evidence and is testable
locally for the bash side and through `devnet.yml` for the PowerShell side.

### Resume instructions

- `AGENTS.md` describes branch policy, the checks to run, the evidence convention
  and the authority boundaries.
- Re-read sections 1 and 2 here, then check live GitHub state (`gh pr list`,
  exact-head check-runs) instead of trusting a previous report.
- Pick the highest-value safe software blocker, reproduce it, fix it with the
  smallest change, add regression tests and evidence, and open one focused PR
  into `readiness/f1-f2-ci-2026-12-13`.

### 2026-12-14 session (second continuation)

- PR #64 (head `bc914c337974`, merge `80b4d92a`) and PR #65 (head
  `b96db1e75f37`, merge `e653206d`) were already **merged** into
  `readiness/f1-f2-ci-2026-12-13`; `f65113fe` is an ancestor of the merged #65
  head (compare: 0 ahead, 1 behind). No merge action was needed, and neither was
  merged to `main`.
- Local strict-tier verification at base `e6a9bdf`, with real CometBFT
  `v0.38.27` in `PATH`: `scripts/sim/matrix.py --tier slow` -> `{"passed": 3}`
  (S11 multinode consensus and failure injection, S12 launch and founder
  failover, S13 Linux package lifecycle); `scripts/sim/adversarial.py --tier all`
  -> `{"failed": 0, "passed": 15, "launch_blockers": 3}`. This is local `REPO`
  evidence and does not replace the dispatch-only CI runs or any `REAL-WORLD`
  gate.
- Merged this session: #103 `b196410`, #104 `baec238`, #105 `3f6fefb`, #106
  `a1e27b0`. Each was reviewed at its exact head, its non-skipped checks were
  green, and it was merged with the expected head SHA into
  `readiness/f1-f2-ci-2026-12-13`. Nothing was merged to `main`.
- Next safe increments, in value order:
  1. `scripts/sbom.py` treats a dirty working tree as the commit it describes:
     fail or warn when `node/go.mod`, `node/go.sum` or `Cargo.lock` differ from
     `HEAD`, so an inventory cannot be attributed to a commit that does not
     contain it.
  2. Extend `check-repo-safety.sh` to reject a tracked file that names a
     production-shaped `svc…` address, matching the template guard.
  3. Add a regression test that `mainnet preflight` and `mainnet verify` fail on
     the shipped `config/mainnet.toml` and `config/testnet.toml` templates, so a
     placeholder leak is caught by CI.
  4. Make the strict tiers reachable from a pull request (label-gated job) so a
     merge cannot happen with the strict tiers unrun in CI.

### 2026-12-15 session (seventh continuation)

- Live state at session start: campaign branch at `73a9045`; `main` at
  `302a1d0e741277706c35633ef7961db37c446154` and untouched. PR #64 and PR #65
  were re-checked first, as the hand-off asked: both are still **MERGED** (#64
  head `bc914c33`, #65 head `b96db1e7`), not open drafts, and `f65113fe` is an
  ancestor of the merged #65 head. No merge action was available or needed.
- Merged this session, each reviewed at its exact head with its non-skipped
  checks green and merged with the expected head SHA into
  `readiness/f1-f2-ci-2026-12-13`:
  - #135 `7bbcbb9` -> `d8cb4e4` (entry 1.72). The first CI run of the branch
    failed, and the failure was real: `validateApprovedAllocations` ranged over
    a map, so a state with two bad allocations was refused with a reason that
    varied between loads. The loop now iterates sorted ids and the test requires
    the same message 20 times.
  - #136 `0dfbd7b` -> `10df334` (entry 1.73). The PR-time verdict now passes
    `--require-tier fast`, and `scripts/ci/check-verdict-tiers.py` fails when a
    verdict step does not require the tier of the artifact it reads.
- Dispatch run `49477796912` on the merged head `10df334`: 19/19 jobs success,
  including both strict jobs and the combined verdict. The verdict reports
  `repo_failures: 0`, `launch_blockers: 3`, `tiers_ran: ["slow", "windows"]`,
  `matrix.passed: 4`, `adversarial: 15 passed / 0 failed / 0 not_a_pass`,
  `mainnet_ready: false` (entry 1.74,
  `docs/evidence/2026-12-15-strict-ci-at-10df334/`). This replaces the local-only
  strict transcripts of the previous session with CI-class evidence at the same
  tier.
- Correction to the previous session's increment list: item 3 asked to apply the
  `--expect-<field>` confirmation pattern to `tx governance` proposals. There is
  no such command. `svc-node governance` has `status` and `validate` only; both
  are read-only, and `cmdGovernance` cannot create a proposal or change ledger
  state. A proposal-signing path would need the F3 governance model, which is a
  founder decision, so that item is withdrawn rather than implemented.
- Nothing was merged to `main`; no key, genesis, signature, deployment or
  network activation happened; no policy, tokenomics or protocol identity
  changed; the three launch blockers stay `REAL-WORLD`.
- Pull-request-triggered workflow runs stopped starting for this repository after
  the #136 merge run (`49477779433`, created 2026-12-15T06:15:56Z). From 06:33Z,
  PR #137 (`docs/strict-ci-evidence-2026-12-15`, head `d001fe2c`) got no run on
  `opened`, none on `synchronize` (an empty commit) and none on `reopened`; a
  probe PR #138 from a second branch got none either, and its branch and PR were
  deleted. `commits/d001fe2c/check-runs` reported `total_count: 0` and
  `githubstatus.com` reported Actions operational. `workflow_dispatch` was
  unaffected: run `49484284572` on the same docs head started at 07:01:37Z. So the
  service, the workflow files and the account's ability to run jobs were all
  working, and only `pull_request` events were not producing runs. The cause is
  outside this repository; no file here changed to cause it. **PR #137 was
  therefore verified by a dispatch on its own head instead**, and the next session
  must check whether `pull_request` runs have resumed before relying on them.
- Next safe increments, in value order:
  1. Bind the release bundle to its SBOM. `BUILD-INFO.txt` carries
     `sbom_sha256` (entry 1.48) but the bundle does not require it, which is the
     remaining repository-side part of the E2 gap named in section 2.
  2. Extend `Step.expect_files` to the scenarios whose value is a file rather
     than stdout (package manifests, genesis digests, installer logs).
  3. Assert the Windows transcript's `commit` against the matrix `git_sha` in
     the same bundle, so a stale transcript fails the run.
  4. Leave the strict tiers dispatch-only unless an owner accepts 40-90 minutes
     of CI per head; requiring the strict contexts in the `main` ruleset is an
     administrator decision, not a repository change.

### 1.80 The operator stop path fails closed and names what it saw

| Field | Value |
|---|---|
| Gate | O1 |
| Class | `REPO` |
| Status | repository evidence; drill re-run on the PR head in `devnet.yml` |
| Found by | `devnet` run 49531402337, job 152497200885: `Multi-node incident drill` failed with `pid 2920 did not stop; not forcing`, while a `workflow_dispatch` run of the same workflow at the same head passed. |
| Gap | `bootstrap.sh stop` waited with `for _ in $(seq 1 30)`, so a failing command substitution made the wait a silent no-op; the failure named a pid and nothing else; and the pid was signalled without checking that it still belonged to the node, so a reused pid would receive SIGTERM (and SIGKILL under `--force`). |
| Change | `wait_stop` counts with `SECONDS`; grace is `SVC_STOP_GRACE` (default 30 s) and named in the message; `describe_pid` prints `/proc/PID/stat`, the command line, `ps` and the kernel stack on timeout; `stop` compares `/proc/PID/cmdline` with `basename "$SVC_NODE"` and refuses with exit 1 rather than signalling a foreign process. |
| Tests | `scripts/laptop/test-bootstrap-stop.sh` in `devnet.yml` with real stub processes: exits on TERM, ignores TERM (timeout + description + pid file kept), `--force` escalation, foreign live pid refused and left alive, dead pid, missing pid file. `scripts/ops/test-incident-drill.sh` re-run locally with real CometBFT `v0.38.27`: `status: ok`. |
| Evidence | `docs/evidence/2026-12-15-stop-path-fail-closed/`. |
| Gate effect | None. O1 still needs real operators and multi-host evidence. |

### 1.81 The laptop installer reads a bundle through the shared checker

| Field | Value |
|---|---|
| Gate | E2, O1 |
| Class | `REPO` |
| Status | repository evidence; package jobs rebuild on the PR head |
| Gap | `scripts/laptop/install.sh` kept its own `verify_manifest` and `verify_build_info`, so the installer, `verify-package.sh` and `verify-artifact.ps1` read one bundle format with three implementations. |
| Change | `install.sh` calls `scripts/check_bundle.py` and refuses to install when it fails; `package-laptop.sh` ships the module in both stages; a missing `MANIFEST.sha256` is a refusal, not a traceback; `test-install.sh` stages the module and asserts the shared wording. |
| Verification | Real `linux/amd64` package from `package-laptop.sh`: install succeeds; a byte appended to `bin/svc-wallet` gives `manifest digest mismatch`; the same byte with a refreshed manifest gives `artifact digest mismatch` from the SBOM binding. Fixture suite green. |
| Evidence | `docs/evidence/2026-12-15-installer-shared-checker/`. |
| Open | `install.ps1` keeps its PowerShell copy; folding it in needs a Python dependency on Windows laptop installs, which is a separate decision. |
| Gate effect | None. |

### 1.82 Launch blocker ledger, post-launch audit classification, test inventory

| Field | Value |
|---|---|
| Gate | F1-F6, R1, P1, P2, E1, E2, O1, O2, S-GOV, S-WS, S-VEST, S-PQ |
| Class | `REPO` for the ledger, checker and inventory; `FOUNDER-AUTH` for the policy decision |
| Status | repository evidence; no gate closed, no owner invented |
| Founder direction | `F-POLICY-2026-12-15-LAUNCH` in `docs/evidence/2026-12-15-founder-launch-policy-clarification/DECISION.md`: launch is the objective, an optional external audit is post-launch, an unresolved critical defect stays hard, and every blocker needs a requirement, owner, closure test, dependency, evidence, target date and escalation. |
| Change | `docs/LAUNCH-BLOCKER-LEDGER.md` (17 rows with every required field, milestones 2026-12-16 to 2026-12-22, fastest safe closure path); `docs/launch-blockers-baseline.txt` (16 hard gates that may not be downgraded); `scripts/mainnet/check_launch_ledger.py` plus `scripts/test_check_launch_ledger.py` (12 cases); `docs/TEST-EVIDENCE-INVENTORY.md`; `docs/AUDIT-SCOPE.md`; `E1`/`A9` moved to post-launch in the register, the action packages and the launch minimum; ADV-005 split in `docs/ADVERSARIAL-SECURITY.md`. |
| Count reconciliation | 13 action packages = 7 BLOCKED + 5 PREPARED + 1 POST-LAUNCH; 12 gate rows = 7 BLOCKED + 5 PREPARED with E1 tracked separately; 17 ledger rows = 16 HARD_GATE + 1 POST_LAUNCH. The earlier `7 blocked / 6 prepared` and the PR #146 description's `8 blocked / 4 prepared` were both wrong in different ways; this entry is the reconciliation. |
| Verification | Head `ee579810886c02199d28d4ca1a022b3de5a78926`: `devnet` pull_request run 49546606074 success (it now runs `check_blocker_register.py` and `check_launch_ledger.py`), `simulation` 49546606167, `launch-simulation` 49546606144, `ops-alerts` 49546606236; `workflow_dispatch` `devnet` run 49548145814 success with 19/19 jobs including both strict slow tiers and the combined verdict; `build-windows-validator` run 49548150762 success. Local: `check_launch_ledger.py` 17 rows/16 hard/1 post-launch/0 closed; `test_check_launch_ledger.py` 12 OK; `check_blocker_register.py` PASSED; `check-evidence.py` PASSED (735 verified); `check-repo-safety.sh` PASSED. |
| Gate effect | None closed. `E1` leaves the pre-launch denominator by founder decision, not by engineering. `ADV-005` stays `external` and the verdict stays `mainnet_ready: false`. |
| Open | Six rows are `UNASSIGNED` (R1, P1, P2, O1, O2, E1) with an assignment deadline of 2026-12-16; nothing in the repository can assign them. |

### 1.83 PR #146 merged; installer and ledger increments land together

| Field | Value |
|---|---|
| Gate | E2, O1, plus the management rules for F1-F6, R1, P1, P2, E1, O2, S-GOV, S-WS, S-VEST, S-PQ |
| Class | `REPO` |
| Status | merged into `readiness/f1-f2-ci-2026-12-13`; `main` untouched |
| PR | #146, head `7be8f7b1aa93c938ee9a08df8f3ccace954fad6c`, squash merge `d6e799989462e1a6387e5e7fe3150cfd39c5b32c`, expected-head merge API, no bypass |
| Checks at the head | `devnet` 49550947795, `simulation` 49550947739, `launch-simulation` 49550947698, `ops-alerts` 49550947794; `workflow_dispatch` `devnet` 49552583388 with 19/19 jobs and 0 non-success (both strict slow tiers and the combined verdict), `build-windows-validator` 49552587185 |
| Content | 1.81 installer/shared checker, 1.82 launch blocker ledger, `docs/TEST-EVIDENCE-INVENTORY.md`, `docs/AUDIT-SCOPE.md`, post-launch `E1`/`A9`, ADV-005 split |
| Counts | 13 action packages = 7 BLOCKED + 5 PREPARED + 1 POST-LAUNCH; 12 gate rows = 7 BLOCKED + 5 PREPARED; 17 ledger rows = 16 HARD_GATE + 1 POST_LAUNCH; 0 closed |
| Resume here | Next repository-only increments, in order: `install.ps1` parity with `check_bundle.py`; a drill stop budget that tolerates a loaded runner without weakening the fail-closed check; then any slow-tier finding that is software rather than policy. Nothing on that list closes a gate. |
| Founder actions that unblock the rest | Assign R1, P1, P2, O1, O2 (deadline 2026-12-16); record F4 and S-VEST (2026-12-17); then F1/F3/S-GOV (2026-12-18), F2/S-WS/S-PQ (2026-12-19), O1/P2/F5 (2026-12-20), O2 (2026-12-21), F6 (2026-12-22). |

### 1.85 Denominator audit: the ledger counted four gates that do not exist

| Field | Value |
|---|---|
| Gate | all 12 pre-launch hard gates, as a denominator audit |
| Class | `REPO` |
| Base | `readiness/f1-f2-ci-2026-12-13` at `d47cb2a96b913ce8916c7aa9d13f7609345aa789` |
| Finding | The ledger listed 17 rows, 16 `HARD_GATE`, statuses 11 `BLOCKED` + 5 `PREPARED`, and described itself as non-software packages plus unverified software gates. All four extra rows (`S-GOV`, `S-WS`, `S-VEST`, `S-PQ`) were invented IDs: they are neither S01-S25 nor register items, and no software gate is unverified. The launch denominator read 16 instead of 12 and `BLOCKED` read 11 instead of 7. |
| Correction | Ledger 17 to 13 rows with counts 12/1; `S-GOV` folded into F3, `S-VEST` into F4, `S-WS` into S08 plus B5, `S-PQ` recorded as out of launch scope per `docs/MAINNET-LAUNCH-MINIMUM.md`; baseline reduced to the 12 register IDs; `check_launch_ledger.py` now parses the register and fails on any extra, missing or re-severitied ID; `docs/LAUNCH-BLOCKER-MATRIX.md` states one acceptance test per row with class, evidence and next action; register section 3.2 item 4 no longer lists E1 in the pre-launch minimum. |
| Verification | `check_launch_ledger.py` 13 rows/12 hard/1 post-launch/0 closed; `test_check_launch_ledger.py` 14 OK including an invented `F7` row and an `E1` severity that disagrees with the register; `check_blocker_register.py` PASSED; `check-evidence.py` PASSED; `check-repo-safety.sh` PASSED. |
| PR | #149 `readiness/ledger-denominator-audit` -> `readiness/f1-f2-ci-2026-12-13`, draft, head `36663c55d9c9cb98ba3c84e78d0f732b42efd302` |
| Exact-head checks | 36 success, 6 skipped, 0 failure: devnet `49596256147`, simulation `49596256011`, launch-simulation `49596256146`, ops-alerts `49596256013` (pull_request); push `49596213817`/`49596213879` |
| Gate effect | None closed or downgraded. F3 stays `BLOCKED`, F4 stays `PREPARED`. |
| Consequence | No remaining launch gate is repository-fixable: every one needs a founder value, a signature, a repository setting, a device, a host or an operator. The only repository work left is depth on ADV-003 and ADV-004, which simulation cannot close either. |

### 1.94 Consolidated F2 policy: nine more approvals and one authoritative document

| Field | Value |
|---|---|
| Class | `FOUNDER-AUTH` for the policies; `REPO` for the consolidation |
| New policies | validators set their own commission, disclosed before delegation, no hidden deductions, advance notice under a common rule; no permanent maximum validator count, no hard-coded cap and no discretionary admission |
| Authoritative document | `docs/F2-VALIDATOR-STAKING-POLICY.md`: Part A lists 13 settled principles with their decision records; Part B names every open parameter by the exact field the code reads, with current value, why it is needed, the analysis required, its dependency and whether a founder decision is required |
| Audit result | 16 staking parameters are unset or placeholder (`MinSelfBond`, `MinDelegation`, `MaxValidators`, `MinCommissionBps`, `MaxCommissionBps`, `EpochBlocks`, `UnbondingSeconds`, `PowerScale`, `SlashDoubleSignBps`, `SlashDowntimeBps`, `JailSeconds`, `DowntimeWindowBlocks`, `MaxDowntimeBlocks`, `SlashDestination`, `EvidenceMaxAgeSeconds`, `FeePolicy.MinFee`); seven consensus parameters carry technical defaults needing production sign-off; reward rate and schedule have no staking field and remain a D5/D12 design question |
| D12 preserved | bounded deterministic epoch schedule, timelock and pause-only authority unchanged; numeric schedule and release conditions still unresolved, and no participation unlock without the separate approvals |
| Guard | `scripts/test_f1_f2_policy.py` now covers 10 policy labels across five documents, the two new decision records, the consolidated document naming all 16 parameters, and the D12 text |
| Gate status | F2 remains open. No value was invented. |
| Non-claims | No code change, no genesis, no keys, no signing, no deployment, no launch, no merge. |

### 1.93 Seven validator, staking and delegation policies recorded

| Field | Value |
|---|---|
| Class | `FOUNDER-AUTH` for the policies; `REPO` for recording them |
| Policies | permissionless validator admission with no allowlist or founder veto; uniform published bond with no special discount and an amount set by the staking economics review; rewards only from the 6,500,000,000 SVC participation allocation with no additional minting; transparent, deterministic, proportionate and equal penalties with no discretionary exemption; one published unbonding period for every validator; permissionless delegation with retained token ownership; delegators may switch validators or undelegate at any time subject only to the published unbonding period |
| Evidence | seven `DECISION.md` files under `docs/evidence/2026-12-16-founder-f2-*`, each with `SHA256SUMS` |
| Documents updated | register, matrix, ledger, `docs/DECISION-REGISTER.md`, `docs/F2-STAKING-DECISION-PACKAGE.md`, and the F2 action pack |
| Guard | `scripts/test_f1_f2_policy.py` extended to 8 policy labels across all five documents, forbidden admission-by-approval and extra-minting phrases, and the existence of every decision record |
| No numbers | No bond amount, reward rate, slash fraction, evidence window, unbonding duration or commission cap was set. Every one of them stays open for economic and security review. |
| Gate status | F2 remains open: numeric parameters, four real independent operators, identities, infrastructure separation and evidence are all outstanding. |
| Non-claims | No recruitment, funding, minting, keys, genesis, signing, deployment or launch. |

### 1.92 Five founder policy decisions recorded for F1, F2 and treasury

| Field | Value |
|---|---|
| Class | `FOUNDER-AUTH` for the decisions; `REPO` for recording them |
| Decisions | (1) genesis timestamp is UTC and set once at freeze, never guessed, backdated or shifted for deployment delays; (2) four separately verified allocation destinations: treasury, founder vesting, other founders' vesting, participation; (3) treasury custody is a mandatory 2-of-3 multisig with three distinct custodians, no person holding two shares, documented and tested recovery, no administrator bypass; (4) the initial four validators are four independent operators, not four nodes under one organisation; (5) **no geographic quota** - geography is not a gate and the proposed geographic rule is superseded |
| Evidence | `docs/evidence/2026-12-16-founder-f1-genesis-time/`, `...-f1-four-destinations/`, `...-treasury-2of3/`, `...-f2-four-independent-operators/`, `...-f2-no-geographic-quota/`, each with `DECISION.md` and `SHA256SUMS` |
| Documents updated | register (new section 2a), matrix (3a), ledger (policy approvals), action packs (F1 and F2 rows), `docs/DECISION-REGISTER.md` (five new bullets; the 2-of-3 sentence moves from "intended policy" to approved mandatory policy) |
| Guard | `scripts/test_f1_f2_policy.py`, 4 tests: all five documents carry all five decisions, no document imposes a geographic quota, the five decision files exist, and neither F1 nor F2 is marked CLOSED by a policy approval. Wired into `devnet.yml`. |
| Gate status | F1 and F2 remain open. Approvals change what the gates require; they supply no addresses, custodians, operators, signatures or evidence. |
| Non-claims | No keys, wallets, genesis, signing, deployment, recruitment, publication or launch. |

### 1.91 Founder approves the F4 cadence: calendar-month UTC

| Field | Value |
|---|---|
| Class | `FOUNDER-AUTH` for the decision, `REPO` for recording it |
| Decision | Vesting timestamp cadence is calendar-month UTC, approved 2026-12-16: same day and time each month, clamped to month end |
| Recorded | `docs/evidence/2026-12-16-founder-f4-cadence/DECISION.md`, with `SHA256SUMS`. No signature artifact exists; the record names the founder instruction as its source and says so. |
| Amounts preserved | 2,500,000,000 founder SVC over 48 monthly tranches, no cliff; 500,000,000 other-founder SVC over 24 months; treasury and participation unchanged |
| Documents updated | register, matrix, ledger, decision package, action pack, and `docs/DECISION-REGISTER.md`; fixed 30-day is no longer presented as an option anywhere, only as this build's current behaviour until the binding lands |
| Guard | `scripts/test_f4_consistency.py` rewritten: 7 tests assert the approved cadence and decision date in all six documents, forbid the stale "cadence is open" phrasings, and still forbid a different tranche count. `test_check_launch_ledger.py` fixture updated for the new F4 row tail. |
| Gate status | **F4 stays PREPARED.** The decision half is closed. The gate's own definition also requires the cadence in the manifest and genesis with a versioned binding and boundary tests, and `manifest.go` still pins fixed 30-day. Not closed on a decision alone. |
| Non-claims | No code behaviour changed; no genesis built; no tokenomics change; no merge. |

### 1.90 Final corrections: one C17 number everywhere, F4 stated the same way everywhere

| Field | Value |
|---|---|
| Class | `REPO` |
| Correction 1 | The register's O1 evidence cell and the matrix's ADV-003 row still said "1,100 accepted transfers", which came from the superseded async measurement. Both now state the authoritative result: 1 admitted, 1,099 refused with CheckTx code 3, one mempool slot per account, 21,400 sustained requests, 12 blocks. Global cap saturation is still unexercised and needs many funded identities. |
| Historical evidence | The superseded async run is kept unedited as `docs/evidence/2026-12-15-load-containment/devnet-load-async-superseded.json` with a `superseded` block naming the reason and the replacement. It is not corrected in place. |
| Correction 2 | F4 now reads the same in the register, matrix, ledger, decision package and action pack: 2,500,000,000 founder SVC over 48 monthly tranches with no cliff, and 500,000,000 other-founder SVC over 24 months are approved; the only open choice is the timestamp cadence, fixed 30-day UTC or calendar-month UTC. |
| Guard | `scripts/test_f4_consistency.py` (5 tests) fails if any of the five documents stops stating the approved allocation and both cadences, if the action pack stops saying the tranche count is not open, or if a conflicting tranche count appears. Wired into `devnet.yml`. |
| Non-claims | No status changed; no policy changed; no gate closed. |

### 1.89 Load containment re-measured with honest admission counting

| Field | Value |
|---|---|
| Class | `REPO` |
| Finding | The first C17 used `broadcast_tx_async`, which returns before `CheckTx` runs, so it reported 1,100 "accepted" while only 13 committed. The check now uses `broadcast_tx_sync` and asserts every admitted transfer commits. |
| Second finding | With truthful counting the burst admitted **1** of 1,100 and refused 1,099 with CheckTx code 3. `CheckTx` requires the exact next nonce, so one account holds one mempool slot. The 1,000-slot cap cannot be filled by one sender at any request rate; it needs 1,000 funded identities. C17 now fails if one account ever holds more than two slots. |
| Result | 17/17 devnet criteria pass. Sustained phase 21,400 requests, 12 blocks. Over-size 100 KiB refused; 64/64 1 MiB bodies HTTP 400. svc-node growth <= 2.6 MiB, cometbft <= 4.4 MiB. Mempool drained to 0. |
| Evidence | `docs/evidence/2026-12-15-load-containment/` refreshed with the run JSON (commit and dirty flag recorded). |
| Also added | `scripts/mainnet/quorum_cost.py` plus `scripts/test_quorum_cost.py` (8 tests) and `docs/F2-QUORUM-COST-WORKSHEET.md`: ADV-004 arithmetic from approved values only, with no proposed numbers. |
| Non-claims | Still not real infrastructure. O1 and ADV-003 remain open. |

### 1.88 The register's own denominator contradiction, fixed

| Field | Value |
|---|---|
| Class | `REPO` |
| Finding | `docs/MAINNET-BLOCKER-REGISTER.md` section 0 said "the non-software hard-blocker denominator is fixed at **13** items", while its own section 1 counted 12 pre-launch plus E1. The register is the highest-precedence document, so every downstream document (ledger, matrix, action packs) was inheriting a contradiction from it. |
| Fix | Section 0 now states 12 pre-launch items count and the tracked total is 13 rows = 12 + E1. The header date is 2026-12-15 with the 2026-12-13 recheck kept as history, and the "rechecked on" line now says both dates and that the 2026-12-15 pass added evidence without changing any status. |
| Guard | `check_blocker_register.py` gained `check_denominator_wording`, which fails if the 12 statement is missing, if the 13-row statement is missing, or if the document again calls 13 the denominator. `scripts/test_check_blocker_register.py` covers all three and runs in `devnet.yml`. |
| Also fixed | The R1 pack listed 19 candidate contexts and left the selection to the admin. The repository already fixes the set: `docs/GITHUB-BRANCH-PROTECTION.md` lists 16 and `scripts/ci/check-required-contexts.py` passes with "16 documented contexts, 4 workflows". The pack now cites that list and records that the live ruleset has **no** `required_status_checks` rule at all, so the admin must add it, not just enable the ruleset. |
| Also fixed | The F4 pack now separates the approved allocation (48 monthly tranches, no cliff) from the open cadence choice (fixed 30-day vs calendar-month UTC). The F2 pack now matches `A2-DESIGN-REVIEW.md`: A2 is **not safe to implement now** and is not required for F2 to close. |
| Non-claims | No status changed. Still 0 of 12 pre-launch gates closed. |

### 1.87 ADV-003 and ADV-004 resolved, load containment measured

| Field | Value |
|---|---|
| Gates | O1 (ADV-003), F2+P2 (ADV-004) |
| Class | `REPO` for the harness, the measurement and the mapping; `REAL-WORLD` for both closures |
| Classification | Both are hard blockers under `F-POLICY-2026-12-15-LAUNCH` as unverified essential controls. Neither is a new gate: ADV-003 is O1's load half, ADV-004 is F2+P2's economic half. Denominator unchanged: 25 software, 12 pre-launch, 1 post-launch. |
| Toolchain | Go 1.27.5 installed from go.dev; cometbft `v0.38.27` built by the harness |
| New check | `C17_load_containment` in `scripts/devnet/run_devnet.py`; A15 now requires `C16` and `C17` |
| Measurement | 1,100 signed transfers accepted, 0 refused; 1,800 replays over 10 s; 12 blocks committed during the sustained phase; 100 KiB tx refused with `Tx too large. Max size is 65536`; 64/64 1 MiB bodies HTTP 400; svc-node growth <= 2.4 MiB, cometbft <= 39 MiB; mempool 0 of 1,000 after drain; 17/17 devnet criteria passed |
| Defects found | `cometbft_child_pid` matched the `svc-node` parent (its `--cometbft` flag matches the pattern), so C9/C16 stopped the parent and every cometbft memory reading was the parent's; fixed to search descendants, C9/C16/C17 pass. First C17 asserted liveness over a sub-two-second burst; split into burst and sustained phases. |
| Honest residual | `mempool_cap_exercised: false`: the devnet commits faster than 1,100 transactions fill 1,000 slots, so cap saturation is unproven, and all real-infrastructure behaviour belongs to O1 |
| Docs | `docs/ADV-003-ADV-004-CLOSURE.md` (threat models, acceptance criteria, six Sybil scenarios mapped to tests), `docs/GATE-ACTION-PACKS.md` (one pack per gate, exact action, evidence file and acceptance check) |
| Non-claims | No gate closed, no severity downgraded, no value invented, no production artifact produced |

### 2026-12-15 session (eleventh continuation)

- Live state at session start: campaign branch `readiness/f1-f2-ci-2026-12-13`
  at `effc15a` (after #144), `main` at `302a1d0e741277706c35633ef7961db37c446154`
  and untouched; PR #145 open and `CONFLICTING` because the branch carried its
  own copy of the #144 change (`7ae8ee3`, byte-identical to `effc15a`).
- PR #145 rebased onto `effc15a` with `git rebase --onto` dropping the duplicate
  commit, force-pushed with `--force-with-lease` against head `57abf00`.
- `devnet` run 49531402337 (pull_request, head `05d5af4`) failed only
  `Multi-node incident drill` (job 152497200885) with
  `pid 2920 did not stop; not forcing`, while `workflow_dispatch` run
  49531472988 passed the same job at the same head. That is a flake in the
  operator stop path, not in the bundle change; register 1.80 records the
  defects it exposed and the fix.
- Final head `4f72ee7607bc3cae3475ca4f81667561616f671c`: every check run green
  (`devnet` 49534042860, `build-windows-validator` 49534043438, `simulation`
  49534042846, `launch-simulation` 49534042896, `ops-alerts` 49534042849, plus
  the push runs 49534034845 and 49534034763).
- Strict tiers on that head. `devnet.yml` is the workflow that carries the slow
  tiers, so a `devnet` dispatch is the slow-tier evidence; its 19 jobs on
  `workflow_dispatch` run 49535285479 (head `4f72ee76`) all succeeded:
  Secret and safety scan, Unit tests (Go and Rust), Windows x64 build/tests and
  package, Adversarial security exercise (fast tier), Mainnet-like simulation
  matrix (fast tier), SSH harness orchestration smoke, Ops monitor tests and
  live smoke, Multi-node devnet verification, Key custody and start-guard
  drill, Reproducible laptop package, Multi-node incident drill,
  **Adversarial security exercise (slow tier, strict)**,
  Light-client smoke, Linux and Windows laptop packages,
  **Mainnet-like simulation matrix (slow tier, strict)**,
  Dependency and vulnerability audit, Linux x64 operator package,
  Readiness verdict (fast tier), **Combined readiness verdict (matrix +
  adversarial)**. The pull_request runs skip the strict jobs by design, which is
  why the dispatch is the evidence that counts.
- PR #145 merged into `readiness/f1-f2-ci-2026-12-13` only, squash commit
  `6691b41397d388361bc0215da5b572121114e0b3`, merge API expected head
  `4f72ee7607bc3cae3475ca4f81667561616f671c`, `bypass_rules: false`.
  `main` untouched.
- Gate counts, reconciled against both documents after PR #146 was opened with
  wrong numbers in its description:
  - `docs/MAINNET-BLOCKER-ACTION-PACKAGES.md` lists 13 action packages
    (F1-F6, R1, P1-P2, E1-E2, O1-O2): 7 BLOCKED, 6 PREPARED, 0 closed. This is
    the number `scripts/mainnet/check_blocker_register.py` prints.
  - `docs/MAINNET-BLOCKER-REGISTER.md` lists 12 gates (the same set without
    R1): 7 BLOCKED (F1, F2, F3, F5, F6, E2, O1), 5 PREPARED (F4, P1, P2, E1,
    O2), 0 closed.
  - The two counts differ only by R1 (repository-admin), which has no gate row.
    No gate and no action package changed state in this session: every entry is
    `REPO` evidence.
- Next actionable increment, implemented in this session's second PR: point
  `scripts/laptop/install.sh` at `scripts/check_bundle.py` (register 1.81).
  After that, the remaining repository-only work is `install.ps1` parity, the
  drill's stop budget on a loaded runner, and the slow-tier findings that are
  software rather than policy.

### 2026-12-15 session (eighth continuation)

- Live state at session start: campaign branch at `7264457` (after #137), `main`
  at `302a1d0e741277706c35633ef7961db37c446154` and untouched.
- The three launch blockers were enumerated from the authoritative artifacts
  (`scripts/sim/adversarial.py` `FINDINGS`, `docs/evidence/2026-12-14-adversarial-security/slow-tier/findings.json`)
  and written into `docs/ADVERSARIAL-SECURITY.md` section 8 with precondition,
  component, whether each is a software defect, the smallest safe remediation and
  what it still needs:
  - **ADV-003** (low, `untested`, A15 resource-exhaustion). Containment is the
    mempool limits plus the genesis block cap; the app does no per-peer
    accounting. Not a code defect, but the chosen limits were unenforced. Fixed
    here (entry 1.75). Still needs a load test and an operator decision.
  - **ADV-004** (medium, `untested`, A02 sybil/equivocation). Stake-based Sybil
    resistance is the approved model and the simulation uses synthetic stake.
    No repository change can close it; it needs real validators and an
    independent economics review. The code-side properties are already shown by
    the A02 checks.
  - **ADV-005** (high, `external`, all classes). The absence of an independent
    audit. Needs an external audit and an independent verifier.
- D12 was re-verified, not changed: the participation allocation is
  `KindLocked` with `0` tranches (`internal/ledger/state.go`), the state loader
  refuses a tampered state that reclassifies it
  (`TestLoadStateRejectsParticipationReclassification`), and
  `TestParticipationAllocationHasNoReleasePath` passes. No numeric schedule,
  activation height, pause authority or release path was added; zero release
  stays the default.
- Merged this session: #137 `ed5eafc` -> `7264457` (docs and CI evidence). Its
  head was rebased onto the campaign branch first, because it had been cut from
  the pre-squash #136 commit and the merge was not clean.
- `pull_request`-triggered runs were not starting for this repository from 06:33Z;
  `workflow_dispatch` was unaffected. Every head merged this session was verified
  by a dispatch on that exact head (19/19 jobs), and the finding is recorded in
  the seventh-continuation record.
- Nothing was merged to `main`; no key, genesis, signature, deployment or
  network activation happened; no policy, tokenomics or protocol identity
  changed.
- Next safe increments, in value order:
  1. Have `doctor` report the same mempool containment verdict as `start`, so an
     operator sees it before a start attempt fails.
  2. Bind the release bundle to its SBOM. `BUILD-INFO.txt` carries
     `sbom_sha256` but the bundle does not require it, the remaining
     repository-side part of the E2 gap.
  3. Assert the Windows transcript's `commit` against the matrix `git_sha` in
     the same bundle, so a stale transcript fails the run.
  4. Extend `Step.expect_files` to the scenarios whose value is a file rather
     than stdout.

## 3. External prerequisites that cannot be closed from this repository

- Founder values and signatures for F1, F2, F3, F5 and F6.
- Real independent operators and physical hosts for P2 and O1.
- A funded independent third-party audit for E1.
- Approved release trust keys and a separate independent verifier for E2.
- Legal/compliance and custody-provider evidence for F1.
- Production signer hardware for P1.

These remain open until the real-world prerequisite exists. Prepared artifacts
are not evidence of closure, and a local devnet, simulation or CI run is never
represented as real-world gate closure.

## 4. Do-not-do list

- Do not generate production keys or genesis.
- Do not sign or deploy a release.
- Do not activate a protocol or public testnet.
- Do not move funds or set participation release amounts/schedules.
- Do not alter founder-approved tokenomics.
- Do not change the address encoding, consensus, network prefix or on-chain
  behavior; F1 decision 3 retains the format.
- Do not declare Mainnet GO.
- Do not merge to `main`.
- Do not re-enable, modify, delete, bypass or weaken the `main` ruleset
  `29397647`.

## 5. Resume instructions

1. Re-read `docs/MAINNET-BLOCKER-REGISTER.md` and
   `docs/MAINNET-BLOCKER-ACTION-PACKAGES.md`.
2. Run `python3 scripts/mainnet/check_blocker_register.py`,
   `bash scripts/check-repo-safety.sh` and
   `python3 scripts/check-evidence.py`.
3. Check open PRs #60-#66 and this campaign PR. Do not duplicate a completed
   increment.
4. Work only on remotely executable preparation that does not require founder
   authority or real-world evidence.
5. Update this register with commit/PR/run IDs, the evidence class and the next
   action before ending a session.

### Where the 2026-12-14 session stopped

- Readiness base `906195a5fbaf3ed40250f3773b0d301faa204af7` (PR #92 and PR #95
  squashed). PR #64 (`80b4d92a`, head `bc914c33` with its diagnostic follow-up)
  and PR #65 (`e653206d`, head `b96db1e7`, including `f65113fe`) were already
  merged before this session and needed no action.
- Open and under review: PR #97 (posix evidence manifests), PR #98 (founder
  authorization pack), PR #99 (C12 diagnostics). All target
  `readiness/f1-f2-ci-2026-12-13`.
- The strict tiers are `workflow_dispatch` only. To reproduce the merged-head
  result: `gh workflow run devnet.yml --ref readiness/f1-f2-ci-2026-12-13`, then
  read jobs `Mainnet-like simulation matrix (slow tier, strict)`, `Adversarial
  security exercise (slow tier, strict)` and `Combined readiness verdict`.
- Next safe increments, in value order:
  1. Let `readiness_verdict.py` ingest the Windows matrix artifact so
     `windows_package` is populated instead of `[]` in the combined verdict.
  2. Make the strict tiers reachable from a pull request, for example through a
     label-gated job, so a merge cannot happen with the strict tiers unrun.
  3. Extend `check-repo-safety.sh` to reject a tracked file that names a
     production `svc…` address, matching the template guard.
  4. Add a regression test that `mainnet preflight` and `mainnet verify` fail on
     the shipped templates, so a placeholder leak is caught by CI.
- Do not start F2/A2 implementation, generate keys or genesis, sign, deploy,
  activate a network or merge to `main`.

### 2026-12-14 session (third continuation)

- Live state at session start: campaign head `906195a5` on
  `readiness/f1-f2-ci-2026-12-13`; `main` at `302a1d0` and untouched. PR #64
  (head `bc914c337974`, merge `80b4d92a`) and PR #65 (head `b96db1e75f37`,
  which contains `f65113fe`, merge `e653206d`) were already merged into the
  campaign branch and are absent from `main`; no merge action was needed.
- Merged this session, each reviewed at its exact head with its non-skipped
  checks green and merged with the expected head SHA into
  `readiness/f1-f2-ci-2026-12-13`:
  - #109 `fbc3db75` -> `1bb31b90` (strict tiers on a PR head via a label;
    label run `49377134363` green on that head).
  - #112 `7a098bd6` -> `836c3e10` (cometbft install retry; test classes that
    sat behind `__main__` now run; safety guard section 9).
  - #113 `f31618ff` -> `5678ab62` (launch simulation names its failure reason
    and uploads on failure; devnet port block locks are released).
- Nothing was merged to `main`; no key, genesis, signature, deployment or
  network activation happened; no policy, tokenomics or protocol identity
  changed.
- Next safe increments, in value order:
  1. Add a regression test that `mainnet preflight` and `mainnet verify` fail on
     the shipped `config/mainnet.toml` and `config/testnet.toml` templates, so a
     placeholder leak is caught by CI.
  2. Extend `check-repo-safety.sh` to reject a tracked file that names a
     production-shaped `svc...` address, matching the template guard.
  3. Let `readiness_verdict.py` ingest the Windows matrix artifact so
     `windows_package` is populated instead of `[]` in the combined verdict.
  4. Make the strict tiers reachable from any pull request without a manual
     label, or fail the verdict when the label run is absent for the merged head.

### 2026-12-14 session (fourth continuation)

- Live state at session start: campaign branch at `6049ab6`; `main` at
  `302a1d0e` and untouched. Three draft PRs were open: #117 (head `a897b7f1`,
  docs), #120 (head `4627c2ec` then `fc165c6f`, tx recipient), #121 (head
  `ba5d7f68`, ops monitor).
- Merged this session, each reviewed at its exact head, non-skipped checks green,
  merged with `--match-head-commit` into `readiness/f1-f2-ci-2026-12-13`:
  - #117 `a897b7f1` -> `605fa483` (launch inputs, genesis checklist, GO/NO-GO).
  - #121 `ba5d7f68` -> `fad1d352` (pinned genesis unreadable is critical).
  - #120 `fc165c6f` -> `5599647c` (tx recipient confirmation).
- Nothing was merged to `main`; `main` remains `302a1d0e`. No key, genesis,
  signature, deployment or network activation happened; no policy, tokenomics or
  protocol identity changed.
- Next safe increments, in value order:
  1. Let `readiness_verdict.py` ingest the Windows matrix artifact so
     `windows_package` is populated instead of `[]` in the combined verdict.
  2. Extend `check-repo-safety.sh` to reject a tracked file that names a
     production-shaped `svc...` address, matching the template guard.
  3. Add a regression test that `mainnet preflight` and `mainnet verify` fail on
     the shipped `config/mainnet.toml` and `config/testnet.toml` templates.
  4. Make the strict tiers reachable from any pull request without a manual
     label, or fail the verdict when the label run is absent for the merged head.
  5. Apply the same `--expect-<field>` confirmation pattern to
     `tx create-validator` and `tx delegate` (validator address and consensus
     key), which still print nothing before signing.

### 2026-12-15 session (fifth continuation)

- Live state at session start: campaign branch at `c61d7478`; `main` at
  `302a1d0e741277706c35633ef7961db37c446154` and untouched. PR #64 and PR #65
  were merged into the campaign branch in an earlier session (entries 1.1 and
  1.2), so no merge action was needed for them and neither is on `main`.
- Merged this session, each reviewed at its exact head with non-skipped checks
  green, each merged with the expected head SHA into
  `readiness/f1-f2-ci-2026-12-13`:
  - #125 `32dc9096` -> `660bb0b4` (shipped template guard, `config/` address scan)
  - #123 `8bd0929b` -> `4a077a3c` (staking validator confirmation)
  - #126 `b08f8b92` -> `0d5df5a4` (participation zero-release pin)
  - #124 `8f33d876` -> `9b74b9b6` (verdict provenance)
  - #127 `384fd3da` -> `5b3470c5` (Windows smoke transcript)
- Two rebases were needed because #125, #124 and #127 all rewrote
  `docs/evidence/2026-12-14-devnet-install-retry-and-test-entrypoints/SHA256SUMS`.
  Each conflict was resolved by recomputing every digest in the file from the
  working tree, then running `scripts/check-evidence.py` before the push; no
  digest was hand-edited.
- Nothing was merged to `main`; no key, genesis, signature, deployment or
  network activation happened; no policy, tokenomics or protocol identity
  changed.
- Next safe increments, in value order:
  1. Make the strict tiers reachable from a pull request without a manual label,
     or fail the verdict when the label run is absent for the head under test.
     This is the last item of the previous session's list that is still open.
  2. Give the adversarial exercise the same `--expect-commit` treatment the
     matrix and the verdict now have, so an adversarial artifact cannot be
     merged from another head.
  3. Assert the Windows transcript's `commit` against the matrix `git_sha` in
     the same bundle, so a stale or mismatched transcript fails the run.
  4. Extend `Step.expect_files` to the remaining scenarios whose value is a file
     rather than stdout (package manifests, genesis digests, installer logs).
  5. Apply the confirmation pattern to `tx governance` proposals, which still
     print the target parameters only after the key is loaded.

### 2026-12-15 session (sixth continuation)

- Live state at session start: campaign branch at `73a9045`; `main` at
  `302a1d0e741277706c35633ef7961db37c446154` and untouched.
- The previous session stopped after merging #133 (`c926c32` -> `3486b36`) and
  #134 (`bf9ae9e` -> `73a9045`) without writing the register entries. That was a
  session boundary, not a failure: the last command exited 0 and no check was
  red. The missing entries are 1.71 and 1.72 above.
- PR #64 and PR #65 were re-checked against live GitHub state because the
  hand-off asked for a review of them as open drafts. Both are **MERGED**:
  #64 at head `bc914c33` on 2026-12-14T05:15:47Z and #65 at head `b96db1e7` on
  2026-12-14T05:27:30Z, into the campaign branch in earlier sessions. No merge
  action was taken or needed, nothing was implied about a founder decision, and
  neither is on `main`.
- Strict tiers, which no pull request runs because both jobs are
  `workflow_dispatch` only, were executed locally at `73a9045`: slow matrix 3/3
  (S11, S12, S13) and adversarial all-tier 15 passed / 0 failed / 3
  `REAL-WORLD` launch blockers. Entry 1.72 and
  `docs/evidence/2026-12-15-d12-and-strict-tiers/` hold the transcripts.
- D12 verification: the participation allocation is `KindLocked` with no
  schedule, entry 1.65 rejects every transaction type from it, and this session
  added the missing fail-closed test that a tampered state file cannot
  reclassify it. Nothing in D12 is approved beyond the policy model.
- Nothing was merged to `main`; no key, genesis, signature, deployment or
  network activation happened; no policy, tokenomics or protocol identity
  changed.
- Next safe increments, in value order:
  1. Let the PR-time verdict require the `fast` tier (`--require-tier fast`) so a
     matrix artifact with no or another tier cannot pass the combined verdict,
     the way `--require-windows` already does.
  2. Dispatch `devnet.yml` on `workflow_dispatch` at the merged head so the slow
     tier and the slow verdict have CI run IDs rather than local transcripts
     only, and record those IDs here.
  3. Apply the `--expect-<field>` confirmation pattern to `tx governance`
     proposals, which still print the target parameters only after the key is
     loaded.
  4. Extend `Step.expect_files` to the remaining scenarios whose value is a file
     rather than stdout (package manifests, genesis digests, installer logs).
  5. Assert the Windows transcript's `commit` against the matrix `git_sha` in the
     same bundle, so a stale or mismatched transcript fails the run.
