#Requires -Version 7.2
# Elevated operator maintenance. Supply policy independently of both packages.
[CmdletBinding()]
param(
    [Parameter(Mandatory)][hashtable]$Current,
    [Parameter(Mandatory)][hashtable]$Candidate,
    [Parameter(Mandatory)][hashtable]$Trust,
    [switch]$Recover
)
$ErrorActionPreference = 'Stop'
. "$PSScriptRoot/update-policy.ps1"
Assert-ReleasePair $Current $Candidate $Trust
$lab=$Trust.Channel -ceq 'hosted-lab'
if ($lab -and ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted')) {
    throw 'Lab channel requires a disposable GitHub-hosted runner'
}
$root = Join-Path $env:ProgramW6432 RouterX
$servicePath = Join-Path $root 'routerx-service.exe'
$desktopPath = Join-Path $root 'routerx.exe'

function Get-RouterXRegisteredVersion {
    # MSI uses a product-code subkey. A matching DisplayVersion alone does
    # not establish which installer owns the service and application files.
    $version=$null
    foreach ($view in 'Registry32','Registry64') {
        $machine=[Microsoft.Win32.RegistryKey]::OpenBaseKey('LocalMachine',$view)
        try {
            $list=$machine.OpenSubKey('SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall')
            if (!$list) {throw 'Missing machine uninstall inventory'}
            try {
                foreach ($name in $list.GetSubKeyNames()) {
                    $entry=$list.OpenSubKey($name)
                    if (!$entry) {throw 'Machine uninstall inventory changed'}
                    try {
                        $display=$entry.GetValue('DisplayName',$null,'DoNotExpandEnvironmentNames')
                        if ($name -ne 'RouterX' -and $display -ne 'RouterX') {continue}
                        if ($name -ne 'RouterX' -or $display -ne 'RouterX' -or
                            $entry.GetValue('WindowsInstaller',0) -ne 0 -or $null -ne $version) {
                            throw 'Conflicting RouterX installer registration'
                        }
                        $version=$entry.GetValue('DisplayVersion')
                        if ($version -isnot [string] -or !$version) {throw 'Installed version mismatch'}
                    } finally {$entry.Dispose()}
                }
            } finally {$list.Dispose()}
        } finally {$machine.Dispose()}
    }
    if (!$version) {throw 'Missing RouterX NSIS registration'}
    return $version
}

function Assert-RouterXInstallation([hashtable]$Release) {
    if ([IO.File]::GetAttributes($desktopPath) -band [IO.FileAttributes]::ReparsePoint) {throw 'Unexpected desktop link'}
    $service = Get-CimInstance Win32_Service -Filter "Name='RouterXService'"
    if (!$service -or $service.PathName.Trim('"') -ne $servicePath) {throw 'Unexpected service configuration'}
    if ($service.State -ne 'Running') {throw "Unexpected service state ($($service.State))"}
    $appHash=(Get-FileHash -ErrorAction Stop -LiteralPath $desktopPath -Algorithm SHA256).Hash
    $serviceHash=(Get-FileHash -ErrorAction Stop -LiteralPath $servicePath -Algorithm SHA256).Hash
    $wrong=@(
        if ($appHash -ne $Release.AppHash) {'desktop'}
        if ($serviceHash -ne $Release.ServiceHash) {'service'}
    )
    if ($wrong.Count) {
        # Report which verification failed without logging an installation path.
        throw "Installed image digest mismatch ($($wrong -join ', '))"
    }
    if (!$lab) {
        Assert-RouterXPublisher $desktopPath $Trust.AppPublisher
        Assert-RouterXPublisher $servicePath $Trust.ServicePublisher
    }
    if ((Get-RouterXRegisteredVersion) -ne $Release.Version) {throw 'Installed version mismatch'}
    for ($i=0; $i -lt 40; $i++) {
        $state = Get-Content "$root\state\discovery" -Raw -ErrorAction SilentlyContinue
        $route = Get-Content "$root\state\route" -Raw -ErrorAction SilentlyContinue
        if ($state -eq 'idle' -and $route -eq 'inactive' -and
            !(Test-Path "$root\state\endpoint") -and !(Test-Path "$root\state\target")) {return}
        Start-Sleep -Milliseconds 250
    }
    throw 'Idle service required'
}

function Invoke-RouterXInstaller([hashtable]$Release) {
    $setup = Start-Process -FilePath $Release.Installer -ArgumentList '/S' -PassThru -Wait -WindowStyle Hidden
    if ($setup.ExitCode -ne 0) {throw "Installer exited with code $($setup.ExitCode)"}
    Assert-RouterXInstallation $Release
}

function Restore-Predecessor {
    # Also guard automatic rollback if ownership changed during setup.
    if ((Get-RouterXRegisteredVersion) -notin $Current.Version,$Candidate.Version) {
        throw 'Installed version mismatch'
    }
    # NSIS can retain the newer desktop on silent downgrade. Restore the
    # authenticated helper before PREINSTALL, preserving the backup on failure.
    if (([IO.File]::GetAttributes($saved) -band [IO.FileAttributes]::ReparsePoint) -or
        (Get-FileHash -LiteralPath $saved).Hash -ne $Current.AppHash) {throw 'Rollback copy changed'}
    if (!$lab) {Assert-RouterXPublisher $saved $Trust.AppPublisher}
    $stage=Join-Path $root ("rx-restore-"+[guid]::NewGuid().ToString('N')+".tmp")
    [IO.File]::Copy($saved,$stage,$false)
    try {
        if ([IO.File]::Exists($desktopPath)) {
            if ([IO.File]::GetAttributes($desktopPath) -band [IO.FileAttributes]::ReparsePoint) {
                throw 'Unexpected desktop link'
            }
            [IO.File]::Replace($stage,$desktopPath,[System.Management.Automation.Language.NullString]::Value)
        } else {
            [IO.File]::Move($stage,$desktopPath)
        }
    } finally { [IO.File]::Delete($stage) }
    if ((Get-FileHash -LiteralPath $desktopPath).Hash -ne $Current.AppHash) {throw 'Rollback desktop digest mismatch'}
    Write-Host 'Verified prior desktop before rollback installer'
    Invoke-RouterXInstaller $Current
    [IO.File]::Delete($saved)
}

$handles = [Collections.Generic.List[IO.FileStream]]::new()
$lock = $null
$saved = $null
try {
    if (![Environment]::Is64BitProcess -or $Current.Version -eq $Candidate.Version) {throw 'Distinct releases and a 64-bit host required'}
    if ((Get-Item -LiteralPath $root).Attributes -band [IO.FileAttributes]::ReparsePoint) {throw 'Unexpected install root'}
    $lock = [IO.FileStream]::new("$root\maintenance.lock",'CreateNew','ReadWrite','None',4096,[IO.FileOptions]::DeleteOnClose)
    foreach ($release in $Current,$Candidate) {
        if ($release.Version -notmatch '^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$') {throw 'Invalid version'}
        foreach ($field in 'InstallerHash','AppHash','ServiceHash') {
            if ($release[$field] -isnot [string] -or $release[$field] -notmatch '^[0-9a-f]{64}$') {throw 'Missing digest'}
        }
        if ($release.Installer -notmatch '^[A-Za-z]:\\' -or
            [IO.Path]::GetFullPath($release.Installer) -ne $release.Installer -or
            $release.Installer -notlike '*.exe' -or
            $release.Installer.StartsWith("$root\",[StringComparison]::OrdinalIgnoreCase)) {throw 'Require a local installer outside the installation'}
        $file = Get-Item -LiteralPath $release.Installer
        if ($file.Attributes -band [IO.FileAttributes]::ReparsePoint) {throw 'Untrusted installer path'}
        $handle = [IO.File]::Open($file.FullName,'Open','Read','Read')
        $handles.Add($handle)
        if ((Get-FileHash -InputStream $handle -Algorithm SHA256).Hash -ne $release.InstallerHash) {
            throw 'Installer digest mismatch'
        }
        if (!$lab) {Assert-ReleasePublishers $release $Trust}
    }
    if (Get-Process -Name routerx -ErrorAction SilentlyContinue) {throw 'Close RouterX before maintenance'}
    # Only an interrupted transaction for this pair can authorize recovery.
    $saved=Join-Path $root ("rx-rollback-"+$Current.InstallerHash+"-"+$Candidate.InstallerHash+".exe")
    $pending=@(Get-ChildItem -LiteralPath $root -Force -Filter 'rx-rollback-*.exe')
    if ($Recover) {
        if ($pending.Count -ne 1 -or $pending[0].FullName -ne $saved) {throw 'No matching interrupted upgrade'}
        $running=Get-Service RouterXService -ErrorAction SilentlyContinue
        if ($running -and $running.Status -ne 'Stopped') {
            if ($running.Status -ne 'Running' -or (Get-Content "$root\state\discovery" -Raw) -ne 'idle' -or
                (Get-Content "$root\state\route" -Raw) -ne 'inactive' -or
                (Test-Path "$root\state\endpoint") -or (Test-Path "$root\state\target")) {throw 'Idle service required'}
        }
        Restore-Predecessor
        Write-Host 'Interrupted upgrade restored and verified'
        return
    }
    if ($pending.Count) {throw 'Recover the pending upgrade first'}
    Assert-RouterXInstallation $Current
    [IO.File]::Copy($desktopPath,$saved,$false)
    if ((Get-FileHash -LiteralPath $saved).Hash -ne $Current.AppHash) {throw 'Rollback copy digest mismatch'}
    try {
        Invoke-RouterXInstaller $Candidate
    } catch {
        $reason = $_.Exception.Message
        try {
            Restore-Predecessor
        }
        catch {
            $rollbackReason = $_.Exception.Message
            throw "Upgrade failed ($reason) and prior installation could not be verified after rollback ($rollbackReason)"
        }
        throw "Upgrade failed ($reason). Prior installation restored"
    }
    [IO.File]::Delete($saved)
    Write-Host 'RouterX upgrade verified'
} finally {
    foreach ($handle in $handles) {$handle.Dispose()}
    if ($null -ne $lock) {$lock.Dispose()}
}
