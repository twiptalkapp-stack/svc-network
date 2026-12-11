# Physical Windows 10/11 laptop evidence (founder-reported)

Date: 2026-12-09. Provenance: the repository founder ran this on a physical
Windows 10/11 x64 laptop and reported the results. The CI agent did not
re-execute the Windows run. No private key content, allocation key file or
passphrase is included or requested.

This is the first actual physical Windows laptop evidence in this repository.
It is distinct from:

- `docs/evidence/2026-12-09-windows-runtime/` - `windows-latest` CI runtime
  smoke only.
- `docs/evidence/2026-12-10-query-allocation-regression/` - local Linux
  single-node lifecycle and Go tests.

## Package and install

- Package: `svc-laptop-0.1.0-windows-amd64.zip`.
- Archive SHA-256:
  `c116e368e11af2f400a3697daaa78ee127ff3eacbb95d7ae70ac33a2a6d61e0b`.
- The hash matched the downloaded archive. This is the same artifact hash
  recorded for the PR #39 package build.
- Installed and executed `svc-node 0.1.0` and CometBFT `0.38.26`.

## Local node and genesis

- Node home: `%USERPROFILE%\.svc\node1`. Preserve this home.
- Chain/network ID: `svc-local-laptops-1`.
- Initialized the validator identity successfully.
- Generated four allocation key files locally: treasury, founder, founders and
  participation. Their private contents were never requested, printed,
  uploaded or committed. Only public addresses were used by the genesis
  builder.
- Built devnet genesis with the approved design:
  - treasury 500,000,000 SVC liquid;
  - founder 2,500,000,000 SVC vesting over 48 monthly tranches;
  - other founders 500,000,000 SVC vesting over 24 monthly tranches;
  - participation 6,500,000,000 SVC locked;
  - total/max supply 10,000,000,000 SVC, 8 decimals.
- `genesis verify`: `valid=true`, `max_supply=1000000000000000000` base units,
  one validator.
- `doctor`: `ok=true`, `errors=0`, `warnings=2`. The warnings were the expected
  devnet-only P2P options and the expected unreachable RPC before start.

## Live node

- `catching_up=false`; blocks advanced continuously. Observed heights 336 and
  555; a later treasury allocation query ran at height 1059.
- Validator voting power: 10.
- `query supply`:
  - `total_supply` = `max_supply` = `1000000000000000000`;
  - `circulating` = `50000000000000000`;
  - `locked` = `650000000000000000`;
  - `vesting_unclaimed` = `300000000000000000`;
  - `bonded` = `0`, `reward_pool` = `0`, `burned` = `0`.
- `query allocation --id treasury`: `50000000000000000` base units, kind
  `liquid`, correct treasury address, `claimed=0`.
- The founder stopped the node normally with Ctrl+C.

## Control matrix

| Area | Physical Windows status | Other evidence | Gap |
|---|---|---|---|
| Start guard | Not exercised with a vault. The node started from plaintext keys. | `cmd/svc-node` tests and CI key-custody/start-guard drill. | Windows vault + start-guard run. |
| Graceful shutdown | Ctrl+C stopped the node normally. | Local Linux lifecycle reached height 3, stopped, restarted and reached height 4 with identical supply. | Windows restart/recovery not reported. |
| Wallet create/restore | Not reported. Allocation key files were generated with `svc-node keys generate`. | `internal/wallet` tests; `test-windows-smoke.ps1` creates a wallet in Windows CI. | Physical Windows wallet create/restore/backup. |
| Key-vault encrypt/decrypt | Not reported. | Local/CI vault tests and custody drill. | Physical Windows vault round trip. |
| Windows ACL custody | Not reported; no `icacls` output. | Default user-profile home; Go key files are chmod 0600, which is weaker on Windows. | ACL audit and hardening decision. |
| Firewall/network exposure | Not tested. Default P2P and RPC bind `127.0.0.1`, so the default local node is not LAN-exposed. | `doctor` checks RPC unsafe mode and CORS; devnet P2P warning. | Windows firewall rule and explicit multi-host P2P bind test. |
| Package checksum | Archive SHA-256 matched. | Package verifier tests; CI package jobs. | None for this artifact. |
| Package reproducibility | Not tested on Windows. | CI rebuilds linux/amd64 byte-identically. | Windows byte-identical rebuild or documented non-reproducibility. |

## What this proves and what it does not

Proved on physical Windows hardware:

- The Windows x64 package installs and its checksum matches.
- `svc-node` and CometBFT execute.
- Node init, validator identity, public-address genesis build and genesis
  verification work.
- The node produces blocks and serves the query CLI.
- Supply and treasury allocation accounting match the approved design on a
  real Windows node.

Not tested by this run:

- Windows firewall rules or external network exposure.
- A machine reboot, Windows service installation or automatic restart.
- Windows ACL custody verification. The run used the default user profile
  directory; no `icacls` audit was reported.
- Key-vault encrypt/decrypt on Windows. The founder used plaintext local keys
  and did not report a vault round trip.
- Multi-host peer discovery, NAT or independent operator bootstrap.
- Signed binaries.
- Any public network, staking activation, governance activation or real-value
  transfer.

Do not ask the founder to regenerate the allocation keys, rebuild genesis,
reinstall the package or rerun this physical test. Use the preserved
`%USERPROFILE%\.svc\node1` home for any follow-up that needs the same identity.
