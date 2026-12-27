# Disposable WIN5 migration using the exact two NSIS payloads. Never publish the MSIs.
param([string]$Prior,[hashtable]$Baseline,[hashtable]$Candidate,[hashtable]$Network,
      [Parameter(Mandatory)][hashtable]$Identity,[Parameter(Mandatory)][hashtable]$PackageHashes,[switch]$Revocation)
$ErrorActionPreference='Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted' -or
    !$IsWindows -or ![Environment]::Is64BitProcess) {throw 'Hosted Windows x64 only'}
. "$PSScriptRoot/msi-lab/service-recovery.ps1"
$root=Join-Path $env:ProgramFiles RouterX
$lab=Join-Path $env:RUNNER_TEMP 'rx-msi'
if (!$Revocation) {New-Item -ItemType Directory -Path $lab | Out-Null}
$bin=Join-Path ([Environment]::GetFolderPath('ProgramFilesX86')) 'WiX Toolset v3.14\bin'
$previous='{C3B68788-5122-4D2E-AB27-509B4396EE66}'
$next='{A08EE58B-61D1-4218-8DAE-0FF60564A404}'
$successor='{B621C2CE-75D0-46C4-8AFE-520ADE319459}'
$inventory='HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall'

function New-LabPackage($Name,$Version,$Code,$Release,$Source=$Name) {
    $payload=Join-Path $Prior $Source
    if ((Get-FileHash "$payload\routerx.exe").Hash -ne $Release.AppHash -or
        (Get-FileHash "$payload\routerx-service.exe").Hash -ne $Release.ServiceHash) {
        throw 'Changed NSIS payload'
    }
    & "$bin\candle.exe" -nologo -arch x64 "-dPayload=$payload" "-dLabVersion=$Version" `
        "-dProductId=$($Code.Trim('{}'))" -out "$lab\$Name.wixobj" "$PSScriptRoot\msi-lab\migration.wxs"
    if ($LASTEXITCODE) {throw "WiX compilation failed for $Name"}
    & "$bin\light.exe" -nologo -out "$lab\$Name.msi" "$lab\$Name.wixobj"
    if ($LASTEXITCODE) {throw "WiX link failed for $Name"}
    $PackageHashes.Add($Name,(Get-FileHash -LiteralPath "$lab\$Name.msi" -Algorithm SHA256).Hash)
}

function Open-LabPackage($Path,$Digest) {
    if ([IO.File]::GetAttributes($Path) -band [IO.FileAttributes]::ReparsePoint) {throw 'Redirected MSI'}
    $handle=[IO.File]::Open($Path,'Open','Read','Read')
    try {
        if ((Get-FileHash -InputStream $handle -Algorithm SHA256).Hash -cne $Digest) {throw 'Changed MSI package'}
        return $handle
    } catch {
        $handle.Dispose()
        throw
    }
}

function Test-LabMsiResult([int]$Code,[string]$Expected,[bool]$Marker,[bool]$StopFailed) {
    if ($StopFailed) {return $false}
    if ($Expected) {return ($Code -eq 1603 -and $Marker)}
    return ($Code -eq 0)
}

# A service-stop error during RemoveExistingProducts also returns 1603.
# Even a log containing the intended marker must not conceal that failure.
if ((Test-LabMsiResult 1603 'injected' $false $false) -or
    (Test-LabMsiResult 1603 'injected' $true $true) -or
    (Test-LabMsiResult 0 '' $false $true) -or
    (Test-LabMsiResult 0 'injected' $true $false) -or
    !(Test-LabMsiResult 1603 'injected' $true $false) -or
    !(Test-LabMsiResult 0 '' $false $false)) {throw 'MSI result classification failed'}

function Invoke-LabMsi($Stage,$Name,$Action,$Rejection='',$Options='') {
    Write-Host "WIN5 MSI starting $Stage"
    $log="$lab\$Stage.log"
    $arguments="$Action ""$lab\$Name.msi"" /qn /norestart /l*v ""$log"" $Options"
    $handle=Open-LabPackage "$lab\$Name.msi" $PackageHashes[$Name]
    $started=Get-Date
    $timer=[Diagnostics.Stopwatch]::StartNew()
    try {
        $process=Start-Process "$env:SystemRoot\System32\msiexec.exe" -ArgumentList $arguments -PassThru -WindowStyle Hidden
        $null=$process.Handle
        while (!$process.WaitForExit(5000)) {
            Write-Host "WIN5 MSI pending $Stage elapsed_ms=$($timer.ElapsedMilliseconds)"
            try {
                $snapshot=Get-CimInstance Win32_Service -Filter "Name='RouterXService'" -OperationTimeoutSec 3
                if ($snapshot) {
                    Write-Host "WIN5 pending SCM state=$($snapshot.State) checkpoint=$($snapshot.CheckPoint) wait_ms=$($snapshot.WaitHint) exit=$($snapshot.ExitCode)"
                } else {Write-Host 'WIN5 pending SCM service absent'}
            } catch {Write-Host 'WIN5 pending SCM snapshot unavailable'}
            if ($timer.ElapsedMilliseconds -ge 60000) {
                # Abort qualification, never terminate the Installer service
                # or retry an operation with an indeterminate outcome.
                throw "MSI deadline exceeded at $Stage"
            }
        }
        if ($timer.ElapsedMilliseconds -ge 60000) {throw "MSI deadline exceeded at $Stage"}
    } finally {$handle.Dispose()}
    $elapsed=((Get-Date)-$started).TotalMilliseconds
    Write-Host "WIN5 MSI $Stage elapsed_ms=$([long]$elapsed)"
    $logged=Test-Path -LiteralPath $log -PathType Leaf
    $marker=$logged -and $Rejection -and (Select-String -LiteralPath $log -SimpleMatch $Rejection -Quiet)
    $stopFailed=$logged -and (Select-String -LiteralPath $log -Pattern '(?:\bError\s+|Note: 1: )1921\b' -Quiet)
    $accepted=$logged -and (Test-LabMsiResult $process.ExitCode $Rejection $marker $stopFailed)
    if (!$accepted) {
        Write-Host "WIN5 MSI $Stage exit=$($process.ExitCode) log=$logged marker=$marker stop_error=$stopFailed"
        # Preserve the installer verdict even if event collection is unavailable.
        # Never emit event messages, paths, account names or MSI properties.
        try {
            $worker=Get-CimInstance Win32_Service -Filter "Name='RouterXService'"
            if ($worker) {
                Write-Host "WIN5 SCM state=$($worker.State) checkpoint=$($worker.CheckPoint) wait_ms=$($worker.WaitHint) exit=$($worker.ExitCode)"
            } else {Write-Host 'WIN5 SCM service absent'}
            $filter=@{LogName='System';ProviderName='Service Control Manager';StartTime=$started}
            foreach ($event in Get-WinEvent -FilterHashtable $filter -ErrorAction Stop) {
                if ($event.Properties.Value -contains 'RouterX Game Network' -or
                    $event.Properties.Value -contains 'RouterXService') {
                    $offset=[long]($event.TimeCreated-$started).TotalMilliseconds
                    Write-Host "WIN5 SCM event=$($event.Id) offset_ms=$offset"
                }
            }
        } catch {Write-Host 'WIN5 SCM event diagnostics unavailable'}
    }
    if (($process.ExitCode -or !$accepted) -and $logged) {
        # Print only action names and numeric diagnostics, never raw MSI properties.
        foreach ($line in Get-Content -LiteralPath $log) {
            if ($line -match '\[([0-9:.]+)\].*Executing op: ServiceControl\(Name=RouterXService,.*?Action=(\d+)') {
                Write-Host "WIN5 MSI service action=$($Matches[2]) at $($Matches[1])"
            }
            if ($line -match 'Action ended [0-9:]+: (\w+)\. Return value 3') {Write-Host "MSI stopped at $($Matches[1])"}
            if ($line -match '\bError (\d{4})\b') {Write-Host "MSI error $($Matches[1])"}
        }
    }
    if (!$accepted) {
        if (!$logged) {throw "Missing MSI log at $Stage"}
        if ($stopFailed) {throw "MSI service stop failed at $Stage (1921), exit $($process.ExitCode)"}
        if ($Rejection) {
            throw "Expected $Rejection at $Stage, got $($process.ExitCode)"
        }
        throw "MSI failed at $Stage with $($process.ExitCode)"
    }
    Write-Host "WIN5 MSI $Stage returned $($process.ExitCode) as expected"
}

function Assert-MigrationState($Stage,$Code,$Version,$Release,[switch]$Revoked) {
    foreach ($id in $previous,$next,$successor) {
        if ((Test-Path -LiteralPath "$inventory\$id") -ne ($id -eq $Code)) {
            throw "Unexpected MSI ownership at $Stage"
        }
    }
    if ($Code) {
        $entry=Get-ItemProperty -LiteralPath "$inventory\$Code"
        if ($entry.DisplayVersion -ne $Version -or $entry.WindowsInstaller -ne 1 -or
            $entry.DisplayName -ne 'RouterX' -or (Test-Path "$root\uninstall.exe") -or
            (Test-Path "$inventory\RouterX") -or
            (Test-Path 'HKLM:\SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall\RouterX')) {
            throw "Ambiguous MSI registration at $Stage"
        }
    }
    if ((Get-Content -LiteralPath "$root\preserve-ci" -Raw).Trim() -cne 'preserved') {throw "Lost configuration at $Stage"}
    Assert-MigrationIdentity $root $Identity $Stage -Revoked:$Revoked
    if ($Release) {
        Assert-DriverFreeInstall $Stage $Release
        $service=Get-CimInstance Win32_Service -Filter "Name='RouterXService'"
        if ($service.StartName -ne 'LocalSystem') {throw "Unexpected service account at $Stage"}
        Assert-ServiceRecoveryPolicy $Stage
    } elseif ((Get-Service RouterXService -ErrorAction SilentlyContinue) -or
        (Test-Path "$root\routerx.exe") -or (Test-Path "$root\routerx-service.exe")) {
        throw "Unremoved installation at $Stage"
    }
    Assert-InstallationNetworkState $Network $Stage
    Assert-GameFilters $false
}

function Invoke-HandoffProcess([string]$Action,[int]$Expected) {
    $pins=@($Baseline.InstallerHash,$Baseline.AppHash,$Baseline.ServiceHash)
    & "$PSHOME\pwsh.exe" -NoProfile -NonInteractive -File "$PSScriptRoot\msi-lab\handoff.ps1" $Action @pins
    if ($LASTEXITCODE -ne $Expected) {throw "Handoff $Action expected $Expected, received $LASTEXITCODE"}
}

function Test-InterruptedHandoff {
    $pending="$lab\handoff.pending"
    $saved="$lab\predecessor.exe"
    Invoke-HandoffProcess Interrupt 74
    Assert-MigrationState 'interrupted before first MSI' $null $null $null
    $record=[IO.File]::ReadAllText($pending)
    try {
        [IO.File]::WriteAllText($pending,'damaged')
        Invoke-HandoffProcess Recover 76
        if ([IO.File]::ReadAllText($pending) -cne 'damaged') {throw 'Damaged marker consumed'}
    } finally {[IO.File]::WriteAllText($pending,$record)}
    try {
        [IO.File]::AppendAllText($saved,'tampered')
        Invoke-HandoffProcess Recover 78
        if ([IO.File]::ReadAllText($pending) -cne $record) {throw 'Pending recovery lost'}
    } finally {[IO.File]::Copy($Baseline.Installer,$saved,$true)}
    Assert-MigrationState 'handoff tamper refused' $null $null $null
    $timer=[Diagnostics.Stopwatch]::StartNew()
    Invoke-HandoffProcess Recover 0
    $timer.Stop()
    if (Test-Path -LiteralPath $pending) {throw 'Pending marker survived restoration'}
    Assert-MigrationState 'fresh process restored NSIS' $null $null $Baseline
    $worker=(Get-CimInstance Win32_Service -Filter "Name='RouterXService'").ProcessId
    Invoke-HandoffProcess Recover 75
    # Reintroduce the consumed record. A valid record cannot overwrite a live install.
    [IO.File]::WriteAllText($pending,$record)
    try {
        Invoke-HandoffProcess Recover 77
        if ([IO.File]::ReadAllText($pending) -cne $record -or
            (Get-CimInstance Win32_Service -Filter "Name='RouterXService'").ProcessId -ne $worker) {
            throw 'Replay changed pending state or restarted the service'
        }
    } finally {[IO.File]::Delete($pending)}
    Assert-MigrationState 'handoff replay refused' $null $null $Baseline
    Write-Host "WIN5 fresh process restored NSIS in $($timer.ElapsedMilliseconds) ms. Damaged record, changed installer, missing record and replay refused."
}

if ($Revocation) {
    # The old NSIS payload predates device authorization. Roll back to the
    # device-aware MSI, using the same binaries under a higher lab version.
    New-LabPackage successor '0.0.3' $successor $Candidate candidate
    & "$PSScriptRoot/msi-lab/revocation.ps1"
    return
}

New-LabPackage old '0.0.1' $previous $Baseline
New-LabPackage candidate '0.0.2' $next $Candidate
# The modified copy must fail before it can reach Windows Installer.
$changed="$lab\changed.msi"
[IO.File]::Copy("$lab\candidate.msi",$changed,$false)
[IO.File]::AppendAllText($changed,'changed')
try {
    (Open-LabPackage $changed $PackageHashes.candidate).Dispose()
    throw 'Modified package accepted'
} catch {
    if ($_.Exception.Message -cne 'Changed MSI package') {throw}
}
Write-Host 'WIN5 modified MSI refused before execution'
Assert-MigrationState 'NSIS source' $null $null $Baseline
Invoke-LabMsi overlap old /i 'WIN5 NSIS registration present'
Assert-MigrationState 'NSIS retained' $null $null $Baseline
Test-InterruptedHandoff
$remove=Start-Process "$root\uninstall.exe" -ArgumentList '/S' -Wait -PassThru -WindowStyle Hidden
if ($remove.ExitCode) {throw 'NSIS migration removal failed'}
Assert-MigrationState 'NSIS removed' $null $null $null
Invoke-LabMsi migrate old /i
Assert-MigrationState 'MSI predecessor' $previous '0.0.1' $Baseline
Invoke-LabMsi rollback candidate /i 'WIN5 injected migration failure' 'WIN5_ABORT=1'
Assert-MigrationState 'MSI rollback' $previous '0.0.1' $Baseline
Invoke-LabMsi upgrade candidate /i
Assert-MigrationState 'MSI major upgrade' $next '0.0.2' $Candidate
Invoke-LabMsi downgrade old /i 'WIN5 downgrade denied'
Assert-MigrationState 'MSI downgrade refused' $next '0.0.2' $Candidate
# Every cycle must succeed on its first attempt. Keep the original process
# handle so a running service after /fa cannot mask a failed stop.
foreach ($stage in 'repair','repair-again') {
    $before=Get-CimInstance Win32_Service -Filter "Name='RouterXService'"
    if ($before.State -ne 'Running' -or !$before.ProcessId) {throw "Missing worker before $stage"}
    $original=Get-Process -Id $before.ProcessId -ErrorAction Stop
    try {
        $null=$original.Handle
        if ($original.Path -ne "$root\routerx-service.exe" -or
            (Get-FileHash -LiteralPath $original.Path).Hash -ne $Candidate.ServiceHash -or
            (Get-FileHash -LiteralPath "$root\routerx.exe").Hash -ne $Candidate.AppHash) {
            throw "Unexpected fixture before $stage"
        }
        Move-Item -LiteralPath "$root\routerx.exe" -Destination "$lab\missing-$stage.exe"
        try {
            Invoke-LabMsi $stage candidate /fa
        } finally {
            Write-Host "WIN5 MSI $stage original_exited=$($original.HasExited)"
        }
        if (!$original.WaitForExit(5000)) {throw "Worker survived $stage"}
        Assert-MigrationState "MSI $stage" $next '0.0.2' $Candidate
        $after=Get-CimInstance Win32_Service -Filter "Name='RouterXService'"
        if ($after.State -ne 'Running' -or !$after.ProcessId -or $after.ProcessId -eq $before.ProcessId) {
            throw "No replacement worker after $stage"
        }
        Write-Host "WIN5 MSI $stage verified replacement worker and restored payload"
    } finally { $original.Dispose() }
}
Test-MsiServiceRecovery $Candidate
Assert-MigrationState 'MSI recovery complete' $next '0.0.2' $Candidate
Test-MigratedDeviceRoute $root $Identity
Invoke-LabMsi remove candidate /x
Assert-MigrationState 'MSI removed' $null $null $null
if ((Get-FileHash -LiteralPath $Baseline.Installer).Hash -ne $Baseline.InstallerHash) {throw 'NSIS predecessor changed'}
$restore=Start-Process $Baseline.Installer -ArgumentList '/S' -Wait -PassThru -WindowStyle Hidden
if ($restore.ExitCode) {throw 'NSIS restoration failed'}
Assert-MigrationState 'NSIS restored' $null $null $Baseline
Write-Host 'WIN5 NSIS to MSI transition, major upgrade, rollback, downgrade refusal, repair and NSIS return passed'
