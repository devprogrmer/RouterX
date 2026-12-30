# Only the disposable hosted NSIS installation. Use the actual WebView2 controls.
param([Parameter(Mandatory=$true)][int]$ClientId)
$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted') { throw 'Hosted runner only' }
Add-Type -AssemblyName UIAutomationClient,UIAutomationTypes
$dir = Join-Path $env:ProgramFiles RouterX
$client = Get-Process -Id $ClientId
if ($client.Path -ne "$dir\routerx.exe" -or !$client.MainWindowHandle) { throw 'Unexpected desktop' }
$root = [System.Windows.Automation.AutomationElement]::FromHandle($client.MainWindowHandle)
function Stop-InstalledRouterX([string]$phase) {
    $controller=Get-Service -Name RouterXService
    $watch=[Diagnostics.Stopwatch]::StartNew()
    try {
        if ($controller.Status -ne 'Running') {throw "Unexpected initial SCM state in $phase"}
        $controller.Stop()
        $controller.WaitForStatus('Stopped',[TimeSpan]::FromSeconds(30))
        Write-Host "SCM stop phase=$phase elapsed_ms=$($watch.ElapsedMilliseconds)"
    } catch {
        $state=Get-CimInstance Win32_Service -Filter "Name='RouterXService'" -ErrorAction SilentlyContinue
        Write-Host "SCM stop failed phase=$phase state=$($state.State) pid=$($state.ProcessId) checkpoint=$($state.CheckPoint) wait_hint=$($state.WaitHint) elapsed_ms=$($watch.ElapsedMilliseconds)"
        throw
    } finally {
        $controller.Dispose()
    }
}
function Invoke-DesktopButton([string]$Label, [switch]$SelectGame, [switch]$WaitOnly, [switch]$AfterRefresh) {
    $filter = [System.Windows.Automation.PropertyCondition]::new(
        [System.Windows.Automation.AutomationElement]::ControlTypeProperty,
        [System.Windows.Automation.ControlType]::Button)
    for ($i=0; $i -lt 48; $i++) {
        $buttons = $root.FindAll([System.Windows.Automation.TreeScope]::Descendants,$filter)
        foreach ($button in $buttons) {
            # Refresh can replace WebView2 buttons between enumeration and lookup.
            # Retry reads only. Never replay a toggle or click.
            try {
                $name = $button.Current.Name
                if (!$name -or $name.Trim() -ne $Label -or !$button.Current.IsEnabled) {continue}
                if ($SelectGame -and !$WaitOnly) {
                    $toggle = $null
                    if (!$button.TryGetCurrentPattern([System.Windows.Automation.TogglePattern]::Pattern, [ref]$toggle)) {break}
                    $state = $toggle.Current.ToggleState
                }
            } catch [System.Windows.Automation.ElementNotAvailableException] {
                continue
            }
            if ($WaitOnly) {return}
            if ($SelectGame) {
                # WebView2 exposes aria-pressed buttons through TogglePattern.
                if ($state -ne [System.Windows.Automation.ToggleState]::Off) {
                    if ($AfterRefresh) {break}
                    throw 'Game was already selected after refresh'
                }
                $toggle.Toggle()
                for ($attempt=0; $attempt -lt 20; $attempt++) {
                    if ($toggle.Current.ToggleState -eq [System.Windows.Automation.ToggleState]::On) {
                        Write-Host 'Installed game selection changed from off to on'
                        return
                    }
                    Start-Sleep -Milliseconds 100
                }
                throw 'Installed game selection was not acknowledged'
            }
            $button.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern).Invoke()
            Write-Host "Invoked installed desktop button $Label"
            return
        }
        Start-Sleep -Milliseconds 250
    }
    throw "Button $Label unavailable among $($buttons.Count) buttons"
}

. "$PSScriptRoot/installed-frame.ps1"
Invoke-DesktopButton 'English' -WaitOnly
Save-InstalledFrame 'fa-dark-home'
Invoke-DesktopButton 'English'
Invoke-DesktopButton 'Compact view' -WaitOnly
Save-InstalledFrame 'en-dark-home'
$frameHandle=$client.MainWindowHandle
function Assert-FrameState([bool]$Zoomed,[bool]$Iconic) {
    for ($i=0;$i -lt 40;$i++) {
        if ([InstalledFrame]::IsZoomed($frameHandle) -eq $Zoomed -and
            [InstalledFrame]::IsIconic($frameHandle) -eq $Iconic) { return }
        Start-Sleep -Milliseconds 100
    }
    throw "Unexpected native state zoomed=$Zoomed iconic=$Iconic"
}
if (![InstalledFrame]::ResizeAndRestore($frameHandle)) {throw 'Native resize or restore failed'}
Invoke-DesktopButton 'Maximize window'
Assert-FrameState $true $false
Invoke-DesktopButton 'Restore window'
Assert-FrameState $false $false
Invoke-DesktopButton 'Minimize window'
Assert-FrameState $false $true
[void][InstalledFrame]::ShowWindow($frameHandle,9)
Assert-FrameState $false $false
Invoke-DesktopButton 'Switch theme'
Save-InstalledFrame 'en-light-home'
Invoke-DesktopButton 'Library'
Invoke-DesktopButton 'List' -WaitOnly
Save-InstalledFrame 'en-light-library'
Invoke-DesktopButton 'Switch theme'
Save-InstalledFrame 'en-dark-library'
Invoke-DesktopButton 'Home'
Invoke-DesktopButton 'Compact view' -WaitOnly
Copy-Item -Recurse "$env:RUNNER_TEMP\rx-installer\server" -Destination $dir
. "$PSScriptRoot/network-state.ps1"
function Assert-RouteRecovery {
    $record=Get-CimInstance Win32_Service -Filter "Name='RouterXService'"
    if ($record.State -ne 'Running' -or $record.ProcessId -le 4) {throw 'RouterX is offline'}
    $process=Get-Process -Id $record.ProcessId
    $null=$process.Handle
    if ($process.Path -ne "$dir\routerx-service.exe") {throw 'Refuse to interrupt another service'}
    if (!(Test-Path "$dir\state\metrics")) {throw 'Missing live telemetry before interruption'}
    Assert-GameFilters $true
    $reports=@{}
    foreach ($entry in 'discovery','target','route','endpoint','metrics') {
        $reports[$entry]=[IO.File]::ReadAllBytes("$dir\state\$entry")
        if (!$reports[$entry].Length) {throw "Missing live $entry snapshot"}
    }
    # Terminate only the newly installed fixture service on this disposable VM.
    $process.Kill()
    if (!$process.WaitForExit(5000)) {throw 'Service did not exit'}
    for ($j=0; $j -lt 60; $j++) {
        Start-Sleep -Milliseconds 250
        $next=Get-CimInstance Win32_Service -Filter "Name='RouterXService'"
        if ($next.State -eq 'Running' -and $next.ProcessId -ne $record.ProcessId -and
            (Get-Content "$dir\state\route" -Raw -ErrorAction SilentlyContinue) -eq 'available') {break}
    }
    if ($j -eq 60) {throw 'SCM failed to recover the registered service'}
    for ($j=0; $j -lt 12; $j++) {
        if (!(Test-Path "$dir\route.signed") -or (Test-Path "$dir\state\endpoint") -or
            (Test-Path "$dir\state\metrics") -or (Get-Content "$dir\state\route" -Raw) -ne 'available' -or
            (Get-Content "$dir\state\discovery" -Raw) -ne "detected $($game.Id)") {
            throw 'Stale telemetry, lost game or unauthorized listener after recovery'
        }
        Start-Sleep -Milliseconds 200
    }
    Assert-GameFilters $false
    # Model a cold service start with stale disk state. Do not reboot the runner.
    $recovered=(Get-FileHash "$dir\state\target").Hash
    Stop-InstalledRouterX 'recovered'
    foreach ($entry in $reports.Keys) {
        if (Test-Path "$dir\state\$entry") {throw "Service stop left $entry behind"}
        [IO.File]::WriteAllBytes("$dir\state\$entry",$reports[$entry])
    }
    $stale=(Get-FileHash "$dir\state\target").Hash
    if ($stale -eq $recovered) {throw 'Crash recovery reused a consent pipe'}
    Set-Content "$dir\state\comparison" '0 1 2 3'
    Set-Content "$dir\state\booking" 'stale'
    Start-Service RouterXService
    for ($j=0; $j -lt 40; $j++) {
        if ((Get-Content "$dir\state\route" -Raw -ErrorAction SilentlyContinue) -eq 'available' -and
            (Get-Content "$dir\state\discovery" -Raw -ErrorAction SilentlyContinue) -eq "detected $($game.Id)") {break}
        Start-Sleep -Milliseconds 200
    }
    if ($j -eq 40 -or $game.HasExited -or (Get-FileHash "$dir\state\target").Hash -in @($stale,$recovered)) {
        throw 'Cold start did not discover the same game with a fresh consent channel'
    }
    foreach ($entry in 'metrics','endpoint','booking','comparison') {
        if (Test-Path "$dir\state\$entry") {throw "Cold start retained $entry"}
    }
    Assert-GameFilters $false
    Write-Host 'Cold SCM start cleared stale reports and rotated consent for the same running game'
    Set-Content "$dir\state\recovery-checked" '1'
    Write-Host 'Recovered service with original game and grant, no listener or telemetry before new consent'
}

$baseline=Get-InstallationNetworkState
foreach ($case in 'recover','disconnect','shutdown','withdrawal','booking') {
    $marker=if ($case -eq 'recover') {'active-before-crash'} else {'echoed'}
    if ($case -in 'withdrawal','booking') {
        $marker=if ($case -eq 'booking') {'booked-echo'} else {'managed-echo'}
        $key='Software\Microsoft\Windows\CurrentVersion\App Paths\fixture.exe'
        if (Test-Path "HKCU:\$key") {throw 'Fixture registration already exists'}
        $registration=[Microsoft.Win32.Registry]::CurrentUser.CreateSubKey($key)
        $registration.SetValue('',"$dir\fixture.exe")
        $registration.Dispose()
    }
    if ($case -eq 'withdrawal') {
        & "$dir\fixture.exe" $dir helper
        $rows=@(& "$dir\routerx-service.exe" --desktop-games)
        if ($LASTEXITCODE -or $rows.Count -ne 1 -or $rows[0] -notmatch '^rx-games/1 8 ') {throw 'Helper became selectable'}
        # A scan started for the helper can otherwise finish after revision 9
        # is published. The following metadata refresh then clears selection.
        $empty = [System.Windows.Automation.PropertyCondition]::new(
            [System.Windows.Automation.AutomationElement]::NameProperty,'No approved builds found.')
        for ($i=0; $i -lt 48; $i++) {
            if ($root.FindFirst([System.Windows.Automation.TreeScope]::Descendants,$empty)) {break}
            Start-Sleep -Milliseconds 250
        }
        if ($i -eq 48) {throw 'Desktop did not show the empty helper catalog'}
        Write-Host 'Installed desktop excluded the helper before game publication'
    }
    $scenario=if ($case -eq 'booking') {'booking-regional'} else {$case}
    if ($case -eq 'shutdown') {
        # Require a new echo from this process, not the previous disconnect run.
        Remove-Item -LiteralPath "$dir\state\echoed"
        $scenario='disconnect'
    }
    $game = Start-Process "$dir\fixture.exe" -ArgumentList @(('"'+$dir+'"'),$scenario) -WindowStyle Hidden -PassThru -RedirectStandardOutput "$env:RUNNER_TEMP\game.log" -RedirectStandardError "$env:RUNNER_TEMP\game.err"
    try {
        # Keep a process handle available for Windows PowerShell exit-code collection.
        $null = $game.Handle
        for ($j=0; $j -lt 30; $j++) {
            if ((Get-Content "$dir\state\route" -Raw -ErrorAction SilentlyContinue) -eq 'available') {break}
            Start-Sleep -Milliseconds 200
        }
        if ($j -eq 30) {throw 'Game route missing'}
        if ($case -eq 'withdrawal') {
            $rows=@(& "$dir\routerx-service.exe" --desktop-games)
            if ($LASTEXITCODE -or $rows.Count -ne 2 -or $rows[0] -notmatch '^rx-games/1 9 ') {throw 'Desktop signing failed'}
            $target=[IO.File]::ReadAllBytes("$dir\state\target")
            if ($target.Length -ne 68 -or [BitConverter]::ToString($target,36).Replace('-','') -ne $rows[1].Split(' ')[-1]) {throw 'Discovery and service disagree on game ID'}
            # Wait until the renderer has seen the game revision. A late
            # metadata refresh correctly clears selection from the old scan.
            Invoke-DesktopButton 'fixture 1.0 eu,oce' -SelectGame
            # Start from a known pressed state. UI Automation Invoke returns
            # before React clears the choice and reloads the signed library.
            Invoke-DesktopButton 'Boost game' -WaitOnly
            Save-InstalledFrame 'en-dark-selected'
            Invoke-DesktopButton 'Refresh games'
            Invoke-DesktopButton 'fixture 1.0 eu,oce' -SelectGame -AfterRefresh
        }
        if ($case -eq 'booking') {
            # Wait for the booking snapshot before touching the replacement build.
            $book = [System.Windows.Automation.PropertyCondition]::new(
                [System.Windows.Automation.AutomationElement]::NameProperty,'Book and boost')
            for ($i=0; $i -lt 48; $i++) {
                if ($root.FindFirst([System.Windows.Automation.TreeScope]::Descendants,$book)) {break}
                Start-Sleep -Milliseconds 250
            }
            if ($i -eq 48 -or (Test-Path "$dir\state\endpoint")) {throw 'Expected a booking offer before consent'}
            Invoke-DesktopButton 'fixture 1.0 eu,oce' -SelectGame
            Invoke-DesktopButton 'oce pacific' -WaitOnly
            Invoke-DesktopButton 'eu alpha' -WaitOnly
            $wrong = [System.Windows.Automation.PropertyCondition]::new(
                [System.Windows.Automation.AutomationElement]::NameProperty,'oce unrelated')
            if ($root.FindFirst([System.Windows.Automation.TreeScope]::Descendants,$wrong)) {throw 'Mismatched regional offer became selectable'}
            Invoke-DesktopButton 'eu alpha' -SelectGame
            Save-InstalledFrame 'en-dark-regional'
            Invoke-DesktopButton 'Book and boost'
        } else {
            Invoke-DesktopButton 'Boost game'
        }
        $limit=if ($case -eq 'booking') {80} else {40}
        for ($i=0; $i -lt $limit; $i++) {
            if (Test-Path "$dir\state\$marker") {break}
            if ($game.HasExited) {throw 'Game stopped before echo'}
            Start-Sleep -Milliseconds 250
        }
        if ($i -eq $limit -or !(Test-Path "$dir\state\endpoint")) {throw 'Installed desktop failed to enable game traffic'}
        if ($case -eq 'disconnect') {
            Invoke-DesktopButton 'Disconnect' -WaitOnly
            Save-InstalledFrame 'en-dark-connected'
        }
        if ($case -eq 'recover') {Assert-RouteRecovery}
        elseif ($case -eq 'shutdown') {
            Assert-GameFilters $true
            $scm=Get-CimInstance Win32_Service -Filter "Name='RouterXService'"
            $worker=Get-Process -Id $scm.ProcessId
            $null=$worker.Handle
            if ($worker.Path -ne "$dir\routerx-service.exe" -or $game.HasExited) {throw 'Missing active service or game'}
            # SCM Stop and Shutdown share the same service handler.
            Stop-InstalledRouterX 'active'
            if (!$worker.WaitForExit(5000)) {throw 'Worker survived service shutdown'}
            foreach ($name in 'discovery','target','route','endpoint','metrics','booking','comparison') {
                if (Test-Path "$dir\state\$name") {throw "Active stop left $name"}
            }
            Assert-GameFilters $false
            Assert-InstallationNetworkState $baseline 'active service shutdown'
            Start-Service RouterXService
            Write-Host 'Live game shutdown reclaimed worker, filters and reports'
        }
        elseif ($case -eq 'withdrawal') {
            Set-Content "$dir\library.version" '10' -Encoding ascii
            [IO.File]::Replace("$dir\next.signed","$dir\library.signed","$dir\old.signed")
            [IO.File]::Replace("$dir\next.routes","$dir\routes.signed","$dir\old.routes")
            $rows=@(& "$dir\routerx-service.exe" --desktop-games)
            if ($LASTEXITCODE -or $rows.Count -ne 2 -or $rows[0] -notmatch '^rx-games/1 10 ') {throw 'Endpoint update unexpectedly revoked the installed game'}
            for ($i=0; $i -lt 50; $i++) {
                if ($game.HasExited) {throw 'Fixture stopped during catalog change'}
                if (Test-Path "$dir\state\switch-idle") {break}
                Start-Sleep -Milliseconds 200
            }
            if ($i -eq 50 -or (Test-Path "$dir\state\endpoint")) {throw 'Replacement did not wait for consent'}
            $nextTarget=[IO.File]::ReadAllBytes("$dir\state\target")
            if ($nextTarget.Length -ne 68 -or [BitConverter]::ToString($nextTarget,36).Replace('-','') -ne $rows[1].Split(' ')[-1]) {throw 'Replacement game ID mismatch'}
            Invoke-DesktopButton 'fixture 1.0 eu,oce' -SelectGame
            Invoke-DesktopButton 'Boost game' -WaitOnly
            if (Test-Path "$dir\state\endpoint") {throw 'Selection alone activated the replacement'}
            Set-Content "$dir\state\switch-request" '1' -Encoding ascii
            Invoke-DesktopButton 'Boost game'
        }
        else {Invoke-DesktopButton 'Disconnect'}
        if (!$game.WaitForExit(12000) -or $game.ExitCode -ne 0) {throw 'Active endpoint did not disconnect'}
        if ($case -eq 'withdrawal') {
            # Wait for the service to see the complete pair, even if a partial
            # install already closed the worker. Replay both old signed files.
            for ($i=0; $i -lt 30; $i++) {
                if ((Test-Path "$dir\catalog.floor") -and [IO.File]::ReadAllBytes("$dir\catalog.floor")[7] -eq 10) {break}
                Start-Sleep -Milliseconds 200
            }
            if ($i -eq 30) {throw 'Service did not persist revision 10'}
            Copy-Item "$dir\old.signed" "$dir\library.signed" -Force
            Copy-Item "$dir\old.routes" "$dir\routes.signed" -Force
            Set-Content "$dir\library.version" '9' -Encoding ascii
            $rows=@(& "$dir\routerx-service.exe" --desktop-games)
            if ($LASTEXITCODE -ne 1 -or $rows.Count) {throw 'Replayed catalog became selectable'}
            Write-Host 'Installed scanner rejected complete signed rollback from 10 to 9'
            Set-Content "$dir\library.version" '11' -Encoding ascii
            [IO.File]::Replace("$dir\retired.signed","$dir\library.signed","$dir\previous.signed")
            [IO.File]::Replace("$dir\retired.routes","$dir\routes.signed","$dir\previous.routes")
            $rows=@(& "$dir\routerx-service.exe" --desktop-games)
            if ($LASTEXITCODE -or $rows.Count -ne 1 -or $rows[0] -notmatch '^rx-games/1 11 ') {throw 'Revoked build remained selectable'}
        }
        Get-Content "$env:RUNNER_TEMP\game.log"
        if ((Test-Path "$dir\state\endpoint") -or (Test-Path "$dir\route.signed")) {throw 'Game state survived withdrawal'}
        if ($case -eq 'disconnect') {Write-Host 'Installed desktop forwarded game traffic and disconnected'}
        $discovery="$dir\state\discovery"
        for ($j=0; $j -lt 30; $j++){
            # SCM reports Running before the first discovery scan. Only the
            # shutdown case deliberately removed the previous report.
            if ($case -ne 'shutdown' -or (Test-Path -LiteralPath $discovery -PathType Leaf)) {
                if ((Get-Content -LiteralPath $discovery -Raw) -eq 'idle') {break}
            }
            Start-Sleep -Milliseconds 200
        }
        if ($j -eq 30) {throw "Service did not report idle after $case"}
    } finally {
        if ($case -in 'withdrawal','booking') {Remove-Item -LiteralPath "HKCU:\$key"}
        if (!$game.HasExited) {Stop-Process -InputObject $game -Force}
        Get-Content "$env:RUNNER_TEMP\game.err"
    }
}
Confirm-InstalledFrames
