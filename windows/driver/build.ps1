$ErrorActionPreference='Stop'
if ($env:RUNNER_ENVIRONMENT -ne 'github-hosted' -or $env:GITHUB_ACTIONS -ne 'true'){throw 'Hosted only'}
$vs = & "${env:ProgramFiles(x86)}\Microsoft Visual Studio\Installer\vswhere.exe" -latest -products '*' -requires Microsoft.VisualStudio.Component.VC.Tools.x86.x64 -property installationPath
Import-Module "$vs\Common7\Tools\Microsoft.VisualStudio.DevShell.dll"
Enter-VsDevShell -VsInstallPath $vs -SkipAutomaticLocation -DevCmdArguments '-arch=x64 -host_arch=x64'
$kit="$env:RUNNER_TEMP\wdk"
$km=(Get-ChildItem $kit -Recurse -Filter fwpsk.h | Select-Object -First 1).DirectoryName
$lib=(Get-ChildItem $kit -Recurse -Filter fwpkclnt.lib | Where-Object { $_.Directory.Name -eq 'x64' } | Select-Object -First 1).DirectoryName
if (!$km -or !$lib) {throw 'Missing WDK'}
cl.exe /nologo /W4 /WX /O2 /TC policy_test.c
if ($LASTEXITCODE){throw 'Policy compilation failed'}
./policy_test.exe
if ($LASTEXITCODE){throw 'Invalid redirect accepted'}
cl.exe /nologo /W4 /WX /O2 /TC lifecycle_test.c
if ($LASTEXITCODE){throw 'Lifecycle fixture compilation failed'}
./lifecycle_test.exe
if ($LASTEXITCODE){throw 'Driver startup rollback failed'}
Write-Host 'Simulated device, redirect handle and both registration failures rolled back. Successful unload released both IDs.'
cl.exe /nologo /c /TC /kernel /GS /guard:cf /Zl /W3 /WX /O2 /Zi /D_AMD64_ /DAMD64 /DWINVER=0x0A00 /D_WIN32_WINNT=0x0A00 /DNTDDI_VERSION=NTDDI_WIN10_VB /DNDIS_SUPPORT_NDIS6=1 "/I$km" "/I$km\crt" "/I$km\..\shared" redirect.c
if ($LASTEXITCODE){throw 'Callout compilation failed'}
rc.exe /nologo /fo driver.res driver.rc
if ($LASTEXITCODE){throw 'Driver version resource compilation failed'}
link.exe /nologo /driver /subsystem:native /machine:x64 /entry:GsDriverEntry /nodefaultlib /dynamicbase /nxcompat /guard:cf /integritycheck /out:routerx-wfp.sys "/libpath:$lib" redirect.obj driver.res ntoskrnl.lib fwpkclnt.lib BufferOverflowFastFailK.lib
if ($LASTEXITCODE){throw 'Kernel link failed'}
dumpbin.exe /dependents routerx-wfp.sys
if ($LASTEXITCODE){throw 'Invalid driver image'}
Write-Host 'Unsigned engineering image compiled only. Never loaded or published.'
cl.exe /nologo /EHsc /std:c++17 /W4 /WX /D_WIN32_WINNT=0x0A00 proxy_test.cpp ws2_32.lib
if ($LASTEXITCODE){throw 'Proxy record build failed'}
./proxy_test.exe
if ($LASTEXITCODE){throw 'Proxy context acceptance failed'}
Write-Host 'Rejected altered redirect contexts and ordinary TCP connection'
cl.exe /nologo /EHsc /std:c++17 /W3 /WX transaction_test.cpp fwpuclnt.lib advapi32.lib ole32.lib ws2_32.lib wintrust.lib version.lib
if ($LASTEXITCODE){throw 'Filter staging compilation failed'}
./transaction_test.exe
if ($LASTEXITCODE){throw "WFP rejected staged transaction $LASTEXITCODE"}
Write-Host 'Native service accepted the network driver version, refused incompatible metadata and rejected unsigned trust'
Write-Host 'TCP and UDP redirect filters validated and rolled back for IPv4 and IPv6'
Write-Host 'Game logon required by WFP DACL, deny-only logon refused and exited game consent revoked'
Write-Host 'Consent pipe matched game session, discarded queued action, rejected old revision and accepted fresh consent'
Write-Host 'IPv4 and IPv6 synthetic UDP ancillary proofs checked, including all truncations and context mutations'
cl.exe /nologo /EHsc /std:c++17 /W3 /WX isolation_test.cpp fwpuclnt.lib advapi32.lib ole32.lib ws2_32.lib wintrust.lib version.lib
if ($LASTEXITCODE){throw 'Cross-logon fixture compilation failed'}
$fixture='RouterXAdmissionFixture'
$binary='"' + (Resolve-Path .\isolation_test.exe).Path + '" --fixture'
sc.exe create $fixture binPath= $binary start= demand obj= 'NT AUTHORITY\LocalService'
if ($LASTEXITCODE){throw 'Could not create disposable user-mode fixture'}
try {
    ./isolation_test.exe
    if ($LASTEXITCODE){throw "Cross-logon isolation failed $LASTEXITCODE"}
} finally {
    Remove-Service -Name $fixture -ErrorAction Stop
}
Write-Host 'Same executable under LocalService denied control pipe and TCP/UDP v4/v6. Approved logon delivered. Access restored after dynamic gate teardown.'
