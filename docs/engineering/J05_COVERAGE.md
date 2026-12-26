# J05 · PAIR2 authorization

## Before c0af206

[J04](https://github.com/devprogrmer/RouterX/actions/runs/50928423225) at 8f3ab72 verifies inventory and directional profile matching. [F06](https://github.com/devprogrmer/RouterX/actions/runs/50353970851) at 60ce8eb verifies enrollment, renewal and revocation. [P02](https://github.com/devprogrmer/RouterX/actions/runs/51920860078) at c0af206 requires both dependencies, a Transport success and a matching J05 receipt.

Sync already verifies the TLS leaf, signed snapshot and current enrollment. Reconcile checks reciprocal leases. No existing job bound those facts to two live requests, single use, resource limits or cancellation. The operator boundary for PAIR2 is the trusted in-process controller. CLI and portal integration belong to PAIR5.

## Controller controls

Limit one job per node, four per controller, 15 seconds including admission and 65,536 bytes total across both directions. These conservative ceilings are implementation choices. Require exact current generation and digest. Refuse missing evidence before releasing any endpoint. Exercise real loopback mTLS and disposable PostgreSQL on hosted Transport. Keep packet adapters, routing and performance claims out of this task.

| Requirement | Implementation | Hosted control |
|---|---|---|
| Inventory and endpoint | BeginPair accepts only ordered node IDs and policy. ResolvePair uses both signed lease halves and exact active ingress and egress roles. | Refuse unknown IDs, literal destinations, reversed roles, wrong family, tampered signatures, missing enrollment and lease overrun. Verify IPv4 and managed IPv6 selection. |
| Authority | Require the current unpaused database head, same signed file, live enrollment, wire keys and current TLS leaves. Recheck at start, every debit and finish. | Refuse stale generation, stale digest, paused inventory, revoked peer and wrong client. |
| Session | AwaitPair uses an opt-in Sync on each worker's authenticated control client. MatchPair checks ordered capabilities. | Refuse bad initiating role, duplicate participation, unsolicited targets and missing sessions. Normal Sync and legacy inventory remain unchanged. |
| Limits and replay | Random 128-bit controller ID, shared job state, one start, bounded aggregate debit and deadline. Admission counts waiting jobs. | Race eight starts, exhaust the byte allowance, reject reuse, overlap and a fifth job. |
| Cleanup and privacy | End on cancellation, disconnect, expiry, failure, shutdown or result. Release slots and session references. Audit only fixed events and a hashed correlation tag. | Verify closed jobs disclose no targets, reuse freed slots, check audit for sensitive data. |

Authorization is local to one controller process. Restart discards pending jobs and their IDs. The job holder supplies the ID to the two enrolled participants through the trusted control integration. The ID grants no permission by itself. A future adapter must reserve before each bounded operation and stop on Done. Completion records authorization lifecycle only. No link, reachability or throughput claim.

## After 4f8c3bf

[Transport 51923327650](https://github.com/devprogrmer/RouterX/actions/runs/51923327650/job/160535525305) passed all three jobs on 4f8c3bf564bf60321653a40a99b47ee81004d439. Build, vet, race and fuzz steps passed. The race log reports syncer 2.584 s, transport 1.117 s and fabric 1.371 s. See [session and slot fixtures](../../control/internal/syncer/pair_linux_test.go) and [signed scope fixtures](../../control/internal/transport/authorization_test.go). The hosted run used disposable TLS identities, loopback and PostgreSQL temporary tables. Documentation addresses were compared as values only. No PAIR3 packet exchange occurred. The same run passed fabric-comparison 160535525550 and native-udp 160535525607. [Pre-acceptance register](https://github.com/devprogrmer/RouterX/actions/runs/51923327637) preserved 58 receipts.

Cancel outstanding jobs before removing the controller integration. A previous client keeps ordinary Sync behavior. An old controller returns a normal assignment, which AwaitPair rejects. No persistent job migration, live route, key, policy override or release artifact was introduced.

J05 alone moves to V. J06 still needs independent Transport and WireGuard evidence. The 44 original open engineering rows plus 13 current children and 17 later children leave 74 engineering tasks and 8 external gates. FAB1, FAB2 and T04 remain open.

## Skill evidence

CheckPlan and Verify passed. Selected 75 of 456 catalog entries, including two Graphify locations, with 381 exclusions. Reviewed 43 supplemental plugin entries and the provider catalog. The [sanitized J05 receipt](skill-evidence/J05-4f8c3bf564bf60321653a40a99b47ee81004d439-transport-51923327650-7d4a1864387d6d5e8d29bc4b.json) binds the tested revision, run and path. Single agent, hosted-only fixtures and offline Graphify superseded delegation, local runs and external services. Checked platform SQL directly because tree_sitter_sql is absent. Existing partial parses of inventory.gradle and stage.h are outside J05. Retry on future refresh.

api-and-interface-design, api-security, audit-context-building, auth-implementation-patterns, ci-cd-and-automation, code-review-and-quality, constraint-driven-development, debugging-and-error-recovery, debugging-strategies, differential-review, documentation-and-adrs, doubt-driven-development, find-bugs, git-workflow-and-versioning, golang-concurrency, golang-context, golang-continuous-integration, golang-database, golang-error-handling, golang-grpc, golang-lint, golang-observability, golang-performance, golang-project-layout, golang-safety, golang-security, golang-testing, golang-troubleshooting, graphify, incremental-implementation, mtls-configuration, mutation-testing, planning-and-task-breakdown, postgresql-best-practices, property-based-testing, protobuf, rate-limiting-abuse-protection, rbac-design, routerx-anti-abuse, routerx-anti-ddos, routerx-architecture, routerx-autonomous-workflow, routerx-checkpoint, routerx-context-optimization, routerx-cross-platform-testing, routerx-graphify, routerx-network-leak-prevention, routerx-network-resource-exhaustion, routerx-network-testing, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-protocol-engine, routerx-protocol-interoperability, routerx-release-regression, routerx-session-recovery, routerx-skill-enforcement, routerx-skill-security, routerx-support-diagnostics, routerx-tunnel-fabric, secrets-management, secure-code-review, security-and-hardening, security-requirement-extraction, security-review, sharp-edges, source-driven-development, spec-driven-development, spec-to-code-compliance, technical-writing, test-driven-development, threat-mitigation-mapping, threat-modeling, using-agent-skills.
