# O02 · Telemetry reliability and privacy

Initial implementation [7e4e59e](https://github.com/devprogrmer/RouterX/commit/7e4e59e5c3c18f97013845ee83c824c01797b22a). Baseline f6fe1e8.

| Control | Before | Change and test |
|---|---|---|
| Player consent | [ISP action](../../control/internal/platform/isp.go) required opt-in, an authorized device and an active signed lease. Decoding allowed repeated consent fields. | Reject ambiguous objects before decoding. [Signed fixture](../../control/internal/platform/isp_test.go) checks a conflicting case variant, denied advice, stale data, a revoked device, disable during admission pressure and erase. Re-enabling creates a different participant. |
| Deletion and retention | [Vote schema](../../control/internal/platform/002.sql) already cascaded deletion. Stale node observations could remain after interrupted retirement. | [Maintenance](../../control/internal/platform/telemetry.go) runs each minute with a three-second deadline. Keep 14 UTC days of coarse votes and at most one observation per node for 24 hours. Drain up to 4,096 expired votes and 1,024 expired reports per pass with locked rows skipped. [Tests](../../control/internal/platform/telemetry_test.go) check the exact boundary and the next second. |
| Overload | A 16-connection pool and per-address ISP rate limit did not isolate monitoring classes. | Per store, allow two scrapes, three link reports, three ISP actions and two independent withdrawal requests. Refuse excess work immediately with HTTP 429 and one-second Retry-After. The minute throttle remains in force for ordinary ISP requests. Test 32 concurrent workers, the full link gate and recovery. |
| Labels and resource ceilings | Aggregate endpoint with 11 gauges, five transport outcomes and a 128-sample limit. | Add five fixed counters for trace queue loss, export failures and monitoring refusals. [Scrape configuration](../../monitoring/scrape.json.j2) limits the body to 64 KB, keeps only known metric and result combinations, and retains only metric name, job, instance and result. [Observer](../../monitoring/routerx-prometheus.service.j2) bounds CPU to one core, memory to 512 MiB and tasks to 128. Keep seven-day or 20 GB TSDB retention. |
| Objectives | Scrape and link alarms without an availability or latency window. | [Recording rules](../../deploy/alerts.yml) track five-minute success and p95 scrape duration. [Rule fixtures](../../lab/alerts.test.yml) cover failed, missing and slow samples. [Observer test](../../monitoring/verify_scrape.py) checks loaded rules, live limits, forbidden labels, authenticated recovery and drift. |

## Service objectives

For this engineering fixture use at least 95% successful platform scrapes and p95 below two seconds over a full five-minute window at 15-second intervals. The denominator is at least 20 to penalize missing samples. Complete absence returns no series and must be treated as unknown or unavailable. Ignore warm-up for attainment. The burst test deliberately exceeds normal capacity. It requires explicit rejection, exact reconciliation and a successful follow-up instead of applying the healthy-window target to overload.

## Data boundary

No player identifier, payload, vote, ISP, lease, address, node or trace ID becomes a RouterX metric dimension. The private observer's instance identifies its configured scrape target. The platform retains the account-to-participant consent relationship separately from votes until withdrawal or deletion. Anonymous service counters and operational traces do not depend on ISP enrollment. A downstream collector and backup copies require separate operator retention controls. Locked rows or service downtime can delay physical cleanup. The cohort query already excludes old days.

## Native monitoring evidence

[Fleet monitoring](https://github.com/devprogrmer/RouterX/actions/runs/52118815416) retained three approved synthetic series while filtering the unapproved metric, result and player label. The installed service reported the requested memory, task and CPU limits. Five platform alerts, two link alerts and two objective rules loaded. Stale measurement rejection and fresh recovery succeeded without restart. A separate forced Grafana restart failure restored three files and stopped the rollout. Eight panels and twelve PromQL results passed.

[Transport](https://github.com/devprogrmer/RouterX/actions/runs/52118815381) passed signed ISP consent, cohort expiry, link pressure, load, PromQL rules and network regression. The race-instrumented handler used disposable PostgreSQL and a synthetic verified certificate context. The separate native fixture exercised real mTLS. All 256 healthy requests passed, with p50 329.045 µs, p95 386.201 µs and p99 446.342 µs. Under a 32-worker burst, 62 succeeded and 1,986 were refused out of 2,048 in 26.99 ms including recovery. All 21 application series fit within 16 KiB. No player label or test credential appeared. The next request succeeded. [Android](https://github.com/devprogrmer/RouterX/actions/runs/52118815367) and [source assurance](https://github.com/devprogrmer/RouterX/actions/runs/52118815380) also passed. This measures bounded overload on a disposable store, not production throughput.

Verify passed on 7e4e59e with 65 selected and 391 excluded entries. Review the [Transport receipt](skill-evidence/O02-7e4e59e5c3c18f97013845ee83c824c01797b22a-transport-52118815381-64366305081908999657f4be.json) and the [monitoring receipt](skill-evidence/O02-7e4e59e5c3c18f97013845ee83c824c01797b22a-monitoring-52118815416-4ab296866acd338726f5d31f.json).

## Governance

O02 CheckPlan selected 65 of 456 entries. Provider and plugin guidance covered review, planning, testing and verification under the existing single-agent, hosted-only constraints. No new dependencies, external datasets, production services or paid APIs. SQL was read directly. The graph comparison after backup removed only the duplicate source-less max_packet. Partial Gradle and driver-header parsing does not cover those files.

- `graphify` · Validated PurgeTelemetry and the platform ticker in source after confirming the removed duplicate had no source file.
- `routerx-architecture` · Admission lives at monitoring handlers and the observer, with no new work on the forwarding path.
- `routerx-autonomous-workflow` · Handled initial audit, scoped commits, runner inspection and acceptance sequentially.
- `routerx-benchmark-integrity` · Measured 256 healthy requests then a 32-worker burst on the same hosted store and recorded all rejections.
- `routerx-checkpoint` · Refreshed the offline graph before metadata capture at each implementation slice.
- `routerx-context-optimization` · Recorded revision and run numbers without pasting raw CI output into state.
- `routerx-graphify` · Compared old and refreshed node IDs before the checkpoint. Only source-less max_packet disappeared.
- `routerx-latency-optimization` · Reported p50, p95 and p99 for admitted healthy scrapes separately from overload.
- `routerx-low-end-optimization` · Reviewed per-handler limits and enforced observer memory, CPU and task budgets.
- `routerx-network-resource-exhaustion` · Bounded four admission classes and two retention batches. Verified recovery after overload.
- `routerx-network-testing` · Paired Transport network lab regression with native TLS Prometheus qualification.
- `routerx-privacy-engineering` · Restricted label keys and metric names, and tested ambiguous consent and synchronous erasure.
- `routerx-progress-tracking` · Linked O02 independently to Transport and Fleet monitoring evidence.
- `routerx-project-memory` · Preserved existing recovery entries and appended new checkpoint records.
- `routerx-protocol-interoperability` · Kept prior metric names, fixed transport outcomes and authenticated TLS settings.
- `routerx-server-automation` · Used the existing observer playbook with service limits and pinned artifacts.
- `routerx-session-recovery` · Checked f6fe1e8 and six preexisting working-tree modifications.
- `routerx-skill-enforcement` · Kept private classifications in Git metadata and public evidence sanitized.
- `routerx-skill-security` · Classified local hashes separately from provider and plugin guidance, excluding script execution and uploads.
- `routerx-support-diagnostics` · Exposed counts only. Inspected wire output for private fixture text.
- `api-and-interface-design` · Added five optional counters and retained existing scrape metrics and ISP request types.
- `api-security` · Reviewed duplicate-key rejection and authenticated ingress in source and isolated CI.
- `ci-cd-and-automation` · Added mandatory load and consent markers to the control stage before the lab.
- `code-review-and-quality` · Reviewed race, bounds, privacy and backward compatibility in the scoped source diff.
- `constraint-driven-development` · Retained existing Go race, hosted Rust, Android and Windows fixtures.
- `debugging-and-error-recovery` · Backed up the graph before resolving a one-node deduplication discrepancy.
- `documentation-and-adrs` · Recorded reasons for separate withdrawal capacity and time-limited link data.
- `gha-security-review` · Kept read-only hosted workflow and required successful tests before accepting load evidence.
- `github-actions-templates` · Kept pinned checkout and existing contents-read permissions.
- `git-workflow-and-versioning` · Separated the tested telemetry implementation from receipt and register metadata.
- `golang-benchmark` · Preserved span allocation regression and used the same CI job for resource limit tests.
- `golang-concurrency` · Bounded handler work with atomic counters and no new workers in production.
- `golang-context` · Used the existing timed maintenance context and request timeouts for SQL.
- `golang-continuous-integration` · Retained the race suite and required all added telemetry tests to pass.
- `golang-error-handling` · Kept failure reporting to generic maintenance text and aggregate counts.
- `golang-observability` · Kept cleanup deadlines and exported only fixed aggregate trace loss metrics.
- `golang-performance` · Used bounded output and atomic counters, no per-identity metrics map.
- `golang-safety` · Used atomic.Int32 and Uint64 rather than untyped admission state.
- `golang-security` · Enforced independent limits and validated JSON before accepting votes.
- `golang-testing` · Exercised healthy, saturated and recovered handler states against hosted PostgreSQL.
- `incremental-implementation` · Changed only control instrumentation and its hosted evidence.
- `opentelemetry` · Made queue drops and HTTP export failures visible as fixed counters.
- `performance-optimization` · Kept the healthy scrape distribution and overload counts distinct.
- `planning-and-task-breakdown` · Compared I01 cohort controls, existing retention and O02 criteria before changing handlers.
- `secure-code-review` · Inspected SQL, Go and observer config locally. All tests ran in Actions.
- `source-driven-development` · Reviewed pgx and existing Prometheus playbook before implementing retention changes.
- `spec-to-code-compliance` · Mapped existing controls, gaps, change and evidence per O02 criterion.
- `technical-writing` · Used short descriptions with units and explicit limitations.
- `test-driven-development` · Wrote admission and retention coverage against the existing hosted database harness.
- `using-agent-skills` · Repeated O02 discovery and reviewed the matching 456-entry catalog and monitoring skills.
- `routerx-isp-intelligence` · Kept coarse vote bins, minimum cohort requirements and a fresh participant on re-consent.
- `routerx-anti-abuse` · Added independent server-side caps and retained existing authenticated rate limits.
- `golang-database` · Used pgx parameter binding and the existing short-lived cleanup context.
- `postgresql-best-practices` · Compared observed bigint in UTC Unix seconds and used bounded locked row selection.
- `prometheus` · Added scrape success and duration recording rules and evaluated fixture samples.
- `prometheus-label-strategy` · Preserved the validated result dimension and source target identity while blocking user dimensions.
- `promql` · Exercised the new expressions through promtool and checked deployed rules.
- `slo-implementation` · Specified success and latency windows and checked recovery after overload.
- `rate-limiting-abuse-protection` · Used Retry-After with a one-second saturation delay separate from the existing minute throttle.
- `grafana-oss` · Retained provisioning and native Grafana queries on the disposable VM.
- `linux-service-management` · Read the live unit limits for memory, CPU and task count.
- `ansible` · Retained reapply and drift checks for the installed observer.
- `python-testing-patterns` · Checked actual Prometheus series and effective systemd properties.
- `modern-python` · Used existing Python standard library and hosted interpreter without new environment dependencies.
