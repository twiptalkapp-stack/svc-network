# Windows 10/11 physical validation kit

Status: **prepared, not executed.** No claim is made that this kit has been run
on physical Windows hardware. The only existing physical Windows record is the
founder-reported single-laptop run in
`docs/evidence/2026-12-09-windows-physical-laptop/`, which is not a multi-host
or six-operator validation.

This kit is for a private, disposable test chain. It does not authorize mainnet,
a public testnet, production keys or value-bearing transactions.

## 1. What this kit must prove

A Windows run is evidence only if all of the following are recorded:

1. The machine is a distinct physical Windows 10 or 11 host, not a VM, WSL
   container or the same laptop under a different name.
2. The package and binaries match the published SHA-256 values.
3. The node joins a chain with at least two other distinct physical hosts over a
   non-loopback network.
4. The node signs, produces or validates blocks, restarts, rejoins and keeps the
   same genesis hash and app hash as the other hosts.
5. A partition, a clean restart and a power-loss recovery are observed.
6. No private key leaves the host, and the signer watermark never regresses.
7. A named operator signs the attestation.

A single laptop run proves installation and local operation only. It does not
prove multi-host consensus.

## 2. Hardware and OS baseline

Record, do not assume:

| Item | Minimum | Evidence |
|---|---|---|
| OS | Windows 10 22H2 x64 or Windows 11 x64 | `Get-CimInstance Win32_OperatingSystem` |
| CPU | 4 cores, x64 | `Get-CimInstance Win32_Processor` |
| RAM | 8 GB | `Get-CimInstance Win32_ComputerSystem` |
| Free disk | 20 GB on the node volume | `Get-PSDrive` |
| Network | Wired Ethernet preferred; non-loopback LAN or WireGuard | `Get-NetIPConfiguration` |
| Time | Windows Time service synced | `w32tm /query /status` |
| Disk encryption | BitLocker recommended for custody hosts | `Get-BitLockerVolume` |
| Secure Boot / TPM | Record state; do not claim HSM | `Confirm-SecureBootUEFI`, `Get-Tpm` |

Do not use a Windows VM, a cloud VM, WSL, a container or a shared laptop account
for a "physical" claim. If a VM is used, label the evidence as virtual.

## 3. Artifacts

Build once on a trusted machine, or use a signed release artifact. Record:

```powershell
Get-FileHash .\svc-node.exe -Algorithm SHA256
Get-FileHash .\svc-wallet.exe -Algorithm SHA256
Get-FileHash .\cometbft.exe -Algorithm SHA256
Get-FileHash .\svc-windows-amd64.zip -Algorithm SHA256
```

The evidence collector records these hashes automatically. Do not run an
artifact whose hash is not in the release manifest.

## 4. Per-host setup

Run PowerShell **as Administrator** for the read-only security probes. Use a
dedicated non-admin account for the node process where possible.

```powershell
$ErrorActionPreference = "Stop"
$root = "$env:USERPROFILE\.svc\v1"
New-Item -ItemType Directory -Force $root | Out-Null

# Initialise a disposable local identity. Do not reuse a mainnet key.
.\svc-node.exe init --home $root --chain-id svc-local-founder-six-1

# Start the node in its own window. Keep the console output.
.\svc-node.exe start --home $root
```

The exact `init`/`start` flags are the ones supported by the artifact under
test; run `svc-node.exe init --help` and `svc-node.exe start --help` and paste
the output into the evidence bundle. Do not guess flags.

## 5. Firewall

Allow P2P only from the other validator addresses. Keep RPC and ABCI on
loopback.

```powershell
New-NetFirewallRule -DisplayName "SVC P2P v1" -Direction Inbound `
  -Protocol TCP -LocalPort 26656 -RemoteAddress 10.42.0.12,10.42.0.13,10.42.0.14,10.42.0.15,10.42.0.16 `
  -Action Allow

# Do not create inbound rules for 26657 or 26658.
Get-NetFirewallRule -DisplayName "SVC *" | Format-List
```

From another host, `Test-NetConnection 10.42.0.11 -Port 26656` must succeed and
`-Port 26657` must fail.

## 6. Evidence collection

Run the collector on each Windows host:

```powershell
.\scripts\physical\collect-windows-evidence.ps1 `
  -NodeHome "$env:USERPROFILE\.svc\v1" `
  -BinDir "C:\svc\bin" `
  -Rpc "tcp://127.0.0.1:26657" `
  -Operator "Alice Example" `
  -Role "validator-v1" `
  -OutFile "C:\svc-evidence\v1-evidence.json"
```

The collector reads OS, hardware, security posture, binary hashes, ACLs,
firewall rules, node status, supply and signer watermark. It does **not** read
or copy a private key, keystore password or seed phrase. Review the script before
running it.

It writes:

- `v1-evidence.json` — machine-readable evidence;
- `v1-evidence.json.sha256` — file hash.

Copy both files to the coordinator over the private network. Do not copy a node
home, key file, vault or backup.

## 7. Required observations

Record these manually in the evidence bundle, with UTC timestamps and the
observed height/peer count:

| Step | Action | Pass condition |
|---|---|---|
| W1 | Fresh install | `svc-node version` and `cometbft version` run; package hash matches |
| W2 | Init and start | Node starts; genesis hash matches the coordinator's hash |
| W3 | Join | At least two distinct remote peers; height advances |
| W4 | Query | `query supply` and `query network` match the coordinator |
| W5 | Clean restart | Stop, start, rejoin, height catches up |
| W6 | Power loss | Hard power off, boot, start, rejoin; signer watermark did not regress |
| W7 | Partition | Block P2P to one peer for 60 seconds; peer count drops; rejoin after unblock |
| W8 | Disk pressure | Fill a scratch volume, not the node home; node reports an error and does not corrupt state |
| W9 | Stop | Stop cleanly; no service left running |
| W10 | Attestation | Named operator signs the attestation |

A failure is a blocker. Do not average a failed run with a passing run.

## 8. Package contents

The coordinator's bundle for one host must contain:

- `v1-evidence.json` and its `.sha256`;
- console logs from `init` and `start`;
- the exact `--help` output for the commands used;
- screenshots or photos of the machine label/serial and the Windows About page;
- the signed attestation;
- a `README.md` stating what was and was not proven.

Name the directory `docs/evidence/YYYY-MM-DD-windows-physical-<host>/` only after
the run actually happens. Do not create a placeholder evidence directory and
call it a run.

## 9. Stop conditions

Stop and report, do not continue, if:

- the binary hash does not match;
- the genesis hash differs from the coordinator's;
- a private key is requested, copied or printed;
- the signer watermark is lower than the last signed height;
- the node cannot rejoin after a restart or partition;
- a host is a VM or shares a machine ID with another host;
- an operator cannot independently confirm their own host.

## 10. Non-claims

This kit does not prove HSM custody, production key management, public-network
resistance, DDoS resistance, cross-continent latency, mainnet economics or
governance. It does not authorize activation.
