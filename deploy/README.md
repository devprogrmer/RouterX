# Native installation on existing dedicated hosts

This playbook accepts an out-of-tree inventory with a routerx group. It has no hosting provider, billing or resource creation operations. Use one role per authorized target and keep SSH host verification enabled. Use an x86-64 Linux controller with Ansible Core and a protected deployment workspace for native verification. Each target needs Ubuntu 24.04 x86-64, Python for system automation, sudo, systemd and a configured authenticated package source. No source tree or build tools are installed.

Pass these variables from private inventory or a protected deployment environment.

| Variable | Required input |
| --- | --- |
| rx_role | platform, control, relay or node-agent |
| rx_package_versions | Exact version strings for every package in the role's dependency list below. Supply a protected mapping from an approved signed repository snapshot. |
| rx_revision | Approved 40-character lowercase Git revision |
| rx_bundle | Absolute controller directory with native binaries, SHA256SUMS and detached SHA256SUMS.sig |
| rx_identity | Absolute per-host controller directory with release.pub and a role subdirectory matching role_files in native.yml |
| rx_installer_sha256 | Independent trust pin for routerx-install |
| rx_key_sha256 | Independent trust pin for the raw 32-byte Ed25519 release public key |

Use ansible-playbook with native.yml and the protected inventory. The controller and host independently verify the two pins. Obtain pins separately from the transferred bundle. After checking both pins, the controller runs the approved installer without privilege escalation to verify the complete signed bundle. Keep exactly the six native executables, revision, SHA256SUMS and SHA256SUMS.sig together in the private bundle directory. The controller rejects missing or extra files, symlinks, unsigned manifests, digest mismatches and revision drift before staging. Keep the approved directory immutable throughout deployment.

For one-command staging and activation set rx_prepare_archive to true. Use an absolute rx_archive pointing at the original Linux tar.gz, an independently verified rx_archive_sha256 and an absolute rx_archive_signature pointing at the detached Ed25519 signature over SHA256SUMS. Set rx_bundle to a new directory named exactly after rx_revision under an existing private parent owned by the controller account. The playbook runs the packaged ops/stage_native.py on the controller, then checks the signed bundle with the pinned installer and follows the same deployment sequence. Python 3.11 or newer and OpenSSL 3 are required on the controller. Repeated deployment verifies existing contents without overwriting them.

To repeat this check independently, first authenticate the installer and the public key using their independent pins, then run the following command on the controller.

```sh
"$SIGNED_BUNDLE/routerx-install" verify-bundle "$SIGNED_BUNDLE" "$IDENTITY/release.pub" "$REVISION"
```

On each target the native installer verifies the release signature and the service checksum before switching versions. Only the ephemeral qualification environment creates test signatures. Unsigned engineering downloads cannot be activated with this playbook.

The platform role uses a local PostgreSQL peer database. Application listeners are loopback-only. The node agent needs an isolated, routed routerx-fabric namespace. Credential changes require coordinated rotation and fail the playbook on mismatch. Use a protected controller with no fact cache or command tracing. Never commit inventory, TLS inputs, keys, signed grants, control endpoint data or recovery material.

Serial rollout stops on first error. The installer automatically reverts failed binary activation where a prior version exists. Database reversal is separate. This does not provision an Internet-facing edge, sign production software, create a fleet identity authority or authorize deployment. Hosted acceptance targets only disposable VMs.
## First-use node credentials

The managed node-agent role can generate its Ed25519 and WireGuard keys on the target. Set rx_enroll to true in protected inventory, pin the approved agent and platform binaries through rx_agent_sha256 and rx_authority_sha256, and set rx_join_authority and rx_join_database to protected absolute paths on the controller. The first is a verified native routerx-platform binary. The second contains a database connection for the invitation operator. Use an authenticated controller with a private temporary directory and SSH host verification.

The node-agent identity directory supplies trust.der for control, fabric.pub, node.id, tls.name, controller, join-ca.pem for HTTPS, node-ca.pem for the node client trust chain and enroll.url ending in /v1/enroll. On the platform, inject the distinct node-ca.key and node-ca.pem via protected systemd credentials before enabling enrollment. The client certificate has a maximum lifetime of 24 hours. Credentials for the player service and the Fabric issuer must remain separate.

The play generates the signing request on the node, fetches only the public request, compares its requested identity to inventory, issues a five-minute voucher and redeems it over verified HTTPS. The database binds the voucher digest to that exact request and consumes it atomically. The leaf, private key pair and approved node ID are checked again on subsequent runs. Authorization to forward still requires a separate current signed Fabric assignment. Enrollment records do not imply route permissions.

If certificate delivery was interrupted after redemption, preserve the identity, verify the issuance record and suspend the node pending recovery. Never reassign an already-used voucher. Recovery from lost initial delivery and continuous distribution of new signed assignments remain release gates.

## Managed leaf renewal

Renewal is disabled by default. To authorize a new node for up to 30 days set rx_authorize_renewal to true on its first enrolled deployment. Rerunning the play does not refresh this grant or reauthorize a suspended node. The operator may separately use routerx-platform enable-renewal or stop-renewal with a protected directory containing database, node.id and the original signed join.csr. Verify the public request against the approved inventory. Older enrollment rows without an issued certificate record require separate review. Stopping renewal does not invalidate an existing certificate or withdraw routes. Withdraw the signed assignment separately.

A managed agent checks its leaf every five minutes and signs a freshness proof during the final six hours. Ensure the namespace can reach the trusted enrollment HTTPS server and has a synchronized clock. The server verifies the issuing CA, public keys, certificate generation and operator deadline. Concurrent retries with the previous still-valid certificate return the existing replacement. Only the public certificate is replaced in the private systemd state directory. Each gRPC pull loads it alongside the original local key. A restart is unnecessary. A fully expired identity fails closed. This process preserves the existing keys. Key replacement and CA rollover remain separate operations.
## Enrolled node discovery

Run the existing native platform migration before updating the service. The new health check requires the capability table. Use the same enrollment HTTPS origin and synchronized clocks. An enrolled agent in watch mode reports software support immediately and every 20 seconds, independently of controller pulls and certificate renewal. The signed statement covers the current certificate, timestamp, WireGuard assignment format, address families and one-link limit. It does not certify kernel availability, spare capacity or observed link health.

The server accepts canonical reports at `POST /v1/node-capability` over TLS 1.3. It requires the current enrolled leaf, valid node CA chain, matching public keys and an Ed25519 signature. It accepts a timestamp within the previous ten seconds or one second ahead and retains only a strictly newer observation per identity. An agent behind a shared address shares its source request budget with other agents. Do not send guest or game traffic to this endpoint.

On the protected deployment controller, create a private generation workspace with the discovery database credential and pinned `node-ca.pem`. Keep the signing seed separate. Create `roles/<approved-id>/` for each independently approved node. Directories need mode 0700 and files 0600. The operator owns the inventory. Keep it read-only to agents and the online platform.

1. Supply a canonical `role.json` per directory using the exact order and case of the fields below. The example uses reserved fixture addresses. Actual endpoints belong only in protected inventory.

   ```json
   {"ID":"example-exit","Region":"lab","Role":"egress","State":"active","Pool":"lab","Overlay":"10.48.0.2","Underlay":"192.0.2.2:39155"}
   ```

2. Set `rx_fabric_role_dir` for each new node to the absolute controller directory for that identity. During enrollment Ansible stores the invited public `join.csr` there and checks both digests before delivering the voucher. A conflicting pin fails closed. For an existing enrollment use the original authenticated request from protected inventory. Never substitute a request received from an unverified endpoint.
3. Use `routerx-platform discover-live PRIVATE_DIR` with a canonical generation header on standard input, containing `Generation`, `NotBefore`, `Expires`, `Port` and, for successors, `PreviousSHA256`. Omit members. Every active approval must have a matching current certificate and compatible signed observation no older than 60 seconds. Inactive approvals still require matching identities. The command refuses incomplete input or an existing output. Review the generated private `pairs.json` before passing it to the independent planner. Keep the existing explicit-inventory command separate.
4. On refusal verify the migration, clock, enrollment leaf, state directory, controller-side CSR and authorized role. A one-shot `routerx-node-agent --announce PRIVATE_DIR STATE_DIR` can refresh an offer after repair. Repeated reports in one second are refused. Withhold publication on failure. Existing authorization ends according to the signed lease. A report cannot create a route or change an assigned role.

## Automatic topology changes

Use one writable PostgreSQL primary per dedicated Fabric key. Fence a failed primary before promoting another. Never use independent writable copies, reset the head, or reuse the same key with the manual planner. An unreachable primary stops issuance. After restoring an older backup, keep signing disabled until the latest committed head is recovered or trust is rotated.

On the protected deployment controller, run the migration and grant the issuer read access to enrollment and capabilities plus select, insert and update on `rx_fabric_heads`. Keep that write permission and the seed away from the HTTP service and agents. Use the private approval directory above with a mode 0600 raw 32-byte `fabric.pub` and immutable `proposal.json`. Use the canonical header order with `Generation` set to zero, current Unix `NotBefore`, `Expires` within 900 seconds, and approved `Port`. Append `PreviousSHA256` containing the lowercase SHA-256 of the entire preceding signed file for every successor. Only the first proposal omits it.

Run the one-shot issuer on an approved change or lease renewal. Supply the seed through a protected input stream. Use an absolute path for each executable and the workspace. A trusted publisher can forward its input to the native installer on a separate host.

```sh
bash deploy/reconcile.sh "$PLATFORM_BIN" "$APPROVED_DIR" "$PUBLISHER" publish control < "$SEED_FILE"
```

The issuer attempts the transaction lock three times with 50 and 100 ms waits. It releases signed bytes only after commit. The wrapper delivers those same bytes up to three times with a 15-second timeout per attempt. Retain the published digest for the next approval. After lost acknowledgement, retry the unchanged workspace while the lease and proofs remain fresh. If the lease has expired, retrieve the committed snapshot digest from the protected head and approve a fresh successor. For rollback, reapprove the previous settings against the latest digest. Agents reject decreasing generations and conflicting snapshots at the same generation.

## Health-aware maintenance

Use the additive platform migration before upgrading the platform and both agents. Enable link reports on every member. Give the deployment issuer read access to link reports, Fabric reservations and lease expiries. The admission service needs read and row-lock access to the Fabric head and permission to insert reservations. Keep the signing seed on the deployment controller.

To opt in, append `"Schedule":true` after the parent digest in the proposal, or after the port for a new authority. Use version 2 capability announcements and managed-set support throughout the pool. Reconcile on each approved generation, with new timestamps and the latest committed digest. A scheduled authority rejects a return to the unscheduled protocol. Publish to both the reporting platform and control service. Keep the lease long enough to cover the five-minute game seat and allow time for agents to report before proposing another change.

For each protected delivery, append a `Fabric` object to its delivery.json rule. Set `Authority` to the lowercase hex of the 32-byte Fabric public key and `Ingress` to the operator-approved entry ID. Bind all affected relays before accepting games and retain those bindings through maintenance. Unbound deliveries do not reserve a Fabric path. Initial activation requires a window without outstanding unbound sessions.

Request maintenance by setting the role state to `drain`. If a change would replace a worker serving an active reservation, reconciliation commits an authority-wide admission pause and exits 75 without emitting a snapshot. Keep the existing plan published. Retry the proposal after release or expiry, refreshing its times if needed. A safe successor clears the pause. Confirm that the drained node has no links before removing its approval. To restore it, reapprove the identity as active and wait for fresh capability and stable unassigned reports. This procedure protects authorized sessions from planned changes. Physical failures can still interrupt traffic.

## Live signed assignment publication

The protected inventory can opt into these settings independently.

| Variable | Applicable role | Additional input in the private role directory |
| --- | --- | --- |
| rx_live_plan | control or platform | fabric.pub and snapshot.signed, both issued under the same fabric authority |
| rx_monitoring | platform | monitor.sha256 for the authorized metrics certificate |
| rx_report_links | node-agent | health.addr for the platform, with the TLS requirements in [platform operations](../docs/PLATFORM.md) |

Keep the role directory root-owned with mode 0700. The regular native playbook stages a signed assignment and calls the pinned installer. On first adoption, reconcile the service once to activate its private read-only directory mount. Subsequent plan publications are atomic and leave the process running. The read-only mount contains just the plan. Host access remains restricted by the private parent. Never expose the plans directory as a shared folder or write into it directly.

To rotate independently after adoption, use the verified installer on each applicable host.

```sh
sudo routerx-install publish control < "$APPROVED_SNAPSHOT"
sudo routerx-install publish platform < "$APPROVED_SNAPSHOT"
```

Keep the controller copy used for subsequent deployments synchronized. The replacement must be valid at publication time. Repeating identical bytes is safe. A conflicting generation, an older generation or a broken signature fails. An expired prior snapshot still sets the generation floor. Roll back configuration by signing the corrected state at a higher generation. Preserve the plan directory across upgrades. Do not remove the directory to return to old startup credentials.

Publication is atomic on each machine. It is not a distributed transaction. Confirm the new generation in the admin view and wait for fresh node reports before treating rollout as complete. A lagging platform may temporarily reject reports for a newer controller plan. Never extend an expired lease to conceal a delivery failure. The playbook does not schedule future signatures.
## Game admission

Opt into rx_admission only on a platform with an approved game catalog. Supply issuer.seed, catalog.pub, catalog.version and catalog.signed through the protected platform identity directory. The private key used to sign catalog revisions stays outside the platform. Keep the bootstrap credential files stable across subsequent deployments. Publish newer signed catalogs in the authenticated admin view. See docs/PLATFORM.md for version and recovery details.
## Grant-driven relays

Enable rx_admission and rx_delivery on the platform and provision the protected delivery.json described in [platform operations](../docs/PLATFORM.md). For each assigned relay set rx_grant_pull to true. Use a fresh role directory. Supply bind, trust.der, leaf.der, key.der, authority.pub and the following private inputs in place of game.grant.

- delivery.addr holds the platform IP and port reachable over the protected network. delivery.name must match its TLS server certificate.
- delivery-ca.der holds the platform CA. delivery.pem and delivery.key identify this relay for mutual TLS.
- delivery.peer holds the enrolled device certificate digest in lowercase hex. delivery.transport matches the signed catalog transport.

Run the same native playbook after approving both roles. The installer verifies the supervisor and relay against the signed bundle. The unprivileged service polls every three seconds after each request. An active unit with no game socket is expected before admission. Confirm an actual game exchange after checkout. The grant lives under /run/routerx-relay and is discarded on withdrawal. Keep the loopback binding behind the managed network ingress. Retain the offline mode for separately provisioned relays. Never copy a grant manually into a supervised role.

## Native package locks and protected initialization

The platform lock includes postgresql, postgresql-client, openssl, gpg, gpg-agent and util-linux. Control requires ca-certificates, openssl, nftables and util-linux. Relay requires ca-certificates. The node-agent lock includes iproute2, nftables and wireguard-tools. Quote version strings in inventory. The playbook rejects missing or extra names, requests exact versions without downgrades or automatic removals and compares dpkg state before activation. Package locks cover these direct dependencies. Keep repository metadata and transitive dependencies under separate snapshot control. A hosted fixture derives disposable lock values from the runner. Those values have no deployment authority.

For a fresh loopback controller, `bootstrap.sh control DNS_NAME PORT SERVER_CA_SHA256 CLIENT_CA_SHA256` expects a private root-owned /etc/routerx/inbox with server.crt, trust.der, leaf.pem, key.pem, fabric.pub and snapshot.signed, each a root-owned 0600 regular file. Obtain both pins independently. The server CA pin covers the PEM file and the client CA pin covers DER. Use the intended service network namespace. The helper validates TLS and creates a dedicated runtime nftables rule before exposing the new configuration directory. Retire the inbox through the credential custodian. Check the rule again after namespace or machine restart. Existing installations and existing firewall tables require reconciliation. Never replace existing trust silently.

Use the authenticated platform executable after database migration. Run `administrator.sh ABSOLUTE_PLATFORM ABSOLUTE_DIRECTORY HANDLE` as the application database owner. The 0700 private directory holds a 0600 database descriptor. Move initial-password and initial-recovery into separate approved custody immediately. If setup is interrupted, inspect the account and protected files before retrying. The helper never overwrites either output. Do not copy these files into deployment bundles.

## Recovery on an isolated target

Verify the root-only custom dump with the native installer first. The optional GnuPG wrapper `vault.sh seal INPUT OUTPUT` accepts basenames inside /var/backups/routerx and one independent 32-byte random secret encoded as lowercase hexadecimal on protected stdin. Keep escrow separate from the archive and disable tracing. `vault.sh open INPUT OUTPUT` publishes a new 0600 file only after integrity verification. A separate sealed issuer seed allows a byte comparison against the protected original. The wrapper does not remove source data. Retain the verified archive and apply the approved plaintext retention policy.

Restore only authenticated archives into a new isolated PostgreSQL database. Check schema, catalog and marker data before any cutover. The reversible change in reverse-indexes.sql is limited to four secondary indexes. Run against a quiesced restored database with psql error stopping enabled. Replay control/internal/platform/002.sql in one transaction to restore them. Never use this procedure to drop account data, remove a uniqueness constraint or lower a generation fence. Hosted timings exclude host replacement, external custody and physical recovery under E04.

## Controlled upgrades of installed services

Use one protected management host and one writer per service. Keep the same independently pinned, fleet-capable installer at /usr/local/sbin/routerx-install on each machine. Use unique SSH aliases in root-owned configuration, pinned host keys and a restricted deployment identity authorized only for the approved target operations. Reserve "local" for the management host. Never supply SSH arguments, credentials or URLs in a plan.

1. Prestage both signed bundles with the existing native playbook and rx_fleet_stage_only=true. Keep /var/lib/routerx-deploy/<revision> private and retain both revisions until rollback closes. Check database backups and schema compatibility separately. A rollback restores executables and service units. It cannot undo data migrations.
2. Place the identical private plan at /var/lib/routerx-fleet/plan.json on the manager and /etc/routerx/<role>/fleet.json at each target. Write each local alias to fleet.host alongside fleet.json. Use root ownership, directories 0700 and files 0600. Protect these files and the journal from service users. No inventory belongs in Git.
3. Use compact JSON in exactly this field order, replacing the version placeholders with the current symlink value and the independently approved candidate version. Each value is the 40-character lowercase Git revision, a hyphen and the 64-character lowercase SHA-256 of that role binary. Use distinct revisions. Start with one canary, then at most 32 members per wave, 32 waves and 256 unique host and role pairs in total.

```json
{"Epoch":1,"Waves":[[{"Host":"canary","Role":"control","From":"OLD","To":"NEW"}],[{"Host":"edge","Role":"relay","From":"OLD","To":"NEW"}]]}
```

4. Approve the SHA-256 of the exact file bytes including any final newline. Run routerx-install fleet advance HASH 1 as root. Inspect routerx-install fleet status HASH 1 and independent end-to-end traffic and error metrics before explicitly advancing each subsequent wave by number. Automated checks cover staged signatures, service unit, process identity and readiness. Control requires a TCP connection, platform uses HTTPS and enrolled agents check identity. A healthy relay process alone cannot prove game delivery.
5. On a pause or interruption inspect state.json and the failed service journal. Resolve the cause and use fleet resume HASH WAVE for the current forward wave, or fleet rollback HASH WAVE to restore all attempted members in reverse order. Repeat rollback if interrupted. An uncertain target is reconciled under its installer lock. Never delete a fence, use concurrent manual installs, edit a journal or skip a failed member. The status log records operator UID hints, timestamps and zero-based plan indices. Correlate with independent sudo logs for attribution.
6. Retain the approved plan with the terminal audit record. Use a strictly higher epoch only after completion or reversion. Back up the private journal and fence state before moving management ownership. Fence the original writer first. Never run two independent managers.
