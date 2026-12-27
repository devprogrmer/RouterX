# G01 · International game discovery

## Acceptance reconciliation

**Partial.** The controlling requirement is [section 15](../REQUIREMENTS.md) and [G01](REMAINING_WORK.md). The reference data covers 500 IDs, with 411 Windows-only, 85 Android-only and 4 shared. There are 415 Windows and 89 Android references, 504 platform cases and 500 Persian labels. The five proposed markets have no commercial approvals. The template expires at zero. There are zero verified or partially qualified commercial titles, approved builds, publisher pins, launcher or helper identities, packages, service assignments or anti-cheat clearances in the repository. No production inventory was supplied.

All rows have a publisher or listing account. Optional developer names are populated on 417 rows and aliases on 40. An absent developer name is not inferred from the listing account. Each row separates engineering evidence from the remaining dependency. Earlier snapshots below describe earlier revisions only.

### Hosted evidence for 26081268b9c98726a2157ee99a20bf6742edefb6

The [catalog job](https://github.com/devprogrmer/RouterX/actions/runs/52165896858/job/161309408387) passed reference coverage in 0.07 s and 504 synthetic isolation cases in 0.40 s. [Windows](https://github.com/devprogrmer/RouterX/actions/runs/52165829477/job/161309181056) passed Steam hint parsing, signed fixture acceptance, wrong publisher denial and protected pair recovery. [Desktop](https://github.com/devprogrmer/RouterX/actions/runs/52165829439/job/161309231275) passed installed controls and rollback regression. [Android](https://github.com/devprogrmer/RouterX/actions/runs/52165829388/job/161311809179) rejected missing, substituted and extra splits, accepted the reordered exact pair and closed four slots on live replacement. Withdrawal and disconnect closed all seven authenticated slots. No physical device or vendor result follows.

[Transport](https://github.com/devprogrmer/RouterX/actions/runs/52165829348/job/161309180832) exercised the race suite, signed successor and withdrawal tests, exclusive operator staging, native admission and the portal. The historical four-row lookup took 277 µs. The table measures synthetic, unsigned directory data. The 50000-row search values use the median of three paired benchmark samples. Load used two iterations and delta generation and application one each at that size.

| Rows | File bytes | Load ms | Allocated bytes per load | Search µs | Linear µs | Patch bytes | Generate ms | Apply ms | Allocated bytes per apply |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 500 | 112393 | 2.063 | 799464 | 15.626 | 15.614 | 392 | 4.557 | 4.603 | 1878695 |
| 50000 | 11338895 | 230.437 | 102778700 | 4.316 | 1533.012 | 394 | 502.385 | 510.122 | 290533016 |

The separate 50000-row search process recorded 2.99 s wall, 3.24 s user, 0.14 s system, 113% CPU and 232512 KiB peak RSS. The index activates only for larger inputs. These are aggregate process measurements, not steady-state client CPU. A small delta still rebuilds a validated reference snapshot. Do not extrapolate to continuous database load, a 50000-title signed policy, physical devices or live bandwidth.

[Full CI](https://github.com/devprogrmer/RouterX/actions/runs/52165896858) passed all twelve producers, [candidate qualification](https://github.com/devprogrmer/RouterX/actions/runs/52167878452), [independent inventory](https://github.com/devprogrmer/RouterX/actions/runs/52167880906) and [register](https://github.com/devprogrmer/RouterX/actions/runs/52165829443). Structural Verify passed for 124 of 456 skills. The 741dcac native build failure was corrected at f2f66e0. Superseded attempts and the timed-out comparison are not acceptance evidence.

**Remaining classification.** No additional code gap was identified for the tested managed provisioning and per-title policy contracts. Commercial acceptance is externally blocked. Each title still needs authorized game and launcher access, measured signer and artifact inventory per edition, helper and update negatives, reviewed vendor and anti-cheat terms, real destination and regional protocol evidence, independent approval and end-to-end withdrawal trials. Real custom layouts outside the supported roots need per-store evidence. Windows hardware, physical Android devices, approved staging and consenting ISP comparisons are separate dependencies under E02–E05. E01, E06, E07 and E08 remain open and are not substitutes for title evidence. There is no unbounded filesystem search, arbitrary application tunnel or new public distribution service. Production operations, H05, J15–J18 and visual redesign are outside this task.

The register retains 17 partial, 4 unstarted and 17 deferred engineering tasks plus eight external gates. J15 has verified B02, W03, D03 and J14 inputs. J16 has M02 and S01 evidence and follows J15 in the automatic selection sequence. Neither task was started.

### Status by requirement

| Area | Implemented behavior and evidence | Boundary |
|---|---|---|
| 1. Directory | [Load](../../control/internal/directory/directory.go), TestDirectory and TestReferenceCoverage check canonical fields, identifiers, sources, duplicate names, labels, template alignment and both search filters. | Store links do not establish current availability, terms or service status. |
| 2. Discovery | [Inventory](../../windows/service/src/inventory.rs) uses App Paths, nine signed channel layouts and bounded Steam library hints on fixed drives. The scanner rejects reparse paths and requires exact bytes. | No arbitrary recursive scan. Qualify actual launcher installations and updates per build. |
| 3. Windows identity | Measure-GameBuild, distribution_match and approved bind the image, digest and trusted signing leaf on distribution builds. Hosted fixtures exercise a signed copy, different publisher pin and unsigned substitution. | Legacy projections retain digest matching with enrollment-time publisher review. A failed cached trust check denies a distribution match. |
| 4. Android identity | [GameService](../../android/app/src/main/java/net/routerx/mobile/GameService.kt) checks enabled state, unique UID, current signer, version and APK set. Test mobileIdentity and the emulator split-set cases alongside operator measurement. | Legacy certificate-only choices have weaker evidence. A Play URL is never an installed identity. |
| 5. Variants | [validDistribution and Successor](../../control/internal/catalog/library.go) bind channel, edition, publisher, relative path, linked launcher and region coverage. TestSignedLibrary rejects cross-edition linkage and relabeling of unchanged bytes. | Measure each vendor variant and approve every update independently. |
| 6. Search | Signed title, Persian and alias fields travel in Windows projections and server-selected Android choices. Desktop and mobile filter installed choices. Operator search also indexes the unsigned directory. | Search cannot grant a route. Current availability and translated names need title-specific review. |
| 7. Review | [decideTitle and titleApprovals](../../control/internal/platform/title_review.go) journal actor, grant, title, revision and complete candidate digest. The latest decision wins and a live independent reviewer is required. | Actual reviews require private evidence and separate authorized operators. |
| 8. Publication | [publishCatalog](../../control/internal/platform/publication.go) serializes authority changes, checks the predecessor and audits the transition. Empty builds retire a title. Recovery requires a newer signed successor and fresh review. | Existing grants can survive until expiry. Never lower the floor or overwrite history to roll back. |
| 9. Delivery | Directory deltas stay unsigned. [Signed deltas](../../control/internal/catalog/incremental.go) reconstruct an exact successor. WindowsSlice restricts exports to a title and region. Android selects current device assignments. Windows managed staging is described below. | Trusted provisioning must deliver the approved files. No live fleet or public download service was used. |
| 10. Scale | BenchmarkDirectory covers 100 through 50000 synthetic rows. Hosted CPU, memory, search and delta evidence appears below. | Allocations are cumulative per operation. Payload sizes exclude network framing. Physical cost and carrier performance remain open. |
| 11. Per-title tests | [TestReferenceIsolation](../../control/internal/directory/isolation_test.go) derives one case per source from the registry. Only synthetic identifiers enter signed policies. Every case tests discovery, admission, publisher, title, region, digest and download negatives. | This is an automated policy harness. A commercial pass requires an independently measured installation and corresponding network trial. |
| 12. Isolation | Rule validation permits only approved game scopes. G02 Windows and Android tests exercise gameplay, voice, authentication and matchmaking, stale choices and withdrawal. Desktop excludes helpers. | Mobile automatic selection uses UDP with one companion per pair. Physical unrelated-traffic and anti-cheat trials remain open. |
| 13. Management | [CatalogUpload](../../web/src/CatalogUpload.tsx), H01 delegated review and PostgreSQL publication share signed bytes, preview, withdrawal and audit history. | Issuance remains offline. Production keys and live decisions stay private. |
| 14. Baselines | [Retained inputs](visual-references/2026-12-27/sources.json) and [verification](../../tools/v04_visual.py) check provenance, ancestry, archive digest and screenshot manifest for 48 engineering captures across three surfaces. | Durable storage does not confer final design approval. No baseline rotation or redesign. |

### Managed update procedure

On the offline operator, use `routerx-control catalog-delta BASE NEXT PUBLIC_KEY PATCH` and `routerx-control catalog-apply BASE PATCH PUBLIC_KEY OUTPUT`. Both require signed libraries under one authority and an unexpired immediate successor. Output creation is exclusive. A stale base may be used for recovery only when it is the authenticated predecessor. Validate publication separately. The patch is dictionary-compressed and is subject to the same confidentiality rules as the catalog. Keep it off client devices.

Export both Windows projections from the same approved generation and scope. In the protected installation root, provision immutable `library.N.signed` and `routes.N.signed` with decimal N. Preserve the existing public key, version file, floor and route access restrictions. The scanner needs read access to the library, version and floor. Only the trusted provisioner and service may modify these files. Publish a completed ASCII selector containing `pair/N` as `catalog.next` by same-directory rename. Serialize writers. The active service checks every five seconds while awake. It verifies both signatures, exact binding, expiry and revision, persists the floor, then renames the selector over `library.version`. It never accepts a path from the selector.

If interrupted after floor advancement, keep the exact pending generation in place for recovery. A stale or conflicting generation cannot reactivate the previous pair. For a damaged temporary floor, stop the service and reconcile with trusted publication history. Keep older files until readers finish. Use a newer signed generation for recovery or withdrawal. A missing scope is denied, so distribute the approved empty withdrawal projection when retiring the last title. Fresh booking, applicable grants and consent are still required. There is no guarantee against restoring a complete older trusted disk.

### Preserved qualification at 500114f

[Full](https://github.com/devprogrmer/RouterX/actions/runs/52159686834), [candidate](https://github.com/devprogrmer/RouterX/actions/runs/52162040811), [inventory](https://github.com/devprogrmer/RouterX/actions/runs/52162043447) and [register](https://github.com/devprogrmer/RouterX/actions/runs/52159673367) all succeeded. These supersede the expired capture and notice failure recorded before 500114f.

[Transport](https://github.com/devprogrmer/RouterX/actions/runs/52159769016) measured 500 synthetic rows at 112393 bytes, 2.935 ms/load, 781315 allocated bytes/load and 22.038 µs/search. A one-row patch used 392 bytes and applied in 6.639 ms. At 50000 rows the median of three search samples was 6.018 µs indexed and 2306.278 µs linear. The isolated benchmark process used 3.36 s wall, 3.53 s user, 0.28 s system, 113% CPU and 193236 KiB peak RSS. The 394-byte patch took 701.076 ms to generate and 726.924 ms to apply, with one iteration each and 356002104 bytes allocated on apply. This is unsigned reference data. A four-row PostgreSQL lookup took 408 µs. No sustained database throughput, cold physical device or commercial network claim follows.

### Governance and exclusions

CheckPlan passed for G01 with 124 selections across 456 installed entries. The two Graphify entries represent overlapping installations. The current provider listing was reviewed separately. No applicable provider-only tool was needed for repository editing, offline indexing or GitHub Actions. The private matrix retains exclusion reasons. Scope excludes agent installation, design work, production hosts, paid tools, uploads of private inputs and unrelated infrastructure. All tests, measurement and compilation use hosted runners. Graphify does not parse the five SQL files here and partially parses inventory.gradle and stage.h. Check SQL transactions, build integration and header definitions directly. Graph coverage never substitutes for the hosted jobs.

The selected skills below cover the interrupted task and its reconciliation. The catalog and security reviews informed section 15 isolation, grant checks, signer matching and immutable generation handling. Platform and UX guidance informed the review of installed choices, Kotlin APK identity, Rust ownership and IPC, localization and existing accessibility tests. Go, PostgreSQL, CI and performance guidance informed the signed patch boundary, role separation, fixtures, cost reporting and preserved regression evidence. No new UI or signing authority was introduced.

accessibility, accessibility-engineering, android-cli, android-design, android-intent-security, android-jni-security, android-permissions-security, api-and-interface-design, api-security, audit-context-building, ci-cd-and-automation, code-review-and-quality, compose-component-design, compose-performance, compose-state-and-effects, compose-ui-testing-patterns, constraint-driven-development, debugging-and-error-recovery, debugging-strategies, dependency-scanning, differential-review, documentation-and-adrs, e2e-testing-patterns, frontend-ui-engineering, gha-security-review, git-workflow-and-versioning, github-actions-templates, golang-benchmark, golang-concurrency, golang-context, golang-continuous-integration, golang-database, golang-error-handling, golang-lint, golang-performance, golang-safety, golang-security, golang-testing, golang-troubleshooting, gradle-run, graphify, incremental-implementation, interaction-design, internationalization-i18n, javascript-testing-patterns, kotlin-api-design, kotlin-control-flow, license-auditor, localization-l10n, log-analysis, modern-python, performance-optimization, performance-rca, persian-locales, persian-localization, persian-orthography, persian-translation-review, pipeline-security, playwright-best-practices, playwright-visual-regression, postgresql-best-practices, postgresql-table-design, property-based-testing, python-testing-patterns, rbac-design, react-state-management, routerx-android-battery, routerx-android-networking, routerx-anti-cheat-compatibility, routerx-architecture, routerx-autonomous-workflow, routerx-benchmark-integrity, routerx-checkpoint, routerx-context-optimization, routerx-cross-platform-testing, routerx-disaster-recovery, routerx-game-detection, routerx-gaming-ux, routerx-graphify, routerx-low-end-optimization, routerx-network-leak-prevention, routerx-network-resource-exhaustion, routerx-network-testing, routerx-persian-localization-qa, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-protocol-engine, routerx-protocol-interoperability, routerx-release-engineering, routerx-release-regression, routerx-secure-update, routerx-session-recovery, routerx-skill-enforcement, routerx-skill-security, routerx-subscription-security, routerx-windows-driver-security, routerx-windows-networking, rtl-design, rtl-internationalization, rust-concurrency, rust-error-handling, rust-memory-optimization, rust-ownership, rust-performance, rust-review, rust-security, rust-testing, rust-unsafe, sbom-analysis, secure-code-review, security-requirement-extraction, spec-to-code-compliance, supply-chain-risk-auditor, tauri-framework-security, tauri-ipc, tauri-security, technical-writing, test-driven-development, typescript, ux-writing, vercel-react-best-practices, web-accessibility-testing.

### Historical candidate following b5269ec

Partial. The [directory](../../control/registry/directory.json) has 500 reference IDs with editorial Persian labels. Of these, 415 have a Windows store link, 89 have a Google Play link, and four have both. The [unsigned template](../../control/registry/priorities.json) expires at zero, with five suggested markets, no builds and no rules. There are zero verified commercial games. Counts and measurements below this section are historical snapshots.

Store references are recorded per row. New records use factual title and publisher or listing account attribution from individual Steam and Google Play pages. Persian labels are local search terms. Some entries are older releases. A link makes no representation of continued sales, an active multiplayer service, regional licensing, publisher consent, binary identity or network compatibility. Do not import artwork, descriptions or executables from these links. Recheck distribution, publisher, vendor terms and active service before enrollment.

The offline windows-library and windows-routes commands accept optional GAME REGION after the output path. Use identical input, authority, game and region for both commands. Install only a reviewed and published generation. A scoped route file binds the signed library fingerprint, retains only matching Windows game rules and cannot authorize a launcher or helper. Existing revision floors still apply. Switching scope on an enrolled device requires a new generation. This does not implement a live device updater.

Android paid qualification uses a distinct session with a delegated catalog-review grant. A publisher cannot approve its own candidate. The reviewer cannot publish. Changing the signed candidate requires a fresh decision. Directory deltas remain offline reference operations only.

Open work includes authenticated device synchronization and rollback across client restarts, actual launcher layouts beyond configured roots, per-build publisher and anti-cheat evidence, false-positive trials, production signing custody, physical Android devices and ISP qualification. No approval follows from store presence, benchmark results or synthetic fixtures.

## Historical baseline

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

## Deployment boundaries and title evidence

The Windows inventory command accepts up to 32 explicit directories in non-desktop mode and examines four App Paths views. The desktop invocation accepts no injected directories, runs one scan at a time, reads at most 2 MiB of helper output and waits up to 12 seconds. The helper rechecks signed state before returning. Equal approved selections collapse into a set. No running-game memory is read. An offline publisher pin is parsed in the projection. Installed matching uses the artifact digest. There is no new runtime publisher discovery or automatic launcher directory crawl.

Android limits a response to 1024 choices before filtering and verifies the installed package, enabled state, unique UID ownership, signer, version and APK set on the pinned build path. Certificate-only legacy matching remains separate. Neither client downloads the unsigned operator directory. UI text is bilingual, while searching installed choices uses fields in the current signed projection. Public aliases are not signed client search fields. Desktop region text narrows displayed choices. It does not replace the approved active route.

Each commercial row still needs an authorized distribution and edition inventory, release/build evidence, measured signer and artifact pins for every allowed executable, launcher, helper or APK set, permitted region and service assignments including voice, reviewed vendor and anti-cheat terms, negative substitution and update cases, and recorded expiration and withdrawal tests. Keep private records off Git. Qualify actual Windows and Android devices under E02 and E03 as applicable. E01 signing, E04 staging, E05 field trials, E06 merchant access, E07 independent review and E08 final approval stay separate from the software register.

Remaining engineering gaps include per-store discovery beyond registered paths, signed localized aliases, multi-distribution and edition editing, independent per-title review workflows, large signed-library synchronization, database load under contention and device-level measurements. The signed release path remains limited to approved, privately reviewed fixtures until commercial evidence exists. No extra tasks or external gates were closed.

## Hosted results after preallocation

[Transport 52143787016](https://github.com/devprogrmer/RouterX/actions/runs/52143787016/job/161238589555) at 2260a311907006c2778acee4c890659e1ea9a61d passed. The native admission test took 2.12 seconds, including signed preview, player denial, withdrawal visibility and history assertions. Exactly four committed transitions were recorded. One lookup against four rows took 363 µs including client overhead. This is a functional observation, not a database scalability estimate.

| Rows | File bytes | Load samples | Load ms | Allocated bytes | Search µs | Filter µs | Parallel µs/op |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 100 | 22393 | 897 | 0.392 | 144177 | 3.531 | 0.644 | 1.929 |
| 1000 | 224894 | 86 | 4.157 | 1878324 | 31.779 | 0.953 | 13.897 |
| 5000 | 1128894 | 15 | 20.672 | 10265660 | 169.663 | 0.925 | 70.132 |
| 10000 | 2258895 | 8 | 42.449 | 21865071 | 406.170 | 0.762 | 153.179 |
| 50000 | 11338895 | 2 | 229.530 | 132310960 | 4647.427 | 0.715 | 1277.468 |

At 50000 records allocated bytes per load fell by 23.5%. Search time increased from 1.835 to 4.647 ms in the two runs, with 194 and 98 iterations respectively. Both use a linear substring scan. Parallel time also increased. This comparison cannot isolate runner noise or support a speedup claim. Empty-query platform filtering uses a cached list of indices. No CPU utilization, peak resident memory, cold-device impact, delta transfer, sync latency, failure-recovery memory or cache hit rate was measured here.

[Windows service 52143843327](https://github.com/devprogrmer/RouterX/actions/runs/52143843327/job/161238780934) passed including explicit and registered discovery, replacement, stale and tamper checks and unsigned image rejection. [Source assurance](https://github.com/devprogrmer/RouterX/actions/runs/52143787056) passed. The [first contract check](https://github.com/devprogrmer/RouterX/actions/runs/52143787022) detected a missing table in the platform documentation. The [corrected register](https://github.com/devprogrmer/RouterX/actions/runs/52144189074) passed on e767099. Only documentation changed after 2260a31.

The first revision also passed [Android](https://github.com/devprogrmer/RouterX/actions/runs/52141815513), [register](https://github.com/devprogrmer/RouterX/actions/runs/52141815543), [WireGuard](https://github.com/devprogrmer/RouterX/actions/runs/52141815523) and [assurance](https://github.com/devprogrmer/RouterX/actions/runs/52141815465). No changes were made to Android job parallelism or capture verification.

At 2260a31 all 12 [Android jobs](https://github.com/devprogrmer/RouterX/actions/runs/52143787031) passed including debug unit tests, API 29–35 migrations, IPv4, IPv6, dual-stack and the exact capture set. The [dual-stack log](https://github.com/devprogrmer/RouterX/actions/runs/52143787031/job/161240923793) confirms split-set rejection and acceptance, cancellation before approval consumption, withdrawal, telemetry clearance and seven released slots. Search behavior was exercised by JVM tests, with existing emulator coverage for selection. No claim of Android keyboard automation.

The private evidence file initially produced an excerpt encoding mismatch across PowerShell versions. Re-encoded UTF-8 with a byte order mark and repeated CheckPlan and Verify. No gate logic was modified.

[Desktop 52143787052](https://github.com/devprogrmer/RouterX/actions/runs/52143787052/job/161238589515) passed on 2260a31. All 11 Playwright tests passed in 23.7 seconds. Installed qualification excluded the helper, changed selection, forwarded game traffic, disconnected and rejected a complete signed rollback from 10 to 9. Offline launch comparison against 7826f00 measured a warm median of 676 ms versus 665.5 ms over six pairs and a fresh-profile median of 779 ms versus 818 ms over four pairs. All were under 3000 ms. This measures overall offline renderer readiness without a large directory, not the isolated cost of catalog synchronization.

Structural Verify passed for 78/448 at e767099 with hosted evidence for the unchanged source at 2260a31. The register remains G01 P. There are 38 engineering tasks remaining, 21 active and 17 future, plus 8 external gates. Continue G01 before any unrelated work. No success entry, receipt, production enrollment or release.

At the documentation checkpoint Graphify refused a one-node decrease twice. Preserved the prior graph, reconciled deduplication and compared node IDs. Only the source-less max_packet alias disappeared. The defined MAX_PACKET and the three new search, preview and benchmark symbols remained available. Hook indexing may recreate the alias. Resolve SQL and partial-parser findings directly from source.
