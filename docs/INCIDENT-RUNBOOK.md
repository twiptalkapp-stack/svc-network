# SVC Incident and Recovery Runbook

Status: operational runbook for a **disposable private SVC testnet**. It does
not authorize a public testnet, mainnet, token or economic decision.

Authority: the on-call operator may restart, stop, isolate or rebuild a
disposable node. The operator may **not** choose PoS, governance, treasury,
slashing or supply parameters. Those remain founder decisions (D2-D5, D10,
D12). If an incident appears to need an economic change, stop and escalate.

## 1. Severity and response

| Severity | Meaning (private testnet) | First action |
|---|---|---|
| SEV1 | No finality, or a validator key may be compromised | Freeze changes, capture evidence, escalate to founder |
| SEV2 | One validator down, or cluster height spread growing | Restart/rejoin or isolate the node |
| SEV3 | Warning: low peers, height behind but recovering, disk pressure | Investigate within the session |
| SEV4 | Cosmetic or documentation issue | Record and continue |

For a private testnet there is no 24x7 on-call promise. Response targets are
local engineering targets, not service commitments.

## 2. Roles

- **Operator**: runs commands, captures evidence, follows this runbook.
- **Founder**: decides whether to continue, reset the disposable chain, or
  change scope. Owns every economic and public-network decision.
- **Reviewer**: independently checks evidence before any "resolved" claim.

## 3. First five minutes

1. Do not delete keys, node homes or evidence.
2. Record the time (UTC) and the exact alert.
3. Run the monitor once and save the JSON:
   ```bash
   python3 scripts/ops/svc-monitor.py --node n1=http://127.0.0.1:26657 \
     --cycles 1 --evidence /tmp/incident-$(date -u +%Y%m%dT%H%M%SZ).json
   ```
4. On the affected host, capture:
   ```bash
   svc-node doctor --home "$HOME/.svc/node1" --rpc tcp://127.0.0.1:26657
   svc-node status --rpc tcp://127.0.0.1:26657
   svc-node validator-key status --home "$HOME/.svc/node1"
   tail -n 200 "$HOME/.svc/node1/svc-node.log"
   ```
5. Record genesis hash and compare across hosts:
   ```bash
   svc-node genesis hash --file "$HOME/.svc/node1/config/genesis.json"
   ```
6. Decide severity, then follow the matching section.

## 4. Alert-to-runbook map

`scripts/ops/svc-monitor.py` rules map to sections:

| Rule | Section |
|---|---|
| `reachable` | 5.1 Node process down |
| `peers` | 5.2 No peers |
| `progress` (cluster) | 5.3 No finality |
| `catching_up` | 5.4 Node behind |
| `network` / genesis mismatch | 5.5 Wrong chain |
| `validator_address` | 5.6 Wrong validator identity |
| `height_spread` | 5.4 or 5.7 |
| `min_height` | 5.4 |

### 4.1 Multi-node alert exercise

`scripts/ops/exercise_multinode_alerts.py` starts four validators and one full
node on loopback and exercises the real monitor CLI. It checks A1 healthy
cluster, A2 critical reachability alert after a validator stops, A3 alert
command delivery, A4 restart and catch-up, A5 alert clear, and A6 height-spread
alert plus rejoin.

```bash
python3 scripts/ops/exercise_multinode_alerts.py \
  --json-out /tmp/svc-alert-evidence.json
```

CI runs this in the dedicated `ops-alerts` workflow. Evidence is
local-single-host with `multi_host: false`. It does not replace a physical
multi-host incident drill.

### 4.2 Prometheus textfile rules

`scripts/ops/svc-monitor.py --metrics-file` writes node reachability, height,
catching-up, peer count, cluster height spread and active-alert gauges.
`scripts/ops/prometheus-svc-rules.yml` is an example rule set for a private
testnet. Thresholds are operator choices, not chain parameters. Validate the
file with `promtool check rules` before loading it. These rules are not
deployed by this repository and are not a production monitoring claim.

## 5. Runbooks

### 5.1 Node process down

Symptoms: `reachable` critical; `svc-node.pid` gone or process dead.

1. Confirm the process is not running: `kill -0 "$(cat HOME/svc-node.pid)"`.
2. Check the log tail for the exit reason (panic, disk, config).
3. Restart:
   ```bash
   ./scripts/laptop/bootstrap.sh start --home "$HOME/.svc/node1"
   ```
4. Wait for height to advance and `doctor` to report `ok`.
5. If it crashes repeatedly, stop and capture the log. Do **not** delete the
   home or keys. Escalate.

### 5.2 No peers

Symptoms: `peers` critical; `n_peers=0`.

1. Confirm P2P reachability to at least one other validator on port `26656`
   (or the configured P2P port).
2. Check `persistent_peers` in `config/config.toml` matches the coordinator's
   peer list.
3. Check the private overlay (LAN/WireGuard/Tailscale) before changing genesis.
4. Do not expose RPC or P2P to the public internet to "fix" peers.

### 5.3 No finality (cluster)

Symptoms: three or more nodes stop advancing; `progress` critical.

1. Confirm it is not a single-node problem: compare heights on all hosts.
2. Check clock skew across hosts; large skew can break consensus.
3. Confirm at least three of four validators are running (with four
   validators, three sign more than two thirds).
4. Check for a genesis or chain-ID mismatch (5.5).
5. Restart any stopped validator and wait for catch-up.
6. If finality does not return, capture all logs and escalate. A disposable
   chain may be reset by the founder, but only after evidence is saved.

### 5.4 Node behind / catching up

Symptoms: `catching_up=true`, low height, or height spread growing.

1. Confirm the node is connected to peers (5.2).
2. Check disk and CPU pressure; a full disk stalls block storage.
3. Let it catch up if the gap is small and shrinking.
4. If it is stuck, stop and restart it once. Do not repeatedly restart.
5. Do not copy a database or key from another host.

### 5.5 Wrong chain / genesis mismatch

Symptoms: `network` critical, or `genesis hash` differs across hosts.

1. Compare the genesis SHA-256 on every host with the coordinator's value.
2. Reinstall the coordinator's exact `genesis.json`; never hand-edit genesis.
3. Restart the node.
4. If a host ran a different chain, treat its app data as invalid for this
   network. Reset only that disposable node home, after saving evidence.

### 5.6 Wrong validator identity

Symptoms: `validator_address` warning; the node signs as an unexpected key.

1. Run `svc-node validator-key status --home HOME` and compare the public
   validator address with the coordinator's genesis.
2. If the key is wrong, stop the node. Do **not** copy a key from another host.
3. If key compromise is suspected, follow 5.10.

### 5.7 Partition / network split

Symptoms: subsets of nodes advance independently; height spread grows; peers
drop on one side.

1. Identify the partition boundary (overlay, firewall, switch).
2. Prefer restoring the network path over restarting nodes.
3. After reconnection, confirm all nodes converge to the same height and the
   same block hash.
4. Capture evidence before and after.

### 5.8 Clock skew

Symptoms: consensus timeouts, repeated round changes, or cross-host time
differences.

1. Compare `date -u +%s` across hosts.
2. Fix NTP/chrony on the affected host.
3. Restart the node only if it does not recover after time is correct.

### 5.9 Disk pressure

Symptoms: write errors, stalled height, `doctor` errors.

1. Check free space on the node home filesystem.
2. Remove disposable logs only if they are not needed as evidence.
3. Do not delete `data/` or key files.
4. If space cannot be recovered, stop the node and escalate.

### 5.10 Suspected key compromise

Symptoms: unexplained signing, validator identity change, or key file exposure.

1. Stop the affected validator immediately.
2. Do not copy, print or upload the key. Do not paste logs that may contain it.
3. Capture only public identity and file metadata (mode, owner, mtime).
4. Escalate to the founder as SEV1. Key rotation/remote-signer design is an
   open decision (D9); do not improvise an economic penalty.

### 5.11 Checkpoint mismatch

Symptoms: `svc-node checkpoint verify` fails.

1. Confirm the checkpoint file and genesis are the coordinator's exact copies
   (compare SHA-256).
2. Compare the checkpoint height and block hash with a live node.
3. A mismatch means the checkpoint or the chain is wrong. Do not "fix" a
   checkpoint by editing fields. Recreate it from a trusted source.

### 5.12 Clean restart and rejoin

1. Stop gracefully: `./scripts/laptop/bootstrap.sh stop --home HOME`.
2. Start: `./scripts/laptop/bootstrap.sh start --home HOME`.
3. Verify: `doctor` ok, height advancing, peers >= 1, validator address
   expected.
4. Confirm the node catches up to the cluster height.

## 6. Automated incident drill

`scripts/ops/test-incident-drill.sh` exercises the SEV2 path on a disposable
four-validator local chain: healthy monitor, stop validator 4, confirm n1-n3
continue to finalize, confirm the monitor exits 1 with a `reachable` alert,
restart validator 4, confirm catch-up, and run checkpoint verify. Evidence is
written to `docs/evidence/2026-12-09-incident-drill/` for the current run.

This is one-host evidence. A real multi-host drill still requires the physical
hosts and network paths in `docs/MULTI-HOST-HARNESS.md`.

## 7. Evidence to capture

For every SEV1/SEV2 incident, save a dated directory containing:

- monitor JSON (`svc-monitor.py --evidence`)
- `doctor` and `status` JSON per affected node
- `validator-key status` JSON (public fields only)
- genesis SHA-256 per host
- relevant log tail (redact anything that looks like a key)
- timeline with UTC timestamps and operator actions

Never include private keys, keystores or passphrases.

## 8. Recovery verification

An incident is resolved only when:

- every expected validator is running;
- all nodes report the same chain ID and genesis hash;
- heights converge within the configured tolerance;
- each node reports at least one peer and `catching_up=false`;
- a fresh checkpoint verify passes;
- the monitor returns exit code `0`.

Record the exact commands, outputs, commit and artifact hashes used.

## 9. Post-incident review

Write a short review with: impact, timeline, root cause, what worked, what did
not, and follow-up actions with owners. Do not change PoS, governance or
economic parameters as part of an incident fix without a founder decision.

## 10. Do not

- Do not expose RPC or P2P to the public internet.
- Do not copy, print, upload or commit private keys or keystores.
- Do not hand-edit genesis, checkpoints or app state.
- Do not reuse a validator key on a second host.
- Do not run mainnet or a public testnet from this runbook.
- Do not invent or change economic parameters.
- Do not claim an incident resolved without the verification in section 7.
