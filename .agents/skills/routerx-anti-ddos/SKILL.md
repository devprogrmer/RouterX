---
name: routerx-anti-ddos
description: 'Design defensive availability controls for RouterX relay and control-plane services under authorized synthetic load.'
---

# routerx-anti-ddos

<!-- routerx-skill-pack-v1:start -->
## RouterX specialization checklist (v1)

Purpose: Design defensive availability controls for RouterX relay and control-plane services under authorized synthetic load.

Use when the task directly concerns this specialization. Do not use for unrelated work. Read the active AGENTS.md and approved acceptance criteria first.

Coordinate with: routerx-tunnel-fabric, routerx-server-automation, routerx-network-resource-exhaustion. Read only applicable skills; existing approved contracts and owner constraints take precedence.

### Technical workflow
- Map public ingress, UDP relay versus HTTPS control plane, upstream bandwidth and state allocation boundaries.
- Prefer authenticated or validated state allocation, per-principal and global budgets, bounded work and safe shedding; respect protocol amplification limits.
- Separate volumetric upstream mitigation from app-level limits; document which protections require hosting-provider support.
- Exercise bounded synthetic overload in isolated authorized fixtures and monitor healthy-user availability and recovery; never target public or third-party systems.

### Verification and required evidence
- Report capacity, resource ceilings, rejection rates and recovery under approved loads.
- Document upstream mitigation and real capacity as external gates; do not claim CDN protection for unsupported UDP traffic.

- Record revision, changed files, hosted evidence, limitations and exceptions. Preserve unfinished work and project memory. Follow AGENTS.md for offline Graphify and checkpoints.
- Compilation, tests, scans and benchmarks are for authorized free GitHub-hosted runners only. No subagents, paid APIs, unapproved dependencies, external data uploads, production changes or security bypasses.

### Reference material (consult only as needed)
- https://api-security.owasp.org/editions/2023/en/0x11-t10/
- https://www.rfc-editor.org/rfc/rfc9000.html

<!-- routerx-skill-pack-v1:end -->
