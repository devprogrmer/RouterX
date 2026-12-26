# Test a server pair before creating a RouterX tunnel

PLAN-T04 · 0.0.1 planning requirement · [P02 mapping](../docs/engineering/P02_COVERAGE.md) · no live tests or release authorization.

## Operator outcome

From Network → Links, choose two enrolled nodes and an approved service profile. Select **Test compatibility** before **Create link**. Run the same control-plane job from the authenticated administrative CLI or automated provisioning. Allow cancellation, progress, retest of inconclusive rows and a redacted report. No production tunnel, routing change, billable seat or player traffic during testing. The job may establish short-lived isolated test sessions. Explain that distinction before starting.

Return one row per transport/version, address family and authorized initiating direction. Separate peer support, policy eligibility, authenticated connection, bidirectional payload delivery and game suitability. Show test age, sample count, RTT median/p95/p99, directional loss, delay variation, delivered payload ceiling, overhead, confidence, recommendation reason and next action. Use unavailable values when the sample cannot support a statistic. Never equate a timeout with proof of filtering. These are node-to-node results, not game ping.

| Example state, not measured data | Operator action |
|---|---|
| Both peers advertise the version but test has not run | Run test. Keep creation disabled. |
| A initiates successfully, B cannot initiate | Show separate rows. Permit only the approved proven role if reverse initiation is optional and replies work. |
| Handshake succeeds but return payload fails | Reject that candidate. Show the failing phase and retest after authorized configuration review. |
| Usable for streams only | Exclude from datagram workloads unless explicitly qualified for that workload. |
| Fresh pass but generation changed | Invalidate and rerun. |
| No suitable candidate | Keep current healthy assignment. Do not create a replacement. |

## Baseline and scope

At d2d0ced [Profile and FabricSet](../control/internal/transport/profiles.go) expose six game modes. The game grant checks in [grants.go](../control/internal/platform/grants.go) and [fabric sync](../control/internal/syncer/sync_linux.go) use distinct contracts. The latter checks plan and WireGuard capabilities, including IPv6 and managed sets. [Pair leases](../control/internal/fabric/pair.go) bind matching signed halves. [LinkReport](../control/internal/fabric/observation.go) observes an applied assignment. Neither capability matching nor existing assignment health alone proves a new pair works.

Keep client T04 selection separate from server-to-server qualification. Add a linked fabric acceptance package under P02 with tests for both. Preserve F02–F05 and T01–T05 evidence at its original scope. Reuse [transport review](../docs/TRANSPORT_OPTIONS.md) and [comparison](../docs/FABRIC_COMPARISON.md). Do not count configuration variants as independent transports.

## Candidate ladder

| Candidate | Decision and qualification |
|---|---|
| WireGuard | Reference inter-node tunnel. Verify real authenticated exchange plus scoped payload and cleanup in hosted fixtures. |
| QUIC DATAGRAM | First additional server-pair adapter candidate. Prove independent pair authorization, message boundaries, loss handling and path MTU. No inference from client QUIC. |
| TLS over TCP | Independent stream fallback candidate for eligible workloads. Measure latency under loss, delivery deadlines and backlog limits. QUIC streams still depend on UDP. |
| DTLS 1.3 | Evaluate authenticated datagrams separately for interoperability, overhead and restart behavior. |
| QUIC streams, WSS, HTTPS upgrade and HTTP/3 CONNECT-UDP | Backlog subject to comparative benefit, maintained libraries, authenticated peer identity, bounded resource use and protocol review. Define exact wire contract before adding any HTTP variant. |
| Plain TCP/WS/HTTP, KCP, XHTTP/XHTTPS, proprietary lanes | No default adoption. Require documented security, compatibility, licensing and measurable value. Plain unauthenticated paths are ineligible. |
| FEC-UDP, GAME, duplication, multipath, failover | Delivery policies over approved carriers. Compare identical workloads with controls enabled and disabled. Cap total bytes and deduplicate. |
| IPv4/IPv6, TUN | Address family and interface dimensions. Neither increases the transport count. |
| Spoofed or disguised packets, raw unrestricted forwarding | Excluded. No arbitrary destinations, covert transport experiments or security bypasses. |

0.0.1 target a real choice between WireGuard, a qualified datagram alternative and an independent TCP-based fallback for compatible workloads. Report the exact subset that passes. Require at least two independently implemented passing inter-node transports in controlled compatible fixtures before claiming diversity. A particular pair may support fewer. Do not advertise automatic fallback for a pair without a proven compatible backup.

## Implementation order and pass conditions

1. **PAIR1 · Inventory.** Extend api/routerx/v1/fabric.proto and control/internal/transport with versioned pair capabilities and workload requirements. Preserve field numbers and old-peer operation. Unknown peers get no new automatic activation. Test old/new peers, malformed offers, unsupported families and downgrade refusal.
2. **PAIR2 · Authorization.** Accept node IDs from operator inventory only. Derive endpoints solely from signed assignments. Bind test identity, pair roles, generation, profile, family, expiry, byte/time/concurrency limits and single-use job ID. Use authenticated node control sessions. Deny arbitrary hosts, ports, revoked identities, stale jobs and unauthorized roles before any traffic. Audit start, cancellation and result. No port scans or open relay.
3. **PAIR3 · First working comparison.** Build isolated WireGuard and QUIC DATAGRAM test sessions between disposable enrolled peers. Add TLS stream coverage next. Check actual identity and send bounded synthetic game-sized messages in both directions. Count unique expected sequences at each receiver. Distinguish handshakes, payload, partial loss and timeout. No user packets. Clean up after success, timeout, cancellation, crash or controller loss. Assert no residual routes, leases or listeners.
4. **PAIR4 · Decision.** Use hard eligibility gates before scoring. Reject wrong identity, revoked policy, incompatible workload, missing return delivery and stale evidence. Rank passing rows using measured tail delay, jitter, loss, headroom, overhead and confidence. Freeze budgets before comparison and document deterministic ties. A fast but lossy route can lose to a stable route. Do not force a winner from inadequate samples.
5. **PAIR5 · Operator workflow.** Implement CLI first, then H02/H03 in web. Both consume one job and result contract. Show skipped, unsupported, denied, authentication failed, timed out, partial, degraded, passed, inconclusive, expired and cancelled states in FA/EN. Verify operator isolation, keyboard navigation, RTL and no secrets in history or export.
6. **PAIR6 · Create and recover.** Bind the short-lived result to node identities, software versions, approved endpoints, generation, policy and workload. Recheck at commit, reject replay and revoke on change. Test-only credentials never authorize forwarding. Request a separate signed production assignment, validate both halves and confirm post-activation delivery. Roll back failed activation. A failed retest alone must not tear down a healthy game.
7. **PAIR7 · Failover.** Keep ranked independently tested backups when available. Model common failure domains such as shared UDP dependency. Test primary loss, cooldown, path recovery, stale backup and all-path failure. Preserve egress and session identity where supported. Announce reconnect if continuity cannot be proven. No silent downgrade, oscillation or change to a live match from an operator test.
8. **PAIR8 · Qualification.** Use free standard hosted Transport and WireGuard workflows and isolated Linux fixtures. Cover IPv4-only, IPv6-only, dual stack, UDP unavailable, asymmetric loss, jitter, duplicates, reorder, MTU mismatch, NAT, expired lease, mismatched key, resource saturation and cleanup. Record fixture version, seeds, warmup, sample floor, repeat count, budgets, timeouts, failures, CPU, memory, goodput and overhead. Compare against identical single-link baseline. Include at least one case where advertised support fails real delivery and one where no safe transport exists.

Attach SHA, hosted run, sanitized matrix, negative tests, UI evidence and rollback proof to each applicable acceptance row. E04/E05 govern later authorized real infrastructure and ISP trials. Recheck before material pair changes and after evidence expires. Never perform fleet-wide background tests without scoped authorization and resource budgets.

## PLAN-AUTO · one action from game selection to verified play

Target 0.0.1 for automatic orchestration of every qualified transport. This is a specification. No new adapter has passed by inclusion here. Use [EZTunnel](https://github.com/B3hnamR/EZTunnel) and [BackPack](https://github.com/AminMGMT/BackPack/blob/main/docs/transports.md) as conceptual comparisons only. Recheck upstream versions and licenses before implementation. Do not copy code or infer protocol compatibility from menu names.

### Coverage inventory for P02

For each entry record client leg and inter-node leg independently, supported builds, role, address family, datagram or stream, security constraints, status, evidence, owner and next decision. Track proposed, lab-only, qualified, suspended and excluded states. Only qualified rows may be auto-selected. Every row below inherits the PAIR1–8 admission tests.

| Compared options | Required disposition |
|---|---|
| TCP, UDP, QUIC streams and datagrams, TLS, DTLS 1.3, WireGuard | Deliver the candidate ladder first. Test authenticated carriers independently. A TCP game flow over QUIC does not establish TCP underlay availability. |
| TCPMUX, WSMUX, WSSMUX | Compare pooling and multiplexing against single sessions for cross-player isolation, fairness, queue delay, congestion and recovery. No cleartext fallback. |
| WS/WSS, HTTP/HTTPS upgrade, HTTP/2 Native, gRPC streaming | Assess documented secure variants separately. Control-plane gRPC is not a game transport. Test framing, cancellation, backpressure and bounded queue age. |
| XHTTP and XHTTPS, KCP with and without FEC | Require explicit interoperable specification, maintained authenticated implementation, independent licensing review and benefit against the baseline. Otherwise leave unsupported. |
| HTTP/3 CONNECT-UDP, WebTransport, Multipath QUIC | Research candidates. Check maturity and library support before admitting any implementation. Keep CONNECT-IP and any general relay outside the game path. |
| FEC-UDP, GAME, duplication, multiple lanes including Parallax, failover | Compare delivery semantics, authenticated lane ordering, deadlines and overhead. No compatibility claim for proprietary modes. |
| IPv6, TUN, forwarded UDP, reverse initiation | Record as address family, interface, payload or role. Never turn these into unrestricted forwarding. |
| FEC-RAW, RAW-TUN, ICMP/xDi, Mirage, spoofing, Stealth, PCK, REALITY/Vision, disguised SRTP/DTLS profiles, Sudoku, Ledger, Tide, Chameleon | Inventory only. Exclude spoofing, traffic disguise and unrestricted raw paths from delivery. Keep undocumented experimental variants out of Auto. Distinguish genuine DTLS from a lookalike. |

### End-to-end acceptance

1. **AUTO1 · Connect.** Windows and Android default to Auto. Once the user selects an approved game and grants consent, one action initiates the entire flow. Detect the active build, entitlement, supported regions, network budget and local capabilities. No host, port, protocol or server credentials in the player flow. Preserve native consent prompts and restrict operator overrides to eligible rows.
2. **AUTO2 · Qualify.** On authorized node enrollment or material change, schedule bounded pair tests automatically. Reuse fresh results, coalesce concurrent requests by pair and generation, rate-limit retries and cancel abandoned jobs. On connect, intersect verified server paths with T04 client eligibility. Check the client leg separately. Never test the entire fleet per player. Test concurrent connects, expired results and unavailable controller.
3. **AUTO3 · Choose.** Compare complete routes against a comparable direct baseline. Apply hard policy, payload, capacity, latency, confidence and data-budget limits before ranking. Select primary and independently qualified standby when available. Resolve ties deterministically. Prefer direct when no measured gain exists. If evidence is insufficient, disclose that and offer direct play without silently rerouting or charging a failed seat.
4. **AUTO4 · Activate.** Reserve and authorize only the selected route. Check generation and entitlement again, then verify actual delivery before showing boosted. Bound startup by a declared deadline. On timeout, cancellation, stale assignment or denied consent, release any reservation and restore network state. Test duplicate clicks and a revoked device between ranking and activation.
5. **AUTO5 · Maintain.** Monitor passive quality, refresh only when required, use hysteresis and cooldown. Validate replacement before switchover, preserve egress and discard duplicates. Test UDP loss affecting multiple backups, flapping, a single viable path, recovery, all-path failure, metered limits and disconnect during failover. Never promise continuity when reconnection is required.
6. **AUTO6 · Explain.** In both languages show checking, selected route, verified active, direct recommended, degraded, reconnect required and stopped. Display a concise reason, metric source, age and confidence. Keep technical detail optional. In H02/H03 expose per-leg failure, decision history and retest. Test accessible cancellation, no false success, stale results and redacted support export.
7. **AUTO7 · Prove.** Require hosted Windows, Android, Transport and operator workflow evidence for the same compatible revision set. Replay identical fixtures for direct win, UDP unavailable with qualified TCP fallback, advertised-but-unusable pair, overloaded fastest path, missing standby and mid-session revocation. Assert chosen path, reason, user-visible state, bounded resource use and cleanup. Keep physical E02–E05 open until independently evidenced.
