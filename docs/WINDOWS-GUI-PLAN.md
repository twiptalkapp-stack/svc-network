# Windows GUI and background service — assessment and implementation plan

Status: **Phase 0 contracts and a Phase 1/3 vertical slice are implemented in
`windows/`. There is still no signed MSI/MSIX, no code signing, and no Windows
runtime validation in this change.** The existing CLI remains the supported
production path. Read `windows/README.md` for exact build, test, install and
limitation details. Do not describe SVC as having a finished consumer Windows
product until the remaining phases ship with evidence.

## 0. Implementation status (2026-12-11)

Implemented in `windows/` as a Go module:

| Area | What exists | Evidence |
|---|---|---|
| Status contract | `status/v1` JSON with truthfulness invariants; unknown values are null plus a reason | `internal/status` unit tests |
| IPC | One length-prefixed JSON request per connection; 4-byte header; hard size limit; unknown fields rejected | `internal/protocol`, `internal/ipc` tests |
| Windows IPC | Named pipe `\\.\pipe\svc-validator-v1`; explicit DACL for SYSTEM, Administrators, the service account and Interactive Users, with pipe-instance creation denied to Interactive Users; `PIPE_REJECT_REMOTE_CLIENTS` | Windows-only pipe test is compiled on Linux and configured to run in the Windows CI job; results are pending |
| Service | `svc-validator-service.exe` hosts a Windows service as `NT SERVICE\SvcValidator`; Manual start; start/stop; graceful shutdown | Cross-compiled; controller/manager logic unit-tested through fakes; SCM host not runtime-tested |
| Supervisor | Devnet manager starts `svc-node start --home`; testnet manager delegates to `svc-validator.exe --profile testnet ...` | Controller/manager tests with a fake runner |
| Status collection | Loopback CometBFT JSON-RPC `status`/`net_info`; disk free/total; service start type queried with least privilege | RPC and controller tests |
| Logs and diagnostics | Redacted log tail and `doctor` output, bounded size | Log/redaction tests |
| Settings | Administrator-controlled file; dashboard may change only profile and devnet data folder, never binary paths | Settings tests |
| Consent | Versioned auto-start consent, exact wording hash, default off, malformed record never grants | Consent tests |
| GUI | Native Win32 window: status rows, profile selector, Start/Stop/Refresh, logs, diagnostics, consent checkbox, plain-language unavailable states | Cross-compiled; dashboard rendering tested on Linux; **window not run on Windows here** |
| Build/CI | `scripts/build.ps1`, administrator install/uninstall scripts, `windows-gui.yml` Linux cross-build and Windows native test/build jobs | Workflow committed; results depend on CI run |

Not implemented in this change:

- signed MSI/MSIX installer and first-run wizard;
- Authenticode signing, SmartScreen reputation and updater;
- per-user pipe ACL (the current DACL admits any interactive user);
- automatic restart/backoff after a node crash;
- live log streaming, tray icon, accessibility review;
- vault lock/unlock UI (deliberately out of scope; keys stay with the node);
- Windows runtime validation of the window, service install, ACLs, reboot
  recovery and ARM64;
- mainnet activation (remains fail-closed).

Technology deviation: the plan below proposed .NET 8 WPF. This slice uses Go
with direct Win32 calls instead. The repository already builds Go for the node,
the security-relevant packages are testable on Linux, and the result
cross-compiles without a Windows toolchain. The trade-off is a smaller widget
set and more manual Win32 code; a WPF rewrite remains an option if the product
requires richer UI.

## 1. What exists today

The Windows package built by `scripts/package-laptop.sh` contains:

| Component | Role | Interface |
|---|---|---|
| `svc-node.exe` | SVC node CLI (init, identity, genesis, start, status, doctor, query, tx, light verify, validator-key) | Command line |
| `svc-wallet.exe` | Wallet create/inspect/sign | Command line |
| `cometbft.exe` | Consensus engine launched by `svc-node start` | Config files + RPC on loopback |
| `svc-validator.exe` | Rust supervisor for a separate validator workflow (install/validate/start/status/logs/stop/backup/doctor) | Command line |
| `scripts/install.ps1`, `uninstall.ps1`, `bootstrap.ps1` | Install, start/stop, status, backup/restore | PowerShell |

Operating facts that matter for a GUI:

- Every normal action requires a terminal: verify the ZIP hash, extract, run
  `install.ps1`, then run `svc-node`/`bootstrap.ps1` commands.
- `bootstrap.ps1 start` launches `svc-node` with `Start-Process -NoNewWindow`
  and writes a PID file. There is no service manager, no restart policy, no
  crash recovery, and no supervision after logoff.
- Status is obtained by parsing `svc-node status` output or CometBFT RPC. There
  is no machine-readable status contract for a UI.
- Logs are plain files (`svc-node.log`). There is no rotation, retention
  policy, or redaction layer.
- Keys live in the node home (`config/node_key.json`,
  `config/priv_validator_key.json`) or in the opt-in encrypted vault. The vault
  is scrypt + AES-256-GCM with a passphrase supplied through an environment
  variable (`SVC_VALIDATOR_KEY_PASSPHRASE`), which is unsuitable for a desktop
  app.
- There is no code signing, no installer (ZIP + PowerShell only), no update
  mechanism, and no auto-start consent flow.
- Mainnet is fail-closed: `config/mainnet.toml` defaults to
  `allow_mainnet = false` and `mainnet_acknowledged = false`, and startup also
  requires `SVC_MAINNET_ACK=I_ACKNOWLEDGE_MAINNET_RISK`. Any GUI must preserve
  this and must not be able to flip it.

## 2. Gap to the product requirement

| Requirement | Current state | Needed |
|---|---|---|
| Install without PowerShell | ZIP + `install.ps1` | Signed MSI/MSIX with a wizard |
| Start/stop without CLI | `bootstrap.ps1 start/stop` | Windows Service + UI controls |
| Sync/connectivity/validator status | `status` text/RPC | Stable status contract + live dashboard |
| Logs and diagnostics | Log files, `doctor` | In-app log viewer, redacted export |
| Safe key custody | CLI + passphrase env var | Secure passphrase entry, no key exposure over IPC |
| Updates | None | Signed update manifest, verify, staged install, rollback |
| Auto-start with consent | None | Explicit opt-in, recorded consent, default off |
| CLI for developers | Present | Keep unchanged as the automation path |

## 3. Proposed architecture

```
┌──────────────────────────────┐        named pipe (ACL-restricted)
│ SvcValidator.App (WPF/.NET 8)│◄──────────────────────────────┐
│  dashboard, logs, dialogs    │                               │
└──────────────────────────────┘                               │
                                                               │
┌──────────────────────────────────────────────────────────────┴──┐
│ SvcValidator.Service (Windows Service, low-privilege account)   │
│  - process supervisor for svc-node.exe / cometbft.exe           │
│  - status collector (RPC + files + health probes)               │
│  - log tailer and redactor                                      │
│  - diagnostics runner (doctor/validate/light verify)            │
│  - key vault operations (passphrase never leaves the process)   │
│  - updater (verify signature, stage, swap, rollback)            │
└─────────────────────────────────────────────────────────────────┘
        │ starts/supervises                    │ reads/writes
        ▼                                      ▼
  svc-node.exe + cometbft.exe          %ProgramData%\SVC\...
```

Design rules:

1. **The service owns privileged state.** The UI never reads key files, never
   runs `svc-node` directly, and never gets a passphrase back. It sends
   commands and receives redacted status.
2. **IPC is a local named pipe**, not TCP. The pipe ACL grants the service
   account full control, `Administrators` full control, and the interactive
   user read/write only for non-privileged requests. Privileged operations
   (key generation, service start/stop, updates) require elevation and a
   separate elevated pipe instance.
3. **Status contract is versioned JSON** with a schema (`status/v1`). Fields:
   service state, node process state, chain/network ID, height, catching-up,
   peer count, latest block time, validator address, signing state, vault
   state, disk usage, last error. The GUI never parses CLI text.
4. **CLI stays the source of truth for automation.** The service and the CLI
   share `SvcValidator.Core` (or call the same binaries with the same flags).
   Every GUI action maps to an existing CLI operation.
5. **Mainnet fail-closed is enforced in the service, not the UI.** The service
   refuses mainnet unless the existing config flags and
   `SVC_MAINNET_ACK` are present, and the GUI only renders the blocked state.
   The GUI cannot write `allow_mainnet`/`mainnet_acknowledged`.
6. **No key material crosses the IPC boundary.** The service opens the vault,
   signs, and returns only public data. Key generation shows a recovery
   phrase/keystore path exactly once, in a secure dialog, and never logs it.

### Technology choice

| Option | Pros | Cons | Recommendation |
|---|---|---|---|
| .NET 8 WPF + Windows Service (`Microsoft.Extensions.Hosting.WindowsServices`) | Native Windows, mature service/IPC APIs, single self-contained publish, easy MSI | Windows-only UI code | **Primary** |
| WinUI 3 | Modern look, Fluent | Packaging/versioning friction, heavier | Alternative for P2 |
| Tauri v2 (Rust UI shell) | Reuses Rust skills, small binaries | WebView2 dependency, less native service integration | Not preferred |
| Local web UI + tray | Fastest to build | Browser trust boundary, harder ACL story | Reject for key operations |

## 4. Sequenced plan

### Phase 0 — Contracts and safety rails (3-5 days)

- Define `status/v1` JSON schema and a compatibility policy.
- Add `svc-node status --json` fields needed by the UI (if missing): peer
  count, catching-up, latest block time, validator address, signing state.
- Add a redaction layer for logs (keys, passphrases, seeds).
- Decide service account model (`NT SERVICE\SvcValidator` virtual account,
  not LocalSystem) and the ACL matrix for `%ProgramData%\SVC`.
- Threat-model the IPC boundary; document elevation rules.
- Exit: schema + ACL matrix + threat model reviewed; no UI code yet.

### Phase 1 — Windows service and supervisor (5-8 days)

- New `SvcValidator.Service` project hosting:
  - process supervisor with restart/backoff and crash-loop protection;
  - status collector;
  - log tailer/rotation;
  - named-pipe server with ACLs and request authorization;
  - SCM integration (start/stop/pause, startup type Manual by default).
- Reuse the existing Rust supervisor logic where practical; otherwise port the
  start/stop/status/doctor calls to the shared core.
- Tests: unit tests for the state machine, IPC ACL tests, integration test on a
  Windows runner that starts a local devnet node and asserts status transitions.
- Exit: service starts/stops a local node, survives a node crash, and exposes
  `status/v1` over the pipe; CLI still works unchanged.

### Phase 2 — Installer and first-run experience (5-7 days)

- WiX v4 MSI (or MSIX if App Installer requirements are acceptable):
  - per-machine install to `%ProgramFiles%\SVC\Validator`;
  - data root `%ProgramData%\SVC` with ACLs;
  - service registration (Manual start);
  - Start Menu shortcut and uninstall entry;
  - signature verification of bundled binaries at install time;
  - no keys and no network parameters in the installer.
- First-run wizard: choose testnet/devnet profile, data directory, whether to
  start the service now, and whether to enable auto-start (explicit consent,
  default off). Show mainnet as unavailable.
- Uninstall: stop service, keep data by default, offer removal of data and
  keys with a typed confirmation.
- Tests: install/uninstall/upgrade in a disposable Windows VM; ACL verification;
  no orphaned service; no key material in `%TEMP%`.
- Exit: a non-technical user can install and start a local testnet node without
  opening a terminal.

### Phase 3 — Dashboard UI MVP (8-12 days)

- Tray icon + main window with:
  - service state and start/stop buttons (elevation prompt only when needed);
  - sync status: height, catching-up, peers, latest block age, validator
    signing state;
  - connectivity: RPC reachable, peer count, last error;
  - logs: live tail, filter, copy, open log folder;
  - diagnostics: run `doctor`/`validate`, show pass/fail with plain-language
    fixes and a "copy report" button;
  - key status: vault present/locked/unlocked, validator address, never the
    private key; unlock/lock via secure passphrase dialog;
  - mainnet panel: "unavailable — requires official parameters and approval".
- Accessibility: keyboard navigation, screen-reader labels, high contrast,
  no color-only status.
- Tests: UI automation on a Windows runner; screenshots in evidence; manual
  usability pass with a non-technical tester.
- Exit: the five normal tasks (install, start, watch sync, read logs, run
  diagnostics) are possible without PowerShell.

### Phase 4 — Updates and auto-start (5-8 days)

- Update manifest signed with an offline key; the app verifies signature and
  the MSI Authenticode signature before staging.
- Staged update with user consent, service stop/start, and automatic rollback
  on failed health check.
- Auto-start consent: checkbox in first-run and settings, stored with a
  timestamp and the consent text version; default off; one-click disable.
- Tests: tampered manifest rejected; wrong signature rejected; rollback on
  failed start; consent persists and is auditable.
- Exit: an update can be applied and rolled back without data loss; auto-start
  is impossible without recorded consent.

### Phase 5 — Hardening and release (5-10 days)

- Code signing (EV or OV certificate), reproducible build, signed SBOM.
- Security review of IPC, ACLs, updater and key handling; independent test.
- Windows 10 22H2 and Windows 11 validation; ARM64 explicitly rejected.
- Documentation, screenshots, and an operator runbook.
- Exit: signed installer, signed update manifest, security review closed,
  evidence committed under `docs/evidence/`.

Estimated total: 31-50 engineering days plus security review and signing
logistics.

## 5. Proposed repository layout

```
windows/
  SvcValidator.Core/        # shared status contract, config, redaction
  SvcValidator.Service/     # Windows Service + named-pipe server
  SvcValidator.App/         # WPF UI
  SvcValidator.Tests/       # unit + integration
  installer/                # WiX v4 project
  updater/                  # manifest schema + verifier
```

Keep the existing `src/` Rust supervisor and `node/` Go CLIs untouched. The
service may invoke them; it must not fork their behaviour.

## 6. Security requirements (non-negotiable)

- Service runs as a dedicated virtual service account, not LocalSystem and not
  the interactive user.
- Key files: service account read/write, Administrators read, no other access.
  The UI process cannot open them.
- Passphrases: entered with a secure control, held only in service memory,
  never written to disk, logs, crash dumps, or the IPC channel. Consider
  DPAPI-protected storage only for the vault key, never for the raw key.
- IPC: named pipe with an explicit DACL; reject remote connections; validate
  message size and schema; no shell interpolation.
- Updates: signature verification before execution; no silent updates; no
  downgrade without consent.
- Mainnet: the service enforces the existing fail-closed checks; the GUI cannot
  enable mainnet, write the config flags, or set the acknowledgement variable.
- Telemetry: none by default; any future telemetry requires explicit consent
  and a documented data list.
- The installer must never bundle keys, genesis, chain IDs, seeds, or
  passphrases.

## 7. Blockers

| Blocker | Impact |
|---|---|
| No Windows GUI toolchain or Windows runner in the current environment | Cannot build or test WPF/MSIX/WiX here; a GUI cannot be claimed |
| No Authenticode code-signing certificate | Unsigned installers trigger SmartScreen and cannot be trusted for updates |
| No disposable Windows 10/11 test VM in this environment | Installer, service, ACL and upgrade tests cannot run |
| Product decisions open | MSI vs MSIX, tray-only vs full window, supported Windows versions, consent wording |
| Independent security review not scheduled | IPC/key/updater design should not ship unreviewed |
| Update hosting and signing-key custody undecided | Phase 4 cannot complete |
| Mainnet remains fail-closed and unauthorized | The GUI must ship in a testnet/devnet-only state |

## 8. What this change implements, and what it does not

This change implements the Phase 0 contracts and a Phase 1/3 vertical slice in
`windows/`. It does not implement the signed installer, code signing, updater,
tray, live log streaming, vault UI, automatic crash restart or Windows runtime
validation. The service and GUI cross-compile for Windows and their
platform-independent logic is tested on Linux; the Windows-only named-pipe test
is compiled on Linux and configured to run in the Windows CI job, with results
pending. No Windows window, service install, ACL, reboot or ARM64 run is
claimed.

The service stops a supervised devnet child on normal shutdown. A hard service
crash can still leave a node process behind; a Job Object with kill-on-close is
follow-up work, along with restart/backoff.

The remaining blockers are unchanged: a Windows runner/VM for runtime and
installer tests, an Authenticode certificate, and an independent security
review. Mainnet remains fail-closed. Phase 2 (installer), the remaining parts of
Phase 3 (tray, accessibility, live logs) and Phase 4 (updates and a
GUI-initiated elevation flow for auto-start) are still required before a
non-technical user can install and operate SVC without an administrator or a
terminal.

Auto-start application is implemented as an administrator command,
`svc-validator-service.exe --enable-autostart`. It loads the dashboard's
versioned consent record and refuses unless the record is current, enabled and
unrevoked. `--disable-autostart` always works. The GUI still does not elevate;
an administrator must run the command after the user grants consent.

The dashboard also does not initialize a node. It truthfully reports an
uninitialized data folder and refuses to start. A first-run initialization
wizard or installer step is still required; it must not be replaced by the
dashboard generating keys or genesis.
