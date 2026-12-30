# Executed only by the hosted updater fixture with disposable key material.
. "$PSScriptRoot/stage-update.ps1"
$payload=[byte[]]::new(512KB+15)
$payload[256KB]=7
$payload[512KB]=9
$earlier=[IO.MemoryStream]::new([byte[]]::new(512KB))
$cache=[IO.MemoryStream]::new()
$cancel=[Threading.CancellationTokenSource]::new()
try {
    $fixture=$next.Clone()
    $fixture.InstallerHash=[Convert]::ToHexString([Security.Cryptography.SHA256]::HashData($payload))
    Set-LabSignature $fixture update $sign
    $hints=foreach ($pos in 0,256KB,512KB) {
        $chunk=[byte[]]::new([Math]::Min(256KB,($payload.Length-$pos)))
        [Array]::Copy($payload,$pos,$chunk,0,$chunk.Length)
        [Convert]::ToHexString([Security.Cryptography.SHA256]::HashData($chunk))
    }
    $rangeReader={
        param($start,$bytes,$token)
        $data=[byte[]]::new($bytes)
        [Array]::Copy($payload,[int]$start,$data,0,$bytes)
        return ,$data
    }
    $options=@{Current=$prior; Candidate=$fixture; Trust=$trust; Scratch=$cache; Length=$payload.Length
        Previous=$earlier; ChunkHashes=$hints; ReadRange=$rangeReader}
    $r=Sync-RouterXPackage @options
    if ($r.ReusedBytes -ne 256KB -or $r.FetchedBytes -ne 256KB+15 -or $r.FullRetry) {throw 'Delta transfer failed'}
    $cache.SetLength(512KB)
    $r=Sync-RouterXPackage @options
    if ($r.FetchedBytes -ne 15 -or $r.ReusedBytes -ne 512KB) {throw 'Interrupted transfer did not resume'}
    $options.ChunkHashes[1]=$hints[0]
    $r=Sync-RouterXPackage @options
    if (!$r.FullRetry -or $r.FetchedBytes -ne $payload.Length) {throw 'Bad delta did not cause a full retry'}
    $options.Remove('ChunkHashes')
    $options.ReadRange={param($start,$bytes) return ,([byte[]]::new($bytes))}
    Assert-UpdateDenied {Sync-RouterXPackage @options} 'Staged update digest mismatch'
    if ($cache.Length) {throw 'Rejected package retained'}
    $options.ReadRange={param($start,$bytes) return ,([byte[]]::new($bytes-1))}
    Assert-UpdateDenied {Sync-RouterXPackage @options} 'Invalid update range'
    $options.Cancellation=$cancel.Token
    $cancel.Cancel()
    try {Sync-RouterXPackage @options;throw 'Cancellation ignored'} catch [OperationCanceledException] {}
    Write-Host 'Staging verified: delta, resume, full retry, corrupt input, short range, cancellation'
} finally {$earlier.Dispose();$cache.Dispose();$cancel.Dispose()}
