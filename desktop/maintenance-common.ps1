function Get-RouterXRegisteredVersion {
    # MSI uses a product-code subkey. A matching DisplayVersion alone does
    # not establish which installer owns the service and application files.
    $version=$null
    foreach ($view in 'Registry32','Registry64') {
        $machine=[Microsoft.Win32.RegistryKey]::OpenBaseKey('LocalMachine',$view)
        try {
            $list=$machine.OpenSubKey('SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall')
            if (!$list) {throw 'Missing machine uninstall inventory'}
            try {
                foreach ($name in $list.GetSubKeyNames()) {
                    $entry=$list.OpenSubKey($name)
                    if (!$entry) {throw 'Machine uninstall inventory changed'}
                    try {
                        $display=$entry.GetValue('DisplayName',$null,'DoNotExpandEnvironmentNames')
                        if ($name -ne 'RouterX' -and $display -ne 'RouterX') {continue}
                        if ($name -ne 'RouterX' -or $display -ne 'RouterX' -or
                            $entry.GetValue('WindowsInstaller',0) -ne 0 -or $null -ne $version) {
                            throw 'Conflicting RouterX installer registration'
                        }
                        $version=$entry.GetValue('DisplayVersion')
                        if ($version -isnot [string] -or !$version) {throw 'Installed version mismatch'}
                    } finally {$entry.Dispose()}
                }
            } finally {$list.Dispose()}
        } finally {$machine.Dispose()}
    }
    if (!$version) {throw 'Missing RouterX NSIS registration'}
    return $version
}

function Assert-RouterXInstallation([hashtable]$Release) {
    if ([IO.File]::GetAttributes($desktopPath) -band [IO.FileAttributes]::ReparsePoint) {throw 'Unexpected desktop link'}
    $service = Get-CimInstance Win32_Service -Filter "Name='RouterXService'"
    if (!$service -or $service.PathName.Trim('"') -ne $servicePath) {throw 'Unexpected service configuration'}
    if ($service.State -ne 'Running') {throw "Unexpected service state ($($service.State))"}
    $appHash=(Get-FileHash -ErrorAction Stop -LiteralPath $desktopPath -Algorithm SHA256).Hash
    $serviceHash=(Get-FileHash -ErrorAction Stop -LiteralPath $servicePath -Algorithm SHA256).Hash
    $wrong=@(
        if ($appHash -ne $Release.AppHash) {'desktop'}
        if ($serviceHash -ne $Release.ServiceHash) {'service'}
    )
    if ($wrong.Count) {
        # Report which verification failed without logging an installation path.
        throw "Installed image digest mismatch ($($wrong -join ', '))"
    }
    if (!$lab) {
        Assert-RouterXPublisher $desktopPath $Trust.AppPublisher
        Assert-RouterXPublisher $servicePath $Trust.ServicePublisher
    }
    if ((Get-RouterXRegisteredVersion) -ne $Release.Version) {throw 'Installed version mismatch'}
    for ($i=0; $i -lt 40; $i++) {
        $state = Get-Content "$root\state\discovery" -Raw -ErrorAction SilentlyContinue
        $route = Get-Content "$root\state\route" -Raw -ErrorAction SilentlyContinue
        if ($state -eq 'idle' -and $route -eq 'inactive' -and
            !(Test-Path "$root\state\endpoint") -and !(Test-Path "$root\state\target")) {return}
        Start-Sleep -Milliseconds 250
    }
    throw 'Idle service required'
}

function Invoke-RouterXInstaller([hashtable]$Release) {
    $setup = Start-Process -FilePath $Release.Installer -ArgumentList '/S' -PassThru -Wait -WindowStyle Hidden
    if ($setup.ExitCode -ne 0) {throw "Installer exited with code $($setup.ExitCode)"}
    Assert-RouterXInstallation $Release
}
