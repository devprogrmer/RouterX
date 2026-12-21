# Disposable runner only. The parent supplies independent hashes, never paths
# or commands from the pending record. No production signing or trust override.
param(
    [Parameter(Mandatory)][ValidateSet('Interrupt','Recover')][string]$Action,
    [Parameter(Mandatory)][ValidatePattern('^[0-9A-F]{64}$')][string]$InstallerHash,
    [Parameter(Mandatory)][ValidatePattern('^[0-9A-F]{64}$')][string]$AppHash,
    [Parameter(Mandatory)][ValidatePattern('^[0-9A-F]{64}$')][string]$ServiceHash
)
$ErrorActionPreference='Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted' -or
    !$IsWindows -or ![Environment]::Is64BitProcess) {throw 'Hosted Windows x64 only'}
. "$PSScriptRoot\..\driver-free.ps1"
$root=Join-Path $env:ProgramFiles RouterX
$lab=Join-Path $env:RUNNER_TEMP rx-msi
$pending="$lab\handoff.pending"
$saved="$lab\predecessor.exe"
$record="WIN5-v1|$InstallerHash|$AppHash|$ServiceHash"
$release=@{AppHash=$AppHash;ServiceHash=$ServiceHash}

function Assert-HandoffSource {
    Assert-DriverFreeInstall 'handoff predecessor' $release
    if (!(Test-Path -LiteralPath "$root\uninstall.exe" -PathType Leaf) -or
        (Get-Content -LiteralPath "$root\preserve-ci" -Raw).Trim() -cne 'preserved') {
        throw 'Predecessor configuration or uninstaller missing'
    }
}

function Get-HandoffOwners {
    foreach ($base in 'HKLM:\SOFTWARE','HKLM:\SOFTWARE\WOW6432Node') {
        foreach ($key in Get-ChildItem -LiteralPath "$base\Microsoft\Windows\CurrentVersion\Uninstall") {
            if ($key.PSChildName -eq 'RouterX' -or $key.GetValue('DisplayName') -eq 'RouterX') {
                $key.PSChildName
            }
        }
    }
}

# Serialize recovery attempts and hold the exact installer open through setup.
$lock=[IO.File]::Open("$lab\handoff.lock",'OpenOrCreate','ReadWrite','None')
try {
    if ($Action -eq 'Interrupt') {
        Assert-HandoffSource
        if ((@(Get-HandoffOwners) -join ',') -ne 'RouterX') {throw 'Expected one NSIS owner'}
        [IO.File]::Copy("$env:RUNNER_TEMP\rx-prior\baseline.exe",$saved,$false)
    } else {
        if (![IO.File]::Exists($pending)) {exit 75}
        if ([IO.File]::ReadAllText($pending) -cne $record) {exit 76}
        if (@(Get-HandoffOwners).Count -or (Get-Service RouterXService -ErrorAction SilentlyContinue) -or
            (Test-Path "$root\routerx.exe") -or (Test-Path "$root\routerx-service.exe") -or
            (Test-Path "$root\uninstall.exe")) {exit 77}
    }
    foreach ($path in $lab,$saved,$root,"$root\preserve-ci") {
        if ([IO.File]::GetAttributes($path) -band [IO.FileAttributes]::ReparsePoint) {throw 'Unexpected handoff link'}
    }
    if ((Get-Content -LiteralPath "$root\preserve-ci" -Raw).Trim() -cne 'preserved') {throw 'Configuration changed'}
    $handle=[IO.File]::Open($saved,'Open','Read','Read')
    try {
        if ((Get-FileHash -InputStream $handle -Algorithm SHA256).Hash -cne $InstallerHash) {exit 78}
        if ($Action -eq 'Interrupt') {
            $stream=[IO.File]::Open($pending,'CreateNew','Write','None')
            try {
                $bytes=[Text.Encoding]::ASCII.GetBytes($record)
                $stream.Write($bytes,0,$bytes.Length)
                $stream.Flush($true)
            } finally {$stream.Dispose()}
            $remove=Start-Process "$root\uninstall.exe" -ArgumentList '/S' -Wait -PassThru -WindowStyle Hidden
            if ($remove.ExitCode) {throw 'NSIS removal failed'}
            # Exit without unwinding the script, before invoking Windows Installer.
            [Environment]::Exit(74)
        }
        $setup=Start-Process $saved -ArgumentList '/S' -Wait -PassThru -WindowStyle Hidden
        if ($setup.ExitCode) {throw 'NSIS restoration failed'}
        Assert-HandoffSource
        if ((@(Get-HandoffOwners) -join ',') -ne 'RouterX') {throw 'NSIS ownership not restored'}
        [IO.File]::Delete($pending)
    } finally {$handle.Dispose()}
} finally {$lock.Dispose()}
