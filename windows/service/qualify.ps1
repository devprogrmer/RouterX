$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted') { throw 'Hosted runner only' }
$dir = Join-Path $env:ProgramFiles 'RouterX-Lab'
$name = 'RouterXService'
if ((Test-Path $dir) -or (Get-Service -Name $name -ErrorAction SilentlyContinue)) { throw 'Existing installation' }
New-Item -ItemType Directory -Path "$dir\state","$dir\other" | Out-Null
Copy-Item target/release/routerx-service.exe $dir
Copy-Item target/release/examples/fixture.exe $dir
Copy-Item target/release/examples/fixture.exe "$dir\other"
& "$dir\fixture.exe" $dir
if ($LASTEXITCODE) {throw 'fixture signing failed'}
& target/release/examples/isolation.exe $dir
if ($LASTEXITCODE) {throw "WFP isolation failed"}
$state = "$dir\state\discovery"
function Wait-Discovery([string]$Expected) {
    for ($i=0; $i -lt 60; $i++) {
        $actual = Get-Content -Raw -LiteralPath $state -ErrorAction SilentlyContinue
        if ($actual -eq $Expected) { Write-Host "Observed $Expected"; return }
        Start-Sleep -Milliseconds 250
    }
    throw "Expected $Expected, observed $actual"
}
$other = $null
$game = $null
New-Service -Name $name -BinaryPathName ('"' + $dir + '\routerx-service.exe"') -StartupType Manual | Out-Null
try {
    Start-Service $name
    Wait-Discovery 'idle'
    $other = Start-Process "$dir\other\fixture.exe" -WindowStyle Hidden -PassThru
    Start-Sleep -Seconds 3
    Wait-Discovery 'idle'
    $game = Start-Process "$dir\fixture.exe" -WindowStyle Hidden -PassThru
    Wait-Discovery "detected $($game.Id)"
    $data = [IO.File]::ReadAllBytes("$dir\image.signed")
    $data[0] = $data[0] -bxor 1
    [IO.File]::WriteAllBytes("$dir\image.signed",$data)
    Wait-Discovery 'idle'
    & "$dir\fixture.exe" $dir
    if ($LASTEXITCODE) { throw 'fixture rotation failed' }
    Wait-Discovery "detected $($game.Id)"
    Stop-Process -InputObject $game
    Wait-Discovery 'idle'
    Copy-Item -Recurse "$env:RUNNER_TEMP\rx-windows\client","$env:RUNNER_TEMP\rx-windows\server" -Destination $dir
    foreach ($mode in "udp","tcp"){
        & "$dir\fixture.exe" $dir $mode
        if ($LASTEXITCODE) {throw "service forwarding failed for $mode"}
        Wait-Discovery "idle"
    }
    Restart-Service $name
    Wait-Discovery 'idle'
    Stop-Service $name
    if (Test-Path $state) {throw 'Stale discovery state'}
} finally {
    foreach ($process in $other,$game) {
        if ($process -and !$process.HasExited) {Stop-Process -InputObject $process}
    }
    Stop-Service $name -ErrorAction SilentlyContinue
    Remove-Service -Name $name
}


