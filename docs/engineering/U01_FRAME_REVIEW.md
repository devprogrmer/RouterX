# U01 Frame • refinement review

U01 Frame · Partial. Source 79109560358a908cb4571e7daede5e518771b52d on review/u01-frame. Hosted run 52398024668 passed all seven jobs. Library 162079056305 passed 228 captures, 12 counter checks and simulated journeys. CheckPlan and structural Verify passed for U01-Final, 188 of 496. See U01_FRAME_MATRIX.md for the decision, U01_FRAME_SKILLS.md for constraints and U01_MULTI.md for J36–J43. Await explicit visual approval. No acceptance receipt, merge, U02, deployment or production networking change. 46 engineering tasks remain (29 active, 17 future) and 8 external gates.

U01 Frame · Partial. 08f8043ce52d10748c16e2ef4dbded3d92bf87c7, all seven jobs passed in 52391969072. Library 162058543329 covered 148 visual captures and offline mixed-session journeys. Register 52391351741 at 78f4172 passed with eight new open children J36–J43. 46 engineering tasks and 8 external gates. 29 active, 17 future. U01-Multi CheckPlan and structural Verify 186/504. See U01_FRAME_MATRIX.md, U01_MULTI.md and U01_FRAME_SKILLS.md. Owner visual approval pending. No production routing, success receipt, merge, U02 or release.


**Partial.** The owner chose Frame. Final visual approval, acceptance and commercial artwork permissions remain separate. This report covers a standalone study on review/u01-frame. [Design system](U01_FRAME_SYSTEM.md) · [Player journeys](U01_FRAME_SCREENS.md) · [Skill evidence](U01_FRAME_SKILLS.md)

## What changed on screen

| Comparison | Visual finding | Correction and evidence |
|---|---|---|
| c18501d → f8c73ce | Some recent thumbnails and cover plates looked empty on first paint. The last row of the 320 px Home lost dock labels. | Wait for image decode, tighten compact Home, keep the label row visible and exercise three independent profiles. Compare 320 English Home and 390 Persian light Library. |
| f8c73ce → 6b3011d | Light selected logos inherited a second dark fade behind brown text. Home and Library had different navigation. The latency pair was unlabeled. Favorite and selection marks could collide in RTL. | Share five destinations and their glyphs. Remove the second fade, separate check and star, isolate mixed titles, label direct and selected latency, add a fixed selection summary. Correct Favorites, Pinned and Recent filter dispatch. Compare 1440 Persian light Library and 390 English connected Home. |
| 6b3011d → 14e6cd2 | The compact search hint and Spotify label could be cut off. Persian shortcuts crowded each other, a longer Latin title touched the star in list mode and the connected hero still offered an unavailable switch action. | Shorter hint, explicit compact grid, icon shortcuts with localized names, wrapping selection and a larger end inset for lists. Suppress the disconnected switch while active. Improve logo contrast, restore collections from Menu, add keyboard and city checks. Compare 320 English Library, 390 Persian light list, 390 connected Home and the large-text detail captures. |
| 14e6cd2 → 0da71bb | In the wide Persian shelf, an LTR key hint occupied the same end of the field as the search icon. A fluid fallback font left the final S of BATTLEGROUNDS on a separate line. | Isolate the key text inside the hint, keep the hint container in the field direction and size unusually wide words against their tile. Add explicit geometry checks for control separation and single-line word spans. |

## Hosted evidence

Each run targets the same [review workflow](../../.github/workflows/u01-frame.yml). The Library job builds FramePreview, renders the isolated shell with public digest-checked assets, and runs an offline journey with 500 public titles, two app fixtures and 3,200 synthetic entries. No private catalog, collector output or personal data is included. The separate review, shell, package, file, still and category jobs retain their existing scope. Category review is conditional on changed inputs.

| Revision | Hosted run | Result |
|---|---|---|
| 63d4c85 | [52369654954](https://github.com/devprogrmer/RouterX/actions/runs/52369654954) | Prior library expansion baseline, seven passing jobs |
| c18501d | [52379291974](https://github.com/devprogrmer/RouterX/actions/runs/52379291974/job/162015378753) | Six passing jobs. Library timed out waiting for a visible card after restoring an empty Favorites filter. 56 captures retained. |
| f8c73ce | [52379992605](https://github.com/devprogrmer/RouterX/actions/runs/52379992605/job/162017767958) | Seven passed. Explicit empty-state check and reset before expecting a card. 72 captures. |
| 6b3011d | [52382556827](https://github.com/devprogrmer/RouterX/actions/runs/52382556827/job/162026529268) | Seven passed. 120 captures, offline selection, browser Back, unknown IDs, themed reload and direct shelf assertions. |
| 14e6cd24eb15a2bf0acc866feb832fc0ec9d7760 | [52384065573](https://github.com/devprogrmer/RouterX/actions/runs/52384065573/job/162031683420) | Seven passed. 132 renders. Restored collections, region switching, keyboard movement, text scaling and long-name checks. |
| 0da71bbf085bddbd7b5dfb23773553a3ee9bedc3 | [52385602957](https://github.com/devprogrmer/RouterX/actions/runs/52385602957/job/162036898283) | Seven passed. 132 renders. Added RTL search key separation and wide title regression checks. [Review job](https://github.com/devprogrmer/RouterX/actions/runs/52385602957/job/162036898269) passed. |

In [the behavioral fixture](../../studies/U01/Frame/library-test.mjs) CS2 selects Multipath, Maximum stability and Istanbul. Discord selects Direct, Low data and Frankfurt. Spotify selects Smart route, Balanced and Amsterdam. These store three independent values per title. A direct path does not use a repair allowance. The test visits Home twice with a reload, explicitly allows simulation, checks both companions, disconnects, returns to the restored Spotify query and compares stored profiles. It switches platforms and back, tests the three shelf indices, visits Multipath, goes back through browser history, checks the consent text and exercises failure and recovery. The fourth pass added checks for keyboard movement, dialog Escape, collections, manual city and automatic reset. The preview never establishes a tunnel.

## Measurements and limitations

[Visual cases](../../studies/U01/Frame/visual.mjs) use offline hosted Chromium. English LTR and Persian RTL, both themes at 1440×900 and 390×844, with 2× raster density at 390. Additional dark viewports cover both languages at 1024×768, 1920×1080, 320×676 and 460×956. The large-text fixture uses a 20 px root, a deliberately long title, keyboard movement, scrolling to the last window and opening details. It is not a full OS text scaling qualification.

| Hosted viewport | Cards at entry | Search plus layout, p95 | Used JS heap |
|---|---:|---:|---:|
| Windows 1440 × 900 | 36 | 4.2 ms | 3,992,940 bytes |
| Android 390 × 844 | 10 | 3.3 ms | 3,834,724 bytes |
| Android 320 × 640 | 10 | 3.1 ms | 3,835,460 bytes |

Search observations are the 38th sorted sample out of 40 alternating explicit query and clear operations including a forced layout. Heap is Chromium Runtime.getHeapUsage usedSize at one point. No warmup exclusion or field extrapolation. These are single-run samples that cannot establish a trend across hosted machines. They exclude paint, image decode, overall working set, sustained scrolling frame rate, power, actual device accessibility and native performance. The browser manages its own bitmap cache. No acceptance threshold was raised.

## Critical review

The game and action now read first. Persian and English use the same hierarchy. The compact selection fits all three example names and the light logo plate is legible. The best desktop view is the artwork-rich shelf. Rows of type-only tiles still look repetitive and can leave too much blank space, especially in light mode. List view is denser. The darkest scenes can lose detail under the scrim. Brand art can include its own embedded title, which may crop differently from the full readable label. Small screens use icon shortcuts and scrolling for longer sets. The detail dialog can require vertical scrolling at 320 px. Do not equate an attractive fixture with a verified result for every publisher image.

The private catalog contains 2,841 game and 183 application review IDs including all 500 originals. Name matching, OCR repairs, transliteration and edition joins remain provisional. 293 fragments remain separate. A collector source record, application icon or platform hint never proves commercial rights, installed identity or routing eligibility. Missing imagery is owner-deferred. New art is linked through private local metadata only.

Offline Graphify was refreshed before and after each source commit. The SQL parser was still unavailable for five unrelated SQL files. Existing partial Gradle and header coverage remains. Templates and PowerShell were reviewed directly. CheckPlan and structural Verify cover the same U01-Polish plan. Neither grants acceptance. No success entry, receipt, merge, production change or later phase. 38 engineering tasks remain (21 active, 17 future), plus 8 external gates.
