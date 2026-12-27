$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted') { throw 'Hosted runner only' }
$dir = Join-Path $env:ProgramFiles 'RouterX-Lab'
$name = 'RouterXService'
if ((Test-Path $dir) -or (Get-Service -Name $name -ErrorAction SilentlyContinue)) { throw 'Existing installation' }
New-Item -ItemType Directory -Path "$dir\state","$dir\other" | Out-Null
Copy-Item target/release/routerx-service.exe $dir
Copy-Item target/release/examples/fixture.exe $dir
Copy-Item target/release/examples/controller.exe "$dir\routerx.exe"
Copy-Item target/release/examples/controller.exe "$dir\other\routerx.exe"
Copy-Item target/release/examples/fixture.exe "$dir\other"
# Use a disposable copy of the runner's signed shell as a stand-in. Do not
# execute the copy or emit hashes, publisher details or local paths.
$sample = Join-Path $dir 'other\Sample.exe'
Copy-Item -LiteralPath (Join-Path $PSHOME 'pwsh.exe') -Destination $sample
$identity = & "$PSScriptRoot\Measure-GameBuild.ps1" -LiteralPath $sample | ConvertFrom-Json
if ($identity.Image -cne 'sample.exe' -or $identity.Platform -cne 'windows' -or
    $identity.Version -notmatch '^\d+\.\d+\.\d+\.\d+$' -or $identity.Publisher -cnotmatch '^[0-9a-f]{64}$' -or
    $identity.Application -cne (Get-FileHash -LiteralPath $sample -Algorithm SHA256).Hash.ToLowerInvariant()) {
    throw 'Signed image measurement failed'
}
$rejected = $false
try {
    & "$PSScriptRoot\Measure-GameBuild.ps1" -LiteralPath "$dir\fixture.exe" | Out-Null
} catch {
    if ($_.Exception.Message -ne 'A trusted signature is required') { throw }
    $rejected = $true
}
if (-not $rejected) { throw 'Unsigned game accepted' }
Write-Host 'Signed image measured and unsigned fixture rejected'
$inventoryExe = Join-Path $dir 'routerx-service.exe'
$installedImage = Join-Path $dir 'other\rx-g01-probe.exe'
Copy-Item -LiteralPath $sample -Destination $installedImage
Copy-Item -LiteralPath "$dir\fixture.exe" -Destination "$dir\rx-g01-probe.exe"
"$($identity.Version) $($identity.Publisher) $($identity.Application)" |
    Set-Content -LiteralPath "$dir\sample.obs" -Encoding ascii
foreach ($mode in 'distribution','mismatch') {
    & "$dir\fixture.exe" $dir $mode
    if ($LASTEXITCODE) {throw 'Distribution signing failed'}
    $matchesFound = @(& $inventoryExe --installed-games)
    if ($LASTEXITCODE -or $matchesFound.Count -ne [int]($mode -eq 'distribution')) {
        throw "Distribution publisher check failed in $mode"
    }
}
Write-Host 'Distribution signer accepted and mismatched publisher rejected'
& "$dir\fixture.exe" $dir inventory
if ($LASTEXITCODE) {throw 'inventory signing failed'}
$unrelated = @(& $inventoryExe --installed-games $dir)
if ($LASTEXITCODE -or $unrelated.Count) {throw 'Unrelated same-name executable matched'}
$expectedInventory = "fixture game $($identity.Version) eu,oce"
$found = @(& $inventoryExe --installed-games "$dir\other")
if ($LASTEXITCODE -or $found.Count -ne 1 -or $found[0] -cne $expectedInventory) {throw 'Installed game not detected'}
$registration = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\App Paths\rx-g01-probe.exe'
if (Test-Path -LiteralPath $registration) { throw 'Fixture registration already exists' }
$registrationKey = [Microsoft.Win32.Registry]::CurrentUser.CreateSubKey($registration.Substring(6))
try {
    $registrationKey.SetValue('', $installedImage)
    $auto = @(& $inventoryExe --installed-games)
    if ($LASTEXITCODE -or $auto.Count -ne 1 -or $auto[0] -cne $expectedInventory) {throw 'App Paths discovery failed'}
    $games = @(& $inventoryExe --desktop-games)
    if ($LASTEXITCODE -or $games.Count -ne 2 -or $games[0] -cnotmatch '^rx-games/1 8 [0-9]+$' -or
        $games[1] -cnotmatch '^fixture [0-9.]+ eu,oce [0-9a-f]{64}$') {throw 'Desktop inventory contract failed'}
    $registrationKey.SetValue('', "$dir\rx-g01-probe.exe")
    $replaced = @(& $inventoryExe --installed-games)
    if ($LASTEXITCODE -or $replaced.Count) {throw 'Replaced registration retained'}
} finally {
    $registrationKey.Dispose()
    Remove-Item -LiteralPath $registration -ErrorAction Stop
}
Set-Content -LiteralPath "$dir\library.version" -Value '9' -Encoding ascii
$stale = @(& $inventoryExe --installed-games "$dir\other" 2>$null)
if ($LASTEXITCODE -ne 1 -or $stale.Count) {throw 'Stale catalog accepted'}
Set-Content -LiteralPath "$dir\library.version" -Value '8' -Encoding ascii
$changed = [IO.File]::ReadAllBytes("$dir\library.signed")
$changed[0] = $changed[0] -bxor 1
[IO.File]::WriteAllBytes("$dir\library.signed",$changed)
$bad = @(& $inventoryExe --installed-games "$dir\other" 2>$null)
if ($LASTEXITCODE -ne 1 -or $bad.Count) {throw 'Changed catalog accepted'}
Write-Host 'Installed game discovery passed explicit and registered paths, replacement, stale and tamper checks'
# Isolate the invalid projection from the following legacy (no library) tests.
foreach ($file in 'library.signed','library.pub','library.version') {
    Move-Item -LiteralPath (Join-Path $dir $file) -Destination "$dir\other"
}
& "$dir\fixture.exe" $dir
if ($LASTEXITCODE) {throw 'fixture signing failed'}
& target/release/examples/isolation.exe $dir
if ($LASTEXITCODE) {throw "WFP isolation failed"}
# The test owns the signed children and retains their original process handles.
$gateTest = 'bridge::redirect::gate_test::companion_gate_failure_cleans_dynamic_filters'
$result = & cargo test --locked --release --bin routerx-service $gateTest -- --ignored --exact --nocapture
$code = $LASTEXITCODE
$result | Write-Host
if ($code -or !($result -match 'W01 companion gate rejection and dynamic cleanup passed') -or
    !($result -match 'W02 relay path loss, interface and source changes released all four gates') -or
    !($result -match 'W01 oversized authority and image rejected with four-gate cleanup and recovery') -or
    !($result -match 'W01 post-commit exit before readiness cancelled siblings and released four gates and listeners') -or
    !($result -match 'W01 pre-stage process exit released four gates and listeners and live retry passed')) {
    throw 'Companion gate or process exit qualification failed or did not run'
}
$state = "$dir\state\discovery"
function Wait-Discovery([string]$Expected) {
    for ($i=0; $i -lt 60; $i++) {
        $actual = Get-Content -Raw -LiteralPath $state -ErrorAction SilentlyContinue
        if ($actual -eq $Expected) { Write-Host "Observed $Expected"; return }
        Start-Sleep -Milliseconds 250
    }
    throw "Expected $Expected, observed $actual"
}
function Assert-ProfileWithdrawal([bool]$Live) {
    $leaf = "$dir\device\leaf.der"
    $saved = "$dir\other\original.der"
    $replacement = "$dir\other\replacement.der"
    $servicePid = (Get-CimInstance Win32_Service -Filter "Name='RouterXService'").ProcessId
    if (!$servicePid -or $flow.HasExited -or !(Test-Path "$dir\state\target") -or
        (Test-Path "$dir\state\endpoint") -ne $Live -or !(Test-Path "$dir\route.signed")) {
        throw 'Missing profile change positive control'
    }
    Copy-Item -LiteralPath "$dir\device.pending\leaf.der" -Destination $replacement
    # Replace atomically. An empty or partially written certificate would
    # exercise parse failure instead of the identity change.
    [IO.File]::Replace($replacement,$leaf,$saved)
    try {
        for ($i=0; $i -lt 50; $i++) {
            if ((Get-Content "$dir\state\route" -Raw -ErrorAction SilentlyContinue) -eq 'inactive' -and
                !(Test-Path "$dir\state\target","$dir\state\endpoint","$dir\state\metrics" | Where-Object {$_})) {break}
            Start-Sleep -Milliseconds 200
        }
        if ($i -eq 50 -or (!$Live -and ($flow.HasExited -or !(Test-Path "$dir\route.signed")))) {
            throw 'Profile change failed to withdraw the route'
        }
        if ((Get-CimInstance Win32_Service -Filter "Name='RouterXService'").ProcessId -ne $servicePid) {
            throw 'Service restarted during profile change'
        }
    } finally {
        [IO.File]::Replace($saved,$leaf,[NullString]::Value)
    }
    if (!$Live) {
        for ($i=0; $i -lt 50; $i++) {
            if ((Get-Content "$dir\state\route" -Raw) -eq 'available') {break}
            Start-Sleep -Milliseconds 200
        }
        if ($i -eq 50 -or $flow.HasExited -or !(Test-Path "$dir\state\target") -or
            (Test-Path "$dir\state\endpoint")) {throw 'Expected fresh consent after profile restoration'}
    }
    Write-Host "Verified certificate replacement withdrawal, live=$Live"
}
function Assert-LegacyIgnored([int]$Code,[string]$Expected,[bool]$Active) {
    # SCM can report delivery even if the handler doesn't implement the code.
    # Check actual authorization and listener state across two service polls.
    sc.exe control RouterXService $Code
    $delivery = $LASTEXITCODE
    if ($delivery -notin 0,1052,120) {throw "Unexpected SCM delivery result $delivery"}
    for ($i=0; $i -lt 12; $i++) {
        Start-Sleep -Milliseconds 200
        if ((Get-Content "$dir\state\route" -Raw) -ne $Expected -or
            (Test-Path "$dir\state\endpoint") -ne $Active -or
            (Get-Service RouterXService).Status -ne 'Running') {
            throw "Legacy control $Code changed service state"
        }
    }
    Write-Host "Control $Code delivery=$delivery, unchanged authorization=$Expected listener=$Active"
}
$other = $null
$game = $null
function Wait-BookingMarker([string]$Marker) {
    for ($i=0; $i -lt 80; $i++) {
        if ($flow.HasExited) {Get-Content "$env:RUNNER_TEMP\flow-$mode.err"; throw "Exited before $Marker"}
        if (Test-Path "$dir\state\$Marker") {return}
        Start-Sleep -Milliseconds 200
    }
    throw "Timeout waiting for $Marker"
}
function Assert-BusyServiceStop {
    $hold = "$dir\state\hold-scan"
    $held = "$dir\state\scan-held"
    if ((Test-Path -LiteralPath $hold) -or (Test-Path -LiteralPath $held)) {throw 'Stale scan barrier'}
    $controller = Get-Service -Name $name
    try {
        Set-Content -LiteralPath $hold -Value '1'
        try {
            $timer = [Diagnostics.Stopwatch]::StartNew()
            while (!(Test-Path -LiteralPath $held)) {
                if ($timer.ElapsedMilliseconds -ge 5000) {throw 'Worker missed scan barrier'}
                Start-Sleep -Milliseconds 50
            }
            # One request. The worker cannot receive it until we release the
            # barrier, so only the SCM callback can have published StopPending.
            $controller.Stop()
            $controller.Refresh()
            if ($controller.Status -ne 'StopPending' -or $controller.CanStop -or
                !(Test-Path -LiteralPath $held) -or !(Test-Path -LiteralPath $state)) {
                throw "Stop was not acknowledged during discovery ($($controller.Status))"
            }
        } finally {
            Remove-Item -LiteralPath $hold
        }
        $controller.WaitForStatus('Stopped',[TimeSpan]::FromSeconds(5))
        foreach ($path in $held,$state,"$dir\state\target","$dir\state\route") {
            if (Test-Path -LiteralPath $path) {throw 'Busy stop left discovery state behind'}
        }
        Write-Host 'SCM StopPending observed with worker held, then Stopped after cleanup'
    } finally {
        $controller.Dispose()
    }
}
function Set-QualificationService([string]$Command, [switch]$CheckBusyStop) {
    if ($CheckBusyStop) {Assert-BusyServiceStop} else {Stop-Service $name}
    sc.exe config $name binPath= $Command
    if ($LASTEXITCODE) {throw 'Could not select the qualification service'}
    Start-Service $name
    Wait-Discovery 'idle'
}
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
    $provider=[Security.Cryptography.CngProvider]::MicrosoftSoftwareKeyStorageProvider
    $machine=[Security.Cryptography.CngKeyOpenOptions]::MachineKey
    $keyName='RouterX.Device.v1'
    if ([Security.Cryptography.CngKey]::Exists($keyName,$provider,$machine)) {throw 'Existing fixture key'}
    & "$PSScriptRoot\qualify-device.ps1" -Lab
    $pki = "$env:RUNNER_TEMP\rx-windows"
    Copy-Item -Recurse -LiteralPath "$dir\device" -Destination "$dir\device.pending"
    $nextLeaf = "$dir\device.pending\leaf.der"
    & openssl x509 -req -inform DER -in "$pki\device.csr" -CA "$pki\client.crt" -CAkey "$pki\client.key" -CAcreateserial -days 1 -extfile "$pki\client\ext" -outform DER -out $nextLeaf
    if ($LASTEXITCODE -or (Get-FileHash $nextLeaf).Hash -eq (Get-FileHash "$dir\device\leaf.der").Hash) {
        throw 'Expected a distinct certificate for the enrolled key'
    }
    & "$dir\routerx-service.exe" --verify-device
    if ($LASTEXITCODE) {throw 'Replacement profile did not pass enrollment verification'}
    Copy-Item -Recurse "$env:RUNNER_TEMP\rx-windows\server" -Destination $dir
    Copy-Item -Recurse "$env:RUNNER_TEMP\rx-windows\unrelated" -Destination "$dir\hop"
    Set-Content -LiteralPath "$dir\hop\server-name" -Value 'relay.routerx.test' -Encoding ascii
    foreach ($scenario in "udp","tcp","udp6","tcp6","adaptive6","regional","profile-change","disconnect","key-change","parallel-udp","parallel-udp6","parallel-tcp","parallel-tcp6","via-udp","via-udp6","auto","measured","lobby-udp","lobby-tcp6","power","redirect","redirect6","redirect-udp","redirect-udp6","booking-denied","booking-session","booking-queued-on","booking-queued-off","device-revoke"){
        $mode = if ($scenario -eq 'profile-change') {'disconnect'} else {$scenario}
        $sessionCase = $mode -in 'booking-session','booking-queued-on','booking-queued-off'
        $queued = $mode -like 'booking-queued-*'
        if ($scenario -eq 'power') {
            . "$PSScriptRoot/../../desktop/network-state.ps1"
            $beforePower=Get-InstallationNetworkState
            Assert-GameFilters $false
            $build = cargo test --locked --release --bin routerx-service --no-run --message-format=json
            if ($LASTEXITCODE) {throw 'Session test binary unavailable'}
            $tests = @($build | ForEach-Object {ConvertFrom-Json $_} | Where-Object {
                $_.reason -eq 'compiler-artifact' -and $_.profile.test -and $_.executable -and $_.target.name -eq 'routerx-service'
            })
            if ($tests.Count -ne 1) {throw 'Expected one service test executable'}
            Copy-Item -LiteralPath $tests[0].executable -Destination "$dir\session-test.exe"
        }
        if ($scenario -in 'power','booking-session') {
            Set-QualificationService ('"' + $dir + '\session-test.exe" --ignored --exact hosted_session_service --nocapture')
        }
        if ($scenario -eq 'key-change') {
            Move-Item "$dir\state\echoed" "$dir\other\disconnect-echo"
        }
        $flow = Start-Process "$dir\fixture.exe" -ArgumentList @(('"'+$dir+'"'),$mode) -WindowStyle Hidden -PassThru -RedirectStandardOutput "$env:RUNNER_TEMP\flow-$mode.log" -RedirectStandardError "$env:RUNNER_TEMP\flow-$mode.err"
        for ($i=0; $i -lt 50; $i++){
            if ((Get-Content "$dir\state\route" -Raw -ErrorAction SilentlyContinue) -eq "available"){break}
            Start-Sleep -Milliseconds 200
        }
        if ($i -eq 50) {throw "No approved route for $mode"}
        if (Test-Path "$dir\state\endpoint") {throw "Endpoint enabled without consent for $mode"}
        if ($scenario -eq 'disconnect') {
            # Keep the desktop snapshot from before withdrawal. The shared client
            # still checks the real SCM process and connects to the live pipe.
            $prior = New-Item -ItemType Directory -Path "$dir\other\prior"
            New-Item -ItemType Directory -Path "$prior\state" | Out-Null
            Copy-Item "$dir\state\target" "$prior\state\target"
            Assert-ProfileWithdrawal $false
            & "$dir\routerx.exe" $prior.FullName delayed-on
            if ($LASTEXITCODE -or $flow.HasExited -or (Test-Path "$dir\state\endpoint") -or
                (Get-Content "$dir\state\route" -Raw) -ne 'available') {
                throw 'Delayed approval affected the restored binding'
            }
        }
        if ($mode -eq 'udp'){
            Assert-LegacyIgnored 128 'available' $false
            & "$dir\other\routerx.exe" $dir reject
            if ($LASTEXITCODE -or (Test-Path "$dir\state\endpoint")) {throw "Wrong desktop image accepted"}
            & "$dir\routerx.exe" $dir stale
            if ($LASTEXITCODE -or (Test-Path "$dir\state\endpoint")) {throw "Stale target accepted"}
            & "$dir\routerx.exe" $dir off
            if ($LASTEXITCODE) {throw "Disconnect action rejected"}
        }
        if ($sessionCase) {
            $old=New-Item -ItemType Directory -Path "$dir\other\$mode"
            New-Item -ItemType Directory -Path "$old\state" | Out-Null
            Copy-Item "$dir\state\target" "$old\state\target"
            $before=[IO.File]::ReadAllBytes("$old\state\target")
            $servicePid=(Get-CimInstance Win32_Service -Filter "Name='RouterXService'").ProcessId
            if ($queued) {
                $command=$mode.Substring('booking-'.Length)
                Set-Content "$dir\state\$command" '1'
            }
        }
        if ($mode -eq 'booking-denied') {
            # Valid pipe, process and selection, but an ineligible comparison
            # request. Receipt of an IPC command is not session approval.
            & "$dir\routerx.exe" $dir managed-compare
            if ($LASTEXITCODE) {throw 'Expected authenticated comparison request'}
            for ($i=0; $i -lt 25; $i++) {
                if ((Get-Content "$dir\state\booking" -Raw -ErrorAction SilentlyContinue) -eq 'denied') {break}
                Start-Sleep -Milliseconds 100
            }
            if ($i -eq 25 -or (Get-Content "$dir\state\route" -Raw) -ne 'available' -or
                (Test-Path "$dir\state\endpoint","$dir\state\metrics","$dir\state\comparison" | Where-Object {$_})) {
                throw 'Booking override reached forwarding or did not fail closed'
            }
            Write-Host 'AUTO1 rejected comparison on an authenticated fixed booking before fresh Auto consent'
        }
        $action = if ($mode -eq "adaptive6") {"4"} elseif ($mode -eq "udp") {"16"} elseif ($mode -like "redirect*") {"redirect"} elseif ($sessionCase -or $mode -in 'device-revoke','booking-denied') {'managed'} else {"on"}
        & "$dir\routerx.exe" $dir $action
        if ($LASTEXITCODE) {throw "Authenticated connect rejected"}
        if ($mode -eq 'power') {
            $servicePid=(Get-CimInstance Win32_Service -Filter "Name='RouterXService'").ProcessId
            Wait-BookingMarker 'power-idle'
            Wait-Discovery "detected $($flow.Id)"
            if (!$servicePid -or (Get-CimInstance Win32_Service -Filter "Name='RouterXService'").ProcessId -ne $servicePid -or
                (Get-Content "$dir\state\route" -Raw) -ne 'available' -or (Test-Path "$dir\state\endpoint")) {
                throw 'Resume restarted the service or restored consent'
            }
            Assert-GameFilters $false
            Assert-InstallationNetworkState $beforePower 'resume before fresh approval'
            & "$dir\routerx.exe" $dir on
            if ($LASTEXITCODE) {throw 'Fresh approval after resume failed'}
        }
        if ($sessionCase) {
            if ($queued) {
                Wait-BookingMarker 'queue-ready'
                $expected=if ($command -eq 'queued-on') {'128'} else {'129'}
                $errors="$env:RUNNER_TEMP\$command.err"
                & "$dir\routerx.exe" $dir $command 2> $errors
                if ($LASTEXITCODE -or (Get-Content "$dir\state\queue-observed" -Raw) -ne $expected -or
                    (Get-Content $errors -Raw) -notmatch 'response availability failed, OS status Some\((109|232|233)\)') {
                    Get-Content $errors
                    throw "Expected an unread $command and pipe closure without acknowledgment"
                }
                Write-Host "Observed authenticated $command on retiring pipe before notification, closed without acknowledgment"
            }
            Wait-BookingMarker 'session-released'
            Wait-BookingMarker 'session-held.observed'
            for ($i=0; $i -lt 50; $i++) {
                if ((Get-Content "$dir\state\route" -Raw) -eq 'available') {break}
                Start-Sleep -Milliseconds 200
            }
            $after=[IO.File]::ReadAllBytes("$dir\state\target")
            if ($i -eq 50 -or $before.Length -ne 68 -or $after.Length -ne 68 -or
                [BitConverter]::ToInt32($after,0) -ne $flow.Id -or
                [BitConverter]::ToInt32($before,0) -ne $flow.Id -or
                [BitConverter]::ToString($after,36) -ne [BitConverter]::ToString($before,36) -or
                [BitConverter]::ToString($after,4,32) -eq [BitConverter]::ToString($before,4,32)) {
                throw 'Expected a new pipe identity for the same process and game'
            }
            & "$dir\routerx.exe" $old.FullName delayed-managed
            if ($LASTEXITCODE -or (Get-Content "$dir\state\route" -Raw) -ne 'available' -or
                (Test-Path "$dir\state\endpoint","$dir\state\metrics","$dir\state\booking" | Where-Object {$_})) {
                throw 'Previous session approval reached the new worker'
            }
            Set-Content "$dir\state\fresh-consent" '1'
            & "$dir\routerx.exe" $dir managed
            if ($LASTEXITCODE) {throw 'Fresh consent failed'}
            Wait-BookingMarker 'other-logon.observed'
            & "$dir\routerx.exe" $old.FullName delayed-off
            if ($LASTEXITCODE -or (Get-Content "$dir\state\route" -Raw) -ne 'requested' -or
                (Get-CimInstance Win32_Service -Filter "Name='RouterXService'").ProcessId -ne $servicePid) {
                throw 'Previous session disconnect affected fresh consent'
            }
            Set-Content "$dir\state\stale-rejected" '1'
            Wait-BookingMarker 'fresh-confirmed'
            & "$dir\routerx.exe" $dir off
            if ($LASTEXITCODE) {throw 'Fresh disconnect failed'}
        }
        if ($mode -eq 'booking-denied') {
            foreach ($marker in 'seat-closed','renewal-held') {
                for ($i=0; $i -lt 80; $i++) {
                    if ($flow.HasExited) {Get-Content "$env:RUNNER_TEMP\flow-$mode.err"; throw "Exited before $marker"}
                    if ((Test-Path "$dir\state\$marker") -and
                        ($marker -eq 'renewal-held' -or (Get-Content "$dir\state\route" -Raw) -eq 'available')) {break}
                    Start-Sleep -Milliseconds 200
                }
                if ($i -eq 80) {throw "Timeout waiting for $marker"}
                if ($marker -eq 'seat-closed') {
                    for ($i=0; $i -lt 8; $i++) {
                        if ((Test-Path "$dir\state\endpoint","$dir\state\metrics" | Where-Object {$_}) -or
                            (Get-Content "$dir\state\booking" -Raw) -ne 'denied') {throw 'Withdrawn seat resumed without consent'}
                        Start-Sleep -Milliseconds 200
                    }
                    & "$dir\routerx.exe" $dir managed
                } else {
                    & "$dir\routerx.exe" $dir off
                }
                if ($LASTEXITCODE) {throw "Consent command failed after $marker"}
            }
        }
        if ($mode -eq 'device-revoke') {
            for ($i=0; $i -lt 50; $i++){
                if (Test-Path "$dir\state\device-echo") {break}
                Start-Sleep -Milliseconds 200
            }
            if ($i -eq 50) {throw 'Expected active device before revocation'}
            & "$PSScriptRoot\Device.ps1" -Lab -Revoke
            for ($i=0; $i -lt 50; $i++){
                if (Test-Path "$dir\state\device-closed") {break}
                Start-Sleep -Milliseconds 200
            }
            if ($i -eq 50) {throw 'Device revocation did not withdraw consent and stop forwarding'}
            Restart-Service $name
            Wait-Discovery "detected $($flow.Id)"
            for ($i=0; $i -lt 12; $i++) {
                if ($flow.HasExited -or !(Test-Path "$dir\device.revoked") -or
                    !(Test-Path "$dir\choices\0\route.signed") -or
                    (Get-Content "$dir\state\route" -Raw) -ne 'inactive' -or
                    (Test-Path "$dir\state\target","$dir\state\endpoint","$dir\state\metrics" | Where-Object {$_})) {
                    throw 'Revoked device state failed after restart'
                }
                Start-Sleep -Milliseconds 200
            }
            Set-Content "$dir\state\device-restart-checked" '1'
        }
        if ($mode -in 'disconnect','key-change') {
            for ($i=0; $i -lt 50; $i++){
                if (Test-Path "$dir\state\echoed"){break}
                Start-Sleep -Milliseconds 200
            }
            if ($i -eq 50) {throw 'Expected active flow before disconnect'}
            if ($scenario -eq 'key-change') {
                $before=(Get-CimInstance Win32_Service -Filter "Name='RouterXService'").ProcessId
                if (!$before -or $flow.HasExited -or !(Test-Path "$dir\state\endpoint") -or
                    !(Test-Path "$dir\state\target")) {throw 'Expected live consent before key change'}
                $oldTarget=(Get-FileHash "$dir\state\target").Hash
                $priorKey=New-Item -ItemType Directory -Path "$dir\other\prior-key"
                New-Item -ItemType Directory -Path "$priorKey\state" | Out-Null
                Copy-Item "$dir\state\target" "$priorKey\state\target"
                $old=[Security.Cryptography.CngKey]::Open($keyName,$provider,$machine)
                try {
                    $options=[Security.Cryptography.CngKeyCreationParameters]::new()
                    $options.Provider=$provider
                    $options.KeyCreationOptions=[Security.Cryptography.CngKeyCreationOptions]'MachineKey, OverwriteExistingKey'
                    $options.KeyUsage=[Security.Cryptography.CngKeyUsages]::Signing
                    $options.ExportPolicy=[Security.Cryptography.CngExportPolicies]::None
                    $new=[Security.Cryptography.CngKey]::Create([Security.Cryptography.CngAlgorithm]::ECDsaP256,$keyName,$options)
                    try {
                        $format=[Security.Cryptography.CngKeyBlobFormat]::EccPublicBlob
                        if ([Convert]::ToBase64String($old.Export($format)) -ceq [Convert]::ToBase64String($new.Export($format))) {
                            throw 'Expected distinct software key'
                        }
                    } finally { $new.Dispose() }
                } finally { $old.Dispose() }
                for ($i=0; $i -lt 50; $i++) {
                    if ((Get-Content "$dir\state\route" -Raw -ErrorAction SilentlyContinue) -eq 'inactive' -and
                        !(Test-Path "$dir\state\target","$dir\state\endpoint","$dir\state\metrics" | Where-Object {$_})) {break}
                    Start-Sleep -Milliseconds 200
                }
                if ($i -eq 50 -or (Get-CimInstance Win32_Service -Filter "Name='RouterXService'").ProcessId -ne $before) {
                    throw 'Key replacement failed to withdraw live consent in process'
                }
                Write-Host 'Distinct CNG key withdrew live consent with unchanged profile'
            } elseif ($scenario -eq 'profile-change') {
                Assert-ProfileWithdrawal $true
                Move-Item -LiteralPath "$dir\state\echoed" -Destination "$dir\other\profile-echo"
            } else {
                & "$dir\routerx.exe" $prior.FullName delayed-off
                if ($LASTEXITCODE -or $flow.HasExited) {throw 'Delayed disconnect affected the restored binding'}
                Assert-LegacyIgnored 129 'requested' $true
                & "$dir\routerx.exe" $dir off
                if ($LASTEXITCODE) {throw 'Authenticated disconnect failed'}
            }
        }
        if ($scenario -eq 'key-change') {
            Stop-Service $name
            $oldGrant=(Get-FileHash "$dir\client\game.grant").Hash
            Move-Item "$dir\device.pending" "$dir\other\old-pending"
            Move-Item "$dir\device" "$dir\other\old-device"
            Move-Item "$pki\device.csr" "$pki\old.csr"
            & "$PSScriptRoot\qualify-device.ps1" -Lab -Reenroll
            if ((Get-FileHash "$dir\client\game.grant").Hash -ne $oldGrant) {throw 'Grant changed during enrollment'}
            Start-Service $name
            Wait-Discovery "detected $($flow.Id)"
            for ($i=0; $i -lt 12; $i++) {
                if ($flow.HasExited -or !(Test-Path "$dir\route.signed") -or
                    (Get-Content "$dir\state\route" -Raw) -ne 'inactive' -or
                    (Test-Path "$dir\state\target","$dir\state\endpoint","$dir\state\metrics" | Where-Object {$_})) {
                    throw 'Old grant was not isolated after key replacement'
                }
                Start-Sleep -Milliseconds 200
            }
            Set-Content "$dir\state\key-restart-checked" '1'
            Wait-BookingMarker 'key-idle'
            Wait-Discovery "detected $($flow.Id)"
            if ((Get-FileHash "$dir\client\game.grant").Hash -eq $oldGrant -or
                !(Test-Path "$dir\state\target") -or
                (Get-FileHash "$dir\state\target").Hash -eq $oldTarget -or
                (Get-Content "$dir\state\route" -Raw) -ne 'available' -or
                (Test-Path "$dir\state\endpoint","$dir\state\metrics" | Where-Object {$_})) {
                throw 'Reissued grant must wait for fresh consent'
            }
            & "$dir\routerx.exe" $priorKey.FullName delayed-on
            if ($LASTEXITCODE -or $flow.HasExited -or (Test-Path "$dir\state\endpoint")) {
                throw 'Pre-rotation approval affected the reissued route'
            }
            Set-Content "$dir\state\key-request" '1'
            & "$dir\routerx.exe" $dir on
            if ($LASTEXITCODE) {throw 'Fresh approval after key replacement failed'}
            Wait-BookingMarker 'key-active'
            & "$dir\routerx.exe" $priorKey.FullName delayed-off
            if ($LASTEXITCODE -or $flow.HasExited -or !(Test-Path "$dir\state\endpoint")) {
                throw 'Pre-rotation disconnect affected fresh consent'
            }
            Set-Content "$dir\state\key-replay-checked" '1'
            Wait-BookingMarker 'key-echo'
            Set-Content "$dir\state\key-disconnect" '1'
            & "$dir\routerx.exe" $dir off
            if ($LASTEXITCODE) {throw 'Fresh disconnect after key replacement failed'}
        }
        $deadline = if ($mode -like "lobby-*") {110000} else {35000}
        if (!$flow.WaitForExit($deadline)) {throw "SCM connection timeout"}
        Get-Content "$env:RUNNER_TEMP\flow-$mode.log"
        if ($flow.ExitCode) {Get-Content "$env:RUNNER_TEMP\flow-$mode.err"; throw "service forwarding failed for $mode"}
        Wait-Discovery "idle"
        if ($mode -eq 'power') {
            Assert-GameFilters $false
            Assert-InstallationNetworkState $beforePower 'resumed game exit'
            Set-QualificationService ('"' + $dir + '\routerx-service.exe"') -CheckBusyStop
        }
        if ($sessionCase) {
            # Archive this run's markers so the next session cannot inherit evidence.
            $markers=@('session-held.observed','session-released','fresh-consent','other-logon.observed','stale-rejected','fresh-confirmed')
            if ($queued) {$markers+=@($command,'queue-ready','queue-observed')}
            foreach ($marker in $markers) {
                Move-Item -LiteralPath "$dir\state\$marker" -Destination $old.FullName
            }
            if ($mode -eq 'booking-queued-off') {
                Set-QualificationService ('"' + $dir + '\routerx-service.exe"')
            }
        }
    }
    Restart-Service $name
    Wait-Discovery 'idle'
    Stop-Service $name
    if ((Test-Path $state) -or (Test-Path "$dir\state\target")) {throw 'Stale discovery state'}
} finally {
    foreach ($process in $other,$game) {
        if ($process -and !$process.HasExited) {Stop-Process -InputObject $process}
    }
    Stop-Service $name -ErrorAction SilentlyContinue
    Remove-Service -Name $name
}
