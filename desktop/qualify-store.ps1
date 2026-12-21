# Packaging feasibility only. Do not register, install, sign or upload the package.
param([Parameter(Mandatory)][string]$Payload)
$ErrorActionPreference='Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted') {throw 'Hosted only'}
$sdk=Join-Path ([Environment]::GetFolderPath('ProgramFilesX86')) 'Windows Kits\10\bin'
$packer=Get-ChildItem "$sdk\10.*\x64\makeappx.exe" -File |
    Sort-Object { [version]$_.Directory.Parent.Name } -Descending | Select-Object -First 1
if (!$packer) {throw 'Windows SDK package tool missing'}
$lab=Join-Path $env:RUNNER_TEMP 'rx-store-lab'
$stage=New-Item -ItemType Directory -Path "$lab\stage"
Copy-Item "$PSScriptRoot\store-lab\AppxManifest.xml" $stage.FullName
foreach ($icon in 'Square44x44Logo.png','Square150x150Logo.png','StoreLogo.png') {
    Copy-Item "$PSScriptRoot\src-tauri\icons\$icon" $stage.FullName
}
$images='routerx.exe','routerx-service.exe'
foreach ($image in $images) {Copy-Item -LiteralPath "$Payload\$image" $stage.FullName}
$package="$lab\service.msix"
& $packer.FullName pack /d $stage.FullName /p $package
if ($LASTEXITCODE) {throw 'SDK rejected service package'}
& $packer.FullName unpack /p $package /d "$lab\readback"
if ($LASTEXITCODE) {throw 'MSIX readback failed'}
foreach ($image in $images) {
    if ((Get-FileHash "$lab\readback\$image").Hash -ne (Get-FileHash "$Payload\$image").Hash) {
        throw 'MSIX changed an installed image'
    }
}
[xml]$manifest=Get-Content "$lab\readback\AppxManifest.xml" -Raw
$app=$manifest.Package.Applications.Application
$extension=$app.Extensions.Extension
$service=$extension.Service
$caps=$manifest.Package.Capabilities.Capability.Name
if (@($app).Count -ne 1 -or $app.Executable -cne 'routerx.exe' -or
    @($extension).Count -ne 1 -or $extension.Category -cne 'windows.service' -or
    $extension.Executable -cne 'routerx-service.exe' -or @($caps).Count -ne 3 -or
    $service.Name -cne 'RouterXService' -or $service.StartAccount -cne 'localSystem' -or
    $service.StartupType -cne 'auto' -or $caps -cnotcontains 'packagedServices' -or
    $caps -cnotcontains 'localSystemServices' -or $caps -cnotcontains 'runFullTrust' -or
    (Test-Path "$lab\readback\AppxSignature.p7x")) {throw 'Unexpected service package identity or capability set'}
Write-Host 'WIN5 unsigned MSIX round trip passed for automatic LocalSystem service. Store approval and runtime remain on hold.'
