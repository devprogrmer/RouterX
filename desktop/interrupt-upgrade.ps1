# Separate hosted test process. Stop after the real NSIS process exits and
# before the updater can verify or roll back. No fault switch in the updater.
$ErrorActionPreference='Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted') {throw 'Hosted only'}
$params=Get-Content -Raw -LiteralPath "$env:RUNNER_TEMP\rx-upgrade-public.json" | ConvertFrom-Json -AsHashtable
$scriptPath=Join-Path $PSScriptRoot 'maintenance-common.ps1'
$line=@(Select-String -LiteralPath $scriptPath -Pattern '^\s*Assert-RouterXInstallation \$Release$')
if ($line.Count -ne 1) {throw 'Post-install boundary changed'}
$null=Set-PSBreakpoint -Script $scriptPath -Line $line[0].LineNumber -Action { [Environment]::Exit(73) }
& "$PSScriptRoot/upgrade.ps1" @params
throw 'Expected updater interruption'
