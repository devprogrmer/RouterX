# Terminal phase of qualify-msi.ps1. Keep the original profile and never clear
# its local revocation marker. The two versions differ only in MSI identity.
$ErrorActionPreference='Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted' -or
    !$IsWindows -or ![Environment]::Is64BitProcess -or !$Revocation) {throw 'Hosted MSI suite only'}
$deviceTool=Join-Path $PSScriptRoot '..\..\windows\service\Device.ps1'
$request=Join-Path $lab 'unexpected.csr'

function Assert-EnrollmentDenied {
    try {
        & $deviceTool -HostedFixture -Request $request
        throw 'Revoked device created a new request'
    } catch {
        if ($_.Exception.Message -cne 'Device disabled') {throw}
    }
    if (Test-Path -LiteralPath $request) {throw 'Unexpected certificate request'}
}

function Wait-GameRoute($Process,[string]$Expected) {
    for ($i=0; $i -lt 50; $i++) {
        if ($Process.HasExited -or (Test-Path "$root\state\endpoint")) {throw 'Lost game or unexpected forwarding'}
        if ((Get-Content "$root\state\discovery" -Raw -ErrorAction SilentlyContinue) -eq "detected $($Process.Id)" -and
            (Get-Content "$root\state\route" -Raw -ErrorAction SilentlyContinue) -eq $Expected) {return}
        Start-Sleep -Milliseconds 200
    }
    throw "Expected detected game with route $Expected"
}

function Assert-RevokedInstall([string]$Stage,$Code=$next,$Version='0.0.2') {
    Wait-GameRoute $game 'inactive'
    Assert-MigrationState $Stage $Code $Version $Candidate -Revoked
    Assert-EnrollmentDenied
    foreach ($name in $proofs.Keys) {
        if ((Get-FileHash -LiteralPath "$root\$name").Hash -cne $proofs[$name]) {
            throw "Signed game inputs changed at $Stage"
        }
    }
    # Require sustained denial while the game is still detected, not a
    # transient inactive report from a service that has just restarted.
    for ($i=0; $i -lt 10; $i++) {
        if ($game.HasExited -or (Get-Content "$root\state\discovery" -Raw) -ne "detected $($game.Id)" -or
            (Get-Content "$root\state\route" -Raw) -ne 'inactive') {throw "Revocation lost at $Stage"}
        foreach ($name in 'target','endpoint','metrics','booking','comparison') {
            if (Test-Path -LiteralPath "$root\state\$name") {throw "Unexpected $name at $Stage"}
        }
        Start-Sleep -Milliseconds 200
    }
    # The fixture issues its signed profile and grant for 180 seconds.
    if ($elapsed.Elapsed.TotalSeconds -ge 120) {throw 'Revocation observation exceeded proof budget'}
    Write-Host "WIN5 revoked device denied route and enrollment at $Stage"
}

Assert-MigrationState 'before revocation install' $null $null $null
Invoke-LabMsi reinstall candidate /i
Assert-MigrationState 'before revocation' $next '0.0.2' $Candidate

# Use the existing signed successor catalog (revision 28). The publisher
# waits for consent for only 30 seconds. A second instance of the identical
# image stays alive without rewriting the grant or opening a relay.
$elapsed=[Diagnostics.Stopwatch]::StartNew()
$publisher=Start-Process "$root\fixture.exe" -ArgumentList @(('"'+$root+'"'),'device-revoke') -WindowStyle Hidden -PassThru
try {
    Wait-GameRoute $publisher 'available'
} finally {
    if (!$publisher.HasExited) {$publisher.Kill()}
    if (!$publisher.WaitForExit(5000)) {throw 'Fixture publisher did not exit'}
    $publisher.Dispose()
}
$game=Start-Process "$root\fixture.exe" -WindowStyle Hidden -PassThru
try {
    Wait-GameRoute $game 'available'
    if (!(Test-Path "$root\state\target" -PathType Leaf)) {throw 'Missing pre-revocation offer'}
    $proofs=@{}
    foreach ($file in 'image.signed','library.signed','routes.signed','choices\0\route.signed','choices\0\client\game.grant') {
        $proofs[$file]=(Get-FileHash -LiteralPath "$root\$file").Hash
    }
    Write-Host 'WIN5 same signed game eligible before device revocation'
    & $deviceTool -HostedFixture -Revoke
    Assert-RevokedInstall 'initial revocation'
    Move-Item -LiteralPath "$root\routerx.exe" -Destination "$lab\revoked-missing.exe"
    Invoke-LabMsi revoked-repair candidate /fa
    Assert-RevokedInstall 'MSI repair'
    # RemoveExistingProducts must stop the outgoing worker before the
    # injected failure. A surviving worker cannot prove rollback recovery.
    $outgoing=Get-CimInstance Win32_Service -Filter "Name='RouterXService'"
    if ($outgoing.State -ne 'Running' -or !$outgoing.ProcessId) {throw 'No outgoing MSI worker'}
    $original=Get-Process -Id $outgoing.ProcessId -ErrorAction Stop
    try {
        $null=$original.Handle
        if ($original.Path -ne "$root\routerx-service.exe" -or
            (Get-FileHash -LiteralPath $original.Path).Hash -ne $Candidate.ServiceHash) {
            throw 'Unexpected outgoing MSI worker'
        }
        try {
            Invoke-LabMsi revoked-rollback successor /i 'WIN5 injected migration failure' 'WIN5_ABORT=1'
        } finally {
            Write-Host "WIN5 MSI revoked-rollback original_exited=$($original.HasExited)"
        }
        if (!$original.WaitForExit(5000)) {throw 'Outgoing worker survived revoked rollback'}
        Assert-RevokedInstall 'MSI rollback'
        $restored=Get-CimInstance Win32_Service -Filter "Name='RouterXService'"
        if ($restored.State -ne 'Running' -or !$restored.ProcessId -or
            $restored.ProcessId -eq $outgoing.ProcessId) {throw 'Missing restored MSI worker'}
        Write-Host 'WIN5 revoked rollback replaced the worker and retained denial'
    } finally { $original.Dispose() }
    Restart-Service RouterXService -ErrorAction Stop
    Assert-RevokedInstall 'post-rollback restart'
    Invoke-LabMsi revoked-upgrade successor /i
    Assert-RevokedInstall 'MSI upgrade' $successor '0.0.3'
    Invoke-LabMsi revoked-uninstall successor /x
    Assert-MigrationState 'revoked before reinstall' $null $null $null -Revoked
    Invoke-LabMsi revoked-reinstall successor /i
    Assert-RevokedInstall 'MSI reinstall' $successor '0.0.3'
} finally {
    if (!$game.HasExited) {$game.Kill()}
    if (!$game.WaitForExit(5000)) {throw 'Revocation fixture did not exit'}
    $game.Dispose()
}
Invoke-LabMsi revoked-remove successor /x
Assert-MigrationState 'revoked MSI removal' $null $null $null -Revoked
Write-Host 'WIN5 local revocation marker retained through MSI removal'
