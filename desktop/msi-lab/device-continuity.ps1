using namespace System.Security.Cryptography
using namespace System.Security.Cryptography.X509Certificates

# Disposable Windows job only. Keep identifiers, pins and proofs in memory.
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted' -or
    !$IsWindows -or ![Environment]::Is64BitProcess) {throw 'Hosted Windows x64 only'}

function Open-MigrationKey {
    # Never create or repair a missing key during a continuity check.
    return [CngKey]::Open('RouterX.Device.v1',[CngProvider]::MicrosoftSoftwareKeyStorageProvider,
        [CngKeyOpenOptions]::MachineKey)
}

function Get-MigrationIdentity([string]$Root) {
    $files=@{}
    foreach ($name in 'authority.pub','device\authority.pub','device\library.pub','device\leaf.der',
        'device\issuer.der','device\trust.der','device\spki.der','device\provider','fixture.exe') {
        $files[$name]=(Get-FileHash -LiteralPath "$Root\$name" -Algorithm SHA256).Hash
    }
    $key=Open-MigrationKey
    try {
        if (!$key.UniqueName -or [IO.File]::ReadAllText("$Root\device\provider") -cne 'software') {
            throw 'Missing synthetic device identity'
        }
        return @{Files=$files; KeyName=$key.UniqueName; Leaf=[IO.File]::ReadAllBytes("$Root\device\leaf.der")}
    } finally {$key.Dispose()}
}

function Assert-MigrationIdentity([string]$Root,[hashtable]$Identity,[string]$Stage,[switch]$Revoked) {
    foreach ($path in $Root,"$Root\device","$Root\client") {
        $attributes=[IO.File]::GetAttributes($path)
        if (($attributes -band [IO.FileAttributes]::ReparsePoint) -or
            !($attributes -band [IO.FileAttributes]::Directory)) {throw "Invalid device directory at $Stage"}
    }
    $marker="$Root\device.revoked"
    if ($Revoked) {
        $item=Get-Item -LiteralPath $marker -Force -ErrorAction Stop
        if ($item.PSIsContainer -or $item.Length -ne 0 -or
            ($item.Attributes -band [IO.FileAttributes]::ReparsePoint)) {throw "Invalid revocation marker at $Stage"}
    } elseif (Test-Path -LiteralPath $marker) {throw "Unexpected revocation at $Stage"}
    if (@(Get-ChildItem -LiteralPath "$Root\device" -Force).Count -ne 7 -or
        (Test-Path -LiteralPath "$Root\device.pending") -or
        (Test-Path -LiteralPath "$Root\client\key.der") -or (Test-Path -LiteralPath "$Root\client\key.pem")) {
        throw "Unexpected enrollment state at $Stage"
    }
    foreach ($name in $Identity.Files.Keys) {
        $path="$Root\$name"
        if (([IO.File]::GetAttributes($path) -band [IO.FileAttributes]::ReparsePoint) -or
            (Get-FileHash -LiteralPath $path -Algorithm SHA256).Hash -cne $Identity.Files[$name]) {
            throw "Migrated profile or fixture changed at $Stage"
        }
    }
    $key=Open-MigrationKey
    try {
        if ($key.UniqueName -cne $Identity.KeyName -or !$key.IsMachineKey -or
            $key.ExportPolicy -ne [CngExportPolicies]::None -or $key.KeyUsage -ne [CngKeyUsages]::Signing -or
            $key.KeySize -ne 256 -or $key.AlgorithmGroup -ne [CngAlgorithmGroup]::ECDsa) {
            throw "Machine key or signing policy changed at $Stage"
        }
        # Check retention without requesting a signature from a revoked device.
        if ($Revoked) {return}
        $signer=[ECDsaCng]::new($key)
        $leaf=[X509Certificate2]::new($Identity.Leaf)
        $verifier=[ECDsaCertificateExtensions]::GetECDsaPublicKey($leaf)
        try {
            $challenge=[RandomNumberGenerator]::GetBytes(32)
            $signature=$signer.SignData($challenge,[HashAlgorithmName]::SHA256)
            if (!$verifier.VerifyData($challenge,$signature,[HashAlgorithmName]::SHA256)) {
                throw "Original certificate rejected device proof at $Stage"
            }
        } finally {
            $verifier.Dispose()
            $leaf.Dispose()
            $signer.Dispose()
        }
    } finally {$key.Dispose()}
    Write-Host "WIN5 original CNG key, certificate and configuration verified at $Stage"
}

function Test-MigratedDeviceRoute([string]$Root,[hashtable]$Identity) {
    # The current service checks device::active and the grant before offering
    # consent. Never transfer a listener, an approval or a grant to the next install.
    $pki=Join-Path $env:RUNNER_TEMP 'rx-installer'
    foreach ($file in 'server','route.signed','client\game.grant','state\endpoint','state\target') {
        if (Test-Path -LiteralPath "$Root\$file") {throw 'Unexpected prior game or relay state'}
    }
    Move-Item -LiteralPath "$pki\server" -Destination "$Root\server"
    try {
        $game=Start-Process "$Root\fixture.exe" -ArgumentList @(('"'+$Root+'"'),'disconnect') -WindowStyle Hidden -PassThru
        try {
            for ($i=0; $i -lt 50; $i++) {
                if ($game.HasExited -or (Test-Path "$Root\state\endpoint")) {throw 'Unexpected game or endpoint state'}
                if ((Get-Content "$Root\state\route" -Raw -ErrorAction SilentlyContinue) -eq 'available' -and
                    (Get-Content "$Root\state\discovery" -Raw -ErrorAction SilentlyContinue) -eq "detected $($game.Id)") {break}
                Start-Sleep -Milliseconds 200
            }
            if ($i -eq 50) {throw 'MSI service did not accept the enrolled fixture'}
            Assert-GameFilters $false
            Assert-MigrationIdentity $Root $Identity 'MSI route available before consent'
            # Keep the same game and signed grant live. Removing the public
            # relay trust must retire the offer without enabling an endpoint.
            $trust="$Root\device\trust.der"
            $held="$Root\withheld-trust.der"
            [IO.File]::Move($trust,$held)
            try {
                for ($i=0; $i -lt 40; $i++) {
                    if ($game.HasExited -or (Test-Path "$Root\state\endpoint")) {throw 'Lost negative control'}
                    if ((Get-Content "$Root\state\route" -Raw -ErrorAction SilentlyContinue) -eq 'inactive' -and
                        !(Test-Path "$Root\state\target")) {break}
                    Start-Sleep -Milliseconds 200
                }
                if ($i -eq 40) {throw 'Missing relay trust left the route available'}
            } finally {[IO.File]::Move($held,$trust)}
            for ($i=0; $i -lt 40; $i++) {
                if ($game.HasExited -or (Test-Path "$Root\state\endpoint")) {throw 'Unexpected consent on profile restoration'}
                if ((Get-Content "$Root\state\route" -Raw -ErrorAction SilentlyContinue) -eq 'available') {break}
                Start-Sleep -Milliseconds 200
            }
            if ($i -eq 40) {throw 'Restored profile did not restore the consent offer'}
            Write-Host 'WIN5 MSI withdrew the offer on missing trust and restored it only after profile recovery'
        } finally {
            if (!$game.HasExited) {$game.Kill()}
            if (!$game.WaitForExit(5000)) {throw 'Fixture did not stop'}
            $game.Dispose()
        }
    } finally {Move-Item -LiteralPath "$Root\server" -Destination "$pki\server"}
    for ($i=0; $i -lt 50; $i++) {
        if ((Get-Content "$Root\state\route" -Raw -ErrorAction SilentlyContinue) -eq 'inactive' -and
            !(Test-Path "$Root\state\target") -and !(Test-Path "$Root\state\endpoint")) {break}
        Start-Sleep -Milliseconds 200
    }
    if ($i -eq 50) {throw 'MSI consent state survived game exit'}
    Move-Item -LiteralPath "$Root\route.signed","$Root\client\game.grant" -Destination "$env:RUNNER_TEMP\rx-msi"
    Write-Host 'WIN5 MSI recognized the enrolled game without consent, then retired its route'
}
