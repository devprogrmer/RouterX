# J05 · PAIR2 authorization

## Before c0af206

[J04](https://github.com/devprogrmer/RouterX/actions/runs/50928423225) at 8f3ab72 verifies inventory and directional profile matching. [F06](https://github.com/devprogrmer/RouterX/actions/runs/50353970851) at 60ce8eb verifies enrollment, renewal and revocation. [P02](https://github.com/devprogrmer/RouterX/actions/runs/51920860078) at c0af206 requires both dependencies, a Transport success and a matching J05 receipt.

Sync already verifies the TLS leaf, signed snapshot and current enrollment. Reconcile checks reciprocal leases. No existing job bound those facts to two live requests, single use, resource limits or cancellation. The operator boundary for PAIR2 is the trusted in-process controller. CLI and portal integration belong to PAIR5.

## Controller controls

Limit one job per node, four per controller, 15 seconds including admission and 65,536 bytes total across both directions. These conservative ceilings are implementation choices. Require exact current generation and digest. Refuse missing evidence before releasing any endpoint. Exercise real loopback mTLS and disposable PostgreSQL on hosted Transport. Keep packet adapters, routing and performance claims out of this task.

| Requirement | Implementation | Hosted control |
|---|---|---|
| Inventory and endpoint | BeginPair accepts only ordered node IDs and policy. ResolvePair uses both signed lease halves and exact active ingress and egress roles. | Refuse unknown IDs, literal destinations, reversed roles, wrong family, tampered signatures, missing enrollment and lease overrun. Verify IPv4 and managed IPv6 selection. |
| Authority | Require the current unpaused database head, same signed file, live enrollment, wire keys and current TLS leaves. Recheck at start, every debit and finish. | Refuse stale generation, stale digest, paused inventory, revoked peer and wrong client. |
| Session | AwaitPair uses an opt-in Sync on each worker's authenticated control client. MatchPair checks ordered capabilities. | Refuse bad initiating role, duplicate participation, unsolicited targets and missing sessions. Normal Sync and legacy inventory remain unchanged. |
| Limits and replay | Random 128-bit controller ID, shared job state, one start, bounded aggregate debit and deadline. Admission counts waiting jobs. | Race eight starts, exhaust the byte allowance, reject reuse, overlap and a fifth job. |
| Cleanup and privacy | End on cancellation, disconnect, expiry, failure, shutdown or result. Release slots and session references. Audit only fixed events and a hashed correlation tag. | Verify closed jobs disclose no targets, reuse freed slots, check audit for sensitive data. |

Authorization is local to one controller process. Restart discards pending jobs and their IDs. The job holder supplies the ID to the two enrolled participants through the trusted control integration. The ID grants no permission by itself. A future adapter must reserve before each bounded operation and stop on Done. Completion records authorization lifecycle only. No link, reachability or throughput claim.
