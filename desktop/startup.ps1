# Hosted, warm-profile, offline desktop launches. One warmup per revision and
# six balanced pairs. No retries, trimming, or early stop on slow launches.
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

function Measure-RouterLaunch([string]$Variant, [int]$Round) {
    $exe = $images[$Variant]
    $watch = [Diagnostics.Stopwatch]::StartNew()
    $child = Start-Process -FilePath $exe -PassThru -WindowStyle Normal
    $result = 'timeout'
    try {
        while ($watch.ElapsedMilliseconds -lt 20000) {
            $child.Refresh()
            if ($child.HasExited) { $result='early-exit'; break }
            if ($child.MainWindowHandle -and $child.MainWindowTitle -ceq 'RouterX') {
                if ($watch.ElapsedMilliseconds -lt 20000) { $result='ready' }
                break
            }
            Start-Sleep -Milliseconds 50
        }
        $watch.Stop()
        $elapsed = $watch.ElapsedMilliseconds
        $sample = [ordered]@{
            variant=$Variant; revision=$revisions[$Variant]; round=$Round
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

$samples = @(foreach ($round in 0..6) {
    $order = if ($round % 2) { 'candidate','reference' } else { 'reference','candidate' }
    foreach ($variant in $order) {
        Measure-RouterLaunch $variant $round
        Start-Sleep -Seconds 1
    }
})
foreach ($variant in 'reference','candidate') {
    $timed = @($samples | Where-Object { !$_.warmup -and $_.variant -eq $variant })
    if ($timed.Count -ne 6) {throw 'Incomplete startup sample set'}
    $under = @($timed | Where-Object { $_.under_budget }).Count
    $times = @($timed | Where-Object { $_.status -eq 'ready' } | ForEach-Object { $_.elapsed_ms } | Sort-Object)
    $summary = "$variant offline warm launches under 3000 ms = $under/6"
    if ($times.Count -eq 6) {
        $median = ($times[2]+$times[3])/2
        $summary += ", median $median ms, range $($times[0])–$($times[5]) ms"
    }
    Write-Host $summary
    Add-Content -LiteralPath $env:GITHUB_STEP_SUMMARY -Value $summary
    if ($under -lt 6) {Write-Host "::warning::$summary"}
}
if (@($samples | Where-Object { $_.status -ne 'ready' }).Count) {throw 'Incomplete readiness including warmups'}
