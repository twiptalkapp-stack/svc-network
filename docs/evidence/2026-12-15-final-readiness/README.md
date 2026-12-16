# Final readiness report: what is closed, what is prepared, what is blocked

Date: 2026-12-15
Verdict: **NO-GO for Mainnet.** Software is complete; the 12 pre-launch
non-software gates are not.
Branch: `readiness/adv-closure-and-gate-packs` at the commit recorded in
`REPORT.json`. No merge, no production action, no founder decision was taken.

## 1. The two denominators, stated once

| Register | Denominator | Closed | Prepared | Blocked |
|---|---:|---:|---:|---:|
| Software gates S01-S25 | 25 | 25 | 0 | 0 |
| Non-software pre-launch hard gates | 12 | 0 | 5 | 7 |
| Post-launch assurance E1 | 1 | 0 | 1 | 0 |

The register holds 13 non-software rows because `E1` is tracked as post-launch;
12 of them count toward launch. No composite percentage is claimed: 25/25
software is not launch readiness.

## 2. Gate-by-gate verdict

| Gate | Verdict | Exact evidence, or exact remaining action | Owner |
|---|---|---|---|
| S01-S25 | **CLOSED** | `docs/MAINNET-GO-GATE-CHECKLIST.md`; 25/25 VERIFIED; exact-head CI green on every readiness PR | — |
| F1 | **BLOCKED** | Repo ready (placeholder rejection, public-key-only preflight, banner). Missing: network ID, genesis time, 4 addresses, custodians | Founder |
| F2 | **BLOCKED** | Repo ready, no defaults. Missing: D2-D5 values and validator identities. A2 **not safe to implement now** (`A2-DESIGN-REVIEW.md`); not required for F2 | Founder |
| F3 | **BLOCKED** | Repo ready. Missing: decision ID/authority/model, treasury policy | Founder |
| F4 | **PREPARED** | 48 monthly tranches approved; both cadences implemented and tested. Missing: the cadence word (fixed 30-day vs calendar-month UTC) | Founder |
| F5 | **BLOCKED** | `verify-authorization` implemented. Missing: signature over the frozen manifest digest | Founder |
| F6 | **BLOCKED** | `build-genesis`, `verify-genesis` implemented. Missing: signed build and authorized deployment, after F1-F5, P1, P2, E2 | Founder |
| E2 | **BLOCKED** | Reproducible packages and release record in CI. Missing: signature and a second person's rebuild comparison | Founder + verifier |
| R1 | **PREPARED** | 16 contexts fixed in `GITHUB-BRANCH-PROTECTION.md`, verified by `check-required-contexts.py`. Live ruleset `29397647` is `disabled` and has **no** `required_status_checks` rule. Missing: add the rule, set active | Repo admin |
| P1 | **PREPARED** | Adapters, watermark, drills scripted and tested. Missing: device, attestation, one rollback/backup/failover drill | Physical |
| P2 | **PREPARED** | Six-operator kit and verifier. Missing: six distinct hosts and attestations | Physical |
| O1 | **BLOCKED** | Load containment measured locally, including the one-slot-per-account nonce rule. Missing: approved testnet identity and real-host load/partition/alert-storm drills | Founder + operations |
| O2 | **BLOCKED** | Monitoring configs and runbooks. Missing: deployment with retention, a real page, one incident exercise | Operations |
| E1 | post-launch | Engage the auditor after launch | External |

## 3. ADV-003 and ADV-004

Neither is a gate. ADV-003 is the load half of O1; ADV-004 is the economic half
of F2 and P2.

- **ADV-003** now has a measurement rather than a gap. 1,100-transfer burst,
  21,400 sustained requests, 12 blocks committed, over-size input refused,
  memory bounded, mempool drained. The decisive finding is structural: `CheckTx`
  requires the exact next nonce, so one account holds one mempool slot, and
  filling 1,000 slots needs 1,000 funded identities. Real infrastructure is
  still untested.
- **ADV-004** has no repository half left. Six exploit scenarios are covered by
  named tests. `scripts/mainnet/quorum_cost.py` computes 1/3 and 2/3 costs from
  approved values; `docs/F2-QUORUM-COST-WORKSHEET.md` is blank by design until
  F2 numbers exist.

## 4. What this session fixed

1. Register section 0 called 13 the denominator while section 1 counted 12; the
   register is the highest-precedence document, so the error propagated. Fixed,
   with a checker guard and tests.
2. `cometbft_child_pid` matched the `svc-node` parent, so C9/C16 stopped the
   wrong process and every cometbft memory reading was the parent's.
3. C17 measured `broadcast_tx_async` "acceptance", which returns before
   `CheckTx`; it reported 1,100 accepted while 13 committed. Now sync, with an
   assertion that every admitted transfer commits.
4. The R1 pack invented a 19-name candidate list and left selection ambiguous.
   The repository fixes 16; the pack now cites them and records that the ruleset
   lacks the rule entirely.
5. The F4 pack conflated the approved 48-tranche allocation with the open
   cadence choice.
6. The F1 pack named a command that does not exist
   (`svc-node mainnet allocation-preflight`).
7. `svc-node mainnet` subcommands, the ruleset payload and the live ruleset were
   checked against the documents rather than trusted.

## 5. One action list, in dependency order

1. **Founder, minutes:** record the F4 cadence; record the F3 decision identity,
   authority and treasury policy.
2. **Founder, hours:** fill F1 network ID, genesis time, four addresses and
   custodians; run `svc-node mainnet verify` and `svc-wallet allocation-preflight`.
3. **Founder, days:** F2 numbers and validator identities. Decide whether A2 is
   wanted at all; if yes, its design preconditions come first.
4. **Operations, days:** stand up the approved testnet (O1) and run the load,
   partition and alert-storm drills; deploy O2 monitoring with retention and page
   a human once.
5. **Physical, days:** P2 six independent operators on six hosts; P1 device
   attestation and one drill.
6. **Founder + verifier:** E2 signature and independent rebuild comparison.
7. **Repo admin:** add the `required_status_checks` rule with the 16 contexts and
   set the ruleset to `active`.
8. **Founder, last:** F5 authorization over the frozen manifest digest, then F6
   build and deploy.

## 6. What is impossible here

Production genesis, keys, seed phrases or signing; deployment or activation;
fund movement; operator recruitment; public announcements; ruleset changes;
external audit; real hardware or networks. Simulation is never presented as
closure.
