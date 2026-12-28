# Local metadata editor. Both source trees are read-only.
param([Parameter(Mandatory)][string[]]$Roots)
$ErrorActionPreference='Stop'
$index=Get-Content "$PSScriptRoot/links.json" -Raw -Encoding utf8|ConvertFrom-Json -AsHashtable
$media=@{}
$records=[Collections.Generic.List[object]]::new()
$seen=@{}
foreach($root in $Roots){
 $games=Get-Item -LiteralPath (Join-Path $root games)
 if($games.Attributes -band [IO.FileAttributes]::ReparsePoint){throw 'Unexpected link'}
 foreach($folder in Get-ChildItem -LiteralPath $games.FullName -Directory){
  if($folder.Attributes -band [IO.FileAttributes]::ReparsePoint){continue}
  $id=$index[$folder.Name]
  if(!$id){continue}
  $brand=$folder.Name.EndsWith('-brand')
  $path=Join-Path $folder.FullName ($brand ? 'brand.json' : 'download-record.json')
  if(!(Test-Path -LiteralPath $path)){continue}
  try{$doc=Get-Content -LiteralPath $path -Raw -Encoding utf8|ConvertFrom-Json -AsHashtable}catch{continue}
  foreach($file in Get-ChildItem -LiteralPath $folder.FullName -File){
   if($file.Attributes -band [IO.FileAttributes]::ReparsePoint -or $file.Name -notmatch '^(cover|portrait|logo|icon|preview|background|screen-\d+)\.(png|jpe?g|webp|ico)$'){continue}
   $slot=$file.BaseName
   $entry=if($brand){$doc}else{$doc.images.Values|Where-Object file -eq $file.Name|Select-Object -First 1}
   if(!$entry -or $entry.sha256 -notmatch '^[0-9a-f]{64}$' -or !$doc.rights -or !$entry.source -or ($entry.bytes -and $file.Length -ne $entry.bytes)){continue}
   if((Get-FileHash -LiteralPath $file.FullName -Algorithm SHA256).Hash -ne $entry.sha256){continue}
   $os=if($brand){'Windows'}else{$doc.platform}
   if($os -notin 'Windows','Android'){continue}
   $url=([uri]$file.FullName).AbsoluteUri
   $records.Add([ordered]@{id=$id;os=$os;slot=$slot;url=$url;hash=$entry.sha256;source=$entry.source;asset=$entry.url;rights=$doc.rights;record=$path})
   $key="$id/$os/$slot/$($entry.sha256)"
   if(!$seen[$key]){
    $seen[$key]=1
    $media[$id]=@($media[$id])+@(@{slot=$slot;os=$os;url=$url})|Where-Object {$_}
    $media[$id]=@($media[$id])
   }
  }
 }
}
if(!$records.Count){throw 'No recorded media'}
$records|Export-Csv "$PSScriptRoot/provenance.csv" -NoTypeInformation
$rows=Get-Content "$PSScriptRoot/entries.json" -Raw -Encoding utf8|ConvertFrom-Json
& {foreach($r in $rows){
 foreach($os in 'Windows','Android'){
  if(!$r.$os){continue}
  $slots=@($media[$r.id]|Where-Object os -eq $os|ForEach-Object slot)
  $missing=@('portrait','cover','logo','icon','background','screen-01','screen-02','screen-03'|Where-Object {$_ -notin $slots})
  if($missing){[pscustomobject]@{Id=$r.id;Name=$r.name;Platform=$os;Available=$slots.Count;Missing=$missing -join '|'}}
 }
}}|Export-Csv "$PSScriptRoot/missing.csv" -NoTypeInformation
('const media='+($media|ConvertTo-Json -Depth 6 -Compress))|Set-Content "$PSScriptRoot/media.js.new" -Encoding utf8
[IO.File]::Move("$PSScriptRoot/media.js.new","$PSScriptRoot/media.js",$true)

