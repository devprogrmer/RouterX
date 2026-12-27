# W01 Native driver and service integration

**[Final hosted audit at 99cd5ea](NATIVE_INVENTORY_AUDIT.md#final-evidence-at-99cd5ea) · Partial.** Package and rollback tests now include the service path and process loss around commit. Driver 52186626132 and Windows 52186622421 confirmed cleanup. E01 and E02 remain mandatory.

**Earlier reconciliation at f6ff7c1.** The 711d3c9 evidence below is historical. [X01/X02 assurance](https://github.com/devprogrmer/RouterX/actions/runs/51668787544) resolved SEC-2 and the [P02 rehearsal](https://github.com/devprogrmer/RouterX/actions/runs/51920112686) qualified the transition. E01 and E02 are still required. See the [joint audit](NATIVE_INVENTORY_AUDIT.md).

The earlier checklist isolated process exit at the readiness barrier. [Driver 52175411959](https://github.com/devprogrmer/RouterX/actions/runs/52175411959) and [service 52175408354](https://github.com/devprogrmer/RouterX/actions/runs/52175408354) repeated the package, lifecycle and cancellation checks at f6ff7c1. The installed harness observed listener cleanup before admission and after commit. Real catalog trust and loaded callouts still require E01 and E02.

The scope comes from [MASTER_PLAN](../../MASTER_PLAN.md), [M2](../../ROADMAP.md),
[M2-25](REMAINING_WORK.md), [PLAN-DRIVER §1](../../tasks/windows-driver-001.md)
and [Windows requirements §16](../REQUIREMENTS.md). Each row covers the hosted scope stated. The register stays partial.

## Evidence at `711d3c91916ef0f19f5253eaac61e1c11d9b99f0`

- [x] [Driver 51538122275](https://github.com/devprogrmer/RouterX/actions/runs/51538122275/job/159280223610) passed the WDK build, package checks, lifecycle and policy fixtures, BFE transactions and cross-logon isolation.
- [x] [Windows 51538122316](https://github.com/devprogrmer/RouterX/actions/runs/51538122316/job/159280223849) passed Clippy, 21 default tests and installed qualification. The two ignored tests require the gate fixture and SCM service harness in `qualify.ps1`. The gate log confirms oversized input recovery and both post-commit exit cases.
- [x] [Desktop 51538122367](https://github.com/devprogrmer/RouterX/actions/runs/51538122367/job/159280224282) passed packaging and installed controls with the updated service.
- [x] [Register 51538122368](https://github.com/devprogrmer/RouterX/actions/runs/51538122368) passed the prior ledger on the tested source. The evidence update gets its own run.

## Engineering checks

| Requirement | Production path and evidence to inspect |
|---|---|
| Package | `windows/driver/build.ps1` builds the x64 SYS with the pinned WDK. `package.ps1` checks INF DriverVer against the binary, runs InfVerif and Inf2Cat, requires exactly INF, SYS and nonempty CAT and records SHA-256 hashes. The catalog is unsigned. |
| Startup and teardown | `lifecycle.h` owns the device, redirect handle and two callouts. `lifecycle_test.c` exercises failure at each acquisition, successful ID zero, reverse unwind and unload with stand-ins for kernel APIs. |
| Service privilege | The driver exposes no named control device. `native/driver.hpp` requests SCM connect and query rights only. `control.cpp`, `logon.hpp` and `wfp.cpp` bind the pipe and application gate to the game session and logon. `isolation_test.cpp` checks a separate LocalService logon and restoration after teardown. |
| Package binding | Check running kernel service, demand start, DriverStore path, normalized read-only handle, file attributes and 16 MiB bound. Require WinTrust, a network driver resource at 0.0.1.1 and the signed route's SHA-256 pin. Keep the handle open. `transaction_test.cpp` checks configuration, real unsigned image rejection and incompatible metadata. Rust tests check whole-file hashing and missing driver refusal. |
| Signed authorization | `bridge.rs`, `lib.rs` and `inventory.rs` check bounded authority, image, route and grant inputs, signature, build, catalog, role, peer, protocol, destination, consent and deadline. Check all companions for common identity and driver, distinct ports and origins, earliest expiry and four-listener limit. No implicit configured fallback. |
| Process and logon | Retain the consent handle. Match PID and lifetime, app ID and enabled logon SID. `policy_test.c` covers packed bounds. `transaction_test.cpp` covers deny-only SID, consent rotation, mismatched handle and exited child. |
| Atomic admission | Bind all listeners before staging. `stage.h` binds app, logon, address, port and protocol. `redirect.hpp` checks registration, layer, key, generation and ID. Check both families, stale and reused IDs, duplicate listener, marker revocation, expiry, withdrawal and process exit. Abort clears IDs and removes staged objects before engine reuse. |
| Before readiness | `bridge/redirect/gate_test.rs` exercises pending binds, occupied ports, image mismatch, signed replacement, truncation, oversized files and child exit. Check 32 filters and four sublayers to zero and live retry. After an empty commit on a real gate session, exit before the barrier or during reload must prevent publication and cancel siblings. |
| Relay admission | `proxy.h`, `datagram.hpp` and Rust TCP/UDP workers require matching version, length, filter, packed process and listener policy, family, protocol and original destination before relay use. Check malformed synthetic contexts, ancillary truncation, ordinary sockets without proof, and revoked UDP flows. |
| Runtime recovery | `bridge.rs` scopes worker cancellation, stop, power, expiry and policy withdrawal. `redirect.rs` checks every required registration and the original process. Test simulated registration loss, sibling cancellation, socket reuse, bounded flows, stalled writes, idle timeout and half-close. |
| Configured mode | The no-driver branch retains its own signed route and loopback endpoint. Installed Windows and Desktop qualification cover configured connections and controls. These runs cannot establish transparent forwarding. |

## Skill evidence

W01 CheckPlan and Verify passed at 711d3c9 for 45 selected skills from 456 files. Hosted partial evidence only. No success receipt. Offline Graphify still lacks tree_sitter_sql for platform 001 and 002. Retry when available. Inspected stage.h and W01 sources directly.
Single-agent review covered service privilege, trust boundaries, Rust ownership,
cancellation, input limits and the hosted regression fixtures. No local builds
or tests, semantic indexing, driver loading or changes to signing controls.

Selected skills were routerx-anti-cheat-compatibility, routerx-architecture, routerx-autonomous-workflow, routerx-checkpoint, routerx-context-optimization, routerx-game-detection, routerx-graphify, routerx-network-leak-prevention, routerx-network-resource-exhaustion, routerx-network-testing, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-protocol-engine, routerx-protocol-interoperability, routerx-quic-engineering, routerx-release-engineering, routerx-release-regression, routerx-secure-update, routerx-session-recovery, routerx-skill-enforcement, routerx-skill-security, routerx-windows-driver-security, routerx-windows-networking, ci-cd-and-automation, code-review-and-quality, github-actions-templates, git-workflow-and-versioning, incremental-implementation, rust-async, rust-concurrency, rust-ecosystem, rust-error-handling, rust-mastery, rust-networking, rust-ownership, rust-review, rust-security, rust-testing, rust-unsafe, security-and-hardening, source-driven-development, test-driven-development, using-agent-skills, graphify.

## Outstanding evidence

The separate [Source assurance run 51538122323](https://github.com/devprogrmer/RouterX/actions/runs/51538122323)
failed on Desktop lockfile entries chrono 0.4.46, glib 0.18.5 and proc-macro-error 1.0.4.
The [d4e1def assurance run](https://github.com/devprogrmer/RouterX/actions/runs/51668787544) closed this dependency issue.
No advisory was suppressed.

- [ ] E01 requires an approved signed candidate. Validate publisher and kernel signing, actual image trust and the matching signed policy pin. Keep certificate procurement at the pre-release decision.
- [ ] E02 requires authorized physical Windows 10 and 11. Verify the signed package under normal protections, successful live registration and binding, genuine redirect records and relay use, negative component and policy cases, revocation, exit around commit, unload, resource restoration and restart. Include supported games and anti-cheat compatibility. Hosted stand-ins cannot demonstrate these outcomes.
- [x] P02 qualified the evidence transition. Keep the mixed-row lock in `tools/release_scope.py`. Require matching Native revision, applicable suites, owner evidence and exported skill receipts per success. Do not reuse Standard evidence.

W02 traffic isolation and W06 installer migrations retain their own criteria.
No release, signing or hardware approval follows from this checklist.
