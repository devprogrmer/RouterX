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
$Temp = "$Dest.tmp"
[IO.File]::WriteAllText($Temp, ($Data | ConvertTo-Json -Depth 5), (New-Object Text.UTF8Encoding($false)))
if ([IO.File]::Exists($Dest)) { [IO.File]::Replace($Temp,$Dest,[NullString]::Value) } else { [IO.File]::Move($Temp,$Dest) }
Write-Host "Checkpoint captured: $Dest (Git metadata only; update STATE and HANDOVER separately)"

