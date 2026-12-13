# GitHub `main` branch protection

Status as of 2026-12-13T05:01: **partially enabled**. A repository ruleset
named `SVC Main Branch Protection` (id `29397647`) is active for
`~DEFAULT_BRANCH` and `~ALL` branches. It enforces deletion,
non-fast-forward, update, linear history, a pull request with three approvals
and last-push approval, code quality, and required signatures. It does **not**
enforce the 16 required status checks. `current_user_can_bypass` is `never`.

The automation token still receives HTTP 403 from the classic
`/branches/main/protection` endpoint. A direct push to the PR #60 branch was
rejected with `Cannot update this protected ref` and `Commits must have
verified signatures`. Raw responses are in
`docs/evidence/2026-12-13-founder-chain-id-decision/` and
`docs/evidence/2026-12-13-blocker-register-recheck/`. R1 is therefore
**partially applied, not closed**.

Earlier checks on 2026-12-12 and 2026-12-13 before 05:01 found no ruleset and
returned HTTP 403. The automation identity `siviioapp-arch` has `push` and
`triage` permission but not administration permission. See
[Blocker](#blocker-and-exact-error) below. Raw HTTP responses and a short
administrator checklist are in
`docs/evidence/2026-12-12-branch-protection/`. The rest of this document records
the target settings and the remaining gaps; it does not claim full protection
is active.
## Active ruleset and remaining gaps

| Requirement | Active ruleset | Gap |
|---|---|---|
| Block deletions | Yes | None |
| Block force pushes | Yes (`non_fast_forward`) | None |
| Require linear history | Yes | None |
| Pull request before merge | Yes, 3 approvals, last-push approval, thread resolution | Stricter than the recommended 1 approval; acceptable |
| Required status checks | **No** | Add the 16 PR contexts listed below |
| Signed commits | Yes | Automation cannot sign; direct push is rejected |
| Bypass | `current_user_can_bypass: never` | No automation or admin bypass path |

The active ruleset covers `~ALL` branches, not only `main`. That is why the
unsigned direct push to the PR #60 branch was rejected. A repository owner must
either provide a signing path for the automation or apply the change through a
signed human commit/PR. Do not weaken the signature requirement just to land
documentation.

## Required settings for `refs/heads/main`

| Requirement | Setting |
|---|---|
| Pull request before merging | Required |
| Required approvals | 1 |
| Dismiss stale approvals on new commits | Yes |
| Require review thread resolution | Yes |
| Require code-owner review | No (no `CODEOWNERS` file is defined) |
| Require approval of the most recent push | No |
| Required status checks | The pull-request CI contexts listed below |
| Require branches to be up to date before merging | Recommended: yes |
| Block force pushes | Yes |
| Block deletions | Yes |
| Bypass | Ruleset: repository admins, **pull requests only**. Classic: admins bypass every rule (see trade-off). |

### Required status checks

These contexts run on `pull_request` to `main` from
`.github/workflows/devnet.yml`, `.github/workflows/ops-alerts.yml`,
`.github/workflows/simulation.yml` and `.github/workflows/launch-simulation.yml`:

```
Secret and safety scan
Unit tests (Go and Rust)
Dependency and vulnerability audit
Multi-node devnet verification
Ops monitor tests and live smoke
SSH harness orchestration smoke (single host)
Key custody and start-guard drill
Multi-node incident drill
Light-client smoke (single host)
Linux and Windows laptop packages
Reproducible laptop package
Linux x64 operator package
Windows x64 build, tests and package
Multi-node alert and recovery exercise
Deterministic simulation and fuzz smoke
Local-first launch and founder-failover simulation
```

Do **not** require the `build-windows-validator` jobs (`Build native Windows
x64 package`, `Verify downloaded artifact`). That workflow has no
`pull_request` trigger, so those contexts never report on a PR and requiring
them would block every merge.

Note: `Secret and safety scan` is emitted by both workflows under the same
name. On a PR only the `devnet.yml` instance reports, which is the one the
required context matches. If the workflows are later split or renamed, update
the required-check list.

## Ruleset payload (preferred)

Rulesets apply to the branch and, unlike classic protection, are visible in
the repository audit log. Save as `main-ruleset.json`:

```json
{
  "name": "protect-main",
  "target": "branch",
  "enforcement": "active",
  "conditions": {
    "ref_name": {
      "include": ["refs/heads/main"],
      "exclude": []
    }
  },
  "rules": [
    {"type": "deletion"},
    {"type": "non_fast_forward"},
    {
      "type": "pull_request",
      "parameters": {
        "required_approving_review_count": 1,
        "dismiss_stale_reviews_on_push": true,
        "require_code_owner_review": false,
        "require_last_push_approval": false,
        "required_review_thread_resolution": true
      }
    },
    {
      "type": "required_status_checks",
      "parameters": {
        "strict_required_status_checks_policy": true,
        "required_status_checks": [
          {"context": "Secret and safety scan"},
          {"context": "Unit tests (Go and Rust)"},
          {"context": "Dependency and vulnerability audit"},
          {"context": "Multi-node devnet verification"},
          {"context": "Ops monitor tests and live smoke"},
          {"context": "SSH harness orchestration smoke (single host)"},
          {"context": "Key custody and start-guard drill"},
          {"context": "Multi-node incident drill"},
          {"context": "Light-client smoke (single host)"},
          {"context": "Linux and Windows laptop packages"},
          {"context": "Reproducible laptop package"},
          {"context": "Linux x64 operator package"},
          {"context": "Windows x64 build, tests and package"},
          {"context": "Multi-node alert and recovery exercise"},
          {"context": "Deterministic simulation and fuzz smoke"},
          {"context": "Local-first launch and founder-failover simulation"}
        ]
      }
    }
  ],
  "bypass_actors": [
    {"actor_id": 5, "actor_type": "RepositoryRole", "bypass_mode": "pull_request"}
  ]
}
```

Apply it with an administrator token:

```bash
gh api -X POST repos/twiptalkapp-stack/svc-network/rulesets \
  --input main-ruleset.json
```

`actor_id` 5 is the built-in repository **admin** role. `bypass_mode`
`pull_request` means an admin must still open a pull request, but can merge it
without a second approver. It does not allow direct pushes, force pushes or
deletions.

## Classic branch protection alternative

If rulesets are unavailable, the equivalent classic protection is:

```bash
gh api -X PUT repos/twiptalkapp-stack/svc-network/branches/main/protection \
  --input - <<'JSON'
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
JSON
```

`enforce_admins: false` is the classic admin bypass. It is needed because the
repository has a single owner, who cannot approve their own pull request.
Classic protection exempts administrators from every rule, including direct
pushes. Use the ruleset payload above for a bypass limited to pull requests.

## Blocker and exact error

The available token is a GitHub App user-to-server token
(`x-oauth-scopes` is empty). Repository metadata reports:

```
admin: false, maintain: false, push: true, triage: true, pull: true
```

The identity can push branches and open pull requests, but it does not have
repository administration permission, so:

```
GET /repos/twiptalkapp-stack/svc-network/branches/main/protection
403 {"message": "Resource not accessible by integration"}

GET /repos/twiptalkapp-stack/svc-network/rulesets
200 []
```

Current API evidence (2026-12-12): `GET /branches/main/protection` returns
HTTP 403 and `GET /rulesets` returns HTTP 200 with an empty array. No ruleset is
active. Raw responses are in `docs/evidence/2026-12-12-branch-protection/`;
`docs/evidence/2026-12-11-branch-protection/` records the earlier probe.

To unblock, either:

1. Run the `gh api` command above as a user with **Admin** on the repository
   and a token carrying `administration: write` (classic PAT `repo` scope, or
   a GitHub App with `Administration: Read and write`); or
2. Open **Settings → Rules → Rulesets → New branch ruleset** and reproduce the
   table above in the UI.

## Verification

After applying, confirm the settings are active:

```bash
# Rulesets: expect one active ruleset whose conditions include refs/heads/main
gh api repos/twiptalkapp-stack/svc-network/rulesets \
  --jq '.[] | {name, enforcement, target}'

# Effective rules for the branch: expect deletion, non_fast_forward,
# pull_request and required_status_checks
gh api repos/twiptalkapp-stack/svc-network/rules/branches/main \
  --jq '.[].type'
```

Then open a throwaway pull request that fails one required check and confirm
GitHub blocks the merge button. A second test should confirm a direct push to
`main` is rejected.

## Trade-offs

- **Single owner.** One approval is required, but the ruleset admin bypass
  (`pull_request` mode) lets the owner merge their own pull request. Classic
  `enforce_admins: false` is broader: it exempts the owner from every rule,
  including direct pushes. Review is therefore enforced for every other actor,
  not for the owner. Adding a second maintainer and removing the bypass would
  make review mandatory for everyone.
- **Strict up-to-date checks.** `strict_required_status_checks_policy: true`
  prevents merging a branch that was tested against an older `main`. It means
  branches must be updated after `main` moves; automation must handle that.
- **Job renames.** Required contexts are matched by name. Renaming a CI job
  without updating the ruleset leaves a context permanently missing, which
  blocks merges. Treat job names as part of the branch-protection contract.
