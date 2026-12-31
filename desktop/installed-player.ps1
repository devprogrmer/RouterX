param([Parameter(Mandatory=$true)][string]$Leaf)
$ErrorActionPreference='Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted') {throw 'Hosted only'}
Add-Type -AssemblyName UIAutomationClient,UIAutomationTypes
$policy='HKLM:\SOFTWARE\Policies\RouterX'
$hostsFile="$env:SystemRoot\System32\drivers\etc\hosts"
$original=[IO.File]::ReadAllBytes($hostsFile)
$site='player.routerx.test'
if ((Test-Path $policy) -or [IO.File]::ReadAllText($hostsFile).Contains($site)) {throw 'Existing account configuration'}
$cert=[Security.Cryptography.X509Certificates.X509Certificate2]::new($Leaf)
if ($cert.GetNameInfo('DnsName',$false) -ne $site -or $cert.HasPrivateKey) {throw 'Unexpected leaf'}
# Trust only this short-lived non-CA leaf on the disposable machine. The
# interactive user store can wait for a desktop confirmation in unattended CI.
$constraints=$cert.Extensions | Where-Object {$_.Oid.Value -eq '2.5.29.19'}
if (!$constraints -or $constraints.CertificateAuthority -or $cert.NotAfter -gt (Get-Date).AddMinutes(11) -or
    $cert.NotAfter -le (Get-Date)) {throw 'Expected short-lived end entity'}
Write-Host 'Opening isolated machine certificate store'
$store=[Security.Cryptography.X509Certificates.X509Store]::new('Root','LocalMachine')
$store.Open('ReadWrite')
function Find-Control([string]$Name,[string]$Kind,[switch]$Enabled) {
    $condition=[System.Windows.Automation.PropertyCondition]::new(
      [System.Windows.Automation.AutomationElement]::ControlTypeProperty,
      [System.Windows.Automation.ControlType]::$Kind)
    for ($i=0;$i -lt 60;$i++) {
        $items=$root.FindAll([System.Windows.Automation.TreeScope]::Descendants,$condition)
        $ordinal=0
        foreach ($item in $items) {
            try {
                # UIA may return anonymous text runs while React replaces a
                # busy result. Retry discovery only, never repeat an action.
                $label=$item.Current.Name
                if (!$label -or $label.Trim() -cne $Name) {continue}
                if ($Enabled -and !$item.Current.IsEnabled) {continue}
                if ($Name -eq 'Revoke device') {
                    $ordinal++
                    $secondary=[IO.File]::ReadAllText("$Leaf.secondary")
                    if ($secondary -notin @('1','2')) {throw 'Invalid secondary device index'}
                    if ($ordinal -ne [int]$secondary) {continue}
                }
                Write-Host "Found installed $Kind control: $Name"
                return $item
            } catch [System.Windows.Automation.ElementNotAvailableException] {continue}
        }
        Start-Sleep -Milliseconds 150
    }
    throw "Unavailable account control: $Name"
}
function Invoke-Control([string]$Name) {
    $button=Find-Control $Name Button -Enabled
    if ($Name -in @('Subscription','Devices & sessions','Notifications','My tickets')) {
        # These WebView2 buttons expose aria-pressed through UIA TogglePattern.
        $toggle=$button.GetCurrentPattern([System.Windows.Automation.TogglePattern]::Pattern)
        if ($toggle.Current.ToggleState -ne [System.Windows.Automation.ToggleState]::Off) {
            throw "Unexpected initial account section: $Name"
        }
        $toggle.Toggle()
        for ($i=0;$i -lt 30;$i++) {
            if ($toggle.Current.ToggleState -eq [System.Windows.Automation.ToggleState]::On) {
                Write-Host "Installed account section selected: $Name"
                return
            }
            Start-Sleep -Milliseconds 100
        }
        throw "Account section not selected: $Name"
    }
    $expand=$null
    if ($Name -eq 'Contact support' -and $button.TryGetCurrentPattern([System.Windows.Automation.ExpandCollapsePattern]::Pattern,[ref]$expand)) {
        if (!$expand) {throw 'Missing support expansion pattern'}
        $expand.Expand()
    } else {
        $button.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern).Invoke()
    }
    Write-Host "Installed action: $Name"
}
function Save-AccountSurface([string]$View,[string]$Action) {
    $node=Find-Control $Action Button -Enabled
    if ($node.Current.IsOffscreen) {
        $scroll=$node.GetCurrentPattern([System.Windows.Automation.ScrollItemPattern]::Pattern)
        $scroll.ScrollIntoView()
        Start-Sleep -Milliseconds 300
    }
    if ($node.Current.IsOffscreen) { throw "Account action remains off screen: $Action" }
    Save-InstalledFrame $View
}
function Set-Field([string]$Name,[string]$Value) {
    $edit=Find-Control $Name Edit -Enabled
    try {$edit.GetCurrentPattern([System.Windows.Automation.ValuePattern]::Pattern).SetValue($Value)}
    catch {throw "Could not set $Name"}
}
try {
    if ($store.Certificates.Contains($cert)) {throw 'Unexpected existing fixture trust'}
    $store.Add($cert)
    $added=$true
    Write-Host 'Installed disposable player leaf'
    [IO.File]::AppendAllText($hostsFile,[Environment]::NewLine+"127.0.0.1 $site"+[Environment]::NewLine)
    if (Test-Path $policy) {throw "Unmanaged player unexpectedly provisioned"}
    $env:WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS='--force-renderer-accessibility'
    $env:WEBVIEW2_USER_DATA_FOLDER=Join-Path $env:RUNNER_TEMP 'identity-webview'
    $exe="$env:ProgramFiles\RouterX\routerx.exe"
    Write-Host 'Starting verified installed player'
    $client=Start-Process $exe -PassThru
    for ($i=0;$i -lt 100;$i++){
        $client.Refresh()
        if ($client.MainWindowHandle -and $client.MainWindowTitle -eq 'RouterX') {break}
        Start-Sleep -Milliseconds 150
    }
    if ($client.Path -ne $exe -or !$client.MainWindowHandle) {throw 'Installed player unavailable'}
    Write-Host 'Installed window discovered'
    $root=[System.Windows.Automation.AutomationElement]::FromHandle($client.MainWindowHandle)
    Invoke-Control 'English'
    Invoke-Control 'Account'
    Invoke-Control 'Sign in or manage account'
    # Closing an unfinished form must neither submit nor retain its contents.
    Set-Field Username 'discarded_name'
    Invoke-Control 'Close'
    Invoke-Control 'Account'
    Invoke-Control 'Sign in or manage account'
    $empty=Find-Control Username Edit -Enabled
    if ($empty.GetCurrentPattern([System.Windows.Automation.ValuePattern]::Pattern).Current.Value) {throw 'Draft survived cancellation'}
    Invoke-Control 'Create account'
    $password=[guid]::NewGuid().ToString('N')
    Set-Field Username 'desktop_player'
    Set-Field Password $password
    Invoke-Control 'Create account'
    Invoke-Control 'I saved the code'
    Set-Field Username 'desktop_player'
    Set-Field Password ([guid]::NewGuid().ToString('N'))
    Invoke-Control 'Sign in'
    [void](Find-Control 'The service declined this request. Check the details and try again.' Text)
    Set-Field Username 'desktop_player'
    Set-Field Password $password
    Invoke-Control 'Sign in'
    Invoke-Control 'Check session'
    Invoke-Control 'Subscription and devices'
    [void](Find-Control 'Registered devices' Text)
    [void](Find-Control 'Orders awaiting payment' Text)
    [void](Find-Control 'Undelivered notices' Text)
    Invoke-Control 'Game usage'
    Invoke-Control 'Enable usage history'
    [void](Find-Control 'No relay reports yet.' Text)
    Invoke-Control 'Game usage'
    [void](Find-Control 'arena' Text)
    [void](Find-Control '14' Text)
    [void](Find-Control '39' Text)
    Invoke-Control 'Stop and erase usage history'
    [void](Find-Control 'Enable usage history' Button -Enabled)
    Invoke-Control 'Check notifications'
    [void](Find-Control 'Order created' Text)
    Invoke-Control 'Mark as read'
    [void](Find-Control 'No notifications ready for delivery.' Text)
    . (Join-Path $PSScriptRoot 'installed-frame.ps1')
    Invoke-Control 'Subscription'
    [void](Find-Control 'Create order' Button -Enabled)
    Save-AccountSurface 'en-dark-subscription' 'Create order'
    Invoke-Control 'Create order'
    Invoke-Control 'Confirm'
    [void](Find-Control 'Create order' Button -Enabled)
    Invoke-Control 'Devices & sessions'
    [void](Find-Control 'This session' Text)
    Save-AccountSurface 'en-dark-sessions' 'End play'
    Invoke-Control 'End play'
    Invoke-Control 'Confirm'
    Invoke-Control 'Revoke device'
    Invoke-Control 'Confirm'
    Invoke-Control 'End session'
    Invoke-Control 'Confirm'
    [void](Find-Control 'This session' Text)
    Invoke-Control 'Notifications'
    [void](Find-Control 'Order created' Text)
    Save-AccountSurface 'en-dark-notifications' 'Allow account alerts'
    Invoke-Control 'Allow account alerts'
    Invoke-Control 'Confirm'
    Invoke-Control 'Disable account alerts'
    Invoke-Control 'Confirm'
    [void](Find-Control 'Allow account alerts' Button -Enabled)
    Invoke-Control 'Back to account'
    Invoke-Control 'My tickets'
    Set-Field 'New ticket without personal details' 'Draft for recovery'
    Invoke-Control 'Save draft in account'
    [void](Find-Control 'Replace draft in account' Button -Enabled)
    Invoke-Control 'Back to account'
    Invoke-Control 'Contact support'
    Set-Field 'Describe the problem' 'Hosted connection question'
    Invoke-Control 'Send to support'
    [void](Find-Control 'Ticket received' Text)
    Invoke-Control 'Check session'
    [void](Find-Control 'Sign in' Button -Enabled)
    Set-Field Username 'desktop_player'
    Set-Field Password $password
    Invoke-Control 'Sign in'
    Invoke-Control 'My tickets'
    Invoke-Control 'Restore saved draft'
    [void](Find-Control 'Delete saved draft' Button -Enabled)
    $draftField=Find-Control 'New ticket without personal details' Edit -Enabled
    if ($draftField.GetCurrentPattern([System.Windows.Automation.ValuePattern]::Pattern).Current.Value -cne 'Draft for recovery') {throw 'Support draft lost after expiry'}
    Invoke-Control 'Delete saved draft'
    [void](Find-Control 'No saved draft.' Text)
    Invoke-Control 'Back to account'
    Invoke-Control 'Sign out'
    [void](Find-Control 'Signed out here. The server could not confirm sign-out.' Text)
    Invoke-Control 'Check again'
    [void](Find-Control 'Sign in' Button -Enabled)
    # An ordinary process restart must retain the user key without persisting
    # account input. The Go fixture asserts one binding after all three logins.
    Invoke-Control 'Close'
    Invoke-Control 'Close window'
    if (!$client.WaitForExit(8000)) {throw 'Account restart did not close cleanly'}
    $client=Start-Process $exe -PassThru
    for ($i=0;$i -lt 100;$i++){
        $client.Refresh()
        if ($client.HasExited) {throw 'Account restart exited early'}
        if ($client.MainWindowHandle -and $client.MainWindowTitle -eq 'RouterX') {break}
        Start-Sleep -Milliseconds 150
    }
    if ($i -eq 100 -or $client.Path -ne $exe) {throw 'Installed account restart unavailable'}
    $root=[System.Windows.Automation.AutomationElement]::FromHandle($client.MainWindowHandle)
    Invoke-Control 'Account'
    Invoke-Control 'Sign in or manage account'
    $fresh=Find-Control Username Edit -Enabled
    if ($fresh.GetCurrentPattern([System.Windows.Automation.ValuePattern]::Pattern).Current.Value) {throw 'Account input survived restart'}
    Write-Host 'Installed player restarted with empty account input'
    Set-Field Username 'desktop_player'
    Set-Field Password $password
    Invoke-Control 'Sign in'
    # Reopen the authenticated panel without repeating any account mutation.
    Invoke-Control 'Subscription'
    [void](Find-Control 'Create order' Button -Enabled)
    Invoke-Control 'Close'
    Invoke-Control 'Switch theme'
    Invoke-Control 'Account'
    Invoke-Control 'Sign in or manage account'
    Invoke-Control 'Resume · Subscription'
    Save-AccountSurface 'en-light-subscription' 'Create order'
    Invoke-Control 'Close'
    Invoke-Control 'فارسی'
    Invoke-Control 'حساب کاربری'
    Invoke-Control 'ورود و مدیریت حساب'
    Invoke-Control 'ادامهٔ · اشتراک'
    Save-AccountSurface 'fa-light-subscription' 'ثبت سفارش'
    Invoke-Control 'بستن'
    Invoke-Control 'تغییر پوسته'
    Invoke-Control 'حساب کاربری'
    Invoke-Control 'ورود و مدیریت حساب'
    Invoke-Control 'ادامهٔ · اشتراک'
    Save-AccountSurface 'fa-dark-subscription' 'ثبت سفارش'
    Invoke-Control 'بستن'
    Invoke-Control 'English'
    Invoke-Control 'Account'
    Invoke-Control 'Sign in or manage account'
    Invoke-Control 'Resume · Subscription'
    [void](Find-Control 'Create order' Button -Enabled)
    Invoke-Control 'Sign out'
    [void](Find-Control 'Sign in' Button -Enabled)
    Invoke-Control 'Close'
    # Deliberately switch policy after the entire unmanaged flow completed.
    $wrong='mismatch.routerx.test'
    if ([IO.File]::ReadAllText($hostsFile).Contains($wrong)) {throw 'Existing mismatch fixture'}
    [IO.File]::AppendAllText($hostsFile,[Environment]::NewLine+"127.0.0.1 $wrong"+[Environment]::NewLine)
    New-Item -Path $policy -ErrorAction Stop | Out-Null
    $createdPolicy=$true
    New-ItemProperty $policy -Name AccountHost -Value 'https://invalid.test' -PropertyType String | Out-Null
    Invoke-Control 'Account'
    Invoke-Control 'Sign in or manage account'
    [void](Find-Control 'No account server is configured on this device. Contact your administrator.' Text)
    Invoke-Control 'Close'
    Set-ItemProperty $policy -Name AccountHost -Value $wrong
    Invoke-Control 'Account'
    Invoke-Control 'Sign in or manage account'
    Set-Field Username 'mismatch_fixture'
    Set-Field Password ([guid]::NewGuid().ToString('N'))
    Invoke-Control 'Sign in'
    [void](Find-Control 'Account service unavailable. Check your connection before retrying.' Text)
    Invoke-Control 'Close'
    Remove-ItemProperty -LiteralPath $policy -Name AccountHost
    Invoke-Control 'Account'
    Invoke-Control 'Sign in or manage account'
    Set-Field Username 'redirect_fixture'
    Set-Field Password ([guid]::NewGuid().ToString('N'))
    Invoke-Control 'Sign in'
    [void](Find-Control 'Account service unavailable. Check your connection before retrying.' Text)
    Invoke-Control 'Close'
    Invoke-Control 'Close window'
    if (!$client.WaitForExit(8000)) {throw 'Caption failed to close the installed window'}
} catch {
    Write-Host "Installed player failure at script line $($_.InvocationInfo.ScriptLineNumber)"
    throw
} finally {
    if ($client -and !$client.HasExited) {Stop-Process -InputObject $client -Force}
    if ($added) {
        $store.Remove($cert)
        if ($store.Certificates.Contains($cert)) {throw 'Fixture leaf cleanup failed'}
        Write-Host 'Removed disposable player leaf'
    }
    if ($createdPolicy -and (Test-Path -LiteralPath $policy)) {
        Remove-ItemProperty -LiteralPath $policy -Name AccountHost -ErrorAction SilentlyContinue
    }
    $store.Close()
    [IO.File]::WriteAllBytes($hostsFile,$original)
}
