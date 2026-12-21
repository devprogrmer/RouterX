# P02 planning crosswalk

The [queue](todo.md) supplies the full tests and dependencies for each reference below. This map accompanies the versioned register, with no change to [accepted history](../docs/engineering/REMAINING_WORK.md). The 54 references comprise 37 for 0.0.1 and 17 later extensions. Neither count measures engineering packages. The current 99 IDs comprise 34 verified, 57 open engineering packages and 8 external gates. An extension of a verified package needs independent evidence under a new ID.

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
| WIN3 | New profile under W06 Z01 | desktop and windows. Inspect clean, upgrade and repair output for forbidden driver artifacts, registration and loading. Restore predecessor on failure. |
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

For M2 retain configured operation, isolation, interface recovery and all W03–05 controls. Split only custom driver integration (W01), driver-dependent transparent interception (W02), driver packaging/update (W06), its signing (E01) and hardware qualification (E02) into future obligations. Keep source and tests. No certificate purchase. Keep app, updater, third-party adapter and Android trust checks active. M7 must verify the driver-free inventory in Z01, document supported titles, limitations and rollback in Z02 and require matching green hosted evidence in Z03. A future driver needs a new owner decision. No exemption for physical tests.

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

## Later versions

These deferred planning references inherit the [queue controls](todo.md) and prior release gates. Future versions extend the current baseline without deferring Auto, controller safety, multipath or recovery.

| Version | Reference and classification | Owner and path |
|---|---|---|
| 0.0.2 | FIX1 extension | V04 Z03 tests and lab |
| 0.1.0 | ISP1 ISP2 extensions | R03 R04 O02 E05 control and monitoring |
| 0.2.0 | NET1 NET2 NET3 extensions | U04 R01 T04 M02 C04 src and lab |
| 0.3.0 | MODE1 MODE2 extensions | U02 U03 M01 D04 E03 desktop and android |
| 0.4.0 | AI1 extension, AI2 new | I01–04 B05 control and web |
| 0.5.0 | TEAM1 TEAM2 TEAM3 new | G01 B02 B04 H01 control and web |
| 1.0.0 | STABLE1 extension | W01 W02 W06 Z03 E01 E02 E08 docs/engineering |
| 2.0.0 | PORT1 PORT2 PORT3 new | G01 X02 H01 api, deploy and control |

## Migration boundary

The legacy validator freezes original IDs and descriptions. Preserve that comparison and the receipt activation revision. Add separately versioned children with one owner each, unique IDs, parent and dependency checks and independent evidence. Count open parents once, report child counts separately and require reconciliation of active, future and mixed parents. A mixed parent remains open. Test mutation of historical rows and receipts, disappearing children, cycles, duplicate references, unsupported deferral, inconsistent state and promotion without all applicable evidence. Retain the old reader until hosted migration and rollback fixtures pass.

