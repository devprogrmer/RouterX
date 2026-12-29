# Local metadata editor. Both source trees are read-only.
param([Parameter(Mandatory)][string[]]$Roots)
$ErrorActionPreference='Stop'
$index=Get-Content "$PSScriptRoot/links.json" -Raw -Encoding utf8|ConvertFrom-Json -AsHashtable
$media=@{}
$marks=@()
if(Test-Path "$PSScriptRoot/brand-digests.txt"){$marks=Get-Content "$PSScriptRoot/brand-digests.txt"}
$rows=Get-Content "$PSScriptRoot/entries.json" -Raw -Encoding utf8|ConvertFrom-Json
$byId=@{}
foreach($row in $rows){$byId[$row.id]=$row}
function Read-ImageSize($file){
 if(!$IsWindows -or $file.Extension -in '.webp','.ico'){return @(0,0)}
 $stream=$null;$bitmap=$null
 try{
  $stream=[IO.File]::Open($file.FullName,'Open','Read','ReadWrite')
  $bitmap=[Drawing.Image]::FromStream($stream,$false,$false)
  return @($bitmap.Width,$bitmap.Height)
 }catch{return @(0,0)}
 finally{if($bitmap){$bitmap.Dispose()};if($stream){$stream.Dispose()}}
}
$holds=[Collections.Generic.List[object]]::new()
$records=[Collections.Generic.List[object]]::new()
$seen=@{}
$prior=@{}
if(Test-Path "$PSScriptRoot/provenance.csv"){
 foreach($p in Import-Csv "$PSScriptRoot/provenance.csv"){$prior[$p.url]=$p}
}
foreach($root in $Roots){
 $games=Get-Item -LiteralPath (Join-Path $root games)
 if($games.Attributes -band [IO.FileAttributes]::ReparsePoint){throw 'Unexpected link'}
 foreach($folder in Get-ChildItem -LiteralPath $games.FullName -Directory){
  if($folder.Attributes -band [IO.FileAttributes]::ReparsePoint){continue}
  $id=$index[$folder.Name]
  if(!$id){continue}
  $brand=$folder.Name.EndsWith('-brand')
  $locations=@($folder)+@(Get-ChildItem -LiteralPath $folder.FullName -Directory|Where-Object {$_.Name -in 'Windows','Android' -and !($_.Attributes -band [IO.FileAttributes]::ReparsePoint)})
  foreach($location in $locations){
  $path=Join-Path $location.FullName ($brand ? 'brand.json' : 'download-record.json')
  if(!(Test-Path -LiteralPath $path) -or ((Get-Item -LiteralPath $path).Attributes -band [IO.FileAttributes]::ReparsePoint)){continue}
  try{$doc=Get-Content -LiteralPath $path -Raw -Encoding utf8|ConvertFrom-Json -AsHashtable}catch{continue}
  foreach($file in Get-ChildItem -LiteralPath $location.FullName -File){
   if($file.Attributes -band [IO.FileAttributes]::ReparsePoint -or $file.Name -notmatch '^(cover|portrait|logo|icon|preview|background|screen-\d+)\.(png|jpe?g|webp|ico)$'){continue}
   $slot=$file.BaseName
   $entry=if($brand){$doc}else{$doc.images.Values|Where-Object {$_.file -eq $file.Name}|Select-Object -First 1}
   if(!$entry -or $entry.sha256 -notmatch '^[0-9a-f]{64}$' -or !$doc.rights -or !$entry.source -or ($entry.bytes -and $file.Length -ne $entry.bytes)){continue}
   $uri=[uri]::new($file.FullName,[UriKind]::Absolute).AbsoluteUri
   $stamp="$($file.Length)-$($file.LastWriteTimeUtc.Ticks)"
   $cached=$prior[$uri]
   if(($cached.stamp -ne $stamp -or $cached.hash -ne $entry.sha256) -and (Get-FileHash -LiteralPath $file.FullName -Algorithm SHA256).Hash -ne $entry.sha256){continue}
   $os=if($brand){'Windows'}else{$doc.platform}
   if($os -notin 'Windows','Android'){continue}
   $row=$byId[$id]
   $mismatch=($location.Name -in 'Windows','Android' -and $location.Name -ne $os) -or
    ($folder.Name -match '^x\d+-mobile$' -and $os -ne 'Android') -or
    ($folder.Name -match '^x\d+-win$' -and $os -ne 'Windows')
   if(!$row -or $row.$os -ne $true -or $mismatch -or ($os -eq 'Android' -and $row.androidStore -and $row.androidStore -cne $doc.store) -or ($doc.title -and $doc.title -ne $row.name -and $doc.title -notin $row.alias)){
    $holds.Add([pscustomobject]@{id=$id;name=$row.name;title=$doc.title;platform=$os;file=$uri;record=$path})
    continue
   }
   $w,$h=if($cached.stamp -eq $stamp -and $cached.hash -eq $entry.sha256 -and [int]$cached.width -gt 0){@([int]$cached.width,[int]$cached.height)}else{Read-ImageSize $file}
   $usable=(!$w -or ($w -ge 32 -and $h -ge 24 -and [long]$w*$h -le 40000000))
   $isMark=$slot -eq 'icon' -and $entry.sha256 -in $marks
   $url=$uri
   $records.Add([pscustomobject]@{id=$id;os=$os;slot=$slot;url=$url;width=$w;height=$h;eligible=$usable;brand=$isMark;stamp=$stamp;hash=$entry.sha256;source=$entry.source;asset=[string]$entry.url;rights=$doc.rights;record=$path})
   $key="$id/$os/$slot/$($entry.sha256)"
   if($usable -and !$seen[$key]){
    $seen[$key]=1
    if(!$media.ContainsKey($id)){$media[$id]=@()}
    $media[$id]+=@{slot=$slot;os=$os;url=$url;w=$w;h=$h;brand=$isMark}
   }
  }
 }
}
}
if(!$records.Count){throw 'No recorded media'}
$holds|Export-Csv "$PSScriptRoot/identity-review.csv"
$records|Export-Csv "$PSScriptRoot/provenance.csv"
$rows=Get-Content "$PSScriptRoot/entries.json" -Raw -Encoding utf8|ConvertFrom-Json
& {foreach($r in $rows){
 foreach($os in 'Windows','Android'){
  if($r.$os -ne $true){continue}
  $slots=@($media[$r.id]|Where-Object {$_.os -eq $os}|ForEach-Object {$_.slot})
  $missing=@('portrait','cover','logo','icon','background','screen-01','screen-02','screen-03'|Where-Object {$_ -notin $slots})
  if($missing){[pscustomobject]@{Id=$r.id;Name=$r.name;Platform=$os;Available=$slots.Count;Missing=$missing -join '|'}}
 }
}}|Export-Csv "$PSScriptRoot/missing.csv"
('const media='+($media|ConvertTo-Json -Depth 6 -Compress))|Set-Content "$PSScriptRoot/media.js.new" -Encoding utf8
[IO.File]::Move("$PSScriptRoot/media.js.new","$PSScriptRoot/media.js",$true)
