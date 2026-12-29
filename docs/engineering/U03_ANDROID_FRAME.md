# Android Frame · U03

U03 remains Partial. The owner authorized it before U02 reaches V. [Windows obligations](U02_FRAME_COVERAGE.md) remain open, including real-title G01 evidence, licensed populated parity and the intermittent startup investigation. Immediately after U07, reconcile both clients feature by feature against actual services, APIs and networking. Map uncovered work against J36–J43 before registering new tasks. No U04 implementation, promotion or release.

## Coverage and open evidence

| Journey | Native source and available behavior | Outstanding evidence |
|---|---|---|
| Home and session | MainActivity, RouteView and FrameShell retain per-game Android consent, Boost, disconnect, renewal, direct comparison, refresh and confirmed-play recents. | Verify real package, expiry, consent cancellation and recovery on supported handsets. A package label alone grants no permission. |
| Library and details | Android-only projection of control/registry/directory.json, launcher-visible games and signed choices. Search aliases, packages, version and region. Pin and favorite independently. Signed choices alone can reserve or start. | 89 published Android metadata rows differ from 171 private review entries. Reconcile title and app identities with the owner. No approved G01 commercial build inferred. |
| Art | Private document links, installed app banners and package icons supply optional offline images. Scene looks for package-specific, rights-cleared WebP under android-scenes in APK assets. No remote fetching. | No third-party scene packaged. Obtain publisher approval for commercial display, storage and packaging, record credit, expiry and withdrawal and test the populated state. |
| Multipath and Network | Session comparison and real relay counters, QUIC loss, RTT change and path refresh. Missing measurements stay absent. | No verified per-radio path count, simultaneous policy control or guarantee of lower game latency. |
| Account | PhoneSetup, public-key export, approval, reservation and release use existing device-bound paths. | Authenticated account and subscription self-service remains incomplete. |
| Support | Local recovery instructions, statistics and a selectable, redacted diagnostic summary. | Native ticket submission, replies and delivery state remain open. |
| Android system | Notification and battery settings, foreground stop, protected Quick Settings tile opening the activity. No automatic VPN start or battery exemption. | Exercise actual restricted OEM background behavior, denied notification permission, tile add/remove and physical handover separately. |
| Language and accessibility | Persian RTL and English LTR, signed-package identifiers, scalable text, text actions and selected tabs. System animation scale applies to Compose transitions. | Physical TalkBack traversal, extreme type sizes, keyboard focus, native Persian editorial sign-off and on-device frame timing pending. |

## Backend gap inventory

The platform already has operations that the Android client cannot invoke as a signed-in account. See [account method table](../../control/internal/platform/accounts_rpc.go), [platform actions](../../control/internal/platform/api.go), [Android service](../../android/app/src/main/java/net/routerx/mobile/GameService.kt) and [enrollment](../../android/app/src/main/java/net/routerx/mobile/Enrollment.kt).

| Boundary | Existing authority | Reconciliation required |
|---|---|---|
| Identity and plan | Platform Login, Recover, Me, Dashboard, order and checkout. Android pairing authenticates this phone. | Define native account session lifetime, recovery, current plan, expiry and device list. Do not equate phone enrollment or seat availability with payment. |
| Support and inbox | Platform ticket, follow-up, inbox and acknowledgement. OS notification only describes the local service. | Bind an authenticated native inbox and ticket history with redaction, consent, retry and deduplication. |
| Session manager | Android VpnService admits an exact approved package and permitted destinations. | U01 multi-title simulation requires a separate signed authorization and accounting contract before enabling concurrent independent sessions. Secondary destinations do not imply extra games. |
| Route policy | Existing service owns forwarding, comparison and refresh. | Reconcile path identity, freshness, user-selectable policies, overhead and recovery with native capabilities. Preserve stale and unavailable states. |
| Directory | Read-only listings and independently signed choices. | Commercial build approvals, publisher rights, withdrawal, regional availability and artwork provenance must remain separate from metadata. |

## Reproduction and safeguards

Android quick UI / compose runs on U03 review changes and compiles debug and instrumentation Kotlin, checks the directory and runs JVM tests. Full Android / mobile-build produces the APK, runs startup and instrumentation and supplies the same workflow artifact ID to frame and the three qualification lanes. Migration covers API 29–35. The independent frame job requires the expected disposable API 35 emulator, captures actual app nodes and rejects missing labels, invalid PNG signatures and incomplete counts. Existing screens still checks the exact networking capture inventory. A successful quick run cannot replace these jobs.

Font sources are [Manrope](https://github.com/google/fonts/tree/d50d12f162efc7bde4ce60f64b03949c56c9f317/ofl/manrope) and [Vazirmatn](https://github.com/google/fonts/tree/d50d12f162efc7bde4ce60f64b03949c56c9f317/ofl/vazirmatn). Original variable fonts and SIL OFL texts are packaged offline. License text trailing spaces normalized.

Offline Graphify retries leave five unchanged SQL files without a parser, and partial Kotlin extraction in Frame.kt. Review source, manifest, Compose callers and hosted results directly. Do not infer completeness from graph counts. No private catalog, pairing data or commercial assets belong in Git.

## Hosted feedback

All runs used the isolated review branch on standard hosted runners. Times are seconds from workflow creation. The first job wait includes concurrency holds. Times shown are the available U03 sample rather than a 20-run p95. The first useful quick result is the end of the compile and unit step.

| Source | Quick run | Wait | First useful | End | Result |
|---|---|---:|---:|---:|---|
| f703de7 | [52604133757](https://github.com/devprogrmer/RouterX/actions/runs/52604133757) | 3 | 58 | 62 | Pass |
| ddfe4ac | [52604695297](https://github.com/devprogrmer/RouterX/actions/runs/52604695297) | 2 | 64 | 67 | Pass |
| d94b2c8 | [52605846020](https://github.com/devprogrmer/RouterX/actions/runs/52605846020) | 3 | 77 | 82 | Pass |
| 66448fb | [52606782063](https://github.com/devprogrmer/RouterX/actions/runs/52606782063) | 2 | 49 | 54 | Pass |
| c833291 | [52607621199](https://github.com/devprogrmer/RouterX/actions/runs/52607621199) | 2 | 54 | 58 | Pass |
| 47f49b1 | [52609658122](https://github.com/devprogrmer/RouterX/actions/runs/52609658122) | 3 | 64 | 70 | Pass |

| Source | Android workflow | Wait | mobile-build end | End | Result |
|---|---|---:|---:|---:|---|
| ddfe4ac | [52604699199](https://github.com/devprogrmer/RouterX/actions/runs/52604699199) | 3 | 355 | 635 | Failed. The capture job could not locate the standalone loss label. All three network lanes missed the cleared RTT value after disconnect. Screens was skipped. |
| 66448fb | [52606784304](https://github.com/devprogrmer/RouterX/actions/runs/52606784304) | 4 | 320 | 895 | 13 jobs passed after restoring the idle reading and separating Network labels and values. 23 additional review views. |
| c833291 | [52607828159](https://github.com/devprogrmer/RouterX/actions/runs/52607828159) | 542 | 975 | 1564 | 13 jobs passed with artwork tests and 28 review captures. |
| 47f49b1 | [52609657163](https://github.com/devprogrmer/RouterX/actions/runs/52609657163) | 938 | 1303 | 1901 | All 13 jobs passed. The 30-minute complete-candidate target was missed by 101 s. The critical path after the wait was mobile-build (365 s), dual (575 s) and screens (15 s) plus scheduling. |

Six quick runs finished in 54–82 seconds with 2–3 seconds before the first job. All met the 5-minute target. Only four full U03 runs are comparable with the new capture job. The 15-minute integration target was exceeded on c833291 and 47f49b1. Manual dispatch serialization held those runs behind the previous qualification, accounting for 542 and 938 seconds before their first jobs. Do not remove protection from in-flight evidence. U03 CI follow-up should coalesce candidate dispatches after quick feedback and measure the queue separately. Pinned artifact actions produced a runtime deprecation warning. Keep any action update in a reviewed, requalified workflow change.

### Artifact identity and review limits

The [engineering build](https://github.com/devprogrmer/RouterX/actions/runs/52609657163/artifacts/18184305861) includes app-debug.apk at 36,071,916 bytes. The local APK and the [emulator job](https://github.com/devprogrmer/RouterX/actions/runs/52609657163/job/162809170253) agree on SHA-256 `932f2c73f05fab62732a882bdbf0041662520ce4cb99e0741c6c1a8ee1a04cfc`. The inputs record names 47f49b1f7b708a17855f17fad2d4b6b5e145e255. [Frame review](https://github.com/devprogrmer/RouterX/actions/runs/52609657163/artifacts/18184710413) includes 28 PNGs. Six device tests finished on the API 35 emulator. Sources remain on review/u03-android-frame.

The final Persian Library shows 8 Ball Pool with the leading numeral intact and 89 titles. The 1.5× type capture now uses a compact brand mark and N/A in English. Landscape requires vertical scrolling to reach the action. Expanded Home uses a centered column with unused space on either side. The horizontal filter strip can show a partial next filter. These captures demonstrate a working fallback, without establishing visually populated parity. A physical TalkBack traversal, OEM notification, Quick Settings and power restrictions, and real provider artwork withdrawal remain unverified. Trigger selection was observed on branch pushes, and capture failure blocked the initial full workflow. No separate hosted fault injection proved every negative trigger or missing-artifact case.

### Data boundaries

Only user-selected local documents may populate private artwork links. The picker requests local-only content and a persistent read grant. App-private preferences hold a maximum of 64 links. Removing the last link to a document releases its grant when supported. Linked file contents and paths never enter the signed-choice request. The decoder accepts JPEG, PNG and WebP up to 6 MiB and 4096 pixels per side with downsampling. Hosted tests cover bounded decoding, malformed and oversize inputs. Provider availability, provider compliance with local-only requests and end-to-end picker revocation need separate evidence. Installed banners and icons may supplement the title-only fallback. The support snapshot exposes only API level, phase, relay latency and QUIC loss for deliberate local review.

## Visual review

The approved [U01 study](https://github.com/devprogrmer/RouterX/actions/runs/52407946743) supplied FramePolish 320 and 390 views. The 390 study is a browser layout at 2× and the hosted compact Android display includes OS bars. Compare hierarchy and behavior. No pixel equivalence, physical device coverage or commercial artwork license follows from this comparison.

| Surface | U01 study | Native review |
|---|---|---|
| Home | Game scene, status, comparison and one primary action | The initial ddfe4ac screenshot repeated outlined actions. Public-key export moved to Account. The enrollment CTA is prominent until the device is configured. The withdrawn state retains an inert Boost. The game scene stays empty without real artwork. |
| Directory | Artwork grid, search, collection rail, multi-select and list | Title-only tiles replace missing images. Local package icons and user-selected document links are optional. No pre-approved groups, synthetic recommendations or invented app entitlements. |
| Session | Simulated three-title manager with policy controls | The approved fixture exercises exactly one package. The app shows observed counters, a timer and stop. J36–J43 still govern multi-title behavior. |
| Responsive text | Direction-aware docking, labels and typography | 66448fb showed a split wordmark and English region placeholder at 150% size. c833291 showed a purple selected filter and an RTL ordering problem for 8 Ball Pool. 47f49b1 sets explicit font axes, changes the compact brand treatment, isolates title direction and uses inverse paper and ink for selected filters. |
| Secondary destinations | Simulated account, policies, stats and service messages | The emulator exposes actual enrollment, permissions, local reporting and refresh settings. Measured forwarding is a separate disposable fixture. The simulation’s balance, route list and ticket inbox are not supplied by Android. |

The [26 network captures](https://github.com/devprogrmer/RouterX/actions/runs/52609657163/artifacts/18184258749) supplement the 28 Frame views. The final IPv4 sample showed 20 sent and 20 received with a 7 ms relay RTT. This is a disposable fixture, not an ISP performance claim. The active English comparison pushes Refresh path toward the lower edge on a narrow phone. Scrolling remains necessary. The IPv6 withdrawn view kept Boost disabled at large font scale.

### Skill review

CheckPlan and structural Verify passed for 166 of 504 discovered files on the tested source. The private evidence includes restricted scope equivalents. Brand and web references informed native hierarchy only. No local builds, product tests, profiling, scans, multi-agent work or release actions. The gate cannot establish that all guidance was fully implemented. No acceptance or receipt issued.

Selected skills for this scope include accessibility, accessibility-compliance, accessibility-engineering, adaptive, android-benchmark-comparison, android-cli, android-design, android-intent-security, android-jni-security, android-performance-observability, android-permissions-security, android-profiler, animate, animation-performance, animation-vocabulary, anr-audit-and-fix, art-direction, ask-emil, audit-context-building, bash-defensive-patterns, best-practices, brand, brand-identity, brand-strategy, brand-to-design-md, brandkit, break-ui, choreograph, ci-cd-and-automation, code-review-and-quality, code-review-security, code-security, code-simplification, code-simplifier, compose-animations, compose-component-design, compose-performance, compose-state-and-effects, compose-ui-testing-patterns, constraint-driven-development, copy-editing, copywriting, coverage-analysis, creative-direction, customer-journey, debugging-and-error-recovery, debugging-strategies, dependency-audit, deployment-pipeline-design, design-principles, design-system, design-system-patterns, design-taste-frontend, design-to-code, differential-review, documentation-and-adrs, doubt-driven-development, e2e-testing-patterns, edge-to-edge, emil-design-eng, extract-design-system, find-animation-opportunities, find-bugs, frontend-design, gestures, gha-security-review, git-workflow-and-versioning, github-actions-templates, gpt-taste, gradle-run, graphify, hallmark, high-end-visual-design, impeccable, improve-animations, incremental-implementation, interaction-design, internationalization-i18n, interrupt-ui, jetpack-compose-performance, kotlin-api-design, kotlin-concurrency-and-flow, kotlin-control-flow, license-auditor, localization-l10n, mobile-android-design, mobile-code-review, mobile-design-android, mobile-native, modern-python, motion-design, motion-director, onboarding, owasp-security-code-review, paywalls, performance, performance-optimization, persian-locales, persian-localization, persian-orthography, persian-translation-review, persian-writing, pipeline-security, planning-and-task-breakdown, play-policy-insights, product-design, python-testing-patterns, remove-animations, review-animations, routerx-android-battery, routerx-android-networking, routerx-anti-cheat-compatibility, routerx-architecture, routerx-autonomous-workflow, routerx-benchmark-integrity, routerx-checkpoint, routerx-context-optimization, routerx-cross-platform-testing, routerx-game-detection, routerx-gaming-ux, routerx-graphify, routerx-low-end-optimization, routerx-multipath, routerx-network-leak-prevention, routerx-network-testing, routerx-payment-integrity, routerx-persian-localization-qa, routerx-premium-design, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-release-regression, routerx-session-recovery, routerx-skill-enforcement, routerx-skill-security, routerx-smart-routing, routerx-subscription-security, routerx-support-diagnostics, rtl-design, rtl-internationalization, securability-engineering, securability-engineering-review, secure-code-review, security-and-hardening, security-best-practices, security-guidance, security-model, security-preflight, security-requirement-extraction, security-review, security-threat-model, sharp-edges, source-driven-development, spec-driven-development, spec-to-code-compliance, technical-writing, test-driven-development, threat-mitigation-mapping, threat-modeling, typography-audit, ui-research, ui-ux-pro-max, unslop, ux-writing, visual-design-foundations.
