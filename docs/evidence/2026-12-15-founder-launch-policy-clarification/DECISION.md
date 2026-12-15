# Founder launch-policy clarification (2026-12-15)

| Field | Value |
|---|---|
| Decision ID | `F-POLICY-2026-12-15-LAUNCH` |
| Class | `FOUNDER-AUTH` (statement received in the campaign session; no signature artifact) |
| Scope | audit gate classification, launch evidence basis, blocker-management rules |
| Supersedes | nothing; it narrows A9/E1 as described below |

## Statement, as received

1. Launch is the current objective. Weekly reviews are not a pacing mechanism and
   are not a prerequisite; blockers are worked in parallel and surfaced as soon
   as they close or stall.
2. A traditional external audit, endorsement, certification or marketing
   assurance is **not** a universal pre-launch prerequisite. SVC's objective is
   a functioning, transparent, independently verifiable chain that users and
   independent technical reviewers can inspect after launch and judge for
   themselves.
3. Any specific unresolved critical defect, or an essential control that is not
   verified, remains a hard blocker. The audit classification must not be used
   to waive one.
4. Internal engineering and test evidence is the basis of the launch decision,
   provided it is inventoried with its scope, environment, commit/build, result
   and limitations.
5. Every launch-critical blocker must carry a requirement, severity, accountable
   owner or `UNASSIGNED` with an assignment deadline, deliverable, objective
   closure test, dependency, evidence location, target date and escalation rule.
   No open-ended "in progress".
6. Hard gates are not reclassified to accelerate launch.

## What this changes in the register

| Item | Before | After |
|---|---|---|
| `E1` / `A9` independent third-party audit | `A` (pre-launch), action package `PREPARED` | `POST-LAUNCH` optional assurance; removed from the pre-launch denominator, still tracked with a target date |
| `E2` / `A11` signed release bundle and artifact verification | `A` | unchanged `A`: reproducible build, published SHA-256 and SBOM, and a signed bundle remain hard |
| every other gate | unchanged | unchanged; `docs/launch-blockers-baseline.txt` fails the checker if any of them is downgraded |

## What it does not change

No tokenomics value, no protocol identity, no numeric staking, reward or release
parameter, no custody choice and no activation authorization. Those remain
founder decisions in `docs/DECISION-REGISTER.md`.
