# Windows tier and strict tiers: exact-head evidence

Status: `REPO` evidence. Nothing here closes a gate.

## What this records

Two claims that were previously unverified at an exact head:

1. The Windows-specific jobs really run on a `windows-latest` runner, and they
   assert the installer lifecycle and a hard-kill recovery.
2. The strict slow tiers really run at the PR head, not only locally.

`checks.txt` holds the raw API-derived identifiers: run IDs, job IDs, runner
labels, artifact IDs, artifact digests and the SHA-256 of every file inside the
downloaded artifacts.

## The three Windows jobs

| Claim | Where it ran | Step | Evidence |
|---|---|---|---|
| Windows installer lifecycle, including uninstall and uninstall idempotency | run 49315082763, job 151742966622, runner label `windows-latest` | 7 Windows installer tests | step success; PR #95 head 7d6c34f |
| Windows consensus-node runtime, including hard-kill recovery | same job | 8 Windows consensus-node runtime smoke | `windows-smoke.json` `recovered_after_hard_kill: true`, `height_before_kill`, `height_after_recovery` |
| Windows-tier simulation scenario | same job | 9 Run the Windows-tier simulation scenario | `svc-simulation-matrix-windows` `results.json`: `S14-package-lifecycle-windows` `passed` |

Before this campaign the Windows tier existed as a local-only scenario and the
smoke test did not restart after a kill. Both are now asserted in CI on
`windows-latest`.

## Linux lifecycle coverage

The Linux lifecycle is covered twice:

- `S13-package-lifecycle-linux` in the slow matrix, which installs into a
  private prefix, runs the binaries, and uninstalls. Passed in run 49315082763
  job 151743855280 and locally at the same head.
- The `Linux and Windows laptop packages` job builds the real artifacts and runs
  `verify-package.sh` on both the Linux tarball and the Windows zip manifest
  (job 151741154692, steps 5 and 6).

The Windows zip is *verified* on Linux and *executed* only on Windows. The
distinction matters: a manifest check is not a lifecycle test.

## The strict tiers at the PR head

| Job | Run | Result |
|---|---|---|
| Mainnet-like simulation matrix (slow tier, strict) | 49315082763 / 151743855280 | success, S11, S12, S13 passed |
| Adversarial security exercise (slow tier, strict) | 49315082763 / 151743855292 | success, 15 passed, 0 failed |
| Combined readiness verdict | 49315082763 / 151747609741 | `mainnet_ready: false`, `repo_failures: 0`, `launch_blockers: 3` |

The strict tiers are `workflow_dispatch` only, so they do not appear on a
`pull_request` run. The dispatch run above was made against the PR head ref, so
the result belongs to the exact head that was merged.

## Defect found and fixed

The Windows runner wrote `SHA256SUMS` with backslashes, so the manifest failed
to verify anywhere except Windows. PR #97 fixes the writer and makes
`check-evidence.py` reject a backslash entry instead of reporting a missing
file.

## Non-claims

- One Windows runner and one Linux host, both disposable.
- Ephemeral validator keys, synthetic balances, `svc-local-*` chain IDs.
- No independent operator, no cross-site network, no audit, no custody, no
  founder signature.
- A passing run here does not close P2, O1, E1, E2 or any F item.
