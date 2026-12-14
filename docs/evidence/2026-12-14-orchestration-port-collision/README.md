# Orchestration smoke port collision: root cause and fix

The `SSH harness orchestration smoke (single host)` job failed on run
`49284961216` (job `151637983583`) at head `c5dd481`. Node 1 exited during
`H8_start` with `listen tcp 0.0.0.0:48820: bind: address already in use` while
nodes 2, 3 and 4 reached height 209 on 48830, 48840 and 48850. `H9_health`
then failed because node 1 never joined.

## Root cause

`scripts/multihost/test-localhost-orchestration.sh` chose its port block by
binding `127.0.0.1:0` and rounding the result up to a multiple of ten:

```
BASE_P2P="$(python3 -c '...s.bind(("127.0.0.1",0))...')"
```

Two properties made that unsafe:

1. The probe binds the loopback address, but a node binds the wildcard
   address. A socket held on the port by any other local address - for
   example a runner's outbound connection whose local address is the runner's
   private IP - makes `0.0.0.0:48820` fail while the loopback probe still
   reports the port free. Reproduced on this host: an existing socket at
   `10.8.53.7:42252` leaves `127.0.0.1:42252` bindable and
   `0.0.0.0:42252` unbindable.
2. Rounding up moves the block into the ephemeral range (32768-60999) where
   the runner's own outbound connections live, and the rounding discards the
   only evidence that the resulting port was free.

The harness preflight had the same blind spot: `port_in_use` in
`scripts/multihost/svc_multihost.py` listed listening sockets only
(`ss -ltn`), so `H1_preflight` passed on a port that could not be bound.

## Fix

- `scripts/multihost/free_ports.py` allocates the block by probing the
  wildcard address for every port the hosts need (p2p, rpc and abci per host),
  below the ephemeral range (20000-32000), and returns the first fully free
  block.
- `test-localhost-orchestration.sh` calls it instead of the loopback probe.
- `port_in_use` in the harness now reads the kernel socket table
  (`/proc/net/tcp`, `/proc/net/tcp6`) so a bound socket on any local address
  counts as used, falling back to `ss -tan` and `netstat -ant` where the proc
  files do not exist.

## Verification

| Check | Result |
|---|---|
| `python3 scripts/multihost/test_free_ports.py` | 11 tests, OK |
| `python3 scripts/multihost/test_probe_ports.py` | 3 tests, OK |
| `python3 scripts/multihost/test_inventory.py` | 13 tests, OK |
| `python3 scripts/multihost/free_ports.py --hosts 4 --step 10 --extra 3` | returns a base below 32768 whose 12 ports bind on the wildcard |
| CI job `orchestration-smoke` | runs both new test files before the smoke; the smoke run itself is the proof |

The probe regression test asserts the exact CI failure mode: an outbound
connection whose local address is the host's private IP holds the port, no
listener exists on it, the wildcard bind fails, and the old listener-only check
reports the port free. The test asserts the absence of a listener itself, so it
cannot pass by accident on a port that the old check would also have caught.

The allocator also reads `/proc/sys/net/ipv4/ip_local_port_range` and clamps its
search to the kernel's boundary, instead of assuming 32000 is below it on every
host. A boundary that leaves no room for the block raises instead of returning a
best-effort pick.

## CI confirmation

Job `SSH harness orchestration smoke (single host)` at head `ce73c50` passed
with `H1`-`H12` (previously `H8_start` and `H9_health` failed on the collision).
Run `49287333179`, job `151645915109`.

## Boundaries

`REPO` evidence only. The smoke remains `orchestration_only=true` and
`multi_host=false`; it is not physical multi-host validation, not operator
evidence and not a gate closure. No key, genesis, signature, deployment or
network activation is involved.

## Files

- `checks.txt`: reproduction and test transcript.
- `SHA256SUMS`: hashes of the files in this directory.
