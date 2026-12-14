# Evidence checksum coverage

Date: 2026-12-14. Branch: `fix/evidence-coverage-2026-12-14`.
Evidence class: `REPO`.

## Gap

`scripts/check-evidence.py` verified the manifests it found, but:

- an evidence directory with no `SHA256SUMS` was skipped silently (13 such
  directories existed);
- a file added to an evidence directory after the checksums were written was
  never noticed (51 such files across 18 directories).

Both holes mean an artifact cited in a register could be modified without any
check failing, which undercuts the distinction between `REPO` evidence and a
claim.

## Change

| Rule | Before | After |
|---|---|---|
| Evidence directory has a manifest | not checked | required, and an empty directory fails |
| Every file is listed in the manifest | not checked | required, including files in nested directories |
| Listed file exists | checked | unchanged |
| Listed digest matches | checked | unchanged |
| Absolute path | reported as external | unchanged |
| Manifest with no entries | reported | unchanged, and no longer double-reported when every entry fails |

Backfill of the existing record: 13 manifests created, 51 entries appended. The
appended digests were computed from the committed files, so the manifests now
record what is actually in the tree.

## Tests

`scripts/test_check_evidence.py` (new) drives `main(root)` against temporary
trees:

| Test | Asserts |
|---|---|
| `test_full_coverage_passes` | complete manifest passes |
| `test_missing_manifest_fails` | directory without a manifest fails |
| `test_unlisted_file_fails` | a file added after the manifest fails |
| `test_digest_mismatch_fails` | tampered file fails |
| `test_stale_entry_fails` | entry for a deleted file fails |
| `test_nested_file_must_be_listed` | nested file is covered too |
| `test_empty_directory_fails` | directory with no files fails |
| `test_empty_manifest_fails` | manifest with only comments fails |
| `test_all_entries_bad_is_not_reported_as_empty` | failures are reported once, accurately |
| `test_absolute_external_entry_is_reported_not_read` | external artifact path is reported, not read |
| `test_no_evidence_directory_fails` | missing evidence root fails |

The suite is a CI step in `devnet.yml`.

## Numbers

`552` local digests verified, `4` external artifact paths reported, `0` failures
at this head (`checks.txt`, section 3).

## Non-claims

- `REPO` evidence only. This does not make any external artifact verifiable, and
  it does not close a gate.
- Checksums record integrity of the committed files, not their truth: a
  `REAL-WORLD` or `FOUNDER-AUTH` artifact still needs its own evidence.
