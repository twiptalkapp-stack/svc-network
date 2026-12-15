# The laptop installer and the package verifiers read a bundle the same way

| Field | Value |
|---|---|
| Gate | E2 (supply chain), O1 |
| Class | `REPO` |
| Status | repository evidence; the package jobs in `devnet.yml` rebuild and re-verify on the PR head |
| Follows | register 1.79, which recorded "point the laptop installer at the shared checker" as the next increment |

## Why

`scripts/laptop/install.sh` carried its own copy of the bundle rules: a
`verify_manifest` that checked coverage, symlinks and checksums, and a
`verify_build_info` that re-implemented the version identity and the SBOM
binding in bash plus an inline Python heredoc. `scripts/verify-package.sh` and
`scripts/verify-artifact.ps1` already used `scripts/check_bundle.py`. Three
readers of one format is three chances to disagree, and the installer is the
one that runs on an operator's laptop.

## Change

- `scripts/laptop/install.sh` replaces both functions with one call:

  ```bash
  python3 "$SRC/scripts/check_bundle.py" "$SRC" "$(basename "$SRC")"
  ```

  and refuses to install when it fails. A package that does not ship the module
  is refused rather than installed unverified.
- `scripts/package-laptop.sh` copies `scripts/check_bundle.py` into both the
  Linux and the Windows stage, so the packaged installer can check itself. The
  module is covered by `MANIFEST.sha256` like every other file.
- `scripts/check_bundle.py`: a missing `MANIFEST.sha256` is now
  `MANIFEST.sha256 missing` instead of a traceback.
- `scripts/laptop/test-install.sh` stages the module and asserts the shared
  module's wording.

## Verification

Real package, built by `scripts/package-laptop.sh --targets linux/amd64`:

| Case | Result |
|---|---|
| extract and install | `svc-node`, `svc-wallet`, `svc-launcher`, `cometbft` installed under the prefix |
| append a byte to `bin/svc-wallet` | `manifest digest mismatch: bin/svc-wallet`, install refused |
| append a byte and refresh `MANIFEST.sha256` | `artifact digest mismatch: bin/svc-wallet`, install refused (the SBOM still binds the original bytes) |

Fixture suite: `scripts/laptop/test-install.sh` passes, including manifest
coverage, symlink refusal, ambiguous keys, SBOM omissions, version identity and
the overwrite rules.

## Still open

`scripts/laptop/install.ps1` keeps its PowerShell implementation. Folding it
onto the same module needs a Python dependency on Windows laptop installs, so it
is a separate decision; until then the parity risk is recorded here rather than
silently assumed away.
