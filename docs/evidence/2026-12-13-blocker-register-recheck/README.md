# Mainnet blocker register recheck (2026-12-13)

Status: read-only verification. No merge, deployment, release, genesis,
production key, signing, governance activation, paid infrastructure or network
start occurred.

Register under test: `docs/MAINNET-BLOCKER-REGISTER.md`, SHA-256
`f967d6ac637361d5993ae116dbc7b0721a1735be0120e90855257a12c132aca0`.
Action-package evidence is in
`docs/evidence/2026-12-13-blocker-action-packages/`.

Update 2026-12-13: F1 records a partial founder decision approving the Mainnet
chain ID `svc-mainnet-1`. F1 remains BLOCKED and the 6/7 count is unchanged.
R1 is partially applied: ruleset `29397647` is active, but the required status
checks are missing and signed commits block the automation push. See
`docs/evidence/2026-12-13-founder-chain-id-decision/`.

This bundle records the current-state checks used by
`docs/MAINNET-BLOCKER-REGISTER.md`. It reuses the existing PR stack and
evidence. It does not repeat the full Go/Rust test suites; the exact-head
GitHub Actions check-runs are the test evidence.

## What was checked

| Check | Command | Result |
|---|---|---|
| Repository permissions | `GET /repos/twiptalkapp-stack/svc-network` | HTTP 200; `admin=false`, `maintain=false`, `push=true`, `triage=true`, `pull=true` |
| Classic branch protection | `GET /repos/twiptalkapp-stack/svc-network/branches/main/protection` | HTTP 403 `Resource not accessible by integration` |
| Repository rulesets | `GET /repos/twiptalkapp-stack/svc-network/rulesets` | HTTP 200, `[]` |
| Check-runs for key heads | `GET /repos/.../commits/{sha}/check-runs` | All listed heads 100% success; see `ci-check-runs.txt` |
| Workflow runs | `GET /repos/.../actions/runs` | Five current-head runs success; see `workflow-runs.txt` |
| PR stack state | `GET /repos/.../pulls/{n}` | #55 non-draft; #56-#59 and #43 draft; #55-#59 clean; #43 dirty |
| Evidence checksums | `python3 scripts/check-evidence.py` | PASS: 399 verified, 4 external, 0 failed |
| Repository safety | `bash scripts/check-repo-safety.sh` | PASS |
| Blocker register consistency | `python3 scripts/mainnet/check_blocker_register.py` | PASS: 25/25 software, 13 non-software, 10 optional; action-package IDs match |
| Testnet configuration | `grep REQUIRED_ config/testnet.toml` and `docs/NETWORKS.md` | Template only; no approved testnet parameters |

## Key current-state findings

- `main` is `302a1d0e741277706c35633ef7961db37c446154` with 19/19 successful
  check-runs.
- PR #59 current head is `ce6959649f0554bbda84922d27df8d1e004c02ea`, a
  docs-only commit after `45eeb9c7758214fbefcfe2196d9599357526a712`. The code
  tree is `282dac9`. Both heads have 19/19 successful check-runs. `ce69596` has
  five successful exact-head workflow runs: devnet `49003198668`, simulation
  `49003201226`, launch-simulation `49003204087`, ops-alerts `49003206602` and
  Windows `49003209097`.
- The fixed software denominator remains 25 and the software readiness remains
  `25 / 25 = 100.0%`. It was not recalculated against a different denominator.
- The non-software hard-blocker denominator is 13. None is closed with direct
  evidence: 6 are prepared and 7 are blocked. No composite readiness percentage
  is claimed.
- Branch protection is still not active. The automation identity has `push` but
  not `admin`, so it cannot apply the rule. Exact UI and API steps remain in
  `docs/GITHUB-BRANCH-PROTECTION.md`.
- `config/testnet.toml` is still a template with `REQUIRED_` placeholders and
  no approved chain ID, network ID, genesis file/hash or seeds. A testnet start
  is blocked; no testnet process was started and no endpoint was exposed.

## Toolchain limitation

This container has Python 3.13 but no Go or Rust toolchain. Go and Rust results
are taken from the GitHub Actions check-runs, not from a local rerun. The local
checks that could run were the Python evidence verifier, the repository safety
scan and the blocker register checker; all passed.

## Files

- `checked-at.txt` - UTC timestamp.
- `repo.json`, `repo-status.txt` - repository metadata and HTTP status.
- `branch-protection.json`, `branch-protection-status.txt` - protection probe.
- `rulesets.json`, `rulesets-status.txt` - ruleset list probe.
- `ci-check-runs.txt` - check-run conclusions for main and the PR stack heads.
- `pr-stack.json` - selected PR metadata.
- `workflow-runs.txt` - recent workflow runs.
- `evidence-checksums.txt` - output of `scripts/check-evidence.py`. This is
  generated output and is not listed in `SHA256SUMS`, because a file cannot
  contain its own checksum.
- `repo-safety.txt` - output of `scripts/check-repo-safety.sh`.
- `testnet-config-check.txt` - testnet template and placeholder check.
- `toolchain.txt` - local Python/Go/Rust availability.
- `SHA256SUMS` - checksums for this bundle.

## Non-claims

No physical host validation, external third-party audit, signed release, public
testnet operation or production key custody is claimed. No PR was merged,
closed, reopened or pushed by this work.
