function Assert-GameFilters([bool]$Expected, [int]$GateCount = -1, [string]$Scratch = $env:RUNNER_TEMP) {
    # Hosted active admission is the positive control for the same query after teardown.
    $file=Join-Path $Scratch ("rx-wfp-"+[guid]::NewGuid()+".xml")
    try {
        $null=& "$env:windir\System32\netsh.exe" wfp show state "file=$file"
        if ($LASTEXITCODE -or !(Test-Path -LiteralPath $file)) {throw 'Cannot read WFP state'}
        $policy=New-Object System.Xml.XmlDocument
        $policy.XmlResolver=$null
        # netsh can concatenate WFP and IPsec inventories as sibling XML
        # documents. Preserve every section and parse them under one root.
        $sections=[IO.File]::ReadAllText($file) -replace '<\?xml\s[^?]*\?>',''
        $policy.LoadXml("<inventory>$sections</inventory>")
        $names=$policy.SelectNodes("//*[local-name()='displayData']/*[local-name()='name']")
        if (!$names.Count) {throw 'Empty WFP inventory'}
        $filters=0
        $layers=0
        foreach ($entry in $names) {
            if (!$Expected -and $entry.InnerText -in 'RouterX scoped game connect','RouterX signed game origin') {
                throw 'Native redirect objects remain active'
            }
            if ($entry.InnerText -eq 'RouterX game endpoint') {$filters++}
            if ($entry.InnerText -eq 'RouterX scoped local admission') {$layers++}
        }
        if (($filters -gt 0) -ne $Expected -or ($layers -gt 0) -ne $Expected) {throw "Unexpected RouterX filter or sublayer (expected active=$Expected)"}
        # Each dynamic gate commits a permit/block pair per family and transport.
        if ($GateCount -ge 0 -and ($filters -ne 8*$GateCount -or $layers -ne $GateCount)) {
            throw "Expected $GateCount gates, found $filters filters and $layers sublayers"
        }
    } finally {
        if (Test-Path -LiteralPath $file) {Remove-Item -LiteralPath $file -Force}
    }
}
