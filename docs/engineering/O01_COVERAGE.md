# O01 · Control-plane tracing

Candidate [81c1a1d](https://github.com/devprogrmer/RouterX/commit/81c1a1d9d4e19472bc294b1efd752fc625eba1d2). The acceptance baseline is fe46bb8. [L02](L02_AFTER.md) already qualified the Prometheus and Grafana fixtures. [I01](I01_COVERAGE.md) already qualified aggregate network inputs. Neither supplied cross-process trace context. No forwarding loop, route algorithm, trust root or Android CI setting changed.

| Criterion | Before | Change and check |
|---|---|---|
| Distributed trace | Node reports and signed assignments used mTLS without span parents. | [Sync](../../control/internal/syncer/sync_linux.go) carries W3C traceparent across gRPC. [TestTLSDistribution](../../control/internal/syncer/sync_linux_test.go) checks the client, controller, fleet reconciliation and relay assignment events, parent IDs and common trace ID from decoded OTLP. |
| Relay grant | Relay credential checks and the signed proof had no trace correlation. | [Supervisor request](../../control/internal/delivery/pull.go) injects context on grant fetch. [Delivery](../../control/internal/platform/delivery.go) consumes it after checking the relay identity. Usage and credential contents never become attributes. |
| Native booking | The two native clients parsed replies independently. | The platform creates a fresh root for each Windows booking or Android start. Sampled replies carry a no-store response header. [Shared parser](../../src/observation.rs) stores a typed local receipt after [Windows](../../windows/service/src/bridge/booking.rs) and [Android](../../android/native/src/managed.rs) control replies. The shared test exercises both event types, duplicates, size limits, malformed IDs and contention. |
| Privacy | No trace-specific boundary. | [TestPrivateIngress](../../control/internal/observe/trace_test.go) supplies a sensitive marker in headers, URL, body and failure text and checks the wire bytes. A public parent cannot control a trace. No raw parameters, errors, payload, account, machine, OS or device attributes enter the projection. |
| Sampling and loss | No trace sampler or loss accounting. | [Private SDK](../../control/internal/observe/trace.go) uses parent-based head sampling. The boundary test covers zero and full sampling. A separate 1,000-root trial exercises 50% sampling, inherited flags and accounting under HTTP 503. Stall coverage requires nonzero drops and submission of 2,048 operations in under one second under the race detector. |
| Overhead | No tracing baseline. | [Transport](../../.github/workflows/transport.yml) runs three repetitions per mode with allocation counts. Benchmarks cover span start and finish with an unavailable collector. They cannot establish production latency, physical battery cost or end-to-end export throughput. |

## Operations and limits

Tracing is off by default. A trusted service operator may set `ROUTERX_TRACE_PERCENT` to an integer from 1 through 100. Use a protected, host-local OTLP/HTTP collector on loopback port 4318 with the standard `/v1/traces` endpoint. The [hosted module review](https://github.com/devprogrmer/RouterX/actions/runs/52113762594) resolved Go SDK 1.48.0 and OTLP 1.12.0. No external collector, custom resource detector, proxy, redirect, application retry or disk spool is configured.

One sender per enabled process accepts up to 128 waiting snapshots and 32 spans per batch. A full queue discards new spans. The sender flushes every 100 ms or on a full batch, limits response headers to 4 KiB and bounds a request to 200 ms. Shutdown waits up to one second. A forced exit can lose pending spans. A native receipt is process-local, can be consumed once within 30 seconds, and is overwritten on the next recorded response. Expiry is checked on access. There is no timer, durable storage or client export.

## Evidence scope

[Initial Transport](https://github.com/devprogrmer/RouterX/actions/runs/52114744790) completed its Go stage before the native follow-up superseded it. The superseded Transport and Android runs are excluded from acceptance. [WireGuard](https://github.com/devprogrmer/RouterX/actions/runs/52114744646) passed on efa9f94. The follow-up retained its protocol and key handling.

## Hosted workload comparison

[Paired benchmark](https://github.com/devprogrmer/RouterX/actions/runs/52115318401) on 81c1a1d used the established 423c86d reference. For 120,000 authenticated one-core loopback exchanges the median run summaries were as follows.

| Metric | Reference | Candidate |
|---|---:|---:|
| Echo p50 / p95 / p99, µs | 33.964 / 47.450 / 62.490 | 34.147 / 47.720 / 62.914 |
| CPU µs per exchange | 18.125 | 18.250 |
| Peak RSS, KiB | 8,376 | 8,154 |
| RSS growth, KiB | 0 | 0 |
| Lost packets | 0 | 0 |
| Rebind p99, µs | 628.610 | 689.435 |
| Economy 64-byte frame p99, ns | 971 | 927 |

All paired gates passed. The reference predates fe46bb8. These differences include runner variation and other changes since that reference. The packet benchmark excludes the OTLP sender.

## Trace measurements

[Transport 52115318299](https://github.com/devprogrmer/RouterX/actions/runs/52115318299) passed control race checks, fuzzing, shared native receipt tests and the network lab. Four correlated spans carried four structured events over mTLS. With a stalled collector the race-instrumented test submitted 2,048 operations in 14.85 ms, discarding 1,920 at the queue boundary. With HTTP 503 and 50% sampling, 518 of 1,000 roots and their children were sampled. All 1,036 export failures were counted with zero queue drops in that trial.

| Control operation | Median ns/op (range) | Bytes/op | Allocations/op |
|---|---:|---:|---:|
| Disabled | 2.698 (2.638–2.730) | 0 | 0 |
| Enabled, unsampled | 179.6 (178.0–185.6) | 168 | 3 |
| Sampled | 1,010 (1,006–1,019) | 1,428–1,433 | 9 |

The timing fixture measures the span start and finish pair under sustained submission with a closed local receiver. It includes asynchronous work and drops. Do not extrapolate these figures to a per-packet cost. [Windows service](https://github.com/devprogrmer/RouterX/actions/runs/52115318268) and [source assurance](https://github.com/devprogrmer/RouterX/actions/runs/52115318251) passed on the same revision.

[Android](https://github.com/devprogrmer/RouterX/actions/runs/52115318312) passed all 12 jobs including API 29–35 migration and IPv4, IPv6 and dual-stack qualification. [Desktop](https://github.com/devprogrmer/RouterX/actions/runs/52115318302) passed installation and timing checks. These regressions exercise the native builds. Receipt parsing and sampled response generation were tested separately. Physical devices, production traffic, external collectors and operator access controls are outside this fixture.

Verify passed on 81c1a1d. The [sanitized receipt](skill-evidence/O01-81c1a1d9d4e19472bc294b1efd752fc625eba1d2-transport-52115318299-c35488ea295d261e82d6d95b.json) records 70 selected entries and 386 excluded. Hosted results and direct review establish acceptance separately.

## Governance

CheckPlan covered 55 of 456 entries initially and 70 after adding native Rust. The two Graphify installations share a name. The provider and plugin review also covered planning, test strategy, verification and debugging. Only single-agent, offline graph navigation and hosted disposable validation apply. No external service, install, subagent, production deployment or real-player data. Graphify's missing SQL parser and partial inventory.gradle and stage.h parses are outside the changed sources. Git and direct inspection govern coverage.

- `graphify` · Confirmed the Sync and Apply call chain in sync_linux.go and actual TLSDistribution fixture, with SQL read directly.
- `routerx-android-battery` · Receipt recorded on the existing response, no wakeup, polling or new radio transfer.
- `routerx-android-networking` · Native mobile receipt uses managed TLS headers and no new JNI or socket interface.
- `routerx-architecture` · Kept SDK in Go and dependency-free local correlation in native control responses.
- `routerx-autonomous-workflow` · Handled initial audit, scoped commits, runner inspection and acceptance sequentially.
- `routerx-benchmark-integrity` · Compared three repetitions per mode in one hosted Go benchmark invocation.
- `routerx-checkpoint` · Refreshed the offline graph before metadata capture at each implementation slice.
- `routerx-context-optimization` · Recorded revision and run numbers without pasting raw CI output into state.
- `routerx-cross-platform-testing` · Tracked separate Android and Windows results alongside shared parser coverage.
- `routerx-graphify` · Rebuilt offline and matched native observation and Go trace sources with Git.
- `routerx-latency-optimization` · Control-span baseline, unsampled and sampled operation measurements kept separate from packet RTT.
- `routerx-low-end-optimization` · Used benchmem and reviewed single-worker and single-slot storage limits. Physical low-end measurements remain external.
- `routerx-network-resource-exhaustion` · Checked nonblocking admission, one sender, bounded shutdown and stalled collector drops.
- `routerx-network-testing` · Kept the Transport lab regression independent from the mTLS control receiver.
- `routerx-privacy-engineering` · Allowlisted operation and outcome, rejected public parent override and checked sensitive marker exclusion.
- `routerx-progress-tracking` · O01 mapped to exact Transport revision and companion CI results.
- `routerx-project-memory` · Preserved existing recovery entries and appended new checkpoint records.
- `routerx-protocol-interoperability` · Used W3C version 00 metadata and standard OTLP without editing signed frames or existing protobuf fields.
- `routerx-server-automation` · Retained the native Ansible regression and existing role boundaries. No new provisioned service.
- `routerx-session-recovery` · Compared HEAD and remote at fe46bb8 and preserved existing changes in six paths.
- `routerx-skill-enforcement` · Kept private classifications in Git metadata and public evidence sanitized.
- `routerx-skill-security` · Classified local hashes separately from provider and plugin guidance, excluding script execution and uploads.
- `routerx-support-diagnostics` · Fixed event names exclude arbitrary errors, device IDs and authorization.
- `routerx-windows-networking` · Receipt stays in service response parsing, no driver or IPC change.
- `android-performance-observability` · Used existing Android pipeline with no cache or runner changes. No device performance inference from Go.
- `api-and-interface-design` · Traceparent is optional and cannot change grant or assignment validation.
- `api-security` · Inspected handler and TLS boundaries as text. Used disposable hosted checks.
- `ci-cd-and-automation` · Trace assertions run in control checks before browser and network lab stages.
- `code-review-and-quality` · Reviewed race, bounds, privacy and backward compatibility in the scoped source diff.
- `constraint-driven-development` · Retained existing Go race, hosted Rust, Android and Windows fixtures.
- `debugging-and-error-recovery` · Recorded the superseded run separately from acceptance evidence.
- `documentation-and-adrs` · Documented choice of local bounded OTLP export and receipt lifetime.
- `gha-security-review` · Reviewed push filters, hosted runner, read-only permissions and pinned action SHAs.
- `github-actions-templates` · Dependency resolution uses contents read and no persisted checkout credentials.
- `git-workflow-and-versioning` · Separated dependency, instrumentation and native correlation commits.
- `golang-benchmark` · Reported per-operation allocations for disabled, unsampled and sampled spans.
- `golang-concurrency` · One ticker, one worker and nonblocking bounded queue under saturation.
- `golang-context` · Preserved incoming deadlines and carried span parent through the RPC and reconciliation.
- `golang-continuous-integration` · Kept whole-module race checks and added mandatory trace markers.
- `golang-dependency-management` · Reviewed and committed hosted module checksums and retained readonly build.
- `golang-error-handling` · Reduced failures to fixed status and excluded raw collector replies.
- `golang-grpc` · Preserved existing gRPC status, mTLS and five-second timeout with optional metadata.
- `golang-observability` · Verified four spans share a trace ID across a real mTLS call.
- `golang-performance` · Used fixed queue and batch limits and measured allocation overhead under all sampling modes.
- `golang-safety` · Used concrete operation enum, typed atomic pointer and typed channel.
- `golang-security` · Only authenticated internal requests supply parents. Public booking starts a new trace.
- `golang-testing` · Added sampling, error, privacy, missing parent, overload and real RPC checks.
- `incremental-implementation` · Changed only control instrumentation and its hosted evidence.
- `opentelemetry` · Used Go SDK trace context and protobuf trace service requests to loopback.
- `performance-optimization` · Reported measured span overhead without inferring gameplay improvement.
- `planning-and-task-breakdown` · Compared original O01 criteria against platform, node, delivery and native control surfaces.
- `rust-concurrency` · Used a single static mutex with try_lock and a contention test.
- `rust-error-handling` · Parser uses Option propagation, leaving booking results independent.
- `rust-mastery` · Parsed header lines using borrowed split and filter_map without collecting them.
- `rust-memory-optimization` · Used fixed arrays for trace and parent IDs.
- `rust-networking` · Kept current Rust TLS streams and timeouts with no new sockets.
- `rust-observability` · Receipt holds a typed event, trace and parent only.
- `rust-ownership` · Copied only validated fixed-size arrays from temporary borrowed headers.
- `rust-performance` · Retained optimized frame regression and no new forwarding instrumentation.
- `rust-review` · Reviewed parser lifetime, error handling and lock contention directly with no delegation.
- `rust-security` · Invalid headers produce no receipt or raw error.
- `rust-testing` · bounded_control_receipt covers missing, malformed, duplicate, busy and one-shot cases.
- `secure-code-review` · Performed static review locally and isolated runtime assertions on hosted runners.
- `source-driven-development` · Checked go.mod and native manifests and used hosted SDK resolution.
- `spec-to-code-compliance` · Compared each O01 criterion with source and hosted evidence in coverage matrix.
- `technical-writing` · Used short descriptions with units and explicit limitations.
- `test-driven-development` · Authored Go boundary and pressure tests before sender and ran with hosted race detection.
- `testing-setup` · Preserved existing Android workflow and used shared Rust test for the receipt parser.
- `using-agent-skills` · Repeated discovery and CheckPlan for native scope.
