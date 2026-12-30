#Requires -Version 7.2
# WIN5 Standard staging only. No shell, installation, path selection, or live
# endpoint is exposed to a webview. The owner of these streams provides a
# private, locked, bounded scratch file and a trusted range transport.
. "$PSScriptRoot/../update-policy.ps1"

function Sync-RouterXPackage {
    [CmdletBinding()]
    param(
        [Parameter(Mandatory)][hashtable]$Current,
        [Parameter(Mandatory)][hashtable]$Candidate,
        [Parameter(Mandatory)][hashtable]$Trust,
        [Parameter(Mandatory)][IO.Stream]$Scratch,
        [Parameter(Mandatory)][long]$Length,
        [Parameter(Mandatory)][scriptblock]$ReadRange,
        [IO.Stream]$Previous,
        [string[]]$ChunkHashes=@(),
        [Threading.CancellationToken]$Cancellation=[Threading.CancellationToken]::None
    )
    Assert-ReleasePair $Current $Candidate $Trust
    if ($Trust.Channel -ceq 'hosted-lab' -and ($env:RUNNER_ENVIRONMENT -ne 'github-hosted' -or
        $env:GITHUB_ACTIONS -ne 'true')) {throw 'Hosted only'}
    if ($Length -lt 1 -or $Length -gt 512MB -or $Candidate.InstallerHash -cnotmatch '\A[0-9a-fA-F]{64}\z' -or
        !$Scratch.CanSeek -or !$Scratch.CanRead -or !$Scratch.CanWrite -or
        [object]::ReferenceEquals($Scratch,$Previous)) {throw 'Invalid staging input'}
    $size=256KB
    $count=[int][Math]::Ceiling($Length/$size)
    if ($ChunkHashes.Count -and ($ChunkHashes.Count -ne $count -or
        @($ChunkHashes | Where-Object {$_ -cnotmatch '\A[0-9a-fA-F]{64}\z'}).Count)) {throw 'Invalid chunk map'}
    $fetched=0L
    $used=0L
    # Chunks are hints only. A complete digest from the signed WIN5 record
    # remains mandatory even when every range was recovered from local data.
    for ($pass=0;$pass -lt 2;$pass++) {
        $Scratch.SetLength([Math]::Min([long]$Scratch.Length,$Length))
        for ($i=0;$i -lt $count;$i++) {
            $Cancellation.ThrowIfCancellationRequested()
            $offset=[long]$i*$size
            $amount=[int][Math]::Min([long]$size,($Length-$offset))
            $block=$null
            if ($pass -eq 0 -and $ChunkHashes.Count) {
                foreach ($source in $Scratch,$Previous) {
                    if ($null -eq $source -or !$source.CanSeek -or !$source.CanRead -or
                        $source.Length -lt $offset+$amount) {continue}
                    $source.Position=$offset
                    $local=[byte[]]::new($amount)
                    $read=0
                    while ($read -lt $amount) {
                        $n=$source.Read($local,$read,$amount-$read)
                        if (!$n) {break}
                        $read+=$n
                    }
                    if ($read -eq $amount -and
                        [Convert]::ToHexString([Security.Cryptography.SHA256]::HashData($local)) -eq $ChunkHashes[$i]) {
                        $block=$local
                        $used+=$amount
                        break
                    }
                }
            }
            if ($null -eq $block) {
                $block=& $ReadRange $offset $amount $Cancellation
                if ($block -isnot [byte[]] -or $block.Length -ne $amount) {throw 'Invalid update range'}
                $fetched+=$amount
            }
            $Cancellation.ThrowIfCancellationRequested()
            $Scratch.Position=$offset
            $Scratch.Write($block,0,$amount)
            $Scratch.Flush()
        }
        $Scratch.Position=0
        if ((Get-FileHash -InputStream $Scratch -Algorithm SHA256).Hash -eq $Candidate.InstallerHash) {
            $Cancellation.ThrowIfCancellationRequested()
            Assert-ReleasePair $Current $Candidate $Trust
            $Scratch.Position=0
            return [pscustomobject]@{VerifiedBytes=$Length;FetchedBytes=$fetched;ReusedBytes=$used;FullRetry=($pass -eq 1)}
        }
        $Scratch.SetLength(0)
        if (!$used) {break}
    }
    throw 'Staged update digest mismatch'
}
