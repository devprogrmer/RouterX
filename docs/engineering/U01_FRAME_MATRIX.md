# U01 Frame · owner review matrix

**Partial.** Review the local FramePreview, [screen inventory](U01_FRAME_SCREENS.md), [design system](U01_FRAME_SYSTEM.md), [study coverage](../../studies/U01/Frame/Coverage.md) and [multi-session audit](U01_MULTI.md) together. The original Frame study and the unified review have different entry points. Only the latter uses the private catalog. This update supersedes earlier single-game restrictions in the review. No production networking changes.

| Scope | How to inspect | Evidence and remaining boundary |
|---|---|---|
| Identity, typography and visual hierarchy | Compare Home and Library with both themes and directions. | Manrope and Vazirmatn with local licenses, shared wordmark and five destinations. Browser render only. |
| Layout, iconography and interaction | Compare narrow Android and wide Windows. Change theme and language, use keyboard search and arrow navigation, Escape and touch controls. | Hosted geometry checks for the search hint, long title and compact navigation. No screen-reader or physical-device sign-off. |
| Cinematic background | Review the dark Minecraft scene and light screen with a white mark. | Screen blend lifts dark pixels, directional scrim protects controls and a cover-only plate uses contain. No automatic contrast certification across arbitrary artwork. |
| Library artwork | Browse tiles, rows, gallery and missing images. | Contained plates, per-title fallback tone and balanced typography. Local digest-linked application marks are separate from synthetic hosted icons. Edition identity, availability and commercial permissions remain open. |
| Discovery | Search in either language, change platform and inspect category, Favorites, Pinned, Recent, Selected and unavailable titles. | Virtualized shelf, empty state and restored view. The catalog is for review only. |
| Main connection | Open Home for a focused title. Connect, review consent, disconnect and revisit the Library. | Home simulates the focused game. Other selections have their own state. The original scenario menu illustrates offline, expiry, failure and path recovery. |
| Multiple games and applications | On Windows open Sessions, Load example, then Connect all. | CS2 Frankfurt Multipath, VALORANT Amsterdam Smart route, Discord Frankfurt Single relay and Spotify Direct. Direct uses no tunnel slot. A loaded example replaces selections and sets the four example profiles. Save a group first to retain custom choices. |
| Independent preferences | Expand Preferences on a disconnected entry. Choose route, policy, region, server and Multipath strategy. | Changes are keyed by platform and title ID. A and B denote simulated servers. Direct disables relay settings and non-Multipath routes disable the strategy. |
| Independent outcomes | Connect one or all. Open Preferences for one connected row and simulate failure. Reconnect and then disconnect only that entry. | Status, latency, KB and duration are generated samples. Reconnection starts a new timer. The four-tunnel ceiling is illustrative. No plan rights or telemetry are inferred. |
| Application-only use | Add Discord on Android with no game, start it and open Home. | Application selection persists independently. The older city and route study is game-oriented. Use Sessions to edit applications. |
| Persistence | Save a named group, disconnect, change selection, load it, reload the page and switch platforms. | Up to eight local named profiles per platform. Selection and preferences persist in the same browser profile when file storage is enabled. Live consent is never stored. Reload ends simulations. |
| Secondary surfaces | Review Menu, collections, route, path health, history, account, subscription, support and diagnostics. | Retained earlier study fixtures and regression coverage. Refer to the screen inventory for native gaps. No purchases, deployment, routing or external AI calls. |
| Performance and access | Inspect 320, 390, 460, 1024, 1440 and 1920 layouts, reduced motion and text scaling. | Both languages at each width, both themes at 390 and 1440. Chromium viewport emulation and synthetic catalog metrics cannot replace hardware, power, ISP or field evidence. |
| U02 readiness | Review visual approval, identity and service contracts. | Hold U02. No promotion, merge, deployment or release. J36–J43 require separate hosted evidence and applicable external gates. |

## Revision evidence

| Revision | Hosted checks | Decision |
|---|---|---|
| 0da71bb | [52385602957](https://github.com/devprogrmer/RouterX/actions/runs/52385602957) | Earlier design baseline, 132 captures. Records checkpoint 78a164f. |
| 9a6f326 | [52389739624](https://github.com/devprogrmer/RouterX/actions/runs/52389739624) | Library failed. Active simulation hid the Library action and virtual scrolling detached a title. Keep Library accessible and evaluate the word geometry on the repainted row. |
| 610eb4a | [52390731488](https://github.com/devprogrmer/RouterX/actions/runs/52390731488) and [52390773820](https://github.com/devprogrmer/RouterX/actions/runs/52390773820) | Seven Frame jobs passed. Register rejected the previous runner image and an incomplete synthetic Native fixture. Keep the runner restrictions and supply complete fixture evidence. |
| 78f4172 | [52391351741](https://github.com/devprogrmer/RouterX/actions/runs/52391351741) and [52391333989](https://github.com/devprogrmer/RouterX/actions/runs/52391333989) | Register passed including J36–J43. The extended platform round trip showed one entry instead of four on return to Windows. Bind writes to the loaded platform, save before switching and keep the URL in sync. |
| 08f8043ce52d10748c16e2ef4dbded3d92bf87c7 | [Library 162058543329](https://github.com/devprogrmer/RouterX/actions/runs/52391969072/job/162058543329) | All seven jobs passed, including all four IDs restored from the Android-only journey, a fifth tunneled attempt rejected, Direct preserved, and all sessions cleared. |

[Visual harness](../../studies/U01/Frame/visual.mjs) and [journeys](../../studies/U01/Frame/library-test.mjs) use public or synthetic inputs. The 148 visual captures include 16 session views. Separate PNGs show a four-entry example and partial failure. The black Discord square in the synthetic test represents a one-pixel fixture. The private manifest supplies actual app icons.

Hosted search and forced layout p95 for 40 alternating operations measured 5.4 ms at 1440, 3.7 ms at 390 and 3.0 ms at 320. Used heap snapshots were 5,321,328, 4,424,688 and 4,701,312 bytes respectively. These samples exclude image decoding, GPU cost, battery and native runtime. See [baseline methodology](U01_FRAME_REVIEW.md). No performance threshold or release criterion changed.

The compact revision keeps dock labels visible and the fallback treatment retains names. The light plate uses the theme surface instead of a white-to-black fade. Favorite glyphs can still cover a corner of an image. The compact manager scrolls for long groups. The sample uses a local four-tunnel ceiling and two server labels. An actual subscription model needs J37. Each approved app requires its own signed identity and network qualification.
