# Y01 Windows player bootstrap

Y01 Windows player bootstrap on integrated PR #17 at 4dd2a8284d80559c0a7df32690f2293cd5c469cc after planning PR #18. 130 engineering tasks and 8 external gates. 113 active, 17 future. 96 verified subject to hosted register validation and merge. All ten main workflows passed including Desktop 52995747143, Windows 52995746928, Transport 52995747093, Android 52995746993, account 52995747043 and lifecycle 52995747075. CheckPlan and Verify structural pass for 118 of 496 skills. Three receipts list selected skills. See Y01_COVERAGE.md. Next verify integrated register then Y02. No release.

desktop 52995747143 desktop/installed-player.ps1 Installed unmanaged sign-in, CNG binding, restart with empty input, policy takeover and TLS rejection.

windows 52995746928 windows/service/qualify.ps1 Windows service restart and WFP isolation regression.

transport 52995747093 control/internal/platform/personal_test.go PostgreSQL personal enrollment, policy limits and queued subscription regression.

Applied routerx-windows-networking to user identity isolation, routerx-session-recovery to restart, routerx-privacy-engineering to destination rejection, routerx-skill-enforcement to reconcile the duplicate Codex catalog alias and routerx-graphify to review the index against source. Direct SQL inspection covered 002.sql because tree_sitter_sql is unavailable. Historical audit notes below remain for traceability. Administrative UI, physical qualification and production signing remain separate.

W03 verified. The following matrix records the original acceptance requirements. Preserve operator provisioning and its machine key.

| Requirement | Existing coverage | Required hosted evidence |
| --- | --- | --- |
| Trusted personal account host | Installed test starts without policy and adds HKLM only for rejection scenarios | Desktop package Rust policy tests and installed-player without registry seeding |
| Managed override, invalid configuration, redirect and TLS rejection | Session change unit tests and WinHTTP secure mode | Desktop negative requests, no credential delivery, session reset |
| User key, proof, authenticated enrollment and registration | Separate per-user CNG proof and certificate registration | Desktop installed Go TLS/PostgreSQL fixture and Windows service isolation |
| Limits, renewal, replay, ownership and revocation | Policy resolver, slot history, paid schedule and renewal guards | Transport transactional tests and Windows restart recovery |
| Frame and lifecycle regressions | Desktop comparison and lifecycle jobs | Same revision required |

J36 through J43 govern simultaneous application routing. Y01 through Y32 do not establish a shared subscription across independent account identities. Future membership would require explicit owner authorization, invitation, removal, audit and quota decisions. No new register row or commercial model change.

Desktop main 52891147235 took 15m04s. Package produced all three frame inputs. Installed player took 99 seconds and frame comparison took 39 seconds sequentially. Desktop 52983952886 at aacf814 took 15m31s across jobs. Frame ran 42s, overlapping installed player for 41s. The overall run was 27s longer than the earlier 15m04s baseline. No end-to-end improvement established.

Offline graph missed five SQL files and reported parser limitations in Frame.kt, PlayerPanel.kt, inventory.gradle and stage.h. Inspect SQL directly. Local automated skill reading and targeted manual review, no independent full manual certification.

## Management policy audit at 7ba4c5e

Pending decisions and acceptance evidence. These findings do not add verified tasks or change policy.

| Control | Evidence | Remaining work |
| --- | --- | --- |
| Registered device limits | commerce.go registerDevice and personal.go personalProof each enforce five. Pending personal enrollment and registered devices are counted at different stages. | Track one shared editable global, plan and account policy. Resolve precedence, concurrent reservations, downgrade and renewal behavior. Test both paths against the same policy revision. |
| Device visibility | player_center.go limits the query to five. Windows account/center.rs and Android PlayerApi.kt bound decoding at five. | Coordinate bounded pagination with Y20 before increasing the limit. Preserve old clients, stable ordering and access to every revocable device. |
| Seats and subscription | 001.sql, commerce.go, api.go and web/src/main.tsx separate plan seats, order snapshots and admin-subscription from hardware registration. | Preserve separate concurrency accounting. Y18 owns withdrawal. Check live downgrade and plan snapshot behavior before claiming coverage. |
| Registration, replacement and suspension | operators.go scopes admin-revoke and admin-block. commerce.go revokes a device. personal.go renews an existing key. | No editable replacement window or reversible device suspension identified in those handlers. Distinguish these from permanent revocation and account blocking. Record owner policy before implementation. |
| Active sessions | player_center.go supports player-signout, player-stop and player-revoke. Staff grants in operators.go expire separately. | Confirm staff authority for individual player session termination and lease cleanup. No dedicated player-session command identified in the inspected staff action map. |
| Administrative controls | operators.go checks scope and revision and records changes. web/src/main.tsx submits plan, subscription, block and revoke actions. | Reuse Y17 privileged authentication and Y19 scoped navigation. Require old and new policy values, reason, actor, target, stale-edit rejection, redaction and rollback evidence. |

Review used the available catalog, automated full-text reading and targeted manual inspection. CheckPlan is structural only. Five SQL sources remain outside the graph. Verify their contents directly for affected changes.

## Owner-approved server policy extension

Y01 covers the backend foundation. Global defaults are five devices, five replacements per rolling 30 days and a 24-hour cooldown. Account overrides expire back to inheritance. Active paid seat snapshots take precedence over plan changes. Ordinary renewals queue in UTC. Existing bounded leases survive ordinary reductions. Immediate upgrades require separate pricing approval. Security revocation remains immediate.

Open requirements tracked here without adding duplicate acceptance rows or changing the register baseline.

* [J52 and J57](../../tasks/site-admin-security.md) track management policy editing with Y17 authentication, Y18 plan withdrawal and Y19 navigation. Include global, plan and account scope, source, expiry, reset, effective values, role checks, preview, reason, before/after audit and rollback. Require specific authorization before reducing purchased capacity. No mutation endpoint exposed by this slice.
* J59 tracks device administration and recovery including explicit suspension, reauthorization, quota reset, cooldown removal, actor and reason history and scoped session termination. Preserve security revocation. Y20 covers continuation only. Add device selection and suspension after reduction, Persian warnings, remaining quota, next eligible time, verified continuity and support recovery to the client work.
* Map sequential term disclosure to Y04–Y11 checkout and Y20 history as applicable. Show current and upcoming UTC terms, effective date and seat changes before confirmation in Persian and English. Preserve existing immutable orders. No silent capacity stacking.
* Confirm authorization, time boundaries, concurrent renewals, refund projection, migration and identity lifecycle on hosted PostgreSQL and installed clients before acceptance. Legacy device records lack reliable replacement timestamps. Migration retains available evidence without charging synthetic events.
