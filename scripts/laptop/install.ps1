# Install the SVC laptop validator package for the current Windows user.
# No administrator rights are required. No keys are created automatically.
param(
    [string]$Prefix = "$env:LOCALAPPDATA\SVC",
    [switch]$Force
)
$ErrorActionPreference = "Stop"
$Src = Split-Path -Parent $PSScriptRoot

function Verify-Manifest {
    $manifest = Join-Path $Src "MANIFEST.sha256"
    if (-not (Test-Path $manifest)) { return }
    Get-Content $manifest | ForEach-Object {
        if ($_ -match '^([0-9a-f]{64})\s+(.+)$') {
            $expected = $Matches[1]
            $rel = $Matches[2]
            $path = Join-Path $Src $rel
            $actual = (Get-FileHash -Algorithm SHA256 -Path $path).Hash.ToLower()
            if ($actual -ne $expected) { throw "checksum mismatch: $rel" }
        }
    }
}

Verify-Manifest
$Bin = Join-Path $Prefix "bin"
$Share = Join-Path $Prefix "share\svc"
New-Item -ItemType Directory -Force -Path $Bin, $Share, (Join-Path $env:USERPROFILE ".svc") | Out-Null

foreach ($name in @("svc-node.exe", "svc-wallet.exe", "svc-launcher.exe", "cometbft.exe")) {
    $dst = Join-Path $Bin $name
    if ((Test-Path $dst) -and -not $Force) {
        throw "$dst already exists; rerun with -Force to upgrade"
    }
    Copy-Item -Force (Join-Path $Src "bin\$name") $dst
}
Copy-Item -Recurse -Force (Join-Path $Src "docs") (Join-Path $Share "docs")
Copy-Item -Recurse -Force (Join-Path $Src "config") (Join-Path $Share "config")
Copy-Item -Force (Join-Path $Src "SECURITY.md") $Share
Copy-Item -Force (Join-Path $Src "BUILD-INFO.txt") $Share
Copy-Item -Force (Join-Path $Src "VERSION") $Share
Copy-Item -Force (Join-Path $Src "MANIFEST.sha256") $Share

& (Join-Path $Bin "svc-node.exe") version
& (Join-Path $Bin "svc-wallet.exe") version
& (Join-Path $Bin "svc-launcher.exe") version
& (Join-Path $Bin "cometbft.exe") version

Write-Host ""
Write-Host "SVC laptop validator installed."
Write-Host "  binaries: $Bin"
Write-Host "  docs:     $Share\docs"
Write-Host "  data:     $env:USERPROFILE\.svc"
Write-Host ""
Write-Host "Add to PATH for this session:"
Write-Host "  `$env:Path = `"$Bin;`$env:Path`""
Write-Host ""
Write-Host "Next: read $Share\docs\LAPTOP-VALIDATOR.md"
Write-Host "This package contains no keys and no official network parameters."
Write-Host "Windows binaries are cross-compiled and statically checked only; they"
Write-Host "are not validated on a real Windows laptop in this build."
