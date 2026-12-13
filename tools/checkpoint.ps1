$ErrorActionPreference = 'Stop'
$Root = & git -C $PSScriptRoot rev-parse --show-toplevel
if ($LASTEXITCODE -ne 0) { throw 'Not in repository' }
$Root = [string]$Root
$Branch = & git -C $Root symbolic-ref --short -q HEAD
if ($LASTEXITCODE -ne 0) { $Branch = "detached" }
$Head = & git -C $Root rev-parse --verify -q HEAD
if ($LASTEXITCODE -ne 0) { $Head = $null }
$Status = @(& git -C $Root status --porcelain=v1 --untracked-files=normal)
if ($LASTEXITCODE -ne 0) { throw 'git status failed' }
$Data = [ordered]@{ captured_at = [DateTime]::UtcNow.ToString('o'); branch = $Branch; head = $Head; working_tree = $Status }
$Dest = Join-Path $Root 'docs/engineering/GIT_CHECKPOINT.json'
$Temp = "$Dest.$([Guid]::NewGuid().ToString('N')).tmp"
$Alternate = Join-Path $Root 'docs/engineering/GIT_CHECKPOINT.pending.json'
# Never truncate a snapshot if another process denies delete sharing.
$Json = $Data | ConvertTo-Json -Depth 5
$Bytes = (New-Object Text.UTF8Encoding($false)).GetBytes($Json)
$Stream = [IO.File]::Open($Temp,[IO.FileMode]::CreateNew,[IO.FileAccess]::Write,[IO.FileShare]::None)
try {
    try {
        $Stream.Write($Bytes,0,$Bytes.Length)
        $Stream.Flush($true)
    } finally { $Stream.Dispose() }
    foreach ($Target in @($Dest,$Alternate)) {
        for ($Attempt=0; $Attempt -lt 6; $Attempt++) {
            try {
                if ([IO.File]::Exists($Target)) {
                    [IO.File]::Replace($Temp,$Target,[NullString]::Value)
                } else {
                    [IO.File]::Move($Temp,$Target)
                }
                Write-Host "Checkpoint captured: $Target (Git metadata only)"
                return
            } catch [IO.IOException] {
                if (![IO.File]::Exists($Temp)) { throw }
                if ($Attempt -eq 5) {
                    if ($Target -eq $Alternate) { throw }
                    Write-Warning 'Primary checkpoint busy. Saving an alternate atomic snapshot.'
                    break
                }
                Start-Sleep -Milliseconds (50 -shl $Attempt)
            }
        }
    }
} finally {
    # This invocation exclusively created the GUID-named temporary file.
    if ([IO.File]::Exists($Temp)) { Remove-Item -LiteralPath $Temp -Force }
}
