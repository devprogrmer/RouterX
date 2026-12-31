# RouterX · execution checklist

Read [plan](plan.md) and [agent instructions](START_HERE.md). All boxes start open for reconciliation, including existing partial or verified capabilities. Link existing evidence before adding work. A check requires the associated acceptance record and any applicable field result. Each group inherits its dependencies and relevant hosted suites. Split independent clauses into small child tasks before coding, one behavior and regression per change. Checkpoint after each meaningful change and review the integrated flow every two or three slices.

## 0.0.1 · recover and govern

Start with AGENTS, docs/engineering, tools and .github/workflows. Use work-register, assurance and affected product workflows.

- [ ] P01 · Recover current HEAD and W03. Compare live IPC tests for session change, stale consent, key rotation, revoked grant and renewal against installed behavior. Record missing positive and negative controls. Preserve other edits and inspect SEC-2 separately.
- [x] P02 · Map this list to the numbered ledger per [accounting rules](plan.md). Review every W01/W02/W06, E01/E02, Z01–03 and M2/M7 reference. Test that migration rejects false completion, invalid totals and altered historical receipts. Report deferred and active obligations separately. [Hosted rehearsal and scope](../docs/engineering/P02_COVERAGE.md).
- [x] P03 · Enforce skill reporting across recovery, scope changes and task transitions. Cover absent, empty, changed, duplicate, stale and incomplete plans and receipts. CheckPlan precedes edits, Verify precedes verified closure. Test rejection of missing evidence on hosted CI and preserve recovery snapshots even on failure.
- [x] P04 · Review how to require checks on protected branches and flag unreviewed changes without exposing private catalogs. Record actual enforcement limits. Exercise missing and failed checks on disposable fixtures. Escalate settings requiring owner authority. Do not equate structural checks with faithful use. [J02 evidence](../docs/engineering/TEST_RESULTS.md#j02-review-advisory)

## Inter-node links · after P02, before new link activation

- [ ] FAB1 · Execute [PAIR1–PAIR8](tunnel-preflight.md) in order. Deliver server-pair testing, independent transport adapters, operator results, guarded activation and qualified fallback. Keep client T04 separate and verify both. No automatic acceptance from existing fabric tests.

- [ ] FAB2 · [AUTO1–AUTO7](tunnel-preflight.md#end-to-end-acceptance) connect T04 and FAB1 to one-click Auto on Windows and Android. Reconcile coverage at P02, then qualify the complete player journey and operator diagnostics before promotion.

## Windows · P01–P02, M2, T04/G01

Targets windows/service, desktop/src and control/internal/platform. Hosted Windows, Desktop, Transport, assurance and package inventory.

- [ ] WIN1 · Produce the configured-mode support matrix in [plan](plan.md). Prove an authorized game can connect, another user, process, stale build or shared destination cannot borrow access, and consent withdrawal stops forwarding.
- [ ] WIN2 · Compare configured-only, signed Wintun and WireGuardNT. Document license, trust chain, supported OS, adapter ownership, interface changes, route/DNS effects and rollback. For each eligible candidate prove dual-stack TCP/UDP isolation with simultaneous unrelated flows and shared IPs. Reject any ambiguous path. Record an ADR before integration.
- [x] WIN3 · Standard only. Preserve the verified J03 driver-free inventory and installation controls. No Native acceptance inherited.
- [x] WIN4 · W03–05. Complete protected enrollment, grant expiry, reconnect, tray and startup preferences. Simulate sleep, interface loss, crash, reboot and uninstall. Compare routes, DNS, filters, processes and adapters before and after. Require E02 for physical sessions and anti-cheat.
- [ ] WIN5 · W06/E01. Exercise Store eligibility and service packaging decision, installer migration, tamper rejection, interrupted upgrade, predecessor restoration and update key rotation. Verify app and installer trust separately. Hold Windows distribution if no eligible path passes.

**Mandatory 0.0.1 Native work under WIN1, WIN2 and WIN5.** Follow the [driver checklist](windows-driver-001.md) for W01, W02 and W06. Complete integration, transparent routing, installer and signing preparation before pre-release procurement. Keep blocked live tests visible.

## Android · M4, G01, shared transport

Targets android/app, Rust core and JNI. Hosted Android and Transport plus E03.

- [ ] AND1 · D01–02. Restrict VpnService to approved package and build identities. Prove concurrent TCP/UDP, IPv4/IPv6, companion rules, unrelated traffic exclusion and safe behavior after package replacement.
- [ ] AND2 · D03–04. Exercise enrollment, renewal, lost keys, consent revocation, Doze, process death, Wi-Fi to cellular changes, reboot and recovery. No traffic or battery drain from abandoned workers.
- [ ] AND3 · D05. Qualify release APK and bundle, same-publisher upgrades, wrong-key rejection and secret separation. Record physical OEM, battery, data and radio evidence independently.

## Commerce and control · M5C then M5AI

Targets control, api, web, native account flows. Hosted Transport with disposable databases, portal and native journeys. E06 for actual provider access.

- [x] PAY1 · [Coverage](../docs/engineering/B01_AFTER.md) · B01–02. Register, recover, revoke devices and reconcile seats with concurrent renewal and expiry. Test stale sessions and wrong-user access across devices.
- [x] PAY2 · [Gateway fixtures](../docs/engineering/B03_AFTER.md) and [billing](../docs/engineering/B04_AFTER.md) · B03–04. Offer monthly, quarterly, six-month and annual terms with clear Toman totals and controlled provider unit conversion. Test duplicate, delayed, reversed and out-of-order callbacks. Reconcile one charge to one entitlement, refund and audit trail.
- [ ] PAY3 · Trial, coupons and referrals. Enforce eligibility, one credit per eligible event, caps and reversal. Keep baseline routing quality independent of price. No invented prices or live charges.
- [x] PAY4 · [Coverage](../docs/engineering/B05_AFTER.md) · B05. Support ticket, consented redacted diagnostics, response, notifications and compensation for confirmed outage windows. Replay a duplicate incident and confirm no duplicate credit.
- [x] AI0 · [I01–04](../docs/engineering/REMAINING_WORK.md#i) at [7b40266](https://github.com/devprogrmer/RouterX/actions/runs/52032273406). Qualify existing controller requirements before later extensions. Reject stale, identifying and contradictory inputs. Test offline deterministic operation, provider timeouts, unauthorized targets, bounded actions, approval, cooldown and rollback. No AI in forwarding.

## Design and client experience · M6D after M2/M4

Targets desktop/src, Android Compose and shared design documentation. Hosted Desktop/Android screenshots, accessibility checks, profiles and E02/E03. Reuse contracts and rebuild weak layouts deliberately.

- [ ] UX1 · U01/U06. Establish original mark, licensed bilingual type and artwork, palette, spacing, hierarchy, icons, components, light/dark and motion tokens. Review actual FA RTL and EN mock screens at compact and wide sizes before scaling the design.
- [ ] UX2 · U02. Windows launch, onboarding, sign-in and dashboard. Prioritize selected game, region, support status and one connect/disconnect action. Test first use, returning user, no games, unavailable service and offline mode.
- [ ] UX3 · Game discovery, library, per-game details, automatic recognition, region choice and saved profile. Separate updates and downloads from gameplay. Show why a build is unsupported. Test changed build and withdrawn consent.
- [ ] UX4 · U03. Android one-handed selection, consent, quick settings tile, status notification, battery/data controls and reconnect. Verify revoked access, large fonts, small screens and rotation.
- [x] UX5 · U04. Before-play check compares direct and eligible routes. Show latency, jitter, loss, source, age, confidence, recommended region and concise reason. Test ties, missing data and direct wins. Never label relay RTT as game ping.
- [x] UX6 · Route view, live warning, session summary, 7/30-day history, per-title usage, suspected issue, service status and one-click support. Reconcile totals with fixtures. Show gaps and deny cross-account access. Use optional lightweight 3D only if measured budgets pass.
- [ ] UX7 · U05. Subscription, device list, notifications, tickets, settings, personalization, advanced controls and updates. Resume interrupted purchases safely. Test session loss and expired seats.
- [ ] UX8 · U07–08. Capture loading, empty, error, degraded, permission, recovery and success states. Check keyboard, touch, screen readers, contrast, RTL, reduced motion and low-power modes. Profile startup and suspend decorative rendering during play, background and minimization.

## Commercial site and operations · M6W after M5C/M5AI

Targets web/src, web/portal.spec.ts, control and release metadata. Require hosted browser coverage on mobile and desktop, both locales. Keep public routes usable without a session.

- [ ] WEB1 · H05. Home, features, technology and supported game search with per-title compatibility, versions, region limits and clear download action. Verify deep links, mobile navigation, missing titles and honest unavailable states.
- [ ] WEB2 · Pricing, download, account dashboard, purchase, recovery and support journeys. Bind downloads to approved manifests. Check stale links, failed payments, retry, wrong platform and unsigned artifact denial.
- [ ] WEB3 · Network status, server regions and performance methodology. Aggregate public data without exposing fleet addresses. Test partial outage, stale readings, small samples and empty results.
- [ ] WEB4 · FAQ, blog, support, contact, privacy, terms, refunds, partners and referrals. Check accessible bilingual navigation, consent and forms. Obtain owner review for policy, pricing and public claims.
- [ ] WEB5 · SEO, AEO, GEO, AIO and SXO. Provide concise factual answers, localized canonical URLs, hreflang, sitemap, robots, structured data matching visible content and internal links. Keep private routes authenticated and out of indexing. Measure Core Web Vitals with lab and field data distinguished.
- [ ] WEB6 · H01–04. Operator roles for accounts, billing, tickets, referrals, catalog, topology, capacity, incidents, AI and releases. Test wrong-role denial, action preview, audit, staged halt, rollback and separation of publication rights.

## Qualification · all applicable release dependencies

Targets deploy, ops, monitoring, lab, tests and .github/workflows. Use release, infrastructure, assurance, benchmark and platform workflows against the exact candidate.

- [ ] QA1 · L01–05/O01–03. Rehearse bootstrap, migration, telemetry retention/deletion, correlated alerts, drain, failover, backup restore and uninstall. Validate disposable infrastructure first. E04 covers real fleet and disaster recovery.
- [ ] QA2 · X01–05. Resolve SEC-2 without suppression. Review service privileges, IPC/JNI, admin MFA, account deletion, audit and abuse limits. Test bounded resource use under overload, recovery, key revocation, independent updates, provenance, licenses and SBOM. E07 covers independent review.
- [ ] QA3 · V01–06. Apply [measurement contract](plan.md) to seeded impairment, path loss, long sessions, fuzzing, protocol interop and low-end clients. Compare previous release and direct path. Block regressions outside predeclared budgets.
- [ ] QA4 · Z01–03. Prepare exact artifact set, support matrix, installation and recovery guides, sizing, known limitations and rollback drill. Review E01 signing, E02 Windows, E03 Android, E04 fleet, E05 Iranian ISPs, E06 payments, E07 independent review and E08 owner release. Attach evidence separately. Never auto-publish.

## Simultaneous routing · qualification after identity and authorization

- [ ] MULTI1 · J36 · Identity and authorization. Requires G01. Approve each game, package, launcher, helper and server tuple with signer, version, user, device, platform, protocol and expiry. Reject ambiguous shared helpers, stale catalog generations, expired grants, substitutions and unsigned app types. Preserve the gaming-only policy. Require a separate scope decision before any standalone non-game tunnel.
- [ ] MULTI2 · J37 · Capacity and lifecycle. Requires B02, J36. Define seat versus child entitlement. Issue immutable child reservations under a device with independent generation, renew, cancel and release. Enforce plan, device and account budgets atomically. Race bulk starts, duplicates, expiry, partial grants, refunds, device loss and late callbacks. A stale cancellation must leave other children intact.
- [ ] MULTI3 · J38 · Windows interception. Requires W01, W02, J37. Bind image, publisher, PID plus creation time, logon and consent generation to each flow. Exercise simultaneous UDP and TCP on IPv4 and IPv6, same origin, port reuse, helper exit, PID reuse, sleep and crash. Reject overlapping ownership. Restore filters and routes on withdrawal with unrelated sockets unchanged. Require E01 and E02 for Native.
- [ ] MULTI4 · J39 · Android attribution. Requires D03, J37. Represent the selected package set in one protected VPN. Verify UID, profile, signing lineage and flow ownership. Reject shared UID ambiguity and unsupported attribution. Exercise allowlist changes, direct bypass, DNS, IPv6, socket protection, package replacement, revocation, network handover, Doze and process death. Require device evidence for uninterrupted survivors.
- [ ] MULTI5 · J40 · Core and relay isolation. Requires T04, M02, J37. Key flow tables, queues, transport choice, path scheduler, replay state and egress by authorized child and generation. Bound descriptors, memory, CPU, retry and repair traffic per child and in aggregate. Inject congestion, link loss, reordered packets and exit changes. Prove independent failover, fair service, stable exits where promised and cleanup to baseline.
- [ ] MULTI6 · J41 · Usage reconciliation. Requires B02, J37, J40. Bind worker incarnation and reservation digest to immutable child usage. Define payload versus overhead and Direct exclusions. Reconcile retries, duplicate or late reports, reset, failover, multipath duplication and lease reuse to exact child and account totals. Verify retention, deletion and redacted diagnostics.
- [ ] MULTI7 · J42 · Consent and client lifecycle. Requires U04, J38, J39, J40. Bind per-entry consent to scope and policy revision. Preview Direct, costs, conflicts and unavailable titles before bulk start. Exercise partial denial, standalone app eligibility, retry, disconnect one/all, restart without consent replay, profile migration and removal. Compare each displayed state and metric to the service on both platforms.
- [ ] MULTI8 · J43 · Integrated qualification. Requires V06, J41, J42. Use overlapping and distinct endpoints with two titles, one eligible companion and a Direct control. Verify no cross-delivery or unintended capture, consent revocation, per-entry reconnect, bounded resource recovery and zero residual policy after forced teardown. Compare idle and saturated latency, loss, overhead, battery and memory to single-entry baselines. Require device and ISP gates separately.
- [ ] SETUP1 · K01 · Frame setup, consent, preflight, repair, bilingual installed visuals and signed package qualification. See docs/engineering/DISTRIBUTION.md.
- [ ] UPDATE1 · K02 · Background signed feed, game deferral, bounded resumable delta/full downloads, rollout and rollback.
- [ ] REMOVE1 · K03 · Repair, reset, owned removal, profile preservation and network restoration.
- [ ] DIST1 · K04 · Requires K01–K03. Enforce coverage, lifecycle evidence, timings and release controls.

## Post-U07 integration

[Findings, mandatory skills and CI requirements](../docs/engineering/POST_U07.md) apply to every row. Each LINK reference is counted once under its Y ID.

- [ ] LINK1 · Y01 · Windows player bootstrap. Requires W03. Clean unmanaged install obtains trusted account configuration and device binding, changes clear sessions, managed policy wins and a rejected host never receives credentials.
- [ ] LINK2 · Y02 · Android player bootstrap. Requires D03. Clean personal install reaches sign-in from trusted configuration without managed restrictions. Reject wrong authority, test rotation, offline restart and policy takeover.
- [ ] LINK3 · Y03 · Phone approval completion. Requires D03. Provide a reviewed operator handoff to the existing issuer. Bind fingerprint, requester and expiry. Verify cancel, denial, duplicate, device replacement and setup delivery without exposing issuer keys.
- [ ] LINK4 · Y04 · Gateway runtime configuration. Requires B03. Bind approved adapters to restricted configuration, validate readiness and expiry, fail closed without credentials. Use fake provider and check unhealthy fallback.
- [ ] LINK5 · Y05 · Payment initiation. Requires B03 Y04. Dispatch one request per authorized order, issue a bounded continuation and reconcile unknown timeouts before retry. Verify Toman conversion and cross-account denial.
- [ ] LINK6 · Y06 · Provider returns. Requires B03 Y05. Route supported returns through independent verification. Reject amount or order mismatch. Duplicate and late callbacks must issue exactly one entitlement.
- [ ] LINK7 · Y07 · Refund and reversal handling. Requires B03 Y06. Expose audited authorized reversal for supported adapters, disable unsupported ones, reconcile repeated and out-of-order results against seats, credits and receipts.
- [ ] LINK8 · Y08 · Abandoned checkout recovery. Requires B03 Y06. Expire or reconcile uncertain reservations before replacement. Test crash after dispatch, late success, competing tabs and retry without double charge.
- [ ] LINK9 · Y09 · Signed-in browser payment continuation. Requires B04 Y08. Resume authenticated handoff and return to the matching order. Test cancellation, refresh, forged return and verified paid status. H05 owns public entry.
- [ ] LINK10 · Y10 · Windows checkout return. Requires U05 Y08 Y01. Use an approved external handoff and resume after app restart or sign-in. Recheck server order and deny wrong user or stale link.
- [ ] LINK11 · Y11 · Android checkout return. Requires U05 Y08 Y02. Exercise approved external or store flow, process death, cancelled return, duplicate intents and account switch. Trust server settlement only.
- [ ] LINK12 · Y12 · Trial lifecycle. Requires B04. Add owner-configured trial eligibility and visible expiry with one grant per eligible account. Race claims and test paid conversion, abuse caps and unchanged routing quality.
- [ ] LINK13 · Y13 · Native discount quote. Requires B04. Apply eligible code to authoritative Toman quote before confirmation. Test expiration between quote and order, invalid code and unchanged order on cancellation.
- [ ] LINK14 · Y14 · Native referrals and credit history. Requires B04. Allow optional attribution, show eligible reward and reversal from ledger. Reject self-referral and duplicate credit. Keep private invitee details hidden.
- [ ] LINK15 · Y15 · Native support diagnostics. Requires B05. Preview only permitted diagnostic categories, require explicit opt-in, deliver to assigned support and test withdrawal, retry and redaction.
- [ ] LINK16 · Y16 · Account closure. Requires B01. Provide reauthenticated deletion with retention explanation. Prove session, device, lease and consent invalidation and idempotent completion across clients while preserving mandatory audit records.
- [ ] LINK17 · Y17 · Privileged authentication. Requires H01. Enforce enrolled MFA before privileged access, with recovery, expiry, revocation and audited denial. Cover browser and API including publisher. Coordinate SEC20.
- [ ] LINK18 · Y18 · Plan withdrawal. Requires H01. Authorized billing role retires and restores a plan with reason and revision. Stop new orders, preserve existing purchases and reject stale edits.
- [ ] LINK19 · Y19 · Management record navigation. Requires H01. Expose scoped search and stable pagination for capped staff tables. Exercise over-limit datasets, ties, concurrent edits, role loss and no cross-scope records.
- [ ] LINK20 · Y20 · Player history continuation. Requires U05. Provide stable continuation for orders, support threads, notices and receipts across native and signed-in browser. Verify older unresolved rows, concurrent arrivals and account switching.
- [ ] LINK21 · Y21 · ISP consent controls. Requires R03. Offer separate, default-off consent and deletion on each player surface. Show server state across devices and suppress collection immediately on opt-out. Test offline withdrawal and retention.
- [ ] LINK22 · Y22 · ISP quality submission. Requires R03 Y21. Submit bounded lease-scoped measured pairs only with consent. Test stale leases, low data mode, duplicates and revoked consent. Do not expose addresses.
- [ ] LINK23 · Y23 · ISP advice consumption. Requires R03 Y22. Display eligible advice with freshness and uncertainty, honor manual policy, abstain on sparse samples and verify deterministic fallback. J20 and J21 own future extensions.
- [ ] LINK24 · Y24 · Reviewed route adjustments. Requires H03. Submit trusted server measurements through a bounded review flow with decision impact, reason and rollback. Deny stale windows, wrong role and unauthorized targets.
- [ ] LINK25 · Y25 · Quarantine and recovery controls. Requires H03. Authorized preview and confirmation for eligible target only. Test stale generation, isolation, drain, recovery, rollback and audit. Never expose arbitrary commands.
- [ ] LINK26 · Y26 · Controller health and decision evidence. Requires H03. Distinguish configured, unavailable, degraded and deterministic fallback. Show bounded decision provenance, stale state and last failure without prompts or secrets. Simulate timeout and malformed response.
- [ ] LINK27 · Y27 · Node lifecycle handoff. Requires H02. Link approved operator requests to protected execution and show observed completion. Test expired invitations, revocation, rotation failure and recovery. Keep trust material outside browser.
- [ ] LINK28 · Y28 · Topology change management. Requires H02. Provide authorized versioned proposal, validation, approval, rollout feedback and rollback through the existing controller. Reject conflicts and unhealthy routes. Preserve pair review as read-only.
- [ ] LINK29 · Y29 · Observed route utilization. Requires H02. Show measured aggregate per-route and tunnel traffic, capacity trends, stale and unknown observations separately from possible paths. Test partial outage, privacy floors and counter reset.
- [ ] LINK30 · Y30 · Android rollout targeting. Requires H04. Support approved Android channel, build and signing identity with cohort, halt and recovery policy. Test incompatible ABI, stale target and revoked offer. No signing bypass.
- [ ] LINK31 · Y31 · Android update discovery. Requires D05 Y30. Present verified availability and user-controlled supported update handoff. Test interrupted installs, background return, mismatch, rollback policy and retained consent.
- [ ] LINK32 · Y32 · Display catalog delivery. Requires G02. Bind approved display metadata and rights-cleared art to signed catalog IDs and versions. Prove withdrawal, offline cache, stale revision and missing art fallback. Local artwork must never confer routing authority.

## Site, administration and security

See [mandatory skill and evidence rules](site-admin-security.md). Reuse WEB1–WEB6 and existing H, B, O, X and platform evidence. Each child must establish its own integrated behavior, including negative cases. SEC children qualify the [security matrix](../docs/engineering/SECURITY_ROADMAP.md) and resolve real gaps.

- [ ] SITE01 · J44 · Public shell and design system. Deliver responsive Persian and English home, product, technology, landing pages and navigation. Verify keyboard order, RTL, reduced motion, narrow screens and broken-link recovery.
- [ ] SITE02 · J45 · Games and platforms. Search and deep-link title, platform, build and regional availability. Show unsupported and withdrawn states. No art-driven compatibility or invented performance.
- [ ] SITE03 · J46 · Downloads and versions. Bind Windows and Android links, system requirements, changelog and installation guides to approved artifacts. Reject stale, expired or withdrawn releases.
- [ ] SITE04 · J47 · Pricing and checkout. Show Toman plans and seat limits, discount, referral, receipt, cancellation and refund status. Verify failed and duplicate callbacks never grant twice. E06 remains separate.
- [ ] SITE05 · J48 · Account and support. Cover registration, sign-in, recovery, dashboard, subscription, devices, tickets, contact and consented diagnostics. Verify tenant isolation and interrupted journey recovery.
- [ ] SITE06 · J49 · Public network status. Publish aggregate regional health, incidents, maintenance history and measurement methodology. Suppress sparse cohorts, private addresses and false healthy results from stale data.
- [ ] SITE07 · J50 · Content and policies. Provide guides, blog, FAQ, partners, referrals, terms, privacy, refund, cookie choices and contact pages. Verify translation completeness, withdrawn revisions, consent and owner-reviewed text.
- [ ] SITE08 · J51 · Discoverability and site qualification. Verify canonical and alternate links, metadata, sitemap, robots, redirects, public-only indexing, structured data and factual answers. Exercise accessible bilingual checkout and download journeys on desktop and mobile with performance budgets.
- [ ] ADM01 · J52 · Operator authority. Inventory editable and read-only actions across portal and apps. Enforce scoped roles, independent approvals for sensitive actions, reason, revision, audit and denial on stale grants.
- [ ] ADM02 · J53 · Website CMS. Manage page blocks, menus, footer, articles, FAQs, localized banners, landing pages and SEO fields. Preview, approve, schedule, withdraw and restore revisions. Reject active content and conflicting edits.
- [ ] ADM03 · J54 · Media and catalog console. Manage licensed media, editions, featured ordering, region availability and withdrawals. Verify audit, signed publication and cache invalidation independently of network authorization.
- [ ] ADM04 · J55 · Application configuration. Manage predefined flags, messages, maintenance, minimum versions, supported branding and phased rollouts. Require signed bounded settings, expiry, client fallback and rollback. Forbid arbitrary code.
- [ ] ADM05 · J56 · Campaigns and notifications. Manage audiences, banners, referrals and experiments. Verify opt-out, frequency caps, cancellation, duplicate prevention, privacy and bilingual delivery with fake recipients.
- [ ] ADM06 · J57 · Finance and subscriptions. Reconcile plans, revenue, renewals, churn, failed payments, refunds and infrastructure costs. Label estimates, restrict export, neutralize spreadsheet formulas and require audited approval for adjustments.
- [ ] ADM07 · J58 · Fleet and analytics. Reconcile existing topology and ISP views. Add region map, capacity, loss and cost drill-down with timestamps and privacy limits. Verify maintenance, failover preview, cancellation and rollback.
- [ ] ADM08 · J59 · Security Center. Integrate authentication, API, certificate, backup, update, AI and incident views. Verify scoped quarantine, device and session revocation, release halt, AI pause and recovery with confirmation, denial and audit.
- [ ] SEC01 · J60 · Architecture · X02, L01. Map public ingress, admin, payments, AI, control, relay and data boundaries. Show which identities can cross each boundary.
- [ ] SEC02 · J61 · Threat model · X02, E07. Record protected assets, misuse cases, affected users, mitigations, residual risk and a responsible reviewer for every trust boundary.
- [ ] SEC03 · J62 · Service trust · F02, X05. Show authenticated service calls and rejection of expired, revoked or wrong-role peers. Keep relay identities separate from management authority.
- [ ] SEC04 · J63 · Access · H01, H04. Demonstrate least privilege, time-limited delegation and revocation. Reject self-grants and incompatible roles.
- [ ] SEC05 · J64 · Secrets · X05, L04. Rehearse rotation, compromise and recovery with disposable keys. Confirm old credentials stop working and logs omit secrets.
- [ ] SEC06 · J65 · Hosts · L01–L03. Verify minimal services, restricted administration, effective service permissions and update rollback after restart.
- [ ] SEC07 · J66 · Segmentation · L01, L05. Compare declared and effective ingress and egress for both IP families. Public paths must not expose management or database ports.
- [ ] SEC08 · J67 · DDoS · X03, E04. Separate HTTP controls from UDP relay admission. Record healthy-user latency and service under bounded synthetic pressure. Obtain provider coverage and escalation details separately.
- [ ] SEC09 · J68 · Resource limits · X03, V05. Verify per-identity and global limits, bounded queues and cleanup. Record memory, CPU and descriptor recovery.
- [ ] SEC10 · J69 · Relay containment · F03, V02. Withdraw an isolated fixture node and its credentials. Confirm other nodes retain service and revoked routes stay unavailable.
- [ ] SEC11 · J70 · APIs · B01. Inventory REST and gRPC operations with required scopes, versions and limits. Verify equivalent denials across transports.
- [ ] SEC12 · J71 · Sign-in · B01, H01. Verify throttling, recovery expiry, one-use recovery, generic errors and credential-change notifications.
- [ ] SEC13 · J72 · Ownership · B01, H01. Verify account, device, ticket and invoice isolation for reads, writes and exports. Require server-side checks.
- [ ] SEC14 · J73 · Sessions · B02, D03. Verify expiration, renewal, device removal, logout everywhere and rejection of superseded tokens.
- [ ] SEC15 · J74 · Inputs · V03, G01. Bound data size and nesting. Malformed files or requests must leave previous valid state intact.
- [ ] SEC16 · J75 · Payments · B03, E06. Match provider result, amount, order and account. Repeated callbacks must settle once. Keep real provider qualification separate.
- [ ] SEC17 · J76 · Entitlements · B02, J37. Verify server-side seats, expiry and cancellation under concurrency. Reconcile reservations after failures.
- [ ] SEC18 · J77 · Credits · B04, B05. Check referral, refund and relief eligibility, idempotency, reversal and audit history.
- [ ] SEC19 · J78 · Devices · D03, H01. Verify enrollment, replacement and remote revocation. Old devices must lose access without affecting others.
- [ ] SEC20 · J79 · Administration · H01–H04. Require privileged MFA, evaluate passkeys, and verify independent authorization for release and root key changes. Record reasons and protected history.
- [ ] SEC21 · J80 · Transport · T04, X05. Use established libraries. Confirm endpoint identity, expiry, replay rejection and authorized fallback only.
- [ ] SEC22 · J81 · Multipath · M01, M02, J10. Verify each leg belongs to the same permitted session. Reject obsolete backup paths and duplicate delivery.
- [ ] SEC23 · J82 · Isolation · W02, D02, J36. Check process, package, device and destination binding. Verify unrelated traffic remains direct.
- [ ] SEC24 · J83 · Leak prevention · W02, D04, V01. Check IPv4, IPv6 and scoped DNS during interruption and handoff. Require explicit prior consent for direct fallback.
- [ ] SEC25 · J84 · Multi-app · J36–J43. Independently account, revoke, recover and disconnect each approved app. Confirm direct entries consume no relay lease and a failed sibling cannot expand access.
- [ ] SEC26 · J85 · Windows driver · W01, W02, E01, E02. Review interface permissions, buffer ownership and cleanup. Require signed physical qualification with normal OS protections.
- [ ] SEC27 · J86 · Windows service · X02, W06. Check logon and IPC binding, least privilege and interrupted stop, repair and removal.
- [ ] SEC28 · J87 · Tauri and WebView · U02, X02. Review permitted origins, commands and storage. Untrusted content must not invoke privileged operations or read credentials.
- [ ] SEC29 · J88 · Android · D01–D05, E03. Verify Keystore, minimal permissions, JNI input limits and VPN consent revocation on emulator and authorized physical devices.
- [ ] SEC30 · J89 · Updates · X05, H04, W06, D05. Reject tampered, expired or unauthorized builds. Verify halt and independently authorized recovery without silent downgrade.
- [ ] SEC31 · J90 · PostgreSQL · L01, L04. Review scoped roles, protected sensitive fields, migration privileges and restoration without public database access.
- [ ] SEC32 · J91 · Privacy · O02, B05, E07. Map purpose, consent, retention, deletion and exports. Verify diagnostic redaction and absence of raw game payloads and unrelated app inventories.
- [ ] SEC33 · J92 · AI · I01–I04. Treat inputs and proposals as untrusted. Enforce action limits outside the model, cost caps, disable switch and rollback. Demonstrate forwarding during outage.
- [ ] SEC34 · J93 · Catalog and media · G01, U06, E07. Bound image dimensions, bytes and decoding. Verify integrity and withdrawal. Artwork must never grant platform eligibility or routing. Check distribution rights independently.
- [ ] SEC35 · J94 · Recovery · L04, E04. Restore encrypted independent backups, verify access separation and data consistency, and record recovery time and data loss against approved targets.
- [ ] SEC36 · J95 · CI permissions · V06. Inspect workflow permissions, immutable action references and untrusted contributions. Verify build jobs cannot publish or obtain production secrets.
- [ ] SEC37 · J96 · Supply chain · X01, X04, E01, E07. Reconcile dependencies, SBOM, provenance, notices, signatures and hashes to each distributable. Require independent artifact checks.
- [ ] SEC38 · J97 · Detection · O01–O03, H03. Confirm redacted alerts for access anomalies, failing nodes, expiring certificates and missing telemetry. Verify delivery and deduplication.
- [ ] SEC39 · J98 · Incident response · H03, X05, L04. Rehearse triage, isolation, credential revocation, stakeholder escalation, restore, rollback and review with synthetic incidents.
- [ ] SEC40 · J99 · Final decision · V06, X04, E01–E08. Reconcile all evidence against one candidate. Record remaining risks, owners, independent decisions and explicit release hold until requirements pass.

## 0.0.1 · MCP project control and agent development

[Execution contract and test boundaries](mcp-agents.md). All twelve obligations are active from the first release.

- [ ] MCP1 · Q01 · MCP service and policy boundary. Requires I04. Expose versioned, typed, allowlisted project tools through a private Go service. Reject wrong origin, audience, scope, malformed inputs, unapproved destinations and replay. Disconnect it during gameplay and prove Rust forwarding and deterministic fallback survive.
- [ ] MCP2 · Q02 · Owner console and agent identities. Requires H01 Q01. Manage scoped roles, profile versions, MFA, approvals, schedules, pause and emergency stop in Persian and English. Revoke an active grant and prove queued and running writes stop, with redacted audit and independent restart approval.
- [ ] MCP3 · Q03 · Provider adapters and budgets. Requires I02 Q01 Q02. Connect authorized GPT/Codex, Claude, Gemini and compatible local clients through capability negotiation. Test four contracts with fixtures, cost ceilings, cancellation, malformed responses, rate limits and privacy-preserving fallback.
- [ ] MCP4 · Q04 · Shared project memory. Requires A02 Q01 Q02. Read task status, dependencies, decisions, sanitized incidents, Graphify references and exact commit evidence. Resume from a versioned checkpoint after a restart. Reject stale writers, cross-project access and instructions embedded in retrieved data.
- [ ] MCP5 · Q05 · Project management and scheduling. Requires I04 Q03 Q04. Turn a Persian request into reviewable tasks with owners, budgets and prerequisites. Persist approval, leases, retries and cancellation. Simulate duplicate delivery and competing claims. Preserve a single active executor and prevent self-approval.
- [ ] MCP6 · Q06 · Operational analysis and support. Requires I01 Q03 Q04. Analyze consented aggregate network, ISP, relay, incident, cost and support signals. Produce Persian explanations with evidence and uncertainty. Test stale data, redaction, opt-out and hostile tickets. Keep operations advisory.
- [ ] MCP7 · Q07 · Isolated coding and bug repair. Requires V06 Q05 Q06. Reproduce a defect from a sanitized report on a disposable branch, add a failing regression, implement a minimal fix and demonstrate passing tests. Reject protected paths, unrelated changes, secrets and writes outside the assigned workspace.
- [ ] MCP8 · Q08 · Pull requests and independent review. Requires V06 Q07. Open a scoped PR, attach diff, risk and hosted evidence, and request independent review. Deny self-approval, altered heads, missing checks and direct main writes. Reconcile repeated events to one PR.
- [ ] MCP9 · Q09 · CI diagnosis and optimization. Requires V06 Q08. Trigger approved GitHub jobs, diagnose failures, propose measured speedups and retest on the exact SHA. Compare coverage, timings and runner use. Block untrusted workflow edits, paid runners, skipped checks and weakened assertions.
- [ ] MCP10 · Q10 · Release and update preparation. Requires H04 Q09. Apply the [incremental proposal rules](release-sequence.md) through MCP and the operator console. Produce bilingual notes, versioned candidate, provenance, update metadata and rollback plan. Exercise staged update failure and restoration on disposable targets. Deny signing, publication or live rollout without independent release authorization.
- [ ] MCP11 · Q11 · Training and model lifecycle tools. Requires O02 Q06. Prepare consent-aware feature manifests, training code and a reproducible synthetic trial. Compare metrics and register an isolated candidate. Reject prohibited data, unsigned input, silent retraining on customer data and automatic promotion. Preserve J27–J28.
- [ ] MCP12 · Q12 · Integrated agent qualification. Requires I04 Q10 Q11. Drive a Persian issue through triage, task, patch, test, review, PR, candidate and recovery using the implemented MCP boundary. Repeat with a model outage and revoked access. Prove audit continuity, no duplicate writes and uninterrupted game forwarding.

## Extensions · each version inherits preceding compatible contracts and release gates

Track the [future release checklists](future-releases.md) under their existing deferred parents J19–J35. Keep the current release unchanged.

For each item retain the baseline feature, re-discover skills and qualify deltas on relevant platform, Transport, benchmark, portal and assurance workflows. Use real cohorts only after consent and applicable external authorization.

- [ ] FIX1 · 0.0.2. Triage field issues by game/build/platform. Reproduce in a disposable fixture, fix, confirm regression and upgrade results and update support matrix.
- [ ] ISP1 · 0.1.0. Extend routing and consent records with coarse area, ISP, regional operator, fixed, fiber, TD-LTE, Wi-Fi and mobile classes. Cover MCI, Irancell, Rightel, TCI, Shatel, Asiatech, Pars Online, HiWEB, Mobinnet and regional providers as evidence permits. Test opt-out, deletion and unknown networks.
- [ ] ISP2 · Build route history, time-of-day trends, international path and region recommendations, carrier incident alerts and aggregate heatmaps. Suppress sparse cohorts. Compare matched direct and routed sessions by title, region and time. Report coverage gaps.
- [ ] NET1 · 0.2.0. Extend pre-check with micro-stall and burst detection, adaptive jitter control and transparent 0–100 scoring. Replay traces with identical mean RTT but different stalls. Explain score components and withhold scores for insufficient samples.
- [ ] NET2 · Forecast congestion and path degradation, warm alternatives and choose protocol dynamically. Compare held-out traces for false alarms, unnecessary switches and tail latency. Apply hysteresis and switch back on harm.
- [ ] NET3 · Tune MTU, adaptive recovery, FEC and failover under black holes, reordering and bursts. Demonstrate bounded redundancy, stable egress and deduplication. No promise of zero interruption.
- [ ] MODE1 · 0.3.0. Auto default, Competitive, MatchShield/Stability, Low Latency, Unstable Internet, Mobile Saver, Battery Saver, Dual Internet and Advanced. Document objective and limits for each. Test persistence, unsupported modes and return to defaults.
- [ ] MODE2 · Opt-in dual access, Wi-Fi plus mobile, emergency backup, selective duplication and adaptive split. Enforce metered byte and cost budgets, including retransmissions. Test cap exhaustion, shared bottlenecks and handover on independent radios.
- [ ] AI1 · 0.4.0. Shadow recommendations for outages, anomalies, capacity, provider quality, new or underused nodes, costs and release regressions. Compare against deterministic policy, log confidence and test failure isolation. No autonomous purchases or deletion.
- [ ] AI2 · Persian support assistant, diagnostic summaries and personalized settings. Test redaction, misleading inputs, unsupported diagnoses, consent and human escalation. Retain offline support without paid APIs.
- [ ] TEAM1 · 0.5.0. Squad invite, expiry, revocation, optional readiness sharing, common region and independent routes. Test a member leaving, consent withdrawal, incompatible games and mixed carrier groups.
- [ ] TEAM2 · Hourly, family and team seats, gifts, loyalty and esports reports. Test ownership, concurrent redemption, expiry, disputes, refunds and privacy boundaries.
- [ ] TEAM3 · Gaming cafés, resellers and streamer partnerships. Test tenant isolation, attribution abuse, device turnover, settlement reconciliation and revocation without contacting real partners.
- [ ] STABLE1 · 1.0.0. Review measured reliability, costs, driver compatibility, incident response and rollback. Require new approval for changes to trust policy.
- [ ] PORT1 · 2.0.0. Qualify OpenWrt first, then PS5 and Xbox through supported router configurations. Prove unrelated devices and non-game traffic stay outside. Reject platforms lacking reliable isolation.
- [ ] PORT2 · Evaluate iOS, macOS, Linux and Steam Deck separately. For each require platform permissions, distribution, recovery, resource and real-title evidence before advertising support.
- [ ] PORT3 · Enterprise and gaming café administration, partner API and SDK. Test scoped credentials, tenant quotas, version compatibility, revocation, audit and sample integration.
