# W02 Native traffic isolation

Audit baseline [c0e0573](https://github.com/devprogrmer/RouterX/commit/c0e0573).
Scope follows [PLAN-DRIVER §2](../../tasks/windows-driver-001.md),
[the register](REMAINING_WORK.md), [M2](../../ROADMAP.md),
[the master plan](../../MASTER_PLAN.md) and [WIN1/2](../../tasks/acceptance-map.md).
The table splits hosted checks from live qualification of the same feature.

**V** means already implemented and verified within the stated test boundary.
**E** means implemented but missing evidence. **M** means genuinely missing
implementation. **X** means externally blocked by signing or physical qualification.

| Requirement | Baseline | Source and evidence |
|---|---|---|
| TCP and UDP over IPv4 and IPv6 | V | D compiles both ALE callouts, stages all four combinations and rolls back. S denies all four installed requests without a trusted driver, with no relay traffic. |
| Preserve original address, port and protocol | V | Kernel redirect.c captures the peer. proxy.h compares signed origin, protocol, filter and packed context. datagram.hpp validates ancillary lengths and records. D tests synthetic values and mutations. S rejects ordinary sockets. |
| Prevent loops | V | policy.h excludes wrong PID, service PID, loopback and previously redirected connections. policy_test.c checks protocol space and exclusions. redirect.rs rejects unsafe destinations. D and S. |
| Signed authorization, W01 integration and teardown | V | See [W01](W01_CHECKLIST.md). D and S exercise rollback, registration loss simulation, PID mismatch, process exit before and after commit, policy replacement, cancellation, rebind and retry. |
| Exact shared-destination filter scope | E | stage.h builds five conditions. transaction_test.cpp originally checked the count, packed context and callout, without asserting every returned predicate. |
| Competing image and different logon | V | A tests a second executable on the same logon and the same executable under LocalService. Positive and negative TCP, UDP and late reply controls run before, during and after admission gates. |
| Process replacement and port ownership | V | S checks retained child handle versus a live same-image sibling, original exit and occupied listener preservation. A checks late reply gates. |
| Queued UDP replies after flow disposal | V | B exercises actual port rebind and revoked relay sends on loopback. |
| New valid UDP proof while the old flow still owns the port | M | udp.rs ignored the changed records without revoking the old active flag. B dropped the old flow before rebind. |
| Partial writes, inactivity, pressure and limits | V | B covers successful partial writes, subsequent stall, half-close and revoked UDP sends. Cancellable UDP writes and bounded queues remain in udp.rs. S repeats the regression tests. |
| Malformed policy and redirect requests | V | D exercises missing, truncated and mutated context and logon checks. S covers signed catalog rejection, oversized identity inputs and ordinary socket rejection. |
| Crash, stop and cold-start cleanup | V | A covers abrupt gate owner exit. W04 and T cover stale reports on cold SCM start, controlled disconnect, crash recovery and route, DNS and adapter restoration. |
| Sleep, resume and session rotation | V | S uses power and session fixtures. W03 rejects stale approvals. Retained handles and watch generation changes cancel workers. |
| Relay interface loss and replacement during Native operation | M | W01 health checks cover the process, driver, marker and registrations. No comparison of the selected relay interface across a live batch. |
| Consent, recovery, startup and tray | V | W03, W04, W05 and T cover consent rotation, service recovery, installed controls and tray behavior. |
| Accurate connection status | V | Desktop maps ready to a listening endpoint with improvement unverified. T separately confirms forwarding and disconnect. A ready marker does not establish improved latency. |
| Live transparent traffic and restored destinations | X | E01 then E02. Verify actual signed kernel redirect records, both transports and families, relay delivery and replies, loop suppression and refusal under normal protections. |
| Simultaneous interactive users and unrelated traffic | X | E02. Run concurrent logons with shared origins, independent apps, downloads and updates, reused ports and replacement processes. Confirm unrelated traffic stays direct. Reject ambiguous game traffic. Hosted gate denial alone cannot prove direct Internet routing. |
| Physical lifecycle | X | E02. Repeat stop, crash, sleep, real adapter changes, reboot, revocation and cleanup on Windows 10 and 11 with the signed candidate and supported games. Verify consent, filters, routes, DNS, listeners and tray state after recovery. |

## Evidence keys

- A · [84596df132533e2c058de23265ca2f7435bdc154 driver](https://github.com/devprogrmer/RouterX/actions/runs/50674115347/job/156364629775) retains the [3b9a92a owner exit fixture](https://github.com/devprogrmer/RouterX/actions/runs/50670254729).
- B · [3067268a4813ab364e55605ba268c3ba06d9ebfa Windows](https://github.com/devprogrmer/RouterX/actions/runs/50675091881/job/156367703130) and [Desktop](https://github.com/devprogrmer/RouterX/actions/runs/50675091843/job/156367702916).
- D, S and T · 711d3c91916ef0f19f5253eaac61e1c11d9b99f0 [driver](https://github.com/devprogrmer/RouterX/actions/runs/51538122275), [service](https://github.com/devprogrmer/RouterX/actions/runs/51538122316) and [Desktop](https://github.com/devprogrmer/RouterX/actions/runs/51538122367).
- [W03 a26bb6e](https://github.com/devprogrmer/RouterX/actions/runs/50794245592), [W04 5cd35e5](https://github.com/devprogrmer/RouterX/actions/runs/50833693321) and [W05 1031538](https://github.com/devprogrmer/RouterX/actions/runs/50823124344).

WIN2 adapter alternatives remain excluded from Native interception for the
reasons in [Windows updates](../WINDOWS_UPDATES.md). Standard and Native
qualification remain separate. P02 prevents W02 closure until the evidence
transition is qualified. W06 installer work is separate.
