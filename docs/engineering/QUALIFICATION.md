# RouterX 0.0.1 engineering assessment

**Release blocked.** The current artifacts use engineering version 0.0.1-rc.1. A filename or a successful build cannot establish release readiness. See [the acceptance ledger](TEST_RESULTS.md), [known defects](BUGS.md) and [release gates](../../RELEASE_GATES.md). Production rollout and publication have not taken place.

## Reproducible evidence

| Area | Hosted evidence | Remaining coverage |
| --- | --- | --- |
| Windows desktop | [NSIS package](https://github.com/devprogrmer/RouterX/actions/runs/49107268064) with Tauri, bundled SCM service, startup, UI initialization, exit and removal | Signing, in-place update rollback, multi-session identity, physical Windows validation |
| Windows data path | [WFP application and user filtering](https://github.com/devprogrmer/RouterX/actions/runs/49107268090), configured game endpoint, measured relay RTT, RTT change and QUIC loss | Transparent interception, broader titles, IPv6 endpoint, anti-cheat compatibility |
| Windows kernel | [WDK and BFE validation](https://github.com/devprogrmer/RouterX/actions/runs/49143283579) compiled the driver, validated the INF and unsigned catalog, rolled back temporary transactions, rejected changed metadata and an ordinary TCP connection | No driver was loaded. The installed service has no live transparent path. Require trusted signing, service integration, positive redirect record transfer, UDP handling, unload and restoration tests before activation |
| Mobile | [APK and AAB](https://github.com/devprogrmer/RouterX/actions/runs/49107268086) with arm64 and x86-64 native code. [Ten echoes across protected socket replacement](https://github.com/devprogrmer/RouterX/actions/runs/49106514823), one egress, excluded app, profile withdrawal | One IPv4 UDP flow. Real radio handoff, OEM battery behavior, TCP, IPv6 and production app signing are outstanding |
| Network | [QUIC, TLS, two-hop, WireGuard and stable egress](https://github.com/devprogrmer/RouterX/actions/runs/49142663079), [optimized framing matrix](https://github.com/devprogrmer/RouterX/actions/runs/49107280344) | No proof on Iranian access networks or commercial matches. Redundancy cannot restore simultaneous loss on every leg. Loss of the egress itself can break a session |
| Platform | [Native HTTPS operator and player workflows](https://github.com/devprogrmer/RouterX/actions/runs/49142663079) include plans, device admission, tickets, bilingual incidents, signed desired topology and certificate-pinned metrics | Payment settlement uses fixtures. The topology shows signed intent. Fleet link monitoring and automatic incident attribution remain incomplete |
| Routing policy | [Signed per-pair grants](https://github.com/devprogrmer/RouterX/actions/runs/49105502964), local evaluation, controlled provider fixtures and rollback | No paid calls. The weight seeds new sessions when both legs are healthy. Provider production operation, continuous fleet measurements and calibration remain open |

The engineering inventory workflow fetches artifacts from qualifying component runs on main and compares source trees. Its manifest records independent build revisions, archive digests and payload checksums. The source SBOM is separate from signed binary provenance. Preserve all relevant gates even when the inventory succeeds.

## Engineering downloads

The [inventory run](https://github.com/devprogrmer/RouterX/actions/runs/49143492558) compared relevant source paths for each component at d05b064. The archived [manifest](evidence/d05b064/manifest.json) and [SHA-256 list](evidence/d05b064/SHA256SUMS) remain available after the Actions downloads expire. A hash identifies this build only. It cannot replace a trusted release signature.

| GitHub Actions artifact | Source | Status |
| --- | --- | --- |
| [Windows x64 NSIS](https://github.com/devprogrmer/RouterX/actions/runs/49107268064/artifacts/16673666807) | 7567695 | Includes the service and configured endpoint mode. No kernel driver |
| [Windows x64 service](https://github.com/devprogrmer/RouterX/actions/runs/49107268090/artifacts/16672639301) | 7567695 | Standalone engineering executable |
| [Android APK and AAB](https://github.com/devprogrmer/RouterX/actions/runs/49107268086/artifacts/16673851018) | 7567695 | Debug APK and release variant AAB without production signing |
| [Linux x86-64](https://github.com/devprogrmer/RouterX/actions/runs/49142663079/artifacts/16688376471) | d58fb6a | Relay, control, link, node agent, platform and installer. Production signatures absent |
| [Source SBOM](https://github.com/devprogrmer/RouterX/actions/runs/49143301372/artifacts/16687974877) | d05b064 | Dependency gate failed |
| [Inventory](https://github.com/devprogrmer/RouterX/actions/runs/49143492558/artifacts/16688621324) | d05b064 | Integrity checks passed with release qualification false |

Downloads require GitHub sign-in and are subject to short retention. The unsigned driver and its catalog stayed on the disposable runner. No release was published.

### Evidence and limitations

The [hosted deployment](https://github.com/devprogrmer/RouterX/actions/runs/49142663079) verified pinned installer rejection, idempotency, backup restore, isolated WireGuard device cleanup, 24 of 24 reconnect scenarios and five monitoring rules. The enrollment test exercised the agent against the HTTPS platform and PostgreSQL. A temporary CA issued a short-lived test leaf to enter the renewal window. The agent renewed it, restarted without the bootstrap leaf and authenticated under the original signed generation. The alert count fell from one to zero. A browser then stopped future renewal and checked the audit event. This does not revoke the existing certificate. The independent [concurrent retry test](https://github.com/devprogrmer/RouterX/actions/runs/49142070126) verified identical replacement certificates after duplicate requests.

The [controlled FEC comparison](https://github.com/devprogrmer/RouterX/actions/runs/49103960105) delivered 40,000 of 40,000 packets under independent repair loss and 37,500 with common loss. At 256 bytes the repair traffic added 2,660,000 bytes to 10,560,000 framed bytes. The harness excludes encryption and network latency. These figures cannot predict match latency.

The [full advisory scan](https://github.com/devprogrmer/RouterX/actions/runs/49143301372) still fails on chrono 0.4.46 (RUSTSEC-2026-0543), glib 0.18.5 (RUSTSEC-2024-0429) and proc-macro-error 1.0.4 (RUSTSEC-2024-0370) in the cross-platform desktop lockfile. The separate active Windows dependency scan and history secret scan passed. SEC-2 remains open. Check upstream dependency resolution and repeat the complete scan before qualification.

## Deployment and prerequisites

Use existing authorized machines only. The supported automated profile requires dedicated Ubuntu 24.04 x86-64 hosts with systemd, local administrative access, authenticated package sources and Python for Ansible modules. WireGuard nodes require the kernel interface, iproute2, nftables and an isolated routed network namespace. The native binaries have no Docker dependency.

Proposed sizing for initial field measurement is four vCPUs and 8 GiB RAM for a platform host with PostgreSQL, two vCPUs and 4 GiB RAM per separate control or forwarding host, and NVMe storage with encrypted backups for database hosts. These are starting hypotheses. No production capacity has been demonstrated. Measure peak packets per second, queue delay, CPU saturation, database latency and packet drops before admitting traffic. Reserve link bandwidth for encapsulation and repair overhead.

Keep control and platform services on restricted management networks. Use two separately measured ingress paths where available, terminating at a stable egress near the chosen game region. Keep direct access as the baseline. Compare at the same game destination and time of day. A different relay IP alone does not demonstrate path independence.

### Installation on an authorized target

Use [native deployment instructions](../../deploy/README.md) to prepare a protected inventory and verified signed release inputs. The following commands document the approved-host procedure. They were not executed on production infrastructure.

```sh
ansible-playbook -i "$PRIVATE_INVENTORY" deploy/native.yml --limit "$CANARY"
sudo routerx-install dry-run control "$SIGNED_BUNDLE" "$REVISION"
sudo routerx-install provision platform "$SIGNED_BUNDLE" "$REVISION"
sudo routerx-install install node-agent "$SIGNED_BUNDLE" "$REVISION"
```

Choose the command matching the host role. The playbook orchestrates native installation. The direct installer examples are for individual maintenance operations with preprovisioned inputs. Examine TLS health, assignment generation, actual link state and rollback before widening the deployment. Reconciliation with the same revision repairs a stopped service. Failed activation attempts to switch back to the previous version. Never assume database changes were reverted. Verify a separate backup restore as described in [platform operations](../PLATFORM.md).

The automated test exercises a disposable loopback installation. Production requires protected service credentials, TLS and distinct node, catalog and release authorities, approved server addresses, a reviewed ingress and firewall design, monitored topology renewal, and a production secret manager. Use protected GitHub environments or runtime credentials for private inputs. Never add keys, addresses or private inventory to source, logs or build artifacts.

## Required field evidence

- Signed Windows installation and kernel driver validation, TCP and UDP across IPv4 and IPv6, unrelated apps and users, game launchers, updates, crash recovery and uninstall. No injection or changes to OS or anti-cheat protections.
- Signed Android package on physical devices across Wi-Fi and cellular changes, background restrictions, revoke, process death, power draw and data cost.
- Opt-in game and ISP trials with direct and routed sessions, comparable end-to-end RTT percentiles, jitter, loss bursts, disconnections, bandwidth overhead and stable egress evidence. Keep relay-only RTT separate.
- Payment provider sandbox, reversal and reconciliation, license review, verified signing, independent security review and a tested disaster-recovery procedure. No real payment or release authorization is implied.
