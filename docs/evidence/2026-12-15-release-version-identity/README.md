# A bundle states one version

| Field | Value |
|---|---|
| Gate | E2 |
| Class | `REPO` |
| Status | repository evidence only; E2 stays BLOCKED on the signing ceremony, the signer threshold and the independent verifier |

## Gap

A package names its release in three places: the archive name an operator
downloads and pins, `VERSION` inside the bundle, and `version` in
`BUILD-INFO.txt`. Nothing compared them. A bundle could ship `VERSION=0.2.0`,
`version=0.1.0` and be published as `svc-laptop-0.9.9-linux-amd64.tar.gz`, and
`verify-package.sh`, `install.sh` and `install.ps1` would all accept it. For a
frozen manifest digest (F6) and for an independent verifier (E2) that is a real
problem: the digest identifies bytes, but the bundle would not identify a
release.

## Change

`scripts/verify-package.sh` gains `check_version_identity`, and `install.sh` and
`install.ps1` perform the same comparison before copying any file:

- `BUILD-INFO.txt` must state a `version`, once.
- If `VERSION` exists it must equal that value, and a bundle that ships
  `bin/svc-wallet` or `bin/svc-launcher` must have a `VERSION` file, so deleting
  it is not a way to skip the comparison.
- If the archive or directory name contains a `major.minor.patch` token it must
  equal that value.

A failure names the disagreement, for example
`VERSION says 0.2.0, BUILD-INFO.txt says 0.1.0` or
`archive name says 0.9.9, BUILD-INFO.txt says 0.1.0`.

## Tests

`scripts/test-verify-package.sh`: `VERSION` that disagrees with `BUILD-INFO.txt`,
a laptop bundle with `VERSION` removed, and an archive renamed for another
release are each refused. The devnet fixture is renamed to the real
`svc-devnet-0.1.0-linux-x64.tar.gz` and still verifies, because a devnet bundle
ships no `VERSION` and its name agrees with `BUILD-INFO.txt`.

`scripts/laptop/test-install.sh` and `scripts/laptop/test-install.ps1`: the same
three refusals, before any file is copied.

## Reproduction

Against the bundle built from this branch
(`sha256=a8dffed51806935d6490e71313b3be3b8e603293635ac3de1e1c60f9682091e0`):

```
$ scripts/verify-package.sh /tmp/dist-laptop5/svc-laptop-0.1.0-linux-amd64.tar.gz
ok: ... manifest=ok sbom=ok pe_x64_checked=0 binaries_run=svc-node,svc-launcher,cometbft

$ # VERSION rewritten to 0.2.0, MANIFEST.sha256 regenerated
version-mismatch   VERSION says 0.2.0, BUILD-INFO.txt says 0.1.0

$ # VERSION deleted, MANIFEST.sha256 regenerated
version-absent     laptop package has no VERSION file

$ # same tree republished as svc-laptop-0.9.9-linux-amd64.tar.gz
renamed            archive name says 0.9.9, BUILD-INFO.txt says 0.1.0
```

## Gate effect

None. This makes a bundle name exactly one release; it does not authenticate
that release. The signed release, the signer threshold and the independent
verifier remain `FOUNDER-AUTH` and `REAL-WORLD`.
