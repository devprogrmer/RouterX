$ErrorActionPreference='Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted') {throw 'Hosted only'}
$desktop=Join-Path $PSScriptRoot '..\..\..\desktop'
. "$desktop/qualify-update.ps1"
. "$desktop/native-package.ps1"
. "$desktop/maintenance-common.ps1"
. "$PSScriptRoot/game-filters.ps1"
. "$PSScriptRoot/windows.ps1"
. "$PSScriptRoot/journal.ps1"
Initialize-NativeApi
$control="$env:RUNNER_TEMP\rx-maintenance"
Initialize-NativeDirectory $control
Initialize-NativeDirectory $control
$journal="$control\state.json"
$root="$control\app"
$desktopPath="$root\routerx.exe"
$servicePath="$root\routerx-service.exe"
$null=New-Item -ItemType Directory -Path $root
Assert-NativeBaseline Install $null
if (!(Get-NativeBoot)) {throw 'No boot inventory'}
Assert-UpdateDenied {& "$PSScriptRoot/native.ps1" -Action Install -Trust @{} -Candidate @{Profile='Standard'}} 'Incompatible Native release'
Write-Host 'NewDev binding compiled, clean WFP and SCM inventory checked, wrong profile denied at entry'
$first=@{Profile='Native';Channel='native-preview';Version='0.0.1';Sequence='1';Platform='windows-x64'
    DriverVersion='0.0.1.1';Revision=('a'*40);Expires='2000000000';App="$control\first";Service="$control\svc"
    CatHash=('1'*64);SysHash=('2'*64);InfHash=('3'*64);InstallerHash=('4'*64);UninstallerHash=('5'*64)}
$second=$first.Clone()
$second.Sequence='2'
$second.Version='0.0.2'
$second.CatHash='6'*64
$second.App="$control\second"
[IO.File]::WriteAllText($first.Service,'fixture')
foreach ($r in $first,$second) {
    [IO.File]::WriteAllText($r.App,$r.Version)
    $r.AppHash=(Get-FileHash $r.App).Hash
    $r.ServiceHash=(Get-FileHash $r.Service).Hash
    $r.UninstallerHash=$r.ServiceHash
}
foreach ($name in 'authority.pub','device.revoked','settings.json') {[IO.File]::WriteAllText("$root\$name",'preserve')}
$profileBefore=Get-NativeProfile
# Only the disposable fixture supplies doubles. Production has no lab switch.
$fixture=@{Boot='one';Driver=$null;Version=$null;Fault='';Calls=0}
function Get-NativeBoot {return $fixture.Boot}
function Get-NativeRegistration {return $fixture.Version}
function Assert-GameFilters($Expected,$Scratch) {if ($Expected) {throw 'Unexpected activation'}}
function Assert-RouterXInstallation($Release) {
    if ($fixture.Version -ne $Release.Version -or (Get-FileHash $desktopPath).Hash -ne $Release.AppHash -or
        (Get-FileHash $servicePath).Hash -ne $Release.ServiceHash) {throw 'Fixture image mismatch'}
}
function Get-NativeDriver($Allowed) {
    if ($fixture.Driver -and $fixture.Driver.Record.CatHash -notin $Allowed.CatHash) {throw 'Unowned Native driver'}
    return $fixture.Driver
}
function Set-NativeDriverStatus($Verb,$Expected) {$fixture.Driver.Status=$Expected}
function Register-NativePrerequisite {
    if ($fixture.Driver.Status -ne 'Running') {throw 'Missing driver dependency'}
}
function Invoke-NativeApi($Record,$Install) {
    $fixture.Calls++
    if ($Install) {$fixture.Driver=@{Record=$Record;Status='Stopped'}} else {$fixture.Driver=$null}
    if ($fixture.Fault -eq 'reboot') {$fixture.Fault='';return $true}
    return $false
}
function Invoke-RouterXInstaller($Release) {
    Copy-Item $Release.App $desktopPath -Force
    if ($fixture.Fault -eq 'partial') {$fixture.Fault='';throw 'Interrupted copy'}
    Copy-Item $Release.Service $servicePath -Force
    Copy-Item $Release.Service "$root\uninstall.exe" -Force
    $fixture.Version=$Release.Version
    if ($fixture.Fault -eq 'setup') {$fixture.Fault='';throw 'Injected setup failure'}
    Assert-RouterXInstallation $Release
}
function Start-Process($FilePath,$ArgumentList,[switch]$Wait,[switch]$PassThru,$WindowStyle) {
    if ($FilePath -ne "$root\uninstall.exe" -or $ArgumentList -ne '/S') {throw 'Unexpected process'}
    [IO.File]::Delete($desktopPath)
    [IO.File]::Delete($servicePath)
    [IO.File]::Delete($FilePath)
    $fixture.Version=$null
    return @{ExitCode=0}
}
$fixture.Fault='partial'
Assert-UpdateDenied {Invoke-NativeChange Install $null $first} 'Native operation failed (Interrupted copy). Prior state verified'
if ((Test-Path $desktopPath) -or $fixture.Driver) {throw 'Partial install residue'}
$fixture.Fault='setup'
Assert-UpdateDenied {Invoke-NativeChange Install $null $first} 'Native operation failed (Injected setup failure). Prior state verified'
if ($fixture.Driver -or $fixture.Version) {throw 'Failed install residue'}
Invoke-NativeChange Install $null $first
$fixture.Driver.Record=$second
Assert-UpdateDenied {Invoke-NativeChange Remove $first $null} 'Unowned Native driver'
$fixture.Driver.Record=$first
Assert-UpdateDenied {Invoke-NativeChange Upgrade $first $first} 'Native downgrade or replay'
Assert-UpdateDenied {Invoke-NativeChange Repair $second $null} 'Native ownership mismatch'
[IO.File]::Delete($servicePath)
Invoke-NativeChange Repair $first $null
Assert-RouterXInstallation $first
$fixture.Fault='setup'
Assert-UpdateDenied {Invoke-NativeChange Upgrade $first $second} 'Native operation failed (Injected setup failure). Prior state verified'
Assert-RouterXInstallation $first
if ($fixture.Driver.Record.CatHash -ne $first.CatHash) {throw 'Wrong rollback driver'}
$fixture.Fault='reboot'
Assert-UpdateDenied {Invoke-NativeChange Upgrade $first $second} 'Native reboot required'
$count=$fixture.Calls
Assert-UpdateDenied {Invoke-NativeChange Recover $first $second} 'Native reboot required'
Assert-UpdateDenied {Invoke-NativeChange Recover $first $first} 'No matching Native transaction'
Assert-UpdateDenied {Invoke-NativeChange Remove $first $null} 'Native recovery required'
if ($fixture.Calls -ne $count) {throw 'Blocked transaction mutated driver'}
$fixture.Boot='two'
Invoke-NativeChange Recover $first $second
Assert-RouterXInstallation $second
# Persist a real write-ahead record from another process and exit before commit.
$child=Join-Path $control 'interrupt.ps1'
@'
param($journal,$source,$digest)
. $source
$state=Read-NativeState
$state.Pending=@{Action='Remove';Target='';Resume=$false;Rollback=$false;Boot='';Profile=$digest}
Save-NativeState $state
exit 19
'@ | Set-Content -LiteralPath $child
& "$PSHOME\pwsh.exe" -NoProfile -File $child $journal "$PSScriptRoot\journal.ps1" $profileBefore
if ($LASTEXITCODE -ne 19) {throw 'Interruption fixture failed'}
$fixture.Driver=$null
Invoke-NativeChange Recover $second $null
if ($fixture.Driver.Status -ne 'Running') {throw 'Interrupted removal not restored'}
Invoke-NativeChange Remove $second $null
Assert-UpdateDenied {Invoke-NativeChange Install $null $first} 'Native downgrade or replay'
$replay=$first.Clone()
$replay.Sequence='3'
Assert-UpdateDenied {Invoke-NativeChange Install $null $replay} 'Native version downgrade'
Invoke-NativeChange Install $null $second
Invoke-NativeChange Remove $second $null
if ((Get-NativeProfile) -ne $profileBefore -or $fixture.Driver -or $fixture.Version -or (Read-NativeState).Pending) {throw 'Invalid terminal state'}
Write-Host 'Native journal passed install failure, repair, rollback, boot fence, interrupted removal, downgrade and retained revocation with simulated driver and NSIS'
exit 0
