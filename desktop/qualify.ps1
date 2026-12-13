$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted') {throw 'Hosted only'}
$installer=Get-ChildItem src-tauri/target/release/bundle/nsis/*.exe | Select-Object -First 1
$dir=Join-Path $env:ProgramFiles RouterX
if (Get-Service RouterXService -ErrorAction SilentlyContinue) {throw "Preexisting service"}
if (Test-Path $dir) {throw 'Unexpected existing installation'}
$setup=Start-Process $installer.FullName -ArgumentList "/S" -Wait -PassThru -WindowStyle Hidden
if ($setup.ExitCode) {throw 'Installer failed'}
$exe=Join-Path $dir 'routerx.exe'

$service=Get-Service RouterXService
if ($service.Status -ne "Running") {throw "Service offline after setup"}
if ((Get-FileHash "$dir\routerx-service.exe").Hash -ne (Get-FileHash src-tauri/routerx-service.exe).Hash) {throw "Service image mismatch"}
Restart-Service RouterXService
for ($i=0; $i -lt 50; $i++){
    if ((Get-Content "$dir\state\discovery" -Raw -ErrorAction SilentlyContinue) -eq "idle") {break}
    Start-Sleep -Milliseconds 250
}
if ($i -eq 50) {throw "Service report missing after restart"}
$service.Dispose()
$env:WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS='--force-renderer-accessibility'
$client=Start-Process $exe -PassThru -WindowStyle Normal
try {
    for ($i=0; $i -lt 50; $i++){
        Start-Sleep -Milliseconds 400
        $client.Refresh()
        if ($client.HasExited) {throw 'Exited early'}
        if ($client.MainWindowTitle -eq 'RouterX') {break}
    }
    if ($client.MainWindowTitle -ne 'RouterX') {throw 'Window missing'}
    Write-Host 'React and native IPC ready'
    powershell.exe -NoProfile -File ./installed-controls.ps1 -ClientId $client.Id
    if ($LASTEXITCODE) {throw 'Installed control flow failed'}
    if (!$client.CloseMainWindow()) {throw 'Window rejected WM_CLOSE'}
    if (!$client.WaitForExit(15000)) {throw 'Process survived WM_CLOSE'}
    if ($client.ExitCode -ne 0) {throw 'Nonzero desktop exit code'}
    Write-Host 'Desktop closed cleanly'
} finally {
    if (!$client.HasExited) {Stop-Process -InputObject $client}
}
$uninstall=Start-Process "$dir\uninstall.exe" -ArgumentList '/S' -Wait -PassThru -WindowStyle Hidden
if ($uninstall.ExitCode -or (Test-Path $exe)) {throw 'Uninstall failed'}

for ($i=0; $i -lt 40; $i++){
    if (!(Get-Service RouterXService -ErrorAction SilentlyContinue)){break}
    Start-Sleep -Milliseconds 250
}
if ($i -eq 40 -or (Test-Path "$dir\routerx-service.exe") -or (Test-Path "$dir\state\discovery")) {throw "Incomplete service removal"}
Write-Host "Service registration, binary integrity, restart and removal verified"
