param([switch]$QualificationWorker)
$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted') {throw 'Hosted only'}
if (!$QualificationWorker) {
    # Keep the actual installer, UI and recovery assertions in one child.
    # Inherit the runner's output handles so a hung stage remains visible.
    $start=[Diagnostics.ProcessStartInfo]::new((Join-Path $PSHOME 'pwsh.exe'))
    $start.UseShellExecute=$false
    foreach ($arg in '-NoProfile','-NonInteractive','-File',$PSCommandPath,'-QualificationWorker') {
        $start.ArgumentList.Add($arg)
    }
    function Wait-QualificationWorker($Child,[int]$LimitMs) {
        $timer=[Diagnostics.Stopwatch]::StartNew()
        while ($timer.ElapsedMilliseconds -lt $LimitMs) {
            $remaining=[int][Math]::Max(1L, $LimitMs-$timer.ElapsedMilliseconds)
            if ($Child.WaitForExit([Math]::Min(15000,$remaining))) {
                if ($timer.ElapsedMilliseconds -ge $LimitMs) {return $false}
                return $true
            }
            Write-Host "Desktop qualification pending elapsed_s=$([int]$timer.Elapsed.TotalSeconds)"
        }
        return $false
    }
    if (Wait-QualificationWorker $null 0) {throw 'Expired worker deadline accepted'}
    $child=[Diagnostics.Process]::Start($start)
    try {
        if (!(Wait-QualificationWorker $child 600000)) {
            # Only the disposable qualification process. SCM and Windows
            # Installer remain OS-owned. Never force a service transition.
            if (!$child.HasExited) { $child.Kill() }
            throw 'Desktop qualification deadline exceeded. Inspect the last emitted stage.'
        }
        if ($child.ExitCode -ne 0) {throw "Desktop qualification failed with exit $($child.ExitCode)"}
        if (!(Test-Path -LiteralPath 'verified/windows-inputs.json' -PathType Leaf)) {
            throw 'Desktop worker exited before completing evidence'
        }
    } finally { $child.Dispose() }
    return
}
Write-Host 'Desktop stage: baseline and package verification'
$candidates=@(Get-ChildItem src-tauri/target/release/bundle/nsis/*.exe)
if ($candidates.Count -ne 1) {throw 'Expected exactly one candidate installer'}
$installer=$candidates[0]
$dir=Join-Path $env:ProgramFiles RouterX
function Assert-DesktopStartupDefault {
    $run='HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
    if ((Test-Path $run) -and ((Get-Item $run).GetValueNames() -contains 'RouterX Desktop')) {
        throw 'Unexpected desktop startup registration without user opt-in'
    }
}
Assert-DesktopStartupDefault
if (Get-Service RouterXService -ErrorAction SilentlyContinue) {throw "Preexisting service"}
if (Test-Path $dir) {throw 'Unexpected existing installation'}
. "$PSScriptRoot/network-state.ps1"
. "$PSScriptRoot/driver-free.ps1"
foreach ($sample in 'routerx-wfp.sys','renamed.inf','driver.cat','Wintun.dll','WireGuard.dll') {
    if (!(Test-DriverArtifact $sample)) {throw 'Driver exclusion control failed'}
}
Assert-DriverFreeHost 'baseline'
$networkBeforeInstall=Get-InstallationNetworkState
Assert-GameFilters $false
$prior=Join-Path $env:RUNNER_TEMP 'rx-prior'
function Get-BundledDesktopHash([string]$Bundle,[string]$Folder,[string]$ServiceHash) {
    # Inspect the final NSIS payload independently of the installed files.
    # The bundler patches routerx.exe during packaging.
    $extract=Join-Path $prior $Folder
    New-Item -ItemType Directory -Path $extract | Out-Null
    & 7z.exe e $Bundle '-r' 'routerx.exe' 'routerx-service.exe' "-o$extract" -aou -y | Out-Host
    if ($LASTEXITCODE -ne 0 -or @(Get-ChildItem -LiteralPath $extract -File).Count -ne 2) {throw 'Invalid NSIS payload'}
    if ((Get-FileHash "$extract\routerx-service.exe").Hash -ne $ServiceHash) {throw 'Unexpected embedded service'}
    $hash=(Get-FileHash "$extract\routerx.exe").Hash
    Write-Host "Verified $Folder service and extracted desktop SHA-256 $hash"
    return $hash
}
$oldService=(Get-FileHash ../startup-reference/windows/service/target/release/routerx-service.exe).Hash
$newService=(Get-FileHash ../windows/service/target/release/routerx-service.exe).Hash
if ($oldService -eq $newService) {throw 'Expected distinct service builds'}
$old=@{
    Installer="$prior\baseline.exe"
    InstallerHash=(Get-FileHash "$prior\baseline.exe").Hash
    AppHash=Get-BundledDesktopHash "$prior\baseline.exe" 'old' $oldService
    ServiceHash=$oldService
    Version='0.0.0'
}
$new=@{
    Installer=$installer.FullName
    InstallerHash=(Get-FileHash $installer.FullName).Hash
    AppHash=Get-BundledDesktopHash $installer.FullName 'candidate' $newService
    ServiceHash=$newService
    Version=(Get-Content src-tauri/tauri.conf.json -Raw | ConvertFrom-Json).version
}
if ($new.AppHash -ne (Get-FileHash src-tauri/target/release/routerx.exe).Hash) {Write-Host 'NSIS payload differs from unpackaged target executable'}
if ($old.AppHash -eq $new.AppHash) {throw 'Expected distinct desktop builds'}
Assert-DriverFreeBundle $new.Installer
& "$PSScriptRoot/capture-setup.ps1" -Installer $new.Installer -Digest $new.InstallerHash
Write-Host 'Desktop stage: Store and clean installation'
& "$PSScriptRoot/qualify-store.ps1" -Payload "$prior\candidate"
$setup=Start-Process $new.Installer -ArgumentList '/S' -Wait -PassThru -WindowStyle Hidden
if ($setup.ExitCode) {throw 'Clean candidate install failed'}
Assert-DriverFreeInstall 'clean install' $new
$nativeRelease=& "$PSScriptRoot/qualify-native.ps1" $new "$prior\candidate" "$dir\uninstall.exe"
# Enroll exactly once on a device-aware NSIS build. The pinned predecessor
# predates CNG support and must preserve the profile without interpreting it.
. "$PSScriptRoot/msi-lab/device-continuity.ps1"
Copy-Item ../windows/service/target/release/examples/fixture.exe $dir
& "$dir\fixture.exe" $dir
if ($LASTEXITCODE) {throw 'Device authority fixture failed'}
& ../windows/service/qualify-device.ps1
$identity=Get-MigrationIdentity $dir
Assert-MigrationIdentity $dir $identity 'NSIS enrollment'
$remove=Start-Process "$dir\uninstall.exe" -ArgumentList '/S' -Wait -PassThru -WindowStyle Hidden
if ($remove.ExitCode -or (Get-Service RouterXService -ErrorAction SilentlyContinue) -or
    (Test-Path "$dir\routerx.exe") -or (Test-Path "$dir\routerx-service.exe")) {throw 'Clean removal failed'}
Assert-DriverFreeHost 'clean removal'
Assert-MigrationIdentity $dir $identity 'NSIS clean removal'
Assert-InstallationNetworkState $networkBeforeInstall 'clean removal'
$setup=Start-Process $old.Installer -ArgumentList "/S" -Wait -PassThru -WindowStyle Hidden
if ($setup.ExitCode) {throw 'Predecessor install failed'}
Set-Content "$dir\preserve-ci" 'preserved'
Write-Host 'Desktop stage: Native predecessor recovery'
& "$PSScriptRoot/installed-native.ps1" $nativeRelease $identity $networkBeforeInstall -Baseline $old
$msiHashes=@{}
& "$PSScriptRoot/qualify-msi.ps1" -Prior $prior -Baseline $old -Candidate $new -Network $networkBeforeInstall -Identity $identity -PackageHashes $msiHashes
Write-Host 'Desktop stage: update policy and rollback'
. "$PSScriptRoot/qualify-update.ps1"
$updateSigner=[Security.Cryptography.RSA]::Create(3072)
$recoverySigner=[Security.Cryptography.RSA]::Create(3072)
try {
    $policy=@{
        update=[Convert]::ToBase64String($updateSigner.ExportParameters($false).Modulus)
        recovery=[Convert]::ToBase64String($recoverySigner.ExportParameters($false).Modulus)
        Channel='hosted-lab'
        Floor='1'
    }
    foreach ($record in $old,$new) {
        $record.Channel=$policy.Channel
        $record.Platform='windows-x64'
        $record.Expires=[DateTimeOffset]::UtcNow.AddHours(1).ToUnixTimeSeconds().ToString()
    }
    $old.Sequence='1'
    $new.Sequence='2'
    $old.Signature=./sign-release.ps1 -Record $old -Role recovery -Signer $recoverySigner -Trust $policy
    $new.Signature=./sign-release.ps1 -Record $new -Role update -Signer $updateSigner -Trust $policy
    Test-UpdatePolicy
    $bad=$new.Clone()
    $bad.InstallerHash='0'*64
    Set-LabSignature $bad update $updateSigner
    try {
        ./upgrade.ps1 -Current $old -Candidate $bad -Trust $policy
        throw 'Untrusted installer accepted'
    } catch {
        if ($_.Exception.Message -ne 'Installer digest mismatch') {throw}
    }
    $badPrior=$old.Clone()
    $badPrior.AppHash='0'*64
    Set-LabSignature $badPrior recovery $recoverySigner
    try {
        ./upgrade.ps1 -Current $badPrior -Candidate $new -Trust $policy
        throw 'Untrusted rollback image accepted'
    } catch {
        if ($_.Exception.Message -ne 'Installed image digest mismatch (desktop)') {throw}
    }
    Test-InterruptedUpgrade
    $attempt=0
    foreach ($component in 'desktop','desktop','service') {
        $attempt++
        $bad=$new.Clone()
        if ($component -eq 'desktop') {$bad.AppHash='0'*64} else {$bad.ServiceHash='0'*64}
        Set-LabSignature $bad update $updateSigner
        Write-Host "Checking rollback cycle $attempt for $component"
        try {
            ./upgrade.ps1 -Current $old -Candidate $bad -Trust $policy
            throw 'Mismatched installed image accepted'
        } catch {
            $actualApp=(Get-FileHash -LiteralPath "$dir\routerx.exe").Hash
            $actualService=(Get-FileHash -LiteralPath "$dir\routerx-service.exe").Hash
            $image=if ($actualApp -eq $old.AppHash) {'prior'} elseif ($actualApp -eq $new.AppHash) {'candidate'} else {'unknown'}
            Write-Host "Rollback cycle $attempt desktop=$image serviceRestored=$($actualService -eq $old.ServiceHash)"
            if ($_.Exception.Message -ne "Upgrade failed (Installed image digest mismatch ($component)). Prior installation restored") {throw}
            if ($image -ne 'prior' -or $actualService -ne $old.ServiceHash) {throw 'Failed to restore both prior images'}
            if (Get-ChildItem -LiteralPath $dir -Filter 'rx-rollback-*') {throw 'Rollback copy survived recovery'}
        }
    }
    Write-Host 'Rejected bad installer pin and recovered prior version after a post-install digest failure'
    Assert-DriverFreeInstall 'predecessor rollback' $old
    ./upgrade.ps1 -Current $old -Candidate $new -Trust $policy
} finally {
    $updateSigner.Dispose()
    $recoverySigner.Dispose()
}
Assert-DriverFreeInstall 'upgrade' $new
if (Get-ChildItem -LiteralPath $dir -Filter 'rx-rollback-*') {throw 'Rollback copy survived upgrade'}
if ((Get-Content "$dir\preserve-ci" -Raw).Trim() -ne 'preserved') {throw 'Protected configuration lost during upgrade'}
$exe=Join-Path $dir 'routerx.exe'

$service=Get-Service RouterXService
if ($service.Status -ne "Running") {throw "Service offline after setup"}
if ((Get-FileHash "$dir\routerx-service.exe").Hash -ne (Get-FileHash src-tauri/routerx-service.exe).Hash) {throw "Service image mismatch"}
# Same-version maintenance on the new disposable machine-wide install.
$service.Dispose()
Stop-Service RouterXService
Start-Sleep -Seconds 4
if ((Get-Service RouterXService).Status -ne 'Stopped') {throw 'Intentional stop triggered recovery'}
Assert-InstallationNetworkState $networkBeforeInstall 'intentional stop'
# Keep the original directory intact. Registration must reject a non-directory,
# and then recreate genuinely missing state even when SCM already knows us.
Rename-Item -LiteralPath "$dir\state" -NewName 'original-state'
Set-Content -LiteralPath "$dir\state" -Value 'invalid state path'
$bad=Start-Process $exe -ArgumentList '--register-service' -PassThru -WindowStyle Hidden -Wait
if (!$bad.ExitCode -or (Get-Service RouterXService).Status -ne 'Stopped') {throw 'Unsafe state path accepted'}
Rename-Item -LiteralPath "$dir\state" -NewName 'invalid-state'
$repair=Start-Process $exe -ArgumentList '--register-service' -PassThru -WindowStyle Hidden -Wait
if ($repair.ExitCode -or !(Test-Path "$dir\state" -PathType Container)) {throw 'State directory not repaired'}
Stop-Service RouterXService
Set-Content "$dir\state\route" 'requested'
Set-Content "$dir\state\endpoint" 'ready'
Set-Content "$dir\state\metrics" '0 42000 0 0'
Set-Content "$dir\state\target" 'stale'
Move-Item -LiteralPath "$dir\routerx-service.exe" -Destination "$env:RUNNER_TEMP\rx-installer\previous-service.exe"
$setup=Start-Process $installer.FullName -ArgumentList '/S' -Wait -PassThru -WindowStyle Hidden
if ($setup.ExitCode -or (Get-Service RouterXService).Status -ne 'Running') {throw 'NSIS repair failed'}
if ((Get-FileHash "$dir\routerx-service.exe").Hash -ne (Get-FileHash src-tauri/routerx-service.exe).Hash) {throw 'Repaired image mismatch'}
for ($i=0; $i -lt 32; $i++) {
    if ((Get-Content "$dir\state\route" -Raw -ErrorAction SilentlyContinue) -eq 'inactive') {break}
    Start-Sleep -Milliseconds 250
}
if ($i -eq 32 -or (Test-Path "$dir\state\metrics") -or (Test-Path "$dir\state\endpoint") -or
    (Test-Path "$dir\state\target")) {throw 'Unexpected consent or stale reports after repair'}
Write-Host 'Intentional stop, malformed state refusal, missing state repair and NSIS image restoration verified'
Assert-InstallationNetworkState $networkBeforeInstall 'installer repair'
Assert-DriverFreeInstall 'repair' $new
Assert-GameFilters $false
Assert-MigrationIdentity $dir $identity 'NSIS repair before installed controls'
Restart-Service RouterXService
for ($i=0; $i -lt 50; $i++){
    if ((Get-Content "$dir\state\discovery" -Raw -ErrorAction SilentlyContinue) -eq "idle") {break}
    Start-Sleep -Milliseconds 250
}
if ($i -eq 50) {throw "Service report missing after restart"}
$env:WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS='--force-renderer-accessibility'
# Scope cold WebView2 state and working directory to the installed client.
# Subsequent tray launches retain the default profile. No browser warmup.
$installedProfile=Join-Path $env:RUNNER_TEMP ('rx-installed-'+[guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $installedProfile -ErrorAction Stop | Out-Null
$launch=@{
    FilePath=$exe
    PassThru=$true
    WindowStyle='Normal'
    WorkingDirectory=$dir
    Environment=@{WEBVIEW2_USER_DATA_FOLDER=$installedProfile}
}
$startup=[Diagnostics.Stopwatch]::StartNew()
Write-Host 'Desktop stage: installed startup'
$client=Start-Process @launch
try {
    $observed='none'
    $ready=$false
    while ($startup.ElapsedMilliseconds -lt 20000) {
        if ($client.HasExited) {throw "Exited during startup with code $($client.ExitCode)"}
        $window=Get-Process -Id $client.Id -ErrorAction Stop
        $phase=if (!$window.MainWindowHandle) {'no window'}
               elseif ($window.MainWindowTitle -ceq 'RouterX · Loading') {'loading'}
               elseif ($window.MainWindowTitle -ceq 'RouterX · Controller') {'controller'}
               elseif ($window.MainWindowTitle -ceq 'RouterX · Navigating') {'navigating'}
               elseif ($window.MainWindowTitle -ceq 'RouterX · Starting') {'starting'}
               elseif ($window.MainWindowTitle -ceq 'RouterX · Reloading') {'reloading'}
               elseif ($window.MainWindowTitle -ceq 'RouterX · Checking') {'checking'}
               elseif ($window.MainWindowTitle -ceq 'RouterX') {'ready'}
               else {'unexpected title'}
        if ($phase -ne $observed) {
            Write-Host "Desktop startup $phase at $($startup.ElapsedMilliseconds) ms"
            $observed=$phase
        }
        if ($phase -eq 'ready' -and $startup.ElapsedMilliseconds -lt 20000) {$ready=$true;break}
        Start-Sleep -Milliseconds 200
    }
    $created=[bool](Get-ChildItem -LiteralPath $installedProfile -Force | Select-Object -First 1)
    Write-Host "Installed isolated WebView2 profile populated=$created"
    if (!$ready) {
        # Snapshot only after the fixed deadline. Never log command lines,
        # user data paths, process IDs or details from other browser trees.
        try {
            $children=@(Get-CimInstance Win32_Process -Filter "Name='msedgewebview2.exe' AND ParentProcessId=$($client.Id)" -Property ProcessId -ErrorAction Stop)
            $subprocesses=@(foreach ($browser in $children) {
                Get-CimInstance Win32_Process -Filter "Name='msedgewebview2.exe' AND ParentProcessId=$($browser.ProcessId)" -Property CommandLine,CreationDate -ErrorAction Stop
            })
            $renderers=@($subprocesses | Where-Object { $_.CommandLine -match '(?:^|\s)--type=renderer(?:\s|$)' })
            # Only report aggregate roles of this client's own browser children.
            $roles=foreach ($role in 'renderer','gpu-process','utility','crashpad-handler') {
                $count=@($subprocesses | Where-Object { $_.CommandLine -match "(?:^|\s)--type=$role(?:\s|$)" }).Count
                $first=$subprocesses | Where-Object { $_.CommandLine -match "(?:^|\s)--type=$role(?:\s|$)" } |
                    Sort-Object CreationDate | Select-Object -First 1
                if ($first -and $first.CreationDate) {
                    $offset=[math]::Round(($first.CreationDate-$client.StartTime).TotalMilliseconds)
                    Write-Host "First surviving $role created at $offset ms"
                }
                "${role}=$count"
            }
            Write-Host "WebView2 process roles: $($roles -join ', '), client CPU seconds=$([math]::Round($window.CPU,2))"
            Write-Host "WebView2 child count $($children.Count), native responding $($window.Responding)"
            Write-Host "Desktop startup browser subprocesses=$($subprocesses.Count) observed_renderers=$($renderers.Count)"
        } catch {Write-Host 'Desktop startup process snapshot unavailable'}
        throw "Desktop missed readiness deadline ($observed)"
    }
    $client.Refresh()
    if (!$created) {throw 'Installed WebView2 did not populate its isolated data folder'}
    Write-Host 'React and native IPC ready'
    if ($client.Path -ne $exe -or !$client.Modules.Count -or
        ($client.Modules | Where-Object { Test-DriverArtifact $_.ModuleName })) {
        throw 'Unexpected desktop image or driver module'
    }
    powershell.exe -NoProfile -File ./installed-controls.ps1 -ClientId $client.Id
    if ($LASTEXITCODE) {throw 'Installed control flow failed'}
    Assert-InstallationNetworkState $networkBeforeInstall 'game disconnect and service recovery'
    if (!$client.CloseMainWindow()) {throw 'Window rejected WM_CLOSE'}
    if (!$client.WaitForExit(15000)) {throw 'Process survived WM_CLOSE'}
    if ($client.ExitCode -ne 0) {throw 'Nonzero desktop exit code'}
    Write-Host 'Desktop closed cleanly'
    Assert-DesktopStartupDefault
    $registered=Get-CimInstance Win32_Service -Filter "Name='RouterXService'"
    if ($registered.StartMode -ne 'Auto' -or $registered.State -ne 'Running') {
        throw 'Desktop exit changed the service startup policy or stopped the service'
    }
    Write-Host 'Desktop startup stayed opt-in while the independent service remained automatic'
} finally {
    if (!$client.HasExited) {Stop-Process -InputObject $client}
}
# WIN4 simulates the product boot boundary. Do not reboot the hosted VM.
# The earlier cold-start case keeps the live game and desktop. Here neither
# survives, and the service must start unassisted before the new UI opens.
$oldWorker=Get-Process -Id $registered.ProcessId
$null=$oldWorker.Handle
if ($oldWorker.Path -ne "$dir\routerx-service.exe") {throw 'Unexpected service before simulated reboot'}
Stop-Service RouterXService
if (!$oldWorker.WaitForExit(5000) -or (Get-Process -Name routerx,routerx-service -ErrorAction SilentlyContinue)) {
    throw 'RouterX process survived simulated shutdown'
}
Assert-GameFilters $false
Assert-InstallationNetworkState $networkBeforeInstall 'simulated shutdown'
$volatile='target','metrics','endpoint','comparison','booking'
foreach ($item in $volatile + @('route','discovery')) {
    $path=Join-Path "$dir\state" $item
    if (Test-Path -LiteralPath $path) {throw "Stale $item at shutdown"}
    Set-Content -LiteralPath $path -Value 'stale-before-boot' -Encoding ascii -NoNewline
}
Start-Service RouterXService
function Assert-FreshBoot([string]$Stage) {
    $workers=@(Get-Process -Name routerx-service -ErrorAction Stop)
    $scm=Get-CimInstance Win32_Service -Filter "Name='RouterXService'"
    if ($workers.Count -ne 1 -or $workers[0].Id -ne $scm.ProcessId -or
        $scm.State -ne 'Running' -or $scm.StartMode -ne 'Auto') {throw "Invalid service at $Stage"}
    foreach ($item in $volatile) {
        if (Test-Path "$dir\state\$item") {throw "Unexpected $item at $Stage"}
    }
    if ((Get-Content "$dir\state\discovery" -Raw) -cne 'idle' -or
        (Get-Content "$dir\state\route" -Raw) -cne 'inactive') {throw "Stale discovery at $Stage"}
    Assert-GameFilters $false
    Assert-InstallationNetworkState $networkBeforeInstall $Stage
}
for ($i=0; $i -lt 40; $i++) {
    if ((Get-Content "$dir\state\discovery" -Raw -ErrorAction SilentlyContinue) -ceq 'idle' -and
        (Get-Content "$dir\state\route" -Raw -ErrorAction SilentlyContinue) -ceq 'inactive') {break}
    Start-Sleep -Milliseconds 200
}
if ($i -eq 40) {throw 'Missing clean boot status'}
Assert-FreshBoot 'simulated reboot before desktop launch'
Write-Host 'Desktop stage: tray and removal'
& "$PSScriptRoot/installed-tray.ps1"
Assert-FreshBoot 'simulated reboot after desktop relaunch'
Assert-DesktopStartupDefault
function Test-StartupRemoval([string]$Command, [bool]$Owned) {
    Assert-DesktopStartupDefault
    $run='HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
    $name='RouterX Desktop'
    if (!(Test-Path $run)) { New-Item -Path $run | Out-Null }
    New-ItemProperty -LiteralPath $run -Name $name -PropertyType String -Value $Command | Out-Null
    try {
        if ((Get-Item $run).GetValue($name) -cne $Command) {throw 'Startup fixture missing'}
        $uninstall=Start-Process "$dir\uninstall.exe" -ArgumentList '/S' -Wait -PassThru -WindowStyle Hidden
        if ($uninstall.ExitCode -or (Test-Path $exe)) {throw 'Uninstall failed'}
        if ($Owned) {
            Assert-DesktopStartupDefault
        } elseif ((Get-Item $run).GetValue($name) -cne $Command) {
            throw 'Uninstall changed a foreign startup command'
        }
    } finally {
        if ((Test-Path $run) -and (Get-Item $run).GetValue($name) -ceq $Command) {
            Remove-ItemProperty -LiteralPath $run -Name $name
        }
    }
}
Test-StartupRemoval ('"' + $exe + '"') $true

for ($i=0; $i -lt 40; $i++){
    if (!(Get-Service RouterXService -ErrorAction SilentlyContinue)){break}
    Start-Sleep -Milliseconds 250
}
if ($i -eq 40 -or (Test-Path "$dir\routerx-service.exe") -or (Test-Path "$dir\state\discovery")) {throw "Incomplete service removal"}
Write-Host "Service registration, binary integrity, restart and removal verified"
Assert-InstallationNetworkState $networkBeforeInstall 'uninstall'
Assert-GameFilters $false
if (Get-Process -Name routerx,routerx-service -ErrorAction SilentlyContinue) {throw 'RouterX process survived uninstall'}
# Repeat with a similar command that the tray does not own.
$setup=Start-Process $installer.FullName -ArgumentList '/S' -Wait -PassThru -WindowStyle Hidden
if ($setup.ExitCode -or (Get-FileHash $exe).Hash -ne $new.AppHash) {throw 'Reinstall failed'}
Test-StartupRemoval ('"' + $exe + '" --foreign') $false
Assert-DesktopStartupDefault
Assert-InstallationNetworkState $networkBeforeInstall 'second uninstall'
Assert-DriverFreeHost 'final uninstall'
Assert-GameFilters $false
if (Get-Service RouterXService -ErrorAction SilentlyContinue) {throw 'Service survived second uninstall'}
Write-Host 'Uninstall removed the exact desktop startup command and preserved a foreign command'
# Terminal batch. Revocation is irreversible for this disposable profile.
& "$PSScriptRoot/qualify-msi.ps1" -Prior $prior -Candidate $new -Network $networkBeforeInstall -Identity $identity -PackageHashes $msiHashes -Revocation
Write-Host 'Desktop stage: Native revoked installation'
& "$PSScriptRoot/installed-native.ps1" $nativeRelease $identity $networkBeforeInstall
New-Item -ItemType Directory -Path verified | Out-Null
Copy-Item -LiteralPath $installer.FullName -Destination verified
if ((Get-FileHash -LiteralPath (Join-Path 'verified' $installer.Name)).Hash -ne $new.InstallerHash) {throw 'Installer changed during qualification'}

# Export only public measurements. The signed test envelope, local paths,
# experimental installers and unsigned driver payloads remain on the runner.
$measurements=[ordered]@{}
foreach ($role in 'Installer','App','Service','Uninstaller','Sys','Inf','Cat') {
    $value=$nativeRelease[$role+'Hash']
    if ($value -cnotmatch '^[A-F0-9]{64}$') {throw "Missing Native measurement for $role"}
    $measurements[$role]=$value.ToLowerInvariant()
}
$fonts=[ordered]@{}
foreach ($font in (Get-ChildItem dist -Recurse -File -Filter '*.woff2' | Sort-Object Name)) {
    $fonts.Add($font.Name,(Get-FileHash -LiteralPath $font.FullName).Hash.ToLowerInvariant())
}
if (!$fonts.Count) {throw 'Missing bundled fonts'}
$store=Get-FileHash -LiteralPath "$env:RUNNER_TEMP\rx-store-lab\service.msix"
[ordered]@{
    revision=$env:GITHUB_SHA
    version=$new.Version
    driverVersion=$nativeRelease.DriverVersion
    files=$measurements
    fonts=$fonts
    fixtures=@{'candidate.msi'=$msiHashes.candidate.ToLowerInvariant(); 'service.msix'=$store.Hash.ToLowerInvariant()}
} | ConvertTo-Json -Depth 4 | Set-Content -Encoding utf8NoBOM verified/windows-inputs.json
if ($null -ne $LASTEXITCODE -and $LASTEXITCODE -ne 0) {throw "Final desktop command failed: $LASTEXITCODE"}
