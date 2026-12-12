---
name: routerx-tunnel-fabric
description: "Implement relay dataplane, server mesh, ingress or egress."
---

# routerx-tunnel-fabric

Separate control from forwarding; authenticated node enrollment, scoped signed assignments, generation fencing and bounded resource use. Design explicit ingress/egress paths and stable egress ownership, lease expiry and safe recovery. Implement idempotent reconciliation, health checks and graceful draining. Test unauthorized relay, partial failure, expired assignment, restarts and packet delivery. Do not send live traffic to external nodes without authorization.

Apply AGENTS.md and MASTER_PLAN.md. Record relevant acceptance evidence and remaining limitations before declaring a task verified.
