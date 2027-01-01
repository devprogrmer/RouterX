# Native platform operations

The Linux engineering bundle includes the player website and operator console inside routerx-platform. Its HTTPS listener is independent of the mTLS Fabric controller. No web build tool, database container or application source is needed on the server.

## Bootstrap

The current profile expects a private PostgreSQL database and protected configuration directory. The file named database holds a pgx connection string supplied at runtime. Use a protected local socket or TLS with server identity verification. Use a migration identity for the schema and grant the runtime principal only the table and sequence privileges it needs.

Run the platform binary with migrate and the protected directory as arguments. Run bootstrap once, feeding the administrator handle and high-entropy password on separate lines through a secure pipe. Protect and escrow the one-use initial-recovery file created in that directory. The API cannot create an administrator. The installer consumes the database credential, web TLS key and certificate, and a distinct device CA trust anchor through systemd credentials.

Only enable native admission after provisioning issuer.seed, catalog.pub, catalog.version and catalog.signed together. The catalog authority and relay grant signer are separate keys. A native device authenticates its TLS certificate and account before registering. Admission reserves a seat under an account row lock and issues a grant for one catalog match. Expiry is bounded by the device certificate, subscription, catalog and five-minute lease. A denied match rolls back the transaction. Existing offline grants may remain valid through expiry. Managed relays poll for assignment and withdrawal. Offline revocation remains bounded by signed expiry.

## Issuer recovery

Use a private operator host and an independently authenticated inventory. Keep the release, catalog, mobile profile, payment, node CA, fabric and grant signing keys under separate custody. A release public key belongs on the installer, its private key never does. Require independent approval of each public fingerprint before provisioning. Compare keys across hosts as well as within a role. A target installer can only check the role credentials it sees.

### Prepare and rotate

1. Record each purpose, owner, public fingerprint or opaque secret version, authorized readers, dependent services, expiry, rotation date and recovery contact in the protected inventory. Generate replacements independently in the approved key store. Never put secrets in command arguments, Git, ticket bodies, process logs or build artifacts.
2. Keep the host directory root-owned at 0700 and private files at 0600. Stage under a new name, verify ownership, permissions and public fingerprints, then replace atomically on the same filesystem. Use systemd credentials for the service. Refuse symbolic links and shared copies. Restrict the operator directory and database principal to incident responders. Keep migrations and signing authority outside the web interface.
3. Before upgrading, stop all old writers and drain legacy grants. Run migrate, verify the existing signed catalog and authenticate the initial issuer out of band. First successful configuration binds the grant public key per catalog. Preserve the history table across upgrades. Do not mix pre-fence binaries with upgraded replicas.
4. For a planned cutover, drain and stop the affected consumers. Run the operator command below with the current and replacement public pins. Changing the mounted seed alone must fail. Replace the platform seed and the relay and device authority pins together through the protected provisioning channel. Reissue managed phone setup where needed. Restart and check delivery before reopening traffic.

All three commands use `routerx-platform OP PRIVATE_DIRECTORY` with a protected database credential in the directory. Feed the exact concatenation of raw 32-byte Ed25519 **public** keys on standard input, without separators, PEM headers or trailing newlines. Never pipe a seed. There is no HTTP action for these operations.

| OP | Public pins in order | Effect |
|---|---|---|
| `rotate-issuer` | catalog, current issuer, new issuer | Retire the active signer and replace it in one transaction |
| `revoke-issuer` | catalog, current issuer | Halt new issuance without waiting for a replacement |
| `recover-issuer` | catalog, revoked issuer, new issuer | Retain the revoked record and activate an unused signer |

### Emergency procedure

1. Isolate the compromised host and stop distribution. From a clean host revoke against the last authenticated pins. Confirm the revoked timestamp and loss of grant delivery. Revocation waits for existing issuance transactions, expires associated leases, removes queued proofs and invalidates affected or unlabelled legacy phone setup. A stale comparison or failed transaction requires a fresh inspection of the current head. Keep traffic isolated.
2. Stop and quarantine unreachable or offline consumers. An authenticated denial withdraws a managed relay worker. A timeout can leave it running. Existing legitimate offline grants can last to signed expiry. **Expiry alone cannot contain a stolen signer.** Replace every affected trust pin before reconnecting. Revoke exposed host credentials and sessions separately. For a stolen node CA follow the node authority recovery procedure. For a suspected catalog or release breach freeze publication and re-establish independent roots before accepting any new package or policy.
3. Recover from a clean build with freshly generated keys. Verify the signed catalog, exact latest revision, digest and issuer history against the independent incident record before enabling any restored database. Never restore an older trust head to undo a binary change. If continuity is uncertain, keep issuance disabled. Preserve revocations with zero tolerated loss. Time recovery through the first authorized game reply and record actual outage and withdrawal times.
4. Check stale service denial, old pin rejection, one fresh authorized reservation, device identity, relay delivery and game reply. Reconcile all consumers and any pending setup. Remove retired secret copies and revoke temporary operator access after validation. Retain protected audit timestamps, public fingerprints, affected scope and evidence references. A failed cutover requires a new unused key, never a return to a retired key.

For database, monitoring, payment and optional provider credentials, provision the new least-privilege identity first, replace the protected input, restart affected readers, verify authorized reads and deny the old identity upstream. Terminate old database connections. For TLS rotate the certificate and private key together and verify the peer chain and pinned identity. Use overlap only for planned changes. Keep encrypted backups under separate access control and rehearse isolated restore before disposal. Real providers, signing ceremonies and production recovery remain owner gates.

## Operational boundaries

Use the operator console to create plans and discounts, respond to support tickets, inspect recent usage and access events, change player access and revert the most recent routing weight. Prices are integer Toman. Orders await a server-verified payment. A protected native command imports verified payment events. An actual gateway, fund movement and refund initiation are outside this command. No production gateway is enabled.

Provider integrations default to deterministic evaluation without external calls. External model use requires explicit opt-in and separate runtime credentials. Pair adjustments are bounded and audited. An adaptive catalog entry can opt in by naming an ordered pair. Admission includes a fresh weight in its signed grant for initial leg selection. Existing grants remain unchanged through expiry. Delivery of credentials to individual devices and relays still requires provisioning.

The systemd installer currently uses a loopback listener for platform, control and relay. Hosted tests cover temporary trust material and local services. Do not treat this configuration as a public HTTPS edge or live fleet.

## Managed local PostgreSQL

On a dedicated host with native PostgreSQL running, local peer authentication, systemd, trusted installer, release public key and platform TLS credentials, use routerx-install provision platform BUNDLE REVISION. The installer checks the signed manifest, binary, revision and configuration. It reserves a dedicated service role and database and migrates as the systemd user before activation. It verifies the local certificate and schema over HTTPS. For an external database, migrate separately and use the install action.

Version changes on the managed database require pg_dump and a full decode of the custom archive with pg_restore before activation. The installer writes a private staging file under /var/backups/routerx, syncs it and passes a read-only handle to the postgres process. Decoded SQL is discarded without execution. Only a successful decode permits rename and directory sync. To recheck a completed archive, set ARCHIVE to its absolute managed path and run the following command on the database host.

```sh
sudo routerx-install verify-backup platform "$ARCHIVE"
```

This checks readability. It cannot prove the data is complete, establish its provenance or replace a separate restore exercise. The root-only dump contains sensitive account data. Provide external encrypted retention and rotate after verified restore. Binary rollback does not revert database writes. Require backwards-compatible schema changes. The hosted restore test imports the archive into a separate database and verifies a marker and schema version. Live restore, operator secret handoff and off-host backup are separate operations.

## Interrupted native upgrades

When switching versions, the native installer records the prior version, candidate and previous systemd unit in a root-only activation record. It validates the previous executable against the hash in its installed directory name. That check requires a trusted local installation. It cannot verify a publisher. On activation failure or on the next verified install after an interruption, it restores the prior version and unit, resets the start counter for that unit only and checks that the service starts. For the platform it also checks pinned HTTPS readiness at the **old** bind address.

For recovery without applying the next bundle, replace the role below with the affected role.

```sh
sudo routerx-install recover platform
```

Dry runs leave pending records untouched. Removal refuses a pending upgrade. Inspect service logs and correct the cause if recovery fails. Keep the prior directory and record intact. Interrupted first installation, same-version repair, credential changes, database restoration and machine power loss need separate recovery testing. No background agent performs unattended rollback while the installer is absent.

## Topology, incidents and telemetry

An operator can publish Persian and English updates through investigation, monitoring and resolution. Players see active notices on refresh. The next update requires the current revision. Operator device revocation expires the associated database leases. Already-issued grants remain bounded by their original expiry.

For an admin projection, provision fabric.pub and snapshot.signed together. The projection lists only logical nodes, roles, regions, desired links and configured limits. Invalid and expired snapshots yield no rows. The admin path inspector follows active directed links from an ingress to an egress using breadth-first search in signed order. Full link counts describe configured adjacency limits. They do not measure throughput. The browser expires the projection using the HTTPS response date and elapsed time. Refresh fetches the latest plan loaded by the platform. This describes the supplied snapshot, without claiming that every node is on that revision. For installations using startup credentials, refresh them on rotation. Opting into [live plan publication](../deploy/README.md) lets the next request read the replacement without restarting the service.

The optional monitor.sha256 file contains the raw 32-byte SHA-256 digest of a dedicated scraper leaf certificate. Use a separate approved client identity under the TLS trust anchor. GET /metrics requires verified mTLS and that exact pin. It exposes eleven aggregate gauges without per-account or per-node labels. The three certificate gauges count unexpired issued certificates, certificates expiring within two hours and unexpired certificates approved for renewal. The expiration warning gives operators time to verify the delivery path and authorization. These are issuance records. A successful response from the CA does not establish that the node persisted it. Use an authenticated HTTPS scrape job named routerx-platform. Load deploy/alerts.yml only for installations with signed topology reporting enabled.

## Link reporting

Supply a protected health.addr file on each reporting agent. Its single line is an approved literal IP and port for the platform listener. The platform must present a certificate trusted by the agent for the configured controller TLS name. Configure the platform to trust the enrolled node issuer. Use a protected management path to reach loopback-only listeners. Do not send reports through a proxy that terminates the client certificate. Align host clocks before activation.

The agent inspects the local interface after applying the signed assignment. Reporting uses a separate worker with a two-second deadline. A busy worker drops samples. The HTTPS receiver binds the certified identity to the node, generation, signed digest and allowed states, and rejects duplicate or older timestamps. The accepted clock window runs from eight seconds behind to one second ahead of the platform. Only the newest report per logical node is stored. The platform exposes the matching generation to administrators. The view ages each observation after 15 seconds and hides expired topology. Refresh for new observations.

A recent handshake occurred within 150 seconds at the time of observation. A quiet peer can be idle. Pending means that no handshake has yet been recorded. Absent, unexpected and mismatch indicate interface conditions that need investigation. Unassigned confirms that the agent found no interface for an unpaired node. Missing and stale observations cannot establish an outage. These observations contain no player data and cannot establish game latency.

The three additional gauges count fresh reports, recent handshakes and fresh interface faults. Load deploy/link-alerts.yml only when the entire signed fleet reports. Check clock drift, trust, signer generation and connectivity for a sustained coverage gap. On a drift alert compare actual interface state with signed intent before taking action. An isolated sample never authorizes a route change.

## Historical route adjustments

For each accepted admin weight change, the platform can store one direction, pair identifier, transport types, revision, UTC day and three-hour slot. A pair identifier must represent a stable ordering of legs for a specific game and region. Use a new identifier after changing that definition. No player identifier, destination or raw packet is part of this history. A signed catalog still controls whether a policy can be used for admission.

The platform considers only the preceding 14 completed days for the same pair, transports and slot. Non-tied days get one vote each. When at least three days provide evidence and at least 75% disagree with a fresh recommendation, the change is limited to one percentage point in the live direction. The source is labeled with a _damped suffix. This rule cannot reverse direction, affect emergency changes, authorize unhealthy paths or override a hold. Rollback removes the associated vote. New observations prune older rows. Retention while idle needs a separate maintenance job. The thresholds are engineering defaults awaiting consented field calibration.

## Import a verified payment event

Run the additive migration before deploying the new service. Use a protected directory with the database credential, a dedicated raw 32-byte Ed25519 verification key in `payment.pub` and an environment-specific merchant identifier in `payment.merchant` (64 lowercase hexadecimal characters). Keep signing material outside the platform. A trusted payment adapter must independently verify provider status, merchant, amount, order and receipt before signing. Neither the browser nor an operator session can directly change payment status.

Send one binary event on standard input to `routerx-platform payment "$CREDENTIALS_DIRECTORY"`. The body is ASCII with one space between fields and no line ending. Append its 64-byte Ed25519 signature directly. The maximum envelope length is 512 bytes.

```text
routerx/payment/1 <merchant> <paid|reversed> <order> <receipt> <toman>
```

The order ID is 64 lowercase hexadecimal characters. Use a stable opaque receipt identifier of up to 128 ASCII letters, digits, underscores or hyphens. The amount is the exact positive decimal checkout price in Toman without leading zeros. Reversal uses the same receipt and amount. A zero exit status means the event was applied or its effect already recorded. A reversed order stays reversed even if a delayed paid event arrives. Do not retry a rejected event with altered amounts or identifiers.

Each verified purchase starts at the later of its UTC settlement and the preceding expiry. Calendar months clamp to the last valid day. Day terms use 24 hours. A paid period includes its start and excludes its end. Future orders do not stack seats. The immutable order seat count governs its own period unless an explicit account override is in force. A plan assignment can supply defaults only while independently entitled. No policy grants service by itself. A full reversal of a settled order recomputes access and expires the account's live leases. Issued offline grants can remain valid until expiry. Partial refunds, automatic reconciliation with a processor, currency conversion and receipt signing by the provider are unqualified.

## Automatic transport selection at admission

For `POST /v1/admission`, an authenticated device may request `Transport`
as `auto` with the exact current catalog `Revision`, `MinimumTransportVersion`
of 1 and a nonempty `Capabilities` list of [supported profiles](PROTOCOL.md).
Supply the approved Game, Region, Application and Category. Omit Target.
The platform requires exactly one compatible signed rule for that scope.
It returns the concrete Profile, Revision and signed Grant. Offer order has
no priority. A stale revision, zero matches or multiple matches denies
admission. Refresh the selection from trusted catalog data after an update.
Never retry by dropping the version floor.

Existing explicit modes remain available. Android admissions still require
UDP gameplay with an optional approved second UDP category. The managed
phone uses automatic selection on the enrolled connection. Windows checks
the installed signed endpoint and grants against a separate service export.

## Reviewing a routing decision

Run the idempotent database migration before using the updated admin overview. Route policy shows the previous and applied primary weights. Each new decision retains an affected path and a fixed review code in the same transaction. The recommendation comes from the largest adverse score component, with priority for configuration drift, severe loss and saturation. A difference below 25 points holds the split. When both paths hit exclusion thresholds the operator sees a warning even if the split stays fixed.

A review identifies a reason to investigate. It does not establish a root cause or the current condition of a relay. Reversing a weight preserves its explanation and removes its vote from history. Older revisions and rollback rows can have no review. Player responses omit these fields. The review record contains no individual samples, provider text, addresses or credentials.
## Publishing signed game catalogs

Run the additive migration before upgrading the platform. Keep the offline catalog signing authority separate from the online grant issuer. With rx_admission enabled the platform verifies catalog.signed against catalog.pub and the positive decimal bootstrap version in catalog.version. It initializes one PostgreSQL row per trusted catalog authority. Only a current catalog can initialize an empty store.

In Game catalog, an administrator uploads the complete signed binary and confirms publication. The HTTPS endpoint requires the authenticated operator session, matching origin when present, the RouterX request header and application/octet-stream. Up to 1 MiB and 4096 rules are accepted. Publication requires an increasing revision, valid signature, canonical encoding, future expiration and unique game, region, application, traffic category and transport combinations. The admin view exposes aggregate counts and timestamps. The offline signing key never enters the browser or platform.

A replacement commits with its audit event. Seat reservation and grant signing share a transaction and read the active rules under a shared lock. After publication subsequent admissions must match the new revision. Unavailable or expired rules deny admission. Existing grants remain valid to their signed expiration. To revert content, sign it again at a higher revision.

The database preserves the current signed catalog across service restarts. A conflicting startup revision or an installed minimum above the database revision fails initialization. During disaster recovery, compare the restored revision with the most recent independent publication record before enabling traffic. A backup can predate the latest withdrawal. No global revocation or direct client provisioning is implied.
### Offline catalog signing

Use the verified native routerx-control executable on the protected signing host. Provide the raw 32-byte Ed25519 catalog seed on a private input stream. Use a separate public key pin. Never transfer this signing seed to the deployment target, repository or operator browser.

The request is compact canonical JSON. Use Version, Expires and Rules, followed by optional Titles, Markets and Direct in that order. For successors, put PreviousSHA256 last. Version is a positive integer and Expires is a future Unix timestamp in seconds. Each rule has Game, Region, Application, Category, Transport, Target and an optional Pair in that order. Application is the 64-character lowercase digest of the approved application identity. Target is an approved literal address with port. The only relay categories are gameplay, matchmaking, authentication and voice. Use udp, tcp, tls, redundant or adaptive. Only adaptive may include a policy pair. A signed empty Rules array explicitly withdraws all rules for future admissions. Omit Direct when withdrawing all rules.

```sh
routerx-control catalog "$INITIAL_REQUEST" "$CATALOG_PIN" "$INITIAL_OUTPUT" --initial < "$PROTECTED_CATALOG_SEED"
routerx-control catalog "$NEXT_REQUEST" "$CATALOG_PIN" "$NEXT_OUTPUT" "$CURRENT_SIGNED" < "$PROTECTED_CATALOG_SEED"
```

Only bootstrap uses --initial. For a successor supply the full previous signed file and its lowercase SHA-256 digest in PreviousSHA256. The signer checks the prior signature and advances exactly one revision, even if the previous catalog has expired. The signing request carries the history digest. A receiving platform checks its pinned authority and increasing revision independently. Stage each output at a fresh protected path and record the approved revision and digest outside the platform database.

### Keeping downloads direct

Record reviewed update servers and bulk content hosts in the optional `Direct` array. Use up to 4,096 entries with these fields in order.

| Field | Value |
|---|---|
| Application | Lowercase digest of a build with a gameplay rule |
| Category | `update` for update checks or `bulk` for download infrastructure |
| Host | One literal IPv4 or IPv6 unicast address without a port, prefix or zone |

Each build and host pair must be unique. Signing and admission reject overlap with any relay target for that build, even on another port, protocol or region. Direct entries never create grants or client routes. Review these exclusions offline with the build evidence. The admin preview counts relay rules only.

List all reviewed addresses for a rotating download service and carry the list into each successor. DNS changes cannot expand the signed game routes. If a download service starts sharing a game address, withdraw the conflicting game rule and review the build before enabling it again. The policy cannot distinguish payloads multiplexed over the same approved socket.

Deploy readers that support Direct before signing a catalog that uses it. Older strict readers reject the additional field. Omitting it preserves the previous encoding.

### Administrator review

Review changes sends the signed file to the authenticated preview endpoint. It returns counts, expiry and revisions without targets or application digests. A changed target counts as one rule removed and one added. The preview does not grant access. Cancel discards the retained bytes. Publishing resubmits those same bytes with If-Match set to the quoted current revision shown during review. A concurrent change invalidates that review. The platform repeats signature and role checks in the update transaction.

## Managed game assignments

Provision delivery.json alongside admission credentials to require at least one matched relay for every admission. This file is a compact JSON array with 1 to 1024 entries. Encode fields in order as Relay, Device, Application, Game, Region, Category, Transport. Relay and Device are lowercase SHA-256 digests of the complete DER leaf certificates for distinct identities. Application is the lowercase catalog digest. The other fields must match the requested catalog selector exactly. Never reuse a relay certificate for a player, monitor or administrator. Keep this inventory private.

The platform reserves the lease and queues all matching assignments in the same transaction. Each relay can hold one unexpired lease. Provision multiple relay identities for redundant paths. A missing assignment or an occupied relay aborts the transaction. Omitting delivery.json retains offline admission.

Managed usage reports use POST /v1/relay-usage over the same authenticated relay connection settings. Send exactly 68 octets as application/octet-stream. RXU1 precedes the 32-byte reservation digest from the grant ETag, a random 16-byte worker ID and two big-endian unsigned 64-bit counts limited to signed bigint range. The first counts game payload forwarded toward the game. The second counts payload accepted for return. The platform binds the reporting certificate to its original lease, including after withdrawal, and adds only positive changes per worker. Success returns 204. Rejection returns 403. Retry transient errors with the latest cumulative snapshot.

The supervisor coalesces snapshots in memory. An abrupt shutdown, sustained outage or queue exhaustion can lose unreported bytes. A reservation admits at most 256 worker IDs per relay. Counters measure payload handled at the relay, without proof of endpoint receipt. They never trigger monetary charges. Payment and reversal remain independent verified order events. A scheduled downgrade preserves bounded leases. New reservations require spare capacity and renewal is denied while usage exceeds the effective allowance. Withdrawal and expiry retain usage history.

GET /v1/relay-grant accepts no selector or destination. The platform authenticates the relay certificate and rechecks the signed proof, device, account, subscription, lease, issuer and current catalog before returning the binary grant. Withdrawal ends forwarding on the next successful poll. A network partition can delay that stop until the original signed expiry. This mode does not share a listener across customers or preserve an active game across worker replacement.
## Android assignment

Enable rx_mobile only with rx_admission and rx_delivery. Install mobile.seed as a private 32-byte Ed25519 seed, mobile.pub as the corresponding raw 32-byte public pin, and mobile.json as a compact array of objects ordered Relay, Package, Endpoint, Name. The mobile signer must be distinct from the catalog and grant authorities. Each relay fingerprint selects one UDP delivery rule. Provision its approved Android package, canonical relay socket and TLS name. For Android the rule's application digest is SHA-256 of the installed package signing certificate. Only assign a single mobile route per selector.

The enrolled device can include Android set to true in a gameplay UDP admission. An optional SecondCategory such as voice requests another signed destination for the same device, game, region and application. The two routes require distinct relay and game sockets, compatible address families, and the same package and server name. Missing routes, stale subscriptions and invalid assignments abort the whole request. One transaction signs both grants with the same expiry, queues both deliveries and reserves one subscription seat.

Mobile contains the signed profile. Grant and optional SecondGrant are ordered binary proofs. JSON encodes all three as base64. The app expects the independently pinned mobile.pub as its local catalog.pub and the separate issuer public key as authority.pub. Do not fetch trust roots from the admission response. See [Android scope](ANDROID.md) for private file names. A pre-enrolled Android client can retrieve its current assignment directly. Secure retail enrollment, hardware-backed credential storage, in-app initiation of new admissions and uninterrupted renewal remain open.
## Releasing a game seat

Game sessions lists the first 100 unexpired reservations at the last refresh, ordered by expiry. It shows the account, a shortened device reference, the number of assigned relays and the reservation expiry. The assignment count does not measure active traffic. A reservation can have zero managed assignments.

Free seat ends only the selected reservation. Players can release their own seats. Administrators can release a player's reservation. The operation preserves usage history and device registration and records the actor and subject. A stale confirmation cannot end a later reservation on the same device. The platform stops delivering all associated grants. An offline worker can remain active until its original signed expiry.
## Retrieval on enrolled Android devices

The native client can retrieve a previously authorized Android admission from GET /v1/mobile-profile over TLS 1.3 with the enrolled client certificate. No query parameters, session cookie or destination are needed. The platform permits one active Android profile per device. It rechecks the account, current catalog, subscription, device, lease, matching relay assignments, profile signature and each proof. A later catalog, withdrawal or payment reversal stops delivery. This read cannot reserve another seat or extend expiry.

HTTP 204 means there is no active assignment. HTTP 403 means delivery is denied and HTTP 503 means the platform could not verify state. A successful response is a non-cacheable binary record with ASCII RXM1, three unsigned big-endian 16-bit lengths, then the signed Android profile, gameplay grant and optional second grant in that order. The last length is zero for a single destination. Trust anchors and the client key must be provisioned separately.
## Android seat release

A successful mobile profile response includes an opaque quoted ETag derived from the random lease ID. The reference differs even when profile contents and expiry match an earlier admission. An enrolled client may send DELETE /v1/mobile-profile over the same authenticated channel with one exact If-Match header, X-RouterX set to 1, no browser origin, no cookies and no request body. The caller cannot select a device or account. The service locks the account before expiring only the active mobile reservation for that device and records mobile_seat_released in the same transaction. Both relay deliveries then stop on their next successful check. The signed expiry still bounds offline use.

A 204 response confirms the release. A stale reference receives 412. A denied request receives 403. On any failure retrieve current state again before asking for a fresh confirmation. Never automatically release a newer reservation.
## Single-use mobile approval

Run the native platform migration before starting this version. The player can POST allow-mobile-start or cancel-mobile-start under /v1 with the enrolled Device fingerprint. Approval is independent of route availability. Its lifetime is bounded by the issuing web session, the subscription and five minutes. Logging out of that session deletes unused approvals.

GET /v1/mobile-start over device mutual TLS returns matching catalog choices as a length-delimited JSON array using application/octet-stream. Both methods require X-RouterX set to 1, no browser origin, no cookie, no body and no query. POST the same path with one quoted If-Match choice ID. The device never nominates a relay, target or signer. Success returns 204. Retrieve the signed assignment via /v1/mobile-profile. A denial returns 403. The account lock serializes consumption and the catalog lock preserves revision consistency through delivery. Failed issuance rolls back all writes. Filter installed games on the phone. The platform cannot attest to the actual installed package.

For automatic booking send `X-RouterX-Selection: auto/1` and
`X-RouterX-Profile: quic-datagram/1` on both calls. Revision identifies the
signed catalog and Secondary names voice, authentication, matchmaking or
the empty string for standalone gameplay. Each choice carries at most one
companion. If a companion is configured, a missing compatible rule prevents
a standalone offer. Legacy phones receive only standalone or voice choices.
The phone remembers the highest offered revision per enrolled profile key.
It refreshes the list and rechecks the installed package before reservation.
A new revision, approval or selection mode invalidates the old choice ID.
Publication does not extend an existing offline grant. Restore prior policy
as a freshly signed successor with the current publication digest.

## Mobile renewal

POST /v1/mobile-profile uses the same device mutual TLS, quoted If-Match reservation and X-RouterX header as release. Add one X-RouterX-Expiry header containing the exact signed Unix deadline as canonical decimal seconds. No browser origin, cookie, query or body is accepted. A phone may request an extension only during the last 95 seconds. The transaction locks the account, catalog and live seat, revalidates the old signed assignment, then advances the seat, proofs and profile together. Stale, expired or changed assignments fail with 412. A 204 response requires a fresh GET to receive new signatures.

The managed supervisor compares the opaque ETag on relay delivery. A different lease replaces the worker, even for an identical proof. A later UDP grant for the same lease and exact binding is installed atomically. The running relay independently verifies the signature before advancing its live deadlines. Roll out upgraded relays and platform before enabling phone renewal. A worker running older code can drop connections at its original deadline.

## Managed phone enrollment

On the protected platform host, provision the mobile catalog and delivery assignments first. Use the independent client CA to issue a P-256 client-only leaf matching the authenticated phone public key. Configure the exact leaf fingerprint for gameplay. Keep CA private material outside the platform.

Run `routerx-platform enroll-phone DIR` with bounded JSON from a secure pipe and route its output directly to the trusted management channel. DIR is the protected platform credentials directory. Never place tokens in arguments or log the input. Supply these fields.

| Field | Required input |
| --- | --- |
| Session | Current administrator session value from a protected operator session |
| Player | Verified player handle |
| Address, Name | Numeric platform socket and matching TLS DNS name |
| Certificate, Public | Base64 DER phone client leaf and original SubjectPublicKeyInfo |
| PlatformCA, RelayCA | Base64 DER CA certificates for platform and game relays |
| Request | For a portal request, supply the exact pending reference from Phone requests and set Personal to true |
| Personal | Optional boolean. Set to true only for a personal phone. Default is managed delivery. |
| Previous | For managed renewal only, supply the exact previous DER client certificate in base64. Omit for first enrollment or a different key. |

For a managed renewal, provision the new fingerprint in the delivery rules and keep the original mobile signing key. Issue a valid leaf for the same public key with a strictly later expiration. The previous leaf may already have expired. The operator must still control the correct player enrollment. The transaction retires the previous fingerprint and its reservations, registers the new one and audits the change. A rejected request commits none of these changes.

Deliver the exact compact JSON returned by the command. Its Replacement value is base64 of RXD1, the 32-byte SHA-256 digest of the previous certificate, the new policy JSON and an Ed25519 signature over all preceding bytes under the mobile signer. Preserve the output privately until receipt is confirmed. A failed transfer can be retried with that same output. A lost output or signing-key change requires revocation and fresh provisioning. Never restore an old fingerprint to undo revocation.

The native process verifies the administrator session, platform name and trust, client chain, key equality and assigned device role. It applies the device limit and records the operator and player. A replay cannot create a second registration. Deliver the public policy privately through [Android managed enrollment](ANDROID.md#enroll-a-managed-phone). It contains infrastructure settings and a unique device certificate. Keep it out of Git and logs. A failed transfer after registration requires operator recovery. Registration alone grants no game access.

In **Phone requests**, use **Download public key** for the selected player. Confirm the full SHA-256 fingerprint and ownership independently before issuing the client certificate. Use the same DER file as Public and retain the reference for enrollment. Each player can have one request at a time. Approval consumes the exact pending reference and key in the registration transaction. A cancelled, stale or mismatched reference fails. Never drop a failed reference and retry as a manual enrollment. An independently verified manual enrollment without a reference requires no pending request.

For [personal enrollment](ANDROID.md#enroll-a-personal-phone), keep the command output private. The player retrieves the profile through Devices. The platform stores a copy in PostgreSQL for download until the earlier of certificate expiry or 24 hours from enrollment. Apply the migration to existing installations before enabling the portal. Limit access to database rows and backups. Expired downloads are refused even before the next personal issuance removes expired rows. Successful reservation, device revocation and account recovery remove the download. Copies already saved by the player cannot be recalled.

The authenticated player action `POST /v1/phone-setup` accepts the enrolled device fingerprint in `Device`. The response contains the base64-encoded JSON file in `File` and the lowercase hexadecimal first 16 bytes of its SHA-256 digest in `Code`. This comparison depends on the signed-in portal as the trusted channel. The code is a file check, never a login credential or proof of ownership. The platform records the download event. The phone must still hold the matching private key to authenticate. An administrator cannot fetch the player download through this endpoint.

### Signed game library

Keep the full catalog, root pin and review records on the trusted operator side.
Use the existing offline catalog command with canonical compact JSON. Insert
`Titles` after `Rules` and optional `Markets` before `PreviousSHA256`. Each title carries `Game`,
`Name`, `Revision` and `Builds` in that order. Use the same game ID in the rules.
Revision starts positive and cannot exceed the catalog version. Increment it on
any title change. Keep retired IDs with an empty Builds array and remove their rules.

For each build, review the vendor source, platform signing status, exact release
and approved regions. Retain the review separately. Record the following fields
in order. Use UTF-8 and the canonical encoding of Go encoding/json.

- Platform is windows or android. Image is a lower-case executable basename or
  the exact case-sensitive Android package. Version is an exact build token.
- Publisher is the SHA-256 digest of the independently verified signing leaf
  certificate DER. Application is the SHA-256 digest of the reviewed artifact
  or the [exact Android APK set](ANDROID.md#measuring-android-builds).
  Both pins are lowercase hex. Review signer changes against vendor evidence
  before signing a replacement. A matching filename alone proves nothing.
- Role is game, launcher or helper. Regions is a sorted unique list of region IDs.
  Each game build requires gameplay rules for every listed region. Launcher
  and helper entries are discovery only. Ambiguous shared artifact hashes fail.
- ReviewSHA256 is the lowercase digest of the private build review file described below.

Use the current signed file as the predecessor. Preview and publish through
the existing admin workflow. After adoption every revision must retain the
library, increment the catalog version by one and bind the previous file digest.
Recover by signing a new reviewed revision, including advancing changed title
revisions. Confirm removal of retired identities and verify the replacement
before distribution. Upgrade all readers before adopting the extension.

For an offline comparison run
`routerx-control discover CATALOG PUBLIC_KEY REVISION REGION < VERIFIED_IDENTITY`.
Use the current trusted catalog revision. Supply just the first five build fields
in the order above. Success returns game ID, name, role, title revision and
regions. Failure returns no match data. This command trusts the observations
from the verifier. It never checks a native process or attests a device.
Do not use the output as authorization. The hosted fixtures are synthetic.
The [Windows measurement script](../windows/service/Measure-GameBuild.ps1)
and [Android APK set checks](ANDROID.md#measuring-android-builds) have hosted
fixture coverage. Commercial title enrollment still requires independent
verification of each actual build and its publisher.

For Windows staging, run [Measure-GameBuild.ps1](../windows/service/Measure-GameBuild.ps1)
with PowerShell 7.4 or newer and an absolute local `-LiteralPath` in a protected,
operator-controlled directory. Use the resulting compact JSON as the observation.
The script checks Windows signature status and measures the file without launching it.
[Microsoft documents](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.security/get-authenticodesignature)
that Windows catalog signing takes precedence when both signatures exist. Review
the selected certificate separately against the approved vendor. An arbitrary
trusted executable does not become an approved game. Do not publish observations.

### Registry workflow

[Priority data](../control/registry/priorities.json) is an unsigned onboarding
template. Version 1 intentionally expires at zero. Empty build lists grant no
access. The 22 named titles and five markets are onboarding priorities only.
Add markets as ID and Name pairs. The data defines available IDs. When the
directory is present every build region must be listed. Keep the directory
on subsequent releases. No code change is needed for additional titles or
markets within the existing catalog byte and rule budgets.

1. Work privately from the current signed catalog. For a new authority only,
   start from the template. Never replace a live library with the template.
2. Obtain the exact build from a trusted vendor source. Verify the signature,
   publisher identity, version, launcher and helper roles and allowed regional
   endpoints separately. Check vendor compatibility and record evidence.
   If a check is unavailable leave the build out. Treat a new publisher as
   a fresh review. An unchanged artifact cannot be reassigned to another
   publisher in a successor.
3. Save a private compact JSON record in this exact field order.
   `Game, Platform, Image, Version, Publisher, Application, Role, Regions,
   VerifiedAt, ValidUntil, SourceVerified, PublisherVerified,
   CompatibilityReviewed, EvidenceSHA256`. Use Unix seconds, three true
   booleans and the SHA-256 digest of the retained evidence. Set ValidUntil
   no earlier than catalog expiry. Hash the exact record bytes including
   any trailing newline. Name it `<ReviewSHA256>.json` in the protected
   review directory. Keep evidence and records out of Git and logs.
4. Insert reviewed builds and their exact regional gameplay rules. Advance
   affected title revisions and the catalog version, choose an expiry and
   supply the previous signed file digest. With the signing seed on protected
   standard input run `routerx-control catalog REQUEST PUBLIC_KEY NEW_CATALOG
   PREVIOUS_CATALOG REVIEW_DIR`. For bootstrap use `--initial` in place of
   PREVIOUS_CATALOG. The CLI requires a matching file for each build. It
   checks the attestations and digest. Human review of the underlying evidence
   remains required. Do not treat a digest or a valid signature as vendor approval.
5. Inspect `routerx-control library CATALOG PUBLIC_KEY REVISION` before admin
   preview and after publication. Only PlayableRegions denotes game coverage.
   Empty lists are unavailable. The signed catalog stored in rx_catalog is
   authoritative. The projection deliberately omits pins and targets.

### Windows discovery export

On the offline signing host use `routerx-control windows-library SIGNED_CATALOG
PUBLIC_KEY NEW_LIBRARY` with the corresponding signing seed on protected
standard input. Only current signed libraries can be projected. The signed
message consists of the ASCII line `routerx/windows-library/1 VERSION EXPIRES`
and one line per Windows build with space-separated game ID, role, image,
version, publisher pin, application pin and comma-separated regions. Every
line ends with LF. The final 64 bytes are the Ed25519 signature over all lines.
No destinations or private evidence are exported. Provision the expected
revision and trust pin independently. This file cannot authorize routing.

### Windows service route export

On the same offline signing host run `routerx-control windows-routes SIGNED_CATALOG PUBLIC_KEY NEW_ROUTES` with the same protected signing seed on standard input. Supply the same signed input used for discovery. The header is `routerx/windows-routes/1 VERSION EXPIRES LIBRARY_SHA256`. Each subsequent line contains game ID, region, application SHA-256, category, transport and destination socket separated by spaces. The digest covers the entire signed discovery export. The service export uses the same LF framing, 64-byte signature and 1 MiB maximum. Keep it separate from the discovery command and restrict access to the service and administrators. See [Windows provisioning](WINDOWS.md).

### Windows in-app booking

Use this mode for one configured UDP or TCP gameplay endpoint. The desktop can reserve a seat for a registered device. The account must already have an active subscription. Booking does not take payment or register a device.

1. Apply the platform migrations, including the booking table in `002.sql`. Configure managed relay delivery as above. Register the Windows client certificate using the authenticated player session and device mTLS at `POST /v1/device`. Match its DER fingerprint, application digest and the selected relay certificate in `delivery.json`.
2. Install the matching Windows library and routes, current revision and signed image. Pin the catalog authority in `library.pub` and the separate grant issuer in `authority.pub`. The client trust store must verify the platform and relay certificates under their respective DNS names.
3. On the offline catalog signing host prepare one ASCII line with single spaces between fields.

```text
routerx/windows-booking/1 PEER_SHA256 APPLICATION_SHA256 RELAY_SHA256 REVISION UNIX_EXPIRY udp GAME_IP:PORT LOCAL_PORT RELAY_IP:PORT RELAY_DNS PLATFORM_IP:PORT PLATFORM_DNS
```

Regional mode uses an administrator-provisioned `regional` directory in place of the single booking. Supply up to four signed offers named `0.signed` through `3.signed`. Version 2 uses the same fields with the domain `routerx/windows-booking/2` and two additional final fields REGION SERVER. Both are lowercase catalog identifiers. SERVER labels the signed relay and target tuple. The registered relay selector and installed signed gameplay route must agree on REGION. The renderer gets labels, expiry, slot and a menu generation. It cannot provide destinations. Automatic picks the first eligible slot in operator order. Manual requires an exact current selection. Updating the eligible set invalidates the pipe instance and stops the session. Reconnect requires renewed consent. An empty regional directory fails closed.

The existing authenticated Windows booking endpoint also accepts RXW1 operation P with zero reference and proof digest and a version 2 offer. A 204 response confirms the current account and policy check without allocating a seat. B rechecks eligibility and capacity. Neither a preview nor a signed offer authorizes forwarding. A changed offer cannot renew or release an existing assignment.

Use lowercase hexadecimal SHA-256 digests, the installed catalog revision, an expiry in Unix seconds within one day and no later than the signed image expiry, and a loopback listener port from 1024 through 65535. Use `tcp` in place of `udp` for a TCP selector. Use canonical IP socket addresses with brackets around IPv6 addresses. The DNS names are lowercase certificate identities. The signed IPs determine where the worker connects.

4. Run `routerx-control windows-booking INPUT PUBLIC_KEY NEW_PROJECTION` with the catalog signing seed supplied on protected standard input. Protect the output as device-specific inventory. Install it as `booking.signed` beside the service, writable only by trusted administrators and the service. Remove superseded offline routes when provisioning a booking-only installation. An invalid offer blocks routing while the file is present.
5. In the installed app, select the approved build and choose **Book and boost** or **رزرو و اتصال**. The service uses the enrolled Windows key for mutual TLS at `POST /v1/windows-booking`. The renderer receives fixed status labels. The service opens the endpoint only after validating the returned signed assignment against the device and route.

The lease lasts at most 90 seconds, capped by the subscription, certificate, catalog and offer. The service requests renewal halfway through the remaining interval or after 30 seconds, whichever comes first, with a one-second minimum. An identical proof retains the same deadline. A later valid proof can extend the same seat without replacing the listener. A denied or failed renewal stops forwarding. Disconnect closes the endpoint before requesting release. If release fails the server lease expires automatically. Restart requires fresh consent.

## Operator pair review

Use the HTTPS session issued by the platform login. Supply its value over a protected pipe to the routerx-pair executable. Never place credentials on the command line or paste them into shell history. The caller must trust the platform TLS certificate. Redirects are disabled.

    routerx-pair en https://operator.example prepare entry exit 7 wireguard/1 4
    routerx-pair fa https://operator.example check entry exit 7 wireguard/1 4 REVIEW_ID
    routerx-pair en https://operator.example cancel entry exit 7 wireguard/1 4 REVIEW_ID
    routerx-pair fa https://operator.example retest entry exit 7 wireguard/1 4

These examples use disposable identifiers. Replace them with a directed edge and generation from the current signed topology. Use the returned review ID for check or cancel. Each operator can hold eight pending reviews. Preparing another review never grants a production assignment. A review expires within 60 seconds or with the plan, whichever comes first.

The controller can claim the review through BeginReview. The platform never selects peer addresses. Enrolled controller jobs retain the existing 15-second ceiling and the J07 evidence window. A check consumes the result unless a bound trial is still running. Check again while running. An unclaimed review yields unsupported or unavailable evidence. The hosted enrolled fixture exercises the controller path. Ordinary services have no automatic lane dispatcher. A recent link report cannot prove delivery. The portal history keeps the last eight completed outcomes while this view is open. Export contains state codes only. An expired or rejected request requires a new review.

## Windows personal enrollment

An operator may configure a separate client certification authority using personal-ca.pem and personal-ca.key in the private platform directory. Keep this signing key on the server. Its absence disables personal issuance. Existing managed provisioning and the node authority are independent.

After login, POST /v1/windows-challenge returns a single session-bound 90-second challenge. POST /v1/windows-enroll accepts Challenge, PublicKey and Signature. The proof signs the SHA-256 digest of the ASCII domain separator RouterX Windows enrollment v1, LF, and the exact challenge. The client sends a P-256 uncompressed point and fixed-width r and s, all hex encoded. The response contains a hex DER client certificate. The client presents it to POST /v1/device with the same account cookie over verified mTLS. Issuance alone grants no lease. Certificate renewal replaces the previous registration atomically. Revocation prevents renewal with the old key. A lost key requires a new registration and removal of obsolete devices if full.

### Server device policy

Each setting inherits independently from the active plan and then the global default when there is no valid account override. Paid seat snapshots precede plan settings. A fresh installation defaults to five registered devices and five replacements per rolling 30 days with 24 hours between replacements. Initial enrollment prefers unused capacity. The database records successful replacements, not attempted requests. A renewed certificate with verified key continuity keeps the same slot. Revocation remains available during cooldown. Suspension retains history and blocks play. Above the device allowance, new admissions and extensions wait for an authorized device selection.

The implementation currently provides storage and admission controls. Policy editing, preview, rollback, quota recovery, device selection and upcoming renewal disclosures remain open in [Y01 coverage](engineering/Y01_COVERAGE.md).

## First owner passkeys (Y17 draft, disposable qualification only)

Set RX_PRIVILEGED_ORIGIN on the platform service to the single trusted HTTPS portal origin including any nondefault port and no path. Do not derive it from an incoming Host or proxy header. Migrate the platform database before enrollment. Use the existing account bootstrap procedure once to establish the initial owner. Keep the server console restricted to authorized system administrators.

1. On a private authenticated root console without recording, run the installed platform binary with arguments `owner-permit <credential-directory>`. Enter the owner handle when prompted. The process and secret appear together on the controlling terminal. Do not redirect, log, message or save the permit.
2. Open `/#owner-setup` on the configured HTTPS origin in a browser supporting WebAuthn JSON conversion. Enter the owner handle, password and console permit. Complete all steps within ten minutes of issuance.
3. Register the primary passkey and prove possession with user verification. Confirm separate physical storage and then register and test a distinct, non-syncable backup. The server checks eligibility and backup state. It cannot establish physical separation.
4. A failed proof invalidates the unfinished enrollment. If interrupted, allow an outstanding permit to expire before requesting a fresh one. After successful enrollment all existing sessions expire and the console cannot reopen enrollment. Lost keys require the independent recovery process. Never use first enrollment for recovery.

Do not activate privileged access in production. Full authorization, emergency recovery and release gates remain pending.
