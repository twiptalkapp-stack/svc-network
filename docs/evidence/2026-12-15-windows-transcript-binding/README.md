# Windows transcript commit binding

Status: repository evidence (`REPO`). This does not close O1 or E2 and does not
show that a Windows operator completed a real run.

## Gap

`scripts/laptop/test-windows-smoke.ps1` stamps `windows-smoke.json` with
`$env:GITHUB_SHA`, and the matrix already required the file to exist. Nothing
compared the two, so a transcript produced at one head could be uploaded as
evidence for a verdict at another head.

## Change

`matrix.Step.commit_file` names a JSON artefact whose `commit` field must equal
the commit the run was produced from (`matrix.git_sha()`). The Windows smoke step
declares it. The comparison is an assertion, so a mismatch fails the step, and
the recorded value appears in `results.json` as `observed`.

A local run has no checkout sha and records `local`. That is accepted outside CI
and refused inside it, where `GITHUB_SHA` or `CI` is always set.

## Tests

`python3 scripts/sim/test_matrix.py` covers: matching commit passes, another
commit fails, `local` is refused inside CI, `local` is accepted outside it, a
transcript without a commit fails, and the Windows smoke step declares the
binding.
