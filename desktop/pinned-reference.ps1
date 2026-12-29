# Hosted-only. Run from the separate pinned desktop checkout.
param([switch]$Verify,[switch]$SelfTest)
$ErrorActionPreference='Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted') {throw 'Hosted only'}
$prior=Join-Path $env:RUNNER_TEMP 'rx-prior'
$pin='7826f0004951ae2ad8798d82bcfc931759f8abb8'
$manifest=Join-Path $prior 'ready.json'
function Confirm-Reference($Record,$Setup,$Service) {
    if ($Record.sha -cne $pin -or $Record.candidate -cne $env:GITHUB_SHA -or
        $Record.run -cne $env:GITHUB_RUN_ID -or $Record.attempt -cne $env:GITHUB_RUN_ATTEMPT -or
        $Record.setup -cne $Setup -or $Record.service -cne $Service -or
        $Setup -cnotmatch '^[A-F0-9]{64}$' -or $Service -cnotmatch '^[A-F0-9]{64}$') {
        throw 'Predecessor evidence mismatch'
    }
}
if ($SelfTest) {
    $a='A'*64
    $b='B'*64
    $valid=@{sha=$pin; candidate=$env:GITHUB_SHA; run=$env:GITHUB_RUN_ID; attempt=$env:GITHUB_RUN_ATTEMPT; setup=$a; service=$b}
    Confirm-Reference $valid $a $b
    foreach($field in $valid.Keys) {
        $bad=$valid.Clone()
        $bad.Remove($field)
        try {Confirm-Reference $bad $a $b; throw "Accepted missing $field"}
        catch {if($_.Exception.Message -ne 'Predecessor evidence mismatch'){throw}}
    }
    try {Confirm-Reference $valid $b $a; throw 'Accepted different files'}
    catch {if($_.Exception.Message -ne 'Predecessor evidence mismatch'){throw}}
    return
}
if ((git rev-parse HEAD) -cne $pin -or (git -C ../.. rev-parse HEAD) -cne $env:GITHUB_SHA) {throw 'Unexpected revision pair'}
$service='../windows/service/target/release/routerx-service.exe'
if ($Verify) {
    $timer=[Diagnostics.Stopwatch]::StartNew()
    while (!(Test-Path -LiteralPath $manifest)) {
        if ((Test-Path -LiteralPath "$prior/failed") -or $timer.Elapsed.TotalSeconds -ge 720 -or
            !(Get-Process -Id ([int]$env:RX_PRIOR_PID) -ErrorAction SilentlyContinue)) {
            if(Test-Path "$prior/errors.log"){Get-Content "$prior/errors.log" -Tail 25}
            throw 'Predecessor build failed or did not publish evidence in time'
        }
        Start-Sleep -Seconds 2
    }
    $record=Get-Content -LiteralPath $manifest -Raw | ConvertFrom-Json
    Confirm-Reference $record (Get-FileHash "$prior/baseline.exe").Hash (Get-FileHash $service).Hash
    Write-Host "Validated previous installer and service for $pin. Build seconds=$($record.seconds), wait seconds=$([int]$timer.Elapsed.TotalSeconds)"
    return
}
try {
    $timer=[Diagnostics.Stopwatch]::StartNew()
    cargo build --locked --release --manifest-path ../windows/service/Cargo.toml --bin routerx-service
    if ($LASTEXITCODE) {throw 'Prior service build failed'}
    Copy-Item ../windows/service/target/release/routerx-service.exe src-tauri/
    npm ci --ignore-scripts --no-audit --no-fund
    if ($LASTEXITCODE) {throw 'Prior dependencies failed'}
    npm run tauri -- icon public/mark.svg
    if ($LASTEXITCODE) {throw 'Prior icons failed'}
    # Both source revisions use the same RC version. Only the fixture
    # version changes, so pre-release version checks stay meaningful.
    Set-Content "$prior\previous.json" '{"version":"0.0.0"}' -Encoding utf8NoBOM
    npm run tauri -- build --config "$prior\previous.json" --bundles nsis -- --locked
    if ($LASTEXITCODE) {throw 'Predecessor build failed'}
    $baseline=@(Get-ChildItem src-tauri/target/release/bundle/nsis/*.exe)
    if ($baseline.Count -ne 1) {throw 'Unexpected predecessor bundle count'}
    Move-Item -LiteralPath $baseline[0].FullName -Destination "$prior\baseline.exe"
    $result=@{sha=$pin; candidate=$env:GITHUB_SHA; run=$env:GITHUB_RUN_ID; attempt=$env:GITHUB_RUN_ATTEMPT;
        setup=(Get-FileHash "$prior/baseline.exe").Hash; service=(Get-FileHash $service).Hash; seconds=[int]$timer.Elapsed.TotalSeconds}
    $result | ConvertTo-Json | Set-Content "$manifest.new" -Encoding utf8NoBOM
    Move-Item -LiteralPath "$manifest.new" -Destination $manifest
} catch {
    Set-Content "$prior/failed" 'build failed'
    throw
}
