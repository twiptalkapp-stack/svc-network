# Branch protection permission evidence (2026-12-12)

Status: **blocked by repository administration permission**. This is not a
software gate and cannot be closed by a code change.

## Observed state

Checked at the timestamp in `checked-at.txt` against
`twiptalkapp-stack/svc-network`.

| Check | Command | HTTP | Result |
| --- | --- | --- | --- |
| Repository permissions | `GET /repos/twiptalkapp-stack/svc-network` | 200 | `admin=false`, `maintain=false`, `push=true`, `triage=true`, `pull=true` |
| Classic branch protection on `main` | `GET /repos/twiptalkapp-stack/svc-network/branches/main/protection` | 403 | `Resource not accessible by integration` |
| Repository rulesets | `GET /repos/twiptalkapp-stack/svc-network/rulesets` | 200 | `[]` (no rulesets) |

Raw responses are `repo.json`, `branch-protection.json`, `rulesets.json`,
`repo-status.txt`, `branch-protection-status.txt` and `rulesets-status.txt` in
this directory.

The automation identity is `siviioapp-arch`. GitHub only permits branch
protection and ruleset writes for repository administrators. This identity has
`push` but not `admin`, so it cannot create or enforce protection.

## Exact administrator steps

A repository administrator must do one of the following.

### Option A: GitHub UI

1. Open `https://github.com/twiptalkapp-stack/svc-network/settings/branches`.
2. Add a branch protection rule for `main`.
3. Enable:
   - Require a pull request before merging.
   - Require status checks to pass before merging.
   - Require branches to be up to date before merging.
   - Require conversation resolution before merging.
   - Require linear history.
   - Do not allow force pushes.
   - Do not allow deletions.
   - Leave "Include administrators" off. Classic protection then exempts
     administrators from every rule, including direct pushes. Use the ruleset
     form in `docs/GITHUB-BRANCH-PROTECTION.md` if a pull-request-only bypass is
     required.
4. Select all required checks after they have run at least once on `main`:
   - `Secret and safety scan`
   - `Unit tests (Go and Rust)`
   - `Dependency and vulnerability audit`
   - `Multi-node devnet verification`
   - `Ops monitor tests and live smoke`
   - `SSH harness orchestration smoke (single host)`
   - `Key custody and start-guard drill`
   - `Multi-node incident drill`
   - `Light-client smoke (single host)`
   - `Linux and Windows laptop packages`
   - `Reproducible laptop package`
   - `Linux x64 operator package`
   - `Windows x64 build, tests and package`
   - `Multi-node alert and recovery exercise`
   - `Deterministic simulation and fuzz smoke`
   - `Local-first launch and founder-failover simulation`
5. Save the rule.

If a second reviewer is available, require one approving review and enable
"Include administrators". Do not require an approval count the team cannot
satisfy; that would make every change unmergeable.

### Option B: GitHub API (administrator token)

Save this as `main-classic-protection.json`:

```json
{
  "required_status_checks": {
    "strict": true,
    "contexts": [
      "Secret and safety scan",
      "Unit tests (Go and Rust)",
      "Dependency and vulnerability audit",
      "Multi-node devnet verification",
      "Ops monitor tests and live smoke",
      "SSH harness orchestration smoke (single host)",
      "Key custody and start-guard drill",
      "Multi-node incident drill",
      "Light-client smoke (single host)",
      "Linux and Windows laptop packages",
      "Reproducible laptop package",
      "Linux x64 operator package",
      "Windows x64 build, tests and package",
      "Multi-node alert and recovery exercise",
      "Deterministic simulation and fuzz smoke",
      "Local-first launch and founder-failover simulation"
    ]
  },
  "enforce_admins": false,
  "required_pull_request_reviews": {
    "dismiss_stale_reviews": true,
    "require_code_owner_reviews": false,
    "required_approving_review_count": 1,
    "require_last_push_approval": false
  },
  "restrictions": null,
  "required_linear_history": true,
  "allow_force_pushes": false,
  "allow_deletions": false,
  "required_conversation_resolution": true
}
```

Apply it:

```bash
gh api -X PUT repos/twiptalkapp-stack/svc-network/branches/main/protection \
  --input main-classic-protection.json
```

`enforce_admins=false` lets the single owner bypass classic protection
entirely. Set it to `true` when a second reviewer is available. For a bypass
limited to pull requests, use the ruleset payload in
`docs/GITHUB-BRANCH-PROTECTION.md`.

## Verification after the administrator acts

```bash
gh api repos/twiptalkapp-stack/svc-network/branches/main/protection \
  --jq '{strict: .required_status_checks.strict, checks: .required_status_checks.contexts, admins: .enforce_admins.enabled, force: .allow_force_pushes.enabled, delete: .allow_deletions.enabled}'
```

Expected: `strict=true`, all 16 checks present, `admins` matches the chosen
setting (`false` for single-owner bypass), `force=false`, `delete=false`.

Do not record this gate as passed until the administrator has applied the rule
and the verification command returns the expected values.
