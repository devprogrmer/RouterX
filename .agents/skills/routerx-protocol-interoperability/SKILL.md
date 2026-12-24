---
name: routerx-protocol-interoperability
description: 'Verify wire-format and API compatibility across RouterX versions and approved transports.'
---

# routerx-protocol-interoperability

<!-- routerx-skill-pack-v1:start -->
## RouterX specialization checklist (v1)

Purpose: Verify wire-format and API compatibility across RouterX versions and approved transports.

Use when the task directly concerns this specialization. Do not use for unrelated work. Read the active AGENTS.md and approved acceptance criteria first.

Coordinate with: routerx-protocol-engine, routerx-cross-platform-testing. Read only applicable skills; existing approved contracts and owner constraints take precedence.

### Technical workflow
- Inventory message schemas, negotiated versions, capability flags, numeric bounds and transport-specific behavior.
- Define compatibility matrix and shared golden fixtures; preserve field numbers and unknown-field handling where the schema requires it.
- Exercise old/new peers, optional fields, truncated or oversized messages and explicit incompatible-version rejection.
- Keep existing libraries and negotiated security guarantees; do not introduce silent fallback or protocol replacement.

### Verification and required evidence
- Golden fixtures agree across applicable platforms and compatibility combinations; rejected inputs leave bounded state.
- Document unsupported combinations and migration prerequisites.

- Record revision, changed files, hosted evidence, limitations and exceptions. Preserve unfinished work and project memory. Follow AGENTS.md for offline Graphify and checkpoints.
- Compilation, tests, scans and benchmarks are for authorized free GitHub-hosted runners only. No subagents, paid APIs, unapproved dependencies, external data uploads, production changes or security bypasses.

### Reference material (consult only as needed)
- https://protobuf.dev/programming-guides/proto3/
- https://www.rfc-editor.org/rfc/rfc9000.html

<!-- routerx-skill-pack-v1:end -->
