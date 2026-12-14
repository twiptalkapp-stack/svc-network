# Devnet C3 timing reliability fix (2026-12-13)

Status: **HARNESS/TEST RELIABILITY ONLY. NO CONSENSUS OR PROTOCOL CHANGE.**

## Observed failure

- Workflow: `devnet` / job "Multi-node devnet verification"
- Run: `49153695026` (job `151206539377`), branch
  `readiness/f1-f2-ci-2026-12-13`, head `770bf6ffc47502490b01a8a5ad1d4422e4e0634d`
- Failing step: "Run devnet harness"
- Harness error:

  ```text
  [devnet] FAIL C3_block_sync_and_state_consistency: All nodes agree on block
  hash and app hash at a common height and keep advancing: heights did not
  advance: {'v0': 8, 'v1': 8, 'v2': 8, 'v3': 8, 'full0': 8}
  -> {'v0': 8, 'v1': 8, 'v2': 8, 'v3': 8, 'full0': 8}
  [devnet] harness aborted: no consistent block production; aborting
  ```

All five nodes were at the **same** height (8) with no divergence. The failure
was that no new block arrived during a single fixed 2.0-second sample.

## Why this is a timing flake, not a protocol regression

1. The failing head `770bf6f` is **docs-only** relative to the previous
   successful run's commit `0c95a71`: all 11 changed files are under
   `docs/` (decision register, status, and a D12 U2 v2 specification bundle).
   No file under `node/` or `scripts/` changed. A docs-only commit cannot cause a
   consensus/liveness regression.
2. On the **same branch**, run `49149601019` (commit `0c95a71`) passed C3 in
   ~7.8 s and advanced heights 8 -> 10 within the 2.0 s window.
3. The failing run's runner was roughly twice as slow: `svc-node` build 30 s
   vs 21 s, and CometBFT install 43 s vs 15 s. C3 took ~76 s before failing,
   i.e. block production was several seconds per block under CPU contention.
4. The chain was not divergent or forked: every node reported the same height.

Conclusion: the fixed 2.0-second sample window is too short on a loaded shared
runner. The chain was making slow progress, not halting.

## Fix (harness only)

File: `scripts/devnet/run_devnet.py`, function `c3_sync`.

Before:

```python
wait_until(lambda: all(n.height() >= target for n in nodes), 120, ...)
...
before = node_heights(nodes)
time.sleep(2.0)
after = node_heights(nodes)
if not all(after[n] > before[n] for n in before):
    raise CheckFailed(f"heights did not advance: {before} -> {after}")
```

After:

```python
wait_until(lambda: all(n.height() >= target for n in nodes), 180, ...)
...
before = node_heights(nodes)
wait_until(lambda: all(n.height() > before[n.name] for n in nodes), 60,
           f"all nodes to advance beyond {before}")
after = node_heights(nodes)
```

Rationale:

- Poll for progress instead of sampling one fixed window. A slow-but-advancing
  chain passes; a genuine halt still fails when the 60 s timeout expires.
- Raise the initial "reach height 8" budget from 120 s to 180 s, because the
  failing run consumed ~73 s of the 120 s budget on a loaded runner.
- Keep the strict "every node must advance" requirement, so a per-node stall is
  still detected.
- No consensus parameter, genesis, ledger, staking, governance or protocol code
  is touched.

## Follow-up: timeout diagnostics restored (review finding)

The polling change above removed the previous `before -> after` height print on
failure. When the 60 s advance wait times out, the harness now appends a
best-effort snapshot to the error:

- baseline heights captured before the wait;
- latest heights read from each node at timeout, with any unreachable node
  recorded as `None` plus its query error;
- the last predicate error, if the wait observed one.

Diagnostics use a 5 s per-node RPC timeout and never mask the original timeout
error. No timing budget or pass/fail rule changed. Covered by
`scripts/devnet/test_run_devnet_diagnostics.py`.

## Verification performed in this environment

| Check | Command | Result |
|---|---|---|
| Python syntax | `python3 -m py_compile scripts/devnet/run_devnet.py` | PASS |
| Timeout diagnostics tests | `python3 scripts/devnet/test_run_devnet_diagnostics.py` | PASS (3 tests) |
| Polling semantics (standalone) | slow-advance passes; stall raises | PASS |
| Repo safety | `bash scripts/check-repo-safety.sh` | PASS |
| Evidence checksums | `python3 scripts/check-evidence.py` | PASS (500 verified, 4 external, 0 failed) |

## Verification NOT performed here (explicit limitation)

The full devnet harness was **not** executed in this environment because it
requires Go, the CometBFT binary and network-namespace support:

```text
go: command not found
cometbft: absent
sudo -n ip netns list -> sudo: ip: command not found
```

Therefore the end-to-end C3 pass is **not** claimed. It must be confirmed by the
`devnet` CI job (or an equivalent host with Go, CometBFT and netns).

## Non-claims

- No consensus, protocol, genesis, key, signature, deployment or endpoint change.
- No gate is closed by this fix.
- Passing the devnet harness after this change would show harness reliability,
  not Mainnet readiness.
