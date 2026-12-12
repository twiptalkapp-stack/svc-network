#Requires -RunAsAdministrator
[CmdletBinding()]
param(
    [string]$SourceDir = (Join-Path $PSScriptRoot "..\dist"),
    [string]$InstallDir = (Join-Path $env:ProgramFiles "SVC\Validator"),
    [string]$BinDir = "",
    [string]$DevnetHome = "",
    [int]$DevnetRPCPort = 27657,
    [int]$DevnetP2PPort = 27656,
    [int]$DevnetABCIPort = 27658,
    [switch]$DisableDevnetProvision,
    [switch]$StartService
)

$ErrorActionPreference = "Stop"

$serviceExe = Join-Path $SourceDir "svc-validator-service.exe"
$guiExe = Join-Path $SourceDir "svc-validator-gui.exe"
if (-not (Test-Path $serviceExe) -or -not (Test-Path $guiExe)) {
    throw "Build first: .\scripts\build.ps1 (expected $serviceExe and $guiExe)"
}

if (-not $BinDir) {
    $candidate = Join-Path $env:ProgramFiles "SVC\svc-validator\bin"
    if (Test-Path (Join-Path $candidate "svc-node.exe")) { $BinDir = $candidate }
}

if ($DevnetHome) {
    $nodesRoot = [System.IO.Path]::GetFullPath((Join-Path $env:ProgramData "SVC\Validator\nodes"))
    $DevnetHome = [System.IO.Path]::GetFullPath($DevnetHome)
    $prefix = $nodesRoot.TrimEnd('\') + '\'
    if (-not $DevnetHome.StartsWith($prefix, [System.StringComparison]::OrdinalIgnoreCase)) {
        throw "DevnetHome must stay inside $nodesRoot (got $DevnetHome)"
    }
}
foreach ($port in @($DevnetRPCPort, $DevnetP2PPort, $DevnetABCIPort)) {
    if ($port -lt 1 -or $port -gt 65535) { throw "Devnet ports must be between 1 and 65535" }
}
if (($DevnetRPCPort -eq $DevnetP2PPort) -or ($DevnetRPCPort -eq $DevnetABCIPort) -or ($DevnetP2PPort -eq $DevnetABCIPort)) {
    throw "Devnet ports must be distinct"
}

New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
Copy-Item $serviceExe, $guiExe -Destination $InstallDir -Force
if ($BinDir) {
    foreach ($name in @("svc-node.exe", "svc-validator.exe", "cometbft.exe")) {
        $src = Join-Path $BinDir $name
        if (Test-Path $src) { Copy-Item $src -Destination $InstallDir -Force }
    }
} else {
    Write-Host "No -BinDir supplied and no existing package found. The dashboard will report the node binary as missing until an administrator copies svc-node.exe (and svc-validator.exe for testnet) into $InstallDir."
}

$installedService = Join-Path $InstallDir "svc-validator-service.exe"
$installArgs = @("--install")
if ($DisableDevnetProvision) { $installArgs += "--disable-devnet-provision" }
if ($DevnetHome) { $installArgs += @("--devnet-home", $DevnetHome) }
$installArgs += @(
    "--devnet-rpc-port", "$DevnetRPCPort",
    "--devnet-p2p-port", "$DevnetP2PPort",
    "--devnet-abci-port", "$DevnetABCIPort"
)
& $installedService @installArgs
if ($LASTEXITCODE -ne 0) { throw "Service installation failed" }

# The service SID is derived from the service name. Grant it read/execute on
# the install directory; Users only get read/execute so the GUI can start.
$sidLine = (& $installedService --print-paths | Where-Object { $_ -like 'service_account_sid=*' } | Select-Object -First 1)
if (-not $sidLine) { throw "Could not determine the service account SID" }
$sid = $sidLine.Split('=')[1]

$aclArgs = @(
    $InstallDir, "/inheritance:r", "/grant:r",
    "*S-1-5-18:(OI)(CI)F",
    "*S-1-5-32-544:(OI)(CI)F",
    "*S-1-5-32-545:(OI)(CI)RX",
    "*${sid}:(OI)(CI)RX"
)
& icacls @aclArgs | Out-Null
if ($LASTEXITCODE -ne 0) { throw "Could not set install-directory ACL" }

$startMenu = Join-Path $env:ProgramData "Microsoft\Windows\Start Menu\Programs"
$shortcutPath = Join-Path $startMenu "SVC Validator.lnk"
$shell = New-Object -ComObject WScript.Shell
$shortcut = $shell.CreateShortcut($shortcutPath)
$shortcut.TargetPath = Join-Path $InstallDir "svc-validator-gui.exe"
$shortcut.WorkingDirectory = $InstallDir
$shortcut.Description = "SVC Validator dashboard"
$shortcut.Save()

if ($StartService) {
    Start-Service SvcValidator
    Write-Host "Service started."
}

Write-Host "Installed to $InstallDir"
Write-Host "Open 'SVC Validator' from the Start Menu. The service start type is Manual; auto-start requires explicit consent in the dashboard and administrator action."
