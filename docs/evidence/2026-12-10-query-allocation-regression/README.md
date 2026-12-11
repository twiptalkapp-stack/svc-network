# Query, transaction and allocation regression evidence

Date: 2026-12-10. Scope: local Linux x64, disposable `svc-local-*` devnet.
This is not Windows physical evidence, not a multi-host run and not a public
network.

## What changed

- Added CLI query-mapping tests for `balance`, `account`, `allocation`,
  `supply`, `network`, `validators`, `validator`, `delegations`, `unbonding`
  and `staking-params`.
- Added app-level query tests that exercise the same paths and then apply a
  signed transfer and a vesting claim.
- Added claim validation tests for wrong chain ID, tampered signature, wrong
  nonce/replay, insufficient funds, zero amount, invalid recipient, non-zero
  fee, locked allocation and vesting limits.
- Added a three-instance deterministic consistency test: the same signed blocks
  produce the same state hash, supply view and query results. This is
  multi-process consistency only, not multi-host.
- Added a persisted-state invariant that re-checks the approved allocation
  design on load. Before this change a same-sum swap between pools, a changed
  tranche count or a changed interval could pass supply conservation.

## Commands and results

```bash
cd node
go vet ./...
go test ./... -count=1
go test ./... -race -count=1
go test ./internal/ledger ./internal/app ./internal/genesis ./cmd/svc-node \
  -run 'TestQuery|TestClaim|TestVestingAndLocked|TestApproved|TestLoadStateRejectsTamperedApprovedDesign|TestIndependentApps' \
  -count=1 -v
```

All commands exited 0. Raw output is in `go-test.txt`, `go-race.txt` and
`targeted-tests.txt`.

Local single-node lifecycle with the real `svc-node` and CometBFT binaries:

1. Generated four disposable allocation key files with `svc-node keys generate`.
   Only public addresses were used to build genesis; no private key was copied
   into this evidence directory.
2. Initialized `svc-local-lifecycle-1`, built genesis, and verified it. The
   genesis SHA-256 was
   `d19591581fc839063d496f7fa9ce4cada773281d1eba0d28624ec22ce49a3928`.
3. Started the node, reached height 3, queried supply and the treasury
   allocation, stopped it with SIGINT, restarted it and reached height 4.
4. Supply before and after restart were identical and matched the approved
   design: total/max `1000000000000000000`, circulating
   `50000000000000000`, locked `650000000000000000`, vesting unclaimed
   `300000000000000000`, bonded/reward pool/burned `0`.
5. The treasury allocation was `50000000000000000` base units, kind `liquid`,
   claimed `0`, before and after restart.

`doctor` reported `ok=true`, `errors=0`, `warnings=2` before start: the expected
devnet-only P2P warning and the expected unreachable-RPC warning. This matches
the founder's physical Windows report.

## Explicit limits

- The lifecycle run is Linux, single-host, single-node.
- The three-instance consistency test is deterministic multi-process, not a
  network or multi-host test.
- No Windows ACL, firewall, reboot or Windows service test was performed here.
- No public chain ID, genesis, seed, staking activation or real-value transfer
  was created.
