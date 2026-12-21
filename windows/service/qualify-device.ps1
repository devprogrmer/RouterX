# Hosted fixture only. Issue against the disposable client CA in RUNNER_TEMP.
param([switch]$Lab,[switch]$Reenroll)
$ErrorActionPreference='Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted') {throw 'Hosted only'}
$dir=Join-Path $env:ProgramW6432 $(if ($Lab) {'RouterX-Lab'} else {'RouterX'})
$pki=Join-Path $env:RUNNER_TEMP $(if ($Lab) {'rx-windows'} else {'rx-installer'})
$tool=Join-Path $PSScriptRoot 'Device.ps1'
$params=@{Lab=$Lab;HostedFixture=$true}
& $tool @params -Request "$pki\device.csr"
& openssl x509 -req -inform DER -in "$pki\device.csr" -CA "$pki\client.crt" -CAkey "$pki\client.key" -CAcreateserial -days 1 -extfile "$pki\client\ext" -outform DER -out "$pki\device.der"
if ($LASTEXITCODE) {throw 'Client issuance failed'}
function Read-PublicField([string]$Path) {
    [Convert]::ToBase64String([IO.File]::ReadAllBytes($Path))
}
$envelope=@{
    Expires=[DateTimeOffset]::UtcNow.ToUnixTimeSeconds()+3600
    'leaf.der'=Read-PublicField "$pki\device.der"
    'issuer.der'=Read-PublicField "$pki\server\trust.der"
    'trust.der'=Read-PublicField "$pki\client\trust.der"
    'authority.pub'=Read-PublicField "$dir\authority.pub"
    'library.pub'=Read-PublicField "$dir\authority.pub"
}
$file="$pki\device.json"
foreach ($case in 'pin','expired','wrong-key','wrong-issuer','valid') {
    $item=$envelope.Clone()
    if ($case -eq 'expired') {$item.Expires=1}
    if ($case -eq 'wrong-key') {$item['leaf.der']=Read-PublicField "$pki\unrelated\leaf.der"}
    if ($case -eq 'wrong-issuer') {$item['issuer.der']=$item['trust.der']}
    $item | ConvertTo-Json -Compress | Set-Content -LiteralPath $file -Encoding utf8NoBOM
    $pin=(Get-FileHash -LiteralPath $file).Hash
    if ($case -eq 'pin') {$pin='0'*64}
    try {
        & $tool @params -Profile $file -Sha256 $pin
        if ($case -ne 'valid') {throw 'Invalid enrollment accepted'}
    } catch {
        $expected=switch ($case) {
            'pin' {'Profile pin mismatch'}
            'expired' {'Profile expired or outside enrollment window'}
            default {'Invalid certificate, issuer or device key'}
        }
        if ($case -eq 'valid' -or $_.Exception.Message -ne $expected -or (Test-Path "$dir\device")) {throw}
    }
}
if ($Reenroll) {
    if (!$Lab -or !(Test-Path "$dir\client\game.grant" -PathType Leaf)) {
        throw 'Expected existing lab grant during re-enrollment'
    }
} else {
    New-Item -ItemType Directory -Path "$dir\client" | Out-Null
}
if (Test-Path "$dir\client\key.der","$dir\client\key.pem" | Where-Object {$_}) {throw 'Plaintext client key found'}
Write-Host 'CNG software fixture enrolled. Rejected wrong pin, expiry, unrelated leaf and wrong issuer.'
