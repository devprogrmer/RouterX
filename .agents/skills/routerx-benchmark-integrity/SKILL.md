---
name: routerx-benchmark-integrity
description: 'Ensure RouterX performance benchmarks are reproducible and commercial claims are supported by valid comparisons.'
---

# routerx-benchmark-integrity

<!-- routerx-skill-pack-v1:start -->
## RouterX specialization checklist (v1)

Purpose: Ensure RouterX performance benchmarks are reproducible and commercial claims are supported by valid comparisons.

Use when the task directly concerns this specialization. Do not use for unrelated work. Read the active AGENTS.md and approved acceptance criteria first.

Coordinate with: routerx-network-testing, routerx-latency-optimization. Read only applicable skills; existing approved contracts and owner constraints take precedence.

### Technical workflow
- Define hypothesis, metrics, baseline, environment, workloads, seeds, warmup, sample count and stopping rules before measuring.
- Keep hardware/network conditions and versions matched; report failures, timeouts, outliers and sampling limitations instead of cherry-picking.
- Separate synthetic emulator, hosted runner and physical ISP/game evidence; report absolute values and distributions, not only percent improvement.
- Store sanitized reproducible scripts/config and revision-specific results; do not invent favorable data or make unsupported competitive claims.

### Verification and required evidence
- Every reported improvement has comparable baseline, units, sample count and uncertainty/limitations.
- External performance claims require appropriate real-world evidence and owner-approved publication.

- Record revision, changed files, hosted evidence, limitations and exceptions. Preserve unfinished work and project memory. Follow AGENTS.md for offline Graphify and checkpoints.
- Compilation, tests, scans and benchmarks are for authorized free GitHub-hosted runners only. No subagents, paid APIs, unapproved dependencies, external data uploads, production changes or security bypasses.

### Reference material (consult only as needed)
- https://www.rfc-editor.org/rfc/rfc2681.html
- https://www.rfc-editor.org/rfc/rfc3393.html

<!-- routerx-skill-pack-v1:end -->
