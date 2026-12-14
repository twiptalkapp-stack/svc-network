# The strict tiers and the package hashes at readiness head `a973381`

Date: 2026-12-14
Evidence class: `REPO`
Gates touched: none. This records verification coverage and a reproducibility
defect, not gate closure.

## Head under test

`readiness/f1-f2-ci-2026-12-13` at `a973381` (the merge of PR #114). `main`
stayed at `302a1d0e741277706c35633ef7961db37c446154` and was not touched.

## Strict run

Workflow `devnet.yml`, `workflow_dispatch` on the readiness branch, run
[`49400308259`](https://github.com/twiptalkapp-stack/svc-network/actions/runs/49400308259).
All 20 jobs succeeded, including the three that a pull request reports as
`skipped`:

| Job | Conclusion |
|---|---|
| Mainnet-like simulation matrix (slow tier, strict) | success |
| Adversarial security exercise (slow tier, strict) | success |
| Combined readiness verdict (matrix + adversarial) | success |

The combined verdict artifact (`svc-readiness-verdict`, artifact
`16814335146`) reported:

```json
{"mainnet_ready": false,
 "matrix": {"passed": 4},
 "windows_package": [{"id": "S14-package-lifecycle-windows", "status": "passed"}],
 "windows_matrix": {"scenarios": 1, "passed": 1},
 "adversarial": {"passed": 15, "failed": 0, "not_a_pass": 0},
 "repo_failures": [],
 "launch_blockers": ["ADV-003", "ADV-004", "ADV-005"]}
```

`mainnet_ready: false` is the correct value: the three launch blockers are
`REAL-WORLD` items (a load test on real infrastructure, real validators plus an
independent review of the staking economics, external audit and independent
verifier). A repository change cannot close them.

This run also settles the earlier open item "let `readiness_verdict.py` ingest
the Windows matrix artifact": `windows_package` is populated and
`--require-windows` is wired into both the fast and the slow verdict jobs.

## Package hashes at the same commit

Two CI runs built the same commit: push run `49398200312` and dispatch run
`49400308259`. Both published `svc-devnet-linux-x64` and
`svc-devnet-windows-x64`.

| Artifact | Run `49398200312` | Run `49400308259` | Verdict |
|---|---|---|---|
| `svc-devnet-0.1.0-linux-x64.tar.gz` | `41f4857497e66b0b8cea88f76628c94de1621d177b0946a95481b3e71baa168c` | same | reproducible across runs |
| `svc-devnet-0.1.0-windows-x64.zip` | `fa383331a5f493278ef68fe5c9529c7ccce2287f907054f12615831ed5090488` | `47cf1566212fdaa60d8cd5379772b2b307dbe3f82adf58471fb7ba7f0410618a` | **not reproducible** |

Inside the Windows archive `svc-node.exe` and `cometbft.exe` were byte
identical. Two entries differed:

- `bin/svc-validator.exe`, 24 bytes: the PE COFF `TimeDateStamp` (the link
  clock, `21:36:18` vs `21:46:46`) and the 16-byte `RSDS` PDB GUID.
- `MANIFEST.sha256`, because it hashes the binary above.

The zip container was build-dependent as well: `Compress-Archive` records each
file's real mtime, so identical inputs could not produce an identical archive.

Local control: `scripts/package-devnet.sh` run twice on this tree produced
`92d014b37da1688b675269acb8930fa9ec695a2f33ff30a662183572dfd6d819` both times,
so the Linux path is deterministic within one environment as well as across the
two CI runs. The local hash differs from the CI value because the local Go
toolchain and `cometbft` build differ; a byte comparison is only meaningful
between builds made with the same pinned toolchain, which is what the CI job
now does.

## Follow-up

PR #116 links the supervisor with `/Brepro`, stamps every zip entry at the
fixed `SOURCE_DATE_EPOCH`, writes the archive through
`System.IO.Compression`, and adds fail-closed CI steps that rebuild the
supervisor and the package and compare the hashes. Until that lands with a
green run, the Windows package is not reproducible and the claim in
`scripts/package-devnet.ps1` is unverified.

## Resolution

PR #116 head `b369842` ran the new comparisons on `windows-latest` (run
`49402849903`, job `Windows x64 build, tests and package`):

- `Verify the supervisor binary is reproducible`: the supervisor rebuilt into a
  second target directory with `/Brepro` is byte-identical.
- `Verify the package is reproducible`: both packaging runs produced
  `babbe036a979841c0eec45028880aa900a849e25cfd6a237fef28b378d91353c` for
  `svc-devnet-0.1.0-windows-x64.zip`.

The same run also shows an honest identity detail worth knowing when reading a
package: `BUILD-INFO.txt` records `cometbft_module=v0.38.27` next to
`cometbft_binary_version=0.38.26`, because the CometBFT v0.38.27 binary
self-reports the older constant. The package records both rather than pretending
they match.

## What this bundle does not establish

- No independent verifier or external audit (`REAL-WORLD`).
- No signed release, release key or published checksum channel; `E2` stays
  BLOCKED.
- No founder parameter, custody or activation authorization (`FOUNDER-AUTH`).
- No public network behaviour: none is running.
