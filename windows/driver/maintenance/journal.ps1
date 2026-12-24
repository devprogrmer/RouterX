# Stored outside the NSIS tree in a machine administrator-controlled directory.
function Save-NativeState($State) {
    $marker=Join-Path (Split-Path $journal) managed
    if ($State.Pending -or $State.Installed) {
        if (![IO.File]::Exists($marker)) {[IO.File]::Open($marker,'CreateNew','Write','None').Dispose()}
    }
    $temp="$journal.$([guid]::NewGuid().ToString('N')).tmp"
    $bytes=[Text.Encoding]::UTF8.GetBytes(($State | ConvertTo-Json -Compress -Depth 5))
    $stream=[IO.File]::Open($temp,'CreateNew','Write','None')
    try {$stream.Write($bytes); $stream.Flush($true)} finally {$stream.Dispose()}
    [IO.File]::Move($temp,$journal,$true)
    if (!$State.Pending -and !$State.Installed) {[IO.File]::Delete($marker)}
}

function Read-NativeState {
    if (!(Test-Path -LiteralPath $journal)) {return @{Installed='';High='0';Pending=$null}}
    $file=Get-Item -LiteralPath $journal -Force
    if ($file.Length -gt 8192 -or $file.Attributes -band [IO.FileAttributes]::ReparsePoint) {throw 'Invalid Native journal'}
    $data=[IO.File]::ReadAllText($journal) | ConvertFrom-Json -AsHashtable
    if ($data -isnot [hashtable] -or $data.Installed -isnot [string] -or
        $data.Installed -cnotmatch '\A(?:[0-9A-F]{64})?\z' -or $data.High -cnotmatch '\A[0-9]{1,18}\z' -or
        !$data.Contains('Pending') -or ($null -ne $data.Pending -and $data.Pending -isnot [hashtable])) {
        throw 'Invalid Native journal'
    }
    return $data
}

function Invoke-NativeChange($Action,$Current,$Candidate) {
    $state=Read-NativeState
    $old=if ($Current) {Get-NativeId $Current} else {''}
    $next=if ($Candidate) {Get-NativeId $Candidate} else {''}
    if ($state.Installed -cne $old) {throw 'Native ownership mismatch'}
    $pending=$state.Pending
    if ($Action -ceq 'Recover') {
        if (!$pending -or $pending.Target -cne $next -or $pending.Action -cnotin 'Install','Upgrade','Repair','Remove') {
            throw 'No matching Native transaction'
        }
        if ($pending.Boot -and $pending.Boot -eq (Get-NativeBoot)) {throw 'Native reboot required'}
        # A completed reboot resumes the requested operation. An interruption
        # without an acknowledged restart always restores the prior state.
        if (!$pending.Resume) {$pending.Rollback=$true}
        $pending.Boot=''
        $pending.Resume=$false
    } else {
        if ($pending) {throw 'Native recovery required'}
        if (($Action -ceq 'Install') -ne (!$Current) -or
            ($Action -cin 'Install','Upgrade') -ne [bool]$Candidate) {throw 'Wrong Native release set'}
        if ($Candidate -and ([long]$Candidate.Sequence -lt [long]$state.High -or
            ($Current -and ([long]$Candidate.Sequence -le [long]$Current.Sequence -or
                [semver]$Candidate.Version -le [semver]$Current.Version)))) {throw 'Native downgrade or replay'}
        if (!$Current -and $state.Last -and [long]$Candidate.Sequence -eq [long]$state.High -and $state.Last -cne $next) {
            throw 'Native sequence reused'
        }
        if (!$Current -and $state.LastVersion -and [semver]$Candidate.Version -lt [semver]$state.LastVersion) {
            throw 'Native version downgrade'
        }
        Assert-NativeBaseline $Action $Current
        $pending=@{Action=$Action;Target=$next;Boot='';Resume=$false;Rollback=$false;Profile=(Get-NativeProfile)}
        $state.Pending=$pending
    }
    Save-NativeState $state
    $failure=$null
    while ($true) {
        $target=if ($pending.Rollback -or $pending.Action -ceq 'Repair') {$Current} else {$Candidate}
        try {
            $dispatch=Join-Path (Split-Path $journal) dispatch
            $previous=$env:ROUTERX_NATIVE_DISPATCH
            try {
                $env:ROUTERX_NATIVE_DISPATCH=[guid]::NewGuid().ToString('N')
                [IO.File]::WriteAllText($dispatch,$env:ROUTERX_NATIVE_DISPATCH,[Text.Encoding]::ASCII)
                Sync-NativeHost $target $Current $Candidate $state
            } finally {
                $env:ROUTERX_NATIVE_DISPATCH=$previous
                [IO.File]::Delete($dispatch)
            }
            if ((Get-NativeProfile) -cne $pending.Profile) {throw 'Native profile changed'}
            break
        } catch {
            if ($pending.Boot -or $pending.Rollback) {throw}
            $failure=$_.Exception.Message
            $pending.Rollback=$true
            Save-NativeState $state
        }
    }
    if ($target) {
        $state.Installed=Get-NativeId $target
        $state.High=$target.Sequence
        $state.Last=$state.Installed
        $state.LastVersion=$target.Version
    } else {$state.Installed=''}
    $state.Pending=$null
    Save-NativeState $state
    if ($failure) {throw "Native operation failed ($failure). Prior state verified"}
    if ($pending.Rollback) {Write-Host 'Interrupted Native transaction rolled back'}
}
