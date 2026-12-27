# W02 Native traffic isolation

**[Final hosted audit at 99cd5ea](NATIVE_INVENTORY_AUDIT.md#final-evidence-at-99cd5ea) · Partial.** Driver 52186626132 and Windows 52186622421 confirmed predicate readback, UDP turnover and four-gate path cancellation. Actual kernel traffic and physical isolation require E01 and E02.

**Earlier reconciliation at f6ff7c1.** See the [joint audit](NATIVE_INVENTORY_AUDIT.md). The interface gap in the baseline was addressed by sampled checks. Live signed interception and physical adaptation remain open.

Before the fixes, the transaction check counted conditions and UDP could retain the former proof. The [driver](https://github.com/devprogrmer/RouterX/actions/runs/52175411959) read back all five conditions for each family and the [service](https://github.com/devprogrmer/RouterX/actions/runs/52175408354) exercised proof turnover and released all four gates on path changes at f6ff7c1. See the [configured-mode matrix](NATIVE_INVENTORY_AUDIT.md#configured-mode-support-and-adapter-decision) for the limit of the game evidence.

Audit baseline [c0e0573](https://github.com/devprogrmer/RouterX/commit/c0e0573).
Scope follows [PLAN-DRIVER §2](../../tasks/windows-driver-001.md),
[the register](REMAINING_WORK.md), [M2](../../ROADMAP.md),
[the master plan](../../MASTER_PLAN.md) and [WIN1/2](../../tasks/acceptance-map.md).
The table splits hosted checks from live qualification of the same feature.

**V** means already implemented and verified within the stated test boundary.
**E** means implemented but missing evidence. **M** means genuinely missing
implementation. **X** means externally blocked by signing or physical qualification.

| Requirement | Baseline | Current | Source and evidence |
|---|---|---|---|
| TCP and UDP over IPv4 and IPv6 | V | V | D compiles both ALE callouts, stages all four combinations and rolls back. S denies all four installed requests without a trusted driver, with no relay traffic. |
| Preserve original address, port and protocol | V | V | Kernel redirect.c captures the peer. proxy.h compares signed origin, protocol, filter and packed context. datagram.hpp validates ancillary lengths and records. D tests synthetic values and mutations. S rejects ordinary sockets. |
| Prevent loops | V | V | policy.h excludes wrong PID, service PID, loopback and previously redirected connections. policy_test.c checks protocol space and exclusions. redirect.rs rejects unsafe destinations. D and S. |
| Signed authorization, W01 integration and teardown | V | V | See [W01](W01_CHECKLIST.md). D and S exercise rollback, registration loss simulation, PID mismatch, process exit before and after commit, policy replacement, cancellation, rebind and retry. |
| Exact shared-destination filter scope | E | V | stage.h builds five conditions. transaction_test.cpp originally checked the count, packed context and callout, without asserting every returned predicate. |
| Competing image and different logon | V | V | A tests a second executable on the same logon and the same executable under LocalService. Positive and negative TCP, UDP and late reply controls run before, during and after admission gates. |
| Process replacement and port ownership | V | V | S checks retained child handle versus a live same-image sibling, original exit and occupied listener preservation. A checks late reply gates. |
| Queued UDP replies after flow disposal | V | V | B exercises actual port rebind and revoked relay sends on loopback. |
| New valid UDP proof while the old flow still owns the port | M | V | udp.rs ignored the changed records without revoking the old active flag. B dropped the old flow before rebind. |
| Partial writes, inactivity, pressure and limits | V | V | B covers successful partial writes, subsequent stall, half-close and revoked UDP sends. Cancellable UDP writes and bounded queues remain in udp.rs. S repeats the regression tests. |
| Malformed policy and redirect requests | V | V | D exercises missing, truncated and mutated context and logon checks. S covers signed catalog rejection, oversized identity inputs and ordinary socket rejection. |
| Crash, stop and cold-start cleanup | V | V | A covers abrupt gate owner exit. W04 and T cover stale reports on cold SCM start, controlled disconnect, crash recovery and route, DNS and adapter restoration. |
| Sleep, resume and session rotation | V | V | S uses power and session fixtures. W03 rejects stale approvals. Retained handles and watch generation changes cancel workers. |
| Relay interface loss and replacement during Native operation | M | V | W01 health checks cover the process, driver, marker and registrations. No comparison of the selected relay interface across a live batch. |
| Consent, recovery, startup and tray | V | V | W03, W04, W05 and T cover consent rotation, service recovery, installed controls and tray behavior. |
| Accurate connection status | V | V | Desktop maps ready to a listening endpoint with improvement unverified. T separately confirms forwarding and disconnect. A ready marker does not establish improved latency. |
| Live transparent traffic and restored destinations | X | X | E01 then E02. Verify actual signed kernel redirect records, both transports and families, relay delivery and replies, loop suppression and refusal under normal protections. |
| Simultaneous interactive users and unrelated traffic | X | X | E02. Run concurrent logons with shared origins, independent apps, downloads and updates, reused ports and replacement processes. Confirm unrelated traffic stays direct. Reject ambiguous game traffic. Hosted gate denial alone cannot prove direct Internet routing. |
| Physical lifecycle | X | X | E02. Repeat stop, crash, sleep, real adapter changes, reboot, revocation and cleanup on Windows 10 and 11 with the signed candidate and supported games. Verify consent, filters, routes, DNS, listeners and tray state after recovery. |

## Gap closure and limitations

- [x] [Driver 51544211985](https://github.com/devprogrmer/RouterX/actions/runs/51544211985/job/159300252227) at `4b388c07974fe40c563c14f0233b32b6e57f7bd4` read back all five equality predicates for TCP and UDP on IPv4 and IPv6 inside real BFE transactions. It checked the application ID, exercised the returned logon ACL with enabled and deny-only SID, and matched the protocol, address and port. No redirect filter was activated.
- [x] [Service 51544674984](https://github.com/devprogrmer/RouterX/actions/runs/51544674984/job/159301760462) at `fce42dfda916d5afaf23c055f22799dac190b01a` passed 22 default tests, Clippy and installed qualification. A changed, validated UDP proof retires the old flow, invalidates queued replies and wakes the worker even during handshake. The triggering packet is discarded. The old slot is held until worker completion, so a later valid packet can open a fresh flow.
- [x] The same service run exercised real dual-stack loopback [Windows route lookups](https://learn.microsoft.com/en-us/windows/win32/api/netioapi/nf-netioapi-getbestroute2) with injected route loss before readiness and interface or source replacement after the four listeners were ready. The group stopped, the gate inventory reached zero and retry passed. Production compares each relay's interface LUID and source before commit, at readiness, on new flow admission and at 500 ms health intervals. This is sampled detection. A transient change between checks can go unobserved. Fresh consent is required after teardown.
- [x] The [initial service](https://github.com/devprogrmer/RouterX/actions/runs/51544212057) and [initial Desktop](https://github.com/devprogrmer/RouterX/actions/runs/51544211952) failed compilation with E0502. The correction only moved Rust ID publication past closure completion. Driver and native sources did not change. The driver evidence remains attached to its original revision.
- [ ] E01 and E02 are required for the three X rows. Retain the P02 lock and collect applicable suites and receipts on the same candidate before closure. These partial rows do not qualify a release.
- [x] [Source assurance 51544675027](https://github.com/devprogrmer/RouterX/actions/runs/51544675027) failed on separate Desktop lockfile advisories for chrono, glib and proc-macro-error. [SEC-2 passed at d4e1def](https://github.com/devprogrmer/RouterX/actions/runs/51668787544). No check was suppressed.

- [x] [Desktop 51544675004](https://github.com/devprogrmer/RouterX/actions/runs/51544675004/job/159301760467) at fce42df passed installed controls, tray, simulated shutdown and reboot, and route, DNS and adapter inventory checks. [Register 51544674995](https://github.com/devprogrmer/RouterX/actions/runs/51544674995) passed on this source revision.

## Assessment

Of the 19 rows, 13 already had hosted coverage, two needed code and one
needed stronger evidence. All 16 hosted rows now have evidence. Three
remain external. W06 can start an independent installer coverage audit
without treating this as approval for Native installation or release.

W02 CheckPlan and Verify passed for 48 skills from 456 catalog files.
The review covered signed policy, WFP readback, Rust ownership, bounded
queues, lifecycle recovery and revision-specific hosted results. Work used
one agent, offline indexing and free standard hosted runners. Graphify
could not parse platform 001.sql and 002.sql without tree_sitter_sql.
Retry when available. The migrations are unchanged and outside W02.
The Windows findings were checked directly against source. Partial evidence
does not receive a success receipt.

Selected skills were routerx-anti-cheat-compatibility, routerx-architecture, routerx-autonomous-workflow, routerx-checkpoint, routerx-context-optimization, routerx-game-detection, routerx-graphify, routerx-network-leak-prevention, routerx-network-resource-exhaustion, routerx-network-testing, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-protocol-engine, routerx-protocol-interoperability, routerx-quic-engineering, routerx-release-engineering, routerx-release-regression, routerx-secure-update, routerx-session-recovery, routerx-skill-enforcement, routerx-skill-security, routerx-windows-driver-security, routerx-windows-networking, ci-cd-and-automation, code-review-and-quality, github-actions-templates, git-workflow-and-versioning, incremental-implementation, rust-async, rust-concurrency, rust-ecosystem, rust-error-handling, rust-mastery, rust-networking, rust-ownership, rust-review, rust-security, rust-testing, rust-unsafe, security-and-hardening, source-driven-development, test-driven-development, using-agent-skills, graphify, debugging-and-error-recovery, debugging-strategies, e2e-testing-patterns.

## Evidence keys

- A · [84596df132533e2c058de23265ca2f7435bdc154 driver](https://github.com/devprogrmer/RouterX/actions/runs/50674115347/job/156364629775) retains the [3b9a92a owner exit fixture](https://github.com/devprogrmer/RouterX/actions/runs/50670254729).
- B · [3067268a4813ab364e55605ba268c3ba06d9ebfa Windows](https://github.com/devprogrmer/RouterX/actions/runs/50675091881/job/156367703130) and [Desktop](https://github.com/devprogrmer/RouterX/actions/runs/50675091843/job/156367702916).
- D, S and T · 711d3c91916ef0f19f5253eaac61e1c11d9b99f0 [driver](https://github.com/devprogrmer/RouterX/actions/runs/51538122275), [service](https://github.com/devprogrmer/RouterX/actions/runs/51538122316) and [Desktop](https://github.com/devprogrmer/RouterX/actions/runs/51538122367).
- [W03 a26bb6e](https://github.com/devprogrmer/RouterX/actions/runs/50794245592), [W04 5cd35e5](https://github.com/devprogrmer/RouterX/actions/runs/50833693321) and [W05 1031538](https://github.com/devprogrmer/RouterX/actions/runs/50823124344).

WIN2 adapter alternatives remain excluded from Native interception for the
reasons in [Windows updates](../WINDOWS_UPDATES.md). Standard and Native
qualification remain separate. [P02](P02_COVERAGE.md) qualified the transition.
W02 still requires matching E01 and E02 evidence. W06 installer work is separate.
