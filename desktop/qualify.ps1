$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted') {throw 'Hosted only'}
$installer=Get-ChildItem src-tauri/target/release/bundle/nsis/*.exe | Select-Object -First 1
$dir=Join-Path $env:RUNNER_TEMP RouterXDesktop
if (Test-Path $dir) {throw 'Unexpected existing installation'}
$setup=Start-Process $installer.FullName -ArgumentList "/S /D=$dir" -Wait -PassThru -WindowStyle Hidden
if ($setup.ExitCode) {throw 'Installer failed'}
$exe=Join-Path $dir 'routerx.exe'
$client=Start-Process $exe -PassThru -WindowStyle Normal
try {
    for ($i=0; $i -lt 50; $i++){
        Start-Sleep -Milliseconds 400
        $client.Refresh()
        if ($client.HasExited) {throw 'Exited early'}
        if ($client.MainWindowTitle -eq 'RouterX') {break}
    }
    if ($client.MainWindowTitle -ne 'RouterX') {throw 'Window missing'}
    Write-Host 'Native window opened'
    if (!$client.CloseMainWindow() -or !$client.WaitForExit(15000)) {throw 'Graceful close failed'}
} finally {
    if (!$client.HasExited) {Stop-Process -InputObject $client}
}
$uninstall=Start-Process "$dir\uninstall.exe" -ArgumentList '/S' -Wait -PassThru -WindowStyle Hidden
if ($uninstall.ExitCode -or (Test-Path $exe)) {throw 'Uninstall failed'}
