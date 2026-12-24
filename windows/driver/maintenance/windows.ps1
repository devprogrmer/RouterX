# Primitive driver APIs only. Never force a downgrade or change OS trust settings.
function Initialize-NativeApi {
    if (!('RouterX.NativeSetup' -as [type])) {
        Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
namespace RouterX {
    public static class NativeSetup {
        [DefaultDllImportSearchPaths(DllImportSearchPath.System32)]
        [DllImport("newdev.dll", CharSet=CharSet.Unicode, SetLastError=true)]
        public static extern bool DiInstallDriver(IntPtr owner,string inf,uint flags,out bool reboot);
        [DefaultDllImportSearchPaths(DllImportSearchPath.System32)]
        [DllImport("newdev.dll", CharSet=CharSet.Unicode, SetLastError=true)]
        public static extern bool DiUninstallDriver(IntPtr owner,string inf,uint flags,out bool reboot);
    }
}
'@
    }
}

function Initialize-NativeDirectory([string]$Path) {
    $security=[Security.AccessControl.DirectorySecurity]::new()
    $security.SetSecurityDescriptorSddlForm('D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)')
    $dir=[IO.FileSystemAclExtensions]::CreateDirectory($security,$Path)
    if ($dir.Attributes -band [IO.FileAttributes]::ReparsePoint) {throw 'Linked maintenance directory'}
    $acl=Get-Acl -LiteralPath $Path
    if (!$acl.AreAccessRulesProtected -or $acl.GetOwner([Security.Principal.SecurityIdentifier]).Value -notin
        'S-1-5-18','S-1-5-32-544',[Security.Principal.WindowsIdentity]::GetCurrent().User.Value) {
        throw 'Untrusted Native control directory'
    }
    foreach ($rule in $acl.GetAccessRules($true,$true,[Security.Principal.SecurityIdentifier])) {
        if ($rule.IdentityReference.Value -notin 'S-1-5-18','S-1-5-32-544') {throw 'Untrusted Native control access'}
    }
}

function Get-NativeBoot {
    return (Get-CimInstance Win32_OperatingSystem -ErrorAction Stop).LastBootUpTime.ToUniversalTime().Ticks.ToString()
}

function Get-NativeProfile {
    # Never back up private keys or roll a revocation marker back to an older value.
    $entries=@()
    foreach ($name in 'authority.pub','device.revoked','device\authority.pub','device\library.pub',
        'device\leaf.der','device\issuer.der','device\trust.der','device\spki.der','device\provider','config.json','settings.json') {
        $path=Join-Path $root $name
        if (Test-Path -LiteralPath $path) {
            if ([IO.File]::GetAttributes($path) -band [IO.FileAttributes]::ReparsePoint) {throw 'Linked profile'}
            $entries+=$name+(Get-FileHash -LiteralPath $path).Hash
        }
    }
    return [Convert]::ToHexString([Security.Cryptography.SHA256]::HashData([Text.Encoding]::UTF8.GetBytes(($entries -join '|'))))
}

function Get-NativeDriver($Allowed) {
    $driver=Get-CimInstance Win32_SystemDriver -Filter "Name='RouterXWfp'" -ErrorAction Stop
    $store="$env:windir\System32\DriverStore\FileRepository"
    $packages=@(Get-ChildItem -LiteralPath $store -Directory -Force -Filter 'routerx-wfp.inf_amd64_*')
    if (!$driver -and !$packages.Count -and !(Test-Path 'HKLM:\SYSTEM\CurrentControlSet\Services\RouterXWfp')) {return}
    if ($packages.Count -ne 1 -or $packages[0].Name -notmatch '\Arouterx-wfp\.inf_amd64_[0-9a-f]+\z' -or
        $packages[0].Attributes -band [IO.FileAttributes]::ReparsePoint) {throw 'Ambiguous driver ownership'}
    $path=$packages[0].FullName
    if ($driver) {
        $image=$driver.PathName.Trim('"') -replace '^\\SystemRoot\\',"$env:windir\" -replace '^\\\?\?\\',''
        if ($driver.StartMode -ne 'Manual' -or $driver.ServiceType -ne 'Kernel Driver' -or
            $image -ne "$path\routerx-wfp.sys") {throw 'Unexpected driver registration'}
    }
    foreach ($record in $Allowed) {
        if ($record -and (Get-FileHash -LiteralPath "$path\routerx-wfp.inf").Hash -ceq $record.InfHash -and
            (Get-FileHash -LiteralPath "$path\routerx-wfp.sys").Hash -ceq $record.SysHash -and
            (Get-FileHash -LiteralPath "$path\routerx-wfp.cat").Hash -ceq $record.CatHash) {
            return @{Record=$record;Status=$driver.State}
        }
    }
    throw 'Unowned Native driver'
}

function Invoke-NativeApi($Record,[bool]$Install) {
    $reboot=$false
    if ($Install) {
        $ok=[RouterX.NativeSetup]::DiInstallDriver([IntPtr]::Zero,$Record.Inf,0,[ref]$reboot)
    } else {
        $ok=[RouterX.NativeSetup]::DiUninstallDriver([IntPtr]::Zero,$Record.Inf,0,[ref]$reboot)
    }
    if (!$ok) {throw [ComponentModel.Win32Exception]::new([Runtime.InteropServices.Marshal]::GetLastWin32Error())}
    return $reboot
}

function Set-NativeDriverPackage($Record,$Install,$State) {
    # A crash inside NewDev leaves an unknown reboot outcome. Fence that boot.
    $State.Pending.Boot=Get-NativeBoot
    Save-NativeState $State
    try {$restart=Invoke-NativeApi $Record $Install} catch {
        $State.Pending.Boot=''
        throw
    }
    if ($restart) {
        $State.Pending.Resume=$true
        Save-NativeState $State
        throw 'Native reboot required'
    }
    $State.Pending.Boot=''
    Save-NativeState $State
}

function Set-NativeDriverStatus($Verb,$Expected) {
    & "$env:windir\System32\sc.exe" $Verb RouterXWfp | Out-Null
    if ($LASTEXITCODE) {throw "Driver $Verb failed"}
    for ($i=0;$i -lt 40;$i++) {
        if ((Get-CimInstance Win32_SystemDriver -Filter "Name='RouterXWfp'").State -eq $Expected) {return}
        Start-Sleep -Milliseconds 250
    }
    throw 'Driver transition timed out'
}

function Get-NativeRegistration {
    try {return Get-RouterXRegisteredVersion} catch {
        if ($_.Exception.Message -cne 'Missing RouterX NSIS registration') {throw}
    }
}

function Get-ServicePrerequisites {
    $key=Get-Item -LiteralPath 'HKLM:\SYSTEM\CurrentControlSet\Services\RouterXService'
    return $key.GetValue('DependOnService')
}

function Set-NativePrerequisite([string]$Name) {
    # Keep the primitive driver demand-start. SCM starts the dependency
    # before the automatic service on subsequent boots. Never replace
    # prerequisites owned by another installer.
    $existing=@(Get-ServicePrerequisites | Where-Object {$_})
    if ($existing.Count -eq 1 -and $existing[0] -eq $Name) {return}
    if ($existing.Count) {throw 'Foreign service dependencies'}
    & "$env:windir\System32\sc.exe" config RouterXService depend= $Name | Out-Null
    if ($LASTEXITCODE -or ((Get-ServicePrerequisites) -join '/') -ne $Name) {throw 'Native dependency registration failed'}
}

function Register-NativePrerequisite {
    Set-NativePrerequisite RouterXWfp
}

function Assert-NativeIdle {
    if (Get-Process routerx -ErrorAction SilentlyContinue) {throw 'Close RouterX before maintenance'}
    foreach ($directory in $root,"$root\device","$root\state",$desktopPath,$servicePath,"$root\uninstall.exe") {
        if ((Test-Path -LiteralPath $directory) -and
            ([IO.File]::GetAttributes($directory) -band [IO.FileAttributes]::ReparsePoint)) {throw 'Linked Native installation'}
    }
    $service=Get-CimInstance Win32_Service -Filter "Name='RouterXService'"
    if ($service -and ($service.PathName.Trim('"') -ne $servicePath -or
        $service.StartName -ne 'LocalSystem' -or $service.StartMode -ne 'Auto' -or
        ($service.State -ne 'Stopped' -and ($service.State -ne 'Running' -or
            (Get-Content "$root\state\discovery" -Raw) -ne 'idle' -or (Get-Content "$root\state\route" -Raw) -ne 'inactive' -or
            (Test-Path "$root\state\endpoint") -or (Test-Path "$root\state\target"))))) {throw 'Idle service required'}
    Assert-GameFilters $false -Scratch $control
}

function Assert-NativeBaseline($Action,$Current) {
    Assert-NativeIdle
    $version=Get-NativeRegistration
    $owned=Get-NativeDriver @($Current)
    if (!$Current) {
        if ($version -or $owned -or (Test-Path $desktopPath) -or (Test-Path $servicePath) -or
            (Test-Path "$root\uninstall.exe") -or (Get-Service RouterXService -ErrorAction SilentlyContinue)) {
            throw 'Existing installation requires explicit removal'
        }
    } elseif ($Action -ne 'Repair') {
        if ($version -ne $Current.Version) {throw 'Native registration mismatch'}
        Assert-RouterXInstallation $Current
        if ((Get-FileHash -LiteralPath "$root\uninstall.exe").Hash -cne $Current.UninstallerHash) {throw 'Uninstaller mismatch'}
    } elseif ($version -and $version -ne $Current.Version) {throw 'Foreign repair target'}
}

function Sync-NativeHost($Target,$Current,$Candidate,$State) {
    Assert-NativeIdle
    $allowed=@($Current,$Candidate | Where-Object {$_})
    $version=Get-NativeRegistration
    if ($version -and $version -notin $allowed.Version) {throw 'Foreign installer registration'}
    $owned=Get-NativeDriver $allowed
    # Quiesce before swapping a driver. The verified NSIS helper owns
    # subsequent registration and restart, including during rollback.
    $running=Get-Service RouterXService -ErrorAction SilentlyContinue
    if ($running -and $running.Status -eq 'Running') {
        Stop-Service -InputObject $running -ErrorAction Stop
        $running.WaitForStatus('Stopped',[timespan]::FromSeconds(15))
        Assert-GameFilters $false -Scratch $control
    }
    if ($owned -and (!$Target -or !$owned.Status -or $owned.Record.CatHash -cne $Target.CatHash)) {
        if ($owned.Status -eq 'Running') {Set-NativeDriverStatus stop Stopped}
        Set-NativeDriverPackage $owned.Record $false $State
        if (Get-NativeDriver $allowed) {throw 'Driver removal incomplete'}
        $owned=$null
    }
    if ($Target -and !$owned) {Set-NativeDriverPackage $Target $true $State}
    if ($Target) {
        $driver=Get-NativeDriver @($Target)
        if ($driver.Status -eq 'Stopped') {Set-NativeDriverStatus start Running}
        if ((Get-NativeDriver @($Target)).Status -ne 'Running') {throw 'Native driver unavailable'}
        # NSIS executes this helper before replacing it. Restore the authorized
        # version first, including on a downgrade during interrupted recovery.
        if ($running -or (Test-Path -LiteralPath $desktopPath)) {
            $temp="$root\rx-native-$([guid]::NewGuid().ToString('N')).tmp"
            [IO.File]::Copy($Target.App,$temp,$false)
            try {[IO.File]::Move($temp,$desktopPath,$true)}
            finally {[IO.File]::Delete($temp)}
        }
        Invoke-RouterXInstaller $Target
        if ((Get-FileHash -LiteralPath "$root\uninstall.exe").Hash -cne $Target.UninstallerHash) {throw 'Uninstaller mismatch'}
        Register-NativePrerequisite
    } else {
        $uninstall="$root\uninstall.exe"
        # A first install can die after copying an image but before creating
        # the uninstaller. Rebuild only a known partial package for removal.
        if (!$Current -and !(Test-Path $uninstall) -and ($version -or $running -or
            (Test-Path $desktopPath) -or (Test-Path $servicePath))) {
            foreach ($path in $desktopPath,$servicePath) {
                $expected=if ($path -eq $desktopPath) {$Candidate.AppHash} else {$Candidate.ServiceHash}
                if ((Test-Path $path) -and (Get-FileHash -LiteralPath $path).Hash -cne $expected) {
                    throw 'Unknown partial install'
                }
            }
            Invoke-RouterXInstaller $Candidate
        }
        if (Test-Path -LiteralPath $uninstall) {
            $owner=if ($Current) {$Current} else {$Candidate}
            if ((Get-FileHash -LiteralPath $uninstall).Hash -cne $owner.UninstallerHash -or
                (Get-FileHash -LiteralPath $desktopPath).Hash -cne $owner.AppHash) {throw 'Unowned uninstall target'}
            $result=Start-Process -FilePath $uninstall -ArgumentList '/S' -Wait -PassThru -WindowStyle Hidden
            if ($result.ExitCode) {throw 'Native NSIS removal failed'}
        }
        if ((Get-NativeRegistration) -or (Get-Service RouterXService -ErrorAction SilentlyContinue) -or
            (Test-Path $uninstall) -or (Test-Path $desktopPath) -or (Test-Path $servicePath) -or
            (Get-NativeDriver $allowed)) {throw 'Native removal incomplete'}
    }
    Assert-GameFilters $false -Scratch $control
}
