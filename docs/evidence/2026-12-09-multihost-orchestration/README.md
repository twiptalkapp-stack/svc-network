# Multi-host harness orchestration-only rehearsal

Date: 2026-12-09
Harness: `scripts/multihost/svc_multihost.py` (v0.1.0)
Test driver: `scripts/multihost/test-localhost-orchestration.sh`

## What this is

Four inventory "hosts" were reached over real SSH through a throwaway
user-level `sshd` bound to `127.0.0.1`. All four share one kernel and one
`/etc/machine-id`, so this is **orchestration-only** evidence. It is not
physical multi-host evidence and must not be quoted as such.

The run exercised the full lifecycle: preflight, binary upload, per-host
`svc-node init`, public-identity exchange, coordinator genesis build, hash
verified distribution, pre-start doctor, start, health, stop/restart/rejoin of
one of four, key-isolation checks and cleanup.

## Result

- `evidence.json` `status: ok`
- `scope.orchestration_only: true`, `scope.multi_host: false`,
  `scope.distinct_machines: 1`
- Checks H1-H12 all passed, including H10 restart/rejoin and H11 key isolation
- `key_isolation.private_keys_uploaded: 0`, `private_keys_downloaded: 0`
- 4 validators, genesis SHA-256 recorded in `evidence.json`

## Artifacts

| Artifact | SHA-256 |
|---|---|
| `evidence.json` | `90a4f71365332605f07588ceea8c91270e044f7b5c46d40a62c14edd049eedf1` |
| `svc_multihost.py` | `2ece00b0986a18ffa4ee0460fe9c3497a56fef2f5402d9e52487201fc055b60e` |
| `test-localhost-orchestration.sh` | `84265a31f096beb8f8a904a96aa566ba74d201d49eac74df8c66954086533eca` |

Operator binaries used (built with `go build -trimpath -buildvcs=false`,
`go install ...cometbft@v0.38.27`, Go 1.25.0, linux/amd64):

| Binary | SHA-256 |
|---|---|
| `svc-node` | `28a8a3743d59a85429c7f15bdb04dff6fc4dc96c364b0c2a44c8645d048ad94a` |
| `svc-wallet` | `d7d3814a675f5b89c7b9215f535cfd4ecaa74f672aa5cbb56efe58b3a8584042` |
| `cometbft` | `8a7b1c2d236cadb17f909c6650dc2a6c87834e828d457a3c59a1a615ca78015a` |

## Reproduce

```bash
scripts/multihost/test-localhost-orchestration.sh
```

## Limitations

- One machine; not multi-host.
- Clean process restart, not host power loss.
- No firewall/NAT traversal, cross-site latency or independent operator action.
- No public testnet, mainnet, token, staking or economic parameter is activated.
