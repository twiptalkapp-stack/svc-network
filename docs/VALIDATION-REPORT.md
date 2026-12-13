# Validation report - Windows validator build

Date: 2026-12-09
Status: **BUILD AND VERIFICATION COMPLETE**. A native Windows 10/11 x64
`svc-validator.exe` was built on a real `windows-latest` runner and verified.
Mainnet remains fail-closed and is not activated.

## 1. Deliverable summary

`svc-validator` is a dependency-free Rust validator supervisor for Windows
10/11 x64. It provides `install -> validate -> start -> status/logs -> stop ->
backup`, with strict testnet/mainnet separation.

Scope note: the SVC repository contains no consensus node implementation and no
network parameters. A consensus validator binary cannot be built without
inventing chain identity, which is prohibited. This package is the genuine
Windows validator control plane that supervises the official node executable.
It ships no network parameters, genesis, seeds or keys.

## 2. Account, repository and commits

| Item | Value |
|---|---|
| GitHub account | `twiptalkapp-stack` |
| App installation | `openhands-ai`, id `188504654` |
| Repository | `twiptalkapp-stack/svc-network` (public) |
| Default branch | `main` (unchanged) |
| Base commit | `e606cb8a9dde8bf26056f977a78ac10c81d1a9f8` |
| Work branch | `build/windows-validator` |
| Implementation commit | `39296a1b61d6613d2c55d4f79abd6815028d3458` |
| Verified CI commit | `9bdc8a4af915d0bc601d62f1100762bae4b2b7fd` |

All work used the Twiptalk connection only. `main` was not modified.

## 3. Permissions history (resolved)

The app installation initially excluded `svc-network`, so writes returned 403
and Actions could not be created. After the founder added the repository to the
installation:

```text
GET /user/installations/188504654/repositories
  -> includes twiptalkapp-stack/svc-network
POST /repos/.../svc-network/git/refs (invalid sha)
  -> HTTP 422 (authorized; bad input)
git push origin build/windows-validator
  -> success
```

`build-windows-validator` is now an active workflow in the repository.

## 4. CI run evidence

- Run: https://github.com/twiptalkapp-stack/svc-network/actions/runs/48223549020
- Commit: `9bdc8a4af915d0bc601d62f1100762bae4b2b7fd`
- Runner: `windows-latest` (`Microsoft Windows Server 2025`, NT 10.0.26100.0,
  `AMD64`), runner group `GitHub Actions`.
- Toolchain: `rustc 1.100.1`, `cargo 1.100.1`, target `x86_64-pc-windows-msvc`.

| Job | Runner | Result |
|---|---|---|
| Secret and safety scan | ubuntu-latest | success |
| Build native Windows x64 package | windows-latest | success |
| Verify downloaded artifact | windows-latest | success |

Tests on the Windows runner:

```text
test result: ok. 17 passed; 0 failed   (unit)
test result: ok. 12 passed; 0 failed   (integration)
```

Artifact verification in CI:

```text
Zip SHA-256: 771e7f555f857055507786310502600b0bc6198cb6d8ff53712235a59945f671
PASS  SHA256SUMS.txt matches the package zip
PASS  package contains bin/svc-validator.exe
PASS  binary is PE x86-64
PASS  SHA-256 manifest matches every file
PASS  binary reports version
PASS  binary prints help
PASS  unfilled testnet template is rejected (fail-closed)
VERIFICATION PASSED
```

## 5. Artifact

Artifact name: `svc-validator-windows-x64` (retained 30 days).

| Item | Value |
|---|---|
| Package zip | `svc-validator-0.1.0-windows-x64.zip` (195,551 bytes) |
| Package zip SHA-256 | `771e7f555f857055507786310502600b0bc6198cb6d8ff53712235a59945f671` |
| `bin/svc-validator.exe` | 346,112 bytes |
| exe SHA-256 | `a72c01a7b53384742f473b16a21a87e6b2b0fb58cd6c40efb8798c81c488c45b` |
| PE machine | `0x8664` (x86-64) |
| PE optional header | `0x20b` (PE32+) |
| Subsystem | 3 (console) |
| Outer artifact container SHA-256 | `b5781f2810af5c1c8bd3290e0e67108fa6f619c98d98f95ab9d8146446c7fdb4` |

Package contents (13 files plus `MANIFEST.sha256`): `bin/svc-validator.exe`,
`VERSION`, `BUILD-INFO.txt`, `README.md`, `config/testnet.toml`,
`config/mainnet.toml`, `scripts/install-windows.ps1`,
`scripts/verify-artifact.ps1`, and five docs.

Download:

- Run artifacts page:
  https://github.com/twiptalkapp-stack/svc-network/actions/runs/48223549020#artifacts
- API artifact id `16246603584`:
  `GET https://api.github.com/repos/twiptalkapp-stack/svc-network/actions/artifacts/16246603584/zip`

GitHub requires authentication to download Actions artifacts, even for a public
repository.

## 6. Reproducibility

The workflow `.github/workflows/build-windows.yml` runs on `windows-latest`:
secret scan, `cargo test --locked --all-targets`, `build-windows.ps1`, upload,
then a second job downloads the artifact and runs `verify-artifact.ps1`.

On a Windows 10/11 laptop:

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

`build-windows.ps1` hard-fails unless the host triple is
`x86_64-pc-windows-msvc`, so a GNU cross-build cannot be mislabeled as MSVC.

## 7. Security and repository posture

- Repository visibility: **public**; anonymous `git clone` is possible
  (`info/refs` returns HTTP 200). Visibility was not changed.
- Secret scan: no keys, tokens or credentials found in tracked files. A
  negative test confirmed the gate fails when a token-like string is added.
- CI uses least privilege (`permissions: contents: read`) and pins third-party
  actions to commit SHAs.
- `.gitignore` excludes keys, wallets, `.env` files, build outputs and package
  archives.
- No mainnet activation, production deployment or release publication occurred.
- See `docs/THREAT-READINESS.md` for the pre-launch risk assessment and
  `SECURITY.md` for the disclosure policy.

## 8. Limitations

1. The repository has no consensus node; this is the validator supervisor.
2. No official testnet or mainnet parameters exist in the repository; templates
   keep `REQUIRED_` placeholders.
3. Mainnet is fail-closed: it requires verified parameters, two config flags and
   `SVC_MAINNET_ACK=I_ACKNOWLEDGE_MAINNET_RISK`.
4. Artifacts expire after 30 days; rebuild from the pinned commit if needed.
5. No GitHub Release was published (not authorized).

## 9. Remaining founder actions

1. Supply and verify official testnet/mainnet genesis, network ID and seed
   values. The Mainnet chain ID `svc-mainnet-1` is approved; keep mainnet
   disabled until the remaining values and activation are approved.
2. Complete independent security audits and a multi-validator testnet soak.
3. Enable branch protection and required status checks on `main`.
4. Decide on release signing and publish a release only with explicit approval.

## 10. Compliance

No secrets, private keys, wallet files or credentials were committed or
packaged. Backups exclude key material by default. No mainnet activation,
tokenomics change, production deployment, release publication, visibility
change or history rewrite was performed.
