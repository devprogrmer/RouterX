# G01 · International game discovery

Baseline 93bc4d6. Partial. The register requires signed discovery, international coverage, release, per-title versions and regions, verified launcher and helper identities, publisher changes and false-positive checks. The owner also requests localized metadata, operator controls, client integration and hosted scale measurements.

The checked-in registry has ten unique priority IDs, five market labels, no platform declarations, builds, routes or synthetic rows. Expires zero deliberately prevents issuance. There is no deployment inventory in this checkout. Counting transient test objects as supported titles would misrepresent coverage.

The offline operator verifies digest-bound private reviews before signing. SignRequest and Inspect enforce a 1 MiB envelope, with up to 4096 input rules. Successor binds the previous digest and per-title revision. The library command lists current signed entries. PostgreSQL rx_catalog stores publications, not a searchable title directory. CatalogUpload previews a signed file before submission. H01 role checks and H04 release controls do not establish title compatibility.

Windows projection, installed_games and desktop selection operate on the approved library. Android mobileIdentity and APK set checks bind the installed build. See the eight partial G01 entries in REMAINING_WORK.md for platform evidence. Keep unreviewed records outside both clients' authorization path. No client or transport changes are implied by metadata.

CheckPlan passed for 50 of 448 at discovery. Offline Graphify resolved validLibrary. Review SQL and fixture files directly. Hold acceptance and release pending real build evidence.

## Inventory and scope

Count one stable title ID once. Keep distinct games in a franchise separate. The Call of Duty listing refers to the store product, never to all constituent releases. The Overwatch listing keeps the existing overwatch-2 ID. Platform counts track recorded source links only. They are lower bounds on store availability and confer no approval. Persian names and search aliases are local editorial labels. Empty developer fields mean no independent attribution was recorded. No images, binaries, store descriptions, certificates or endpoint lists were imported.

| Checked-in data | 93bc4d6 | Expanded |
| --- | ---: | ---: |
| Commercial metadata IDs | 10 | 22 |
| Windows source links | 0 | 16 |
| Android source links | 0 | 7 |
| IDs with both links | 0 | 1 |
| Local Persian labels | 0 | 22 |
| Unverified title IDs | 10 | 22 |
| Identity reviewed, integrated, verified or approved commercial IDs | 0 | 0 |
| Partially verified commercial IDs | 0 | 0 |
| Approved launchers, helpers, executables, packages, versions and builds | 0 | 0 |
| Proposed markets | 5 | 5 |
| Approved regions, signed commercial profiles, gameplay and voice assignments | 0 | 0 |
| Synthetic, duplicate ID or malformed title rows in registry | 0 | 0 |
| Expired or obsolete signed rows | 0 | 0 |
| Intentionally expired unsigned templates | 1 | 1 |

Every row below is metadata only. The store URL is provenance, including when a package string appears in it. The unsigned registry does not assert availability in Iran. None has a measured build, reviewed game-specific vendor policy, confirmed anti-cheat compatibility or approved egress.

| ID | Name | Windows reference | Android reference |
| --- | --- | --- | --- |
| cs2 | Counter-Strike 2 | [Windows](https://store.steampowered.com/app/730/) | — |
| dota-2 | Dota 2 | [Windows](https://store.steampowered.com/app/570/) | — |
| valorant | VALORANT | [Windows](https://playvalorant.com/en-us/) | — |
| league-of-legends | League of Legends | [Windows](https://www.leagueoflegends.com/en-us/) | — |
| fortnite | Fortnite | [Windows](https://store.epicgames.com/en-US/p/fortnite) | — |
| pubg | PUBG: BATTLEGROUNDS | [Windows](https://store.steampowered.com/app/578080/) | — |
| apex-legends | Apex Legends | [Windows](https://store.steampowered.com/app/1172470/) | — |
| call-of-duty | Call of Duty | [Windows](https://store.steampowered.com/app/1938090/) | — |
| rainbow-six-siege | Tom Clancy's Rainbow Six Siege | [Windows](https://store.steampowered.com/app/359550/) | — |
| overwatch-2 | Overwatch | [Windows](https://store.steampowered.com/app/2357570/) | — |
| albion-online | Albion Online | [Windows](https://store.steampowered.com/app/761890/) | [Android](https://play.google.com/store/apps/details?id=com.albiononline) |
| clash-royale | Clash Royale | — | [Android](https://play.google.com/store/apps/details?id=com.supercell.clashroyale) |
| brawl-stars | Brawl Stars | — | [Android](https://play.google.com/store/apps/details?id=com.supercell.brawlstars) |
| clash-of-clans | Clash of Clans | — | [Android](https://play.google.com/store/apps/details?id=com.supercell.clashofclans) |
| cod-mobile | Call of Duty: Mobile | — | [Android](https://play.google.com/store/apps/details?id=com.activision.callofduty.shooter) |
| wild-rift | League of Legends: Wild Rift | — | [Android](https://play.google.com/store/apps/details?id=com.riotgames.league.wildrift) |
| fc-mobile | EA SPORTS FC Mobile | — | [Android](https://play.google.com/store/apps/details?id=com.ea.gp.fifamobile) |
| forza-horizon-5 | Forza Horizon 5 | [Windows](https://store.steampowered.com/app/1551360/) | — |
| street-fighter-6 | Street Fighter 6 | [Windows](https://store.steampowered.com/app/1364780/) | — |
| rust | Rust | [Windows](https://store.steampowered.com/app/252490/) | — |
| valheim | Valheim | [Windows](https://store.steampowered.com/app/892970/) | — |
| deep-rock-galactic | Deep Rock Galactic | [Windows](https://store.steampowered.com/app/548430/) | — |

## Operator procedure

From the control directory, use `routerx-control directory registry/directory.json کانتر windows 0 10`. Pass empty strings for all terms or platforms. The local index sorts stable IDs, folds Persian and Arabic letter variants and returns up to 100 matches per page, always with Routable false. No HTTP request, account or access to a player inventory is involved. Each process reloads the file. The 32 MiB input budget is separate from signed policy limits. A new source domain requires review of the allowlist. No source URL is fetched by the command.

Edit the canonical directory and corresponding empty-build template together in source control. Keep the offline signing request separate. The template is never a successor to a deployed catalog. Use the existing private build review procedure in [PLATFORM](../PLATFORM.md), then preview the signed successor. Review withdrawn titles first, search by game, build, role or region and inspect the revision. The portal submits the same bytes with If-Match. Server authorization, signature, expiry, predecessor and transaction checks still apply. The new transition log records digests and revision numbers alongside existing actor audit events. It begins on the first successful publication after migration. It cannot restore a historical policy by itself. To restore reviewed content, sign a fresh successor subject to current evidence, expiry and revision floors. Existing grants can survive until expiry.

## Coverage by boundary

| Area | Existing evidence | Change and open work |
| --- | --- | --- |
| Discovery | [Windows measurement](https://github.com/devprogrmer/RouterX/actions/runs/50555716607), [registered and explicit paths](https://github.com/devprogrmer/RouterX/actions/runs/50559617330), [selection](https://github.com/devprogrmer/RouterX/actions/runs/50576086619) | Desktop filters signed installed choices by ID, version and region and clears selection on editing. No new launcher manifest adapters. App Paths and explicit locations do not prove all launcher directories. Offline publisher checks and a signed digest match are distinct from a new on-device certificate check. |
| Android | [standalone and split APKs](https://github.com/devprogrmer/RouterX/actions/runs/50579606304), [measurement](https://github.com/devprogrmer/RouterX/actions/runs/50626570658) | Filter valid choices by game, package, region or version. Keep signer pins and identifiers private. No new package visibility permissions. Real distributions, update cycles and physical OEM behavior remain open. |
| Publication | [signed review and isolation](https://github.com/devprogrmer/RouterX/actions/runs/50556348875), [projection](https://github.com/devprogrmer/RouterX/actions/runs/50559209283) | Sanitized build preview, withdrawal priority, pagination and digest history. No web editor for private evidence, multi-stage title approval or automatic migration of legacy deployments. |
| Routing | [mobile selection](https://github.com/devprogrmer/RouterX/actions/runs/50559209186), [Windows service](https://github.com/devprogrmer/RouterX/actions/runs/50574985449) | No change to signed destinations, voice roles, TCP/UDP, entitlements, consent, update bypass or Auto Connect. No universal commercial game connectivity claim. |
| Scale | No historical reference-directory baseline | Synthetic directory only. Signed policy still capped at 4096 rules and 1 MiB. No large signed-library sync, incremental update, device startup, network-transfer or fleet cache measurement. |

## Governance

One primary agent. Offline graph refresh resolved validLibrary, BenchmarkDirectory, previewTitles and filterGames. SQL parser unavailable for five files, inventory.gradle and stage.h partially parsed. Checked the migration and its call sites directly. No parser installation. CheckPlan progressed from 50 to 75 to 78 of 448 as client and operator scope changed. Local product execution, external skill scripts, paid APIs, source uploads to analysis services and agent delegation excluded. Private plan contains the catalog classifications. No receipt or acceptance promotion while title qualification is pending.

Selected project skills include routerx-android-networking, routerx-anti-cheat-compatibility, routerx-architecture, routerx-autonomous-workflow, routerx-benchmark-integrity, routerx-checkpoint, routerx-context-optimization, routerx-cross-platform-testing, routerx-game-detection, routerx-gaming-ux, routerx-graphify, routerx-low-end-optimization, routerx-network-leak-prevention, routerx-network-resource-exhaustion, routerx-network-testing, routerx-persian-localization-qa, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-release-engineering, routerx-release-regression, routerx-secure-update, routerx-skill-enforcement, routerx-skill-security, routerx-subscription-security, routerx-windows-networking.

General and supplemental guidance selected for this scope includes accessibility, accessibility-engineering, android-design, android-permissions-security, api-and-interface-design, api-security, ci-cd-and-automation, code-review-and-quality, compose-component-design, compose-performance, compose-state-and-effects, compose-ui-testing-patterns, documentation-and-adrs, e2e-testing-patterns, frontend-ui-engineering, github-actions-templates, golang-benchmark, golang-concurrency, golang-context, golang-database, golang-error-handling, golang-performance, golang-safety, golang-security, golang-testing, incremental-implementation, interaction-design, internationalization-i18n, javascript-testing-patterns, kotlin-api-design, kotlin-control-flow, license-auditor, localization-l10n, performance-optimization, persian-locales, persian-localization, persian-orthography, playwright-best-practices, postgresql-best-practices, postgresql-table-design, rbac-design, react-state-management, rtl-design, rtl-internationalization, secure-code-review, supply-chain-risk-auditor, test-driven-development, typescript, ux-writing, vercel-react-best-practices, web-accessibility-testing, graphify.

## Initial hosted benchmark

[Transport 52141815579](https://github.com/devprogrmer/RouterX/actions/runs/52141815579/job/161232299926) passed at 1f0ac4c. Go benchmark on Linux with four logical workers, one run. Each row generates that many unique artificial records in memory. Load includes parsing, canonical comparison, sorting and indexing. Search asks for the last synthetic ID and returns a page of at most 20. Filter takes the first Windows page. Parallel is amortized time per completed search, not per-request tail latency. Bytes are cumulative allocations per load, not peak memory. No real games, user data or network transfer are involved.

| Rows | Load samples | Load ms | Allocated bytes | Search µs | Filter µs | Parallel µs/op |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 100 | 741 | 0.460 | 193221 | 3.793 | 0.691 | 2.070 |
| 1000 | 70 | 5.085 | 2726871 | 32.809 | 0.819 | 15.874 |
| 5000 | 12 | 25.372 | 15626020 | 169.734 | 0.972 | 76.496 |
| 10000 | 6 | 51.161 | 34190120 | 351.944 | 0.884 | 157.858 |
| 50000 | 2 | 268.810 | 173037156 | 1834.669 | 0.681 | 787.991 |

The first run omitted serialized size because Go resets pre-loop custom metrics. Report it after the loop. Large cumulative allocations prompted bounded row preallocation and reuse of normalized names. Keep the two measurements separate. Hosted machines may differ.
