param([Parameter(Mandatory)][ValidateSet('updater','distribution-security','upgrade-matrix')][string]$Suite)
$ErrorActionPreference='Stop'
if ($env:RUNNER_ENVIRONMENT -ne 'github-hosted' -or !$IsWindows) {throw 'Hosted Windows only'}
. "$PSScriptRoot/../qualify-update.ps1"
$sign=[Security.Cryptography.RSA]::Create(3072)
$recover=[Security.Cryptography.RSA]::Create(3072)
try {
    $trust=@{Channel='stable';Floor='4'
        update=[Convert]::ToBase64String($sign.ExportParameters($false).Modulus)
        recovery=[Convert]::ToBase64String($recover.ExportParameters($false).Modulus)}
    $prior=@{Channel='stable';Platform='windows-x64';Sequence='4';Version='1.0.0'
        Expires=[DateTimeOffset]::UtcNow.AddMinutes(10).ToUnixTimeSeconds().ToString()
        InstallerHash=('A'*64);AppHash=('B'*64);ServiceHash=('C'*64)}
    $next=$prior.Clone()
    $next.Sequence='5'
    $next.Version='1.0.1'
    $next.InstallerHash='D'*64
    Set-LabSignature $prior recovery $recover
    Set-LabSignature $next update $sign
    Assert-ReleasePair $prior $next $trust
    switch ($Suite) {
        'updater' {
            & "$PSScriptRoot/stage-test.ps1"
            foreach ($field in 'Channel','Platform','Expires') {
                $change=$next.Clone()
                $change[$field]=@{Channel='preview';Platform='windows-arm64';Expires='1'}[$field]
                Set-LabSignature $change update $sign
                $reason=if ($field -eq 'Expires') {'Expired release'} else {'Release target rejected'}
                Assert-UpdateDenied {Assert-ReleasePair $prior $change $trust} $reason
            }
        }
        'distribution-security' {
            foreach ($field in 'InstallerHash','AppHash','ServiceHash') {
                $bad=$next.Clone()
                $bad[$field]='0'*64
                Assert-UpdateDenied {Assert-ReleasePair $prior $bad $trust} 'Release signature rejected'
            }
            Set-LabSignature $next update $recover
            Assert-UpdateDenied {Assert-ReleasePair $prior $next $trust} 'Release signature rejected'
            $trust.recovery=$trust.update
            Assert-UpdateDenied {Assert-ReleasePair $prior $next $trust} 'Invalid update policy'
        }
        'upgrade-matrix' {
            foreach ($version in '1.0.0','0.9.9','2.0.0-rc.1','1.1.0','2.0.0') {
                $change=$next.Clone()
                $change.Version=$version
                Set-LabSignature $change update $sign
                if ($version -in '1.0.0','0.9.9') {
                    Assert-UpdateDenied {Assert-ReleasePair $prior $change $trust} 'Release downgrade or replay'
                } elseif ($version.Contains('-')) {
                    Assert-UpdateDenied {Assert-ReleasePair $prior $change $trust} 'Prerelease on stable channel'
                } else {Assert-ReleasePair $prior $change $trust}
            }
            $trust.Floor='5'
            Assert-UpdateDenied {Assert-ReleasePair $prior $next $trust} 'Release downgrade or replay'
        }
    }
    Write-Host "$Suite passed on ephemeral WIN5 records"
} finally {$sign.Dispose();$recover.Dispose()}
