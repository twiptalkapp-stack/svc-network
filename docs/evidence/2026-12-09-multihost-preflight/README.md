# SSH harness preflight-only evidence — 2026-12-09

Scope: **orchestration-only** on one Linux x64 host. Four inventory hosts were
reached through a throwaway user-level `sshd` on loopback. This is not
multi-host evidence.

## Files

| File | SHA-256 | Shows |
|---|---|---|
| `preflight-evidence.json` | `3d204084b54c9a6393835069b1345d1bc6069f1528194f2aa6d08e1021276f42` | `--preflight-only` ran H1 only, `status: ok`, `preflight_only: true`, no home created, zero key transfers |
| `full-run-evidence.json` | `aef114cf8569aa8e94c8a40a057a23ba5688218c34029354e3c85af2f12183c4` | The same inventory then completed H1-H12; `orchestration_only: true`, `multi_host: false` |

The preflight run did not generate a key, upload a binary or create a node home.
The full run is included only to show that the same inventory remains usable
after the preflight gate. It is not a physical multi-host result.

## Reproduce

```bash
SVC_ORCH_KEEP=1 SVC_ORCH_WORK=/tmp/svc-orch-preflight \
  bash scripts/multihost/test-localhost-orchestration.sh
```

The script asserts the preflight gate before running the full lifecycle.

## Limits

- One machine identity, loopback P2P. Not multi-host.
- Preflight requires Linux/x86_64 in this build.
- No firewall/NAT, cross-site latency or independent operator action is tested.
