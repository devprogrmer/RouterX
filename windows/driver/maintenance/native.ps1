#Requires -Version 7.4
#Requires -RunAsAdministrator
[CmdletBinding()]
param([Parameter(Mandatory)][ValidateSet('Install','Upgrade','Repair','Remove','Recover',IgnoreCase=$false)][string]$Action,
      [Parameter(Mandatory)][hashtable]$Trust,[hashtable]$Current,[hashtable]$Candidate)
$ErrorActionPreference='Stop'
if (!$IsWindows -or ![Environment]::Is64BitProcess -or [Environment]::OSVersion.Version.Build -lt 19041 -or
    [Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString() -ne 'X64') {throw 'Native Windows x64 required'}
$desktop=Join-Path $PSScriptRoot '..\..\..\desktop'
. "$desktop/update-policy.ps1"
. "$desktop/native-package.ps1"
. "$desktop/maintenance-common.ps1"
. "$PSScriptRoot/game-filters.ps1"
. "$PSScriptRoot/journal.ps1"
. "$PSScriptRoot/windows.ps1"
$lab=$false
$base=[Environment]::GetFolderPath('ProgramFiles')
$root=Join-Path $base RouterX
$desktopPath="$root\routerx.exe"
$servicePath="$root\routerx-service.exe"
$control=Join-Path $base RouterX.Native
$journal="$control\state.json"
$locks=[Collections.Generic.List[IO.FileStream]]::new()
try {
    if (!$Current -and !$Candidate) {throw 'Missing Native release'}
    if ($Current) {
        Assert-NativeAuthority $Current recovery $Trust
        Open-NativePackage $Current $Trust $locks
    }
    if ($Candidate) {
        Assert-NativeAuthority $Candidate update $Trust
        Open-NativePackage $Candidate $Trust $locks
    }
    Initialize-NativeApi
    $dir=[IO.Directory]::CreateDirectory($control)
    if ($dir.Attributes -band [IO.FileAttributes]::ReparsePoint) {throw 'Linked maintenance directory'}
    $locks.Add([IO.FileStream]::new("$control\maintenance.lock",'CreateNew','ReadWrite','None',4096,[IO.FileOptions]::DeleteOnClose))
    if (Get-ChildItem -LiteralPath $root -Filter 'rx-rollback-*.exe' -ErrorAction SilentlyContinue) {throw 'Standard recovery pending'}
    Invoke-NativeChange $Action $Current $Candidate
} finally {
    foreach ($stream in $locks) {$stream.Dispose()}
}
