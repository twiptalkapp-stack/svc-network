# A package now carries a checkable link to the commit that built it

| Field | Value |
|---|---|
| Gate | E2 (signed release and independent artifact verification) |
| Class | `REPO` |
| Closes | nothing on its own; it supplies the commit-to-artifact link that E2 and public verification need |

## Why

`docs/TEST-EVIDENCE-INVENTORY.md` and `docs/AUDIT-SCOPE.md` both say a stranger
can rebuild the package and compare the digest. Nothing in the repository
published *which* commit and *which* run produced a given digest, so the
comparison had no anchor.

## What was added

| File | Purpose |
|---|---|
| `scripts/release/release_record.py` | `make` derives a record from a package; `check` re-verifies it, optionally against the package |
| `scripts/test_release_record.py` | 23 cases, including real tar.gz and zip fixtures |
| `docs/RELEASE-RECORD.md` | the refusals, in a table, with the exact message |
| `scripts/test-reproducible-package.sh` | after the two builds agree, make a record from the build and check it back against the package |

The record names the package digest, the SBOM digest, the commit, the CI run
URL, the CometBFT and Go versions, the source date epoch and four verification
commands. `make` reads `SHA256SUMS` and the artifact, unpacks the artifact into a
temporary directory and reads `BUILD-INFO.txt` and `sbom.json` from inside it, so
the record describes the file a user downloads. It refuses when any pair
disagrees, when the archive has no `BUILD-INFO.txt`, when the archive has no
`sbom.json`, and when an archive entry is absolute, contains `..` or is a link.

Two CI runs shaped this change. The first failed with `BUILD-INFO.txt is
missing`, because the packager writes the metadata inside the archive and not
beside it: the record is now derived from the artifact, and
`test_make_reads_metadata_from_a_tar_gz_artifact` covers it. The second failed
with `BUILD-INFO.txt is missing build_epoch_utc`: the packager declares
`source_date_epoch`, because a reproducible build has no wall-clock time. The
record now carries `source_date_epoch` rather than a timestamp nobody measured,
and `test_make_refuses_a_non_numeric_source_date_epoch` covers it.

## Verification

```
python3 scripts/test_release_record.py                      -> 22 tests OK
python3 scripts/release/release_record.py make --package-dir <missing> ... -> FAIL: BUILD-INFO.txt is missing
```

In CI the `Reproducible laptop package` job now exercises `make` and `check` on
the package it just built, for both `linux/amd64` and `windows/amd64`.

## Non-claims

The record is unsigned. It does not show that the builder is honest, and it is
not a substitute for the founder's release signature or the second-person
rebuild. `E2` stays open.
