<#
.SYNOPSIS
  Verify a built SVC validator package: SHA-256 manifest, PE x64 architecture,
  and basic CLI behaviour (version/help).

.EXAMPLE
  pwsh ./scripts/verify-artifact.ps1 -Path dist/svc-validator-0.1.0-windows-x64.zip
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)]
    [string]$Path
)

$ErrorActionPreference = 'Stop'
$failures = New-Object System.Collections.Generic.List[string]

function Check([string]$name, [scriptblock]$body) {
    try {
        & $body
        Write-Host "PASS  $name"
    } catch {
        $failures.Add("$name : $($_.Exception.Message)")
        Write-Host "FAIL  $name : $($_.Exception.Message)"
    }
}

function Test-PeX64([string]$File) {
    $fs = [IO.File]::OpenRead($File)
    try {
        $br = New-Object IO.BinaryReader($fs)
        if ($br.ReadUInt16() -ne 0x5A4D) { return $false }
        $fs.Position = 0x3C
        $e = $br.ReadUInt32()
        $fs.Position = $e
        $sig = $br.ReadBytes(4)
        if ([Text.Encoding]::ASCII.GetString($sig) -ne "PE`0`0") { return $false }
        return ($br.ReadUInt16() -eq 0x8664)
    } finally { $fs.Dispose() }
}

$temp = $null
try {
    $resolved = (Resolve-Path $Path).Path
    if ($resolved.ToLower().EndsWith('.zip')) {
        $temp = Join-Path ([IO.Path]::GetTempPath()) ("svc-verify-" + [Guid]::NewGuid().ToString('N'))
        New-Item -ItemType Directory -Force -Path $temp | Out-Null
        Expand-Archive -Path $resolved -DestinationPath $temp -Force
        $packageDir = (Get-ChildItem $temp -Directory | Select-Object -First 1).FullName
        Write-Host "Zip SHA-256: $((Get-FileHash -Algorithm SHA256 $resolved).Hash.ToLower())"
    } else {
        $packageDir = $resolved
    }

    if ($resolved.ToLower().EndsWith('.zip')) {
        $sumsFile = Join-Path (Split-Path -Parent $resolved) 'SHA256SUMS.txt'
        Check 'SHA256SUMS.txt matches the package zip' {
            if (-not (Test-Path $sumsFile)) { throw 'missing SHA256SUMS.txt next to zip' }
            $leaf = Split-Path -Leaf $resolved
            $line = Get-Content $sumsFile | Where-Object { $_ -match ("{0}$" -f [regex]::Escape($leaf)) } | Select-Object -First 1
            if (-not $line) { throw "no checksum entry for $leaf" }
            $expected = ($line.Trim() -split '\s+', 2)[0].ToLower()
            $actual = (Get-FileHash -Algorithm SHA256 -LiteralPath $resolved).Hash.ToLower()
            if ($expected -ne $actual) { throw 'zip hash mismatch' }
        }
    }

    $exe = Join-Path $packageDir 'bin/svc-validator.exe'
    $manifest = Join-Path $packageDir 'MANIFEST.sha256'

    Check 'package contains bin/svc-validator.exe' {
        if (-not (Test-Path $exe)) { throw 'missing bin/svc-validator.exe' }
    }

    Check 'binary is PE x86-64' {
        if (-not (Test-PeX64 $exe)) { throw 'not PE x86-64' }
    }

    Check 'SHA-256 manifest matches every file' {
        if (-not (Test-Path $manifest)) { throw 'missing MANIFEST.sha256' }
        $lines = Get-Content $manifest
        if ($lines.Count -lt 1) { throw 'empty manifest' }
        foreach ($line in $lines) {
            if ([string]::IsNullOrWhiteSpace($line)) { continue }
            $parts = $line.Trim() -split '\s+', 2
            $expected = $parts[0]
            $rel = $parts[1]
            $full = Join-Path $packageDir $rel
            if (-not (Test-Path $full)) { throw "manifest references missing file $rel" }
            $actual = (Get-FileHash -Algorithm SHA256 $full).Hash.ToLower()
            if ($actual -ne $expected.ToLower()) { throw "hash mismatch for $rel" }
        }
    }

    Check 'bundle describes itself consistently' {
        # The manifest above is written by the same script that writes the zip,
        # so on its own it only proves the archive agrees with itself. The
        # shared checker compares the SBOM, BUILD-INFO.txt, the manifest and the
        # bytes, and refuses a member the manifest does not list.
        $py = Get-Command python -ErrorAction SilentlyContinue
        if (-not $py) { $py = Get-Command python3 -ErrorAction SilentlyContinue }
        if (-not $py) { throw 'python is required to check the bundle' }
        $checker = Join-Path $PSScriptRoot 'check_bundle.py'
        if (-not (Test-Path -LiteralPath $checker)) { throw "missing $checker" }
        $leaf = Split-Path -Leaf $packageDir
        $out = & $py.Source $checker $packageDir $leaf 2>&1
        if ($LASTEXITCODE -ne 0) { throw ($out -join "`n") }
        Write-Host ($out -join "`n")
    }

    Check 'binary reports version' {
        $v = (& $exe version) -join "`n"
        if ($v -notmatch 'svc-validator\s+[0-9]+\.[0-9]+\.[0-9]+') { throw "unexpected version output: $v" }
        Write-Host $v
    }

    Check 'binary prints help' {
        $h = (& $exe help) -join "`n"
        if ($h -notmatch 'Usage:') { throw 'help output missing Usage' }
    }

    Check 'unfilled testnet template is rejected (fail-closed)' {
        $root = Join-Path ([IO.Path]::GetTempPath()) ("svc-verify-root-" + [Guid]::NewGuid().ToString('N'))
        try {
            & $exe install --profile testnet --root $root | Out-Null
            & $exe validate --profile testnet --root $root | Out-Null
            if ($LASTEXITCODE -eq 0) { throw 'unfilled template unexpectedly validated' }
        } finally {
            if (Test-Path $root) { Remove-Item -Recurse -Force $root }
        }
    }
}
finally {
    if ($temp -and (Test-Path $temp)) { Remove-Item -Recurse -Force $temp }
}

if ($failures.Count -gt 0) {
    Write-Host ''
    Write-Host "VERIFICATION FAILED ($($failures.Count) check(s))"
    exit 1
}
Write-Host ''
Write-Host 'VERIFICATION PASSED'
exit 0
