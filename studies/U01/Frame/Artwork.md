# Artwork and launcher review

## What the catalog can actually display

The hosted build derives artwork.csv and artwork.json from control/registry/directory.json. There are 500 distinct title IDs, 415 Windows listings and 89 Android listings, with four shared IDs. Of the Windows references, 412 are Steam listings. The other three point to Riot or Epic. The Android references are Google Play listings. Catalog membership does not prove installation, compatibility or a license. Only the identified files below have individual licenses.

Each title has seven independent slots for cover, cinematic background, landscape, portrait, logo, icon and alternate. The JSON is authoritative for the raw and rendered artwork hashes, permission reference and status. CSV is the compact operator review list. Empty sources mean unresolved, never an invitation to scrape. On 28 December 2026 a browser search review returned text for 504 official platform URLs across 500 IDs. The listing-review.json snapshot records titles and URLs. 502 pages referenced images, which can include store chrome. Two returned listing text alone. The publisher review searched the 236 distinct registry publisher strings, including variants and co-publishers, for press assets and permissions. publisher-review.json retains 128 candidate source URLs by publisher label, including repeats. Blank means no suitable additional lead was recorded. No search hit establishes authenticity of a particular asset, ownership or clearance. Some leads concern a different title, video, trademarks or press-only access. Check each title and slot separately. The hosted build joins these snapshots by URL, title ID and publisher. It makes no store requests.

- [Wube press kit](https://www.factorio.com/presskit) welcomes website artwork use. [Official artwork](https://www.factorio.com/artwork) supplies the [crash site](https://cdn.factorio.com/assets/img/artwork/crash-site.png). One illustration appears in two contextual sizes, in this design review only. © Wube Software Ltd. No standalone download, production clearance, logo rights or endorsement inferred. Obtain an explicit app and redistribution agreement before shipment.
- [Albion press materials](https://albiononline.com/presskit), [terms](https://albiononline.com/terms_and_conditions), [Supercell](https://supercell.com/en/fan-content-policy/), [Riot](https://www.riotgames.com/en/legal), [Xbox](https://www.xbox.com/en-US/Developers/Rules), [EA](https://help.ea.com/en/articles/security-and-rules/ea-content-policy/), [Epic](https://legal.epicgames.com/epicgames/fan-art-policy), [Minecraft](https://www.minecraft.net/en-us/usage-guidelines), [Valve](https://store.steampowered.com/legal/trademark_policy), [Ubisoft](https://www.ubisoft.com/legal/export/documents/en-US-termsofuse-4.0.pdf), [Activision](https://www.activision.com/en/legal/terms-of-use) and [Paradox](https://www.paradoxinteractive.com/contact) are starting points. Availability in a press or fan kit is insufficient to distribute assets in a commercial client.
- [Steam graphical asset rules](https://partner.steamgames.com/doc/store/assets/rules) describe publisher submissions. Treat store imagery as unavailable until a rightsholder grants the intended reuse. Titles without a licensed slot have a typographic fallback. No invented cover, silhouette or imitated game mark. No private license agreements or independent legal signoff were available. Examples of differentiated publisher review include the [Bandai Namco press center](https://www.bandainamcoent.com/press-center), [Team17 press hub](https://www.team17.com/press-and-creator-hub), [2K assets](https://newsroom.2k.com/resources) and [Blizzard mark guidelines](https://www.blizzard.com/en-gb/legal/8bcb0794-6641-4ce3-a573-8eb243bab342/blizzard-entertainment-logo-and-trademark-guidelines). Neither a kit nor a trademark policy establishes an app license. For a new URL, update the source review before hosted publication of the evidence. New assets default to unresolved.

## Offline packages

Unpack Windows-Frame.zip or Android-Frame.zip. Open WindowsLocal.html or AndroidLocal.html directly. No server, login or store is required. The Windows icon adapter is optional. The Android emulator fixture and APK are separate from the HTML browser benchmark. Choose Change game to see the library. Image credits are in each illustrated profile and under More → Artwork. The device-specific pages select EVE Online and Minecraft initially. The catalog order keeps pins first and then surfaces games with locally available media.

The hosted workflow acquires only the files named in acquire.mjs from Wikimedia Commons. The exact source SHA-256 must match before decoding. No external API or network call is needed to display the packages. WebP is the fallback when an AVIF background cannot be decoded. GSC Game World JPEGs stay byte-identical with their GNU Free Documentation License and notices included. CC renditions retain their original licenses. Each linked file page in the credits supplies the source and author. These are individual image rights. No publisher endorsement, right to use a mark as RouterX branding or complete regional commercial signoff is implied.

| Title | Included media | Limits |
|---|---|---|
| Rocket League | Psyonix original square cover and logo | CC BY-SA 4.0. The vector logo derives from the mark on the licensed cover. |
| SCP: Secret Laboratory | Northwood Studios screenshots and logo | CC BY-SA 3.0. Public SCP material only. |
| EVE Online | Three CCP Games gameplay images | CC BY-SA 3.0. Historical captures, including Empyrean Age. |
| Cossacks 3 | Three original GSC Game World screenshots | GNU FDL 1.2 or later. No changes to the JPEG documents. |
| Factorio | Wube Software screenshot | CC BY-SA 4.0. Specifically the Space Age expansion. The separate crash-site illustration stays in the contextual Frame study. |
| Age of Empires IV | 2021 official concept art | CC BY 3.0 from the reviewed Xbox Games Extended recording. Original game art, no Anniversary Edition packaging claim. |
| Minecraft | The End screenshot | Xbox México CC BY 3.0. General gameplay illustration, no mobile capture claim. |
| War Robots | Official channel promotional artwork and logo | CC BY 3.0. Promo art fills the cover and background slots. |
| PUBG MOBILE | Black brand logo | CC BY 3.0. Credit PUBG MOBILE, Krafton, Level Infinite and LightSpeed Studios. |

Every new directory entry enters the platform build at the next generation. Missing permissions leave a text card. Review open-leads.json as untrusted discovery data, including unrelated games or other same-name results. Never auto-import these leads. blockers.csv lists remaining slots per title. Artwork rights in artwork.json are per file. A successful lookup or usable local icon never grants permission to ship another asset.

To include a private release in the offline pages, pass --release followed by a trusted origin directory and public PEM key to review.mjs in an authorized private build after the acquisition step. Only records approved for both cache and bundle are eligible. Generate a new version to replace or remove artwork. Never attach a private release to public Actions or Git. The signed private release profile expires within 24 hours. Open-license bundled content can still display offline without renewal.

Cold and reload timings in offline.json are navigation to verified initial image decode, three fresh Chromium processes per platform using local files with network disabled. usedSize is JS heap before navigating the library. Decoded RGBA is a separate estimate from dimensions and excludes GPU and renderer overhead. Android dumpsys reports an emulator process sample. These do not describe Windows native memory or a physical phone.

## First-party artwork delivery

Frame renders image bytes in its own cards, selection panel and background. There are no storefront controls. The review launcher links local comparison captures to the full interactive pages. The portable HTML has no delivery credentials or configured remote. WindowsLocal and AndroidLocal stay offline. The hosted browser exercises the complete path against a disposable intercepted origin. The production Tauri and Compose clients, live CDN, account roles, secrets manager and legal review are outside this review build.

Use node artwork-cli.mjs with a private job JSON path from this directory in the isolated hosted environment. Never commit jobs, keys, grants or source files. Each job is trusted configuration created by the role owner. Never accept job paths from a submitter. The private key is a PEM file path. Public keys use SPKI PEM. Use distinct P-256 keys and a single writer per release channel.

| action | Private job fields | Result |
|---|---|---|
| upload | privateKey, input, grant, staging, output | Read reviewed PNG/JPEG and grant JSON. Strip metadata and resize without cropping into two bounded WebP variants. Sign input hash, variant hashes and grant. Write a new private draft. |
| approve | privateKey, operator, draft, output | Inspect originals, rendered bytes and rights record first. Check pinned operator signature and countersign with an independent reviewer key. |
| publish | privateKey, operator, reviewer, approvals, version, until, staging, origin | Supply the full array of approved file paths. Recheck both signatures and hashes. Copy immutable objects, then replace manifest.json. Omit a slot in a higher revision to withdraw it. |

The grant needs id, slot, private reference, until in Unix milliseconds and separate Boolean decisions for worldwide, commercial, nativeDisplay, redistribute, resize, noCreditRequired and cache. Logo and icon require branding too. This conservative delivery profile rejects limited territories and mandatory credits until their enforcement is implemented. No cache grant means memory only. Do not equate any Boolean with legal evidence. Keep signed drafts and decisions in protected storage. Verify that withdrawal also purges old CDN objects at the operator origin. The study only removes client references and cached objects. Single-writer publishing, origin access controls, protected audit retention, codec isolation, key rotation and rollback-resistant platform storage need production qualification.

Configure the trusted build with deliveryConfig containing root (the RouterX HTTPS origin ending in /) and key (public JWK only). Serve the manifest uncached and objects by SHA-256. Limit cross-origin access to RouterX. Manifest lifetime is at most 24 hours. Startup, reconnection and 15-minute refresh verify signed snapshots. Cached valid objects survive offline restart. Missing, changed or damaged objects are fetched on demand with four transfers at most, omitted credentials and no redirects. A changed hash cannot inherit rights from stale bytes. An unreachable feed keeps the last unexpired signed manifest. Clearing browser storage also clears the revision floor. Hosted fixtures cover the review implementation only.

## Acquisition decisions

- [IGDB](https://api-docs.igdb.com/) is the first partnership candidate. Register a confidential Twitch application with two-factor authentication, keep its client secret server-side and use the client-credentials token flow. Request the commercial partnership from partner@igdb.com and agree on visible attribution. The FAQ permits local caching and serving data. Confirm title-specific artwork, marks, variants, offline packages and RouterX CDN rights in writing. Match exact editions through games, covers, artworks and screenshots. No import or account created.
- [RAWG API terms](https://rawg.io/tos_api) require registration and a key. Confirm attribution with active links and eligibility with api@rawg.io. Section 8 lists 20,000 monthly requests and audience limits for free use. Section 6.5 disclaims ownership. No separate commercial image cache or redistribution clearance recorded.
- [Riot](https://developer.riotgames.com/policies/general) requires product registration and Approved or Acknowledged status for monetization, free access and transformative paid value. Request exact branding rights separately. [Paradox](https://www.paradoxinteractive.com/contact) directs press asset requests to pr@paradoxinteractive.com. [Wube](https://www.factorio.com/support/press-kit) lists press@factorio.com. Ask for native app, cache, resizing and CDN rights independently. No outreach sent.

## Authorized detection proposal

Windows inventory.rs already recognizes Steam, Epic, Riot, EA, Ubisoft, Battle.net, Rockstar, Microsoft and standalone roots as hints. Paths alone never authorize routing. For packaged titles consider [current-user package queries](https://learn.microsoft.com/en-us/uwp/api/windows.management.deployment.packagemanager.findpackagesforuser) only where capabilities permit. Consider [ISteamApps](https://partner.steamgames.com/doc/api/ISteamApps) only with approved partner integration and scope. No generic launcher-wide entitlement assumption. Unsupported launchers require an explicit user choice and signed local verification. Do not scrape private launcher stores, read account sessions, inject code or attach to games.

On Android use [narrow package visibility](https://developer.android.com/training/package-visibility/declaring) with approved identifiers, signer/build and split-set matching and user-granted VpnService consent. Use only a documented, scoped launcher action after consent, verified process eligibility and a ready session. Independent start and exit events must match the same approved instance. Cancel on stale identity, user disconnect or revoked permission. The preview simulates these events locally. Real launchers, device APIs and commercial games are untested.

## Title-by-title media search

The second pass searched each of the 500 listing names for official game media, press kits, logos and key art. media-review.json includes every ID. Of those, 105 have a candidate media, press or usage page retained for investigation. The rest have no additional title search result retained. Some leads are shared across games or concern another platform. See coverage.json for the union with publisher and policy leads. These are discovery records. No asset was downloaded by this search, no private terms were obtained and none of these links automatically enables an image.

For example, the [VALORANT media collection](https://playvalorant.com/en-us/media/) links to [Riot’s project policy](https://www.riotgames.com/en/legal). No applicable commercial exception has been demonstrated. The [Warframe creator program](https://www.warframe.com/en/community/creators) and [Supercell media center](https://supercell.com/en/media-center/) are additional leads. Before using any asset, check game, edition, platform, use, modification, expiration, trademark and commercial distribution conditions. In artwork.json each slot records the lead separately from the authorized source. A null grant means no written grant on file.

## Provider review for every registry row

The operator CSV identifies the applicable store, title or publisher lead, blocker, required scope and next action. Candidate links can be mismatched. A publisher label identifies where to start verification, not the owner of every right. This pass applies the following provider decisions to the existing research. Additional agreements remain outstanding.

- [Steam Web API](https://steamcommunity.com/dev/apiterms) covers identified applications and Steam Data. No registered integration or licensed offline artwork feed was supplied. Store CDN URLs are insufficient.
- [Google Play edits.images](https://developers.google.com/android-publisher/api-ref/rest/v3/edits.images) manages listing images within a publisher edit. No authorized publisher edit access or sublicense was supplied.
- [IGDB](https://api-docs.igdb.com/) offers commercial partnerships. Obtain the agreement including image use and offline rights. [RAWG](https://rawg.io/apidocs) requires an API key and has usage and attribution conditions. No approved account, applicable plan or evidence of publisher-origin offline rights was available. Community uploads lack verified publisher provenance.
- [Albion](https://albiononline.com/presskit) offers a kit. Confirm commercial in-product rights separately for both platforms. [Wube](https://www.factorio.com/support/press-kit) requests a game link, included in Windows artwork credits. Press-only archives are excluded.

No outreach, purchases or third-party account access. The title-level searches are prior discovery evidence. This review does not certify exhaustive license review of every lead.

## Device icons and provider review

| Source | Local display | Remote display | Cache | Commercial redistribution |
|---|---|---|---|---|
| Windows [Shell](https://learn.microsoft.com/en-us/windows/win32/api/shellapi/nf-shellapi-shgetfileinfow) | Selected installed EXE icon | None | Temporary private preview | No grant inferred |
| Android [PackageManager](https://developer.android.com/reference/android/content/pm/PackageManager) | Visible installed app after consent | None | In memory for this activity | No grant inferred |
| [Steamworks](https://partner.steamgames.com/doc/api/ISteamApps) | Check membership and installation only within approved integration | No generic image feed established | None here | No grant inferred |
| [Google Play](https://developer.android.com/distribute/marketing-tools/linking-to-google-play) | Use OS adapter instead | Listing link, no catalog image feed established | None | No grant inferred |
| [Epic](https://dev.epicgames.com/docs/epic-games-store/store-presence/localize/localize-assets) | Shell for installed files | Publisher tooling for its own product | None | No third-party catalog license established |
| [Riot](https://developer.riotgames.com/policies/general) | Shell or PackageManager | Register product, check game-specific asset policy and monetization | Only within approved terms | No blanket logo rights |
| [IGDB](https://api-docs.igdb.com/) | No imports here | Seek commercial partnership and app credentials | Confirm under agreement | Confirm separately |
| [RAWG](https://rawg.io/tos_api) | No imports here | Key and attribution, confirm current commercial eligibility under applicable terms | Confirm retention | No assumed sublicense |
| [SteamGridDB](https://www.steamgriddb.com/faq) | No imports | Community uploads lack uniform publisher provenance | None | No verified clearance |
### Private native previews

Windows: keep FrameIcons.ps1, devices.json and WindowsLocal.html together. Use Windows PowerShell under the current user, subject to normal execution policy. The script asks for a title and an explicitly selected local game executable. Enter a blank name to finish. Open the private HTML path shown, then close it and press Enter to delete the temporary file. Do not copy or upload that file. Abrupt termination may leave a Frame-*.html file in LocalAppData. This manual mapping never launches the executable. It rejects UNC paths, shortcuts and reparse points. It does not authenticate the game or prove ownership. Pick the actual game binary, not a launcher.

Android: Frame-study.apk is an isolated disposable review build. The consent prompt precedes inspection of the 89 exact [package queries](https://developer.android.com/training/package-visibility/declaring). Skip leaves the list untouched. No INTERNET, external storage or QUERY_ALL_PACKAGES permission. No JavaScript bridge or external navigation. A package label alone is insufficient to authenticate game identity. Relaunch the study to re-read changes. The test-only build checks its own system-provided icon and does not ship in the consent-enabled artifact.
## Additional stills with reviewed permissions

Only the named frames are covered. Keep the original credit and license link with each WebP or AVIF rendition. No trademark license or endorsement is inferred.

* Xbox México released [Xbox Masterclass](https://commons.wikimedia.org/wiki/File:Xbox_Masterclass_–_TIPS_y_consejos_para_ser_un_experto_en_Minecraft.webm) under CC BY 3.0, confirmed on 12 October 2025. The Nether and Husk files identify that same source. Hold the separate Minecraft logo pending clearance. The Nether still also has its own 4 October review.
* Innersloth cosmetics and banana cat stills have individual CC BY 3.0 reviews on 17 September and 11 June 2025. These are game images, not launcher icons.
* Dream Games Royal Match main and level 1300 screenshots each carry archived Wikimedia VRT permission and CC BY-SA 4.0. No individual artist is named. Share converted versions on the same terms.
* Both Mortal Kombat X character stills cite [the announcement trailer](https://commons.wikimedia.org/wiki/File:Who%27s_Next_-_Official_Mortal_Kombat_X_Announce_Trailer.webm), reviewed 19 May 2024 under CC BY 3.0. No audio or video is included.
* Withhold the other Age of Empires and Halo candidate stills from the digest batch pending independent source license confirmation. Hash collection alone conveys no rights.
* Age of Empires IV content editor interface 001 was checked against the archived publisher source on 16 July 2025 under CC BY 3.0. The separate Mortal Kombat 1 Lin Kuei still was confirmed on 23 June 2024 under CC BY 3.0. Poster review only requests static JPEG previews for reviewed works. Never retrieve trailers, audio or arbitrary media links.
* KEEN SWH LTD Space Engineers screenshots 1, 10 and 11 are sourced from the developer picture gallery. All three have confirmed Wikimedia VRT permission under CC BY-SA 3.0. Their resized WebP and AVIF renditions retain that license.
* The publisher premiere card for Age of Empires II DE and deck interface for III DE come from two different CC BY 3.0 sources confirmed on 19 January 2022. The Erangel image comes from PUBG MOBILE, confirmed on 27 December 2024. The build downloads only digest-pinned JPEG stills. Source credits identify the original works. No official box art is inferred.
* The World of Tanks North America light tank still derives from a CC BY 3.0 source confirmed on 5 December 2019. The Age of Empires II October Update source was confirmed on 19 January 2022. Hold the Spawn crossover still for separate third-party rights review.
* Capcom France C. Viper and Sagat previews were individually reviewed on 8 August 2025 and the Inca overview on 19 January 2022 under CC BY 3.0. All three are stills, not packshots.

## Supplemental permissions

Each profile keeps its existing primary roles. Additional stills count separately. Hosted evidence 52271594305 captured the individual file revisions. 52271031988 pins the bytes. The [Xbox México parent license review](https://commons.wikimedia.org/w/index.php?oldid=1302652825) confirms the exact source ID attributed by each included Minecraft file. Only static images are used. The Royal Match artist is unspecified. All ShareAlike files retain their original terms. The GFDL files are verbatim with full notices.

| File revision | Credit | License | Evidence |
|---|---|---|---|
| [Royal_Match_gameplay1.jpg](https://commons.wikimedia.org/w/index.php?oldid=1216633970) | Dream Games (source, individual author unspecified) | CC BY-SA 4.0 | VRT 2022051610009287 |
| [Space_Engineers_2.jpg](https://commons.wikimedia.org/w/index.php?oldid=681524476) | KEEN SWH LTD | CC BY-SA 3.0 | VRT 2014040410010153 |
| [Space_Engineers_3.jpg](https://commons.wikimedia.org/w/index.php?oldid=681524845) | KEEN SWH LTD | CC BY-SA 3.0 | VRT 2014040410010153 |
| [Space_Engineers_4.jpg](https://commons.wikimedia.org/w/index.php?oldid=681525143) | KEEN SWH LTD | CC BY-SA 3.0 | VRT 2014040410010153 |
| [Space_Engineers_5.jpg](https://commons.wikimedia.org/w/index.php?oldid=1138888993) | KEEN SWH LTD | CC BY-SA 3.0 | VRT 2014040410010153 |
| [Space_Engineers_6.jpg](https://commons.wikimedia.org/w/index.php?oldid=1145360611) | KEEN SWH LTD | CC BY-SA 3.0 | VRT 2014040410010153 |
| [Space_Engineers_7.jpg](https://commons.wikimedia.org/w/index.php?oldid=1318034992) | KEEN SWH LTD | CC BY-SA 3.0 | VRT 2014040410010153 |
| [Space_Engineers_8.jpg](https://commons.wikimedia.org/w/index.php?oldid=1029849122) | KEEN SWH LTD | CC BY-SA 3.0 | VRT 2014040410010153 |
| [Space_Engineers_9.jpg](https://commons.wikimedia.org/w/index.php?oldid=681526577) | KEEN SWH LTD | CC BY-SA 3.0 | VRT 2014040410010153 |
| [Space_Engineers_12.jpg](https://commons.wikimedia.org/w/index.php?oldid=1189283324) | KEEN SWH LTD | CC BY-SA 3.0 | VRT 2014040410010153 |
| [Space_Engineers_13.jpg](https://commons.wikimedia.org/w/index.php?oldid=681524562) | KEEN SWH LTD | CC BY-SA 3.0 | VRT 2014040410010153 |
| [Cossacks_3_screenshot_1.jpg](https://commons.wikimedia.org/w/index.php?oldid=868912426) | GSC Game World | GFDL | VRT 2009020610021884, original JPEG |
| [Cossacks_3_screenshot_6.jpg](https://commons.wikimedia.org/w/index.php?oldid=868912434) | GSC Game World | GFDL | VRT 2009020610021884, original JPEG |
| [EVE_Online_-_Caldari_Freighters.jpg](https://commons.wikimedia.org/w/index.php?oldid=1238477387) | CCP Games / Perplexing | CC BY-SA 3.0 | VRT 2006120410017423 |
| [The_four_playable_EVE_races_as_seen_during_character_creation.png](https://commons.wikimedia.org/w/index.php?oldid=1308212727) | CCP Games / Perplexing | CC BY-SA 3.0 | VRT 2006120410017423 |
| [Eve_Online_-_pod_in_space_(Trinity_Premium_graphics).jpg](https://commons.wikimedia.org/w/index.php?oldid=1036079370) | CCP Games | CC BY-SA 3.0 | VRT 2006120410017423 |
| [Minecraft_-_1.14_villagers.jpg](https://commons.wikimedia.org/w/index.php?oldid=1261936022) | Xbox México | CC BY 3.0 | Xbox México T1Ua2SVUhYw, parent review 1302652825, 2025-10-12 |
| [Minecraft_-_1.18_mountains.jpg](https://commons.wikimedia.org/w/index.php?oldid=1261936145) | Xbox México | CC BY 3.0 | Xbox México T1Ua2SVUhYw, parent review 1302652825, 2025-10-12 |
| [Minecraft_-_Block_breaking_(Full_frame).png](https://commons.wikimedia.org/w/index.php?oldid=1311984019) | Xbox México | CC BY 3.0 | Xbox México T1Ua2SVUhYw, parent review 1302652825, 2025-10-12 |
| [Minecraft_-_Block_breaking.jpg](https://commons.wikimedia.org/w/index.php?oldid=1309853610) | Xbox México | CC BY 3.0 | Xbox México T1Ua2SVUhYw, parent review 1302652825, 2025-10-12 |
| [Minecraft_-_Deep_Dark.png](https://commons.wikimedia.org/w/index.php?oldid=1261936354) | Xbox México | CC BY 3.0 | Xbox México T1Ua2SVUhYw, parent review 1302652825, 2025-10-12 |
| [Minecraft_-_End_city.jpg](https://commons.wikimedia.org/w/index.php?oldid=1261936429) | Xbox México | CC BY 3.0 | Xbox México T1Ua2SVUhYw, parent review 1302652825, 2025-10-12 |
| [Minecraft_-_Frozen_ocean.jpg](https://commons.wikimedia.org/w/index.php?oldid=1303832867) | Xbox México | CC BY 3.0 | Xbox México T1Ua2SVUhYw, parent review 1302652825, 2025-10-12 |
| [Minecraft_-_Jungle.jpg](https://commons.wikimedia.org/w/index.php?oldid=1261936786) | Xbox México | CC BY 3.0 | Xbox México T1Ua2SVUhYw, parent review 1302652825, 2025-10-12 |
| [Minecraft_-_Lush_caves.jpg](https://commons.wikimedia.org/w/index.php?oldid=1261936877) | Xbox México | CC BY 3.0 | Xbox México T1Ua2SVUhYw, parent review 1302652825, 2025-10-12 |
| [Minecraft_-_Piglins_bartering.jpg](https://commons.wikimedia.org/w/index.php?oldid=1261936966) | Xbox México | CC BY 3.0 | Xbox México T1Ua2SVUhYw, parent review 1302652825, 2025-10-12 |
| [Minecraft_-_Stray.jpg](https://commons.wikimedia.org/w/index.php?oldid=1267901790) | Xbox México | CC BY 3.0 | Xbox México T1Ua2SVUhYw, parent review 1302652825, 2025-10-12 |
| [Minecraft_-_Taiga.jpg](https://commons.wikimedia.org/w/index.php?oldid=1261937159) | Xbox México | CC BY 3.0 | Xbox México T1Ua2SVUhYw, parent review 1302652825, 2025-10-12 |
| [Minecraft_Bedrock_Inventory_in_Creative_Mode.png](https://commons.wikimedia.org/w/index.php?oldid=1261937618) | Xbox México | CC BY 3.0 | Xbox México T1Ua2SVUhYw, parent review 1302652825, 2025-10-12 |
| [Minecraft_Bedrock_Inventory.png](https://commons.wikimedia.org/w/index.php?oldid=1281132517) | Xbox México | CC BY 3.0 | Xbox México T1Ua2SVUhYw, parent review 1302652825, 2025-10-12 |
| [Minecraft_Creeper_(Crop).png](https://commons.wikimedia.org/w/index.php?oldid=1317599910) | Xbox México | CC BY 3.0 | Xbox México T1Ua2SVUhYw, parent review 1302652825, 2025-10-12 |
| [Minecraft_Creeper_2.png](https://commons.wikimedia.org/w/index.php?oldid=1261940478) | Xbox México | CC BY 3.0 | Xbox México T1Ua2SVUhYw, parent review 1302652825, 2025-10-12 |
| [Minecraft_Creeper.png](https://commons.wikimedia.org/w/index.php?oldid=1261941311) | Xbox México | CC BY 3.0 | Xbox México T1Ua2SVUhYw, parent review 1302652825, 2025-10-12 |
| [Minecraft_Enderman.png](https://commons.wikimedia.org/w/index.php?oldid=1317598909) | Xbox México | CC BY 3.0 | Xbox México T1Ua2SVUhYw, parent review 1302652825, 2025-10-12 |
| [Minecraft_Pig.png](https://commons.wikimedia.org/w/index.php?oldid=1261942209) | Xbox México | CC BY 3.0 | Xbox México T1Ua2SVUhYw, parent review 1302652825, 2025-10-12 |
| [Minecraft_Skeleton.png](https://commons.wikimedia.org/w/index.php?oldid=1317600086) | Xbox México | CC BY 3.0 | Xbox México T1Ua2SVUhYw, parent review 1302652825, 2025-10-12 |
| [Minecraft_Spider.png](https://commons.wikimedia.org/w/index.php?oldid=1317598475) | Xbox México | CC BY 3.0 | Xbox México T1Ua2SVUhYw, parent review 1302652825, 2025-10-12 |
| [Minecraft_Zombie.png](https://commons.wikimedia.org/w/index.php?oldid=1317597937) | Xbox México | CC BY 3.0 | Xbox México T1Ua2SVUhYw, parent review 1302652825, 2025-10-12 |
| [Screenshot_of_a_player_mining_for_diamonds_in_Minecraft.png](https://commons.wikimedia.org/w/index.php?oldid=1267904657) | Xbox México | CC BY 3.0 | Xbox México T1Ua2SVUhYw, parent review 1302652825, 2025-10-12 |
| [Xbox_Masterclass_Redstone_circuits_(cropped).png](https://commons.wikimedia.org/w/index.php?oldid=1267905806) | Xbox México | CC BY 3.0 | Xbox México T1Ua2SVUhYw, parent review 1302652825, 2025-10-12 |
| [Xbox_Masterclass_Redstone_circuits.png](https://commons.wikimedia.org/w/index.php?oldid=1261945516) | Xbox México | CC BY 3.0 | Xbox México T1Ua2SVUhYw, parent review 1302652825, 2025-10-12 |
| [Among_Us_hats_cosmetics.jpg](https://commons.wikimedia.org/w/index.php?oldid=1323506347) | Innersloth | CC BY 3.0 | Innersloth P9nqtnKCfsc, 2025-09-17 |
| [Cossacks 3 screenshot 2](https://commons.wikimedia.org/w/index.php?oldid=868912428) | GSC Game World | GFDL 1.2 or later | VRT 2009020610021884, original JPEG |
| [PodInSpaceAlongsideWreck](https://commons.wikimedia.org/w/index.php?oldid=1185821498) | CCP Games | CC BY-SA 3.0 | VRT 2006120410017423, license migration |
| [SCP Secret Laboratory library capsule](https://commons.wikimedia.org/w/index.php?oldid=1113667798) | Northwood Studios | CC BY-SA 3.0 | Commons reviewer confirmed the scpslgame.com source on 30 May 2024 |
