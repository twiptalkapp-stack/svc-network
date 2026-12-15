# GitHub `main` branch protection

Status as of 2026-12-13: **disabled by founder preference**. The repository
ruleset named `SVC Main Branch Protection` (id `29397647`) exists but its
`enforcement` is `disabled`. It must not be re-enabled, modified, deleted,
bypassed or weakened while this work proceeds. The configuration below is the
intended target once the founder authorizes re-enabling it.

The automation token still receives HTTP 403 from the classic
`/branches/main/protection` endpoint. While the ruleset was active, a direct
push to the PR #60 branch was rejected with `Cannot update this protected ref`
and `Commits must have verified signatures`. Raw responses are in
`docs/evidence/2026-12-13-founder-chain-id-decision/` and
`docs/evidence/2026-12-13-blocker-register-recheck/`. R1 is therefore **open and
paused by founder preference**, not closed.

Earlier checks on 2026-12-12 and 2026-12-13 before 05:01 found no ruleset and
returned HTTP 403. The automation identity `siviioapp-arch` has `push` and
`triage` permission but not administration permission. See
[Blocker](#blocker-and-exact-error) below. Raw HTTP responses and a short
administrator checklist are in
`docs/evidence/2026-12-12-branch-protection/`. The rest of this document records
the target settings and the remaining gaps; it does not claim full protection
is active.
## Ruleset configuration and remaining gaps

The ruleset is currently disabled by founder preference. The table records the
configured rules that would apply if the founder re-enables it.

| Requirement | Configured ruleset | Gap |
|---|---|---|
| Block deletions | Yes | None |
| Block force pushes | Yes (`non_fast_forward`) | None |
| Require linear history | Yes | None |
| Pull request before merge | Yes, 3 approvals, last-push approval, thread resolution | Stricter than the recommended 1 approval; acceptable |
| Required status checks | **No** | Add the 16 PR contexts listed below |
| Signed commits | Yes | Automation cannot sign; direct push is rejected |
| Bypass | `current_user_can_bypass: never` | No automation or admin bypass path |

The configured ruleset covers `~ALL` branches, not only `main`. That is why the
unsigned direct push to the PR #60 branch was rejected while it was active. A
repository owner must either provide a signing path for the automation or apply
the change through a signed human commit/PR. Do not weaken the signature
requirement just to land documentation.

### 2026-12-13 wallet branch push rejection

While the ruleset was active, a push of
`feat/wallet-mainnet-address-readiness-2026-12-13` (head `c6005c7`) was rejected
with GH013:

```
- This branch must not contain merge commits.
  Found 1 violation: 302a1d0e741277706c35633ef7961db37c446154
- Commits must have verified signatures.
  Found 4 violations: c6005c7, 763158a, 02f3622, e21741b
```

`302a1d0` is a merge commit in `main`. Because `required_linear_history`
applies to `~ALL`, **every branch based on `main` contains that commit and
cannot be pushed**, even if the new commits are signed. This is not only a
signing problem. Creating the branch through the API is also rejected:
`POST /git/refs` returns HTTP 422 `Reference update failed`. The exact outputs
are in
`docs/evidence/2026-12-13-blocker-register-recheck/wallet-push-rejection.txt`
and `.../branch-create-api-rejection.txt`.

Exact owner action:

1. Open **Settings → Rules → Rulesets → `SVC Main Branch Protection`**.
2. Change **Target branches** from "All branches" to the default branch only,
   or add an exclude for feature branches. Do not rewrite `main`.
3. Keep linear history for `main`; choose squash/rebase for PR merges so `main`
   stays linear.
4. Add the 16 required status checks listed below.
5. Keep the signature requirement for `main`. Provide a signing path for
   automation or a narrowly scoped bypass. Do not remove the requirement just
   to land documentation.

Equivalent API action, as a repository administrator:

```bash
# Inspect the current payload first.
gh api repos/twiptalkapp-stack/svc-network/rulesets/29397647 > ruleset.json

# Edit conditions.ref_name.include to ["refs/heads/main"] (remove "~ALL"),
# keep the rules, then PUT the edited payload.
gh api -X PUT repos/twiptalkapp-stack/svc-network/rulesets/29397647 \
  --input ruleset.json
```

The automation identity still has `push` but not `admin`, so it cannot perform
this change.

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

`scripts/ci/check-required-contexts.py` compares this list with the workflows:
every context must be the `name:` of a job in one of the four files, that job
must run on `pull_request`, and the ruleset payload below must list exactly the
same contexts. It runs in the `Unit tests (Go and Rust)` job, so a rename or a
dispatch-only gate fails CI instead of silently leaving the ruleset unable to
match. Run it by hand before proposing a change to this list.

### PR trigger scope

The four PR workflows also run on `pull_request` targeting `integration/**` and
`readiness/**`, in addition to `main`. This lets integration and readiness
branches receive the same test, simulation and security coverage before they
reach `main`. It broadens where CI runs; it does **not** change the required
status-check list, which remains scoped to `main`.

A stacked PR whose base is another feature branch (for example a docs or wallet
branch) does not match these filters. Use `workflow_dispatch` on the exact head
for validation, or retarget the PR to the documented integration branch with
the owner's approval. Do not retarget an existing stacked PR silently.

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
200 [{"id":29397647,"name":"SVC Main Branch Protection","enforcement":"disabled"}]

GET /repos/twiptalkapp-stack/svc-network/rulesets/29397647
200 conditions.include=["~DEFAULT_BRANCH","~ALL"]
    enforcement=disabled
    rules=deletion,non_fast_forward,update,required_linear_history,
          pull_request,code_quality,required_signatures
    required_status_checks=absent
    current_user_can_bypass=never
```

Current API evidence (2026-12-13): `GET /branches/main/protection` returns
HTTP 403. `GET /rulesets` returns HTTP 200 with ruleset `29397647`, currently
`enforcement: disabled` by founder preference. The full active-state payload
captured earlier is in
`docs/evidence/2026-12-13-blocker-register-recheck/ruleset-29397647.json`; it
records the configured rules, not the current enforcement state. Earlier probes
are in `docs/evidence/2026-12-12-branch-protection/` and
`docs/evidence/2026-12-11-branch-protection/`.

To unblock, either:

1. Run the `gh api` command above as a user with **Admin** on the repository
   and a token carrying `administration: write` (classic PAT `repo` scope, or
   a GitHub App with `Administration: Read and write`); or
2. Open **Settings → Rules → Rulesets → New branch ruleset** and reproduce the
   table above in the UI.

## Verification

When the founder authorizes re-enabling, confirm the settings are active:

```bash
# Rulesets: expect the founder-approved enforcement state
# (currently disabled) and conditions that include refs/heads/main
gh api repos/twiptalkapp-stack/svc-network/rulesets \
  --jq '.[] | {name, enforcement, target}'

# Effective rules for the branch: expect deletion, non_fast_forward,
# pull_request and required_status_checks
gh api repos/twiptalkapp-stack/svc-network/rules/branches/main \
  --jq '.[].type'
```

Then open a throwaway pull request that fails one required check and confirm
GitHub blocks the merge button. A second test should confirm a direct push to
`main` is rejected. Do not re-enable, modify, delete, bypass or weaken the
ruleset without explicit founder authorization.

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
