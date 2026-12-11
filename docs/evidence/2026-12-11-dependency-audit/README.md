# Dependency and vulnerability audit evidence — 2026-12-11

Scope: Go node module (`node/`) on a disposable local test setup. No economic,
governance or mainnet parameter is touched.

## Result

`govulncheck` reports **0 called vulnerabilities** after remediating
GO-2026-7052. Exit code is 0.

Before (Go 1.26.12, `golang.org/x/net v0.60.0`), exit code 3:

```
Vulnerability #1: GO-2026-7052
    Excessive CPU usage in ReverseProxy when forwarding many trailers in
    net/http/httputil
  Module: golang.org/x/net
    Found in: golang.org/x/net@v0.60.0
    Fixed in: golang.org/x/net@v0.64.0
    Example traces found:
      #1: internal/signer/guard.go:146:26: signer.acquireStateLock calls
          fmt.Fprintf, which eventually calls
          http2.responseWriterState.writeChunk
```

After (Go 1.26.12, `golang.org/x/net v0.65.0`), exit code 0:

```
No vulnerabilities found.

Your code is affected by 0 vulnerabilities.
This scan also found 0 vulnerabilities in packages you import and 2
vulnerabilities in modules you require, but your code doesn't appear to call
these vulnerabilities.
```

## Changes

`node/go.mod` / `node/go.sum` only:

| Module | Before | After |
|---|---|---|
| `golang.org/x/net` | v0.60.0 | v0.65.0 |
| `golang.org/x/crypto` | v0.57.0 | v0.61.0 |
| `golang.org/x/sys` | v0.48.0 | v0.51.0 |
| `golang.org/x/term` | v0.46.0 | v0.49.0 |
| `golang.org/x/text` | v0.42.0 | v0.45.0 |

The `x/*` modules are bumped together because `x/net v0.65.0` requires
`x/crypto v0.61.0`, `x/sys v0.51.0`, `x/term v0.49.0` and `x/text v0.45.0`.
The Go directive stays at `go 1.26.0`; CI already uses Go 1.26.12.

## Call path

The reported trace is
`internal/signer/guard.go:146` (`signer.acquireStateLock` → `fmt.Fprintf` →
`http2.responseWriterState.writeChunk`). The vulnerable symbol is
`golang.org/x/net/http2.responseWriterState.writeChunk`. With `x/net v0.65.0`
the symbol no longer comes from an affected range, and `govulncheck` no longer
reports any called vulnerability. No source change was needed.

## Remaining module-only findings

`govulncheck -show verbose` reports two findings that are not reachable from
SVC code. They are recorded for transparency, not suppressed:

| ID | Component | Fixed in | Note |
|---|---|---|---|
| GO-2026-7038 | Go standard library (`go1.26.12`) | `go1.27.5` | Requires a newer Go toolchain than the pinned CI version. Not called. |
| GO-2025-3442 | `github.com/cometbft/cometbft v0.38.27` | `v1.0.1` | Fix is a major-version upgrade of the consensus dependency. Not called. |

Both pre-date this change. Upgrading either is a separate, larger change and
was not bundled here.

## Verification

```
cd node
GOTOOLCHAIN=go1.26.12 go mod verify   # all modules verified
GOTOOLCHAIN=go1.26.12 go vet ./...    # no findings
GOTOOLCHAIN=go1.26.12 go test ./... -count=1        # all packages pass
GOTOOLCHAIN=go1.26.12 go test -race ./... -count=1  # all packages pass
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./cmd/svc-node ./cmd/svc-wallet
GOTOOLCHAIN=go1.26.12 govulncheck ./...              # exit 0
```

## Artifacts

| File | Contents |
|---|---|
| `govulncheck-before.txt` | Pre-change scan, GO-2026-7052 called, exit 3 |
| `govulncheck-after.txt` | Post-change scan, 0 called, exit 0 |
| `govulncheck-after-verbose.txt` | Post-change scan with module-only findings |
| `go-mod-verify.txt` | `go mod verify` output |
| `go-vet.txt` | `go vet` output (empty = clean) |
| `go-test.txt` | `go test ./... -count=1` output |
| `go-race.txt` | `go test -race ./... -count=1` output |

See `SHA256SUMS` for digests.

## Limits

- Reachability scan only, not a manual security audit (D11 remains open).
- Covers the Go module. Rust dependencies are covered by `cargo test --locked`,
  not `cargo audit`.
- A clean scan does not prove the absence of vulnerabilities and does not
  authorize any public network.
