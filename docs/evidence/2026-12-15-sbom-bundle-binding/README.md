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

## Independent fail-closed review

The first version of this change was reviewed adversarially against the built
archive. Three defects were found and fixed on the same branch.

1. **A relabelled product opted out of the SBOM.** The requirement was read from
   `BUILD-INFO.txt`, which the same attacker can rewrite, so
   `product=svc-devnet` plus a dropped `sbom_sha256` verified as `not-declared`.
   The requirement is now also decided by the archive name and by the bundle's
   shape: a bundle that ships `bin/svc-wallet` or `bin/svc-launcher` is a laptop
   bundle, and relabelling the product or renaming the archive cannot remove
   that without also removing a binary the operator expects.
2. **A `key=value` row with a colon in the value was split at the colon.** The
   real devnet `BUILD-INFO.txt` contains
   `build_epoch_utc=2026-12-15T00:00:00Z`; the parser read the key as
   `build_epoch_utc=2026-12-15T00`. All three parsers now take the earliest
   separator, and a devnet-format fixture pins it.
3. **A tar member could be a symlink.** Every digest check follows links, so
   `bin/svc-node -> /etc/passwd` hashed consistently against a manifest and an
   SBOM written for it. `verify-package.sh` now refuses any non-regular entry in
   the extracted tree, as `install.sh` already did.

The review also removed two silent ambiguities: a repeated `BUILD-INFO.txt` key
is refused instead of letting one reader take the first value and another the
last, and `package` together with `product` is refused as a contradiction. A
line that is not a key/value pair, an empty key or value, a `sbom_sha256` that is
not 64 hex characters, an unknown `schema`, an artifact path outside `bin/`, and
an extra binary that the SBOM, manifest and `BUILD-INFO.txt` all agree on are
each refused.

| Case, run against the built archive | Result |
|---|---|
| unmodified `svc-laptop-0.1.0-linux-amd64.tar.gz` | `manifest=ok sbom=ok` |
| `bin/svc-wallet` replaced, manifest regenerated | `artifact digest mismatch: bin/svc-wallet` |
| product relabelled, `sbom_sha256` dropped, archive renamed to `bundle.tar.gz` | `laptop package does not declare sbom_sha256` |
| second `sbom_sha256` appended | `BUILD-INFO.txt repeats the key sbom_sha256` |
| `product: svc-devnet` added alongside `package:` | `BUILD-INFO.txt declares both package and product` |
| `bin/svc-helper` added and named in the SBOM | `SBOM names binaries a laptop bundle does not ship: svc-helper` |
| `bin/svc-wallet` replaced by a symlink, SBOM and manifest rewritten | `package contains a non-regular entry: bin/svc-wallet` |
| unmodified archive, `scripts/install.sh` | exit 0, `share/svc/sbom.json` installed |

## Reproduction

Built from this branch with `./scripts/package-laptop.sh --out /tmp/dist-laptop
--version 0.1.0 --targets linux/amd64`:

```
$ scripts/verify-package.sh /tmp/dist-laptop/svc-laptop-0.1.0-linux-amd64.tar.gz
ok: svc-laptop-0.1.0-linux-amd64.tar.gz sha256=9b24c58a... manifest=ok sbom=ok pe_x64_checked=0 binaries_run=svc-node,svc-launcher,cometbft
```

The archive digest is `9b24c58a4f786a95bba93b2a6340cdee3f6b3a8241f4d77cab1b249135b638b9`
after the review fixes (the earlier `379600fb...` archive predates the hardened
`scripts/install.sh` that ships inside it). The binaries themselves did not
change: `svc-node` is `f28e05a7...` in both builds, and a rebuild of the final
tree reproduced `9b24c58a...` byte for byte.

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
