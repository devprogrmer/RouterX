# RouterX

RouterX is a gaming network for Iranian players with Persian and English clients. This repository targets **0.0.1**. Hosted engineering artifacts are unsigned and use disposable qualification identities. The project is still in development.

## What works today

| Component | Engineering coverage | Boundary |
| --- | --- | --- |
| [Windows](docs/WINDOWS.md) | NSIS desktop and service package with repair and rollback. Bilingual relay explorer, session reports, stale status handling, signed executable discovery, logon-bound controls and WFP access. Configured IPv4 and IPv6 TCP and UDP game endpoints with four independent single-relay sockets, quiet lobby support and negotiated TCP server greetings over authenticated QUIC | Games need a configurable endpoint. Transparent per-game interception and signed release qualification remain open. |
| [Android](docs/ANDROID.md) | Native Compose, managed and personal Keystore enrollment, protected QUIC sockets, signed game profiles retrieved over mutual TLS, lobby keepalives, on-demand connections, game and region selection after single-use portal approval, signed renewal without dropping active UDP mappings, confirmed seat release and subscription withdrawal | Up to four UDP flows to one or two approved destinations in the same address family. Certificate issuance needs an operator. TCP and physical radio handoffs remain open. |
| [Core](docs/PROTOCOL.md) | Single- and two-hop transport, TLS stream fallback, dual-path delivery, replay protection, bounded XOR parity and UDP reconnects | Retaining a game-facing socket requires the original egress to survive. No guarantee of improved latency. |
| Fabric | mTLS node sync, signed generations, pool-based regional WireGuard pairing, drift repair and quarantine | One active WireGuard pair per enrolled node. One-use enrollment, bounded leaf renewal and audited suspension are tested. Fleet failure testing and key rotation remain open. |
| [Platform](docs/PLATFORM.md) | PostgreSQL accounts, roles, plans, Toman orders, support tickets, authenticated device admission, paired game grants, expiring Android approval, seat release and signed path inspection | Signed settlement and reversal import. A live payment gateway is pending. Catalog and issuer credentials require secure provisioning. |
| Routing controller | Numeric telemetry, bounded recommendations, time-of-day history, deterministic fallback, operator review and rollback | External inference disabled by default. New adaptive grants can carry a signed initial path preference. Automatic device provisioning is pending. |
| [Fleet monitoring](ops/OPERATIONS.md#fleet-health-dashboard) | Pinned standalone binary installation, native Prometheus provisioning over mutual TLS, optional alert rules, dashboard rollback, eight Grafana panels and twelve queries | Requires an existing private monitoring host. Dashboard tests use disposable scrape inputs. Fleet alert delivery and retention still need validation. |
| Native deployment | Automated signed Linux archive preparation and bundle verification, systemd activation, interruption recovery on the next verified install, managed PostgreSQL archive checks and restore rehearsal | Dedicated hosts and protected runtime inputs required. Production signing and disaster recovery remain open. |

## Verification

The [Actions runs](https://github.com/devprogrmer/RouterX/actions) contain the hosted build, networking, installer, browser, Android emulator, benchmark and security checks. The [test ledger](docs/engineering/TEST_RESULTS.md) records the exact revisions and limitations. The [paired measurement guide](ops/OPERATIONS.md#paired-field-measurements) covers private, consented comparisons of direct and routed game sessions. Results from disposable virtual networks are separate from physical-device, ISP and commercial game testing.

[Roadmap](ROADMAP.md) · [Architecture](docs/ARCHITECTURE.md) · [Release gates](RELEASE_GATES.md) · [Active engineering state](docs/engineering/STATE.json)

Never place credentials, live endpoints, signing material or user identity data in a commit, issue, artifact or log. The Linux services use native executables and systemd. The production environment must supply protected configuration, trusted release signatures and approved infrastructure.

## Engineering status

See [qualification evidence and remaining gates](docs/engineering/QUALIFICATION.md), [native installation and enrollment](deploy/README.md) and the [operations guide](ops/OPERATIONS.md). The [artifact inventory](.github/workflows/inventory.yml) verifies package inputs against the source tree. Public distribution is blocked pending qualification.
