# RouterX 0.0.1 engineering assessment

**Release blocked.** The current artifacts use engineering version 0.0.1-rc.1. A filename or a successful build cannot establish release readiness. See [the acceptance ledger](TEST_RESULTS.md), [known defects](BUGS.md) and [release gates](../../RELEASE_GATES.md). Production rollout and publication have not taken place.

## Reproducible evidence

| Area | Hosted evidence | Remaining coverage |
| --- | --- | --- |
| Windows desktop | [NSIS package](https://github.com/devprogrmer/RouterX/actions/runs/49649989354) with Tauri, bundled SCM service, two consecutive verified rollbacks after forced digest failures, a browser test of English and Persian in-memory relay reports, same-version repair of a missing service image and report directory, startup, UI Automation through the installed Boost and Disconnect controls, UDP echo, [service crash recovery](https://github.com/devprogrmer/RouterX/actions/runs/49649989354), fresh consent, exit and removal | Signing, production schema migration, multi-session identity, physical Windows validation |
| Windows data path | [WFP application and user filtering](https://github.com/devprogrmer/RouterX/actions/runs/49644001524), authenticated desktop control fixture, IPv4 and IPv6 TCP and UDP game endpoints. Ten adaptive UDP exchanges retained one egress mapping across primary relay closure | Transparent interception, broader titles, production application trust, concurrent remote desktop users and anti-cheat compatibility |
| Windows kernel | [WDK and BFE validation](https://github.com/devprogrmer/RouterX/actions/runs/49143283579) compiled the driver, validated the INF and unsigned catalog, rolled back temporary transactions, rejected changed metadata and an ordinary TCP connection | No driver was loaded. The installed service has no live transparent path. Require trusted signing, service integration, positive redirect record transfer, UDP handling, unload and restoration tests before activation |
| Mobile | [Android qualification](https://github.com/devprogrmer/RouterX/actions/runs/49648761161) built an APK and AAB with arm64 and x86-64 native code. For IPv4 and IPv6 separately, four game sockets received 40 of 40 replies across a protected socket change with distinct stable mappings. Both 35-second quiet periods preserved counters. The emulator checked app exclusion, Data saver, restart, withdrawal and display preferences. The [earlier run](https://github.com/devprogrmer/RouterX/actions/runs/49646636035) lost a first packet on IPv6. Serial cold starts now allow one packet per new slot for up to two seconds. Persian and English screens exercised | One signed UDP destination per profile. Real radio handoff, OEM battery behavior, TCP, multiple destinations and production signing are outstanding |
| Network | [QUIC, TLS, two-hop, WireGuard and stable egress](https://github.com/devprogrmer/RouterX/actions/runs/49649726584), [optimized framing matrix](https://github.com/devprogrmer/RouterX/actions/runs/49644005647) | No proof on Iranian access networks or commercial matches. Redundancy cannot restore simultaneous loss on every leg. Loss of the egress itself can break a session |
| Platform | [Native HTTPS operator and player workflows](https://github.com/devprogrmer/RouterX/actions/runs/49649726584) include plans, device admission, tickets, bilingual incidents, signed path inspection with capacity and expiry checks, and certificate-pinned metrics | Payment and reversal were signed by a disposable authority and imported through the native binary. The provider sandbox remains open. The topology shows signed intent. Fleet link monitoring and automatic incident attribution remain incomplete |
| Routing policy | [Signed per-pair grants](https://github.com/devprogrmer/RouterX/actions/runs/49105502964), local evaluation, controlled provider fixtures, [reversible time-of-day adjustments](https://github.com/devprogrmer/RouterX/actions/runs/49649726584) and a persistent operator review after rollback | No paid calls. The weight seeds new sessions when both legs are healthy. Provider production operation, continuous fleet measurements and calibration remain open |

The engineering inventory workflow fetches artifacts from qualifying component runs on main and compares source trees. Its manifest records mandatory Windows and Android job steps, independent build revisions, archive digests and payload checksums. The source SBOM is separate from signed binary provenance. Preserve all relevant gates even when the inventory succeeds.

## Engineering downloads

The [inventory run](https://github.com/devprogrmer/RouterX/actions/runs/49680492863) compared relevant source paths for each component at 61be2c1. The archived [manifest](evidence/61be2c1/manifest.json) and [SHA-256 list](evidence/61be2c1/SHA256SUMS) remain available after the Actions downloads expire. The [repair test](https://github.com/devprogrmer/RouterX/actions/runs/49649989354) confirmed a normal stop did not trigger the first recovery action, rejected a file in place of the state directory and restored the missing service executable with the original hash. The [upgrade check](../WINDOWS.md) built a synthetic 0.0.0 predecessor and the candidate from the same source using one service binary. Only the candidate installer was retained. The NSIS bootstrap executable uses x86 and the packaged service targets x86-64. The native libraries have matching hashes across the APK and AAB for each ABI. A hash identifies this build only. It cannot replace a trusted release signature.

| GitHub Actions artifact | Source | Status |
| --- | --- | --- |
| [Windows x64 NSIS](https://github.com/devprogrmer/RouterX/actions/runs/49649989354/artifacts/16929819329) | 35c6ee6 | Includes the service and configured endpoint mode. No kernel driver |
| [Windows x64 service](https://github.com/devprogrmer/RouterX/actions/runs/49644001524/artifacts/16927734333) | a90c485 | Standalone engineering executable |
| [Android APK and AAB](https://github.com/devprogrmer/RouterX/actions/runs/49648761161/artifacts/16932666112) | e4858ef | Debug APK and release variant AAB without production signing |
| [Linux x86-64](https://github.com/devprogrmer/RouterX/actions/runs/49649726584/artifacts/16931941012) | e38640b | Relay, control, link, node agent, platform and installer. Production signatures absent |
| [Source SBOM](https://github.com/devprogrmer/RouterX/actions/runs/49650037703/artifacts/16929808995) | 35c6ee6 | Dependency gate failed |
| [Inventory](https://github.com/devprogrmer/RouterX/actions/runs/49680492863/artifacts/16946122534) | 61be2c1 | Integrity checks passed with release qualification false |

Downloads require GitHub sign-in. The engineering packages expire between 2026-12-17T21:19:53Z and 2026-12-18T21:23:40Z. Per-artifact expiry timestamps are in the manifest. The unsigned driver and its catalog stayed on the disposable runner. No release was published.

### Evidence and limitations

The [session report fixture](https://github.com/devprogrmer/RouterX/actions/runs/49649989354/artifacts/16930409108) plotted 20 relay readings and one recovery gap. Its 10 ms median and 19 ms P95 come from controlled test data, with no inference about game latency. The [Windows checkpoint job](https://github.com/devprogrmer/RouterX/actions/runs/49168183773) held the primary snapshot open and verified alternate capture followed by normal recovery. The [mobile adapter](../ANDROID.md) documents payload limits and measurement semantics. The [Windows service](../WINDOWS.md) documents the desktop control boundary.

The [first four-socket run](https://github.com/devprogrmer/RouterX/actions/runs/49171881343) logged generic close errors during teardown. The [updated lifecycle check](https://github.com/devprogrmer/RouterX/actions/runs/49648761161) requires four explicit authenticated UDP closes after play, one more from an idle Data saver session and nine cumulatively after withdrawal for each family. Default startup was used in the IPv4 game exercise and on-demand startup in IPv6. Receipt of a close frame is checked on the hosted relay. An interrupted network may still require an idle timeout.

The [native planner](../PROTOCOL.md) selects disjoint pairs within operator-approved pools. Same-region preference does not establish a performance improvement. The hosted control command signed a generation that two agents consumed over mTLS. Quarantine removed the link and replay did not restore it. Automatic live inventory discovery, continuous renewal, multiple concurrent WireGuard peers per node and production key rotation remain outstanding.

The [hosted deployment](https://github.com/devprogrmer/RouterX/actions/runs/49649726584) verified pinned installer rejection, idempotency, recovery after the installer was terminated, rollback to a prior TLS bind, rejection of truncated and symlink archives, separate database restoration, isolated WireGuard device cleanup, 24 of 24 reconnect scenarios and five monitoring rules. The browser test submitted a controlled 96% primary load, observed a move from 50 to 47, restored 50 and retained the recommendation to review capacity. The calculation uses fixed scoring rules. The enrollment test exercised the agent against the HTTPS platform and PostgreSQL. A temporary CA issued a short-lived test leaf to enter the renewal window. The agent renewed it, restarted without the bootstrap leaf and authenticated under the original signed generation. The alert count fell from one to zero. A browser then stopped future renewal and checked the audit event. This does not revoke the existing certificate. The independent [concurrent retry test](https://github.com/devprogrmer/RouterX/actions/runs/49142070126) verified identical replacement certificates after duplicate requests.

The [controlled FEC comparison](https://github.com/devprogrmer/RouterX/actions/runs/49644005647) delivered 40,000 of 40,000 packets under independent repair loss and 37,500 with common loss. At 256 bytes the repair traffic added 2,660,000 bytes to 10,560,000 framed bytes. The harness excludes encryption and network latency. These figures cannot predict match latency.

The [full advisory scan](https://github.com/devprogrmer/RouterX/actions/runs/49650037703) still fails on chrono 0.4.46 (RUSTSEC-2026-0543), glib 0.18.5 (RUSTSEC-2024-0429) and proc-macro-error 1.0.4 (RUSTSEC-2024-0370) in the cross-platform desktop lockfile. The separate active Windows dependency scan and history secret scan passed. SEC-2 remains open. The [glib advisory](https://rustsec.org/advisories/RUSTSEC-2024-0429.html) covers an unsound iterator implementation. Its fix begins at 0.20.0. The current GTK dependency chain resolves 0.18.5. RustSec lists [proc-macro-error](https://rustsec.org/advisories/RUSTSEC-2024-0370.html) and [chrono](https://rustsec.org/advisories/RUSTSEC-2026-0543.html) as unmaintained with no patched version. Track replacements in GTK macros and the serde_with dependency graph. Recheck the resolved Windows tree and full source inventory after updating.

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

Choose the command matching the host role. The playbook orchestrates native installation. The direct installer examples are for individual maintenance operations with preprovisioned inputs. Examine TLS health, assignment generation, actual link state and rollback before widening the deployment. Reconciliation with the same revision repairs a stopped service. A failed upgrade restores the previous validated executable and unit. An interrupted upgrade is reconciled on the next verified installation or with the role-specific recovery command in [platform operations](../PLATFORM.md). Never assume database changes were reverted. Verify a separate backup restore as described in [platform operations](../PLATFORM.md).

The automated test exercises a disposable loopback installation. Production requires protected service credentials, TLS and distinct node, catalog and release authorities, approved server addresses, a reviewed ingress and firewall design, monitored topology renewal, and a production secret manager. Use protected GitHub environments or runtime credentials for private inputs. Never add keys, addresses or private inventory to source, logs or build artifacts.

## Required field evidence

- Signed Windows installation and kernel driver validation, TCP and UDP across IPv4 and IPv6, unrelated apps and users, game launchers, updates, crash recovery and uninstall. No injection or changes to OS or anti-cheat protections.
- Signed Android package on physical devices across Wi-Fi and cellular changes, background restrictions, revoke, process death, power draw and data cost.
- Opt-in game and ISP trials with direct and routed sessions, comparable end-to-end RTT percentiles, jitter, loss bursts, disconnections, bandwidth overhead and stable egress evidence. Keep relay-only RTT separate.
- Payment provider sandbox, reversal and reconciliation, license review, verified signing, independent security review and a tested disaster-recovery procedure. No real payment or release authorization is implied.
