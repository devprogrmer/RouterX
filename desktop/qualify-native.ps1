param($Candidate,$Payload,$Uninstaller)
$ErrorActionPreference='Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted') {throw 'Hosted only'}
. "$PSScriptRoot/qualify-update.ps1"
. "$PSScriptRoot/native-package.ps1"
$folder=Join-Path $env:RUNNER_TEMP rx-native
$release=./pack-native.ps1 -Destination $folder -Setup $Candidate.Installer -Payload $Payload -Driver "$env:RUNNER_TEMP\rx-driver" -Uninstaller $Uninstaller -Revision $env:GITHUB_SHA -Version $Candidate.Version -Sequence 2 -Expires ([DateTimeOffset]::UtcNow.AddHours(1).ToUnixTimeSeconds())
foreach ($kind in 'AppHash','ServiceHash','InstallerHash') {
    if ($release[$kind] -cne $Candidate[$kind]) {throw 'Native build differs from Standard'}
}
$update=[Security.Cryptography.RSA]::Create(3072)
$restore=[Security.Cryptography.RSA]::Create(3072)
$locks=[Collections.Generic.List[IO.FileStream]]::new()
try {
    $policy=@{Channel='native-preview';Floor='2';InstallerPublisher=('0'*64)
        update=[Convert]::ToBase64String($update.ExportParameters($false).Modulus)
        recovery=[Convert]::ToBase64String($restore.ExportParameters($false).Modulus)}
    Set-LabSignature $release update $update
    Assert-NativeAuthority $release update $policy
    $prior=$release.Clone()
    Set-LabSignature $prior recovery $restore
    Assert-NativeAuthority $prior recovery $policy
    if ((Get-NativeId $release) -cne (Get-NativeId $prior)) {throw 'Recovery identity changed'}
    $expired=$release.Clone()
    $expired.Expires='1'
    Set-LabSignature $expired update $update
    Assert-UpdateDenied {Assert-NativeAuthority $expired update $policy} 'Expired release'
    Assert-UpdateDenied {Assert-NativeAuthority $release recovery $policy} 'Release signature rejected'
    foreach ($field in 'InfHash','CatHash','SysHash','UninstallerHash','ServiceHash','Revision') {
        $bad=$release.Clone()
        $bad[$field]='0'*$release[$field].Length
        Assert-UpdateDenied {Assert-NativeAuthority $bad update $policy} 'Release signature rejected'
    }
    foreach ($field in 'Profile','Channel','DriverVersion') {
        $bad=$release.Clone()
        $bad[$field]='Standard'
        Assert-UpdateDenied {Assert-NativeAuthority $bad update $policy} 'Incompatible Native release'
    }
    $policy.Floor='3'
    Assert-UpdateDenied {Assert-NativeAuthority $release update $policy} 'Native release revoked'
    $policy.Floor='2'
    Assert-UpdateDenied {Open-NativePackage $release $policy $locks} 'Publisher trust rejected'
    foreach ($stream in $locks) {$stream.Dispose()}
    $locks.Clear()
    $clean=[IO.File]::ReadAllBytes($release.Inf)
    try {
        [IO.File]::AppendAllText($release.Inf,';tamper')
        Assert-UpdateDenied {Open-NativeFiles $release $locks} 'Native digest mismatch (Inf)'
    } finally {
        foreach ($stream in $locks) {$stream.Dispose()}
        $locks.Clear()
        [IO.File]::WriteAllBytes($release.Inf,$clean)
    }
    Write-Host 'Native same-revision inventory, role, profile, ABI, floor, unsigned publisher and altered INF checks passed'
    return $release
} finally {
    foreach ($stream in $locks) {$stream.Dispose()}
    $update.Dispose()
    $restore.Dispose()
}
