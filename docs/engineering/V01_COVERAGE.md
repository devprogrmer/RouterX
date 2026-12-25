# V01 controlled network qualification

## Before, main 56a462f

Transport [51757411213](https://github.com/devprogrmer/RouterX/actions/runs/51757411213), job 160004351417 at 9fa856d, passed binary_forwarding. Only documentation and acceptance records changed through 56a462f. M04 delivered 8/12 single and 12/12 dual across six modes after retirement. Redundant UDP delivered 30/30 including ten rounds of primary failure. Existing lab/verify.sh adds 5 ms ±1 ms netem delay. The suite lacked a common seeded fault trace, a DNS failure/recovery probe and a measured rate-limited asymmetric return route.

## After, hosted Transport qualification

Run through lab/verify.sh on disposable Ubuntu 24.04 with the existing signed grants, namespaces and real routerx-relay. No external test endpoints. See tests/forwarding/impairment.rs. One pass per configuration, two warmups each, 45 s overall deadline, no retries or trimmed observations. Any mismatch, missing expected reply, unstable mapping or unexpected extra delivery fails. The comparison asks whether a second healthy leg covers missing primary frames while preserving exactly one game delivery.

| Input | Observation required |
| --- | --- |
| Direct UDP, one and two authenticated redundant legs | Same 80 distinct 256-byte payloads, sequence and full body checks in both directions. Count direct duplicate arrivals before echoing once. |
| IDs 0–15, 16–31 | LCG seed 0x5601, drop on top two bits zero, then a six-frame burst at 19–24. |
| 32–47 | Four extra primary copies then four inverted pairs. Direct retains submission order. Relay must deduplicate and restore order. |
| 48–55 | Common 8–15 ms seeded sleep before submission. |
| 56–71 | Simulated FIFO at 512 kbit/s with four slots and 1 ms virtual arrivals, nine primary drops. Replay residence times serially. |
| 72–79 | Four primary drops then four mandatory restored echoes. Existing paired.rs also removes both live links with tc, requires offline refusal, rejoin and a stable exit. |
| Asymmetry and bandwidth | IPv6 outbound rxhost and return rbackup via separate subnet. Linux TBF 512 kbit/s with 2048-byte burst. Require 32 intact 1024-byte echoes in at least 450 ms and record qdisc statistics. |
| DNS | Disposable UDP loopback game.test SERVFAIL with no address, restored A used for game bind. Fixture-level resolution only. |
| NAT and MTU | Reuse nat_handoff and path_size in tests/forwarding.rs. Require translated mapping expiry, recovery, interface change, stable origin and two IPv6 TCP black-hole recovery and reprobe passes. |

The schedule operates before QUIC encapsulation. It controls frame identity independently of ACK timing. Direct is local UDP. Both relay legs share one ingress. The separate paired test covers independent ingresses. Completion includes injected waits, playout and all reply copies. Inverted pairs use the second submission as the timing origin for both deliveries. Report nearest-rank percentiles and mean absolute adjacent delta in microseconds, active payload kbit/s over summed served intervals, and submitted frame counts excluding warmups. These are synthetic correctness observations, not wire overhead, sustained throughput, physical ISP results or comparative performance claims.

## Hosted measurements

[Transport 51763062917, job 160022557759](https://github.com/devprogrmer/RouterX/actions/runs/51763062917/job/160022557759) passed on attempt 1 at 5a7757b8e0f2fb03a92b71b6a987eae7aac4d199. All three jobs passed, including native UDP and fabric comparison. [Register at the test revision](https://github.com/devprogrmer/RouterX/actions/runs/51763062978) passed before acceptance.

| Path | Unique echoes | Submitted copies | Extra arrivals at game | Completion p50 / p95 / p99 (µs) | Mean absolute delta (µs) | Active payload (kbit/s) |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Direct | 56/80 | 60 | 4 | 8 / 17118 / 17235 | 1144 | 572 |
| Single | 56/80 | 60 | 0 | 543 / 22005 / 39662 | 4287 | 320 |
| Dual | 80/80 | 140 | 0 | 549 / 15889 / 17890 | 1742 | 671 |

Seed 22017 removed IDs 2, 11–14, 19–24, 61–63, 65–67 and 69–75 on the primary. The backup submitted 80 additional frames to cover 24 missing originals. All three configurations delivered all four recovery probes. No unexpected payloads or mapping changes were observed. One trace cannot establish general reliability or a throughput advantage.

- Linux TBF returned 32/32 in 513 ms at 511 kbit/s. The queue reported 34 packets, 34950 bytes, 31 overlimits and zero drops. DNS returned SERVFAIL and then the expected local address.
- With existing netem delay, IPv4 and IPv6 delivered 100/100 UDP echoes each. RTT p50/p95/p99 in µs was 10538/11908/12115 and 10587/11770/12383 respectively.
- NAT expiry, keepalive recovery and interface change passed. Two IPv6 trials each registered four oversized drops and reduced MTU to 1200 in 80 and 77 ms. Reprobe reached 1400 after 6177 and 6157 ms. Both independent-ingress modes recovered from dual outage with 4/4 unique echoes each. Mobility delivered 715/720 UDP replies with a maximum observed interval of 300 ms.
- The separate pressure.rs test changed the return rate from 2 to 15 Mbit/s. The busy flow delivered 687/1920 and the other three delivered 143, 137 and 145 of 160 each. Final-quarter counts were 342, 40, 40 and 40. Equal-load Jain index was 0.9994. Peak loaded relay memory was 16020 KiB. Parity delivered 20/20 versus 15/20 without repair at 370 additional bytes per 1440 payload bytes.
- [Prior framing benchmark 51695461373](https://github.com/devprogrmer/RouterX/actions/runs/51695461373) recorded 0.16 s user CPU, 0.00 s system and 2724 KiB peak RSS. Benchmark source, Rust core, manifest, lock, toolchain and workflow are unchanged from 5d0d97c. This CPU figure applies only to the separate framing benchmark. No per-path CPU estimate is inferred.

## Evidence and limits

Initial CheckPlan covered 64 entries. Recovery review added QUIC and context engineering. Windows PowerShell and pwsh catalog fingerprints differed with identical IDs and file hashes. Windows PowerShell CheckPlan and Verify passed for 66 of 456 entries, with 390 exclusions. Reviewed 43 cached plugin skill files separately. The [sanitized receipt](skill-evidence/V01-5a7757b8e0f2fb03a92b71b6a987eae7aac4d199-transport-51763062917-fc29ef4ef9020bde2d29d74b.json) lists all selected entries, including two Graphify installations. Only offline extraction and single-agent review were used. Graphify still lacks SQL ASTs for platform migrations 001 and 002 and reports partial Android inventory and Windows stage parsing. Inspected V01 callers, test and forwarding code directly. No new dependency or production change. Physical trials, J11 and coordinated V02 chaos qualification remain separate.
