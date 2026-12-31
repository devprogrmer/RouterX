$ErrorActionPreference='Stop'
if ($env:RUNNER_ENVIRONMENT -ne 'github-hosted' -or $env:GITHUB_ACTIONS -ne 'true'){throw 'Hosted only'}
$vs = & "${env:ProgramFiles(x86)}\Microsoft Visual Studio\Installer\vswhere.exe" -latest -products '*' -requires Microsoft.VisualStudio.Component.VC.Tools.x86.x64 -property installationPath
Import-Module "$vs\Common7\Tools\Microsoft.VisualStudio.DevShell.dll"
Enter-VsDevShell -VsInstallPath $vs -SkipAutomaticLocation -DevCmdArguments '-arch=x64 -host_arch=x64'
$id=[guid]::NewGuid().ToString('N')
$lab=New-Item -Type Directory -Path "$env:ProgramData\RouterX-$id"
$exe="$($lab.FullName)\proof.exe"
cl.exe /nologo /EHsc /W4 "/Fo$env:RUNNER_TEMP\proof.obj" "/Fe$exe" "$PSScriptRoot\personal-proof.cpp" ncrypt.lib crypt32.lib winhttp.lib
if ($LASTEXITCODE) {throw 'Personal CNG probe build failed'}
$name='rx'+$id.Substring(0,12)
$pw=ConvertTo-SecureString ([guid]::NewGuid().ToString('N')+'!aZ4') -AsPlainText -Force
$user=New-LocalUser -Name $name -Password $pw
try {
    $scope="RouterX.Personal.Lab.$id"
    $out="$env:RUNNER_TEMP\other-public.txt"
    $credential=[PSCredential]::new("$env:COMPUTERNAME\$name",$pw)
    $other=Start-Process -FilePath $exe -WorkingDirectory $lab.FullName -Credential $credential -LoadUserProfile -ArgumentList $scope -RedirectStandardOutput $out -PassThru -WindowStyle Hidden
    if (!$other.WaitForExit(30000) -or $other.ExitCode -ne 0){throw "Secondary Windows profile failed $($other.ExitCode)"}
    $other.WaitForExit()
    $first=& $exe $scope
    if ($LASTEXITCODE) {throw "Primary Windows profile failed $LASTEXITCODE"}
    $second=[IO.File]::ReadAllText($out).Trim()
    if ($first -notmatch '^04[0-9a-f]{128}$' -or $second -notmatch '^04[0-9a-f]{128}$' -or $first -eq $second){throw 'Missing or reused Windows user public key'}
    Write-Host 'Y01 user profiles, reopen, proof, tamper rejection and non-exportability passed'
} finally {
    Remove-LocalUser -SID $user.SID
    $pw.Dispose()
}
