# V05 performance qualification

## Audit and measurement plan

Start at 423c86dbc134f0d88c9df69af6d872063f6ec105. The owner approved the hosted ceilings before the runs. Compare all attempts and preserve existing gates. Do not select the best run. Hosted limits are engineering checks only.

| Boundary | Prior evidence | New qualification |
| --- | --- | --- |
| Desktop | Desktop 51799015881 at 404804e against 7826f00. Six warm medians 676.5 → 676 ms, four fresh 1093 → 1067.5 ms. All below 3000 ms. Earlier WebView2 stalls remain documented in BUGS. | Keep desktop/startup.ps1 unchanged. Alternate order after one warm-up per version. Require all measured offline renderer readiness samples under 3000 ms for V05. |
| Android | API 35 x86_64 emulator 51799019990 checks 35 s quiet periods, Data saver, Doze, reconnect and cleanup. No release launch series. | Disposable locally signed release variant on the hosted emulator only. One warm-up followed by six forced process starts. Every measured TotalTime under 3000 ms. Record memory, CPU and idle activity as proxies only. |
| FEC | 51789561915 attempt 1 failed the economy-64 p50 gate by 1 ns. Attempt 2 at b5fcb9d gave 631 ns vs 551 ns historical economy-64, 791 vs 691 ns diverse-64. The comparator includes validation and replay. | Preserve nine paired runs and all existing tolerances against a90c485. Add the same matrix against 423c86d. Change only redundant decoder work. Do not infer a CPU cause from timing alone. |
| Network | 51801896808 at 1e655f7 repeated V01 direct/single/dual 56/56/80 of 80, V02 587/587 replies, worst service gap 162.4 ms, primary restoration 2114.4 ms, six withdrawals and seven namespace removals. V04 checked TLS denial. | Add a pinned signed QUIC relay comparison. Keep the existing impairment, failover, isolation and cleanup suites. Do not apply a loopback budget to impaired traffic. |

## Fixed protocol and stopping rules

One standard Ubuntu 24.04 x64 runner, same Rust toolchain, locked optimized binaries and identical driver source on both revisions. Pin both peers and origin to the same single allowed CPU for a constrained run. Four pairs, reversing order each pair. A fresh lab identity and relay per sample. Twenty fresh connections per sample with one exact payload through the game and a socket rebind per connection. Setup includes the first authenticated reply. Rebind includes the first reply from the unchanged game mapping. One additional connection warms 2,000 exchanges, then 120,000 sequential echoes cycling 64, 256 and 1148 bytes with sequence checks and a 1 ms requested pause every 20 packets. This is a sustained paced workload, not saturation throughput.

Measure monotonic nearest-rank p50/p95/p99 per series, report medians across all four runs. Report relay CPU per exchange, resident high water, growth from warm-up, file descriptors, idle CPU, UDP bytes including QUIC but excluding IP/UDP headers, and socket cleanup. Zero missing, duplicate or wrong replies. Each run must stay at or below 1000 ms setup and rebind p95, 20 ms echo p99, 64 MiB peak relay RSS, 8 MiB positive growth and 250 µs relay CPU per exchange. Verify all sockets return to baseline. Timeouts fail. Preserve failed samples and diagnostics. No adaptive early success or replacement samples.

For paired VM noise, flag a regression if the candidate median exceeds both the relative and additive allowances. Setup and rebind p95 allow 35% and 2 ms, echo p99 50% and 1 ms, CPU 25% and 10 µs, peak RSS 30% and 1024 KiB, transfer 5% and 1 byte per exchange. Absolute limits always apply. Frame checks retain tools/compare_frames.py unchanged, including all 12 cases, 10,000 groups per case, fixed seed 0x726f7574, warm-ups, delivery counts, byte totals and 35% repair cap.

Physical Windows 10/11, Android OEM/arm64, actual battery drain, radio power, minimum reference hardware, thermal behavior and ISP performance require E02, E03 and E05. No public latency or power claims.

## Attempts and diagnosis

At 2a3149c, validating before slicing and checking for parity before counting shards passed historical run 51805227546. Economy 64 p50 was 531 → 581 ns and diverse 671 → 721 ns. CPU was 130 → 140 ms, peak 2724 → 2724 KiB. At f9f5343 the same product failed 51805680058 against a90c485. Economy and shared 64 p50 were 832 and 831 against 826 ns and shared 256 p95 was 1342 against 1339 ns. The independent job against 423c86d passed on that run. Economy 64 was 601 → 581 ns and diverse 751 → 731 ns, CPU 150 → 140 ms. Signed echo candidate p99 was 58.118 µs with 21.542 µs relay CPU per exchange. That run remains a failure overall.

Small frames pay fixed costs on every admitted frame and replay. Consume the owned Bytes header in place and reserve receiver output only on first emission. This removes one temporary shared handle per accepted frame and one vector allocation per empty return. Keep admission, missing-shard checks, age, sequence space, wire format, workloads and all budgets unchanged. The callback path benefits from header consumption, only the vector API benefits from deferred allocation.

## Final paired measurements

[Run 51806382479](https://github.com/devprogrmer/RouterX/actions/runs/51806382479) passed both jobs at 60252173cd9bddb927781a0802f8463fa7f72bd2. All numeric samples, including the failed historical job and both earlier attempts, are in [v05-results](v05-results). Reproduce with the benchmark workflow at that revision on standard GitHub-hosted Ubuntu. Only the echo comparison uses the one-core affinity constraint. The two frame jobs use different VMs. Compare columns within each job.

| Median of four per-run results | 423c86d | 6025217 |
| --- | ---: | ---: |
| Setup p50 / p95 / p99 ms | 2.040 / 3.301 / 64.441 | 2.052 / 3.306 / 64.819 |
| Rebind p50 / p95 / p99 ms | 0.494 / 0.623 / 0.694 | 0.510 / 0.590 / 0.631 |
| Endpoint idle after close p50 / p95 / p99 ms | 79.808 / 80.352 / 406.137 | 79.818 / 80.343 / 389.659 |
| Echo RTT p50 / p95 / p99 µs | 54.813 / 78.599 / 88.659 | 54.813 / 77.758 / 87.313 |
| Relay CPU µs per echo | 29.125 | 28.917 |
| Peak relay RSS / positive sampled growth KiB | 8362 / 0 | 8296 / 0 |
| Paced echoes/s | 6197 | 6211 |
| QUIC UDP payload bytes per echo | 1063.762 | 1063.762 |
| Two-way overhead over 117440000 application bytes | 8.695% | 8.695% |

Each side delivered 480000/480000 measured exchanges. No incorrect replies, duplicate detected or QUIC loss reported. The worst candidate run recorded 3.411 ms setup p95, 0.815 ms rebind p95, 88.664 µs echo p99, 29.17 µs CPU and 8360 KiB peak RSS. Maximum individual candidate RTT 488.149 µs. All eight samples returned to four sockets and ten descriptors, exited cleanly and released both bound test ports. Each quiet second registered zero CPU ticks at 100 Hz. Short sessions and 10000-echo RSS intervals cannot rule out transient growth or long-term leaks. With 20 connections per sample p99 is the maximum. Rebind keeps the connection alive. New authenticated sessions are measured by setup. This single-path test does not isolate a decoder speedup.

### Four-frame groups, nine paired medians in ns

| Mode and payload bytes | 423c86d p50 / p95 / p99 | 6025217 p50 / p95 / p99 |
| --- | ---: | ---: |
| Economy 64 | 711 / 771 / 801 | 661 / 691 / 731 |
| Economy 256 | 961 / 1032 / 1222 | 912 / 961 / 982 |
| Economy 1148 | 2083 / 2203 / 3345 | 2003 / 2113 / 2243 |
| Shared 64 | 711 / 761 / 791 | 651 / 691 / 771 |
| Shared 256 | 962 / 1032 / 1062 | 902 / 942 / 971 |
| Shared 1148 | 2073 / 2184 / 2293 | 2003 / 2103 / 2223 |
| Correlated 64 | 932 / 1001 / 1041 | 841 / 892 / 931 |
| Correlated 256 | 1222 / 1292 / 1342 | 1141 / 1211 / 1252 |
| Correlated 1148 | 2604 / 2715 / 2855 | 2504 / 2604 / 2724 |
| Diverse 64 | 932 / 992 / 1022 | 841 / 892 / 931 |
| Diverse 256 | 1232 / 1302 / 1352 | 1142 / 1201 / 1232 |
| Diverse 1148 | 2614 / 2714 / 2845 | 2514 / 2614 / 2814 |

Full matrix CPU fell 170 → 160 ms and peak RSS rose 2708 → 2724 KiB. Delivery stayed at 40000/40000 diverse and 37500/40000 otherwise. Each original adds eight bytes. Correlated and diverse add one payload plus ten bytes per four originals, at most 25.70% of framed bytes. Shared and economy add no repair. Against the older a90c485 on the historical runner, candidate economy 64 was slower at 791 vs 661 ns p50 and CPU was 190 vs 170 ms. Peak RSS was 2576 vs 2596 KiB. All original limits passed. The measured improvement is relative to the V04 checkpoint only.

## Platform attempts

The 6025217 push superseded 2a3149c Windows 51805227564, Transport 51805227552, Desktop 51805227532 and Android 51805227535. All four were cancelled and excluded from acceptance. The partial Android log recorded a 1375 ms warm-up then 1093, 879, 851, 875, 865, 849 ms. Lobby and pause used 11 and 14 ticks. Treat these as separate VM observations. No paired Android release timing existed at 423c86d.

### Desktop and network

[Desktop 51806382489](https://github.com/devprogrmer/RouterX/actions/runs/51806382489) passed on the same SHA, including clean exit and installed qualification. Offline renderer readiness compared with pinned 7826f00. Warm-up 508 → 464 ms. Six warm launches had median / p95 / p99 of 451 / 461 / 461 → 456 / 461 / 461 ms. Four fresh profiles measured 470.5 / 628 / 628 → 494.5 / 573 / 573 ms. All under 3000 ms. Both medians rose. Fresh profiles do not imply a machine reboot. [Raw launch events](v05-results/51806382489-startup.jsonl) include the window and readiness boundaries. For launch samples use the midpoint median and nearest-rank tails, both tails equal the maximum at this sample size.

[Transport 51806382661](https://github.com/devprogrmer/RouterX/actions/runs/51806382661) passed at 6025217. Under impairment, direct, single and dual retained 56, 56 and 80 unique replies of 80, with completion p50/p95/p99 of 5/16229/17171, 436/21973/39632 and 434/15893/18288 µs. IPv4 and IPv6 probes each delivered 100/100 at 10798/12237/12534 and 10655/12001/12890 µs. The separate competing-flow load lost 1248/1920 on flow 0 and 23/160, 20/160 and 24/160 on flows 1–3. Their p99 values were 285759, 358657, 355286 and 356588 µs respectively. This is overload evidence, outside the controlled one-core echo claim.

V02 served 115/115 on each affected node and 345/345 on the unaffected node. First alternate 136.3 and 140.7 ms. Worst service gap 162.4 → 161.9 ms and primary restoration 2114.4 → 2112.5 ms compared with the earlier run, without attributing small cross-VM differences to FEC. Primary gaps reached 12585.4 ms during injection while alternates served traffic. Crash cleanup 182 ms, control restoration 1723 ms, shutdown 360 ms, six withdrawals, zero residual devices, tables or overlay routes and seven namespaces removed. Independent IPv4 and IPv6 TLS checks still denied incompatible offers. [Windows 51806382445](https://github.com/devprogrmer/RouterX/actions/runs/51806382445) and [assurance 51806382506](https://github.com/devprogrmer/RouterX/actions/runs/51806382506) passed.

### Android and power boundaries

[Android 51806382546](https://github.com/devprogrmer/RouterX/actions/runs/51806382546) passed on API 35 x86_64 at 6025217. Release warm-up 1096 ms. Measured process-cold TotalTime 1113, 925, 964, 935, 920, 939 ms. Median / p95 / p99 937 / 1113 / 1113 ms. Post-start PSS 44620–44692 KiB, RSS 168692–168760 KiB. Foreground 15 s produced zero reported idle frames and PSS/RSS 44449/169652 KiB. After 15 s background 40706/166436 KiB. The disposable signed APK was removed.

Separate debug lobby/pause windows of about 35 s consumed 22/20, 23/18, 21/16 and 20/16 process ticks. Threads were stable within each window. RSS page changes were +123/+252, +277/+158, +106/+182 and −491/+192. These are activity indicators only. The one-core relay and cold emulator runs exercise resource constraints. Neither represents minimum hardware. E02/E03 require matched low-end physical devices, same OS build, brightness, charge and thermal conditions, alternating direct and routed sessions, Wi-Fi and cellular separately, repeated idle, gameplay, recovery and background windows. Measure battery energy, wakeups and temperature alongside delivered packets. E05 covers consenting real ISP trials. No watts, battery-life or real-world latency extrapolation.

## Governance

Single agent. Reused installed toolchains and existing hosted workflows. No local builds, tests, external tracing services, skill installation or private catalog publication. Offline Graphify refreshed with source checks. Missing tree_sitter_sql for platform 001/002 and partial inventory.gradle and stage.h coverage remain direct-inspection exceptions. Retry indexing when parser support is available. The acceptance register is a structural check. Direct push has no independent PR review evidence.

CheckPlan and Verify passed at their respective stages. Reviewed 456 installed entries plus provider visibility and plugin metadata. Selected 87, excluded 369 with reasons in private governance records. Five sanitized receipts cover the tested revision. No change to release or design approval.

### Selected skills

android-benchmark-comparison, android-cli, android-jni-security, android-performance-observability, android-permissions-security, android-profiler, audit-context-building, bash-defensive-patterns, ci-cd-and-automation, code-review-and-quality, compose-performance, compose-ui-testing-patterns, constraint-driven-development, coverage-analysis, debugging-and-error-recovery, debugging-strategies, differential-review, documentation-and-adrs, doubt-driven-development, e2e-testing-patterns, gha-security-review, git-workflow-and-versioning, github-actions-templates, gradle-run, graphify, incremental-implementation, jetpack-compose-performance, modern-python, monorepo-management, mtls-configuration, network-performance, performance-optimization, performance-profiler, performance-rca, pipeline-security, planning-and-task-breakdown, property-based-testing, python-testing-patterns, routerx-android-battery, routerx-android-networking, routerx-architecture, routerx-autonomous-workflow, routerx-benchmark-integrity, routerx-checkpoint, routerx-congestion-control, routerx-context-optimization, routerx-cross-platform-testing, routerx-graphify, routerx-latency-optimization, routerx-low-end-optimization, routerx-multipath, routerx-network-leak-prevention, routerx-network-resource-exhaustion, routerx-network-testing, routerx-packet-analysis, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-protocol-engine, routerx-protocol-interoperability, routerx-quic-engineering, routerx-release-engineering, routerx-release-regression, routerx-session-recovery, routerx-skill-enforcement, routerx-skill-security, routerx-tunnel-fabric, routerx-windows-networking, rust-async, rust-concurrency, rust-ecosystem, rust-error-handling, rust-mastery, rust-memory-optimization, rust-networking, rust-ownership, rust-performance, rust-review, rust-security, rust-testing, secure-code-review, source-driven-development, spec-driven-development, tauri-build, technical-writing, test-driven-development, using-agent-skills
