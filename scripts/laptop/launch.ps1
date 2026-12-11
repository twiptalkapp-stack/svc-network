# SVC local-first launch helper for Windows 10/11 x64.
#
# This wrapper only invokes local package binaries. It does not contact
# OpenHands, OpenAI, Siviio or any hosted control plane. The launcher refuses
# mainnet preparation until a founder-authorized, signed mainnet bundle exists.
param(
    [Parameter(Mandatory = $true)]
    [ValidateSet("verify", "prepare", "start", "stop", "status", "handoff", "backup", "verify-package")]
    [string]$Command,
    [string]$Bundle = "",
    [string]$Home = "",
    [ValidateSet("bootstrap", "join")]
    [string]$Role = "join",
    [string]$Moniker = "svc-validator",
    [string]$AdvertiseHost = "127.0.0.1",
    [int]$RpcPort = 0,
    [int]$P2pPort = 0,
    [int]$AbciPort = 0,
    [switch]$ReuseHome,
    [switch]$AckStartWithoutQuorum,
    [string[]]$Seed = @(),
    [string]$HandoffOut = "",
    [string]$Out = "",
    [switch]$IncludeSecrets,
    [switch]$VerifySignature,
    [switch]$Background
)

$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
$Launcher = Join-Path $Root "bin\svc-launcher.exe"
$Node = Join-Path $Root "bin\svc-node.exe"
$Comet = Join-Path $Root "bin\cometbft.exe"

function Assert-File([string]$Path) {
    if (-not (Test-Path -LiteralPath $Path -PathType Leaf)) {
        throw "missing file: $Path"
    }
}

function Verify-Package {
    $manifest = Join-Path $Root "MANIFEST.sha256"
    Assert-File $manifest
    foreach ($line in Get-Content -LiteralPath $manifest) {
        if ($line.Trim() -eq "") { continue }
        $parts = $line -split "  ", 2
        if ($parts.Count -ne 2) { throw "bad MANIFEST.sha256 line: $line" }
        $expected = $parts[0].ToLowerInvariant()
        $path = Join-Path $Root $parts[1]
        Assert-File $path
        $actual = (Get-FileHash -LiteralPath $path -Algorithm SHA256).Hash.ToLowerInvariant()
        if ($actual -ne $expected) { throw "sha256 mismatch: $($parts[1])" }
    }
    if ($VerifySignature) {
        $sig = Get-AuthenticodeSignature -LiteralPath $Launcher
        if ($sig.Status -ne "Valid") { throw "svc-launcher Authenticode status is $($sig.Status)" }
    }
    Write-Output "package verified: $Root"
}

Assert-File $Launcher
switch ($Command) {
    "verify-package" { Verify-Package }
    "verify" {
        if ($Bundle -eq "") { throw "-Bundle is required" }
        & $Launcher verify --bundle $Bundle
    }
    "prepare" {
        if ($Bundle -eq "" -or $Home -eq "") { throw "-Bundle and -Home are required" }
        $a = @("prepare", "--bundle", $Bundle, "--home", $Home, "--role", $Role,
               "--moniker", $Moniker, "--advertise-host", $AdvertiseHost,
               "--rpc-port", $RpcPort, "--p2p-port", $P2pPort, "--abci-port", $AbciPort)
        if ($ReuseHome) { $a += "--reuse-home" }
        if ($AckStartWithoutQuorum) { $a += "--ack-start-without-quorum" }
        if ($HandoffOut -ne "") { $a += @("--handoff-out", $HandoffOut) }
        foreach ($s in $Seed) { $a += @("--seed", $s) }
        & $Launcher @a
    }
    "handoff" {
        if ($Home -eq "" -or $Out -eq "") { throw "-Home and -Out are required" }
        & $Launcher handoff --home $Home --out $Out
    }
    "status" {
        if ($Home -eq "") { throw "-Home is required" }
        & $Launcher status --home $Home
    }
    "backup" {
        if ($Home -eq "" -or $Out -eq "") { throw "-Home and -Out are required" }
        $a = @("backup", "--home", $Home, "--out", $Out)
        if ($IncludeSecrets) { $a += "--include-secrets" }
        & $Launcher @a
    }
    "start" {
        if ($Home -eq "") { throw "-Home is required" }
        if ($Background) {
            $p = Start-Process -FilePath $Node -ArgumentList @("start", "--home", $Home, "--cometbft", $Comet) -PassThru -WindowStyle Hidden
            Set-Content -LiteralPath (Join-Path $Home "svc-node.pid") -Value $p.Id
            Write-Output "started pid $($p.Id); use 'launch.ps1 stop -Home $Home'"
        } else {
            & $Node start --home $Home --cometbft $Comet
        }
    }
    "stop" {
        if ($Home -eq "") { throw "-Home is required" }
        $pidFile = Join-Path $Home "svc-node.pid"
        Assert-File $pidFile
        $processId = [int](Get-Content -LiteralPath $pidFile)
        & taskkill /PID $processId /T /F
        Remove-Item -LiteralPath $pidFile -Force
    }
}
