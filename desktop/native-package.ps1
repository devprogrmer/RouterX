# Fixed layout. Paths are local operator inputs, never executable names from metadata.
function Get-NativeFiles {
    return [ordered]@{Installer='setup.exe';App='routerx.exe';Service='routerx-service.exe'
        Inf='routerx-wfp.inf';Sys='routerx-wfp.sys';Cat='routerx-wfp.cat'}
}

function Assert-NativeRecord($Record,$Trust) {
    foreach ($name in 'Channel','Profile','Platform','Revision','DriverVersion','Version') {
        if ($Record[$name] -isnot [string]) {throw 'Incompatible Native release'}
    }
    if ($Trust.Channel -isnot [string] -or $Trust.Channel -cnotin 'native-stable','native-preview' -or
        $Record.Channel -cne $Trust.Channel -or $Record.Profile -cne 'Native' -or
        $Record.DriverVersion -cne '0.0.1.1' -or $Record.Revision -cnotmatch '\A[0-9a-f]{40}\z' -or
        ($Trust.Channel -ceq 'native-stable' -and $Record.Version.Contains('-'))) {throw 'Incompatible Native release'}
    foreach ($kind in @((Get-NativeFiles).Keys)+'Uninstaller') {
        $hash=$Record[$kind+'Hash']
        if ($hash -isnot [string] -or $hash -cnotmatch '\A[0-9A-F]{64}\z') {throw 'Invalid Native digest'}
    }
}

function Assert-NativeAuthority($Record,$Role,$Trust) {
    Assert-NativeRecord $Record $Trust
    foreach ($key in 'update','recovery','Floor') {
        if ($Trust[$key] -isnot [string]) {throw 'Invalid Native policy'}
    }
    if ($Trust.update -ceq $Trust.recovery -or $Trust.Floor -cnotmatch '\A[1-9][0-9]{0,17}\z') {throw 'Invalid Native policy'}
    Assert-ReleaseSignature $Record $Role $Trust
    if ([long]$Record.Sequence -lt [long]$Trust.Floor) {throw 'Native release revoked'}
}

function Get-NativeId($Record) {
    # Stable across key rotations, expiry renewals and recovery reauthorization.
    $copy=$Record.Clone()
    $copy.Expires='0'
    $bytes=[Text.Encoding]::ASCII.GetBytes((Get-ReleaseMessage $copy identity))
    return [Convert]::ToHexString([Security.Cryptography.SHA256]::HashData($bytes))
}

function Open-NativeFiles($Record,$Locks) {
    $folder=$Record.Directory
    if ($folder -isnot [string] -or $folder -notmatch '\A[A-Za-z]:\\' -or
        [IO.Path]::GetFullPath($folder) -ne $folder -or $folder.Substring(2).Contains(':')) {throw 'Invalid Native directory'}
    for ($parent=Get-Item -LiteralPath $folder -Force; $parent; $parent=$parent.Parent) {
        if ($parent.Attributes -band [IO.FileAttributes]::ReparsePoint) {throw 'Linked Native directory'}
    }
    $files=Get-NativeFiles
    if (@(Get-ChildItem -LiteralPath $folder -Force).Count -ne $files.Count) {throw 'Unexpected Native inventory'}
    foreach ($kind in $files.Keys) {
        $path=Join-Path $folder $files[$kind]
        if ([IO.File]::GetAttributes($path) -band [IO.FileAttributes]::ReparsePoint) {throw 'Linked Native file'}
        $stream=[IO.File]::Open($path,'Open','Read','Read')
        $Locks.Add($stream)
        if (!$stream.Length -or (Get-FileHash -InputStream $stream).Hash -cne $Record[$kind+'Hash']) {
            throw "Native digest mismatch ($kind)"
        }
        $Record[$kind]=$path
    }
    $version=(Get-Item -LiteralPath $Record.Sys).VersionInfo
    if ((@($version.FileMajorPart,$version.FileMinorPart,$version.FileBuildPart,$version.FilePrivatePart) -join '.') -cne $Record.DriverVersion -or
        [IO.File]::ReadAllText($Record.Inf) -cnotmatch '(?m)^DriverVer=[^,\r\n]+,0\.0\.1\.1\s*$') {throw 'Incompatible Native driver'}
}

function Open-NativePackage($Record,$Trust,$Locks) {
    Assert-NativeRecord $Record $Trust
    Open-NativeFiles $Record $Locks
    foreach ($kind in 'Installer','App','Service','Sys','Cat') {
        $pin=$Trust[$kind+'Publisher']
        if ($pin -isnot [string]) {throw 'Missing Native publisher policy'}
        Assert-RouterXPublisher $Record[$kind] $pin
    }
    # Independently check membership under kernel policy before touching SCM.
    $tool=$Trust.SignTool
    if ($tool -isnot [string] -or $tool -notmatch '\A[A-Za-z]:\\' -or
        $Trust.SignToolHash -isnot [string] -or (Get-FileHash -LiteralPath $tool).Hash -cne $Trust.SignToolHash) {
        throw 'Pinned Windows SDK SignTool required'
    }
    $sdk=[IO.File]::Open($tool,'Open','Read','Read')
    try {
        if ((Get-FileHash -InputStream $sdk).Hash -cne $Trust.SignToolHash) {throw 'SignTool changed'}
        & $tool verify /q /kp $Record.Sys
        if ($LASTEXITCODE) {throw 'Embedded driver signature verification failed'}
        foreach ($path in $Record.Inf,$Record.Sys) {
            & $tool verify /q /kp /c $Record.Cat $path
            if ($LASTEXITCODE) {throw 'Kernel catalog verification failed'}
        }
    } finally {$sdk.Dispose()}
}
