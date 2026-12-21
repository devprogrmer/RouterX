# Dot-sourced by the disposable Windows NSIS suite. Private keys never leave memory.
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted') {throw 'Hosted only'}
. "$PSScriptRoot/update-policy.ps1"
function Set-LabSignature([hashtable]$Record,[string]$Role,[Security.Cryptography.RSA]$Signer) {
    $bytes=[Text.Encoding]::ASCII.GetBytes((Get-ReleaseMessage $Record $Role))
    $Record.Signature=[Convert]::ToBase64String($Signer.SignData($bytes,
        [Security.Cryptography.HashAlgorithmName]::SHA256,[Security.Cryptography.RSASignaturePadding]::Pss))
}
function Assert-UpdateDenied([scriptblock]$Operation,[string]$Reason) {
    try { & $Operation } catch {
        if ($_.Exception.Message -cne $Reason) {throw}
        return
    }
    throw "Expected update rejection: $Reason"
}
function Test-UpdatePolicy {
    Assert-ReleasePair $old $new $policy
    $retired=[Security.Cryptography.RSA]::Create(3072)
    try {
        $previous=$policy.Clone()
        $previous.update=[Convert]::ToBase64String($retired.ExportParameters($false).Modulus)
        $stale=$new.Clone()
        Set-LabSignature $stale update $retired
        Assert-ReleasePair $old $stale $previous
        Assert-UpdateDenied {Assert-ReleasePair $old $stale $policy} 'Release signature rejected'
        Assert-UpdateDenied {Assert-ReleasePair $old $new $previous} 'Release signature rejected'
    } finally {$retired.Dispose()}
    $edited=$new.Clone()
    $edited.AppHash='0'*64
    Assert-UpdateDenied {./upgrade.ps1 -Current $old -Candidate $edited -Trust $policy} 'Release signature rejected'
    Set-LabSignature $edited update $recoverySigner
    Assert-UpdateDenied {Assert-ReleasePair $old $edited $policy} 'Release signature rejected'
    foreach ($field in 'Channel','Platform','Sequence','Version','Expires') {
        $edited=$new.Clone()
        $reason='Release target rejected'
        switch ($field) {
            Channel {$edited.Channel='stable'}
            Platform {$edited.Platform='windows-arm64'}
            Sequence {$edited.Sequence=$old.Sequence; $reason='Release downgrade or replay'}
            Version {$edited.Version='0.0.0-rc.1'; $reason='Release downgrade or replay'}
            Expires {$edited.Expires='1'; $reason='Expired release'}
        }
        Set-LabSignature $edited update $updateSigner
        Assert-UpdateDenied {./upgrade.ps1 -Current $old -Candidate $edited -Trust $policy} $reason
    }
    $raised=$policy.Clone()
    $raised.Floor='2'
    Assert-UpdateDenied {Assert-ReleasePair $old $new $raised} 'Release downgrade or replay'
    foreach ($file in $new.Installer,"$prior\candidate\routerx.exe","$prior\candidate\routerx-service.exe") {
        Assert-UpdateDenied {Assert-RouterXPublisher $file ('0'*64)} 'Publisher trust rejected'
    }
    Write-Host 'WIN5 rotation, retired and wrong-role keys, tamper, platform, channel, expiry, downgrade and floor checks passed'
    Write-Host 'Installer, desktop and service individually denied production publisher trust'
}

function Test-InterruptedUpgrade {
    # Only public records and verification keys cross the child process boundary.
    $inputFile=Join-Path $env:RUNNER_TEMP 'rx-upgrade-public.json'
    @{Current=$old;Candidate=$new;Trust=$policy} | ConvertTo-Json -Depth 5 | Set-Content -LiteralPath $inputFile
    try {
        & "$PSHOME\pwsh.exe" -NoProfile -NonInteractive -File "$PSScriptRoot/interrupt-upgrade.ps1"
        if ($LASTEXITCODE -ne 73) {throw 'Interrupted updater did not reach the post-install boundary'}
    } finally {Remove-Item -LiteralPath $inputFile}
    Assert-DriverFreeInstall 'interrupted candidate' $new
    Assert-UpdateDenied {./upgrade.ps1 -Current $old -Candidate $new -Trust $policy} 'Recover the pending upgrade first'
    $backup=@(Get-ChildItem -LiteralPath $dir -Filter 'rx-rollback-*.exe')
    if ($backup.Count -ne 1) {throw 'Expected one durable rollback copy'}
    $bytes=[IO.File]::ReadAllBytes($backup[0].FullName)
    try {
        [IO.File]::WriteAllText($backup[0].FullName,'damaged')
        Assert-UpdateDenied {./upgrade.ps1 -Current $old -Candidate $new -Trust $policy -Recover} 'Rollback copy changed'
    } finally {[IO.File]::WriteAllBytes($backup[0].FullName,$bytes)}
    ./upgrade.ps1 -Current $old -Candidate $new -Trust $policy -Recover
    Assert-DriverFreeInstall 'interrupted recovery' $old
    Assert-UpdateDenied {./upgrade.ps1 -Current $old -Candidate $new -Trust $policy -Recover} 'No matching interrupted upgrade'
    Write-Host 'WIN5 terminated updater restored predecessor, rejected damaged backup and replay'
}
