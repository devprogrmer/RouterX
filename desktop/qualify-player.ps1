$ErrorActionPreference='Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted' -or !$IsWindows) {throw 'Hosted only'}
$manifest=Get-Content "$PSScriptRoot/verified/windows-inputs.json" -Raw | ConvertFrom-Json
$setup=@(Get-ChildItem "$PSScriptRoot/verified" -File -Filter '*.exe')
if ($manifest.revision -cne $env:GITHUB_SHA -or $setup.Count -ne 1 -or
    (Get-FileHash $setup[0].FullName).Hash -ne $manifest.files.Installer) {throw 'Installer mismatch'}
$dir="$env:ProgramFiles\RouterX"
if (Test-Path $dir) {throw 'Existing installation'}
$bin=Get-ChildItem "$env:ProgramFiles\PostgreSQL\*\bin\initdb.exe" | Sort-Object FullName -Descending | Select-Object -First 1 -ExpandProperty DirectoryName
if (!$bin) {throw 'PostgreSQL unavailable'}
$data=Join-Path $env:RUNNER_TEMP 'player-db'
$pw=Join-Path $env:RUNNER_TEMP ([guid]::NewGuid().ToString('N'))
$env:PGPASSWORD=[guid]::NewGuid().ToString('N')
try {
    [IO.File]::WriteAllText($pw,$env:PGPASSWORD)
    & "$bin\initdb.exe" -D $data -U postgres --auth=scram-sha-256 --pwfile=$pw --locale=C --encoding=UTF8
    if ($LASTEXITCODE) {throw 'initdb failed'}
} finally {Remove-Item -LiteralPath $pw}
& "$bin\pg_ctl.exe" -D $data -l "$data\postgres.log" -o '-h 127.0.0.1 -p 55439' -w start
if ($LASTEXITCODE) {throw 'PostgreSQL startup failed'}
try {
    $install=Start-Process $setup[0].FullName -ArgumentList '/S' -Wait -PassThru -WindowStyle Hidden
    if ($install.ExitCode -or (Get-FileHash "$dir\routerx.exe").Hash -ne $manifest.files.App -or
        (Get-FileHash "$dir\uninstall.exe").Hash -ne $manifest.files.Uninstaller) {throw 'Installation mismatch'}
    Push-Location "$PSScriptRoot/../control"
    try {
        $env:RX_TEST_DB='host=127.0.0.1 port=55439 user=postgres dbname=postgres sslmode=disable'
        New-Item internal/platform/public -ItemType Directory -Force | Out-Null
        Set-Content internal/platform/public/identity.txt 'Hosted player only'
        go mod verify
        if ($LASTEXITCODE) {throw 'Module verification failed'}
        go test -mod=readonly -tags desktop_identity -count=1 -timeout 200s -v -run '^TestInstalledPlayer$' ./internal/platform |
            Tee-Object -FilePath "$env:RUNNER_TEMP\installed-player.log"
        if ($LASTEXITCODE -or !(Select-String -Quiet -Path "$env:RUNNER_TEMP\installed-player.log" -Pattern '^--- PASS: TestInstalledPlayer ')) {throw 'Installed identity failed'}
    } finally {
        Pop-Location
        $remove=Start-Process "$dir\uninstall.exe" -ArgumentList '/S' -Wait -PassThru -WindowStyle Hidden
        if ($remove.ExitCode) {throw 'Uninstall failed'}
    }
} finally {
    Remove-Item Env:PGPASSWORD
    & "$bin\pg_ctl.exe" -D $data -m fast -w stop
    if ($LASTEXITCODE) {throw 'PostgreSQL shutdown failed'}
}
