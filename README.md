# RouterX

RouterX is a gaming network for Iranian players with Persian and English clients. This repository targets **0.0.1**. Hosted engineering artifacts are unsigned and use disposable qualification identities. The project is still in development.

## What works today

| Component | Engineering coverage | Boundary |
| --- | --- | --- |
| [Windows](docs/WINDOWS.md) | Desktop and service in one NSIS package, signed executable discovery, logon-bound desktop requests, WFP access, IPv4 and IPv6 TCP and UDP endpoints over authenticated QUIC | Games need a configurable endpoint. Transparent per-game interception and signed release qualification remain open. |
| [Android](docs/ANDROID.md) | Native Compose, protected QUIC socket, signed package and destination, VpnService lifecycle | Up to four IPv4 or IPv6 UDP flows to one approved destination. TCP and physical radio handoffs remain open. |
| [Core](docs/PROTOCOL.md) | Single- and two-hop transport, TLS stream fallback, dual-path delivery, replay protection, bounded XOR parity and UDP reconnects | Retaining a game-facing socket requires the original egress to survive. No guarantee of improved latency. |
| Fabric | mTLS node sync, signed generations, restricted WireGuard adjacencies, drift repair and quarantine | One active WireGuard pair per enrolled node. One-use enrollment, bounded leaf renewal and audited suspension are tested. Fleet failure testing and key rotation remain open. |
| [Platform](docs/PLATFORM.md) | PostgreSQL accounts, roles, plans, Toman orders, support tickets and authenticated device admission | Signed settlement and reversal import. A live payment gateway is pending. Catalog and issuer credentials require secure provisioning. |
| Routing controller | Numeric telemetry, bounded recommendations, time-of-day history, deterministic fallback and rollback | External inference disabled by default. New adaptive grants can carry a signed initial path preference. Automatic device provisioning is pending. |

## Verification

The [Actions runs](https://github.com/devprogrmer/RouterX/actions) contain the hosted build, networking, installer, browser, Android emulator, benchmark and security checks. The [test ledger](docs/engineering/TEST_RESULTS.md) records the exact revisions and limitations. Results from disposable virtual networks are separate from physical-device, ISP and commercial game testing.

[Roadmap](ROADMAP.md) · [Architecture](docs/ARCHITECTURE.md) · [Release gates](RELEASE_GATES.md) · [Active engineering state](docs/engineering/STATE.json)

Never place credentials, live endpoints, signing material or user identity data in a commit, issue, artifact or log. The Linux services use native executables and systemd. The production environment must supply protected configuration, trusted release signatures and approved infrastructure.

## Engineering status

See [qualification evidence and remaining gates](docs/engineering/QUALIFICATION.md) and [native installation and enrollment](deploy/README.md). The [artifact inventory](.github/workflows/inventory.yml) verifies package inputs against the source tree. Public distribution is blocked pending qualification.
