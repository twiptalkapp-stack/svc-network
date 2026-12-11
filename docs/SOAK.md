# Sustained local soak

Status: local single-host soak engineering. Not multi-host, not public, not a
production-readiness claim.

## Purpose

Prove that the private SVC devnet keeps producing and converges while
validators restart and while one validator is isolated. Catch regressions in
restart recovery, catch-up and app-hash agreement.

## Harness

`scripts/soak/run_soak.py` builds (or reuses) `svc-node` and `cometbft`, starts
four validators plus one full node on loopback, and then loops:

1. sample height, peers and `catching_up` for every node;
2. every `--restart-every` seconds, stop one validator, start it again, and
   require it to catch up to the pre-restart cluster height;
3. every `--partition-every` seconds, `SIGSTOP` one validator, require the
   majority to keep producing, require the isolated validator not to advance,
   then `SIGCONT` it and require rejoin with the same app hash.

The full node is included in convergence checks but is not a restart or
partition target.

## Criteria

S1 height >= 5; S2 no stall longer than `--stall-seconds`; S3 sampling cadence;
S4 every restart rejoined; S5 every partition behaved and rejoined; S6 all
nodes share the final app hash and converge in height.

The summary is `pass` only when all criteria pass and no failure was recorded.

## Evidence

- Summary JSON: `<json-out>` (status, criteria, restarts, partitions, heights, hashes).
- Sample stream: same path with `.jsonl` suffix, one JSON object per sample.

Both record `scope: local-single-host` and `multi_host: false`.

## Recommended runs

| Purpose | Command |
|---|---|
| Fast regression | `--minutes 3 --restart-every 45 --partition-every 70` |
| 30-minute engineering | `--minutes 30 --sample-interval 10 --restart-every 180 --partition-every 300` |
| Sustained engineering | `--minutes 60 --sample-interval 10 --restart-every 300 --partition-every 600` |
| Long stability | `--minutes 360 --sample-interval 30 --restart-every 900 --partition-every 1800` |

A longer run is stronger evidence, but none of these runs replace a physical
multi-host rehearsal (`docs/MULTI-HOST-HARNESS.md`) or an independent audit.

## Current evidence

See `docs/evidence/2026-12-09-soak/` for the 10-minute run,
`docs/evidence/2026-12-09-soak-30min/` and `...-30min-second/` for two
independent 30-minute runs, and `docs/evidence/2026-12-09-soak-60min/` for the
60-minute run (352 samples, maximum height 4338, 11 restarts, 5 partitions,
one app hash). All are local-single-host with `multi_host: false`.

`docs/evidence/2026-12-11-scale-6-8/` adds a 6-validator, 2-minute soak with
restarts and partitions (37 samples, 2 restarts, 2 partitions, one app hash)
and 6- and 8-validator devnet runs. The CI workflow repeats these runs. They
prove the harness and protocol scale past four validators; they do not prove
multi-host operation.

## Honest limits

- Loopback only; no firewall, NAT, MTU or real partition.
- `SIGSTOP` freezes the consensus process; it does not drop packets.
- No clock skew or disk-pressure injection.
- One host means shared CPU and disk; timing is not representative of four
  laptops.
- No economic parameter, token or mainnet behavior is exercised.
