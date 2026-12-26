# J07 · PAIR4 decision

## Baseline and scope

| At 85b45f0 | J07 decision boundary |
|---|---|
| [J04 inventory](https://github.com/devprogrmer/RouterX/actions/runs/50928423225) checked delivery, roles, family and version. | Consume the exact workload accepted by the controller. No promotion from stream to datagram. |
| [J05 authorization](https://github.com/devprogrmer/RouterX/actions/runs/51923327650) checked signed generation, enrolled participants, expiry and policy. | Bind observations to ordered peer certificates and the request, reusing Finish for final authorization. Check against current trusted policy before ranking. |
| [J06 Transport](https://github.com/devprogrmer/RouterX/actions/runs/51927507407) and [WireGuard](https://github.com/devprogrmer/RouterX/actions/runs/51927507326) checked four messages each way. | Require handshake and two-way delivery separately from statistical sufficiency. Four frames alone cannot establish tail quality. |
| [R01](https://github.com/devprogrmer/RouterX/actions/runs/50545638181) checked the client echo contract and inconclusive fallback. | Keep direct comparison, gameplay response and live switching separate from server pair advice. |

## Fixed comparison policy

Freeze the ordered identities, signed fence, family, delivery, profile permissions, policy revision, low-data mode and expiration before evaluating rows. A current policy mismatch invalidates the batch. Compare at most one row per supported profile, within the same pair and family. Never authorize a link.

The pair workload uses 128 ordered synthetic round trips of 128 bytes each way. At least 100 complete round trips are required for nearest-rank p99. Missing replies remain in the denominator. This window and floor are J07 evaluation choices, separate from the four-message compatibility check. Use a ten-second evidence lifetime and a 250 ms tail ceiling. Require measured capacity and byte counters. Reject load at or above 95 percent and low-data overhead above 25 percent. Compare against exact ratios before rounding.

## Ranking and interpretation

The Go controller mirrors the integer gaming cost in [Candidate::cost](../../src/routing.rs) without linking the client or introducing a runtime service. The client uses 100 slots. Here loss is normalized to percentage points over 128 attempts. Delay uses median, p95 and p99 with weights 5/10, 3/10 and 2/10. Add twice the mean absolute difference between consecutive received RTTs, 7,000 per loss percentage point, 5,000 per slot in the longest loss burst, 500 per load point above 70 percent and 50 per extra byte percentage point. Costs are microsecond equivalents. Load rounds down and overhead up to permille. Percentile ranks round up. The p99 sample floor already excludes the client's 30 percent loss boundary.

Rank eligible rows by lower cost, then more complete sample support, younger oldest sample and finally bytewise ascending versioned profile. Support is the fraction of attempts with measured returns. It is an evidence quality indicator, not a probability estimate. Expose each component and the decisive rule. Duplicate job IDs or profile rows invalidate the comparison. No eligible evidence yields an inconclusive decision without a recommendation. Input order has no weight.

The controller supplies trusted policy snapshots and measurement windows. No public deserializer, live collector, routing change, client switchover, link token or operator workflow is added. Window bytes include one sent payload per attempt and one per measured return. Actual data collection must respect the pre-debited allowance. This comparison cannot predict game ping or field performance.

## Hosted verification

[Transport 51931109503](https://github.com/devprogrmer/RouterX/actions/runs/51931109503/job/160560111100) at 9b4f87da1509f8f36b756ea0f53c600732a74e87 passed all three jobs. The Go race suite exercised [the decision tests](../../control/internal/syncer/decision_linux_test.go), including TestEnrolledDecision with two enrolled Sync sessions, an in-memory PAIR3 channel and a synthetic measurement source. Existing Transport coverage remained in place. The optional Linux packaging path and separate WireGuard matrix are outside the J07 requirement.

| Synthetic input or control | Asserted decision |
|---|---|
| 40 ms WireGuard, no losses versus 20 ms QUIC, three consecutive losses, both at 70 percent load and 25 percent overhead | WireGuard wins 41,250 to 52,656 cost units. The faster candidate incurs 16,406 loss and 15,000 burst units. |
| 40 ms versus 29.532 ms with one loss | Both cost 41,250. The full 128 returns beat 127. |
| Equal costs and support | Younger evidence wins. With equal age, quic-datagram/1 precedes wireguard/1. Reversing input order preserves the entire output. |
| 126 returns at 40 ms and two at 90 ms | p95 40 ms, p99 90 ms, mean variation 393 microseconds. The steady 40 ms profile wins. |
| 95 percent load, budget changed after freeze, missing return, revoked permission, wrong leaf or expired job | No score for the affected evidence. A changed policy invalidates the batch. |
| 0 through 128 missing replies, all other observations 30 ms | Cost rises with each additional consecutive loss up to 28. Fewer than 100 returns cannot win. |

Thirty table cases assert a nil score and a specific gate reason. Results are deterministic assertions, not timings from a real ISP or measured carrier advantages. No agent advertises a new profile. Rolling back the internal decision and tests leaves the earlier J04–J06 contracts and R01 client untouched.

## Governance

J07 PAIR4 verified at 9b4f87d. Transport 51931109503 passed. CheckPlan and Verify passed for 85 of 456 skills with one receipt. 72 engineering tasks and 8 external gates. 55 active, 17 future. The 134 IDs include 54 verified. H02 and H03 remain partial and block J08 acceptance. No J08 implementation.

Discovery covered four roots. The 85 selections include two Graphify locations, with 371 exclusions. Provider and installed plugin metadata were reviewed separately. No additional compatible provider implementation skills applied. Used local source inspection of Rust policy instead of delegated review, hosted Go race tests and controlled negative cases instead of local or external scans, and offline Graphify. No client, CI workflow, dependency or infrastructure changes. SQL 001 and 002 remain outside the parser and were inspected directly.

api-and-interface-design, api-security, audit-context-building, auth-implementation-patterns, ci-cd-and-automation, code-review-and-quality, constraint-driven-development, debugging-and-error-recovery, debugging-strategies, differential-review, documentation-and-adrs, doubt-driven-development, find-bugs, git-workflow-and-versioning, golang-concurrency, golang-context, golang-continuous-integration, golang-database, golang-error-handling, golang-grpc, golang-lint, golang-observability, golang-performance, golang-project-layout, golang-safety, golang-security, golang-testing, golang-troubleshooting, graphify, incremental-implementation, mtls-configuration, mutation-testing, network-performance, planning-and-task-breakdown, postgresql-best-practices, property-based-testing, protobuf, rate-limiting-abuse-protection, rbac-design, routerx-anti-abuse, routerx-anti-ddos, routerx-architecture, routerx-autonomous-workflow, routerx-benchmark-integrity, routerx-checkpoint, routerx-congestion-control, routerx-context-optimization, routerx-cross-platform-testing, routerx-global-routing, routerx-graphify, routerx-latency-optimization, routerx-network-leak-prevention, routerx-network-resource-exhaustion, routerx-network-testing, routerx-packet-analysis, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-protocol-engine, routerx-protocol-interoperability, routerx-quic-engineering, routerx-release-regression, routerx-session-recovery, routerx-skill-enforcement, routerx-skill-security, routerx-smart-routing, routerx-support-diagnostics, routerx-tunnel-fabric, rust-networking, rust-review, secrets-management, secure-code-review, security-and-hardening, security-requirement-extraction, security-review, sharp-edges, source-driven-development, spec-driven-development, spec-to-code-compliance, technical-writing, test-driven-development, threat-mitigation-mapping, threat-modeling, using-agent-skills.
