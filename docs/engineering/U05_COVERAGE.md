# U05 · Native account journeys

Engineering Verified at 7ec27da0fa75fa2e8e27fee15b0b0e277db846ee on main. PR #8 started at 57575e0. Preserve the comprehensive client-to-backend reconciliation after U07. No production settlement, deployment or distribution.

## Before and after

| Journey | Baseline at 57575e0 | Windows and Android changes | Authority and acceptance checks |
|---|---|---|---|
| Validity and usage | Summary and opt-in game history | Frame renewal view, validity from server time, expiry and seats. Preserve both existing consented history views. | player-center, player-summary, player-history, history-enable and history-erase. Keep the native 7/30-day fixture and erasure checks. |
| Renewal | Latest payment and pending count | Show available plans, terms and price, distinct orders and dates, warn on an existing unpaid order. Confirm order or reserve checkout separately. | placeOrder uses a request key. reserveCheckout checks ownership and provider availability. Only the backend can mark an order paid. Native fixture requires one new pending intent and no checkout. |
| Devices and play | Counts and broad dashboard | Show one-way device references and linked play reservations. Confirm stopping play and revoking access independently. | player-stop delegates to endPlay. player-revoke locks the owned row and delegates to revokeDevice. The native fixture checks device, lease and audit rows. |
| Sign-in sessions | Local sign-out only in account UI | List other sessions and expiry, mark current session and allow confirmed remote sign-out. | player-signout excludes the active cookie and rejects stale or foreign targets. Keep local logout and zero surviving fixture sessions. |
| Support | Windows creation. Android history and follow-up. | Windows adds conversations, replies and closed state. Both support explicit save, restore and deletion of one account draft. | ticket, follow-up, player-draft, player-save and player-discard. Conditional versions and open-ticket ownership. No automatic diagnostic attachment or draft submission. |
| Notifications | Reading inbox advanced delivery retries | Separate non-consuming history, mark-read, opt-in reminders on account refresh and withdrawal. Android system permission remains a separate explicit action. | player-center, player-read and player-alerts. Existing inbox and ack retain their original delivery contract. No background push claim. |
| Recovery | Existing managed hosts and secure login | Save only the selected section locally, offer a resume action, reload account data after login, keep draft text server-side only when explicitly saved. Check identity after rejected writes without replay. | Disposable TLS response loss, two sessions, version conflict, expired login, host change and failed logout. Pending operations require user review. |

Sources include desktop/src/AccountCenter.tsx, desktop/src-tauri/src/account/center.rs, android/app/src/main/java/net/routerx/mobile/{AccountCenter,PlayerApi,PlayerPanel}.kt and control/internal/platform/{api,player_center,commerce,gateways,support,store}.go.

## Hosted checkpoints

- 7474d74 · [52840221702](https://github.com/devprogrmer/RouterX/actions/runs/52840221702) failed because the Go embed required the web build. Reused Transport assets and pinned toolchain. 5da79aa · [52840445100](https://github.com/devprogrmer/RouterX/actions/runs/52840445100) passed direct PostgreSQL (0.23 s) and HTTPS (0.34 s).
- 3ce47a6 · Android quick 52841398455 passed. Register 52841398486 rejected action drift. Updated the implementation contract without changing the equality assertion.
- d292d1e · Register 52842902409, full Android 52842902404, Transport 52842902433, account 52842902473, CI coverage 52842902508, Desktop quick 52842902374 and assurance 52842902483 passed. Desktop 52842902329 packaged in 15m25s but its installed-player job requested InvokePattern on a pressed-state button. Require the correct UIA toggle and verify the state transition.
- Android quick 52842902765 failed on visibility. [52843903575](https://github.com/devprogrmer/RouterX/actions/runs/52843903575) at 6a1a0f9 passed after scrolling to the control. Reviewed four native Compose captures from the disposable account plan component. Credential dialogs remain secure. The system bar overlapped the primary action, Persian scrolled out of the top and pending orders lacked distinguishing labels. Added safe insets, a compact plan summary, order history with reference and date, and an explicit duplicate order warning. Review new captures before acceptance.

## Recovery and gates

Offline Graphify reported incomplete SQL and Windows header parsing. Check schema and callers directly. Discovery reconciled 504 entries and 160 plugin files. The first selection of 249 included unrelated specializations. CheckPlan passed with 217 after scope review. CheckPlan and Verify passed on the integrated revision. Three sanitized receipts list the selected skills. The initial Verify misread Persian text in the private plan. Saving as UTF-8 with BOM and repeating both checks resolved it. Keep external gates separate.

## Integrated backend and visual review

All nine main push workflows passed. The acceptance register permits desktop, android and transport for U05. Companion workflows supply additional evidence.

| Run | Evidence and limits |
| --- | --- |
| [Windows 52852720043](https://github.com/devprogrmer/RouterX/actions/runs/52852720043) | Installed NSIS, WebView2, Rust IPC, WinHTTP TLS and PostgreSQL. Four authenticated reopens resume the subscription panel. The server expects nine identity reads and zero surviving sessions. |
| [Android player 52852720113](https://github.com/devprogrmer/RouterX/actions/runs/52852720113) | Compose and PlayerApi over TLS to PostgreSQL. Recovery rotates the code and rejects the previous password. Support replies survive refresh. Attempt 1 failed an enabled-state assertion without identifying the control. Only the failed job was retried. Attempt 2 passed unchanged. Timing remains a risk. |
| [Account 52852720050](https://github.com/devprogrmer/RouterX/actions/runs/52852720050) | TestPlayerCenter and TestPlayerCenterHTTPS check isolation, stale versions, lost replies, reauthentication, read versus delivery and withdrawal. |
| [Transport 52852720145](https://github.com/devprogrmer/RouterX/actions/runs/52852720145) | Go race suite and platform contracts. Test gateways are separate from native renewal. Both native fixtures require a pending order and zero checkouts. No live payment or production settlement. |
| [Android 52852720049](https://github.com/devprogrmer/RouterX/actions/runs/52852720049) | APK and AAB build, migration, Compose, Frame and forwarding qualification. |
| [Desktop UI 52852720042](https://github.com/devprogrmer/RouterX/actions/runs/52852720042) | Browser layout regression coverage supplements the installed application. |
| [Lifecycle 52852720136](https://github.com/devprogrmer/RouterX/actions/runs/52852720136) | Windows lifecycle and CI coverage. |
| [Assurance 52852720044](https://github.com/devprogrmer/RouterX/actions/runs/52852720044) | Source assurance. |
| [Register 52852720010](https://github.com/devprogrmer/RouterX/actions/runs/52852720010) | Pre-acceptance main register. The evidence change requires its own hosted check. |

Both installed_player_test.go and android_player_test.go call verifyNativeCenter in support_test.go. The final SQL checks exactly one pending keyed order, no checkout, a revoked device, no active lease, no remaining draft, five audit events and alerts off. Direct schema inspection confirmed the default-off flag and draft version sequence in support.sql. The player-center projection bounds orders to 20 and notifications and tickets to 50 per account.

Reviewed PR captures at f728290 and 61d6071. The Windows 1044 × 721 view uses opposite drawer edges in RTL and LTR. The 320 × 568 Android view keeps the full price, order action and disclosure visible. Both themes preserve the mixed-script plan identifier and localized amount. The Windows selected-tab underline follows the button radius. Capture scrolling can place the tab above the visible area. The notification permission remains separate from account consent. No device-farm, real ISP or production release claim.
