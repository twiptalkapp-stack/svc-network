# D12 U2 v2 security specification and legacy RewardPool migration plan (2026-12-13)

Status: **DOCUMENTATION/EVIDENCE ONLY. NO IMPLEMENTATION AUTHORIZED.**
**ZERO RELEASE REMAINS THE DEFAULT. MAINNET REMAINS NO-GO.**

This bundle is the v2 specification response to the fresh-context independent
security review recorded at
`docs/evidence/2026-12-13-independent-d12-u2-security-review/REPORT-236cb88.md`
(review task: <https://app.all-hands.dev/canvas/conversations/4c57964e-861d-4829-a5bd-e38025298458>).
It treats that review's C1-C6 and H1-H5 findings as authoritative findings to
address. It does not treat them as implementation instructions and does not
implement anything.

The bundle retains the founder-approved Option A policy recorded at
`docs/evidence/2026-12-13-founder-d12-option-a-policy/DECISION.md`:

- deterministic, bounded, protocol-enforced epoch schedule;
- amendments only through a timelocked protocol upgrade with the exact approved
  schedule hash;
- pause-only authority that cannot release, redirect, amend or unpause outside
  the approved process;
- fixed destination, the participation reward pool;
- zero release by default;
- no discretionary release, redirect or amend key.

It preserves the fixed 10,000,000,000 SVC cap, the 6,500,000,000 SVC
participation allocation, the no-inflation rule, and the separation of the
legacy general `RewardPool` from participation funds. It does not reinterpret
treasury-owned validator bond principal as rewards.

## Files

| File | Purpose |
|---|---|
| `README.md` | This record: scope, sources, validation, non-claims. |
| `U2-V2-DESIGN-SPECIFICATION.md` | Deliverable 1: complete U2 v2 design specification. |
| `LEGACY-REWARDPOOL-MIGRATION-PLAN.md` | Deliverable 2: separate legacy general `RewardPool` migration plan. |
| `DEPENDENCY-DECISION-REGISTER.md` | Deliverable 3: engineering choices separated from founder decisions still required. |
| `THREAT-MODEL-TEST-MATRIX.md` | Deliverable 4: threat-model-to-test matrix covering C1-C6/H1-H5, edge cases, fuzz, migration fixtures, restart/rollback and binary compatibility. |
| `FINDINGS-CLOSURE-VERDICT.md` | Deliverable 5: per-finding closure verdict, remaining risks and conditions for another fresh-context review. |
| `CHECKS.txt` | Exact safe check outputs run for this bundle. |
| `SHA256SUMS` | Checksums for this bundle. |

## Source evidence

- `docs/evidence/2026-12-13-founder-d12-option-a-policy/` — Option A policy,
  zero-release default and the Option A technical review.
- `docs/evidence/2026-12-13-founder-d12-participation-authority/` — proposal
  options and technical prerequisites.
- `docs/evidence/2026-12-13-founder-d12-upgrade-timelock-review/` — U2
  architecture review, legacy pool review and the first test matrix.
- `docs/evidence/2026-12-13-independent-d12-u2-security-review/` — independent
  review findings C1-C6, H1-H5, M1-M6 and L1-L3.
- `docs/evidence/2026-12-13-founder-monetary-policy/` — supply, fee, slashing,
  treasury-bond and dual-funding notes.
- Current code paths referenced in the specification: `node/internal/ledger/`
  (`state.go`, `tx.go`, `staking.go`, `migrate.go`, `governance.go`,
  `amount.go`), `node/internal/app/app.go`,
  `node/internal/mainnet/{auth,manifest}.go`, and `docs/UPGRADE-ROLLBACK.md`.

## What this bundle changes

- Adds this evidence bundle only.
- Updates `docs/DECISION-REGISTER.md` D12, `docs/STATUS.md` open-decision item 8
  and `docs/MAINNET-BLOCKER-REGISTER.md` F3 to reference the new specification.
- F3 remains **BLOCKED**. The seven-blocker counts remain 0 CLOSED, 6 PREPARED,
  7 BLOCKED.

No protocol or source code, schema, consensus parameter, test implementation,
genesis, production key, address, signature, release bundle, deployment, public
endpoint or launch was changed. PR #63 remains open and draft; no merge and no
retarget. The `main` ruleset remains disabled and was not modified.

## What is not approved

- Any authority identity, threshold, signer set, custodian or key-recovery
  policy.
- Any numeric schedule value: release amount, rate, per-epoch cap, epoch length,
  start, end, duration, curve parameters or total release.
- Any numeric timelock value, maximum pending lifetime, unpause delay, minimum
  epoch length or catch-up bound.
- Any activation height or activation date.
- Any legacy `RewardPool` classification policy, return or burn.
- Any D12-versus-dual-funding migration order.
- Any `TxFundRewards` deprecation, retention or return decision.
- Any implementation, test implementation, schema change, genesis, production
  key, signature, release, deployment, public endpoint or Mainnet GO.

## Validation

Safe, read-only checks are recorded in `CHECKS.txt`. Results:

- `git diff --check` — exit 0.
- `python3 scripts/check-evidence.py` — PASS, 496 verified, 4 external, 0 failed
  (final post-bundle count).
- `bash scripts/check-repo-safety.sh` — PASS, all 6 checks.
- `python3 scripts/mainnet/check_blocker_register.py` — PASS, 25/25 software
  verified; 13 non-software rows, 0 CLOSED, 6 PREPARED, 7 BLOCKED; 10 optional;
  action packages 7 blocked + 6 prepared.
- `sha256sum -c SHA256SUMS` — 7/7 OK.

**Go tests were not run: the Go toolchain is not available in this
environment.** Cargo is also unavailable. No test was implemented. The test
matrix marks every D12 test as *Specified — not executed*. Existing PR #63 CI
tests existing code, not this documentation and not an unimplemented D12 design.

## Non-claims

This is an internal design and evidence record. It is **not** a third-party
external audit. It does not approve a release, an activation, a Mainnet GO, a
production key, a signature, a deployment or any numeric or authority decision.
It does not claim any test passed. It does not close any Mainnet blocker.
