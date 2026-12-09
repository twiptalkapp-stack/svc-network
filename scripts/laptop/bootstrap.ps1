# Multi-laptop SVC private-testnet bootstrap helper for Windows.
# Private keys never leave their laptop. Only public identity JSON, one genesis
# file and peer addresses are exchanged. Windows support is cross-compiled and
# statically checked only; it is not validated on a real Windows laptop.
param(
    [Parameter(Mandatory=$true)][string]$Command,
    [string]$Home,
    [string]$PublicHost,
    [string]$ChainId,
    [string]$NetworkId,
    [string]$Out,
    [string]$Identities,
    [string]$TreasuryAddress,
    [string]$FounderAddress,
    [string]$FoundersAddress,
    [string]$ParticipationAddress,
    [int]$ValidatorPower = 10,
    [string]$GenesisFile,
    [string]$Peers,
    [string]$Rpc,
    [string]$Archive,
    [switch]$IncludeSecrets,
    [switch]$Yes
)
$ErrorActionPreference = "Stop"
$SvcNode = if ($env:SVC_NODE) { $env:SVC_NODE } else { "svc-node.exe" }

function Invoke-SvcNode([string[]]$Args) {
    & $SvcNode @Args
    if ($LASTEXITCODE -ne 0) { throw "svc-node failed with exit code $LASTEXITCODE" }
}

switch ($Command.ToLower()) {
    "identity" {
        if (-not $Home) { throw "-Home is required" }
        $a = @("identity", "--home", $Home)
        if ($PublicHost) { $a += @("--public-host", $PublicHost) }
        Invoke-SvcNode $a
    }
    "genesis" {
        foreach ($v in @($ChainId,$NetworkId,$Out,$Identities,$TreasuryAddress,$FounderAddress,$FoundersAddress,$ParticipationAddress)) {
            if (-not $v) { throw "chain/network/out/identities and all four allocation addresses are required" }
        }
        $a = @("genesis","build","--chain-id",$ChainId,"--network-id",$NetworkId,"--out",$Out,
               "--treasury-address",$TreasuryAddress,"--founder-address",$FounderAddress,
               "--founders-address",$FoundersAddress,"--participation-address",$ParticipationAddress)
        $count = 0
        Get-ChildItem -Path $Identities -Filter *.json | Sort-Object Name | ForEach-Object {
            $j = Get-Content -Raw $_.FullName | ConvertFrom-Json
            if ($j.chain_id -ne $ChainId) { throw "$($_.Name): chain_id mismatch" }
            if ($j.network_id -ne $NetworkId) { throw "$($_.Name): network_id mismatch" }
            $a += @("--validator", "$($j.moniker):$($j.validator_pubkey):$ValidatorPower")
            $count++
        }
        if ($count -eq 0) { throw "no identity JSON files found" }
        Write-Host "assembling genesis from $count public identities"
        Invoke-SvcNode $a
    }
    "join" {
        if (-not $Home -or -not $GenesisFile) { throw "-Home and -GenesisFile are required" }
        Invoke-SvcNode @("genesis","verify","--file",$GenesisFile)
        Copy-Item -Force $GenesisFile (Join-Path $Home "config\genesis.json")
        if ($Peers) { Invoke-SvcNode @("config","peers","--home",$Home,"--persistent-peers",$Peers) }
        & $SvcNode doctor --home $Home
    }
    "start" {
        if (-not $Home) { throw "-Home is required" }
        $pidFile = Join-Path $Home "svc-node.pid"
        if (Test-Path $pidFile) {
            $old = Get-Content $pidFile
            if (Get-Process -Id $old -ErrorAction SilentlyContinue) { throw "already running (pid $old)" }
        }
        $log = Join-Path $Home "svc-node.log"
        $p = Start-Process -FilePath $SvcNode -ArgumentList @("start","--home",$Home) `
            -RedirectStandardOutput $log -RedirectStandardError $log -PassThru -NoNewWindow
        $p.Id | Set-Content $pidFile
        Write-Host "started pid $($p.Id); log: $log"
    }
    "stop" {
        if (-not $Home) { throw "-Home is required" }
        $pidFile = Join-Path $Home "svc-node.pid"
        if (-not (Test-Path $pidFile)) { Write-Host "no pid file"; break }
        $pidValue = Get-Content $pidFile
        Stop-Process -Id $pidValue -ErrorAction SilentlyContinue
        Remove-Item -Force $pidFile
        Write-Host "stopped"
    }
    "status" {
        if (-not $Home) { throw "-Home is required" }
        $meta = Get-Content -Raw (Join-Path $Home "config\svc-node.json") | ConvertFrom-Json
        Invoke-SvcNode @("status","--rpc","tcp://127.0.0.1:$($meta.rpc_port)")
    }
    "doctor" {
        if (-not $Home) { throw "-Home is required" }
        $a = @("doctor","--home",$Home)
        if ($Rpc) { $a += @("--rpc",$Rpc) }
        & $SvcNode @a
    }
    "backup" {
        if (-not $Home -or -not $Out) { throw "-Home and -Out are required" }
        $exclude = @()
        if (-not $IncludeSecrets) {
            $exclude = @("config\node_key.json","config\priv_validator_key.json","data\priv_validator_state.json")
        }
        $items = Get-ChildItem -Force $Home | Where-Object { $exclude -notcontains $_.Name }
        Compress-Archive -Path $items.FullName -DestinationPath $Out -Force
        Write-Host "backup written: $Out (secrets included: $($IncludeSecrets.IsPresent))"
    }
    "restore" {
        if (-not $Home -or -not $Archive) { throw "-Home and -Archive are required" }
        if (Test-Path $Home) { throw "$Home already exists; restore into a new path" }
        Expand-Archive -Path $Archive -DestinationPath $Home
        & $SvcNode doctor --home $Home
    }
    "reset" {
        if (-not $Home -or -not $Yes) { throw "-Home and -Yes are required" }
        $backup = "$Home.reset.$(Get-Date -UFormat %s)"
        Move-Item $Home $backup
        Write-Host "moved $Home to $backup"
    }
    default {
        Write-Host "usage: bootstrap.ps1 -Command identity|genesis|join|start|stop|status|doctor|backup|restore|reset ..."
        exit 2
    }
}
