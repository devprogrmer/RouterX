#Requires -Version 7.4
# Assemble from one clean build. Reassemble after final signing before authorization.
param([Parameter(Mandatory)][string]$Destination,[Parameter(Mandatory)][string]$Setup,
      [Parameter(Mandatory)][string]$Payload,[Parameter(Mandatory)][string]$Driver,
      [Parameter(Mandatory)][string]$Uninstaller,[Parameter(Mandatory)][string]$Revision,
      [Parameter(Mandatory)][string]$Version,[Parameter(Mandatory)][long]$Sequence,
      [Parameter(Mandatory)][long]$Expires,[ValidateSet('native-preview','native-stable')]$Channel='native-preview')
$ErrorActionPreference='Stop'
. "$PSScriptRoot/native-package.ps1"
$folder=(New-Item -ItemType Directory -Path $Destination).FullName
$record=@{Directory=$folder;Channel=$Channel;Profile='Native';Revision=$Revision;Version=$Version
    Platform='windows-x64';Sequence="$Sequence";Expires="$Expires";DriverVersion='0.0.1.1'
    UninstallerHash=(Get-FileHash -LiteralPath $Uninstaller).Hash}
$files=Get-NativeFiles
foreach ($kind in $files.Keys) {
    $name=$files[$kind]
    $source=if ($kind -eq 'Installer') {$Setup} elseif ($kind -in 'App','Service') {Join-Path $Payload $name} else {Join-Path $Driver $name}
    $file=Copy-Item -LiteralPath $source -Destination (Join-Path $folder $name) -PassThru
    $record[$kind+'Hash']=(Get-FileHash -LiteralPath $file.FullName).Hash
}
Assert-NativeRecord $record @{Channel=$Channel}
$locks=[Collections.Generic.List[IO.FileStream]]::new()
try {Open-NativeFiles $record $locks} finally {foreach ($stream in $locks) {$stream.Dispose()}}
return $record
