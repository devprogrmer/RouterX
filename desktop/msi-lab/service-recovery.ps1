# WIN5. Read live SCM policy without depending on localized sc.exe output.
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted' -or
    !$IsWindows -or ![Environment]::Is64BitProcess) {throw 'Hosted Windows x64 only'}

Add-Type -TypeDefinition @'
using System;
using System.ComponentModel;
using System.Runtime.InteropServices;

public static class RouterXRecoveryPolicy {
    [StructLayout(LayoutKind.Sequential, CharSet = CharSet.Unicode)]
    struct FailureActions {
        public uint ResetSeconds;
        public string RebootMessage;
        public string Command;
        public uint Count;
        public IntPtr Actions;
    }

    [DllImport("advapi32.dll", EntryPoint = "QueryServiceConfig2W", SetLastError = true)]
    static extern bool Query(SafeHandle service, uint level, IntPtr data, int size, out int required);

    public static void Check(SafeHandle service) {
        // QueryServiceConfig2 limits the returned configuration to 8 KiB.
        const int size = 8192;
        var data = Marshal.AllocHGlobal(size);
        try {
            int required;
            if (!Query(service, 2, data, size, out required)) throw new Win32Exception();
            var policy = Marshal.PtrToStructure<FailureActions>(data);
            if (policy.ResetSeconds != 3600 || policy.Count != 3 || policy.Actions == IntPtr.Zero ||
                !String.IsNullOrEmpty(policy.Command) || !String.IsNullOrEmpty(policy.RebootMessage))
                throw new InvalidOperationException($"Unexpected service recovery policy (reset={policy.ResetSeconds}, actions={policy.Count})");
            // SC_ACTION is a pair of 32-bit fields (type, delay in ms).
            int[] expected = { 1, 3000, 1, 15000, 0, 0 };
            for (int i = 0; i < expected.Length; ++i)
                if (Marshal.ReadInt32(policy.Actions, 4 * i) != expected[i])
                    throw new InvalidOperationException("Unexpected recovery action or delay");
            if (!Query(service, 4, data, size, out required)) throw new Win32Exception();
            if (Marshal.ReadInt32(data) != 0)
                throw new InvalidOperationException("Recovery enabled for non-crash failures");
        } finally { Marshal.FreeHGlobal(data); }
    }
}
'@

function Assert-ServiceRecoveryPolicy([string]$Stage) {
    $controller=Get-Service RouterXService -ErrorAction Stop
    try {
        $handle=$controller.ServiceHandle
        try { [RouterXRecoveryPolicy]::Check($handle) } finally { $handle.Dispose() }
    } finally { $controller.Dispose() }
    Write-Host "WIN5 crash-only SCM policy verified at $Stage"
}

function Assert-StaysStopped([int]$Seconds) {
    $timer=[Diagnostics.Stopwatch]::StartNew()
    do {
        if ((Get-Service RouterXService -ErrorAction Stop).Status -ne 'Stopped') {
            throw 'Unexpected service restart'
        }
        Start-Sleep -Milliseconds 250
    } while ($timer.Elapsed.TotalSeconds -lt $Seconds)
}

function Test-MsiServiceRecovery([hashtable]$Release) {
    Stop-Service RouterXService -ErrorAction Stop
    Assert-StaysStopped 5
    Start-Service RouterXService -ErrorAction Stop
    Write-Host 'WIN5 MSI intentional stop stayed stopped'
    $image=Join-Path $env:ProgramFiles 'RouterX\routerx-service.exe'
    foreach ($delay in 3000,15000,0) {
        $before=Get-CimInstance Win32_Service -Filter "Name='RouterXService'"
        if ($before.State -ne 'Running' -or !$before.ProcessId) {throw 'Missing live service'}
        $worker=Get-Process -Id $before.ProcessId -ErrorAction Stop
        try {
            $null=$worker.Handle
            if ($worker.Path -ne $image -or (Get-FileHash -LiteralPath $image).Hash -ne $Release.ServiceHash) {
                throw 'Refuse to interrupt an unexpected process'
            }
            $timer=[Diagnostics.Stopwatch]::StartNew()
            $worker.Kill()
            if (!$worker.WaitForExit(5000)) {throw 'Worker did not exit'}
        } finally { $worker.Dispose() }
        if (!$delay) {
            (Get-Service RouterXService).WaitForStatus('Stopped',[TimeSpan]::FromSeconds(5))
            Assert-StaysStopped 18
            Write-Host 'WIN5 third MSI crash stayed stopped beyond both restart delays'
            Start-Service RouterXService -ErrorAction Stop
            return
        }
        do {
            Start-Sleep -Milliseconds 200
            $current=Get-CimInstance Win32_Service -Filter "Name='RouterXService'"
            if ($current.State -eq 'Running' -and $current.ProcessId -and $current.ProcessId -ne $before.ProcessId) {break}
            if ($timer.ElapsedMilliseconds -gt $delay+15000) {throw 'MSI restart missed deadline'}
        } while ($true)
        $timer.Stop()
        if ($timer.ElapsedMilliseconds -lt $delay-250) {throw 'Premature MSI restart'}
        Write-Host "WIN5 MSI restart observed at $($timer.ElapsedMilliseconds) ms for $delay ms policy"
        Assert-DriverFreeInstall "MSI restart $delay" $Release
        Assert-GameFilters $false
    }
}
