# The release bundle binds its binaries to its SBOM

Status: repository evidence (`REPO`). This does not close E2. The signing
ceremony, the signer threshold and the independent verifier remain `FOUNDER-AUTH`
and `REAL-WORLD`.

## Gap

Three things were true before this change:

1. `scripts/sbom.py` recorded the commit and the digests of `node/go.mod`,
   `node/go.sum` and `Cargo.lock`, but not the digests of the binaries it was
   shipped beside. The SBOM described dependencies, not artefacts.
2. `BUILD-INFO.txt` recorded `sbom_sha256` and each binary digest, and nothing
   ever compared them to the files.
3. `scripts/laptop/install.sh`, `scripts/laptop/install.ps1` and
   `scripts/verify-package.sh` checked `MANIFEST.sha256`, which the packer
   regenerates. A binary swapped together with a fresh manifest therefore
   installed cleanly.

There is no `sbm_sha256` spelling anywhere in the repository; the key is
`sbom_sha256` in all four producers (`package-laptop.sh`, `package-devnet.sh`,
`package-devnet.ps1`, `build-windows.ps1`).

## Change

- `sbom.py --artifacts DIR` records `artifacts`, a sorted map of file name to
  SHA-256. A symlink, a subdirectory or an empty directory is refused, because
  the SBOM must name the bytes that are shipped.
- `package-laptop.sh` passes `--artifacts "$stage/bin"`, so one SBOM describes
  both the dependency set and the four binaries.
- `verify-package.sh` binds the bundle: `BUILD-INFO.txt` must name the SBOM it
  ships, `sbom.json` must hash to that value, every `bin/` file must be named in
  `artifacts` and match, every artifact must be shipped, and `BUILD-INFO.txt`'s
  per-binary rows must agree with both. `--expect-sbom-sha256` pins a digest
  obtained out of band.
- `install.sh` and `install.ps1` check the same invariants before copying
  anything, and install `sbom.json` beside `BUILD-INFO.txt`.
- A laptop package must declare an SBOM. A package that declares none
  (`product=svc-devnet`, `product=svc-validator`) still installs, and both
  verifiers print `sbom=not-declared` rather than implying a check they did not
  run.

## Reproduction

Built from this branch with `./scripts/package-laptop.sh --out /tmp/dist-laptop
--version 0.1.0 --targets linux/amd64`:

```
$ scripts/verify-package.sh /tmp/dist-laptop/svc-laptop-0.1.0-linux-amd64.tar.gz
ok: svc-laptop-0.1.0-linux-amd64.tar.gz sha256=379600fb... manifest=ok sbom=ok pe_x64_checked=0 binaries_run=svc-node,svc-launcher,cometbft
```

`sbom.json` named `cometbft`, `svc-launcher`, `svc-node` and `svc-wallet` with
the same digests as `BUILD-INFO.txt`. A second build of the same tree produced
the same archive digest `379600fb4c87da3ae954ea2bbf4849aeded2c421c31e476e7350118b607023be`,
so recording the artefacts did not cost reproducibility.

Tampering with that archive - `bin/svc-wallet` replaced by a different script and
`MANIFEST.sha256` regenerated - produced:

```
$ scripts/verify-package.sh tampered.tar.gz --sums SHA256SUMS.txt
artifact digest mismatch: bin/svc-wallet
FAIL: the bundle does not match its SBOM
$ ./scripts/install.sh --prefix /tmp/tamper-prefix
artifact digest mismatch: bin/svc-wallet
package SBOM verification failed
```

The installer exited 1 and created no prefix. Pinning the good digest with
`--expect-sbom-sha256` passed; a wrong digest exited 1. The untampered archive
installed and left `share/svc/sbom.json` in place.

## Tests

`python3 scripts/test_sbom.py` (29 tests) adds artefact digests, stability,
change-detection, and the missing, empty, symlinked and nested-directory
refusals. `bash scripts/test-verify-package.sh` adds a swapped binary, a
rewritten SBOM, a missing SBOM, a laptop bundle with no SBOM, an SBOM that omits
a binary, a `not-declared` product, and both pin outcomes. `bash
scripts/laptop/test-install.sh` adds the same refusals for the installer plus the
installed `sbom.json`. `scripts/laptop/test-install.ps1` adds the swapped-binary
and no-SBOM cases for Windows.

## Boundary

`REPO` evidence only. The digests prove internal consistency and let an operator
pin an expected SBOM; they do not prove authorship. Closing E2 still needs the
founder signing ceremony, the approved signer threshold and an independent
verifier.
