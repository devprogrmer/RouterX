# Frame acceptance policy

This amendment applies to U02 and U03. Keep the original numbered requirements, P02 rules, activation baseline and append-only history. The [register](REMAINING_WORK.md), [owner directive](../REQUIREMENTS.md), [queue](../../tasks/todo.md), [crosswalk](../../tasks/acceptance-map.md) and [release gates](../../RELEASE_GATES.md) remain binding. The scope of an approval is the tested candidate. Any release operation needs separate authority.

## Two decisions

**Engineering Verified** requires implemented client behavior, verified integration through the native boundary and real backend, all applicable hosted tests, reviewed coverage and a successful main-revision ledger bundle with valid receipts. The register keeps V for this decision and P for incomplete evidence. A review build, a screenshot, a synthetic report, structural Verify or a green workflow by itself cannot close a task.

**Release Qualified** requires all active 0.0.1 engineering, including the two client rows, no unresolved blocking defects, final candidate checks and all eight external approvals for one unchanged release tree. This includes commercial title evidence that the original U02 wording requires. A controlled signed test title can exercise the client state machine only. It grants no commercial title, kernel, hardware, artwork or distribution approval.

The eight external gates are counted once. Deferred work stays in the overall engineering count and outside 0.0.1. No release field can subtract an engineering task or grant an exception to G01, W01, W02, W06, X04 or P02. U04 stays on hold.

## Engineering evidence

| Client | Required Actions producers at one main revision | Coverage |
| --- | --- | --- |
| Both | Transport, Gaming frame benchmark, CI coverage and Windows lifecycle | Authenticated platform, account isolation, scoped support, controlled network faults, cost, recovery and all seven lifecycle checks |
| U02 | Desktop quick UI, Desktop, Windows service | Browser contract, installed Windows player over WinHTTP and PostgreSQL, actual installation, service and signed game lifecycle |
| U03 | Android quick UI, Android | Kotlin/JVM, API 35 native HTTPS and Compose against Go and PostgreSQL, build, Frame, three network lanes, seven migrations and screens |

[Machine contract](../../tools/acceptance_levels.py) specifies the exact test path for each ledger row, prerequisite sets and owner scopes. The [register workflow](../../.github/workflows/work-register.yml) runs the policy tests, receipt checks, ledger replay and live reconciliation. Add one success row and one exported receipt per required suite only after the complete review. A failed or partial attempt resets the task bundle. Never edit an older attempt. Update both client fields in STATE.json and the two register lines together with totals and test records. Do not copy private evidence into Git.

The [Windows and Android checkpoint record](U02_U03_QUALIFICATION.md) is historical. See also [Windows detail](U02_RECONCILIATION.md) and [Android detail](U03_ANDROID_FRAME.md).

### Current decisions and blockers

| Client | Engineering decision | Release decision |
| --- | --- | --- |
| U02 Windows | Partial. U01, G02, G03, B01, B05 and W03–W05 are V. The reviewed implementation has no matching main acceptance bundle. Require six main suite results on one revision, coverage review, six new U02 receipts, ledger reconciliation and a passing register. | Blocked. Commercial G01 builds and accounts, signed Native isolation W01/W02, W06 installation and recovery, representative Windows 10 and 11 devices, anti-cheat compatibility, evidence of withdrawal and re-consent, and licensed art remain outstanding. |
| U03 Android | Partial. U01, G02, G03, B01, B05 and D01–D05 are V. U02 must pass its register first. Require five main suite results on one revision, coverage review, five new U03 receipts, ledger reconciliation and a passing register. | Blocked. Require G01 signed commercial packages and accounts, final Android signing, real enrollment, OEM and accessibility evidence, physical consent, tile and notification behavior, power, data and radio trials, and licensed art. |

Both clients also require the remaining active 0.0.1 engineering, including X04 and the later client phases, and all E01–E08 decisions below. The visible counters are unchanged. Keep both tested revision and candidate fields null until the corresponding evidence exists. No current authority covers main integration.

### Evidence paths for future main validation

| Applies to | Workflow | Required test path |
| --- | --- | --- |
| Both | transport | `control/internal/platform/support_test.go` |
| Both | benchmark | `tools/v05_relay.py` |
| Both | ci-coverage | `tools/test_work_distribution.py` |
| U02 | desktop | `desktop/installed-controls.ps1` |
| U02 | desktop-quick | `desktop/identity/platform.spec.ts` |
| U02 | windows | `windows/service/qualify.ps1` |
| U03 | android | `android/qualification.py` |
| U03 | android-ui | `android/app/src/androidTest/java/net/routerx/mobile/PlayerIntegrationTest.kt` |

The shared rows still require a distinct receipt for each client. Run all seven lifecycle jobs through CI coverage. The register checks the Desktop package and installed-player jobs together and checks both Android quick jobs alongside the 13 full jobs. Document the reviewed backend and UI assertions, including negative cases, in the public evidence description. A browser-only check, unsigned installer, emulator image or isolated API response cannot establish the complete native journey.

## What each client must demonstrate

| Requirement | Engineering verification | External release qualification |
| --- | --- | --- |
| U02 · launch and onboarding | Installed Tauri/WebView2, service discovery and authenticated IPC. Exercise first launch, return, tray, no games, loading, offline, denial, errors and recovery. Verify keyboard and compact layouts, theme, language, reduced motion and text-only preferences. | E01 and E02 on signed Windows 10 and 11 installations, including representative DPI, multiple logons, suspend, upgrade, repair, rollback and removal. |
| U02 · identity and dashboard | Machine-policy HTTPS. Exercise registration, login denial, login, server summary, plan and order state, notices, tickets, expiry and logout under lost acknowledgement. Keep the cookie native. Check selected build, region, support status, service availability and a single explicit action. | E04 managed enrollment, production trust and connectivity. E06 covers real merchant activity. A displayed order or seat count grants no entitlement. |
| U02 · library and saved choices | Account for signed offers separately from searchable local listings. Verify filters, favorites, pinning, recents, gallery, invalid input, digest cache, removal, restart and text fallback. Bind saved optimization to the exact build. Never persist consent. | G01 commercial build, version, publisher, helper, launcher, region and endpoint inventory. E07 rights for populated comparisons and distribution. Private images and mappings stay outside CI. |
| U02 · one-click lifecycle | With controlled signed offers, reject stale or unrelated slots and builds. Exercise automatic and manual selection, booking, forwarding, disconnect, withdrawal, re-consent, service crash and restart. Exclude bulk downloads, updates and unrelated traffic. Test TCP and UDP over IPv4 and IPv6. | E01 official trust and E02 actual driver and game isolation, launch, exit, publisher change, anti-cheat compatibility, withdrawal, re-consent, disconnect and restoration. Verify W01/W02 independently for Native. E05 covers measured field routes. |
| U03 · distinct mobile discovery | Native Compose navigation, installed package detection, bundled and private display namespaces, alias and region search, lists, favorites, pins, artwork link, restart, unlink and deletion. Check narrow, expanded, rotated and 150% font scale, English and Persian in both themes. | E03 actual launcher visibility, private document provider, low-storage behavior, accessibility traversal and OEM layouts. E07 approved commercial assets and populated review. |
| U03 · signed selection and consent | Bind the current device, package, signer, version, game, revision, region and companion. Refuse ambiguous automatic selection, mismatches and invalid or revoked grants. Confirm the named scope before VPN consent. Keep excluded UIDs direct. | E01 distribution signature and update trust. G01 real supported packages and commercial account. E03 hardware-backed credentials, managed enrollment and consent, changed build, revocation and reconnection on representative devices. |
| U03 · account and support | Keep enrollment separate from player login. An absent policy offers no credential fields. Check TLS registration, rotated recovery, rejected old password, summary, bilingual inbox and acknowledgement. Exercise sign-in and follow-up through the secure dialogs. Prove ticket ownership, no diagnostic attachment and no surviving server session. | E03 managed policy delivery and physical secure input, E04 authorized service and E06 settlement. U05 still owns device administration and interrupted commercial journeys. |
| U03 · settings and lifecycle | Check installed tile and VPN permissions, tile entry point, foreground notification and cleanup, data saver, battery guidance, slower refresh, process death, Doze, path recovery and explicit reconnect. Run native packaging and migration on emulator APIs 29–35. | E03 physical Quick Settings behavior, notification denial, OEM process limits, real Wi-Fi/cellular handoff, Doze, battery and data measurements, ARM64 installation and recovery. E05 covers carrier comparisons. |

Use the [Windows controls](../../desktop/installed-controls.ps1), [installed player](../../desktop/installed-player.ps1), [Android device tests](../../android/app/src/androidTest/java/net/routerx/mobile/IdentityTest.kt), [player test](../../android/app/src/androidTest/java/net/routerx/mobile/PlayerIntegrationTest.kt), [database assertions](../../control/internal/platform/android_player_test.go), [Frame captures](../../android/frame_captures.py) and [network tests](../../android/qualification.py) together. The Android test supplies a disposable HTTPS transport to the actual panel. Production constructs its client only from managed restrictions. The test does not enroll a physical device or replace platform trust.

## Project-wide accounting audit

The original 99 rows include eight external gates. The 47 additional J/K rows are engineering obligations. This review branch has 138 engineering rows, of which 89 are verified, 16 partial, 16 open and 17 deferred. The separate planning branch is outside these totals. Preserve its work for later reconciliation. The original 16-package subtotal and the 49-item versioned total describe overlapping sets.

| Open set on this branch | IDs | Count |
| --- | --- | ---: |
| Active partial | G01, W01, W02, W06, U02–U08, H05, X04, Z01–Z03 | 16 |
| Active open | J15–J18, J36–J43, K01–K04 | 16 |
| Future engineering | J19–J35 | 17 |
| Separate external decisions | E01–E08 | 8 |

| IDs | Engineering obligation | Release boundary |
| --- | --- | --- |
| A01–A04, J01–J02 | Architecture, traceability, compatibility, governance and CI evidence | No approval via plans, inventory membership, checklists or receipts alone |
| C01–C05, T01–T05, F01–F07, M01–M04, S01–S04, R01–R04 | Core, protocol interoperability, fabric, scheduling, recovery and routing. Exercise real binaries, deterministic impairment, limits and failure cases. | E04 fleet and path diversity, E05 real carrier, title, region, continuity and cost observations |
| G01–G03, W01–W06, D01–D05, J03 | Signed catalog and gaming-only enforcement on both ends. Prove isolation, withdrawal, secure IPC, teardown, install, upgrade, downgrade denial and rollback. | G01 remains partial without commercial evidence. W01/W02/W06 retain P02 and E01/E02 locks. J03 covers Standard only. Android requires E01/E03. |
| B01–B05, I01–I04, H01–H05 | Account, quota, billing, support, bounded controller, operator, portal and site behavior with disposable fixtures | E04 staging, E06 authorized provider, E07 independent review including external processing, E08 rollout |
| U01–U08 | U01 approved system. U02/U03 as above. U04 analytics, U05 commercial navigation, U06 art and motion, U07 accessibility and visual baselines, U08 rendering and performance retain their own evidence. | E02/E03 device and assistive checks, E05 field telemetry, E07 licensed artwork and independent review. Reconcile all client features with the backend after U07. |
| L01–L05, O01–O03 | Native installation, upgrades, backup, restoration, monitoring, alerts and incident drills | E04 live staging and disaster recovery, E08 on-call and rollout approval |
| X01–X05, V01–V06 | Security, privacy, dependency and secret checks, negative tests, fuzzing, performance, regression and candidate CI | E01 actual trust, E02/E03 physical results, E05 matched trials and E07 independent security, privacy, licensing and redistribution. X04 holds remain binding. |
| Z01–Z03, K01–K04 | Traceable candidate, binaries and installers, deployment assets, migrations, update and rollback tools, manuals, checksums, SBOM, provenance, setup, repair and removal. Full hosted qualification with no missing required results. | E01 signed artifacts and final verification, E07 clearances and E08 owner decision. An engineering package is never a release authorization. |
| J04–J18, J36–J43 | Fabric pairs, automatic selection and simultaneous routing retain their individual dependency and suite requirements. | Field behavior and permissions follow the underlying service, device and title gates. Multiple paths do not prove simultaneous game isolation. |
| J19–J35 | Versioned future work. Keep all 17 deferred, with their original owners and checks. | Requalify applicable gates for those later candidates. |

### External decisions

Use the exact original [E01–E08 wording](REMAINING_WORK.md#external-validation-and-release) and the scope strings in `SCOPES`. The owner retains each signed evidence package privately. The public record uses the commit SHA, an opaque reference and a scope followed by a lowercase 64-hex digest. The reference encodes the commit comment ID in 16 lowercase hex digits after `review-`. The unedited repository owner's comment must equal `RouterX <gate> approved <sha> <scope> <digest>`. Reject duplicates, scope substitutions, changed comments, different owners, mismatched revisions and changed candidate files. A rejection reopens the gate. The digest identifies a private package. CI cannot independently inspect its contents or replace the reviewer.

- E01 covers real signing identities, driver, installer, updater and Android distribution trust. E02 covers both Windows profiles on Windows 10 and 11, commercial gameplay and recovery. E03 covers Android hardware, operating system behavior and wireless conditions.
- E04 requires authorized domains, CA, fleet access, enrollment, rotation, capacity, failover, deployment monitoring and disaster restoration. E05 requires consenting Iranian fixed, regional and mobile ISP trials with matched direct and routed results by title, time, carrier and region, including privacy and overhead.
- E06 requires authorized provider sandbox, delayed callbacks, settlement, reversal, reconciliation and production onboarding. E07 requires independent security, privacy, third-party processing, licensing and redistribution decisions, commercial compatibility evidence, artwork rights and closed findings.
- E08 requires the final tested signed candidate, spending limits, publication and rollout decision, canary, rollback and named operations ownership. The workflow rechecks the client jobs, coverage, candidate qualification and independent inventory on that candidate. It has read access only.

### Reproduction and failure handling

On the review branch dispatch Desktop, Desktop quick UI, Windows service, Android, Transport, Gaming frame benchmark and CI coverage. Reuse Android quick UI and the register from the same push, or dispatch the missing workflows. Start the synthetic collector with clients enabled and keep the branch still while it checks each producer. It cannot grant acceptance. Keep the failed run and collect again after any replacement. The read-only register also runs on pull requests and main pushes.

For engineering acceptance, first obtain qualifying main runs. Use [skill governance](SKILL_GOVERNANCE.md) and [receipt export](SKILL_RECEIPTS.md) separately for each task. The checker uses the latest producer, matching repository, revision, workflow, attempt, runner, jobs and required steps. New rows must match current source and live output digests where artifacts are produced. Historical rows retain job and receipt checks after temporary artifacts expire. A changed product needs new candidate evidence. A failed gate leaves the prior state in effect. Retain the original criteria, prior submissions, failed tests and missing field evidence. No owner comment, register result or green collector dispatches a deployment.

## Hosted review history

The Windows [checkpoint](https://github.com/devprogrmer/RouterX/commit/2c33240c04aad8c4e17ae828a6ac2d5ce44f889c) and Android [checkpoint](https://github.com/devprogrmer/RouterX/commit/afaefe610c18f243561ce4343108a7dfaed9aea2) share the Windows and service sources. The integrated base already includes the Android picker correction and its [passing collection](https://github.com/devprogrmer/RouterX/actions/runs/52753233056). The new review branch retains the Windows evidence record intact.

The first integration at ef727f4 failed to confirm a sent message twice. The collector rejected the failed device run. The [defect record](BUGS.md) retains the reproductions and successful retests at 54e48b4 and 15c2a30. The final review added installed checks for missing account policy, tile and VPN permission boundaries, negative receipt cases and incomplete producer rejection. No fixture grants commercial approval.

### Evidence at [15c2a30](https://github.com/devprogrmer/RouterX/commit/15c2a30528eb93c5f650a343d924d89bd5ee7a93)

Elapsed seconds run from workflow start to completion. The initial wait column measures time to the first job and is included in elapsed time. The review used standard GitHub-hosted runners and disposable fixtures.

| Workflow | Initial wait | Elapsed | Evidence |
| --- | ---: | ---: | --- |
| [Acceptance register](https://github.com/devprogrmer/RouterX/actions/runs/52775508450) | 3 | 263 | 68 policy tests, 10 client acceptance tests and eight receipt tests passed. Replayed 108 existing receipts. Zero new success rows. |
| [CI coverage](https://github.com/devprogrmer/RouterX/actions/runs/52775560118) | 3 | 60 | All nine jobs passed, including the seven lifecycle checks. |
| [Desktop quick UI](https://github.com/devprogrmer/RouterX/actions/runs/52775554592) | 4 | 192 | 43 browser cases and the platform form journey. TestDesktopIdentity passed in 4.70 s. |
| [Windows service](https://github.com/devprogrmer/RouterX/actions/runs/52775538384) | 3 | 576 | Signed selection, 10 of 10 failover echoes under one origin mapping, direct exclusions and bulk updates, TCP and UDP over both address families, withdrawal and persistent revocation. |
| [Android quick UI](https://github.com/devprogrmer/RouterX/actions/runs/52775508409) | 3 | 198 | TestAndroidPlayer passed in 16.21 s. API 35, native HTTPS, actual Go handler and PostgreSQL. Rejected old password, one unpaid order, one notice acknowledged, one ticket, API and Compose replies, zero surviving sessions. |
| [Benchmark](https://github.com/devprogrmer/RouterX/actions/runs/52775549385) | 3 | 280 | One-core relay sample of 120,000 echoes. Candidate median CPU cost 20.958 microseconds per exchange. No game or carrier inference. |
| [Android](https://github.com/devprogrmer/RouterX/actions/runs/52775523486) | 222 | 1302 | All 13 jobs. 11 device tests, 32 Frame captures and 26 network views. Original local artwork survived restart and was removed. Seven migrations, three network lanes, signed APK rejection, excluded UID, process death, explicit recovery, notification cleanup and revoked consent. |
| [Transport](https://github.com/devprogrmer/RouterX/actions/runs/52775544981) | 333 | 1289 | All three jobs. Under the scheduled impairment, direct and single each delivered 56 of 80 distinct replies. Dual delivered 80 with 140 copies and zero origin duplicates. Crash cleanup 189 ms, controller recovery 1,844 ms, withdrawal 350 ms. |
| [Desktop](https://github.com/devprogrmer/RouterX/actions/runs/52775529109) | 803 | 1747 | 43 browser and 16 Rust tests. [Installed player](https://github.com/devprogrmer/RouterX/actions/runs/52775529109/job/163368393636) passed in 18.61 s over WebView2, native IPC, WinHTTP TLS and PostgreSQL. Rejected login, order notice, acknowledgement, ticket, expiry, lost logout response and confirmed logout with zero remaining sessions. |
| [Synthetic review](https://github.com/devprogrmer/RouterX/actions/runs/52775565039) | 3 | 1749 | Policy and read-only review passed. Both clients included. The main-only qualification job was skipped by design. [JSON and HTML](https://github.com/devprogrmer/RouterX/actions/runs/52775565039/artifacts/18254096235) record `acceptance=false`. |

Review artifacts include [whole installed Windows views](https://github.com/devprogrmer/RouterX/actions/runs/52775529109/artifacts/18253611613), [Android Frame](https://github.com/devprogrmer/RouterX/actions/runs/52775523486/artifacts/18253075287) and [Android network screens](https://github.com/devprogrmer/RouterX/actions/runs/52775523486/artifacts/18251982933). They have limited retention. No installer is authorized for distribution.

### Turnaround

Comparable completed runs on review/u03-regional-frame and review/frame-acceptance through 15c2a30 are below. Use the same event type as the run above. Durations include queueing and failed runs. Each sample has fewer than 20 observations, so no p95 is claimed.

| Workflow | Runs | Observed seconds, newest first |
| --- | ---: | --- |
| Android quick UI | 10 | 198, 187, 175, 222, 205, 187, 184, 167, 181, 55 |
| Desktop quick UI | 5 | 192, 151, 152, 154, 225 |
| Register | 3 | 263, 288, 291 |
| CI coverage | 10 | 60, 65, 69, 54, 87, 150, 55, 66, 62, 74 |
| Windows service | 5 | 576, 571, 539, 589, 575 |
| Benchmark | 5 | 280, 299, 334, 288, 397 |
| Desktop | 5 | 1747, 1529, 1043, 1068, 1301 |
| Android | 8 | 1302, 950, 1136, 1209, 977, 1009, 1491, 948 |
| Transport | 5 | 1289, 1062, 1157, 1224, 1066 |
| Review collection | 5 | 1749, 311, 1196, 1030, 813 |

The first actionable checks met the five-minute target on this revision. Desktop, Android and Transport missed the 15-minute integration target. Desktop waited 803 s behind [the earlier package and player jobs](https://github.com/devprogrmer/RouterX/actions/runs/52773409993), then ran a 871 s package job including 289 s for qualification and 162 s for the predecessor build, followed by a 70 s installed-player job. Android waited 222 s, then ran mobile-build for 436 s, the dual network job for 629 s and screens for 9 s. Transport waited 333 s and ran verify for 956 s, including 381 s in the lab and 253 s in Linux assembly. No checks were cancelled or deadlines reduced.

For V06 and K04, avoid queuing a second full review until the earlier one finishes. Compare subsequent timings with the samples above. Evaluate safe parallelism for assembly and the independent device lanes using identical validated build inputs. Keep the installation and migration dependencies. Hosted annotations also flag the pinned artifact download action for a Node runtime migration. Review that pin separately under dependency policy. This review collection supplies no timing claim for the 30-minute main candidate target.

## Governance and recovery

Discovery, CheckPlan and structural Verify passed for Frame-Acceptance, U02 and U03 at 15c2a30528eb93c5f650a343d924d89bd5ee7a93. These local structural results do not authorize a success receipt. See the [skill receipt requirements](SKILL_RECEIPTS.md).

The policy, U02 and U03 plans each selected 108 of 504 discovered files. The review covered the shared register, both clients and their backend and CI dependencies. The following groups describe the applied scope. Each private plan retains the individual instruction excerpts and evidence paths. No private catalog, provider credentials, local screenshots or customer data belong in the repository.

| Scope and application | Selected skills |
| --- | --- |
| **Recovery and traceability** Reconciled the Windows and Android review trees without touching the dirty main checkout. Checked definitions and callers offline against Git. Preserved parser exceptions, the prior ledger and exact counts. | graphify, routerx-graphify, routerx-autonomous-workflow, routerx-checkpoint, routerx-context-optimization, routerx-project-memory, routerx-progress-tracking, routerx-session-recovery, routerx-skill-enforcement, routerx-skill-security, git-workflow-and-versioning, planning-and-task-breakdown, incremental-implementation, constraint-driven-development |
| **Acceptance and scope** Mapped UX2 through UX4 and each project ID group to implementation, hosted evidence and external obligations. Kept G01, W01, W02, W06, X04 and the post-U07 reconciliation distinct. | routerx-architecture, architecture-decision-records, documentation-and-adrs, audit-context-building, spec-driven-development, spec-to-code-compliance, technical-writing, security-requirement-extraction, doubt-driven-development |
| **Release and workflow trust** Preserved read-only checkout, pinned Actions, hosted runner allowlist and main-only ledger replay. Bound all eight decisions to a reviewed candidate. Kept signing, SBOM, asset rights and final promotion separate. | routerx-release-engineering, routerx-secure-update, license-auditor, sbom-supply-chain, gha-security-review, github-actions-templates, ci-cd-and-automation, deployment-pipeline-design, pipeline-security, bash-defensive-patterns, secrets-management |
| **Defensive review** Reviewed the trust boundary from run and owner metadata to the ledger. Rejected replay, foreign origins, wrong attempts, altered approvals, skipped jobs and status edits. Kept private evidence off the runner. | code-review-and-quality, code-review-security, code-security, secure-code-review, security-and-hardening, security-review, sharp-edges, threat-modeling, differential-review, routerx-privacy-engineering |
| **Regression and failure reproduction** Recorded the repeated missing confirmation and rejected collector. Required a visible Send action and visible success plus database readback. Exercised every missing gate and matrix member including missing receipts. | routerx-release-regression, debugging-and-error-recovery, debugging-strategies, e2e-testing-patterns, property-based-testing, python-testing-patterns, log-analysis, test-driven-development |
| **Isolation and measurement** Traced signed slot checks and withdrawal, explicit fresh consent, unrelated traffic and failure recovery to installed and service fixtures. Isolated synthetic observations from physical driver or field claims. | routerx-cross-platform-testing, routerx-anti-cheat-compatibility, routerx-game-detection, routerx-network-leak-prevention, routerx-network-testing, routerx-benchmark-integrity, routerx-windows-driver-security, routerx-windows-networking, rust-testing |
| **Windows journey** Reviewed machine origin, native IPC, tray and recovery. Separated browser keyboard and offline captures from installed player, TLS and earlier unsupported build coverage. Left physical assistive qualification open. | tauri-app-system-tray, tauri-framework-security, tauri-ipc, tauri-security, javascript-testing-patterns, playwright-best-practices, playwright-visual-regression, web-accessibility-testing, accessibility, accessibility-compliance, accessibility-engineering, customer-journey, onboarding |
| **Player and support** Checked the native session and role, scoped unpaid order, inbox, ticket ownership and actor. The hosted Go fixture expects one API reply, one Compose reply, no diagnostics and zero sessions on logout. | routerx-payment-integrity, routerx-subscription-security, routerx-support-diagnostics, api-security, api-security-review, auth-implementation-patterns, golang-continuous-integration, golang-database, golang-security, golang-testing, postgresql-best-practices |
| **Mobile interaction** Kept state in one session, reused the managed production constructor and injected the isolated transport only from instrumentation. Drove the existing secure dialogs with Compose semantics and bounded waits. | adaptive, android-design, compose-component-design, compose-state-and-effects, compose-ui-testing-patterns, gradle-run, kotlin-api-design, kotlin-concurrency-and-flow, kotlin-control-flow, mobile-android-design, mobile-design-android, testing-setup |
| **Mobile authority** Reviewed explicit immutable tile intent, VPN and tile service permissions, foreground notification cleanup, power and data preferences. Added the unconfigured host and installed permission regression. No hardware claims. | routerx-android-battery, routerx-android-networking, android-intent-security, android-permissions-security, mobile-code-review, mobile-native |
| **Bilingual Frame** Kept the two native presentations and existing localized user text. Reviewed bilingual notification assertions, signed choices, large type, rotated and expanded screen coverage. No new artwork or translations. | routerx-gaming-ux, routerx-premium-design, routerx-persian-localization-qa, internationalization-i18n, localization-l10n |

Only the existing free hosted workflows ran builds and tests. The approved workflow excluded local execution of third-party tools, unrelated generators, additional agents, live services and paid providers. The bundled alias of Graphify was identical. The document and GUI providers did not apply to repository policy and test edits.

Offline Graphify retries still omit the four platform migrations and deploy/reverse-indexes.sql without tree_sitter_sql. PlayerPanel.kt, inventory.gradle and stage.h have partial syntax coverage. Some Kotlin methods and test calls lack index edges. Inspect the sources, SQL and test calls directly. Retry indexing when parser support is available. The shared hook exits for linked worktrees, so refresh manually and compare the indexed definitions, branch, revision and dirty files before each checkpoint.
