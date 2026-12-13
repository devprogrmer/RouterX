# Native platform operations

The Linux engineering bundle includes the player website and operator console inside routerx-platform. Its HTTPS listener is independent of the mTLS Fabric controller. No web build tool, database container or application source is needed on the server.

## Bootstrap

The current profile expects a private PostgreSQL database and protected configuration directory. The file named database holds a pgx connection string supplied at runtime. Use a protected local socket or TLS with server identity verification. Use a migration identity for the schema and grant the runtime principal only the table and sequence privileges it needs.

Run the platform binary with migrate and the protected directory as arguments. Run bootstrap once, feeding the administrator handle and high-entropy password on separate lines through a secure pipe. Protect and escrow the one-use initial-recovery file created in that directory. The API cannot create an administrator. The installer consumes the database credential, web TLS key and certificate, and a distinct device CA trust anchor through systemd credentials.

Only enable native admission after provisioning issuer.seed, catalog.pub, catalog.version and catalog.signed together. The catalog authority and relay grant signer are separate keys. A native device authenticates its TLS certificate and account before registering. Admission reserves a seat under an account row lock and issues a grant for one catalog match. Expiry is bounded by the device certificate, subscription, catalog and five-minute lease. A denied match rolls back the transaction. Existing offline grants may remain valid through expiry. Immediate distributed revocation and automatic distribution of grants to relay processes remain open.

## Operational boundaries

Use the operator console to create plans and discounts, respond to support tickets, inspect recent usage and access events, change player access and revert the most recent routing weight. Prices are integer Toman. Orders await a server-verified payment. The payment fixture lives only in hosted tests. No production gateway is enabled.

Provider integrations default to deterministic evaluation without external calls. External model use requires explicit opt-in and separate runtime credentials. Pair adjustments are bounded and audited. An adaptive catalog entry can opt in by naming an ordered pair. Admission includes a fresh weight in its signed grant for initial leg selection. Existing grants remain unchanged through expiry. Delivery of credentials to individual devices and relays still requires provisioning.

The systemd installer currently uses a loopback listener for platform, control and relay. Hosted tests cover temporary trust material and local services. Do not treat this configuration as a public HTTPS edge or live fleet.
## Managed local PostgreSQL

On a dedicated host with native PostgreSQL running, local peer authentication, systemd, trusted installer, release public key and platform TLS credentials, use routerx-install provision platform BUNDLE REVISION. The installer checks the signed manifest, binary, revision and configuration. It reserves a dedicated service role and database and migrates as the systemd user before activation. It verifies the local certificate and schema over HTTPS. For an external database, migrate separately and use the install action.

Version changes on the managed database require a successful pg_dump into /var/backups/routerx. The root-only dump contains sensitive account data. Provide external encrypted retention and rotate after verified restore. Binary rollback does not revert database writes. Require backwards-compatible schema changes. The hosted restore test imports the archive into a separate database and verifies a marker and schema version. Live restore, operator secret handoff and off-host backup are separate operations.

## Topology, incidents and telemetry

An operator can publish Persian and English updates through investigation, monitoring and resolution. Players see active notices on refresh. The next update requires the current revision. Operator device revocation expires the associated database leases. Already-issued grants remain bounded by their original expiry.

For an admin projection, provision fabric.pub and snapshot.signed together. The projection lists only logical nodes, roles, regions, desired links and configured limits. Invalid and expired snapshots yield no rows. This describes the supplied snapshot, without claiming that every node is on that revision. Refresh systemd credentials on rotation.

The optional monitor.sha256 file contains the raw 32-byte SHA-256 digest of a dedicated scraper leaf certificate. Use a separate approved client identity under the TLS trust anchor. GET /metrics requires verified mTLS and that exact pin. It exposes eight aggregate gauges without per-account or per-node labels. The three certificate gauges count unexpired issued certificates, certificates expiring within two hours and unexpired certificates approved for renewal. The expiration warning gives operators time to verify the delivery path and authorization. These are issuance records. A successful response from the CA does not establish that the node persisted it. Use an authenticated HTTPS scrape job named routerx-platform. Load deploy/alerts.yml only for installations with signed topology reporting enabled.
## Historical route adjustments

For each accepted admin weight change, the platform can store one direction, pair identifier, transport types, revision, UTC day and three-hour slot. A pair identifier must represent a stable ordering of legs for a specific game and region. Use a new identifier after changing that definition. No player identifier, destination or raw packet is part of this history. A signed catalog still controls whether a policy can be used for admission.

The platform considers only the preceding 14 completed days for the same pair, transports and slot. Non-tied days get one vote each. When at least three days provide evidence and at least 75% disagree with a fresh recommendation, the change is limited to one percentage point in the live direction. The source is labeled with a _damped suffix. This rule cannot reverse direction, affect emergency changes, authorize unhealthy paths or override a hold. Rollback removes the associated vote. New observations prune older rows. Retention while idle needs a separate maintenance job. The thresholds are engineering defaults awaiting consented field calibration.
