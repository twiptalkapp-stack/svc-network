# Founder monetary-policy decision evidence (2026-12-13)

Status: **POLICY DECISION RECORDED; MAINNET REMAINS NO-GO.**

This bundle records the founder’s policy-only decision on SVC monetary policy:

- fixed maximum supply of 10,000,000,000 SVC;
- no additional inflationary issuance or minting above the cap;
- validator and participation rewards distributed from the existing
  6,500,000,000 SVC participation allocation, moving reserved allocation into
  circulation rather than increasing total supply;
- treasury-funded validator bond principal remains treasury-owned and is not a
  reward.

It also records a read-only technical review of the current reward/issuance
code and the changes needed to enforce the policy. No implementation is
authorized.

## Files

| File | Purpose |
|---|---|
| `DECISION.md` | Founder policy decision record. |
| `TECHNICAL-REVIEW.md` | Read-only review of current reward/issuance code, required invariants, tests and migration implications. |
| `SHA256SUMS` | Checksums for this bundle. |

## What changed

- Added this evidence bundle.
- Updated `docs/DECISION-REGISTER.md` D5 with the recorded policy direction.
- Updated `docs/STATUS.md` founder decision register item 4 (D5) to distinguish
  the recorded policy from the still-open numeric and authority decisions.

No protocol implementation, consensus parameter, genesis, production key,
signature, deployment, release or Mainnet activation was changed or authorized.

## What this does not approve

- Any reward rate, emission schedule, release cadence or issuance amount.
- Any validator commission value or commission-change rule.
- The participation release authority, signer set, threshold, timelock or
  custody arrangement.
- The treasury bond budget, per-validator cap, treasury custody model or
  treasury authorization mechanism.
- The fee policy or fee destination.
- Numeric staking, slashing, unbonding, jail or validator-count parameters.
- Any allocation address, validator identity, key, genesis, signature,
  deployment, public endpoint or Mainnet activation.

D5, D6, D12, F2 and F3 remain BLOCKED on their remaining numeric and authority
decisions. No Mainnet GO is authorized.

## Validation

The following read-only checks were run in the review environment:

```text
git diff --check
python3 scripts/check-evidence.py
bash scripts/check-repo-safety.sh
```

Go tests were **not run**; Go was unavailable in the environment. The recorded
Go evidence from earlier bundles is not a substitute for a current test run.

## Non-claims

No production genesis, production key, signature, deployment, governance
activation, public endpoint or network launch. No claim of external audit,
signed release, public testnet operation or production key custody. This is an
internal review and policy record, not an external audit or a Mainnet GO.
