# SVC Validator Windows dashboard and background service (preview)

Status: **first vertical slice. Not a consumer-ready installer.** The code in
this directory builds and is unit-tested on Linux and cross-compiled for
Windows. This change includes a native Windows CI job that runs the unit tests
and builds the binaries, but no manual run of the window or service has been
performed. Do not describe it as a finished Windows product until that evidence
exists.

This module implements the Phase 0 contracts and a Phase 1/3 vertical slice from
[`../docs/WINDOWS-GUI-PLAN.md`](../docs/WINDOWS-GUI-PLAN.md):

- a least-privilege Windows service that supervises the node;
- a local named-pipe protocol with an explicit DACL and remote-client rejection;
- a versioned, truthful `status/v1` contract;
- a native Win32 dashboard with start, stop, refresh, logs, diagnostics,
  profile selection and explicit auto-start consent;
- automated tests for the protocol, status invariants, redaction, consent,
  settings, dashboard rendering, process supervision and IPC.

## What the dashboard can and cannot do

Can:

- show whether the background service and node are reachable, running or
  stopped, with the real PID;
- show chain ID, height, catching-up, peer count, latest block time and
  validator address when the local RPC endpoint returns them;
- show disk free/total space for the data volume;
- start and stop a node supervised by the service;
- initialize a disposable **local devnet** data folder when the installer
  enabled it: the service generates validator and allocation keys locally,
  writes them under the administrator-protected data folder, builds and
  verifies genesis, and never returns key material over the pipe;
- tail redacted logs and run the existing `doctor` command;
- select the devnet or testnet profile (the devnet data folder must stay under
  the administrator-controlled `nodes` directory);
- record and revoke explicit consent for auto-start.

The service restarts a crashed devnet node with bounded exponential backoff
(2s, 4s, 8s ... capped at 60s, five attempts by default) and rotates
`node-*.log` files, keeping the newest 20. A node stopped from the dashboard is
never restarted automatically.

Cannot, by design in this milestone:

- create mainnet keys, a live genesis, public testnet genesis, chain IDs, seeds
  or network parameters;
- read, export or display validator private keys or passphrases;
- unlock a vault or report a vault as unlocked;
- enable mainnet or bypass `SVC_MAINNET_ACK`;
- apply the Windows Automatic start type itself; after consent is recorded, an
  administrator runs `svc-validator-service.exe --enable-autostart`, which
  refuses without a current consent record;
- install itself, update itself, sign binaries or run without an administrator
  installing the service once.

## Architecture

```
svc-validator-gui.exe (interactive user)
        │  one length-prefixed JSON request per connection
        ▼
\\.\pipe\svc-validator-v1   DACL: SYSTEM, Administrators, service account, Interactive Users
        │
svc-validator-service.exe (NT SERVICE\SvcValidator)
        │  direct exec, no shell
        ├── svc-node.exe start --home <devnet home>
        └── svc-validator.exe --profile testnet --root <root> start|stop|status|logs|doctor
```

The GUI never opens a key file, starts a process or writes node configuration.
It sends requests to the service and renders the response. The service removes
sensitive environment variables from child processes and redacts log lines
before they cross the pipe.

### Why Go and Win32 instead of WPF/.NET

The repository already builds a Go node and a Rust supervisor, and the CI and
developer environment can cross-compile and unit-test Go for Windows from
Linux. A native Win32 UI in Go keeps the new module in the existing toolchain,
has no WebView2/.NET runtime dependency, and lets the security-relevant code
(status, redaction, consent, settings, IPC framing) be tested on every platform.
The trade-off is a smaller widget set and more manual Win32 code than WPF; the
UI is intentionally a single window with standard controls.

## Build

### On Windows

Requirements: Windows 10/11, Go 1.26 or newer, PowerShell 5.1+.

```powershell
cd windows
.\scripts\build.ps1
```

Outputs:

- `dist\svc-validator-gui.exe` (GUI subsystem, no console window)
- `dist\svc-validator-service.exe`
- `dist\SHA256SUMS.txt`

### Cross-compile from Linux/macOS

```bash
cd windows
GOOS=windows GOARCH=amd64 go build ./...
GOOS=windows GOARCH=amd64 go vet ./...
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H windowsgui" -o dist/svc-validator-gui.exe ./cmd/svc-validator-gui
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o dist/svc-validator-service.exe ./cmd/svc-validator-service
```

`GOOS=windows GOARCH=arm64` also cross-compiles. ARM64 has not been run.

### Test

```bash
cd windows
go test ./...
go test -race ./...
GOOS=windows GOARCH=amd64 go vet ./...
GOOS=windows GOARCH=amd64 go test -c -o /tmp/ipc.test.exe ./internal/ipc
```

The last command proves the Windows-only named-pipe tests compile. The Windows
CI job runs the unit tests natively, including the pipe test.

## First run (ordinary user, no PowerShell)

1. Open **SVC Validator** from the Start Menu.
2. If the data folder is empty, press **Initialize local devnet**. Confirm the
   prompt. The service creates a disposable `svc-local-gui-1` chain with local
   keys under `%ProgramData%\SVC\Validator\nodes\devnet`, builds genesis and
   verifies it. This button is only enabled when the installer allowed it.
3. Press **Start**. Wait for the node state to become Running.
4. Press **Refresh** to see height and peers, **View logs** for redacted logs,
   and **Diagnostics** for the node `doctor` output.
5. Press **Stop** before closing the dashboard for a clean shutdown.

The local devnet has no value, no peers outside this machine and no relation to
mainnet. Do not use it for real funds.

## Install (administrator, once)

There is no MSI/MSIX yet. An administrator installs the service and Start Menu
shortcut once; ordinary users then open **SVC Validator** from the Start Menu
and do not need PowerShell.

```powershell
# Elevated PowerShell
cd windows
.\scripts\build.ps1
.\scripts\install-service.ps1 -StartService -BinDir "C:\Program Files\SVC\svc-validator\bin"
```

`-BinDir` is optional. It copies `svc-node.exe`, `svc-validator.exe` and
`cometbft.exe` from an existing SVC package into the install directory so the
service can find them. Without it, the dashboard truthfully reports the node
binary as missing; an administrator can copy the binaries or edit
`service.json`.

`-DevnetHome` is optional and must stay inside
`%ProgramData%\SVC\Validator\nodes`; the installer rejects any other path. The
three devnet ports must be distinct and between 1 and 65535. Provisioning is
enabled unless `-DisableDevnetProvision` is passed.

If you are reinstalling, stop the existing `SvcValidator` service first so the
running executable can be replaced.

`install-service.ps1`:

1. copies both executables to `%ProgramFiles%\SVC\Validator`;
2. creates the service `SvcValidator` as `NT SERVICE\SvcValidator` with
   `SERVICE_SID_TYPE_UNRESTRICTED`, Manual start, and no elevation at runtime;
3. sets `%ProgramData%\SVC\Validator` to SYSTEM/Administrators/service-account
   full control only;
4. writes `service.json` with the devnet ports (27657 RPC, 27656 P2P, 27658
   ABCI) and, unless `-DisableDevnetProvision` is passed, enables the
   dashboard's **Initialize local devnet** action; the file is ACL-restricted
   to SYSTEM, Administrators and the service account;
5. grants the service account read/execute on the install directory and Users
   read/execute on the install directory;
6. creates a Start Menu shortcut.

Re-running install preserves an existing `service.json` profile and data-folder
choice, updates the provisioning flag and ports from the command line, and
refuses to overwrite an existing service.

The service start type is Manual. Auto-start is only enabled after the user
records consent in the dashboard **and** an administrator changes the service
start type to Automatic. The dashboard reports the observed start type and
never claims auto-start is on when it is not. Auto-start here means the Windows
service starts at boot; the node still requires the user's Start action and is
never started automatically by this milestone. An administrator applies the
user's consent with:

```powershell
# Elevated PowerShell, after the user ticks the consent box in the dashboard
& "$env:ProgramFiles\SVC\Validator\svc-validator-service.exe" --enable-autostart

# Turn it off again
& "$env:ProgramFiles\SVC\Validator\svc-validator-service.exe" --disable-autostart
```

`--enable-autostart` refuses to act when the consent record is missing,
malformed, revoked or written for an older consent text. Ordinary users do not
need this command unless they want the service to start at boot.

Uninstall (removes the program and service, keeps data). Close the dashboard
first:

```powershell
.\scripts\uninstall-service.ps1
```

## Security properties

- Dedicated virtual service account, not LocalSystem and not the interactive
  user.
- Named pipe, not TCP; `PIPE_REJECT_REMOTE_CLIENTS`; explicit DACL with no
  `Everyone`/`Authenticated Users` ACE.
- 4-byte length prefix with a hard message limit; JSON decoding rejects unknown
  fields and unsupported protocol versions.
- No shell. Executables and arguments are passed directly to the OS.
- Sensitive environment variables (`SVC_VALIDATOR_KEY_PASSPHRASE`,
  `SVC_KEY_PASSPHRASE`, `SVC_VAULT_PASSPHRASE`, `SVC_MAINNET_ACK`) are removed
  from child environments.
- The named-pipe DACL grants full control only to SYSTEM, Administrators and the
  service account. Interactive users get read/write but not pipe-instance
  creation, and remote pipe clients are rejected.
- The status contract has no field for a private key, passphrase, seed or
  genesis secret, and the response path rejects known secret markers.
- Mainnet is rejected in settings validation and again in the controller.
- Auto-start consent is versioned, hashes the exact wording, is off by default,
  and a missing/malformed record never implies consent.

## Known limitations and next steps

Not implemented in this slice:

- signed MSI/MSIX installer and first-run wizard;
- Authenticode signing and SmartScreen reputation;
- per-user pipe ACL (the current DACL allows any interactive user on the
  machine to control the node; there are no key operations, but multi-user
  separation is still a hardening item). A user can also hold the single pipe
  instance until the 30-second request timeout, so concurrent GUI instances and
  a hostile local user can delay each other;
- consent is machine-wide, not attributed to a Windows user. An administrator
  should confirm with the intended user before applying auto-start; per-user
  consent and a per-user pipe ACL are follow-up work;
- service crash-loop protection is bounded automatic restart with backoff;
  Windows Job Objects with kill-on-close are still not implemented, so a hard
  service crash can leave a node process behind. Shutdown waits for an in-flight
  request, so a long testnet start/stop can exceed the SCM stop window;
- first-run initialization is implemented for a disposable local devnet only.
  Public testnet and mainnet still require verified official parameters,
  keys and genesis from a separate founder-authorized process;
- live log streaming (the GUI loads a tail on demand);
- testnet end-to-end setup: testnet mode delegates to the existing Rust
  supervisor root, and the installer does not modify that separate tree. An
  administrator must grant the service account access to it and set
  `rpc_endpoint` to the loopback RPC in `service.json`. Devnet is the
  default path; testnet has only unit-test coverage here;
- a status response that contains a secret-like marker is blocked entirely. A
  benign node error that names a key file can therefore hide status until the
  error clears; this is deliberately fail-closed;
- tray icon, notifications, accessible screen-reader labels, high-contrast
  review, and per-monitor DPI layout tuning (the process is DPI-aware, but the
  fixed control sizes are not scaled);
- vault lock/unlock UI (deliberately out of scope; keys stay with the node);
- updater and update signature verification;
- Windows runtime validation of the window, service install, ACLs, reboot
  recovery and ARM64;
- mainnet activation (must remain blocked).

Recommended next steps, in order:

1. Run the Windows CI job and a manual Windows 10/11 test: build, install,
   open the window, initialize a local devnet, start/stop it, read logs, run
   diagnostics, kill the node to observe one automatic restart, uninstall,
   reinstall, reboot.
2. Add a Windows integration test that starts a real local devnet and asserts
   status transitions over the pipe.
3. Add per-user or per-install SID to the pipe DACL and a test that a second
   standard user is denied.
4. Build a WiX v4 MSI/MSIX that performs the copy, ACL and service registration
   with the same logic, then sign it.
5. Add a tray icon, notifications and per-monitor DPI layout tuning.

Do not claim Windows runtime validation, code signing, an installer or mainnet
support until the corresponding item above is completed with evidence.
