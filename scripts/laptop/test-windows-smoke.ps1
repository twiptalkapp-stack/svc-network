param(
    [string]$WorkDir = "",
    [string]$BinDir = "",
    [int]$RpcPort = 36657,
    [int]$P2PPort = 36656,
    [int]$AbciPort = 36658
)

$ErrorActionPreference = "Stop"
$Root = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
if (-not $WorkDir) {
    if ($env:RUNNER_TEMP) { $WorkDir = Join-Path $env:RUNNER_TEMP "svc-win-smoke" }
    else { $WorkDir = Join-Path ([System.IO.Path]::GetTempPath()) "svc-win-smoke" }
}
if (Test-Path $WorkDir) { Remove-Item -Recurse -Force $WorkDir }
New-Item -ItemType Directory -Force -Path $WorkDir | Out-Null

if (-not $BinDir) {
    $BinDir = Join-Path $WorkDir "bin"
    New-Item -ItemType Directory -Force -Path $BinDir | Out-Null
    Push-Location (Join-Path $Root "node")
    try {
        go build -trimpath -buildvcs=false -o (Join-Path $BinDir "svc-node.exe") ./cmd/svc-node
        if ($LASTEXITCODE -ne 0) { throw "svc-node.exe build failed" }
        go build -trimpath -buildvcs=false -o (Join-Path $BinDir "svc-wallet.exe") ./cmd/svc-wallet
        if ($LASTEXITCODE -ne 0) { throw "svc-wallet.exe build failed" }
        $env:GOBIN = $BinDir
        go install "github.com/cometbft/cometbft/cmd/cometbft@v0.38.27"
        if ($LASTEXITCODE -ne 0) { throw "cometbft.exe build failed" }
    }
    finally { Pop-Location }
}

$SvcNode = Join-Path $BinDir "svc-node.exe"
$SvcWallet = Join-Path $BinDir "svc-wallet.exe"
$Comet = Join-Path $BinDir "cometbft.exe"
foreach ($b in @($SvcNode, $SvcWallet, $Comet)) {
    if (-not (Test-Path $b)) { throw "missing binary $b" }
}

$Chain = "svc-local-win-smoke-1"
$env:SVC_WALLET_PASSPHRASE = "windows-smoke-passphrase"
$env:SVC_VALIDATOR_KEY_PASSPHRASE = "windows-validator-passphrase"

function Get-Address([string]$Name) {
    $doc = & $SvcWallet inspect --key (Join-Path $WorkDir "$Name.json") | ConvertFrom-Json
    if ($LASTEXITCODE -ne 0) { throw "wallet inspect failed for $Name" }
    return $doc.address
}

foreach ($name in @("treasury", "founder", "founders", "participation")) {
    & $SvcWallet create --out (Join-Path $WorkDir "$name.json") --network testnet --chain-id $Chain | Out-Null
    if ($LASTEXITCODE -ne 0) { throw "wallet create failed for $name" }
}
& $SvcWallet inspect --key (Join-Path $WorkDir "treasury.json") | Out-Null
& $SvcWallet status --key (Join-Path $WorkDir "treasury.json") --network testnet --chain-id $Chain | Out-Null
if ($LASTEXITCODE -ne 0) { throw "wallet status failed" }

$NodeHome = Join-Path $WorkDir "node"
& $SvcNode init --home $NodeHome --moniker win-smoke --chain-id $Chain --network-id $Chain `
    --rpc-host 127.0.0.1 --p2p-host 127.0.0.1 `
    --rpc-port $RpcPort --p2p-port $P2PPort --abci-port $AbciPort | Out-Null
if ($LASTEXITCODE -ne 0) { throw "svc-node init failed" }

$identity = & $SvcNode identity --home $NodeHome | ConvertFrom-Json
if ($LASTEXITCODE -ne 0) { throw "svc-node identity failed" }
$pub = $identity.validator_pubkey
if (-not $pub) { throw "identity did not contain validator_pubkey" }

& $SvcNode genesis build --chain-id $Chain --network-id $Chain `
    --out (Join-Path $WorkDir "genesis.json") `
    --treasury-address (Get-Address "treasury") `
    --founder-address (Get-Address "founder") `
    --founders-address (Get-Address "founders") `
    --participation-address (Get-Address "participation") `
    --validator "win-smoke:$pub`:10" | Out-Null
if ($LASTEXITCODE -ne 0) { throw "genesis build failed" }
& $SvcNode genesis verify --file (Join-Path $WorkDir "genesis.json") | Out-Null
if ($LASTEXITCODE -ne 0) { throw "genesis verify failed" }
Copy-Item (Join-Path $WorkDir "genesis.json") (Join-Path $NodeHome "config\genesis.json") -Force

$custody = & $SvcNode validator-key status --home $NodeHome | ConvertFrom-Json
if ($LASTEXITCODE -ne 0) { throw "validator-key status failed" }
if (-not $custody.ok) { throw "validator-key status reported errors" }
if ($custody.key_at_rest -ne "plaintext-json") { throw "unexpected initial key_at_rest $($custody.key_at_rest)" }

$outLog = Join-Path $WorkDir "node.out.log"
$errLog = Join-Path $WorkDir "node.err.log"
$proc = Start-Process -FilePath $SvcNode `
    -ArgumentList @("start", "--home", $NodeHome, "--cometbft", $Comet) `
    -RedirectStandardOutput $outLog -RedirectStandardError $errLog `
    -PassThru -NoNewWindow
$height = 0
try {
    for ($i = 0; $i -lt 90; $i++) {
        Start-Sleep -Seconds 1
        if ($proc.HasExited) {
            throw "node exited early (code $($proc.ExitCode)); stderr: $(Get-Content $errLog -Raw)"
        }
        try {
            $status = & $SvcNode status --rpc "tcp://127.0.0.1:$RpcPort" 2>$null | ConvertFrom-Json
            if ($status -and $status.sync_info) {
                $height = [int]$status.sync_info.latest_block_height
                if ($height -ge 2) { break }
            }
        } catch { }
    }
    if ($height -lt 2) {
        throw "node did not reach height 2; stderr: $(Get-Content $errLog -Raw)"
    }
}
finally {
    if (-not $proc.HasExited) {
        & taskkill.exe /PID $proc.Id /T /F | Out-Null
        try { $proc.WaitForExit(10000) | Out-Null } catch { }
    }
}

# Recovery: a hard kill must not lose committed state. Restart from the same
# home and require the chain to reach the pre-kill height again. The pause lets
# the killed process release its listening ports.
$killedHeight = $height
Start-Sleep -Seconds 3
$recoverLog = Join-Path $WorkDir "recover.out.log"
$recoverErr = Join-Path $WorkDir "recover.err.log"
$recover = Start-Process -FilePath $SvcNode `
    -ArgumentList @("start", "--home", $NodeHome, "--cometbft", $Comet) `
    -RedirectStandardOutput $recoverLog -RedirectStandardError $recoverErr `
    -PassThru -NoNewWindow
$recoveredHeight = 0
try {
    for ($i = 0; $i -lt 90; $i++) {
        Start-Sleep -Seconds 1
        if ($recover.HasExited) {
            throw "node exited during recovery (code $($recover.ExitCode)); stderr: $(Get-Content $recoverErr -Raw)"
        }
        try {
            $status = & $SvcNode status --rpc "tcp://127.0.0.1:$RpcPort" 2>$null | ConvertFrom-Json
            if ($status -and $status.sync_info) {
                $recoveredHeight = [int]$status.sync_info.latest_block_height
                if ($recoveredHeight -ge $killedHeight) { break }
            }
        } catch { }
    }
    if ($recoveredHeight -lt $killedHeight) {
        throw "recovery reached height $recoveredHeight, below the pre-kill height $killedHeight; stderr: $(Get-Content $recoverErr -Raw)"
    }
}
finally {
    if (-not $recover.HasExited) {
        & taskkill.exe /PID $recover.Id /T /F | Out-Null
        try { $recover.WaitForExit(10000) | Out-Null } catch { }
    }
}

$keyPath = Join-Path $NodeHome "config\priv_validator_key.json"
$beforeHash = (Get-FileHash $keyPath -Algorithm SHA256).Hash.ToLower()
$vaultPath = Join-Path $NodeHome "config\priv_validator_key.json.enc"
& $SvcNode validator-key encrypt --home $NodeHome --remove-plaintext | Out-Null
if ($LASTEXITCODE -ne 0) { throw "validator-key encrypt failed" }
if (Test-Path $keyPath) { throw "plaintext key still exists after --remove-plaintext" }

$encCustody = & $SvcNode validator-key status --home $NodeHome | ConvertFrom-Json
if ($LASTEXITCODE -ne 0) { throw "validator-key status failed after encryption" }
if ($encCustody.key_at_rest -ne "encrypted-vault") { throw "unexpected key_at_rest $($encCustody.key_at_rest)" }
if (-not $encCustody.ok) { throw "encrypted custody status reported errors" }

$guardOut = Join-Path $WorkDir "guard.out.log"
$guardErr = Join-Path $WorkDir "guard.err.log"
$guardProc = Start-Process -FilePath $SvcNode `
    -ArgumentList @("start", "--home", $NodeHome, "--cometbft", $Comet) `
    -RedirectStandardOutput $guardOut -RedirectStandardError $guardErr `
    -PassThru -NoNewWindow
if (-not $guardProc.WaitForExit(10000)) {
    & taskkill.exe /PID $guardProc.Id /T /F | Out-Null
    throw "start guard did not exit within 10 seconds"
}
if ($guardProc.ExitCode -eq 0) { throw "start guard did not block a vault-only start" }
$guardOutput = (Get-Content $guardErr -Raw) + (Get-Content $guardOut -Raw)
if ($guardOutput -notmatch "encrypted at rest") { throw "start guard message missing: $guardOutput" }

$restored = Join-Path $WorkDir "restored-priv-validator-key.json"
& $SvcNode validator-key decrypt --in $vaultPath --out $restored | Out-Null
if ($LASTEXITCODE -ne 0) { throw "validator-key decrypt failed" }
$afterHash = (Get-FileHash $restored -Algorithm SHA256).Hash.ToLower()
if ($beforeHash -ne $afterHash) { throw "decrypted key hash mismatch" }

$summary = [ordered]@{
    status = "ok"
    platform = [System.Environment]::OSVersion.VersionString
    commit = $(if ($env:GITHUB_SHA) { $env:GITHUB_SHA } else { "local" })
    chain_id = $Chain
    height = $height
    validator_address = $identity.validator_address
    node_id = $identity.node_id
    key_at_rest_initial = $custody.key_at_rest
    key_at_rest_encrypted = $encCustody.key_at_rest
    start_guard_blocked = $true
    decrypt_hash_matches = $true
    recovered_after_hard_kill = $true
    height_before_kill = $killedHeight
    height_after_recovery = $recoveredHeight
    binaries = [ordered]@{
        svc_node = (Get-FileHash $SvcNode -Algorithm SHA256).Hash.ToLower()
        svc_wallet = (Get-FileHash $SvcWallet -Algorithm SHA256).Hash.ToLower()
        cometbft = (Get-FileHash $Comet -Algorithm SHA256).Hash.ToLower()
    }
    scope = "single-host Windows runner, disposable svc-local-* chain"
}
$summaryPath = Join-Path $WorkDir "windows-smoke.json"
$summary | ConvertTo-Json -Depth 5 | Set-Content $summaryPath
# The work directory holds built binaries and a throwaway chain, so only the
# summary is copied into the evidence bundle the matrix uploads.
if ($env:SVC_STEP_EVIDENCE) {
    $collect = Join-Path $env:SVC_STEP_EVIDENCE "win-smoke"
    New-Item -ItemType Directory -Force -Path $collect | Out-Null
    Copy-Item -Force $summaryPath (Join-Path $collect "windows-smoke.json")
}
Write-Host ($summary | ConvertTo-Json -Depth 5)
Write-Host "WINDOWS SMOKE PASSED: height $height, recovery to $recoveredHeight after hard kill, encrypted vault guard verified"