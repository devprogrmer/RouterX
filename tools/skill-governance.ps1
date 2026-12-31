[CmdletBinding()]
param(
    [Parameter(Mandatory=$true)][ValidateSet('Discover','CheckPlan','Verify')][string]$Mode,
    [Parameter(Mandatory=$true)][ValidatePattern('^[A-Za-z0-9][A-Za-z0-9_-]{0,79}$')][string]$TaskId
)
$ErrorActionPreference = 'Stop'
$utf8 = New-Object System.Text.UTF8Encoding($false)
$Root = [string](& git -C $PSScriptRoot rev-parse --show-toplevel)
if ($LASTEXITCODE -ne 0) { throw 'Not in a Git repository.' }
$Root = [IO.Path]::GetFullPath($Root)
$gitDir = [string](& git -C $Root rev-parse --absolute-git-dir)
if ($LASTEXITCODE -ne 0) { throw 'Cannot locate private Git metadata directory.' }
$head = [string](& git -C $Root rev-parse --verify HEAD)
if ($LASTEXITCODE -ne 0) { throw 'Cannot resolve HEAD.' }
$store = Join-Path $gitDir 'routerx-skill-governance'
$taskDir = Join-Path $store $TaskId
$catalogFile = Join-Path $taskDir 'catalog.json'
$planFile = Join-Path $taskDir 'plan.json'
$reviewFile = Join-Path $taskDir 'checked-plan.json'
function Hash-Text([string]$Value) {
    $sha = [Security.Cryptography.SHA256]::Create()
    try { return ([BitConverter]::ToString($sha.ComputeHash($utf8.GetBytes($Value)))).Replace('-','').ToLowerInvariant() }
    finally { $sha.Dispose() }
}
function Save-Json([string]$Path, $Value) {
    $tmp = "$Path.$([Guid]::NewGuid().ToString('N')).tmp"
    try {
        [IO.File]::WriteAllText($tmp, ($Value | ConvertTo-Json -Depth 20), $utf8)
        if ([IO.File]::Exists($Path)) { [IO.File]::Replace($tmp,$Path,[NullString]::Value) }
        else { [IO.File]::Move($tmp,$Path) }
    } finally { if ([IO.File]::Exists($tmp)) { [IO.File]::Delete($tmp) } }
}
function Meta-Value([string]$Body,[string]$Key) {
    $fm = [regex]::Match($Body, '(?s)\A\uFEFF?---\r?\n(.*?)\r?\n---(?:\r?\n|$)')
    if (!$fm.Success) { return '' }
    $m = [regex]::Match($fm.Groups[1].Value, '(?m)^' + [regex]::Escape($Key) + ':[ \t]*(.*)$')
    if (!$m.Success) { return '' }
    $val = $m.Groups[1].Value.Trim()
    if ($val -match '^[>|][+-]?$') {
        $tail = $fm.Groups[1].Value.Substring($m.Index + $m.Length)
        $block = [regex]::Match($tail,'^(?:\r?\n[ \t]+[^\r\n]*)+')
        if ($block.Success) { return (($block.Value -replace '\r?\n[ \t]+',' ').Trim()) }
        return ''
    }
    return $val.Trim('"',"'")
}
function Need-Text($Value,[string]$Field) {
    if ($Value -isnot [string] -or [string]::IsNullOrWhiteSpace($Value)) { throw "Missing or invalid $Field" }
}
function Assert-RepoPath([string]$Value) {
    Need-Text $Value 'evidence path'
    if ([IO.Path]::IsPathRooted($Value) -or $Value -match '(^|[\\/])\.git([\\/]|$)' -or $Value.Contains(':')) { throw "Invalid repo-relative evidence path: $Value" }
    $full = [IO.Path]::GetFullPath((Join-Path $Root $Value))
    $prefix = $Root.TrimEnd('\','/') + [IO.Path]::DirectorySeparatorChar
    if (!$full.StartsWith($prefix,[StringComparison]::OrdinalIgnoreCase) -or !(Test-Path -LiteralPath $full -PathType Leaf)) { throw "Evidence file missing or outside repo: $Value" }
}
$roots = [ordered]@{
    'user-agents' = (Join-Path $env:USERPROFILE '.agents\skills')
    'user-codex' = (Join-Path $env:USERPROFILE '.codex\skills')
    'repo-agents' = (Join-Path $Root '.agents\skills')
    'repo-codex' = (Join-Path $Root '.codex\skills')
}
if ($env:CODEX_HOME) { $roots['custom-codex'] = Join-Path $env:CODEX_HOME 'skills' }
$seenRoots = @{}
$entries = @()
foreach ($label in $roots.Keys) {
    $base = [IO.Path]::GetFullPath($roots[$label]).TrimEnd('\','/')
    if ($seenRoots.ContainsKey($base)) { continue }
    $seenRoots[$base] = $true
    if (!(Test-Path -LiteralPath $base -PathType Container)) { continue }
    foreach ($f in @(Get-ChildItem -LiteralPath $base -Recurse -Force -File -Filter 'SKILL.md')) {
        $relative = $f.FullName.Substring($base.Length).TrimStart('\','/') -replace '\\','/'
        $body = [IO.File]::ReadAllText($f.FullName)
        $name = Meta-Value $body 'name'
        $desc = Meta-Value $body 'description'
        $metadataReview = [string]::IsNullOrWhiteSpace($name) -or [string]::IsNullOrWhiteSpace($desc)
        if (!$name) { $name = $f.Directory.Name }
        $entries += [pscustomobject]@{
            id = "${label}:$relative"; name = $name; description = $desc;
            sha256 = (Get-FileHash -LiteralPath $f.FullName -Algorithm SHA256).Hash.ToLowerInvariant();
            metadata_review = $metadataReview; local_path = $f.FullName
        }
    }
}
$entries = @($entries | Sort-Object id)
if ($entries.Count -eq 0) { throw 'No skills discovered; check environment.' }
$index = @{}
foreach ($e in $entries) {
    if ($index.ContainsKey($e.id)) { throw "Duplicate catalog ID: $($e.id)" }
    $index[$e.id] = $e
}
$fingerprint = Hash-Text (($entries | ForEach-Object { "$($_.id)`t$($_.sha256)" }) -join "`n")
if ($Mode -eq 'Discover') {
    New-Item -ItemType Directory -Path $taskDir -Force | Out-Null
    Save-Json $catalogFile ([ordered]@{task_id=$TaskId; fingerprint=$fingerprint; entries=$entries; discovery=[Guid]::NewGuid().ToString('N')})
    if (!(Test-Path -LiteralPath $planFile)) {
        Save-Json $planFile ([ordered]@{
            task_id=$TaskId; scope=''; catalog_fingerprint=$fingerprint; provider_catalog_review='';
            selected=@(); excluded_groups=@(); unavailable=@(); acceptance_evidence=''; verified_revision=''
        })
    }
    Write-Host "Discovered: $($entries.Count) skill files"
    Write-Host "Catalog (private): $catalogFile"
    Write-Host "Plan (private): $planFile"
    Write-Host 'Existing plan was preserved. Classify all IDs; do not copy private paths to Git.'
    return
}
if (!(Test-Path -LiteralPath $planFile -PathType Leaf)) { throw 'Run Discover first.' }
$catalog = Get-Content -LiteralPath $catalogFile -Raw | ConvertFrom-Json
if ($catalog.task_id -cne $TaskId -or $catalog.fingerprint -cne $fingerprint -or
    $catalog.discovery -cnotmatch '^[a-f0-9]{32}$') { throw 'Task/catalog mismatch. Run Discover first.' }
$p = Get-Content -LiteralPath $planFile -Raw | ConvertFrom-Json
if ($p.task_id -cne $TaskId -or $p.catalog_fingerprint -cne $fingerprint) { throw 'Task/catalog mismatch. Rediscover and review changed skills before continuing.' }
Need-Text $p.scope 'scope'
Need-Text $p.provider_catalog_review 'provider_catalog_review'
$covered = @{}
function Mark-Id([string]$Id) {
    Need-Text $Id 'catalog ID'
    if (!$index.ContainsKey($Id)) { throw "Unknown catalog ID: $Id" }
    if ($covered.ContainsKey($Id)) { throw "ID classified twice: $Id" }
    $covered[$Id] = $true
}
$selectedCount = 0
foreach ($item in $p.selected) {
    if ($null -eq $item) { continue }
    Mark-Id $item.id
    $selectedCount++
    Need-Text $item.why 'selection rationale'
    Need-Text $item.screening 'safety/licensing/compatibility review'
    Need-Text $item.references_reviewed 'reference review (or reason none apply)'
    if ($item.read_sha256 -cne $index[$item.id].sha256) { throw "Missing/stale skill read hash: $($item.id)" }
    if ($item.disposition -notin @('apply','restricted')) { throw "Invalid disposition: $($item.id)" }
    if ($item.disposition -eq 'restricted') {
        Need-Text $item.restrictions 'restricted instruction justification and authorized equivalent'
        if ($item.resolution -notin @('authorized-equivalent','not-required','unresolved')) { throw 'Invalid restricted-skill resolution.' }
        if ($Mode -eq 'Verify' -and $item.resolution -eq 'unresolved') { throw "Unresolved required instruction: $($item.id)" }
    }
    if ($Mode -eq 'Verify') {
        if (@($item.applied | Where-Object { $null -ne $_ }).Count -lt 1) { throw "No applied instruction evidence: $($item.id)" }
        $body = [IO.File]::ReadAllText($index[$item.id].local_path)
        $body = $body -replace '\s+',' '
        foreach ($action in $item.applied) {
            Need-Text $action.instruction 'exact skill instruction excerpt'
            $quote = ($action.instruction -replace '\s+',' ').Trim()
            if ($quote.Length -lt 12 -or $body.IndexOf($quote,[StringComparison]::Ordinal) -lt 0) { throw "Instruction excerpt not found: $($item.id)" }
            Need-Text $action.result 'how instruction was applied'
            $evidencePaths = @($action.evidence_paths | Where-Object { $null -ne $_ })
            if ($evidencePaths.Count -eq 0) { throw "No repo evidence path: $($item.id)" }
            foreach ($path in $evidencePaths) { Assert-RepoPath $path }
        }
    }
}
if ($selectedCount -eq 0) { throw 'No applicable skills selected. Engineering tasks require a justified selection.' }
if ($TaskId -match '^J(4[4-9]|[5-9][0-9])$') {
    $rules = Get-Content -LiteralPath (Join-Path $PSScriptRoot 'required_task_skills.json') -Raw | ConvertFrom-Json
    $required = @($rules.$TaskId)
    if ($required.Count -lt 2 -or $TaskId -cnotmatch '^J') { throw "Missing or invalid skill policy for $TaskId" }
    $names = foreach ($item in $p.selected) {
        if ($item.disposition -ceq 'apply') { $index[$item.id].name }
    }
    foreach ($skill in $required) {
        if ($skill -cnotin @($names)) { throw "$TaskId requires applied skill $skill" }
    }
}
foreach ($group in $p.excluded_groups) {
    if ($null -eq $group) { continue }
    if ($group.kind -notin @('not-relevant','redundant','blocked')) { throw 'Invalid exclusion group kind.' }
    Need-Text $group.reason 'exclusion rationale'
    if ($group.kind -ne 'not-relevant') { Need-Text $group.alternative 'authorized equivalent or documented blocker' }
    if ($group.kind -eq 'blocked') {
        if ($group.resolution -notin @('authorized-equivalent','not-required','unresolved')) { throw 'Invalid blocked-skill resolution.' }
        if ($Mode -eq 'Verify' -and $group.resolution -eq 'unresolved') { throw 'Unresolved blocked skill group.' }
    }
    foreach ($id in $group.ids) { Mark-Id $id }
}
foreach ($u in $p.unavailable) {
    if ($null -eq $u) { continue }
    Need-Text $u.name 'unavailable skill name'
    Need-Text $u.reason 'unavailable skill reason'
    Need-Text $u.alternative 'authorized equivalent or blocker'
    if ($u.resolution -notin @('authorized-equivalent','not-required','unresolved')) { throw 'Invalid unavailable-skill resolution.' }
    if ($Mode -eq 'Verify' -and $u.resolution -eq 'unresolved') { throw "Unresolved unavailable skill: $($u.name)" }
}
$unclassified = @($entries | Where-Object { !$covered.ContainsKey($_.id) })
if ($unclassified.Count) { throw "Unclassified skills: $($unclassified.Count). Review the catalog, including overlap and scope." }
# Bind the review to planning inputs only. Applied actions and the tested
# revision are intentionally populated after the implementation commit.
$review = [ordered]@{
    task = $TaskId
    discovery = $catalog.discovery
    fingerprint = $fingerprint
    scope = $p.scope
    provider = $p.provider_catalog_review
    selected = @($p.selected | Select-Object id,read_sha256,why,screening,references_reviewed,disposition,restrictions,resolution)
    exclusions = $p.excluded_groups
    unavailable = $p.unavailable
}
$digest = Hash-Text (ConvertTo-Json -InputObject $review -Depth 20 -Compress)
if ($Mode -eq 'Verify') {
    Need-Text $p.acceptance_evidence 'revision-specific acceptance evidence and hosted results or justified pending gates'
    if ($p.verified_revision -cne $head) { throw 'verified_revision must equal current HEAD; reconcile acceptance evidence after commits.' }
    if (!(Test-Path -LiteralPath $reviewFile -PathType Leaf) -or
        (Get-Content -Raw -LiteralPath $reviewFile | ConvertFrom-Json).digest -cne $digest) {
        throw 'CheckPlan required for this discovery and plan.'
    }
    Write-Host "SKILL EVIDENCE GATE PASS (structural checks only): $TaskId; selected=$selectedCount; catalog=$($entries.Count)"
    Write-Host 'This does not certify implementation, hosted results, safety or truthful model behavior.'
} else {
    Save-Json $reviewFile ([ordered]@{digest=$digest; revision=$head})
    Write-Host "SKILL PLAN PASS (structural checks only): $TaskId; selected=$selectedCount; catalog=$($entries.Count)"
}
