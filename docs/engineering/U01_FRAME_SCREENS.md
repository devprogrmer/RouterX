# Frame • player journeys and acceptance boundaries

This crosswalk covers the private FramePreview entry point. It supersedes the older [screen inventory](../../studies/U01/Frame/Coverage.md) for private navigation. That inventory still records native implementation and service evidence. The preview makes no connections, executes no games, applies no routing policies and does not change accounts.

| Player goal | Where to go | Behavior under review and source boundary |
|---|---|---|
| Choose a game | Library → Search → title → Select game → Home | English and Persian aliases, Arabic keyboard variants, digit normalization, recent queries and six suggestions. Exact names and aliases rank above partial or phonetic matches in default order. [Library](../../studies/U01/Frame/library.js), G01 remains partial. |
| Browse applications | Apps or category menu | Games, launchers and stores, browsers, voice and messaging, streaming and media, social, AI, emulators, cloud gaming and services. A catalog entry is a review candidate only. |
| Organize the shelf | Favorites, Pinned, Recent, filters, list, title dialog | Stars and pins are independent. Installed is a manual demonstration flag. Recent means simulated use. Grid and list share the same selection and virtual window. Menu → Game collections retains the original game-only shelf with scan, collection, suggestion and request examples. |
| Switch device catalogs | Platform selector in Library | Shared IDs can have two independent preferences. Only the local, platform-specific manifest can supplement a platform listing. A reviewed brand icon can represent an already listed app across platforms. No eligibility inference. |
| Configure companions | Open Discord and Spotify separately → Add companion | Game and companions have separate route, policy and region fields. Select the footer summary to review all selected entries. Home shows each app and opens its preferences when disconnected. No companion access grant or traffic forwarding. |
| Resume a profile | Home title or Library details | Local storage holds review IDs, route, policy, region, pins, favorites, search and view state. Browser tab storage holds the original automation profile. Consent, live sessions, payment and support data are excluded from persistent selections. |
| Control one session | Home action → consent → disconnect | Modal lists the game and companion choices separately. Simulated consent applies to the game. Failure, refusal, expiry, sign-out, service and offline examples are available under Demo. G02/G03 identity and isolation requirements remain independent. |
| Pick a region | Home city → automatic or a city | Automatic uses a sample recommendation. Explicit city selection stays manual even when choosing Frankfurt. Country, flag and city aid recognition. E04 and E05 remain open. |
| Choose routing | Home connection or Multipath | Smart route represents the selection decision. Direct, one relay, multi-hop and multipath are distinct path choices. Multi-hop models sequential relays. Multipath illustrates parallel paths with a common exit. [Route view](../../studies/U01/Frame/frame.js) and [routing source](../../src/routing.rs). |
| Choose repair policy | Multipath → Connection policy or title dialog | Automatic 35%, Low data 0%, Lowest latency 5%, Maximum stability 35%, Competitive 25%, Balanced 15%. These are maximum simulated repair allowances, never promised savings. See [desktop policy choices](../../desktop/src/main.tsx) and [shared labels](../../studies/U01/Frame/frame.html). |
| Check path health | Home, Multipath, Network → Health | Elapsed time, active path count and survivor. Inspect A/B, standby, paired links and individual samples in the diagram. Two relay paths may share an access link. No physical independence claim. |
| Recover a connection | Demo → one path active → Multipath → restore | Simulated failover and path recheck are separate from exit loss. Interruption can end a session. No service restoration or game continuity guarantee. |
| Compare performance | Home comparison → Network → Analysis | Direct versus selected latency on the same simulated endpoint. Jitter, loss, tail and history use examples. Unknown readings use a dash. No game RTT, speedup or ISP claims. |
| Understand recommendations | Menu → AI insights, Privacy | Optional local examples, confidence and fallback to ordinary controls. No model or provider call. I01–I04 remain scoped to controlled engineering fixtures. |
| Review sessions | Menu → History → report | A completed simulated connection creates a tab-local record with duration and route data. Reload ends the session. |
| Manage access | Account, Subscription, Payments, Devices, Sessions | Illustrative renewal, plan, limits, seats and device controls. No billing or enrollment. B01–B05 hosted services and E06 remain separate. |
| Resolve problems | Menu → Health, Service status, Support, Notifications | Diagnostics and support use examples. No message is sent. No personal data is needed. |
| Set preferences | Menu → Settings, Privacy, shortcuts, tray or phone setup | Desktop mini, shortcuts and Android consent are study interactions. No OS changes. Appearance and language carry between Home and Library. |
| Onboard | Menu → Welcome | First-run flow and simulated permission states. No credentials. |
| Inspect artwork | Library → title gallery | Read-only references to recorded local files. Missing imagery uses title and category. Store widgets and fabricated marks are excluded. [Editor](../../studies/U01/Frame/Sync.ps1). |

## Review scope

The design goal is to select a game, choose a region and understand the next action without opening an analytics dashboard. [ExitLag’s route selection guide](https://www.exitlag.com/blog/games-reduce-lag-high-ping/) informed the short path. [Steam’s library overview](https://store.steampowered.com/libraryupdate/?l=english) informed recent and saved access. [Discord’s mobile layout notes](https://support.discord.com/hc/hi-in/articles/12654190110999-New-Mobile-App-Layout) informed persistent destinations and contextual search. These are interaction references. No artwork, metrics, visual identity or commercial eligibility is inferred from them.

The browser proposal does not implement U02–U08, J15–J18, a release, a production service or native visual approval. No acceptance row or receipt. See the [register](REMAINING_WORK.md) for authoritative scope.

## Simultaneous selection

For the updated journey and detailed evidence use the [U01 matrix](U01_FRAME_MATRIX.md). Select another game to add it and focus its scene. Existing games stay selected. The footer summary filters the shelf, while Sessions manages per-entry preferences and simulated connections. Load example on Windows to review the four configured entries. Application-only selections work without selecting a game. Use the manager to disconnect, edit a profile, reconnect, name a group or recover a failed entry. Reload clears simulated connections and retains platform-scoped selections. No new production consent is implied.

