# J09 · PAIR6 create and recover

Baseline 25409e5, register 51938683004. J08 Transport 51937179974 at 8e8e19b verified the operator review. F03 remains the signed publication authority. J10 is outside this change.

| Control | Before | After 7d10620 |
|---|---|---|
| Qualification | BeginPair checks enrollment and signed targets. J07 freezes policy. J08 consumes the operator report. | Only a successful controller review can issue a short-lived, single-use creation capability bound to both builds and the exact trial. |
| Commit | No handoff from the review to activation. | The final check re-reads the locked head, pause, enrollment, workload and inventory. Stale, cancelled and replayed attempts failed. |
| Assignment | ResolvePair and Reconcile verify reciprocal signed leases. | A separate issuer signs both roles. Wrong keys, target substitution and damage to either signature failed before activation. |
| Recovery | No paired activation transaction following a review. | Fresh payloads crossed both provisional endpoints. Every failed attempt preserved delivery on the prior pair. All candidate endpoints closed. |

CheckPlan passed for 76 of 448 entries. Provider and plugin guidance reviewed separately. Single agent, existing dependencies, no local tests, deployment or installation. Graphify code-only extraction and clustering resolved pairReview. SQL parser skipped control/internal/platform/001.sql and 002.sql. Inspected enrollment, fabric heads and review declarations directly. Retry at refresh. Verify passed and the [sanitized receipt](skill-evidence/J09-7d10620981e99d2cb43dfb8d8f47d3accbe77ada-transport-51946396638-de9934b7c180eb3ec9abb313.json) binds the tested revision.

## Controller changes

The trusted provisioning adapter supplies build inventory and an invalidation channel. A successful enrolled review freezes both versions, leaf digests, the exact request, signed fence, targets and revision. Reading the operator report grants nothing. Copies share one atomic spend. Restart discards pending capabilities. The activation issuer signs each role separately under an independent key. No issuer key is stored in the controller.

Before issuance, before staging and immediately before selection, the controller compares the signed file to the locked PostgreSQL head and checks both enrolled certificates, node keys and WireGuard keys. It verifies both signatures before opening either endpoint. Provisional channels exchange new random payloads in both directions. A single atomic ownership change selects a verified pair. Failure closes only candidate resources. Revocation or lease expiry closes the selected pair. An independent one-second check detects authority changes. The test job deadline limits creation only.

The first candidate at 80749b2 passed the Go step in Transport 51945916122. Review of the PAIR6 acceptance map prompted additional previous-link delivery checks, concurrent copies and post-selection pause coverage. The revised fixture supplies the evidence below.

## Qualification boundary

[Transport 51946396638](https://github.com/devprogrmer/RouterX/actions/runs/51946396638) targets 7d10620. The initial workflow was cancelled when superseded. No ledger credit for that attempt.

[The fixture](../../control/internal/syncer/activation_linux_test.go) uses the existing loopback mTLS enrollment, disposable PostgreSQL tables and signed F03 file. J07 timing inputs are synthetic. Version inventory, the independent issuer and the endpoint adapter are injected by trusted provisioning. Candidate and previous delivery use in-memory duplex connections. The verified scope is the controller path. No live signer, carrier dispatcher, game traffic, cross-host recovery time or physical network result is implied. A restart loses the in-memory capability and requires fresh qualification. No production service is enabled.

## Skill review

CheckPlan selected 76 of 448 local entries. The eight extra aliases in J08 duplicated system and Graphify sources. The provider review included 160 plugin files across versions. Applied compatible architecture, testing, systematic debugging, implementation planning, review, documentation and verification guidance. Kept manual injection and the existing stack. Replaced delegated reviews and local tooling with single-agent inspection and the hosted race, vet and formatting steps. No extra scanners or dependencies. The ignored matrix and private plan retain classification details.

**RouterX** · routerx-anti-abuse, routerx-architecture, routerx-autonomous-workflow, routerx-benchmark-integrity, routerx-checkpoint, routerx-context-optimization, routerx-disaster-recovery, routerx-graphify, routerx-network-leak-prevention, routerx-network-resource-exhaustion, routerx-network-testing, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-protocol-engine, routerx-protocol-interoperability, routerx-release-regression, routerx-session-recovery, routerx-skill-enforcement, routerx-skill-security, routerx-tunnel-fabric.

**Go and SQL** · golang-concurrency, golang-context, golang-continuous-integration, golang-database, golang-error-handling, golang-lint, golang-observability, golang-project-layout, golang-safety, golang-security, golang-testing, golang-troubleshooting, postgresql-best-practices.

**Authorization and review** · api-security, audit-context-building, auth-implementation-patterns, differential-review, find-bugs, gha-security-review, pipeline-security, rate-limiting-abuse-protection, secret-serialization, secrets-management, security-and-hardening, security-model, security-requirement-extraction, security-review, sharp-edges, threat-mitigation-mapping, threat-modeling, zero-trust-assessment.

**Implementation and evidence** · api-and-interface-design, bash-defensive-patterns, ci-cd-and-automation, code-review-and-quality, code-simplification, code-simplifier, constraint-driven-development, debugging-and-error-recovery, debugging-strategies, documentation-and-adrs, doubt-driven-development, git-workflow-and-versioning, incremental-implementation, network-troubleshooting, planning-and-task-breakdown, property-based-testing, secure-code-review, source-driven-development, spec-driven-development, spec-to-code-compliance, technical-writing, test-driven-development, using-agent-skills, graphify.

## Hosted measurements

[Transport verify job 160608321052](https://github.com/devprogrmer/RouterX/actions/runs/51946396638/job/160608321052) passed on `7d10620981e99d2cb43dfb8d8f47d3accbe77ada` with the Go race detector. Fabric comparison and native UDP also passed. All 20 cases raced two copies of one qualification and checked replay again. No case issued twice. The fixture found zero retained pair jobs and counted 14 candidate opens and 14 closes. In all 18 rejected attempts the old pair carried a new bidirectional probe afterward.

| Event | Observed time in ms |
|---|---:|
| Successful selection, two observations | 25.234 and 25.410 |
| Second endpoint failed | 21.742 |
| Closed delivery channel | 15.979 |
| Corrupted return data | 19.254 |
| Build changed before commit | 27.022 |
| Cancelled while staging | 18.999 |
| Explicit revocation to closure | 0.012 |
| Database pause to closure | 998.974 |

Creation timings include both competing attempts through return and any candidate rollback. They exclude the subsequent continuity probe. The five staging failures had a median of 19.254 ms. Revocation timings start at the trigger and end when cleanup signals completion. The other 13 rejections opened no endpoints. These are individual fixture observations, not latency guarantees.

A failed unpaired retest and partial evidence left each successful link usable. Revocation cleared the active slot and repeated close was safe. J10 depends on F05 and M02 under P02. Both are verified. J10 has not started.

**Remaining** · 68 engineering tasks and 8 external gates. 51 active, 17 future.
