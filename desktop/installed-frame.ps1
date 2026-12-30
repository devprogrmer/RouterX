# Loaded by installed-controls.ps1 in the disposable Windows qualification job.
# Capture the entire verified installed window, including non-client edges. Never read the desktop,
# enable a debug port, or inject script into the application.
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted' -or
    $client.Path -ne "$env:ProgramFiles\RouterX\routerx.exe" -or !$client.MainWindowHandle) {
    throw 'Installed Frame capture requires the hosted installation'
}
Add-Type -AssemblyName System.Drawing
Add-Type -ReferencedAssemblies System.Drawing,System.Core -TypeDefinition @"
using System;
using System.Runtime.InteropServices;
using System.Drawing;
using System.Drawing.Imaging;
using System.Collections.Generic;

public static class InstalledFrame {
    [DllImport("user32.dll")] static extern bool SetWindowPos(IntPtr window, IntPtr after, int x, int y, int width, int height, uint flags);
    public static bool ResizeAndRestore(IntPtr window) {
        Rectangle r, next;
        if (!GetWindowRect(window, out r)) return false;
        int w=r.Width-r.X, h=r.Height-r.Y;
        // SWP_NOMOVE | SWP_NOZORDER | SWP_NOACTIVATE
        if (!SetWindowPos(window,IntPtr.Zero,0,0,w-32,h-24,22)) return false;
        bool resized=GetWindowRect(window,out next) && next.Width-next.X==w-32 && next.Height-next.Y==h-24;
        return SetWindowPos(window,IntPtr.Zero,0,0,w,h,22) && resized &&
            GetWindowRect(window,out next) && next.Width-next.X==w && next.Height-next.Y==h;
    }
    [DllImport("user32.dll")] public static extern bool IsZoomed(IntPtr window);
    [DllImport("user32.dll")] public static extern bool IsIconic(IntPtr window);
    [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr window, int command);
    [DllImport("user32.dll")] static extern bool GetWindowRect(IntPtr window, out Rectangle rect);
    [DllImport("user32.dll")] static extern bool PrintWindow(IntPtr window, IntPtr target, uint flags);
    public static bool Save(IntPtr window, string output, bool light) {
        Rectangle r;
        if (!GetWindowRect(window, out r)) throw new Exception("Window unavailable");
        // Win32 RECT stores right and bottom, not width and height.
        r.Width -= r.X;
        r.Height -= r.Y;
        if (r.Width < 700 || r.Height < 500 ||
            r.Width > 4096 || r.Height > 4096) throw new Exception("Invalid client bounds");
        using (var image = new Bitmap(r.Width, r.Height, PixelFormat.Format24bppRgb)) {
            using (var graphics = Graphics.FromImage(image)) {
                IntPtr dc = graphics.GetHdc();
                try { if (!PrintWindow(window, dc, 2)) return false; }
                finally { graphics.ReleaseHdc(dc); }
            }
            // Require a populated surface and the expected header theme.
            var colors = new HashSet<int>();
            int matches = 0, sampled = 0;
            for (int y=4; y<r.Height; y+=6)
                for (int x=4; x<r.Width; x+=6) {
                    var c=image.GetPixel(x,y);
                    colors.Add(c.ToArgb());
                    if (y<48) {
                        sampled++;
                        if (light ? c.GetBrightness()>.80 : c.GetBrightness()<.25) matches++;
                    }
                }
            if (colors.Count < 32 || matches*2 < sampled) return false;
            image.Save(output, ImageFormat.Png);
            return true;
        }
    }
}
"@
$frameRoot=Join-Path $PSScriptRoot 'installed-frame'
New-Item $frameRoot -ItemType Directory -ErrorAction Stop | Out-Null
function Save-InstalledFrame([string]$View) {
    $out=Join-Path $frameRoot "$View.png"
    if (Test-Path -LiteralPath $out) {throw 'Repeated installed capture'}
    # UI Automation confirms each destination. Allow the scene reveal to finish.
    Start-Sleep -Milliseconds 700
    for ($i=0; $i -lt 10; $i++) {
        $client.Refresh()
        if ($client.HasExited -or !$client.MainWindowHandle) {throw 'Installed client closed'}
        if ([InstalledFrame]::Save($client.MainWindowHandle,$out,$View.Contains('-light-'))) {
            Write-Host "Installed whole-window capture $View"
            return
        }
        Start-Sleep -Milliseconds 200
    }
    throw "Blank or wrong-theme installed capture $View"
}

function Confirm-InstalledFrames {
    $expected='fa-dark-home','en-dark-home','en-light-home','en-light-library','en-dark-library','en-dark-connected','en-dark-selected','en-dark-regional'
    $files=@(Get-ChildItem -LiteralPath $frameRoot -File)
    if ($files.Count -ne $expected.Count -or (Compare-Object $expected $files.BaseName)) {
        throw 'Incomplete installed Frame inventory'
    }
    $unique=@($files | Get-FileHash -Algorithm SHA256 | Select-Object -ExpandProperty Hash -Unique)
    if ($unique.Count -ne $expected.Count) {throw 'Duplicate installed Frame images'}
}
