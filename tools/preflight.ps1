$Tools = @('git','graphify','node','npm.cmd','rustc','cargo','go','java','adb','python','docker','cmake','ninja','terraform','ansible','gh','codex')
foreach ($Tool in $Tools) {
    $Cmd = Get-Command $Tool -ErrorAction SilentlyContinue | Select-Object -First 1
    if ($Cmd) { Write-Host "FOUND $Tool : $($Cmd.Source)" -ForegroundColor Green }
    else { Write-Host "NOT ON PATH $Tool" -ForegroundColor Yellow }
}
Write-Host "ANDROID_HOME=$env:ANDROID_HOME"
Write-Host "ANDROID_SDK_ROOT=$env:ANDROID_SDK_ROOT"
Write-Host 'PATH discovery only; validate versions, MSVC, SDK/NDK and actual builds separately. Linux tooling can run in WSL/CI.'
