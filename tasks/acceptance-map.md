# P02 planning crosswalk

The [queue](todo.md) supplies the full tests and dependencies for each reference below. This map accompanies the versioned register, with no change to [accepted history](../docs/engineering/REMAINING_WORK.md). The 62 references comprise 62 for 0.0.1. Neither count measures engineering packages. At d2d0ced the original 99 IDs comprised 34 verified, 57 open engineering packages and 8 external gates. See [P02 accounting](../docs/engineering/P02_COVERAGE.md) for the combined 134 IDs. An extension of a verified package needs independent evidence under a new ID.

## PLAN-001 · 0.0.1

Each row names the existing owner or nearest dependency for new work. Follow ROADMAP phase order. Record exact paths, tested SHA, job, run, positive and negative outcomes and rollback evidence per child before closure.

| Reference | Classification and owner | Source and hosted decision |
|---|---|---|
| P01 | Existing W03, X01 | [Control review](../docs/engineering/TEST_RESULTS.md#p01-w03-control-matrix). Keep live identity gaps open. |
| P02 | New governance under A01 | tools/work_register.py and tools/test_work_*.py. Accept intact history, reject loss, duplicate scope, altered receipts, false success and bad totals. Retain prior register on rejection. |
| P03 | Extension A02 | tools/skill-governance.ps1 and tools/export-skill-receipt.ps1. Require complete fresh evidence, reject stale or absent plans, preserve recovery. |
| P04 | New governance under V06 | .github/workflows and tools. Exercise required, missing and failed checks on fixtures. Document enforcement gaps without changing settings. |
| WIN1 | Extension W01 W02 G01 | windows/service. Prove configured title echo, refuse other users, builds and shared destinations, withdraw on consent loss. |
| WIN2 | Extension W02 W04 W06 | docs/engineering/DECISIONS.md. Compare both signed adapter candidates against configured isolation and dual-stack rollback. Hold ambiguous titles. |
| WIN3 | Standard only under W06 Z01 | desktop and windows. Inspect clean, upgrade and repair output for forbidden driver artifacts, registration and loading. Restore predecessor on failure. |
| WIN4 | Existing W03 W04 W05 | windows/service and desktop. Exercise enrollment, renewal, tray and recovery. Reject stale state and restore routes. |
| WIN5 | Extension W06 E01 E02 | desktop. Check publisher and update trust, Store compatibility and downgrade rejection. Hold unsupported channels. |
| AND1 AND2 AND3 | Existing D01–02, D03–04, D05 respectively | android. Verify approved app isolation, lifecycle rollback and signature continuity. E01 E03 remain independent. |
| PAY1 PAY2 PAY3 PAY4 | Existing B01–02, B03–04, B04, B05 respectively | control/internal/platform. Verify normal and duplicate issuance, refund reversal and compensation. Use fixtures until E06. |
| AI0 | Existing I01–04 | control. Compare deterministic fallback with provider timeout and reject unauthorized action. Roll back bounded changes. |
| UX1 UX2 UX3 UX4 | Extension U01/U06, U02, G01/U02/U03, U03 respectively | desktop and android. Compare bilingual normal, inaccessible and unsupported states with previous builds. Restore prior tokens on regression. |
| UX5 UX6 UX7 UX8 | Extension U04, U04/O02, U05, U07–08 respectively | desktop and android. Verify live and stale metrics, consent, accessibility and reduced motion. Withdraw unsupported claims. |
| WEB1 WEB2 WEB3 WEB4 | Extension H05 with B01–05 and O02 | web. Check supported and missing builds, checkout recovery, sparse cohorts and bilingual policy navigation. Revert invalid content. |
| WEB5 WEB6 | Extension H05 and H01–04 respectively | web and control. Verify discoverability and operator access, deny private indexing and role escape. Revoke excess access. |
| QA1 QA2 QA3 QA4 | Existing L01–05/O01–03, X01–05, V01–06, Z01–03 respectively | deploy, monitoring, lab, tests and tools. Rehearse restore, reject failing scans and missing evidence, reproduce measurements and roll back the exact candidate. E04–08 stay separate. |

[PLAN-DRIVER](windows-driver-001.md) supersedes the original P02 split. W01 integration, W02 transparent TCP/UDP and W06 driver packaging and updates are active 0.0.1 requirements under WIN1, WIN2 and WIN5. E01 and E02 cover both profiles independently. Preserve W03–W05 and Android gates. Z01 records separate inventories, Z02 documents limitations and rollback, Z03 verifies each candidate. No changes to historical IDs or counts.

## PLAN-T04 and PLAN-AUTO · 0.0.1

T04 remains client selection in src and transports. Measure UDP blockage, fallback, recovery and session safety on each supported client. FAB1 and FAB2 are new obligations. Follow [all eligibility rules and candidate rows](tunnel-preflight.md) separately per leg. No historical F, R or M success qualifies a new adapter.

| Ordered child | Owner and path | Positive control, refusal and recovery |
|---|---|---|
| FAB1 PAIR1 | F02 api/routerx/v1/fabric.proto | Match versions and workload, exclude unknown combinations. |
| PAIR2 | F06 control/internal/transport | Admit scoped peer job, reject stale lease or foreign endpoint and cancel. |
| PAIR3 | T01 transports and lab | Compare bidirectional WireGuard and QUIC payloads, exclude handshake-only success and tear down fixtures. |
| PAIR4 | R01 control/internal/transport | Rank eligible results, retain healthy assignment when none pass. |
| PAIR5 | H02 H03 control and web | Show directional CLI and operator results, refuse unsupported creation and allow retest. |
| PAIR6 | F03 control | Activate matching result once, reject generation change and restore prior link. |
| PAIR7 | F05 M02 src | Exercise independent backup, correlated UDP loss and explicit reconnect. |
| PAIR8 | V01 lab | Transport and WireGuard must reproduce seeded impairment, no safe path and cleanup against baseline. |
| FAB2 AUTO1 | W03 D01 desktop and android | One approved action, reject missing consent and leave direct play intact. |
| AUTO2 | F02 T04 control | Reuse fresh pair evidence, coalesce retries and cancel abandoned jobs. |
| AUTO3 | R01 T04 src | Choose eligible primary and standby, disclose uncertainty and prefer direct on no gain. |
| AUTO4 | B02 W03 D03 control | Verify delivery before success, reject revoked device and release seat on timeout. |
| AUTO5 | M02 S01 src | Validate replacement, suppress flapping and clean up on disconnect. |
| AUTO6 | U04 H02 H03 desktop, android and web | Explain both languages, reject stale success and support cancellation. |
| AUTO7 | V06 Z03 .github/workflows | Match Windows, Android, Transport and operator evidence. Hold promotion on inconsistent results. Preserve E02–05. |

## Simultaneous routing · 0.0.1

See [architecture reconciliation](../docs/engineering/U01_MULTI.md). The overlay adds eight open obligations, bringing the register to 142 IDs.

| Reference | Owner and dependencies | Acceptance suites |
|---|---|---|
| MULTI1 | J36 · G01 | Identity and authorization · windows,android,transport |
| MULTI2 | J37 · B02, J36 | Capacity and lifecycle · transport |
| MULTI3 | J38 · W01, W02, J37 | Windows interception · windows,driver,desktop |
| MULTI4 | J39 · D03, J37 | Android attribution · android,transport |
| MULTI5 | J40 · T04, M02, J37 | Core and relay isolation · transport,windows,android |
| MULTI6 | J41 · B02, J37, J40 | Usage reconciliation · transport |
| MULTI7 | J42 · U04, J38, J39, J40 | Consent and client lifecycle · desktop,android,transport |
| MULTI8 | J43 · V06, J41, J42 | Integrated qualification · windows,driver,desktop,android,transport,benchmark |
| SITE01 | J44 · B01 | Public shell and design system · transport |
| SITE02 | J45 · G01 | Games and platforms · transport |
| SITE03 | J46 · H04 | Downloads and versions · transport,inventory |
| SITE04 | J47 · B02 | Pricing and checkout · transport |
| SITE05 | J48 · B01 | Account and support · transport |
| SITE06 | J49 · O02 | Public network status · transport,monitoring |
| SITE07 | J50 · H01 | Content and policies · transport |
| SITE08 | J51 · V06 | Discoverability and site qualification · transport |
| ADM01 | J52 · H01 | Operator authority · transport |
| ADM02 | J53 · H01 | Website CMS · transport |
| ADM03 | J54 · G01 | Media and catalog console · transport,inventory |
| ADM04 | J55 · H04 | Application configuration · transport,desktop,android |
| ADM05 | J56 · B04 | Campaigns and notifications · transport |
| ADM06 | J57 · B02 | Finance and subscriptions · transport |
| ADM07 | J58 · H02 | Fleet and analytics · transport,monitoring |
| ADM08 | J59 · H03 | Security Center · transport,monitoring |
| SEC01 | J60 · X02 | Architecture · X02, L01 · transport |
| SEC02 | J61 · X02 | Threat model · X02, E07 · transport |
| SEC03 | J62 · F02 | Service trust · F02, X05 · transport |
| SEC04 | J63 · H01 | Access · H01, H04 · transport |
| SEC05 | J64 · X05 | Secrets · X05, L04 · transport |
| SEC06 | J65 · L01 | Hosts · L01–L03 · transport |
| SEC07 | J66 · L01 | Segmentation · L01, L05 · transport |
| SEC08 | J67 · X03 | DDoS · X03, E04 · transport,benchmark |
| SEC09 | J68 · X03 | Resource limits · X03, V05 · transport,benchmark |
| SEC10 | J69 · F03 | Relay containment · F03, V02 · transport |
| SEC11 | J70 · B01 | APIs · B01 · transport |
| SEC12 | J71 · B01 | Sign-in · B01, H01 · transport |
| SEC13 | J72 · H01 | Ownership · B01, H01 · transport |
| SEC14 | J73 · B02 | Sessions · B02, D03 · transport,android |
| SEC15 | J74 · V03 | Inputs · V03, G01 · transport |
| SEC16 | J75 · B03 | Payments · B03, E06 · transport |
| SEC17 | J76 · B02 | Entitlements · B02, J37 · transport |
| SEC18 | J77 · B04 | Credits · B04, B05 · transport |
| SEC19 | J78 · D03 | Devices · D03, H01 · android,transport |
| SEC20 | J79 · H01 | Administration · H01–H04 · transport |
| SEC21 | J80 · T04 | Transport · T04, X05 · transport |
| SEC22 | J81 · M01 | Multipath · M01, M02, J10 · transport |
| SEC23 | J82 · W02 | Isolation · W02, D02, J36 · windows,android,transport |
| SEC24 | J83 · D04 | Leak prevention · W02, D04, V01 · windows,android,transport |
| SEC25 | J84 · V06 | Multi-app · J36–J43 · windows,android,transport |
| SEC26 | J85 · W01 | Windows driver · W01, W02, E01, E02 · driver,windows |
| SEC27 | J86 · W06 | Windows service · X02, W06 · windows,desktop |
| SEC28 | J87 · U02 | Tauri and WebView · U02, X02 · desktop |
| SEC29 | J88 · D03 | Android · D01–D05, E03 · android |
| SEC30 | J89 · X05 | Updates · X05, H04, W06, D05 · desktop,android,transport |
| SEC31 | J90 · L04 | PostgreSQL · L01, L04 · transport |
| SEC32 | J91 · O02 | Privacy · O02, B05, E07 · transport,monitoring |
| SEC33 | J92 · I04 | AI · I01–I04 · transport |
| SEC34 | J93 · G01 | Catalog and media · G01, U06, E07 · transport,desktop,android |
| SEC35 | J94 · L04 | Recovery · L04, E04 · transport |
| SEC36 | J95 · V06 | CI permissions · V06 · work-register,assurance |
| SEC37 | J96 · X04 | Supply chain · X01, X04, E01, E07 · inventory,assurance |
| SEC38 | J97 · O03 | Detection · O01–O03, H03 · monitoring,transport |
| SEC39 | J98 · H03 | Incident response · H03, X05, L04 · transport,monitoring |
| SEC40 | J99 · V06 | Final decision · V06, X04, E01–E08 · inventory,assurance |
| SETUP1 | K01 · W06 | Frame installer · desktop,ci-coverage |
| UPDATE1 | K02 · H04 | Secure automatic updates · desktop,transport,ci-coverage |
| REMOVE1 | K03 · W06 | Repair, reset and uninstall · desktop,ci-coverage |
| DIST1 | K04 · V06 | End-to-end delivery · desktop,assurance,ci-coverage |
| LINK1 | Y01 · W03 | Windows player bootstrap · desktop,windows,transport |
| LINK2 | Y02 · D03 | Android player bootstrap · android,transport |
| LINK3 | Y03 · D03 | Phone approval completion · android,transport |
| LINK4 | Y04 · B03 | Gateway runtime configuration · transport |
| LINK5 | Y05 · B03 Y04 | Payment initiation · transport |
| LINK6 | Y06 · B03 Y05 | Provider returns · transport |
| LINK7 | Y07 · B03 Y06 | Refund and reversal handling · transport |
| LINK8 | Y08 · B03 Y06 | Abandoned checkout recovery · transport |
| LINK9 | Y09 · B04 Y08 | Signed-in browser payment continuation · transport |
| LINK10 | Y10 · U05 Y08 Y01 | Windows checkout return · desktop,transport |
| LINK11 | Y11 · U05 Y08 Y02 | Android checkout return · android,transport |
| LINK12 | Y12 · B04 | Trial lifecycle · desktop,android,transport |
| LINK13 | Y13 · B04 | Native discount quote · desktop,android,transport |
| LINK14 | Y14 · B04 | Native referrals and credit history · desktop,android,transport |
| LINK15 | Y15 · B05 | Native support diagnostics · desktop,android,transport |
| LINK16 | Y16 · B01 | Account closure · desktop,android,transport |
| LINK17 | Y17 · H01 | Privileged authentication · transport,assurance |
| LINK18 | Y18 · H01 | Plan withdrawal · transport |
| LINK19 | Y19 · H01 | Management record navigation · transport |
| LINK20 | Y20 · U05 | Player history continuation · desktop,android,transport |
| LINK21 | Y21 · R03 | ISP consent controls · desktop,android,transport |
| LINK22 | Y22 · R03 Y21 | ISP quality submission · desktop,android,transport |
| LINK23 | Y23 · R03 Y22 | ISP advice consumption · desktop,android,transport |
| LINK24 | Y24 · H03 | Reviewed route adjustments · transport |
| LINK25 | Y25 · H03 | Quarantine and recovery controls · transport |
| LINK26 | Y26 · H03 | Controller health and decision evidence · transport |
| LINK27 | Y27 · H02 | Node lifecycle handoff · transport |
| LINK28 | Y28 · H02 | Topology change management · transport |
| LINK29 | Y29 · H02 | Observed route utilization · transport |
| LINK30 | Y30 · H04 | Android rollout targeting · android,transport |
| LINK31 | Y31 · D05 Y30 | Android update discovery · android,transport |
| LINK32 | Y32 · G02 | Display catalog delivery · desktop,android,transport |
| MCP1 | Q01 · I04 | MCP service and policy boundary · transport,assurance |
| MCP2 | Q02 · H01 Q01 | Owner console and agent identities · transport,assurance |
| MCP3 | Q03 · I02 Q01 Q02 | Provider adapters and budgets · transport,assurance |
| MCP4 | Q04 · A02 Q01 Q02 | Shared project memory · transport,work-register |
| MCP5 | Q05 · I04 Q03 Q04 | Project management and scheduling · transport,assurance |
| MCP6 | Q06 · I01 Q03 Q04 | Operational analysis and support · transport,assurance |
| MCP7 | Q07 · V06 Q05 Q06 | Isolated coding and bug repair · transport,assurance |
| MCP8 | Q08 · V06 Q07 | Pull requests and independent review · transport,work-register,assurance |
| MCP9 | Q09 · V06 Q08 | CI diagnosis and optimization · transport,assurance |
| MCP10 | Q10 · H04 Q09 | Release and update preparation · transport,inventory,assurance |
| MCP11 | Q11 · O02 Q06 | Training and model lifecycle tools · transport,assurance |
| MCP12 | Q12 · I04 Q10 Q11 | Integrated agent qualification · transport,assurance,work-register |

## First release feature owners

| Reference | Register and owner | Hosted suite and panel |
|---|---|---|
| FIX1 | J19 · V04 | inventory and [operator evidence](operator-automation.md) |
| ISP1 | J20 · R03 | transport and [operator evidence](operator-automation.md) |
| ISP2 | J21 · R04 | transport and [operator evidence](operator-automation.md) |
| NET1 | J22 · U04 | transport and [operator evidence](operator-automation.md) |
| NET2 | J23 · R01 | transport and [operator evidence](operator-automation.md) |
| NET3 | J24 · C04 | transport and [operator evidence](operator-automation.md) |
| MODE1 | J25 · U02 | desktop,android and [operator evidence](operator-automation.md) |
| MODE2 | J26 · M01 | transport,android and [operator evidence](operator-automation.md) |
| AI1 | J27 · I01 | transport and [operator evidence](operator-automation.md) |
| AI2 | J28 · B05 | transport and [operator evidence](operator-automation.md) |
| TEAM1 | J29 · G01 | transport and [operator evidence](operator-automation.md) |
| TEAM2 | J30 · B02 | transport and [operator evidence](operator-automation.md) |
| TEAM3 | J31 · H01 | transport and [operator evidence](operator-automation.md) |
| STABLE1 | J32 · Z03 | inventory and [operator evidence](operator-automation.md) |
| PORT1 | J33 · G01 | transport and [operator evidence](operator-automation.md) |
| PORT2 | J34 · X02 | transport and [operator evidence](operator-automation.md) |
| PORT3 | J35 · H01 | transport and [operator evidence](operator-automation.md) |

## Later versions

No reserved features.

## Migration boundary

The legacy validator freezes original IDs and descriptions. Preserve that comparison and the receipt activation revision. Add separately versioned children with one owner each, unique IDs, parent and dependency checks and independent evidence. Count open parents once, report child counts separately and require reconciliation of active, future and mixed parents. A mixed parent remains open. Test mutation of historical rows and receipts, disappearing children, cycles, duplicate references, unsupported deferral, inconsistent state and promotion without all applicable evidence. Retain the old reader until hosted migration and rollback fixtures pass.

