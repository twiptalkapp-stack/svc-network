# Founder chain-ID decision evidence (2026-12-13)

Status: decision record only. Mainnet remains **NO-GO**.

This bundle records the founder decision that approves `svc-mainnet-1` as the
permanent SVC Mainnet chain ID. It also records the chain-ID consistency audit
and the remaining F1 decisions.

- Decision record: `DECISION.md`
- Audit: `chain-id-audit.txt`
- Ruleset snapshot: `ruleset.json`
- Push rejection: `push-rejection.txt`
- Checksums: `SHA256SUMS`

## Remote publication status

The documentation change is committed locally as
`e21741b68d537fb227e5f4115b6ec66ad0a2dc73`, but the direct push to PR #60 was
rejected. Repository ruleset `29397647` is active for `~ALL` branches and
requires signed commits, a pull request and three approvals. The automation
token cannot sign commits and `current_user_can_bypass` is `never`. The PR
branch therefore remains at `553f54a` until a repository owner supplies a
signing path or lands the change through a signed human commit/PR.

## What changed

- `docs/DECISION-REGISTER.md` D7 records the approval and the remaining open
  network ID, genesis time, genesis file and SHA-256.
- `docs/MAINNET-BLOCKER-REGISTER.md` F1 records the partial decision while
  remaining `BLOCKED`.
- `docs/MAINNET-BLOCKER-ACTION-PACKAGES.md` F1 records the approved value and
  the remaining steps.
- Current status documents that said no Mainnet chain ID was approved were
  corrected. Historical reviews and evidence bundles that predate the decision
  were left unchanged and are not treated as current status.

## Audit result

No conflicting approved Mainnet chain ID was found. The audit found:

- the approved decision and its documentation references;
- test fixtures that use `svc-mainnet-1` or other `svc-mainnet-*` names;
- safety tests that deliberately reject `svc-mainnet-1` for local or
  light-client paths;
- domain separators such as `svc-mainnet-manifest-v1` and
  `svc-mainnet-authorization-v1`, which are not chain IDs;
- intentional `REQUIRED_MAINNET_CHAIN_ID` placeholders in fail-closed
  templates.

## Why the templates still contain placeholders

`config/mainnet.toml`, `config/mainnet-launch-bundle.template.json` and the
mainnet manifest template remain fail-closed. F1 is not closed because the
network ID, genesis time, genesis file/hash, allocation addresses and custody
model are still unapproved. Substituting only the chain ID would not make the
profile launchable and could imply that the full identity package is approved.

## Validation

```text
python3 scripts/mainnet/check_blocker_register.py
python3 scripts/check-evidence.py
bash scripts/check-repo-safety.sh
git diff --check
```

## Non-claims

No production genesis, production key, signature, deployment, governance
activation, public endpoint or network launch. No claim of physical host
validation, external audit, signed release, public testnet operation or
production key custody.
