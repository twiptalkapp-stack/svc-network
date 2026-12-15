# The validator bundle binds its binary to its SBOM

| Field | Value |
|---|---|
| Gate | E2 |
| Class | `REPO` |
| Status | repository evidence only; E2 stays BLOCKED on the signing ceremony, the signer threshold and the independent verifier |
| Verified by | `build-windows.yml` on the pull request head (native Windows MSVC build, then `verify-artifact.ps1`) |

## Gap

`build-windows.ps1` wrote `bin/svc-validator.exe`, `BUILD-INFO.txt` and
`MANIFEST.sha256`, and `verify-artifact.ps1` compared the package with that
manifest. The manifest is written by the same script as the archive, so the pair
only proved the package agreed with itself: a swapped binary with a fresh
manifest passed. The validator bundle also carried no `sbom.json`, so it had no
statement of the binary it ships. This is the class of fail-open that entry 1.77
closed for the laptop bundle.

## Change

`scripts/check_bundle.py` is now the single implementation of what a bundle says
about itself: `BUILD-INFO.txt` parsing (earliest separator wins, repeated key
refused), manifest coverage (every file, no strays beside the package root), the
version identity, and the binding of each binary to the SBOM. It is shared so
the Linux verifier and the Windows verifier cannot drift apart.

- `verify-package.sh` calls it instead of its own inline copies of those checks.
- `build-windows.ps1` writes `sbom.json` (`svc-sbom-v1`, one artefact,
  `svc-validator.exe`), records `sbom_sha256` and `svc_validator_sha256` in
  `BUILD-INFO.txt`, and ships `scripts/check_bundle.py` so the packaged verifier
  is self-contained.
- `verify-artifact.ps1` runs the checker against the extracted package.
- `build-windows.yml` gains a step that rewrites the SBOM's artefact digest,
  makes `BUILD-INFO.txt` and `MANIFEST.sha256` agree with the rewritten SBOM, and
  requires `verify-artifact.ps1` to fail. Only the binding to the bytes is wrong,
  so the CLI and PE checks still pass; the failure must come from the binding.

## Tests

`scripts/test_check_bundle.py` (12 tests, `python3`, run in `devnet.yml`):

- a laptop bundle binds its four binaries and reports `sbom=ok`;
- a validator bundle written the way PowerShell writes it — UTF-8 with BOM and
  CRLF in `BUILD-INFO.txt` — is accepted;
- a validator bundle may not ship another binary (`does not ship: svc-helper`);
- a bundle with no SBOM reports `not-declared` rather than `ok`;
- a laptop bundle must declare an SBOM, including when its product is relabelled;
- a repeated key, a colon in a value, a swapped binary with a fresh manifest, a
  file beside the package root, an expected SBOM digest mismatch and manifest
  entries written as `./bin/x` are each handled.

`scripts/test-verify-package.sh` (unchanged cases, now exercising the shared
module) still refuses bad checksums, forbidden files, manifest gaps, ambiguous
keys, relabelled products, unsafe paths, unexpected binaries, symlinks, SBOM
mismatches and disagreeing versions, and accepts the real devnet and laptop
shapes.

## Reproduction

```
$ python3 scripts/test_check_bundle.py
Ran 12 tests in 0.5s
OK

$ scripts/verify-package.sh /tmp/dist-laptop5/svc-laptop-0.1.0-linux-amd64.tar.gz
ok: ... manifest=ok sbom=ok pe_x64_checked=0 binaries_run=svc-node,svc-launcher,cometbft
```

## Gate effect

None. The validator bundle now names its binary and a verifier can refuse a
package that only agrees with itself. Nothing here signs or authenticates the
release; E2 stays BLOCKED.
