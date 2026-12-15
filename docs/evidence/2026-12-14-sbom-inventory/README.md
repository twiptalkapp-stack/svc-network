# Dependency inventory (SBOM) for the release package

Date: 2026-12-14
Evidence class: `REPO`
Gate: E2 (signed release, reproducible build, independent verification)

## The gap

The action package for E2 lists an SBOM among the release prerequisites and the
repository produced none. The laptop package carried `BUILD-INFO.txt` with the
hash of each binary and `MANIFEST.sha256` with the hash of each file, so an
operator could tell whether a file changed. Nothing said which dependencies the
build claimed, so two builders could not compare the dependency set at all, and
a reviewer had to read `go.mod`, `go.sum` and `Cargo.lock` by hand.

## The change

`scripts/sbom.py` reads the lock files that already pin the build and writes
`sbom.json`:

- `node/go.mod`: module path, Go directive, every `require` (with the
  `indirect` flag) and every `replace`.
- `node/go.sum`: every module, version and hash.
- `Cargo.lock`: every package with its version, source and checksum.

Every list is sorted, JSON keys are sorted and there is no timestamp, host name
or environment field, so one commit produces one byte string on any host. A
mismatched digest therefore means the dependency set changed, not the clock.

`--expect-sha256` pins the rendered document and fails closed on a mismatch,
which is the same shape as the launcher's `--expect-digest` pin.

`scripts/package-laptop.sh` now writes `sbom.json` into the package stage and
records `sbom_sha256` in `BUILD-INFO.txt`. `MANIFEST.sha256` covers it
automatically, so the installers' manifest-coverage rule applies to it too.

## Output for this commit

```
$ python3 scripts/sbom.py --out /tmp/sbom.json
wrote /tmp/sbom.json sha256=1a1ab9ce2144f9028e524fb0b82d6e864479c74543344bb278ca6293f5f5edc1

{"go_replaces": 0, "go_requires": 62, "go_sum_entries": 324, "rust_packages": 1}
module github.com/twiptalkapp-stack/svc-network/node, go directive 1.26.0
rust: [{"name": "svc-validator", "version": "0.1.0", "checksum": "", "source": ""}]
```

Two runs in a row produced identical bytes
(`cmp /tmp/sbom1.json /tmp/sbom2.json`).

## Tests

`scripts/test_sbom.py`, 15 cases, wired into the `unit` CI job:

| Case | What it protects |
|---|---|
| require block and single-line both read | a dependency cannot hide in the other form |
| replace recorded | a local replacement is visible, not silently dropped |
| malformed require / go.sum rejected | a parser that half-reads a file cannot claim completeness |
| go.sum sorted and complete | the digest is order-independent |
| Cargo packages sorted with checksums | Rust dependencies are inventoried, not only the local crate |
| byte-identical across runs | reproducibility |
| no clock or host field | a rebuild cannot differ by environment |
| counts match the lists | a summary cannot disagree with the body |
| missing lock file fails closed | exit 2 with the path named |
| changed dependency changes the digest | the digest is a real function of the dependency set |
| `--expect-sha256` match, mismatch, malformed | the pin fails closed (rc 0 / 3 / 2) |
| `--out` equals stdout | the packaged file is the checked file |
| this repository builds a consistent SBOM | the real lock files parse |
| commit matches `git rev-parse HEAD` | the inventory names the commit it describes |

```
$ python3 scripts/test_sbom.py
Ran 15 tests in 0.040s
OK
```

## What this is not

- It is inventory, not attestation. It records what the build claims, not proof
  that the artifact was produced from it. That requires the signed release and
  the independent rebuild that E2 still waits on.
- It is not an SBOM standard format (SPDX or CycloneDX). A standard format can
  be adopted when the release tooling that consumes it is chosen; the current
  shape is what the repository can verify offline today.
- The launch bundle (`svc-launcher bundle create`) does not yet carry an SBOM or
  bind one to its artifacts. That is the next step in this series.
- No gate moved. E2 stays BLOCKED on release keys, the signing ceremony, the
  independent verifier and the separate security review.
