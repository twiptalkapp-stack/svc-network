# Multi-Host Validator Harness and Founder Rehearsal

Status: harness implemented and exercised over real SSH on **one** machine
(loopback). Physical multi-host execution has **not** been performed. The
loopback run is orchestration-only evidence, not multi-host evidence.

Scope: disposable private testnet only. No public chain ID, genesis, seed,
checkpoint, token, staking activation or production deployment.

## 1. What the harness does

`scripts/multihost/svc_multihost.py` drives a set of already-reachable
machines through a complete validator lifecycle:

1. **Preflight (H1).** SSH reachability; Linux/x86_64; operator binaries
   present (or uploaded); disk and memory floors; free P2P/RPC/ABCI ports;
   node home absent or empty; node not already running.
2. **Binary upload (H2).** Optional `--upload-binaries`; each file is
   SHA-256 verified on the remote host.
3. **Init (H3).** `svc-node init` runs **on each host**. Validator, node and
   signer keys are generated locally and never leave the host.
4. **Identity exchange (H4).** Only public identity JSON is read. The harness
   rejects duplicates, chain/network mismatch and anything that looks like
   secret key material.
5. **Genesis (H5).** The coordinator builds one genesis from public keys and
   public allocation addresses, then verifies and hash-pins it.
6. **Distribution (H6).** `genesis.json` and `peers.txt` are uploaded and the
   remote SHA-256 is compared with the coordinator's.
7. **Pre-start doctor (H7).** `svc-node doctor` must report no errors.
8. **Start (H8).** Nodes start detached; a pid file is written per host. After
   `--start-settle` seconds each pid must still be alive, otherwise H8 fails
   with the node's log tail.
9. **Health (H9).** Every node must reach `--min-height`, report at least one
   peer, report `catching_up=false`, report the expected network and be within
   `--height-tolerance` blocks of the others. An unhealthy node's log tail is
   recorded in the evidence.
10. **Restart/rejoin (H10, optional).** With four hosts, stop one, confirm the
    other three keep finalising, restart it and confirm it catches up. On
    timeout the check records `frozen`, `last_height`, `polls` and the last RPC
    error, plus the restarted node's log tail, so "still syncing" and "RPC
    never came back" are distinguishable without rerunning.
11. **Key isolation (H11).** No private key transferred; remote home `0700`
    and key files `0600`. Permissions are re-probed after `init` creates the
    keys (the preflight probe runs before the home exists), and a missing
    permission fact fails the check.
12. **Cleanup (H12).** Stop nodes cleanly unless `--keep`.

Evidence is JSON: status, scope, per-host facts and identities, every check,
every transfer (direction, basename, size, SHA-256), and key-isolation counters.

## 2. Scope labelling

The harness records `scope.orchestration_only` and `scope.multi_host`.

- `orchestration_only: true` when every host shares one machine identity
  (`/etc/machine-id`) or all advertised P2P addresses are loopback. This is the
  case for the SSH loopback rehearsal.
- `multi_host: true` only when distinct machine identities are observed over
  SSH and P2P addresses are not all loopback.

Even a `multi_host: true` run is a **disposable private testnet**, not a public
network. It does not by itself prove firewall/NAT behaviour, cross-site
latency or independent operator action.

## 3. Current evidence (orchestration-only)

Run: 2026-12-09, one Linux x64 host, four inventory "hosts" reached through a
throwaway user-level `sshd` on loopback.

- `docs/evidence/2026-12-09-multihost-orchestration/evidence.json`
  - SHA-256 `90a4f71365332605f07588ceea8c91270e044f7b5c46d40a62c14edd049eedf1`
  - `status: ok`; `scope.orchestration_only: true`; `scope.multi_host: false`
  - H1-H12 all passed, including H10 restart/rejoin and H11 key isolation
  - `private_keys_uploaded: 0`, `private_keys_downloaded: 0`
- Reproduce with `scripts/multihost/test-localhost-orchestration.sh`.

This proves the orchestration pipeline and key-isolation controls over real
SSH. It does **not** prove multi-host networking.

## 4. Founder-operated laptop rehearsal procedure

This is the procedure to run on real laptops. It is written for the founder to
operate; the engineering agent has no access to physical hosts and cannot run
it. Do not record the rehearsal as complete until the evidence shows
`scope.multi_host: true`.

The harness currently accepts Linux/x86_64 SSH targets only. The founder's
physical Windows laptop run does not satisfy this gate. For a Windows-only
pair, run the harness from WSL2 Ubuntu on each laptop and use the WSL address;
otherwise use two Linux hosts.

### 4.0 Minimum two-host run (founder-assisted)

Use this when the goal is the smallest honest multi-host claim, not the full
H1-H12 rehearsal:

1. Use two machines with different `/etc/machine-id` values. Do not clone a VM
   image or copy a machine ID.
2. Put both on one private LAN or VPN. Allow only the P2P port between them.
   Keep RPC bound to loopback or the private management address.
3. Install the laptop package on both. Confirm `svc-node version`,
   `svc-wallet version` and `cometbft version`.
4. Create a dedicated rehearsal SSH key and account. Do not reuse a personal
   key.
5. Create `inventory.json` with exactly two hosts, their private addresses,
   distinct `home` paths and `p2p_advertise` addresses. Use a disposable
   `svc-local-*` chain ID.
6. Validate offline, then preflight:
   ```bash
   python3 scripts/multihost/svc_multihost.py \
     --inventory inventory.json --validate-inventory
   python3 scripts/multihost/svc_multihost.py \
     --inventory inventory.json --workdir /tmp/svc-rehearsal \
     --transport ssh --ssh-key ~/.ssh/svc-rehearsal \
     --known-hosts ~/.ssh/known_hosts \
     --require-distinct-machines --preflight-only
   ```
7. Run the full two-host check without `--restart-check`:
   ```bash
   SVC_WALLET_PASSPHRASE='<strong passphrase>' \
   python3 scripts/multihost/svc_multihost.py \
     --inventory inventory.json --workdir /tmp/svc-rehearsal \
     --transport ssh --ssh-key ~/.ssh/svc-rehearsal \
     --known-hosts ~/.ssh/known_hosts \
     --require-distinct-machines --create-allocations \
     --min-height 5 --health-timeout 600
   ```
8. Accept only if `status: ok`, `scope.multi_host: true`,
   `scope.orchestration_only: false`, `distinct_machines: 2`, H1-H9 and H11-H12
   pass, and private-key upload/download counters are zero. A two-host run does
   not prove H10 restart/rejoin; use four hosts for that.

Do not open a public port, add a public seed, or contact an external peer. If
preflight rejects the pair, fix SSH, ports, disk or the existing home. Do not
edit genesis or disable the distinct-machine gate to make it pass.

### 4.1 Prepare (one-time, per laptop)

On each laptop:

1. Install the laptop package from `docs/LAPTOP-VALIDATOR.md`. Confirm:
   ```bash
   svc-node version && svc-wallet version && cometbft version
   ```
2. Create a dedicated SSH account or key for rehearsal. Do **not** reuse a
   personal key.
3. Put all laptops on one private path: same LAN, WireGuard or Tailscale.
   Record each laptop's stable address (`192.0.2.x` or VPN address).
4. Confirm the P2P port (default `26656`) is reachable laptop-to-laptop and
   RPC (`26657`) is **not** exposed beyond the host.

### 4.2 Coordinator setup

On the founder's laptop:

1. Generate a rehearsal SSH key:
   ```bash
   ssh-keygen -t ed25519 -f ~/.ssh/svc-rehearsal -C svc-rehearsal -N ''
   ```
   Distribute the **public** key to each laptop's rehearsal account.
2. Copy `scripts/multihost/inventory.example.json` to `inventory.json` and set
   each host's `ssh`, `home`, `bin_dir` and reachable `p2p_advertise` address.
3. Use a disposable chain ID beginning with `svc-local-`, for example
   `svc-local-founder-rehearsal-1`. Do not use an official-looking chain ID.
4. Validate the inventory offline before any SSH connection:
   ```bash
   python3 scripts/multihost/svc_multihost.py \
     --inventory inventory.json --validate-inventory
   ```
   It rejects public chain IDs, duplicate host names or SSH targets, empty
   allocation addresses and secret-like fields such as `private_key` or
   `passphrase`. Identical home paths on different hosts are allowed. A
   one-host orchestration rehearsal that reuses one SSH target for four node
   homes must pass `--allow-shared-ssh-target`; physical hosts should not.
5. Decide allocation addresses: put four public addresses in `allocations`, or
   use `--create-allocations` with a strong `SVC_WALLET_PASSPHRASE`.

### 4.3 Preflight first

```bash
python3 scripts/multihost/svc_multihost.py \
  --inventory inventory.json --workdir /tmp/svc-rehearsal \
  --transport ssh --ssh-key ~/.ssh/svc-rehearsal \
  --known-hosts ~/.ssh/known_hosts \
  --preflight-only
```

`--preflight-only` runs H1 and exits. It creates no node home, generates no key
and uploads no binary. The evidence records `preflight_only: true`. The harness
also stops before creating any key if a full run fails H1. Fix SSH, ports, disk
or an existing node home, then rerun. Do not edit genesis to work around a
network problem.

### 4.4 Full run

```bash
SVC_WALLET_PASSPHRASE='<strong passphrase>' \
python3 scripts/multihost/svc_multihost.py \
  --inventory inventory.json --workdir /tmp/svc-rehearsal \
  --transport ssh --ssh-key ~/.ssh/svc-rehearsal \
  --known-hosts ~/.ssh/known_hosts \
  --create-allocations --restart-check \
  --min-height 5 --health-timeout 600
```

### 4.5 Acceptance criteria

Read `/tmp/svc-rehearsal/evidence/multihost.json`. All must hold:

- `status: ok`
- `scope.multi_host: true` and `scope.distinct_machines` equals the laptop count
- `scope.orchestration_only: false`
- H1-H12 passed, including H10 restart/rejoin
- `key_isolation.private_keys_uploaded == 0` and
  `private_keys_downloaded == 0`
- every host `facts.machine_id` differs from the others
- `network.genesis_sha256` is identical on every host (H6 enforces it)
- `network.chain_id` and `network.network_id` are present and every host's
  `identity` carries the same values
- every host has an upload record with a SHA-256 for `svc-node`, `svc-wallet`
  and `cometbft`, and each binary digest is the same on every host (one build)

`scripts/multihost/verify_evidence.py` enforces these as hard requirements, so
evidence from another chain cannot be cited for this drill. The binary rule
exists because `H2_binaries` passing only says the upload worked: without the
digests, a run where one host used a locally built binary would still look
complete.

If `scope.multi_host` is false, the run collapsed onto one machine. Record it
as orchestration-only and investigate before claiming multi-host. For any run
that will be cited as multi-host, add `--require-distinct-machines`; preflight
then fails before key creation when machine IDs collapse or P2P is loopback.
The local rehearsal asserts that this gate rejects its one-machine inventory.

### 4.6 What to record

Commit a dated directory under `docs/evidence/` containing:

- `evidence.json` (the harness output, paths redacted if desired)
- the inventory with SSH targets and any secrets removed
- the harness and script SHA-256 values
- the operator binary SHA-256 values and `go version`
- a short README stating whether the run was multi-host or orchestration-only

### 4.7 Rollback

The harness creates only per-host node homes and optional uploaded binaries.
To roll back, stop nodes (`--keep` was not set) and delete the node homes and
uploaded binary directory on each laptop. No system service or root install is
created.

## 5. Honest limits

- Only Linux/x86_64 hosts are accepted by preflight in this build.
- The harness does not install packages, configure firewalls, or manage VPNs.
- It does not test disk loss, kernel panic, clock skew or Byzantine validators.
- Restart/rejoin is a clean process restart, not a host power loss.
- No public testnet or mainnet activation is performed or authorized.

