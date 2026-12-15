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

function Write-BuildInfo([string]$Pkg) {
    # A package describes itself: sbom.json names every binary and BUILD-INFO.txt
    # names the SBOM digest plus each binary digest.
    $artifacts = [ordered]@{}
    foreach ($file in (Get-ChildItem -LiteralPath (Join-Path $Pkg "bin") -File | Sort-Object Name)) {
        $artifacts[$file.Name] = (Get-FileHash -Algorithm SHA256 -LiteralPath $file.FullName).Hash.ToLower()
    }
    $doc = [ordered]@{ schema = "svc-sbom-v1"; artifacts = $artifacts }
    $sbomPath = Join-Path $Pkg "sbom.json"
    Set-Content -Path $sbomPath -Value ($doc | ConvertTo-Json -Depth 4)
    $sbomDigest = (Get-FileHash -Algorithm SHA256 -LiteralPath $sbomPath).Hash.ToLower()
    $rows = @("package: svc-laptop", "version: 0.1.0", "sbom_sha256: $sbomDigest")
    foreach ($name in $artifacts.Keys) {
        $stem = ($name -replace '\.exe$', '') -replace '-', '_'
        $rows += "${stem}_sha256: $($artifacts[$name])"
    }
    Set-Content -Path (Join-Path $Pkg "BUILD-INFO.txt") -Value $rows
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
    Set-Content -Path (Join-Path $pkg "VERSION") -Value "0.1.0"
    Write-BuildInfo $pkg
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

# A binary swapped for a different build with a regenerated manifest is caught
# only by the SBOM digest, so the installer must check it.
$swapped = New-Package (Join-Path $Work "swapped")
Copy-Item -Force (Join-Path $env:SystemRoot "System32\whoami.exe") (Join-Path $swapped "bin\svc-wallet.exe")
Update-Manifest $swapped
$result = Invoke-Install $swapped (Join-Path $Work "prefix-swapped")
Assert-Refused "package whose binary disagrees with the SBOM" $result
if ($result.Output -notmatch "artifact digest mismatch: bin/svc-wallet.exe") {
    throw "FAIL: swapped package failed without the expected message`n$($result.Output)"
}

# A laptop package that declares no SBOM is refused rather than trusted.
$nosbom = New-Package (Join-Path $Work "nosbom")
$info = Get-Content -LiteralPath (Join-Path $nosbom "BUILD-INFO.txt") |
    Where-Object { $_ -notmatch '^sbom_sha256:' }
Set-Content -Path (Join-Path $nosbom "BUILD-INFO.txt") -Value $info
Update-Manifest $nosbom
$result = Invoke-Install $nosbom (Join-Path $Work "prefix-nosbom")
Assert-Refused "laptop package with no SBOM" $result
if ($result.Output -notmatch "does not declare sbom_sha256") {
    throw "FAIL: no-SBOM package failed without the expected message`n$($result.Output)"
}

# A repeated key is ambiguous, so the installer must not pick one.
$dupKey = New-Package (Join-Path $Work "dup-key")
Add-Content -Path (Join-Path $dupKey "BUILD-INFO.txt") -Value ("sbom_sha256: " + ("0" * 64))
Update-Manifest $dupKey
$result = Invoke-Install $dupKey (Join-Path $Work "prefix-dup-key")
Assert-Refused "package with a repeated BUILD-INFO key" $result
if ($result.Output -notmatch "repeats the key sbom_sha256") {
    throw "FAIL: repeated key failed without the expected message`n$($result.Output)"
}

# An extra binary that every file agrees on is still refused: the laptop set is
# fixed, so a consistent rewrite cannot smuggle a helper into bin/.
$extra = New-Package (Join-Path $Work "extra-binary")
Copy-Item -Force $FakeExe (Join-Path $extra "bin\svc-helper.exe")
Write-BuildInfo $extra
Update-Manifest $extra
$result = Invoke-Install $extra (Join-Path $Work "prefix-extra")
Assert-Refused "package with an extra binary" $result
if ($result.Output -notmatch "does not ship: svc-helper") {
    throw "FAIL: extra binary failed without the expected message`n$($result.Output)"
}

# A release is identified by one version: VERSION, BUILD-INFO.txt and the
# directory name must agree, and VERSION cannot simply be dropped.
$versionMismatch = New-Package (Join-Path $Work "version-mismatch")
Set-Content -Path (Join-Path $versionMismatch "VERSION") -Value "0.2.0"
Update-Manifest $versionMismatch
$result = Invoke-Install $versionMismatch (Join-Path $Work "prefix-version")
Assert-Refused "VERSION that disagrees with BUILD-INFO" $result
if ($result.Output -notmatch "VERSION says 0.2.0, BUILD-INFO.txt says 0.1.0") {
    throw "FAIL: version mismatch failed without the expected message`n$($result.Output)"
}

$versionAbsent = New-Package (Join-Path $Work "version-absent")
Remove-Item -Force (Join-Path $versionAbsent "VERSION")
Update-Manifest $versionAbsent
$result = Invoke-Install $versionAbsent (Join-Path $Work "prefix-version-absent")
Assert-Refused "laptop package with no VERSION file" $result
if ($result.Output -notmatch "laptop package has no VERSION file") {
    throw "FAIL: missing VERSION failed without the expected message`n$($result.Output)"
}

$versionDir = New-Package (Join-Path $Work "version-dir")
$renamed = Join-Path $Work "svc-laptop-0.9.9-windows-amd64"
Move-Item -Path $versionDir -Destination $renamed
$result = Invoke-Install $renamed (Join-Path $Work "prefix-version-dir")
Assert-Refused "directory named for another version" $result
if ($result.Output -notmatch "directory name says 0.9.9") {
    throw "FAIL: directory version failed without the expected message`n$($result.Output)"
}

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
Write-Host "ok: Windows installer verifies manifest coverage, checksums, SBOM binding, ambiguous keys and overwrite rules; uninstall removes binaries and is idempotent"
