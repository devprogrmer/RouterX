# Frame • capability to screen map

Baseline 27f2815 on review/u01-atlas, with unchanged production sources from main f71edbf. Scope is the Windows and Android player experience. This is a source inventory and a register crosswalk, not a fresh acceptance run. The review included the tracked architecture and requirements, directory and declaration inventory across clients, Rust, transport, Windows service, control plane, web and tooling, and direct examination of the relevant entry points. It was not a line-by-line code audit.

Status describes the existing capability at the stated layer. **Verified** means the referenced register row has V within its hosted scope. **Implemented** identifies existing source without claiming acceptance for that specific feature. **Partial** means material product work remains. **Planned** includes proposals needing approval. **Externally blocked** requires owner or field evidence. All new Frame UI is a simulated proposal, including screens mapped to verified services. There is no change to the register.

| Player capability | Frame location | Baseline | Source or gate and limits |
|---|---|---|---|
| First run, bilingual explanation, route consent | Menu → Welcome, Connect | Partial | U02, U03. MainActivity.kt and desktop/src/main.tsx |
| Game-only TCP and UDP policy, direct bypass of unrelated traffic | Home, Consent, Privacy | Verified | C01, D01/D02 under approved fixtures. Native Windows release excluded |
| Signed title discovery and endpoint refresh | Library → Scan device | Verified | G02, GameLibrary.tsx and GameService.kt. Detection here uses a local fixture |
| Installed game identities, publisher verification | Library → Detected | Partial | G01, windows/service/src/inventory.rs, ApkSet.kt. No commercial title verified |
| Game, launcher, helper and download separation | Profile → Automation | Verified | G03 in hosted fixtures. No process access in this preview |
| Search by English, Persian and alias, game and region choices | Library, Servers | Implemented | desktop/src/GameLibrary.tsx, MainActivity.kt |
| Platform-scoped browsing, genre, sort, tile and list modes | Library → Filters | Planned | U02/U03, editorial genre subset only |
| Pin, favorite, recent, collections, requests | Library and Profile | Planned | Local tab only. Requests are drafts |
| Licensed hero, tile, portrait, icon, logo and variants | Home, Library, Menu → Artwork | Partial | U06 and X04. See artwork.json. No inferred rights |
| Publisher approval, caching, refresh, asset rollback | Artwork design document | Planned | Proposed operator flow only. No ingest service |
| Per-game policy and preferred region | Profile | Planned | Personal profile persistence not inferred from G02 |
| Start with game, disconnect on exit, launch after boost | Profile → Automation, Launch | Planned | Local simulation, no shell execution or signed game support |
| One-click authorized selection and booking | Home → Boost | Verified | W03, J12. Automatic Connect is distinct from starting an external executable |
| End-to-end automatic connection qualification | Demo → Cases | Planned | J15–J18 are N. J19–J35 remain deferred |
| Direct, single relay and multi-hop | Multipath → Route type | Verified | C01, T01. Only eligible routes in native policy |
| Protocol choice, transport fallback, IPv4/IPv6, MTU, NAT, replay and queue controls | Network → Route analysis | Verified | C02–C05, T01–T05. Internal controls remain automatic |
| Six adaptive repair policies | Home → Policy, Multipath → Policy | Verified | M04, desktop/src/main.tsx and desktop/tests/discovery.spec.ts. Caps are maxima, not measured traffic |
| Dual ingress, adaptation, bounded repair and reordering | Multipath → A/B | Verified | M01–M03. No inference of physical diversity from two relays |
| Active–Active / Active–Passive selector, bandwidth, recovered packets | Multipath → Strategy | Planned | Illustrative control, no claim of native selector support |
| Independent links and metered data consent | Multipath → Pair | Partial | J04–J14 cover specific engineering scopes. Preview pairing does not register interfaces |
| MatchShield, exit lock, ingress recovery, grant expiry and full exit failure | Multipath, Demo → failure states | Verified | S01–S04. A lost exit can end a match |
| Real relay diversity, capacity and continuity | Servers | Externally blocked | E04. Countries, availability and percentages are examples |
| Latency, loss, jitter and history visualization | Network, History → Session report | Implemented | SessionReports.tsx, PathMap.tsx, RouteView.kt. U04 partial |
| Matched baseline, recommendation and ranking | Network → Analysis | Verified | R01/R02, src/routing.rs. No game-server RTT claim |
| ISP cohorts, limited samples, prediction and degradation | Network → Health, Privacy | Verified | R03/R04 scoped evidence. No Iranian ISP measured here |
| Physical access-path results in Iran | Health | Externally blocked | E05 |
| Session duration, tails, usage, interruptions and signed comparison | Report, Usage | Partial | U04, B02. Charts, values, loss and recovery are illustrative |
| AI telemetry, provider fixtures, bounded recommendations, recovery | Network → AI insights | Verified | I01–I04 and controller.go, controlled fixtures only |
| Player-facing AI confidence, fallback and withdrawal | AI insights, Privacy | Planned | Opt-in sample only. No provider or packet data |
| Registration, recovery, login and invalidation | Account → Sign out / Welcome | Verified | B01, api.go. Uses fictional identity, no password forms |
| Display name and native account navigation | Account → Edit | Planned | U05. Does not update an account |
| Renew, expire, concurrent seat, session accounting | Account → Subscription, Sessions, Usage | Verified | B02. Limits, periods and prices are sample offers |
| Iranian checkout and callback | Subscription → Review order | Verified | B03 fixture, payments.go. No transaction submitted |
| Merchant settlement and reversal | Payment receipt | Externally blocked | E06 |
| Toman, discounts, referrals, credits and notifications | Subscription, Invite friends, Notifications | Verified | B04. No live campaign or guaranteed reward |
| Payment history and invoice detail | Account → Payments | Planned | Illustrative ledger, no tax invoice |
| Device authorization, revocation, closing sessions, phone setup | Account → Devices / Phone setup | Partial | W03, D03, B01, U05. No keys generated by this study |
| Support tickets, follow-up, inbox and acknowledgment | Account → Support history / Notifications | Verified | B05, support.go. Local threads only. Native integration U05 partial |
| Service status, nonintrusive alerts | Menu → Service status and Notifications | Planned | Observability O01–O03 is separate from customer status |
| Diagnostic checks and recovery actions | Menu → Diagnostics | Partial | U04, W04, D04. No network probes here |
| Privacy, ISP opt-in, diagnostic consent and history clearing | Settings → Privacy, Support | Partial | O02, U05. Preview does not transmit messages |
| Windows tray and startup preferences | Settings → Tray | Verified | W05, desktop/src-tauri/src/tray.rs. Browser models the surface |
| Mini window and keyboard bindings | Windows header, Settings → Shortcuts | Planned | Focused preview only, no global hooks |
| Windows service restoration after interruption | Demo → Service failure | Verified | W04, no direct service controls |
| Windows signed updates, Native interception | Service status, recovery guidance | Partial | W01/W02/W06, X04. No installers or driver interaction |
| Physical Windows, signing and commercial anti-cheat checks | Library eligibility | Externally blocked | E01/E02 |
| Android VPN consent, foreground service, Doze, handoff | Connect, Settings, Demo | Verified | D01–D04 in hosted scope, not OEM assurance |
| Android enrollment, upgrade and migration | Phone setup, Service status | Verified | D03/D05 hosted. OS installation surfaces stay outside Frame |
| Android physical device and battery results | Settings | Externally blocked | E03 |
| Language, direction, light and dark | Header and Settings | Implemented | Existing controls, U01 and U07 pending |
| Low power, reduced motion, suspension and responsiveness | Settings and gameplay | Partial | U07/U08. Browser evidence cannot establish native budgets |
| Public site, downloads, pricing and trust | Separate commercial website | Partial | H05. No website redesign or publishing in U01 |
| Operator accounts, relief, support, terms, discount configuration | Separate operator portal | Verified | H01, web/src/main.tsx and api.go. Privileged actions excluded |
| Fleet, tunnels, health, incidents, AI operations and rollbacks | Separate operator portal | Verified | H02/H03, F01–F07, L01–L05. Player server favorites never control fleet |
| Release targeting, progression and rollback | Separate operator portal | Verified | H04 scoped evidence. No rollout |
| Distribution approval, legal review and production readiness | Outside player UI | Externally blocked | E07/E08. Z01–Z03 remain Partial |

### Interpretation

The production data path remains signed game identity → consent and entitlement → eligible route → Rust session → bounded telemetry. A UI choice cannot bypass any stage. The work register, rather than a screenshot, is authoritative for verification. Read docs/engineering/REMAINING_WORK.md for the exact acceptance revisions and MASTER_PLAN.md, docs/REQUIREMENTS.md §§ 6–19 and 27, ROADMAP.md and RELEASE_GATES.md for scope. The current review covers the player-facing capability groups. It does not claim exhaustive operation-level coverage or all error permutations.

## Frame interaction reconciliation

| Owner requirement | Control and behavior | Evidence boundary |
|---|---|---|
| Frame | Home → game title, latency, subscription, alerts, launch | Partial. Cinematic scene for Factorio only. Direct and selected times are matched examples |
| Shelf | Library → installed, pinned, favorite, recent, collections, search, platform-specific suggestions, genre, sort, grid/list, requests | Planned. Titles and aliases from registry, detection and editable collections simulated |
| Sounding | Multipath → select A or B, strategy, pair, shield, compare, recover | Planned UI. M01–04 and S01–04 cover only the underlying register scope |
| Vector | Servers → city selection, load, saved filter. Settings → appearance, gameplay, permissions, shell | Planned. No live server health or provisioning |
| Automatic / Lowest latency / Maximum stability | Policy → adaptive caps of 35%, 5%, 35% | Verified M04 reference. Selecting a policy enables Multipath in the study |
| Competitive / Balanced / Low data | Policy → adaptive caps of 25%, 15%, 0% | Verified M04 reference. No observed bandwidth implied |
| Game preferences | Detected title → region, policy, auto-connect, disconnect on exit, launch after connection | Planned. Session storage reload, scoped by title ID and platform. Opposing startup actions exclude each other |
| Route degradation | Demo → slower route, Network → analysis, Direct or keep slower route | Planned UI. The degraded Multipath sample is 9 ms above direct. Switching is explicit |
| Stale or missing data | Demo → stale, offline, service failure. Network → checks | Planned. Suppress current metrics and AI advice until recovery. Stored reports retain their previous samples |
| Primary / backup interruption | Demo → failed path → Multipath → inspect survivor → Restore | Planned. Failed path metrics absent, unchanged exit. Exit loss and reconnection are separate scenarios |
| AI and ISP | Network → AI insights, Health, Privacy | Planned. Local opt-in, limited confidence, stale fallback, separate ISP toggle |
| Analytics | Network → direct baseline and synthetic trace. History → per-session tails, volume, recovery, loss and signed difference | Partial U04. Fixtures only |
| Account | Account → edit, payments, referral, seats, devices, support and privacy. Menu → service and alerts | Planned UI. Receipts freeze sample order details. No financial or identity operation |
| Failure and first use | Demo → first run, denied, expired, offline, limit, loading, empty, lost exit | Planned. No real login, payment or platform requests |

The integrated player controls are proposals. Browser evidence cannot promote U02–U08, native routing, commercial rights or external gates. Full register counts remain 88 V, 17 P, 4 N and 17 deferred, plus eight external gates.

### Screen audit

The hosted review enumerates the distinct screen cases in the current HTML and script plus Home. It renders each in the two languages and themes, excluding Windows tray and shortcuts on Android and phone setup on Windows. The synthetic report uses a two-minute session. The output in screens.json records localized headings, control counts and issues. Direct rendering checks presentation and focus separately from the interactive journeys. It cannot prove backend integration, every state permutation or assistive technology behavior.
