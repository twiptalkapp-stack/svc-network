# Independent D12 U2 security review (2026-12-13)

Status: **INDEPENDENT INTERNAL REVIEW — NO-GO FOR DESIGN READINESS.**
**NO IMPLEMENTATION AUTHORIZED. MAINNET REMAINS NO-GO.**

This bundle records a fresh-context, read-only independent security review of
the proposed D12 U2 `ParticipationSchedulePlan` and the legacy `RewardPool`
migration. It is a new reviewer task, not the design author context. It is an
independent internal review, **not** a third-party external audit.

## Reviewed artifacts

- **Code head:** `236cb8886b29c21395cc600b60b0384bad802b5d`
  (`readiness/f1-f2-ci-2026-12-13`, PR #63 head). The reviewed commit is
  documentation/evidence-only; it changes no protocol code, schema, consensus
  parameter, genesis, key, signature, deployment or release state.
- **Design evidence:**
  - `docs/evidence/2026-12-13-founder-d12-upgrade-timelock-review/`
  - `docs/evidence/2026-12-13-founder-d12-option-a-policy/`
  - Prior context in `docs/evidence/2026-12-13-founder-d12-participation-authority/`
    and `docs/evidence/2026-12-13-founder-monetary-policy/`.

## Files

| File | Purpose |
|---|---|
| `REPORT-236cb88.md` | Full independent review: verdict, code-claim verification, findings C1-C6/H1-H5/M1-M6/L1-L3, threat-model assessment, authority/state-machine/accounting/migration/adoption analysis, U2 sufficiency, founder decisions and GO/NO-GO conditions. |
| `CHECKS.txt` | Exact safe check outputs. |
| `REVIEWED-HEAD.txt` | Reviewed commit, PR #63 metadata and CI check results. |
| `SHA256SUMS` | Checksums for this bundle. |

## Verdict

**NO-GO for design readiness as written.** The U2 narrow on-chain schedule plan
is the right architecture and should be retained. It is not implementation-ready
and is not sufficient to enforce the founder-approved Option A policy without a
v2 specification. The legacy `RewardPool` L1 freeze/isolate strategy is
directionally sound but also not implementation-ready.

**GO/NO-GO summary**

| Question | Verdict |
|---|---|
| U2 design readiness | **NO-GO** |
| Implementation authorization | **NO-GO** |
| Legacy migration implementation | **NO-GO** |
| Mainnet / activation | **NO-GO** |
| Continue design work on U2 | **GO** |
| U1 operational fallback | **Conditional only; not protocol-enforced** |
| PR #63 | **Keep open and draft; no merge** |
| External audit | **Required before activation; not engaged** |

## Blocking findings

| ID | Severity | Finding |
|---|---|---|
| C1 | Critical | Canonical schedule plan/hash is underspecified; hash-only state cannot enforce the schedule. |
| C2 | Critical | "Threshold authority" is not protocol-enforced; founder approval is not bound on-chain. |
| C3 | Critical | Accounting can double count `locked`/`reserved`, `distributed`/`liquid`, or a legacy alias. |
| C4 | Critical | Proposal/cancel/activation state machine has block-ordering, backdating, overflow and unpause gaps. |
| C5 | Critical | Hard-fork compatibility and node-operator adoption are not designed. |
| C6 | Critical | Legacy classification evidence and schema version chain are underspecified. |
| H1 | High | No minimum timelock, maximum pending lifetime or expiry. |
| H2 | High | Pause/unpause and emergency behavior are incomplete; unpause authority/state undefined. |
| H3 | High | Unbounded catch-up and panic paths can halt the chain. |
| H4 | High | Rollback/restart/finality and app-state crash consistency are not addressed. |
| H5 | High | Legacy `TxFundRewards`/distribution semantics are ambiguous. |

The full list, concrete attack scenarios and mitigations are in
`REPORT-236cb88.md`.

## What the review preserves

The review does not weaken and explicitly preserves:

- zero release remains the default;
- destination is fixed to the participation reward pool;
- the schedule is deterministic and bounded by epoch and cumulative caps;
- amendments only through a timelocked protocol upgrade with an exact approved
  schedule hash;
- the pause authority is stop-only and cannot release, redirect or amend;
- the legacy pool is never reclassified as participation;
- no discretionary administrator release key;
- the fixed 10B cap and 6.5B participation allocation.

## Validation

Read-only checks run:

```text
git diff --check
python3 scripts/check-evidence.py
bash scripts/check-repo-safety.sh
python3 scripts/mainnet/check_blocker_register.py
sha256sum -c docs/evidence/2026-12-13-founder-d12-upgrade-timelock-review/SHA256SUMS
sha256sum -c docs/evidence/2026-12-13-founder-d12-option-a-policy/SHA256SUMS
```

Results:

- `git diff --check`: exit 0.
- `check-evidence.py`: PASS, 485 verified at review time; 489 after this
  bundle's four checksums were added; 4 external, 0 failed.
- `check-repo-safety.sh`: PASS, all 6 checks.
- `check_blocker_register.py`: PASS, 25/25 software verified; 13 non-software
  rows, 0 CLOSED, 6 PREPARED, 7 BLOCKED; 10 optional; action packages 7 blocked
  + 6 prepared.
- D12 upgrade-timelock `SHA256SUMS`: 4/4 OK.
- D12 Option A `SHA256SUMS`: 3/3 OK.

**Go tests were not run locally: the Go toolchain is not available in this
environment.** PR #63 CI reports "Unit tests (Go and Rust)" passing at the
reviewed head, but that tests existing code, not the unimplemented D12 design.
There is no D12 implementation to test.

PR #63 was observed as **OPEN**, **draft**, head `236cb88`, base `5491887`,
mergeable `CLEAN`, `mergedAt` null. All 14 reported CI checks pass at the
reviewed head. This review did not merge, close or mark the PR ready.

## What changed

- Added this evidence bundle. No protocol code, schema, consensus parameter,
  test, genesis, production key, signature, deployment, release activation or
  numeric schedule parameter was changed.
- No authority identity, threshold, custodian, migration classification policy,
  numeric schedule value or activation date is approved.
- PR #63 remains open and draft; no merge; no Mainnet GO.

## Non-claims

This is an independent internal review, not a third-party external audit. It
does not approve a Mainnet GO, a release, an external audit result, or any
production key/signature/deployment. The reviewed head is documentation-only;
the code references describe current behavior, not a D12 implementation.
