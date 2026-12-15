# <Gate ID> <one-line decision>

Copy this file to `docs/evidence/<YYYY-MM-DD>-<gate>-<short-name>/DECISION.md`,
fill every field, and add a `SHA256SUMS` for the directory.

| Field | Value |
|---|---|
| Gate | F1 / F2 / F3 / F4 / F5 / F6 / E2 |
| Decided by | name, role |
| Decided at | ISO-8601 UTC |
| Policy basis | link to the approved decision this implements, or `new decision` |
| Scope | exactly what this decision fixes, and what it does not |

## Values

| Name | Value | Where it is consumed |
|---|---|---|
|  |  | `config/mainnet.toml` / manifest / genesis |

## What this does not decide

List the adjacent values this decision leaves open, so a later reader does not
assume more than was approved.

## Verification

```
<exact command that proves the values are accepted>
<its output>
```

## Sign-off

| Role | Name | Date | Signature or note |
|---|---|---|---|
| Founder |  |  |  |
| Second reviewer |  |  |  |
