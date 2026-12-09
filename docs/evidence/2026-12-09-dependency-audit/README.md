# Dependency and vulnerability audit evidence — 2026-12-09

Scope: Go node module (`node/`), local CI and disposable testnet engineering.
No economic, governance or mainnet parameter is touched.

## Result

`govulncheck` reports **0 called vulnerabilities** after remediation.

Before: Go 1.25.0 toolchain, `golang.org/x/net v0.58.0`.

```
Your code is affected by 36 vulnerabilities from the Go standard library.
This scan also found 18 vulnerabilities in packages you import and 13
vulnerabilities in modules you require, but your code doesn't appear to call
these vulnerabilities.
```

After: Go 1.26.12 toolchain, `golang.org/x/net v0.60.0` (plus `x/crypto
v0.57.0`, `x/sys v0.48.0`, `x/term v0.46.0`, `x/text v0.42.0`).

```
No vulnerabilities found.
Your code is affected by 0 vulnerabilities.
This scan also found 0 vulnerabilities in packages you import and 4
vulnerabilities in modules you require, but your code doesn't appear to call
these vulnerabilities.
```

The four module-only findings are not reachable from SVC code and are reported
for transparency, not suppressed.

## Changes

- CI `GO_VERSION` 1.25.0 -> 1.26.12, and `node/go.mod` `go` directive -> 1.26.0.
- Upgraded `golang.org/x/net` to v0.60.0 and related `x/*` modules via `go get`
  and `go mod tidy`.
- New `security-audit` CI job: `go mod verify` then `govulncheck v1.10.0 ./...`.

## Verification

```
cd node
GOTOOLCHAIN=go1.26.12 go mod verify   # all modules verified
GOTOOLCHAIN=go1.26.12 go vet ./...    # no findings
GOTOOLCHAIN=go1.26.12 go test ./... -count=1   # all packages pass
GOTOOLCHAIN=go1.26.12 govulncheck ./...        # exit 0
```

## Artifacts

| File | SHA-256 |
|---|---|
| `govulncheck.txt` (after, clean) | `cd603802373c0ab24cb1e859ec21635183b92cc81aeb083b21f3061103e3822f` |
| `govulncheck-before.txt` (Go 1.25.0) | `da04a8921cac3a21bc462bd9a99cf142d2324812ebb99a0a39e4f33100a6c4a9` |
| `go-mod-verify.txt` | `b4537ed75f533f993f371954de47e42a793b8e5b0587577de7e27fb3e50696bd` |
| `go-test.txt` | `8ead9b14d5d94d8f5c3047797610de44cf3592863cbc85a1b526ed4e3c0ef2b0` |
| `go-vet.txt` (empty = no findings) | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |

## Limits

- This is a reachability scan, not a manual security audit (D11 remains open).
- It covers the Go module; Rust dependencies are covered by the existing
  `cargo test --locked` job, not by `cargo audit`.
- A clean scan does not prove the absence of vulnerabilities or authorize any
  public network.
