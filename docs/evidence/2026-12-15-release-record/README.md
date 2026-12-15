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
| `scripts/test_release_record.py` | 17 cases over real fixture files |
| `docs/RELEASE-RECORD.md` | the refusals, in a table, with the exact message |
| `scripts/test-reproducible-package.sh` | after the two builds agree, make a record from the build and check it back against the package |

The record names the package digest, the SBOM digest, the commit, the CI run
URL, the CometBFT and Go versions, the build epoch and four verification
commands. `make` reads `BUILD-INFO.txt`, `SHA256SUMS`, the artifact and
`sbom.json`, and refuses when any pair disagrees. It also refuses a package with
no `sbom.json`, because a recorded SBOM digest that names no shipped file proves
nothing.

## Verification

```
python3 scripts/test_release_record.py                      -> 17 tests OK
python3 scripts/release/release_record.py make --package-dir <missing> ... -> FAIL: BUILD-INFO.txt is missing
```

In CI the `Reproducible laptop package` job now exercises `make` and `check` on
the package it just built, for both `linux/amd64` and `windows/amd64`.

## Non-claims

The record is unsigned. It does not show that the builder is honest, and it is
not a substitute for the founder's release signature or the second-person
rebuild. `E2` stays open.
