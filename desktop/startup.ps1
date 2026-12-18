# Hosted offline desktop launches. One warmup per revision, six balanced
# warm pairs and four fresh-profile pairs. Do not retry or trim slow samples.
$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted') {
    throw 'Hosted only'
}
if (Get-Service RouterXService -ErrorAction SilentlyContinue) {throw 'Expected service removal'}
$pin = '7826f0004951ae2ad8798d82bcfc931759f8abb8'
if ((git -C ../startup-reference rev-parse HEAD) -cne $pin -or
    (git rev-parse HEAD) -cne $env:GITHUB_SHA) {throw 'Unexpected startup revision'}
$images = @{
    reference = (Resolve-Path '../startup-reference/desktop/src-tauri/target/release/routerx.exe').Path
    candidate = (Resolve-Path 'src-tauri/target/release/routerx.exe').Path
}
$revisions = @{reference=$pin; candidate=$env:GITHUB_SHA}
$env:WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS = '--force-renderer-accessibility'
$out = Join-Path $PWD 'startup.jsonl'
if (Test-Path -LiteralPath $out) {throw 'Existing startup data'}

function Measure-RouterLaunch([string]$Variant, [int]$Round, [string]$Mode) {
    $exe = $images[$Variant]
    $launch = @{FilePath=$exe; PassThru=$true; WindowStyle='Normal'}
    if ($Mode -eq 'fresh') {
        # A new empty WebView2 profile for this process only. Do not clear
        # or reuse the installed application profile. Never upload profiles.
        $folder = Join-Path $env:RUNNER_TEMP ("rx-udf-" + [guid]::NewGuid().ToString('N'))
        New-Item -ItemType Directory -Path $folder -ErrorAction Stop | Out-Null
        $launch.Environment = @{WEBVIEW2_USER_DATA_FOLDER=$folder}
    }
    $watch = [Diagnostics.Stopwatch]::StartNew()
    $child = Start-Process @launch
    $result = 'timeout'
    $windowAt = $null
    $setupAt = $null
    try {
        while ($watch.ElapsedMilliseconds -lt 20000) {
            $child.Refresh()
            if ($child.HasExited) { $result='early-exit'; break }
            if ($child.MainWindowHandle -and $null -eq $windowAt) {
                $windowAt = $watch.ElapsedMilliseconds
            }
            if ($null -eq $setupAt -and $child.MainWindowTitle -cin 'RouterX · Starting','RouterX · Checking') {
                $setupAt = $watch.ElapsedMilliseconds
            }
            if ($child.MainWindowHandle -and $child.MainWindowTitle -ceq 'RouterX') {
                if ($watch.ElapsedMilliseconds -lt 20000) { $result='ready' }
                break
            }
            Start-Sleep -Milliseconds 50
        }
        $watch.Stop()
        $elapsed = $watch.ElapsedMilliseconds
        if ($Mode -eq 'fresh' -and !(Get-ChildItem -LiteralPath $folder -Force | Select-Object -First 1)) {
            $result='profile-not-created'
        }
        $sample = [ordered]@{
            variant=$Variant; revision=$revisions[$Variant]; round=$Round
            profile=$Mode; window_ms=$windowAt; observed_setup_ms=$setupAt
            warmup=($Round -eq 0); status=$result; elapsed_ms=$elapsed
            under_budget=($result -eq 'ready' -and $elapsed -lt 3000)
            image=$env:ImageVersion; processors=[Environment]::ProcessorCount
        }
        $row = $sample | ConvertTo-Json -Compress
        Add-Content -LiteralPath $out -Value $row -Encoding utf8NoBOM
        Write-Host $row
        if ($result -eq 'ready') {
            if (!$child.CloseMainWindow() -or !$child.WaitForExit(15000) -or $child.ExitCode -ne 0) {
                throw 'Desktop did not exit cleanly'
            }
        }
        return $sample
    } finally {
        if (!$child.HasExited) {
            Stop-Process -InputObject $child -ErrorAction Stop
            if (!$child.WaitForExit(5000)) {throw 'Startup process cleanup failed'}
        }
        $child.Dispose()
    }
}

$samples = @(foreach ($mode in 'warm','fresh') {
    $rounds = if ($mode -eq 'warm') {0..6} else {1..4}
    foreach ($round in $rounds) {
        $order = if ($round % 2) { 'candidate','reference' } else { 'reference','candidate' }
        foreach ($variant in $order) {
            Measure-RouterLaunch $variant $round $mode
            Start-Sleep -Seconds 1
        }
    }
})
foreach ($mode in 'warm','fresh') {
    $expected = if ($mode -eq 'warm') {6} else {4}
    foreach ($variant in 'reference','candidate') {
        $timed = @($samples | Where-Object { !$_.warmup -and $_.variant -eq $variant -and $_.profile -eq $mode })
        if ($timed.Count -ne $expected) {throw 'Incomplete startup sample set'}
        $under = @($timed | Where-Object { $_.under_budget }).Count
        $times = @($timed | Where-Object { $_.status -eq 'ready' } | ForEach-Object { $_.elapsed_ms } | Sort-Object)
        $summary = "$variant offline $mode launches under 3000 ms = $under/$expected"
        if ($times.Count -eq $expected) {
            $mid = $expected / 2
            $median = ($times[$mid-1]+$times[$mid])/2
            $summary += ", median $median ms, range $($times[0])–$($times[-1]) ms"
        }
        Write-Host $summary
        Add-Content -LiteralPath $env:GITHUB_STEP_SUMMARY -Value $summary
        if ($under -lt $expected) {Write-Host "::warning::$summary"}
    }
}
if (@($samples | Where-Object { $_.status -ne 'ready' }).Count) {throw 'Incomplete readiness including warmups'}
