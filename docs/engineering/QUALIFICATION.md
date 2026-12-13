# RouterX 0.0.1 engineering assessment

**Release blocked.** The current artifacts use engineering version 0.0.1-rc.1. A filename or a successful build cannot establish release readiness. See [the acceptance ledger](TEST_RESULTS.md), [known defects](BUGS.md) and [release gates](../../RELEASE_GATES.md). Production rollout and publication have not taken place.

## Reproducible evidence

| Area | Hosted evidence | Remaining coverage |
| --- | --- | --- |
| Windows desktop | [NSIS package](https://github.com/devprogrmer/RouterX/actions/runs/49107268064) with Tauri, bundled SCM service, startup, UI initialization, exit and removal | Signing, in-place update rollback, multi-session identity, physical Windows validation |
| Windows data path | [WFP application and user filtering](https://github.com/devprogrmer/RouterX/actions/runs/49107268090), configured game endpoint, measured relay RTT, RTT change and QUIC loss | Transparent interception, broader titles, IPv6 endpoint, anti-cheat compatibility |
| Windows kernel | [WDK and BFE validation](https://github.com/devprogrmer/RouterX/actions/runs/49106754361) compiled a driver and aborted temporary transactions | No driver was loaded. The installed service has no live transparent path. Complete the signed driver package, authenticated proxy metadata handling, unload and restoration tests before activation |
| Mobile | [APK and AAB](https://github.com/devprogrmer/RouterX/actions/runs/49107268086) with arm64 and x86-64 native code. [Ten echoes across protected socket replacement](https://github.com/devprogrmer/RouterX/actions/runs/49106514823), one egress, excluded app, profile withdrawal | One IPv4 UDP flow. Real radio handoff, OEM battery behavior, TCP, IPv6 and production app signing are outstanding |
| Network | [QUIC, TLS, two-hop, WireGuard and stable egress](https://github.com/devprogrmer/RouterX/actions/runs/49107720756), [optimized framing matrix](https://github.com/devprogrmer/RouterX/actions/runs/49107280344) | No proof on Iranian access networks or commercial matches. Redundancy cannot restore simultaneous loss on every leg. Loss of the egress itself can break a session |
| Platform | [Native HTTPS operator and player workflows](https://github.com/devprogrmer/RouterX/actions/runs/49107720756) include plans, device admission, tickets, bilingual incidents, signed desired topology and certificate-pinned metrics | Payment settlement uses fixtures. The topology shows signed intent. Fleet link monitoring and automatic incident attribution remain incomplete |
| Routing policy | [Signed per-pair grants](https://github.com/devprogrmer/RouterX/actions/runs/49105502964), local evaluation, controlled provider fixtures and rollback | No paid calls. The weight seeds new sessions when both legs are healthy. Provider production operation, continuous fleet measurements and calibration remain open |

The engineering inventory workflow fetches artifacts from qualifying component runs on main and compares source trees. Its manifest records independent build revisions, archive digests and payload checksums. The source SBOM is separate from signed binary provenance. Preserve all relevant gates even when the inventory succeeds.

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
