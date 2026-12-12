---
name: routerx-multipath
description: "Implement multipath scheduling, FEC, deduplication or packet ordering."
---

# routerx-multipath

Define path identity, sequence/epoch, bounded dedup and reorder windows. Distinguish replication, striping and adaptive redundancy. Use independent paths where possible; account for correlated loss, overhead, congestion, MTU and asymmetric delay. Adaptive FEC must be bounded and measured. Test deterministic loss, duplication, reordering, jitter, partial outages and CPU/bandwidth regression; compare against a single-path baseline.

Apply AGENTS.md and MASTER_PLAN.md. Record relevant acceptance evidence and remaining limitations before declaring a task verified.
