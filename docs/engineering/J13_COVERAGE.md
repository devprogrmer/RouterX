# J13 · AUTO2 qualification

## Verified at 44461fe

[Transport 51982965308](https://github.com/devprogrmer/RouterX/actions/runs/51982965308/job/160723561404) ran the Go suite with race detection on 44461fe8b876e722417e6671cd94d515cac15040. The workflow explicitly requires TestAutoQualification to pass. The syncer package passed in 31.282 s. The table maps [PLAN-AUTO item 2](../../tasks/tunnel-preflight.md) to [the hosted fixture](../../control/internal/syncer/auto_linux_test.go).

| AUTO2 criterion | Observed behavior |
|---|---|
| Schedule bounded work after enrollment or change | One report was insufficient. The second eligible Sync started work before Connect. Repeating the report shared the trial. A new policy revision and restored offers each triggered fresh work. The 33rd registration was refused. |
| Coalesce by pair and generation without probing the fleet | Connect looked up one directed key among 32 registrations. All 12 simultaneous Windows and Android requests joined one trial with 128 returns. Generation 8 required both nodes to report again and produced an uncached revision 2 result. |
| Reuse only fresh server evidence | A cache hit produced the 13th independent echo. After the actual validity deadline two waiters shared a new trial. The first departure left both invitations live. The second cancelled the refresh. |
| Limit retries and retire abandoned work | A failed trial drew 20 immediate refusals without another start. Withdrawing the owner during attempt seven drained active participants, jobs, sockets and invitations. |
| Enforce T04 eligibility and check the client independently | Missing Android primary proof, version mismatch, changed game, absent offers, unknown platform, changed peer and incompatible delivery were refused. Corrupt echo failed even on fresh pair evidence. |
| Fail closed on unavailable authority | Pausing the PostgreSQL head returned ErrUnavailable without a client probe. A changed head and withdrawn registration also returned no qualification. |

The loopback pair p95 was 40 µs. The cache-hit client RTT was 104 µs. Neither measures real gameplay improvement. TestAutoDatagramBoundary checks short, long, doubled and exact frames. The native UDP and fabric comparison jobs passed. The skipped diagnostic and unsigned packaging steps supply no acceptance evidence.

[Android 51982965281](https://github.com/devprogrmer/RouterX/actions/runs/51982965281) passed as regression evidence. [Register 51982965328](https://github.com/devprogrmer/RouterX/actions/runs/51982965328) checked the pre-acceptance ledger. Only Transport is required for J13. CheckPlan and Verify passed with the recovered catalog fingerprint. The sanitized receipt binds the tested revision, run and test path. R01 and T04 are verified. J14 remains unopened.

Baseline 4372739, register 51979603985. PLAN-AUTO requires F02 and T04. The J13 P02 row requires a Transport run and its receipt.

| Before | After |
|---|---|
| F02 discovery publishes enrolled topology. Sync checks mTLS, authority, adjacency and role offers. | Observe only authorized ordinary syncs for provisioned workloads. Invalidate changed generations, leaves, offers and policy. |
| J04–J07 match roles, admit one-use PAIR jobs and verify directional delivery and measured windows. | Share work and fresh results while keeping resource ownership, bounded retries and cancellation. |
| J08 reports belong to individual operators. J09–J11 cover single-spend activation, failover and isolated qualification. | Reuse verification code without replaying jobs, sharing credentials or granting activation. |
| J12 initiates native Auto. T04 eaa2a8a checks signed client modes and bounded fallback. | Intersect one approved path with client eligibility, independently confirm its client leg, handle expiry and unavailable authority. |

No player-selected endpoints, ranking, activation, production deployment or J14 work.

## Authority and scope

The [register](REMAINING_WORK.md) retains the original results. F02 at 8efa7a2 (50301956926) supplied discovery. J04–J07 established inventory, opt-in admission, the comparison frames and the measurement gate. J08–J11 established the operator, activation, recovery and impairment boundaries. J12 at aab3ae8 (Windows 51969403724 and Android 51969403681) owns initiation. [T04](T04_COVERAGE.md) remains the native selector.

AUTO2 runs inside the enrolled Go controller at the same trusted provisioning boundary as [PAIR6](J09_COVERAGE.md). The controller creates Auto only with an enrollment database. Provisioning registers approved directed workloads through Watch, supplies the game authority and authenticated adapter, advances the revision on material changes and cancels the owner on withdrawal. An empty inventory does nothing. Both nodes must make an authorized ordinary Sync for the same signed generation with compatible roles. Their invitations then use separate live opt-in sessions. No automatic invitation comes from a player or an operator report.

The qualified scope is the controller contract. The hosted adapter connects ephemeral loopback endpoints. No fleet dispatcher, production provisioning, native UI or booking change is deployed here. Actual native consent, approved build, network budget and fallback decision remain upstream. The authenticated admission caller supplies that T04 choice to Connect. The server independently checks platform support, exact version, game, signed proof, peer and delivery type. Android TLS requires the primary TCP proof for the same game and expiry. A fresh client echo must match the selected profile, player certificate and current ingress. Only server measurements may be shared. No success here establishes a gameplay benefit or permits forwarding.

## Bounds and invalidation

| Resource | Enforced behavior |
|---|---|
| Provisioned paths and clients | At most 32 registered workloads and 32 concurrent Connect calls. A connect looks up one key. Only Sync considers other registrations involving the reporting node. |
| Work | One trial per directed workload, generation and policy. Four active disjoint pairs maximum. Job starts spaced by at least 100 ms. Existing BeginPair still applies its own limits. |
| Evidence | Two live leaves, signed snapshot digest, generation, profile, family and revision. Recheck locked head and both enrollments before and after the client echo. A pause, change, withdrawal, mismatch or expired proof fails closed. |
| Time | 15 s including queueing, 10 s maximum measured window age, two-second client echo bounded by proof and evidence expiry. Failed requests back off for 1, 2, 4 and at most 8 seconds. Demand can refresh expired evidence. No idle polling or endless retries. |
| Cost | 64 KiB maximum pair allowance. Reserve 12 KiB for setup, debit eight 128-byte compatibility frames and pre-debit the remainder for 128 echo rounds. Check cumulative wire counts, capacity, measured tail and low-data policy. No synthetic scores are accepted from the caller. |
| Cleanup | The background trial belongs to provisioning. A demand refresh belongs to its remaining waiters. Cancel the last owner, close test sockets, join invitations and retire the job. Cancellation never touches existing game sessions or the PAIR activation slot. Restart discards the cache. |

## Evidence and exclusions

At 45cf7c7 the Go race step in Transport 51981860286 passed. The tighter revision uses the PAIR setup allowance, separate player and enrolled peer identities, negotiated role checks, datagram boundaries and two-waiter cancellation. The push superseded that Transport run and Android 51981860238. Neither counts as acceptance. Source assurance 51981860206 and register 51981860167 passed at the first revision. The hosted Go formatter output for the four new Go files was reused before tightening the checks.

Offline Graphify indexed BeginPair, compareTrial, checkPair, autoMeasure, clientEcho and TestAutoQualification. Reviewed callers, contracts and tests directly. The missing SQL parser leaves control/internal/platform/001.sql and 002.sql pending. android/inventory.gradle and windows/driver/stage.h retain partial parser coverage. Use direct inspection for these files until parsers are available. No local compilation, tests, scans, new dependencies, third-party scripts, paid services or deployment.

## Selected skills

CheckPlan and Verify passed for 109 of 456 entries, 108 distinct names including two Graphify installations. The separate system, provider and plugin review found no other compatible controller task. Hosted tools and repository contracts take precedence over local build, external scanner and delegated workflows.

api-and-interface-design, api-security, architecture-decision-records, audit-context-building, auth-implementation-patterns, bash-defensive-patterns, ci-cd-and-automation, code-review-and-quality, code-simplification, code-simplifier, constraint-driven-development, context-engineering, coverage-analysis, debugging-and-error-recovery, debugging-strategies, dependency-scanning, differential-review, documentation-and-adrs, doubt-driven-development, e2e-testing-patterns, find-bugs, gha-security-review, git-workflow-and-versioning, golang-benchmark, golang-concurrency, golang-context, golang-continuous-integration, golang-database, golang-error-handling, golang-grpc, golang-lint, golang-observability, golang-performance, golang-project-layout, golang-safety, golang-security, golang-testing, golang-troubleshooting, graphify, incremental-implementation, license-auditor, mtls-configuration, network-performance, network-troubleshooting, pipeline-security, planning-and-task-breakdown, postgresql-best-practices, property-based-testing, protobuf, rate-limiting-abuse-protection, rust-networking, rust-review, rust-security, secret-serialization, secrets-management, secure-code-review, security-and-hardening, security-model, security-requirement-extraction, security-review, sharp-edges, skill-scanner, source-driven-development, spec-driven-development, spec-to-code-compliance, supply-chain-risk-auditor, technical-writing, test-driven-development, testing-setup, threat-mitigation-mapping, threat-modeling, using-agent-skills, zero-trust-assessment

routerx-android-networking, routerx-anti-abuse, routerx-anti-ddos, routerx-architecture, routerx-autonomous-workflow, routerx-benchmark-integrity, routerx-checkpoint, routerx-context-optimization, routerx-disaster-recovery, routerx-game-detection, routerx-global-routing, routerx-graphify, routerx-latency-optimization, routerx-low-end-optimization, routerx-multipath, routerx-network-leak-prevention, routerx-network-resource-exhaustion, routerx-network-testing, routerx-packet-analysis, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-protocol-engine, routerx-protocol-interoperability, routerx-quic-engineering, routerx-release-regression, routerx-server-automation, routerx-session-recovery, routerx-skill-enforcement, routerx-skill-security, routerx-smart-routing, routerx-subscription-security, routerx-support-diagnostics, routerx-tunnel-fabric, routerx-windows-networking
