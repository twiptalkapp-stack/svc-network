# Mainnet readiness: GO / NO-GO assessment

Date: 2026-12-14
Readiness head: `readiness/f1-f2-ci-2026-12-13` at `6049ab6`
(after PR #115; the strict run below was recorded at its parent `a973381`)
`main`: `302a1d0e741277706c35633ef7961db37c446154`, untouched
Verdict: **NO-GO for Mainnet activation**

This report consolidates the state that already exists in
`docs/MAINNET-BLOCKER-REGISTER.md` (authoritative),
`docs/MAINNET-GO-GATE-CHECKLIST.md` and
`docs/evidence/2026-12-13-readiness-campaign/CAMPAIGN-REGISTER.md`. Where this
page and the register disagree, the register wins.

## 1. The two separate denominators

| Register | Denominator | Closed with evidence | Readiness |
|---|---:|---:|---:|
| Software launch-minimum gates S01-S25 | 25 | 25 | 100.0% |
| Non-software hard blockers F/R/P/E/O | 13 | 0 | 0.0% |

There is no composite percentage. Software readiness does not move the
non-software fraction, and no simulation, CI run or repository change can close
a non-software item.

## 2. What the software fraction rests on at this head

- `devnet.yml` `workflow_dispatch` run
  [`49400308259`](https://github.com/twiptalkapp-stack/svc-network/actions/runs/49400308259)
  at `a973381`: 20/20 jobs success, including the slow-tier matrix, the strict
  adversarial set and the combined verdict.
- Combined verdict artifact `16814335146`: `mainnet_ready: false`, matrix
  4 passed, adversarial 15 passed / 0 failed, `repo_failures: []`, blockers
  `ADV-003`, `ADV-004`, `ADV-005` (all `REAL-WORLD`).
- PR #115 at head `cb3a255`, merged as `6049ab6`: `start` and
  `start --check-only` now refuse a mainnet `config.toml` whose commit timeout
  is below the 1s floor, so the constraint no longer exists only at `init`.
- `docs/evidence/2026-12-14-strict-run-and-package-hashes/`: the strict run
  and the cross-run package hashes, including the Windows reproducibility
  defect that PR #116 fixes.

## 3. The non-software fraction: 0 of 13 closed

| ID | Class | State | What would close it |
|---|---|---|---|
| F1 | Founder | BLOCKED | Actual allocation addresses and custodians, 2-of-3 validation, network ID, genesis time and hash |
| F2 | Founder | BLOCKED | D2-D5 numeric parameters, validator identities, operator separation, A2 authorization |
| F3 | Founder | BLOCKED | Governance decision ID/authority/model, treasury and participation spending policy |
| F4 | Founder | PREPARED | Vesting month rule selection (fixed 30-day vs calendar-month UTC) |
| F5 | Founder | BLOCKED | Founder trust set, threshold, signed activation authorization |
| F6 | Founder | BLOCKED | Explicit Mainnet GO, frozen manifest digest, production genesis, signed release, deployment authorization |
| R1 | Repository admin | PREPARED | Ruleset `29397647` re-enabled with the 16 required contexts |
| P1 | Physical | PREPARED | HSM/TPM/KMS or remote signer with attestation and anti-rollback proof |
| P2 | Physical | PREPARED | Four or more independent physical validators with drill records |
| E1 | External | PREPARED | Commissioned audit with no open Critical/High |
| E2 | External | BLOCKED | Release trust keys, signed bundle, independent verifier |
| O1 | Operations | BLOCKED | Approved public testnet with independent operators and drills |
| O2 | Operations | PREPARED | Production monitoring, paging, on-call and an incident exercise |

Each row's acceptance criteria, owner and prerequisite are in
`docs/MAINNET-BLOCKER-REGISTER.md` section 3 and
`docs/MAINNET-BLOCKER-ACTION-PACKAGES.md`.

## 4. Founder inputs that unblock the most work

The complete list with manifest fields, accepted formats and the command that
proves each value is accepted is `docs/LAUNCH-INPUTS-REQUIRED.md`. In order of
leverage:

1. Four allocation addresses plus the custody record (F1) — unblocks the
   manifest, the allocation preflight binding and the genesis build.
2. Network ID, genesis time and the vesting month rule (F1, F4) — unblocks a
   frozen manifest digest.
3. D2-D5 staking numbers and the validator identities (F2) — unblocks staking
   genesis validation with four or more operators.
4. Founder trust set and threshold (F5) — unblocks a real
   `verify-authorization` run.
5. Release trust keys and an independent verifier (E2) — unblocks a signed,
   independently verified release.
6. Mainnet GO over the frozen digest (F6) — the only step that can authorize a
   production genesis.

## 5. Why this is not a GO

- 0 of 13 non-software hard blockers are closed with direct evidence.
- No independent validator, operator, auditor or verifier exists.
- No production key, genesis, signature, release or deployment exists, and none
  may be created without F6.
- The combined verdict reports `mainnet_ready: false` by construction: three of
  its own blocker IDs are `REAL-WORLD` items.

A local devnet, a CI run, a simulation or an internal fresh-context review is
`REPO` evidence. None of them is `REAL-WORLD` or `FOUNDER-AUTH` evidence, and
none is represented as such here.

## 6. What repository work can still do

- Keep the fail-closed checks honest: the strict tiers, the combined verdict,
  the package reproducibility comparisons and the start-time guards.
- Keep the verification tooling reproducible so an independent verifier has
  something deterministic to check.
- Keep the operator documents accurate so the founder and the operators are not
  blocked on missing procedure when their inputs arrive.

That is preparation. It is not launch readiness.
