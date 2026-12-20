#requires -Version 7.4
#requires -RunAsAdministrator
using namespace System.Security.Cryptography
using namespace System.Security.Cryptography.X509Certificates
[CmdletBinding(DefaultParameterSetName='Prepare')]
param(
    [Parameter(Mandatory,ParameterSetName='Prepare')][string]$Request,
    [Parameter(Mandatory,ParameterSetName='Enroll')][string]$Profile,
    [Parameter(Mandatory,ParameterSetName='Enroll')][ValidatePattern('^[0-9a-fA-F]{64}$')][string]$Sha256,
    [Parameter(Mandatory,ParameterSetName='Revoke')][switch]$Revoke,
    [switch]$HostedFixture,
    [switch]$Lab
)
$ErrorActionPreference='Stop'
if (!$IsWindows -or ![Environment]::Is64BitProcess) {throw '64-bit Windows required'}
if (($Lab -or $HostedFixture) -and ($env:RUNNER_ENVIRONMENT -ne 'github-hosted' -or $env:GITHUB_ACTIONS -ne 'true')) {
    throw 'Software fixture requires disposable hosted Windows'
}
$root=Join-Path $env:ProgramW6432 $(if ($Lab) {'RouterX-Lab'} else {'RouterX'})
$exe=Join-Path $root 'routerx-service.exe'
foreach ($path in $root,$exe) {
    if ([IO.File]::GetAttributes($path) -band [IO.FileAttributes]::ReparsePoint) {throw 'Redirected installation'}
}
$marker=Join-Path $root 'device.revoked'
if ($Revoke) {
    [IO.File]::Open($marker,'CreateNew','Write','None').Dispose()
    return
}
if ([IO.File]::Exists($marker)) {throw 'Device disabled'}
$provider=[CngProvider]::new('Microsoft Platform Crypto Provider')
if ($HostedFixture) {$provider=[CngProvider]::MicrosoftSoftwareKeyStorageProvider}
$name='RouterX.Device.v1'
$machine=[CngKeyOpenOptions]::MachineKey
if ([CngKey]::Exists($name,$provider,$machine)) {
    $key=[CngKey]::Open($name,$provider,$machine)
} else {
    if (!$Request -or (Test-Path -LiteralPath "$root\device")) {throw 'Expected existing device key'}
    $options=[CngKeyCreationParameters]::new()
    $options.Provider=$provider
    $options.KeyCreationOptions=[CngKeyCreationOptions]::MachineKey
    $options.KeyUsage=[CngKeyUsages]::Signing
    $options.ExportPolicy=[CngExportPolicies]::None
    $key=[CngKey]::Create([CngAlgorithm]::ECDsaP256,$name,$options)
}
try {
    if ($key.ExportPolicy -ne [CngExportPolicies]::None -or $key.KeyUsage -ne [CngKeyUsages]::Signing -or
        $key.KeySize -ne 256 -or $key.AlgorithmGroup -ne [CngAlgorithmGroup]::ECDsa) {throw 'Unexpected key policy'}
    # DACL_SECURITY_INFORMATION. Only SYSTEM and elevated administrators.
    $acl=[Security.AccessControl.RawSecurityDescriptor]::new('D:P(A;;GA;;;SY)(A;;GA;;;BA)')
    $bytes=[byte[]]::new($acl.BinaryLength)
    $acl.GetBinaryForm($bytes,0)
    $key.SetProperty([CngProperty]::new('Security Descr',$bytes,[Enum]::ToObject([CngPropertyOptions],4)))
    $ecdsa=[ECDsaCng]::new($key)
    try {
        if ($Request) {
            $csr=[CertificateRequest]::new('CN=RouterX Device',$ecdsa,[HashAlgorithmName]::SHA256)
            $output=[IO.File]::Open($Request,'CreateNew','Write','None')
            try {
                $der=$csr.CreateSigningRequest()
                $output.Write($der,0,$der.Length)
            } finally {$output.Dispose()}
            return
        }
        $public=$ecdsa.ExportSubjectPublicKeyInfo()
    } finally {$ecdsa.Dispose()}
} finally {$key.Dispose()}

# Authenticate the exact bytes before parsing. The pin must be obtained
# independently from the authenticated operator, never from this file.
$inputFile=[IO.File]::OpenRead($Profile)
try {
    if ($inputFile.Length -lt 1 -or $inputFile.Length -gt 65536) {throw 'Invalid profile size'}
    $raw=[byte[]]::new($inputFile.Length)
    $inputFile.ReadExactly($raw,0,$raw.Length)
} finally {$inputFile.Dispose()}
if ([Convert]::ToHexString([SHA256]::HashData($raw)) -ne $Sha256) {throw 'Profile pin mismatch'}
$data=[Text.UTF8Encoding]::new($false,$true).GetString($raw) | ConvertFrom-Json -AsHashtable -Depth 3
$fields='leaf.der','issuer.der','trust.der','authority.pub','library.pub'
if ($data.Count -ne 6 -or $data.Expires -isnot [long]) {throw 'Invalid device envelope'}
$now=[DateTimeOffset]::UtcNow.ToUnixTimeSeconds()
if ($data.Expires -le $now -or $data.Expires -gt $now+86700) {throw 'Profile expired or outside enrollment window'}
$stage=Join-Path $root 'device.pending'
$target=Join-Path $root 'device'
if (Test-Path -LiteralPath $target) {throw 'Device already enrolled'}
New-Item -ItemType Directory -Path $stage -ErrorAction Stop | Out-Null
try {
    foreach ($field in $fields) {
        if ($data[$field] -isnot [string]) {throw 'Missing device field'}
        $value=[Convert]::FromBase64String($data[$field])
        if (!$value.Length -or $value.Length -gt 8192 -or [Convert]::ToBase64String($value) -cne $data[$field]) {
            throw 'Invalid device field'
        }
        [IO.File]::WriteAllBytes((Join-Path $stage $field),$value)
    }
    [IO.File]::WriteAllBytes("$stage\spki.der",$public)
    [IO.File]::WriteAllText("$stage\provider",$(if ($HostedFixture) {'software'} else {'tpm'}))
    & $exe --verify-device
    if ($LASTEXITCODE) {throw 'Invalid certificate, issuer or device key'}
    foreach ($pin in 'authority.pub','library.pub') {
        $existing=Join-Path $root $pin
        if ((Test-Path -LiteralPath $existing) -and
            (Get-FileHash -LiteralPath $existing).Hash -ne (Get-FileHash -LiteralPath "$stage\$pin").Hash) {
            throw 'Installed trust pin conflict'
        }
    }
    if (!(Test-Path -LiteralPath "$root\authority.pub")) {
        [IO.File]::Copy("$stage\authority.pub","$root\authority.pub",$false)
    }
    [IO.Directory]::Move($stage,$target)
} finally {
    if ([IO.Directory]::Exists($stage)) {
        foreach ($file in ($fields+@('spki.der','provider'))) {[IO.File]::Delete((Join-Path $stage $file))}
        [IO.Directory]::Delete($stage)
    }
}
