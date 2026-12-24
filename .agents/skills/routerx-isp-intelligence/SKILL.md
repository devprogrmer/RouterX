---
name: routerx-isp-intelligence
description: 'Evaluate ISP and access-path quality for routing decisions using privacy-preserving measurements.'
---

# routerx-isp-intelligence

<!-- routerx-skill-pack-v1:start -->
## RouterX specialization checklist (v1)

Purpose: Evaluate ISP and access-path quality for routing decisions using privacy-preserving measurements.

Use when the task directly concerns this specialization. Do not use for unrelated work. Read the active AGENTS.md and approved acceptance criteria first.

Coordinate with: routerx-smart-routing, routerx-network-testing. Read only applicable skills; existing approved contracts and owner constraints take precedence.

### Technical workflow
- Define network cohort and sample quality without storing raw subscriber identifiers; separate access, relay and destination effects.
- Compare recent RTT distributions, loss, jitter, congestion windows and reachability over equivalent endpoints and time buckets.
- Handle missing/stale samples, uncertainty and sparse cohorts; use hysteresis and fallback instead of overconfident rankings.
- Validate proposed scoring against replayed synthetic histories and report geographic/provider coverage limits.

### Verification and required evidence
- Show sample count, recency, confidence, score inputs and stability under missing data.
- No unsupported claims about a provider or collection of unrelated subscriber traffic.

- Record revision, changed files, hosted evidence, limitations and exceptions. Preserve unfinished work and project memory. Follow AGENTS.md for offline Graphify and checkpoints.
- Compilation, tests, scans and benchmarks are for authorized free GitHub-hosted runners only. No subagents, paid APIs, unapproved dependencies, external data uploads, production changes or security bypasses.

### Reference material (consult only as needed)
- https://www.rfc-editor.org/rfc/rfc2681.html
- https://www.rfc-editor.org/rfc/rfc3393.html

<!-- routerx-skill-pack-v1:end -->
