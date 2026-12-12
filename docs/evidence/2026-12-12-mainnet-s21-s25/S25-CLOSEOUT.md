# S25 closeout — Mainnet GO gate

Date: 2026-12-12
Final code head: `282dac943f4387828863bb52e0b0a9343e7c9f8e`
Pushed exact head: `45eeb9c7758214fbefcfe2196d9599357526a712`
Branch: `followup/initchain-binding` (PR #59, stacked on PR #58)
Verdict: **MAINNET NO-GO**

## Gate result

| Gate | Result | Evidence |
|---|---|---|
| S21 mainnet runnable profile / start path | VERIFIED | `786e14c`, `282dac9`; exact-head CI `45eeb9c` devnet/simulation/launch/ops/Windows passed |
| S22 deterministic verifiable genesis builder | VERIFIED | `786e14c`; `mainnet build-genesis` plus SHA-256 sidecar; exact-head CI `45eeb9c` passed |
| S23 fee / spam-resistance enforcement | VERIFIED | `786e14c`; fee policy, treasury credit, claim withholding; exact-head CI `45eeb9c` passed |
| S24 consensus-parameter binding | VERIFIED | `786e14c`; digest, genesis and start binding; exact-head CI `45eeb9c` passed |
| S25 evidence and independent review | VERIFIED | This directory; exact-head CI `45eeb9c`; `REVIEW-786e14c.md`, `REVIEW-bbbac5c.md`, `REVIEW-282dac9.md`; `logs/`, `sim/` |

Fixed-denominator counts in `docs/MAINNET-GO-GATE-CHECKLIST.md`:

- VERIFIED: 25 of 25 (100.0%)
- IMPLEMENTED but not exact-head-CI verified: 0
- INCOMPLETE: 0
- Exact-head CI: 1 of 1

## Independent review

The reviewers used fresh contexts, were instructed not to edit the worktree,
and wrote actual report files:

| Head | Verdict | Report |
|---|---|---|
| `786e14c` | APPROVE with Low follow-ups | `REVIEW-786e14c.md` |
| `bbbac5c` | APPROVE | `REVIEW-bbbac5c.md` |
| `282dac9` | APPROVE; test/comment-only | `REVIEW-282dac9.md` |

The earlier PR #58 review history is unchanged: `00a6ce1` REQUEST CHANGES,
`53bbe97` APPROVE, `a7f77e5` APPROVE. These are independent software reviews,
not a signed third-party audit.

## Exact-head CI / simulation

The pushed exact head `45eeb9c` has remote GitHub Actions coverage. The code tree
is identical to `282dac9`; only the final docs/evidence commit differs.

| Workflow | Run ID | Result |
|---|---|---|
| devnet | `49001974157` | success; 13 jobs, including safety/evidence, unit, audit, devnet, custody drill, incident drill, packages |
| simulation | `49001976307` | success; race, deterministic PoS and fuzz seed corpus |
| launch-simulation | `49001978643` | success |
| ops-alerts | `49001981015` | success |
| build-windows-validator | `49001983196` | success; Windows x64 build and secret scan |

Total: 19/19 check-runs success. Historical remote runs still cover PR #58 and
integration heads:

- PR #58 docs/evidence head `6b65903`: devnet `48980638104`, simulation
  `48980639904`, 14/14 check-runs success.
- Integration `d0be53f`: devnet `48980688168`, launch `48980690335`,
  simulation `48980692476`, windows-gui `48981482092`, all success. It contains
  the PR #43 merge and is not the minimal protocol candidate.

Local `282dac9` evidence: `go vet`, full `go test`, full `-race`, focused
tests, deterministic PoS simulation, and ten 2-second fuzz targets all pass.
See `logs/` and `sim/`. The exact-head GitHub Actions run repeats the unit,
race, simulation, fuzz, safety, evidence, audit, devnet, custody, incident,
package and Windows jobs.

## Residual software findings

- F-04: the manifest digest is a content pin, not publisher authenticity.
  Authenticity requires `verify-authorization` with a separately distributed
  trust set.
- F-05: dead `Assess` blockers are still reported as blockers; they are
  defensive code, not reachable today.
- F-08: a failed execution is free; the fee is refunded. This is documented
  but may be undesirable under spam pressure and needs a policy decision.
- N-4: the fixed 30-day vesting cadence is enforced; calendar-month UTC would
  need a versioned change.
- The `InitChain` direct-start binding now also rejects `InitialHeight != 1`.

## Blockers outside software

- Founder: chain ID, network ID, genesis time/hash, allocations and custody,
  validator identities/self-bonds, D1/D6/D13 values, activation authorization.
- Physical: six independent hosts, real HSM/TPM/KMS or remote signer with
  anti-rollback, public testnet operations, network and power-loss drills.
- Admin: branch protection and required checks are not active.
- External: independent third-party audit, signed release bundle, independent
  artifact verification.
- Operations: production monitoring, paging, retention, on-call and incident
  response.

## Authorized next action

Only a private six-laptop testnet rehearsal using the devnet profile and file
signer per `docs/SIX-VALIDATOR-LAN-RUNBOOK.md`. Do not merge, deploy, generate
a production genesis, access production secrets, sign a release, activate
governance or authorize mainnet from this evidence.
