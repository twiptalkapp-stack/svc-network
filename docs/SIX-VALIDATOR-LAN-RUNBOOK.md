# Six-validator private testnet runbook (zero cost, physical laptops)

Status: prepared, not executed. No six-laptop run has happened. This runbook
does not authorize a public testnet or mainnet. It uses only local binaries, a
private LAN or WireGuard, and existing laptops.

Six is a recommended drill target, not a protocol minimum. The one-fault-tolerance
floor is four validators under the more-than-two-thirds quorum rule. Use the
founder-approved active-set size; adapt the topology and acceptance criteria if
a different size is approved.

Windows 10/11 hosts should also use
`docs/physical/WINDOWS-10-11-VALIDATION-KIT.md` for the exact PowerShell setup,
evidence collector and W1-W10 observation table. Independent operators and
signed attestations are defined in
`docs/physical/SIX-INDEPENDENT-OPERATOR-KIT.md`.

The harness can prove that six distinct machine identities answered over SSH and
that six non-loopback P2P addresses reached one chain. It cannot prove that the
six machines are physical laptops or that six different people operated them.
Record that as a human attestation; do not cite a run as physical evidence until
the attestation is signed and the verifier passes.

## 1. Topology and addressing

Use six laptops on one private network. A self-hosted WireGuard mesh is free and
works across sites; a single LAN switch is simpler.

| Host | Suggested address | SSH target | P2P advertise |
| --- | --- | --- | --- |
| v1 | 10.42.0.11 | `alice@10.42.0.11` | `10.42.0.11` |
| v2 | 10.42.0.12 | `bob@10.42.0.12` | `10.42.0.12` |
| v3 | 10.42.0.13 | `carol@10.42.0.13` | `10.42.0.13` |
| v4 | 10.42.0.14 | `dave@10.42.0.14` | `10.42.0.14` |
| v5 | 10.42.0.15 | `erin@10.42.0.15` | `10.42.0.15` |
| v6 | 10.42.0.16 | `frank@10.42.0.16` | `10.42.0.16` |

Use a different SSH account or key per laptop. Do not reuse one personal key for
all six, and do not run six node homes on one laptop. The evidence verifier
rejects duplicate SSH targets and duplicate machine IDs.

## 2. Firewall

Each laptop allows:

- SSH (22) only from the coordinator's address;
- P2P (26656 by default) from the other five validator addresses;
- nothing else inbound.

RPC (26657) and ABCI (26658) stay bound to `127.0.0.1`. Never expose RPC to the
LAN.

`nftables` example for v1 (root):

```nft
table inet svc {
  chain input {
    type filter hook input priority 0; policy drop;
    ct state established,related accept
    iif lo accept
    ip saddr 10.42.0.20 tcp dport 22 accept
    ip saddr { 10.42.0.12, 10.42.0.13, 10.42.0.14, 10.42.0.15, 10.42.0.16 } tcp dport 26656 accept
    icmp type echo-request accept
  }
}
```

`ufw` equivalent:

```bash
sudo ufw default deny incoming
sudo ufw allow from 10.42.0.20 to any port 22 proto tcp
sudo ufw allow from 10.42.0.12 to any port 26656 proto tcp
# repeat for the other four addresses, then:
sudo ufw enable
```

Verify from another laptop:

```bash
nc -vz 10.42.0.11 26656   # should connect
nc -vz 10.42.0.11 26657   # should fail
```

## 3. Binaries

Build once on a trusted machine and copy the binaries over the private network.
Record SHA-256 for `svc-node`, `svc-wallet` and `cometbft`.

```bash
cd node && go build -trimpath -o /tmp/svc-bin/svc-node ./cmd/svc-node
cd node && go build -trimpath -o /tmp/svc-bin/svc-wallet ./cmd/svc-wallet
sha256sum /tmp/svc-bin/*
```

Place them in `~/.local/bin` on every laptop or pass `--upload-binaries` to the
harness, which checks the remote checksum.

## 4. Inventory

Copy `scripts/multihost/inventory.example.json` to `inventory.json` and expand
it to six hosts. Every host must have a distinct `ssh` target and
`p2p_advertise`. Use a disposable chain ID:

```json
{
  "network": {
    "chain_id": "svc-local-founder-six-1",
    "network_id": "svc-local-founder-six-1",
    "base_p2p_port": 26656,
    "base_rpc_port": 26657,
    "base_abci_port": 26658
  },
  "ssh": {"port": 22, "key": "~/.ssh/svc-rehearsal", "known_hosts": "~/.ssh/known_hosts"},
  "hosts": [
    {"name": "v1", "ssh": "alice@10.42.0.11", "home": "$HOME/.svc/v1", "bin_dir": "$HOME/.local/bin", "p2p_advertise": "10.42.0.11"},
    {"name": "v2", "ssh": "bob@10.42.0.12", "home": "$HOME/.svc/v2", "bin_dir": "$HOME/.local/bin", "p2p_advertise": "10.42.0.12"},
    {"name": "v3", "ssh": "carol@10.42.0.13", "home": "$HOME/.svc/v3", "bin_dir": "$HOME/.local/bin", "p2p_advertise": "10.42.0.13"},
    {"name": "v4", "ssh": "dave@10.42.0.14", "home": "$HOME/.svc/v4", "bin_dir": "$HOME/.local/bin", "p2p_advertise": "10.42.0.14"},
    {"name": "v5", "ssh": "erin@10.42.0.15", "home": "$HOME/.svc/v5", "bin_dir": "$HOME/.local/bin", "p2p_advertise": "10.42.0.15"},
    {"name": "v6", "ssh": "frank@10.42.0.16", "home": "$HOME/.svc/v6", "bin_dir": "$HOME/.local/bin", "p2p_advertise": "10.42.0.16"}
  ]
}
```

Validate offline before any connection:

```bash
python3 scripts/multihost/svc_multihost.py --inventory inventory.json --validate-inventory
```

## 5. Clock and network preflight

Every laptop must use NTP or chrony. The harness records each host clock and the
evidence verifier rejects a spread over 60 seconds.

```bash
timedatectl status
chronyc tracking
```

Run preflight only. It creates no keys:

```bash
python3 scripts/multihost/svc_multihost.py \
  --inventory inventory.json --workdir /tmp/svc-six \
  --transport ssh --ssh-key ~/.ssh/svc-rehearsal \
  --known-hosts ~/.ssh/known_hosts \
  --require-distinct-machines --preflight-only
```

`--require-distinct-machines` fails before key creation if machine IDs collapse
or P2P addresses are loopback. Do not bypass it for a physical run.

## 6. Full run

```bash
SVC_WALLET_PASSPHRASE='<strong passphrase>' \
python3 scripts/multihost/svc_multihost.py \
  --inventory inventory.json --workdir /tmp/svc-six \
  --transport ssh --ssh-key ~/.ssh/svc-rehearsal \
  --known-hosts ~/.ssh/known_hosts \
  --require-distinct-machines --create-allocations \
  --restart-check --min-height 20 --health-timeout 900
```

Acceptance criteria, all required:

- `status: ok`, `scope.multi_host: true`, `scope.orchestration_only: false`;
- `scope.distinct_machines == 6`;
- H1-H12 passed, including H10 restart/rejoin and H12 cleanup;
- zero private keys uploaded or downloaded;
- every host received the same `genesis.json` hash;
- the verifier below passes.

## 7. Verify the evidence

```bash
python3 scripts/multihost/verify_evidence.py \
  --evidence /tmp/svc-six/evidence/multihost.json \
  --expect-validators 6
```

Exit code 0 means the evidence is internally consistent for a six-host claim.
It still does not prove physicality. Attach a short signed attestation listing,
for each host, the asset tag or serial number, physical location, operator name
and the statement that the machine is a distinct physical laptop. The
attestation is a human gate and must be reviewed, not generated by this tool.

## 8. Partition and rejoin (manual)

The harness does not automate partitions. On v1, block P2P from v2 for 60
seconds:

```bash
sudo nft add rule inet svc input ip saddr 10.42.0.12 tcp dport 26656 drop
```

Observe on another laptop:

```bash
svc-node status --home ~/.svc/v2   # peers drop, height may stall
```

Remove the rule:

```bash
sudo nft delete rule inet svc input ip saddr 10.42.0.12 tcp dport 26656 drop
```

v2 must reconnect, catch up and return to the same height as the others. Record
timestamps, heights and peer counts before, during and after. A partition that
does not rejoin is a blocker, not a flake.

## 9. Restart, power loss and disk-full

- Clean restart: H10 covers stopping one node and restarting it. Keep the
  evidence.
- Power loss: hard power off one laptop, wait 30 seconds, boot it, start the
  node, confirm it rejoins. Before restarting, check the signer watermark:
  `svc-node signer status --state ~/.svc/v1/signer-state.json`. The height must
  not be below the last signed height. A rolled-back watermark is a stop
  condition.
- Disk full: fill a scratch filesystem, not the node home, and confirm the node
  reports the error and stops finalising rather than corrupting state. Do not
  test this on a laptop holding the only key copy.

## 10. Key custody for the rehearsal

- Keys are generated on each laptop by `svc-node init` and never leave it.
- Make one sealed backup per laptop on separate media. Record the public key and
  the backup location; never copy a private key to another laptop or into chat.
- Rehearse restore on a spare machine and compare the public key, then destroy
  the rehearsal copy.
- The file signer is acceptable only for this private testnet. A mainnet
  candidate must use the HSM or remote-signer path in
  `docs/PRODUCTION-SIGNER.md`.

## 11. Stop and roll back

Stop all nodes:

```bash
for h in alice@10.42.0.11 bob@10.42.0.12 carol@10.42.0.13 dave@10.42.0.14 erin@10.42.0.15 frank@10.42.0.16; do
  ssh "$h" 'pkill -f "svc-node start" || true'
done
```

Delete `/tmp/svc-six`, the per-host node homes and any uploaded binaries. No
system service or root install is created by the harness. Keep the evidence and
the attestation; delete the keys only after the evidence is archived.

## 12. What this still does not prove

- Physicality and independent human operation, unless attested.
- HSM custody; the file signer is used here.
- Byzantine validator behaviour beyond a clean restart and a partition.
- Public firewall/NAT behaviour, cross-continent latency or DDoS resistance.
- Mainnet economics, governance or activation. None are approved.
