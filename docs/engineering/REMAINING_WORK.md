# RouterX 0.0.1 remaining work

Y09 integrated at b3d0631c810f609b4daa4888b7e7e0d024dcbc6d. Transport 53170674469 passed. PR 42 covers signed-in checkout continuation, cancellation and verified payment. Synthetic gateway only. CheckPlan and Verify passed structurally for 95/504. See Y09_COVERAGE.md and the sanitized receipt. 105 verified. 133 engineering tasks and 8 external gates. 133 active, 0 future.

Y08 integrated at 8d2191fae1d96b0f606227d082af27362cfb5f49. Transport 53168502149 passed. PR 40 covers expired unsent checkout replacement and recovery without redispatch. Synthetic gateway only. CheckPlan and Verify passed structurally for 46/504. See Y08_COVERAGE.md and sanitized receipt. 104 verified. 134 engineering tasks and 8 external gates. 134 active, 0 future.

Y07 integrated at 5198cbc03e2eb9df617d42037ceba5fa30209ac7. Transport 53164267331 passed. PR 39 covers owner-approved reversals, concurrent quota, uncertain dispatch and signed reconciliation. Synthetic adapters only. CheckPlan and Verify passed structurally for 90/504. See Y07_COVERAGE.md and sanitized receipt. 103 verified. 135 engineering tasks and 8 external gates. 135 active, 0 future.

Y17 integrated via PR 33 at 1019dc8b85efd3d978238acd26cf82b2e296395b. Transport 53148586937 and Source assurance 53148586945 passed. CheckPlan and Verify passed structurally for 89 of 504 entries. See Y17_COVERAGE.md and both sanitized receipts. Synthetic recipients only. 102 verified. 136 engineering tasks and 8 external gates. 136 active, 0 future.

Y06 integrated via PR 31 at 65455fd1fb434992ccd5089942da69da69fc1ab2. Transport 53113899974 verified late returns and one persisted grant under concurrency with synthetic adapters. CheckPlan and Verify passed structurally for 44 of 504 skill entries. See Y06_COVERAGE.md and the sanitized receipt. 101 verified. 137 engineering tasks and 8 external gates. 137 active, 0 future.

Y05 integrated at 0093a72b44e8ea1154ef052311653df7eae3669c. PR 24 retained 35 original checks and passed 35 again after integration. Transport 53080253168 exercises checkout with disposable PostgreSQL and synthetic adapters. No live merchant. CheckPlan and Verify passed structurally for 85 of 504 skills. See Y05_COVERAGE.md and sanitized receipts for run IDs and skill selections. 100 verified. 138 engineering tasks and 8 external gates. 138 active, 0 future.

Y04 integrated at da21a80ae3d17aa0145feb98efd11e37f3f99cbd. PR 23 integrated at d3e99dc with independent Transport 53011366238. Later full main qualification passed. The reviewed gap to 774f11fc622f7c402426414bd082a5df94e2b46b contains Y03 documentation and receipts only. No change to source, tests, workflows or Y04 requirements. No live merchant. CheckPlan and Verify passed structurally for 85 of 504 skills. See Y04_COVERAGE.md and sanitized receipts for run IDs and skill selections. 99 verified. 139 engineering tasks and 8 external gates. 139 active, 0 future.

Y03 integrated at da21a80ae3d17aa0145feb98efd11e37f3f99cbd. Phone approval completion from PR 21. Android quick UI 53073616686 covers PlayerIntegrationTest and TestAndroidPlayer. Original PR dual-stack shortfall and offline first-launch failure did not recur on integrated main. No release. CheckPlan and Verify passed structurally for 115 of 504 skills. See Y03_COVERAGE.md and sanitized receipts for run IDs and skill selections. 98 verified. 140 engineering tasks and 8 external gates. 140 active, 0 future.

ADMIN-PLAN · 141 engineering tasks and 8 external gates. 141 active, 0 future. 97 verified. J19–J35 and 36 packages move to 0.0.1. OP01–OP12 extend J52–J59 across every feature. Preserve Y work and Q01–Q12. No acceptance or release. [Panel contract](../../tasks/operator-automation.md). Hosted register and final skill verification pending at authoring.

MCP-PLAN · 141 engineering tasks and 8 external gates. 124 active, 17 future. [Q01–Q12](../../tasks/mcp-agents.md) are open from 0.0.1. Project control and the coding-to-candidate workflow are required in the first release. Preserve Y work, J19–J35 and independent approvals. No new success entries.

Y02 Android account bootstrap merged in PR 20 at 1fdc9bcfdf02f31077e789914f993e21b4e3e217. All nine main workflows passed including Android 53002846929, quick player 53002846874, Transport 53002846960 and Desktop 53002846779. CheckPlan and Verify passed structurally for 82 of 504 skills. Two receipts list skills. See Y02_COVERAGE.md for evidence and SQL parser limits. 129 engineering tasks and 8 external gates. 112 active, 17 future. 97 verified subject to hosted acceptance integration. Next Y03 PR 21. No release.

Y01 Windows player bootstrap on integrated PR #17 at 4dd2a8284d80559c0a7df32690f2293cd5c469cc after planning PR #18. 130 engineering tasks and 8 external gates. 113 active, 17 future. 96 verified subject to hosted register validation and merge. All ten main workflows passed including Desktop 52995747143, Windows 52995746928, Transport 52995747093, Android 52995746993, account 52995747043 and lifecycle 52995747075. CheckPlan and Verify structural pass for 118 of 496 skills. Three receipts list selected skills. See Y01_COVERAGE.md. Next verify integrated register then Y02. No release.

PLAN-MERGE · 131 engineering tasks and 8 external gates. 114 active, 17 future. 95 verified. [J44–J99](../../tasks/site-admin-security.md) add 8 site, 8 administration and 40 security obligations to 0.0.1. Preserve K01–K04 and Y01–Y32. The [36 later work packages](../../tasks/future-releases.md) remain under J19–J35 only. No new acceptance or release.

U07 V confirmed on 3d3cf9f by register 52966975306 attempt 2, inventory 52966975359 and lifecycle 52966975383. See [reconciliation](POST_U07.md) for the new open work after verification. 75 engineering tasks and 8 external gates. 58 active, 17 future.

U07 engineering acceptance at integrated main 0f32e831a1d9d2bc4adbb22b049b6c6f499f32f6 (PR #12). All eight workflows passed, including Desktop 52891147235, Android 52891147279 and Transport 52891197151. CheckPlan and Verify passed structurally for 213/504 with three receipts. See U07_COVERAGE.md and U07_VISUAL.csv. Promotion takes effect only after hosted register validation and merge. U01 through U06 remain V. 43 engineering tasks and 8 external gates. 26 active, 17 future. Next reconcile clients, website and panels with backend contracts. Physical E02 and E03 remain open. No production release.

U06 Engineering Verified on integrated main 34c935d947f9e057ed29538e917cf7749367b0ae (PR #10). Desktop 52864168674, Android 52864168587 and Transport 52864216724 passed. All eight main workflows passed. Owner approved the Windows phase strip and Android destination diagram. U01 through U05 remain Verified. CheckPlan and Verify passed structurally for 226 of 504 with three receipts. See U06_COVERAGE.md for limitations. 44 engineering tasks and 8 external gates. 27 active, 17 future. Hold U07, K and release. Preserve the full post-U07 client and backend reconciliation.


U06 Partial. PR 10 review/u06-frame-motion a1acbf7 from 8bcf467. Desktop 52861399566, Android 52861399440, quick UI 52861399497 and 52861399446 and PR register 52861399392 passed. See U06_COVERAGE.md. Transport review 52863769646 dispatched. CheckPlan 226/504 passed. Verify incomplete. Five unchanged SQL parser gaps require direct inspection if affected. Next reconcile visual approval, individual skill evidence and integrated main runs. Keep private art local. U01–U05 V. 45 engineering tasks (28 active, 17 future), 8 external gates. Preserve post-U07 reconciliation. No U07, K or release.


U05 Engineering Verified on integrated main 7ec27da0fa75fa2e8e27fee15b0b0e277db846ee (PR #8). Nine workflows passed. Desktop 52852720043, Android 52852720049, Transport 52852720145. Android quick UI 52852720113 passed on attempt 2 after an intermittent enabled-state assertion. See [U05 coverage](U05_COVERAGE.md). CheckPlan and Verify passed for 217 of 504 skills, with three receipts. U01–U04 remain V. 45 engineering tasks and 8 external gates. 28 active, 17 future. Hold further product work and release.

U05 Partial after d292d1e on review/u05-account, PR 8. CheckPlan 217 of 504 after review. Register 52842902409, Android 52842902404, account 52842902473 and Transport 52842902433 passed. Desktop 52842902329 packaged but installed-player used the wrong automation pattern. Android player visibility failure 52842902765 corrected at 6a1a0f9 in 52843903575. Requalify the refined layouts, session conflict and response-loss tests. No Verify or receipts. U01–U04 retain V. 46 engineering tasks (29 active, 17 future), 8 external gates. U05 only. Reconcile after U07.

U05 Partial. Backend 7474d74 run 52840221702 failed before tests due to missing embedded web assets. Fixed in 5da79aa, run 52840445100 passed TestPlayerCenter (0.23s) and TestPlayerCenterHTTPS (0.34s). CheckPlan passed 249 of 504. Native account UI pending hosted evidence. Verify, receipts, recovery, notifications and visual qualification remain open. U01–U04 retain V. 46 engineering tasks (29 active, 17 future), 8 external gates. Only U05 authorized.

U04 Engineering Verified · PR #6 merged at b13ca056134842329af1e0a034bc9f2293b84833. Desktop 52833088036, Android 52833088137 and Transport 52833088169. See [before and after coverage](U04_COVERAGE.md) and the three U04 receipts for the 206 skills selected from 504. CheckPlan and Verify passed. U01–U03 retain V. 46 engineering tasks and 8 external gates. 29 active, 17 future. Hold U05, K work and production release.

U03 engineering evidence on main 69fe75e665ea8e19c7990ef617620c6bb8672a0b. U02 register 52808892440 passed before merge 62cab8c. Android 52790907602 and Compose 52790907566, Transport 52791118437, benchmark 52790907615 and lifecycle 52790907668 passed. CheckPlan and structural Verify passed with 108 of 504 skills. See the 5 sanitized receipts for selections. Hosted register must accept the complete bundle. Release blocked on independent qualification. 47 engineering tasks and 8 external gates. 30 active, 17 future. Finish inventory PR 3 and verify main inventory before U04. Keep K work and release on hold.

U02 engineering evidence on main 69fe75e665ea8e19c7990ef617620c6bb8672a0b. Desktop 52790907585, quick 52790907570 and service 52790907511, Transport 52791118437, benchmark 52790907615 and lifecycle 52790907668 passed. CheckPlan and structural Verify passed with 108 of 504 skills. See the 6 sanitized receipts for selections. Hosted register must accept the complete bundle. Release blocked on independent qualification. 48 engineering tasks and 8 external gates. 31 active, 17 future. Verify the U02 register on main before submitting U03. Inventory repair is isolated in PR 3.

Frame acceptance review · U02 and U03 remain Partial and release blocked. At 15c2a30528eb93c5f650a343d924d89bd5ee7a93 on review/frame-acceptance all ten review workflows passed, including register 52775508450, Desktop 52775529109, Windows 52775538384, Android 52775523486, quick Android 52775508409 and review-only collection 52775565039. CheckPlan and structural Verify passed for 108/504 per task. See ACCEPTANCE_LEVELS.md for the evidence and timing. Require tested main revisions, six U02 and five U03 receipts, U02 verification before U03 and separate E01–E08 decisions. No new success rows. 49 engineering tasks and 8 external gates. 32 active, 17 future. U04, K work, main and release held.

## Client verification and release qualification

**U02** · Engineering Verified · Release blocked

**U03** · Engineering Verified · Release blocked

See [the acceptance audit](ACCEPTANCE_LEVELS.md) for the two decisions, required jobs, evidence paths and outstanding approvals. Only the engineering decision counts toward closing U02 or U03. Earlier checkpoint text is historical.

U02 and U03 remain P. Windows 88eddb7 passed Desktop 52721830935, Windows service 52721836158, CI coverage 52721841381 and register 52721846754. Android c9ad011 passed all 13 jobs in 52724350862, quick 52724335855, coverage 52724356429 and register 52724361824. At 946e815 quick 52729951292, CI coverage 52729956674 and register 52729962398 passed. Full Android 52729950684 passed all 13 jobs, 10 device tests and 54 captures. U02-NativeFrame and U03 structural gates passed on the respective product commits. See U03_ANDROID_FRAME.md for the two-client audit. 49 engineering tasks and 8 external gates. 32 active, 17 future. K01–K04 open. No U04, new acceptance, release or production change.

49 engineering tasks and 8 external gates. 32 active, 17 future. See [distribution tasks](DISTRIBUTION.md). K01–K04 remain open. Hosted mapping and register runs 52702848936 and 52702848407 passed at d817618. Older checkpoints below are historical.

U02 P. Desktop 52704155714 passed on 59b159e with package and installed-player. 41 Edge, 14 Rust, 7 whole windows, installed player cancellation, signup, rejection, login, summary, one ticket, expiry and logout under loss. Zero surviving sessions. CheckPlan and structural Verify 226/504. See U02_RECONCILIATION.md. Blocked on approved G01 build, W01/W02 isolation, authorized physical paths and licensed library evidence. No success receipt, release or U03 work. 45 engineering (28 active, 17 future), 8 external. U02 and U03 P. U04 held.

U02 P. 45 engineering tasks (28 active, 17 future) and 8 external gates. 098f04b7c92c0ebdb9d258ed8059d9e71e5855a0 passed Desktop 52583381457. 28 Edge and 8 Rust cases, installed ready 4940 ms, 96 native offline views. CheckPlan and structural Verify 191/496. See U02_FRAME_COVERAGE.md for the matrix and mandatory post-U07 audit. Earlier Loading timeout cause unproven. G01 has zero approved builds. Next require the signed real-title lifecycle and licensed populated comparison before U02 V and U03. No success receipt, release or deployment.

U02 P. 45 engineering tasks (28 active, 17 future) and 8 external gates. b67ce43a893a71e5971d74a43677101c1bdc5e90 passed Desktop 52544189064 and Windows service 52544195076. CheckPlan and structural Verify passed for 166/504. Installed recovery stop 12 ms and active stop 251 ms. Compared 56 native offline captures with 6757f1d and the approved Frame contract. See [Windows review](U02_WINDOWS_REVIEW.md). No approved G01 commercial build, installed private catalog exercise or complete design parity. No success receipt, promotion or U03.

U01 V submission on ux1/qualification at 18c96c4d2f2c98be1f6aab96e055898937935c94. 45 engineering tasks and 8 external gates. 28 active, 17 future. Owner approved Frame at 6e3da9c. Desktop 52516984074 and Android 52516984098 passed with matching receipts. Full CI 52517024418 and qualification 52520686834 passed. CheckPlan and Verify passed for 93/496. Confirm hosted register before starting U02. See U01_FRAME_MATRIX.md.

U01 · Owner approved the cinematic Frame identity, Home, Library, Session Manager, Persian RTL, English LTR, light and dark themes and shared design system at review/u01-frame 6e3da9c (review source aca8daf, run 52407946743). This supersedes earlier pending visual decisions. U01 remains P. Register 52413861878 passed. Desktop 52186517435 and Android 52186515501 are pre-Frame baselines only. Next complete the U01 skill review and CheckPlan before adding native UX1 checks. No new test, receipt or promotion. Keep U02 gated, J36–J43 separate and the full integration audit immediately after U07. 46 engineering tasks remain (29 active, 17 future) plus 8 external gates.

U01 Frame remains Partial on review/u01-frame. Tested aca8dafde118d2ec788d95d4b3389c5a3698a2dc in run 52407946743. All seven jobs passed including Library 162112535560, 228 views, 12 counter checks and 12 conflicting records per platform. U01-Isolation CheckPlan and structural Verify passed for 135/504. See U01_FRAME_MATRIX.md. Owner visual decision and eligible Desktop and Android qualification pending. No success receipt, merge, U02 or production changes. 46 engineering tasks remain (29 active, 17 future) plus 8 external gates.

U01 Frame · Partial. Source 79109560358a908cb4571e7daede5e518771b52d on review/u01-frame. Hosted run 52398024668 passed all seven jobs. Library 162079056305 passed 228 captures, 12 counter checks and simulated journeys. CheckPlan and structural Verify passed for U01-Final, 188 of 496. See U01_FRAME_MATRIX.md for the decision, U01_FRAME_SKILLS.md for constraints and U01_MULTI.md for J36–J43. Await explicit visual approval. No acceptance receipt, merge, U02, deployment or production networking change. 46 engineering tasks remain (29 active, 17 future) and 8 external gates.

U01 Frame · Partial. 08f8043ce52d10748c16e2ef4dbded3d92bf87c7, all seven jobs passed in 52391969072. Library 162058543329 covered 148 visual captures and offline mixed-session journeys. Register 52391351741 at 78f4172 passed with eight new open children J36–J43. 46 engineering tasks and 8 external gates. 29 active, 17 future. U01-Multi CheckPlan and structural Verify 186/504. See U01_FRAME_MATRIX.md, U01_MULTI.md and U01_FRAME_SKILLS.md. Owner visual approval pending. No production routing, success receipt, merge, U02 or release.


U01 Partial · J36–J43 registered for multi-entry routing. 46 engineering tasks and 8 external gates. 29 active, 17 future. See [scope and checks](U01_MULTI.md). 9a6f326 run 52389739624 exposed a hidden Library link during active simulation and a stale virtual title node. Recheck pending.

U01 Partial. Frame source 0da71bbf085bddbd7b5dfb23773553a3ee9bedc3 passed all seven jobs in 52385602957 including Library 162036898283 with 132 captures. Reviewed Home and Library across both languages and themes. Hosted CS2, Discord and Spotify retained independent choices. U01-Polish CheckPlan and structural Verify passed for 151/504. See [U01_FRAME_REVIEW.md](U01_FRAME_REVIEW.md), U01_FRAME_SCREENS.md, U01_FRAME_SYSTEM.md and U01_FRAME_SKILLS.md. Owner approval, native qualification, private image identity and rights remain open. No acceptance, receipt, routing, merge or later phase. 38 engineering tasks (21 active, 17 future), 8 external gates.

U01 Partial. Source 63d4c85e121fb6f8ca34b9c3e4f410f8e62c33c0. Frame run 52369654954 passed all seven jobs including library 161982245159. Private catalog snapshot 2841 game and 183 application review IDs including all 500 originals. Platform, OCR, identity and rights review remain provisional. 151/504 structural CheckPlan and Verify. No promotion or routing. 38 engineering tasks (21 active, 17 future), 8 external gates.

W01 W02 W06 X04 remain Partial at 99cd5ea8e6bf4c5d7528cf608c96fc83aeb1d3ed. Full CI 52186515765, candidate 52188623267 and inventory 52188625926 passed. Driver 52186626132, Windows 52186622421, Desktop 52186517435 and Android 52186515501 passed. CheckPlan and Verify passed for 45, 48, 40 and 56 of 448 respectively. See NATIVE_INVENTORY_AUDIT.md. E01 and E02 block Native acceptance. X04 requires E07 decisions, E01 signed files and E08 distribution evidence. No success receipts. Next collect protected evidence for the same candidate or investigate any recurrence. 38 engineering tasks and 8 external gates. 21 active, 17 future.

G01 Partial at 26081268b9c98726a2157ee99a20bf6742edefb6. Full CI 52165896858, candidate 52167878452, inventory 52167880906 and register 52165829443 passed. Transport 52165829348, Windows 52165829477, Desktop 52165829439 and Android 52165829388 passed. 500 references, 415 Windows, 89 Android, four shared, 504 synthetic isolation cases and zero verified commercial games. CheckPlan and Verify 124/456. See G01_COVERAGE.md for signed deltas, managed pair recovery, scoped retirement, publisher checks, measurements and private title requirements. No success receipt. 38 engineering tasks (21 active, 17 future) and 8 external gates. J15 and J16 not started.

H04 verified at fabc39d. Transport 52131507117 passed. Independent publisher, signed artifacts, staged offers, halt and recovery passed. Assurance 52131507165, baseline register 52131507137 and Android 52131507150 attempt two passed. CheckPlan and Verify 85/456, one receipt. 38 engineering tasks and 8 external gates. 21 active, 17 future. See H04_COVERAGE.md.

H01 verified at 4f53dea. Transport 52127148005 passed. Seven scoped roles, session revocation, contested credit, rollback and redacted portal export passed. Assurance 52127147852, Android 52127147892 and baseline register 52127147919 passed. CheckPlan and Verify 81/456, one receipt. 39 engineering tasks and 8 external gates. 22 active, 17 future. See H01_COVERAGE.md.

O03 verified at a4eb540. Monitoring 52123725812, assurance 52123789278 and register 52123725827 passed. Six incident tests, installed mTLS escalation, missing key isolation, persistent retry, closure rollback and bounded observer restart. CheckPlan and Verify passed for 61 of 456 entries with one receipt. 40 engineering tasks and 8 external gates. 23 active, 17 future. See O03_COVERAGE.md.

O02 verified. 7e4e59e Transport 52118815381 and monitoring 52118815416. Healthy scrape p95 386 microseconds. Burst 62 served, 1986 rejected, recovery passed. CheckPlan and Verify 65/456, two receipts. 41 engineering tasks and 8 external gates. 24 active, 17 future. See O02_COVERAGE.md.

O01 verified. 81c1a1d Transport 52115318299. Four correlated events, 518/1000 roots, 1010 ns sampled. Android, Desktop, Windows, benchmark and assurance passed. CheckPlan and Verify 70/456 with one receipt. 42 engineering tasks and 8 external gates. 25 active, 17 future. See O01_COVERAGE.md.

L01–L05 verified on hosted Ubuntu. 43 engineering tasks and 8 external gates. 26 active, 17 future. Transport 52108206507 at 521cbd3, monitoring 52104897686 at 1f34f32 and inventory 52111238577 at 0d220e7 passed. Independent CheckPlan and Verify counts were 56, 48, 52, 45 and 47 of 448. Seven receipts. E04 remains external. J15–J18 and release held.

B05 verified at e83d6a3 in Transport 52039527509. CheckPlan and Verify 84/456, one receipt. TestSupportAndRelief and portal.spec.ts covered scoped replies, diagnostics consent, closure, retries, incident approval and single credit. 48 engineering tasks and 8 external gates. 31 active, 17 future. B02 verified. J15-J18 and release held.

B04 verified at e83d6a3 in Transport 52039527509. CheckPlan and Verify 84/456, one receipt. TestBillingLifecycle and portal.spec.ts passed calendar terms, exact Toman totals, retry and promotion rules, campaign caps, reward reversal, receipts and inbox. 49 engineering tasks and 8 external gates. 32 active, 17 future. B02 verified. J15-J18 and release held.

B03 verified at d4cf3a0 in Transport 52037445437. CheckPlan and Verify 58/456, one receipt. TestGatewayContracts and TestUncertainCheckout covered six provider contracts, callback replay, exact amounts, two reversal paths and timeout isolation. E06 pending. 50 engineering tasks and 8 external gates. 33 active, 17 future. B02 verified. J15-J18 and release held.

B01 verified at 12409dc in Transport 52036116807. CheckPlan and Verify 55/456, one receipt. TestCommercialV1 covered TLS gRPC and HTTPS sessions, recovery, role and device denial, v1 migration and replay. 51 engineering tasks and 8 external gates. 34 active, 17 future. B02 verified. J15-J18 and release held.

I01–I04 verified on 7b40266. Extended Transport 52032273406, Monitoring 52030922681, Android 52030922668 and assurance 52030922667 passed. CheckPlan and Verify passed separately for 46, 36, 45 and 62 of 448 skills with four receipts. 52 engineering tasks and 8 external gates. 35 active, 17 future. J15–J18 and release remain on hold.

D05 verified at 8fb9578. Android 52022591914 passed. CheckPlan and Verify passed 103/456 with one receipt. See D05_COVERAGE.md. 56 engineering tasks and 8 external gates. 39 active, 17 future. Android D01-D05 verified. Await owner direction. J15-J18 held.

D04 verified at e8c3d1e. Android 52018346847 passed. CheckPlan and Verify passed 107/456 with one receipt. See D04_COVERAGE.md. 57 engineering tasks and 8 external gates. 40 active, 17 future. Proceed to D05. J15-J18 held.

D02 verified at 1d10f98. Android 52014618709 passed. CheckPlan and Verify passed 106/456 with one receipt. See D02_COVERAGE.md. 58 engineering tasks and 8 external gates. 41 active, 17 future. Proceed to D04 then D05. J15-J18 held.

D03 verified at f0620a6. Android 52009012716 and Transport 52006593437 passed. CheckPlan and Verify passed 101/456 with two receipts. See D03_COVERAGE.md. 59 engineering tasks and 8 external gates. 42 active, 17 future. W03, B02 and D03 verified. J15 unopened pending owner authorization.

B02 verified at e3362fe. Transport 52003718856 passed installed relay accounting and reversal. CheckPlan and Verify passed 102/456 with one receipt. See B02_COVERAGE.md. 60 engineering tasks and 8 external gates. 43 active, 17 future. Proceed to D03 only. J15 unopened.

J14 AUTO3 verified at 4012971. Transport 51994201918 passed 51 Rust tests including matched_choices and independent_gates. CheckPlan and Verify passed for 85/456 with one receipt. See J14_COVERAGE.md. 61 engineering tasks and 8 external gates. 44 active, 17 future. J15 unopened. W03 verified, B02 and D03 partial.

J13 AUTO2 verified at 44461fe. Transport 51982965308 passed with 12 simultaneous connects sharing one trial and 13 independent client echoes including reuse. Android 51982965281 and baseline register 51982965328 passed. CheckPlan and Verify passed for 109/456 entries with one Transport receipt. See J13_COVERAGE.md. 62 engineering tasks and 8 external gates. 45 active, 17 future. R01 and T04 satisfy J14 prerequisites. J14 unopened.

T04 verified at eaa2a8a. Transport 51975926805, Windows 51975926662, Android 51975926826 and benchmark 51975926744 passed on one revision. CheckPlan and Verify passed for 103/456 entries with four receipts. See T04_COVERAGE.md. 63 engineering tasks and 8 external gates. 46 active, 17 future. F02 and T04 satisfy J13 prerequisites. J13 unopened.

J12 AUTO1 verified at aab3ae8. Windows 51969403724 and Android 51969403681 passed together. Desktop 51969403623 passed installed booking and release. CheckPlan and Verify passed for 119/448 entries with two receipts. See J12_COVERAGE.md. 64 engineering tasks and 8 external gates. 47 active, 17 future. J13 unopened. F02 verified, T04 partial. D02 separate.

D01 verified at 66f8edc. Android 51960934665 and Transport 51960934669 passed. Assurance 51960934654 cleared the earlier dependency failure. CheckPlan and Verify passed for 106/456 entries with two receipts. See D01_COVERAGE.md. 65 engineering tasks and 8 external gates. 48 active, 17 future. W03 and D01 satisfy the J12 prerequisites. J12 unopened. E03 remains external.

J11 PAIR8 verified at 135635d. Transport 51955788097 and WireGuard 51955788023 passed. All 43 cleanup checks passed. Both seeds returned 120/128 single and 128/128 with one retry. CheckPlan and Verify passed for 96/456 with two receipts. See J11_COVERAGE.md. 66 engineering tasks and 8 external gates. 49 active, 17 future. AUTO1 awaits D01 and authorization. J12 untouched.

J10 PAIR7 verified at 96063a9 in Transport 51950880690, job 160622382602. All 12 cases passed. Delivery resumed in 7.584 and 7.680 ms. Recovery took 2122.685 ms. 29/30 inputs delivered, one deliberately sent to the closed primary. All 46 pair endpoints closed. CheckPlan and Verify passed for 84/456 with one receipt. See J10_COVERAGE.md. 67 engineering tasks and 8 external gates. 50 active, 17 future. J11 untouched.

J09 PAIR6 verified on 7d10620 in Transport 51946396638. All 20 hosted cases passed. All 14 candidate endpoints closed. CheckPlan and Verify passed for 76 of 448 skills. One sanitized receipt. 68 engineering tasks and 8 external gates. 51 active, 17 future. See J09_COVERAGE.md. J10 untouched.

H02 and H03 verified, then J08 PAIR5 verified for hosted operator workflows at 8e8e19b. Transport 51937179974 passed. CheckPlan and Verify passed for 141 of 456 entries per task. Three sanitized receipts. 69 engineering tasks and 8 external gates. 52 active, 17 future. See H02_COVERAGE.md, H03_COVERAGE.md and J08_COVERAGE.md. Hosted fixtures only. No J09 or release action.

J07 PAIR4 verified at 9b4f87d. Transport 51931109503 passed. CheckPlan and Verify passed for 85 of 456 skills with one receipt. 72 engineering tasks and 8 external gates. 55 active, 17 future. See [J07 coverage](J07_COVERAGE.md). J08 awaits authorization and H02/H03 acceptance.

J06 PAIR3 verified at 638d530. Transport 51927507407 and WireGuard 51927507326 passed. CheckPlan and Verify passed for 89 of 456 skills with two receipts. 73 engineering tasks and 8 external gates. 56 active, 17 future. See [J06 coverage](J06_COVERAGE.md). J07 awaits authorization.

J05 PAIR2 verified at 4f8c3bf. Transport 51923327650 passed live loopback mTLS, isolated enrollment, generation, replay, resource and cleanup checks. CheckPlan and Verify passed for 75 of 456 skills with one receipt. See [J05 coverage](J05_COVERAGE.md). 74 engineering tasks and 8 external gates. 57 active, 17 future. J06 PAIR3 awaits authorization.

P02 rehearsal passed at 64171da, work-register 51920112686. CheckPlan and Verify passed for 58 of 456 skills. See [P02 coverage](P02_COVERAGE.md). 75 engineering tasks and 8 external gates. 58 active, 17 future. Next J05 PAIR2 on authorization. J05 and Z01 untouched.

V06 verified at 68bfb21. Qualification 51828863657 passed 12 workflows, 15 producer jobs and five candidate jobs after incomplete control 51825785706 failed as expected. CheckPlan and Verify passed for 41/456 with one receipt. See V06_COVERAGE.md for retained reports, all producer IDs and limitations. 75 engineering tasks and 8 external gates. 58 active, 17 future. Next register item Z01, not started. J18 remains separate.

V05 verified at 6025217. Benchmark 51806382479 passed both pins after the 51805680058 historical failure. Transport 51806382661, Windows 51806382445, Desktop 51806382489 and Android 51806382546 passed. CheckPlan and Verify passed for 87/456 with five receipts. See V05_COVERAGE.md for all attempts and measurements. Physical energy and ISP evidence remain external. 76 engineering tasks and 8 external gates. 59 active, 17 future. V06 excluded.

V04 verified at 1e655f7. Transport 51801896808 passed 240 decisions and ten TLS cases. Desktop 51799015881 and Android 51799019990 at 404804e passed with unchanged inputs. Visual 51803269123 compared 46 pairs against temporary engineering references. All 44 changed pairs reviewed. CheckPlan and Verify passed for 58/456 with three receipts. See V04_COVERAGE.md. U07 and M6D remain open. 77 engineering tasks and 8 external gates. 60 active, 17 future. V05 excluded.

V03 verified at f10d41f for Windows 51794554149 and Desktop 51794554171. Transport 51789562013, Android 51789562061 and driver 51789561903 at b5fcb9d cover the unchanged fixtures. CheckPlan and Verify passed for 85/456. Four skill receipts. See V03_COVERAGE.md for all seven boundaries, SCM regression and benchmark attempts. 78 engineering tasks and 8 external gates. 61 active, 17 future. V04 not started.

V02 verified at 089a3e1. Transport 51766221717 job 160032689536 and assurance 51766221763 passed. 609/609 logical replies with 166 fallback retries, 2104.5 ms primary recovery, six overlays withdrawn and seven namespaces removed. CheckPlan and Verify passed for 75 of 456 skills. See V02_COVERAGE.md and the transport receipt. 79 engineering tasks and 8 external gates. 62 active, 17 future. V03 not started per owner instruction.

V01 verified at 5a7757b. Transport 51763062917 job 160022557759 passed. Seed 22017 delivered 56/80 direct, 56/80 single and 80/80 dual. Asymmetric IPv6 delivered 32/32. CheckPlan and Verify passed for 66 of 456 skills. See V01_COVERAGE.md and the transport receipt. 80 engineering tasks and 8 external gates. 63 active, 17 future. Next qualification item V02. J11 remains open and X04 awaits independent review.

X05 verified at 9fa856d. Assurance 51757411137, Transport 51757411213 and Android 51757411105 passed. Live withdrawal, retired key rejection, signed revision 41 and 32/32 recovered replies. CheckPlan and Verify passed for 80 of 456 skills. See X05_COVERAGE.md and the assurance receipt. 81 engineering tasks and 8 external gates. 64 active, 17 future. Next qualification item V01. X04 remains on independent review hold.

X03 verified at 5d0d97c. Assurance 51695461223, Transport 51695461246 and Windows service 51695461280 passed. Auto keeps admitted TLS sessions through QUIC recovery. CheckPlan and Verify passed for 68 of 456 skills. See X03_COVERAGE.md and the assurance receipt. 82 engineering tasks and 8 external gates. 65 active, 17 future. X05 excluded.

X01 and X02 verified at d4e1def. SEC-2 resolved. Assurance 51668787544 passed both the full graph and Windows target. Desktop 51668787578, Android 51668787476, Windows 51668948751, driver 51668953598 and Transport 51672103187 passed. Inventory 51672163951 passed after 51668787457 rejected missing Linux packaging. CheckPlan and Verify passed for 55 and 67 skills respectively. Separate receipts in skill-evidence. See X01_COVERAGE.md and X02_COVERAGE.md. 83 engineering tasks and 8 external gates. 66 active, 17 future. Next X04 independent review of 26 holds across 403 delivery inputs. No X03 or X05 started.

X02 partial. Windows 51662680182, Desktop 51662680263, Android 51662680180 and register 51662680141 passed at bae81e3. At f3aad0a register 51663417017 passed and assurance 51663417009 passed history and Windows target checks but failed SEC-2. CheckPlan and Verify passed for 52 skills. No success receipt. See X02_COVERAGE.md. 85 engineering tasks remain (68 active, 17 future) and 8 external gates. Next X01 for SEC-2. X04 remains on review hold.

X04 partial on main at 70cb0c5. Inventory 51656159075 and register 51656159025 passed. All 406 delivery inputs have text across 13 profiles. 25 require specific review. CheckPlan and Verify passed for 51 skills. No success receipt. See [coverage](X04_COVERAGE.md) and [commercial review](X04_COMMERCIAL_REVIEW.md). E07 independent review, E01 signed files and E08 release approval pending. SEC-2 open. 85 engineering tasks and 8 external gates remain (68 active, 17 future).

X02 partial at 793ada6. Windows 51612956861, driver 51612956998, Android 51612956888 and register 51612957001 passed. Desktop 51612956897 passed on unchanged retry after a WebView2 timeout. Assurance 51612956805 failed SEC-2. CheckPlan and Verify passed for 49 selected skills. See [X02 coverage](X02_COVERAGE.md). No success receipt. 85 engineering tasks remain (68 active, 17 future) and 8 external gates. Next X04 under PLAN-DRIVER section 4.

2026-12-24 · W06 Native partial. Desktop 51606918452 passed at 7d5e09f, driver 51604253518 passed at ba6116f and register 51606918363 passed on retry. CheckPlan and Verify passed for 37 skills. 85 engineering tasks remain (68 active, 17 future) and 8 external gates. [W06 coverage](W06_COVERAGE.md) distinguishes actual NSIS recovery and simulated driver transitions. E01, E02, P02 and SEC-2 remain open. Next X02.

2026-12-24 · W02 Native partial. Driver 51544211985 at 4b388c0 verified all five BFE conditions. Windows 51544674984 and Desktop 51544675004 passed at fce42df. 85 engineering tasks remain (68 active, 17 future) and 8 external gates. [W02 coverage](W02_COVERAGE.md) records remaining physical qualification, signing and the P02 closure lock.

2026-12-24 · W01 Native partial at 711d3c9. Driver 51538122275, Windows 51538122316, Desktop 51538122367 and register 51538122368 passed. 85 engineering tasks remain (68 active, 17 future) and 8 external gates. [W01 checklist](W01_CHECKLIST.md) covers the remaining P02, E01 and E02 prerequisites. Source assurance 51538122323 remains red on Desktop dependencies.

2026-12-24 · W01 Native partial at 2791e03. Driver 51531881502 confirmed rollback after a child exited between staging and commit and on a mismatched live handle. Four TCP/UDP redirect filters across IPv4 and IPv6, both callouts and the sublayer disappeared, IDs cleared and the same engine accepted a new transaction. Windows 51531881488, Desktop 51531881482 and register 51531881428 passed. 85 engineering tasks remain (68 active, 17 future) and 8 external gates. No live kernel qualification. Source assurance 51531881471 remains red on Desktop dependencies.

2026-12-24 · W01 Native partial at 7c14188. Windows 51525766237 rejected a different live process with the same signed image and the original handle after exit. All four gates remained until refusal, then BFE dropped from 32 filters and four sublayers to zero. A live retry reopened four listeners. Driver 51525766292 and register 51525766303 passed. 85 engineering tasks remain (68 active, 17 future) and 8 external gates. Desktop 51525766258 passed on retry after MSI 1921. Source assurance 51525766416 remains red on Desktop dependencies. No kernel qualification.

2026-12-24 · W01 Native partial at a133522. Windows 51522355869 rejected a valid signed replacement and a truncated route after four binds, before staging. BFE returned from 32 filters and four sublayers to zero each time. Restoring the original allowed all four listeners to reopen. Desktop 51522355843 and register 51522355839 passed. 85 engineering tasks remain (68 active, 17 future) and 8 external gates. No live kernel qualification. Source assurance 51522355871 remains red on Desktop dependencies.

2026-12-24 · J04 PAIR1 verified at 8f3ab72. [Transport 50928423225](https://github.com/devprogrmer/RouterX/actions/runs/50928423225/job/157214334300) passed legacy wire compatibility, ordered peer roles, workload constraints and downgrade refusal. Matching permits preflight only. No link activation or qualification. 85 engineering tasks and 8 external gates remain (68 active, 17 future).

2026-12-21 · W04 engineering verified at 5cd35e5 under [WIN4](../../tasks/todo.md). [Desktop](https://github.com/devprogrmer/RouterX/actions/runs/50833693321/job/156887242863) exercised access loss, process crash, active shutdown, repair, simulated reboot and removal. Both RouterX processes exited. A fresh service discarded five stale reports and replaced discovery and route with idle and inactive before desktop relaunch. [Windows](https://github.com/devprogrmer/RouterX/actions/runs/50833693198/job/156887239974) recovered from synthetic suspend, required consent and echoed five new packets. Filters cleared and route, DNS and adapter snapshots matched. Physical reboot, sleep, logon and anti-cheat remain untested. 86 engineering tasks and 8 external gates. 69 active, 17 future.

2026-12-21 · J03 verified at e039493. [Desktop](https://github.com/devprogrmer/RouterX/actions/runs/50829510392/job/156872787143) checked all nine NSIS entries, installed hashes, the automatic user-mode service, modules, driver registrations and driver store through clean install, rollback, upgrade, repair and removal. W06, signing and the future driver remain separate. 87 engineering tasks and 8 external gates. 70 active, 17 future.

2026-12-21 · W05 engineering verified at 1031538. [Desktop](https://github.com/devprogrmer/RouterX/actions/runs/50823124344/job/156850586676) exercised native tray commands through synthetic notifications, persisted opt-in across relaunch, opted out and kept the same automatic service. [Windows](https://github.com/devprogrmer/RouterX/actions/runs/50823434196/job/156851687686) discarded queued commands on session retirement and required fresh consent. W04 passed live shutdown, crash, cold service start, simulated suspend and resume, repair and removal. Actual reboot remains open. Physical logon and sleep remain E02. 88 engineering tasks and 8 external gates. 71 active, 17 future.

2026-12-21 · [Desktop 7dc38b1](https://github.com/devprogrmer/RouterX/actions/runs/50818448550/job/156834445946) passed. Uninstall deleted the exact startup command and preserved a different command after reinstall. Routes, DNS and adapters matched the baseline. W04 and W05 remain partial. 89 engineering tasks and 8 external gates. 72 active, 17 future.

2026-12-21 · W04 and W05 partial. [Desktop 6e3ca95](https://github.com/devprogrmer/RouterX/actions/runs/50804687299/job/156787327377) cleared stale reports on cold SCM start, rotated consent for the same running game and kept desktop startup off while the service remained automatic. Windows reboot and interactive sign-in remain open. 89 engineering tasks and 8 external gates. 72 active, 17 future.

2026-12-21 · W03 engineering verified at a26bb6e. [Windows](https://github.com/devprogrmer/RouterX/actions/runs/50794245592/job/156751927039) rejected stale approval and disconnect across key replacement. [Desktop](https://github.com/devprogrmer/RouterX/actions/runs/50794245363/job/156751927265) booked, renewed and released the seat. W04 partial. Synthetic suspend released the UDP listener and resume required fresh consent. 89 engineering tasks and 8 external gates. 72 active, 17 future.

2026-12-21 · W03 partial at fd3ed21. [Windows](https://github.com/devprogrmer/RouterX/actions/runs/50787688301/job/156729816627) rejected the old grant after software CNG key replacement. The same game echoed UDP under a reissued grant after fresh consent and disconnected. 90 engineering tasks remain (73 active, 17 future) and 8 external gates. Next check delayed approval and disconnect from before key replacement against the reissued route. Physical TPM, interactive logon and SEC-2 remain open.

2026-12-21 · W03 partial at a07d8cc. [Windows](https://github.com/devprogrmer/RouterX/actions/runs/50783773280/job/156716532198) confirmed unread approval and disconnect on the retiring pipe in separate renewal runs. Each closed without acknowledgment. Fresh consent, UDP echoes and release passed. 90 engineering tasks remain (73 active, 17 future) and 8 external gates. Next check same-game recovery with a reissued grant and fresh consent after device key replacement. Interactive logon, physical TPM and SEC-2 remain open.

2026-12-21 · W03 partial at df74d49. [Installed Windows](https://github.com/devprogrmer/RouterX/actions/runs/50780273840/job/156704588694) rotated consent during renewal on a synthetic session notification. The new pipe rejected stale approval and disconnect. Fresh traffic survived an unrelated notification. 90 engineering tasks remain (73 active, 17 future) and 8 external gates. Next test commands already queued on the retiring pipe during renewal. Interactive logon, physical TPM and SEC-2 remain open.

2026-12-21 · W03 partial at 726c6cf. [Windows](https://github.com/devprogrmer/RouterX/actions/runs/50775994312/job/156690141902) released the late renewal once without reopening the endpoint or rebooking. [Transport](https://github.com/devprogrmer/RouterX/actions/runs/50775994265/job/156690141897) counted one live seat on renewal and zero after release and replay. 90 engineering tasks remain (73 active, 17 future) and 8 external gates. Next check session replacement during renewal and isolation of the new consent channel. Physical TPM, interactive logon and SEC-2 remain open.

2026-12-21 · W03 partial at c6e63aa. [Transport](https://github.com/devprogrmer/RouterX/actions/runs/50772012476/job/156676782323) exercised grant withdrawal and stale requests with a valid device. [Windows](https://github.com/devprogrmer/RouterX/actions/runs/50772012579/job/156676781969) closed the listener before expiry and echoed under fresh consent. 90 engineering tasks remain (73 active, 17 future) and 8 external gates. Next deliver a late renewal after disconnect and check for a reopened endpoint or extra seat. Physical TPM, interactive logon and SEC-2 remain open.

2026-12-21 · W03 partial. [Windows e9c10fe](https://github.com/devprogrmer/RouterX/actions/runs/50766491594/job/156658383434) rejected delayed approval and disconnect after same-game profile recovery. Fresh commands worked. CheckPlan and Verify passed (23/455). 90 engineering tasks remain (73 active, 17 future) and 8 external gates. Physical TPM, interactive logon and SEC-2 remain open. Next withdraw only the active grant with a valid device, check installed teardown and replay denial, then book again.

2026-12-21 · W03 partial. [Windows 634d014](https://github.com/devprogrmer/RouterX/actions/runs/50762947872/job/156646599770) withdrew live consent on software CNG key replacement and rejected the previous grant after re-enrollment. 90 engineering tasks (73 active, 17 future) and 8 external gates remain. Next exercise delayed IPC approval and disconnect during rebinding. Physical TPM, interactive session changes and SEC-2 remain open.

See [versioned acceptance](#versioned-acceptance--p02) for combined counts. The following table and headline cover only the original 99 IDs. [P02 at e21256f](https://github.com/devprogrmer/RouterX/actions/runs/50703007722/job/156455995064) passed hosted rollback and reconciliation in tools/test_work_migration.py and tools/work_register.py. No product acceptance implied.

[Assessment and evidence](ASSESSMENT.md) · [Directive register](DIRECTIVE_MATRIX.md) · [Historical tasks](TASKS.md)

M01 passed [two-ingress verification](https://github.com/devprogrmer/RouterX/actions/runs/50371281202/job/155398563795) on a hosted Linux runner. Physical ISP diversity remains an external gate.

W06 remains partial. On 2026-12-20, [Desktop at 787b2c2](https://github.com/devprogrmer/RouterX/actions/runs/50672628190/job/156359948224) restored both predecessor images across three rollback cycles and passed upgrade, repair and installed controls. Signing and the remaining W06 criteria are still open.

W02 remains partial. On 2026-12-20, [Windows WFP at 84596df](https://github.com/devprogrmer/RouterX/actions/runs/50674115347/job/156364629775) verified same-logon image isolation, LocalService denial and restoration after owner exit for IPv4 and IPv6. Signed kernel interception and simultaneous interactive logons remain open.

On 2026-12-21, [Windows service at 3067268](https://github.com/devprogrmer/RouterX/actions/runs/50675091881) passed 15 tests including stalled TCP after partial writes and revoked replies on reused UDP ports. Installed checks confirmed that both families refused interception without the driver. [Desktop qualification](https://github.com/devprogrmer/RouterX/actions/runs/50675091843) also passed.

W03 remains partial. On 2026-12-21, [Windows service at a6e73ff](https://github.com/devprogrmer/RouterX/actions/runs/50676653769) tested simulated session changes and [the native fixture](https://github.com/devprogrmer/RouterX/actions/runs/50676653784) exercised queued, stale and fresh consent on real named pipes. At [72148ee](https://github.com/devprogrmer/RouterX/commit/72148ee8ebb46e310a8f05a56f1f4f543b8237cf), [Windows service](https://github.com/devprogrmer/RouterX/actions/runs/50690860777) verified software CNG enrollment and local revocation across restart with a valid game grant. [Desktop](https://github.com/devprogrmer/RouterX/actions/runs/50690860924) verified installed selection and reauthorization after recovery. [Installed booking at d1ebbb1](https://github.com/devprogrmer/RouterX/actions/runs/50695551830) passed capped renewal, extension and release. [Transport at 0da95e5](https://github.com/devprogrmer/RouterX/actions/runs/50696037216) checked separate player and relay identities and grant withdrawal. [Live platform revocation at 610cca4](https://github.com/devprogrmer/RouterX/actions/runs/50697362254) denied renewal and relay access immediately after both had succeeded. Physical TPM and interactive session changes remain open.

**Development active.** These acceptance packages retain the original milestone IDs. V means verified with an entry in the evidence ledger. Each numbered row is counted once. P means a partial implementation or outstanding qualification. N means no implementation was located for the specific missing deliverable. E means an external validation or approval. Nested checks within a row are its acceptance criteria. Closing a row requires the stated outcomes, applicable tests and a dated revision with evidence.

References below identify related ledger entries and runners for existing work. They do not certify any open row. Ranges refer to existing entries only. The roadmap phases show prerequisites in [ROADMAP.md](../../ROADMAP.md). Repeated requirements share these IDs.

| Component | Phase and milestone | P | N | E | Remaining |
|---|---|---:|---:|---:|---:|
| [Planning and governance](#a) | 1–3 · M0 | 0 | 0 | 0 | 0 |
| [Core networking](#c) | 4 · M1A | 0 | 0 | 0 | 0 |
| [Transport selection](#t) | 4–5 · M1A/B | 0 | 0 | 0 | 0 |
| [Fabric and orchestration](#f) | 6 · M5F | 0 | 0 | 0 | 0 |
| [Adaptive Multipath](#m) | 7 · M3A | 0 | 0 | 0 | 0 |
| [MatchShield](#s) | 7 · M3A | 0 | 0 | 0 | 0 |
| [Routing and ISP intelligence](#r) | 8 · M3B | 0 | 0 | 0 | 0 |
| [Gaming-only policy](#g) | 9–10 · M2/M4 | 1 | 0 | 0 | 1 |
| [Windows](#w) | 9 · M2 | 3 | 0 | 0 | 3 |
| [Android](#d) | 10 · M4 | 0 | 0 | 0 | 0 |
| [Commercial backend and control plane](#b) | 11 · M5C | 0 | 0 | 0 | 0 |
| [AI Controller](#i) | 12 · M5AI | 0 | 0 | 0 | 0 |
| [Premium experience](#u) | 13 · M6D | 1 | 0 | 0 | 1 |
| [Admin and commercial web](#h) | 14 · M6W | 1 | 0 | 0 | 1 |
| [Native deployment](#l) | 15 · M6I | 0 | 0 | 0 | 0 |
| [Observability](#o) | 15–16 · M6O | 0 | 0 | 0 | 0 |
| [Security and supply chain](#x) | 16 · M6S | 1 | 0 | 0 | 1 |
| [Lab, CI and performance](#v) | 5, 16 · M1B/M6Q | 0 | 0 | 0 | 0 |
| [Release engineering](#z) | 16 · M7 | 3 | 0 | 0 | 3 |
| [External validation and release](#e) | After relevant engineering gates | 0 | 0 | 8 | 8 |
| **Total** | | **10** | **0** | **8** | **18** |

**Engineering requires 10 packages. Production requires those 10 plus 8 external gates.** An approval can be sought earlier if needed. Remediation found by future tests cannot be counted in advance.

<a id="a"></a>

## Planning and governance

Directive §§1–7, 28–30, 32–34 · 1–3 · M0 · M0-001, CP-2 · K H

| ID | State | Deliverable and acceptance |
|---|---|---|
| A01 | V | Resolve plan drift. Version the product architecture, API and data contracts, trust diagrams, threat model, platform boundaries and ADRs against the shipped stack. Record dependencies, owner, risks, rollback and tests per feature. |
| A02 | V | Maintain complete traceability from this register through task IDs, acceptance tests, build revisions, failures and external evidence. Reconcile old summary states after each increment. |
| A03 | V | Benchmark and document conditional architecture choices, including Redis, ClickHouse and Terraform. Record measured need, operating cost, license and adopt or defer decisions. Keep PostgreSQL and native deployment viable without them. |
| A04 | V | Align platform and dependency support matrices, reproducible toolchain versions and upgrade policies across all targets, including Gradle and SDK compatibility. |

<a id="c"></a>

## Core networking

Directive §§7–9, 22, 27 · 4 · M1A · M1A-01…04, M1B-01 · L W A

| ID | State | Deliverable and acceptance |
|---|---|---|
| C01 | V | Apply per-flow classification, direct bypass and single or multi-hop routing consistently on both clients. Test the same approved endpoint with competing unapproved traffic and verify cleanup. |
| C02 | V | Implement dynamic path MTU discovery, black-hole recovery and appropriate TCP MSS handling across encapsulations. Prove size changes and IPv6 minimum handling without leakage. |
| C03 | V | Complete NAT traversal, rebinding and adaptive keepalives. Exercise mapping expiry, address and interface changes and platform sleep while respecting grant deadlines. |
| C04 | V | Tune queue bounds, backpressure, pacing, congestion response and fairness across concurrent flows. Verify overload rejection, bounded memory and starvation recovery. |
| C05 | V | Complete live session key renewal and replay fencing across restart and expiry. Verify both directions, half-close, abrupt disconnect and abandoned flow cleanup. |

<a id="t"></a>

## Transport selection

Directive §§8–10, 13 · 4–5 · M1A/B · M1A-04a/b, M2-24 · L W

| ID | State | Deliverable and acceptance |
|---|---|---|
| T01 | V | Unify WireGuard, QUIC DATAGRAM, adaptive datagrams and TCP relay or TLS paths behind versioned eligibility, capability and failure contracts. Test mixed peer versions, downgrade refusal and operational counters. |
| T02 | V | Integrate a maintained authenticated native UDP adapter independent of QUIC. Prove trust, replay, payload bounds, NAT and interoperability against the approved security model. |
| T03 | V | Extend WireGuard beyond one IPv4 peer per isolated link where eligible. Verify IPv6, roaming, rekey, firewall isolation and interoperability under churn. |
| T04 | V | Implement client selection and fallback across eligible transports using measured quality, resource budgets, game requirements and peer capabilities. Test UDP blockage, recovery and active-session safety. |
| T05 | V | Evaluate MASQUE CONNECT-UDP, conditional CONNECT-IP, trusted GRE and IP-in-IP and other credible alternatives. Record isolation, compatibility, overhead and failure comparisons before adoption. |

<a id="f"></a>

## Fabric and orchestration

Directive §§10, 20–21 · 6 · M5F · M5F-01…07, M5-19…25 · L M

| ID | State | Deliverable and acceptance |
|---|---|---|
| F01 | V | Close the BackPack and EZTunnel comparison with license-reviewed conceptual baselines and reproducible setup, throughput and convergence results. No external code imports. |
| F02 | V | Automate discovery, capability advertisement and authenticated role assignment from enrolled identities. Demonstrate new nodes join without hand-editing every peer. |
| F03 | V | Generate, validate, authorize, sign and distribute topology changes automatically. Prove fresh generation allocation, bounded retries, rollback, loop and split-brain rejection under partitions. |
| F04 | V | Establish multiple simultaneous independent inter-node links with protocol negotiation across regions and multiple ingress and egress nodes. Verify capacity, tenant and route isolation. |
| F05 | V | Use live health, load and capacity for scheduling. Prove automated quarantine, maintenance drain, session-safe removal, restoration and drift repair during churn. |
| F06 | V | Complete identity renewal, immediate revocation, authority rotation and compromise recovery. Prove revoked nodes lose existing as well as future access within a documented bound. |
| F07 | V | Implement controlled fleet update waves with health pauses, rollback and auditable operator recovery. Verify interrupted critical stages without duplicate ownership. |

<a id="m"></a>

## Adaptive Multipath

Directive §§8, 11 · 7 · M3A · M3A-01…04, M2-22 · L W B

| ID | State | Deliverable and acceptance |
|---|---|---|
| M01 | V | Extend two-leg delivery to verified independent sockets and ingress paths per flow. Prove active-active and active-passive modes, safe removal, rejoin and correlated failure handling. |
| M02 | V | Adapt weights and repair rates to jitter, burst loss, spikes, capacity, congestion, history, relay load and traffic class. Quantify duplication and FEC overhead per mode under pressure. |
| M03 | V | Add bounded late packet ordering and repair deadlines to replay and deduplication handling. Test sequence edges, multiple losses and late or duplicate repair without extra game deliveries. |
| M04 | V | Expose and exercise lowest-latency, maximum-stability, competitive, balanced, low-data and automatic policies. Verify explicit bandwidth ceilings and compare each against single-path delivery. |

<a id="s"></a>

## MatchShield

Directive §§8, 12 · 7 · M3A · M3A-03, M4-08/10/17, M2-23 · L W A

| ID | State | Deliverable and acceptance |
|---|---|---|
| S01 | V | Integrate match-aware locking, hysteresis, prewarming, make-before-break and rollback into live sessions. Reject a marginal improvement that changes the active egress. |
| S02 | V | Prove long-lived TCP and UDP continuity through ingress loss, NAT churn and network changes. Record packet gaps, interruption, identity and mapping before and after failure. |
| S03 | V | Define and exercise full egress-loss behavior including state synchronization where feasible, safe reconnect or explicit session loss otherwise. Never promise transparent recovery without address continuity. |
| S04 | V | Extend uninterrupted grant renewal, consent withdrawal and lease recovery to all supported clients and eligible flow types. Test stale, revoked and overlapping assignments. |

<a id="r"></a>

## Routing and ISP intelligence

Directive §§11, 13 · 8 · M3B · M3B-01/03, M6-11 · L B K

| ID | State | Deliverable and acceptance |
|---|---|---|
| R01 | V | Connect bounded candidate discovery and matched active game probes with passive session quality on both clients. Preserve separate relay RTT and return direct when gains are inconclusive. |
| R02 | V | Feed measured tail latency, jitter, loss bursts, stability, diversity, resource cost, capacity, compatibility and game region into live route choice. Verify stale data, outages, cooldown and oscillation. |
| R03 | V | Deliver opt-in, privacy-preserving ISP cohorts and time-of-day recommendations for Iranian fixed, mobile and regional providers. Test opt-out, deletion, minimum sample safeguards and sparse cohorts. |
| R04 | V | Extend pair history to held-out route predictions and degradation warnings. Compare adaptive weights against a deterministic baseline with known false alarms and rollback. |

<a id="g"></a>

## Gaming-only policy

Directive §§15–17, 19 · 9–10 · M2/M4 · M1A-03, M5-26/27, M4-16 · L W A

| ID | State | Deliverable and acceptance |
|---|---|---|
| G01 | P | Build the supported international game library, signed discovery and release process. Validate per-title versions, regions, launcher and helper identities, publisher changes and false positives. |
| G02 | V | Deliver fresh catalog selections to both clients with automatic endpoint and protocol matching for gameplay, authentication, matchmaking and voice. Test updates, rollback and obsolete signatures. |
| G03 | V | Distinguish update and bulk-download flows from active game traffic. Prove direct handling for unrelated apps and unsupported destinations across DNS changes, IPv4, IPv6 and disconnect. Require controlled approval if custom requests ship. |

<a id="w"></a>

## Windows

Directive §§7, 15–16 · 9 · M2 · M2-01…25, M2-UI · W D J

| ID | State | Deliverable and acceptance |
|---|---|---|
| W01 | P | M2-25. Connect the signed redirect policy to the privileged service and verified driver. Bind approval to image, PID, logon and origin and validate redirection records before relay use. Retain configured mode. |
| W02 | P | Complete transparent TCP and UDP for both families with concurrent users, process exits, timeouts and transactional teardown. Prove positive and negative isolation without injection or signing bypass. |
| W03 | V | Deliver device trust bootstrap, protected key storage and in-app booking, entitlement, assignment renewal and revocation. Verify authenticated IPC under rotation and session changes. |
| W04 | V | Complete interface, DNS, sleep, resume and crash restoration. Verify no stale filters, routes, workers or state after shutdown, reboot, repair and uninstall. |
| W05 | V | Add tray controls and user startup preferences independent of service autostart. Verify consent survives only as intended across sessions. |
| W06 | P | Build signed installer, driver and application update workflows with downgrade protection, rollback and repair. Reconcile ROADMAP MSI acceptance with NSIS, test actual predecessor upgrades and document Wintun and WireGuardNT suitability. |

<a id="d"></a>

## Android

Directive §§7, 15, 17 · 10 · M4 · M4-01…20 · A L

| ID | State | Deliverable and acceptance |
|---|---|---|
| D01 | V | Complete game-scoped TCP forwarding with stream lifecycle, server-first traffic, backpressure and half-close. Prove excluded applications remain direct. |
| D02 | V | Extend single-family UDP scope to mixed families, larger signed destination sets and multi-flow protection. Verify DNS, MTU, permissions and excluded traffic on the emulator. |
| D03 | V | Automate remaining enrollment, certificate renewal, lost-key recovery and managed policy replacement safeguards. Verify tampered configuration and device removal fail safely. |
| D04 | V | Complete handoff, Doze, background restrictions, process death and service restart recovery. Verify battery policy, notifications and permission changes without consent bypass. |
| D05 | V | Finish signed distribution and update migration for supported Android versions and ABIs. Test install, upgrade, revoke and uninstall with disposable authorized signing fixtures. |

<a id="b"></a>

## Commercial backend and control plane

Directive §§7, 19, 22 · 11 · M5C · M5C-01…03/07/08, M5-28…32 · L A

| ID | State | Deliverable and acceptance |
|---|---|---|
| B01 | V | Complete public API lifecycle, authenticated ingress, schema migration and backward compatibility across HTTPS and gRPC. Qualify authorization boundaries for every actor and device. |
| B02 | V | Complete subscription renewal, expiry, seat contention and session accounting from actual relay usage. Reconcile duplicate and delayed events, withdrawals, refunds and concurrent devices. |
| B03 | V | Implement a provider-specific Iranian payment adapter and controlled callback verification. Use fixtures for duplicate, late, mismatched, reversal and reconciliation scenarios before requesting live access. |
| B04 | V | Complete Toman billing, discount and referral lifecycles, recovery and account notifications. Test abuse, expiry, earning, reversal and user-visible receipts. |
| B05 | V | Complete support queues and notification delivery across the player and operator surfaces. Test resolution, retries, delivery failures and access isolation. |

<a id="i"></a>

## AI Controller

Directive §§14 · 12 · M5AI · M5AI-01…03, M3B-03 · L

| ID | State | Deliverable and acceptance |
|---|---|---|
| I01 | V | Integrate trustworthy telemetry from routing, transport, ISP history, incidents, tunnel health, capacity and configuration drift. Reject missing, stale, conflicting and identifying data. |
| I02 | V | Validate provider-neutral OpenAI-compatible, Anthropic, Gemini and local adapters against recorded schema, rate, timeout, malformed output and injection cases. Confirm deterministic operation offline. |
| I03 | V | Expand bounded weight adjustments to reviewed routing, transport, incident, topology and capacity recommendations. Test confidence, operator authorization, cooldown, audit and rollback. |
| I04 | V | Build a controlled action path for policy-approved quarantine and recovery where enabled. Enforce target allowlists and independent safety checks. Prove unavailable models cannot interrupt forwarding. |

<a id="u"></a>

## Premium experience

Directive §§7, 18 · 13 · M6D · M6D-04, M2-18…21, M4-02/06/07/13 · D A L

| ID | State | Deliverable and acceptance |
|---|---|---|
| U01 | V | Complete shared type, palette, spacing, iconography, component, hierarchy and interaction specifications, including the actual font choice. Verify light and dark themes and bilingual direction across surfaces. |
| U02 | V | Finish the Windows dashboard, discovery, library, selection and one-click lifecycle for real approved titles. Cover onboarding, settings, empty, offline, loading, withdrawal and error states. |
| U03 | V | Finish distinct mobile discovery, game and region selection, onboarding, support and account journeys. Check narrow, large, rotated and large-font screens. |
| U04 | V | Bring live route exploration, network diagnostics, analytics, history and session reports to the supported surfaces. Label stale, missing, relay-only and game-level data accurately. |
| U05 | V | Integrate subscriptions, device management, support and notifications with native navigation and consent boundaries. Verify returning users can resume interrupted tasks. |
| U06 | V | Finish original licensed artwork, connection feedback, motion and route visualization. Decide optional maps, 3D and effects using measured value and budget. No synthetic performance claims. |
| U07 | V | Qualify keyboard, focus, assistive technology, contrast, touch, RTL, responsive layouts and visual baselines. Resolve regressions across both themes. |
| U08 | P | Implement adaptive quality, reduced motion, lightweight mode and rendering suspension during gameplay, background and minimization. Verify frame, CPU, GPU and memory budgets. |

<a id="h"></a>

## Admin and commercial web

Directive §§18–19 · 14 · M6W · M6W-01/04, M6-18, M6O-01/02 · L M

| ID | State | Deliverable and acceptance |
|---|---|---|
| H01 | V | Complete operator management of users, subscriptions, billing, referrals, support, devices and catalog publication. Verify granular permissions, reasons, version history and audit export. |
| H02 | V | Combine desired and observed topology with server operations, tunnel and route health, capacity, traffic and ISP analytics. Verify stale reports and partial outages. |
| H03 | V | Deliver actionable incident, recovery and AI status views with authorized controls, impact preview and reversible configuration changes. |
| H04 | V | Deliver release management with staged targeting, version promotion, halt and rollback history. Verify separation of publishing authority. |
| H05 | P | Finish the public commercial website distinct from signed-in controls. Verify bilingual product, pricing, supported games, download, support, privacy and purchase journeys end to end. |

<a id="l"></a>

## Native deployment

Directive §§20–21, 26 · 15 · M6I · M6I-01…05, M6-23…26, M7-06/09 · L M K

| ID | State | Deliverable and acceptance |
|---|---|---|
| L01 | V | Automate protected trust, TLS, administrator bootstrap, secret lifecycle, firewall and ingress configuration. Fail safely on invalid inputs and verify least privilege before activation. |
| L02 | V | Automate all approved role dependencies and monitoring components from pinned binaries and packages. Exercise dedicated controller, platform, multiple relay roles and nodes without a source tree or Docker. |
| L03 | V | Extend the installer matrix across roles for noninteractive setup, dry run, repeat install, validation logs, signature checks, repair, upgrade, automatic rollback, restart, interruption and safe removal. |
| L04 | V | Qualify forward and backward database changes and full encrypted backup restoration on an isolated target. Prove state integrity, credential recovery and timed recovery after interruption. |
| L05 | V | Qualify a whole staged topology from clean host to enrollment, assigned paths, authorized gameplay and withdrawal. Verify safe retry under partial deployment failure. |

<a id="o"></a>

## Observability

Directive §§7, 19–21 · 15–16 · M6O · M6O-01/02, M6-19…23/25 · L M

| ID | State | Deliverable and acceptance |
|---|---|---|
| O01 | V | Add OpenTelemetry and distributed traces with correlated structured events across client, control, relay and fleet operations. Test redaction, sampling and overhead. |
| O02 | V | Complete retention, deletion, opt-in telemetry, cardinality limits, ingestion backpressure and service objectives. Load-test monitoring without player-identifying labels. |
| O03 | V | Connect alerts to incident delivery, correlation, escalation and bounded recovery. Test missing data, stale credentials, notification failure and restoration. |

<a id="x"></a>

## Security and supply chain

Directive §§6, 22–23 · 16 · M6S · M6S-01, SEC-2 · Q K

| ID | State | Deliverable and acceptance |
|---|---|---|
| X01 | V | Resolve SEC-2 on the whole desktop dependency graph with compatible upstream fixes or replacements. Require both the full scan and target checks to pass without suppressed findings. |
| X02 | V | Audit Rust unsafe code, native IPC, driver and JNI boundaries, credentials and privilege transitions. Test malformed, expired, replayed and unauthorized inputs and restrictive defaults. |
| X03 | V | Complete resource ceilings, rate limits and security regression coverage under connection floods, slow consumers and repeated invalid sessions. Record leak and cleanup evidence. |
| X04 | P | Finish license obligations, redistributable notices, complete binary and source SBOMs, provenance and independent verification for every distributable, including fonts and drivers. |
| X05 | V | Complete secrets rotation, issuer compromise, signed configuration rollback protection and release key separation. Rehearse emergency revocation and recovery. |

<a id="v"></a>

## Lab, CI and performance

Directive §§23–27 · 5, 16 · M1B/M6Q · M1B-01, M6Q-01, M6-11, M7-08 · L W D A B K

| ID | State | Deliverable and acceptance |
|---|---|---|
| V01 | V | Expand controlled impairments with seeded loss bursts, duplicates, reordering, congestion, limited bandwidth, asymmetric routing, NAT, MTU and DNS faults. Measure payload correctness against direct and single paths. |
| V02 | V | Add coordinated multi-node fault scenarios spanning crashes, partitions, control loss, failed changes, certificate expiry, invalid enrollments, interface transitions and concurrent sessions. Measure recovery and route isolation. |
| V03 | V | Expand property and fuzz coverage beyond snapshot inputs to framing, packet, catalog, driver, JNI, API and installer boundaries. Retain sanitized failing seeds and regression tests. |
| V04 | V | Exercise supported protocol and platform matrices with independent interoperability checks and visual comparisons against approved baselines. Route runner limitations to reusable authorized staging tests. |
| V05 | V | Define budgets and benchmark application startup against the proposed three seconds, tunnel setup, sustained packet processing, memory growth, power, latency tails, bandwidth, failover gaps and cleanup. Compare with a pinned version. |
| V06 | V | Complete fast, integration and release test tiers with required job dependencies, reproducible toolchains, matrix coverage, cache controls, efficient triggers, failure reporting and retained evidence. |

<a id="z"></a>

## Release engineering

Directive §§23, 31–34 · 16 · M7 · M7-01…17 · K H Q

| ID | State | Deliverable and acceptance |
|---|---|---|
| Z01 | P | Produce a single traceable release-candidate set including all supported binaries, installer helpers, update and rollback, web assets, templates, migration and service definitions. Recheck checksums and provenance against one release tree. |
| Z02 | P | Complete operator and player guides, infrastructure sizing, deployment, troubleshooting, security, incident, rollback and limitation documents. Exercise them from the packaged kit. |
| Z03 | P | Run complete hosted release qualification with no required failures or known blocking defects. Record exact revisions, platform results, artifacts and any unavoidable external-only checks. |

<a id="e"></a>

## External validation and release

Directive §§1, 12–22, 25–27, 31–34 · After relevant engineering gates · RELEASE_GATES.md · Owner

| ID | State | Deliverable and acceptance |
|---|---|---|
| E01 | E | Supply approved signing identities and access through protected channels. Validate Windows driver and installer signing, update trust and Android distribution signatures on the actual candidate. |
| E02 | E | Authorize representative Windows 10 and 11 hardware and supported game accounts. Verify signed driver, anti-cheat compatibility, multiple logons, sleep, upgrades, recovery, unrelated traffic and full removal. |
| E03 | E | Provide representative physical Android devices and network access. Verify OEM restrictions, hardware-backed key behavior, managed delivery, consent, Wi-Fi and cellular handoff, notifications, battery and data. |
| E04 | E | Approve a staging fleet, domains, CA and private management access. Prove real path diversity, capacity, enrollment, rotation, multi-region failure recovery, monitored deployment and disaster restoration. |
| E05 | E | Authorize consenting Iranian fixed, regional and mobile ISP trials across worldwide game regions. Collect matched direct and routed evidence by time, title and carrier. Validate privacy, continuity and overhead. |
| E06 | E | Supply a legitimate Iranian provider sandbox and merchant authorization. Verify settlement, delayed callbacks, reversal, reconciliation and eventual production onboarding privately. |
| E07 | E | Arrange independent security, privacy, license and redistribution review. Close resulting findings and approve data handling, third-party assets and any external model processing. |
| E08 | E | Approve the final tested release, publication, staging-to-production rollout, spend limits, on-call ownership, canary and rollback criteria. Verify signed artifacts again before promotion. |

## How to update the register

The directive and milestone references above each table apply to each ID in it. The assessment maps runner codes to historical revisions, tests, limitations and failures. See [test history](TEST_RESULTS.md), [defects](BUGS.md) and [archived manifests](evidence/). The original criteria at bcd29d3 remain binding. The Acceptance register workflow lists all IDs and applicable test suites in its job summary. Suite names resolve to files in .github/workflows. Add new suites to tools/work_register.py before referencing them.

Append one pipe-delimited line per attempt below. Include ID, UTC date, outcome, full tested main SHA, workflow stem, run ID, test path at that revision and a precise public-safe description. Use partial for scoped green checks, failure for failed runs and success only after reviewing all criteria and relevant test results together. Cite any companion runs in the description. Keep prior failures when retrying. Reopen a regressed row. Mark V only with full acceptance. Update the component, totals, headline, STATE.json, TASKS.md, HANDOVER.md, progress and test history in the same change. The workflow checks consistency and run identity. Reviewers must still read the evidence and confirm coverage.

For E rows record approved or rejected, the exact candidate SHA, owner, an opaque review reference (review- followed by 16 lowercase hex digits), RELEASE_GATES.md and a redacted scope. Keep the signed decision and field evidence privately with the owner. The register checks every approval against the original owner comment, scope, candidate and private evidence digest. A reference alone never authorizes publication.

## Versioned acceptance · P02

The original table is a subtotal. Count each additional ID once. D means deferred and open. N means open. V requires all named hosted suites at one revision and a receipt per success. Owners identify dependencies, never inherited success. See the [map](../../tasks/acceptance-map.md), [queue](../../tasks/todo.md) and [pair and Auto controls](../../tasks/tunnel-preflight.md).

PLAN-DRIVER activates W01 integration, W02 transparent interception and W06 driver packaging in 0.0.1. E01 signing and E02 physical qualification remain mandatory. J03 covers Standard only. Require [P02 evidence](P02_COVERAGE.md) before closing any of these five rows under [the driver plan](../../tasks/windows-driver-001.md).

| Child | State | Version | Requirement | Owner | Suites |
|---|---|---|---|---|---|
| J01 | V | 0.0.1 | P03 | A02 | work-register |
| J02 | V | 0.0.1 | P04 | V06 | work-register |
| J03 | V | 0.0.1 | WIN3 | W06 | desktop |
| J04 | V | 0.0.1 | PAIR1 | F02 | transport |
| J05 | V | 0.0.1 | PAIR2 | F06 | transport |
| J06 | V | 0.0.1 | PAIR3 | T01 | transport,wireguard |
| J07 | V | 0.0.1 | PAIR4 | R01 | transport |
| J08 | V | 0.0.1 | PAIR5 | H02 | transport |
| J09 | V | 0.0.1 | PAIR6 | F03 | transport |
| J10 | V | 0.0.1 | PAIR7 | F05 | transport |
| J11 | V | 0.0.1 | PAIR8 | V01 | transport,wireguard |
| J12 | V | 0.0.1 | AUTO1 | W03 | windows,android |
| J13 | V | 0.0.1 | AUTO2 | F02 | transport |
| J14 | V | 0.0.1 | AUTO3 | T04 | transport |
| J15 | N | 0.0.1 | AUTO4 | B02 | windows,android,transport |
| J16 | N | 0.0.1 | AUTO5 | M02 | transport |
| J17 | N | 0.0.1 | AUTO6 | U04 | desktop,android,transport |
| J18 | N | 0.0.1 | AUTO7 | V06 | windows,desktop,android,transport |
| J19 | N | 0.0.1 | FIX1 | V04 | inventory |
| J20 | N | 0.0.1 | ISP1 | R03 | transport |
| J21 | N | 0.0.1 | ISP2 | R04 | transport |
| J22 | N | 0.0.1 | NET1 | U04 | transport |
| J23 | N | 0.0.1 | NET2 | R01 | transport |
| J24 | N | 0.0.1 | NET3 | C04 | transport |
| J25 | N | 0.0.1 | MODE1 | U02 | desktop,android |
| J26 | N | 0.0.1 | MODE2 | M01 | transport,android |
| J27 | N | 0.0.1 | AI1 | I01 | transport |
| J28 | N | 0.0.1 | AI2 | B05 | transport |
| J29 | N | 0.0.1 | TEAM1 | G01 | transport |
| J30 | N | 0.0.1 | TEAM2 | B02 | transport |
| J31 | N | 0.0.1 | TEAM3 | H01 | transport |
| J32 | N | 0.0.1 | STABLE1 | Z03 | inventory |
| J33 | N | 0.0.1 | PORT1 | G01 | transport |
| J34 | N | 0.0.1 | PORT2 | X02 | transport |
| J35 | N | 0.0.1 | PORT3 | H01 | transport |
| J36 | N | 0.0.1 | MULTI1 | G01 | windows,android,transport |
| J37 | N | 0.0.1 | MULTI2 | B02 | transport |
| J38 | N | 0.0.1 | MULTI3 | W02 | windows,driver,desktop |
| J39 | N | 0.0.1 | MULTI4 | D03 | android,transport |
| J40 | N | 0.0.1 | MULTI5 | T04 | transport,windows,android |
| J41 | N | 0.0.1 | MULTI6 | B02 | transport |
| J42 | N | 0.0.1 | MULTI7 | U04 | desktop,android,transport |
| J43 | N | 0.0.1 | MULTI8 | V06 | windows,driver,desktop,android,transport,benchmark |
| J44 | N | 0.0.1 | SITE01 | B01 | transport |
| J45 | N | 0.0.1 | SITE02 | G01 | transport |
| J46 | N | 0.0.1 | SITE03 | H04 | transport,inventory |
| J47 | N | 0.0.1 | SITE04 | B02 | transport |
| J48 | N | 0.0.1 | SITE05 | B01 | transport |
| J49 | N | 0.0.1 | SITE06 | O02 | transport,monitoring |
| J50 | N | 0.0.1 | SITE07 | H01 | transport |
| J51 | N | 0.0.1 | SITE08 | V06 | transport |
| J52 | N | 0.0.1 | ADM01 | H01 | transport |
| J53 | N | 0.0.1 | ADM02 | H01 | transport |
| J54 | N | 0.0.1 | ADM03 | G01 | transport,inventory |
| J55 | N | 0.0.1 | ADM04 | H04 | transport,desktop,android |
| J56 | N | 0.0.1 | ADM05 | B04 | transport |
| J57 | N | 0.0.1 | ADM06 | B02 | transport |
| J58 | N | 0.0.1 | ADM07 | H02 | transport,monitoring |
| J59 | N | 0.0.1 | ADM08 | H03 | transport,monitoring |
| J60 | N | 0.0.1 | SEC01 | X02 | transport |
| J61 | N | 0.0.1 | SEC02 | X02 | transport |
| J62 | N | 0.0.1 | SEC03 | F02 | transport |
| J63 | N | 0.0.1 | SEC04 | H01 | transport |
| J64 | N | 0.0.1 | SEC05 | X05 | transport |
| J65 | N | 0.0.1 | SEC06 | L01 | transport |
| J66 | N | 0.0.1 | SEC07 | L01 | transport |
| J67 | N | 0.0.1 | SEC08 | X03 | transport,benchmark |
| J68 | N | 0.0.1 | SEC09 | X03 | transport,benchmark |
| J69 | N | 0.0.1 | SEC10 | F03 | transport |
| J70 | N | 0.0.1 | SEC11 | B01 | transport |
| J71 | N | 0.0.1 | SEC12 | B01 | transport |
| J72 | N | 0.0.1 | SEC13 | H01 | transport |
| J73 | N | 0.0.1 | SEC14 | B02 | transport,android |
| J74 | N | 0.0.1 | SEC15 | V03 | transport |
| J75 | N | 0.0.1 | SEC16 | B03 | transport |
| J76 | N | 0.0.1 | SEC17 | B02 | transport |
| J77 | N | 0.0.1 | SEC18 | B04 | transport |
| J78 | N | 0.0.1 | SEC19 | D03 | android,transport |
| J79 | N | 0.0.1 | SEC20 | H01 | transport |
| J80 | N | 0.0.1 | SEC21 | T04 | transport |
| J81 | N | 0.0.1 | SEC22 | M01 | transport |
| J82 | N | 0.0.1 | SEC23 | W02 | windows,android,transport |
| J83 | N | 0.0.1 | SEC24 | D04 | windows,android,transport |
| J84 | N | 0.0.1 | SEC25 | V06 | windows,android,transport |
| J85 | N | 0.0.1 | SEC26 | W01 | driver,windows |
| J86 | N | 0.0.1 | SEC27 | W06 | windows,desktop |
| J87 | N | 0.0.1 | SEC28 | U02 | desktop |
| J88 | N | 0.0.1 | SEC29 | D03 | android |
| J89 | N | 0.0.1 | SEC30 | X05 | desktop,android,transport |
| J90 | N | 0.0.1 | SEC31 | L04 | transport |
| J91 | N | 0.0.1 | SEC32 | O02 | transport,monitoring |
| J92 | N | 0.0.1 | SEC33 | I04 | transport |
| J93 | N | 0.0.1 | SEC34 | G01 | transport,desktop,android |
| J94 | N | 0.0.1 | SEC35 | L04 | transport |
| J95 | N | 0.0.1 | SEC36 | V06 | work-register,assurance |
| J96 | N | 0.0.1 | SEC37 | X04 | inventory,assurance |
| J97 | N | 0.0.1 | SEC38 | O03 | monitoring,transport |
| J98 | N | 0.0.1 | SEC39 | H03 | transport,monitoring |
| J99 | N | 0.0.1 | SEC40 | V06 | inventory,assurance |
| K01 | N | 0.0.1 | SETUP1 | W06 | desktop,ci-coverage |
| K02 | N | 0.0.1 | UPDATE1 | H04 | desktop,transport,ci-coverage |
| K03 | N | 0.0.1 | REMOVE1 | W06 | desktop,ci-coverage |
| K04 | N | 0.0.1 | DIST1 | V06 | desktop,assurance,ci-coverage |
| Y01 | V | 0.0.1 | LINK1 | W03 | desktop,windows,transport |
| Y02 | V | 0.0.1 | LINK2 | D03 | android,transport |
| Y03 | V | 0.0.1 | LINK3 | D03 | android,transport |
| Y04 | V | 0.0.1 | LINK4 | B03 | transport |
| Y05 | V | 0.0.1 | LINK5 | B03 | transport |
| Y06 | V | 0.0.1 | LINK6 | B03 | transport |
| Y07 | V | 0.0.1 | LINK7 | B03 | transport |
| Y08 | V | 0.0.1 | LINK8 | B03 | transport |
| Y09 | V | 0.0.1 | LINK9 | B04 | transport |
| Y10 | N | 0.0.1 | LINK10 | U05 | desktop,transport |
| Y11 | N | 0.0.1 | LINK11 | U05 | android,transport |
| Y12 | N | 0.0.1 | LINK12 | B04 | desktop,android,transport |
| Y13 | N | 0.0.1 | LINK13 | B04 | desktop,android,transport |
| Y14 | N | 0.0.1 | LINK14 | B04 | desktop,android,transport |
| Y15 | N | 0.0.1 | LINK15 | B05 | desktop,android,transport |
| Y16 | N | 0.0.1 | LINK16 | B01 | desktop,android,transport |
| Y17 | V | 0.0.1 | LINK17 | H01 | transport,assurance |
| Y18 | N | 0.0.1 | LINK18 | H01 | transport |
| Y19 | N | 0.0.1 | LINK19 | H01 | transport |
| Y20 | N | 0.0.1 | LINK20 | U05 | desktop,android,transport |
| Y21 | N | 0.0.1 | LINK21 | R03 | desktop,android,transport |
| Y22 | N | 0.0.1 | LINK22 | R03 | desktop,android,transport |
| Y23 | N | 0.0.1 | LINK23 | R03 | desktop,android,transport |
| Y24 | N | 0.0.1 | LINK24 | H03 | transport |
| Y25 | N | 0.0.1 | LINK25 | H03 | transport |
| Y26 | N | 0.0.1 | LINK26 | H03 | transport |
| Y27 | N | 0.0.1 | LINK27 | H02 | transport |
| Y28 | N | 0.0.1 | LINK28 | H02 | transport |
| Y29 | N | 0.0.1 | LINK29 | H02 | transport |
| Y30 | N | 0.0.1 | LINK30 | H04 | android,transport |
| Y31 | N | 0.0.1 | LINK31 | D05 | android,transport |
| Y32 | N | 0.0.1 | LINK32 | G02 | desktop,android,transport |
| Q01 | N | 0.0.1 | MCP1 | I04 | transport,assurance |
| Q02 | N | 0.0.1 | MCP2 | H01 | transport,assurance |
| Q03 | N | 0.0.1 | MCP3 | I02 | transport,assurance |
| Q04 | N | 0.0.1 | MCP4 | A02 | transport,work-register |
| Q05 | N | 0.0.1 | MCP5 | I04 | transport,assurance |
| Q06 | N | 0.0.1 | MCP6 | I01 | transport,assurance |
| Q07 | N | 0.0.1 | MCP7 | V06 | transport,assurance |
| Q08 | N | 0.0.1 | MCP8 | V06 | transport,work-register,assurance |
| Q09 | N | 0.0.1 | MCP9 | V06 | transport,assurance |
| Q10 | N | 0.0.1 | MCP10 | H04 | transport,inventory,assurance |
| Q11 | N | 0.0.1 | MCP11 | O02 | transport,assurance |
| Q12 | N | 0.0.1 | MCP12 | I04 | transport,assurance,work-register |

133 engineering tasks and 8 external gates. 133 active, 0 future.

## Acceptance evidence

X01 | 2026-12-17 | failure | 8657022f0b3cf69cbf33b9d7fd26b68efed69083 | assurance | 49968724837 | .github/workflows/assurance.yml | SEC-2 remains open for chrono, glib and proc-macro-error in the full desktop lockfile.
A02 | 2026-12-17 | success | 18d168a44dfcdf78d4e20e36e6f8013f26339520 | work-register | 50056107729 | tools/test_work_register.py | Five register tests and live reconciliation passed across 99 original criteria, milestone references, open counts, external review boundaries and SEC-2 failure provenance.
A01 | 2026-12-17 | success | 59d191206847b8ae9b18a898e7d29296bfd744c8 | work-register | 50057127445 | tools/test_work_contract.py | Contract 1 reviewed with four ADRs and all feature responsibilities. Eight checks passed including method and action inventory, schemas, protocol identifiers, rollback coverage and A02 ledger verification.
A03 | 2026-12-17 | failure | aa17c5da629ce3011f9ace0d00ffff80b8e2b4a2 | work-register | 50057894595 | tools/test_work_register.py | Transport scope incorrectly included A02. Narrow benchmark evidence to the relevant task.
A03 | 2026-12-17 | partial | e88562e9c4c436e07e68c07dd3882e5e81758260 | work-register | 50058425397 | tools/test_work_register.py | Nine tests passed including rejection of unrelated benchmark evidence. Retain original failed attempt.
X01 | 2026-12-17 | failure | aa17c5da629ce3011f9ace0d00ffff80b8e2b4a2 | assurance | 50057894776 | .github/workflows/assurance.yml | Same three desktop dependency findings remain unresolved.
A03 | 2026-12-17 | success | aa17c5da629ce3011f9ace0d00ffff80b8e2b4a2 | transport | 50057894477 | lab/capacity.py | Four native benchmarks and hosted installation passed. CAPACITY.md records resource cost, licensing and deferral thresholds. Mapping correction passed 50058425397.
A04 | 2026-12-17 | partial | 1e85fcb1bbc9a82c3dd4cfb5abaad2a3febf370a | desktop | 50059737393 | desktop/qualify.ps1 | Pinned Node and Windows installed NSIS acceptance passed.
A04 | 2026-12-17 | partial | 1e85fcb1bbc9a82c3dd4cfb5abaad2a3febf370a | transport | 50059737596 | lab/systemd.sh | Linux binaries, compiled portal and installer passed with pinned toolchains.
X01 | 2026-12-17 | failure | 1e85fcb1bbc9a82c3dd4cfb5abaad2a3febf370a | assurance | 50059737676 | .github/workflows/assurance.yml | No change to the three whole-lockfile findings. Active target screening remains separate.
A04 | 2026-12-17 | success | 1e85fcb1bbc9a82c3dd4cfb5abaad2a3febf370a | android | 50059737876 | .github/workflows/android.yml | Pinned APK, AAB and emulator passed with supported plugin pairing. Matrix 50059737833, desktop 50059737393, Linux 50059737596 and dependency review 50059737618 passed. Gradle upgrade advisory remains under review.
T05 | 2026-12-17 | success | 40a5d56c665c98ab135200778418f25057919bc2 | transport | 50063762175 | lab/transport_costs.py | Five additional profiles evaluated in TRANSPORT_OPTIONS.md. Both modeled envelope and stream ID boundary checks passed. No field benchmark or adoption claim.
T01 | 2026-12-17 | partial | 40a5d56c665c98ab135200778418f25057919bc2 | transport | 50063762175 | control/internal/transport/profiles_test.go | Profile, mTLS sync, admission denial and bounded counters passed. Full client coverage under review.
X01 | 2026-12-17 | failure | 40a5d56c665c98ab135200778418f25057919bc2 | assurance | 50063762119 | .github/workflows/assurance.yml | Existing three full desktop dependency findings persist.
T03 | 2026-12-17 | partial | 81d4d5102250930e788ffb48237c97a0b6b21ea7 | transport | 50113553461 | lab/wireguard6.sh | Signed IPv6 traffic, wrong port denial, endpoint roaming, cold key change and teardown passed.
X01 | 2026-12-17 | failure | 81d4d5102250930e788ffb48237c97a0b6b21ea7 | assurance | 50113553588 | .github/workflows/assurance.yml | Full desktop lockfile still reports the same three advisories.
T01 | 2026-12-17 | partial | 81d4d5102250930e788ffb48237c97a0b6b21ea7 | transport | 50113553461 | control/internal/transport/profiles_test.go | Go race suite, profile compatibility, duplicate and downgrade negatives and kernel fixtures passed.
T01 | 2026-12-17 | success | 81d4d5102250930e788ffb48237c97a0b6b21ea7 | android | 50113553587 | android/native/src/managed.rs | Android profile acknowledgment, rejection tests and emulator passed. Transport 50113553461 verified signed profile eligibility, mTLS node offers, mixed versions, downgrade rejection and bounded counters for the game and fabric policies. Selection remains T04.
T03 | 2026-12-17 | partial | cb9776711ddd0f8b022af0422656bf3b3d6d7ffa | wireguard | 50117639114 | lab/wire_set.sh | Stock Linux peers, link movement, 126 verified replies, fresh handshakes and peer set teardown passed.
T03 | 2026-12-17 | failure | cb9776711ddd0f8b022af0422656bf3b3d6d7ffa | transport | 50117639107 | lab/wireguard6.sh | IPv6 second generation received no reply within five seconds after cold key replacement. Investigating startup readiness.
X01 | 2026-12-17 | failure | cb9776711ddd0f8b022af0422656bf3b3d6d7ffa | assurance | 50117639472 | .github/workflows/assurance.yml | Existing three whole-lockfile advisories persist.
X01 | 2026-12-17 | failure | a12ca35e0aaf00ddf393e6f1975e94c4d1f3b35d | assurance | 50118705805 | .github/workflows/assurance.yml | Three desktop advisories remain open after IPv6 readiness change.
T04 | 2026-12-17 | partial | 7826f0004951ae2ad8798d82bcfc931759f8abb8 | windows | 50119157664 | windows/service/qualify.ps1 | Signed Windows TCP timeout fallback, retained original stream, fresh QUIC recovery and paired revocation passed. Desktop 50119157360 also passed. Additional profile selection and measured budgets remain.
X01 | 2026-12-17 | failure | 7826f0004951ae2ad8798d82bcfc931759f8abb8 | assurance | 50119157611 | .github/workflows/assurance.yml | Three desktop advisories persist.
T03 | 2026-12-17 | success | a12ca35e0aaf00ddf393e6f1975e94c4d1f3b35d | transport | 50118705714 | lab/wireguard6.sh | Signed IPv6, endpoint roaming, host and port isolation, both cold key generations and cleanup passed. Peer set 50117639114 proved live rekey, link churn and 126 replies with stock peers. Managed multi-link planning remains F04.
X01 | 2026-12-17 | failure | 3d934a5ab9a939d3732895296b9438fd53d13a4b | assurance | 50121150259 | .github/workflows/assurance.yml | Three unchanged desktop dependency findings remain open.
V05 | 2026-12-17 | failure | 3d934a5ab9a939d3732895296b9438fd53d13a4b | desktop | 50121150200 | desktop/qualify.ps1 | Installed desktop did not report readiness in twenty seconds. Upgrade and repair passed before the timeout.
C02 | 2026-12-17 | partial | 3d934a5ab9a939d3732895296b9438fd53d13a4b | windows | 50121150013 | windows/service/qualify.ps1 | Windows regression suite passed with bounded QUIC discovery. This does not independently prove a route size change.
C02 | 2026-12-17 | partial | 3d934a5ab9a939d3732895296b9438fd53d13a4b | transport | 50121150175 | tests/forwarding.rs | Signed IPv6 stream retained exact bytes across QUIC 1400 to 1200 to 1400 and measured independent TCP MSS 1208. WireGuard route transitions and TLS leg checks pending.
X01 | 2026-12-17 | failure | 29121127806bd435d1065b8774db0b8fa0059338 | assurance | 50123013945 | .github/workflows/assurance.yml | Three unchanged desktop dependency findings remain open.
T03 | 2026-12-17 | failure | 29121127806bd435d1065b8774db0b8fa0059338 | transport | 50123013980 | lab/wireguard6.sh | Reopened. Generation two did not authenticate within the existing deadline. Stock peers passed 50123013929.
C02 | 2026-12-17 | failure | 29121127806bd435d1065b8774db0b8fa0059338 | transport | 50123013980 | lab/wireguard6.sh | Size reduction, underflow denial and restoration passed in generation one. Cold replacement blocked the overall run.
V05 | 2026-12-17 | failure | 29121127806bd435d1065b8774db0b8fa0059338 | desktop | 50123013898 | desktop/qualify.ps1 | All seven browser tests passed but the installed window stayed at Loading through the original readiness deadline.
X01 | 2026-12-17 | failure | 24841ff3c7cfeea4e2446f02ced63e38502ed8ca | assurance | 50124364254 | .github/workflows/assurance.yml | Three unchanged desktop dependency findings remain open.
V05 | 2026-12-17 | failure | 24841ff3c7cfeea4e2446f02ced63e38502ed8ca | desktop | 50124364176 | desktop/qualify.ps1 | Native window and one WebView2 child present. No discovery acknowledgement by the existing deadline.
T03 | 2026-12-17 | success | 249378b057c1ce4238b1d7d1be7922b8831f5041 | wireguard | 50177851761 | lab/wireguard6.sh | Two independent stock peers, 126 verified replies across churn and fresh handshakes, signed IPv6 in four successive generations, wrong-port rejection, roaming and native teardown passed.
X01 | 2026-12-17 | failure | 249378b057c1ce4238b1d7d1be7922b8831f5041 | assurance | 50177851639 | .github/workflows/assurance.yml | Desktop dependency findings remain for chrono, glib and proc-macro-error.
V05 | 2026-12-17 | partial | 249378b057c1ce4238b1d7d1be7922b8831f5041 | desktop | 50177851635 | desktop/qualify.ps1 | Installer repair, rollback, native controls, cleanup and packaging passed. Ready at 6617 ms on the hosted image exceeds the proposed three seconds.
C03 | 2026-12-17 | partial | 249378b057c1ce4238b1d7d1be7922b8831f5041 | windows | 50177851655 | windows/service/qualify.ps1 | Windows regression suite passed. Host suspend and device trials remain separate.
C03 | 2026-12-17 | failure | 249378b057c1ce4238b1d7d1be7922b8831f5041 | android | 50177851661 | android/qualification.py | Initial authenticated flows and both idle intervals passed. Deep idle was not observed on the API 35 emulator.
C02 | 2026-12-17 | success | 249378b057c1ce4238b1d7d1be7922b8831f5041 | transport | 50177852047 | tests/forwarding.rs | IPv6 QUIC recovered from 1400 to 1200 and reprobed to 1400 on one authenticated stream. TLS and QUIC game sockets both measured MSS 1208. WireGuard passed 1280, smaller route denial and restoration.
C03 | 2026-12-17 | partial | 249378b057c1ce4238b1d7d1be7922b8831f5041 | transport | 50177852047 | tests/forwarding.rs | Namespace NAT expiry, keepalive recovery, interface change and stable game origin passed. Platform sleep qualification outstanding.
X01 | 2026-12-17 | failure | b2a4555e6e1713a3f10bc00341113afca2395633 | assurance | 50179409741 | .github/workflows/assurance.yml | Three full lockfile findings persist. No finding was suppressed.
V05 | 2026-12-17 | partial | d05ff03c27ba3f9280a5d33d66c80cefbe9047e0 | desktop | 50179773141 | desktop/startup.ps1 | Six warm launches per build under three seconds. Candidate median 555 ms versus reference 549 ms. Installed first launch took 6407 ms. Cold-start target and remaining budgets stay open.
C02 | 2026-12-17 | failure | 1df1789907b3dc9dfff6a673b1d4a17f60324dcb | transport | 50181032322 | tests/forwarding.rs | Reopened. IPv6 stream retained MTU 1400 with zero black-hole detections after the drop rule was installed.
C04 | 2026-12-17 | failure | 1df1789907b3dc9dfff6a673b1d4a17f60324dcb | transport | 50181032322 | tests/forwarding/pressure.rs | Competing flow workload compiled but the preceding IPv6 path change failed before load was applied.
C03 | 2026-12-17 | partial | b2a4555e6e1713a3f10bc00341113afca2395633 | android | 50179409752 | android/qualification.py | Observed ACTIVE to IDLE to ACTIVE without extra traffic. Stable mappings through IPv4, IPv6 and dual migration, exclusion and withdrawal passed. Independent grant expiry during idle pending.
X01 | 2026-12-17 | failure | 470f422010b8ea0b89e9f8d009c8f5b2af5fa5d8 | assurance | 50182165263 | .github/workflows/assurance.yml | Full scan still reports only the three known desktop packages. Windows target check passed.
C02 | 2026-12-17 | failure | 629cb6f34d303650e41f206dee57c3d9e6428086 | transport | 50181894508 | tests/forwarding.rs | Rule dropped five packets. MTU fell to 1200 after one detection in 91 ms but the stream did not finish in 20 s.
C04 | 2026-12-17 | failure | 629cb6f34d303650e41f206dee57c3d9e6428086 | transport | 50181894508 | tests/forwarding/pressure.rs | The preceding IPv6 path trial exceeded its deadline. No load sample collected.
C03 | 2026-12-18 | partial | 470f422010b8ea0b89e9f8d009c8f5b2af5fa5d8 | android | 50182165471 | android/qualification.py | Healthy Doze and independent grant expiry passed. TUN removed and four additional authenticated connections closed. Windows and Linux integration evidence under review.
C02 | 2026-12-18 | failure | 5e4c55eeb3775709e40dd903b3265c5184a0c70c | transport | 50182820368 | tests/forwarding.rs | Initial loss recovery and 80 paced pairs passed, 161 drops in the fixture, deadline before confirmed reprobe.
C04 | 2026-12-18 | failure | 5e4c55eeb3775709e40dd903b3265c5184a0c70c | transport | 50182820368 | tests/forwarding/pressure.rs | Baseline reached all four flows, rejected connection 65, recovered a slot and peaked at 14596 KiB. Subsequent IPv6 trial blocked the suite.
X01 | 2026-12-18 | failure | 7addf0f83c6d55dee0732d17976f1b32ed66aaa8 | assurance | 50194167409 | .github/workflows/assurance.yml | Full lockfile scan continues to report chrono, glib and proc-macro-error.
C02 | 2026-12-18 | success | 7addf0f83c6d55dee0732d17976f1b32ed66aaa8 | transport | 50194167427 | tests/forwarding.rs | Two IPv6 trials, four measured drops each, 1400 to 1200 to 1400, 80 pairs each, bidirectional reconstruction, MSS 1208 for TLS and QUIC, WireGuard 1280 and smaller route denial and restoration.
C03 | 2026-12-18 | partial | 7addf0f83c6d55dee0732d17976f1b32ed66aaa8 | windows | 50194167547 | windows/service/src/main.rs | Suspend and wake invalidated all existing listeners. Installed service controls and revocation passed. Physical resume is E02.
C04 | 2026-12-18 | partial | 7addf0f83c6d55dee0732d17976f1b32ed66aaa8 | transport | 50194167427 | tests/forwarding/pressure.rs | Overload refusal and recovery, two leg limit, queue saturation and 14516 KiB loaded peak passed. Explicit fairness bounds pending.
V05 | 2026-12-18 | partial | 7addf0f83c6d55dee0732d17976f1b32ed66aaa8 | desktop | 50194167555 | desktop/startup.ps1 | Installed startup 19326 ms. Six warm launches under three seconds, median 544.5 ms versus 537.5 ms reference. Installer uploaded.
C04 | 2026-12-18 | partial | 346b101c500305fa838e14a6f29e529750fff378 | transport | 50195442912 | tests/forwarding/pressure.rs | Equal-demand Jain index 0.9994 with 148, 142 and 140 of 160 delivered. Busy 881 of 1920. Peak 14548 KiB. Queue latency tuning remains.
C05 | 2026-12-18 | partial | 346b101c500305fa838e14a6f29e529750fff378 | transport | 50195442912 | tests/forwarding.rs | Both address families passed live QUIC and TLS key updates, stable UDP mapping, bidirectional delivery, FIN response and abrupt stream cleanup. Signed restart and replay test pending.
C03 | 2026-12-18 | success | 7addf0f83c6d55dee0732d17976f1b32ed66aaa8 | android | 50194167428 | android/qualification.py | Android healthy Doze and independent signed expiry, TUN removal, four additional authenticated closes and IPv4, IPv6 and dual migration passed. Same revision Transport 50194167427 NAT expiry, adaptive cadence, address and interface change, stable origin and 24 of 24 reconnects. Windows 50194167547 suspend and wake invalidated all previous receivers. E02 and E03 remain.
C05 | 2026-12-18 | partial | 225d78f8e852d2c2b1285cf0c12f683bb9a0fde9 | transport | 50196169898 | tests/forwarding/lifetime.rs | Bidirectional encrypted duplicates rejected across key transitions and a same-address restart. Replacement stopped at the original signed deadline. Silent abandonment still under review.
C04 | 2026-12-18 | failure | 7fc689fc73fd07db5b602286b566a23d6221c530 | transport | 50197050296 | tests/forwarding/pressure.rs | Empty queue reports 16352 payload bytes. Initial measurement omitted a 32-byte reservation and failed before traffic. Packaging skipped.
X01 | 2026-12-18 | failure | 7fc689fc73fd07db5b602286b566a23d6221c530 | assurance | 50197050166 | .github/workflows/assurance.yml | Desktop lockfile findings persist for chrono, glib and proc-macro-error.
C04 | 2026-12-18 | success | e14230c42d23e4275e2a5aaddd3519e932c3f69c | transport | 50197822679 | tests/forwarding/pressure.rs | Per-leg saturation, cancellation, third-leg refusal and 16 KiB paced queue checks passed. Jain 0.9979. Quiet delivery 145,130,135 of 160 and 40 of 40 each in last quarter. Slot 65 refused then reclaimed. 63 survivors and replacement responded. Peak 14384 KiB. Delay and loss trade-offs in TEST_RESULTS.
C01 | 2026-12-18 | partial | 516369f0da313bdfcfd8332e9eefb4e1ed63f87e | windows | 50198574407 | windows/service/examples/ports/direct.rs | Excluded image retained direct same-game TCP and UDP during four concurrent approved flows on each family. Verified source ports, listener isolation and revocation. Mobile and multi-hop cases pending.
X01 | 2026-12-18 | failure | 516369f0da313bdfcfd8332e9eefb4e1ed63f87e | assurance | 50198574491 | .github/workflows/assurance.yml | Desktop lockfile still reports chrono 0.4.46, glib 0.18.5 and proc-macro-error 1.0.4.
C05 | 2026-12-18 | success | e14230c42d23e4275e2a5aaddd3519e932c3f69c | transport | 50197822679 | tests/forwarding/lifetime.rs | IPv4 and IPv6 QUIC and TLS traffic key changes, return data after FIN and abort cleanup passed in tests/forwarding.rs. Both directions rejected duplicates across a key change and same-address restart. Original signed expiry stopped replacement. Silent TLS origin released at expiry and QUIC after 30002 ms with worker alive.
V05 | 2026-12-18 | failure | 516369f0da313bdfcfd8332e9eefb4e1ed63f87e | desktop | 50198574530 | desktop/qualify.ps1 | Installer rollback and repair passed. Cold launch still loading past 20 seconds. One WebView2 child, native process responding. Warm checks did not run.
C01 | 2026-12-18 | failure | e3f6faaa438a9d1986bbc9340ead0376e2535e03 | windows | 50216027908 | windows/service/examples/fixture.rs | Four two-hop IPv4 mappings delivered 40 echoes but the pre-revocation specific address bind succeeded. Exit ownership and teardown not yet proved.
X01 | 2026-12-18 | failure | e3f6faaa438a9d1986bbc9340ead0376e2535e03 | assurance | 50216027924 | .github/workflows/assurance.yml | Three full lockfile findings persist for chrono, glib and proc-macro-error.
V05 | 2026-12-18 | partial | e3f6faaa438a9d1986bbc9340ead0376e2535e03 | desktop | 50216027922 | desktop/qualify.ps1 | NSIS 17191133806 passed. Installed first launch took 8029 ms. Six warm launches under three seconds, median 823 ms versus 842.5 ms reference. Fresh profiles pending.
C01 | 2026-12-18 | partial | e3f6faaa438a9d1986bbc9340ead0376e2535e03 | android | 50216027863 | android/qualification.py | Direct IPv4 confirmed on the identical tuple during four approved flows and after disconnect. Migration on both families, Doze expiry and 13, 9, 5 and 5 authenticated releases passed. Isolated transit pending.
X01 | 2026-12-18 | failure | 63006104b363f6c11a0e93f2902a5c0c9eb66ca8 | assurance | 50218371397 | .github/workflows/assurance.yml | Three desktop lockfile advisories persist for chrono, glib and proc-macro-error.
C01 | 2026-12-18 | failure | 63006104b363f6c11a0e93f2902a5c0c9eb66ca8 | windows | 50218371290 | windows/service/examples/ports/transit.rs | Ownership precondition passed. Exit worker join timed out five seconds after revocation on the first transit case.
X01 | 2026-12-18 | failure | c5e4c11e85dc4418c4141a468072a7e82af19633 | assurance | 50218824568 | .github/workflows/assurance.yml | Full scan still flags three desktop versions. No exceptions added.
C01 | 2026-12-18 | partial | 63006104b363f6c11a0e93f2902a5c0c9eb66ca8 | transport | 50218371300 | lab/verify.sh | Isolated mTLS entry and exit passed 20 of 20 UDP exchanges and post-FIN TCP response. Windows revocation retry and Android transit pending.
V05 | 2026-12-18 | partial | 63006104b363f6c11a0e93f2902a5c0c9eb66ca8 | desktop | 50218371284 | desktop/startup.ps1 | Installer 17192316823 passed. Installed first launch took 8919 ms. Candidate met 3000 ms in six warm and four fresh launches with medians 837.5 and 990.5 ms. Reference met five warm and four fresh.
X01 | 2026-12-18 | failure | 546f0a42d44ec8f386988596a223bab0161c8c8f | assurance | 50219802036 | .github/workflows/assurance.yml | Desktop lock still has RUSTSEC-2026-0543, RUSTSEC-2024-0429 and RUSTSEC-2024-0370.
C01 | 2026-12-18 | partial | 63006104b363f6c11a0e93f2902a5c0c9eb66ca8 | android | 50218371418 | android/qualification.py | Direct competitor during four approved IPv4 mappings, direct return on disconnect, IPv6 single hop and independently trusted IPv4 transit with 13 paired authenticated releases passed. Includes mobile expiry during Doze.
C01 | 2026-12-18 | success | 546f0a42d44ec8f386988596a223bab0161c8c8f | windows | 50219801965 | windows/service/examples/fixture.rs | Configured Windows single-hop TCP and UDP and two-hop UDP on both families, competing image and four verified exit port releases per family with entry live. Android 50218371418 and Linux 50218371300 at 6300610 verified the same relay core. W01, W02, D01 and D02 stay separate.
W06 | 2026-12-18 | failure | 546f0a42d44ec8f386988596a223bab0161c8c8f | desktop | 50219801905 | desktop/qualify.ps1 | Installer rollback cycle 1 failed the prior image digest check after deliberate candidate hash failure. No package acceptance.
X01 | 2026-12-18 | failure | 5f2d7a247200da2696375d39b0cc4b6bc1318989 | assurance | 50296901372 | .github/workflows/assurance.yml | Existing three desktop dependency findings still block full assurance.
T02 | 2026-12-18 | success | 5f2d7a247200da2696375d39b0cc4b6bc1318989 | transport | 50296901373 | transports/dtls/tests/flows.rs | Independent DTLS 1.3 adapter and native relay passed both address families, eight trust and scope negatives, duplicate and prior ciphertext, bounded payloads and expiry. Go-issued proof interoperated with the Rust worker through two translated ports with 32 full payload exchanges each. Revocation released both origin bindings. Artifact 17225614779. Client selection remains T04.
W06 | 2026-12-18 | partial | 5f2d7a247200da2696375d39b0cc4b6bc1318989 | desktop | 50296901365 | desktop/qualify.ps1 | Three rollback cycles identified desktop, desktop and service digest failures and verified both restored images. NSIS 17227282114. Both bundles still used the same service build. Pinned predecessor and signing remain open.
V05 | 2026-12-18 | partial | 5f2d7a247200da2696375d39b0cc4b6bc1318989 | desktop | 50296901365 | desktop/startup.ps1 | First installed launch took 6391 ms. Candidate warm median 719 ms across six launches and fresh median 994.5 ms across four. Timing artifact 17226763987.
T04 | 2026-12-18 | partial | 87b302dfbbe3c4e84b2824b511d4a4ddeb92c627 | windows | 50298795791 | windows/service/examples/fixture.rs | Windows service v4 shortened fresh TCP setup only after two authenticated timeout fallbacks. Third setup 405 ms versus static 1204 ms. Protocol refusal reached no TLS origin. Prior flows survived and fresh QUIC recovered. Other transport and client selection remains.
X01 | 2026-12-18 | failure | 87b302dfbbe3c4e84b2824b511d4a4ddeb92c627 | assurance | 50298795943 | .github/workflows/assurance.yml | Desktop lockfile still reports chrono 0.4.46, glib 0.18.5 and proc-macro-error 1.0.4.
W06 | 2026-12-18 | partial | 87b302dfbbe3c4e84b2824b511d4a4ddeb92c627 | desktop | 50298795925 | desktop/qualify.ps1 | Distinct desktop and service binaries from 7826f00 and 87b302d. Three rollback cycles restored both prior hashes. NSIS 17227672846. Predecessor version overridden for this engineering fixture. Production signing and update gates remain.
V05 | 2026-12-18 | partial | 87b302dfbbe3c4e84b2824b511d4a4ddeb92c627 | desktop | 50298795925 | desktop/startup.ps1 | Installed first readiness 6554 ms above proposal. Six warm median 456.5 ms versus 463 ms, four fresh median 524 ms versus 481 ms. Timing artifact 17227957427.
F01 | 2026-12-18 | success | b0495fc5bf6d9cf209528c58ebff73a3d30f39b1 | transport | 50300313368 | lab/fabric_compare.py | License-pinned conceptual baselines documented in docs/FABRIC_COMPARISON.md. Job 155152430579 passed all 16 rotated native pair sessions, 4096 verified payloads before and after each fault, controller partition and cleanup. No external implementations or product rankings.
X01 | 2026-12-18 | failure | b0495fc5bf6d9cf209528c58ebff73a3d30f39b1 | assurance | 50300313462 | .github/workflows/assurance.yml | Desktop chrono, glib and proc-macro-error remain flagged. No exceptions.
X01 | 2026-12-18 | failure | 8efa7a28e77d03cd6b604c9b281fd676bbb3adec | assurance | 50301956870 | .github/workflows/assurance.yml | Desktop chrono, glib and proc-macro-error remain flagged by the full scan.
F02 | 2026-12-18 | success | 8efa7a28e77d03cd6b604c9b281fd676bbb3adec | transport | 50301956926 | lab/enrollment.sh | Two enrolled agents announced capabilities. Live discovery rejected missing offers, peer injection and a same-name CSR swap. Both agents received signed generation 2 over mTLS without manual peer edits.
F03 | 2026-12-18 | success | a94399048e1400d5034bec5cf4ba52c1071aa5e5 | transport | 50305243040 | lab/enrollment.sh | Job 155169226867 passed competing writers, disconnected issuer refusal, three bounded delivery failures, byte-identical recovery and rollback at generation 3 over mTLS. Both agents converged. Replay failed. Fabric race suite rejected cycles and same-generation conflicts. Requires one fenced writable primary.
X01 | 2026-12-18 | failure | a94399048e1400d5034bec5cf4ba52c1071aa5e5 | assurance | 50305242988 | .github/workflows/assurance.yml | Desktop chrono, glib and proc-macro-error remain flagged.
F04 | 2026-12-18 | success | 88130ebdc889809c0262d2e2fc7b2bc9e3cd5d5e | transport | 50308394962 | lab/managed.sh | Job 155180028623 passed six agents across two logical regions and two pools. Five negotiated WireGuard links carried 160 verified replies, then 96 on surviving paths after isolating one egress. Exact route counts and cross-pool denial passed. Go tests cover 16-peer capacity, overflow, signed approval and incompatible offers. No physical ISP claim.
X01 | 2026-12-18 | failure | 88130ebdc889809c0262d2e2fc7b2bc9e3cd5d5e | assurance | 50308394891 | .github/workflows/assurance.yml | Desktop chrono, glib and proc-macro-error remain flagged.
F05 | 2026-12-18 | success | a6d6aea3a3dbf619f5e09d332e32c5cbc9f4ec6c | transport | 50311927811 | control/internal/platform/scheduling_test.go | Job 155192127492 passed TestScheduledChurn and TestNativeAdmission with load hysteresis, capacity, stale quarantine, recovery, deferred maintenance, preserved bound grant and removal after release. Native mTLS load reports and three host-route repairs passed with 192 replies and preserved pool isolation. Opt-in at approved generations.
X01 | 2026-12-18 | failure | a6d6aea3a3dbf619f5e09d332e32c5cbc9f4ec6c | assurance | 50311927703 | .github/workflows/assurance.yml | Desktop chrono, glib and proc-macro-error remain flagged.
F06 | 2026-12-18 | success | 60ce8ebd93c0d11f36b9da095c6396634b31aa1d | transport | 50353970851 | lab/revocation.sh | Job 155338280937 passed automatic renewal, same-connection Sync denial under Go race, live UDP and healthy-peer withdrawal in 2505 ms. Partitioned worker removed by 24 s lease plus 3 s tolerance. New access denied. CA cutover, fresh-key recovery and refusal of stale issuer, revoke and rollback verified. Enrolled generations only. Maximum signed lease 900 s. Contract correction passed 50354592629.
X01 | 2026-12-18 | failure | 60ce8ebd93c0d11f36b9da095c6396634b31aa1d | assurance | 50353970835 | .github/workflows/assurance.yml | SEC-2 remains open for desktop chrono, glib and proc-macro-error.
X01 | 2026-12-18 | failure | 8a0766979783ad45f66d95af0c5efb3722c8d8e3 | assurance | 50358948937 | .github/workflows/assurance.yml | Desktop chrono, glib and proc-macro-error remain flagged by SEC-2.
F07 | 2026-12-18 | failure | 8a0766979783ad45f66d95af0c5efb3722c8d8e3 | transport | 50358949111 | lab/revocation.sh | Go race passed. The portal fixture sampled the partitioned namespace during table teardown before systemd fleet qualification.
X01 | 2026-12-18 | failure | 39366dc33ce3d55ed5e4762bebb5306d74a6471d | assurance | 50359968587 | .github/workflows/assurance.yml | SEC-2 still flags desktop chrono, glib and proc-macro-error.
F07 | 2026-12-18 | success | 39366dc33ce3d55ed5e4762bebb5306d74a6471d | transport | 50359968625 | lab/fleet.sh | Job 155359177314 on one disposable Ubuntu runner verified two signed service waves. Controller loss preserved the canary PID, competing ownership failed and an unhealthy canary paused expansion. Interrupted rollback restored relay then control with audited indices, mTLS sync and UDP listener. Stale activation was refused. Go race tests covered logical multi-member retries. Remote SSH and live deployment remain unqualified.
X01 | 2026-12-18 | failure | e7fa24c7784e7a386ba131b03fe73e94fd6d108f | assurance | 50371281111 | .github/workflows/assurance.yml | Desktop chrono, glib and proc-macro-error remain open under SEC-2.
M01 | 2026-12-18 | success | e7fa24c7784e7a386ba131b03fe73e94fd6d108f | transport | 50371281202 | tests/forwarding/paired.rs | Job 155398563795 verified distinct sockets, separate authenticated ingress namespaces and backhauls, active-active replication and active-passive standby. Both modes delivered four unique echoes with stable egress, retirement, rejoin, single and correlated loss and offline rejection. Physical path independence remains unqualified.
X01 | 2026-12-18 | failure | 6f2a8854df93e60b41d13faf5c2ab06655ee6e4d | assurance | 50376337464 | .github/workflows/assurance.yml | Desktop chrono, glib and proc-macro-error remain open under SEC-2.
M02 | 2026-12-18 | success | 6f2a8854df93e60b41d13faf5c2ab06655ee6e4d | transport | 50376337442 | tests/adaptive_pressure.rs | Job 155416168163 verified path shares under individual signals, restoration, 288 repair pressure cases across four traffic classes, 35% prefix ceiling and live two-leg queue feedback through replacement. Benchmark 50376337505 passed nine paired comparisons. See TEST_RESULTS.md for duplication and parity byte counts. Estimates and controlled signals do not qualify physical ISP behavior.
X01 | 2026-12-18 | failure | 9fd8efd5454304d93610d883eba60f4bd16bc4c2 | assurance | 50383270799 | .github/workflows/assurance.yml | Desktop chrono, glib and proc-macro-error remain open under SEC-2.
M03 | 2026-12-18 | success | 9fd8efd5454304d93610d883eba60f4bd16bc4c2 | transport | 50383270816 | tests/forwarding/ordering.rs | Job 155441467827 verified 13 ordered unique deliveries over two legs with one repair, two unrecoverable gaps and one expired tail. No extra deliveries from replay or delayed repair. All 120 permutations, silent timer release, strict deadline edges, 32-packet cap, replay boundaries and sequence exhaustion passed. Benchmark 50383270878 passed the unchanged framing budgets.
X01 | 2026-12-18 | failure | 02f766680747b1611d605b729f99a8ed3181aa7d | assurance | 50410478513 | .github/workflows/assurance.yml | Desktop chrono, glib and proc-macro-error remain open under SEC-2.
M04 | 2026-12-18 | failure | 02f766680747b1611d605b729f99a8ed3181aa7d | transport | 50410478522 | tests/optimization.rs | Delivery checks passed but strict lint rejected the manual multiple test in the erasure fixture.
M04 | 2026-12-18 | success | 3beb0ec755bab307716382d3193521cfcb08522b | transport | 50411721432 | tests/optimization.rs | Job 155539553014 verified all six mode and class ceilings, 368–400 deliveries versus 360 of 400, and 12 versus 8 of 12 authenticated round trips per mode after retiring A in tests/forwarding/modes.rs. Strict lint passed. Fabric setup timed out and job 155544186707 passed on retry. Only the comparison fixture changed since the desktop, Windows service and benchmark source revision 02f7666.
X01 | 2026-12-19 | failure | 119d6a3df1cc4b04d569ccd04b788a07b977019e | assurance | 50419185827 | .github/workflows/assurance.yml | Desktop chrono, glib and proc-macro-error remain open under SEC-2.
S01 | 2026-12-19 | success | 119d6a3df1cc4b04d569ccd04b788a07b977019e | transport | 50419185586 | tests/forwarding/shield.rs | Job 155564890685 rejected a faster alternate game mapping with the same grant, verified a 1 ms marginal challenge, warm two-leg trials, receipt-based commit and rollback with stable origin. Three fresh rounds, deadline, cooldown and strict lint passed. Native UDP setup timed out then passed on retry in job 155568676382.
X01 | 2026-12-19 | failure | 39efe2c52b90a5d0df00d4171570913a0ff2b7c6 | assurance | 50422647836 | .github/workflows/assurance.yml | Existing desktop dependency findings under SEC-2.
S02 | 2026-12-19 | partial | 39efe2c52b90a5d0df00d4171570913a0ff2b7c6 | transport | 50422647887 | tests/forwarding/mobility.rs | Initial run preserved identity but lost 18 inputs during ingress loss. Worst TCP and UDP echo gaps were 916 and 951 ms. Tightened the loss detector and added idle ACK coverage.
X01 | 2026-12-19 | failure | e6cdd54e2bb36866df4f5d91a0011cd00eed24ab | assurance | 50423905856 | .github/workflows/assurance.yml | Desktop chrono, glib and proc-macro-error remain open under SEC-2.
S02 | 2026-12-19 | success | e6cdd54e2bb36866df4f5d91a0011cd00eed24ab | transport | 50423906080 | tests/forwarding/mobility.rs | Job 155580652828 ran concurrent 36-second flows across two source NAT changes, automatic recovery from disabled gateway forwarding and two network changes. Stable QUIC identities, one TCP connection and unchanged UDP peer. TCP 720/720 with a 311 ms maximum echo gap. UDP 715/720 with a 301 ms maximum echo gap. All five losses were in the outage phase. No duplicates.
W06 | 2026-12-19 | failure | 5e36cf04a181a37c798540f77911b93bb2f0d6b4 | desktop | 50428835341 | desktop/qualify.ps1 | Job 155596956836 hit a null in installed-controls.ps1. Retry job 155601200300 failed the first rollback cycle with the candidate desktop still installed and the prior service restored.
X01 | 2026-12-19 | failure | 5e36cf04a181a37c798540f77911b93bb2f0d6b4 | assurance | 50428835319 | .github/workflows/assurance.yml | Desktop chrono, glib and proc-macro-error remain open under SEC-2.
S03 | 2026-12-19 | success | 5e36cf04a181a37c798540f77911b93bb2f0d6b4 | transport | 50428835317 | tests/forwarding/egress_loss.rs | Job 155596956996 verified same-mapping recovery and terminal TCP and UDP loss under relay shutdown. MatchShield rejected 10 changed mapping admissions, returned SessionLost at 48047 ms including detection and required a fresh session. Hosted Linux IPv4, no transparent egress replacement.
S04 | 2026-12-19 | partial | dc29c802150f5ae99e3187ef38ab1eb37740ef33 | transport | 50485624109 | control/internal/platform/grants_test.go | Concurrent mobile renewals, revoked device and stale release. Android 50485624169 passed.
X01 | 2026-12-19 | failure | cb293fdc38bd5657e80d444dd93c54149ea905af | assurance | 50487637831 | .github/workflows/assurance.yml | Existing desktop chrono, glib and proc-macro-error advisories remain under SEC-2.
S04 | 2026-12-19 | success | cb293fdc38bd5657e80d444dd93c54149ea905af | transport | 50487637825 | control/internal/platform/grants_test.go | Job 155783073287 verified overlapping renewal, current release, revocation and stale requests after fresh admission. Windows 50487637802 retained UDP, TCP, adaptive and paired TLS across renewal. Android 50487637812 retained both UDP workers and closed on withdrawal. Desktop 50487637766 passed. Hosted fixtures only.
R01 | 2026-12-19 | failure | 91b293bf8d97b5583658691e1bbf48f68bdb9907 | android | 50491024514 | android/qualification.py | The direct comparison timed out after 20 gameplay replies. Transport 50491024493 and benchmark 50491024533 rejected indexed writes.
X01 | 2026-12-19 | failure | 0846340f5a7fd8fa62ea997391ab7b8b3ebcfebe | assurance | 50545922062 | .github/workflows/assurance.yml | Desktop chrono, glib and proc-macro-error remain open under SEC-2.
R01 | 2026-12-19 | success | b75d25fcb3f46704c33125654999ac3e3c2bf206 | android | 50545638196 | android/qualification.py | API 35 measured eight direct and eight relayed echoes, favored the relay with a 75 ms direct delay and kept session response separate from relay RTT. Windows 50545638198 favored direct across three paths and skipped probes without consent. Transport 50545638181 verified signed bounds and inconclusive fallback. Desktop 50545922079 at 0846340 verified independent expiry. Hosted UDP fixtures only.
X01 | 2026-12-19 | failure | 38849896043eb775de21d985acdf06147de58210 | assurance | 50550296448 | .github/workflows/assurance.yml | Existing desktop chrono, glib and proc-macro-error remain open under SEC-2.
R02 | 2026-12-19 | success | 38849896043eb775de21d985acdf06147de58210 | transport | 50550296402 | tests/forwarding/shield.rs | Job 155977674945 verified live ingress p95 and p99 with one acknowledged trial and one rollback under 45 ms impairment, stable game mapping, stale reports, oscillation, outage, cooldown and bounded send cost. Windows 50550296472 passed ten echoes through the signed eligible slot and zero excluded dials. Benchmark 50550296432 passed. No physical ISP claim.
R03 | 2026-12-19 | success | 0c70eae47032d21e1b6e3c2bdc477c8f1c309ae4 | transport | 50551383669 | control/internal/platform/isp_test.go | Job 155981054082 passed Go race and PostgreSQL fixtures for signed device consent, minimum participation, time windows, fixed, mobile and regional advice, duplicate suppression, opt-out and erasure. Register 50551629860 passed after contract reconciliation on fe28553. Synthetic cohorts only.
X01 | 2026-12-19 | failure | cc342658be181ffafaf83164c75681ab70c2377e | assurance | 50552966026 | .github/workflows/assurance.yml | Desktop chrono, glib and proc-macro-error remain open under SEC-2.
R04 | 2026-12-19 | success | cc342658be181ffafaf83164c75681ab70c2377e | transport | 50552965998 | control/internal/platform/history_test.go | PostgreSQL job 155985963115 verified next-slot pair preference, 75% agreement, stale and incomplete day exclusion, bounded damping and rollback. Five synthetic cases including a repeated reversal gave two hits, one false alarm, one miss and one correct non-warning. Absolute weight error totaled 16 versus deterministic 18. No field accuracy claim.
G01 | 2026-12-19 | partial | c029f96fb803798a51bd90878b972d4167bf5770 | windows | 50555716607 | windows/service/qualify.ps1 | Job 155994560844 measured a disposable signed Windows image and rejected an unsigned executable. Desktop 50555716658 and corrected register 50555716647 passed. No live title qualification.
G01 | 2026-12-19 | partial | cbd7da2f9f08ca6c094dc793054268f44dd6adaf | transport | 50556348875 | control/cmd/routerx-control/discovery_linux_test.go | Job 155996500073 passed Go race, signed discovery, review record negative cases, PostgreSQL publication, synthetic Oceania expansion and grant isolation. Android 50556348782 and WireGuard 50556348900 passed. Ten candidate titles remain unavailable pending actual build verification and client integration.
X01 | 2026-12-19 | failure | cbd7da2f9f08ca6c094dc793054268f44dd6adaf | assurance | 50556348765 | .github/workflows/assurance.yml | Desktop chrono, glib and proc-macro-error remain open under SEC-2.
G01 | 2026-12-20 | partial | 3feb22d95d9052e30a2779539faa203650f6f200 | transport | 50559209283 | control/internal/platform/mobile_identity_test.go | Job 156005652339 passed registry selection and Windows projection tests including package, role, region and platform isolation and exact signed export bytes. WireGuard 50559209289 passed.
G01 | 2026-12-20 | partial | 3feb22d95d9052e30a2779539faa203650f6f200 | android | 50559209186 | android/qualification.py | Job 156005652075 passed API 35 wrong version, publisher and artifact negatives, matching standalone APK, signed gameplay and voice assignment, renewal and withdrawal. No split APK or commercial game claim.
G01 | 2026-12-20 | partial | 6ee130cdd0210255453dcb1c8d359bd15ca16c76 | windows | 50559617330 | windows/service/qualify.ps1 | Job 156006949242 passed signed inventory through explicit and registered paths, same-name replacement, stale and tampered data, service regression and Clippy. Desktop 50559617283 passed. User-mode discovery only. No live routing from inventory alone.
X01 | 2026-12-20 | failure | 6ee130cdd0210255453dcb1c8d359bd15ca16c76 | assurance | 50559617322 | .github/workflows/assurance.yml | Existing desktop chrono, glib and proc-macro-error remain open. Same failure on 3feb22d run 50559209213.
G01 | 2026-12-20 | partial | 37ddd44e62771f12436d054429b17d5a36b26418 | windows | 50574985449 | windows/service/qualify.ps1 | Job 156055241360 passed six Rust tests, Clippy, registered discovery, replacement and tamper negatives and legacy routing. Only the installed UI test changed at 65d0ffb68df89001b9278dac21dbf04e9aaf8b46. Desktop 50576086619 job 156058681574 verified selection, UDP echo and catalog withdrawal with valid grant. Commercial identities pending.
X01 | 2026-12-20 | failure | 37ddd44e62771f12436d054429b17d5a36b26418 | assurance | 50574985419 | .github/workflows/assurance.yml | SEC-2 persists in the unchanged desktop lockfile for chrono, glib and proc-macro-error.
G01 | 2026-12-20 | partial | 90f92217bf65b63d790270332bcc1e855c621346 | android | 50579606304 | android/qualification.py | Job 156069591553 passed API 35 standalone identity, exact reordered splits, missing, substituted and extra split rejection, paid admission, renewal and withdrawal. A live substitution closed four slots. Restoration required explicit reconnect in the same process. Synthetic probes only.
X01 | 2026-12-20 | failure | 90f92217bf65b63d790270332bcc1e855c621346 | assurance | 50579606277 | .github/workflows/assurance.yml | SEC-2 remains open for desktop chrono, glib and proc-macro-error.
G01 | 2026-12-20 | partial | 66e0d68a76610de8bbca40ac121c567e31f7ed30 | android | 50626570658 | android/test_apk_set.py | Job 156215723844 passed five operator tests including replacement across reads and mismatched open files. API 35 repeated standalone and split identity, explicit reconnect, paid renewal and withdrawal. Commercial title review pending.
X01 | 2026-12-20 | failure | 66e0d68a76610de8bbca40ac121c567e31f7ed30 | assurance | 50626570691 | .github/workflows/assurance.yml | SEC-2 persisted for desktop chrono, glib and proc-macro-error.
G02 | 2026-12-20 | partial | 292b2472644c9366371ced2e4f15b9bdcc83a74a | transport | 50630345056 | control/internal/platform/grants_test.go | Job 156227489472 passed shared automatic selection for four categories, stale and ambiguous request rejection, altered catalog rejection, PostgreSQL and paired Android admission. Android 50630345021 passed existing emulator flows. Native automatic selection remains pending.
X01 | 2026-12-20 | failure | 292b2472644c9366371ced2e4f15b9bdcc83a74a | assurance | 50630345042 | .github/workflows/assurance.yml | Existing desktop chrono, glib and proc-macro-error remain open under SEC-2.
G02 | 2026-12-20 | partial | 23876a6cd73dbd24c1cf322e1df11dc6c679216a | transport | 50634051572 | control/internal/catalog/library_test.go | Job 156239164416 passed signed Windows route projection, expiry, automatic and legacy choice separation and Go race suite including platform admission.
G02 | 2026-12-20 | partial | 23876a6cd73dbd24c1cf322e1df11dc6c679216a | android | 50634051750 | android/qualification.py | Job 156239164568 passed stale confirmation rejection, publication tamper and replay negatives, authentication and matchmaking grant pairs, voice restoration at revision 4, renewal and withdrawal on API 35.
W06 | 2026-12-20 | failure | 23876a6cd73dbd24c1cf322e1df11dc6c679216a | desktop | 50634051629 | desktop/qualify.ps1 | Cycle 3 restored service but retained candidate desktop. No installer change claimed.
G02 | 2026-12-20 | failure | 128c3c01b45b005443aefa2a1489069bb486cb5a | desktop | 50635283735 | desktop/installed-controls.ps1 | Installer rollback passed but Boost unavailable after selection. Windows service 50635283778 passed.
G02 | 2026-12-20 | partial | 097768287544ecc88d6cf52c154e6725a1efdddc | windows | 50636687904 | windows/service/src/inventory.rs | Job 156247400465 passed seven service tests including category, protocol, destination, signed revision floor and successor recovery. Single provisioned route.
G02 | 2026-12-20 | partial | 097768287544ecc88d6cf52c154e6725a1efdddc | desktop | 50636687847 | desktop/installed-controls.ps1 | Job 156247399947 passed three installer rollback cycles, installed game selection, UDP echo, live endpoint withdrawal, complete signed replay rejection and later build retirement.
X01 | 2026-12-20 | failure | 097768287544ecc88d6cf52c154e6725a1efdddc | assurance | 50636687884 | .github/workflows/assurance.yml | Desktop chrono, glib and proc-macro-error remain open under SEC-2. Also failed 50634051612 and 50635283775.
G02 | 2026-12-20 | partial | f42b5355e707cbf5f8cbaceaadc58da69be58a39 | windows | 50640069199 | windows/service/src/inventory.rs | Job 156258030093 passed seven tests including signed gameplay priority, oversized first choice, UDP to TCP refresh, companion exclusion, swapped grant, rollback and withdrawal. No installed multi-choice traffic claim.
X01 | 2026-12-20 | failure | f42b5355e707cbf5f8cbaceaadc58da69be58a39 | assurance | 50640069439 | .github/workflows/assurance.yml | SEC-2 persists in desktop lockfile for chrono, glib and proc-macro-error.
G02 | 2026-12-20 | failure | f1a6fba5ccb637f71b5dd03d69857e3e34f7372f | desktop | 50642322512 | desktop/installed-controls.ps1 | Job 156265068592 could not enable Boost after selection and refresh. Windows 50642322491 passed seven tests, Clippy and service qualification. Register 50642322411 passed.
X01 | 2026-12-20 | failure | f1a6fba5ccb637f71b5dd03d69857e3e34f7372f | assurance | 50642322443 | .github/workflows/assurance.yml | Desktop chrono, glib and proc-macro-error remain open under SEC-2.
G02 | 2026-12-20 | partial | 3d55a01628d38b7fda003b49d28310441b7bf7b4 | desktop | 50643196724 | desktop/installed-controls.ps1 | Job 156267834712 passed installed UDP gameplay switching, fresh consent, revision 10 echo, revision 9 rollback rejection and revision 11 retirement. Register 50643196706 passed. Companion forwarding pending.
G02 | 2026-12-20 | partial | 9abcb2881eeed8bcac74b983e9cddc6a74d5adc1 | windows | 50645474364 | windows/service/src/inventory.rs | Job 156274978469 passed seven tests, Clippy and service qualification. Covered changed companion consent, TCP authentication selection, wrong category, duplicate ports, swapped grants and stale routes. Register 50645474330 passed.
G02 | 2026-12-20 | partial | 9abcb2881eeed8bcac74b983e9cddc6a74d5adc1 | desktop | 50645474338 | desktop/installed-controls.ps1 | Job 156274978463 passed signed revision 10 gameplay, authentication, matchmaking and voice UDP replies in one installed session, fresh consent, group shutdown after voice grant removal, rollback rejection and build retirement.
X01 | 2026-12-20 | failure | 9abcb2881eeed8bcac74b983e9cddc6a74d5adc1 | assurance | 50645474308 | .github/workflows/assurance.yml | Desktop chrono, glib and proc-macro-error remain open under SEC-2.
X01 | 2026-12-20 | failure | 4bdd06907e3184d2de281518e34ec855addfc820 | assurance | 50645767359 | .github/workflows/assurance.yml | Desktop chrono, glib and proc-macro-error remain open under SEC-2.
G02 | 2026-12-20 | success | 4bdd06907e3184d2de281518e34ec855addfc820 | android | 50645767472 | android/qualification.py | Job 156275887161 passed signed gameplay plus authentication, matchmaking and voice in successive UDP pairs, stale reservation, altered catalog and replay rejection, renewal and withdrawal. Windows 50645474364 and Desktop 50645474338 passed concurrent companions, protocol matching, fresh consent and revocation. Transport 50630345056 and 50634051572 covered automatic selection and projection. Register 50645767550 passed.
X01 | 2026-12-20 | failure | c59323210700a20df567d0c702b0f06c16d9ef32 | assurance | 50649482803 | .github/workflows/assurance.yml | Desktop chrono, glib and proc-macro-error remain open under SEC-2.
X01 | 2026-12-20 | failure | 367a297c1a4bd9a82a32e6639c63998fe6be60d5 | assurance | 50649620537 | .github/workflows/assurance.yml | Desktop chrono, glib and proc-macro-error remain open under SEC-2.
G03 | 2026-12-20 | partial | 367a297c1a4bd9a82a32e6639c63998fe6be60d5 | windows | 50649620483 | windows/service/examples/ports/direct.rs | Job 156287985308 passed direct UDP updates and 64 KiB TCP transfer peer equality for both game and excluded image over IPv4 and IPv6 loopback during four active flows and after withdrawal. Each family returned 40 gameplay echoes. Register 50649620484 passed.
W06 | 2026-12-20 | failure | 367a297c1a4bd9a82a32e6639c63998fe6be60d5 | desktop | 50649620615 | desktop/qualify.ps1 | Job 156287985764 retained the candidate desktop in rollback cycle three. Retry 156292240283 passed rollback but missed the loading deadline before installed controls.
G03 | 2026-12-20 | partial | c59323210700a20df567d0c702b0f06c16d9ef32 | transport | 50649482833 | control/internal/catalog/sign_test.go | Job 156287560467 passed catalog race tests including signed update and bulk host exclusions, grant denial, duplicate hosts and cross-region target conflicts.
G03 | 2026-12-20 | success | c59323210700a20df567d0c702b0f06c16d9ef32 | android | 50649482697 | android/qualification.py | Job 156287559852 verified direct UDP updates and two 64 KiB downloads across rotating IPv4 DNS answers from the excluded app, active game and disconnected game. Transport 50649482833 validated signed exclusions. Windows 50649620483 verified direct socket peers over IPv4 and IPv6 during play and after teardown. No custom requests added.
W01 | 2026-12-20 | partial | c1e1ec2ca525d6b97120a9a1ac44f27307fe06e6 | driver | 50659145649 | windows/driver/transaction_test.cpp | Job 156317789404 verified the logon SID match, refusal of the same account token with that SID deny-only, original game exit revocation, IPv4 and IPv6 TCP and UDP staging and rollback. No driver load.
W01 | 2026-12-20 | partial | c1e1ec2ca525d6b97120a9a1ac44f27307fe06e6 | windows | 50659145904 | windows/service/qualify.ps1 | Job 156317790168 passed configured TCP and UDP isolation on both families, desktop consent, direct downloads, revocation and service restart. One hosted logon. No live redirect.
W01 | 2026-12-20 | partial | c1e1ec2ca525d6b97120a9a1ac44f27307fe06e6 | desktop | 50659145657 | desktop/installed-controls.ps1 | Job 156317789615 confirmed installed service recovery with no listener before renewed consent, revision 10 switch after consent, clean shutdown and removal.
W01 | 2026-12-20 | partial | ea6331bf04c3649d448d5825c9067d2406ae9534 | driver | 50661512540 | windows/driver/transaction_test.cpp | Job 156325147958 verified rejection of an unsigned fixture and missing driver, process handle revocation and unregistered callouts in IPv4 and IPv6 staging. No driver loaded.
W01 | 2026-12-20 | partial | ea6331bf04c3649d448d5825c9067d2406ae9534 | windows | 50661512571 | windows/service/src/bridge/redirect.rs | Job 156325148475 passed nine tests, Clippy and configured service acceptance. Checked signed driver pin and consent changes, TLS grant and catalog, unsafe destinations and refusal of ordinary IPv4 and IPv6 TCP connections.
W01 | 2026-12-20 | partial | c90e65235bd74a65efbba9c460fc0582ef27441b | windows | 50662257601 | windows/service/qualify.ps1 | Job 156327469756 passed ten tests, Clippy and installed IPv4 and IPv6 signed TCP consent refusal without driver, released listeners and no relay traffic.
W01 | 2026-12-20 | partial | c90e65235bd74a65efbba9c460fc0582ef27441b | driver | 50662257556 | windows/driver/transaction_test.cpp | Job 156327469312 passed BFE staging and rollback checks without loading a driver.
W01 | 2026-12-20 | partial | c90e65235bd74a65efbba9c460fc0582ef27441b | desktop | 50662257611 | desktop/installed-controls.ps1 | Job 156327508321 passed installed recovery and renewed consent before the revision 10 gameplay switch.
W03 | 2026-12-20 | failure | a9401bb832e581d8adad6405bdcec119f0210c31 | windows | 50679186262 | windows/service/qualify.ps1 | Revocation fixture lacked an eligible signed route after redirect revision 23.
W03 | 2026-12-20 | failure | a9401bb832e581d8adad6405bdcec119f0210c31 | desktop | 50679186218 | desktop/installed-controls.ps1 | Installed Boost was unavailable after initial managed game selection.
W03 | 2026-12-20 | partial | 72148ee8ebb46e310a8f05a56f1f4f543b8237cf | windows | 50690860777 | windows/service/qualify.ps1 | Job 156417586534 passed software CNG enrollment, four rejection cases and active device revocation across service restart with the same game and valid revision 24 route. No hardware TPM coverage.
W03 | 2026-12-20 | partial | 72148ee8ebb46e310a8f05a56f1f4f543b8237cf | desktop | 50690860924 | desktop/installed-controls.ps1 | Job 156417587023 passed installed recovery without automatic reconnection, helper exclusion, refresh and reselection, fresh consent before revision 10 echo and downgrade rejection.
W03 | 2026-12-20 | partial | d1ebbb1715a94e3be06d9bc6ff6b39683e266f8c | windows | 50695551934 | windows/service/qualify.ps1 | Job 156432377297 confirmed that denied renewal closed the active Windows route before grant expiry.
W03 | 2026-12-20 | partial | d1ebbb1715a94e3be06d9bc6ff6b39683e266f8c | desktop | 50695551830 | desktop/installed-controls.ps1 | Job 156432376893 passed capped renewal, later extension, stable UDP mapping past the initial deadline and release on disconnect.
W03 | 2026-12-21 | partial | 0d335872b5af16563279a254aba9d35c91cbb89a | windows | 50703579731 | windows/service/qualify.ps1 | Job 156457827600 passed active and idle same-key certificate replacement, withdrawal and restored consent. No key rotation or TPM evidence.
J01 | 2026-12-21 | failure | 2cc0d1ee8417d76eb5b5b239e2d9176fd3d972fd | work-register | 50704808956 | tools/test_work_governance.py | Empty selection correctly rejected. The assertion failed across wrapped PowerShell output.
J01 | 2026-12-21 | success | 61fcd4dff29ad7b11ce2f9d83350aef0d334c0ac | work-register | 50704950303 | tools/test_work_governance.py | Job 156462222175 passed plan binding, discovery renewal, missing evidence rejection, recovery snapshots and receipt regressions.
J02 | 2026-12-21 | success | a8d579a7dc6bf4e425bd61ff18f5ee6f0b5eea2c | work-register | 50705669460 | tools/test_work_review.py | Job 156464493970 passed review and missing, failed, pending and ambiguous check fixtures. The push reported no PR context. Branch protection remains an owner decision.
W03 | 2026-12-21 | success | a26bb6e7702bf625e51bd6cf6d66791ee6e4b3f4 | desktop | 50794245363 | desktop/installed-controls.ps1 | Installed booking renewed one seat through expiry without losing UDP mapping and released it on disconnect.
W03 | 2026-12-21 | success | a26bb6e7702bf625e51bd6cf6d66791ee6e4b3f4 | windows | 50794245592 | windows/service/qualify.ps1 | Software CNG enrollment, replacement, stale IPC rejection, revocation, late renewal and synthetic session isolation passed. Physical logon and TPM remain E02.
W04 | 2026-12-21 | partial | a26bb6e7702bf625e51bd6cf6d66791ee6e4b3f4 | windows | 50794245592 | windows/service/qualify.ps1 | Synthetic sleep reclaimed the UDP port. Same game resumed only after fresh consent and echoed five packets. Network restoration remains open.
W04 | 2026-12-21 | partial | 6e3ca953fa80f59705b289161f67695b6e34aeca | desktop | 50804687299 | desktop/installed-controls.ps1 | Cold start cleared stale state and changed the target hash with the same game running. Reboot pending.
W05 | 2026-12-21 | partial | 6e3ca953fa80f59705b289161f67695b6e34aeca | desktop | 50804687299 | desktop/qualify.ps1 | Default startup remained absent after desktop exit and the automatic service stayed running. Interactive tray and session evidence pending.
W05 | 2026-12-21 | partial | 7dc38b12402fe6209d365ef9be0e556967ccd4bc | desktop | 50818448550 | desktop/qualify.ps1 | Two installed cycles removed only the owned startup value. The runner seeded registry fixtures without clicking the tray.
W04 | 2026-12-21 | partial | 10315382f1d95c6bdca362d3e568002b08ad8304 | desktop | 50823124344 | desktop/installed-controls.ps1 | Live shutdown reclaimed service process, reports and WFP state. Network snapshots matched after repair and uninstall. Actual reboot pending.
W04 | 2026-12-21 | partial | 10315382f1d95c6bdca362d3e568002b08ad8304 | windows | 50823434196 | windows/service/qualify.ps1 | Synthetic suspend released the UDP listener. Five new echoes required fresh approval after resume.
W05 | 2026-12-21 | success | 10315382f1d95c6bdca362d3e568002b08ad8304 | desktop | 50823124344 | desktop/installed-tray.ps1 | Native popup commands and left click via simulated notifications passed on both launches. Startup check persisted independently of SCM. Companion Windows 50823434196 verified consent.
W05 | 2026-12-21 | success | 10315382f1d95c6bdca362d3e568002b08ad8304 | windows | 50823434196 | windows/service/qualify.ps1 | Synthetic session change retired queued on and off commands. Fresh approval survived unrelated session notification. Companion Desktop 50823124344 tested the installed tray. Real logon remains E02.
J03 | 2026-12-21 | failure | e58ad0af6aebb87d46df660680868e06611fa92a | desktop | 50827695162 | desktop/installed-controls.ps1 | After active stop SCM reported Running before discovery publication. The suite stopped before final removal.
J03 | 2026-12-21 | success | e0394932b765d94d475c8c59cda727125f050d46 | desktop | 50829510392 | desktop/driver-free.ps1 | Job 156872787143 confirmed the driver-free archive, installed images, service, modules, driver inventory and removal across clean install, rollback, upgrade and repair.
W04 | 2026-12-21 | success | 5cd35e53f6fffababe6214bf748b114adc932047 | desktop | 50833693321 | desktop/qualify.ps1 | WIN4 simulation stopped both processes, seeded seven reports and verified clean service startup before and after desktop relaunch. Access loss, crash, live stop, repair and removal passed. Companion Windows 50833693198 checked resume. Actual machine reboot untested.
W04 | 2026-12-21 | success | 5cd35e53f6fffababe6214bf748b114adc932047 | windows | 50833693198 | windows/service/qualify.ps1 | Synthetic sleep released the listener. Network and WFP checks passed before fresh approval and after resumed game exit. Desktop 50833693321 covered the simulated boot lifecycle. Physical tests remain separate.
W06 | 2026-12-21 | partial | 9f4b72d9799ede357d6a63f002b18f401e615216 | desktop | 50858995216 | desktop/qualify.ps1 | Job 156975505041 passed unsigned MSIX readback, independent publisher controls with a signed host fixture, key rotation, downgrade rejection and interrupted NSIS recovery. MSI migration, production signing, Store runtime and future driver work remain open.
W06 | 2026-12-21 | partial | c33370217ba79aa3ef019df67f30c2b367dbb42a | desktop | 50862444843 | desktop/qualify.ps1 | Job 156987577421 blocked simulated machine MSI conflicts in both views before upgrade and interrupted recovery. Service PID, image hashes and rollback state stayed intact. NSIS recovery, upgrade and repair passed. Actual MSI migration and signing remain open.
W06 | 2026-12-21 | partial | d99ce9cc32a2065a7938f0ecd2b14a8e15276b1d | desktop | 50868340486 | desktop/qualify-msi.ps1 | Job 157008301553 exercised NSIS removal, two real x64 lab MSIs, overlap and downgrade refusal, transactional rollback, major upgrade, missing desktop repair, removal and NSIS restoration. Verified both hashes, service, marker and network state. Cross-format interruption, real profiles, publisher trust and production migration remain open.
W06 | 2026-12-21 | partial | f26e31bd1e812f6564c75ca8451e12d6d3e86505 | desktop | 50891638288 | desktop/qualify-msi.ps1 | Job 157089122928 exited after real NSIS removal before first MSI. Fresh process restored the pinned predecessor in 1380 ms on this run. Damaged or missing record, installer tamper and replay refused. Network unchanged and full MSI retry passed. No reboot, power loss or production trust claim.
W06 | 2026-12-21 | failure | 17b688c0474def46bdffe8267a5d27f2402b1b16 | desktop | 50903711821 | desktop/msi-lab/service-recovery.ps1 | Job 157130464671 restored both predecessor images and running service after MSI rollback but lost the SCM failure policy.
W06 | 2026-12-21 | partial | 4d2c8ccaf1db49b439f160ff803e26ce3a01f7d0 | desktop | 50906065257 | desktop/msi-lab/service-recovery.ps1 | Job 157138463293 verified NSIS crash policy after MSI rollback, upgrade and repair. Intentional stop stayed stopped. Two restarts observed at 3340 and 15399 ms. Third crash stayed stopped for 18 s. Manual restart and removal passed. One-hour reset checked as configuration only. Production signing remains open.
W06 | 2026-12-21 | partial | ff6ae1b0b65461e3ddd5fc2253d5f1fc8052f007 | desktop | 50910992920 | desktop/msi-lab/device-continuity.ps1 | Job 157155342667 enrolled once on current NSIS. Nineteen checks verified the software CNG key, original certificate and profile through interruption, MSI rollback, upgrade, repair, recovery, removal and NSIS return. Missing relay trust withdrew the offer. Restoration required consent. Physical TPM and production signing remain open.
W06 | 2026-12-21 | partial | 66691f51e1e0f07f7f5f6f2b2035252e3c073811 | desktop | 50915945691 | desktop/msi-lab/revocation.ps1 | Job 157172258073 timed out at WebView2 startup. Unchanged job 157179178146 confirmed a valid offer before local device revocation, then denied routing and enrollment after MSI repair, injected upgrade rollback and restart. Marker survived removal. Two synthetic versions used the current service. No remote revocation claim.
W06 | 2026-12-21 | partial | 165d53ca06edd211fbab933795ce6dd8587b3819 | desktop | 50922261825 | desktop/qualify-msi.ps1 | Job 157193656385 refused modified MSI before execution and passed migration, downgrade refusal, repair and rollback. Local revocation denied routing and enrollment through repair, rollback, restart, upgrade and reinstall. Marker survived uninstall. Synthetic identity only. E01 signing and E02 physical validation open. Future driver separate.
J04 | 2026-12-22 | success | 8f3ab721333b72c890b23161c5b26b6a1b4a875a | transport | 50928423225 | control/internal/transport/pair_test.go | Job 157214334300 passed legacy wire compatibility, bounded inventory, ordered roles, family and delivery matching, malformed offers and downgrade refusal. No activation claim.
W01 | 2026-12-23 | partial | 1d447aee370a162f71264d7c1a9088ba59c7f6e5 | driver | 51450861721 | windows/driver/transaction_test.cpp | Job 158991676895 passed WDK compilation, network driver version admission, incompatible metadata and unsigned trust refusal, INF verification and unsigned catalog generation. No kernel load.
W01 | 2026-12-23 | partial | 1d447aee370a162f71264d7c1a9088ba59c7f6e5 | windows | 51450861812 | windows/service/qualify.ps1 | Job 158991678238 passed release build, unit tests, Clippy and installed service qualification without loading the Native driver.
W01 | 2026-12-23 | partial | 1d447aee370a162f71264d7c1a9088ba59c7f6e5 | desktop | 51450861958 | desktop/qualify.ps1 | Job 158991677989 passed installed desktop qualification with the service version gate. Standard only.
W01 | 2026-12-23 | failure | c3c3dd4cb557c7d5b26dd7f85122065652758fdb | driver | 51452658851 | windows/driver/lifecycle_test.c | Job 158997739459 stopped on C4459 because the simulated device name shadowed DriverEntry local state. No rollback test result.
W01 | 2026-12-23 | partial | c3c3dd4cb557c7d5b26dd7f85122065652758fdb | windows | 51452658783 | windows/service/qualify.ps1 | Job 158997739268 passed installed service regression with redirect refusal in the driver-free environment.
W01 | 2026-12-23 | partial | 7c401e4681409b12c87c091b53b46a4146d41639 | driver | 51452992518 | windows/driver/lifecycle_test.c | Job 158998871803 passed the four simulated startup failures, reverse unload, WDK compilation, BFE fixture and unsigned catalog after fixture rename. No live kernel claim.
W01 | 2026-12-23 | partial | 8750e5016c849c3247cff9898213a70875d11f1f | driver | 51455585541 | windows/driver/transaction_test.cpp | Job 159007683767 passed altered-ID checks and aborted revoked, expired and duplicate-listener transactions. Did not cover ID reuse.
W01 | 2026-12-23 | failure | 70d543e318bdad43679b63b60f03c0427856c760 | driver | 51456020234 | windows/driver/transaction_test.cpp | Job 159009145793 observed the same numeric ID on re-creation under the same key. Reject the old generation even when IDs match.
W01 | 2026-12-23 | partial | 7e05fb77c4449cb1e2252912757b0e17836e0b19 | driver | 51456481675 | windows/driver/transaction_test.cpp | Job 159010693095 passed same-key IPv4 and IPv6 recreation with stale and reused IDs, malformed generation checks and rollback for revocation, expired admission and duplicate listeners. Registration simulated.
W01 | 2026-12-23 | partial | 7e05fb77c4449cb1e2252912757b0e17836e0b19 | windows | 51456481484 | windows/service/qualify.ps1 | Job 159010840136 passed release build, unit tests, Clippy and installed-service qualification without loading the driver.
W01 | 2026-12-23 | partial | 7e05fb77c4449cb1e2252912757b0e17836e0b19 | desktop | 51456482190 | desktop/qualify.ps1 | Job 159010766714 passed Desktop packaging and installed controls. No live Native kernel claim.
W01 | 2026-12-23 | partial | 4e7b8c940296d43c15d5162a8a76226da3d3180f | windows | 51465360891 | windows/service/src/bridge/redirect.rs | Job 159040822537 passed valid signed replacement, coordinated cancellation, simulated registration loss, dual-family TCP and UDP rebinds and installed service qualification.
W01 | 2026-12-23 | partial | 4e7b8c940296d43c15d5162a8a76226da3d3180f | driver | 51465425425 | windows/driver/transaction_test.cpp | Job 159041054434 passed hosted BFE rollback regression. No live driver loading.
W01 | 2026-12-23 | partial | 4e7b8c940296d43c15d5162a8a76226da3d3180f | desktop | 51465360937 | desktop/qualify.ps1 | Job 159040815057 passed packaging and installed controls regression.
W01 | 2026-12-24 | partial | f84dbecf73be2d273ef4b84f8f5b952eb0d4c905 | windows | 51468746548 | windows/service/src/bridge/redirect.rs | Job 159052250547 passed three setup cancellations and six companion conflicts with simulated gates, real sockets and successful retries. Installed qualification passed.
W01 | 2026-12-24 | partial | f84dbecf73be2d273ef4b84f8f5b952eb0d4c905 | driver | 51468783015 | windows/driver/transaction_test.cpp | Job 159052403951 passed hosted driver and BFE regression. No live kernel load.
W01 | 2026-12-24 | partial | f84dbecf73be2d273ef4b84f8f5b952eb0d4c905 | desktop | 51468746248 | desktop/qualify.ps1 | Job 159052248767 passed Desktop packaging and installed controls regression.
W01 | 2026-12-24 | partial | 429c8c365a0ed0a2bfa6379556f40099ea55b29d | windows | 51472671321 | windows/service/src/bridge/redirect/gate_test.rs | Job 159065510275 passed three companion image mismatch denials with live dynamic WFP counts, zero residual filters and sublayers, four-gate retry and teardown during qualify.ps1.
W01 | 2026-12-24 | partial | 429c8c365a0ed0a2bfa6379556f40099ea55b29d | driver | 51472688333 | windows/driver/transaction_test.cpp | Job 159065575057 passed hosted driver and BFE regression without a kernel load.
W01 | 2026-12-24 | partial | 429c8c365a0ed0a2bfa6379556f40099ea55b29d | desktop | 51472671292 | desktop/qualify.ps1 | Job 159065510356 passed Desktop packaging and installed controls with the updated WFP observer.
W01 | 2026-12-24 | partial | 96b803bb151d202a9e0afd064bbe2957636185dd | windows | 51535898000 | windows/service/src/bridge/redirect/gate_test.rs | Job 159272970142 passed exit immediately after an empty BFE commit and during readiness reload. No publication, all siblings dropped, four live admission gates released and retry passed.
W01 | 2026-12-24 | partial | 96b803bb151d202a9e0afd064bbe2957636185dd | desktop | 51535897986 | desktop/qualify.ps1 | Job 159272969813 passed packaging and installed controls on the readiness revision.
W01 | 2026-12-24 | partial | 711d3c91916ef0f19f5253eaac61e1c11d9b99f0 | driver | 51538122275 | windows/driver/transaction_test.cpp | Job 159280223610 passed demand-start service and package path checks, compatibility and trust refusal, lifecycle simulation, staged BFE rollback, cross-logon isolation and unsigned SYS, INF and CAT validation.
W01 | 2026-12-24 | partial | 711d3c91916ef0f19f5253eaac61e1c11d9b99f0 | windows | 51538122316 | windows/service/src/bridge/redirect/gate_test.rs | Job 159280223849 passed oversized authority and image refusal with gate teardown and recovery, post-commit exit before readiness and during reload, Clippy and installed qualification. No active kernel redirects.
W01 | 2026-12-24 | partial | 711d3c91916ef0f19f5253eaac61e1c11d9b99f0 | desktop | 51538122367 | desktop/qualify.ps1 | Job 159280224282 passed packaging, installed controls and Desktop regression checks. No Native kernel load.
W02 | 2026-12-24 | partial | 4b388c07974fe40c563c14f0233b32b6e57f7bd4 | driver | 51544211985 | windows/driver/transaction_test.cpp | Job 159300252227 passed exact five-predicate BFE readback and logon checks for both families and protocols. No live redirect filters.
W02 | 2026-12-24 | partial | fce42dfda916d5afaf23c055f22799dac190b01a | windows | 51544674984 | windows/service/src/bridge/redirect/gate_test.rs | Job 159301760462 passed 22 default tests, live UDP proof turnover, Clippy, installed checks and four-gate cleanup on simulated path, interface and source changes.
W02 | 2026-12-24 | partial | fce42dfda916d5afaf23c055f22799dac190b01a | desktop | 51544675004 | desktop/qualify.ps1 | Job 159301760467 passed installed controls, tray behavior and unchanged route, DNS and adapter inventory through simulated reboot and removal.
W06 | 2026-12-24 | failure | a84099cd1a7475023fd8e0d805acd25a4d593589 | desktop | 51601635327 | desktop/interrupt-upgrade.ps1 | Job 159491595171 passed the combined Native inventory and trust refusal, then failed the Standard interruption fixture because the post-install verification moved into maintenance-common.ps1.
W06 | 2026-12-24 | partial | 34c5f0d6089587d5f4a90d5d6ec9f9e97adea523 | driver | 51602286936 | windows/driver/maintenance/qualify.ps1 | Job 159493743422 passed the initial on-disk Native journal exercise with simulated driver and NSIS operations.
W06 | 2026-12-24 | partial | ba6116ffc9f0b23cefa4c3b148473e3b384df1bb | driver | 51604253518 | windows/driver/maintenance/qualify.ps1 | Job 159500310406 passed WDK, NewDev binding, protected journal and clean WFP inventory. Simulated driver and installer covered partial copies, foreign ownership, repair, rollback, boot fence, interrupted removal and downgrade after reinstall. No kernel load.
W06 | 2026-12-24 | failure | ba6116ffc9f0b23cefa4c3b148473e3b384df1bb | desktop | 51604253377 | desktop/installed-native.ps1 | Job 159500310797 passed pinned NSIS restoration, interrupted Standard recovery, MSI revocation and Native coordinator install. Direct maintenance probe saw a zero exit and failed before repair.
W06 | 2026-12-24 | partial | 7d5e09f64aaadeb5d02ec85758b1093e77eeba15 | desktop | 51606918452 | desktop/installed-native.ps1 | Job 159509234808 passed Native package rejection, real predecessor rollback, direct NSIS denials with exit 74 and stable PID, revoked identity and startup retention through repair, removal and Standard negative inventory. Simulated driver only. E01 E02 P02 remain open.
X02 | 2026-12-24 | failure | 793ada698041791bc91682199b4e0e725da7ce4d | assurance | 51612956805 | .github/workflows/assurance.yml | Job 159529516668 failed the dependency advisory step for Desktop chrono, glib and proc-macro-error. Platform checks in X02_COVERAGE.md are supplemental only.
X04 | 2026-12-24 | partial | 70cb0c5a8ebba29d061af1debc67eb8d2c8c0dae | inventory | 51656159075 | tools/verify_distribution.py | Jobs 159673930959 and 159674782472 passed 29 draft readbacks, 13 private delivery bundles, 37 kit files and six packages. See X04_COVERAGE.md. 25 of 406 delivery inputs need specific decisions. E07 review, E01 signed files and E08 approval pending.
X02 | 2026-12-24 | failure | f3aad0abbb36176eba27f3aaff814f8621e907c8 | assurance | 51663417009 | .github/workflows/assurance.yml | Job 159697946604 passed full history classification and Windows target checks. Full advisory gate failed SEC-2. See X02_COVERAGE.md for supplemental platform runs at bae81e3.
X01 | 2026-12-24 | success | d4e1def6b869e8f22393e3ed4a5b01cc4cb9f03c | assurance | 51668787544 | .github/workflows/assurance.yml | Job 159715714102 passed full recursive scan including 380 Desktop Cargo packages and Windows target scan of 219 third-party dependencies. No suppressed advisories. See X01_COVERAGE.md for installed packaging and independent inventory.
X02 | 2026-12-24 | success | d4e1def6b869e8f22393e3ed4a5b01cc4cb9f03c | assurance | 51668787544 | .github/workflows/assurance.yml | Job 159715714102 passed history and both dependency gates. Windows 51668948751, driver 51668953598, Android 51668787476 and Desktop 51668787578 passed native boundary, expiry, authorization and replay checks. See X02_COVERAGE.md.
X03 | 2026-12-25 | partial | 50b0fad56917424c7d9a1a51cc463d66ab1e169d | assurance | 51690094396 | .github/workflows/assurance.yml | Transport 51690094354 passed resource checks. Windows 51690094445 failed the retained TLS origin read after aborting the listener during Auto recovery.
X03 | 2026-12-25 | success | 5d0d97cf76354b45e74523dd5613449fc2daad30 | assurance | 51695461223 | .github/workflows/assurance.yml | Audit 159803923656 passed. Transport 51695461246 verified admission, stalled writes, refusal, invalid identities, descriptor recovery and memory ceilings. Windows 51695461280 verified Auto retained streams, QUIC recovery and paired revocation. See X03_COVERAGE.md.
X05 | 2026-12-25 | success | 9fa856defe05361be963508395a0b7fb0ef386f5 | assurance | 51757411137 | .github/workflows/assurance.yml | Audit 160004350688 passed. Transport 51757411213 job 160004351417 verified private credential access, release key separation, signed revision continuity, planned rotation, live withdrawal and recovery with 32/32 game replies. Android 51757411105 passed. See X05_COVERAGE.md for failure history and documentation-only gap.
V01 | 2026-12-25 | success | 5a7757b8e0f2fb03a92b71b6a987eae7aac4d199 | transport | 51763062917 | tests/forwarding/impairment.rs | Job 160022557759 passed seeded loss, burst, duplication, ordering, delay, jitter and FIFO pressure with 56/80 direct, 56/80 single, 80/80 dual and 4/4 recovery each. IPv6 asymmetric TBF 32/32, DNS recovery, NAT rebind, two MTU trials and independent link rejoin passed. See V01_COVERAGE.md for losses and limits.
V02 | 2026-12-25 | success | 089a3e18026c4e81698723fbf47c58da21fba7da | transport | 51766221717 | lab/recovery.sh | Job 160032689536 passed concurrent mesh partition, controller and node crashes, snapshot restore, expired certificate rejection, enrollment negatives, generation 3 rollback, rejoin and isolation. 609/609 logical replies with 166 retries. Six overlays withdrawn and seven namespaces drained. See V02_COVERAGE.md.
V03 | 2026-12-25 | success | b5fcb9d306fd56ec494c9235dfe0d04c87c16f5e | transport | 51789562013 | control/internal/catalog/contract_test.go | Canonical catalog round trips, request bounds, installer recovery, frame and packet properties plus V01 and V02 regressions.
V03 | 2026-12-25 | success | b5fcb9d306fd56ec494c9235dfe0d04c87c16f5e | android | 51789562061 | android/app/src/androidTest/java/net/routerx/mobile/IdentityTest.kt | Native route pairs and three emulator instrumentation tests including incomplete JNI profiles.
V03 | 2026-12-25 | success | f10d41f5baa6919f510051b764981270061b5963 | windows | 51794554149 | windows/service/qualify.ps1 | Real SCM test held worker through a single stop request and verified pending before release and stopped after cleanup.
V03 | 2026-12-25 | success | f10d41f5baa6919f510051b764981270061b5963 | desktop | 51794554171 | desktop/installed-controls.ps1 | Installed recovery, fresh consent, active shutdown, withdrawal, booking and packaging passed with unchanged assertions. See V03_COVERAGE.md.
V04 | 2026-12-25 | failure | 404804e8bf56a0eb9b303aa360856ae140eccef2 | transport | 51798973646 | lab/v04_peer.py | Python SSL reason was absent on the incompatible offer. Fixture raised TypeError.
V04 | 2026-12-25 | failure | 4a624ec2f6cd5e03a7eac9d8c0aff690454eb92e | transport | 51800420359 | lab/v04_peer.py | Fixture assumed an alert before ServerHello. Read the decoded alert after handshake processing.
V04 | 2026-12-25 | success | 1e655f74355f004ace491ae106a49d564b313fc6 | transport | 51801896808 | lab/v04_peer.py | 240 profile decisions and ten independent TLS cases across both families. V01–V03 and native UDP passed. Visual comparison 51803269123 at this SHA. See V04_COVERAGE.md.
V04 | 2026-12-25 | success | 404804e8bf56a0eb9b303aa360856ae140eccef2 | desktop | 51799015881 | desktop/qualify.ps1 | Installed upgrade and rollback, revoked reinstall and 10 desktop comparisons in 51803269123. Identical client inputs through 1e655f7.
V04 | 2026-12-25 | success | 404804e8bf56a0eb9b303aa360856ae140eccef2 | android | 51799019990 | android/qualification.py | API 35 emulator IPv4, IPv6, transit, dual and personal scenarios plus 22 comparisons in 51803269123. Identical client inputs through 1e655f7.
V05 | 2026-12-25 | failure | f9f53433790d8e6ec664b83381f5cea29e168b55 | benchmark | 51805680058 | tools/compare_frames.py | Historical economy and shared 64 p50 and shared 256 p95 exceeded limits by 6, 5 and 3 ns. Paired relay job passed.
V05 | 2026-12-25 | success | 60252173cd9bddb927781a0802f8463fa7f72bd2 | benchmark | 51806382479 | tools/v05_relay.py | Both frame baselines passed. Four paired signed runs, 480000 correct measured candidate replies, zero sampled RSS growth. See V05_COVERAGE.md.
V05 | 2026-12-25 | success | 60252173cd9bddb927781a0802f8463fa7f72bd2 | transport | 51806382661 | lab/verify.sh | All 575 logical replies delivered during failover. Worst service gap 161.9 ms. Six overlays withdrawn and seven namespaces removed.
V05 | 2026-12-25 | success | 60252173cd9bddb927781a0802f8463fa7f72bd2 | windows | 51806382445 | windows/service/qualify.ps1 | Windows service qualification passed with the optimized decoder and existing cleanup checks.
V05 | 2026-12-25 | success | 60252173cd9bddb927781a0802f8463fa7f72bd2 | desktop | 51806382489 | desktop/startup.ps1 | Six warm and four fresh launches under three seconds, slowest candidate 573 ms. Installed client qualification passed.
V05 | 2026-12-25 | success | 60252173cd9bddb927781a0802f8463fa7f72bd2 | android | 51806382546 | android/v05_startup.py | Six process-cold release launches under three seconds, idle counters and existing API 35 emulator qualification. Physical battery remains E03.
V06 | 2026-12-25 | success | 68bfb2143eaa16f603877e42ea40f19589a90ef6 | qualification | 51828863657 | tools/qualification.py | Three platforms, 12 workflows and 15 producer jobs at one SHA. All five candidate jobs passed. Incomplete control 51825785706 failed closed. See V06_COVERAGE.md.
J05 | 2026-12-26 | success | 4f8c3bf564bf60321653a40a99b47ee81004d439 | transport | 51923327650 | control/internal/syncer/pair_linux_test.go | Job 160535525305 verified two live enrolled sessions, signed IPv4 and managed IPv6 scope, generation and revocation denial, single use under race, cancellation, bounded resources and redacted events. No adapter traffic. See J05_COVERAGE.md.
J06 | 2026-12-26 | success | 638d530c59e1007f05fdb4db7bea53bb47d4ca65 | transport | 51927507407 | control/internal/syncer/comparison_linux_test.go | Job 160548778696 passed Go race coverage for legacy and explicit pair offers, stream mismatch, malformed frames, duplicate and timeout classification. All three jobs passed.
J06 | 2026-12-26 | success | 638d530c59e1007f05fdb4db7bea53bb47d4ca65 | wireguard | 51927507326 | control/internal/syncer/interop_linux_test.go | Job 160548778138 passed 21 enrolled IPv4 scenarios over kernel WireGuard, QUIC DATAGRAM and TLS streams. All three carriers delivered 4/4 each way. Duplicate replacement returned 3/4 unique, withheld return 0/4. All 21 cleanup checks reported zero residual routes, leases and listeners. See J06_COVERAGE.md.
J07 | 2026-12-26 | success | 9b4f87da1509f8f36b756ea0f53c600732a74e87 | transport | 51931109503 | control/internal/syncer/decision_linux_test.go | Job 160560111100 passed enrolled decision, frozen workload, budget and deterministic tie tests. 30 gate cases and 129 return counts. Stable 40 ms beat 20 ms with three consecutive losses. Inconclusive below 100 replies. Synthetic only. See J07_COVERAGE.md.
J08 | 2026-12-26 | partial | 207414e63154a70ba47a1aefadf66aa8e781265b | transport | 51934466969 | web/portal.spec.ts | Initial CLI and web checks passed. Contract inventory corrected after separate register failure 51934466919.
J08 | 2026-12-26 | partial | 6a8d25d8c1f82b1928c9f51d039700d917948607 | transport | 51935743337 | web/portal.spec.ts | Operator TLS fixture, scheduler transitions, redaction and enrolled publication. Additional profile and language checks pending at this revision.
J08 | 2026-12-26 | failure | b9ff82119a5a514eb93952a8899290804aec2257 | transport | 51936881416 | control/internal/syncer/operator_linux_test.go | Go vet rejected the direct error-returning cleanup callback. Fixed in 8e8e19b.
H02 | 2026-12-26 | success | 8e8e19bf03cab942c4095648156c1e1292fecd0e | transport | 51937179974 | web/portal.spec.ts | Signed route inspector, report expiry, partial outage, enrollment action, capacity, traffic and suppressed ISP cohorts. See H02_COVERAGE.md.
H03 | 2026-12-26 | success | 8e8e19bf03cab942c4095648156c1e1292fecd0e | transport | 51937179974 | web/portal.spec.ts | Bilingual incident lifecycle, scheduler state, rules status, impact preview, denied roles and reversal from 47 to 50. See H03_COVERAGE.md.
J08 | 2026-12-26 | success | 8e8e19bf03cab942c4095648156c1e1292fecd0e | transport | 51937179974 | web/portal.spec.ts | After H02 and H03, authenticated CLI and portal, operator isolation, both directions, retest, refusal and redacted export. TestEnrolledOperatorFlow binds HTTPS to enrolled sessions using synthetic measurements. See J08_COVERAGE.md.
J09 | 2026-12-26 | success | 7d10620981e99d2cb43dfb8d8f47d3accbe77ada | transport | 51946396638 | control/internal/syncer/activation_linux_test.go | F03 enrolled controller, independent signatures, concurrent spend, both directions, rollback and retest continuity. 20 hosted cases with injected adapters. See J09_COVERAGE.md.
J10 | 2026-12-26 | success | 96063a9fa5d601fe929650ec32005251e488c726 | transport | 51950880690 | control/internal/syncer/failover_linux_test.go | Job 160622382602 passed 12 cases covering ranked warm paths, correlated loss, cooldown, identity, terminal reconnect, operator isolation and 46 endpoint closures. See J10_COVERAGE.md.
J11 | 2026-12-26 | success | 135635d3903af1e64e81217b07e1f960ecbe4e33 | transport | 51955788097 | control/internal/syncer/decision_linux_test.go | Job 160637795270 rejected both undelivered datagrams and incompatible TLS, recovered with healthy evidence and retained authorization and capacity checks. All three jobs passed. See J11_COVERAGE.md.
J11 | 2026-12-26 | success | 135635d3903af1e64e81217b07e1f960ecbe4e33 | wireguard | 51955788023 | control/internal/syncer/qualification_linux_test.go | Job 160637699132 passed five isolated stacks and 43 cleanup checks including TestHostedPair, silent UDP loss, identity, MTU, NAT, saturation and matched 128-request comparisons. See J11_COVERAGE.md.
D01 | 2026-12-26 | success | 66f8edcc364650054c0e9ddf731e2504786cc926 | transport | 51960934669 | control/internal/platform/mobile_tcp_test.go | Three hosted jobs passed. Signed Android build and TCP assignment, cross-scope proof refusal, stalled sink cleanup, server greeting and half-close on IPv4 and IPv6. Assurance 51960934654 passed after dependency remediation.
D01 | 2026-12-26 | success | 66f8edcc364650054c0e9ddf731e2504786cc926 | android | 51960934665 | android/qualification.py | Job 160653829087 passed 14 native tests and API 35. Signed wrong APK and UDP proof refused. Server-first 512 KiB each way, both FIN orders, reset recovery, live cancellation, same-tuple direct exclusion and UDP regressions passed. Physical E03 separate. See D01_COVERAGE.md.
J12 | 2026-12-26 | partial | eb09edfca456f2be5dd92bcb708307cf511fc6d5 | windows | 51966228197 | windows/service/qualify.ps1 | Initial profile and listener checks, lease renewal and withdrawal passed. OS cost detection and authenticated override fixture pending at this revision.
J12 | 2026-12-26 | partial | eb09edfca456f2be5dd92bcb708307cf511fc6d5 | android | 51966228221 | android/qualification.py | Native permission, two one-action starts and companion traffic passed. Follow-up removes a repeated catalog request and checks withdrawn approval after selection.
J12 | 2026-12-26 | success | aab3ae89436d5fb05afdc211892c7f93ce7aed00 | windows | 51969403724 | windows/service/qualify.ps1 | Job 160680606822 passed the network cost and capability matrix, denied an authenticated fixed-booking comparison, then echoed on fresh consent. Renewal, key rotation and session withdrawal passed. Installed Desktop 51969403623 confirmed booking and release.
J12 | 2026-12-26 | success | aab3ae89436d5fb05afdc211892c7f93ce7aed00 | android | 51969403681 | android/qualification.py | Job 160680606806 passed 14 native tests, API 35 consent cancellation, stale approval refusal, two signed split-build Auto starts, waiting before game replies, companion delivery, cleanup and D01. See J12_COVERAGE.md.
T04 | 2026-12-26 | success | eaa2a8a5e4dc938d762c322ce8a79bff15e96f5e | transport | 51975926805 | src/selection.rs | Job 160701256703 passed 49 core tests including four selection checks for ordered fallback, stale and late evidence, resource pressure, recovery and redacted diagnostics. Native UDP and fabric comparison passed independently.
T04 | 2026-12-26 | success | eaa2a8a5e4dc938d762c322ce8a79bff15e96f5e | windows | 51975926662 | windows/service/examples/fixture.rs | Job 160701146933 measured third setup at 407 ms against static 1210 ms. Refusal reached no TLS origin. Active stream survived, fresh QUIC recovered and paired revocation passed.
T04 | 2026-12-26 | success | eaa2a8a5e4dc938d762c322ce8a79bff15e96f5e | android | 51975926826 | android/qualification.py | Job 160701180186 passed 14 native tests and API 35. Wrong alternate denied. UDP sink to TLS origin 652.2 ms, 512 KiB each way, QUIC recovery with TLS stopped, disconnect and AUTO1 passed.
T04 | 2026-12-26 | success | eaa2a8a5e4dc938d762c322ce8a79bff15e96f5e | benchmark | 51975926744 | tools/v05_relay.py | Jobs 160701147187 and 160701147422 passed both frame baselines and four one-core relay pairs. CPU 48.5 to 48.625 us per exchange, peak 7546 to 7662 KiB, median growth zero. See T04_COVERAGE.md.
J13 | 2026-12-26 | success | 44461fe8b876e722417e6671cd94d515cac15040 | transport | 51982965308 | control/internal/syncer/auto_linux_test.go | Job 160723561404 passed TestAutoQualification under race detection. 12 concurrent connects shared one trial with 128 returns and 13 independent echoes including reuse. Expiry, cancellation, paused authority, generation replacement and 20 limited retries passed. Zero live sockets or invitations. See J13_COVERAGE.md.
J14 | 2026-12-26 | success | 4012971d100e80ba82a46934bd788d2b749c55bf | transport | 51994201918 | src/routing/auto.rs | Job 160759171401 passed matched_choices and independent_gates. Three paired rounds selected 90 and independent 91, preferred direct on no gain and offered direct on insufficient, stale or exhausted evidence. No activation or billing authority. See J14_COVERAGE.md.
B02 | 2026-12-26 | partial | a1cbe59ea723f0141d7be84790e9b12c9780b588 | transport | 51998588792 | control/internal/platform/windows_booking_test.go | Race suite and managed report reconciliation passed. Installed checkout skipped on regular push. Register 51998588717 required contract documentation corrected at 977449e.
B02 | 2026-12-26 | failure | 977449e68548d567e104cdd348d72b2a63eafe38 | transport | 51999135501 | lab/systemd.sh | Installed 32 echoes passed, SQL readback targeted a database provisioned only later. Corrected to disposable checkout database at eb4891f.
B02 | 2026-12-26 | failure | eb4891f3fac1e5992dc29e4fdfcab055b6a7b2e3 | transport | 52000816613 | lab/systemd.sh | Exact installed 3072 bytes each direction and reversal passed. Archive restore producer failed with broken pipe. Use protected input descriptor and verify restored meter schema.
B02 | 2026-12-26 | success | e3362fe15abaef8ab97bb58a484604a1ca1d1229 | transport | 52003718856 | lab/systemd.sh | Job 160789720630 passed installed 3072 payload bytes each way, unrelated peer zero, renewal, worker loss, payment reversal and restored schema. Platform race suite covered seat contention, expiry, downgrade, late reports and duplicate events. See B02_COVERAGE.md.
D03 | 2026-12-26 | failure | bb6fe336c9029e1d6beff1da247216461dcf7c64 | android | 52006593484 | android/qualification.py | Native enrollment checks reached the rejection UI in Persian. Fixture incorrectly expected English across force-stop. Kept DER and tunnel assertions and used default locale at f0620a6.
D03 | 2026-12-26 | success | f0620a67a2bda797a29c74686bd7612f6105e390 | android | 52009012716 | android/qualification.py | Job 160806737307 passed 14 native and four instrumentation tests, managed renewal, interruption recovery, changed pin, removal, rollback and permission denial on API 35. D01 and AUTO1 passed. See D03_COVERAGE.md.
D03 | 2026-12-26 | success | bb6fe336c9029e1d6beff1da247216461dcf7c64 | transport | 52006593437 | control/internal/platform/phone_test.go | Job 160798901615 passed operator enrollment, expiry, shortened successor, cross-player, replay and revocation tests under race detection. Only emulator locale assertions changed at f0620a6. Companion Android 52009012716 passed.
D02 | 2026-12-26 | success | 1d10f98d9e418fbcbac175446b345d7b4d87bce9 | android | 52014618709 | android/qualification.py | Job 160824711267 passed 14 native tests and API 35. Three signed UDP destinations across IPv4 and IPv6 carried 1150 bytes each alongside TCP. Wrong proof rejected, aggregate 3/3, both addresses removed, UID isolation, DNS rotation, consent and Doze expiry passed. See D02_COVERAGE.md.
D04 | 2026-12-26 | success | e8c3d1e139c9aad3abd66d441b9c26d6577f739a | android | 52018346847 | android/qualification.py | Job 160836618906 passed 14 native tests, Kotlin recovery checks and API 35. Mixed rebind, process death and new PID, explicit reconnect, foreground notification removal, VPN revocation and denial, Data saver, Doze retention and suspended expiry passed. Physical E03 separate. See D04_COVERAGE.md.
D05 | 2026-12-26 | failure | cf9f2bcf51ad899a4662c894198977f32496c5f3 | android | 52022088198 | android/distribution.py | Exact release APK ABI inventory failed before migration. Added Gradle ABI filters for both supported targets and retained the strict check.
D05 | 2026-12-26 | success | 8fb9578f86e083afdc81d2b1d91ba2eb20dcc98c | android | 52022591914 | android/distribution.py | Mobile job 160850154952 and all seven x86_64 migration jobs passed on APIs 29 through 35. APK and AAB signatures, ELF targets and alignment, interrupted install, upgrade, tamper, wrong signer and downgrade rejection, revoke, forward recovery and clean reinstall passed. E01 and E03 remain external. See D05_COVERAGE.md.
I01 | 2026-12-27 | success | 7b402663f17ff22c5335e29d4cc8b9301548e3c4 | transport | 52032273406 | control/internal/platform/cohort_test.go | TestObservationContract, TestControllerCohort, TestNativeAdmission and TestPlatformHTTP passed. Verified absent, conflicting and stale inputs, consent erasure, grant pinning, identifying-field denial and authenticated browser weighting. Monitoring 52030922681 passed. See I01_COVERAGE.md.
I02 | 2026-12-27 | success | 7b402663f17ff22c5335e29d4cc8b9301548e3c4 | transport | 52032273406 | control/internal/advisor/recordings_test.go | TestProviders, TestRecordedFailures and TestGuard passed across all four formats with malformed, injected, blocked, oversized, rate-limited and timed-out responses. Synthetic HTTP only. Monitoring 52030922681 passed. See I02_COVERAGE.md.
I03 | 2026-12-27 | success | 7b402663f17ff22c5335e29d4cc8b9301548e3c4 | transport | 52032273406 | control/internal/advisor/guidance_test.go | TestAdviceBoundaries, TestHistoryDamping and TestPlatformHTTP passed. Reviewed five recommendation domains, confidence denials, cooldown, revision, audit retention and rollback. Monitoring 52030922681 passed. See I03_COVERAGE.md.
I04 | 2026-12-27 | success | 7b402663f17ff22c5335e29d4cc8b9301548e3c4 | transport | 52032273406 | lab/checkout.py | TestControlledRecovery passed with transaction abort, authorization, target and generation denial and recovery. Installed 32/32 in 0.264 seconds during the stall with deterministic weight 53, 3072 bytes each way and zero wrong-peer delivery. Monitoring 52030922681 passed. See I04_COVERAGE.md.
B01 | 2026-12-27 | success | 12409dc371e3d015aa2eb55f1b17f9fd7e9d2451 | transport | 52036116807 | control/internal/platform/accounts_rpc_test.go | TestCommercialV1 covered TLS gRPC and HTTPS sessions, recovery, role and device denial, v1 migration and replay. See B01_AFTER.md.
B03 | 2026-12-27 | success | d4cf3a0c41182ef2cbc48837c527114302145029 | transport | 52037445437 | control/internal/platform/gateways_test.go | TestGatewayContracts and TestUncertainCheckout covered six provider contracts, callback replay, exact amounts, two reversal paths and timeout isolation. E06 pending. See B03_AFTER.md.
B04 | 2026-12-27 | success | e83d6a34acfdd8874c656e8a7d0bc5538a3cc475 | transport | 52039527509 | control/internal/platform/billing_test.go | TestBillingLifecycle and portal.spec.ts passed calendar terms, exact Toman totals, retry and promotion rules, campaign caps, reward reversal, receipts and inbox. See B04_AFTER.md.
B05 | 2026-12-27 | success | e83d6a34acfdd8874c656e8a7d0bc5538a3cc475 | transport | 52039527509 | control/internal/platform/support_test.go | TestSupportAndRelief and portal.spec.ts covered scoped replies, diagnostics consent, closure, retries, incident approval and single credit. See B05_AFTER.md.
L01 | 2026-12-27 | success | 521cbd3975c6ad44ce271291bfac26a8c7d7885f | transport | 52108206507 | lab/systemd.sh | Rejected an invalid CA pin, duplicate administrator and conflicting ProtectSystem drop-in. All four roles passed effective privilege checks. See L01_AFTER.md.
L02 | 2026-12-27 | success | 521cbd3975c6ad44ce271291bfac26a8c7d7885f | transport | 52108206507 | lab/systemd.sh | Reconciled exact direct packages for four native roles. Checked two relay profiles, six logical agents and monitored services with signed inputs. See L02_AFTER.md.
L02 | 2026-12-27 | success | 1f34f32eaa04b44927917c9d2b4defbf9d5ee941 | monitoring | 52104897686 | monitoring/verify.py | Verified exact package staging, 8 panels, 12 query results and authenticated observer recovery.
L02 | 2026-12-27 | success | 0d220e7d8d0076ba8651b040840efce6e1b4cc08 | inventory | 52111238577 | .github/workflows/inventory.yml | Verified signed-input staging tests, packaged native helpers and independent inventory checks.
L03 | 2026-12-27 | success | 521cbd3975c6ad44ce271291bfac26a8c7d7885f | transport | 52108206507 | lab/systemd.sh | Exercised dry runs, repair, interruption, rollback and removal. A failed signed node upgrade restored its previous image and authorized route. See L03_AFTER.md.
L04 | 2026-12-27 | success | 521cbd3975c6ad44ce271291bfac26a8c7d7885f | transport | 52108206507 | lab/systemd.sh | Recovered the encrypted database and issuer in 762 ms. Interrupted reversal, four-index rollback and replay took 347 ms with the catalog digest and marker intact. See L04_AFTER.md.
L05 | 2026-12-27 | success | 521cbd3975c6ad44ce271291bfac26a8c7d7885f | transport | 52108206507 | lab/enrolled-game.sh | Received 32 of 32 authenticated replies, withdrew both generation-four links and deleted the namespaces. Retried the sixth node after wrong-authority rejection without changing the peer generation. See L05_AFTER.md.
O01 | 2026-12-27 | success | 81c1a1d9d4e19472bc294b1efd752fc625eba1d2 | transport | 52115318299 | control/internal/observe/trace_test.go | Four mTLS spans, OTLP privacy, inherited sampling and stalled export passed. Median sampled 1010 ns. Native receipt and regression companions 52115318268, 52115318312, 52115318302 and benchmark 52115318401. See O01_COVERAGE.md.
O02 | 2026-12-27 | success | 7e4e59e5c3c18f97013845ee83c824c01797b22a | transport | 52118815381 | control/internal/platform/telemetry_test.go | Verified bounded monitoring requests, 21 series, expired link cleanup and admission recovery. Signed ISP consent, deletion, withdrawal under load and PromQL objectives. See O02_COVERAGE.md.
O02 | 2026-12-27 | success | 7e4e59e5c3c18f97013845ee83c824c01797b22a | monitoring | 52118815416 | monitoring/verify_scrape.py | Installed observer enforced label and resource budgets, recovered authenticated measurements and loaded two service objective rules. Eight Grafana panels and twelve queries passed.
O03 | 2026-12-27 | success | a4eb5402b46f17ec887c140ca71885fb4e8d10f9 | monitoring | 52123725812 | monitoring/verify_incidents.py | Six state tests and installed mTLS delivery with correlation, stale and missing credentials, retry, rollback and resource limits. Native observer restart and fresh scrape passed. Assurance 52123789278. See O03_COVERAGE.md.
H01 | 2026-12-27 | failure | 145071c37a29573b475fb6a3b893d20ce82bafc0 | transport | 52126393181 | web/portal.spec.ts | Browser test used a duplicate download declaration. Corrected binding and asserted downloaded journal fields.
H01 | 2026-12-27 | success | 4f53dead6e98c225c41f27f0600075f37b92d488 | transport | 52127148005 | control/internal/platform/operators_test.go | Scoped grants, expiry, TLS revocation, credit concurrency and rollback, signed catalog and browser audit export. Source assurance 52127147852 and Android 52127147892 passed. See H01_COVERAGE.md.
H04 | 2026-12-27 | failure | c7a9bf0a90bce8afa2a903a0795d708964e04cd1 | transport | 52131022746 | control/internal/platform/releases_test.go | Vet rejected an unused test import. Removed import and covered halt with a pending successor.
H04 | 2026-12-27 | success | fabc39d704efd1cb7fdbfd0edd17ac37a40ba665 | transport | 52131507117 | control/internal/platform/releases_test.go | Confirm H04 register. H01 and H04 scope ends here. G01 remains partial pending separate authorization and reviewed commercial title evidence. Hold H05, J15-J18, redesign and release work. See H04_COVERAGE.md.

G01 | 2026-12-27 | partial | 26081268b9c98726a2157ee99a20bf6742edefb6 | transport | 52165829348 | control/internal/catalog/library_test.go | Job 161309180832 passed signed delta reconstruction, expiry, replay, scoped retirement and admission tests. No commercial enrollment.
G01 | 2026-12-27 | partial | 26081268b9c98726a2157ee99a20bf6742edefb6 | windows | 52165829477 | windows/service/qualify.ps1 | Job 161309181056 passed Steam hint parsing, signed fixture publisher checks and interrupted pair recovery. No real launcher qualification.
G01 | 2026-12-27 | partial | 26081268b9c98726a2157ee99a20bf6742edefb6 | android | 52165829388 | android/qualification.py | Job 161311809179 passed split replacement, withdrawal and seven closed slots. Emulator and disposable identities only.

W06 | 2026-12-27 | failure | f6ff7c10140485a7bd90e4c8bdcc5bcdd7f1559a | desktop | 52179012907 | desktop/msi-lab/revocation.ps1 | Job 161351757684 passed both repairs and startup. Revoked rollback stopped with 1921 before the required injected failure. See NATIVE_INVENTORY_AUDIT.md for the separate later cancellation.
W01 | 2026-12-27 | partial | 99cd5ea8e6bf4c5d7528cf608c96fc83aeb1d3ed | driver | 52186626132 | windows/driver/build.ps1 | Job 161376406905 checked service and package path, rejected mismatched and exited processes and rolled back transactions. No kernel load.
W01 | 2026-12-27 | partial | 99cd5ea8e6bf4c5d7528cf608c96fc83aeb1d3ed | windows | 52186622421 | windows/service/qualify.ps1 | Job 161376394861 checked handle loss, oversized input, four-gate cleanup and SCM stop under held scan. E01 and E02 pending.
W01 | 2026-12-27 | partial | 99cd5ea8e6bf4c5d7528cf608c96fc83aeb1d3ed | desktop | 52186517435 | desktop/qualify.ps1 | Job 161376039031 verified configured controls and driver-free baseline. Signed binding remains open.
W02 | 2026-12-27 | partial | 99cd5ea8e6bf4c5d7528cf608c96fc83aeb1d3ed | driver | 52186626132 | windows/driver/build.ps1 | Job 161376406905 checked image, logon, protocol, port and origin for both families. No live redirect proof.
W02 | 2026-12-27 | partial | 99cd5ea8e6bf4c5d7528cf608c96fc83aeb1d3ed | windows | 52186622421 | windows/service/qualify.ps1 | Job 161376394861 verified changed UDP proof retirement and withdrawal of all four gates on interface and source changes.
W02 | 2026-12-27 | partial | 99cd5ea8e6bf4c5d7528cf608c96fc83aeb1d3ed | desktop | 52186517435 | desktop/qualify.ps1 | Job 161376039031 passed configured control and removal checks. Interactive isolation and physical packet observation remain open.
W06 | 2026-12-27 | partial | 99cd5ea8e6bf4c5d7528cf608c96fc83aeb1d3ed | driver | 52186626132 | windows/driver/maintenance/qualify.ps1 | Job 161376406905 verified simulated Native journal failure, repair, rollback, boot fence and interrupted removal.
W06 | 2026-12-27 | partial | 99cd5ea8e6bf4c5d7528cf608c96fc83aeb1d3ed | windows | 52186622421 | windows/service/qualify.ps1 | Job 161376394861 verified pending stop before worker release and final stop after cleanup.
W06 | 2026-12-27 | partial | 99cd5ea8e6bf4c5d7528cf608c96fc83aeb1d3ed | desktop | 52186517435 | desktop/qualify.ps1 | Job 161376039031 proved two repairs with original exit, revoked rollback replacement, sustained denial and installed IPC at 7031 ms. E01 and E02 pending.
X04 | 2026-12-27 | partial | 99cd5ea8e6bf4c5d7528cf608c96fc83aeb1d3ed | inventory | 52188625926 | tools/verify_distribution.py | Jobs 161382811535 and 161383488302 verified 29 drafts, 13 profiles, 44 kit files and six packages. 26 of 421 delivery inputs held. E07, E01 and E08 remain open.
U01 | 2026-12-29 | success | 18c96c4d2f2c98be1f6aab96e055898937935c94 | desktop | 52516984074 | desktop/tests/ux1.spec.ts | Job 162476543209 verified both locales and themes, focus, selection, unsupported build, unavailable library and recovery. Eight offline WebView captures.
U01 | 2026-12-29 | success | 18c96c4d2f2c98be1f6aab96e055898937935c94 | android | 52516984098 | android/qualification.py | Job 162479760140 verified bilingual withdrawal, denied tap, inactive tunnel and scaled text. Screens job 162485363042 passed.
U02 | 2026-12-30 | success | 69fe75e665ea8e19c7990ef617620c6bb8672a0b | transport | 52791118437 | control/internal/platform/support_test.go | Authenticated platform support and account isolation, latest main attempt.
U02 | 2026-12-30 | success | 69fe75e665ea8e19c7990ef617620c6bb8672a0b | benchmark | 52790907615 | tools/v05_relay.py | Paired relay costs and framing under controlled loss.
U02 | 2026-12-30 | success | 69fe75e665ea8e19c7990ef617620c6bb8672a0b | ci-coverage | 52790907668 | tools/test_work_distribution.py | Ownership checks and all seven Windows lifecycle checks.
U02 | 2026-12-30 | success | 69fe75e665ea8e19c7990ef617620c6bb8672a0b | desktop | 52790907585 | desktop/installed-controls.ps1 | NSIS installation, native Frame, installed player through WinHTTP and PostgreSQL.
U02 | 2026-12-30 | success | 69fe75e665ea8e19c7990ef617620c6bb8672a0b | desktop-quick | 52790907570 | desktop/identity/platform.spec.ts | Browser journeys and real platform HTTPS with disposable PostgreSQL.
U02 | 2026-12-30 | success | 69fe75e665ea8e19c7990ef617620c6bb8672a0b | windows | 52790907511 | windows/service/qualify.ps1 | Windows service and controlled signed title lifecycle. Commercial approval remains separate.
U03 | 2026-12-30 | success | 69fe75e665ea8e19c7990ef617620c6bb8672a0b | transport | 52791118437 | control/internal/platform/support_test.go | Authenticated platform support and account isolation, latest main attempt.
U03 | 2026-12-30 | success | 69fe75e665ea8e19c7990ef617620c6bb8672a0b | benchmark | 52790907615 | tools/v05_relay.py | Paired relay costs and framing under controlled loss.
U03 | 2026-12-30 | success | 69fe75e665ea8e19c7990ef617620c6bb8672a0b | ci-coverage | 52790907668 | tools/test_work_distribution.py | Ownership checks and all seven Windows lifecycle checks.
U03 | 2026-12-30 | success | 69fe75e665ea8e19c7990ef617620c6bb8672a0b | android | 52790907602 | android/qualification.py | Native build, Frame, three network lanes, seven migrations and screenshots.
U03 | 2026-12-30 | success | 69fe75e665ea8e19c7990ef617620c6bb8672a0b | android-ui | 52790907566 | android/app/src/androidTest/java/net/routerx/mobile/PlayerIntegrationTest.kt | API 35 Compose and native HTTPS player against Go and PostgreSQL.
U04 | 2026-12-30 | success | b13ca056134842329af1e0a034bc9f2293b84833 | desktop | 52833088036 | desktop/tests/discovery.spec.ts | Installed Windows player over HTTPS, bilingual route and recovery cases, usage totals and Frame. Companion UI 52833088104 and service 52833088218.
U04 | 2026-12-30 | success | b13ca056134842329af1e0a034bc9f2293b84833 | android | 52833088137 | android/qualification.py | V05, Compose status and reports, Frame captures, three forwarding lanes and seven migrations. Native player with PostgreSQL in 52833088073.
U04 | 2026-12-30 | success | b13ca056134842329af1e0a034bc9f2293b84833 | transport | 52833088169 | control/internal/platform/support_test.go | Authenticated usage projections, signed high-water accounting, account isolation and withdrawal. Paired probe decisions and missing data.
U05 | 2026-12-30 | success | 7ec27da0fa75fa2e8e27fee15b0b0e277db846ee | desktop | 52852720043 | control/internal/platform/installed_player_test.go | Installed Windows, WinHTTP, PostgreSQL and four bilingual resume transitions. Desktop quick UI 52852720042.
U05 | 2026-12-30 | success | 7ec27da0fa75fa2e8e27fee15b0b0e277db846ee | android | 52852720049 | android/qualification.py | Android Frame, migration and forwarding. Native HTTPS and recovery in 52852720113 attempt 2 after an enabled-state assertion on attempt 1.
U05 | 2026-12-30 | success | 7ec27da0fa75fa2e8e27fee15b0b0e277db846ee | transport | 52852720145 | control/internal/platform/player_center_test.go | Account ownership, draft versions, response loss and notification consent. Companion PostgreSQL and HTTPS 52852720050.
U06 | 2026-12-31 | success | 34c935d947f9e057ed29538e917cf7749367b0ae | desktop | 52864168674 | desktop/tests/route-motion.spec.ts | Edge denial and path study, installed player, Frame screenshots and V05. Owner approved the phase strip.
U06 | 2026-12-31 | success | 34c935d947f9e057ed29538e917cf7749367b0ae | android | 52864168587 | android/qualification.py | Signed dual destination counters and timing source, Frame, V05, three forwarding lanes and seven migration jobs.
U06 | 2026-12-31 | success | 34c935d947f9e057ed29538e917cf7749367b0ae | transport | 52864216724 | tests/forwarding.rs | Binary forwarding including paired paths and recovery. Relay evidence only. No commercial performance claim.
U07 | 2026-12-31 | success | 0f32e831a1d9d2bc4adbb22b049b6c6f499f32f6 | desktop | 52891147235 | desktop/tests/frame.spec.ts | Keyboard focus and restoration, theme contrast, compact captions, installed player and native Frame comparison passed.
U07 | 2026-12-31 | success | 0f32e831a1d9d2bc4adbb22b049b6c6f499f32f6 | android | 52891147279 | android/app/src/androidTest/java/net/routerx/mobile/RouteAccessibilityTest.kt | Four route and destination cases, native comparison, dual and single family forwarding and seven migration jobs passed.
U07 | 2026-12-31 | success | 0f32e831a1d9d2bc4adbb22b049b6c6f499f32f6 | transport | 52891197151 | tests/forwarding.rs | Hosted forwarding regression via lab/verify.sh. No physical ISP or accessibility claim.
Y01 | 2026-12-31 | success | 4dd2a8284d80559c0a7df32690f2293cd5c469cc | desktop | 52995747143 | desktop/installed-player.ps1 | Installed unmanaged sign-in, CNG binding, restart with empty input, policy takeover and TLS rejection.
Y01 | 2026-12-31 | success | 4dd2a8284d80559c0a7df32690f2293cd5c469cc | windows | 52995746928 | windows/service/qualify.ps1 | Windows service restart and WFP isolation regression.
Y01 | 2026-12-31 | success | 4dd2a8284d80559c0a7df32690f2293cd5c469cc | transport | 52995747093 | control/internal/platform/personal_test.go | PostgreSQL personal enrollment, policy limits and queued subscription regression.
Y02 | 2026-12-31 | success | 1fdc9bcfdf02f31077e789914f993e21b4e3e217 | android | 53002846929 | android/app/src/androidTest/java/net/routerx/mobile/PlayerIntegrationTest.kt | Android regression and migration matrix. Companion quick UI 53002846874 covers trusted personal login, offline restart and policy takeover.
Y02 | 2026-12-31 | success | 1fdc9bcfdf02f31077e789914f993e21b4e3e217 | transport | 53002846960 | control/internal/platform/player_center_test.go | Player center and HTTPS regression. Tagged Android fixture covered separately by quick UI.
Y03 | 2027-01-01 | success | da21a80ae3d17aa0145feb98efd11e37f3f99cbd | android | 53073616646 | android/qualification.py | Paired relay release, expired approval refusal, managed enrollment and migration regression. Player instrumentation covered separately in Android quick UI.
Y03 | 2027-01-01 | success | da21a80ae3d17aa0145feb98efd11e37f3f99cbd | transport | 53073616710 | control/internal/platform/phone_test.go | Managed phone decisions, possession proof, cancellation, expiry, replacement, issuance, scoped routes and revocation against disposable PostgreSQL.
Y04 | 2027-01-01 | success | da21a80ae3d17aa0145feb98efd11e37f3f99cbd | transport | 53073616710 | control/internal/platform/gateway_runtime_test.go | Gateway runtime isolation, credential leases, audited reload, restricted Linux file rotation and unhealthy provider selection in the race-enabled platform suite.
Y05 | 2027-01-01 | success | 0093a72b44e8ea1154ef052311653df7eae3669c | transport | 53080253168 | control/internal/platform/checkout_service_test.go | TestCheckoutService covers one durable dispatch under concurrency, Toman conversion, deadline snapshots, account isolation, throttled authenticated timeout lookup and no automatic retry.
Y06 | 2027-01-01 | success | 65455fd1fb434992ccd5089942da69da69fc1ab2 | transport | 53113899974 | control/internal/platform/checkout_service_test.go | TestCheckoutService rejects a provider amount mismatch and races six late HTTP returns against one persisted grant. TestGatewayContracts exercises six adapters, wrong order and duplicate returns.
Y17 | 2027-01-01 | success | 1019dc8b85efd3d978238acd26cf82b2e296395b | transport | 53148586937 | control/internal/platform/owner_enrollment_test.go | TestOwnerCeremony, TestIdentityCase, TestInvitationBrowser, TestTrusteeRecovery and TestOwnerReplacement cover admission, invitations, expiry, revocation, delivery, audit and replacement. See Y17_COVERAGE.md.
Y17 | 2027-01-01 | success | 1019dc8b85efd3d978238acd26cf82b2e296395b | assurance | 53148586945 | .github/workflows/assurance.yml | Revision history, component and license inventory and dependency advisory gates passed.
Y07 | 2027-01-01 | success | 5198cbc03e2eb9df617d42037ceba5fa30209ac7 | transport | 53164267331 | control/internal/platform/refunds_test.go | TestRefundReservation and TestRefundConcurrentLimits cover approval, replay, concurrent limits and reconciliation. See Y07_COVERAGE.md for gateway, subscription, browser, clock and alert fixtures.
Y08 | 2027-01-01 | success | 8d2191fae1d96b0f606227d082af27362cfb5f49 | transport | 53168502149 | control/internal/platform/checkout_service_test.go | TestCheckoutService covers stale workers, competing replacements, ambiguous dispatch, verified recovery, expiry and six late returns yielding one persisted grant.
Y09 | 2027-01-01 | success | b3d0631c810f609b4daa4888b7e7e0d024dcbc6d | transport | 53170674469 | control/internal/platform/checkout_service_test.go | TestCheckoutService covers single-use handoff, foreign and expired proofs, cancellation, refresh, forged return and verified payment with web/checkout-browser.mjs.
