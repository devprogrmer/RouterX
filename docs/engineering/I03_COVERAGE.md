# I03 · Operator recommendations

V · 2026-12-27. [Extended Transport](https://github.com/devprogrmer/RouterX/actions/runs/52032273406/job/160881360958) passed on 7b40266, including the installed Linux step. [Android](https://github.com/devprogrmer/RouterX/actions/runs/52030922668) passed mobile and all seven API 29–35 migration jobs. Separate CheckPlan and Verify passed. [Sanitized receipt](skill-evidence/I03-7b402663f17ff22c5335e29d4cc8b9301548e3c4-transport-52032273406-273553cf436dab34138f70e0.json).

| Area | Baseline at a93c3bd | After e0af556 and ff68097 | Evidence |
|---|---|---|---|
| Routing | Bounded relative pair weight | Explain the suggested primary or reserve preference and retain the adverse path, dominant reason, sample floor and confidence | TestAdviceBoundaries |
| Transport | No alternative in the review | Recommend probing the healthier observed transport only for distinct transports with a supporting tail or loss difference and no candidate failures | TestAdviceBoundaries |
| Incidents | Cost component only | Recommend inspecting the incident timeline for history or configuration drift | TestAdviceBoundaries |
| Topology | No proposal | Recommend reviewing a disjoint backup after repeated failures or drift | TestAdviceBoundaries |
| Capacity | Cost and hard exclusion | Recommend reviewing more capacity for the affected path at 90 percent load or higher | TestAdviceBoundaries |
| Authority and stability | Admin session, pair revision, advisory lock, eight writes per minute and one minute per pair | Retain those checks, 20–80 split, dead band, history damping and forecast. Reject stale evidence, confidence below 85, opposite direction and deltas over five. Hold on ties or two unusable paths. | TestPlatformHTTP, TestHistoryDamping, TestAdviceBoundaries |
| Audit and rollback | Prior split, actor and one reason | Save the structured review with the same revision and return it through admin-overview. Rollback appends a revision, restores the earlier policy binding and split, and removes the reverted direction from history. The review remains available. | TestPlatformHTTP, TestHistoryDamping |

An authenticated admin-weight call authorizes only the bounded weight decision. Guidance codes are for human review and cannot invoke transport switches, purchases, node operations or topology changes. Confidence is the accepted provider score or deterministic rule confidence, not a calibrated probability. Historical signed delivery remains covered by TestNativeAdmission.

## Evidence and scope

At commit 7b402663f17ff22c5335e29d4cc8b9301548e3c4, [Transport](https://github.com/devprogrmer/RouterX/actions/runs/52030922761/job/160877032187) passed the controller race suite, native TLS portal and network lab. Its installed build step was skipped. [Monitoring](https://github.com/devprogrmer/RouterX/actions/runs/52030922681/job/160876937315) verified Grafana panels and authenticated Prometheus scraping as a regression check. [Source assurance](https://github.com/devprogrmer/RouterX/actions/runs/52030922667) passed. The earlier 7f92764 and 926ab29 push Transport and Android jobs were superseded and cancelled.

M5C dependencies used here are the existing authenticated administrative session, transactions, migrations and audit, signed policy and lease controls. B02 is verified. Remaining B01 interface qualification, B03 payments, B04 lifecycle and B05 support do not supply missing interfaces for this scope. The deferred AI1 extension remains J27. J15–J18 and release work stay on hold.

## Skills and constraints

CheckPlan passed for 45 of 448 local entries. Provider engineering guidance covered review, architecture, documentation and testing strategy. Single-agent inspection and standard hosted runners supersede local test, delegated review, paid provider and deployment suggestions. Graphify refreshed offline. The optional SQL parser is absent, so schema and query checks used direct source review and hosted PostgreSQL. Existing parser warnings on Android inventory and a Windows driver header are unrelated.

routerx-ai-controller, routerx-anti-abuse, routerx-architecture, routerx-autonomous-workflow, routerx-checkpoint, routerx-context-optimization, routerx-graphify, routerx-iranian-isp-analysis, routerx-isp-intelligence, routerx-latency-optimization, routerx-multipath, routerx-network-resource-exhaustion, routerx-network-testing, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-skill-enforcement, routerx-skill-security, routerx-smart-routing, routerx-tunnel-fabric, agent-security, ai-data-privacy, api-and-interface-design, api-security, auth-implementation-patterns, code-review-and-quality, documentation-and-adrs, git-workflow-and-versioning, golang-concurrency, golang-context, golang-database, golang-error-handling, golang-safety, golang-security, golang-testing, incremental-implementation, llm-top-10, prompt-injection, rate-limiting-abuse-protection, rbac-design, secure-code-review, technical-writing, test-driven-development, review-agent, graphify.
