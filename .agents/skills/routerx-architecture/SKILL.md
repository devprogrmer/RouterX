---
name: routerx-architecture
description: "Design or change RouterX components, contracts or dependencies."
---

# routerx-architecture

Keep native clients, privileged services, shared Rust core, relay fabric and Go control plane separated. Define versioned Protobuf contracts, trust boundaries, dependency direction, error semantics and compatibility before implementation. Use ADRs for material choices; no old pilot imports or research-only substitute. Verify cross-component contract tests, build matrix and failure isolation; map each deliverable to a requirement and evidence.

Apply AGENTS.md and MASTER_PLAN.md. Record relevant acceptance evidence and remaining limitations before declaring a task verified.
