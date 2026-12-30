# U04 · Frame network evidence

U04 is partial. 47 engineering tasks and 8 external gates. 30 active, 17 future. U02 and U03 passed on main 69fe75e with six and five receipts. PR checks 52808892440 and 52810121953 and main replays 52809852174 and 52811023358 passed. Release qualification remains blocked.

## Acceptance matrix

[Register](REMAINING_WORK.md#u) · [UX5 and UX6](../../tasks/todo.md) · [scope](../../tasks/acceptance-map.md) · [directive](../REQUIREMENTS.md) · [roadmap](../../ROADMAP.md)

| Requirement | Existing evidence and gaps | Current work |
| --- | --- | --- |
| Before play | Signed Windows preview checks a specific assignment without booking. Pair measurements and relay RTT cannot establish comparable game RTT. | Trace the J14 direct comparison into both clients. Require region, reason, latency, jitter, loss, age, confidence, ties, missing samples and direct wins. |
| Explorer and live warnings | Desktop main and Android Frame show relay counters and missing values. Desktop marks stale after 15 seconds. | Verify stale, degraded, recovery, service health and suspected cause in both languages. Avoid implying verified delivery from a reservation. |
| Reports | Desktop SessionReports keeps five in-memory reports and sixty observations per session with gaps. The platform usage projection aggregates leases without date or title. | Validate native report parity, support entry and session summaries independently from account totals. |
| Account history | New authenticated player-history, history-enable and history-erase actions. Rust and Kotlin restrict requests to the configured account host. | Test opt-in, denied roles, duplicate and late reports, UTC boundaries, empty data, account separation, native rendering and erase. |
| Other obligations | J17 covers AUTO6 state explanations and administrative evidence. J42 depends on U04 and other multi-entry work. | Neither is promoted here. Keep U05, K work, production rollout and external qualification separate. |

## Data boundaries

History defaults off. Explicit consent applies to new signed reservations. The server links each original lease to its game under the authenticated owner. Accepted worker high-water differences update the daily sum in the same transaction. UTC receipt days include today and the preceding six or 29 days. No estimate of direct traffic or elapsed play time is made. Missing reports create gaps. Results show at most 20 games ordered by monthly payload and game ID, with truncation disclosed. Both clients keep decimal counts exact.

Withdrawal cascades through the history mapping and daily projection. Accounting counters remain intact. Older daily rows and expired scope mappings are pruned on history reads. This is not a guaranteed wall-clock deletion deadline for inactive accounts. No raw peer, worker or lease identifier is returned. Review background retention separately.

## Verification

After extending the measurement bridge, CheckPlan selected 200 of 504. The initial history plan selected 193 of 504. Frame tokens, English and Persian copy, RTL isolation, scoped PostgreSQL transactions, native credential boundaries, bounded response validation and hosted-only test fixtures apply. No local builds, product tests, added dependencies, generated artwork or external inference. Offline Graphify lacks the SQL parser. Review 001.sql and 002.sql directly and require hosted PostgreSQL tests. Existing parser limitations for PlayerPanel.kt, inventory.gradle and stage.h remain. No U04 success receipt.
