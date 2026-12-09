# Remove SVC laptop validator binaries. Node data and keys are preserved by
# default; -Purge renames the data directory to a timestamped backup.
param(
    [string]$Prefix = "$env:LOCALAPPDATA\SVC",
    [switch]$Purge
)
$ErrorActionPreference = "Stop"
$Bin = Join-Path $Prefix "bin"
$Share = Join-Path $Prefix "share\svc"
foreach ($name in @("svc-node.exe", "svc-wallet.exe", "cometbft.exe")) {
    Remove-Item -Force -ErrorAction SilentlyContinue (Join-Path $Bin $name)
}
Remove-Item -Recurse -Force -ErrorAction SilentlyContinue $Share

$Data = Join-Path $env:USERPROFILE ".svc"
if ($Purge -and (Test-Path $Data)) {
    $Backup = "$Data.removed.$(Get-Date -UFormat %s)"
    Move-Item $Data $Backup
    Write-Host "node data and keys moved to $Backup (not deleted)"
} else {
    Write-Host "node data and keys left in $Data"
}
