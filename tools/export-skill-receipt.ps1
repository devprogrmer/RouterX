[CmdletBinding()]
param(
    [Parameter(Mandatory=$true)][ValidatePattern('^[A-Z][0-9]+$')][string]$TaskId,
    [Parameter(Mandatory=$true)][ValidatePattern('^[0-9a-f]{40}$')][string]$Revision,
    [Parameter(Mandatory=$true)][ValidatePattern('^[a-z][a-z0-9-]{0,40}$')][string]$Suite,
    [Parameter(Mandatory=$true)][ValidatePattern('^[0-9]+$')][string]$RunId,
    [Parameter(Mandatory=$true)][string]$TestPath,
    [switch]$ReviewedOlderRevision
)
$ErrorActionPreference = 'Stop'
$utf8 = New-Object System.Text.UTF8Encoding($false)
if ($TaskId -cnotmatch '^[A-Z][0-9]+$' -or $Revision -cnotmatch '^[0-9a-f]{40}$' -or $Suite -cnotmatch '^[a-z][a-z0-9-]{0,40}$') { throw 'Use exact case from the acceptance ledger.' }
if ($TestPath -notmatch '^[\w./-]+$' -or $TestPath.StartsWith('/') -or $TestPath.StartsWith('-') -or $TestPath.Contains('..')) { throw 'Use the exact public repo-relative test path from the acceptance ledger.' }
$Root = [string](& git -C $PSScriptRoot rev-parse --show-toplevel)
if ($LASTEXITCODE -ne 0) { throw 'Not in a Git repository.' }
$head = [string](& git -C $Root rev-parse --verify HEAD)
if ($LASTEXITCODE -ne 0) { throw 'Cannot resolve HEAD.' }
& git -C $Root merge-base --is-ancestor $Revision $head
if ($LASTEXITCODE -ne 0) { throw 'The acceptance revision is not an ancestor of current HEAD.' }
if ($Revision -cne $head -and !$ReviewedOlderRevision) { throw 'Older hosted revision: review the revision gap first and use -ReviewedOlderRevision only if justified in the private plan.' }
$testAtRevision = [string](& git -C $Root ls-tree --name-only $Revision -- $TestPath)
if ($LASTEXITCODE -ne 0 -or $testAtRevision -cne $TestPath) { throw 'Test path missing at acceptance revision.' }
$gitDir = [string](& git -C $Root rev-parse --absolute-git-dir)
if ($LASTEXITCODE -ne 0) { throw 'Cannot resolve private Git directory.' }
$taskDir = Join-Path (Join-Path $gitDir 'routerx-skill-governance') $TaskId
$planFile = Join-Path $taskDir 'plan.json'
$catalogFile = Join-Path $taskDir 'catalog.json'
if (!(Test-Path -LiteralPath $planFile -PathType Leaf) -or !(Test-Path -LiteralPath $catalogFile -PathType Leaf)) { throw 'Discover and complete the private task plan first.' }
function Get-Hash([string]$Path) { (Get-FileHash -LiteralPath $Path -Algorithm SHA256).Hash.ToLowerInvariant() }
function Hash-Text([string]$Text) {
    $hash = [Security.Cryptography.SHA256]::Create()
    try { return ([BitConverter]::ToString($hash.ComputeHash($utf8.GetBytes($Text)))).Replace('-','').ToLowerInvariant() }
    finally { $hash.Dispose() }
}
$planHash = Get-Hash $planFile
$catalogHash = Get-Hash $catalogFile
$p = [IO.File]::ReadAllText($planFile) | ConvertFrom-Json
$c = [IO.File]::ReadAllText($catalogFile) | ConvertFrom-Json
if ($p.task_id -cne $TaskId -or $c.task_id -cne $TaskId -or $p.catalog_fingerprint -cne $c.fingerprint -or $p.verified_revision -cne $head) { throw 'Task, catalog or current HEAD mismatch. Refresh the private plan.' }
# Require the plan to refer to the real acceptance run; a matching text is not proof of the run.
$ae = [string]$p.acceptance_evidence
if (!$ae.Contains($Revision) -or $ae -notmatch ('(?<![0-9])' + [regex]::Escape($RunId) + '(?![0-9])') -or !$ae.Contains($Suite) -or !$ae.Contains($TestPath)) { throw 'Private acceptance_evidence must cite the exact revision, run ID, suite and test path.' }
if ($Revision -cne $head -and !$ae.Contains($head)) { throw 'Record both revisions and justify the reviewed gap in private acceptance_evidence.' }
$gate = Join-Path $PSScriptRoot 'skill-governance.ps1'
& powershell.exe -NoProfile -File $gate -Mode Verify -TaskId $TaskId
if ($LASTEXITCODE -ne 0) { throw 'Skill governance Verify failed. No receipt written.' }
if ((Get-Hash $planFile) -cne $planHash -or (Get-Hash $catalogFile) -cne $catalogHash) { throw 'Private plan/catalog changed during verification. No receipt written.' }
$now = [string](& git -C $Root rev-parse --verify HEAD)
if ($LASTEXITCODE -ne 0 -or $now -cne $head) { throw 'HEAD changed during verification. No receipt written.' }
$index = @{}
foreach ($e in $c.entries) { if ($index.ContainsKey($e.id)) { throw 'Duplicate catalog ID.' }; $index[$e.id] = $e }
$seen = @{}
$selected = @()
foreach ($item in $p.selected) {
    if ($null -eq $item) { continue }
    if (!$index.ContainsKey($item.id) -or $seen.ContainsKey($item.id)) { throw 'Unknown or duplicate selected skill.' }
    $seen[$item.id] = $true
    $entry = $index[$item.id]
    if ($entry.name -cnotmatch '^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$' -or $entry.sha256 -cnotmatch '^[0-9a-f]{64}$' -or $item.read_sha256 -cne $entry.sha256) { throw 'Skill name/hash not suitable for a public receipt; review the catalog.' }
    $count = @($item.applied | Where-Object { $null -ne $_ }).Count
    if ($count -lt 1 -or $item.disposition -notin @('apply','restricted')) { throw 'Missing applied evidence or invalid disposition.' }
    $selected += [pscustomobject][ordered]@{name=$entry.name; id_sha256=(Hash-Text $item.id); skill_sha256=$entry.sha256; applied_count=$count; disposition=$item.disposition}
}
$excluded = 0
foreach ($group in $p.excluded_groups) {
    if ($null -eq $group) { continue }
    foreach ($id in $group.ids) { if (!$index.ContainsKey($id) -or $seen.ContainsKey($id)) { throw 'Unknown or duplicate excluded skill.' }; $seen[$id] = $true; $excluded++ }
}
if ($selected.Count -lt 1 -or $seen.Count -ne $index.Count -or $c.fingerprint -cnotmatch '^[0-9a-f]{64}$') { throw 'Invalid or incomplete classification.' }
$receipt = [ordered]@{
    version=1; task_id=$TaskId; revision=$Revision; gate_revision=$head; suite=$Suite; run_id=$RunId; test_path=$TestPath;
    gate='PASS_STRUCTURAL'; catalog_fingerprint=$c.fingerprint; plan_sha256=$planHash; catalog_count=$index.Count;
    selected_count=$selected.Count; excluded_count=$excluded; unavailable_count=@($p.unavailable | Where-Object { $null -ne $_ }).Count;
    selected=@($selected | Sort-Object id_sha256)
}
$receiptDir = Join-Path $Root 'docs\engineering\skill-evidence'
if (!(Test-Path -LiteralPath $receiptDir)) { New-Item -ItemType Directory -Path $receiptDir | Out-Null }
if ((Get-Item -LiteralPath $receiptDir).Attributes -band [IO.FileAttributes]::ReparsePoint) { throw 'Unexpected receipt directory reparse point.' }
$testHash = (Hash-Text $TestPath).Substring(0,24)
$dest = Join-Path $receiptDir "$TaskId-$Revision-$Suite-$RunId-$testHash.json"
$json = ($receipt | ConvertTo-Json -Depth 10) + "`n"
if (Test-Path -LiteralPath $dest) {
    if ([IO.File]::ReadAllText($dest) -cne $json) { throw "Different receipt already exists: $dest. Preserve and review it; do not overwrite acceptance evidence." }
    Write-Host "Receipt already exists: $dest"
    return
}
$tmp = "$dest.$([Guid]::NewGuid().ToString('N')).tmp"
try { [IO.File]::WriteAllText($tmp,$json,$utf8); [IO.File]::Move($tmp,$dest) }
finally { if ([IO.File]::Exists($tmp)) { [IO.File]::Delete($tmp) } }
Write-Host "Receipt written: $dest"
Write-Host 'Review public skill names before staging. No private paths, raw plan or excerpts exported. No commit/push performed.'
