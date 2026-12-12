# PR, review and workflow verification

Date: 2026-12-12
Repository: `twiptalkapp-stack/svc-network`
Verification method: GitHub REST API through authenticated `gh`/`curl`, plus
local Git object inspection. The follow-up branch is pushed as PR #59; exact
head `45eeb9c7758214fbefcfe2196d9599357526a712` has five successful workflow
runs and 19/19 successful check-runs.

## Pull requests

| PR | Head | Base | State | Exact-head result |
|---|---|---|---|---|
| #43 Windows preview | `c0265f4e1236ad869f0cdd11437f0cae75a15b54` | `main` | OPEN, draft, `mergeStateStatus=DIRTY` | Separate Windows preview. Not part of the protocol release candidate |
| #59 S21-S25 follow-up | `45eeb9c7758214fbefcfe2196d9599357526a712` | `fix/mainnet-genesis-allocation-hardening` (`6b65903`) | OPEN, draft, clean | Devnet `49001974157`, simulation `49001976307`, launch `49001978643`, ops `49001981015`, Windows `49001983196`; 19/19 check-runs success |
| #55 | `652a1b6be0e4d56ccd8177b3f0be58baa6e84235` | `main` | OPEN | Devnet `48956871384` success |
| #56 | `0fcae0cc673a809111d6c0fc869238b3151380cd` | `main` | OPEN, draft | Devnet `48964207561` success |
| #57 | `728ca18fc8513c23c14295fae7f3cf50bf744bfe` | `fix/gov-approval-binding` | OPEN, draft | Devnet `48975794041`, simulation `48975796633`, launch `48975799117`, ops `48975801876`, Windows build `48975804481` all success |
| #58 | `6b659039658835a3e1e03a00026409a56a322785` | `fix/gov-escrow-and-trust-duplicates` | OPEN, draft | 14/14 check-runs success; devnet `48980638104`, simulation `48980639904` success |

PR #43 remains a separate Windows preview. It is not mixed into the minimal
protocol release candidate, and its draft/dirty state is not evidence for the
node release.

## Exact-head workflow records

PR #59 exact head `45eeb9c` was dispatched on 2026-12-12 and all five workflows
completed successfully. The GitHub PR status rollup API returned empty despite
the check suites being attached to PR #59; the check-run API and check-suite
API both report 19/19 success, so the evidence uses those APIs.

Re-verified on 2026-12-12 through `gh run view` and
`GET /repos/.../commits/<sha>/check-runs`. All six historical run IDs below report
`status=completed`, `conclusion=success` and the exact `headSha` shown.
`6b65903` has 14/14 successful check-runs; `d0be53f` has 20/20.

Queried through `GET /repos/twiptalkapp-stack/svc-network/actions/runs?head_sha=...`
and `GET /repos/.../commits/<sha>/check-runs`.

### PR #58 docs/evidence head `6b65903`

- Workflow runs: `48980638104` (devnet, success), `48980639904` (simulation,
  success).
- Check-runs: 14 total, all `success`, including `Unit tests (Go and Rust)`,
  `Deterministic simulation and fuzz smoke`, `Reproducible laptop package`,
  `Light-client smoke (single host)`, `Ops monitor tests and live smoke`,
  `Secret and safety scan`, Windows build/tests/package and the multi-node
  drills.
- `git diff --stat 53bbe97 6b65903` changes only `docs/` files and evidence
  bundles. It changes no `node/` source. The code under review remains
  `53bbe97`.

### Integration head `d0be53f`

- Workflow runs: `48980688168` (devnet, success), `48980690335`
  (launch-simulation, success), `48980692476` (simulation, success),
  `48981482092` (windows-gui, success).
- Check-runs: 20 total, all `success`, including the Windows native tests,
  devnet scale/soak, launch/founder-failover simulation, reproducible package,
  light-client smoke, ops smoke and safety scan.
- This integration head contains the resolved PR #43 Windows preview merge and
  is not the minimal protocol release candidate.

## Independent review reports and context separation

| Review | Report file | Reviewed head | Recommendation | Conversation |
|---|---|---|---|---|
| Initial fresh-context review | `docs/evidence/2026-12-12-independent-review/REPORT-00a6ce1.md` | `00a6ce1612681f3b49cd3ebbc4663f9ce159262c`; code `69da5d2b30c9e999a5cf52dbd4dc1caca0ba736d` | **REQUEST CHANGES** (N-1 Medium, N-2 Low, N-3 Low) | `600b60dd74a24e08b9be2d5d4c2efc72` |
| Follow-up delta review | `docs/evidence/2026-12-12-independent-review/REPORT-53bbe97.md` | `53bbe97da0edd77d65413a615dfa9686f8d1cd00`; parent `67b42b1d4054b2fba3db63fad06fe2d034dfec94` | **APPROVE** (N-1, N-2, N-3 `genesis.Validate` fixed; N-3 `InitChain` residual open) | `c765e94ad704468a9845cd3de9af3855` |
| N-3 residual delta review | `docs/evidence/2026-12-12-initchain-binding/REPORT-a7f77e5.md` | `a7f77e55549b339a2cbc75ebf1c1ae06249a0be1`; parent `6b659039658835a3e1e03a00026409a56a322785` | **APPROVE** | `6a53fcdd-4976-428e-8b70-fcad559695c2` |
| S21-S24 delta review | `REVIEW-786e14c.md` in this directory | `786e14cc99e2143fb6e1ffa11f8ce947decf43ef`; parent `e2236ff` | **APPROVE** with Low/Informational follow-ups (F-01..F-08) | `df475142-4720-4438-bb17-44b468591681` |
| Follow-up delta review | `REVIEW-bbbac5c.md` in this directory | `bbbac5c1ea9d00ed831cf8d877836f59b9f75e63`; parent `786e14c` | **APPROVE**; R-01 Low residual | `cc17da72-5ada-4924-8f05-c135c4bfe558` |
| Final test/comment delta review | `REVIEW-282dac9.md` in this directory | `282dac943f4387828863bb52e0b0a9343e7c9f8e`; parent `bbbac5c` | **APPROVE** | `1176fb85-6405-48f8-8d09-bc31177b2f1c` |

The reports are actual files in the repository, not reconstructed summaries.
`docs/evidence/2026-12-12-independent-review/metadata.txt` records separate
conversation IDs, reviewed branches, reviewed heads, parents and
recommendations for the first two reviews. The InitChain metadata records the
third. Each report states that the reviewer did not author the code and did not
modify the worktree. The follow-up README is
`docs/evidence/2026-12-12-independent-review-followup/README.md`; its commit
record is `commit.txt` (`53bbe97`, parent `67b42b1`).

`6b65903` is a docs/evidence-only commit after `53bbe97`. The PR #58 review
recommendation therefore applies to code `53bbe97`, not to a new code head.
The later local follow-up chain (`a7f77e5` -> `786e14c` -> `bbbac5c` ->
`282dac9`) is reviewed separately in this directory; `282dac9` is
test/comment-only relative to the production code approved at `786e14c`.

## Residual Low N-3: `app.InitChain` direct-start binding

`a7f77e5` closes the residual and `282dac9` strengthens it:

- `node/internal/app/app.go` rejects `req.InitialHeight != 1`.
- `node/internal/app/app.go` rejects `req.Time.Unix()` that differs from
  `app_state.genesis_time_unix`.
- When staking is enabled, `InitChain` requires the consensus
  `req.Validators` set to match the staking genesis addresses and powers
  exactly, including cardinality, duplicates, missing/extra entries and
  ed25519 key validity.
- `ledger.GenesisConsensusPowers` is shared by `genesis.Validate` and
  `InitChain`, so the two paths cannot drift.
- `docs/evidence/2026-12-12-initchain-binding/REPORT-a7f77e5.md` approves the
  exact delta `git diff 6b65903 a7f77e5`.
- The new S21-S24 test
  `node/internal/app/initchain_test.go:TestInitChainAcceptsMainnetProfileWithFeePolicy`
  exercises the mainnet profile plus fee policy through `InitChain`.

`a7f77e5` itself has no separate remote run; it is an ancestor of the tested
PR #59 head. `282dac9` adds the state-machine `InitialHeight == 1` gate and
regression tests. The local vet/full/race evidence for `282dac9` is in `logs/`
and `sim/`. The integration `d0be53f` workflow records do not cover this
follow-up; they cover the earlier PR #58 stack and the PR #43 merge.

## Exact-head coverage

The S21-S25 code head is `282dac943f4387828863bb52e0b0a9343e7c9f8e`; PR #59
publishes it with a docs/evidence-only final commit at
`45eeb9c7758214fbefcfe2196d9599357526a712`. The exact pushed head passed all
five workflows and 19/19 check-runs. No separate remote run exists for the
intermediate ancestors `d3856de`, `60ad3b1`, `a7f77e5`, `786e14c`, `bbbac5c`
or `282dac9`; they are covered by ancestry, not by separate runs.
