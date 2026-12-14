# Build a reproducible Windows x64 SVC local devnet operator package.
#
# The package contains the SVC node, the pinned CometBFT consensus engine, the
# local-only devnet profile template, the operator runbook and, optionally, the
# Windows validator supervisor. It contains no keys, no genesis file and no
# public network parameters.
[CmdletBinding()]
param(
    [string]$OutDir = "dist",
    [string]$Version = "0.1.0",
    [string]$CometBftVersion = "v0.38.27",
    [string]$SupervisorExe = "",
    [long]$SourceDateEpoch = 1700000000
)

$ErrorActionPreference = "Stop"
$Repo = Split-Path -Parent $PSScriptRoot
$Name = "svc-devnet-$Version-windows-x64"
$Stage = Join-Path $OutDir $Name

if (Test-Path $Stage) { Remove-Item -Recurse -Force $Stage }
New-Item -ItemType Directory -Force -Path (Join-Path $Stage "bin"), `
    (Join-Path $Stage "config"), (Join-Path $Stage "scripts\devnet"), `
    (Join-Path $Stage "docs"), (Join-Path $OutDir "tools") | Out-Null
$Stage = (Resolve-Path $Stage).Path

$env:CGO_ENABLED = "0"
$env:GOOS = "windows"
$env:GOARCH = "amd64"

Write-Host "== build svc-node.exe =="
Push-Location (Join-Path $Repo "node")
try {
    go build -trimpath -buildvcs=false -o (Join-Path $Stage "bin\svc-node.exe") ./cmd/svc-node
    if ($LASTEXITCODE -ne 0) { throw "svc-node build failed" }
} finally { Pop-Location }

Write-Host "== build cometbft.exe $CometBftVersion =="
$env:GOBIN = (Resolve-Path (Join-Path $OutDir "tools")).Path
go install "github.com/cometbft/cometbft/cmd/cometbft@$CometBftVersion"
if ($LASTEXITCODE -ne 0) { throw "cometbft build failed" }
Copy-Item (Join-Path $env:GOBIN "cometbft.exe") (Join-Path $Stage "bin\cometbft.exe")

if ($SupervisorExe -ne "") {
    if (-not (Test-Path $SupervisorExe)) { throw "supervisor exe not found: $SupervisorExe" }
    Copy-Item $SupervisorExe (Join-Path $Stage "bin\svc-validator.exe")
}

Copy-Item (Join-Path $Repo "config\devnet.toml") (Join-Path $Stage "config\devnet.toml")
Copy-Item (Join-Path $Repo "scripts\devnet\run_devnet.py") (Join-Path $Stage "scripts\devnet\run_devnet.py")
Copy-Item (Join-Path $Repo "docs\DEVNET.md") (Join-Path $Stage "docs\DEVNET.md")
foreach ($doc in @("READINESS-AUDIT.md", "DECISION-REGISTER.md", "SECURITY-REVIEW.md", "TESTNET-EXERCISE.md")) {
    $src = Join-Path $Repo "docs\$doc"
    if (Test-Path $src) { Copy-Item $src (Join-Path $Stage "docs\$doc") }
}

$gitSha = "unknown"
try { $gitSha = (git -C $Repo rev-parse HEAD).Trim() } catch { }

$svcHash = (Get-FileHash (Join-Path $Stage "bin\svc-node.exe") -Algorithm SHA256).Hash.ToLower()
$cometHash = (Get-FileHash (Join-Path $Stage "bin\cometbft.exe") -Algorithm SHA256).Hash.ToLower()
$supervisorHash = ""
if ($SupervisorExe -ne "") {
    $supervisorHash = (Get-FileHash (Join-Path $Stage "bin\svc-validator.exe") -Algorithm SHA256).Hash.ToLower()
}
$goVersion = (go version)
$cometBinary = (& (Join-Path $Stage "bin\cometbft.exe") version | Out-String).Trim()
$buildEpoch = [DateTimeOffset]::FromUnixTimeSeconds($SourceDateEpoch).UtcDateTime.ToString("yyyy-MM-ddTHH:mm:ssZ")

$buildInfo = @(
    "product=svc-devnet",
    "version=$Version",
    "git_sha=$gitSha",
    "go_version=$goVersion",
    "cometbft_module=$CometBftVersion",
    "cometbft_binary_version=$cometBinary",
    "svc_node_sha256=$svcHash",
    "cometbft_sha256=$cometHash",
    "svc_validator_sha256=$supervisorHash",
    "platform=windows-x64",
    "build_epoch_utc=$buildEpoch",
    "source_date_epoch=$SourceDateEpoch",
    "reproducible=true",
    "scope=local-devnet-only",
    "tokens_have_value=false"
)
$buildInfo | Set-Content -Encoding ascii (Join-Path $Stage "BUILD-INFO.txt")

$readme = @"
# SVC local devnet package (Windows x64)

This package runs a private, loopback-only SVC development network. Devnet
tokens have no value. It is not a public testnet and must never be used for
mainnet.

Quick start (PowerShell):

    .\bin\svc-node.exe keys generate --out .\keys\treasury.json
    .\bin\svc-node.exe keys generate --out .\keys\founder.json
    .\bin\svc-node.exe keys generate --out .\keys\founders.json
    .\bin\svc-node.exe keys generate --out .\keys\participation.json
    .\bin\svc-node.exe init --home .\nodes\v0 --moniker v0 ``
      --chain-id svc-local-devnet-1 --network-id svc-local-devnet-1 ``
      --rpc-port 27657 --p2p-port 27656 --abci-port 27658
    .\bin\svc-node.exe genesis build --chain-id svc-local-devnet-1 ``
      --network-id svc-local-devnet-1 --genesis-time (Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ") ``
      --validator-home .\nodes\v0 --treasury-key .\keys\treasury.json ``
      --founder-key .\keys\founder.json --founders-key .\keys\founders.json ``
      --participation-key .\keys\participation.json --out .\genesis.json
    Copy-Item .\genesis.json .\nodes\v0\config\genesis.json
    .\bin\svc-node.exe start --home .\nodes\v0

Full instructions: docs\DEVNET.md. The multi-node harness is in
scripts\devnet\run_devnet.py.
"@
$readme | Set-Content -Encoding ascii (Join-Path $Stage "README-DEVNET.md")

Write-Host "== manifest =="
$files = Get-ChildItem -Recurse -File $Stage | Where-Object { $_.Name -ne "MANIFEST.sha256" } |
    Sort-Object { $_.FullName }
$lines = foreach ($f in $files) {
    $rel = $f.FullName.Substring($Stage.Length + 1) -replace '\\', '/'
    $h = (Get-FileHash $f.FullName -Algorithm SHA256).Hash.ToLower()
    "$h  $rel"
}
$lines | Set-Content -Encoding ascii (Join-Path $Stage "MANIFEST.sha256")

Write-Host "== archive =="
# Compress-Archive stores each file's real mtime and the build time in the zip
# metadata, so two builds of the same tree produced different archives. Stamp
# every entry with the fixed epoch and write the archive by hand instead.
$epoch = [DateTimeOffset]::FromUnixTimeSeconds($SourceDateEpoch).UtcDateTime
Get-ChildItem -Recurse -File $Stage | ForEach-Object { $_.LastWriteTimeUtc = $epoch }
Add-Type -AssemblyName System.IO.Compression | Out-Null
Add-Type -AssemblyName System.IO.Compression.FileSystem | Out-Null
$zip = Join-Path $OutDir "$Name.zip"
if (Test-Path $zip) { Remove-Item -Force $zip }
$zipStream = [System.IO.File]::Open($zip, [System.IO.FileMode]::CreateNew)
try {
    $archive = [System.IO.Compression.ZipArchive]::new(
        $zipStream, [System.IO.Compression.ZipArchiveMode]::Create, $true)
    try {
        $entries = Get-ChildItem -Recurse -File $Stage | Sort-Object { $_.FullName }
        foreach ($f in $entries) {
            $rel = $f.FullName.Substring($Stage.Length + 1) -replace '\\', '/'
            $entry = $archive.CreateEntry("$Name/$rel", [System.IO.Compression.CompressionLevel]::Optimal)
            $entry.LastWriteTime = $epoch
            $entryStream = $entry.Open()
            try {
                $bytes = [System.IO.File]::ReadAllBytes($f.FullName)
                $entryStream.Write($bytes, 0, $bytes.Length)
            } finally { $entryStream.Dispose() }
        }
    } finally { $archive.Dispose() }
} finally { $zipStream.Dispose() }
$zipHash = (Get-FileHash $zip -Algorithm SHA256).Hash.ToLower()
"$zipHash  $Name.zip" | Set-Content -Encoding ascii (Join-Path $OutDir "SHA256SUMS.txt")

Write-Host "== verify =="
$tmp = Join-Path ([System.IO.Path]::GetTempPath()) ("svc-devnet-verify-" + [guid]::NewGuid())
New-Item -ItemType Directory -Force -Path $tmp | Out-Null
try {
    Expand-Archive -Path $zip -DestinationPath $tmp
    $root = Join-Path $tmp $Name
    foreach ($line in Get-Content (Join-Path $root "MANIFEST.sha256")) {
        $parts = $line -split '  ', 2
        $actual = (Get-FileHash (Join-Path $root $parts[1]) -Algorithm SHA256).Hash.ToLower()
        if ($actual -ne $parts[0]) { throw "manifest mismatch: $($parts[1])" }
    }
    & (Join-Path $root "bin\svc-node.exe") version
    & (Join-Path $root "bin\cometbft.exe") version
} finally {
    Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
}

Write-Host "package: $zip"
Get-Content (Join-Path $OutDir "SHA256SUMS.txt")
