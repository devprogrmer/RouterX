# RouterX engineering operations

The engineering inventory is unsigned. It provides source revisions, integrity evidence and deployment materials. It grants no permission to deploy. In the packaged kit run commands from the operations directory. In a source checkout use the repository root and find the example inventory under ops. Consult deploy/README.md for role files and docs/PLATFORM.md for database, certificate, admission and payment procedures.

For a downloaded engineering kit, start in its top-level directory and compare KIT.SHA256 with the independent copy linked from the reviewed source revision. Run `sha256sum --strict -c KIT.SHA256` on an authorized management host before using any playbook. It covers the contents of this kit. SHA256SUMS also lists separately downloaded packages and Linux archive members. An independently verified release signature is still required for activation.

## Proposed field layout

Start with isolated Ubuntu 24.04 x86-64 hosts with systemd, Python, administrative access, time synchronization, authenticated package sources and an independently protected management network. The host needs only native packages and verified binaries. Keep the signer separate from services. No Docker or source build is needed on a target.

| Role | Initial estimate per host | Provision before activation |
| --- | --- | --- |
| Platform with local PostgreSQL | 4 vCPU, 8 GiB, 100 GiB NVMe | Encrypted backups, separate restore target, web TLS, trust, monitoring pin, administrator recovery escrow |
| Fabric controller | 2 vCPU, 4 GiB, 30 GiB | Controller TLS and pinned fabric authority, valid signed assignments |
| Relay | 2 vCPU, 4 GiB, 30 GiB | Authenticated relay identity, grant authority, approved game endpoint and either an offline grant or a private delivery assignment |
| Dedicated observer | 2 vCPU, 4 GiB, 50 GiB SSD | Approved native Grafana and Prometheus packages, client identity and authorized management path |
| Node agent | 2 vCPU, 4 GiB, 30 GiB | Isolated routed routerx-fabric namespace, kernel WireGuard, nftables, iproute2 and enrollment credentials |

Before provisioning, run `ansible-playbook -i "$PRIVATE_INVENTORY" preflight.yml --check --limit "$CANARY"` from the kit's operations directory. In a source checkout use `ops/preflight.yml`. Target existing authorized hosts only. Each must belong to exactly one service group. This read-only play checks the supported role, optional service flags, Ubuntu version, architecture and systemd. For node agents, it also reports whether the fabric namespace entry exists. Inspect the namespace and test WireGuard separately before activation. Compare the observed CPU threads, memory and filesystem under /var/lib with the estimates. The reported tuple gives vCPUs, GiB RAM and GiB storage, in that order. Investigate low space, a negative or unknown clock synchronization result and any capacity shortfall before installation. The report stays in the private Ansible output. It does not evaluate network capacity, working credentials, kernel WireGuard, database restore or deployment authorization.

The figures are initial test allocations, without a measured concurrency guarantee. Use distinct ingress networks and stable egress near the game destination. The current agent owns one pair per namespace. Select a link speed from measured bidirectional peak traffic including encapsulation, repairs, bursts and reserve capacity. Retain the direct route for comparison. Observe packet drops, queue depth, tail latency, memory, CPU, database latency, link saturation and available storage before raising load. Shared carriers can correlate failures even with separate hosts.

## Prepare the native bundle

Use a protected Linux controller with Python 3.11 or newer, OpenSSL 3 and Ansible Core. Keep controller inputs outside this checkout. Only use an approved archive, an independently authenticated release key and a detached Ed25519 signature over the original SHA256SUMS file. The current engineering downloads have no release signature and cannot be activated with this procedure.

For a single automated rollout use rx_prepare_archive with the [native deployment inputs](deploy/README.md) in the private inventory. Set rx_bundle to the private parent directory followed by the approved revision. The standard deployment command stages the archive automatically before invoking the installer. To prepare or verify the bundle separately, run the following from the verified operations directory as the deployment account. Prepare an absolute, private directory owned by that account for STAGE_PARENT. Set ARCHIVE to the original routerx-linux-x86_64.tar.gz file and RELEASE_PUBLIC_KEY to the raw 32-byte public key. Obtain the expected revision, archive digest, installer digest and authority digest through the independent release channel. The deployment inventory must use the same revision and trust pins.

```sh
python3 -I ops/stage_native.py \
  --parent "$STAGE_PARENT" --archive "$ARCHIVE" \
  --signature "$DETACHED_SIGNATURE" --public-key "$RELEASE_PUBLIC_KEY" \
  --revision "$REVISION" --archive-sha256 "$ARCHIVE_SHA256" \
  --installer-sha256 "$INSTALLER_SHA256" --key-sha256 "$KEY_SHA256"
```

On success point rx_bundle at the revision directory under STAGE_PARENT. The command stages only six native programs, revision, SHA256SUMS and its detached signature. It verifies all checksums and the signature before exposing the new directory. A repeat accepts an identical directory and refuses to replace a different one. Keep the prior revision available during rollout. No program from the archive runs during staging. The playbook independently verifies the approved bundle before contacting the service installer.

## Activation sequence

1. Use a protected x86-64 Linux management host with Ansible Core. Obtain the exact approved Linux revision in manifest.json under runs.transport.revision. Use runs.transport.native_sha256 to compare all six native executables, revision and the exact SHA256SUMS file before requesting approval. Do not normalize its line endings. Engineering hashes alone provide insufficient authority to install. Obtain the detached release signature and independent verification pins through the authorized signing process. Never self-sign the public engineering downloads for production.
2. On the management host, copy inventory.example.yml outside source control. The template uses a disabled connection and unset values. Choose the authenticated SSH connection only after confirming host keys and approved targets. Supply per-host identity directories, verified release directory, revision, installer digest and authority digest. Remove unused roles and use one dedicated role per machine. Keep addresses, secret paths and private material out of public logs.
3. Provision the private management route before relying on remote control. Installed listeners are loopback-only. A separately approved ingress path must preserve end-to-end TLS identities. Reserve a dedicated namespace for each node. Enable optional enrollment only after configuring its trusted authority. Deploy a valid signed snapshot for the initial members. Monitoring and reporting are optional and require their protected inputs.
4. Validate the private inventory and stage a single approved canary. The controller first checks the two independent pins and verifies the entire signed bundle with the pinned installer. Keep only the six executables, revision, SHA256SUMS and SHA256SUMS.sig in the bundle directory. The deployment installs runtime packages, validates binary trust, prepares the service, migrates the platform schema when applicable and checks activation. Bootstrap the operator once through the private procedure. The initial template uses already provisioned credentials.

```sh
ansible-playbook -i "$PRIVATE_INVENTORY" deploy/native.yml --syntax-check
ansible-playbook -i "$PRIVATE_INVENTORY" deploy/native.yml --limit "$CANARY"
```

5. Confirm the expected revision, TLS readiness, generation, node identity and current observations. Repeat for the same canary and investigate any unexpected change. Roll onward serially only after proving health and rollback. For renewal publish a higher signed generation before expiry. Record confirmation from each role. Matching generation alone cannot demonstrate packet delivery.

## Managed game admission

Use a fresh dedicated role directory for each host. The template leaves all commercial assignment switches disabled. When a reviewed catalog, enrolled device and trusted payment test environment are available, follow docs/PLATFORM.md and deploy/README.md in the packaged operations directory.

1. Enable rx_admission and rx_delivery together on the platform. For Android enable rx_mobile with an independent profile signer and route inventory. Keep private keys and customer fingerprints outside the operations kit.
2. Enable rx_grant_pull on each assigned relay. Configure the protected management route to the platform first. Plan one supervisor per game assignment. A two-destination Android profile requires two distinct relay sockets.
3. Before admission, verify the supervisor is active without a listening game socket. During an authorized test subscription, check the exact signed game rules, application identity, both endpoints, receipt of game replies and subscription seat count.
4. Verify withdrawal by reversing a test payment. Confirm that the platform no longer delivers grants and each affected listener closes. During loss of platform connectivity existing grants may run until signed expiry. Recovery after worker loss requires another successful poll. Admission and revocation tests do not establish uninterrupted gameplay across renewal.

## Troubleshooting

| Symptom | First action | Evidence before resuming |
| --- | --- | --- |
| Installer refuses bundle or credentials | Keep the prior version. Compare independent pins, revision, detached signature and identity files | Successful native verification using the intended trust roots |
| Interrupted activation | Preserve the pending record and previous binaries. Use the documented recovery action for that role | Original service health, revision and TLS bind verified |
| Database migration or restoration failure | Stop rollout, preserve the pre-upgrade dump and verify restoration into a separate database | Schema and representative row checks, reviewed rollback decision |
| Missing reports | Check clocks, mutual TLS trust, agent destination and digest on controller and platform | New observations for the same signed generation |
| Unexpected or missing interface | Check ownership of the namespace, signed peer, expiry and reconciliation logs | Correct interface and authorized traffic, no unrelated traffic |
| Relay service is active without game traffic | Check admission, certificate assignment, catalog version, issuer and grant expiry. Inspect the listener separately | Confirmed replies from the authorized game and no forwarding from unrelated apps |
| Health appears normal but a game stalls | Compare the game endpoint, grant lifetime, relay and egress separately | Measured end-to-end traffic and a direct comparison |

## Before player testing

Use signed OS-compatible clients and drivers. Verify rollback and clean removal on supported Windows systems. Validate per-game isolation, anti-cheat compatibility, Android radio changes, background restrictions, data cost and battery on physical devices. Complete dependency remediation, independent security and licensing review, payment-provider sandbox reconciliation and recovery exercises. Run opt-in tests across Iranian fixed and mobile ISPs, with consistent endpoints and time windows. Preserve percentile latency, jitter, burst loss, bytes, disconnects and session continuity separately for direct and routed paths. Keep raw traffic and user identities out of reports.
## Binary inventory

The packaged binary.cdx.json links the downloaded Windows, Android and Linux files to the source revisions checked by the workflow. It includes the two Android JNI library digests, the six Linux program digests and the Go module versions read from five Linux programs. The hosted verifier rejects an unexpected role, architecture, toolchain, conflicting embedded revision, replacement or mismatched dependency record. If the compiler supplies module sums they must match go.sum. The hosted build uses an isolated checkout of the exact source revision and compares the embedded portal files with the browser test bundle. All five Go programs must report the recorded revision and an unmodified source tree. This check covers tracked source state. It cannot certify the build toolchain or replace trusted signing.

The Windows target inventory in windows.cdx.json contains third-party Cargo packages for normal and build edges of the desktop x86-64 MSVC target. The workflow reconstructs that dependency tree separately, compares it with the lockfile and requires the scanned component set to match exactly. It does not assert that every build dependency ships in the installer. Preserve the full source advisory gate for other components and platforms.

Coverage remains partial. The inventory cannot establish the complete Rust, Android framework, Windows or frontend dependency graph from compiled files. Keep the source SBOM, advisory results and trusted release signature requirements alongside it. No downloaded program runs during inventory.

## Managed Prometheus service

Activation and reapply require the running systemd process to use the verified Prometheus executable. The playbook waits for a successful scrape and desired-node count sampled after the check began on the observer clock. A process change during the check fails deployment. If reapply fails on an active host, the existing service stays running for investigation. Check service logs, the active executable, clock stability, TLS identity and platform reachability before retrying.

Use this option on a private, dedicated Ubuntu 24.04 x86-64 observer with a free loopback port 9090. For automated installation, set rx_observer_install to true. Point rx_observer_binaries at an absolute controller directory containing the approved Linux x86-64 prometheus and promtool executables from an authenticated distribution. Set rx_observer_sha256 to a mapping with separate lowercase SHA-256 values for prometheus and promtool from the independent release review. The playbook verifies both files before copying either program into /opt/routerx-observer. It verifies both installed hashes before service activation. Reapplication refuses changed programs and permissions. Tool rotation requires a separately reviewed maintenance window. The default installation mode uses existing approved executables under /usr/bin. Keep the distribution’s default service separate and disabled on this new machine. Existing observers with their own Prometheus service can skip this option and follow the dashboard instructions below.

1. Prepare a protected identity directory on the controller. It must contain platform-ca.pem for the server certificate chain, monitor.pem for the dedicated client certificate and monitor.key for its private key. Set the platform monitor.sha256 pin to the raw SHA-256 digest of the DER client leaf as described in docs/PLATFORM.md. Use separate monitoring and game credentials. Never place this directory inside the operations kit.
2. On the private inventory copy only, configure the authorized SSH connection for routerx_monitoring, set rx_scrape to true, and supply rx_scrape_identity as the absolute directory path. Set rx_scrape_host to a private DNS name or IPv4 address, rx_scrape_port to an integer, and rx_scrape_name to the platform certificate DNS name. Configure a protected management route to the platform that preserves end-to-end TLS first. A local-only platform listener cannot be reached across hosts without it. Enable rx_scrape_alerts for the five platform rules only when using signed topology reporting. Also enable rx_scrape_links for the two link alerts only if every assigned node reports link observations. Both options default to false. Configure them before initial installation. Check active rules in the local Prometheus rules view and arrange separate notification delivery.
3. Run `ansible-playbook -i "$PRIVATE_INVENTORY" monitoring/scrape.yml --limit "$MONITOR_CANARY"`. The playbook installs a dedicated systemd service under a dynamic identity, loads private files via systemd credentials, validates configuration with promtool and queries Prometheus for a healthy platform gauge before enabling startup at boot. It requires TLS 1.3, verifies the server name and refuses redirects. The scrape interval is 15 seconds. Initial retention is seven days or 20 GB, whichever limit is reached first. Keep reserve disk space for the write-ahead log and compaction.
4. Repeat with the same inputs to confirm idempotency. A mismatch in rules, reporting profile or other managed files requires a separately reviewed update. The playbook stops a new unhealthy instance. It preserves a previously active instance on failed verification. After failure inspect service health and the platform certificate pin privately. Retain the old configuration, trust chain and state before any planned rotation. No automated secret rotation or alert notification delivery is included here.

## Fleet health dashboard

Reserve a separate private Ubuntu 24.04 x86-64 monitoring host with native Grafana OSS and Prometheus. Start with 2 vCPU, 4 GiB RAM and 50 GiB of SSD storage for the field trial. Adjust disk and retention after measuring ingestion. The playbook assumes standard Grafana paths, systemd, organization 1 and local-only HTTP listeners on ports 3000 and 9090. Restrict operator access through authenticated private management. Use a dedicated Grafana organization with no unrelated data sources. Review the [Grafana signing key and repository](https://apt.grafana.com/) before installing approved packages.

1. Use the managed service above or enable the platform monitor pin and configure a protected Prometheus scrape job named `routerx-platform` using its dedicated client identity and the platform CA. Verify TLS, fresh scrapes, time synchronization and the separate alert delivery path. Install the link rules only where all signed nodes report. Never expose the metrics endpoint, database, or dashboards publicly.
2. In the private inventory, replace the disabled connection for `routerx_monitoring`, enable `rx_fleet_dashboard` and select a dedicated host. Confirm that the data source UID `routerx-prom`, dashboard UID `routerx-fleet` and RouterX provisioning paths are reserved. Preserve existing settings before the first deployment.
3. Run `ansible-playbook -i "$PRIVATE_INVENTORY" monitoring/configure.yml --limit "$MONITOR_CANARY"` from the kit. The playbook checks local services, provisions the data source, provider and dashboard, and restarts Grafana on changes. Schedule the restart within an approved maintenance window. On a publication, restart or health failure the playbook restores the three managed configuration paths, restarts Grafana, checks database health and fails the rollout. Inspect the result before retrying. Files at these paths must be regular root-owned files in group grafana with mode 0640 and no extra hard links. Keep each at or below 1 MiB. The host keeps recovery copies in a private temporary directory under /run until activation or restoration succeeds. These copies cannot survive a reboot. If rollback itself fails, preserve the directory for incident response. An interrupted controller, an unreachable host or a Grafana database change requires separate recovery. Keep independent backups. Reapply the last reviewed monitoring directory after restoring host access.
4. Sign in as a viewer and inspect *RouterX · Fleet health*. Check all eight panels against Prometheus. A blank scrape panel needs investigation. A zero plan lifetime includes missing topology. Unreported nodes cannot confirm interface health. Recent handshakes and reserved seats do not establish gameplay or latency. Keep approved incident notifications separate from dashboard access.

## Evidence timing

The inventory records the workflow attempt and ties each package creation time to that attempt. On a rerun, retained files from earlier attempts cannot satisfy the package checks.
## Dependency declarations

The file windows-licenses.json records the license field or a license file digest from each active Windows desktop Cargo dependency, matched by name, version and package source. Missing declarations are recorded separately. The registry checksum identifies the locked crate. This inventory requires independent review before distribution and excludes other build systems and application assets.
## Paired field measurements

For an authorized trial, compare end-to-end game round trips in matched direct and routed sessions. Obtain consent first. Use a game-approved source with known exchange order, the same endpoint, game version, device, access network, application payload size, cadence, measurement timeout and wire accounting boundary. Alternate which mode runs first. Do not mix in relay-only RTT. Keep raw samples off GitHub and out of shared logs. The hosted checks use controlled fixtures only.

The packaged offline comparator accepts one UTF-8 JSON object on standard input, with no free text or identifiers. In an authorized private trial environment use `python3 -I compare_sessions.py < "$PAIRED_INPUT" > "$SUMMARY"` from the operations directory. Input is limited to 8 MiB.

| Object | Required fields |
| --- | --- |
| Root | version set to routerx/paired/1, scope set to game-round-trip, consent and matched set to true, pairs containing 2 to 24 matched pairs with equal counts of each order |
| Pair | first set to direct or routed, interval_ms from 10 to 10000, payload_bytes from 1 to 65535 per request, direct and routed measurement objects |
| Measurement | rtt_us with 100 to 10000 equal-count ordered entries per side, integer microseconds from 1 to 60000000 or null for a timeout. Include total wire_bytes in both directions, disconnects and observed egress_changes as integer counts. Exclude unrelated traffic. |

Use the same measurement window on both sides. Do not assume a missing counter is zero. The comparator cannot verify consent, counter accuracy or that conditions were matched. If data are unavailable, record the gap separately. Compare the nearest-rank median, P95 and P99, P95 absolute RTT change between adjacent replies, total and consecutive loss, disconnections, egress changes and percentage wire cost. A timeout breaks adjacency. At least 100 responses are required on both sides to classify a latency change. Report all paired outcomes, including regressions. Lower latency with more loss, egress changes or disconnections is flagged as a reliability regression. A comparison cannot enable routing or qualify a release.

Read the groups alongside the individual outcomes. Each group holds one cadence, payload size and request count. It separates sessions that ran direct first from sessions that ran routed first. For each order, review the outcome counts, total traffic, losses, disconnections, egress changes and the median of the paired P95 differences in microseconds. Negative values mean the routed P95 was lower. Every window contributes to totals, including complete outages. The median requires at least 100 successful replies per leg of an individual pair.

An unbalanced group has different numbers of pairs in each order. An incomplete group lacks sufficient replies in at least one pair. For balanced, complete groups, opposite signs indicate that reversing the order changed which route appeared faster. Repeat measurements under matched conditions. The same sign can mean both orders were slower. Review reliability regressions separately. These descriptive comparisons do not establish causality or statistical significance.
## Native Linux helpers

Verify the kit manifest before using any helper. Run the scripts with Bash from the operations directory. See deploy/README.md for controller bootstrap, initial administrator custody and protected backup handling. The kit includes deploy/reverse-indexes.sql and its forward counterpart deploy/002.sql for isolated database recovery.

On an unused amd64 observer, stage the two independently approved packages as an unprivileged user in a private parent directory. Use an absolute, absent destination and obtain both exact Debian versions and SHA-256 values separately from the packages.

```bash
bash monitoring/stage-packages.sh "$DEST" \
  "$GRAFANA_DEB" "$GRAFANA_VERSION" "$GRAFANA_SHA256" \
  "$PROMETHEUS_DEB" "$PROMETHEUS_VERSION" "$PROMETHEUS_SHA256"
```

Both packages must pass validation before extraction. Staging creates a package tree without starting services. Use its usr/bin directory for the pinned observer programs. Configure the local Grafana service with private credentials before provisioning dashboards.
