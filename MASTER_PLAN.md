# RouterX master scope — clean-slate baseline

0.0.1 requires [all 36 packages](tasks/future-releases.md) and [operator automation evidence](tasks/operator-automation.md) across every feature. This supersedes earlier scheduling only. Keep all independent gates.

Owner scope update · [MCP project control and agent development](tasks/mcp-agents.md) starts in 0.0.1. Keep the engineering service isolated from player traffic. Existing execution rules apply.

## 0.0.1 owner amendment · 2026-12-22

[PLAN-DRIVER](tasks/windows-driver-001.md) supersedes the previous driver deferral. Complete the custom WFP driver, service integration, packaging and signing preparation for 0.0.1 alongside the driver-free Standard profile. Defer only certificate procurement until pre-release with explicit owner approval. Native is the preferred public candidate subject to official signing, physical validation and all release gates. Follow the [plan](tasks/plan.md), [queue](tasks/todo.md) and [handoff](tasks/START_HERE.md).

This baseline captures the agreed architecture and constraints. The owner's full previously approved detailed prompt remains authoritative; incorporate it on first session without silently dropping requirements. See docs/REQUIREMENTS.md, ROADMAP.md and docs/ARCHITECTURE.md for governing requirements and execution order.

## Product
Commercial gaming-only GPN for Iranian gamers, comparable to ExitLag, GearUP, NoPing and other leading accelerators. Native Windows and Android clients, Persian RTL and English, automatic approved-game detection, game/region selection, one-click boost, TCP and UDP per-game traffic routing, measured live latency/jitter/loss, stable egress and session-preserving failover where technically possible. No arbitrary app tunneling or full-device general VPN. Keep any research lab internal. Commercial authentication, device management, game catalog, subscriptions, entitlement and professional admin plus commercial website.

## Stack and architecture
- Shared Rust/Tokio networking core and Linux relay/Tunnel Fabric; Windows Tauri 2 + React/TypeScript UI with separate native privileged service and documented WFP/Wintun/WireGuardNT integration as appropriate; Android Kotlin/Jetpack Compose + VpnService/NDK/JNI/Rust. Do not substitute browser-only/PWA or React Native. Signed OS-compatible interception and installers; no anti-cheat tampering.
- Go control plane, versioned gRPC/Protobuf, PostgreSQL, Redis, ClickHouse; Prometheus/Grafana/OpenTelemetry; Terraform/Ansible; Python test harnesses. Integrate technologies incrementally, avoiding needless runtime cost.
- Direct/single/multi-hop and real multipath over independent paths where available; adaptive scheduler, FEC, dedup, replay defense, authenticated framing, stable egress, session continuity, smart ISP/region scoring and bounded probes. WireGuard, QUIC datagrams, authenticated UDP/TCP fallback; evaluate remaining approved protocols against actual tests. IPv4/IPv6, NAT, MTU, congestion and path failure coverage. No homemade cryptography.
- Zero-touch node enrollment, topology reconciliation, health/drain/recovery, secured control plane, staged rollout and rollback. Use BackPack and EZTunnel only as architectural/benchmark references, not copied implementation; review licenses.
- Provider-neutral AI Controller in policy/control layer, optional OpenAI/Anthropic/Gemini/local adapters, structured validated recommendations, bounded actions, deterministic local fallback, audit and safe rollback. No AI in per-packet hot path; no unrestricted shell; no paid external API without approval.
- Original premium gaming UI/UX, cinematic motion and optional GPU-efficient 3D topology with actual data; reduced motion, accessibility, low-power and minimized/gameplay rendering suspension. Desktop and Android UX distinct but shared design language.

## Execution order
M0 toolchain, requirements traceability, architecture/ADRs, GitHub Actions only, reproducible skeleton and test harness. M1 core/transport/relay vertical slice. M2 Windows native gaming interception and service/UI. M3 routing/multipath/FEC/session continuity. M4 Android native client. M5 control plane, commercial functionality, automated infrastructure and AI policy. M6 UI polish, observability, security and full automated qualification. M7 signed artifact/release gates and real-device/ISP/game field testing. Order is a proposed dependency sequence; refine task dependencies against the full approved prompt without deleting requirements.

## Release
Aim for 0.0.1 field-test candidate only after applicable automated gates are green. Real ISP/game, physical devices, live topology, signing and deployment may require owner-supplied access and separate validation; never present them as completed without evidence. No known release-blocking bugs at qualification, not a guarantee of zero bugs. No spending, live rollout or publishing without approval.

