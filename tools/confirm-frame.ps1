param([switch]$SelfTest)
$ErrorActionPreference = 'Stop'
function Confirm-FrameSet([string[]]$Names) {
  $expected = foreach ($width in 750,1440) {
    foreach ($language in 'fa','en') {
      foreach ($theme in 'dark','light') {
        "$width-$language-$theme.png"
        foreach ($view in 'library','network','menu','settings','multipath','guide','sessions','list','details','recovery','account') {
          "$width-$language-$theme-$view.png"
        }
      }
    }
  }
  if ($Names.Count -ne 96 -or (Compare-Object $expected $Names -CaseSensitive)) {
    throw 'Wrong Frame capture inventory'
  }
}
$rejected = $false
try { Confirm-FrameSet @('750-en-light.png') }
catch { if ($_.Exception.Message -ne 'Wrong Frame capture inventory') { throw }; $rejected = $true }
if (!$rejected) { throw 'Accepted an incomplete Frame capture set' }
if (!$SelfTest) {
    $names = @(Get-ChildItem native-ux1,native-frame -File | Select-Object -ExpandProperty Name)
    Confirm-FrameSet $names
}
