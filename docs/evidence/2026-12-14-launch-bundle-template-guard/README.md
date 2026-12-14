# Shipped launch bundle template guard

Date: 2026-12-14. Branch: `test/launch-bundle-template-guard-2026-12-14`.
Evidence class: `REPO`.

## Gap

`config/mainnet-launch-bundle.template.json` is the bundle document an operator
copies before a founder-signed release. Nothing in the repository checked it.
Only `docs/MAINNET-LAUNCH.md` said the `REQUIRED` values are placeholders. A
routine edit that filled in the approved chain ID, a real hash or a signature
blob would have shipped silently. The template would then describe a specific
network, which is a founder release action, not an edit.

## Change

Two independent guards now fail closed when the shipped template stops being a
placeholder:

1. `TestShippedLaunchBundleTemplateStaysAPlaceholder` in
   `node/internal/launch/launch_test.go` reads the shipped file, decodes it with
   the same strict decoder `LoadBundle` uses (so schema drift also fails), and
   requires every identity, hash, bootstrap-note and signature field to still
   start with `REQUIRED`. It then copies the file into a bundle directory and
   asserts `VerifyBundle` rejects it.
2. `scripts/check-repo-safety.sh` section 7 does the same check in shell, so the
   secret and safety scan fails even if the Go tests are skipped.

Both guards were verified against a negative case: filling `chain_id` with the
approved Mainnet chain ID `svc-mainnet-1` makes the Go test and the shell check
fail.

## What this does not do

- It does not approve, populate or publish a release bundle. Filling the
  template remains a founder release action with custody, threshold and
  publication decisions.
- It does not change the bundle schema, the verification rules or any policy.
- It closes no gate. O1 and F6 remain BLOCKED.

## Verification

`checks.txt` records the guard test, the negative case, the safety check and the
full Go suite.
