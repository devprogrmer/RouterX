# Inspect only the authentic NSIS dialog belonging to the process under test.
# No full-screen capture, user profile dumps or clicks through consent dialogs.
param([Parameter(Mandatory)][string]$Installer,[Parameter(Mandatory)][string]$Digest)
$ErrorActionPreference='Stop'
if ($env:RUNNER_ENVIRONMENT -ne 'github-hosted' -or $env:GITHUB_ACTIONS -ne 'true') {throw 'Hosted only'}
if ((Get-FileHash -LiteralPath $Installer).Hash -ne $Digest) {throw 'Changed setup binary'}
Add-Type -AssemblyName System.Drawing
Add-Type -TypeDefinition @"
using System;
using System.Runtime.InteropServices;
public static class SetupWindow {
    [StructLayout(LayoutKind.Sequential)] public struct Rect { public int Left,Top,Right,Bottom; }
    [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out Rect r);
    [DllImport("user32.dll")] public static extern bool PrintWindow(IntPtr h, IntPtr dc, uint flags);
    [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr h, out uint pid);
}
"@
$child=Start-Process -FilePath $Installer -PassThru
try {
    $clock=[Diagnostics.Stopwatch]::StartNew()
    do {
        Start-Sleep -Milliseconds 200
        $child.Refresh()
        if ($child.HasExited) {throw 'Unexpected setup exit before consent'}
        $hwnd=$child.MainWindowHandle
        if ($hwnd -and $child.MainWindowTitle -match 'RouterX') {break}
    } while ($clock.Elapsed.TotalSeconds -lt 15)
    $ownerId=[uint32]0
    $rect=[SetupWindow+Rect]::new()
    if (!$hwnd -or $child.MainWindowTitle -notmatch 'RouterX' -or
        ![SetupWindow]::GetWindowThreadProcessId($hwnd,[ref]$ownerId) -or $ownerId -ne $child.Id -or
        ![SetupWindow]::GetWindowRect($hwnd,[ref]$rect)) {throw 'Installer window identity unavailable'}
    $w=$rect.Right-$rect.Left
    $h=$rect.Bottom-$rect.Top
    if ($w -lt 350 -or $h -lt 220 -or $w -gt 4096 -or $h -gt 4096) {throw 'Unexpected setup window dimensions'}
    $image=[Drawing.Bitmap]::new($w,$h)
    $graphics=[Drawing.Graphics]::FromImage($image)
    try {
        $dc=$graphics.GetHdc()
        try {if (![SetupWindow]::PrintWindow($hwnd,$dc,2)) {throw 'Setup rendering failed'}}
        finally {$graphics.ReleaseHdc($dc)}
        $colors=[Collections.Generic.HashSet[int]]::new()
        for ($x=15;$x -lt $w-15;$x+=4) {
            for ($y=35;$y -lt $h-15;$y+=4) {[void]$colors.Add($image.GetPixel($x,$y).ToArgb())}
        }
        if ($colors.Count -lt 8) {throw 'Blank setup dialog'}
        $image.Save((Join-Path $PWD 'setup-window.png'),[Drawing.Imaging.ImageFormat]::Png)
        Write-Host "NSIS setup before consent: $w x $h"
    } finally {$graphics.Dispose();$image.Dispose()}
} finally {
    # Only the pre-install fixture. Never terminate the installer during maintenance.
    if (!$child.HasExited) {$child.Kill(); if (!$child.WaitForExit(5000)) {throw 'Setup preview cleanup timeout'}}
    $child.Dispose()
}
