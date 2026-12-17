# RouterX 0.0.1-rc.1 design and qualification contract

This is the target architecture. See [implementation contract 1](IMPLEMENTATION.md) for the current engineering interfaces, trust boundaries and decisions. Use engineering/TEST_RESULTS.md to determine implemented scope.

## Player and trust boundaries

A player selects an approved installed game and region. One click requests a short-lived session. Unsupported identities, updates, downloads, unrelated traffic and stale grants stay outside RouterX. Show Direct, Measuring, Connecting, Active, Recovering, Expired and Failed distinctly. Only observed forwarded traffic qualifies as active. No unverified user-added executable, arbitrary destination or default device route.

    Tauri/React → ACL-bound service pipe → Windows adapter ┐
    Compose → foreground VpnService → JNI Rust adapter ──┴→ Tokio flow engine
           local policy → direct OR authenticated ingress → leased paths → egress → exact game endpoint
    Go control + PostgreSQL → signed catalogs, grants and topology → native services and nodes
    redacted aggregates → local policy and optional AI advice → audited control transaction

Verify publisher, installation path/file identity and process creation time at WFP ALE classification. Kernel callout handles UDP and TCP redirect, excludes the service identity and rechecks flow ownership. Scope filters to dynamic session, restore on crash and uninstall. Never pass arbitrary commands or addresses from Tauri. Match named-pipe client SID, deny remote clients, version every request and bound message length. Isolate unsafe FFI in reviewed OS adapters. Require signed driver tests before shipping. On Android verify package and signing lineage before addAllowedApplication, refuse empty sets before establishing a TUN, constrain routes and protect upstream sockets. Single-owner descriptor transfer across JNI. Cancel and close on revoke, foreground loss and network replacement. Recheck installed identities on update.

## Data plane contract

First profile uses TLS 1.3 mutual authentication over QUIC, ALPN routerx/1. Trust separate constrained issuing roots for client and server, server name relay.routerx.test in CI. One connection per authorized flow. Signed, expiring endpoint binding on relay. Bidirectional stream carries TCP bytes with independent FIN. Unreliable QUIC DATAGRAM carries one UDP payload, including empty payloads. Refuse missing negotiation, expired policy, malformed or oversized input. No early application data or transport downgrade. Establishment, buffers, task counts and idle time have finite budgets. Destination and IP family come from policy. No caller-supplied forwarding target. Further grants bind catalog version, region, account, device key, allowed categories, generation and revocation epoch. Keep egress mapping per grant and original flow tuple.

|Further adapter|Eligibility / failure|Qualification|
|---|---|---|
|WireGuard|scoped inner routes and relay firewall, pinned peer, fresh handshake|MTU, rekey, IPv6 leakage, endpoint roaming|
|Native UDP via maintained DTLS|mutual identity and datagram size agreement, no plaintext fallback|replay, rebinding, loss, pacing|
|TLS TCP|TCP streams if UDP blocked, no silent game datagram conversion|backpressure, head-of-line latency, half close|
|MASQUE UDP/IP|evaluate proxy interoperability and ACL granularity before adoption|compare overhead and isolation to QUIC|
|GRE / IP-in-IP|only inside authenticated private infrastructure|reject unauthenticated public links, measure net benefit|

Probe MTU upward with bounded padded tests, shrink on validated too-big messages or black holes. Derive MSS from encapsulation cost at IP adapters. Use congestion budget before duplication. Measure RTT distribution, jitter, burst loss, saturation, queue drops and bytes per adapter. Limit probes per network, reset confidence on interface change.

## Fabric and MatchShield

Controller issues monotonic signed DAG snapshots with node roles, resource limits and lease deadlines. Stage new edges, verify peer, probe both directions, activate, drain prior routes. Reject forks at same generation and cycles before mutation. Back off with jitter, quarantine repeated failures, rollback with a higher generation. Disconnected nodes retain existing valid leases only. A single egress owns sockets. Use flow, epoch and sequence across independent authenticated ingress links, deduplicate before delivery and bound reordering by game deadline. Preserve TCP ordering through the same stream endpoint. Switch only to warm eligible paths retaining egress during play. Egress loss is a visible interruption.

Compare direct and relayed measurements to the same endpoint. Require fresh samples and consistent improvement over several windows. Include tail, burst and median delay, utilization, overhead, region, game profile and historical confidence. Downweight shared carriers and correlated loss. Bound parity and selective duplicates by bytes over a sliding interval, disable on low-data. Never infer Iranian ISP performance from synthetic tests.

## Control, storage and operations

Go modular service with versioned gRPC over TLS. Public HTTPS facade exposes login, device pairing, catalog, entitlement, support and payment requests. Short-lived tokens plus rotating hashed refresh handles. Operator MFA and scoped RBAC. Idempotency keys on mutations. Reject incompatible major versions, unknown sensitive enums and expired credentials. Add fields without reusing tags. Unauthorized, stale generation and resource limits map to PERMISSION_DENIED, FAILED_PRECONDITION and RESOURCE_EXHAUSTED. Retry only transient idempotent operations within deadline.

PostgreSQL owns accounts → devices → sessions, plans → entitlements, immutable payment events unique by provider reference, usage unique by session and sequence, node credentials, topology revisions, catalogs and audit events. Lock entitlement before concurrent session allocation. Store integer rial amounts with explicit Toman conversion. Verify provider callbacks independently. Use fixture payments until approved. Redis only for measured cache pressure. ClickHouse only after telemetry volume justifies it. Consent gates ISP aggregates. No payloads, tokens or personal identifiers in traces. Limit metric cardinality to region, adapter, class and outcome. Alert on failures, saturation, expiry and recovery delay.

AI reads aggregates only. Map provider results into typed, allowlisted proposals with evidence, TTL and prior generation. Independent deterministic policy checks scope, rate, bounds and operator authority. Record before/after, canary and rollback. No shell, raw credentials or dependency on inference in forwarding.

## Threats and release engineering

|Threat|Control|Failure test|
|---|---|---|
|Malicious client or UI|scoped grant and independent egress checks|unknown app and prohibited destination|
|Replay or malicious relay|mTLS, expiry, key rotation, generation and sequence fences|old credential, duplicate packet and stale policy|
|Flood and parser abuse|per-peer and global quotas, bounded tasks, timeouts|malformed frames, handshake storm and slow consumer|
|Compromised update|offline trust anchor, signed manifest, version floor and hashes|tamper, downgrade and interrupted write|
|Sensitive telemetry|opt-in coarse cohorts, retention and deletion|opt-out and log inspection|

Native Linux installer target is install --role control or relay with protected configuration and token files. Verify platform, signatures and digests before touching system state. Dry run prints redacted diff. Use dedicated users, restricted systemd units, explicit firewall deltas, database snapshot and compatible forward migration. Stage versioned directory, atomic link switch, readiness and real forwarding probe before commit. Roll back binaries and compatible data on failure. Journal steps, support repair and preserve data on uninstall. No remote installation authorized.

Fast CI runs locked tests on source change. Expand on protocol, OS and installer changes. RC runs full matrix, audits, fuzz, chaos and performance, retains manifest, SBOM, provenance and signed packages separately. Use isolated namespaces and test-only trust roots. Compare same runner baseline and trial over 30 repeated sessions with environment metadata. Target cold launch p95 under 3s on named reference machines, local added p95 under 1ms, idle CPU under 1%, active under 3%, background memory under 150 MiB. Flag >10% regression vs verified baseline and any leaked route or duplicate delivery. Hosted runner noise requires repeat confirmation. No field claims from this lab.

## Interface system

Charcoal #080B12 with cyan #00E5FF focus and off-white #F4F7FF type. Light canvas #F5F8FC with ink #102039 and teal #006579. Use Vazirmatn and Inter subject to license inventory. 4px spacing scale, 16px body, 32px tabular primary metric. Mirror navigation for Persian, isolate mixed-direction endpoints, keep time chronological. Vector icons with text labels and visible focus. Minimum 48dp touch targets. Desktop game artwork beside route and action, compact native mobile stack. Route details expand to confidence, measurement age, loss and failover. Missing measurements show unavailable. Animate state transitions for 160ms, zero under reduced motion. Suspend hidden rendering. Account, history and support remain reachable offline with stale data flagged.
