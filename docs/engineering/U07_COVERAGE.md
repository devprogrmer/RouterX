# U07 qualification record

Partial at f09ccfe. No U07 acceptance, publication or release. Main baseline runs [register](https://github.com/devprogrmer/RouterX/actions/runs/52867898211) and [lifecycle](https://github.com/devprogrmer/RouterX/actions/runs/52867898314) apply to U06 records only.

## Private inventory inspection

| Inventory | Windows only | Android only | Both | IDs | Platform rows |
| --- | ---: | ---: | ---: | ---: | ---: |
| Corrected Frame | 2853 | 57 | 114 | 3024 | 3138 |
| U06 raw gallery | 1492 | 208 | 4 | 1704 | 1708 |

The four repeated gallery IDs each carry one distinct record per platform. Preserve both. Of 1496 Windows records, 20 have empty media lists. Of 212 Android records, 3 have empty lists. The 1685 populated lists do not establish file integrity, correct imagery or clearance.

Both private indexes contain 3024 unique IDs. Seven previously Windows-only IDs gained Android flags. Names match across revisions. The corrected catalog script contains the corrected entries. The reconciliation ledger has 2524 additions, 453 links and four held fragments. Its links table resolves one Windows alias collision in U06, leaving 1703 canonical identities before platform filtering.

| Source | Candidate records | Empty | Incompatible | Brand only |
| --- | ---: | ---: | ---: | ---: |
| Registry collector | 479 | 25 | 0 | 0 |
| Secondary collector | 591 | 9 | 0 | 6 |
| Incremental collector | 1442 | 9 | 61 | 6 |
| U06 gallery | 1624 | 23 | 61 | 0 |

All 61 incompatible gallery rows are Android media mapped to Windows-only IDs. Keep them on hold. The private compatibility ledger starts with all 3138 approved assignments. The three collectors provide metadata candidates for 1623 distinct assignments, including 591 with multiple records. Prior media covers six additional assignments. The previous media index contains 972 IDs and provenance lists 7713 rows including two brand marks. Excluding brand marks, 1481 Windows and 148 Android assignments warrant review. The remaining 1486 Windows and 23 Android assignments use text fallback. Across platforms, 1625 IDs have candidates and 1399 have none. These are metadata counts, pending file and editorial checks. Private exports retain raw choices and separate held rows. No downloads changed. E07 remains open.

## Native baseline observations

- Windows U06 installed en-dark-home and fa-dark-home show the scroll track beside caption buttons. Check the hit areas, focus order, RTL caption spacing and thumb contrast with OS preferences and scaling.
- Android U06 dark-fa-home at 320 by 640 shows tight spacing between relay and round-trip labels. Check wrapped labels, values, reading order and system navigation with larger fonts. Inspect the disabled connection control and availability explanation using TalkBack.

## Outstanding evidence

Both clients still need full screen and state inventories, keyboard and assistive interaction checks, focus restoration, mixed text and contrast review, touch and motion checks, responsive native captures in both languages and themes, comparison gallery, hosted performance and regression results, packaging, integrated runs and receipts. Preserve U01 through U06. Backend registration follows U07 verification.

Recovery skills used so far include routerx-session-recovery, routerx-skill-enforcement, routerx-graphify, routerx-checkpoint, routerx-premium-design and routerx-persian-localization-qa. Full review pending. Offline Graphify cannot parse control/internal/platform/{001,002,billing,support}.sql and deploy/reverse-indexes.sql. Inspect those sources directly if affected. No SQL changes.


## PR 12 implementation

CheckPlan passed structurally for 213 of 504. The private plan used the prior catalog selection as a starting point, full-file automated reading, hash checks and topic-based reference extraction. Manual review of applicable instructions and individual Verify evidence remains incomplete. No acceptance receipt is claimed.

- Desktop quick UI and Desktop package check visible dialog heading focus, virtualized keyboard navigation, return to the invoking tile and empty-filter recovery. Preserve idle scrollbar behavior and expose a stronger active thumb. Respect forced colors.
- Android mobile-build runs compact Persian and doubled Persian and English route checks with merged label/value semantics and non-overlapping bounds. Missing, skipped and failed cases block the engineering artifact. Large navigation labels stay visible. Library cards scale with font preferences. Expose pane changes, loading and recovery messages, contextual favorites and details actions.
- Both frame-review jobs reuse the native captures, compare every RGBA channel, enforce exact filenames, dimensions and U06 archive digests, and export a JSON report and interactive gallery. Changed pixels require visual disposition. U06 reference sources are Desktop 52864168674 (88 secondary views, eight home views and eight installed captures) and Android 52864168587 (32 emulator captures). Only public hosted fixtures are retained.
- Graphify reports partial Frame.kt Library parsing and no extracted definitions from frame.spec.ts. Inspect both directly, along with the five SQL gaps already recorded.

## Native critique and follow-up

The bf4bc56 Android capture in 52881444307 shows separated Persian rows at 320 dp. At 150% English, Multipath broke before its last letter. Use two rows below the width needed for readable labels. Require single-line text layout, 48 dp minimum targets and all five callbacks at 150%. Use instantaneous high contrast tab selection and announce account results politely without exposing recovery codes as live text. Keep identifiers LTR. Desktop quick UI checks six opaque token combinations per theme, five navigation targets and three keyboard dialog round trips in both languages. Live announcements exclude rapidly changing measurements. These tests do not establish full screen-reader compatibility.

First mobile build and native frame capture passed. API 35 migration failed looking for English in the previous APK before upgrade. A new full run is required. No claim of successful U07 qualification.
At 51c3550 Desktop quick UI 52883557341 reported minimum contrast 6.58 light and 8.34 dark across six opaque token pairs. Minimum navigation width 53 CSS pixels. Android 52883557335 flagged overflow at 150% scale. Allocate full text width and weight the long destination. Android quick 52883557344 failed the enabled assertion. Require one enabled semantics match after account work completes, with all display, enabled and API result checks retained. Both fixes need fresh evidence.

## Candidate review at 6c78cf8

GitHub merged f09ccfed2f5f0db216ab4fcbc5349adddeefd1f2 with 6c78cf8cc1f95b48e2ffa78f3af3f559e7359d5f for test revision d319ada134a82ea2b0330175296b9bb6b01c240c. All 31 PR checks passed. Desktop 52884639529 produced comparison 18297277024 and Android 52884639541 produced 18297561683. Quick UI 52884639542 and 52884639509, assurance 52884639515, lifecycle 52884639707 and register 52884639677 also passed.

[Per-capture findings](U07_VISUAL.csv) use zero-based gallery indices and paths relative to the private review gallery. Compared before and after contact sheets and hosted difference panels, with full-size inspection of enlarged Home, compact Persian Home, Persian Network and installed connected readings. Windows Frame changed 73/88, installed 5/8, WebView 8/8 and Android 32/32. No new layout failure visible at review scale. The additional 58 manual pairs have no pixel verdict. Runtime values are fixture observations. No performance inference or private media clearance.

| Qualification | Candidate evidence | Limit |
| --- | --- | --- |
| Focus and keyboard | desktop/tests/frame.spec.ts exercises keyboard activation, heading outline, dismissal, focus restoration and filter recovery. Native views show focus rings in both directions. | Browser assertions alone cannot certify Narrator or OS high contrast. |
| Contrast and motion | Six opaque foreground/background combinations per theme, 4.5 threshold. Reduced motion checks sheet animation. Native scrollbar uses muted foreground. | Other composited surfaces require separate assessment. |
| Touch and scale | RouteAccessibilityTest.kt checks enlarged destination geometry, text layout and activation. Frame.kt places Home content in a scrolling column above destinations. | Scroll reachability by assistive technology requires interaction evidence. |
| Assistive semantics | Pane titles, selected tabs, polite account results and route announcements. PlayerPanel renders the recovery code separately from its polite message. | E02 and E03 remain open for physical assistive checks. |
| Locale and states | English and Persian, both themes, compact and expanded fixtures, account, route status, library, support and offline recovery. | Human language and licensed media review remain separate. |
| Integration | PR results supersede the earlier overflow and account assertion failures. | Integrated results and receipts below. Physical gates separate. |

### Accessibility evidence boundaries

The 750 by 580 caption checks use a hosted simulated local Tauri origin and wait for fonts. They exercise Ctrl+K, check the last caption control and consent action in the viewport, and detect document overflow. The scrollbar case checks content width after interaction and restores native scrollbars in emulated forced colors. The native before and after reports show WebView changes confined to the right thumb, x742–747 at compact size and x2148–2156 in the high-density wide capture. No caption displacement was visible.

The Android route artifact reports compactPersian, enlargedDestinationsStayReadable, largeEnglish and largePersian. The destination loop checks 320 dp at 150% in English, one line, no visual overflow, at least 48 dp on each axis, selected Home and five index callbacks. This isolated test does not change selection after each click. Persian route cases verify label/value separation and ordering. The enlarged Persian gallery supplements the English tab assertions. Home uses verticalScroll inside the available body. A visible portion of a lower action at the viewport edge is not evidence of a broken control.

Manual checks outstanding include WebView2 with Narrator, Android with TalkBack, physical keyboard and IME traversal, system contrast, focus movement through every dialog, 200% zoom and text against all composited surfaces. No full WCAG, axe, device or independent language certification is claimed. Keep E02, E03 and E07 separate. U08 performance qualification remains out of scope.

### Candidate governance and integration

CheckPlan and Verify passed structurally at 6c78cf8cc1f95b48e2ffa78f3af3f559e7359d5f after restoring UTF-8 decoding for Windows PowerShell. No gate code or activation baseline changes. The private plan contains 213 selected records out of 504. The review used full-file automated reading, targeted manual reading of applicable instructions, topic-matched references, prior hashes and direct source inspection. It does not establish exhaustive manual reading of every file. Entries include applicability limits and authorized substitutes. No external model, delegated review, local test, scanner installation, production deployment or private artwork submission. No claim that every named tool ran.

Integrated main results supersede the candidate status above. Keep approval of production release separate.

### Selected skills and evidence by review area

**Recovery, scope, client boundaries and evidence**. Reviewed against HANDOVER.md, TEST_RESULTS.md and the per-capture ledger.

graphify, routerx-android-battery, routerx-android-networking, routerx-anti-cheat-compatibility, routerx-architecture, routerx-autonomous-workflow, routerx-benchmark-integrity, routerx-checkpoint, routerx-context-optimization, routerx-cross-platform-testing, routerx-game-detection, routerx-gaming-ux, routerx-graphify, routerx-latency-optimization, routerx-low-end-optimization, routerx-multipath, routerx-network-leak-prevention, routerx-network-testing, routerx-payment-integrity, routerx-persian-localization-qa, routerx-premium-design, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-release-engineering, routerx-release-regression, routerx-session-recovery, routerx-skill-enforcement, routerx-skill-security, routerx-smart-routing, routerx-subscription-security, routerx-support-diagnostics, routerx-windows-networking.

**Accessibility, platform behavior, interaction and account safety**. Reviewed against RouteAccessibilityTest.kt, PlayerPanel.kt, desktop/tests/frame.spec.ts and the qualification matrix.

accessibility, accessibility-compliance, accessibility-engineering, adaptive, android-benchmark-comparison, android-cli, android-design, android-intent-security, android-jni-security, android-performance-observability, android-permissions-security, android-profiler, animate, animation-performance, animation-vocabulary, anr-audit-and-fix, api-and-interface-design, api-security, api-security-review, architecture-decision-records, art-direction, ask-emil, audit-context-building, auth-implementation-patterns, bash-defensive-patterns.

**Visual system, regression triage and test design**. Reviewed against U07_VISUAL.csv, Frame.kt and tools/frame_review.py.

best-practices, brand, brand-identity, brand-to-design-md, break-ui, choreograph, ci-cd-and-automation, code-review-and-quality, code-review-security, code-security, code-simplification, code-simplifier, compose-animations, compose-component-design, compose-performance, compose-state-and-effects, compose-ui-testing-patterns, constraint-driven-development, copy-editing, core-web-vitals, coverage-analysis, creative-direction, debugging-and-error-recovery, debugging-strategies, dependency-audit, design-principles, design-system, design-system-patterns, design-taste-frontend, design-to-code.

**Keyboard, component state, CI and layout**. Reviewed against Directory.tsx, frame.css, Frame.kt and the Desktop and Android workflows.

differential-review, documentation-and-adrs, doubt-driven-development, e2e-testing-patterns, edge-to-edge, emil-design-eng, extract-design-system, find-animation-opportunities, find-bugs, fix-layout-shift, frontend-design, frontend-ui-engineering, gestures, gha-security-review, git-workflow-and-versioning, github-actions-templates, gpt-taste, gradle-run, hallmark, high-end-visual-design, impeccable, improve-animations, incremental-implementation, interaction-design, internationalization-i18n, interrupt-ui, javascript-testing-patterns, jetpack-compose-performance, kotlin-api-design, kotlin-concurrency-and-flow, kotlin-control-flow.

**Localization, performance limits and mobile review**. Reviewed against PlayerPanel.kt, MainActivity.kt, U07_VISUAL.csv and the limitations above.

license-auditor, localization-l10n, log-analysis, mobile-android-design, mobile-code-review, mobile-design-android, mobile-native, modern-python, motion-design, motion-director, network-performance, network-troubleshooting, owasp-security-code-review, performance, performance-optimization, performance-profiler, performance-rca, persian-locales, persian-localization, persian-orthography, persian-translation-review, persian-writing, pipeline-security, planning-and-task-breakdown, playwright-best-practices, playwright-visual-regression, product-design, property-based-testing, prototype, python-testing-patterns, r8-analyzer.

**Native boundaries and defensive review**. Reviewed against Desktop native account and library handlers, Android PlayerApi and the hosted assurance workflow.

react-state-management, remove-animations, review-animations, rtl-design, rtl-internationalization, rust-async, rust-concurrency, rust-ecosystem, rust-error-handling, rust-memory-optimization, rust-ownership, rust-performance, rust-review, rust-security, rust-testing, sbom-supply-chain, secret-serialization, secrets-management, securability-engineering, securability-engineering-review, secure-code-review, security-and-hardening, security-best-practices, security-guidance, security-model, security-preflight, security-requirement-extraction, security-review, security-threat-model, sharp-edges, skill-scanner.

**Specification, Tauri, interaction and delivery**. Reviewed against REMAINING_WORK.md, tauri.conf.json, frame.spec.ts and the native comparison reports.

graphify, source-driven-development, spec-driven-development, spec-to-code-compliance, supply-chain-risk-auditor, tauri-build, tauri-config, tauri-framework-security, tauri-ipc, tauri-security, tauri-window, technical-writing, test-driven-development, testing-setup, threat-mitigation-mapping, threat-modeling, typescript, typography-audit, ui-research, ui-ux-pro-max, unslop, using-agent-skills, ux-writing, vercel-react-best-practices, visual-design-foundations, web-accessibility-testing, web-design, web-design-guidelines, web-motion-auditor, web-quality-audit, web-security-review, webapp-testing.

## Main qualification

U07 engineering acceptance at integrated main 0f32e831a1d9d2bc4adbb22b049b6c6f499f32f6 (PR #12). All eight workflows passed, including Desktop 52891147235, Android 52891147279 and Transport 52891197151. CheckPlan and Verify passed structurally for 213/504 with three receipts. See U07_COVERAGE.md and U07_VISUAL.csv. Promotion takes effect only after hosted register validation and merge. U01 through U06 remain V. 43 engineering tasks and 8 external gates. 26 active, 17 future. Next reconcile clients, website and panels with backend contracts. Physical E02 and E03 remain open. No production release.

The integrated tree is identical to the reviewed PR head. The before and after ledger therefore retains the original PR captures, including their clocks and runtime values. Both integrated comparison jobs succeeded. No new visual baseline was substituted.

| Workflow | Run | Evidence |
| --- | --- | --- |
| Desktop | 52891147235 | Package, installed player and comparison |
| Android | 52891147279 | Build, Frame, dual, IPv4, IPv6, migrations on APIs 29 through 35, comparison and screens |
| Transport | 52891197151 | Verify, fabric comparison and native UDP dependency resolution. Dispatched once because the changed files did not trigger it |
| Desktop quick UI | 52891147154 | Keyboard and layout regression |
| Android quick UI | 52891147233 | Player regression |
| Source assurance | 52891147202 | Hosted source assurance |
| CI coverage and Windows lifecycle | 52891147236 | Workflow coverage and lifecycle |
| Acceptance register | 52891147175 | Prior register before this submission |

All three receipt exports ran Verify at the integrated revision. The evidence PR must independently replay the new rows. No private plans or gallery files are included.

PR 13 register 52959578864 rejected the new Android comparison job. Require both U07 comparison jobs at their tested revisions and preserve historical matrices and receipts. Integrated API 35 local artwork frames show transient system navigation overlap. Replay 52960842814 reached Network, Menu and Library after resize with the original APK, then timed out at reboot. Cold diagnostic 52961735125 pending. Keep U07 Partial pending validation and E02/E03 separate.

Register 52961871471 passed policy and receipt checks, then rejected historical U02/U03 producers. Restore their exact archived job names only at 69fe75e. Live submissions retain full contract checks. API 35 cold replay 52961735125 passed Network, Menu and Library after boot on the same APK. Emulator results cannot rule out OEM inset issues. Keep physical qualification open.

U07 remains Partial until inventory succeeds. Main has the conditional V register from evidence PR 13 at be99add and main register 52963859291, lifecycle 52963859277 and policy 52963859198. Effective count remains 44 engineering tasks (27 active, 17 future) plus 8 external gates pending inventory. Inventory 52963859361 failed on the Android accessibility report. Require its exact path and four named results and retain its digest outside the binary component list. Pending hosted inventory. No release.

PR 14 at 84ccd52 validated the original APK and AAB in inventory 52965610082. Independent verification failed because the kit omitted route-accessibility.json. Copy the validated bytes and cover them with KIT.SHA256. U07 remains Partial pending independent confirmation.

U07 Verified. Main 3d3cf9f passed inventory and independent comparison 52966975359, lifecycle 52966975383 and register 52966975306 attempt 2 after a GitHub API timeout. Product evidence stays bound to 0f32e83. E02 and E03 remain open. POST-U07 maps user actions to implementations and existing tasks before registering distinct gaps. No release.
