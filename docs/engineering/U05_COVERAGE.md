# U05 · Account journeys

U05 Partial after 3ce47a6, draft PR 8. Account 52841398584 and Android quick 52841398455 passed. Register 52841398486 failed on action inventory drift. Updated IMPLEMENTATION.md alongside account draft CAS, installed and emulator renewal, consent, device, session, recovery and capture checks. Pending new hosted evidence and visual review. No acceptance or receipts. U01–U04 retain V. 46 engineering tasks (29 active, 17 future), 8 external gates. Only U05 authorized.

Partial. Source audit at 57575e045b16feef8f56558c8bd958e834f074fb. U05 Partial. Backend 7474d74 run 52840221702 failed before tests due to missing embedded web assets. Fixed in 5da79aa, run 52840445100 passed TestPlayerCenter (0.23s) and TestPlayerCenterHTTPS (0.34s). CheckPlan passed 249 of 504. Native account UI pending hosted evidence. Verify, receipts, recovery, notifications and visual qualification remain open. U01–U04 retain V. 46 engineering tasks (29 active, 17 future), 8 external gates. Only U05 authorized. U01–U04 retain V. The owner opened U05 only. Keep U06, U07, K work and release on hold. Preserve the comprehensive reconciliation after U07.

| Journey | Windows before | Android before | Go and PostgreSQL before | Required evidence still pending on both clients |
|---|---|---|---|---|
| Validity and usage | Summary and history actions | summary and history | player-summary uses server time, player-history has separate consent | Active, expired, empty, offline and consent transitions |
| Renewal | Summary includes last payment | Summary only in PlayerApi | order takes request key, checkout reserves a provider | Restore pending order, deny foreign order, prevent duplicate intent, never signal settlement on reservation |
| Devices and sessions | Aggregate counts | Aggregate summary | dashboard returns fingerprints, revoke checks owner, end-play exists | Identify devices without exposing keys to renderer, distinguish play from login sessions, confirm revocation and refresh peers |
| Tickets | Ticket creation in account bridge | submit and messages include follow-up and dashboard | ticket, follow-up, dashboard tickets and thread, staff operations separate | History, reply, resolved state and denied foreign access, restore interrupted draft safely |
| Notifications | Inbox and ack | inbox and acknowledge | inbox advances retries, ack and retry-notice mutate delivery | Read-only history, preferences, permission denial and consent, no implicit acknowledgement |
| Navigation and recovery | PlayerAccount and native account bridge | Managed account host and PlayerApi | Session ownership and expiry in store.go | Restart, reauthentication, host or account switch, loss of network, no automatic destructive replay |

Source anchors include desktop/src/PlayerAccount.tsx, desktop/src-tauri/src/account.rs, android/app/src/main/java/net/routerx/mobile/PlayerApi.kt and control/internal/platform/{api,commerce,gateways,support,store}.go. The dashboard also initializes a referral code. Avoid passing its broad response into the Windows renderer.

## Evidence still needed

Installed Windows and Android emulator captures in Persian and English, both themes, keyboard and accessibility checks, title bar and scrollbar regression, measured performance, disposable Go HTTPS and PostgreSQL isolation tests, CI coverage and main register receipts. No new build or screenshot qualifies yet.

## Recovery

Offline extraction reported five incomplete source parses including SQL and a Windows header. Inspect schema and affected definitions directly. Discovery found 496 entries, with eight additional custom-home entries in the earlier U04 inventory. Reconciled all 504 files plus plugin inventory. CheckPlan passed. No acceptance claim.
