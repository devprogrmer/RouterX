# RouterX 0.0.1 · implementation contract 1

This is the deployed-interface design for the engineering tree at 18d168a. There is no production deployment. [Target design](ARCHITECTURE.md) and [delivery scope](engineering/REMAINING_WORK.md) still govern the outstanding work. The tagged file set below fixes field order, types, constraints and handlers at that revision. Update this contract with changes to those boundaries. Retain old decoders during migration or explicitly reject incompatible peers. Never reinterpret an existing signed domain, field number, mode or privilege. Use a new major version for a breaking change.

## Trust and data flow

```text
Local unprivileged user | privileged OS service | tenant boundary | game network

Tauri 2 + React -> local Game.v1 pipe -> Windows service -> configured bridge --+
Compose -> user consent -> per-app VpnService -> JNI Rust UDP adapter ---------+
                                                                             |
   signed grant + client leaf -> authenticated ingress -> optional transit -> exit -> bound socket
                   no grant -> no new relay flow               |
                       revocation / expiry -> retire worker and close flow

Separate authorities
Browser -> HTTPS platform -> PostgreSQL (entitlements, leases, reviews)
Native certificate + authorization -> platform -> signed endpoint grant -> managed worker
Node mTLS -> Fabric.Sync -> signed generation -> agent -> native link / WireGuard peer
Node telemetry -> operator review -> bounded weight change -> future grant
```

The diagram shows permitted interactions. No uniform multi-hop client selector exists yet. Browser content cannot issue arbitrary OS commands. A desktop request is intent, a service response acknowledges a command, and only observed game delivery is evidence of acceleration. The configured Windows bridge requires a cooperating destination. Driver staging and redirect context checks remain separate until W01. Android deployment is limited to the admitted UDP profile and tested family. A key reference or enrollment offer alone grants no traffic privilege. Other apps, stale sessions, unapproved targets, downloads and unknown identities must stay outside the accelerator. Stop and surface failures where a protected session cannot safely revert.

## Versioned contracts and compatibility

* **Windows Game.v1** · [control.cpp](../windows/service/native/control.cpp) and [service loop](../windows/service/src/main.rs). One local message of 37 bytes carries opcode 128 (automatic), 129 (stop) or 130–134 (low data, lowest latency, maximum stability, competitive, balanced), four bytes of game PID and 32 bytes of binding revision. The one-byte reply echoes the accepted opcode or zero. Bound connected wait is three seconds. The executable and session checks are independent of the message. Unknown or malformed requests cannot grant access. W01–W06 still govern production interception, lifecycle and installation.
* **Android private ABI 1** · [GameService](../android/app/src/main/java/net/routerx/mobile/GameService.kt) and [native adapter](../android/native/src/lib.rs). The service owns permission and lifecycle. Keep Kotlin and its JNI library in one package revision. A failed signature check, empty allow-list or failed upstream protection must abort activation. Do not upgrade either half independently. See [Android](ANDROID.md) for qualification limits.
* **Game v1** · [protocol profiles](PROTOCOL.md), [grant parser](../src/grant.rs) and [issuer](../control/internal/catalog/sign.go). The original three basic modes are a subset. The current kind set is Tcp Tls Udp Dtls Redundant Adaptive TransitActive TransitPassive ExitActive ExitPassive TransitUdp TransitTcp ExitUdp ExitTcp. The signed peer digest binds an exact socket, mode and absolute expiry. Adaptive weighting is part of the signed input. Reject trailing fields and expired proofs. Only a new verified UDP proof for the same binding can extend the managed UDP deadline before expiry. [Native DTLS](../transports/dtls/README.md) requires its own signed mode, explicit profile and fresh association after a translated port change. A QUIC grant cannot authorize that worker. This does not provide restart continuity or universal key rotation.
* **Transport v1** · [tunnel](../src/tunnel.rs) and [stream](../src/stream.rs). Declared negotiation identifiers are routerx/1 routerx/adaptive/1 routerx/pair-aa/1 routerx/pair-ap/1 routerx/exit-aa/1 routerx/exit-ap/1 routerx/tcp-open/1 routerx/exit-udp/1 routerx/exit-tcp/1 routerx/stream/1. Each peer must implement the matching profile. The 1150-byte packet ceiling does not establish dynamic PMTU handling. Reject mismatches and require a separately authorized grant for another transport. WireGuard in the fabric is link-level, separate from the end-user application grant.
* **Fabric routerx.v1** · [protobuf](../api/routerx/v1/fabric.proto). Sync takes NodeReport with node_id 1, applied_generation 2, applied_sha256 3, capabilities 4, healthy_peers 5 and optional pair_capabilities 6. Assignment carries signed_snapshot 1 and retry_after_seconds 2. Authenticate identity separately from reports. Reject stale generation, invalid digest, signature or expiry. A retry hint cannot authorize an assignment. Preserve field numbers and reserve retired ones.
* **Pair inventory (J04)** · PairCapability carries profile 1, address_family 2, delivery 3, can_initiate 4 and can_respond 5. PairWorkload carries profile 1, minimum_version 2, address_family 3 and delivery 4. PairDelivery defines PAIR_DELIVERY_UNSPECIFIED 0, PAIR_DELIVERY_DATAGRAM 1 and PAIR_DELIVERY_STREAM 2. A report may omit inventory for legacy sync. Limit offers to 16 unique profile, family and delivery combinations, each with at least one role. Match the exact wireguard/1 datagram profile, policy version floor, family 4 or 6, legacy capabilities and ordered roles on both authenticated peers. No inference from client transports. Missing inventory, unknown combinations or a higher floor yield no candidate. A candidate still requires a separate authorized preflight and signed assignment.
* **Platform HTTPS v1** · [HTTP routing and request handling](../control/internal/platform/api.go), [operating contract](PLATFORM.md) and [store](../control/internal/platform/store.go). The versioned action endpoint accepts POST JSON. Distinguish browser session and administrative role checks from device-certificate and enrollment paths. Explicit methods take precedence over action dispatch. Keep unknown actions denied. Never cache sensitive profile or enrollment responses in a public intermediary. Use consistent additive responses and version incompatible methods. The following inventories pair with the field definitions and constraints in the linked source.

```text
GET /metrics
POST /v1/privileged/enrollment
POST /v1/privileged/replacement
POST /v1/privileged/assert
POST /v1/privileged/security
GET /payment-return/{attempt}
GET /return/{attempt}
POST /return/{attempt}
GET /health
GET /
GET /v1/mobile-start
POST /v1/mobile-start
GET /v1/mobile-profile
POST /v1/mobile-profile
DELETE /v1/mobile-profile
GET /v1/relay-grant
POST /v1/relay-usage
POST /v1/windows-booking
POST /v1/link-report
POST /v1/admin-catalog
POST /v1/admin-catalog-preview
POST /v1/admin-catalog-approve
POST /v1/admin-catalog-withdraw
POST /v1/enroll
POST /v1/renew
POST /v1/node-capability
POST /v1/isp/{operation}
POST /v1/{action}
```

The two TLS return routes consume bounded query or form hints without session credentials. Only a dispatched attempt with a stored reference can trigger independent provider verification. A duplicate may acknowledge an existing result. The authenticated checkout status remains authoritative. E06 remains closed.

The action set is trial-android trial-windows trial-claim trial-status trial-activate-paid admin-refund-policy windows-challenge windows-enroll player-center player-alerts player-read player-signout player-revoke player-stop player-draft player-save player-discard follow-up inbox ack retry-notice admin-resolve admin-relief admin-preview-relief admin-approve-relief admin-campaign admin-expire-discount checkout admin-gateway admin-gateway-reload admin-checkout-policy admin-trial-policy admin-trial-review checkout-ticket checkout-open checkout-status register recover login lease device admission logout me player-summary player-history history-enable history-erase phone-challenge phone-prove phone-status phone-install submit-phone-key cancel-phone-key download-phone-key phone-setup allow-mobile-start cancel-mobile-start end-play revoke order ticket dashboard admin-end-play admin-stop-renewal admin-publish admin-revoke admin-overview admin-pair-prepare admin-pair-check admin-pair-retest admin-pair-cancel admin-weight admin-rollback admin-quarantine admin-recover-node admin-plan admin-discount admin-reply admin-block.

The operator dispatcher additionally handles admin-refund-submit (support), admin-refund-initiate and admin-refund-finance (billing), and admin-refund-own, admin-refund-single, admin-refund-approve and admin-refund-dispatch (owner). Each mutation consumes a fresh WebAuthn proof bound to the action and full request body. Only full refunds on supported adapters qualify. An owner exception requires an explicit protected policy, every limit, and both aggregate and individual checks. Financial authority never comes from MCP.

The rx_refund_policy table stores prospective versions. Each row in rx_refunds binds one sale, buyer, receipt reference, reason, amount and policy. The rx_refund_history journal records its state changes. A dispatch reservation becomes uncertain before contacting the provider. The settlement importer reconciles signed reversals without authorizing another dispatch.

The owner manages admin-notice-policy and admin-notice-test. The rx_notice_routes table stores versioned channels and schedules. The rx_notice_delivery queue and rx_notice_history journal separate submission, failure and delivery from financial execution. Critical events always retain an internal message. [Refund coverage](engineering/Y07_COVERAGE.md) lists the hosted fixtures and remaining external limits.

The player-center read returns a bounded view of the authenticated player's subscription, plans, orders, devices, sign-in sessions, play reservations, notices and support history. It does not consume a delivery attempt. The native clients receive one-way references for device and session actions. The player-revoke, player-stop and player-signout operations require consent and recheck ownership. A player cannot terminate the current sign-in through the remote session operation. The player-read action acknowledges only the caller's notice. The player-alerts preference defaults off and remains separate from OS permission.

The rx_support_drafts table holds one explicitly saved support draft per player. The player-draft read returns an empty object if absent. The player-save and player-discard operations require consent and compare the saved version to prevent stale clients from overwriting or deleting newer work. Saving a follow-up also requires an open ticket owned by that player. Neither operation submits a message.

The player-history action uses the authenticated player only. Reads return enabled, more and up to 20 signed game IDs with exact decimal week and month byte totals. The windows include the current UTC receipt day and six or 29 prior days. Missing or direct traffic is excluded. Both history-enable and history-erase require explicit Consent and reject a supplied nonzero Target. Only new signed bookings after opt-in contribute. Erasure removes the mapping and aggregates without resetting relay accounting.

The player-summary action requires a player session. It returns active, until (Unix seconds), seats, devices, leases and open ticket count using the server clock. It does not expose device identifiers or grant a lease. Pairing and admission still require device credentials. Both clients must distinguish missing credentials from an inactive subscription.

**PostgreSQL 001 + 002** · [base](../control/internal/platform/001.sql) and [extensions](../control/internal/platform/002.sql) define the schema. The additive [billing migration](../control/internal/platform/billing.sql) preserves v1 day plans and uses calendar terms when months are set. Keep migration and runtime roles separate. Require an isolated restore rehearsal before incompatible changes. Never discard live orders, audit history or revocations to restore an older binary.

The TLS ingress also advertises v1 on the root of that version and dispatches [Accounts RPC methods](../api/routerx/v1/accounts.proto) through the same bounded account handlers. See [compatibility](engineering/B01_AFTER.md) and the [gateway contract fixture matrix](engineering/B03_AFTER.md).

| Data boundary | Tables |
|---|---|
| Gateway selection and dispatch | rx_gateways rx_checkout rx_checkout_policy rx_expired_checkouts |
| Trial policy, grants, review and expiring evidence | rx_trial_policy rx_trial_grants rx_trial_windows rx_trial_reviews rx_trial_signals rx_trial_history |
| Billing and notifications | rx_codes rx_campaign rx_rewards rx_credits rx_notices |
| [Support and incident compensation](../control/internal/platform/support.sql) | rx_thread rx_relief rx_affected rx_relief_history |
| [Device and seat policy](../control/internal/platform/access_policy.go) | rx_access_policy rx_policy_membership rx_device_history rx_paid_periods |
| Identity and reservation | rx_accounts rx_initial_owner rx_identity_cases rx_identity_officers rx_identity_attestations rx_staff_invitations rx_trustee_rosters rx_owner_recoveries rx_recovery_recipients rx_replacement_reviews rx_replacement_grants rx_owner_permits rx_privileged_keys rx_security_requests rx_sessions rx_personal_challenges rx_personal_keys rx_devices rx_leases rx_meter rx_meter_worker rx_history_consent rx_history_scope rx_history_daily |
| Optional ISP consent and coarse votes | rx_isp_consent rx_isp_votes |
| Commercial obligations | rx_plans rx_discounts rx_orders rx_events rx_tickets |
| Operations and review | rx_weights rx_incidents rx_route_history rx_weight_reviews rx_link_reports rx_pair_reviews rx_fabric_heads rx_fabric_reservations |
| Issuance and delivery | rx_enrollment rx_retired_nodes rx_node_issuers rx_node_capabilities rx_catalog rx_catalog_changes rx_title_decisions rx_issuer_history rx_grant_delivery rx_windows_bookings rx_mobile_profiles rx_mobile_starts rx_phone_setup rx_phone_requests rx_phone_challenges rx_phone_policy rx_phone_bindings |

Issuer rotation and emergency revocation are offline platform operations. See “Issuer recovery” in [Native platform operations](PLATFORM.md). A catalog can have one current grant signer, including a revoked signer waiting for replacement. Retain all retired public pins. Never restore an old issuer or catalog head as part of binary rollback.

The [ISP API](PROTOCOL.md) supports enable, disable, erase, sample and advice. Disable and erase withdraw consent and delete votes together. Reading advice and submitting a matched window require an enrolled device with a live signed gameplay delivery. Advice never grants a route.

An enrolled node signs its current leaf digest, observation time, supported assignment format, address families and link limit. The HTTPS capability handler rejects replay, unknown fields and superseded certificates. Discovery independently checks the latest proof against current enrollment and the operator-pinned request. The [operator procedure](../deploy/README.md) keeps role selection and peer authorization outside the announcement channel.

## Decisions and residual threats

These decisions apply to contract 1. Revisit each on a change to the boundary or failed acceptance case.

* **ADR 01 · Accepted · isolation**. A hostile local user can forge UI state. Keep policy and identity in the service or per-app OS adapter and verify issued grants again at egress. This limits transparent coverage until a signed driver passes PID reuse and cross-logon tests. Revoke the binding on identity change. Never broaden traffic capture on failure.
* **ADR 02 · Accepted · recovery**. Correlated paths and replay can amplify loss. Separate profile authorization, sequence checks and stable egress from path choice. Extra redundancy costs bandwidth and cannot recover arbitrary TCP state. Fall back only within the authorized profile. Reject stale assignment replay even during rollback and reissue a known-good topology at a higher generation.
* **ADR 03 · Accepted · commercial state**. Concurrent admissions, payment replays and telemetry poisoning can change entitlements or recommendations. PostgreSQL is authoritative for platform records. Fabric has separate signed state. Keep model advice outside the forwarding loop and require operator review. This trades off immediate adaptation. Drop stale observations and disable advice on uncertainty. Redis, ClickHouse and Terraform remain conditional under A03.
* **ADR 04 · Accepted · packaging**. Release substitution or a compromised node can spread untrusted code. Keep native packages, isolated credentials, separate signers and staged recovery. An unsigned engineering artifact cannot be promoted by a successful test. Revoke affected identities, stop promotion and use a separately trusted recovery artifact. X04, X05 and E01 retain signing and supply-chain work.

## Feature responsibilities and recovery

Each ID inherits the corresponding row, the explicit dependencies in [ROADMAP](../ROADMAP.md), and its individual acceptance test in [the register](engineering/REMAINING_WORK.md). Each row names the accountable engineering role, prerequisite, main failure, first recovery action and an entry point for qualification. These are responsibilities for one primary engineer. Future tests remain mandatory even if an existing suite passes.

| IDs | Owner | Prerequisite | Risk | Rollback | Test entry point |
|---|---|---|---|---|---|
| A01 A02 A03 A04 | Architecture | Approved directive | Untracked drift | Reopen affected IDs and restore reviewed contract | tools/test_work_register.py |
| C01 C02 C03 C04 C05 | Core | Signed binding | Unrelated flow captured | Tear down the affected flow and release its lease | tests/forwarding.rs |
| T01 T02 T03 T04 T05 | Protocol | Grant and capability match | Downgrade | Refuse incompatible peer and revoke profile | lab/verify.sh |
| F01 F02 F03 F04 F05 F06 F07 | Fabric | Enrolled identities | Split brain | Freeze joins and reissue last valid plan | control/internal/fabric/publication_test.go |
| M01 M02 M03 M04 | Multipath | Leased diverse legs | Duplicate delivery | Drain unhealthy leg and pin surviving path | tests/forwarding.rs |
| S01 S02 S03 S04 | Continuity | Stable egress | In-flight migration loss | Abort switch while old leg remains eligible | src/continuity.rs |
| R01 R02 R03 R04 | Routing | Quality history | Stale preference | Discard observation and retain safe path | src/routing.rs |
| G01 G02 G03 | Catalog | Signed identity | Overbroad permission | Withdraw revision and retire grants | control/internal/catalog/sign_test.go |
| W01 W02 W03 W04 W05 W06 | Windows | Local identity and signed profile | Cross-user redirect | Remove dynamic filters and stop worker | windows/service/qualify.ps1 |
| D01 D02 D03 D04 D05 | Android | Package and consent | Device traffic leakage | Close protected worker and revoke TUN | android/app/src/androidTest/java/net/routerx/mobile/IdentityTest.kt |
| B01 B02 B03 B04 B05 | Platform | Database and device trust | Double issue | Freeze issuance and reconcile reservations | control/internal/platform/grants_test.go |
| I01 I02 I03 I04 | Advisor | Redacted telemetry | Unsafe weights | Disable provider and revert reviewed weights | control/internal/advisor/review_test.go |
| U01 U02 U03 U04 U05 U06 U07 U08 | Experience | Authenticated state | False active indicator | Restore prior UI and leave unknown state visible | desktop/tests/discovery.spec.ts |
| H01 H02 H03 H04 H05 | Web | Role enforcement | Unauthorized mutation | Invalidate sessions and reverse audited action | lab/portal.sh |
| L01 L02 L03 L04 L05 | Operations | Verified native archives | Partial activation | Restore compatible slot and recheck health | tools/test_native_stage.py |
| O01 O02 O03 | Monitoring | Authenticated reports | False healthy status | Expire data and restore alert rules | lab/alerts.test.yml |
| X01 X02 X03 X04 X05 | Security | Trust roots | Compromised artifact | Quarantine revision and rotate affected keys | .github/workflows/assurance.yml |
| V01 V02 V03 V04 V05 V06 | Qualification | Disposable fixtures | Unrepeatable result | Restore baseline and replay seed | tools/test_compare_frames.py |
| Z01 Z02 Z03 | Release | Signed inventory | Mixed candidate | Block promotion and recover trusted set | tools/test_package_evidence.py |
| E01 E02 E03 E04 E05 E06 E07 E08 | Owner | Candidate and private approvals | Unqualified rollout | Halt cohort and invoke approved recovery | RELEASE_GATES.md |

### M04 · Adaptive game profiles

Select a mode before boosting a signed two-leg route. Single-leg grants retain their existing behavior. The two high-level choices of path topology and adaptive optimization are independent. In RX2 and RX3 the low two bits select the existing traffic class. The upper six encode the profile index below. Values 24–255 are invalid. The first accepted policy binds the grant across reconnections. A policy change requires a fresh grant. Explicit clients wait for a valid sample before admission, then continue if feedback goes stale. Legacy automatic and economy clients retain optional feedback.

| Index | Mode | Maximum extra bytes per 100 original bytes | Scheduling |
|---|---|---:|---|
| 0 | Automatic | 35 | Class-aware weighting and loss-triggered parity or urgent duplication |
| 1 | Low data | 0 | Prefer one healthy path, fail over without repairs |
| 2 | Lowest latency | 5 | Favor RTT, urgent duplicates only |
| 3 | Maximum stability | 35 | Penalize instability and loss, allow proactive XOR |
| 4 | Competitive | 25 | Favor stable timing on one path, duplicate urgent inputs |
| 5 | Balanced | 15 | Share by cost with a smaller adaptive repair budget |

Each direction separately charges every scheduled duplicate and parity frame, including headers and XOR length, against framed original bytes from the same scheduler. Credit is limited to one maximum frame. Traffic class and pressure can only reduce the allowance. These are application scheduling limits. They exclude transport headers, retransmissions, probes and control traffic. Original gameplay is never rate-limited by the repair budget. No ISP performance guarantee follows from the emulated comparisons.

### S01 · MatchShield

The Windows adaptive bridge uses Adaptive::optimized for the signed gameplay route. Both workers prewarm independently. RX3 runs inside the existing authenticated adaptive QUIC stream. The relay sends a random 16-byte identifier scoped to the connected game socket after accepting the four-byte policy header. Each question mark then returns one load byte and an eight-byte big-endian high-water mark for originals admitted from that leg (sequence plus one, initially zero). This is an ingress receipt only. No game probes, addresses or tokens are logged. A different socket cannot join, even with identical credentials and policy. A new protected session requires a fresh handshake. Legacy RX2 keeps its original one-byte sample and has no mapping protection. Explicit clients require RX3 and never silently downgrade.

The first approved gameplay input locks the primary until the session ends or the path fails. During active play a challenger must beat the current weighted score by more than 10% and 3 ms equivalent across three distinct fresh measurement seconds. Healthy striping and repairs within the pinned mapping retain the selected profile. Primary changes use one original on the warm challenger, then retain the incumbent while waiting. The next send checks for a receipt within two seconds. A failed trial, missing receipt at the deadline, lost advantage or candidate replacement restores the prior selection. A 15-second cooldown follows settlement. Closed or pressure-limited paths may fail over immediately. Neither leg can authorize a different egress. Simultaneous loss stops dispatch until an admitted path returns.

The protection boundary is one signed adaptive gameplay session. Session teardown, revocation and expiry take precedence. No guarantee of NAT persistence or migration after egress loss. S02–S04 cover extended continuity, egress loss and renewal separately.

### S02 · Protected socket mobility

The shared Rust mobility::Session API accepts two distinct, same-family, OS-protected access sockets and one approved relay. Each signed game flow owns a single QUIC connection. TCP uses the existing explicit open protocol and UDP uses the original datagram profile. A network notification selects an existing socket. The passive monitor samples transport counters every 50 ms. After sustained outgoing traffic without a response for four RTTs (200 ms minimum, three seconds maximum) it tries the other socket. Automatic retries are spaced at least three seconds apart. An isolated ACK or keepalive cannot trigger migration. A gap longer than twice the silence threshold starts a new observation window. The caller must retain the session and supply interfaces that can reach the same authenticated relay.

The hosted IPv4 fixture places a separate forwarding and source NAT gateway on each ingress. It changes both translations, disables forwarding on the first gateway, then exercises explicit network changes in both directions. Each 36-second flow offers 720 numbered 96-byte records. The test checks application gaps below 750 ms and fewer than 15 missing records per phase, ordered complete TCP with a response after FIN, UDP gaps and duplicates, unchanged connection identities and game-facing peers. These are fixture acceptance bounds, independent of production latency targets. Lossy UDP does not replay missing inputs. No address continuity is assumed after complete egress failure, grant expiry or a platform teardown.

### S03 · Loss of the egress

The [mapping loss contract](PROTOCOL.md) limits simultaneous path recovery for protected gameplay. The deadline lives on the flow so polling another socket cannot restart the timer. The Windows adaptive bridge propagates a terminal error out of its pump and drops its local listener and gate. For a single mobility connection, observe QUIC closure and discard the stream or datagram flow. A fresh game session requires explicit admission.

### Signed build library (G01)

The additive migration creates a transition journal keyed by authority and revision. Successful publication records the exact predecessor and successor digests in the same transaction as the policy and operator audit. Each predecessor can have only one committed successor. No historical policies are reconstructed. Preview returns a nullable Titles array for legacy compatibility. Entries expose the game ID, name, revision, withdrawal flag and approved platform, role, version and region lists. See [directory and evidence](engineering/G01_COVERAGE.md) for the separate unsigned metadata workflow.

The [catalog validator](../control/internal/catalog/library.go) links exact builds to existing rules. The [release procedure](PLATFORM.md) uses the offline catalog signer, admin preview and publication transaction. Legacy catalogs have no discovery capability. Discovery is a local classification and cannot mint a grant.

## AI Controller operator contract

For administrator calls use the existing authenticated HTTPS session, JSON request body and X-RouterX header. No model is needed to start the service or admit games.

- POST /v1/admin-weight accepts only Pair, Revision and Window. Omit Revision only for an initial decision. Use the current revision returned by the operator overview for subsequent decisions. Window contains End, Primary, Reserve and Evidence with exact field names as defined in [advisor.go](../control/internal/advisor/advisor.go) and [telemetry.go](../control/internal/advisor/telemetry.go). Times are Unix seconds. Include zeros and false values explicitly. The complete request replaces the former sparse operator payload. Update operator callers before enabling weight changes.
- Evidence attests synchronized measurements. ISPAt is when the history was aggregated. Use the current three-hour slot under UTC+03:30 across fourteen days including today. Count the latest vote from each consenting participant in a single access and provider group. Recent counts participants from today or yesterday. Abstentions stay in Participants. Neither a participant identifier nor an address belongs in the report. A signed adaptive pair requires one matching eligible group. No eligible group, ambiguity or a changed catalog prevents applying that preference to new grants.
- Inspect Advice in the response or advice on the corresponding admin-overview weights row. Only the relative split changes. POST /v1/admin-rollback with Pair and Revision reverses the latest non-rollback entry. An older policy binding cannot authorize new grants under a different catalog.
- RX_MODEL_PROVIDER defaults to off. Local accepts an explicit literal loopback endpoint. External kinds require HTTPS, a separate provider credential and explicit opt-in. Keep external inference disabled pending data review. See [I02](engineering/I02_COVERAGE.md) for response contracts and failure handling.
- RX_CONTROLLER_TARGET defaults to empty. The sole eligible egress is configured at service startup as lowercase authority hex, node ID and lowercase node public key hex separated by slashes. Use POST /v1/admin-quarantine or /v1/admin-recover-node with Pair set to the authority hex, Name to the node ID and Revision to the exact signed generation. Each request is an explicit admin approval. Recovery requires stable health and the original key. Recover before rotating a pinned target. Clearing configuration does not clear an existing quarantine. The action never signs a generation or rewrites active leases.

Run the normal additive platform migration before using the updated service. Historical preferences without a current policy binding cannot influence signed admission. If policy checks fail, investigate the current generation, observations, operator identity and cohort instead of retrying an old approval.
