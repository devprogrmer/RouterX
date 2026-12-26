# J06 · PAIR3

## Audit at 0cca7d5

| Boundary | Before | Added for hosted verification |
|---|---|---|
| Identity and permission | J04 Transport 50928423225 accepted ordered WireGuard inventory. J05 Transport 51923327650 bound live Sync sessions and enrolled keys to a signed edge without packet delivery. | Reuse both sessions, publication, role checks and debit path. Only explicit offers for the exact QUIC datagram or TLS stream contract qualify. Ordinary workers still advertise WireGuard only. |
| Carriers | T01 Transport 50113553461 covered profiles. WireGuard 51825677364 covered separate kernel churn fixtures. Neither compared enrolled payloads across three carriers. | Native WireGuard with signed keys and /32 overlays, QUIC v1 DATAGRAM with streams disabled, TLS 1.3 fixed frames. TLS peers verify CA, name on initiator and exact enrolled opposite leaf. |
| Accounting | No PAIR3 receiver. | Four 128-byte frames each way. Check job, sender, sequence and contents. Count a repeated final reverse sample once. Distinguish no handshake, return timeout and partial delivery. |
| Lifecycle | J05 released authorization state. | Compare route tables, interfaces, namespace list and listening sockets against baseline and check controller slot count after each case. Kill an enrolled Sync process and stop the controller independently. |

## Boundaries

Only the pair3-tagged hosted test opens adapter sockets. The fixture has loopback and two documentation addresses, no external interface or default route. A 16 KiB setup reservation includes the WireGuard warm-up. Synthetic frames each debit the shared job before send. The cap accounts for reserved setup and application bytes, not measured link overhead. Two directions of payload use one authorized initiating role. The partial case replaces a frame with a duplicate and the timeout case withholds replies. These are controlled faults, not loss-rate estimates. No path ranking, MTU search, suitability or J07 claim.

quic-go v0.66.0 is a test-only MIT dependency pinned by module checksum. The existing Rust client is unchanged. No extra production listener, lease or capability advertisement. Graphify has pending parser errors for platform SQL 001 and 002. Enrollment and head definitions checked directly. Retry parsing when available.

## Evidence

Tested revision `638d530c59e1007f05fdb4db7bea53bb47d4ca65` on standard GitHub-hosted Ubuntu. [WireGuard 51927507326](https://github.com/devprogrmer/RouterX/actions/runs/51927507326/job/160548778138) passed the existing rekey and cold-generation fixtures and all 21 new cases in TestHostedPair. The comparison took 7.92 seconds including provisioning and teardown. This is test duration, not a latency measurement.

| Injected condition | WireGuard /1 | QUIC DATAGRAM /1 | TLS stream /1 |
|---|---|---|---|
| Healthy, unique forward and reverse | 4/4 and 4/4 | 4/4 and 4/4 | 4/4 and 4/4 |
| Replaced last reply | 4/4 and 3/4 | 4/4 and 3/4 | 4/4 and 3/4 |
| Handshake negative | Silent peer timed out | Wrong enrolled leaf rejected | Wrong enrolled leaf rejected |
| Return deadline after handshake | 4/4 and 0/4 | 4/4 and 0/4 | 4/4 and 0/4 |
| Operator cancel, Sync worker SIGKILL, controller stop | 3 canceled | 3 canceled | 3 canceled |
| Residual routes, job leases, listeners | 0, 0, 0 in 7 cases | 0, 0, 0 in 7 cases | 0, 0, 0 in 7 cases |

Across the three healthy cases, 24/24 unique frames carried 3,072 synthetic bytes. Each partial case counted exactly one duplicate. No failed handshake advanced to samples. The nine lifecycle interruptions occurred with the channel established before the first sample. The killed worker owned the responder's control session. The fixture owned the data sockets and temporary interfaces. The controller test stops the service. These cases do not simulate host power loss. All comparisons used isolated IPv4. No inference about IPv6 payload performance, filtering, games or physical networks.

[Source assurance](https://github.com/devprogrmer/RouterX/actions/runs/51927507361) and the [prior register](https://github.com/devprogrmer/RouterX/actions/runs/51927507349) passed. The latter checked 59 prior receipts.

[Transport 51927507407](https://github.com/devprogrmer/RouterX/actions/runs/51927507407/job/160548778696) passed all three jobs. The Go race suite exercised the J04 and J05 regressions and TestComparison, including malformed, foreign, reordered and duplicate frames, stream mismatch and partial timeout classification. The separate WireGuard job compiled the pair3-tagged adapters under the race detector. To roll back, stop outstanding jobs and remove the explicit comparison offers. The wire-only default and earlier inventory fields are unchanged.

## Governance and remaining work

J06 PAIR3 verified at 638d530. Transport 51927507407 and WireGuard 51927507326 passed. CheckPlan and Verify passed for 89 of 456 skills with two receipts. 73 engineering tasks and 8 external gates. 56 active, 17 future. The 134 IDs now include 53 verified. Once the register passes, J06 and the previously verified R01 satisfy J07’s prerequisites. J07 is unstarted and requires authorization.

The current discovery covered four local roots, including both Graphify locations, and excluded 367 entries. The separate provider and plugin review found no additional applicable implementation skills. The 72 plugin skill files inspected include nested skills and templates. Relevant guidance covered scope and recovery, legacy compatibility, identity and least privilege, bounded I/O, Linux isolation, controlled faults, test interpretation and CI evidence. Used single-agent source review in place of delegation and explicit malformed cases in place of external mutation tools. Skipped local execution, installation, network scans, unrelated stacks, visual artifacts, paid services and production testing. No claim of live fleet qualification or release approval.

api-and-interface-design, api-security, audit-context-building, auth-implementation-patterns, bash-defensive-patterns, ci-cd-and-automation, code-review-and-quality, constraint-driven-development, debugging-and-error-recovery, debugging-strategies, differential-review, documentation-and-adrs, doubt-driven-development, find-bugs, gha-security-review, git-workflow-and-versioning, github-actions-templates, golang-concurrency, golang-context, golang-continuous-integration, golang-database, golang-dependency-management, golang-error-handling, golang-grpc, golang-lint, golang-observability, golang-performance, golang-project-layout, golang-safety, golang-security, golang-testing, golang-troubleshooting, graphify, incremental-implementation, license-auditor, linux-network-admin, linux-troubleshooting, mtls-configuration, mutation-testing, network-performance, network-troubleshooting, pipeline-security, planning-and-task-breakdown, postgresql-best-practices, property-based-testing, protobuf, rate-limiting-abuse-protection, rbac-design, routerx-anti-abuse, routerx-anti-ddos, routerx-architecture, routerx-autonomous-workflow, routerx-benchmark-integrity, routerx-checkpoint, routerx-context-optimization, routerx-cross-platform-testing, routerx-graphify, routerx-network-leak-prevention, routerx-network-resource-exhaustion, routerx-network-testing, routerx-packet-analysis, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-protocol-engine, routerx-protocol-interoperability, routerx-quic-engineering, routerx-release-regression, routerx-session-recovery, routerx-skill-enforcement, routerx-skill-security, routerx-support-diagnostics, routerx-tunnel-fabric, secrets-management, secure-code-review, security-and-hardening, security-requirement-extraction, security-review, sharp-edges, source-driven-development, spec-driven-development, spec-to-code-compliance, supply-chain-risk-auditor, technical-writing, test-driven-development, threat-mitigation-mapping, threat-modeling, using-agent-skills.

The first private Verify attempt rejected a Unicode excerpt under Windows PowerShell. JSON escaping preserved the exact instruction and existing CheckPlan binding. Verify and both exports then passed. Optional Linux release packaging was outside this push workflow.
