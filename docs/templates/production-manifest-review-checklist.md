# Production manifest review checklist

Status: **TEMPLATE. Fill it in for a specific frozen manifest digest.**
No field may be filled in by the person who built the manifest.

Manifest path: `REQUIRED_PATH_TO_FROZEN_MANIFEST`
Manifest SHA-256: `REQUIRED_64_HEX_SHA256`
Review date: `REQUIRED_DATE`
Reviewer: `REQUIRED_REVIEWER_IDENTITY`

## 1. Identity

| Check | How to verify | Result |
|---|---|---|
| Chain ID is exactly the approved value | Compare with the F1 decision record | |
| Network ID is exactly the approved value | Compare with the F1 decision record | |
| Genesis time matches the approved activation schedule | Compare with the F1 decision record | |
| No field contains a placeholder token | `svc-node mainnet verify` | |

## 2. Allocations

| Check | How to verify | Result |
|---|---|---|
| Four allocation addresses, none repeated | `svc-node mainnet verify` | |
| Every address appears in the allocation wallet register with a custodian | Cross-read the register | |
| Allocation sum equals the approved supply exactly | `svc-node mainnet verify` | |
| Vesting tranches match the approved schedule | Compare with the F1/F4 decisions | |

## 3. Staking

| Check | How to verify | Result |
|---|---|---|
| Every staking operator has a liquid allocation at genesis | `svc-node mainnet verify` | |
| Validator count meets the founder-approved floor | Count `validators` | |
| Operators are distinct and match the operator register | Cross-read the register | |
| No signer uses `mode=file` | Inspect `validators[].signer.mode` | |
| Numeric parameters equal the approved values, not the proposed ones | Compare with the F2 decision record | |

## 4. Governance and activation

| Check | How to verify | Result |
|---|---|---|
| `governance.enabled` is false | Inspect the manifest | |
| Governance decision ID, authority and model are the approved strings | Compare with the F3 decision record | |
| Approval registry is empty | Inspect the manifest | |
| `activation.decision_id` matches `authorization.decision_id` | `svc-node mainnet verify-authorization` | |
| `activation.approved_at` is not in the future and not after genesis time | `svc-node mainnet verify` | |

## 5. Authorization

| Check | How to verify | Result |
|---|---|---|
| Signatures come from the approved trust set only | `svc-node mainnet verify-authorization` | |
| Distinct keys meet the approved threshold; no key counts twice | `svc-node mainnet verify-authorization` | |
| The signed statement covers this exact manifest digest | Read the authorization statement | |

## 6. Reproducibility

| Check | How to verify | Result |
|---|---|---|
| Genesis rebuilt from the manifest is byte-identical | `svc-node mainnet build-genesis` twice, compare hashes | |
| The published genesis hash matches the rebuild | `svc-node mainnet verify-genesis --expect-sha256` | |
| The release bundle hash matches the published value | `verify-package.sh` plus an independent rebuild | |

## 7. Outcome

- [ ] All checks pass and the digest is frozen for signing.
- [ ] A check failed. Record which, and do not sign.

Signature: `REQUIRED_SIGNATURE_BLOCK`
