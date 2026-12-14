# Installers refuse archive members the manifest does not list

Date: 2026-12-14. Branch: `fix/installer-manifest-coverage-2026-12-14`.
Evidence class: `REPO`.

## Gap

`scripts/verify-package.sh` now rejects unlisted archive members, but operators
do not always run it. The documented flow extracts the archive and runs
`scripts/install.sh` (Linux) or `scripts/install.ps1` (Windows). Both installers
did their own one-directional check: hash every file the manifest names, then
copy `bin/svc-node`, `bin/svc-wallet`, `bin/svc-launcher` and `bin/cometbft`
into the user prefix and `share/svc`.

So on the Windows path, where `verify-package.sh` is not available natively, an
added file could still be installed. Neither installer had any test.

## Fix

`install.sh` gains `verify_manifest`, which keeps the hash check and then
compares the manifest's file list with the files present. `install.ps1` gains
the same rule in `Verify-Manifest`, plus a check that every manifest entry has a
file. Both refuse the package before creating the prefix or copying anything, so a
rejected package leaves the filesystem as it was.

The comparison is a symmetric difference, so a manifest entry with no file also
fails. Paths are normalised for `./` and `\` prefixes and for CRLF manifests.

## Tests

| File | Cases |
|---|---|
| `scripts/laptop/test-install.sh` | good package installs four binaries plus docs, config and manifest; unlisted file refused with no binary installed; tampered binary refused; manifest entry without a file refused; overwrite refused without `--force`, allowed with it |
| `scripts/laptop/test-install.ps1` | the same five cases on Windows, using a real PE from `System32` as the fixture binary |

Both run in CI: the bash test in the `unit` job, the PowerShell test in the
`Windows x64 build, tests and package` job.

Disabling the coverage comparison in `install.sh` makes the unlisted case fail
(`checks.txt`).

## Symlink gap found during review

The first version compared `find . -type f` against the manifest. A symlink is
not a regular file, so it never appeared on either side: an unlisted link rode
along unexamined. The installer now refuses any entry that is neither a regular
file nor a directory, and the test adds a link to `/etc/hostname`. Removing the
new check fails the test (`checks.txt` section 2b).

## Non-claims

`REPO` evidence. The installer still cannot show that the package came from the
right build, that `SHA256SUMS` arrived over a trusted channel, or that the host
is not already compromised. Those stay with release signing and independent
verification.
