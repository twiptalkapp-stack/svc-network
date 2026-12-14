# The strict tiers now run on a pull request head

Date: 2026-12-14
Evidence class: `REPO`
Gates: F2, F6, O1 (verification coverage, not gate closure)

## The gap

`devnet.yml` gates the slow simulation matrix and the full adversarial set on
`if: github.event_name == 'workflow_dispatch'`. Every pull request therefore
reports those two checks as `skipped`, and the merges recorded in entries
1.44-1.48 of the campaign register happened with the strict tiers unrun in CI.
The only strict evidence was a dispatch run at whatever head happened to be
current, which is not the reviewed head.

A reviewer could not ask CI to run them for a specific pull request without
pushing to a readiness branch first.

## The change

`.github/workflows/strict-tiers.yml`:

- triggers on `pull_request: types: [labeled]`;
- each job requires `github.event.label.name == 'strict-tiers'` and
  `head.repo.full_name == github.repository`, so a fork cannot trigger it;
- checks out `github.event.pull_request.head.sha`, so the run belongs to the
  reviewed head and not to the merge commit;
- runs `scripts/sim/matrix.py --tier slow --strict` and
  `scripts/sim/adversarial.py --tier all --strict --jobs 1`, uploading
  `svc-simulation-matrix-slow-label` and `svc-adversarial-security-slow-label`;
- a summary job records both results in the step summary with the head SHA.

The label is opt-in. The sixteen expected check-runs are unchanged, and the
combined readiness verdict stays on `workflow_dispatch` because it needs the
Windows tier from the same run.

## Live run

The label was added to PR #109 and the workflow ran on its head.

| Item | Value |
|---|---|
| Run | `49368016491` |
| Event | `pull_request` (label `strict-tiers`) |
| Head | `c10e47acf6b2af0dd84cab0ac6836b4988af093f` |
| Window | 2026-12-14T19:04:40Z to 19:09:54Z |
| Simulation matrix job | `151932922024`, success, `{"passed": 3}` |
| Adversarial job | `151932922682`, success, `{"failed": 0, "passed": 15, "launch_blockers": 3}` |
| Summary job | `151936694476`, success |
| Artifacts | `svc-simulation-matrix-slow-label` (`16796343913`), `svc-adversarial-security-slow-label` (`16797468883`) |

Job log excerpts:

```
== S11-multinode-consensus-and-failure-injection (O1)
   passed
   - local devnet C1-C16: passed
== S12-launch-and-founder-failover (O1)
   passed
   - launch simulation: passed
== S13-package-lifecycle-linux (O1)
   passed
   - linux package lifecycle: passed
{"passed": 3}
```

```
{"failed": 0, "passed": 15, "launch_blockers": 3}
```

## What this does not prove

- A green strict run is `REPO` evidence for one head. It is not a dispatch run,
  not the combined readiness verdict, and not operator, audit, custody or
  founder evidence.
- The label does not make the tiers a required check. A pull request can still
  be merged without it; the difference is that the run is now available on the
  head under review.
- `launch_blockers: 3` is the adversarial suite reporting the three `REAL-WORLD`
  blockers it cannot close, not a new defect.
- No blocker changed state and no gate closed.
