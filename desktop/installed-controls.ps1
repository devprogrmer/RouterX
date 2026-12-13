# Only the disposable hosted NSIS installation. Use the actual WebView2 controls.
param([Parameter(Mandatory=$true)][int]$ClientId)
$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted') { throw 'Hosted runner only' }
Add-Type -AssemblyName UIAutomationClient,UIAutomationTypes
$dir = Join-Path $env:ProgramFiles RouterX
$client = Get-Process -Id $ClientId
if ($client.Path -ne "$dir\routerx.exe" -or !$client.MainWindowHandle) { throw 'Unexpected desktop' }
$root = [System.Windows.Automation.AutomationElement]::FromHandle($client.MainWindowHandle)
function Invoke-DesktopButton([string]$Label) {
    $filter = [System.Windows.Automation.PropertyCondition]::new(
        [System.Windows.Automation.AutomationElement]::ControlTypeProperty,
        [System.Windows.Automation.ControlType]::Button)
    for ($i=0; $i -lt 48; $i++) {
        $buttons = $root.FindAll([System.Windows.Automation.TreeScope]::Descendants,$filter)
        foreach ($button in $buttons) {
            if ($button.Current.Name.Trim() -eq $Label -and $button.Current.IsEnabled) {
                $button.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern).Invoke()
                Write-Host "Invoked installed desktop button $Label"
                return
            }
        }
        Start-Sleep -Milliseconds 250
    }
    throw "Button $Label unavailable among $($buttons.Count) buttons"
}

Invoke-DesktopButton 'English'
Copy-Item -Recurse "$env:RUNNER_TEMP\rx-installer\client","$env:RUNNER_TEMP\rx-installer\server" -Destination $dir
Copy-Item ../windows/service/target/release/examples/fixture.exe $dir
$game = Start-Process "$dir\fixture.exe" -ArgumentList @(('"'+$dir+'"'),'disconnect') -WindowStyle Hidden -PassThru -RedirectStandardOutput "$env:RUNNER_TEMP\game.log" -RedirectStandardError "$env:RUNNER_TEMP\game.err"
try {
    # Keep a process handle available for Windows PowerShell exit-code collection.
    $null = $game.Handle
    Invoke-DesktopButton 'Boost game'
    for ($i=0; $i -lt 40; $i++) {
        if (Test-Path "$dir\state\echoed") {break}
        if ($game.HasExited) {throw 'Game stopped before echo'}
        Start-Sleep -Milliseconds 250
    }
    if ($i -eq 40 -or !(Test-Path "$dir\state\endpoint")) {throw 'Installed desktop failed to enable game traffic'}
    Invoke-DesktopButton 'Disconnect'
    if (!$game.WaitForExit(12000) -or $game.ExitCode -ne 0) {throw 'Active endpoint did not disconnect'}
    Get-Content "$env:RUNNER_TEMP\game.log"
    if ((Test-Path "$dir\state\endpoint") -or (Test-Path "$dir\route.signed")) {throw 'Game state survived withdrawal'}
    Write-Host 'Installed desktop forwarded game traffic and disconnected'
} finally {
    if (!$game.HasExited) {Stop-Process -InputObject $game -Force}
    Get-Content "$env:RUNNER_TEMP\game.err"
}
