# Windows PowerShell 5.1. Run from a private local folder, as the current user.
[CmdletBinding()]
param([switch]$HostedCheck)
$ErrorActionPreference='Stop'
Add-Type -AssemblyName System.Drawing
Add-Type -TypeDefinition @"
using System;
using System.Runtime.InteropServices;
public static class FrameShell {
 [StructLayout(LayoutKind.Sequential,CharSet=CharSet.Unicode)]
 public struct Info {
  public IntPtr icon;
  public int index;
  public uint attr;
  [MarshalAs(UnmanagedType.ByValTStr,SizeConst=260)] public string name;
  [MarshalAs(UnmanagedType.ByValTStr,SizeConst=80)] public string type;
 }
 [DllImport("shell32.dll",CharSet=CharSet.Unicode,ExactSpelling=true)]
 public static extern UIntPtr SHGetFileInfoW(string path,uint attr,out Info info,uint size,uint flags);
 [DllImport("shell32.dll",CharSet=CharSet.Unicode,ExactSpelling=true)]
 public static extern uint ExtractIconExW(string path,int index,IntPtr large,IntPtr small,uint count);
 [DllImport("user32.dll")] public static extern bool DestroyIcon(IntPtr icon);
}
"@
function Read-FrameIcon([string]$Path) {
 if($Path -notmatch '^[A-Za-z]:\\[^:]+\.exe$' -or $Path.Length -ge 260){return}
 $full=[IO.Path]::GetFullPath($Path)
 if($full -ne $Path -or [IO.DriveInfo]::new($full.Substring(0,3)).DriveType -ne 'Fixed'){return}
 $parent=$full.Substring(0,3)
 foreach($part in $full.Substring(3).Split('\')){
  $parent=[IO.Path]::Combine($parent,$part)
  if([IO.File]::GetAttributes($parent) -band [IO.FileAttributes]::ReparsePoint){return}
 }
 # Do not present a generic Shell executable icon as game artwork.
 $count=[FrameShell]::ExtractIconExW($full,-1,[IntPtr]::Zero,[IntPtr]::Zero,0)
 if(!$count -or $count -eq [uint32]::MaxValue){return}
 $info=New-Object FrameShell+Info
 $size=[Runtime.InteropServices.Marshal]::SizeOf($info)
 $result=[FrameShell]::SHGetFileInfoW($full,0,[ref]$info,$size,0x100)
 if($result -eq [UIntPtr]::Zero -or $info.icon -eq [IntPtr]::Zero){return}
 $bitmap=$stream=$hash=$icon=$null
 try{
  $icon=[Drawing.Icon]::FromHandle($info.icon)
  $bitmap=$icon.ToBitmap()
  if($bitmap.Width -gt 128 -or $bitmap.Height -gt 128){return}
  $stream=[IO.MemoryStream]::new()
  $bitmap.Save($stream,[Drawing.Imaging.ImageFormat]::Png)
  $hash=[Security.Cryptography.SHA256]::Create()
  $png=$stream.ToArray()
  return @{slot='icon';bytes=[Convert]::ToBase64String($png);sha256=[BitConverter]::ToString($hash.ComputeHash($png)).Replace('-','').ToLowerInvariant();version=1;expires=[DateTimeOffset]::UtcNow.AddHours(12).ToUnixTimeMilliseconds()}
 }finally{
  foreach($obj in @($hash,$stream,$bitmap,$icon)){if($obj){$obj.Dispose()}}
  [void][FrameShell]::DestroyIcon($info.icon)
 }
}
if($HostedCheck){
 if($env:GITHUB_ACTIONS -ne 'true'){throw 'Hosted fixtures only'}
 $item=Read-FrameIcon "$env:WINDIR\System32\cmd.exe"
 if(!$item -or $item.sha256.Length -ne 64 -or !$item.bytes.StartsWith('iVBOR')){throw 'Shell fixture missing'}
 if((Read-FrameIcon '\\invalid\sample.exe') -or (Read-FrameIcon 'C:\sample.lnk')){throw 'Unexpected path'}
 Write-Output 'Shell fixture returned PNG and SHA-256. No artifact retained.'
 return
}
$template=Join-Path $PSScriptRoot 'WindowsLocal.html'
$directory=Join-Path $PSScriptRoot 'devices.json'
if((Get-FileHash $template).Hash -ne 'TEMPLATE_SHA' -or (Get-FileHash $directory).Hash -ne 'DIRECTORY_SHA'){throw 'Use the matching original review files'}
$known=Get-Content $directory -Raw -Encoding UTF8|ConvertFrom-Json
$icons=@{}
while($true){
 $query=Read-Host 'Game name (blank to view)'
 if(!$query){break}
 $matchesFound=@($known|Where-Object {$_.windows -and $_.name.IndexOf($query,[StringComparison]::OrdinalIgnoreCase) -ge 0})
 $exact=@($matchesFound|Where-Object name -eq $query)
 if($exact.Count -eq 1){$matchesFound=$exact}
 if($matchesFound.Count -ne 1){$matchesFound|ForEach-Object name;continue}
 $game=$matchesFound[0]
 Write-Host $game.name
 try{
  $record=Read-FrameIcon ((Read-Host 'Full local path of the installed game EXE').Trim('"'))
  if(!$record){Write-Warning 'No embedded icon available';continue}
  $record.id=$game.id
  $icons[$game.id]=$record
 }catch{Write-Warning 'Local icon unavailable'}
}
if(!$icons.Count){return}
$json=ConvertTo-Json -InputObject @($icons.Values) -Compress
$view=[IO.File]::ReadAllText($template).Replace('/*DEVICE_ICONS*/[]',$json)
$file=Join-Path ([Environment]::GetFolderPath('LocalApplicationData')) ('Frame-'+[Guid]::NewGuid().ToString('N')+'.html')
try{
 [IO.File]::WriteAllText($file,$view,[Text.UTF8Encoding]::new($false))
 Write-Host "Open this private, offline copy in your browser: $file"
 [void](Read-Host 'Close the preview, then press Enter to remove this temporary copy')
}finally{[IO.File]::Delete($file)}
