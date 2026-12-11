[CmdletBinding()]
param(
    [string]$OutDir = "dist",
    [switch]$Race
)

$ErrorActionPreference = "Stop"
Push-Location (Join-Path $PSScriptRoot "..")
try {
    go version
    if ($LASTEXITCODE -ne 0) { throw "Go toolchain not found" }

    go test -count=1 ./...
    if ($LASTEXITCODE -ne 0) { throw "go test failed" }

    if ($Race) {
        go test -race -count=1 ./...
        if ($LASTEXITCODE -ne 0) { throw "go test -race failed" }
    }

    go vet ./...
    if ($LASTEXITCODE -ne 0) { throw "go vet failed" }

    New-Item -ItemType Directory -Force -Path $OutDir | Out-Null
    go build -trimpath -ldflags "-s -w -H windowsgui" -o (Join-Path $OutDir "svc-validator-gui.exe") ./cmd/svc-validator-gui
    if ($LASTEXITCODE -ne 0) { throw "GUI build failed" }
    go build -trimpath -ldflags "-s -w" -o (Join-Path $OutDir "svc-validator-service.exe") ./cmd/svc-validator-service
    if ($LASTEXITCODE -ne 0) { throw "service build failed" }

    Get-ChildItem $OutDir -Filter *.exe | ForEach-Object {
        $hash = (Get-FileHash -Path $_.FullName -Algorithm SHA256).Hash
        "$hash  $($_.Name)"
    } | Set-Content (Join-Path $OutDir "SHA256SUMS.txt")

    Get-Content (Join-Path $OutDir "SHA256SUMS.txt")
} finally {
    Pop-Location
}
