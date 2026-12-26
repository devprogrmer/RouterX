# J10 · PAIR7 failover

## Before 0e6ec13

J04–J06 inventory, enrollment and carrier checks establish eligibility. J07 ranks one frozen set. J08 reviews cannot publish routes. J09 verified signed replacement and rollback in Transport 51946396638 at 7d10620. Replacement retired the previous owner. There was no selection across independently authorized warm links.

F05 scheduling at a6d6aea (50311927811) and M02 adaptive pressure at 6f2a885 (50376337442) remain separate. M01 at e7fa24c (50371281202) exercised stable exit forwarding. V05 measured a 161.9 ms worst service gap in a different fixture. None establishes PAIR7.

## After 96063a9

[Transport 51950880690](https://github.com/devprogrmer/RouterX/actions/runs/51950880690) passed all three jobs. [Job 160622382602](https://github.com/devprogrmer/RouterX/actions/runs/51950880690/job/160622382602) ran the [12 cases](../../control/internal/syncer/failover_linux_test.go) under the Go race detector, retained the 20 PAIR6 cases and passed the syncer package in 23.183 s. The first revision f58ef77 passed its Go step in 51950353382. Review added live mapping drift, revocation during handoff and accounting for a failed send. Only the revised run counts toward acceptance.

| Control | Before | Verified change |
|---|---|---|
| Ranking | J07 scored candidates and J09 created one link. | Two enrolled jobs with distinct IDs and separate activation slots used a common policy. The 50 ms QUIC row came first in the input. The 30 ms WireGuard row won. Repeated evidence failed. |
| Eligibility | No warm pair selection across the two profiles. | Both directions must carry fresh data. Promotion rechecks the signed head, lease, inventory, revocation and evidence age. Stale or revoked spares cannot take over. |
| Shared failure | A profile failure alone gave no common outage decision. | A UDP outage excludes both datagram paths. Stream delivery cannot satisfy this policy. No direct or unapproved fallback. |
| Recovery | Replacement retired the prior link. | A recoverable fault retains the primary for later checks. A two-second hold and three successful rounds gate return. A flap after two wins resets the count. A closed link cannot bounce back. |
| Continuity | Separate exit protection existed in the Rust session path. | The [controller selector](../../control/internal/syncer/failover_linux.go) checks the trusted session and exit binding. The fixture verifies numbered payloads and a fixed loopback UDP source. Missing proof, a changed binding or total loss returns a terminal reconnect event. |
| Operator isolation | J09 preserved one live link during a failed retest. | In every case an unpaired retest failed and was cancelled. Two inputs bracketing the retest arrived on the original assignment. |
| Cleanup | J09 counted provisional endpoints. | All 46 warm pair endpoints closed, every active slot cleared and zero pair jobs remained in each case. |

## Measurements

| Case | Outcome | Received / attempted | Closed / opened |
|---|---|---:|---:|
| recover | Backup delivered after 7.584 ms. Primary delivered again after 2122.685 ms from the first backup delivery. | 6 / 6 | 4 / 4 |
| closed | Backup delivered after 7.680 ms. Losing it during cooldown required reconnect. | 3 / 4 | 4 / 4 |
| drift | Current mapping changed despite a responsive link. Reconnect. | 2 / 2 | 4 / 4 |
| late-revoke | Authority withdrawn during mapping check. Reconnect. | 2 / 2 | 4 / 4 |
| unknown | No continuity proof. Reconnect. | 2 / 2 | 4 / 4 |
| udp | Shared datagram failure. Reconnect. | 2 / 2 | 4 / 4 |
| stale | Backup qualification expired. Reconnect. | 2 / 2 | 4 / 4 |
| revoked | Backup authority withdrawn. Reconnect. | 2 / 2 | 4 / 4 |
| session | Session identity changed. Reconnect. | 2 / 2 | 4 / 4 |
| egress | Exit socket identity changed. Reconnect. | 2 / 2 | 4 / 4 |
| all | Both links closed. Reconnect. | 2 / 2 | 4 / 4 |
| single | Expired spare excluded before activation. Sole link lost. Reconnect. | 2 / 2 | 2 / 2 |

Interruption runs from the fault trigger to the first successful backup delivery. Recovery includes the hold, flap and confirmation rounds. The other ten cases measured only pre-failure delivery. Their zero timing fields mean no switch occurred. The sole loss in 30 attempts was a deliberate write to the closed primary. No game input was replayed. This sample cannot estimate a field loss rate.

The disposable fixture used PostgreSQL, authenticated enrollment, signed assignments, synthetic ranking windows, in-memory pair channels and UDP loopback. The reconnect notification is a controller event. No player UI, production switchover, physical path diversity or ISP timing was tested. J11 remains unopened. V01 is verified, and PAIR8 requires its own Transport and WireGuard evidence.

## Governance

CheckPlan and Verify passed for 84 of 456 catalog entries. The [sanitized receipt](skill-evidence/J10-96063a9fa5d601fe929650ec32005251e488c726-transport-51950880690-b97c5cf19e0b955766d822fd.json) records all selected names and hashes. Provider and plugin guidance was screened separately. Single agent, existing dependencies, hosted-only testing and offline Graphify. The graph resolved the selector and test. SQL extraction still lacks tree_sitter_sql for 001.sql and 002.sql. Checked the affected enrollment, head and review definitions directly. Android inventory.gradle and Windows stage.h remain partial. Retry when parser support is available.

**Remaining** · 67 engineering tasks (50 active, 17 future) and 8 external gates.
