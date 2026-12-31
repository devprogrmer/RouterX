# U06 · Frame artwork and route feedback

Engineering Verified on 34c935d. Baseline 8bcf467, review a1acbf7 in PR 10. U01–U05 remain Verified. The comprehensive frontend-to-backend reconciliation after U07 remains mandatory.

## Before and after

| Area | Baseline | Review and limitations |
|---|---|---|
| Windows | PathMap allowed pinning A or B with RTT and QUIC loss. | PathMap.tsx adds measured RTT change. The phase strip in main.tsx separates a requested change from confirmed service state. Stale samples do not keep a path visible. Pinning changes inspection only. |
| Android | Aggregate relay timing and two destination totals in Details. | native/src/lib.rs publishes the measured destination ordinal and four counter pairs through GameService.metrics. DestinationMap.kt validates count, ordinal, bounds and unused slots. Frame.kt scopes selection to the session. The selected destination need not be the timing source. |
| Motion | Status text and existing system preferences. | Windows frame.css bounds the trace to 220 ms with stagger and suppresses animation while hidden or reduced. Android PhaseTrace uses a 260 ms reveal, respects focus, system animators, power saver and local reduction. Forwarding does not animate on packet updates. |
| Comparison | Optional direct and relay samples. | Keep opt-in, matched measurements and expiry. RTT change is not statistical jitter. Destination totals do not prove per-path loss, device radio, location, primary role or a failover. No estimated improvement. |
| Artwork | Digest-gated Windows media, Android document grants and text fallbacks. | A private local review index joins all three collector result files by platform and ID. Source-specific choices retain duplicates and support fit, fill and portrait inspection. It never authorizes routing. Separate from native imports. E07 owns commercial rights. |

## Evidence

* [Chromium](https://github.com/devprogrmer/RouterX/actions/runs/52861399497) passed 47 browser tests. route-motion.spec.ts uses identical fixture values and reversed order. Each variant contributed 96 requestAnimationFrame intervals. Static, flat and perspective each measured 16.7 ms median and p95 with zero intervals above 33 ms. This does not measure GPU utilization or prove physical performance.
* [Windows review](https://github.com/devprogrmer/RouterX/actions/runs/52861399566/artifacts/18285293937) showed perspective tilted and softened the timing labels. Flat keeps both labels aligned. The full dual view separates inspection from disconnect. Retain the flat schematic. There is no verified geographic input or demonstrated benefit for a 3D renderer.
* [Android quick UI](https://github.com/devprogrmer/RouterX/actions/runs/52861399446) passed Compose and player checks. Full emulator and installed Windows evidence must be assessed independently.

## Private snapshot

| Collector | Windows rows with media | Android rows with media |
|---|---:|---:|
| Original | 391 / 415 | 88 / 89 |
| Secondary | 503 / 510 | 88 / 90 |
| Extended | 1347 / 1354 | 156 / 158 |

The union has media listed for 1476 / 1496 Windows and 209 / 212 Android IDs. Six brand entries excluded. The local preview has 15591 references and loads selected files on demand. Counts describe declarations, not unique decoded assets, verified editions or grants. No private media or manifest is packaged or uploaded. Distribution, third-party caching and publication are not cleared.

## Recovery

CheckPlan passed structurally for 226/504. Initial Verify stopped on missing evidence. After the individual review the structural gate passed for all 226 selections. Offline Graphify resolved DestinationMap. Five existing SQL parser gaps remain in 001.sql, 002.sql, billing.sql, support.sql and reverse-indexes.sql. None changed. Recheck directly if affected. No receipt or release decision.

## Review measurements at a1acbf7

[API 35 mobile build](https://github.com/devprogrmer/RouterX/actions/runs/52861399440/job/163643565316) passed. After warm-up, cold starts took 1209, 1214, 1154, 1173, 1173 and 1242 ms. Median 1191 ms, maximum 1242 ms against a strict 3000 ms limit. Start PSS ranged from 45032 to 45260 KiB. Foreground idle reported zero frames over 15 seconds with PSS/RSS 44201/168948 KiB. Background PSS/RSS was 41048/166384 KiB after 15 seconds. These are hosted emulator proxies only.

[Desktop screenshots](https://github.com/devprogrmer/RouterX/actions/runs/52861399566/artifacts/18285753109) show the 750 px Persian relay view with a mirrored client, path B selected and localized digits. The 1100 px English dual view shows the active A inspection separately from the service disconnect action. The selected path is not a routing preference.

[Windows package job](https://github.com/devprogrmer/RouterX/actions/runs/52861399566/job/163643565396) produced startup.jsonl for PR merge e3f4edea350cd3e4e9ce45756a218499619660de. Candidate warm (six) median 586 ms, fresh (four) 589 ms versus 587 and 583 ms at 7826f00. Maximum candidate 608 ms. All below 3000 ms. The installed English capture separates endpoint readiness from game traffic and withholds the unmeasured B reading.

[Android Frame](https://github.com/devprogrmer/RouterX/actions/runs/52861399440/job/163647021934) passed. The compact Persian dark Multipath view explains the missing comparison and opt-in. The English light Home shows no relay reading and disables boost without a profile. All seven migration jobs passed on API 29 through 35. Physical qualification remains separate.

The Windows package and installed-player jobs both passed. Edge ran 47 tests. Across 96 intervals per variant, static, flat and depth had median 16.7 ms, p95 16.8 ms and zero intervals over 33 ms. GPU utilization was not reported. The [IPv4 qualification](https://github.com/devprogrmer/RouterX/actions/runs/52861399440/job/163647022009) recorded 42 process CPU ticks over 35.018 seconds in the lobby and 42 over 35.019 seconds paused. Thread counts remained at 27 and 29 respectively. No conversion to battery consumption.

[Dual destination qualification](https://github.com/devprogrmer/RouterX/actions/runs/52861399440/job/163647021903) passed. The light 320 px view shows a selected second branch with 20 / 20 packets. The timing source remains destination 1. The last comparison paragraph continues in the scrolling region above bottom navigation. IPv6 and the final capture inventory passed. No screenshot establishes live commercial latency.

The skill gate records the selected instructions and evidence paths privately. Hosted receipts contain only sanitized identity, counts and hashes. Overlapping skills share the same underlying fixtures. Optional engine skills informed the decision against additional renderers. No Blender or Three.js implementation, commercial permission or physical GPU test is claimed.

## U06 client-to-backend inventory

Scope covers U06 controls and display inputs. Preserve the comprehensive reconciliation after U07. No U07 or K work is included.

| Feature | Windows input | Android input | Remaining boundary |
|---|---|---|---|
| Game scene | Local digest index and approved fallback plate | Installed package, document grant, bundled scene or icon | Private review HTML is separate from in-app storage. No remote entitlement, authenticated collector refresh or commercial distribution. E07 governs grants. |
| Start and stop | boost IPC, pending start or stop, discovery refresh | consent, GameService start or STOP, Session phase | Stop during a cancellable active phase uses the existing service. A pending command is not a completed disconnect. There is no new server cancellation API. |
| Failure and recovery | denied action, stale guard, recovering and fresh readings | Failed, Connecting, Waiting, Forwarding and sample expiry | No inferred outage cause or invented Android recovery state. |
| Interactive routes | measured path IDs 0 and 1 | signed destination ordinals 1 through 4 | Selection changes inspection only. Multiple connection slots may serve one destination. No claim of simultaneous radio use. |
| Primary and backup | single, dual and missing leg | first eligible timing source and per-destination counters | A and B are identifiers. A renderer cannot designate an authoritative primary or backup, or animate a switch without an event. |
| Direct comparison | opt-in on supported profiles, unavailable for booked or excluded cases | Session.comparison after eligible lobby replies | Results can expire and are not a general game RTT or a guaranteed improvement. |
| RTT, loss and stability | leg RTT, RTT change and QUIC loss | relay timing, change, loss and destination traffic | RTT change is not a jitter distribution. No synthetic stability score. Independent Android timing for all destinations is unavailable. |
| Region and server | eligible offers, epoch and optional slot | requested Session.region and approved profile | The requested region does not prove relay geography or actual egress. |
| Motion and power | visibility guard, motion preference, CSS transitions | focused effect, animator setting and power saver | No continuous packet effect, WebGL renderer or map service. U08 retains full resource qualification. |
| Privacy | local review, inspector state, packaged fallback | private media URI grant, numeric callback | No public collector inventory, private game image or address in the uploaded route study. |

The owner approved the Android destination diagram and Windows phase strip before integration. PR 10 merged at 34c935d947f9e057ed29538e917cf7749367b0ae with the same tree as a1acbf7. Main Android startup measured 1244, 1297, 1156, 1172, 1209 and 1192 ms. Median 1200.5 ms. No idle frames in 15 seconds. Foreground PSS/RSS 44083/169024 KiB and background 41062/166592 KiB. The two runner series are separate samples.

Main Windows startup on the same runner as its pinned 7826f00 reference produced six warm samples of 728, 733, 736, 736, 745 and 766 ms (sorted), median 736 vs 721.5 ms. Four fresh samples were 972, 1026, 1049 and 1236 ms, median 1037.5 vs 1083 ms. All were below 3000 ms. The opposing median changes do not establish an overall speedup. Main Edge passed 47 cases. Static, flat and depth each measured 16.7 ms median with p95 of 16.8, 16.7 and 16.8 ms respectively. No interval exceeded 33 ms. Keep the owner-approved flat version.

## Main acceptance

U06 Engineering Verified on integrated main 34c935d947f9e057ed29538e917cf7749367b0ae (PR #10). Desktop 52864168674, Android 52864168587 and Transport 52864216724 passed. All eight main workflows passed. Owner approved the Windows phase strip and Android destination diagram. U01 through U05 remain Verified. CheckPlan and Verify passed structurally for 226 of 504 with three receipts. See U06_COVERAGE.md for limitations. 44 engineering tasks and 8 external gates. 27 active, 17 future. Hold U07, K and release. Preserve the full post-U07 client and backend reconciliation.

* [Desktop](https://github.com/devprogrmer/RouterX/actions/runs/52864168674) and [quick UI](https://github.com/devprogrmer/RouterX/actions/runs/52864168637) covered pending and denied actions, rendering modes, the installer and installed player.
* [Android](https://github.com/devprogrmer/RouterX/actions/runs/52864168587) and [quick UI](https://github.com/devprogrmer/RouterX/actions/runs/52864168762) covered expiry, independent counts, rendering, startup, IPv4, IPv6 and migration. The dual capture again shows destination 2 with 20 sent and received and timing from destination 1.
* [Transport](https://github.com/devprogrmer/RouterX/actions/runs/52864216724) ran binary_forwarding including the paired transport exercise.
* [Register](https://github.com/devprogrmer/RouterX/actions/runs/52864168675), [source assurance](https://github.com/devprogrmer/RouterX/actions/runs/52864168744) and [lifecycle](https://github.com/devprogrmer/RouterX/actions/runs/52864168907) also passed at the tested revision.

The resumed review reused the existing U06 private selection and read hashes, reconciled them against fresh discovery and reviewed relevant excerpts. Structural checks cannot attest to full reading. Individual entries include restricted alternatives and shared evidence. See the three U06 receipts in skill-evidence for names and counts. Do not infer that every named tool was run.
