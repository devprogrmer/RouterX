#Requires -Version 7.2
# Run on the protected release host with an externally managed RSA handle.
# Returns the detached signature only. No private key export or key discovery.
[CmdletBinding()]
param(
    [Parameter(Mandatory)][hashtable]$Record,
    [Parameter(Mandatory)][ValidateSet('update','recovery')][string]$Role,
    [Parameter(Mandatory)][Security.Cryptography.RSA]$Signer,
    [Parameter(Mandatory)][hashtable]$Trust
)
$ErrorActionPreference='Stop'
. "$PSScriptRoot/update-policy.ps1"
if ($Role -cnotin 'update','recovery' -or $Trust.update -ceq $Trust.recovery -or
    $Record.Channel -cne $Trust.Channel -or $Record.Platform -cne 'windows-x64') {throw 'Wrong signing policy'}
if ($Trust.Channel -ceq 'hosted-lab') {
    if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted') {throw 'Hosted lab only'}
} elseif ($Trust.Channel -cin 'native-preview','native-stable') {
    . "$PSScriptRoot/native-package.ps1"
    $locks=[Collections.Generic.List[IO.FileStream]]::new()
    try {Open-NativePackage $Record $Trust $locks} finally {foreach ($stream in $locks) {$stream.Dispose()}}
} else {
    if ($Trust.Channel -cnotin 'preview','stable') {throw 'Unknown release channel'}
    Assert-ReleasePublishers $Record $Trust
}
$bytes=[Text.Encoding]::ASCII.GetBytes((Get-ReleaseMessage $Record $Role))
$signed=$Record.Clone()
$signed.Signature=[Convert]::ToBase64String($Signer.SignData($bytes,
    [Security.Cryptography.HashAlgorithmName]::SHA256,[Security.Cryptography.RSASignaturePadding]::Pss))
Assert-ReleaseSignature $signed $Role $Trust
return $signed.Signature
