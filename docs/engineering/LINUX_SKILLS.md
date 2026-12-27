# Native Linux qualification skills

Each row has its own discovery, catalog classification and private CheckPlan. The tool found 448 entries per task. The eight extra custom-root entries in earlier catalogs match existing hashes. The local registry, system and provider list and cached plugin metadata were reviewed separately. The structural counts exclude the separately reviewed plugins. Only the development assignment and disposable hosted fixtures are in scope.

| Task | CheckPlan | Additional guidance | Applied scope |
|---|---|---|---|
| L01 | 56/448 | routerx-anti-ddos, routerx-network-leak-prevention, access-review, auth-implementation-patterns, firewall-review, linux-firewall-ssl, linux-network-admin, mtls-configuration, privileged-access | Root and service boundaries, pinned certificate validation, restricted ingress, initial administrator custody and negative cases |
| L02 | 48/448 | routerx-benchmark-integrity, routerx-secure-update, ansible, dependency-scanning, grafana-oss, iac-security, opentelemetry, prometheus, supply-chain-risk-auditor | Role dependencies, signed archive staging, idempotent playbook, native monitoring and hosted assurance. OpenTelemetry backend review only. O01 instrumentation and cloud transmission excluded. |
| L03 | 52/448 | routerx-disaster-recovery, routerx-secure-update, debugging-strategies, linux-troubleshooting, log-analysis | Signed failing candidate, restart recovery, installer lock timing, private diagnostics and service removal |
| L04 | 45/448 | routerx-disaster-recovery, deprecation-and-migration, disaster-recovery, postgresql-best-practices, postgresql-table-design, privileged-access | Advisory lock, secondary index rollback, encrypted archive custody, byte comparisons, isolated restore and measured intervals |
| L05 | 47/448 | routerx-network-leak-prevention, routerx-network-testing, routerx-protocol-interoperability, routerx-session-recovery, routerx-tunnel-fabric, e2e-testing-patterns, linux-network-admin, network-troubleshooting | Enrollment, assignment, isolated signed traffic, invalid authority, retry, withdrawal and namespace cleanup |

## Shared guidance

- routerx-architecture, routerx-autonomous-workflow, routerx-checkpoint, routerx-context-optimization, routerx-graphify, graphify, routerx-progress-tracking, routerx-project-memory, routerx-skill-enforcement and routerx-skill-security guided single-agent scope, private plans, checkpoints and manual source verification.
- routerx-server-automation, linux-server-provisioning, linux-service-management, bash-defensive-patterns, bats-testing-patterns and shellcheck-configuration guided native lifecycle checks, Bash error handling and explicit positive and negative cases. The existing hosted shell harness was used. No separate Bats or ShellCheck pass is claimed.
- routerx-privacy-engineering, routerx-support-diagnostics, secrets-management, secure-code-review, security-and-hardening, security-requirement-extraction, security-review and sharp-edges guided input validation, output boundaries and failure handling.
- ci-cd-and-automation, gha-security-review, github-actions-templates, pipeline-security and git-workflow-and-versioning guided review of runner selection, triggers, workflow permissions, scoped commits and revision-specific evidence.
- code-review-and-quality, constraint-driven-development, coverage-analysis, documentation-and-adrs, incremental-implementation, planning-and-task-breakdown, source-driven-development, spec-to-code-compliance, technical-writing and test-driven-development guided source comparison, deterministic regression cases and paired scope matrices. No numerical code coverage or local red phase is claimed.
- Provider and plugin engineering guidance included architecture, system-design, code-review, documentation, testing-strategy, debug, assessing patch risk, writing-plans, executing-plans, systematic-debugging, test-driven-development, verification-before-completion and writing-clearly-and-concisely. The applicable parts covered single-reviewer planning, source review, failure reproduction and evidence boundaries. No delegation, external scans or plugin installation.

Offline Graphify could not parse the four platform SQL files or deploy/reverse-indexes.sql without tree_sitter_sql. Review SQL, shell entry points and YAML directly. Partial Gradle and driver-header parsing remains outside this assignment. No parser installation or external semantic analysis. Recheck those sources after any authorized parser update. Structural plan and evidence checks do not certify product behavior.

L01 and L03 each repeated discovery and CheckPlan before the Go extension. The initial selections were 48 and 44 respectively. Both added golang-error-handling, golang-safety, golang-security, golang-testing, golang-troubleshooting, golang-project-layout, golang-continuous-integration, golang-context for bounded systemctl inspection, failure handling, dry-run planning and table-driven tests. The original bundle verifier is unchanged.

## Acceptance review at 0d220e7

L01–L05 verified on hosted Ubuntu. 43 engineering tasks and 8 external gates. 26 active, 17 future. Transport 52108206507 at 521cbd3, monitoring 52104897686 at 1f34f32 and inventory 52111238577 at 0d220e7 passed. Independent CheckPlan and Verify counts were 56, 48, 52, 45 and 47 of 448. Seven receipts. E04 remains external. J15–J18 and release held.

The Transport revision differs only in the inventory checks and their tests. The monitoring inputs were unchanged after 1f34f32. L02 repeated discovery and CheckPlan for the benchmark evidence change. The two benchmark jobs must agree on revision and attempt before the inventory can consume frame-cost. No new performance claims. Private plans remain outside the repository.
