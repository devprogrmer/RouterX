---
name: routerx-network-resource-exhaustion
description: 'Bound memory, CPU, sockets, queues and session state in the relay and client data paths.'
---

# routerx-network-resource-exhaustion

<!-- routerx-skill-pack-v1:start -->
## RouterX specialization checklist (v1)

Purpose: Bound memory, CPU, sockets, queues and session state in the relay and client data paths.

Use when the task directly concerns this specialization. Do not use for unrelated work. Read the active AGENTS.md and approved acceptance criteria first.

Coordinate with: routerx-anti-ddos, routerx-congestion-control. Read only applicable skills; existing approved contracts and owner constraints take precedence.

### Technical workflow
- Trace allocations and ownership from ingress to teardown; locate per-packet work, retry loops, pending handshakes and queues.
- Enforce documented size, concurrency, timeout and per-principal/global limits at appropriate boundaries; prefer bounded data structures.
- Define backpressure and shedding with predictable errors, cancellation and cleanup on partial failure.
- Exercise controlled synthetic limit-boundary and long-duration workloads on authorized disposable fixtures only.

### Verification and required evidence
- Report peak resource use, queue occupancy, rejections and recovery; verify teardown restores bounded state.
- Do not claim resistance to real Internet-scale attacks from fixture results.

- Record revision, changed files, hosted evidence, limitations and exceptions. Preserve unfinished work and project memory. Follow AGENTS.md for offline Graphify and checkpoints.
- Compilation, tests, scans and benchmarks are for authorized free GitHub-hosted runners only. No subagents, paid APIs, unapproved dependencies, external data uploads, production changes or security bypasses.

### Reference material (consult only as needed)
- https://api-security.owasp.org/editions/2023/en/0x11-t10/
- https://www.rfc-editor.org/rfc/rfc9000.html

<!-- routerx-skill-pack-v1:end -->
