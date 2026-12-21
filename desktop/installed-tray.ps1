# Test the installed tray-icon 0.25.1 callback and native menu on the disposable desktop.
# No global input. Only address windows belonging to the process we just launched.
$ErrorActionPreference='Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted') {throw 'Hosted only'}
. "$PSScriptRoot/network-state.ps1"
Add-Type @'
using System;
using System.Runtime.InteropServices;
using System.Text;
using System.Threading;
public static class InstalledTray {
    [DllImport("user32.dll", CharSet=CharSet.Unicode)]
    static extern IntPtr FindWindowEx(IntPtr parent, IntPtr after, string cls, string title);
    [DllImport("user32.dll")] static extern uint GetWindowThreadProcessId(IntPtr h, out uint owner);
    [DllImport("user32.dll")] static extern bool PostMessage(IntPtr h, uint msg, int w, int l);
    [DllImport("user32.dll")] static extern IntPtr SendMessageTimeout(IntPtr h, uint msg, IntPtr w,
        IntPtr l, uint flags, uint timeout, out IntPtr result);
    [DllImport("user32.dll", CharSet=CharSet.Unicode)]
    static extern int GetMenuString(IntPtr menu, int pos, StringBuilder label, int size, uint flags);
    [DllImport("user32.dll")] static extern int GetMenuItemID(IntPtr menu, int pos);
    [DllImport("user32.dll")] static extern uint GetMenuState(IntPtr menu, int pos, uint flags);
    [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr h);
    static IntPtr Find(uint pid, string cls) {
        for (int i=0; i<80; i++) {
            IntPtr h=IntPtr.Zero;
            while ((h=FindWindowEx(IntPtr.Zero,h,cls,null))!=IntPtr.Zero) {
                uint owner;
                GetWindowThreadProcessId(h,out owner);
                if (owner==pid) return h;
            }
            Thread.Sleep(50);
        }
        throw new Exception("Missing installed window "+cls);
    }
    static void Post(IntPtr h, uint msg, int w, int l) {
        if (!PostMessage(h,msg,w,l)) throw new Exception("Notification failed");
    }
    public static void Invoke(uint pid, string label, bool startup) {
        IntPtr tray=Find(pid,"tray_icon_app");
        if (label=="Left") { Post(tray,6002,0,0x202); return; }
        Post(tray,6002,0,0x205); // WM_RBUTTONUP via tray-icon's notification message
        IntPtr menu=IntPtr.Zero;
        try {
            IntPtr popup=Find(pid,"#32768");
            // MN_GETHMENU on the native popup. Discover command IDs from the actual labels.
            if (SendMessageTimeout(popup,0x1e1,IntPtr.Zero,IntPtr.Zero,2,2000,out menu)==IntPtr.Zero ||
                menu==IntPtr.Zero) throw new Exception("Missing popup menu");
            for (int pos=0; pos<4; pos++) {
                var name=new StringBuilder(256);
                GetMenuString(menu,pos,name,name.Capacity,0x400);
                if (!name.ToString().EndsWith("/  "+label,StringComparison.Ordinal)) continue;
                int id=GetMenuItemID(menu,pos);
                uint state=GetMenuState(menu,pos,0x400);
                if (id<=0 || id>65535 || (state&3)!=0 ||
                    (label=="Open at sign-in" && ((state&8)!=0)!=startup))
                    throw new Exception("Unexpected native menu state for "+label);
                Post(tray,0x1f,0,0); // WM_CANCELMODE before routing WM_COMMAND
                Post(tray,0x111,id,0);
                return;
            }
            throw new Exception("Missing tray command "+label);
        } catch { Post(tray,0x1f,0,0); throw; }
    }
}
'@
$exe=Join-Path $env:ProgramFiles 'RouterX\routerx.exe'
$run='HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
$name='RouterX Desktop'
$expected='"'+$exe+'"'
function Get-StartupCommand {
    if (Test-Path $run) { (Get-Item $run).GetValue($name) }
}
function Wait-TrayState([scriptblock]$Check,[string]$Step) {
    for ($i=0; $i -lt 100; $i++) {
        if ($app.HasExited) {throw "Unexpected exit at $Step"}
        if (& $Check) {return}
        Start-Sleep -Milliseconds 150
    }
    throw "Installed tray failed at $Step"
}
if ($null -ne (Get-StartupCommand)) {throw 'Unexpected existing startup value'}
$service=Get-CimInstance Win32_Service -Filter "Name='RouterXService'"
try {
    foreach ($enabled in $false,$true) {
        if ($enabled -and (Get-StartupCommand) -cne $expected) {throw 'Lost opt-in across desktop exit'}
        $app=Start-Process $exe -PassThru
        try {
            Wait-TrayState { $app.Refresh(); $app.MainWindowTitle -ceq 'RouterX' } 'ready'
            $window=$app.MainWindowHandle
            foreach ($action in 'Show','Left') {
                [InstalledTray]::Invoke($app.Id,'Hide',$enabled)
                Wait-TrayState { ![InstalledTray]::IsWindowVisible($window) } 'Hide'
                [InstalledTray]::Invoke($app.Id,$action,$enabled)
                Wait-TrayState { [InstalledTray]::IsWindowVisible($window) } $action
            }
            [InstalledTray]::Invoke($app.Id,'Open at sign-in',$enabled)
            if ($enabled) {Wait-TrayState { $null -eq (Get-StartupCommand) } 'opt-out'}
            else {Wait-TrayState { (Get-StartupCommand) -ceq $expected } 'opt-in'}
            [InstalledTray]::Invoke($app.Id,'Quit app',$enabled)
            if (!$app.WaitForExit(10000) -or $app.ExitCode -ne 0) {throw 'Tray quit failed'}
        } finally {
            if (!$app.HasExited) {Stop-Process -InputObject $app}
        }
        $after=Get-CimInstance Win32_Service -Filter "Name='RouterXService'"
        if ($after.ProcessId -ne $service.ProcessId -or $after.StartMode -ne 'Auto' -or
            $after.State -ne 'Running') {throw 'Tray affected independent service'}
        Assert-GameFilters $false
        Write-Host "Tray hide, show, left click, startup and quit passed (initial opt-in $enabled)"
    }
} finally {
    if ((Get-StartupCommand) -ceq $expected) {Remove-ItemProperty -LiteralPath $run -Name $name}
}
