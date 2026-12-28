# Simultaneous routing · U01 review

Frame is an offline simulation. No production service or interface changes. The example limit of four tunnels and eight saved groups is a usability fixture. Commercial limits and companion eligibility require separate decisions.

## Source audit at 78a164f

| Boundary | Existing behavior and limit | Open work |
|---|---|---|
| Windows | windows/service/src/main.rs service loop binds one logon, approval pair, channel and reconciled endpoint. bridge.rs verifies a primary and optional second proof for a renewal. A second proof does not establish a second independent process grant. | J36, J38 |
| Android | GameService.kt exposes one Session.game and phase. A single approved package goes into addAllowedApplication before establish. mobile_start.go issues a selected choice. Multiple allowed packages alone would not associate each packet with its correct grant. | J36, J39 |
| Control | platform/grants.go issueGame reserves once and can copy the same request for SecondCategory. commerce.go reserve counts active leases against account seats. A second title cannot assume free capacity on a paid seat. | J36, J37 |
| Relay | src/grant.rs accepts a kind, destination, peer and expiry. same_game_scope restricts renewals. src/bin/routerx-relay.rs reads one game.grant and shares that grant with admitted connections. src/admission.rs bounds sessions. Concurrent sockets cannot establish simultaneous title isolation. | J40 |
| Accounting | src/meter.rs uses process-wide payload counters for one reservation. platform/meter.go authenticates RXU1, locks the original lease and applies positive deltas per worker. 001.sql holds per-lease totals. Retain the single-reservation worker boundary unless independently metered contexts are qualified. | J41 |
| Client | Existing single-game consent and path simulation belong to the focused game. Selections, profiles and simulated outcomes cannot authorize a new application. | J42, J43 |

## Acceptance schedule

Follow [queue](../../tasks/todo.md), [crosswalk](../../tasks/acceptance-map.md) and [register](REMAINING_WORK.md). All eight rows are open. Require positive and rejection fixtures, teardown traces, hosted suite IDs at one tested main revision per child and a skill receipt for every success. Use isolated synthetic identities. Retain previous working policy when validation fails. Fail closed for protected traffic, preserve explicit Direct traffic and require fresh consent before expanding scope. Never log payloads, installed app lists or raw user identifiers.

### J36 · Identity and authorization

Requires G01. Hosted suites include windows,android,transport.

Approve each game, package, launcher, helper and server tuple with signer, version, user, device, platform, protocol and expiry. Reject ambiguous shared helpers, stale catalog generations, expired grants, substitutions and unsigned app types. Preserve the gaming-only policy. Require a separate scope decision before any standalone non-game tunnel.

### J37 · Capacity and lifecycle

Requires B02, J36. Hosted suites include transport.

Define seat versus child entitlement. Issue immutable child reservations under a device with independent generation, renew, cancel and release. Enforce plan, device and account budgets atomically. Race bulk starts, duplicates, expiry, partial grants, refunds, device loss and late callbacks. A stale cancellation must leave other children intact.

### J38 · Windows interception

Requires W01, W02, J37. Hosted suites include windows,driver,desktop.

Bind image, publisher, PID plus creation time, logon and consent generation to each flow. Exercise simultaneous UDP and TCP on IPv4 and IPv6, same origin, port reuse, helper exit, PID reuse, sleep and crash. Reject overlapping ownership. Restore filters and routes on withdrawal with unrelated sockets unchanged. Require E01 and E02 for Native.

### J39 · Android attribution

Requires D03, J37. Hosted suites include android,transport.

Represent the selected package set in one protected VPN. Verify UID, profile, signing lineage and flow ownership. Reject shared UID ambiguity and unsupported attribution. Exercise allowlist changes, direct bypass, DNS, IPv6, socket protection, package replacement, revocation, network handover, Doze and process death. Require device evidence for uninterrupted survivors.

### J40 · Core and relay isolation

Requires T04, M02, J37. Hosted suites include transport,windows,android.

Key flow tables, queues, transport choice, path scheduler, replay state and egress by authorized child and generation. Bound descriptors, memory, CPU, retry and repair traffic per child and in aggregate. Inject congestion, link loss, reordered packets and exit changes. Prove independent failover, fair service, stable exits where promised and cleanup to baseline.

### J41 · Usage reconciliation

Requires B02, J37, J40. Hosted suites include transport.

Bind worker incarnation and reservation digest to immutable child usage. Define payload versus overhead and Direct exclusions. Reconcile retries, duplicate or late reports, reset, failover, multipath duplication and lease reuse to exact child and account totals. Verify retention, deletion and redacted diagnostics.

### J42 · Consent and client lifecycle

Requires U04, J38, J39, J40. Hosted suites include desktop,android,transport.

Bind per-entry consent to scope and policy revision. Preview Direct, costs, conflicts and unavailable titles before bulk start. Exercise partial denial, standalone app eligibility, retry, disconnect one/all, restart without consent replay, profile migration and removal. Compare each displayed state and metric to the service on both platforms.

### J43 · Integrated qualification

Requires V06, J41, J42. Hosted suites include windows,driver,desktop,android,transport,benchmark.

Use overlapping and distinct endpoints with two titles, one eligible companion and a Direct control. Verify no cross-delivery or unintended capture, consent revocation, per-entry reconnect, bounded resource recovery and zero residual policy after forced teardown. Compare idle and saturated latency, loss, overhead, battery and memory to single-entry baselines. Require device and ISP gates separately.
