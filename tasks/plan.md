# RouterX · delivery plan from 0.0.1 to 2.0.0

Owner planning directive · 21 December 2026 · PLAN-001 · based on d2d0ced. [Agent start](START_HERE.md) · [Ordered work](todo.md) · [Acceptance ledger](../docs/engineering/REMAINING_WORK.md) · [Release gates](../RELEASE_GATES.md)

## Product decision

Ship a gaming-only service that users can trust before paying. A user must be able to check support for their exact game, install the right client, select a region, compare eligible routes, play, disconnect and understand the result. If direct wins, say so. If the game cannot be isolated, refuse boosting and offer ordinary direct play. Never silently tunnel unrelated traffic.

[PLAN-DRIVER](windows-driver-001.md) makes full custom driver development mandatory for 0.0.1. Build Native and Standard from the same source. Prepare signing workflows now. Defer only the purchase to an explicit pre-release owner decision. Keep Native distribution conditional on official signatures and physical qualification.

Keep Tauri 2, React/TypeScript, Tailwind and Radix on Windows, Rust service and core, Kotlin/Compose, VpnService and JNI/NDK on Android, Go, versioned Protobuf/gRPC and the approved data and operations stack. The public website and authenticated portal complement native clients. Preserve existing auth, trust, billing and rollback contracts. Record boundary, version compatibility, failure semantics and migration in DECISIONS before material changes.

## Decisions the next agent must resolve

| Question | Preferred investigation | Evidence and stopping rule |
|---|---|---|
| Can a title use the existing configured endpoint? | Begin with [bridge.rs](../windows/service/src/bridge.rs), [Windows profile](../docs/WINDOWS.md) and supported game settings. No process modification. | Verify actual supported build, consent, authorized destination, unrelated traffic and revocation. A fixture proves only its fixture. Publish a title/build/protocol matrix. |
| Can more titles use a signed adapter? | Assess [Wintun](https://www.wintun.net/) and [WireGuardNT](https://www.wireguard.com/embedding/) separately for license, official provenance, architecture, lifecycle, route scope and maintenance. | A destination route cannot establish process identity. Reject any design that captures another process sharing an IP or cannot restore networking. Keep configured-only coverage if necessary. No OS, anti-cheat or signing bypass. |
| Which Windows channel can ship? | Evaluate Store eligibility and service constraints independently for each profile. Preserve NSIS and MSI lifecycle tests. | Require approved trust for the exact app, installer, updater and any driver. No unsigned public releases. |
| How do we protect updates? | Separate OS publisher trust, device enrollment and independent update keys. Use established signing libraries, protected release identities, rotation and emergency revocation. | Tampered, stale, wrong-channel and wrong-platform packages fail before install. Verify authenticated recovery to a known safe build. Checksums alone do not authenticate a publisher. Android requires a protected release key and upgrade continuity. |

## Sequence and accounting

For 0.0.1 include [server-pair qualification](tunnel-preflight.md) before new link activation. Reconcile this distinct fabric requirement at P02 alongside client T04. Integrate the operator view in M6W and the automation checks before fleet qualification.

[ROADMAP](../ROADMAP.md) governs technical prerequisites. [todo](todo.md) orders slices within them. Use the existing engineering IDs first. Each checklist ID is a planning reference, never a new ledger success. Baseline 57 open engineering packages and 8 external gates at d2d0ced. Use the [versioned register](../docs/engineering/REMAINING_WORK.md#versioned-acceptance--p02) for combined totals. Do not add checklist lines to 57 or infer delivery dates from historical closure rate.

1. Recover W03 without discarding in-flight work. Review unresolved IPC and SEC-2. Reconcile P01–P04 before changing scope. For each requirement label existing, extension, new or deferred, record owning ID, version, tests and external dependencies. Split new obligations into numbered acceptance rows through the existing register process. Reconcile totals, state, task summary, handover, validation fixtures and receipts. Keep historical evidence and activation baseline immutable.
2. Complete configured and Native Windows requirements under W01–W06 in 0.0.1. Apply E01/E02 to the actual candidate. Preserve Android E03, security and rollback obligations. Track blocked validation separately from actionable development.
3. Follow M2/M4, M5C, M5AI, M6D, M6W, M6I/O/S/Q and M7 dependencies. Complete outstanding T04/G01 and original criteria alongside the relevant slices. Specify design language early, integrate only against real contracts. Do not silently drop original AI, multipath, infrastructure or accessibility requirements because a later version extends them.
4. Qualify 0.0.1-rc.1 on free standard hosted runners. Separate automated qualification, owner-authorized field trial and public sale. No release, live fleet, external upload, signing purchase, paid API, payment, real accounts or spending from this plan alone. Keep findings open with an owner, evidence needed and next permitted action.

## Release train

0.0.1 → 0.0.2 → 0.0.3 → … → 0.0.9 → 0.1.0 → 0.1.1. All existing features, [J19–J35](future-releases.md), Q01–Q12 and [panel automation](operator-automation.md) ship together subject to every applicable gate. Subsequent versions cover maintenance and newly approved changes. Preserve upgrade, regression, rollback, signed artifact, compatibility and field evidence at every step.

| Target | User outcome | Exit evidence |
|---|---|---|
| 0.0.1 | Verified supported games, first-class native UI, public website, account, billing, support, secure updates and operational readiness | All applicable register criteria, release matrix, signed artifacts, recovery rehearsal, external validation and approval before public distribution |
| 0.0.1 | Fix actual user problems and compatibility gaps | Reproduce each issue, add regression, compare clean upgrade and rollback |
| 0.0.1 | Wider opt-in beta and Iranian network intelligence | Privacy review, field cohorts and measurable coverage with uncertainty |
| 0.0.1 | Detect brief stalls and anticipate bad paths | Held-out replay and field comparison against current policy |
| 0.0.1 | Advanced modes and multi-access controls | Diverse paths, user budgets, energy and continuity evidence |
| 0.0.1 | Operational recommendations and local diagnostics | Shadow evaluation, safe denials and tested rollback |
| 0.0.1 | Squad and expanded commercial plans | Consent, entitlement isolation and accounting reconciliation |
| 0.0.1 | Stable commercial qualification | Sustained reliability, incident response, independent review and ongoing driver compatibility |
| 0.0.1 | Additional platforms and partner integrations | Each platform independently qualified for gaming-only scope, security, distribution and support |

Versions are planning targets. No automatic promotion. For blocked titles or platforms, publish no availability or performance claims. For every release retain a manifest of exact builds, hashes, signatures, licenses, SBOM, source SHA, run IDs, approved audiences, limitations, rollout stop conditions and rollback owner.

## Measurement contract

Before tuning, freeze a baseline per OS, device class, game/build, region, carrier, time window and transport. Predeclare sample floor, acceptable regressions, resource ceilings and stop criteria in the relevant test plan. Pair direct and routed windows with equivalent endpoints and workloads, vary order, record failures and distinguish game telemetry from probes and relay RTT. Report median, p95/p99, jitter definition, loss, burst duration, recovery, overhead, FPS/frame time, CPU/RAM/GPU, startup, battery and bytes. Show missing, stale and inconclusive results explicitly. Avoid pooled averages that conceal a harmed cohort. Use no payload capture, account identifiers or precise location in shared results. Follow E02–E05 for field evidence.

## Operational boundaries

Use disposable hosted fixtures and existing toolchains. Prefer existing open-source monitoring and licensed assets. Defer fleet, domain, merchant, independent review and publisher access to the matching owner gates. Never change branch protection, install hooks, commission assets, publish a store listing or create paid resources on this instruction. Private evidence remains local. Keep all work recoverable under AGENTS.md.
