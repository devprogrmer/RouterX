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
