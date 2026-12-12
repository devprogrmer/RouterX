# Verification ledger

No workflows existed on discovery. Local inspection is not product verification.
- 8493cfd · Actions 49002668594 · Ubuntu verify passed (cargo test --locked --all-targets and clippy). Grant tamper, expiry and mismatch checks only. Remote lockfile retained. No forwarding evidence yet.
- 509e544 · 49002834755 failed strict Clippy on three deprecated rustls builders. Unit tests passed. No suppression. Recheck with explicit ring provider and TLS 1.3.
- c2ee262 · 49003058853 binary namespace checks passed. IPv4 and IPv6 each delivered 100/100 UDP and a 512 KiB TCP echo after FIN. Wrong hostname, unauthorized client leaf and oversize checks passed. Overall FAILED strict lint for deprecated ring TLS provider.
- f5f819d · 49003234097 all steps passed, including strict lint, UDP/TCP namespace lab, sequence window and signed grant tests. AWS-LC lock generated remotely. Does not verify multipath forwarding yet.
- 78c72c8 · 49003408851 success. Independent veth links to one egress, 30 UDP round trips with forced primary outage for 10 rounds, no changed source mapping or repeated delivery. Synthetic only, full duplication in test. No physical independence claim.
- 8e0bbfc · 49003613452 Go catalog race tests and Rust v4/v6 and dual-path lab passed with ephemeral Go-issued grants.
- 759e178 · 49003829889 passed, including Fabric topology race tests (generation, quarantine, capacity, cycles, make-before-break plan).
- 8d60274 · 49004052902 passed. Generated Go bindings, race-tested mTLS sync and negative peer and rollback checks, local-state interruption and corruption tests. Rust integration and lint repeated successfully.
- 8efe549 · 49004361294 Direct selected against deliberately impaired QUIC in both families, four Rust unit tests and lab, control checks and checksums. Unsigned Linux artifact 16629344331 (Actions archive SHA-256 0b0aa1060fa2e89cfac5e64f94906cc532a505bd50dab2b588230c8918ff8abd). Before two-hop support. No installer qualification.
- 87fddd8 · 49004659369 passed. Two relay binaries in distinct namespaces delivered 20/20 UDP round trips and TCP half-close from the exit namespace. Unsigned artifact 16629966514, no installer yet.
- 8b5681e · 49004924728 failed hosted rollback scenario: systemd start-limit-hit after repeated lifecycle actions. Earlier Linux packet and mTLS checks passed. No installer qualification.
- f112543 · 49005229504 Windows service qualification passed. Includes signed hints, same-name wrong path, tamper, renewed profile, process exit, SCM restart, stop cleanup. No WFP traffic interception yet.
- a796380 · 49005273883 passed. Verified temporary-signature checks, wrong revision rejection, fresh loopback systemd installation, idempotency, mTLS node pull, signed revision switch, rollback after failed activation, repair and service removal. Unsigned engineering artifact 16629742090. Upgrade used same known-good binary and new revision, failure used a signed failing fixture. No schema migration yet.
- 310e3d2 · 49005502839 locked Windows service passed. 52fb323 · 49005793330 Playwright FA/EN and keyboard checks passed, screenshots reviewed. Desktop packaging failed Tauri API minor version mismatch (Rust 2.12.7 vs JS 2.13.0).
- 9ef5dba · 49006032550 verified success via GitHub CLI. Playwright, locked NSIS packaging, Rust tests, native install/launch/close/uninstall and upload passed. Artifact 16630735740, Actions SHA256 06220cffc3f224d45f69c8057a84de90d302f3daee1195f28e969cf66bf23da1. Separate service, discovery only. No live interception claim.
- a9ac540 · 49009135129 Rust IP adapter checks queued. Android JNI build and emulator tests pending.
- c045d1d · 49008984679 locked desktop installation and UI passed, artifact 16631488611. a9ac540 · 49009135129 Rust IP adapter plus existing transport checks passed. Android 49009310773 native step failed, pending logs.
- 930222f · 49009310773 failed both cargo-ndk invocation (-p parsed as package 29) and Compose onClick receiver (ColumnScope). No APK qualification.
- fb42dec · 49009582238 verified 7 Rust unit tests, Go checks, two-path parity test (15/20 vs 20/20 equal synthetic erasures, 370 repair bytes / 1440 framed bytes). Dual-link QUIC and two-hop lab passed.
- 564eea7 · 49009970736 passed dedicated TLS TCP transport, half-close and negative authorization over both address families. Explicit alternate mode only.
- ebbe60e · 49009713603 Android ARM64/x86_64 JNI, APK, AAB and denied-profile emulator lifecycle passed. Artifact 16632441110. No positive VPN data path evidence yet.
- 5b5d9a2 · 49010287296 WireGuard delivered 20/20 UDP round trips and the full binary test passed. Post-test shell exited 1 before confirming cleanup, so this gate remains failed.
- 0c7b6ec · 49030551463 verified 20/20 round trips on kernel WireGuard, peer traffic, blocked unrelated port, and link cleanup. Android 49030551461 passed native packaging and negative emulator lifecycle with refreshed lock.
- 2b3336d · 49031211720 verified provider fixtures, timeout, malformed output, directional limits and stale metrics plus Transport regression. 273a79f · Android 49031049630 passed 5/5, wrong application exclusion and mapping stability, then failed on disconnect.
- 2d77469 · 49031549208 passed native PostgreSQL, concurrent payment retries and twelve contenders for one seat, device denial, usage idempotency, code rotation and session invalidation, race detector and transport regression.
- 49031549160 · 2d77469 verified Android 5/5, separate app denial, stable egress, visible confirmation, user disconnect and OS TUN disappearance. Engineering artifact 16640434044.
- 49031875389 · bc7a011 verified role isolation over HTTPS, support, routing weight revision checks and rollback. Linux engineering artifact 16641119376 includes platform. Native install/upgrade/health/uninstall verified with isolated PostgreSQL and temporary signing material.
