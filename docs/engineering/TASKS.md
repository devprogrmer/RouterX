# Task registry

| ID | Task | State | Acceptance evidence |
|---|---|---|---|
| M0-001 | Verify toolchain and approved requirements; create traceability, ADRs and repository build/test skeleton | pending | None |
| M1-001 | Shared network core and relay vertical slice | pending | None |
| M2-001 | Windows native client and gaming traffic service | pending | None |
| M3-001 | Smart routing, multipath, FEC and session continuity | pending | None |
| M4-001 | Android native client and gaming traffic service | pending | None |
| M5-001 | Control plane, infrastructure, commercial services and AI policy | pending | None |
| M6-001 | UI polish, observability, full automated qualification | pending | None |
| M7-001 | Release gates and field validation | pending | None |

Expand tasks into testable subtasks before implementation. Use pending/in_progress/blocked/verified. No verified task without evidence.
## Active breakdown (supersedes initial rows)
- M0-001 in_progress — discovery complete, scope and design recorded. Require remote toolchain and reproducible checks.
- M1A-01 pending — enforce signed, time-bound, protocol-specific destination binding. Reject tamper and expiry.
- M1A-02 pending — mutual TLS QUIC, TCP half-close, UDP datagrams, deadlines and limits.
- M1B-01 pending — independent binary peers and synthetic game, both address families, negative tests and path impairment.
- See ROADMAP.md for downstream dependencies, skills and acceptance evidence.
- M1A-01 in_progress, see src/grant.rs. Initial CI generates metadata for locking.
- M1A-01 initial negative unit cases verified in 49002668594. M1A-02 in_progress. M1B-01 next.
- M1B-01 in_progress, namespace test covers wrong hostname, unrelated certificate, oversized UDP, echo and stable peer.
- M3A-01 in_progress — 128-sequence duplicate window and two authenticated legs per shared UDP mapping. Require forced loss and restored path evidence.
- M1B-01 verified for v4/v6 echo and rejection subset, run 49003234097. Additional impairment cases remain.
- M3A-01 verified for two emulated paths at 78c72c8. M1A-03 in_progress — bridge offline Go policy signer to Rust relay. M5F-01 next — generation-fenced Fabric planning.
- M1A-03 verified in synthetic issuer/relay test at 8e0bbfc. M5F-01 in_progress, signed topology validation and reconciliation diff. Live RPC and actuation still pending.
- M5F-01 graph diff verified 49003829889. M5F-02 in_progress — mTLS Sync, node key match, private disk fences across restarts. Still needs active links and enrollment.
- M5F-02 one-time authenticated pull and persistent fence verified in 49004052902. M3B-01 in_progress, 100-observation quality windows and stable route decisions.
- M5F-03 in_progress — transport two-hop forwarding, separate ingress and egress mTLS admission. Require actual UDP and TCP response via exit only.
- M3B-01 verified for direct-vs-impaired and selector unit cases at 8efe549. ISP history, adaptive transport and integration in platform clients remain pending.
- M5F-03 verified data path only at 87fddd8. M6I-01 in_progress, signed fixture verification, native systemd lifecycle and rollback for loopback profile.
- M6I-01 blocked by DEP-1. M2-01 in_progress, SCM lifecycle and verified path discovery only. No driver interception.
- M2-01 hosted SCM fixture verified 49005229504. M2-02 pending typed desktop bridge, installer and native startup.
- M6I-01 verified loopback subset at a796380. M2-02 in_progress with separate per-user UI packaging.
