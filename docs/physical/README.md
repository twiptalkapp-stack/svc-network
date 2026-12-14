# Physical validation kits

Status: prepared, not executed. No physical Windows or six-operator run is
claimed by these files. The six-operator kit is a recommended drill target, not
a protocol minimum; four validators is the one-fault-tolerance floor under the
more-than-two-thirds quorum rule. Use the founder-approved active-set size.

- `WINDOWS-10-11-VALIDATION-KIT.md` — exact Windows 10/11 setup, W1-W10
  observations, stop conditions and evidence bundle.
- `SIX-INDEPENDENT-OPERATOR-KIT.md` — roles, independence requirements,
  inventory, run sequence and acceptance criteria.
- `ATTESTATION-TEMPLATE.md` — per-operator signed statement and reviewer check.
- `../VALIDATOR-RECRUITMENT.md` — eligibility, independence screening, intake
  questionnaire and onboarding for operators who are not yet recruited.
- `../../scripts/physical/collect-windows-evidence.ps1` — read-only collector
  that never reads private key content.

Related: `../OPERATIONS-READINESS.md` (monitoring, backup, incident and release
gaps) and `../SIX-VALIDATOR-LAN-RUNBOOK.md` (topology and harness).
