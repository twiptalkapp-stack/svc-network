# Mainnet vesting-cadence evidence — 2026-12-11

Scope: Go node module (`node/`) on one Linux x64 host. This is schema and unit
test evidence, not a mainnet activation or a founder decision on the exact month
length.

## Change exercised

The founder-approved allocation is 2,500,000,000 SVC over 48 monthly tranches
and 500,000,000 SVC over 24 monthly tranches. A mainnet manifest now rejects a
vesting interval outside the 28-31 day calendar-month range. The exact
production month rule (for example 30 days versus calendar months) remains a
founder decision, and `Assess` still reports any interval other than the devnet
30-day value as an advisory blocker.

The four allocation IDs, totals, kinds, tranche counts, unique addresses and
maximum supply are still checked exactly by `ledger.ValidateAllocationSet`.

## Result

`go vet ./...`, the mainnet manifest tests and the allocation/supply/founder
tests exited 0. See `environment.txt` for the exact git SHA, Go version and
timestamp, each `*.txt` for the output and `EXIT=` line, and `SHA256SUMS` for the
file binding.

## Non-claims

- No mainnet genesis, chain ID, network ID, seed or activation is produced.
- No founder approval is implied for the exact month length, allocation
  addresses or custody.
- No physical or multi-host test is involved.
