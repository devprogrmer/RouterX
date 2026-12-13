# Defects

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
