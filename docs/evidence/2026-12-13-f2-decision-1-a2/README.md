# F2 Decision 1 = A2 — evidence bundle

Status: **POLICY DECISION RECORDED; INTERNAL DESIGN REVIEW COMPLETE; A2 NOT SAFE
TO IMPLEMENT NOW; F2 REMAINS BLOCKED.**

This bundle records:

1. The founder's 2026-12-13 Decision 1 = A2 as policy only (`DECISION.md`).
2. Two internal fresh-context, read-only design reviews of A2 against the code
   at `b25247b80cbf3925bc25e59a393c67dbe66ae21f`.
3. The implementation-requirements proposal, tests, risks and preconditions
   (`A2-DESIGN-REVIEW.md`).
4. The next numeric decision (initial validator count and self-bond budget) with
   verified arithmetic (`next-decision-2.md`).
5. Local test, repository-safety and evidence-check outputs.

## Decision

- **Decision ID:** `F2-D1-A2-2026-12-13`
- **Decision:** F2 Decision 1 = A2, treasury-funded and treasury-owned initial
  validator self-bonds.
- **Scope:** policy only. No implementation, numeric value, validator identity,
  key, address, genesis, signature, deployment or launch is approved.
- **Unchanged:** chain ID `svc-mainnet-1`; allocations 500M treasury, 2.5B
  founder, 500M other founders, 6.5B participation; 10B maximum supply.

## Review outcome

Both internal reviewers concluded that A2 is **not safe to implement now** and
is conditionally implementable only after the preconditions in
`A2-DESIGN-REVIEW.md`. The reviews are internal; they are **not an external
audit** and do not satisfy E2.

The highest-priority blockers are:

1. Treasury is a single ed25519 account; the intended 2-of-3 custody is
   off-chain. A compromised key can unbond all treasury bonds and remove the
   active set immediately.
2. The operator has no principal at risk; slashing hits treasury only.
3. The operator-keyed unbond/refund/reward/unjail paths must change atomically
   with the owner field. Adding only an owner field would let the operator
   capture treasury principal.
4. Schema/migration, manifest owner fields, ledger-level operator uniqueness,
   signing-domain binding, slashing destination and reward-pool tranching are
   undesigned or unimplemented.

## Files

| File | Purpose |
|---|---|
| `DECISION.md` | Founder policy decision record. |
| `reviewer-a-internal.md` | Reviewer A full output; truncated at section 4.5 by the output limit. |
| `reviewer-b-internal.md` | Reviewer B full output; verifies Reviewer A and completes the implementation requirements. |
| `A2-DESIGN-REVIEW.md` | Synthesis: findings, required protocol changes, tests, risks, preconditions, verdict. |
| `next-decision-2.md` | Next founder decision: four or six initial validators and the self-bond budget, with verified arithmetic. |
| `go-test-all.txt` | `go test ./... -count=1`. |
| `go-test-race.txt` | `go test ./... -race -count=1`. |
| `go-test-staking.txt` | Staking/slashing/unbonding/downtime/reward tests. |
| `go-test-mainnet.txt` | `go test ./internal/mainnet -count=1`. |
| `go-vet.txt` | `go vet ./...` (empty output means pass). |
| `f2-decision2-output.txt` | Temporary Decision 2 arithmetic test output. |
| `go-version.txt` | Go toolchain version used. |
| `repo-safety.txt` | `scripts/check-repo-safety.sh` output. |
| `check-evidence.txt` | `scripts/check-evidence.py` output. |
| `blocker-check.txt` | `scripts/mainnet/check_blocker_register.py` output. |
| `diff-check.txt` | `git diff --check` output. |
| `SHA256SUMS` | Checksums for this bundle. |

## Tests run

- `go vet ./...` — pass.
- `go test ./... -count=1` — pass.
- `go test ./... -race -count=1` — pass.
- `go test ./internal/ledger -run 'Staking|Slashing|Unbonding|Downtime|Reward' -count=1` — pass.
- `go test ./internal/mainnet -count=1` — pass.
- `bash scripts/check-repo-safety.sh` — pass.
- `python3 scripts/check-evidence.py` — pass.
- `python3 scripts/mainnet/check_blocker_register.py` — pass.
- `git diff --check` — pass.

No A2 implementation tests exist because implementation is not authorized. The
test names in `A2-DESIGN-REVIEW.md` are required future tests, not executed
tests.

## Non-claims

No production key, seed, address, genesis, signature, deployment, endpoint or
network was created or activated. No consensus parameter or address encoding was
changed. No external audit was performed. No PR was merged or retargeted.
