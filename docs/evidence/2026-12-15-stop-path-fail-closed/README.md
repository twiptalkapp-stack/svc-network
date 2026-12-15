# The operator stop path fails closed and names what it saw

| Field | Value |
|---|---|
| Gate | O1 |
| Class | `REPO` |
| Status | repository evidence; the multi-node drill in `devnet.yml` re-runs on the PR head |
| Found by | `devnet` run 49531402337 (job 152497200885): `Multi-node incident drill` failed with `pid 2920 did not stop; not forcing` while the same workflow passed on a `workflow_dispatch` run at the same head |

## What the failure showed

`scripts/laptop/bootstrap.sh stop` waited for the node with

```bash
for _ in $(seq 1 30); do kill -0 "$pid" || break; is_zombie "$pid" && break; sleep 1; done
```

and then reported `pid N did not stop; not forcing` with no information about
what the process was doing. Three defects:

1. The wait depended on `seq`. A command substitution that fails yields an empty
   iteration list, and `for` accepts it, so the wait becomes a no-op: a live
   process is reported after microseconds with no grace at all.
2. The message named a pid and nothing else — no command line, no state, no
   parent — so the log could not distinguish "cometbft is slow to shut down"
   from "this pid is not our node any more".
3. `stop` signalled whatever pid the pid file named. A pid file that outlived
   its process can name an unrelated process after the kernel reuses the pid,
   and `stop` would have sent it SIGTERM, then SIGKILL under `--force`.

## Change

- `wait_stop PID LIMIT` counts with `SECONDS` instead of `seq`, so the wait
  always runs for the requested time.
- The grace is `SVC_STOP_GRACE` (default 30 s) and is named in the failure
  message.
- `describe_pid` prints `/proc/PID/stat`, the command line, `ps` and the kernel
  stack when the wait times out, so the next failure is diagnosable from the log
  alone.
- Before signalling, `stop` compares `/proc/PID/cmdline` with `basename
  "$SVC_NODE"` and refuses with exit 1 when it does not match, leaving the pid
  file in place for the operator. A pid whose process is already gone is still a
  no-op success, and `--force` still escalates TERM to KILL.

## Tests

`scripts/laptop/test-bootstrap-stop.sh` (run in `devnet.yml`), with real stub
processes rather than mocks:

| Case | Expected |
|---|---|
| stub that exits on TERM | `stopped`, pid file removed |
| stub that ignores TERM, grace 2 s | exit 1, `did not stop after 2s`, process description printed, pid file kept |
| the same stub with `--force` | `did not stop gracefully`, process gone, pid file removed |
| pid file naming a live unrelated `sleep` | exit 1, `refusing to signal`, the `sleep` still alive |
| pid file naming a dead pid | `stopped` |
| no pid file | `no pid file; node may not be running`, exit 0 |

`scripts/ops/test-incident-drill.sh` was re-run locally against real CometBFT
`v0.38.27`: four validators reached height 3, node4 stopped, the remaining three
kept finalizing, node4 caught up, checkpoint verified, `status: ok`.

## Gate effect

None. This makes a failing stop loud and prevents signalling a foreign process;
it does not close O1, which still needs real operators and real multi-host
evidence.
