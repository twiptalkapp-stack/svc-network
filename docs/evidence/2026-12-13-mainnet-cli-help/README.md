# Mainnet CLI help and dispatch (F5/F6) - 2026-12-13

Engineering evidence for the `svc-node mainnet` entry point.

## Gap

`svc-node help` listed `mainnet` as "Template, digest, verify, build-genesis or
verify-genesis". Two shipped subcommands, `authorization-statement` and
`verify-authorization`, were invisible, and the subcommand list was duplicated
in two error strings that could drift from the dispatch switch. The unknown
subcommand path returned the usage text without naming what the operator typed,
which made a typo look like a usage problem rather than a bad command.

## Change

| File | Change |
|---|---|
| `node/cmd/svc-node/mainnet_cmd.go` | One `mainnetSubcommands` list drives both usage errors; an unknown subcommand error names the input. |
| `node/cmd/svc-node/main.go` | Help entry lists every subcommand. |
| `node/cmd/svc-node/main_help_test.go` | Every subcommand appears in the help text and in the usage error; an unknown subcommand is rejected and named. |

## Properties the tests pin

- Adding a subcommand to the list without documenting it, or documenting one
  that is not dispatched, fails the test.
- `svc-node mainnet` and `svc-node mainnet bogus` both exit non-zero and print
  the full subcommand list.

## Non-claims

- Help text and dispatch only; no command behaviour, policy or gate changes.
- F5 and F6 remain BLOCKED on the founder items.
