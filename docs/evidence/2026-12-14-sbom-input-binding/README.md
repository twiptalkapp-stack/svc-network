# The SBOM now names the lock files it read, and packaging refuses a dirty tree

Date: 2026-12-14
Evidence class: `REPO`
Gate: E2 (signed release, reproducible build, independent verification)

## The gap

`scripts/sbom.py` (merged as `3f6fefb`, PR #105) stamped `commit` from
`git rev-parse HEAD` and read `node/go.mod`, `node/go.sum` and `Cargo.lock` from
the working tree. Nothing compared the two. A packaging run on a tree whose lock
files were edited, or a hand run in a checkout with local changes, produced a
document that named a commit which did not contain the dependencies it listed.
Two builders comparing `sbom_sha256` would then agree on an inventory that no
commit owns.

The failure is silent by construction: the digest is a function of the file
content, so it stays "reproducible" while describing something that was never
committed.

## The change

`scripts/sbom.py`:

- `inputs` records the SHA-256 of each lock file it read, so the document states
  the exact bytes behind the dependency lists.
- `working_tree` is `clean`, `dirty` or `unavailable`:
  - `clean`: `git status --porcelain -- node/go.mod node/go.sum Cargo.lock` is
    empty at `HEAD`;
  - `dirty`: one of those files differs from `HEAD`;
  - `unavailable`: no git checkout, so the commit cannot be attributed at all.
- `--require-clean` fails closed with rc 4 unless the state is `clean`. Without
  the flag the run still succeeds, but the document carries `dirty` and stderr
  warns that the named commit does not contain the files.

`scripts/package-laptop.sh` passes `--require-clean`, so a release package
cannot carry an SBOM attributed to a commit it does not match. The previous
`2>/dev/null` on that line is gone, so the reason is printed.

## Output

```
$ python3 scripts/sbom.py --require-clean --out /tmp/sbom-clean.json
wrote /tmp/sbom-clean.json sha256=48781efa3cda...        rc=0

$ echo >> node/go.mod        # uncommitted change
$ python3 scripts/sbom.py --require-clean --out /tmp/sbom-dirty.json
error: the dependency inputs do not match HEAD (working tree: dirty); commit or revert them first
                                                          rc=4

$ python3 scripts/sbom.py --out /tmp/sbom-dirty2.json
warning: dependency inputs differ from HEAD; the SBOM names commit a1e27b05f135 but describes modified files
wrote /tmp/sbom-dirty2.json sha256=c9233b7c56a7...        rc=0
```

## Tests

`scripts/test_sbom.py` grows from 15 to 20 cases:

| Case | What it protects |
|---|---|
| `test_inputs_record_each_lock_file_hash` | every input is hashed and named; a parser cannot silently skip one |
| `test_clean_tree_is_reported_and_accepted` | a committed fixture is `clean` and passes `--require-clean` |
| `test_modified_input_is_dirty_and_fails_when_required` | an edited `go.mod` is `dirty`, rc 4 with the reason, rc 0 with a warning otherwise |
| `test_missing_git_is_unavailable_and_fails_when_required` | a tree with no git cannot be attributed and fails `--require-clean` |
| `test_changed_input_changes_the_input_digest` | the recorded input digest follows the file content |

```
$ python3 scripts/test_sbom.py
Ran 20 tests in 0.151s
OK
```

## What this does not prove

- It does not make the SBOM an attestation, and it does not bind it to a launch
  bundle or a signature. E2 still waits on release keys, the signing ceremony,
  the independent verifier and the separate security review.
- `clean` means the three lock files match `HEAD`, not that the whole tree does.
  A source file outside those three can still be modified; `git status` in the
  release procedure remains the wider check.
- No gate moved and no blocker count changed.
