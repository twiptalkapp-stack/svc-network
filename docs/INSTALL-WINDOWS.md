# SVC validator on Windows 10/11 x64

This document covers installing, configuring and operating the SVC validator
supervisor on Windows.

> **Dashboard preview.** `windows/` contains a native Win32 dashboard and a
> background service, with a named-pipe status/control interface, a one-click
> disposable local devnet initialization (when enabled by the installer),
> bounded automatic restart, log rotation and unit tests. It is a
> **developer/administrator preview**: there is no MSI/MSIX, no code signing,
> and the window/service install has not been runtime-validated on Windows in
> this change. See [`../windows/README.md`](../windows/README.md) and
> [`WINDOWS-GUI-PLAN.md`](WINDOWS-GUI-PLAN.md). After an administrator
> installs it, ordinary users can open the dashboard from the Start Menu
> without PowerShell. The existing PowerShell/CLI workflow below remains the
> supported production path for advanced operators.
>
> The local-first mainnet launcher and bootstrap workflow is documented in
> [`MAINNET-LAUNCH.md`](MAINNET-LAUNCH.md). It is implemented and tested in
> local simulation only; mainnet preparation remains fail-closed.

Preview installer (administrator PowerShell, from `windows/`):

```powershell
.\scripts\build.ps1
.\scripts\install-service.ps1 -StartService -BinDir "C:\Program Files\SVC\svc-validator\bin"
```

The optional `-DevnetHome` must stay inside
`%ProgramData%\SVC\Validator\nodes`; the script rejects any other path, invalid
ports, and duplicate ports before it touches the service. Provisioning is
enabled unless `-DisableDevnetProvision` is passed. See
[`../windows/README.md`](../windows/README.md) for the full install and
first-run sequence.

## What this package is, and what it is not

`svc-validator.exe` is the native Windows x64 **validator control plane** for
SVC. It provides one workflow:

```
install -> validate -> start -> status / logs -> stop -> backup
```

It does **not** implement consensus and it does **not** contain the SVC chain
node. It launches and supervises the official SVC validator node executable
that you supply, with strict network separation around it.

The SVC repository contains no consensus node source, genesis file, chain ID,
network ID or seed addresses. Because of that, this package ships **no network
parameters**. You must supply verified official values. Nothing is invented.

## Prerequisites

| Requirement | Notes |
|---|---|
| Windows 10/11 x64 | Native x64 required; ARM64 is rejected by the build and runtime checks. |
| Official SVC validator node executable | Windows x64 PE. Not bundled. You must obtain it from the SVC project. |
| Verified official network parameters | Chain ID, network ID, genesis file + SHA-256, seeds. |
| PowerShell 5.1+ | Windows PowerShell or PowerShell 7 (`pwsh`). |
| (Build only) VS 2022 Build Tools | "Desktop development with C++" workload, for `link.exe`. |
| (Build only) Rust stable MSVC | `stable-x86_64-pc-windows-msvc`. |

## Option A - install from a built package

A package is only valid if its SHA-256 is published with it. Always verify
before running anything.

```powershell
# 1. Verify the zip checksum against the published SHA-256
Get-FileHash .\svc-validator-0.1.0-windows-x64.zip -Algorithm SHA256

# 2. Extract
Expand-Archive .\svc-validator-0.1.0-windows-x64.zip -DestinationPath .

# 3. Verify the package contents (manifest, PE x64, CLI behaviour)
pwsh .\svc-validator-0.1.0-windows-x64\scripts\verify-artifact.ps1 `
  -Path .\svc-validator-0.1.0-windows-x64

# 4. Install (elevated PowerShell recommended)
pwsh .\svc-validator-0.1.0-windows-x64\scripts\install-windows.ps1 -Profile testnet
```

The installer copies the binary to `%ProgramFiles%\SVC\svc-validator\bin`,
creates the profile tree under `%ProgramData%\SVC\svc-validator\testnet`, and
adds the binary to the machine `PATH`.

## Option B - build from source on a laptop

This is the reproducible native build. It refuses to run unless the Rust host
triple is `x86_64-pc-windows-msvc`, so a GNU cross-build can never be
mislabelled as MSVC.

```powershell
# 1. Install Visual Studio 2022 Build Tools with the C++ workload
winget install --id Microsoft.VisualStudio.2022.BuildTools -e `
  --override "--quiet --add Microsoft.VisualStudio.Workload.VCTools --includeRecommended"

# 2. Install Rust (rustup). Choose the MSVC toolchain when prompted.
winget install --id Rustlang.Rustup -e
rustup default stable-x86_64-pc-windows-msvc

# 3. Build, test and package
git clone https://github.com/twiptalkapp-stack/svc-network.git
cd svc-network
pwsh .\scripts\build-windows.ps1 -OutDir dist
```

Outputs:

```
dist/svc-validator-<version>-windows-x64/          staged package
dist/svc-validator-<version>-windows-x64.zip       downloadable archive
dist/SHA256SUMS.txt                                 exe + zip SHA-256
dist/build-report.txt                               build evidence
```

If `link.exe` is not found, open a "x64 Native Tools Command Prompt for VS
2022" and run the script from there.

## Configure a network profile

Two templates are shipped, one per network:

```
config/testnet.toml    TESTNET template (placeholders, must be filled)
config/mainnet.toml    MAINNET template (FAIL-CLOSED, must not be enabled yet)
```

`install` writes a copy to:

```
%ProgramData%\SVC\svc-validator\<network>\config\validator.toml
```

Edit it and replace every `REQUIRED_...` value with verified official data:

```toml
[chain]
chain_id = "..."          # official chain ID
network_id = "..."        # official network identifier
genesis_file = "C:\\...\\genesis.json"
genesis_sha256 = "..."    # 64 hex chars, SHA-256 of that exact file

[node]
binary = "C:\\...\\svc-node.exe"
home_dir = "C:\\ProgramData\\SVC\\svc-validator\\testnet\\data"
command = ["{binary}", "start", "--home", "{home}", "--chain-id", "{chain_id}"]

[rpc]
listen = "tcp://127.0.0.1:26657"

[p2p]
listen = "tcp://0.0.0.0:26656"
seeds = "nodeid@host:port"

[security]
allow_mainnet = false
mainnet_acknowledged = false
```

Windows paths in a quoted TOML string must escape backslashes
(`"C:\\ProgramData\\..."`). Alternatively use a TOML literal string with single
quotes, where no escaping is needed (`'C:\ProgramData\...'`). `install` writes
the home directory already escaped.

Then validate:

```powershell
svc-validator validate --profile testnet --root "C:\ProgramData\SVC\svc-validator"
```

Validation fails closed on placeholders, hash mismatches, wrong ports, wrong
network, a non-x64 node binary, or a data directory outside the profile root.

## Day-to-day workflow

```powershell
$root = "C:\ProgramData\SVC\svc-validator"

svc-validator status --profile testnet --root $root
svc-validator doctor --profile testnet --root $root

# Always preview the exact launch command first
svc-validator start  --profile testnet --root $root --dry-run

svc-validator start  --profile testnet --root $root
svc-validator status --profile testnet --root $root
svc-validator logs   --profile testnet --root $root --tail 100
svc-validator stop   --profile testnet --root $root

# Local backup with SHA-256 manifest; validator keys excluded by default
svc-validator backup --profile testnet --root $root
```

| Command | Purpose |
|---|---|
| `install` | Create profile tree and write config template. |
| `validate` | Strictly validate the profile configuration. |
| `show` | Print the effective configuration. |
| `start` | Validate, then launch the node (supports `--dry-run`). |
| `stop` | Stop the node recorded in the profile pid file. |
| `status` | Running/stopped state (`--json` for automation). |
| `logs` | Tail the most recent node log. |
| `backup` | Copy config/data to a timestamped folder with a SHA-256 manifest. |
| `doctor` | Diagnose environment, config, binary arch and gates. |

## Strict network separation

The supervisor enforces all of the following:

- the config `network` must equal `--profile`;
- a chain ID or network ID naming the opposite network is rejected;
- listener ports must be inside the profile's range
  (testnet `26000-26999`, mainnet `36000-36999`);
- `node.home_dir` must resolve inside the profile root;
- the genesis file SHA-256 must match the pinned value;
- the node binary must be a Windows x64 PE.

A testnet profile cannot accidentally point at mainnet data, ports or identity,
and vice versa.

## Mainnet is fail-closed

Mainnet cannot start by default. It requires all of:

1. verified official mainnet parameters (non-placeholder),
2. `security.allow_mainnet = true`,
3. `security.mainnet_acknowledged = true`,
4. `SVC_MAINNET_ACK=I_ACKNOWLEDGE_MAINNET_RISK` in the environment.

Do not enable mainnet until official parameters are verified, the security
review is complete and the founder explicitly approves activation.

## Troubleshooting

| Symptom | Cause / fix |
|---|---|
| `host triple is ... ; a real x86_64-pc-windows-msvc toolchain is required` | You are on a GNU or non-Windows toolchain. Install the MSVC Rust toolchain. |
| `link.exe not found` | Install VS Build Tools C++ workload or use the VS developer prompt. |
| `node.binary.arch` error | The supplied node executable is not x86-64. Obtain the x64 build. |
| `genesis.hash_mismatch` | The genesis file differs from the pinned hash. Re-obtain the official file. |
| `mainnet.fail_closed` | Expected. Mainnet is locked until official parameters and approval exist. |
| `already running` | A live pid file exists. Run `status`, then `stop`. |
