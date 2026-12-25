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

CheckPlan passed for 64 of 456 skills. Hosted results and Verify pending.
