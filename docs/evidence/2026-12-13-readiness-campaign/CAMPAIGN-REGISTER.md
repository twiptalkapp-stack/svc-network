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

## 1. Completed increments

### 1.1 PR #64 — C3 timeout diagnostics

| Item | Value |
|---|---|
| Branch | `fix/devnet-c3-timing-and-delegated-decisions-2026-12-13` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`770bf6f`) |
| Commit | `bc914c337974c1f0d7cbb0e01e3cf59d10430ad7` |
| Change | Restored baseline/latest height diagnostics and last predicate error on the `c3_sync` 60 s advance-wait timeout; unreachable nodes recorded safely. No budget, retry or monotonic-check change. |
| Test | `scripts/devnet/test_run_devnet_diagnostics.py` (3 tests) |
| CI | devnet `49166298116`, simulation `49166298128`, launch-simulation `49166298185`, ops-alerts `49166298130` — all success. Unit job `151246560864`; multi-node devnet job `151246885786` with `PASS C3_block_sync_and_state_consistency`. |
| Merge | **Not merged.** Explicitly held for independent verification. |

### 1.2 F1 address-format protocol review (preparation only)

| Item | Value |
|---|---|
| Branch | `docs/f1-address-format-protocol-review-2026-12-13` |
| Base | `readiness/f1-f2-ci-2026-12-13` (`770bf6f`) |
| PR | #65 (draft, not merged) |
| Commit | `39e35d7ca58b8b77fcc81025801178cc6808ad1c` |
| Artifact | `docs/evidence/2026-12-13-address-format-protocol-review/` |
| Change | Engineering review of the network-independent, no-checksum address format; threat model; options; recommended off-chain controls. Independent Python spec check. |
| Gate effect | F1 step 2 preparation advanced. **F1 remains BLOCKED** pending the founder risk decision. No protocol change. |
| Local checks | `python3 scripts/security/address_format_check.py` PASS; `bash scripts/check-repo-safety.sh` PASS; `python3 scripts/check-evidence.py` PASS. |
| CI | devnet `49167752947`, simulation `49167752952`, launch-simulation `49167752938`, ops-alerts `49167752937` — all success. Safety job `151251141072` ran the address-format check. |
| Merge | **Not merged.** Awaiting independent review and the founder risk decision. |

## 2. Gate status and next action

Status values are copied from the authoritative register; this campaign did not
close any gate.

| Gate | Class | Status | External / authority prerequisite | Next safe action |
|---|---|---|---|---|
| F1 | Founder decision | BLOCKED | Founder risk decision on address format; four production public keys/addresses; named custodians; network ID; genesis time/hash; full D7/D8 decision | Founder records the address-format decision (accept residual risk + off-chain controls, or authorize a protocol change). Then record values and run non-production `allocation-preflight` and `mainnet verify`. |
| F2 | Founder decision | BLOCKED | Numeric D2-D5 values; initial validator count/self-bond budget; validator identities/operator separation; A2 implementation authorization | Await F2 Decision 2 and A2 preconditions. Do not implement A2 without authorization. |
| F3 | Founder decision | BLOCKED | Governance decision ID/authority/model; treasury/participation spending policy; D12 numeric schedule; pause authority/custodians | Keep governance disabled and the approval registry empty. Prepare only documentation and regression tests. |
| F5 | Founder decision | BLOCKED | Trust set, signer identities, threshold, activation statement/time, signatures | Await founder keys and signing ceremony. `verify-authorization` software is already tested. |
| F6 | Founder decision | BLOCKED | Explicit Mainnet GO; frozen manifest digest; production genesis; signed release; deployment authorization | Await GO and release authorization. Do not build production genesis or keys. |
| E2 | External third-party assurance | BLOCKED | Release trust keys/threshold; signing ceremony; independent verifier; separate security review | Prepare reproducible-build evidence only. Implementer tests are not independent verification. |
| O1 | Operations | BLOCKED | Approved testnet identity; authorized infrastructure; independent operators; public drills; founder authorization | Prepare configuration and runbooks only. Do not start a public testnet or expose endpoints. |

## 3. External prerequisites that cannot be closed from this repository

- Founder values and signatures for F1, F2, F3, F5 and F6.
- Real independent operators and physical hosts for P2 and O1.
- A funded independent third-party audit for E1.
- Approved release trust keys and a separate independent verifier for E2.
- Legal/compliance and custody-provider evidence for F1.
- Production signer hardware for P1.

These remain open until the real-world prerequisite exists. Prepared artifacts
are not evidence of closure.

## 4. Do-not-do list

- Do not generate production keys or genesis.
- Do not sign or deploy a release.
- Do not activate a protocol or public testnet.
- Do not move funds or set participation release amounts/schedules.
- Do not alter founder-approved tokenomics.
- Do not declare Mainnet GO.
- Do not merge PR #64 without independent verification.
- Do not re-enable, modify, delete, bypass or weaken the `main` ruleset
  `29397647`.

## 5. Resume instructions

1. Re-read `docs/MAINNET-BLOCKER-REGISTER.md` and
   `docs/MAINNET-BLOCKER-ACTION-PACKAGES.md`.
2. Run `python3 scripts/mainnet/check_blocker_register.py`,
   `bash scripts/check-repo-safety.sh` and
   `python3 scripts/check-evidence.py`.
3. Check open PRs #60-#64 and the campaign PR. Do not duplicate a completed
   increment.
4. Work only on remotely executable preparation that does not require founder
   authority or real-world evidence.
5. Update this register with commit/PR/run IDs and the next action before ending
   a session.
