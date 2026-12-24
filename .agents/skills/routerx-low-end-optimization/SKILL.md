---
name: routerx-low-end-optimization
description: 'Reduce CPU, memory, GPU and startup overhead on low-resource Windows and Android devices.'
---

# routerx-low-end-optimization

<!-- routerx-skill-pack-v1:start -->
## RouterX specialization checklist (v1)

Purpose: Reduce CPU, memory, GPU and startup overhead on low-resource Windows and Android devices.

Use when the task directly concerns this specialization. Do not use for unrelated work. Read the active AGENTS.md and approved acceptance criteria first.

Coordinate with: routerx-premium-design, rust-performance, compose-performance. Read only applicable skills; existing approved contracts and owner constraints take precedence.

### Technical workflow
- Select approved minimum-device budgets and representative workloads; identify idle, gameplay, reconnect and UI cases.
- Profile allocations, wakeups, thread count, frame timing and startup; distinguish native, UI and network workloads.
- Reduce avoidable work, bound caches, batch noncritical updates and preserve accessibility/reduced-motion options.
- Run before/after regression scenarios with equivalent settings; keep physical low-end device tests separate.

### Verification and required evidence
- Report CPU/RSS/peak memory/frame times and startup distributions against existing budgets.
- Do not trade correctness, security, latency or battery for a single benchmark improvement.

- Record revision, changed files, hosted evidence, limitations and exceptions. Preserve unfinished work and project memory. Follow AGENTS.md for offline Graphify and checkpoints.
- Compilation, tests, scans and benchmarks are for authorized free GitHub-hosted runners only. No subagents, paid APIs, unapproved dependencies, external data uploads, production changes or security bypasses.

### Reference material (consult only as needed)
- https://developer.android.com/topic/performance

<!-- routerx-skill-pack-v1:end -->
