# Six independent operator kit

Status: **prepared, not executed.** No six-operator run has happened. This kit
defines the minimum evidence and human attestations needed to make a six-host
claim. It does not authorize a public testnet or mainnet.

Six is a recommended drill target, not a protocol minimum. The one-fault-tolerance
floor is four validators under the more-than-two-thirds quorum rule. Use the
founder-approved active-set size; adapt the role counts and acceptance criteria
if a different size is approved.

Use this with `docs/SIX-VALIDATOR-LAN-RUNBOOK.md` (topology, firewall, harness)
and `docs/physical/WINDOWS-10-11-VALIDATION-KIT.md` (Windows hosts). Record each
power-loss, partition/rejoin, disk-full and clock-skew drill with
`docs/templates/DRILL-EVIDENCE-TEMPLATE.md`. The harness can prove six distinct
SSH targets and six non-loopback P2P addresses. It cannot prove physicality or
independent human control; only signed attestations and review can do that.

## 1. Roles

| Role | Count | Responsibility |
|---|---|---|
| Coordinator | 1 | Builds artifacts, distributes hashes, runs the harness, collects evidence, verifies the bundle |
| Operators | 6 | Each controls one distinct physical host and one node home; runs the local commands; signs an attestation |
| Reviewer | 1 or more | Independent of the coordinator and operators; checks hashes, attestations, genesis and evidence consistency |

Recruiting and screening those operators is covered by
`docs/VALIDATOR-RECRUITMENT.md`, which holds the eligibility rules, the
independence screening, the intake record and the onboarding sequence. This kit
starts where that package ends: everyone is accepted and has a verified host.

The coordinator must not also be one of the six operators for a "six
independent operators" claim. A reviewer may not be the coordinator or an
operator. If the same person must fill two roles, record that and do not claim
independence.

## 2. Independence requirements

Each host must have:

- a distinct physical machine, with a serial/asset tag and a photo;
- a distinct OS installation and machine ID;
- a distinct SSH account or key, not shared with another host;
- a distinct non-loopback P2P address;
- a distinct node home;
- an operator who can confirm the host is theirs and who signs the attestation.

The verifier rejects duplicate SSH targets, duplicate machine IDs and loopback
P2P addresses. It also requires the evidence to name the network it was
produced for (`network.chain_id`, `network.network_id`, `network.genesis_sha256`)
and requires every host's recorded public identity to carry that same chain and
network ID, so evidence from a different chain cannot be cited for this
drill. It cannot detect a hypervisor, a shared physical machine with
six VMs, or one person operating six hosts. Those are human checks.

## 3. Artifact distribution

The coordinator builds once and publishes:

```bash
cd node
CGO_ENABLED=0 go build -trimpath -buildvcs=false -o /tmp/svc-bin/svc-node ./cmd/svc-node
CGO_ENABLED=0 go build -trimpath -buildvcs=false -o /tmp/svc-bin/svc-wallet ./cmd/svc-wallet
sha256sum /tmp/svc-bin/*
```

Record the source commit, Go version, build command, binary hashes and the
package hash. Each operator verifies the hash locally before running anything.
Do not send a private key, vault or node home over the network.

## 4. Inventory

Copy `scripts/multihost/inventory.example.json` and expand it to six hosts.
Every host needs a distinct `ssh`, `home`, `bin_dir` and `p2p_advertise`.
Validate offline first:

```bash
python3 scripts/multihost/svc_multihost.py \
  --inventory inventory.json --validate-inventory
```

Preflight creates no keys and fails on collapsed machine IDs or loopback P2P:

```bash
python3 scripts/multihost/svc_multihost.py \
  --inventory inventory.json --workdir /tmp/svc-six \
  --transport ssh --ssh-key ~/.ssh/svc-rehearsal \
  --known-hosts ~/.ssh/known_hosts \
  --require-distinct-machines --preflight-only
```

## 5. Run sequence

1. Each operator installs the verified artifact on their own host.
2. Each operator runs the Windows or Linux evidence collector and sends only
   the evidence JSON, its hash and console logs to the coordinator.
3. The coordinator assembles the genesis, distributes the genesis hash and
   starts the six-host run with `--create-allocations --restart-check`.
4. Each operator records W1-W10 from the Windows kit, or the Linux equivalent.
5. The coordinator runs the partition/rejoin and power-loss drills with the
   affected operator watching their own host.
6. The coordinator runs `scripts/multihost/verify_evidence.py`.
7. The reviewer independently re-runs the verifier and checks every attestation
   against the host serial/photo and the operator identity.

## 6. Acceptance criteria

All required:

- `status: ok`, `scope.multi_host: true`, `scope.orchestration_only: false`;
- `scope.distinct_machines == 6`;
- H1-H12 passed, including restart/rejoin and cleanup;
- six distinct serial/asset tags and six signed attestations;
- the same genesis hash on all six hosts;
- zero private keys uploaded or downloaded;
- no signer watermark regression after power loss;
- partition and rejoin observed with timestamps and heights;
- the reviewer's independent verifier run exits 0.

Any failed item is a blocker. Do not merge a failed run with a later passing run
or describe a loopback/VM rehearsal as six independent operators.

## 7. Evidence bundle

```
docs/evidence/YYYY-MM-DD-six-operator/
  README.md                 what ran, what did not, exact commits and hashes
  inventory.redacted.json   no passwords, no private keys
  multihost.json            harness evidence
  verify.txt                verifier output and exit code
  v1-evidence.json          per-host collector output
  v1-evidence.json.sha256
  v1-attestation.md         signed operator statement
  ...
  logs/                     init/start/partition/power-loss logs
  SHA256SUMS                binds every file
```

Redact public IPs only if the founder requires it; keep enough addressing to
show the hosts were non-loopback and distinct. Never redact a hash, height,
timestamp or attestation signature.

## 8. Attestation

Use `docs/physical/ATTESTATION-TEMPLATE.md`. Each operator signs their own
statement. A coordinator-written statement for all six is not independent
evidence.

## 9. Non-claims

This kit does not prove HSM custody, public-network resistance, DDoS resistance,
cross-continent latency, mainnet economics or governance. It does not authorize
activation. A six-operator private run is necessary evidence, not sufficient for
mainnet GO.
