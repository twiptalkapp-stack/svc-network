# Package verifier: MANIFEST.sha256 must cover the whole archive

Date: 2026-12-14. Branch: `fix/package-manifest-coverage-2026-12-14`.
Evidence class: `REPO`.

## Gap

`scripts/verify-package.sh` verified that every file *named in* `MANIFEST.sha256`
matched its hash. It never checked the reverse direction, so a member that the
manifest does not name was invisible:

- an extra `bin/svc-node.sh` that a shell might pick up before `bin/svc-node`;
- a shadowing `lib/*.dll` next to a Windows executable;
- a stale binary left over from an earlier build;
- any file placed next to the package directory inside the archive.

The archive SHA-256 in `SHA256SUMS` only helps when the operator obtained that
hash out of band. Once someone re-signs the archive hash, the per-file manifest
is the remaining integrity check, and it had this hole.

## Fix

`check_manifest_covers_archive` walks the extracted archive and fails when a
regular file is not listed in `MANIFEST.sha256`, including files outside the
directory that holds the manifest. `MANIFEST.sha256` itself is exempt. Manifest
lines are normalised (`./` prefix, `*` binary marker), so both packagers'
layouts work: `package-devnet.sh` writes `./bin/...`, `package-laptop.sh`
writes `bin/...`.

Nothing else changed: archive hash, per-file hash, forbidden-file and PE
architecture checks keep their behaviour.

## Tests

`scripts/test-verify-package.sh` gained three cases:

| Case | Expectation |
|---|---|
| tar package with an unlisted `bin/svc-node.sh` | rejected |
| zip package with an unlisted `bin/extra.dll` | rejected |
| file next to the package directory (`stray.txt`) | rejected |
| manifest naming a file absent from the archive | rejected (unchanged behaviour, now covered) |

Reverting the coverage call makes the first case fail, so the test pins the
behaviour (`checks.txt`).

Real archives are covered by the existing CI jobs that run the verifier on the
devnet and laptop packages, so the rule is exercised on genuine output rather
than fixtures only.

## Non-claims

`REPO` evidence. The verifier still cannot show that the binary corresponds to
the published source, that the operator obtained `SHA256SUMS` through a trusted
channel, or that the build was reproducible. Those stay with the release
signing and independent-verification gates.
