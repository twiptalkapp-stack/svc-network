# Branch protection state — 2026-12-11

The repository ruleset is **not active**. This is a blocker for mainnet GO.

## API result

Captured with the automation token:

- `GET /repos/twiptalkapp-stack/svc-network/branches/main/protection` — HTTP 403,
  `"Resource not accessible by integration"`.
- `GET /repos/twiptalkapp-stack/svc-network/rulesets` — HTTP 200, empty array.

The token is a GitHub App installation token without the `administration: write`
permission. Repository metadata showing `admin: true` is not sufficient.

## Required checks

`required-checks.txt` lists the 15 contexts that must be required after the
workflow jobs exist on `main`. The list matches
`docs/GITHUB-BRANCH-PROTECTION.md`. It includes the simulation and multi-node
alert jobs added by the focused PRs.

## Exact administrator action

Apply the ruleset in `docs/GITHUB-BRANCH-PROTECTION.md` with a user token that
has repository administration permission, or reproduce it in
Settings -> Rules -> Rulesets. Then:

1. confirm `GET /rules/branches/main` includes `deletion`,
   `non_fast_forward`, `pull_request` and `required_status_checks`;
2. open a test PR that fails one required check and confirm merge is blocked;
3. confirm a direct push to `main` is rejected.

Do not mark branch protection done until all three checks pass.

## Non-claims

- No ruleset was created by this evidence.
- No required check was made mandatory by this evidence.
- The check names are only useful after the corresponding jobs run on `main`.
