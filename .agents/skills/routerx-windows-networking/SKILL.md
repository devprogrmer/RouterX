---
name: routerx-windows-networking
description: "Implement Windows service, WFP, Wintun or game traffic capture."
---

# routerx-windows-networking

Consult Microsoft WFP and Windows service docs, Wintun and WireGuardNT official docs. Keep privileged networking outside UI; authenticated narrow IPC, least privilege and explicit per-game identity. Select a documented signed interception mechanism, including driver signing constraints; never bypass OS signing or anti-cheat. Handle IPv4/IPv6, TCP/UDP, interface changes, DNS policy, MTU and route rollback. Test real Windows service lifecycle, approved/nonapproved process isolation, crashes, reboot, upgrade and restoration. Record tests requiring real machines as pending.

Apply AGENTS.md and MASTER_PLAN.md. Record relevant acceptance evidence and remaining limitations before declaring a task verified.
