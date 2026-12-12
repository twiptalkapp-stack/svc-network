# Release-candidate evidence traceability (2026-12-12)

Purpose: map existing Mainnet GO evidence to exact SHAs, scope, scenario and
time so the integrated candidate reuses valid results and reruns only what the
combined diff invalidates. This file is an inventory, not a new security claim.

Integrated candidate: `integration/mainnet-go-2026-12-12`. The initial
reviewed head was `00a6ce1612681f3b49cd3ebbc4663f9ce159262c`, containing
PR #55 (`652a1b6`), PR #56 (`0fcae0c`), PR #57 (`728ca18`), the focused
hardening PR #58 (`67b42b1`) and the resolved merge of PR #43 (`c0265f4`). The
N-1 to N-3 follow-up code is at `3f06104`; docs-only evidence commits follow it.
The node tree at `3f06104` is identical to PR #58 head `53bbe97`.

## Reuse matrix

| Evidence / run | Exact SHA | Scope | Scenario and time (UTC) | Valid for current candidate? | Decision |
|---|---|---|---|---|---|
| PR #43 CI `48796428014` (`windows-gui`) and `48796428080` (`devnet`) | `c0265f4e1236` | Windows dashboard/service preview, native Windows tests, devnet scale/soak, packaging | 2026-12-11T13:52:47Z | PARTIAL. Windows module code is unchanged by the integration merge; `scripts/devnet/run_devnet.py` was conflict-resolved and must be rerun on the integration head. | Reuse Windows-specific jobs. Do not reuse PR #43 devnet as final integrated evidence. |
| `docs/evidence/2026-12-11-scale-6-8/` | `d88949a` | 6- and 8-validator devnet plus 2-minute 6-validator soak | 2026-12-11 | PARTIAL. Harness code was later changed by the merge and by #55-#58. | Historical support only. Integrated devnet run supersedes. |
| PR #55 CI `48956871384` (devnet) and sibling jobs | `652a1b6be0e4` | Full Mainnet GO gate set before the governance approval binding | 2026-12-12T09:17:41Z | NO for final. Code is included in later heads, but #56-#58 change governance, escrow, trust and mainnet validation. | Component history only. |
| `docs/evidence/2026-12-12-governance-approval-binding/` | `457e589574cf` | Governance approval binding, checkpoint publisher duplicate keys, light-client smoke, simulation/fuzz | 2026-12-12T10:36:46Z | PARTIAL. F-25/F-26 code and tests are unchanged by #57/#58. The full-suite result is superseded. | Reuse F-25/F-26 fix-specific evidence. No rerun of unchanged approval tests. |
| PR #56 CI `48964207561` (devnet) and sibling jobs | `0fcae0cc673a` | Full gate set at the head reviewed for H-1/P-1/P-2 | 2026-12-12T10:38:11Z | NO for final. The review found H-1/P-1/P-2 in this head; #57/#58 change the relevant paths. | Historical baseline for the independent review. |
| `docs/evidence/2026-12-12-escrow-and-trust-hardening/` | `47cd6694cffc` | H-1 escrow transfer/claim guard, treasury guard, founder/release trust duplicate keys, evidence correction; full suite/race/fuzz | 2026-12-12T12:38:18Z | PARTIAL. H-1/P-1/P-2 code is unchanged at the integrated head. The full-suite result predates #58 mainnet/ledger changes. | Reuse H-1/P-1/P-2 fix-specific tests. Do not cite its full suite as final. |
| PR #57 manual `48975794041` (devnet), `48975796633` (simulation), `48975799117` (launch), `48975801876` (ops), `48975804481` (Windows build) | `728ca18fc851` | #55+#56+#57 combined, before #58 and before the #43 merge | 2026-12-12T12:45:07Z | PARTIAL. Superseded for mainnet genesis/allocation validation by #58 and for devnet by the #43 merge. | Component history. Final integrated devnet/launch runs supersede. |
| `docs/evidence/2026-12-12-integration-hardening/` | `6726745` / PR #58 head `67b42b1d4054` | G-1 trailing app_state, G-2 duplicate genesis validators, G-3 manifest/staking operator binding, G-4 escrow allocation guard; full suite/race/fuzz | 2026-12-12T13:00:13Z | YES for the node code. Integration head contains the same code plus #43 (Windows/docs/devnet only). | Reuse full suite/race/fuzz and focused regressions. |
| PR #58 `48977527125` (devnet) | `67b42b1d4054` | Devnet C1-C15 with #55-#58 | 2026-12-12T13:03:39Z | PARTIAL. Does not include the #43 merge conflict resolution. | Reuse as focused PR evidence; final integrated devnet rerun is required. |
| PR #58 `48977529202` (simulation) | `67b42b1d4054` | Deterministic PoS, 1,000-validator, fuzz seeds and 10 short fuzz campaigns | 2026-12-12T13:03:40Z | YES for protocol code. The #43 merge changes no `node/` Go code and simulation does not use the devnet harness. | Reuse. No duplicate simulation rerun on the integration head. |
| PR #58 review follow-up `48979868687` (devnet), `48979870684` (simulation) | `53bbe97da0ed` | N-1 slash destination, N-2 transaction trailing bytes, N-3 devnet genesis binding; full devnet and simulation gates | 2026-12-12 | YES for the follow-up code. The node tree is identical at integration `3f06104`. | Reuse focused and gate results; final integration head CI reruns after docs-only evidence commits. |
| `docs/evidence/2026-12-12-independent-review/` | `00a6ce1` and `53bbe97` | Two fresh-context reviews: first REQUEST CHANGES for N-1/N-2; delta APPROVE for N-1/N-2/N-3 `Validate` fixes | 2026-12-12T13:20:59Z and 13:33:47Z | YES for the software candidate. The delta review did not review later docs-only commits. | Reuse. Not a signed third-party audit; physical gates remain open. |
| `docs/evidence/2026-12-12-independent-review-followup/` | `53bbe97` / integration `3f06104` | N-1/N-2/N-3 fixes; vet, full suite, race, focused tests, fuzz, safety scan | 2026-12-12T13:30:13Z | YES for the node code. Integration contains the same node tree plus the #43 merge. | Reuse. |
| Integrated `windows-gui` `48977613532` | `00a6ce161268` | Windows cross-build, native Windows tests, packaging on the exact integrated head | 2026-12-12T13:04:35Z | YES for the Windows module on the integrated head. | Reuse. |
| Integrated `devnet` `48978308500` | `00a6ce161268` | C1-C15, 6/8-validator scale, soak, incident drill, packages and safety/evidence scans with #43 harness plus #55-#58 protocol | 2026-12-12T13:12:03Z | YES. Completed successfully. | Reuse. |
| Integrated `launch-simulation` `48978310746` | `00a6ce161268` | Launch bundle/failover with the integrated tree | 2026-12-12T13:12:04Z | YES. Completed successfully. | Reuse. |
| `docs/evidence/2026-12-11-mainnet-go-final/` | `6aab5af60f61` | Pre-#55 final pass: 3.1M fuzz, 1,000-validator, netns devnet, 5-minute soak, launch, packages | 2026-12-11T20:20:24Z | NO for final. Protocol, governance, trust, mainnet validation, devnet scripts and Windows packaging changed after this SHA. | Historical only. |
| `docs/evidence/2026-12-11-mainnet-go-hardening/` | `99f7253ee3cb` | Signer, launch path, package and recovery hardening | 2026-12-11T17:49:42Z | PARTIAL. Subsystems not touched by #55-#58 remain valid; launch trust changed in #57. | Historical support. |
| `docs/evidence/2026-12-11-pos-simulation-fuzz/` | `0c96f300aa98` | PoS simulation and fuzz | 2026-12-11T14:22:48Z | PARTIAL. Consensus/staking logic is largely unchanged, but genesis validation and fuzz coverage changed. | Superseded by PR #58 simulation. |
| `docs/evidence/2026-12-11-light-client-trust-level/` | `637b6ef3c7fb` | Light-client trust-level and policy checks | 2026-12-11T14:32:22Z | PARTIAL. Light-client code is unchanged by #55-#58; publisher trust was hardened in #56. | Reuse policy/light-client evidence; checkpoint publisher fix has its own regression. |
| `docs/evidence/2026-12-11-signer-custody-hardening/` | `03ba4762c8d4` | Signer guard and custody hardening | 2026-12-11T14:29:25Z | PARTIAL. Signer code unchanged by #55-#58. | Reuse for unchanged signer paths. |
| `docs/evidence/2026-12-11-launch-packages/` | `2bb865e908af` | Laptop package build and contents | 2026-12-11 | PARTIAL. Package contents changed by #43 and #55-#58. | Superseded for final packaging by integrated Windows/package CI. |
| `docs/evidence/2026-12-12-verification/` | `302a1d0` plus working tree | Baseline #54 local rerun | 2026-12-12 | NO for final. Superseded by #55-#58. | Historical only. |

## Independent reviews

The PR #56 review at `0fcae0c` found H-1, P-1, P-2 and an evidence overclaim.
PR #57 and PR #58 address them. A fresh-context review at integrated head
`00a6ce1` confirmed H-1, P-1 and P-2 fixed and the checkpoint publisher
duplicate-key fix real. It returned REQUEST CHANGES for N-1 (Medium: governance
escrow accepted as a slash destination) and N-2 (Low: trailing transaction
bytes), and raised N-3 to N-6. The delta review at PR #58 head `53bbe97`
returned APPROVE for the N-1, N-2 and `genesis.Validate` N-3 fixes, with no
regressions. Reports are in `docs/evidence/2026-12-12-independent-review/`.

N-3's `app.InitChain` binding, N-4 (vesting-month founder decision), N-5
(historical evidence SHA note) and N-6 (Windows preview release process) remain
open as documented. The independent review is complete for the software
candidate but is not a signed third-party audit.

## Gaps and rerun decisions

- Final integrated devnet: required because the #43 merge changed
  `scripts/devnet/run_devnet.py` and combined it with #55-#58 protocol changes.
  The N-1 to N-3 follow-up also touches genesis, staking and transaction
  decoding.
- Final integrated launch simulation: required because the launch path and
  package inputs changed across the stack.
- Final integrated simulation: rerun at the follow-up head because
  `DecodeSignedTx` and genesis validation changed. The earlier `67b42b1`
  simulation is historical.
- Windows CI: rerun on the exact integrated head by `windows-gui`; the follow-up
  changes no `windows/` code.
- N-4 (vesting month) needs a founder decision; N-6 (Windows preview) needs
  release-process controls. Neither is a code gate for this PR.
- Physical multi-host, power-loss, disk-full, firewall/NAT, DDoS, public
  testnet, HSM/TPM/KMS and mainnet activation remain outstanding. No software
  evidence in this matrix closes them.
- No founder decision value changed and governance remains disabled.

## Verdict

The matrix distinguishes reusable fix-specific evidence from stale full-suite
evidence. MAINNET remains **NO-GO**; physical and founder gates are open.
