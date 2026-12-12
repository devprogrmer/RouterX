---
name: routerx-protocol-engine
description: "Implement or qualify a tunnel transport or protocol negotiation."
---

# routerx-protocol-engine

Use maintained protocol libraries and published specs; do not invent cryptography. Implement authenticated negotiation, capability discovery, versioning, replay defense, bounded framing, congestion and MTU handling. Start with WireGuard, QUIC datagrams and authenticated UDP/TCP fallback as specified by the plan. Evaluate additional transports on evidence, not labels. Test malformed frames, NAT, loss, reordering, IPv6 and interoperability; no silent insecure downgrade.

Apply AGENTS.md and MASTER_PLAN.md. Record relevant acceptance evidence and remaining limitations before declaring a task verified.
