# Doctor RPC config checks fail closed

Date: 2026-12-14. Branch: `fix/doctor-rpc-config-hardening-2026-12-14`.
Evidence class: `REPO`.

## Finding

`svc-node doctor` decided whether the RPC configuration was safe by searching
the whole config file for literal strings:

```go
if strings.Contains(cfg, "unsafe = true") { ... }
if strings.Contains(cfg, `cors_allowed_origins = [""]`) ||
   strings.Contains(cfg, `cors_allowed_origins = ["*"]`) { ... }
```

Both checks fail open on ordinary formatting:

| Config text | Old result | Correct result |
|---|---|---|
| `unsafe=true` | `ok` | `error` |
| `unsafe = true # temporary` | `error` (accidental hit) | `error` |
| `cors_allowed_origins = ["*", "https://a.example"]` | `ok` | `error` |
| `cors_allowed_origins = [ "https://a.example", "*", ]` (multiline) | `ok` | `error` |
| `[instrumentation]` `unsafe = true` | `error` (false positive) | `ok` |

The operator-facing check therefore reported "RPC CORS is empty" for a config
that allowed every origin. Severity: medium. The generated config is already
safe (loopback, empty CORS), so the defect affects hand-edited configs and
configs produced by other tooling, which is exactly when an operator relies on
`doctor`.

## Fix

`node/cmd/svc-node/rpc_config.go` parses the config by section and key
(`tomlLookup`) instead of searching the file. Values are compared semantically:
booleans accept quoted and unquoted forms, CORS lists are split into elements so
`"*"` is found anywhere in the list, and comments are stripped without cutting a
`#` inside a quoted string.

One new check was added in the same place: `rpc_bind` warns when `[rpc] laddr`
is not loopback. CometBFT RPC has no authentication and no rate limiting, so an
exposed RPC endpoint is reachable by anyone who can route to it. The doctor now
says so instead of staying silent.

`rpcConfigChecks(cfg string) []doctorCheck` is separated from `cmdDoctor` so the
decisions are tested directly against config text.

## Tests

`node/cmd/svc-node/rpc_config_test.go`: section scoping, comment stripping,
multiline lists, CORS element parsing, loopback parsing (v4, v6, `localhost`,
unix socket, wildcard, private address, garbage), the generated defaults, every
formatting variant in the table above, keys outside `[rpc]`, and the devnet p2p
warning including the absent-key default.

Mutation check: restoring the old `strings.Contains` logic fails
`TestRpcConfigChecksRejectFormattingVariants` and
`TestRpcConfigChecksIgnoreOtherSections` (`checks.txt`). The tests detect the
defect, not just the new code.

## Boundaries

`REPO` evidence. No policy change, no new configuration default, no protocol
change. The warning is advisory: a validator that must expose RPC still can, and
the runbook tells the operator to firewall it. Simulation cannot prove that a
real deployment is firewalled.
