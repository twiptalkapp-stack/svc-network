# Release record

A package proves what it contains. It does not prove which commit produced it.
`scripts/release/release_record.py` writes the missing link: a small JSON file
that names the package digest, the SBOM digest, the commit, the CI run and the
exact commands a stranger runs to check all of it.

## Make one

```
python3 scripts/release/release_record.py make \
  --package-dir dist/laptop \
  --commit "$GITHUB_SHA" \
  --workflow-run "https://github.com/$GITHUB_REPOSITORY/actions/runs/$GITHUB_RUN_ID" \
  --out dist/laptop/release-record.json
```

The record is derived, never hand written. `make` reads `BUILD-INFO.txt`,
`SHA256SUMS`, the artifact and `sbom.json`, and refuses when any of them
disagrees with another.

| Input | Refusal |
|---|---|
| `BUILD-INFO.txt` missing a field the record needs | `BUILD-INFO.txt is missing <field>` |
| `SHA256SUMS` naming zero or two packages | `SHA256SUMS must name exactly one package` |
| `SHA256SUMS` naming a file that is not there | `SHA256SUMS names <name>, which is not in <dir>` |
| a digest that does not match the artifact | `<name> sha256 <actual> != SHA256SUMS <recorded>` |
| a `sbom_sha256` that is not the shipped `sbom.json` | `sbom.json sha256 <actual> != BUILD-INFO sbom_sha256 <declared>` |
| a package with no `sbom.json` | `<path> is missing, so the recorded SBOM digest names nothing` |
| a package name that does not carry the version | `package name <name> does not carry version <v>` |
| a short or zero commit | `--commit is not a 40-character lowercase SHA` / `--commit is the zero SHA` |
| a workflow reference that is not a run URL | `--workflow-run is not a GitHub Actions run URL` |

## Check one

```
python3 scripts/release/release_record.py check dist/laptop/release-record.json \
  --package-dir dist/laptop
```

`check` refuses an unknown schema, a missing field, a malformed digest or date, a
commit that is not real, a version the package name does not carry, fewer than
three verification commands, open-ended wording (`TBD`, `unknown`, `in progress`,
`ongoing`, `ASAP`, `n/a`) in any string, and, when given the package, an artifact
or SBOM whose digest moved after the record was written.

## Where it runs

- `scripts/test_release_record.py`: 17 cases over real fixture files.
- The `Reproducible laptop package` CI job builds the package twice, then makes a
  record from the second build and checks it back against the package. A record
  that cannot be derived from a real package fails that job.

## What it does not do

It does not sign anything, and it does not prove the builder is honest. It makes
the claim checkable: the commit, the run, the digest and the SBOM are all named,
so anyone can rebuild and compare. Signing the record is `E2`, which needs the
founder's trust key and a second person.
