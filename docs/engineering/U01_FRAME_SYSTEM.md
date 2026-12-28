# Frame • shared U01 design system

For owner review on the isolated branch. These specifications describe the private browser prototype and the parts of the earlier [Frame study](../../studies/U01/Frame/Design.md) that it retains. They supersede older plate sizing, navigation, storage and art instructions for this entry point. Production Windows and Android clients are unchanged.

## Identity and hierarchy

RouterX owns the angular gold mark, the wordmark, control geometry and language. The publisher owns the scene and game identity. A game sits above a single connection strip. A quiet account link, notifications and the demo selector stay in the top corners. The action changes with connection state. A reading-side scrim and lower shadow support white labels over varied scenes in either theme. Do not mirror the artwork. Use a genuine mark only when it resolves at a useful size. CS2 needs a light backing because most of the wordmark is dark. Never use a product mark as a stand-in for a missing game image.

Library moves the emphasis from the scene to scanning titles. The heading and search field precede scope, filters, results and the selection summary. In RTL mode the prompt starts on the right, with an isolated Ctrl K hint on the left. Prefer a portrait for games and a contained icon or logo for applications. Keep the title and category visible. When art is unavailable, the type is the tile. Use no invented cover, synthetic recommendation, badge cloud or unrelated icon.

## Foundations

| Role | Dark | Light | Use |
|---|---|---|---|
| Paper, background | #151615 | #f8f6f1 | Page, command bar, navigation |
| Raised surface | #20211f Home, #222320 Library | #ffffff | Fields, detail surfaces and title plates |
| Primary ink | #f7f6f2 | #191a18 | Titles, text, controls |
| Secondary ink | #bcbdb6 | #575952 | Library metadata. Home also mixes 70% ink into its background |
| Accent | #ffbe52 | #873c05 | CTA, mark, selected text and current tab |
| On accent | #19160f or paper | White or paper | Action labels |
| Divider | #393a37 | #cecec7 | Group boundaries. Never the sole signal for an action |
| Scene status | #ffcb78 ready, #7eeeb6 connected, #ffbe52 degraded, #ffa894 interrupted | Same scene tokens | State text and a signal, with a timer when active |

The production-independent variables live in [polish.css](../../studies/U01/Frame/polish.css) and [frame.css](../../studies/U01/Frame/frame.css). Paper and ink map to background and foreground, tile to surface, gold to hot. Grid selection uses the accent outline and pressed state. The favorite control has its own rail with the category above each image. Compact rows retain the check. Aim for 4.5 to 1 normal text, 3 to 1 large text and 3 to 1 meaningful non-text boundaries. Arbitrary future artwork still requires per-image contrast checks.

**Type.** Manrope variable Latin and Vazirmatn variable Arabic-script subsets use weights 100–900. The hosted builder embeds WOFF2 data and writes the SIL Open Font License texts alongside the viewer. Keep both licenses. Use Manrope for Latin product names, even within Persian labels. Vazirmatn leads Persian body text with Tahoma as fallback. No negative tracking on Persian words. Use 1.75 leading on Persian sheet copy. Preserve joining and half-spaces. Use localized digits for counts, time, currency and measurements. Isolate proper names, codes and network identifiers. Keep numeric order within each time or address intact.

| Use | CSS px | Detail |
|---|---|---|
| Main game title | 36–84 desktop, 28–46 phone | Long titles use 32–60 and 24–34. Balance line breaks |
| Library heading | 26–40 | Responsive weight and compact leading |
| Sheet heading | 38 desktop, 32 phone | Focus on arrival and name the surface |
| Card title | 15–21 with art, 17–24 without | Long titles may use 14–17. Wide words use 8% of tile width within bounds. The dialog exposes the entire label |
| Body and form | 16 | Actions use 650–800. Support zoom and native text entry |
| Metadata | 12–15 | Short helper labels may be 11 in the compact comparison. Tabular elapsed values |
| Spacing | 4, 6, 8, 12, 16, 20, 24, 32 | Tight gaps within controls, larger gaps between sections. Desktop gutter around 4.4vw |

## Layout and interaction contracts

* **Windows.** At wide widths keep the brand, five destinations and tools on one row. The region, route type, repair policy, health and main action form the command strip. Expose mini mode and shortcuts in the study. Keep account and network analysis one level below Home.
* **Android.** Put the five named destinations on the bottom edge. Keep region and route on one row and use a full-width connect action. Reduced space moves policy and health into the route and network views. Recents scroll horizontally. The platform selector changes the catalog. Viewport width determines layout.
* **Breakpoints.** Home switches to its phone layout at 820 px. Library moves navigation to the dock at 920 px so the platform selector remains usable. At 700 px the search occupies its own row, category stays visible and filters expand below. At 430 px the last three shelf shortcuts use labeled icons. Compact corrections apply at 370 px. The virtual grid uses nominal 212 px desktop or 145 px phone columns with 16 or 10 px gaps. Compact lists use one column through 900 px of available width, then two. Short landscapes can scroll vertically.
* **Navigation and icons.** Use the same Home, Library, Multipath, Network and Menu order in both directions. The active destination reverses ink and paper. Stroke icons use 24-unit geometry. Mirror directional arrows and reading order. Keep the chart’s physical device and exit positions unchanged. Use visible labels or accessible names on icon actions. Native titles provide optional pointer tooltips. Do not hide essential instructions in hover.
* **Primary and secondary actions.** Reserve the solid gold fill for the primary action. Use a 56–60 px primary connection target. Most compact targets are 48 px or larger. Small shelf shortcuts, top tools and narrow controls can be 42–46 px. They need physical touch and accessibility review before native adoption. Selection uses an outline, a pressed state and a labeled footer count. Compact rows also show a check. Keyboard focus receives a separate outline. Hover brightens available actions. Pressing briefly lowers opacity or scales the CTA. Disabled controls remain inert.
* **Search and filtering.** Ctrl+K focuses search from Library or opens it from disconnected Home. Exact aliases rank ahead of prefixes, substrings and phonetic suggestions in default order. Up to six recent queries or matches appear via the native suggestion list. A shelf shortcut resets the query. Directional keys move by virtual item or row. Escape clears a focused search or closes a dialog. Empty results offer a reset. Filter values and sort order are stored separately for each platform.
* **Cards and dialogs.** A title opens details. Star toggles favorite independently. A separate pin is available in details. Use a centered dialog on desktop and a bottom-aligned sheet on narrow displays. Native dialog focus and Escape work alongside a visible close action. Gallery actions expose the current image and total. Missing imagery leaves the title readable. No gameplay or permission is inferred from media.
* **Menus and notifications.** Use a labeled slide-in sheet or a full-width destination. Back returns to the preceding layer. Dismiss returns to Home. A bell leads to examples of account or service events. Keep status text visible without requiring sound or color. Loading, stale, unavailable, empty, storage-denied and permission-denied states have text or a recovery action. Examples in the Demo menu are deliberate simulations.
* **Motion.** Control feedback and dialog entry take about 160 ms. Sheet transitions take 220–240 ms. A one-time 580 ms scene reveal uses opacity and a 1.02-to-1 scale. CSS reduced motion suppresses transitions and animations, including Home pseudo-elements. Hidden views and connected gameplay suppress decorative activity. No continuous parallax or WebGL loop. Only the visible Home clock updates once per second during a timed session.
* **Performance.** Render the visible virtual window with one leading row and extra trailing rows. Coalesce scroll updates. Load visible thumbnails early, lazy-load others and decode asynchronously. The private preview retains URLs and metadata, not an unbounded decoded-bitmap map. The browser manages its own cache. Reuse unchanged file metadata and digests on subsequent private refreshes. Neither native GPU costs nor browser cache maxima are proven.

## Connection feedback

| State | Primary feedback | Action |
|---|---|---|
| Ready | Chosen game, companions, region and simulated direct comparison | Boost, use direct, or resolve the account gate |
| Connecting | Pending label, active session controls | Cancel by disconnecting |
| Connected | Named state, elapsed time, applicable path count and route health | Disconnect, inspect Network or simulate launch |
| One path lost | Survivor identified, degraded signal, failed metrics withheld | Inspect Multipath and restore the missing path |
| Recovering | Recheck in progress, unknown values shown as dashes | Wait or disconnect |
| Offline, stale, denied or lost session | Cause replaces healthy feedback | Open recovery or review permission |
| Disconnected | Timing ends, simulated report becomes available for completed sessions | Reconnect or change the selection |

The selection summary never grants transport access. All example latency, repair, throughput, route and account values remain simulated. [Screen crosswalk](U01_FRAME_SCREENS.md) · [Hosted evidence and critique](U01_FRAME_REVIEW.md) · [Skill decisions](U01_FRAME_SKILLS.md)

## Simultaneous selection · U01-Multi

Home retains one focused scene. The simulation count opens Sessions, also reachable from the Library footer. The shared modal uses the current theme, native focus handling, a 620 px maximum width and a scrollable 90 dvh surface. A title, route and state line precede the per-entry details. A numeric duration and traffic line is isolated from right-to-left labels. The muted secondary layer contains server and policy settings, simulated failure and group controls. Avoid moving these settings into the cinematic scene. The focused hero action uses Connect and Disconnect. The manager adds Connect all and Disconnect all. Direct is explicitly labeled as outside the tunnel.

Keep official plates inside their bounds. Use the actual background or screenshot for a full-bleed scene and contain a cover-only fallback. A dark screen blend lifts low values more than high values. Preserve the existing text gradient on the reading side. Title cards without media use restrained stable tints, a short edge accent and balanced text. Suppress unavailable image elements. A missing asset does not authorize fabrication or a cross-platform listing.


## Shared session rules

The Library footer lists selected titles and labels their total. Its Sessions action counts active entries only. Home uses active / selected and an accessible name with both totals and the route split. The manager repeats the active count, selected count, tunneled entries and Direct entries. Multipath still counts as one tunnel entry. A failed or retrying entry stays selected and reserves its slot. Only the on state contributes to active counts. A degraded path with one survivor remains on. Retry continues across manager dismissal. Disconnect clears the relevant simulation without clearing the selection. Reload retains choices and clears live state.

Reserve 52 px for the category and favorite target above artwork. Leave complete plates contained above their caption. Manager rows align a 36 px icon or initial, a wrapping isolated title and a named power action. Below 480 px secondary content uses the full width. At 560 px and wider the meter shares a line with closed preferences. Entering preferences exposes route-specific controls. Escape restores the opener. Use a matched mark or an initial when no usable image resolves.
