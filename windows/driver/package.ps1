$ErrorActionPreference='Stop'
if ($env:RUNNER_ENVIRONMENT -ne 'github-hosted' -or $env:GITHUB_ACTIONS -ne 'true'){throw 'Hosted only'}
$kit = Join-Path $env:RUNNER_TEMP wdk
function Find-WdkExecutable([string]$name) {
    $choices = @(Get-ChildItem -LiteralPath $kit -Recurse -File -Filter $name |
        Where-Object { $_.FullName -notmatch '\\arm64\\' } |
        Sort-Object @{Expression={if ($_.Directory.Name -eq 'x64'){0}else{1}}},FullName)
    if (!$choices.Count) {throw "Missing $name in pinned WDK"}
    return $choices[0].FullName
}
$verify=Find-WdkExecutable InfVerif.exe
$catalog=Find-WdkExecutable Inf2Cat.exe
$stage = Join-Path $env:RUNNER_TEMP rx-driver
New-Item -ItemType Directory -Path $stage | Out-Null
$inf = Join-Path $stage routerx-wfp.inf
$source=Get-Content -Raw -LiteralPath routerx-wfp.inf
$image=(Get-Item -LiteralPath routerx-wfp.sys).VersionInfo
$version=@($image.FileMajorPart,$image.FileMinorPart,$image.FileBuildPart,$image.FilePrivatePart) -join '.'
$declared=[regex]::Match($source,'(?m)^DriverVer=[^,\r\n]+,([0-9.]+)\s*$')
if (!$declared.Success -or $declared.Groups[1].Value -cne $version) {
    throw "INF DriverVer must match the built SYS version $version"
}
[IO.File]::WriteAllText($inf,($source -replace '\r?\n',"`r`n"),[Text.Encoding]::Unicode)
Copy-Item -LiteralPath routerx-wfp.sys -Destination $stage
& $verify /w $inf
if ($LASTEXITCODE) {throw "Driver INF verification failed $LASTEXITCODE"}
& $catalog "/driver:$stage" '/os:10_VB_X64,10_GE_X64'
if ($LASTEXITCODE) {throw "Driver catalog validation failed $LASTEXITCODE"}
$cat = Get-Item -LiteralPath (Join-Path $stage routerx-wfp.cat)
if (!$cat.Length) {throw 'Expected unsigned driver catalog'}
$files = @(Get-ChildItem -LiteralPath $stage -File | Sort-Object Name)
if (($files.Name -join ',') -ne 'routerx-wfp.cat,routerx-wfp.inf,routerx-wfp.sys') {throw 'Invalid package contents'}
foreach ($file in $files) {
    $hash=(Get-FileHash -LiteralPath $file.FullName -Algorithm SHA256).Hash
    "$hash  $($file.Name)" | Add-Content -LiteralPath $env:GITHUB_STEP_SUMMARY
}
Write-Host 'Unsigned demand-start driver package validated. No staging, installation, signing or driver load.'
