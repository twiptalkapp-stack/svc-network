# The repository safety gate tests itself

Date: 2026-12-15. Branch: `test/repo-safety-self-test-2026-12-15`.
Evidence class: `REPO`.

## Gap

`scripts/check-repo-safety.sh` is the gate that keeps private keys, secret-like
content, build outputs, enabled mainnet defaults, fabricated parameters and
production-shaped addresses out of the tree. It is the first job in CI and it is
what the founder is told to run before publishing anything.

Every one of its ten sections is a `grep` pattern, a `judge` call or a small
inline Python program. Nothing tested that they still fire. A pattern with a typo,
an inverted `judge`, or a section that stopped matching would leave the gate green
and no one would know — which is the same failure mode as having no gate, except
it also removes the warning.

`scripts/test_check_evidence.py` already tests the evidence checksum gate this
way. This is the same treatment for the safety gate.

## Change

| File | Change |
|---|---|
| `scripts/test_check_repo_safety.py` | clones the repository into a temporary directory, copies every tracked file from the tree under test (uncommitted edits included) and re-stages it, then introduces one violation per test and requires the gate to exit 1 and name the rule. 8 tests. |
| `.github/workflows/devnet.yml` | the `Unit tests (Go and Rust)` job runs the suite. |
| `scripts/check-repo-safety.sh` | a two-line header comment saying the suite exists. |
| `docs/evidence/2026-12-14-*` | the two `SHA256SUMS` that pin `devnet.yml` and `check-repo-safety.sh` are regenerated. |

The suite tests the tree under test, not the last commit, so a local run before
committing is meaningful.

## A defect this found

The first version of the suite put the literal header `-----BEGIN RSA PRIVATE
KEY-----` in a test fixture. The gate scans every tracked file except itself, so
it flagged the new test file, and `test_the_unmodified_clone_passes` failed on a
clean tree. That is the suite doing its job on its own author.

The fixture is now assembled at runtime (`"-----BEGIN RSA " + "PRIVATE
KEY-----"`), so the test file stays clean and the gate keeps scanning test files
instead of gaining another exclusion.

## Tests

- `checks.txt` section 1: the unmodified tree passes, 8 tests.
- `checks.txt` section 3: replacing `judge()` with `ok "$1"` in a copy of the tree
  makes the four `judge` rules fail the suite. The three rules that call `fail`
  directly still fired and still passed, which shows the tests are per-rule.

## Non-claims

- `REPO` evidence. This proves the rules fire on the violations the tests
  construct; it does not prove the patterns catch every secret that could exist,
  and it is not an external audit.
- The suite runs the gate against a copy, never against the real tree, and it
  writes nothing outside a temporary directory.
