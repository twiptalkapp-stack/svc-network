# SVC readiness campaign evidence (2026-12-13)

This directory is the durable resume point for the iterative readiness campaign
across F1, F2, F3, F5, F6, E2 and O1.

- `CAMPAIGN-REGISTER.md` — gate status, completed increments, external
  prerequisites, do-not-do list and resume instructions.

The authoritative gate register remains `docs/MAINNET-BLOCKER-REGISTER.md`.
This campaign directory does not override it, close any gate or change any
readiness percentage.

## Session increments

1. PR #64 C3 liveness polling and timeout diagnostics: head `bc914c3`,
   16/16 check-runs success on merge commit `2cb459b`; merged into
   `readiness/f1-f2-ci-2026-12-13` as `80b4d92`.
2. F1 address-format protocol review:
   `docs/evidence/2026-12-13-address-format-protocol-review/`. Preparation
   only; `REPO` evidence.
3. Founder decision `F1-D3-2026-12-13` (Option A): retain the address format and
   approve off-chain safeguards. Recorded in
   `docs/evidence/2026-12-13-founder-f1-address-format-option-a/DECISION.md`.
   `FOUNDER-AUTH` evidence for the decision; F1 remains BLOCKED. Recorded
   through PR #65, merged into `readiness/f1-f2-ci-2026-12-13` as `e653206`.
4. Wallet address safeguards (tooling): fingerprint, full-address confirmation
   and network banner in `svc-wallet`; evidence in
   `docs/evidence/2026-12-13-wallet-address-safeguards/`. Merged as `d38e9b5`
   (PR #66). `REPO` evidence; F1 remains BLOCKED.
5. Authorization ceremony tooling: exact statement bytes and an auditable
   signer report for `verify-authorization`; evidence in
   `docs/evidence/2026-12-13-authorization-statement-tooling/`. Merged as
   `c8789e9` (PR #67). `REPO` evidence; F5 remains BLOCKED.
6. Genesis hash pinning: `verify-genesis --expect-sha256` fails closed when the
   candidate genesis does not match the published hash; code merged in
   `c8789e9`, evidence in `docs/evidence/2026-12-13-genesis-hash-pinning/`.
   `REPO` evidence; F6 remains BLOCKED.
7. Manifest digest pinning: `verify-genesis --expect-digest` fails closed when
   the manifest does not match the frozen published digest; evidence in
   `docs/evidence/2026-12-13-manifest-digest-pin/`. Merged as `c8c004d`
   (PR #69). `REPO` evidence; F6 remains BLOCKED.
8. Mainnet CLI help and dispatch: one subcommand list drives help and both usage
   errors, so the ceremony commands are discoverable; evidence in
   `docs/evidence/2026-12-13-mainnet-cli-help/`. Merged as `0a1461f` (PR #70).
   `REPO` evidence.
9. Agent guide: `AGENTS.md` records branch policy, checks, the evidence
   convention and the authority boundaries for future sessions.
10. Launch bundle genesis identity binding: verification now rejects a bundle
    whose genesis `chain_id`/`app_state.network_id` is not the bundle identity,
    or a non-mainnet bundle carrying a mainnet app-state profile, and reports
    both identities; evidence in
    `docs/evidence/2026-12-14-launch-bundle-genesis-identity/`. Merged as
    `f7d61ea` (PR #73). `REPO` evidence; O1 and F6 remain BLOCKED.
11. Shipped launch bundle template guard: a Go test and
    `check-repo-safety.sh` section 7 fail if any identity, hash or signature
    field in `config/mainnet-launch-bundle.template.json` stops being a
    `REQUIRED` placeholder; evidence in
    `docs/evidence/2026-12-14-launch-bundle-template-guard/`. Merged as
    `14ddf7c` (PR #74). `REPO` evidence; O1 and F6 remain BLOCKED.
12. Validator genesis identity binding: `svc-validator validate` now reads the
    genesis document's own `chain_id` and refuses a document from another
    network; evidence in
    `docs/evidence/2026-12-14-validator-genesis-identity/`. Merged as `319b22f`
    (PR #75). `REPO` evidence; O1 and F6 remain BLOCKED.
13. Node enforcement of supervisor identity pins: `svc-node start`/`abci` now
    refuse a home or genesis that disagrees with the `SVC_CHAIN_ID` and
    `SVC_GENESIS_SHA256` the Windows supervisor exported; evidence in
    `docs/evidence/2026-12-14-node-supervisor-pin-enforcement/`. `REPO`
    evidence; O1 and F6 remain BLOCKED.
14. Known CI flake recorded: `H10_restart` failed once on PR #75 and passed on
    an unchanged rerun; diagnostics follow-up queued.
15. H10 restart diagnostics: the restart check now records the frozen target,
    last observed height, poll count, last RPC error and the victim log tail,
    and emits one criterion per run; `scripts/multihost/test_restart_poll.py`
    covers the polling helper. `REPO` evidence; O1 and F6 remain BLOCKED.
16. `start --check-only`: runs the whole mainnet start gate and reports the
    resolved identity without creating app state, binding the ABCI port or
    executing CometBFT, so an operator can rehearse a mainnet home safely.
    `REPO` evidence; O1 and F6 remain BLOCKED.
17. App state identity: the start gate refuses a persisted app state whose
    chain ID, network ID or profile belongs to another chain, which closes the
    restored-backup and swapped-genesis path that `InitChain` cannot catch.
    `REPO` evidence; O1 and F6 remain BLOCKED.
18. Verifier chain binding: `verify_evidence.py` now requires the network
    chain ID, network ID and genesis hash, and requires every host identity to
    match them, so evidence from another chain cannot be cited for a drill.
    `REPO` evidence; P2 remains BLOCKED.
19. Transaction chain confirmation: `svc-node tx` reads the endpoint's
    `node_info.network` and refuses to sign when it differs from `--chain-id`,
    so a transaction cannot be signed against the wrong network; offline
    `--dry-run --nonce` is unchanged. `REPO` evidence.
20. Evidence checksum coverage: every evidence directory now needs a
    `SHA256SUMS` manifest that lists every file in it, so a file added after the
    checksums were written fails CI; 13 manifests were backfilled and 51 entries
    appended. `REPO` evidence.
21. Monitor genesis identity: the ops monitor reads `/genesis`, hashes it
    canonically and alerts when nodes disagree, when a pinned genesis does not
    match, or when the genesis chain ID differs from `/status`; two Prometheus
    rules added. `REPO` evidence.
22. Verifier binary binding: multihost evidence must record a SHA-256 for
    `svc-node`, `svc-wallet` and `cometbft` on every host and one build across
    hosts, so `H2_binaries: passed` cannot stand for a divergent binary.
    `REPO` evidence.
23. Validator recruitment package: eligibility, independence screening,
    infrastructure questionnaire, onboarding, key-handling rules and a
    fail-closed intake checker. Outreach is not authorized and no reward is
    implied. `REPO` evidence.
24. Package manifest coverage: `verify-package.sh` rejects any archive member
    that `MANIFEST.sha256` does not list, so an added shim, library or stale
    binary cannot ride along. `REPO` evidence.
25. Installer manifest coverage: `install.sh` and `install.ps1` refuse a package
    containing a file the manifest does not list, before the prefix is created,
    with bash and Windows tests in CI. `REPO` evidence.
26. Intake privacy: the recruitment checker rejects email addresses, IPv4 and
    IPv6 addresses and phone numbers in any intake field, without flagging build
    numbers or drill-window clock times. `REPO` evidence.
27. Intake minimums: the record captures CPU cores and the checker rejects a
    host below the package's documented 2 cores / 2 GB / 10 GB free disk, and
    requires two distinct drill windows. `REPO` evidence.
28. Mainnet-like simulation matrix: `scripts/sim/matrix.py` runs 14 scenarios
    across F1, F2, F3, F5, F6, E2 and O1 with per-scenario assertions, explicit
    `proves`/`cannot_prove` text and an evidence bundle. A skipped prerequisite
    is never a pass, and a Go step whose selector matches no test fails.
    Simulation only. `REPO` evidence.
29. Doctor RPC checks: the RPC safety checks parse the config by section and key
    instead of searching for literal strings, so `unsafe=true` or a CORS list
    containing `"*"` can no longer report `ok`; a non-loopback RPC bind now
    warns. `REPO` evidence.

30. Adversarial security exercise: `scripts/sim/adversarial.py` exercises 15
    attack classes against the repository's own harness, fails closed on a
    failed check and on an open high finding, and states what it cannot
    establish. Fast tier: 11 passed, 4 skipped-tier (they need the devnet), 0
    failed. Simulation only. `REPO` evidence.
31. Orchestration smoke port collision: the smoke chose ports by probing
    loopback and rounding into the ephemeral range, so node 1 died with
    `bind: address already in use`. The allocator now probes the wildcard
    address below the ephemeral range and the harness port check reads the
    kernel socket table. `REPO` evidence; the run stays orchestration-only.
34. Devnet harness fail-closed helpers: `Node.running_pid()` reports a node
    that was never started or has exited, with its status and log path, and
    `committed_height()` reports a missing or malformed state file instead of
    raising `AttributeError` or `FileNotFoundError` from inside the harness.
    10 tests; a full local C1-C16 run stays green. `REPO` evidence.
35. Devnet port collisions: `run_devnet.py` used one fixed port block, so the
    parallel adversarial classes killed each other with
    `bind: address already in use` and four attack classes reported failures
    that were not there. A block is now chosen by binding every node port,
    locked per block, and kept away from the `init` defaults; A11's doctor check
    uses an ephemeral RPC port. Full tier at `228467f`: 15 passed, 0 failed.
    `REPO` evidence.

## Non-claims

No production key, genesis, signature, deployment, public testnet or protocol
activation was performed. The campaign itself records no founder decision and
closes no gate; it only references the founder's recorded decision
`F1-D3-2026-12-13`.
