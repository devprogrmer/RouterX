# U05 · Native account journeys

Partial. PR #8 starts at 57575e0. U01–U04 retain V. Only U05 is open for work. Preserve the comprehensive client-to-backend reconciliation after U07. No production settlement, deployment or distribution.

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

Offline Graphify reported incomplete SQL and Windows header parsing. Check schema and callers directly. Discovery reconciled 504 entries and 160 plugin files. The first selection of 249 included unrelated specializations. CheckPlan passed with 217 after scope review. No acceptance claim until the same integrated revision passes hosted checks and private skill Verify, receipts and register review. Keep external gates separate.
