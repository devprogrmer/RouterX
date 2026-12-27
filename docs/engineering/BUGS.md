# Defects

G01 resolved at f2f66e0. Native builds on 741dcac failed C2664 in WinVerifyTrust. The typed noninteractive window and shared Crypt32 linkage passed Windows, Desktop and driver qualification at 2608126. The earlier Fabric comparison timed out in its setup and measurement step. The unchanged check passed in Transport 52165829348.

- Android migration follow-up · Run 52131507150 attempt one exceeded the 60-second API 29 predecessor install timeout and missed the API 32 preference after upgrade. Unchanged retries passed. No cause established. Preserve the assertions and collect boot, foreground window and package timing data on recurrence.

- H04 · A pending successor could obscure the emergency halt for the serving version. The operator can now halt that version and supersede the draft. The maximum recorded sequence survives a halt and resume. TestReleaseLifecycle covers both paths. The original hosted vet failure was an unused test import at c7a9bf0.
- H01 · Transport 52126393181 could not parse two download declarations in the same test. Distinct bindings preserve both assertions. Transport 52127148005 exercised the phone download and the journal export.

- SEC-2 resolved at d4e1def. [Assurance](https://github.com/devprogrmer/RouterX/actions/runs/51668787544) passed both scans after upgrading the paired Tauri dependencies. [X01](X01_COVERAGE.md) records the release, inventory recovery and remaining external reviews. Previous open entries below are historical. The unrelated intermittent WebView2 report stays open.

- X02 at f3aad0a. Run 51663417009 resolved the public license pin and classifier history matches reported by 51662680219 and 51663190234. SEC-2 remains open for all three Desktop lockfile advisories. Desktop 51662680263 passed on attempt one at bae81e3. Keep the intermittent WebView2 startup issue open.

- X02 regression run at 793ada6. [Desktop attempt 1](https://github.com/devprogrmer/RouterX/actions/runs/51612956897/job/159529516630) restored the prior pair, upgraded and repaired, then stayed at Loading for 20 seconds with a responsive window and one WebView2 child. This matches the earlier W06/V05 symptom. Installed control tests had not started. Preserve the deadline and track the unchanged retry separately.

- W06 · [Desktop 51606918452](https://github.com/devprogrmer/RouterX/actions/runs/51606918452/job/159509234808) passed both regression fixtures below at 7d5e09f. Both unmanaged entrypoints returned 74 without changing PID or installed images. The interrupted Standard update restored the pinned version and denied damaged backup and replay.

- W06 · [Desktop 51604253377](https://github.com/devprogrmer/RouterX/actions/runs/51604253377/job/159500310797) at ba6116f returned zero in the combined unmanaged setup and uninstall probe. That log cannot identify which command returned zero or establish whether anything changed. 7d5e09f separates the checks, observes the uninstaller directly, requires exit 74 from the ownership guard and verifies installed hashes and PID on both paths.

- W06 · [Desktop 51601635327](https://github.com/devprogrmer/RouterX/actions/runs/51601635327/job/159491595171) at a84099c failed with "Post-install boundary changed". Extracting the shared NSIS helper left desktop/interrupt-upgrade.ps1 searching the old file. ba6116f targets the unique verification call in maintenance-common.ps1 while invoking the original upgrade entrypoint. Retain the required exit 73, damaged-backup refusal, interrupted rollback and replay checks.

- WIN5 · At 7c14188 [Desktop attempt 1](https://github.com/devprogrmer/RouterX/actions/runs/51525766258/job/159240008265) passed the revoked upgrade checks but failed revoked-uninstall with MSI 1921 at InstallFinalize and exit 1603. [Attempt 2](https://github.com/devprogrmer/RouterX/actions/runs/51525766258/job/159248112770) passed unchanged. Cause unresolved. On recurrence capture service stop timing and sanitized SCM diagnostics around uninstall.

- W06 · At 66691f5 [Desktop attempt 1](https://github.com/devprogrmer/RouterX/actions/runs/50915945691/job/157172258073) remained at Loading for 20 seconds with one WebView2 child and a responsive window. The revocation test had not started. The [unchanged retry](https://github.com/devprogrmer/RouterX/actions/runs/50915945691/job/157179178146) passed. The intermittent startup failure remains open.

- W06 · fd3ed21 Desktop 50787688243 job 156729828885 remained at Loading for the 20-second deadline with one WebView2 child and a responsive native window. Unchanged retry 156737232799 passed. Intermittent startup remains unresolved.

- W03 · Disconnect cancelled a committed renewal reply at [0c82659](https://github.com/devprogrmer/RouterX/actions/runs/50775461265), risking a reserved seat until expiry. [726c6cf](https://github.com/devprogrmer/RouterX/actions/runs/50775994312) released with the late proof. Cleanup remains bounded for lost replies.

No test evidence at initialization. Release blocked pending implementation and qualification. Record reproducer, severity, fix and recheck here.
- CP-1 Windows PowerShell File.Replace failed on second checkpoint with null backup. Used NullString.Value and observed two consecutive metadata saves succeed.
- NET-1 deprecated implicit TLS builders blocked CI at 509e544. Explicit provider and protocol selected, pending rerun.
- NET-1 continued at c2ee262. Explicit provider removed builder warnings but rustls deprecated its ring provider. Switching TLS to AWS-LC, retain ring for Ed25519 verification.
- NET-1 resolved in 49003234097 with explicit AWS-LC provider. Strict warnings remain errors.
- DEP-1 blocking: systemd refused a rapid activation after deliberate failure in 49004924728. Reproduce in lab/systemd.sh. Preserve service rate limits and reset failed state only for installer-managed transitions.
- DEP-1 clarification after journal review: rollback restored service and mTLS Sync succeeded at 17:39:46 UTC. The subsequent repair of the intentionally stopped service hit the rate limit. Retry once only after reading an explicit start-limit-hit from the managed unit.
- DEP-1 resolved a796380 · 49005273883. Repair succeeded with managed single retry. No service rate-limit settings changed.
- UI-1 Tauri mismatched versions blocked NSIS. Restrict JavaScript API to 2.12.x and lock Rust.
- UI-1 resolved in 49006032550 with JS API 2.12.5 and Rust runtime 2.12.7.
- AND-1 Android native build failed in 49009310773. Inspect complete workflow logs including independent Gradle output.
- AND-1 use CARGO_NDK_PLATFORM=29 with a single runner NDK root. AND-2 qualify activity receiver inside Compose. Rerun both checks.
- AND-1/2 resolved by ebbe60e. WG-1 failed post-traffic checks, add counter and teardown evidence and wait for both agent exits before asserting cleanup.
- WG-1 resolved in 49030551463. Wait for the agent to finish teardown before querying the namespace.
- AND-2 · 49031049630 disconnect left the active service bound, waiting for onDestroy to release its own TUN.
- AND-2 closed 49031549160. The bound worker now relinquishes the fd before destruction. Verified with the Android OS interface list.
- WEB-1 in_progress, supply separate P-256 web-facing test credentials. Retain TLS 1.3 and CA-verified health probe.
- WIN-1 pending. Observe UDP enforcement at destination as well as sender. WSAEACCES on TCP required, any received denied datagram fails.
- WEB-1 resolved 49032631855. WEB-2 in_progress, mobile record width and subscription status.
- WIN-1 and WEB-2 resolved by receiver verification and responsive records.
- SEC-1 release blocker. Update pgx, grpc, x/net and x/text. Check Windows dependency paths for chrono, proc-macro-error and glib while retaining lockfile scan.
- SEC-1 Go advisories resolved 49033579971. SEC-2 open, three transitive Tauri lock entries (glib, proc-macro-error and chrono) absent in Windows inverse tree. Keep full scan.
- FAB-2 pending. Investigate systemd DynamicUser state directory indirection without weakening the durable fence or directory permissions.
- FAB-2 controller assignment fixed. Provide the link actuator a private runtime directory with references to its two systemd credentials. Keep secret values off disk and out of logs.
- FAB-2 resolved for isolated hosted systemd agent in 49104139608.
- WIN-2 49104572895 reached window title but failed close. Require completed discovery and loaded fonts before signaling readiness. Distinguish rejected close, hang and exit code.
- WIN-2 passed with application-ready check and zero exit in 49105118336.
- AND-3 49105971386 Android remained waiting with 5/5 after starting path migration. Inspect native and game probe timing.
- AND-3 49105971386 failed at the second traffic assertion. Resume the same foreground game activity with a latch across migration and check ten echoes in the probe before checking service counters.
- WIN-3 49106483108 policy executable ran, kernel header conflict from user CRT stdint.h. Replace shared types with MSVC fixed-width names and retain warnings-as-errors.
- WIN-3 compile resolved 49106586065.
- AND-3 resolved on API 35 by returning the probe to foreground and resuming its original socket via intent. 49106514823.
- AND-4 light mode system icons were low contrast after dismissing Details on API 35. Use a reserved dark system bar background and verify English and Persian captures. CP-2 transient Windows sharing violation during atomic checkpoint replacement, prior checkpoint intact.
- AND-4 resolved by visual inspection of API 35 captures in 49145994996.
- CP-2 fixed in d0071a9 with hosted Windows contention, alternate capture and recovery verified on 49168183773.
- WIN-4 49168416112 failed IPv4 UDP baseline bind with WSAEACCES 10013 before any WFP transaction. Probe dual-stack fixture port blocks for availability without touching host reservations.
- WIN-4 resolved 49168742584 after confirming both loopback families were free for TCP and UDP.
- WIN-5 run 49169106840 observed sc.exe delivery status zero for an unimplemented control. Delivery did not establish whether the service acted on the event. Require no authorization or listener change for 128 while inactive and 129 while forwarding across two polls.
- WIN-5 resolved 49169874883. Both legacy event deliveries returned zero, authorization and listener were unchanged. WIN-6 49169478356 could not receive a negative reply. Adding FILE_READ_ATTRIBUTES to the client and logon ACE enabled the peer check and response on 49169874883. No create-instance right added.
- AND-5 cold concurrent handshakes lost an opening packet. Authenticate four connections before enabling TUN, keep the same response and exclusion assertions.
- AND-5 initial burst passed 49171881343 with all four sessions authenticated before TUN. A bounded deadline can now refuse startup on insufficient relay capacity. Test cold start and cost on physical devices.
- AND-6 run 49171881343 logged four generic flow errors per family after 40/40 during lifecycle checks. Require evidence for each connection after explicit disconnect and signed profile withdrawal.
- AND-6 resolved on API 35 in 49172961450. Only an explicit authenticated code zero with the RouterX disconnect reason counts as an orderly UDP release. Other connection errors still propagate.
- WIN-7 49334907830 had an unexpected second NSIS file after building the predecessor. Isolate cached installers before either build and publish only the verified candidate digest.
- WIN-8 49336207565 produced separate 0.0.0 and 0.0.1-rc.1 installers. Preflight digest comparison failed. Compare installed bytes to independently extracted NSIS payloads and verify the bundled service against the build.
- WIN-7 and WIN-8 resolved on 49337550402. Isolated cached installers before each build pair. Verify installed bytes against each independently extracted NSIS payload. Retain the pre-install and post-install mismatch tests.
- WIN-ROLLBACK 49644001545. The candidate had a deliberately invalid application digest. Verification of the restored installation failed and the nested reason was lost. Keep both errors. Allow service shutdown to release its executable before replacement. Repeat the failure twice on one machine before accepting the candidate.
- DEPLOY-RECOVERY 49645176016 proved interruption recovery but subsequent failed activation exhausted the systemd start burst with Result=exit-code. Reset the single service counter only on recovery after validating the prior executable. 49645441436 failed compilation after moving the PathBuf into the SCM definition. Retained a copy in 1e22e4b.
- WIN-ROLLBACK repeated successfully in 49646019854. Previous secondary error was obscured. Exclusive image access now checked before the installer proceeds. Exact initial cause unconfirmed.
- DEPLOY-RECOVERY 49646202035 passed with one reset of the affected unit start counter before restoring a validated previous release.
- AND-7 Cold simultaneous on-demand startup on API 35 failed in 49646636035. Serialize new handshakes without blocking established flows. Allow at most one first packet per cold slot to wait up to two seconds, preserving the replacement deadline, profile checks and unchanged 40/40 assertions.
- AND-7 passed on 49648761161 after serializing cold handshakes with a two-second first-packet deadline. Still measure startup on physical radios.
- Desktop 49649180372 rejected the SVG dir property. 49649605332 matched both tooltip and definition for the same median. Removed the unsupported attribute and verified ordered summary values independently from plotted observations in 49649989354.
- Inventory 49687986366 reached a concurrently running source scan and rejected its pending status. Allow up to 180 seconds total to wait for active component runs. Keep the selected run ID and all final checks. Source assurance 49687988935 reported the three known SEC-2 advisories.
- 49688276138 completed successfully with the terminal source result. The inventory includes the failing full advisory scan explicitly. Concurrency during the new wait window has not been independently forced.
- M4-16 Transport 49916877403 passed the platform tests but Playwright could not see the Persian cancellation action. Its clock had advanced by 917 seconds. Use the dashboard response date and elapsed browser time for approval display. The database enforces expiry independently.
- Android 49917715179 passed IPv4 and IPv6, then the managed 320 dp screen put the no-session status below new instructions. Show status before guidance and remove the unavailable Boost action for unassigned managed devices only. Preserve unconfigured-device and corrupt-profile tests. Inventory 49919889662 could not qualify the failed Android run.
- Desktop 49921769077 correctly displayed 47.3 ms in the new explorer and the measurement list. The original timeout fixture matched two nodes. Check both readings by region and require both regions to disappear when stale.
- A03 · 50057894595 caught an overly broad transport suite mapping for M0. Use per-task exceptions on top of the original group map. Retain the A02 rejection test.
- T03 · 50117639107 lost the first IPv6 exchange after cold key replacement. Route presence did not establish mutual authentication. Require fresh handshakes at both peers before sending the single timed payload. Verify on hosted Linux.
- T03 · Resolved in a12ca35. Run 50118705714 reported mutual readiness for each generation, then passed single-payload delivery under the original timeout, isolation and cleanup.
- V05 · Desktop 50121150200 reached service restart but missed the twenty-second UI readiness check. The process did not exit. An ignored IPC failure could permanently prevent the ready title. Retry only that idempotent acknowledgement, sample a fresh process object under the same deadline and record bounded phases. Root cause unconfirmed.
- T03 · Reopened after generation two did not authenticate in 50123013980. Both workers reached link ready at the same instant. Investigate simultaneous startup. Retain the deadline and single-payload assertions.
- V05 · 50123013898 ruled out an absent window and an early process exit. Distinguish renderer arrival from loading, move the native acknowledgement off the synchronous command path and log only process counts and readiness phases.
- V05 · 50124364176 stayed at Loading with WebView2 present. Add a distinct signal after native setup. Try a single reload only for the bundled root before first discovery, never after readiness. Keep the 20-second hosted deadline and all installed controls.
- T03 · Requalified on 249378b after staggering initial peer keepalives. 50177851761 passed four successive cold starts under the original deadlines. Keep both hosted jobs as regression checks. V05 installed readiness recovered once at 6617 ms. Causality and the startup target remain open.
- C03 · 50177851661 failed before observing Doze. Inspect the emulator deep idle setting, require ACTIVE to IDLE for five seconds and back to ACTIVE, and restore the initial configuration even on error.
- C02 · 50181032322 did not detect the black hole. Consecutive large writes may have prevented small acknowledgements during loss. Count actual rule drops before asserting. Separate large losses with small writes, retain the original traffic volume after reduction, and require two complete trials.
- C03 · Confirmed healthy emulator Doze and restoration in 50179409752. Keep observed transitions and the separate expiring-grant check. Physical suspend unverified.
- C02 · 50181894508 measured five real drops and one black-hole detection. Timed out before stream reconstruction. Original paired cadence and intermediate read checkpoints reinstated without relaxing the case deadline.
- C02 · 50182820368 recovered 1780 bytes in the first stage. 80 pairs took 7.3 s, longer than the six-second cooldown. The drop counter rose from 5 to 161. Check whether virtual interface offloads cause the size rule to reject coalesced packets. Retain the 20 s limit and both trials.
- C02 · Requalified in 50194167427 on 7addf0f. With individual segments and parallel return reads the two reduced-path transfers took about 2.5 seconds and both finished before the first reprobe. Keep the two-trial regression. The earlier capture does not establish a single cause.
- C01 · Windows 50216027908 allowed a second loopback-specific bind despite the wildcard exit. The former assertion could not establish socket ownership. Require the fixture PID in the native UDP inventory before revocation, absence after teardown and actual reuse. Do not log system rows.
- C01 · Windows 50218371290 at 6300610 verified live ownership then timed out waiting for exit workers after revocation. Check the service runtime shutdown and authenticated close propagation. Preserve the five-second teardown assertion.
- T02 · 50218824550 failure while observing negative case. Peer socket error raced grant validation. Assert the verifier result and origin silence independently.
- C01 · Exit release verified on 546f0a4 in 50219801965 and Android at 6300610 in 50218371418. Initial UDP closure observation shortcomings and missing bounded Windows drain resolved for these cases.
- W06 · Desktop 50219801905 at 546f0a4 failed first rollback verification with installed image digest mismatch. Need file-specific evidence and a complete hosted rollback, upgrade and repair run.
- T02 · Register 50296901366 identified Dtls contract drift. Corrected both tracked profiles and the kind inventory. Await hosted rerun.
- F06 · Register 50353970842 on 60ce8eb found two absent node retirement tables in docs/IMPLEMENTATION.md. Correct the contract inventory and retain the exact schema comparison.
- F06 · Contract drift resolved at d8e7676. Register 50354592629 passed with the original exact table comparison.
- F07 · Transport 50358949111 at 8a07669 stopped in lab/revocation.sh between deletion of rxwg0 and its nft table. The worker logged exit 15 ms after the table read. Wait for successful listings confirming both removals with the original 10 s and lease plus 3 s bounds.
- F07 · 39366dc resolved the teardown observation race in Transport 50359968625. Both namespaces had to show completed link and firewall cleanup. Healthy peer withdrawal took 2576 ms. The disconnected side met the original lease deadline.
- Desktop 50428835341 at 5e36cf0 failed in installed-controls.ps1 with InvokeMethodOnNull after invoking English, as in S02. Job 155596956836 completed the rollback, upgrade and repair checks. Check transient UI Automation button names and invocation patterns before retrying commands. The log does not isolate a line inside the helper.
- W06 · Retry 155601200300 of Desktop 50428835341 failed rollback cycle one. The service digest matched the predecessor but the desktop still matched the candidate. Keep both digest checks. Investigate NSIS replacement and prior image restoration in the disposable Windows qualification environment.
- R01 · Android 50491024514 timed out waiting for the direct baseline after gameplay succeeded. The original log did not distinguish lost consent, rebind or discovery failure. Preserve unused permits across initial rebind, reset observations, check the selected control and log only debug stage names on fixture failure. Transport and benchmark rejected indexed writes. Restore explicit Windows connect and disconnect cases for register 50491024538.
- R01 · Requalified on b75d25f. Android 50545638196 received all 16 expected comparison replies. Benchmark 50545638174 and Transport 50545638181 passed with iterators. Register 50545638217 accepted the explicit IPC cases. Desktop 50545922079 at 0846340 passed the stale pinned reading regression.
- W06 · At 367a297 Desktop 50649620615 job 156287985764 restored the prior service but retained the candidate desktop during rollback cycle three. Unchanged retry 156292240283 passed all rollback cycles and upgrade, then stopped at the 20-second readiness deadline in loading with a responding native window and one WebView2 child. Neither attempt reached installed controls. Keep both digest checks and the startup deadline. No installer or desktop code changed.
- W06 · Desktop 50659145657 at c1e1ec2 passed three rollback cycles, startup at 10065 ms and installed controls. No installer or renderer changes. The earlier intermittent failures remain open.
- Benchmark · ea6331b job 156325148202 run 50661512535 exceeded the paired 64-byte p50 budget for economy (721 ns vs 711 ns limit) and shared (711 ns vs 710 ns limit). No change to framing or thresholds. Repeat once on the same SHA and retain both results.
- Benchmark · Repeat 156326436199 passed both at 641 ns with unchanged budgets. Retain the original outlier for variance analysis.
W02 471cf14 driver 50664362585 failed after LocalService reached all four listeners before admission. During protected access its probe returned 5 before the named pipe check. Record per-socket errors and inspect actual delivery before asserting the probe result.
W02 3f18126 driver 50664581791 failed on queued UDP send despite zero delivery on all four sockets. Require TCP access denied, UDP access denied or one byte queued, and actual non-delivery for both. Added UDP receive authorization and late reply controls in each family.

- W06 · Desktop 50666140261 at 2e7dd3e job 156351604479 restored only the service in rollback cycle one. The installed desktop still matched the candidate. The job stopped before W02 controls. Keep the desktop and service digest checks.
- W06 · Same revision job 156354692981 passed the first two rollback cycles, then restored the service but retained the candidate desktop on cycle three. Installed game reselection remains untested at this revision.
- W06 rollback fix at 787b2c2. Desktop 50672628190 job 156359948224 verified the previous desktop before each installer and restored both binaries in all three cycles. Upgrade, repair, refresh and reselection, forwarding, disconnect, uninstall and startup comparison passed. Register 50672628280 passed. Full W06 signing and distribution gates remain open.

- W03 · At a9401bb the final Windows scenario used a legacy route after redirect revision 23 had installed managed choices. The service correctly refused it. Normalizing the scenario name to UDP also hid both the withdrawal and revocation markers. Desktop failed after selection while the helper scan could overlap publication of the game. At 72148ee use a signed successor, preserve scenario flags and wait for the renderer to exclude the helper before publication. Windows 50690860777 and Desktop 50690860924 passed without changing production admission or replaying clicks.
