# shipped template guard

Date: 2026-12-15. Branch: `fix/shipped-template-regression-2026-12-15`.
Evidence class: `REPO`.

## Gaps

1. Nothing tested that the profiles the binary ships are refused as they ship.
   `scripts/check-repo-safety.sh` proves that each of `config/mainnet.toml`,
   `config/testnet.toml` and `config/devnet.toml` still contains some `REQUIRED_`
   token, but no test loaded them through `ProfileConfig::load` +
   `validate`, so a template that lost its placeholders would only be noticed by
   an operator on a real host.
2. The same check passes when a real address is added next to the placeholders.
   A 43-character `svc…` address has no checksum, so a leaked value in a shipped
   profile is used without a human comparing it.

## Change

| File | Change |
|---|---|
| `src/config.rs` | `shipped()` loads each embedded template from a temp file; `every_shipped_template_is_refused_until_an_operator_fills_it` asserts an error for mainnet, testnet and devnet; `shipped_mainnet_template_still_names_its_placeholders` asserts the messages still name `REQUIRED` |
| `scripts/check-repo-safety.sh` | section 10 fails when `config/*.toml` or `config/*.json` contains a production-shaped `svc[0-9a-f]{40}` address |

The scan covers `config/` only: Go test fixtures and evidence logs keep their
synthetic addresses on purpose, and a repository-wide ban would either break
them or need an allowlist that hides a real leak.

## Tests

`cargo test --bin svc-validator`: 38 passed (was 36). Section 2 of `checks.txt`
feeds a filled testnet document through the same assertion and shows it failing,
so the loop is not vacuous. Section 4 appends an address to
`config/mainnet.toml` and shows the safety check failing; the file is restored.

## Non-claims

- `REPO` evidence only. No production key, address, genesis or network exists.
- The guard rejects a shape, not an approved value: the founder still supplies
  the four allocation addresses and the custodians.
