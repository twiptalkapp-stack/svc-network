# Read-only Windows evidence collector for the SVC physical validation kit.
# It records host, OS, security posture, binary hashes, ACLs, firewall rules,
# node status and the signer watermark. It never reads or copies private key
# content, a keystore password or a seed phrase.

[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)][string]$NodeHome,
    [Parameter(Mandatory = $true)][string]$BinDir,
    [Parameter(Mandatory = $true)][string]$Operator,
    [Parameter(Mandatory = $true)][string]$Role,
    [string]$Rpc = "tcp://127.0.0.1:26657",
    [string]$OutFile = ".\svc-windows-evidence.json"
)

$ErrorActionPreference = "Continue"

function Probe {
    param([scriptblock]$Action)
    try {
        $value = & $Action
        return [ordered]@{ ok = $true; value = $value }
    } catch {
        return [ordered]@{ ok = $false; error = $_.Exception.Message }
    }
}

function CommandProbe {
    param([string]$Exe, [string[]]$ArgList)
    try {
        $output = & $Exe @ArgList 2>&1 | Out-String
        $code = $LASTEXITCODE
        return [ordered]@{ ok = ($code -eq 0); exit_code = $code; output = $output.Trim() }
    } catch {
        return [ordered]@{ ok = $false; error = $_.Exception.Message }
    }
}

function CimValue {
    param([string]$Class, [string]$Property)
    try {
        $item = Get-CimInstance -ClassName $Class -ErrorAction Stop
        return $item.$Property
    } catch {
        return $null
    }
}

$svcNode = Join-Path $BinDir "svc-node.exe"
$svcWallet = Join-Path $BinDir "svc-wallet.exe"
$cometbft = Join-Path $BinDir "cometbft.exe"

$binaries = @()
foreach ($name in @("svc-node.exe", "svc-wallet.exe", "cometbft.exe")) {
    $path = Join-Path $BinDir $name
    if (Test-Path -LiteralPath $path) {
        $hash = (Get-FileHash -LiteralPath $path -Algorithm SHA256).Hash.ToLower()
        $binaries += [ordered]@{ name = $name; path = $path; sha256 = $hash }
    } else {
        $binaries += [ordered]@{ name = $name; path = $path; missing = $true }
    }
}

$keyFiles = @()
Get-ChildItem -LiteralPath $NodeHome -Recurse -File -ErrorAction SilentlyContinue |
    Where-Object { $_.Name -match 'priv_validator_key|node_key|key\.json$' } |
    ForEach-Object {
        $keyFiles += [ordered]@{
            path = $_.FullName
            length = $_.Length
            acl = (CommandProbe "icacls" @($_.FullName)).output
        }
    }

$signerState = Join-Path $NodeHome "signer-state.json"
$signer = if (Test-Path -LiteralPath $signerState) {
    CommandProbe $svcNode @("signer", "status", "--state", $signerState)
} else {
    [ordered]@{ ok = $false; error = "signer-state.json not found under NodeHome" }
}

$listeners = @()
try {
    $listeners = Get-NetTCPConnection -State Listen -ErrorAction Stop |
        Where-Object { $_.LocalPort -in @(26656, 26657, 26658) } |
        Select-Object LocalAddress, LocalPort, OwningProcess
} catch {
    $listeners = @()
}

$evidence = [ordered]@{
    schema = "svc.physical.windows.evidence.v1"
    collected_at_utc = (Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ")
    operator = $Operator
    role = $Role
    host = [ordered]@{
        computer_name = $env:COMPUTERNAME
        manufacturer = CimValue "Win32_ComputerSystem" "Manufacturer"
        model = CimValue "Win32_ComputerSystem" "Model"
        serial = CimValue "Win32_ComputerSystemProduct" "IdentifyingNumber"
        domain = CimValue "Win32_ComputerSystem" "Domain"
    }
    os = [ordered]@{
        caption = CimValue "Win32_OperatingSystem" "Caption"
        version = CimValue "Win32_OperatingSystem" "Version"
        build = CimValue "Win32_OperatingSystem" "BuildNumber"
        architecture = CimValue "Win32_OperatingSystem" "OSArchitecture"
        installed_utc = CimValue "Win32_OperatingSystem" "InstallDate"
    }
    hardware = [ordered]@{
        cpu = CimValue "Win32_Processor" "Name"
        cores = CimValue "Win32_Processor" "NumberOfCores"
        logical_processors = CimValue "Win32_Processor" "NumberOfLogicalProcessors"
        ram_bytes = CimValue "Win32_ComputerSystem" "TotalPhysicalMemory"
    }
    security = [ordered]@{
        secure_boot = Probe { Confirm-SecureBootUEFI }
        tpm = Probe { Get-Tpm | Select-Object TpmPresent, TpmReady, TpmEnabled, TpmActivated, TpmOwned }
        bitlocker = Probe { Get-BitLockerVolume | Select-Object MountPoint, VolumeStatus, ProtectionStatus, EncryptionPercentage }
    }
    time = CommandProbe "w32tm" @("/query", "/status")
    network = Probe { Get-NetIPConfiguration | Select-Object InterfaceAlias, IPv4Address, IPv4DefaultGateway }
    binaries = $binaries
    versions = [ordered]@{
        svc_node = CommandProbe $svcNode @("version")
        cometbft = CommandProbe $cometbft @("version")
    }
    node = [ordered]@{
        home = $NodeHome
        rpc = $Rpc
        status = CommandProbe $svcNode @("status", "--rpc", $Rpc)
        supply = CommandProbe $svcNode @("query", "supply", "--rpc", $Rpc)
        network = CommandProbe $svcNode @("query", "network", "--rpc", $Rpc)
        signer = $signer
        home_acl = CommandProbe "icacls" @($NodeHome)
        key_file_acls = $keyFiles
    }
    firewall = Probe { Get-NetFirewallRule -DisplayName "SVC *" | Select-Object DisplayName, Enabled, Direction, Action, Profile }
    listeners = $listeners
    non_claims = @(
        "This file records one host only.",
        "It does not prove physicality or independent operation.",
        "It does not prove multi-host consensus, HSM custody or mainnet readiness.",
        "It does not contain private key material."
    )
}

$parent = Split-Path -Parent $OutFile
if ($parent -and -not (Test-Path -LiteralPath $parent)) {
    New-Item -ItemType Directory -Force -Path $parent | Out-Null
}
$evidence | ConvertTo-Json -Depth 12 | Set-Content -LiteralPath $OutFile -Encoding UTF8

$fileHash = (Get-FileHash -LiteralPath $OutFile -Algorithm SHA256).Hash.ToLower()
"$fileHash  $(Split-Path -Leaf $OutFile)" | Set-Content -LiteralPath "$OutFile.sha256" -Encoding ASCII

Write-Output "wrote $OutFile"
Write-Output "sha256 $fileHash"
