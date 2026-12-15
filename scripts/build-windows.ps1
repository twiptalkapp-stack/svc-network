<#
.SYNOPSIS
  Reproducible native Windows x64 build of the SVC validator supervisor.

.DESCRIPTION
  Must run on a real Windows x64 host with the MSVC toolchain (GitHub
  windows-latest or a laptop with VS Build Tools + Rust). It refuses to run on a
  non-msvc Rust host so a GNU cross-build can never be mislabelled as MSVC.

  The package is byte-reproducible: the supervisor is linked with /Brepro, the
  staged files and every zip entry are stamped with a fixed SOURCE_DATE_EPOCH,
  and BUILD-INFO.txt carries no build clock or host detail. Host and clock
  details live in build-report.txt, which is outside the package.

  -TargetDir selects the cargo target directory. Use a second one to force a
  real relink when checking reproducibility, because cargo otherwise reuses the
  cached binary and the comparison proves nothing.

  Outputs:
    dist/svc-validator-<version>-windows-x64/   staged package
    dist/svc-validator-<version>-windows-x64.zip
    dist/SHA256SUMS.txt
    dist/build-report.txt

.EXAMPLE
  pwsh ./scripts/build-windows.ps1 -OutDir dist
#>
[CmdletBinding()]
param(
    [string]$OutDir = (Join-Path (Split-Path -Parent $PSScriptRoot) 'dist'),
    [switch]$SkipTests,
    [string]$Configuration = 'Release',
    [long]$SourceDateEpoch = 0,
    [string]$TargetDir = 'target'
)

$ErrorActionPreference = 'Stop'
if ($SourceDateEpoch -le 0) {
    $SourceDateEpoch = if ($env:SOURCE_DATE_EPOCH) { [long]$env:SOURCE_DATE_EPOCH } else { 1700000000 }
}
$buildEpoch = [DateTimeOffset]::FromUnixTimeSeconds($SourceDateEpoch).UtcDateTime
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
Push-Location $repo
try {
    function Fail([string]$msg) { throw "BUILD FAILED: $msg" }

    Write-Host '== Toolchain =='
    $rustcInfo = (& rustc -vV) -join "`n"
    Write-Host $rustcInfo
    $hostLine = (& rustc -vV | Select-String '^host:').ToString()
    if (-not $hostLine) { Fail 'cannot determine rustc host triple' }
    $triple = $hostLine.Split(':')[1].Trim()
    if ($triple -ne 'x86_64-pc-windows-msvc') {
        Fail "host triple is '$triple'; a real x86_64-pc-windows-msvc toolchain is required (no GNU cross-builds)"
    }
    if (-not (Get-Command link.exe -ErrorAction SilentlyContinue)) {
        Write-Warning 'link.exe not on PATH; cargo may still locate MSVC via vswhere. Ensure VS Build Tools C++ workload is installed.'
    }
    $cargoVersion = (& cargo --version) -join ' '
    Write-Host $cargoVersion

    Write-Host '== Tests =='
    if (-not $SkipTests) {
        & cargo test --locked --all-targets
        if ($LASTEXITCODE -ne 0) { Fail 'cargo test failed' }
    } else {
        Write-Warning 'tests skipped by request'
    }

    Write-Host '== Build =='
    # /Brepro makes MSVC derive the PE timestamp and the PDB GUID from the
    # content hash instead of the link clock, so two builds of the same tree
    # produce the same executable.
    $env:RUSTFLAGS = (@($env:RUSTFLAGS, '-C link-arg=/Brepro') | Where-Object { $_ }) -join ' '
    & cargo build --release --locked --target-dir $TargetDir --bin svc-validator
    if ($LASTEXITCODE -ne 0) { Fail 'cargo build failed' }

    $exe = Join-Path $repo "$TargetDir\$($Configuration.ToLower())\svc-validator.exe"
    if (-not (Test-Path $exe)) { Fail "expected binary not found: $exe" }

    function Test-PeX64([string]$Path) {
        $fs = [IO.File]::OpenRead($Path)
        try {
            $br = New-Object IO.BinaryReader($fs)
            if ($br.ReadUInt16() -ne 0x5A4D) { return $false }   # MZ
            $fs.Position = 0x3C
            $e = $br.ReadUInt32()
            $fs.Position = $e
            $sig = $br.ReadBytes(4)
            if ([Text.Encoding]::ASCII.GetString($sig) -ne "PE`0`0") { return $false }
            return ($br.ReadUInt16() -eq 0x8664)                 # IMAGE_FILE_MACHINE_AMD64
        } finally { $fs.Dispose() }
    }

    Write-Host '== Verify PE architecture =='
    if (-not (Test-PeX64 $exe)) { Fail "binary is not a PE x86-64 executable: $exe" }
    Write-Host "PE x86-64 OK: $exe"

    $versionText = (& $exe version) -join "`n"
    Write-Host $versionText
    $versionMatch = [regex]::Match($versionText, 'svc-validator\s+([0-9]+\.[0-9]+\.[0-9]+)')
    if (-not $versionMatch.Success) { Fail 'cannot read version from binary' }
    $version = $versionMatch.Groups[1].Value

    Write-Host '== Stage package =='
    $stageName = "svc-validator-$version-windows-x64"
    $stage = Join-Path $OutDir $stageName
    if (Test-Path $stage) { Remove-Item -Recurse -Force $stage }
    New-Item -ItemType Directory -Force -Path (Join-Path $stage 'bin') | Out-Null
    New-Item -ItemType Directory -Force -Path (Join-Path $stage 'config') | Out-Null
    New-Item -ItemType Directory -Force -Path (Join-Path $stage 'scripts') | Out-Null
    New-Item -ItemType Directory -Force -Path (Join-Path $stage 'docs') | Out-Null

    Copy-Item $exe (Join-Path $stage 'bin/svc-validator.exe')
    Copy-Item (Join-Path $repo 'config/testnet.toml') (Join-Path $stage 'config/')
    Copy-Item (Join-Path $repo 'config/mainnet.toml') (Join-Path $stage 'config/')
    Copy-Item (Join-Path $repo 'scripts/install-windows.ps1') (Join-Path $stage 'scripts/')
    Copy-Item (Join-Path $repo 'scripts/verify-artifact.ps1') (Join-Path $stage 'scripts/')
    Copy-Item (Join-Path $repo 'scripts/check_bundle.py') (Join-Path $stage 'scripts/')
    Copy-Item (Join-Path $repo 'README.md') (Join-Path $stage 'README.md')
    if (Test-Path (Join-Path $repo 'docs')) {
        Get-ChildItem (Join-Path $repo 'docs') -Filter *.md | ForEach-Object {
            Copy-Item $_.FullName (Join-Path $stage 'docs/')
        }
    }
    Set-Content -Path (Join-Path $stage 'VERSION') -Value $version -Encoding ascii

    $gitSha = 'unknown'
    if (Get-Command git -ErrorAction SilentlyContinue) {
        $gitSha = ((& git rev-parse --short=12 HEAD) -join '').Trim()
    }
    $rustcVersion = (& rustc --version) -join ' '

    Write-Host '== Write SBOM =='
    # The bundle has to name the binary it ships, and BUILD-INFO.txt has to name
    # the SBOM, or a verifier can only compare the archive with itself: the
    # manifest is written by this script too, so a swapped binary with a fresh
    # manifest would otherwise pass. The bytes are written explicitly rather
    # than through a JSON serialiser so the SBOM is byte-stable between builds.
    $validatorHash = (Get-FileHash -Algorithm SHA256 (Join-Path $stage 'bin/svc-validator.exe')).Hash.ToLower()
    $sbomPath = Join-Path $stage 'sbom.json'
    $sbomText = @"
{
  "artifacts": {
    "svc-validator.exe": "$validatorHash"
  },
  "schema": "svc-sbom-v1"
}
"@
    $sbomText = ($sbomText -replace "`r`n", "`n").TrimEnd("`n") + "`n"
    [IO.File]::WriteAllText($sbomPath, $sbomText, ([Text.UTF8Encoding]::new($false)))
    $sbomHash = (Get-FileHash -Algorithm SHA256 $sbomPath).Hash.ToLower()

    $buildInfo = @(
        "product=svc-validator",
        "version=$version",
        "target=$triple",
        "toolchain=msvc",
        "git_sha=$gitSha",
        "build_epoch_utc=$($buildEpoch.ToString('yyyy-MM-ddTHH:mm:ssZ'))",
        "source_date_epoch=$SourceDateEpoch",
        "reproducible=true",
        "rustc=$rustcVersion",
        "cargo=$cargoVersion",
        "svc_validator_sha256=$validatorHash",
        "sbom_sha256=$sbomHash"
    ) -join "`n"
    Set-Content -Path (Join-Path $stage 'BUILD-INFO.txt') -Value $buildInfo -Encoding utf8

    Get-ChildItem $stage -Recurse -File | ForEach-Object { $_.LastWriteTimeUtc = $buildEpoch }

    Write-Host '== Write SHA-256 manifest =='
    $manifestLines = New-Object System.Collections.Generic.List[string]
    $stageFull = (Resolve-Path -LiteralPath $stage).Path
    Get-ChildItem $stage -Recurse -File | Sort-Object FullName | ForEach-Object {
        $rel = $_.FullName.Substring($stageFull.Length + 1).Replace('\', '/')
        $hash = (Get-FileHash -Algorithm SHA256 $_.FullName).Hash.ToLower()
        $manifestLines.Add("$hash  $rel")
    }
    $manifestPath = Join-Path $stage 'MANIFEST.sha256'
    Set-Content -Path $manifestPath -Value ($manifestLines -join "`n") -Encoding ascii

    Write-Host '== Create zip =='
    # Compress-Archive records each file's real mtime, so the archive changed
    # between builds of the same tree. Write the zip directly with fixed entry
    # timestamps instead.
    Add-Type -AssemblyName System.IO.Compression | Out-Null
    Add-Type -AssemblyName System.IO.Compression.FileSystem | Out-Null
    $zip = Join-Path $OutDir "$stageName.zip"
    if (Test-Path $zip) { Remove-Item -Force $zip }
    $zipStream = [IO.File]::Open($zip, [IO.FileMode]::CreateNew)
    try {
        $archive = [IO.Compression.ZipArchive]::new($zipStream, [IO.Compression.ZipArchiveMode]::Create, $true)
        try {
            $entries = Get-ChildItem $stage -Recurse -File | Sort-Object { $_.FullName }
            foreach ($f in $entries) {
                $rel = $f.FullName.Substring($stageFull.Length + 1).Replace('\', '/')
                $entry = $archive.CreateEntry("$stageName/$rel", [IO.Compression.CompressionLevel]::Optimal)
                $entry.LastWriteTime = $buildEpoch
                $entryStream = $entry.Open()
                try {
                    $bytes = [IO.File]::ReadAllBytes($f.FullName)
                    $entryStream.Write($bytes, 0, $bytes.Length)
                } finally { $entryStream.Dispose() }
            }
        } finally { $archive.Dispose() }
    } finally { $zipStream.Dispose() }
    if (-not (Test-Path $zip)) { Fail 'zip was not created' }

    $exeHash = (Get-FileHash -Algorithm SHA256 $exe).Hash.ToLower()
    $zipHash = (Get-FileHash -Algorithm SHA256 $zip).Hash.ToLower()
    $sums = @(
        "$exeHash  $stageName/bin/svc-validator.exe",
        "$zipHash  $stageName.zip"
    ) -join "`n"
    Set-Content -Path (Join-Path $OutDir 'SHA256SUMS.txt') -Value $sums -Encoding ascii

    $report = @(
        'SVC validator Windows build report',
        "version=$version",
        "target=$triple",
        "exe=$exe",
        "exe_sha256=$exeHash",
        "zip=$zip",
        "zip_sha256=$zipHash",
        "manifest=$manifestPath",
        "source_date_epoch=$SourceDateEpoch",
        "tests=$([bool](-not $SkipTests))",
        "built_utc=$([DateTime]::UtcNow.ToString('yyyy-MM-ddTHH:mm:ssZ'))",
        "runner_os=$($env:RUNNER_OS)",
        "runner_image=$($env:RUNNER_IMAGE_OS)",
        "os_version=$([Environment]::OSVersion.VersionString)",
        "powershell=$($PSVersionTable.PSVersion)",
        "rustc=$rustcVersion",
        "cargo=$cargoVersion",
        "svc_validator_sha256=$validatorHash",
        "sbom_sha256=$sbomHash"
    ) -join "`n"
    Set-Content -Path (Join-Path $OutDir 'build-report.txt') -Value $report -Encoding utf8

    Write-Host ''
    Write-Host '== Build complete =='
    Write-Host "  exe      : $exe"
    Write-Host "  exe SHA  : $exeHash"
    Write-Host "  package  : $zip"
    Write-Host "  zip SHA  : $zipHash"
} finally {
    Pop-Location
}
