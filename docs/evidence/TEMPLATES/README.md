# Evidence templates

Two templates cover every open gate:

- `DECISION.md` for F1, F2, F3, F4, F5, F6 and E2, where a person records
  approved values and someone verifies them.
- `OPERATIONS-DRILL.md` for P1, P2, O1 and O2, where a person runs a drill on
  real hardware or a real network and records what happened.

Both are deliberately short. `scripts/check-evidence.py` requires a
`SHA256SUMS` in each evidence directory, so generate one after filling the file.
