# Light-client smoke test

`smoke_light_verify.py` starts a real 4-validator CometBFT devnet on loopback,
creates pinned checkpoints with `svc-node checkpoint create`, and runs
`svc-node light verify`.

Checks:

1. checkpoint creation and SHA-256 pinning;
2. non-adjacent verification from height 5 to 10;
3. full-chain verification of headers 6-10;
4. `--max-headers` cap enforced;
5. target height at or below the checkpoint rejected;
6. adjacent verification from height 9 to 10;
7. wrong pin rejected;
8. tampered checkpoint block hash rejected;
9. expired trusting period rejected;
10. `svc-mainnet-*` chain ID refused;
11. `svc-testnet-*` chain ID refused.

Run:

```bash
# Build binaries first (or let the script build them).
python3 scripts/light/smoke_light_verify.py \
  --bin-dir /tmp/svc-light-bin \
  --json-out docs/evidence/2026-12-09-light-client/summary.json

# Reuse a workdir for debugging.
python3 scripts/light/smoke_light_verify.py --keep --workdir /tmp/svc-light-debug
```

The summary records `scope: local-single-host`, `multi_host: false`,
`public_network: false`, per-check results, binary SHA-256 values and elapsed
time.

This is not a multi-host test and does not activate a public network. Weak
subjectivity remains a founder decision; the script passes an explicit
`--trusting-period 24h` only to exercise the code path.
