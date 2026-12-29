# Frame • player design system

Frame is a browser proposal for Windows and Android. The player should be able to identify the game, decide whether to use the proposed route and stop the session without opening settings. The evidence boundary for each capability is in Coverage.md.

## Visual decisions

| Role | Dark | Light | Use |
|---|---|---|---|
| Background | #151615 | #f8f6f1 | Canvas, navigation and sheets |
| Surface | #20211f | #fff | Path plot, fields and Shelf |
| Text | #f7f6f2 | #191a18 | Primary labels, headings, icons |
| Accent | #ffbe52 | #873c05 | Active path, favorite, main action |
| On accent | #19160f | #fff | Main action label |

The amber comes from the warm metal and firelight in the Factorio scene. The lighter theme shifts amber toward brown for legibility. The same accent remains on the typographic fallback. Future scenes require individual contrast review. Keep a dark title scrim independent of theme. Never treat the RouterX mark as a game logo. Status requires words in addition to color.

Manrope variable carries English and Latin titles. Vazirmatn variable carries Persian. Use 16 px body text, 13–15 px secondary labels, 650–800 weights for navigation and titles. Hero type uses a fluid 66–160 px range on wide windows and a smaller long-title variant. Phone titles start near 38 px. Shelf titles scale to the tile. Preserve Persian joining, half-spaces, local numbers and punctuation. Isolate Latin names, ticket IDs, policies and codes with bdi. Mirror navigation, sheet origin, label alignment and directional chevrons. Keep path identifiers and the physical device-to-exit diagram stable. Font licenses travel with the viewer.

Use a 4 px base spacing rhythm with 8–12 px control gaps, 16–24 px group spacing and a fluid 26–82 px desktop gutter. Use 10 px button corners, 12 px fields, 15 px plots and fully rounded primary actions. Use the original angular RouterX mark, restrained outline icons on a 24-unit viewBox and words for ambiguous actions. Icon-only controls require accessible names. The main action is Boost, Disconnect, Review route or Resolve according to state. Never assert a benefit from a slower route.

## Components and interaction

* Frame keeps a single selected title above the route strip. The status, subscription link and direct comparison precede secondary actions. Use the title for profile access. The compact Windows window shares session state with the full view.
* Shelf uses filters, a responsive grid or list, then progressive batches of 20. The footer separates detection, pin, favorite and quick connection. Unverified games open details. A request is a local draft. Artwork may be suppressed independently.
* Sounding makes the selected path inspectable through A and B controls. Solid and dashed lines share the exit. A faded failed path loses its measurements. Recovery rechecks both paths and can be interrupted. Policy limits remain visible when samples are unavailable. A missing measurement is an em dash. Zero represents a measured or configured zero.
* Vector uses aligned server rows, city and country text, saved stars, capacity and latency. Settings group appearance, gameplay, shell and permissions. Flags are supplemental and depend on OS glyphs.
* At 820 CSS px and below use bottom navigation and full-width sheets. Above that breakpoint, keep frequent navigation at the top and use a side sheet for details. Library and topology get the entire canvas. The focused heading announces navigation. Escape goes back. Use native buttons, selects and inputs with visible focus. Selected states use aria-pressed or aria-current. Target at least 44 CSS px on touch.
* Keep motion finite. Scene reveal takes 580 ms, detail entry 220 ms, wide sheet entry 240 ms and tile hover 190 ms. Suppress transitions and pseudo-element animation during gameplay, while hidden or in reduced modes. No WebGL loop, video wallpaper or continuous background polling. Compare native release builds against RELEASE_GATES.md separately.
* Scoped preferences survive reload in session storage when available. They are keyed by platform and catalog ID. Reset under Privacy. Consent, reports, support drafts, payment history and account fields never enter that storage. Closing a tab or browser policy can discard the preferences.

## Critique log

1. Run 52207535891 exposed undersized phone type, thin Shelf density and crowded reports. The first refinement enlarged titles, regrouped account actions and added narrow checks in 4f009ee.
2. Run 52208155059 showed a stranded final letter on the Windows PUBG tile and a singular duration with a plural label. Unconnected routes appeared to have repaired traffic. Container-based type, duration inflection and session-dependent readings followed in c6c4d3d.
3. Run 52210194678 showed the improved Shelf wrap but exposed a duplicate 8 ms backup adjustment. The phone diagram labels needed more weight and the metric row needed separation. 6276a38 corrected the sample, enlarged labels, divided the readout and covered pseudo-elements in motion suppression.

The weakest visual area remains the large number of text-only tiles. Keep the fallbacks readable until approved art is available. The charts are illustrative shapes and the topology represents a modeled network. No production telemetry, field energy, native accessibility certification or title compatibility can be inferred.

4. Run 52210703929 passed the new failure and reload controls. Visual review found the same graph shape in healthy and degraded comparisons and a dim surviving path. Add a dashed direct reference on a shared scale, preserve session-specific chart inputs, emphasize the surviving path, make stale paths neutral and retain invoice IDs after subsequent orders. Extend hosted checks to all six policy caps, automatic start and exit, support text, revocation, inbox and stored preference reset.

The extended hosted account journey at 7d2240a exposed text loss on blur. Restrict dropdown redraws to selects and verify that the display name, collection and escaped support draft survive submission.

## Outstanding review decisions

* Owner visual approval and revision-specific acceptance are pending. U01 stays Partial.
* Commercial permissions for all 3,000 slots remain unresolved. The single contextual illustration covers two presentation sizes. No authorized independent logo, portrait, icon or alternate is included.
* Actual Android services, desktop tray APIs, game launch, providers, billing and telemetry are outside this review. A browser display cannot qualify physical devices, OS accessibility or commercial game builds.
* Frame timing, CPU, GPU, memory, power and live ISP budgets need native measurements. Browser load events reflect a single hosted navigation per view.
* Inspect HTML and embedded scripts directly. Offline Graphify has incomplete SQL, Gradle and header coverage. SkillEvidence.md describes the depth of the skill review.

## Platform Shelf revision

The device sets the catalog before any search, suggestion or preference lookup. Totals follow registry flags. Both platform labels appear for shared games. Suggested means detected titles outside recent play and the current selection. The fixture never sends activity to a service. Persian search accepts Arabic Yeh and Kaf and ignores spacing variations. The results count is announced separately from the control list.

The selected plate has a contrasting border and aria-current. Title plates keep names readable without imitating game marks. Only the approved study image has a photo layer. Each standalone document embeds one hero and one tile for reuse by the browser cache. The grid requests lazy async decoding, the list omits the image and a failed thumbnail returns to the type plate. Embedded bytes travel with the file even when unused. Persistent image caching is outside this offline proposal.
