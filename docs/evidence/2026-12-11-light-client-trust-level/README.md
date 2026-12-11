# Light-client trust-level evidence — 2026-12-11

Scope: Go node module (`node/`) and the Python light smoke script on one Linux
x64 host. This is unit and compile evidence. The live smoke was not run in this
change; the existing CI `Light-client smoke (single host)` job runs it.

## Change exercised

`svc-node light verify` no longer uses CometBFT's implicit 1/3 trust level.
The caller must supply `--trust-numerator` and `--trust-denominator`; there is
no default. The policy rejects zero values, a numerator greater than or equal to
the denominator, and any level weaker than 1/3. The verified result records the
level. The live smoke now supplies 1/3 and adds a 1/4 weak-trust rejection
check.

## Result

`go vet ./...`, the light-client package tests, the light CLI test and the
Python syntax check exited 0. See `environment.txt` for the exact git SHA, Go
version and timestamp, each `*.txt` for the output and `EXIT=` line, and
`SHA256SUMS` for the file binding.

## Non-claims

- The founder has not approved a trust level, trusting period or checkpoint
  distribution method. 1/3 is used only as a safety floor and in the smoke.
- The live smoke is single-host and loopback. It is not multi-host validation.
- No public testnet or mainnet chain is accepted by this command.
- No HSM, remote signer or physical-host test is involved.
