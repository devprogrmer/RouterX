# Disposable WIN5 migration using the exact two NSIS payloads. Never publish the MSIs.
param([string]$Prior,[hashtable]$Baseline,[hashtable]$Candidate,[hashtable]$Network)
$ErrorActionPreference='Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted' -or
    !$IsWindows -or ![Environment]::Is64BitProcess) {throw 'Hosted Windows x64 only'}
$root=Join-Path $env:ProgramFiles RouterX
$lab=(New-Item -ItemType Directory -Path "$env:RUNNER_TEMP\rx-msi").FullName
$bin=Join-Path ([Environment]::GetFolderPath('ProgramFilesX86')) 'WiX Toolset v3.14\bin'
$previous='{C3B68788-5122-4D2E-AB27-509B4396EE66}'
$next='{A08EE58B-61D1-4218-8DAE-0FF60564A404}'
$inventory='HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall'

function New-LabPackage($Name,$Version,$Code,$Release) {
    $payload=Join-Path $Prior $Name
    if ((Get-FileHash "$payload\routerx.exe").Hash -ne $Release.AppHash -or
        (Get-FileHash "$payload\routerx-service.exe").Hash -ne $Release.ServiceHash) {
        throw 'Changed NSIS payload'
    }
    & "$bin\candle.exe" -nologo -arch x64 "-dPayload=$payload" "-dLabVersion=$Version" `
        "-dProductId=$($Code.Trim('{}'))" -out "$lab\$Name.wixobj" "$PSScriptRoot\msi-lab\migration.wxs"
    if ($LASTEXITCODE) {throw "WiX compilation failed for $Name"}
    & "$bin\light.exe" -nologo -out "$lab\$Name.msi" "$lab\$Name.wixobj"
    if ($LASTEXITCODE) {throw "WiX link failed for $Name"}
}

function Invoke-LabMsi($Stage,$Name,$Action,$Rejection='',$Options='') {
    $log="$lab\$Stage.log"
    $arguments="$Action ""$lab\$Name.msi"" /qn /norestart /l*v ""$log"" $Options"
    $process=Start-Process "$env:SystemRoot\System32\msiexec.exe" -ArgumentList $arguments -Wait -PassThru -WindowStyle Hidden
    if ($process.ExitCode -and (Test-Path -LiteralPath $log)) {
        # Print only action names and numeric diagnostics, never raw MSI properties.
        foreach ($line in Get-Content -LiteralPath $log) {
            if ($line -match 'Action ended [0-9:]+: (\w+)\. Return value 3') {Write-Host "MSI stopped at $($Matches[1])"}
            if ($line -match '\bError (\d{4})\b') {Write-Host "MSI error $($Matches[1])"}
        }
    }
    if ($Rejection) {
        if ($process.ExitCode -ne 1603 -or !(Select-String -LiteralPath $log -SimpleMatch $Rejection -Quiet)) {
            throw "Expected $Rejection at $Stage, got $($process.ExitCode)"
        }
    } elseif ($process.ExitCode) {
        throw "MSI failed at $Stage with $($process.ExitCode)"
    }
    Write-Host "WIN5 MSI $Stage returned $($process.ExitCode) as expected"
}

function Assert-MigrationState($Stage,$Code,$Version,$Release) {
    foreach ($id in $previous,$next) {
        if ((Test-Path -LiteralPath "$inventory\$id") -ne ($id -eq $Code)) {
            throw "Unexpected MSI ownership at $Stage"
        }
    }
    if ($Code) {
        $entry=Get-ItemProperty -LiteralPath "$inventory\$Code"
        if ($entry.DisplayVersion -ne $Version -or $entry.WindowsInstaller -ne 1 -or
            $entry.DisplayName -ne 'RouterX' -or (Test-Path "$root\uninstall.exe") -or
            (Test-Path "$inventory\RouterX") -or
            (Test-Path 'HKLM:\SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall\RouterX')) {
            throw "Ambiguous MSI registration at $Stage"
        }
    }
    if ((Get-Content -LiteralPath "$root\preserve-ci" -Raw).Trim() -cne 'preserved') {throw "Lost configuration at $Stage"}
    if ($Release) {
        Assert-DriverFreeInstall $Stage $Release
        $service=Get-CimInstance Win32_Service -Filter "Name='RouterXService'"
        if ($service.StartName -ne 'LocalSystem') {throw "Unexpected service account at $Stage"}
    } elseif ((Get-Service RouterXService -ErrorAction SilentlyContinue) -or
        (Test-Path "$root\routerx.exe") -or (Test-Path "$root\routerx-service.exe")) {
        throw "Unremoved installation at $Stage"
    }
    Assert-InstallationNetworkState $Network $Stage
    Assert-GameFilters $false
}

New-LabPackage old '0.0.1' $previous $Baseline
New-LabPackage candidate '0.0.2' $next $Candidate
Assert-MigrationState 'NSIS source' $null $null $Baseline
Invoke-LabMsi overlap old /i 'WIN5 NSIS registration present'
Assert-MigrationState 'NSIS retained' $null $null $Baseline
$remove=Start-Process "$root\uninstall.exe" -ArgumentList '/S' -Wait -PassThru -WindowStyle Hidden
if ($remove.ExitCode) {throw 'NSIS migration removal failed'}
Assert-MigrationState 'NSIS removed' $null $null $null
Invoke-LabMsi migrate old /i
Assert-MigrationState 'MSI predecessor' $previous '0.0.1' $Baseline
Invoke-LabMsi rollback candidate /i 'WIN5 injected migration failure' 'WIN5_ABORT=1'
Assert-MigrationState 'MSI rollback' $previous '0.0.1' $Baseline
Invoke-LabMsi upgrade candidate /i
Assert-MigrationState 'MSI major upgrade' $next '0.0.2' $Candidate
Invoke-LabMsi downgrade old /i 'WIN5 downgrade denied'
Assert-MigrationState 'MSI downgrade refused' $next '0.0.2' $Candidate
# Quarantine only the verified fixture image to force a real missing-file repair.
Move-Item -LiteralPath "$root\routerx.exe" -Destination "$lab\missing.exe"
Invoke-LabMsi repair candidate /fa
Assert-MigrationState 'MSI repair' $next '0.0.2' $Candidate
Invoke-LabMsi remove candidate /x
Assert-MigrationState 'MSI removed' $null $null $null
if ((Get-FileHash -LiteralPath $Baseline.Installer).Hash -ne $Baseline.InstallerHash) {throw 'NSIS predecessor changed'}
$restore=Start-Process $Baseline.Installer -ArgumentList '/S' -Wait -PassThru -WindowStyle Hidden
if ($restore.ExitCode) {throw 'NSIS restoration failed'}
Assert-MigrationState 'NSIS restored' $null $null $Baseline
Write-Host 'WIN5 NSIS to MSI transition, major upgrade, rollback, downgrade refusal, repair and NSIS return passed'
