# J07 · PAIR4 decision

## Baseline and scope

| At 85b45f0 | J07 decision boundary |
|---|---|
| [J04 inventory](https://github.com/devprogrmer/RouterX/actions/runs/50928423225) checked delivery, roles, family and version. | Consume the exact workload accepted by the controller. No promotion from stream to datagram. |
| [J05 authorization](https://github.com/devprogrmer/RouterX/actions/runs/51923327650) checked signed generation, enrolled participants, expiry and policy. | Bind observations to ordered peer certificates and the request, reusing Finish for final authorization. Check against current trusted policy before ranking. |
| [J06 Transport](https://github.com/devprogrmer/RouterX/actions/runs/51927507407) and [WireGuard](https://github.com/devprogrmer/RouterX/actions/runs/51927507326) checked four messages each way. | Require handshake and two-way delivery separately from statistical sufficiency. Four frames alone cannot establish tail quality. |
| [R01](https://github.com/devprogrmer/RouterX/actions/runs/50545638181) checked the client echo contract and inconclusive fallback. | Keep direct comparison, gameplay response and live switching separate from server pair advice. |

## Fixed comparison policy

Freeze the ordered identities, signed fence, family, delivery, profile permissions, policy revision, low-data mode and expiration before evaluating rows. A current policy mismatch invalidates the batch. Compare at most one row per supported profile, within the same pair and family. Never authorize a link.

The pair workload uses 128 ordered synthetic round trips of 128 bytes each way. At least 100 complete round trips are required for nearest-rank p99. Missing replies remain in the denominator. This window and floor are J07 evaluation choices, separate from the four-message compatibility check. Use a ten-second evidence lifetime and a 250 ms tail ceiling. Require measured capacity and byte counters. Reject load at or above 95 percent and low-data overhead above 25 percent. Compare against exact ratios before rounding.

## Ranking and interpretation

The Go controller mirrors the integer gaming cost in [Candidate::cost](../../src/routing.rs) without linking the client or introducing a runtime service. The client uses 100 slots. Here loss is normalized to percentage points over 128 attempts. Delay uses median, p95 and p99 with weights 5/10, 3/10 and 2/10. Add twice the mean absolute difference between consecutive received RTTs, 7,000 per loss percentage point, 5,000 per slot in the longest loss burst, 500 per load point above 70 percent and 50 per extra byte percentage point. Costs are microsecond equivalents. Load rounds down and overhead up to permille. Percentile ranks round up. The p99 sample floor already excludes the client's 30 percent loss boundary.

Rank eligible rows by lower cost, then more complete sample support, younger oldest sample and finally bytewise ascending versioned profile. Support is the fraction of attempts with measured returns. It is an evidence quality indicator, not a probability estimate. Expose each component and the decisive rule. Duplicate job IDs or profile rows invalidate the comparison. No eligible evidence yields an inconclusive decision without a recommendation. Input order has no weight.

The controller supplies trusted policy snapshots and measurement windows. No public deserializer, live collector, routing change, client switchover, link token or operator workflow is added. Window bytes include one sent payload per attempt and one per measured return. Actual data collection must respect the pre-debited allowance. This comparison cannot predict game ping or field performance.

Hosted evidence pending.
