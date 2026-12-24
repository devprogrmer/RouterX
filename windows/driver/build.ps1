$ErrorActionPreference='Stop'
. "$PSScriptRoot/image.ps1"
cl.exe /nologo /W4 /WX /O2 /TC policy_test.c
if ($LASTEXITCODE){throw 'Policy compilation failed'}
./policy_test.exe
if ($LASTEXITCODE){throw 'Invalid redirect accepted'}
cl.exe /nologo /W4 /WX /O2 /TC lifecycle_test.c
if ($LASTEXITCODE){throw 'Lifecycle fixture compilation failed'}
./lifecycle_test.exe
if ($LASTEXITCODE){throw 'Driver startup rollback failed'}
Write-Host 'Simulated device, redirect handle and both registration failures rolled back. Successful unload released both IDs.'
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
