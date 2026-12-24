# Use the existing pinned NSIS pair and the terminal revoked disposable identity.
param([hashtable]$Release,[hashtable]$Identity,$Network,[hashtable]$Baseline)
$ErrorActionPreference='Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted') {throw 'Hosted only'}
$maintenance="$PSScriptRoot\..\windows\driver\maintenance"
. "$PSScriptRoot/maintenance-common.ps1"
. "$PSScriptRoot/native-package.ps1"
. "$PSScriptRoot/update-policy.ps1"
. "$maintenance/windows.ps1"
. "$maintenance/journal.ps1"
$root=Join-Path $env:ProgramW6432 RouterX
$desktopPath="$root\routerx.exe"
$servicePath="$root\routerx-service.exe"
$control=(New-Item -ItemType Directory -Path "$env:RUNNER_TEMP\rx-native-$($Release.Sequence)-$([bool]$Baseline)").FullName
$journal="$control\state.json"
if (!$Baseline) {
    # Exercise the actual NSIS ownership check on this disposable machine.
    $gate=Join-Path $env:ProgramW6432 RouterX.Native
    if (Test-Path -LiteralPath $gate) {throw 'Existing Native installation'}
    Initialize-NativeDirectory $gate
    $journal="$gate\state.json"
}
$lab=$true
$fixture=@{Driver=$null}
function Get-NativeDriver($Allowed) {return $fixture.Driver}
function Invoke-NativeApi($Record,$Install) {
    $fixture.Driver=if ($Install) {@{Status='Stopped';Record=$Record}} else {$null}
    return $false
}
function Set-NativeDriverStatus($Verb,$Expected) {$fixture.Driver.Status=$Expected}
function Register-NativePrerequisite {
    # Use only the already running filtering engine on the disposable
    # service. The real predecessor must retain its original configuration.
    if (!$Baseline) {Set-NativePrerequisite BFE}
}
function Assert-Continuity($Stage) {
    Assert-MigrationIdentity $root $Identity $Stage -Revoked
    Assert-InstallationNetworkState $Network $Stage
    Assert-DriverFreeHost $Stage
}
$locks=[Collections.Generic.List[IO.FileStream]]::new()
try {
    Open-NativeFiles $Release $locks
    if ($Baseline) {
        # The real predecessor predates Native. Exercise the user-mode
        # rollback boundary without granting it Native release authority.
        $priorRecord=$Baseline.Clone()
        $priorRecord.Channel='hosted-lab'
        $priorRecord.Platform='windows-x64'
        $priorRecord.Sequence='1'
        $priorRecord.App="$env:RUNNER_TEMP\rx-prior\old\routerx.exe"
        $priorRecord.UninstallerHash=(Get-FileHash "$root\uninstall.exe").Hash
        foreach ($kind in 'App','Installer') {
            $handle=[IO.File]::Open($priorRecord[$kind],'Open','Read','Read')
            $locks.Add($handle)
            if ((Get-FileHash -InputStream $handle).Hash -cne $priorRecord[$kind+'Hash']) {throw 'Predecessor changed'}
        }
        Assert-RouterXInstallation $priorRecord
        Save-NativeState @{Installed=(Get-NativeId $priorRecord);High='1';Pending=$null}
        $broken=$Release.Clone()
        $broken.UninstallerHash='0'*64
        try {
            Invoke-NativeChange Upgrade $priorRecord $broken
            throw 'Unexpected acceptance of wrong removal hash'
        } catch {
            if ($_.Exception.Message -cne 'Native operation failed (Uninstaller mismatch). Prior state verified') {throw}
        }
        Assert-RouterXInstallation $priorRecord
        Assert-MigrationIdentity $root $Identity 'Native coordinator NSIS rollback'
        Assert-InstallationNetworkState $Network 'Native coordinator NSIS rollback'
        Assert-DriverFreeHost 'Native coordinator NSIS rollback'
        Write-Host 'Native journal restored pinned NSIS predecessor and enrolled identity after post-install failure'
        return
    }
    Invoke-NativeChange Install $null $Release
    Assert-Continuity 'Native coordinator installed'
    if (!(Test-Path "$gate\managed") -or (Test-Path "$gate\dispatch")) {throw 'Missing Native ownership fence'}
    $running=(Get-CimInstance Win32_Service -Filter "Name='RouterXService'").ProcessId
    foreach ($kind in 'setup','uninstall') {
        $path=$Release.Installer
        $arguments='/S'
        if ($kind -eq 'uninstall') {
            # Inspect the actual hook exit, not the temporary-copy launcher's
            # exit. NSIS requires the unquoted _?= directory to be last.
            $path="$root\uninstall.exe"
            $arguments="/S _?=$root"
        }
        $blocked=Start-Process -FilePath $path -ArgumentList $arguments -Wait -PassThru -WindowStyle Hidden
        Assert-RouterXInstallation $Release
        if (!$running -or (Get-CimInstance Win32_Service -Filter "Name='RouterXService'").ProcessId -ne $running -or
            (Get-FileHash "$root\uninstall.exe").Hash -cne $Release.UninstallerHash) {throw "Unmanaged $kind mutated the installation"}
        if ($blocked.ExitCode -ne 74) {throw "Expected Native ownership refusal for $kind, received $($blocked.ExitCode)"}
        Write-Host "Native ownership refused direct $kind with exit 74 and unchanged service PID"
    }
    Assert-DesktopStartupDefault
    $run='HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
    $command='"'+$desktopPath+'"'
    New-ItemProperty -LiteralPath $run -Name 'RouterX Desktop' -PropertyType String -Value $command | Out-Null
    Stop-Service RouterXService
    Move-Item -LiteralPath $servicePath -Destination "$control\original.exe"
    Invoke-NativeChange Repair $Release $null
    if ((Get-Item $run).GetValue('RouterX Desktop') -cne $command) {throw 'Repair changed startup preference'}
    Assert-Continuity 'Native coordinator repaired'
    Invoke-NativeChange Remove $Release $null
    Assert-DesktopStartupDefault
    Assert-Continuity 'Native coordinator removed'
    if ((Read-NativeState).Pending -or $fixture.Driver -or (Test-Path "$gate\managed") -or
        (Test-Path "$gate\dispatch")) {throw 'Stale Native transaction'}
    Write-Host 'Native journal drove real NSIS install, missing-service repair and removal with retained revoked identity and simulated driver'
} finally {foreach ($stream in $locks) {$stream.Dispose()}}
