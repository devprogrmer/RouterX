# RouterX engineering operations

The engineering inventory is unsigned. It provides source revisions, integrity evidence and deployment materials. It grants no permission to deploy. In the packaged kit run commands from the operations directory. In a source checkout use the repository root and find the example inventory under ops. Consult deploy/README.md for role files and docs/PLATFORM.md for database, certificate, admission and payment procedures.

## Proposed field layout

Start with isolated Ubuntu 24.04 x86-64 hosts with systemd, Python, administrative access, time synchronization, authenticated package sources and an independently protected management network. The host needs only native packages and verified binaries. Keep the signer separate from services. No Docker or source build is needed on a target.

| Role | Initial estimate per host | Provision before activation |
| --- | --- | --- |
| Platform with local PostgreSQL | 4 vCPU, 8 GiB, 100 GiB NVMe | Encrypted backups, separate restore target, web TLS, trust, monitoring pin, administrator recovery escrow |
| Fabric controller | 2 vCPU, 4 GiB, 30 GiB | Controller TLS and pinned fabric authority, valid signed assignments |
| Relay | 2 vCPU, 4 GiB, 30 GiB | Authenticated relay identity, grant authority, approved game endpoint and grant |
| Node agent | 2 vCPU, 4 GiB, 30 GiB | Isolated routed routerx-fabric namespace, kernel WireGuard, nftables, iproute2 and enrollment credentials |

The figures are initial test allocations, without a measured concurrency guarantee. Use distinct ingress networks and stable egress near the game destination. The current agent owns one pair per namespace. Select a link speed from measured bidirectional peak traffic including encapsulation, repairs, bursts and reserve capacity. Retain the direct route for comparison. Observe packet drops, queue depth, tail latency, memory, CPU, database latency, link saturation and available storage before raising load. Shared carriers can correlate failures even with separate hosts.

## Activation sequence

1. Obtain the exact approved Linux revision in manifest.json under runs.transport.revision. Check SHA256SUMS against the matching binaries. Obtain the detached release signature and independent verification pins through the authorized signing process. Never self-sign the public engineering downloads for production.
2. On the management host, copy inventory.example.yml outside source control. The template uses a disabled connection and unset values. Choose the authenticated SSH connection only after confirming host keys and approved targets. Supply per-host identity directories, verified release directory, revision, installer digest and authority digest. Remove unused roles and use one dedicated role per machine. Keep addresses, secret paths and private material out of public logs.
3. Provision the private management route before relying on remote control. Installed listeners are loopback-only. A separately approved ingress path must preserve end-to-end TLS identities. Reserve a dedicated namespace for each node. Enable optional enrollment only after configuring its trusted authority. Deploy a valid signed snapshot for the initial members. Monitoring and reporting are optional and require their protected inputs.
4. Validate the private inventory and stage a single approved canary. The deployment installs runtime packages, validates binary trust, prepares the service, migrates the platform schema when applicable and checks activation. Bootstrap the operator once through the private procedure. The initial template uses already provisioned credentials.

```sh
ansible-playbook -i "$PRIVATE_INVENTORY" deploy/native.yml --syntax-check
ansible-playbook -i "$PRIVATE_INVENTORY" deploy/native.yml --limit "$CANARY"
```

5. Confirm the expected revision, TLS readiness, generation, node identity and current observations. Repeat for the same canary and investigate any unexpected change. Roll onward serially only after proving health and rollback. For renewal publish a higher signed generation before expiry. Record confirmation from each role. Matching generation alone cannot demonstrate packet delivery.

## Troubleshooting

| Symptom | First action | Evidence before resuming |
| --- | --- | --- |
| Installer refuses bundle or credentials | Keep the prior version. Compare independent pins, revision, detached signature and identity files | Successful native verification using the intended trust roots |
| Interrupted activation | Preserve the pending record and previous binaries. Use the documented recovery action for that role | Original service health, revision and TLS bind verified |
| Database migration or restoration failure | Stop rollout, preserve the pre-upgrade dump and verify restoration into a separate database | Schema and representative row checks, reviewed rollback decision |
| Missing reports | Check clocks, mutual TLS trust, agent destination and digest on controller and platform | New observations for the same signed generation |
| Unexpected or missing interface | Check ownership of the namespace, signed peer, expiry and reconciliation logs | Correct interface and authorized traffic, no unrelated traffic |
| Health appears normal but a game stalls | Compare the game endpoint, grant lifetime, relay and egress separately | Measured end-to-end traffic and a direct comparison |

## Before player testing

Use signed OS-compatible clients and drivers. Verify rollback and clean removal on supported Windows systems. Validate per-game isolation, anti-cheat compatibility, Android radio changes, background restrictions, data cost and battery on physical devices. Complete dependency remediation, independent security and licensing review, payment-provider sandbox reconciliation and recovery exercises. Run opt-in tests across Iranian fixed and mobile ISPs, with consistent endpoints and time windows. Preserve percentile latency, jitter, burst loss, bytes, disconnects and session continuity separately for direct and routed paths. Keep raw traffic and user identities out of reports.
