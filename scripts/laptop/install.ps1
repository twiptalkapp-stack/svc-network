# Install the SVC laptop validator package for the current Windows user.
# No administrator rights are required. No keys are created automatically.
param(
    [string]$Prefix = "$env:LOCALAPPDATA\SVC",
    [switch]$Force
)
$ErrorActionPreference = "Stop"
$Src = Split-Path -Parent $PSScriptRoot

# A manifest that names files proves those files are intact. It does not prove
# they are the only files, so a binary the manifest omits is refused here too.
function Verify-Manifest {
    $manifest = Join-Path $Src "MANIFEST.sha256"
    if (-not (Test-Path $manifest)) { return }
    $listed = New-Object System.Collections.Generic.List[string]
    Get-Content $manifest | ForEach-Object {
        if ($_ -match '^([0-9a-fA-F]{64})\s+\*?(.+)$') {
            $expected = $Matches[1].ToLower()
            $rel = ($Matches[2] -replace '^\./', '') -replace '\\', '/'
            $listed.Add($rel)
            $path = Join-Path $Src ($rel -replace '/', [IO.Path]::DirectorySeparatorChar)
            if (-not (Test-Path -LiteralPath $path)) { throw "manifest names a missing file: $rel" }
            $actual = (Get-FileHash -Algorithm SHA256 -LiteralPath $path).Hash.ToLower()
            if ($actual -ne $expected) { throw "checksum mismatch: $rel" }
        }
    }
    $root = (Resolve-Path -LiteralPath $Src).Path.TrimEnd('\', '/')
    $actual = Get-ChildItem -LiteralPath $root -Recurse -File | Where-Object { $_.Name -ne 'MANIFEST.sha256' } |
        ForEach-Object { $_.FullName.Substring($root.Length).TrimStart('\', '/') -replace '\\', '/' }
    $unlisted = @(Compare-Object -ReferenceObject @($listed) -DifferenceObject @($actual) |
        Where-Object { $_.SideIndicator -eq '=>' } | ForEach-Object { $_.InputObject })
    if ($unlisted.Count -gt 0) {
        throw ("package contains files not listed in MANIFEST.sha256: " + ($unlisted -join ", "))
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
