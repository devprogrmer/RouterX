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

function Assert-GameFilters([bool]$Expected) {
    # Active admission is the positive control for the same query after teardown.
    $file=Join-Path $env:RUNNER_TEMP ("rx-wfp-"+[guid]::NewGuid()+".xml")
    try {
        $null=& netsh.exe wfp show state "file=$file"
        if ($LASTEXITCODE -or !(Test-Path -LiteralPath $file)) {throw 'Cannot read WFP state'}
        $policy=New-Object System.Xml.XmlDocument
        $policy.XmlResolver=$null
        # netsh can concatenate WFP and IPsec inventories as sibling XML
        # documents. Preserve every section and parse them under one root.
        $sections=[IO.File]::ReadAllText($file) -replace '<\?xml\s[^?]*\?>',''
        $policy.LoadXml("<inventory>$sections</inventory>")
        $names=$policy.SelectNodes("//*[local-name()='displayData']/*[local-name()='name']")
        if (!$names.Count) {throw 'Empty WFP inventory'}
        $filter=$false
        $layer=$false
        foreach ($entry in $names) {
            if ($entry.InnerText -eq 'RouterX game endpoint') {$filter=$true}
            if ($entry.InnerText -eq 'RouterX scoped local admission') {$layer=$true}
        }
        if ($filter -ne $Expected -or $layer -ne $Expected) {throw "Unexpected RouterX filter or sublayer (expected active=$Expected)"}
    } finally {
        if (Test-Path -LiteralPath $file) {Remove-Item -LiteralPath $file -Force}
    }
}
