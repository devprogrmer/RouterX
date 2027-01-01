# Execution and requirement traceability

0.0.1 requires [all 36 packages](tasks/future-releases.md) and [operator automation evidence](tasks/operator-automation.md) across every feature. This supersedes earlier scheduling only. Keep all independent gates.

[Incremental release sequence](tasks/release-sequence.md) · 0.0.1 → 0.0.2 → 0.0.3 → … → 0.0.9 → 0.1.0 → 0.1.1. Milestone headings retain their original acceptance scope.

0.0.1 · [MCP project control and engineering agents](tasks/mcp-agents.md) · Q01–Q12 are active release requirements. Extend them in later releases without postponing the first coding, test, PR and candidate workflow.

[Site, administration and security](tasks/site-admin-security.md) · J44–J99 join the 0.0.1 queue alongside [Y01–Y32](docs/engineering/POST_U07.md). Share implementation evidence where applicable and assess each obligation independently.

[All 36 packages](tasks/future-releases.md) are active in 0.0.1.

For U02 and U03 use the [engineering and release evidence matrix](docs/engineering/ACCEPTANCE_LEVELS.md). Record the two results separately. Preserve the approved U01 prerequisite, U02 before U03 acceptance, the post-U07 reconciliation and all release dependencies.

[Windows distribution K01–K04](docs/engineering/DISTRIBUTION.md) covers setup, updates, removal and CI evidence. Preserve the Frame sequence and E01–E08.

0.0.1 · [Automatic transport selection](tasks/tunnel-preflight.md) joins client T04, server-pair qualification, M6D and M6W. Account for FAB1/FAB2 through P02 before claiming delivery.

Start with [agent handoff](tasks/START_HERE.md) and [PLAN-DRIVER](tasks/windows-driver-001.md). M2 requires [DR01–DR15](tasks/driver-acceptance.md) and full W01/W02/W06 custom driver engineering for 0.0.1. Prepare signing now, defer procurement to the pre-release decision. Keep Standard and Native evidence separate through M7.

Use the section numbers in [the product requirements](docs/REQUIREMENTS.md). The engineering directive overrides the old local CI suggestion. M numbers remain stable identifiers, ordered below by owner phase. Every row is pending until linked to a SHA, runner, result and relevant field evidence in the ledger. Subtasks inherit the release gates.

|Phase · ID · sections|Depends on|Deliverable and major risk|Required evidence|Seed skills (non-exhaustive)|
|---|---|---|---|---|
|1–3 M0 · 1–7,23,28–30|bootstrap|public clean tree, contracts, pinned CI, offline navigation|review scope, first remote test, repeat from lock|architecture, checkpoint, graphify, github-actions-templates|
|4 M1A · 8,9,15,22|M0|authenticated restricted transport, signed authorization, no unrestricted relay|IPv4/6 TCP and UDP, invalid peer, expiry, corrupt framing, resource ceilings|protocol-engine, game-detection, rust-networking|
|5 M1B · 24,25,27|M1A|binary lab, loss, reordered and oversize packets|publish baseline and failure deltas in job summary, capture actual delivery|network-testing, rust-testing|
|6 M5F · 10,21|M1A|credentialed enrollment and leased topology, split brain|replay, cycles, partition, crash, convergence and revocation|tunnel-fabric, server-automation, golang-grpc|
|7 M3A · 11,12|M5F,M1B|scheduler, bounded recovery, stable egress|independent links vs correlated links, TCP continuity, UDP duplicates, FEC cost|multipath, rust-performance|
|8 M3B · 13|M3A|direct baseline and region/ISP estimates, stale bias|held-out traces, oscillation, opt-out, provider outage|smart-routing, property-based-testing|
|9 M2 · 15,16|M3B|signed Windows service and desktop, traffic leak|WFP v4/v6, unrelated process, sleep, driver/service teardown, MSI upgrade|windows-networking, tauri-ipc|
|10 M4 · 15,17|M3B|Compose and native per-game service, lifecycle leaks|emulator revoke/rotate/reconnect, APK and bundle, physical radio tests|android-networking, android-jni-security|
|11 M5C · 19,22|M5F|accounts, quotas and payments, double spend|transaction race, session expiry, replay webhook, refund and access tests|golang-database, golang-security|
|12 M5AI · 14|M5C|provider adapters, untrusted actions|deny unknown targets, audit, fixture failures and rollback|ai-controller, golang-testing|
|13 M6D · 18|M2,M4|native screens and accessible themes, GPU cost|keyboard, touch, RTL snapshots, actual metrics and power profiles|premium-design, accessibility-compliance|
|14 M6W · 19|M5C,M5AI|admin operations and public site, role escape|role isolation, config rollback, FA/EN purchase and support journey|premium-design, e2e-testing-patterns|
|15 M6I · 20,21,26|M5F,M5C|native Linux installer, partial migrations|clean systemd VM through uninstall, backup restore and interrupted update|server-automation, bats-testing-patterns|
|16 M6Q/M7 · 22–27,31–34|all|qualify 0.0.1-rc.1 and separate field gate|RELEASE_GATES.md plus every required artifact digest and limitations|release-engineering, cargo-fuzz|

First implement a constrained authorization slice before client interception. A fixed synthetic game origin allows the real relay path to be tested safely before distributing game catalogs. Shared transport and lab precede OS adapters to avoid duplicating networking logic.

## Mandatory full skill coverage

The Skills column contains illustrative seed skills, not an exhaustive list or selection limit.

For every engineering task in every roadmap phase:

- Discover and assess the complete installed skill catalog.
- Consider all global and RouterX-specific skills.
- Read and apply every relevant, compatible and authorized skill.
- Never impose an arbitrary maximum number of selected skills.
- Reassess skill relevance whenever implementation scope changes.
- Document excluded skills and reasons in the private governance plan.
- Require CheckPlan before implementation and Verify before verified completion.
- Export the required sanitized skill receipt for hosted acceptance.
- Automatically consider newly installed skills.
- Follow AGENTS.md and docs/engineering/SKILL_GOVERNANCE.md.

Skill coverage applies to all current and future milestones.
It does not expand product scope or invalidate historical acceptance evidence.
