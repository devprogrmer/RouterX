# Hosted qualification only. Keep addresses and policy details off stdout.
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted') {throw 'Hosted only'}

function Get-InstallationNetworkState {
    # Ignore countdowns, traffic counters and transient neighbor cache entries.
    $routes=@(Get-NetRoute -PolicyStore ActiveStore -ErrorAction Stop |
        ForEach-Object {"$($_.InterfaceIndex)|$($_.DestinationPrefix)|$($_.NextHop)|$($_.RouteMetric)"} |
        Sort-Object)
    $dns=@(Get-DnsClientServerAddress -ErrorAction Stop |
        ForEach-Object {"$($_.InterfaceIndex)|$($_.AddressFamily)|$($_.ServerAddresses -join ',')"} |
        Sort-Object)
    $adapters=@(Get-NetAdapter -IncludeHidden -ErrorAction Stop |
        ForEach-Object {"$($_.InterfaceGuid)|$($_.ifIndex)|$($_.AdminStatus)"} |
        Sort-Object)
    if (!$routes.Count -or !$dns.Count -or !$adapters.Count) {throw 'Incomplete network snapshot'}
    return @{routes=$routes; DNS=$dns; adapters=$adapters}
}

function Assert-InstallationNetworkState($Baseline,[string]$Stage) {
    $current=Get-InstallationNetworkState
    foreach ($kind in $Baseline.Keys) {
        if (Compare-Object $Baseline[$kind] $current[$kind] -CaseSensitive) {
            throw "Network state changed after $Stage ($kind)"
        }
    }
    Write-Host "Routes, DNS and adapters unchanged after $Stage"
}

. "$PSScriptRoot/../windows/driver/maintenance/game-filters.ps1"
