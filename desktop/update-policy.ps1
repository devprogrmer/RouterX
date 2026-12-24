# WIN5 operator policy. Trust is supplied independently, never from the package.
function Get-ReleaseMessage([hashtable]$Release,[string]$Role) {
    $fields=@('routerx-release-v1',$Role)
    $names=@('Channel','Platform','Version','Sequence','Expires','InstallerHash','AppHash','ServiceHash')
    if ($Release.Channel -cin 'native-preview','native-stable') {
        $fields[0]='routerx-native-v1'
        $names+=@('Profile','Revision','DriverVersion','InfHash','SysHash','CatHash','UninstallerHash')
    }
    foreach ($field in $names) {
        $value=$Release[$field]
        if ($value -isnot [string] -or $value -cnotmatch '\A[A-Za-z0-9.-]{1,128}\z') {throw "Invalid release field $field"}
        $fields+=$value
    }
    return ($fields -join '|')
}

function Assert-ReleaseSignature([hashtable]$Release,[string]$Role,[hashtable]$Policy) {
    $message=Get-ReleaseMessage $Release $Role
    $key=[Security.Cryptography.RSA]::Create()
    try {
        $parameters=[Security.Cryptography.RSAParameters]::new()
        $parameters.Modulus=[Convert]::FromBase64String($Policy[$Role])
        if ($parameters.Modulus[0] -eq 0 -or [Convert]::ToBase64String($parameters.Modulus) -cne $Policy[$Role]) {
            throw 'Invalid authority encoding'
        }
        $parameters.Exponent=[byte[]](1,0,1)
        $key.ImportParameters($parameters)
        if ($key.KeySize -lt 3072 -or !$key.VerifyData([Text.Encoding]::ASCII.GetBytes($message),
            [Convert]::FromBase64String($Release.Signature),[Security.Cryptography.HashAlgorithmName]::SHA256,
            [Security.Cryptography.RSASignaturePadding]::Pss)) {throw 'Release signature rejected'}
    } finally { $key.Dispose() }
    if ($Release.Channel -cne $Policy.Channel -or $Release.Platform -cne 'windows-x64') {throw 'Release target rejected'}
    if ($Release.Expires -cnotmatch '\A[1-9][0-9]{0,17}\z' -or
        [long]$Release.Expires -le [DateTimeOffset]::UtcNow.ToUnixTimeSeconds()) {throw 'Expired release'}
    if ($Release.Sequence -cnotmatch '\A[1-9][0-9]{0,17}\z') {throw 'Invalid release sequence'}
    if ($Release.Version -cnotmatch '\A[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?\z' -or
        ([semver]$Release.Version).ToString() -cne $Release.Version) {throw 'Invalid version'}
}

function Assert-ReleasePair([hashtable]$Prior,[hashtable]$Next,[hashtable]$Policy) {
    if (!$IsWindows -or $Policy.Channel -isnot [string] -or $Policy.Channel -cnotin 'stable','preview','hosted-lab' -or
        $Policy.Floor -isnot [string] -or $Policy.update -isnot [string] -or $Policy.recovery -isnot [string] -or
        $Policy.Floor -cnotmatch '\A[1-9][0-9]{0,17}\z' -or
        $Policy.update -ceq $Policy.recovery -or
        [Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString() -ne 'X64') {throw 'Invalid update policy'}
    Assert-ReleaseSignature $Prior recovery $Policy
    Assert-ReleaseSignature $Next update $Policy
    if ([long]$Prior.Sequence -lt [long]$Policy.Floor -or [long]$Next.Sequence -le [long]$Prior.Sequence -or
        [semver]$Next.Version -le [semver]$Prior.Version) {throw 'Release downgrade or replay'}
    if ($Policy.Channel -ceq 'stable' -and $Next.Version.Contains('-')) {throw 'Prerelease on stable channel'}
}

function Assert-ReleasePublishers([hashtable]$Record,[hashtable]$Policy) {
    # Require copies of the final bundled images, including bundler changes.
    # The installer is also verified under a read lock immediately before use.
    foreach ($kind in 'Installer','App','Service') {
        $path=$Record[$kind]
        if ($path -isnot [string] -or $path -notmatch '\A[A-Za-z]:\\' -or
            ([IO.File]::GetAttributes($path) -band [IO.FileAttributes]::ReparsePoint)) {throw 'Missing local publisher evidence'}
        $handle=[IO.File]::Open($path,'Open','Read','Read')
        try {
            if ((Get-FileHash -InputStream $handle -Algorithm SHA256).Hash -ne $Record[$kind+'Hash']) {
                throw 'Publisher evidence digest mismatch'
            }
            Assert-RouterXPublisher $path $Policy[$kind+'Publisher']
        } finally {$handle.Dispose()}
    }
}

function Assert-RouterXPublisher([string]$File,[string]$Pin) {
    $signature=Get-AuthenticodeSignature -LiteralPath $File -ErrorAction Stop
    if ($Pin -notmatch '\A[0-9a-f]{64}\z' -or $signature.Status -ne 'Valid' -or
        $signature.SignatureType -ne 'Authenticode' -or !$signature.SignerCertificate -or
        $signature.SignerCertificate.GetCertHashString([Security.Cryptography.HashAlgorithmName]::SHA256) -ne $Pin) {
        throw 'Publisher trust rejected'
    }
}
