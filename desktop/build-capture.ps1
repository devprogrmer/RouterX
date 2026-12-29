# This CI-only executable is never bundled, timed, cached or uploaded.
$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted' -or
    !$IsWindows -or (Get-Service RouterXService -ErrorAction SilentlyContinue)) {
    throw 'Expected the hosted Windows runner after uninstall'
}
if ((git rev-parse HEAD) -cne $env:GITHUB_SHA) { throw 'Unexpected capture revision' }
$elevated = [Security.Principal.WindowsPrincipal]::new([Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole(
    [Security.Principal.WindowsBuiltInRole]::Administrator)
Write-Host "Capture host elevated=$elevated"
$shipped = (Resolve-Path 'src-tauri/target/release/routerx.exe').Path
$original = (Get-FileHash -LiteralPath $shipped).Hash
$root = Join-Path $env:RUNNER_TEMP 'rx-ux1-capture'
New-Item -ItemType Directory -Path $root | Out-Null
$env:CARGO_TARGET_DIR = Join-Path $root 'target'
$release = Join-Path $env:CARGO_TARGET_DIR 'release'
New-Item -ItemType Directory -Path $release | Out-Null
# Reuse compiled dependencies, never the installer or candidate executable.
foreach ($part in 'deps','build','.fingerprint') {
    Copy-Item -LiteralPath "src-tauri/target/release/$part" -Destination $release -Recurse -Force
}

# High-integrity WebView2 ignores environment browser flags. Tauri passes
# window options through the WebView2 environment API. Keep OS policy intact.
$windows = (Get-Content 'src-tauri/tauri.conf.json' -Raw | ConvertFrom-Json).app.windows
if ($windows.Count -ne 1 -or $windows[0].label -cne 'main' -or
    $windows[0].additionalBrowserArgs -or $windows[0].dataDirectory) { throw 'Review capture configuration' }
$socket = [Net.Sockets.TcpListener]::new([Net.IPAddress]::Loopback, 0)
$socket.Start()
try {
    $port = $socket.LocalEndpoint.Port
    $directory = 'rx-ux1-' + [guid]::NewGuid().ToString('N')
    $windows[0] | Add-Member -NotePropertyName dataDirectory -NotePropertyValue $directory
    $windows[0] | Add-Member -NotePropertyName additionalBrowserArgs -NotePropertyValue "--remote-debugging-address=127.0.0.1 --remote-debugging-port=$port"
    $config = Join-Path $root 'capture.json'
    # Use the same dist files as the measured client. Native geometry is only enabled here.
    @{app=@{windows=@($windows[0])};build=@{beforeBuildCommand=$null}} |
        ConvertTo-Json -Depth 12 | Set-Content -LiteralPath $config -Encoding utf8NoBOM
    npm run tauri -- build --no-bundle --features hosted-capture --config $config -- --locked
    if ($LASTEXITCODE) { throw 'Unbundled capture build failed' }
    if ((Get-FileHash -LiteralPath $shipped).Hash -cne $original -or
        (Get-FileHash -LiteralPath (Join-Path $release 'routerx.exe')).Hash -ceq $original) {
        throw 'Expected distinct capture executable and unchanged release executable'
    }
    @{port=$port; directory=$directory; revision=$env:GITHUB_SHA} |
        ConvertTo-Json | Set-Content -LiteralPath (Join-Path $root 'launch.json') -Encoding utf8NoBOM
} finally {
    $socket.Stop()
}
