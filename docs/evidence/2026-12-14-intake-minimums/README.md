# Intake record enforces documented minimums and two drill windows

Date: 2026-12-14. Branch: `fix/intake-minimums-2026-12-14`.
Evidence class: `REPO`.

## Gap

`docs/LAPTOP-VALIDATOR.md` documents the per-validator minimum: 2 CPU cores,
2 GB RAM, 10 GB free disk. The intake record did not capture CPU cores at all,
and the checker accepted any positive integer for memory and disk, so a host
with 1 GB RAM and 1 GB free disk was a valid candidate.

The questionnaire also asked for "which windows can you attend", and the
checker only required the list to be non-empty. A single window cannot host both
the restart drill and the partition/rejoin drill, so one window was accepted for
work the runbook schedules as two.

## Fix

- `host.cpu_cores` is a required field.
- `cpu_cores < 2`, `mem_gb < 2` and `disk_free_gb < 10` are errors that name the
  documented minimum.
- `drills.available_windows` needs at least two usable, distinct windows.
- `schema_version` is now 2. A v1 record is refused rather than reinterpreted,
  because v1 has no CPU field and a missing field would otherwise read as zero.

The example record, the questionnaire table and the eligibility table in
`docs/VALIDATOR-RECRUITMENT.md` were updated together.

## Tests

Four cases added (20 total on this branch, before the privacy tests from #88
land):

| Case | Expectation |
|---|---|
| `cpu_cores: 1`, `mem_gb: 1`, `disk_free_gb: 9` | rejected with the minimum named |
| `cpu_cores: 2`, `mem_gb: 2`, `disk_free_gb: 10` | accepted (boundary) |
| one drill window | rejected |
| the same window twice | rejected |

Removing the minimum check fails the first case; removing both window rules
fails the last two (`checks.txt`).

## Non-claims

`REPO` evidence. These are the package's own documented minimums, not new
protocol parameters. A declaration is still a declaration: the harness verifies
what it can at preflight, and a host that lies about its memory is a human
judgement recorded in the reviewer's notes.
