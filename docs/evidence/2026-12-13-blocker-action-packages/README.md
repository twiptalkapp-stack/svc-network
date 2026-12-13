# Mainnet blocker action-package evidence (2026-12-13)

Status: planning and validation evidence only. No blocker was closed. Mainnet
remains **NO-GO**.

This bundle records the offline checks for the action packages in
`docs/MAINNET-BLOCKER-ACTION-PACKAGES.md` and the count reconciliation in
`docs/MAINNET-BLOCKER-REGISTER.md`. It was collected on the working tree based
on commit `960fea13e513b7371435ec2e3818067822894e9a`.

Draft PR: <https://github.com/twiptalkapp-stack/svc-network/pull/60>

## Checks

| Check | Command | Result |
|---|---|---|
| Register and action packages | `python3 scripts/mainnet/check_blocker_register.py` | PASS: 25/25 software; 13 non-software, 0 CLOSED, 6 PREPARED, 7 BLOCKED; 10 optional; action-package IDs match |
| Evidence checksums | `python3 scripts/check-evidence.py` | See `evidence-checksums.txt` |
| Repository safety | `bash scripts/check-repo-safety.sh` | PASS |
| Python syntax | `python3 -m py_compile scripts/mainnet/check_blocker_register.py` | PASS |
| Whitespace | `git diff --check` | Clean |
| Exact-head CI | GitHub Actions for `d810fcb` | 19/19 check-runs success; see `ci-check-runs-d810fcb.txt` |

## Count reconciliation

`6 PREPARED + 7 BLOCKED = 13` hard blockers. The register checker enforces the
status counts, the class counts and the exact action-package ID sets. See
`counts.txt` and `blocker-register-check.txt`.

F1 now records a partial founder decision: the Mainnet chain ID `svc-mainnet-1`
is approved (2026-12-13). F1 remains BLOCKED on the network ID, genesis time,
genesis file/hash, allocation addresses and custody model. The 6/7 count is
unchanged. See `docs/evidence/2026-12-13-founder-chain-id-decision/`.

R1 is partially applied: ruleset `29397647` is active, but the 16 required
status checks are missing and signed commits block the automation push. R1
remains PREPARED, not CLOSED.

## Six-validator reconciliation

`six-validator-evidence.txt` records the source lines used to classify four as
the one-fault-tolerance floor and six as a recommended drill target. Six is not
a protocol hard requirement.

## Files

- `blocker-register-check.txt` - checker output.
- `counts.txt` - count and quorum summary.
- `six-validator-evidence.txt` - source lines for the four/six reconciliation.
- `ci-check-runs-d810fcb.txt` - 19/19 check-runs and workflow run IDs.
- `repo-safety.txt` - repository safety output.
- `evidence-checksums.txt` - global evidence checksum output.
- `diff-check.txt` - whitespace check output.
- `git-status.txt` - working-tree status at collection time.
- `base-commit.txt` - commit under test.
- `SHA256SUMS` - checksums for this bundle.

## Non-claims

No physical host validation, external third-party audit, signed release, public
testnet operation, production key custody, production genesis, deployment or
launch. No merge, governance activation, paid infrastructure or public endpoint.
