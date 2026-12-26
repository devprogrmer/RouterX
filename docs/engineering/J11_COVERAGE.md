# J11 · PAIR8 qualification

Baseline 37b853d. P02 requires Transport and WireGuard on one tested revision. No release, live path, player selection or J12 work.

| Boundary | Before | Qualification target |
|---|---|---|
| Families | J04 matched offers, J06 exercised IPv4 only | Signed IPv4, IPv6 and both choices on dual stack for WireGuard, QUIC DATAGRAM and TLS |
| Delivery | J06 simulated missing return and replay | Drop real UDP after authentication, prove stream independence, exclude streams for datagrams and leave recommendation empty |
| Impairments | V01 compared Rust forwarding policies, J07 used synthetic samples | Enrolled WireGuard with asymmetric loss, jitter, duplicate, reordered frames, mismatched MTU, translated source and recovery |
| Authority | J05 expiry, J06 wrong TLS leaf, J07 decision rejection | Reuse negative tests, check wrong WireGuard key and exhausted job followed by fresh admission |
| Resources | J09 and J10 checked controller teardown | Check leases, listeners, namespaces, routes, firewall and WG interfaces after each row |

## Protocol fixed before execution

PAIR8 v1 uses Ubuntu 24.04, Go 1.27.5 race build, ephemeral keys and loopback-only outer namespaces. No default route. Compare a single attempt and one bounded retry on one signed link. Repeat twice in reversed order with seeds 811 and 812. Each row warms the handshake with one byte then sends 128 numbered 128-byte requests with matching replies. Eight first replies are lost. Require 120 baseline and 128 recovered RTTs, floor 100. Include timeouts and validation in elapsed goodput and successful retry latency. Stop on any unexpected outcome. Limit each job to 12 seconds and 65536 reserved bytes including 12288 setup for measurements, 192 per measurement send and 1024 for the final compatibility frames. No production policy inference.

## Hosted results on 135635d3903af1e64e81217b07e1f960ecbe4e33

[WireGuard 51955788023, peers 160637699132](https://github.com/devprogrmer/RouterX/actions/runs/51955788023/job/160637699132) passed on Linux 7.0.0-1018-aws, Go 1.27.5 linux/amd64, wireguard-tools 1.0.20210914 and nftables 1.0.9.

| Seed | Single-link policy | Returned / 128 | Attempts | Elapsed ms | RTT p50 / p95 / p99 ms | CPU ms | Peak KiB | Goodput bit/s | WG TX / excess B |
|---|---|---:|---:|---:|---|---:|---:|---:|---:|
| 811 | Single attempt | 120 | 128 | 2640.775 | 14.308 / 16.197 / 16.339 | 1591.267 | 73724 | 93064 | 49152 / 18432 |
| 811 | One retry | 128 | 136 | 2755.984 | 14.392 / 130.458 / 131.092 | 1684.504 | 74596 | 95118 | 52224 / 19456 |
| 812 | One retry | 128 | 136 | 2752.422 | 14.707 / 126.034 / 127.070 | 1689.238 | 75264 | 95241 | 52224 / 19456 |
| 812 | Single attempt | 120 | 128 | 2632.488 | 14.406 / 16.397 / 16.787 | 1576.060 | 75772 | 93357 | 49152 / 18432 |

Eight first replies timed out per row. Retry recovered all eight per seed and added 3,072 transmitted bytes per run (+6.25%). Excess over useful bytes was 60% single and 59.375% with retry because the latter delivered more useful data. The 100 ms timeout explains much of the higher p95. The baseline percentiles omit eight misses. This two-repeat synthetic result cannot establish an improvement in game latency or justify enabling retries.

### After qualification

| Case | Observed outcome |
|---|---|
| IPv4-only, IPv6-only, dual IPv4 and dual IPv6 | All three version-1 carriers exchanged four frames each way in each configuration. Only the data underlay varied. |
| UDP unavailable after positive offers and authentication | WireGuard and QUIC both timed out with zero delivered. TLS passed both directions for streams. The failure does not identify a real-world filtering cause. |
| Asymmetry, jitter and ordering | All forward requests arrived, with eight controlled return losses per measurement and 0–3 ms of injected delay. The separate replay trace counted four unique frames and one duplicate. |
| MTU mismatch | 1280 versus 1400 interface MTU. A 1280-byte UDP payload with DF failed with EMSGSIZE. Smaller messages passed both ways. |
| NAT | Fresh outer namespace with source address and port translation. The responding WireGuard peer saw the translated endpoint and both directions passed. This covers one SNAT mapping, without a general traversal claim. |
| Identity | A substituted WireGuard private key produced no authenticated exchange. Both certificate-based adapters rejected the wrong enrolled peer. |
| Resource saturation and cleanup | Full byte reservation denied another byte and overlapping admission. Cancellation released the slot and the next job delivered. All 43 per-mode cleanup checks passed across 33 IPv4 cases, nine additional family cases and one NAT case. Existing crash, cancel and controller-stop checks remained enabled. |

## What the fixture measures

- [Enrolled test](../../control/internal/syncer/interop_linux_test.go) uses the PAIR3 controller and signed targets. Each family row opens two enrolled Sync sessions. IPv6-only describes the pair underlay. The test controller still uses 127.0.0.1 and WireGuard carries the existing private IPv4 overlay. Dual stack selects each family explicitly, with no automatic migration claim.
- [Measurement code](../../control/internal/syncer/qualification_linux_test.go) sends identical 128-byte frames through both kernel interfaces. Sequence numbers start at zero. The responder waits (seed + 7 × seq) mod 4 milliseconds. When (seed + seq) mod 16 is zero, a marker on the first reply triggers a receiver-side nftables drop after decryption. All other replies must arrive intact. Duplicate and reorder testing uses a separate 2, 0, 2, 3, 1 sequence through the real link and production receiver accounting.
- The 100 ms deadline applies to each read. A retry sends another request only after the expected lost reply. Each successful logical RTT includes the authorization checks, delay and any retry. Nearest-rank percentiles omit final misses. Elapsed time includes the misses. The 128-attempt qualification comparison is separate from the J07 ranking window. No retry policy was installed.
- Goodput counts both directions of completed exchanges only, in bits per elapsed second. Excess bytes equal both peers’ WireGuard TX deltas minus useful bytes. They include failed exchanges and retry cost but exclude outer IP/UDP headers, handshake, setup, control traffic and the closing compatibility check. Process CPU is user plus system time for the race-enabled test process. Peak RSS is its cumulative high-water mark, not per-link allocation. Neither includes separate database processes or all kernel costs.
- The [workflow](../../.github/workflows/wireguard.yml) gives each isolated stack 120 seconds within a ten-minute job. Handshake warmup has a two-second receive deadline. The four-frame check allows one second per direction. Each mode compares the before/after route tables, listeners, namespaces, WireGuard interfaces and nftables table list and requires zero pair jobs. The enclosing controller must also return to its original snapshot. Namespace destruction removes conntrack state. These checks do not establish physical ISP behavior or production capacity.

## Evidence controls

The first attempt at 10828a4 failed [WireGuard 51955152401](https://github.com/devprogrmer/RouterX/actions/runs/51955152401). OUTPUT rejection surfaced as EPERM in QUIC. The fix places silent loss on INPUT and retains the required timeout. Transport 51955152411 is superseded. No samples from this attempt enter the comparison.

The private CheckPlan covered 456 entries, including two Graphify locations, with 96 selected and 360 excluded. Provider and plugin metadata was reviewed separately, including equivalent review, debugging, test strategy and verification guidance. Followed single-agent inspection, offline Graphify and free hosted tests. Excluded live diagnostics, local scans or runs, installation, paid services and delegation. Graphify resolved the qualification code. SQL migrations 001 and 002 remain pending parser support, with partial parsing of Android inventory and Windows stage.h. Checked affected sources directly. No product implementation or dependency change.

## Transport and acceptance

[Transport 51955788097](https://github.com/devprogrmer/RouterX/actions/runs/51955788097/job/160637795270) passed all three jobs. [TestPairQualification](../../control/internal/syncer/decision_linux_test.go) feeds the same zero-delivery outcome into the frozen decision policy as a separate synthetic test. Both datagram candidates reported missing forward delivery. TLS reported incompatible workload. No row received a cost, the decision was inconclusive and the recommendation stayed empty. A healthy WireGuard trial restored eligibility. No replacement was installed.

The same race suite required TestPairAuthorization, TestPairSlots and TestPairDecisionGates. They cover expired jobs, revocation, exhaustion of four concurrent slots, wrong identities, stale evidence and insufficient samples. The fabric tests also reject expired signed sets and plans. PAIR6 and PAIR7 remained mandatory. J04–J10 and V01–V06 retain their original evidence. No unrelated platform requalification is claimed. The superseded Transport run was cancelled by workflow concurrency.

J11 meets both required suites at one revision. AUTO1 still requires D01 under [release_scope.py](../../tools/release_scope.py). W03 is verified. J12 remains unstarted. No live infrastructure or release authorization.

## Selected skills

CheckPlan and Verify passed. Sanitized receipts for [transport](skill-evidence/J11-135635d3903af1e64e81217b07e1f960ecbe4e33-transport-51955788097-298ce2962a8543094352954e.json) and [wireguard](skill-evidence/J11-135635d3903af1e64e81217b07e1f960ecbe4e33-wireguard-51955788023-d83a4e8434042f378fef75c0.json) list all 96 selections. Graphify was present twice.

api-and-interface-design, api-security, audit-context-building, auth-implementation-patterns, bash-defensive-patterns, ci-cd-and-automation, code-review-and-quality, code-simplification, code-simplifier, constraint-driven-development, context-engineering, coverage-analysis, debugging-and-error-recovery, debugging-strategies, differential-review, documentation-and-adrs, doubt-driven-development, find-bugs, firewall-review, gha-security-review, git-workflow-and-versioning, golang-benchmark, golang-concurrency, golang-context, golang-continuous-integration, golang-database, golang-error-handling, golang-grpc, golang-lint, golang-observability, golang-performance, golang-project-layout, golang-safety, golang-security, golang-testing, golang-troubleshooting, graphify, incremental-implementation, linux-firewall-ssl, linux-network-admin, mtls-configuration, network-performance, network-troubleshooting, performance-optimization, performance-profiler, pipeline-security, planning-and-task-breakdown, postgresql-best-practices, property-based-testing, rate-limiting-abuse-protection, routerx-anti-abuse, routerx-architecture, routerx-autonomous-workflow, routerx-benchmark-integrity, routerx-checkpoint, routerx-context-optimization, routerx-disaster-recovery, routerx-global-routing, routerx-graphify, routerx-latency-optimization, routerx-multipath, routerx-network-leak-prevention, routerx-network-resource-exhaustion, routerx-network-testing, routerx-packet-analysis, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-protocol-engine, routerx-protocol-interoperability, routerx-quic-engineering, routerx-release-regression, routerx-session-recovery, routerx-skill-enforcement, routerx-skill-security, routerx-smart-routing, routerx-tunnel-fabric, secret-serialization, secrets-management, secure-code-review, security-and-hardening, security-model, security-requirement-extraction, security-review, sharp-edges, shellcheck-configuration, source-driven-development, spec-driven-development, spec-to-code-compliance, technical-writing, test-driven-development, threat-mitigation-mapping, threat-modeling, using-agent-skills, zero-trust-assessment.
