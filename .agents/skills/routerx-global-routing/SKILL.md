---
name: routerx-global-routing
description: 'Improve cross-region relay and path selection within approved infrastructure and routing contracts.'
---

# routerx-global-routing

<!-- routerx-skill-pack-v1:start -->
## RouterX specialization checklist (v1)

Purpose: Improve cross-region relay and path selection within approved infrastructure and routing contracts.

Use when the task directly concerns this specialization. Do not use for unrelated work. Read the active AGENTS.md and approved acceptance criteria first.

Coordinate with: routerx-smart-routing, routerx-isp-intelligence, routerx-tunnel-fabric. Read only applicable skills; existing approved contracts and owner constraints take precedence.

### Technical workflow
- Map eligible regions, endpoints, relay health, routing policy and current fallback behavior.
- Compare equivalent candidate paths with recent quality and load data; account for asymmetry, shared failure domains and stale measurements.
- Apply bounded hysteresis, tie-breaks and safe failover so noisy samples do not cause route flapping.
- Replay synthetic regional outage and latency changes; do not purchase servers or change real routing infrastructure.

### Verification and required evidence
- Report candidate score, selection rationale, switching rate and failover behavior.
- No claims about worldwide coverage without region-specific evidence.

- Record revision, changed files, hosted evidence, limitations and exceptions. Preserve unfinished work and project memory. Follow AGENTS.md for offline Graphify and checkpoints.
- Compilation, tests, scans and benchmarks are for authorized free GitHub-hosted runners only. No subagents, paid APIs, unapproved dependencies, external data uploads, production changes or security bypasses.

### Reference material (consult only as needed)
- https://www.rfc-editor.org/rfc/rfc9000.html

<!-- routerx-skill-pack-v1:end -->
