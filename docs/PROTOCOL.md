# Contracts under development

## Optional UDP game comparison

The authenticated Windows pipe retains connect 128, disconnect 129 and profile selection 130–134. Opcodes 144–149 select profiles 0–5 with comparison opt-in for this session. They use the same process, image, session and revision checks. Neither client enables comparison by default.

Only enable this for an approved game endpoint that supports a harmless 20-byte echo request. The player opts in for one boost. Low data mode suppresses probing. No measurement changes an active match, grants a forwarding destination or enables another app. Direct comparison reveals the direct source address to the game. Results stay on the device.

The grant authority signs ASCII `routerx/echo/1` followed by a 32-byte SHA-256 digest of the installed Windows route body or Android profile body (excluding its signature), then optionally one UTF-8 numeric alternate relay socket address. Append the raw 64-byte Ed25519 signature as `probe.signed` in the same profile directory. The entire file is limited to 256 bytes. Only provision an alternate with the same game binding, certificate trust and TLS name. The primary comes from the authenticated route. Android compares the first gameplay destination only. TCP, adaptive multipath and games without this echo capability receive no synthetic packets.

An ambiguous exchange or a response over 250 ms resets passive sampling. Discard a batch that takes more than five seconds or crosses a backward clock jump. Android clears passive samples and cancels outstanding comparisons on socket replacement. A permit unused before the replacement still requires three fresh exchanges.

After three single-outstanding gameplay exchanges on the first flow, measure one batch on independent sockets. Passive response time includes game processing and is not QUIC RTT. Each of eight rounds sends ASCII `RXG1` and 16 random bytes per path to the same signed game directly and over authenticated relay connections. Require exact replies within 250 ms, pause 60 ms between rounds and allow 1.4 seconds for parallel relay setup. No retries. Probe traffic is excluded from gameplay counters and no game payloads are retained.

The next-match recommendation defaults to direct. A relay needs all eight matched replies, at least seven paired wins and a cost advantage greater than both 3 ms and 10 percent of direct cost. Cost uses median, a quarter of the maximum excess over median and mean absolute consecutive variation. The current relay cost cannot fall below the passive median. The alternate is advisory only. Clients keep the separate relay RTT, discard the comparison on disconnect and expire the local comparison after ten seconds. These small samples cannot establish ISP-wide gains.

## Live renewal and withdrawal

The managed relay compares verified deliveries under the same nonempty lease ETag. It preserves the worker only for a later deadline on a live UDP, TCP, TLS, redundant or adaptive assignment. Peer, mode, target, version and optional adaptive weight and policy revision must match. The worker verifies the signature independently. Authoritative withdrawal stops it. A failed pull grants no extra time. Internal transit and exit credentials and the separate native DTLS executable do not use this supervisor protocol.

On Windows the operator may atomically publish a bounded (1024 bytes maximum) `lease.signed` beside `route.signed`. Sign the following concatenation using the same Ed25519 authority and append the raw 64-byte signature.

1. ASCII `routerx/windows-lease/1` with no terminator.
2. SHA-256 of the original signed route body excluding its signature.
3. Big-endian unsigned 16-bit primary proof size, then the complete signed replacement game proof.
4. Only for a paired route, the complete replacement TLS proof with the same deadline.

The original route, image, primary and any fallback proof remain installed. They establish the exact scope. A replacement must match that scope, advance the route deadline and expire no later than the image authorization. The running service rejects rollback, process change and extension after expiry. Remove the route to withdraw the assignment, including before its initial deadline. An explicit disconnect or power transition clears local consent. A fresh connect requires a currently valid signed assignment. Signing and distribution remain outside the desktop process.

Android binds updates to the active reservation and prior signed deadline. A conditional release ends that reservation even if renewal committed first. A fresh admission has an independent reference. The service stops forwarding on OS revocation. Explicit reservation release is a separate account action.

## Game grant v1

Issue only after device and entitlement authorization. The current lab injects fixture identities. The signed catalog uses compact Go struct JSON in declared field order, followed by a raw Ed25519 signature over ASCII routerx/catalog/1, one NUL byte, then JSON. One exact game, region, application digest, traffic category and transport must match. Allow gameplay, authentication, matchmaking and voice only. No wildcards or updates.

The issuer signs the raw 32-byte SHA256 of the client DER leaf followed by ASCII routerx/game/1, a space, mode (tcp, tls, udp, dtls, redundant or adaptive for a game catalog grant), a space, numeric socket address, a space and decimal expiry in Unix seconds. Append the 64-byte signature. No newline. Authority is a separate trusted raw Ed25519 public key. Go clamps TTL to five minutes and catalog expiry. Rust independently caps remaining lifetime to one hour. All credentials are runtime inputs. Use independent roots for server and client authentication.

QUIC ALPN routerx/1 carries either one bidi stream with half-close or datagrams up to 1150 payload bytes. Redundant mode dedicates one grant and process to one UDP flow with up to two authenticated legs. Prefix each redundant payload with a big-endian unsigned 64-bit sequence per direction, starting at zero. Drop previously seen and >127 behind high-water. New flow requires a new grant. No duplicate identity continuity across process restarts. Fixed redundancy may double traffic, unsuitable as default. The binary lab uses synthetic profiles and isolated documentation ranges.

## Fabric sync v1

Proposed RPC envelope in api/routerx/v1. Node identity must match the transport principal. Authoritative snapshot uses canonical struct JSON with raw Ed25519 suffix, domain routerx/fabric/1 followed by NUL, dedicated signing key. Lease ≤900s. Verify before acting. Persist the accepted generation and digest atomically before opening links. Same digest and generation permit repair after drift. Conflicts and lower generations fail closed. Never reuse expired snapshots. Missing self or key mismatch requires immediate local isolation. Revoke unknown peers and rotated keys before replacements. Stage eligible paths before draining removed healthy links. Re-run after health confirmation. Planning is implemented separately from RPC, persistent fencing and tunnel actuation.
## Two-hop transport

Direct TCP relays also negotiate `routerx/tcp-open/1` for games where a server can speak first. An authenticated readiness probe opens no stream and creates no game socket. For each accepted game connection, use a fresh connection with that ALPN, open one bidirectional stream and send the single byte 0x01 before any payload. The relay consumes exactly that byte and dials only the signed TCP destination. Missing, invalid or late commands fail before origin connect. The stream and command share one five-second deadline. Application data then passes unchanged in both directions. Legacy `routerx/1` clients still send unframed data. UDP, exit and transit listeners never advertise the new ALPN.

A transit-udp or transit-tcp grant pins one game client to a specific relay socket. The ingress uses a separate hop credential directory and a trusted server-name file. Only an exit-udp or exit-tcp listener accepts the corresponding routerx/exit-udp/1 or routerx/exit-tcp/1 ALPN. Exit grants bind the ingress leaf to one origin. No node links are issued by the game catalog. The two-hop fixture uses separate transient signing keys. Live Fabric provisioning and continuous reconciliation remain separate acceptance gates.
## Paired UDP ingress

Use `Adaptive::paired` with two approved ingress addresses on different IPs. Each worker opens a separate UDP socket. The signed listener grants select a single protocol on each hop.

| Delivery | Ingress grant and ALPN | Exit grant and ALPN |
|---|---|---|
| Active-active | `transit-aa` · `routerx/pair-aa/1` | `exit-aa` · `routerx/exit-aa/1` |
| Active-passive | `transit-ap` · `routerx/pair-ap/1` | `exit-ap` · `routerx/exit-ap/1` |

Provision a dedicated exit listener, hop identity and grant per flow. Both ingress processes authenticate to that exit with the flow's hop credential. The exit accepts at most two connections from distinct source IPs, and owns one connected origin socket until grant expiry. Each ingress grant binds the client leaf to the appropriate exit address. These internal profiles use the signed game v1 format and remain outside public catalog issuance.

After authorization and slot reservation the exit opens a bidirectional stream, writes one byte `01` and finishes the send side. Only then does the ingress do the same for the client. A missing or malformed acknowledgment fails admission within five seconds. On each hop QUIC keepalives run at 750 ms with a three-second idle timeout. No probes reach the origin. Workers retry with bounded backoff. Connection loss can drop in-flight datagrams.

Each direction uses its own unsigned 64-bit big-endian sequence followed by up to 1150 payload bytes. Both legs share a 128-position replay window per direction across reconnects. Active-active sends one copy per available leg and accepts the first arrival. Active-passive sends through slot zero when available and uses slot one during failure. Replies follow the leg that supplied the highest admitted sequence. A delayed older frame cannot switch the return route. If both legs fail, new inputs are discarded until a path is admitted. Explicit retirement invalidates pending events for that leg.

The [hosted fixture](../tests/forwarding/paired.rs) separates ingress namespaces and both sets of links. Physical carrier diversity, production credential distribution, device route binding and replacement of a failed exit remain separate qualifications.

## Ordered multipath delivery

The [client](../src/continuity.rs) and [relay](../src/multipath.rs) each keep one [delivery cursor](../src/order.rs) per flow direction. Both legs share it across retirement and rejoin. The cursor starts at zero. Replay checks reject duplicates and old sequence numbers before delivery. A packet below the cursor can never reopen a skipped gap, even if it is still within the replay window. Sequence exhaustion requires a fresh flow.

An in-order payload goes straight to the game along with any contiguous successors. A packet beyond a gap can wait up to 20 ms from admission to the local ingress queue. A timer releases buffered data even during silence. At expiry the receiver skips missing positions through the highest expired sequence and drains contiguous successors. New packets cannot extend an earlier deadline. At 32 buffered payloads the lowest sequence is released early to keep the queue bounded. These are receiver scheduling limits. OS scheduling and socket delays can still affect wall-clock delivery.

The same cursor orders replicated and adaptive data. For adaptive repair, the first admitted shard starts a separate 100 ms lifetime for its group. A repair must arrive before that lifetime ends and before delivery has advanced past the recovered sequence. A single XOR shard cannot fill two missing positions. Later originals can still complete the group within both limits. Replay and ordering state are volatile and scoped to the current flow.

The [boundary tests](../src/order_tests.rs) use a controlled clock. The [forwarding test](../tests/forwarding/ordering.rs) observes the actual game socket with two authenticated legs, including quiet intervals, duplicate parity and late originals.

## Adaptive datagram profile

Only an adaptive grant negotiates `routerx/adaptive/1`. The top bit of the 64-bit sequence identifies XOR parity over an aligned group of four. Parity covers the big-endian lengths and zero-padded data. The payload maximum is 1,148 bytes. The decoder retains 32 repair blocks. Original and recovered shards carry their sequence into ordered delivery. The low-level framing benchmark exercises the decoder separately from the delivery queue.

### Path selection

The client and relay sample each live QUIC leg on demand at intervals of at least 200 ms. Each keeps the previous counters, smoothed RTT variation, recent loss and a slower instability score. An identity change, counter reset or gap over two seconds resets the sample window. A cluster of losses in one interval estimates burst loss. It does not identify consecutive lost application packets. Estimated spare kbit/s equals the congestion window per RTT less measured UDP transmit rate, floored at zero. Neither estimator measures physical link capacity or independence.

The [scheduler](../src/fec.rs) assigns originals in inverse proportion to weighted cost, carrying fractional packet shares. It favors stability for authentication and matchmaking and penalizes jitter most for voice. A restricted leg yields to an unrestricted peer. Severe asymmetry, shared impairment or low data uses one preferred leg with hysteresis. Signed initial preferences yield to local health. Neither class nor local path selection changes the authorized destination.

### Repair policy

| Class | Repair credit per 100 original framed bytes |
|---|---:|
| Gameplay | 35 |
| Voice | 20 |
| Authentication | 15 |
| Matchmaking | 10 |

Loss of 5–79 per thousand can trigger one parity frame for the group. Loss of 80 or more, multiple losses in a sample, or an RTT spike of at least 50 ms for gameplay or voice can trigger selective duplication. Mild isolated loss, spare capacity below 512 kbit/s and queue pressure at 75% each reduce credit. Congestion, a missing leg, spare capacity below 128 kbit/s, queue pressure at 95%, shared impairment or low data suppress repairs. Credit holds at most one maximum repair frame. The [pressure matrix](../tests/adaptive_pressure.rs) counts duplicates and parity separately against original framed bytes. It excludes link, encryption, QUIC and feedback overhead.

### Optional queue feedback

On each authenticated adaptive connection the client may open one bidirectional stream. The four-byte header is hexadecimal `52 58 02` followed by a policy byte. Bits 0–1 select gameplay, voice, authentication or matchmaking in that order. Bit 2 requests low data. All higher bits must be zero. The first valid policy fixes the return policy for the grant. Before negotiation the relay uses gameplay defaults. `Adaptive::start` defaults to gameplay and `Adaptive::classified` takes an explicit approved class.

The client sends one `?` byte and waits for one unsigned byte from 0 to 100. The relay reports peak occupancy across the leg's 32 slots and the shared 64-slot forwarding queue sampled at admission. This describes forwarding pressure, not server CPU. Each endpoint spaces reports by at least 500 ms. Reports expire after two seconds. An unsupported, invalid or stalled stream leaves local measurements in control. No game payload, endpoint address, credential or player identifier enters a report. Samples remain in memory. Feedback never enters the game socket.
### Protected ingress selection

The client times existing version 3 queue and receipt exchanges on each authenticated connection. The last 100 responses yield nearest-rank p50, p95 and p99 and mean absolute adjacent variation. A two-second gap or new connection resets the window. These measurements describe ingress feedback only. They never enter game RTT or direct-versus-relay comparisons.

The live scheduler adds 30% of the p95 excess over the median, 20% of the p99 excess and the mean variation to local QUIC cost, rounded down to milliseconds. Each 512 kbit/s of measured UDP transmission adds one millisecond up to two, below the voluntary switch margin. Window headroom, queue saturation, jitter, stability, loss bursts, class and optimization still apply. Shared impairment or identical canonical addresses suppress splitting and repairs. Missing, future or expired reports cannot authorize a standby, repair, trial or fallback. An already admitted incumbent may continue on local measurements. Replacement of either connection cancels a trial.

The signed Windows `routerx/windows-endpoint/5` adaptive envelope uses version 2 fields through the backup address, followed by three space-separated region labels for the game, primary coverage and backup coverage. Each label matches `[a-z0-9][a-z0-9._-]{0,62}`. Require at least one exact match. Only matching slots can start a worker, even during outage or when the signed weight favors another slot. Original slot numbers, adaptive protocol checks, grant, game and mapping remain pinned. Older envelopes retain their original scope.

## Optional Iranian access cohorts

The platform accepts JSON POSTs under `/v1/isp/` with the player session cookie, TLS, the usual same-origin controls and `X-RouterX: 1`. Limit bodies to 1024 bytes. The feature starts disabled. A client must obtain informed consent before measurement. It must discard unsent reports on withdrawal and use local measurements whenever advice is unavailable.

| Operation | Body and effect |
|---|---|
| `enable` | `{"Consent":true}` creates a random participant key for this account. Repeating it preserves the original consent time. |
| `disable` or `erase` | `{}` removes consent and all linked votes atomically. A new opt-in creates a new key. |
| `advice` | Supply `Lease`, `Access` and `Provider`. Returns `Route` (local, primary or reserve), `Slot`, `Confidence` and a coarse `Participants` band. |
| `sample` | Supply the advice fields and `Report` containing Unix seconds `End` and matched `Primary` and `Reserve` windows. |

Advice and submission require the enrolled mTLS device and one active signed adaptive gameplay delivery with a catalog pair. Clients choose the coarse Iranian access class (fixed, mobile or regional) and a stable provider number 1–64 within that class from an agreed deployment directory. Never infer provider or location from IP. Unknown providers stay local. Directory assignment and physical calibration require separate field work. The platform derives the scope from the signed catalog and game rule, including revision, target, region, application and ordered pair. Republish after a pair change.

Compare the same approved endpoint over both legs with equal `Count` of 20–100 observations, `MedianMS`, `P95MS`, mean adjacent `JitterMS` and `LossPermille`. Reject missing fields, loss at or above 300 per thousand, future, pre-consent or over-60-second-old reports and mismatched reporting slots. Cost is the integer average of median and p95 plus jitter and twice loss per thousand. A vote needs a gain over both 5 ms and 10% of the worse cost. Otherwise store a tie.

Store only the random key, coarse provider and access class, policy scope digest, day, three-hour slot (fixed UTC+03:30) and one direction per account per slot per day. The consent table permits deletion, so the data remains pseudonymous. No raw metrics or device identifiers enter the vote table. Expire after 14 reporting days including today. A minute sweep removes up to 4096 expired rows per pass. The API limits new requests by source to 15 per minute in memory, except withdrawal and erasure. Shared access may hit this limit. Retry after 60 seconds.

Use the latest vote per other participant within the same scope, provider, class and slot. Require at least ten, three distinct reporting days, three recent votes from today or yesterday and 75% agreement including ties in the denominator. Return only the 10+ band on consensus. Otherwise return local without a count. Self-reported quality and access are subject to selection bias. Consensus is descriptive and cannot grant a route, override live safety checks, change signed policy or establish measured carrier performance.

## Reliable stream fallback

A tls grant permits only TCP application data. Require mutual TLS 1.3 with routerx/stream/1 ALPN, verified client leaf and unexpired assignment before dialing the game. Never translate UDP into a reliable stream. Changing protocol requires a new signed flow. Bound handshakes and origin connect to five seconds each, 64 concurrent sessions per listener and signed expiry.
## WireGuard Fabric adjacency

routerx-link runs in a dedicated namespace. A separate signed 15-minute-or-shorter WireLease specifies a single IPv4 /32 or IPv6 /128 remote, local public key, peer, underlay, listen port, direction and one permitted UDP relay port. Kernel nftables denies forwarding and expires the port independently of process lifetime. SIGTERM removes the owned rxwg0 link and table. The service refuses existing objects. A hard crash requires cleanup in the disposable namespace. Node provisioning of live keys is pending. See [WireGuard namespaces](https://www.wireguard.com/netns/).
## Adaptive grant weights

For adaptive catalog entries with an optional Pair, admission reads the last committed policy for that identifier in the seat transaction. Missing, future or older than five minutes falls back to version 1. A version 2 body uses the same 32-byte peer digest followed by UTF-8 "routerx/game/2 adaptive target expiry primary revision" and the same Ed25519 signature envelope. Primary is an integer 20 through 80 and revision is positive. Other modes reject version 2. Operators must provision both ends with readers supporting version 2 before enabling Pair.

The Windows endpoint policy binds the ordered legs and the hash of the grant. The first four certificate digest bytes modulo 100 select the initial leg against the primary percentage. This spreads similar sessions across devices, without splitting each flow by percentage. Apply once within the first two seconds when both legs are healthy. Measured local cost, disconnection and congestion override the hint. A policy never grants access to an address.

## Native Fabric pair planner

A trusted operator can generate a complete generation on the signing host with the native control binary. The long-running controller and enrolled nodes need the Fabric public key. Keep the signing seed off those hosts.

```sh
routerx-control plan "$APPROVED_REQUEST" "$FABRIC_PUBLIC_KEY" "$NEW_SNAPSHOT" < "$PROTECTED_SIGNING_SEED"
```

Supply immutable approved input and an unused output path in a private directory. Use a protected runtime file for the raw 32-byte signing seed and an independently trusted 32-byte public key. The planner verifies the key match, checks both lease directions and the outer signature with the existing consumer, then writes a new mode 0600 file. Deployment still requires distributing the new signed generation using protected configuration. The command never changes the active plan or an existing file.

The request is the compact Go JSON encoding of [PairRequest](../control/internal/fabric/planner.go). Preserve struct field order and use 32-element byte arrays for the public identity fields. Unknown fields, alternate encodings and duplicate keys are rejected. Only the approved provisioning system should assemble the request.

- Generation must exceed the generation on receiving nodes. NotBefore and Expires are Unix seconds covering the signing time, with at most 900 seconds between them. Port is the single permitted relay service port.
- Members supply Node, Pool, WireKey, Overlay and Underlay. Node contains ID, Region, Role, PublicKey, State and MaxLinks. PublicKey is the enrolled certificate public-key information digest. WireKey is the separate WireGuard public key. Supply a unique private IPv4 or IPv6 ULA overlay and a unique literal underlay address and port for each member.
- Use only ingress and egress roles. Every member of a pool must be authorized to pair with every opposite-role member of that pool. Separate pools isolate incompatible policies. Draining and quarantined members never receive a new lease. Valid states are active, drain and quarantine.
- For a fresh plan, the planner orders nodes by identifier, assigns same-region exits first, then uses spare active exits in the same pool. It preserves one adjacency per node and rejects the whole request if any active ingress lacks a peer. Region preference is a configuration decision. It does not measure latency, guarantee path independence or implement make-before-break switching.

Generation allocation and enrollment data freshness remain the operator's responsibility. The planner does not verify external inventory ownership. Use distinct generations and preserve the signed input history. The receiving agent enforces replay protection. Reassigning an active pair may interrupt a session.

### Preserving a pair during pool changes

To continue an existing assignment, provide the exact prior signed bytes and set PreviousSHA256 in the new approved request to their lowercase SHA-256 digest. Use the same input format with PreviousSHA256 after Members. Omit this field for a fresh plan. Never omit it to work around an unexpected continuity failure.

```sh
routerx-control plan "$APPROVED_REQUEST" "$FABRIC_PUBLIC_KEY" "$NEW_SNAPSHOT" "$PRIOR_SNAPSHOT" < "$PROTECTED_SIGNING_SEED"
```

The previous generation must still be valid under the pinned authority. The new generation must be exactly one greater. The signer retains eligible pairs first and then fills vacancies using the region policy. Prior membership cannot override a new quarantine, drain, pool restriction or identity change. A changed endpoint or key requires a new assignment. The planner uses authorized state and has no independent observation of packet health.

An agent that receives the same signed link with a later expiration can update the existing interface in place. The privileged helper checks the signature and local identity again. Only the expiry may change. It replaces the existing timed service-port element in one kernel transaction before rescheduling its own shutdown. A changed peer, port, direction, key or address still requires teardown and reconfiguration. Missing updates do not extend a lease. An expired assignment cannot be renewed in place.

This path requires new approved input before expiry. Operators still need an inventory source, a trusted signer and a way to distribute the generation. Fully unattended fleet renewal and continuity through egress failure remain open.
## Resolving approved members from enrollment

A trusted operator can generate the planner input without transcribing key material. Create a fresh private directory with mode 0700 containing the database connection file database and the pinned issuing CA certificate node-ca.pem. Send canonical JSON on standard input, with field names in this order.

- Generation, NotBefore, Expires, Port, Members, then optional PreviousSHA256 for continuity.
- Each member contains ID, Region, Role, State, Pool, Overlay and Underlay in that order. Use approved address values from protected inventory. Each member has one link slot in this profile.

```sh
routerx-platform discover "$PRIVATE_DIR" < "$APPROVED_INVENTORY"
routerx-control plan "$PRIVATE_DIR/pairs.json" "$FABRIC_PUBLIC_KEY" "$NEW_SNAPSHOT" < "$PROTECTED_SIGNING_SEED"
```

Include the prior snapshot as the final argument to plan when continuing an assignment. The discovery query resolves only the requested IDs from one database snapshot. It requires a redeemed enrollment and a current client certificate under the pinned CA that covers the entire requested window. The certificate must bind the ID, TLS identity and WireGuard public key. An absent, repeated or conflicting identity rejects the operation. Output is exclusive and remains private. Validate the approved inventory on the trusted signing host. Enrollment cannot assign roles or activate links on its own. Use [native publication](../deploy/README.md) to distribute the verified result.

## Transport eligibility contract 1

Before reserving an account seat the platform checks the selected game mode against an optional authenticated offer. Admission accepts Capabilities (up to 16 unique profile strings of at most 48 bytes each) and MinimumTransportVersion (unsigned 16-bit). For legacy modes, a missing or null list with a zero floor preserves the original exact-mode v1 call. The [native UDP profile](../transports/dtls/README.md) always requires an explicit dtls13-datagram/1 offer and a version floor of 1. The issuer, delivery verifier and worker distinguish dtls from udp. Neither may renew or substitute for the other. An empty list explicitly rejects every profile. A nonzero floor requires an offer. There is no automatic downgrade or substitution of TCP for UDP.

| Signed mode | Required profile | Meaning |
|---|---|---|
| udp | quic-datagram/1 | One approved datagram binding |
| dtls | dtls13-datagram/1 | One mutually authenticated DTLS 1.3 association with a separate signed proof |
| tcp | quic-stream/1 | Stream relay, separate explicit-open negotiation where supported |
| tls | tls-stream/1 | Authorized TCP over mutual TLS |
| adaptive | adaptive-datagram/1 | Adaptive protected datagrams |
| redundant | redundant-datagram/1 | Replicated datagrams with deduplication |

For explicit offers the Profile reply names the compatible entry. It is advisory. Enforce the signed mode, peer binding, application scope, deadline and actual handshake independently. A mismatched offer fails admission before reservation. HTTP denial remains generic. The authenticated metrics endpoint exports routerx_transport_decisions_total with bounded result values compatible, unsupported, downgrade, malformed and missing. These count profile checks, not active sessions.

Fabric Sync uses the existing NodeReport.capabilities field. Upgrade agents before enforcing the new controller. Agents declare plan/1 and wireguard/1 for the supported signed lease formats. A signed WireGuard assignment requires both. A plan without a local wire requires plan/1. Old reporters without plan/1 receive FailedPrecondition. Identity and signature checks precede compatibility and the agent must independently verify any received snapshot. Profile support does not establish kernel readiness, key availability, path health or entitlement. Monitor actual link reports. On failure drain affected links and restore a compatible agent and controller together while retaining the generation fence.

### IPv6 overlay extension

A signed link can use a matched pair of private IPv4 hosts or IPv6 ULA hosts. Each IPv6 assignment additionally requires wireguard-ipv6/1 in the agent offer. No delegated prefix, mixed overlay family, zone, mapped IPv4 address or overlay used as an underlay endpoint is eligible. Keep both underlay endpoints in the same family. An IPv4 underlay can carry an IPv6 overlay. The actuator installs a single /128 destination, applies IPv6 source and destination restrictions before link activation and retains the exact signed UDP service port. Other ingress and egress on the interface and all forwarding remain denied. A key change requires replacement of the link and new signatures.

### Mobile capability acknowledgment

Deploy the platform before upgrading Android clients. The device requests X-RouterX-Profile with quic-datagram/1 on mobile-start GET and POST. It requires a unique matching header on successful responses. A missing or invalid acknowledgment cannot activate a game. Mixed, duplicated or unsupported requests fail before the single-use approval is consumed. A legacy client without a profile remains limited to the original signed UDP selection. Device authentication, consent, limited lifetime and independent signed grant checks remain required.

### Operator-approved peer sets

A dedicated native routerx-link instance can use one complete peer set instead of a single lease. Use this only inside the private fabric. One interface accepts 2–16 distinct remote host routes under the same local identity, direction, local address, listen port, service port and expiry. No two peers may share a public key, overlay or underlay endpoint. No endpoint may overlap any overlay. Every peer must be approved for the same isolated workload. Each peer retains its own WireGuard key and host-sized AllowedIPs. Forwarding stays denied.

The offline input is a canonical JSON object with a Peers array of WireLease objects in [declaration order](../control/internal/fabric/wireguard.go). Use the protected offline signer with the wire-set command, request path, fabric public key path and a fresh output path. Supply the seed through the existing protected input channel. Never pass secrets as arguments. The signer binds membership and ordering together under the routerx/fabric/wire-set/1 domain with a NUL delimiter. Maximum signed size is 16 KiB. The verifier rejects substitutions before creating an interface. Stage the verified output as wire.signed in the worker's protected credentials directory.

Each set has a maximum lifetime of 900 seconds. WireGuard may rekey independently during that period. Rotate static identities or change membership by draining and replacing the standalone worker with an approved set. Never reuse expired credentials.

### Managed peer sets

The optional final field `MaxLinks` in an approved role defaults to one. For an ingress it specifies the required number of distinct exits. For an egress it caps incoming adjacencies. Each tenant needs its own operator-controlled pool and distinct node identities. The planner considers only active nodes in the same pool with matching overlay and underlay families. It chooses the largest remaining exit capacities first, then prefers previous peers, the same region and stable IDs. Insufficient capacity fails the entire request.

With one link per active node the original pair format remains in use. For larger sets, every active member must announce signed capability version 2 with capacity from 2 to 16. The approval cannot exceed that capacity. Upgrade agents and the controller before enabling sets. Each Sync offer for a set snapshot requires `wireguard-set/1` alongside the existing plan, wire and applicable IPv6 profiles. Incompatible offers fail before the local generation changes.

The signed snapshot carries a `Sets` map keyed by node ID. Each value signs the pool and ordered peer leases under the NUL-terminated `routerx/fabric/managed-peers/1` domain. Each proof is limited to 16 KiB and the whole snapshot to 1 MiB. Both endpoints must agree on keys, hosts, ports, direction and expiry. The worker verifies its local proof independently. Only an expiry extension with unchanged pool, membership and routes refreshes in place. Each peer has a host route and an independent WireGuard session on the shared namespace interface. Losing that interface affects all its peers.

### Scheduled Fabric generations

The optional link-report field `LoadPct` carries Linux one-minute load per available processor, capped at 100. It measures runnable and blocked work. Missing load cannot qualify a scheduled route. Only authenticated observations matching the current snapshot digest and less than 15 seconds old are eligible.

The scheduler runs at reconciliation. It respects operator restrictions and isolates stale, missing or unhealthy members. At 90 percent load it drains an active node. Recovery requires unassigned reports below 75 percent spanning at least five seconds. New nodes bootstrap without admitting games until both ends report recent handshakes. Available slots take priority. Among equally capable exits, keep the incumbent unless load improves by more than ten percentage points. An ingress with too few compatible exits is quarantined without borrowing capacity from another pool.

Admission locks the signed head in the seat transaction. A bound route must outlast the seat and every assigned peer must be healthy. Reconciliation checks the complete worker proofs at both ends of each reserved link. Identical proofs and unchanged memberships with extended expiry can continue. Other changes wait for release. The worker checks its signed host routes every second and adds missing routes without replacing conflicting entries or extending the signed lifetime.

### Configured Windows TCP transport selection

The optional routerx/windows-endpoint/3 envelope follows the version 2 address family and endpoint fields, then adds a decimal QUIC setup deadline in milliseconds (250–3000) and the hexadecimal SHA-256 digest of client/fallback.grant. The operator must sign the entire envelope and both grants. The primary proof permits TCP over QUIC with explicit stream open. The alternate must authorize mutual TLS to the same game and certificate, covering the signed route lifetime. Both modes use the same signed relay host, port and identity. Any removal or mismatch invalidates the combined binding. Versions 1 and 2 retain their existing behavior.

Only a game socket accepted under the process gate can initiate selection. A new socket tries the authenticated explicit-open QUIC profile within the signed time budget. A timeout before stream open permits one TLS attempt. A returned authentication or protocol error, an already opened stream or a UDP game cannot switch modes. Keep the four-flow resource ceiling and never race two origin dials. An existing TLS flow continues when UDP recovers. No QUIC measurement is attributed to TLS. This covers configured Windows TCP only. Automatic ranking across other client and game profiles remains T04.

The optional routerx/windows-endpoint/4 envelope inserts a signed minimum probe time between the maximum and the TLS grant digest. The minimum must be between 250 ms and the maximum. Older versions keep their fixed policy. Each new stream still attempts QUIC. Two consecutive timeouts with successful authenticated TLS setup within 30 seconds permit a shorter wait for a new connection. Use half the maximum, or a quarter when two or more slots are busy. Allow at least three times the slower recent TLS setup, respect the minimum and never exceed the maximum. A completed QUIC result or failed TLS setup clears the evidence. Late results cannot replace decisions from newer flows. Route replacement discards all history. These are setup observations only and do not estimate game latency.

## Enrolled Fabric identities and containment

Discovery now sets the optional signed `Enrolled` flag on the pair request and snapshot. Upgrade both endpoints before switching. Earlier canonical decoders reject the additional field. The Protobuf Sync contract stays unchanged. A controller with `enrollment.database` serves only enrolled generations. A controller without it rejects enrolled generations. Never share a signing root or a node CA with the legacy static profile. Never republish an enrolled profile through a legacy controller. Retain the publication history and agent generation fences.

### Rollout

1. Migrate the primary with the platform migration role. Stop old issuer replicas before the switch. The first successful issuance or renewal pins the node CA public key. Confirm the pin against protected inventory before enabling joins. Use a single authoritative primary and synchronized clocks. A lagging read replica can reauthorize a retired identity.
2. Provide the controller with a private `enrollment.database` credential under its configuration directory and regenerate the unit. Use a dedicated login with only SELECT on node, public_key, wire_key, current_leaf, used and valid_until in the enrollment table. Use peer authentication over a protected local socket or authenticated TLS. Keep the node CA private key off the controller. Its `trust.der` must trust the node client issuer. Agent `trust.der` continues to authenticate the controller server independently.
3. Issue a new approved generation from discovery. Check the exact signed marker, successful pulls, current leaf, reciprocal keys, route delivery and monitoring before enabling traffic. The controller checks the enrolled leaf on every call, including an established TLS connection. Both ends check the enrollment of each directly attached peer through Sync. The platform checks the same adjacency for enrolled link reports and scheduled seat reservations. A failed enrollment lookup denies service. Use a separate offline operator role for revocation and CA changes.

### Node compromise

Run `routerx-platform revoke-node PRIVATE_DIR` with a mode 0700 directory holding the protected database credential, approved `node.id` and original signed `join.csr`. Verify the request independently. Commit retires both keys, removes the enrollment, its capability and last report, and prevents renewal or reuse of either key. An exact retry is safe across same-name replacement. The operator should retain the request digest and event time for the lifetime of the trust domain and audit the command separately. Avoid recording leaf contents, private keys or vouchers. Preserve retirement state across backups and failover. If its freshness cannot be established, isolate that deployment until the revocation history is reconciled.

Enrollment reads starting after commit reject the old identity immediately. An in-flight read can finish under its previous authorization. Healthy agents poll three seconds after a successful pass. An explicit denial stops the entire local worker, including other peers sharing the interface. In the hosted two-node fixture require withdrawal of the honest peer within ten seconds. This is a fixture limit. During a control partition or retry backoff the outstanding signed lease limits access to **at most 900 seconds** from issuance, subject to clock error and kernel rule installation latency. No failed pull extends it. The independent nftables timeout gates data even if the worker stops responding. Require an honest enforcing peer, a functioning kernel and a trusted Fabric signing key. Neither a compromised host nor two colluding peers can be forced to erase their local keys. Isolate the underlay separately when faster containment is required.

Rebuild a compromised node on a clean host. Generate both keys again, approve a fresh CSR and redeem a new invitation. Do not copy a cached renewed leaf. Preserve the last trusted generation fence, replace the operator CSR pin under independent review, refresh the capability, then publish a higher generation. Recheck traffic before admitting sessions. Old assignments remain unusable with the replacement keys.

### Node issuer compromise

Use a maintenance window. This is an intentional outage for **all enrollments in the database**. Freeze invitations, stop admission and isolate affected links. Stage a distinct Ed25519 self-signed node CA with certificate-signing usage and over 24 hours of validity. Verify ownership of its key offline. Run `routerx-platform rotate-node-ca PRIVATE_DIR` with the operator database credential and public certificates `previous-node-ca.pem` and `node-ca.pem`. A stale previous pin or reuse of any retired issuer key aborts the transaction. The cutover invalidates pending vouchers and retires all issued node keys. Stale issuer processes cannot redeem or renew.

Replace the platform issuer pair, controller client trust and agent enrollment pins through authenticated provisioning. Restart affected services and re-enroll with fresh node keys. Use the same monotonic publication process as individual recovery. A failed recovery requires another forward rotation. Never restore an older issuer or stale primary to resume service. This procedure rotates the node credential authority only. It does not repair compromise of the separate Fabric signing seed or server TLS authority.

### MatchShield loss of the game mapping

For optimized gameplay, both legs use the existing version 3 feedback exchange. The first accepted mapping stays pinned. The surviving relay retains the game socket, sequence space and replay checks across access changes. The client keeps its scheduler and decoder. A new socket generates a new identifier even with the same grant, address and certificate. No socket state or TLS secrets are replicated between processes.

After admission, the first observation of zero live legs starts a 12-second recovery window, separate from QUIC failure detection. During recovery the client discards new inputs. Only a live leg admitted to the original mapping before the deadline restores service. Callers must drive next_event. At expiry, send and next_event return SessionLost, stop retries and discard queued replies. Create a fresh authorized flow to play again. Never replay previous inputs or route them directly.

For TCP and UDP mobility a closed QUIC connection ends that flow. Observe connection().closed() for the transport cause. A subsequent network_changed call returns SessionLost. No TCP redial or UDP replay occurs. Neither an idle timeout nor loss of both paths proves a particular node failed. Legacy unconfirmed and paired profiles do not negotiate this mapping guarantee.

### Next-window weight review

An admin adjustment can return a transient Forecast for the next three-hour UTC slot.
StartUTC is Unix seconds. Preferred describes historical pair direction. AtRisk names
the currently favored leg only when the preference reverses. Days counts non-tied
daily majorities for the same pair and ordered transports over the last 14 completed
UTC days. Require three days, at least one of the last two and 75% agreement.
AgreementPct is observed agreement rounded down, not a probability of failure.
A reversal caps the adjustment at one point in its original direction. Holds,
incidents and rollback have no forecast. Rollback removes the vote. The forecast
predicts relative preference, not absolute latency or an outage.
