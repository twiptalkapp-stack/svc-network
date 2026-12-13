# Independent review evidence (2026-12-12)

This directory records two independent, fresh-context OpenHands review
conversations. They are separate from the implementation conversation and were
not given the implementation agent's context. They are an independent
simulation review, not a third-party external audit.

## Reviews

| Review | Reviewed head | Recommendation | Report |
|---|---|---|---|
| Review 1 — integrated candidate | `integration/mainnet-go-2026-12-12` at `00a6ce1612681f3b49cd3ebbc4663f9ce159262c` | REQUEST CHANGES for N-1 (Medium) and N-2 (Low); H-1, P-1 and P-2 confirmed fixed | `REPORT-00a6ce1.md` |
| Review 2 — delta | PR #58 `fix/mainnet-genesis-allocation-hardening` at `53bbe97da0edd77d65413a615dfa9686f8d1cd00` | APPROVE; N-1, N-2 and the `genesis.Validate` part of N-3 fixed, no regressions found | `REPORT-53bbe97.md` |

Review 1 also confirmed the checkpoint publisher duplicate-key fix is real and
separate from the mainnet founder trust set (`mainnet.TrustSet`) and release
trust set (`launch.ReleaseTrustSet`). The corrected docs no longer conflate
those three trust sets.

Review 2 reviewed only the six-file code/test delta from `67b42b1` to
`53bbe97`; it did not review later docs-only evidence commits. The integration
branch carries the same node tree.

## Findings after the reviews

Closed in code at `53bbe97`:

- N-1: module accounts rejected as the staking slash treasury destination.
- N-2: signed transaction decoder rejects all trailing bytes.
- N-3 (partial): devnet `genesis.Validate` binds genesis time and rejects
  duplicate or missing validators; `genesis.AppState` rejects trailing data.

Left open:

- N-3 residual: `app.InitChain` still does not bind `req.Time` or
  `req.Validators`; the supported `svc-node start` path calls
  `genesis.Validate`, and the mainnet path is offline-only.
- N-4: vesting-month rule is a founder decision. Manifest and genesis
  validators still disagree for non-30-day intervals.
- N-5: the historical integration-hardening bundle records a PR #58 branch
  commit. This directory and the release-candidate traceability file record the
  exact heads; the historical bundle was not rewritten.
- N-6: Windows preview remains outside the release package and required
  checks. Do not promote without required checks, signing and reproducibility.

## Reviewer identity and independence

`metadata.txt` records the conversation IDs and timestamps. Each reviewer was
instructed to review only, not modify, commit, push, merge, deploy, generate
mainnet genesis or access production secrets. Review 1 created temporary probe
tests and deleted them; its working tree was clean. Review 2 installed Go under
`/tmp` and left the repository clean.

## Verdict

The independent review is complete for the software candidate. This does not
authorize mainnet. MAINNET remains **NO-GO**: physical multi-host testing,
power-loss/disk-full/firewall/NAT/DDoS/public-testnet testing, HSM/TPM/KMS
custody, branch protection, governance activation, founder decisions and the
physical six-validator test remain outstanding.
