# Validator recruitment package and intake checker

Date: 2026-12-14. Branch: `docs/validator-recruitment-2026-12-14`.
Evidence class: `REPO`.

## Gap

The repository could run a six-operator drill and verify its evidence, but had
no way to find or screen operators. F2 and O1 both depend on real independent
operators, and the existing kit starts at "everyone is accepted and has a
verified host".

## What was added

| File | Purpose |
|---|---|
| `docs/VALIDATOR-RECRUITMENT.md` | Eligibility, independence screening, infrastructure questionnaire, private-testnet onboarding, key-handling rules, handling of applications, non-claims |
| `config/operator-intake.example.json` | Fillable intake record with no personal data and no key material |
| `scripts/ops/check_operator_intake.py` | Fail-closed checker for intake records |
| `scripts/ops/test_check_operator_intake.py` | 16 tests |
| `.github/workflows/devnet.yml` | Runs the checker tests in the unit job |

Linked from `docs/physical/README.md`, `docs/physical/SIX-INDEPENDENT-OPERATOR-KIT.md`
and the `docs/OPERATIONS-READINESS.md` matrix (new "Operator recruitment" row).

## What the checker enforces

- the full schema, with unknown fields rejected so a typo cannot silently drop a
  declaration;
- no placeholder values, so a copied template cannot pass as a real record;
- no key material by value or by field name;
- every acknowledgement explicitly `true`, including "recruitment is not
  production activation" and "no reward is promised";
- `keys.watermark: true` and a supported custody model;
- x86_64/amd64 hosts and a supported P2P advertisement kind;
- `example: true` records are refused unless `--allow-example` is passed, so the
  template cannot be filed as a candidate;
- across files: `operator_id`, `asset_tag`, `machine_id` and SSH account owner
  must be distinct, otherwise the operators are not independent;
- a shared provider/region pair is a warning, not an error.

## Tests

```
$ python3 scripts/ops/test_check_operator_intake.py
Ran 16 tests in 0.17s
OK
```

Coverage: complete record, example refusal, missing field, unknown field,
placeholder, false acknowledgement, watermark, architecture, custody model,
empty drill windows, duplicate operator, duplicate machine ID, shared
provider/region warning, key-material value, secret-looking field name, and CLI
exit codes for good/bad/example/broken-JSON inputs.

Two mutation checks in `checks.txt` section 2 show the tests pin the behaviour:
disabling the semantic checks fails 6 cases, disabling cross-record uniqueness
fails the 2 duplicate cases.

## Explicitly not done

- No outreach. Nobody was contacted, nothing was published, and no applicant
  data exists.
- No reward, payment, token or Mainnet role is offered or implied.
- No production keys, genesis, signature, deployment or activation.
- F2 and O1 stay BLOCKED: a package is not an operator.

## Non-claims

`REPO` evidence only. The checker shows a record is complete, private and
internally consistent. It cannot show that the person behind it is independent,
that the host is physical, or that the drill was attended.
