# Tests for scripts/laptop/install.ps1. Builds throwaway packages and installs
# them into a temporary prefix. Run on Windows: pwsh ./scripts/laptop/test-install.ps1
$ErrorActionPreference = "Stop"

$Root = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
$Install = Join-Path $Root "scripts\laptop\install.ps1"
$Work = Join-Path ([IO.Path]::GetTempPath()) ("svc-install-" + [guid]::NewGuid().ToString("N"))
$Pwsh = (Get-Process -Id $PID).Path
New-Item -ItemType Directory -Path $Work | Out-Null

# A real PE that runs on this host; the installer executes each binary.
$FakeExe = Join-Path $env:SystemRoot "System32\where.exe"
if (-not (Test-Path $FakeExe)) { throw "test fixture missing: $FakeExe" }

function Update-Manifest([string]$Pkg) {
    $root = (Resolve-Path -LiteralPath $Pkg).Path.TrimEnd('\', '/')
    $lines = Get-ChildItem -LiteralPath $root -Recurse -File |
        Where-Object { $_.Name -ne "MANIFEST.sha256" } |
        Sort-Object FullName |
        ForEach-Object {
            $rel = $_.FullName.Substring($root.Length).TrimStart('\', '/') -replace '\\', '/'
            $hash = (Get-FileHash -Algorithm SHA256 -LiteralPath $_.FullName).Hash.ToLower()
            "$hash  $rel"
        }
    Set-Content -Path (Join-Path $Pkg "MANIFEST.sha256") -Value $lines
}

function New-Package([string]$Dir) {
    $pkg = Join-Path $Dir "pkg"
    foreach ($sub in @("bin", "docs", "config", "scripts")) {
        New-Item -ItemType Directory -Force -Path (Join-Path $pkg $sub) | Out-Null
    }
    foreach ($name in @("svc-node.exe", "svc-wallet.exe", "svc-launcher.exe", "cometbft.exe")) {
        Copy-Item -Force $FakeExe (Join-Path $pkg "bin\$name")
    }
    Copy-Item -Force $Install (Join-Path $pkg "scripts\install.ps1")
    Set-Content -Path (Join-Path $pkg "docs\README.md") -Value "usage"
    Set-Content -Path (Join-Path $pkg "config\mainnet.toml") -Value "allow_mainnet = false"
    Set-Content -Path (Join-Path $pkg "SECURITY.md") -Value "security"
    Set-Content -Path (Join-Path $pkg "BUILD-INFO.txt") -Value "package: svc-laptop"
    Set-Content -Path (Join-Path $pkg "VERSION") -Value "0.1.0"
    Update-Manifest $pkg
    return $pkg
}

# Run the installer as a child process so its exit code is unambiguous.
function Invoke-Install([string]$Pkg, [string]$Prefix, [switch]$Force) {
    $installArgs = @("-NoProfile", "-File", (Join-Path $Pkg "scripts\install.ps1"), "-Prefix", $Prefix)
    if ($Force) { $installArgs += "-Force" }
    $output = & $Pwsh @installArgs 2>&1 | Out-String
    return [pscustomobject]@{ Code = $LASTEXITCODE; Output = $output }
}

function Assert-Ok([string]$Label, $Result) {
    if ($Result.Code -ne 0) {
        throw "FAIL: $Label exited $($Result.Code)`n$($Result.Output)"
    }
}

function Assert-Refused([string]$Label, $Result) {
    if ($Result.Code -eq 0) {
        throw "FAIL: $Label was accepted`n$($Result.Output)"
    }
}

$good = New-Package (Join-Path $Work "good")
$prefixGood = Join-Path $Work "prefix-good"
Assert-Ok "good package" (Invoke-Install $good $prefixGood)
foreach ($name in @("svc-node.exe", "svc-wallet.exe", "svc-launcher.exe", "cometbft.exe")) {
    if (-not (Test-Path (Join-Path $prefixGood "bin\$name"))) {
        throw "FAIL: $name not installed"
    }
}
if (-not (Test-Path (Join-Path $prefixGood "share\svc\MANIFEST.sha256"))) {
    throw "FAIL: manifest not copied"
}

$unlisted = New-Package (Join-Path $Work "unlisted")
Set-Content -Path (Join-Path $unlisted "bin\svc-node.bat") -Value "@echo hijacked"
$prefixUnlisted = Join-Path $Work "prefix-unlisted"
$result = Invoke-Install $unlisted $prefixUnlisted
Assert-Refused "package with an unlisted file" $result
if ($result.Output -notmatch "not listed in MANIFEST.sha256") {
    throw "FAIL: unlisted package failed without the expected message`n$($result.Output)"
}
if (Test-Path $prefixUnlisted) {
    throw "FAIL: unlisted package created the prefix"
}

$tampered = New-Package (Join-Path $Work "tampered")
Copy-Item -Force (Join-Path $env:SystemRoot "System32\whoami.exe") (Join-Path $tampered "bin\svc-node.exe")
Assert-Refused "package with a tampered binary" (Invoke-Install $tampered (Join-Path $Work "prefix-tampered"))

$missing = New-Package (Join-Path $Work "missing")
Remove-Item -Force (Join-Path $missing "bin\svc-launcher.exe")
Assert-Refused "package missing a manifest entry" (Invoke-Install $missing (Join-Path $Work "prefix-missing"))

Assert-Refused "existing binary without -Force" (Invoke-Install $good $prefixGood)
Assert-Ok "-Force upgrade" (Invoke-Install $good $prefixGood -Force)
if (-not (Test-Path (Join-Path $prefixGood "bin\svc-node.exe"))) {
    throw "FAIL: -Force upgrade failed"
}

$Uninstall = Join-Path $Root "scripts\laptop\uninstall.ps1"
$uninstallArgs = @("-NoProfile", "-File", $Uninstall, "-Prefix", $prefixGood)
$uninstall = & $Pwsh @uninstallArgs 2>&1 | Out-String
if ($LASTEXITCODE -ne 0) {
    throw "FAIL: uninstall exited $LASTEXITCODE`n$uninstall"
}
foreach ($name in @("svc-node.exe", "svc-wallet.exe", "cometbft.exe")) {
    if (Test-Path (Join-Path $prefixGood "bin\$name")) {
        throw "FAIL: $name still present after uninstall"
    }
}
if (Test-Path (Join-Path $prefixGood "share\svc")) {
    throw "FAIL: share directory still present after uninstall"
}
$uninstallAgain = & $Pwsh @uninstallArgs 2>&1 | Out-String
if ($LASTEXITCODE -ne 0) {
    throw "FAIL: uninstall is not idempotent, exit $LASTEXITCODE`n$uninstallAgain"
}

Remove-Item -Recurse -Force $Work
Write-Host "ok: Windows installer verifies manifest coverage, checksums and overwrite rules; uninstall removes binaries and is idempotent"
