# Validation report - Windows validator build

Date: 2026-12-09
Status: **PARTIAL** - implementation complete and verified locally; native
Windows binary and GitHub Actions run **not produced** because the Twiptalk
GitHub App installation does not include `svc-network` (write/Actions blocked).

## 1. Deliverable summary

A native Windows x64 validator supervisor (`svc-validator`) implemented as a
dependency-free Rust program, with tests, PowerShell build/install/verify
scripts, a `windows-latest` CI workflow, config templates, checksum packaging
and documentation.

Scope note: the SVC repository contains no consensus node implementation and no
network parameters (verified: only `README.md` and `.gitignore` on `main`). A
consensus validator binary therefore cannot be built without inventing chain
identity, which is prohibited. This package is the genuine Windows validator
control plane that supervises the official node executable; it ships no network
parameters and enforces strict testnet/mainnet separation.

## 2. Account, repository and commits

| Item | Value |
|---|---|
| GitHub account (token identity) | `twiptalkapp-stack` (user id 286968855) |
| GitHub App | `openhands-ai`, client id `Iv23lizrrwLGm04hszl7` |
| App installation on account | id `188504654` |
| Repository | `twiptalkapp-stack/svc-network` (public) |
| Default branch | `main` |
| Base commit | `e606cb8a9dde8bf26056f977a78ac10c81d1a9f8` |
| Work branch | `build/windows-validator` |
| Implementation commit | `39296a1b61d6613d2c55d4f79abd6815028d3458` |
| Actions run URL | none (workflow could not be pushed) |

All work was performed with the Twiptalk connection only. The primary account
was not used.

## 3. GitHub Actions / permissions diagnosis

The token is a GitHub App user-to-server token. The app installation on
`twiptalkapp-stack` grants `contents:write`, `actions:write`,
`workflows:write`, `pull_requests:write`, but with
`repository_selection: selected`. The selected repositories are:

```
twiptalkapp-stack/Siviio-Android-Build
twiptalkapp-stack/bingwa-agent
twiptalkapp-stack/AgentFlow-Private
```

`svc-network` is **not** in that list. Evidence:

```text
# 1. Write probe on an installed repo succeeds at the permission layer
POST /repos/twiptalkapp-stack/bingwa-agent/git/refs (deliberately invalid sha)
-> HTTP 422 "Reference update failed"          (permission OK, bad input)

# 2. Same probe on svc-network is denied
POST /repos/twiptalkapp-stack/svc-network/git/refs
-> HTTP 403 "Resource not accessible by integration"

# 3. git push is denied
git push origin build/windows-validator
-> remote: Permission to twiptalkapp-stack/svc-network.git denied to twiptalkapp-stack.
-> fatal: ... The requested URL returned error: 403

# 4. Actions admin endpoints are denied for svc-network
GET /repos/twiptalkapp-stack/svc-network/actions/permissions -> 403
GET /repos/twiptalkapp-stack/svc-network/actions/runners     -> 403

# 5. No workflows exist in the repository
GET /repos/twiptalkapp-stack/svc-network/actions/workflows -> total_count: 0
```

Conclusion: the blocker is repository selection on the app installation, not
GitHub Actions availability. Until `svc-network` is added, no workflow file can
be committed and no Windows runner can be allocated for this repository.

## 4. Local verification evidence

Toolchain used for verification (Linux host, functional testing only):

```
rustc 1.100.1 (20ddd0171 2026-11-25)
cargo 1.100.1 (3acc79c0c 2026-11-06)
```

### 4.1 Tests

```
cargo test --locked --all-targets
  16 unit tests        ... ok
  12 integration tests ... ok
  total 28 passed, 0 failed
```

Coverage includes: SHA-256 known vectors and multi-block hashing; PE x64
parsing; config parsing and rejection of duplicates/garbage; placeholder
rejection; network mismatch rejection; cross-network chain-id rejection; port
range isolation; data-directory escape rejection; unknown command placeholder
rejection; mainnet fail-closed; CLI version/help/install/validate/status/backup/
doctor flows; backup secret exclusion.

### 4.2 Windows-target compile check

```
rustup target add x86_64-pc-windows-msvc
cargo check --target x86_64-pc-windows-msvc --all-targets
  Finished `dev` profile ... (no warnings, no errors)
```

This proves the code type-checks for the MSVC target. It is not a substitute
for a native link and is not shipped as a binary.

### 4.3 End-to-end CLI run (synthetic fixture, not network parameters)

A synthetic fixture (dummy genesis, fake PE header, clearly non-official IDs)
was used only to exercise the workflow:

```text
$ svc-validator validate --profile testnet --root <tmp>
OK: testnet profile configuration is valid.

$ svc-validator start --profile testnet --root <tmp> --dry-run
dry-run: would launch testnet profile
  executable : <tmp>/node.exe
  argv       : ["<tmp>/node.exe", "start", "--home", "<tmp>/testnet/data", "--chain-id", "fixture-chain-not-official"]
  genesis    : 1d960f18...d7c55f
  env        : SVC_NETWORK=testnet SVC_CHAIN_ID=fixture-chain-not-official ...

$ svc-validator status --profile testnet --root <tmp>
state    : stopped

$ svc-validator backup --profile testnet --root <tmp> --out <tmp>/bk
Backup created: <tmp>/bk
  secrets  : excluded

$ svc-validator validate --profile mainnet --root <tmp>
  [ERROR] mainnet.fail_closed ...
  [ERROR] mainnet.ack ...
exit=3
```

### 4.4 PowerShell scripts

All three scripts parse cleanly with the PowerShell 7.7.1 parser:

```
OK   build-windows.ps1
OK   install-windows.ps1
OK   verify-artifact.ps1
```

The MSVC guard was executed on this Linux host and failed closed as intended:

```
BUILD FAILED: host triple is 'x86_64-unknown-linux-gnu';
a real x86_64-pc-windows-msvc toolchain is required (no GNU cross-builds)
```

The artifact verifier was tested against a package containing the Linux test
binary renamed to `.exe`. It rejected it and exited 1:

```
PASS  package contains bin/svc-validator.exe
FAIL  binary is PE x86-64 : not PE x86-64
PASS  SHA-256 manifest matches every file
PASS  binary reports version
PASS  binary prints help
PASS  unfilled testnet template is rejected (fail-closed)
VERIFICATION FAILED (1 check(s))
```

This demonstrates that a non-Windows binary cannot pass artifact verification.
The scripts were not executed on a real Windows host (none available here).

## 5. Artifact status

| Item | Status |
|---|---|
| Native Windows x64 `svc-validator.exe` | **Not produced** |
| Downloadable zip | **Not produced** |
| SHA-256 of binary/zip | **Not applicable** |
| GitHub Actions run URL | **None** |
| Test results | 28/28 passing (Linux host) |
| Windows-target compile check | Passing |

No native downloadable binary has been produced. No Linux or GNU binary is
offered as a substitute.

## 6. How to produce the artifact (reproducible)

### 6.1 On GitHub (preferred), after access is granted

```bash
# Founder adds twiptalkapp-stack/svc-network to the app installation, then:
git push origin build/windows-validator
# Workflow: .github/workflows/build-windows.yml runs on windows-latest:
#   cargo test --locked --all-targets
#   ./scripts/build-windows.ps1 -OutDir dist
#   actions/upload-artifact -> svc-validator-windows-x64
#   verify job re-downloads and verifies checksum + PE arch + CLI
```

The artifact will be at the run's Artifacts section, with `SHA256SUMS.txt`
listing the exe and zip hashes.

### 6.2 On a Windows 10/11 laptop

```powershell
winget install --id Microsoft.VisualStudio.2022.BuildTools -e `
  --override "--quiet --add Microsoft.VisualStudio.Workload.VCTools --includeRecommended"
winget install --id Rustlang.Rustup -e
rustup default stable-x86_64-pc-windows-msvc
git clone https://github.com/twiptalkapp-stack/svc-network.git
cd svc-network
git checkout build/windows-validator
pwsh .\scripts\build-windows.ps1 -OutDir dist
```

## 7. Limitations

1. No native Windows binary was produced: the app installation excludes
   `svc-network`, so the workflow could not be committed or run.
2. The repository has no consensus node implementation; this package is the
   validator control plane, not the chain node.
3. No official testnet or mainnet parameters exist in the repository, so both
   templates require operator-supplied verified values. Mainnet is fail-closed.
4. PowerShell scripts were parsed and their guards exercised on Linux, but not
   run end-to-end on Windows (no Windows host in this sandbox).
5. No GitHub Release was created and no release asset published (not authorized).

## 8. Remaining founder action

Add the repository to the OpenHands GitHub App installation:

1. GitHub -> Settings -> Applications -> OpenHands AI -> Configure.
2. Under Repository access, add `twiptalkapp-stack/svc-network`.
3. Re-run the push and the `build-windows-validator` workflow.

After that, the same commit will produce a native Windows x64 artifact with a
published SHA-256, and the run URL and runner OS can be recorded here.

## 9. Security and authorization compliance

- No secrets, private keys, wallet files or credentials are committed or
  packaged. `.gitignore` excludes key material; backups exclude keys by default.
- No generated private key is packaged.
- No mainnet activation, no production deployment, no tokenomics change.
- No GitHub Release published.
- Mainnet requires verified official parameters, two config flags and an
  explicit environment acknowledgement.
