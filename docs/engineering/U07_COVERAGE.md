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
