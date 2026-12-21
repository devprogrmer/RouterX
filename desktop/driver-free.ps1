# WIN3 / J03. Read-only inspection of disposable Windows runner state.
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted') {throw 'Hosted only'}

function Test-DriverArtifact([string]$Path) {
    return $Path -match '(?i)\.(sys|inf|cat|cab)$|routerx[-_ ]?wfp|(?:wintun|wireguard)\.dll$'
}

function Assert-DriverFreeBundle([string]$Bundle) {
    # Get-BundledDesktopHash extracts two names only. Inspect every archive member here.
    $listing=@(& 7z.exe l -slt -ba -- $Bundle)
    if ($LASTEXITCODE) {throw 'Cannot list NSIS payload'}
    $paths=@($listing | Where-Object { $_ -match '^Path = ' } | ForEach-Object { $_.Substring(7) })
    foreach ($binary in 'routerx.exe','routerx-service.exe') {
        if (@($paths | Where-Object { [IO.Path]::GetFileName($_) -eq $binary }).Count -ne 1) {
            throw "Incomplete or ambiguous NSIS inventory for $binary"
        }
    }
    if ($paths | Where-Object { Test-DriverArtifact $_ }) {throw 'Driver artifact in NSIS payload'}
    Write-Host "Driver-free NSIS inventory checked ($($paths.Count) entries)"
}

function Assert-DriverFreeHost([string]$Stage) {
    # Include inactive registrations and loaded kernel drivers. Require a live OS
    # driver as a positive control so an empty or inaccessible query cannot pass.
    $drivers=@(Get-CimInstance Win32_SystemDriver -ErrorAction Stop)
    if (!($drivers | Where-Object { $_.Started -and $_.PathName -match '\.sys$' })) {
        throw "No loaded driver inventory at $Stage"
    }
    if ($drivers | Where-Object { "$($_.Name) $($_.DisplayName) $($_.PathName)" -match 'RouterX' }) {
        throw "RouterX driver registered or loaded at $Stage"
    }
    $keys='HKLM:\SYSTEM\CurrentControlSet\Services'
    if (Test-Path -LiteralPath "$keys\RouterXWfp" -ErrorAction Stop) {throw "WFP driver key at $Stage"}
    $packages=@(& pnputil.exe /enum-drivers)
    if ($LASTEXITCODE -or !($packages -match '\.inf\b')) {throw "Cannot inspect driver store at $Stage"}
    if ($packages -match 'RouterX') {throw "RouterX package in driver store at $Stage"}
    if (Get-ChildItem -LiteralPath "$env:windir\System32\drivers" -Filter 'routerx*.sys' -Force -ErrorAction Stop) {
        throw "RouterX kernel image at $Stage"
    }
    Write-Host "No RouterX kernel registration, loaded driver or staged package at $Stage"
}

function Assert-DriverFreeInstall([string]$Stage,[hashtable]$Release) {
    Assert-DriverFreeHost $Stage
    $root=Join-Path $env:ProgramFiles RouterX
    $files=@(Get-ChildItem -LiteralPath $root -File -Force -Recurse -ErrorAction Stop)
    if ($files | Where-Object { Test-DriverArtifact $_.Name }) {throw "Driver payload at $Stage"}
    $image=Join-Path $root 'routerx-service.exe'
    if ((Get-FileHash -LiteralPath "$root\routerx.exe").Hash -ne $Release.AppHash -or
        (Get-FileHash -LiteralPath $image).Hash -ne $Release.ServiceHash) {throw "Unexpected installed pair at $Stage"}
    $services=@(Get-CimInstance Win32_Service -ErrorAction Stop |
        Where-Object { $_.Name -match 'RouterX' -or $_.PathName -match '\\RouterX\\' })
    if ($services.Count -ne 1 -or $services[0].Name -ne 'RouterXService' -or
        $services[0].State -ne 'Running' -or $services[0].StartMode -ne 'Auto' -or
        (Get-ItemPropertyValue 'HKLM:\SYSTEM\CurrentControlSet\Services\RouterXService' -Name Type) -ne 16) {
        throw "Expected one automatic user-mode service at $Stage"
    }
    $worker=Get-Process -Id $services[0].ProcessId -ErrorAction Stop
    if ($worker.Path -ne $image -or !$worker.Modules.Count) {throw "Service image unavailable at $Stage"}
    if ($worker.Modules | Where-Object { Test-DriverArtifact $_.ModuleName }) {throw "Driver module at $Stage"}
    Write-Host "Verified installed pair, service identity and modules at $Stage"
}
