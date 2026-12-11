#Requires -RunAsAdministrator
[CmdletBinding()]
param()

$ErrorActionPreference = "Stop"
$installDir = Join-Path $env:ProgramFiles "SVC\Validator"
$serviceExe = Join-Path $installDir "svc-validator-service.exe"

if (Test-Path $serviceExe) {
    & $serviceExe --uninstall
    if ($LASTEXITCODE -ne 0) { throw "Service removal failed" }
} else {
    Write-Host "Service binary not found at $serviceExe"
}

$shortcutPath = Join-Path $env:ProgramData "Microsoft\Windows\Start Menu\Programs\SVC Validator.lnk"
if (Test-Path $shortcutPath) { Remove-Item $shortcutPath -Force }

if (Test-Path $installDir) {
    Remove-Item $installDir -Recurse -Force
    Write-Host "Removed $installDir"
}

$dataRoot = Join-Path $env:ProgramData "SVC\Validator"
Write-Host "Data was kept at $dataRoot. Remove it manually only after you have backed up or intentionally discarded the validator keys."
