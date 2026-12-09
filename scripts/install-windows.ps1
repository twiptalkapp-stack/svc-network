<#
.SYNOPSIS
  Install the SVC validator supervisor on Windows 10/11 x64.

.DESCRIPTION
  Copies the verified binary into an install directory, creates the per-network
  profile tree under a data root, and adds the binary to the machine PATH.

.EXAMPLE
  # From an extracted package, elevated PowerShell:
  pwsh ./scripts/install-windows.ps1 -Profile testnet
#>
[CmdletBinding()]
param(
    [ValidateSet('testnet', 'mainnet')]
    [string]$Profile = 'testnet',
    [string]$PackageDir = (Split-Path -Parent $PSScriptRoot),
    [string]$InstallDir = (Join-Path $env:ProgramFiles 'SVC\svc-validator'),
    [string]$DataRoot = (Join-Path $env:ProgramData 'SVC\svc-validator'),
    [switch]$NoPath
)

$ErrorActionPreference = 'Stop'

$sourceExe = Join-Path $PackageDir 'bin/svc-validator.exe'
if (-not (Test-Path $sourceExe)) {
    throw "package binary not found: $sourceExe. Run install-windows.ps1 from an extracted package directory."
}

$verify = Join-Path $PackageDir 'scripts/verify-artifact.ps1'
if (Test-Path $verify) {
    Write-Host '== Verifying package =='
    & $verify -Path $PackageDir
    if ($LASTEXITCODE -ne 0) { throw 'package verification failed; refusing to install' }
}

$isAdmin = ([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
if (-not $isAdmin) {
    Write-Warning 'Not running elevated. Writing to Program Files may fail; re-run as Administrator.'
}

Write-Host "== Installing binary to $InstallDir =="
New-Item -ItemType Directory -Force -Path (Join-Path $InstallDir 'bin') | Out-Null
Copy-Item $sourceExe (Join-Path $InstallDir 'bin/svc-validator.exe') -Force

Write-Host "== Creating $Profile profile under $DataRoot =="
$targetExe = Join-Path $InstallDir 'bin/svc-validator.exe'
& $targetExe install --profile $Profile --root $DataRoot
if ($LASTEXITCODE -ne 0) { throw "profile install failed with exit code $LASTEXITCODE" }

if (-not $NoPath) {
    $binDir = Join-Path $InstallDir 'bin'
    $machinePath = [Environment]::GetEnvironmentVariable('Path', 'Machine')
    if ($machinePath -notlike "*$binDir*") {
        [Environment]::SetEnvironmentVariable('Path', "$machinePath;$binDir", 'Machine')
        Write-Host "Added $binDir to the machine PATH (open a new shell to use it)."
    }
}

Write-Host ''
Write-Host 'Installed. Next steps:'
Write-Host "  1. Edit $DataRoot\$Profile\config\validator.toml and fill REQUIRED fields."
Write-Host "  2. svc-validator validate --profile $Profile --root `"$DataRoot`""
Write-Host "  3. svc-validator doctor   --profile $Profile --root `"$DataRoot`""
Write-Host "  4. svc-validator start    --profile $Profile --root `"$DataRoot`" --dry-run"
Write-Host "  5. svc-validator start    --profile $Profile --root `"$DataRoot`""
