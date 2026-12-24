---
name: routerx-latency-optimization
description: "Optimize gaming RTT, jitter, bufferbloat, queue latency, packet scheduling, p50/p95/p99 latency and routing stability. Require controlled baseline comparisons and regression evidence."
---

# routerx-latency-optimization

## Objective

Optimize gaming RTT, jitter, bufferbloat, queue latency, packet scheduling, p50/p95/p99 latency and routing stability. Require controlled baseline comparisons and regression evidence.

## Mandatory workflow

1. Read AGENTS.md and the relevant project documentation.
2. Identify the current implementation and acceptance criteria.
3. Apply all relevant existing general and RouterX skills.
4. Verify findings against actual source code.
5. Establish measurable baselines before optimization.
6. Preserve existing functionality and unfinished user changes.
7. Use only authorized free GitHub-hosted runners for validation.
8. Do not bypass security, signing or operating-system safeguards.
9. Record verified results, regressions and remaining blockers.
10. Update Graphify and project memory as required by AGENTS.md.

## Evidence requirements

- Source files and affected components.
- Relevant tests and acceptance criteria.
- Before and after measurements where applicable.
- Hosted CI evidence and exact revision.
- Remaining limitations and external validation gates.

Never fabricate results or claim unverified completion.
Never expand the approved project scope automatically.

<!-- routerx-skill-pack-v1:start -->
## RouterX specialization checklist (v1)

Purpose: Measure and reduce game traffic RTT, tail latency, jitter and queue delay without sacrificing reliability.

Use when the task directly concerns this specialization. Do not use for unrelated work. Read the active AGENTS.md and approved acceptance criteria first.

Coordinate with: routerx-network-testing, routerx-smart-routing, network-performance. Read only applicable skills; existing approved contracts and owner constraints take precedence.

### Technical workflow
- Identify the exact flow, direction, path and timestamp boundaries; separate local processing, tunnel, relay and Internet delay.
- Compare direct and accelerated paths using identical workloads, regions, packet sizes, seeds and warmup; include idle and loaded links.
- Measure p50/p95/p99 RTT, delay variation, loss, CPU and queue depth; correlate with source and trace events.
- Change one bottleneck at a time; bound queues and pacing using the existing transport contract; revert regressions rather than hiding them.

### Verification and required evidence
- Report sample counts, measurement definitions, environment, revision and raw aggregated distributions.
- Apply approved latency/loss/CPU budgets; if none exist, propose a budget and mark acceptance pending.
- Physical ISP/game measurements remain external gates; do not extrapolate emulator results.

- Record revision, changed files, hosted evidence, limitations and exceptions. Preserve unfinished work and project memory. Follow AGENTS.md for offline Graphify and checkpoints.
- Compilation, tests, scans and benchmarks are for authorized free GitHub-hosted runners only. No subagents, paid APIs, unapproved dependencies, external data uploads, production changes or security bypasses.

### Reference material (consult only as needed)
- https://www.rfc-editor.org/rfc/rfc3393.html
- https://www.rfc-editor.org/rfc/rfc2681.html

<!-- routerx-skill-pack-v1:end -->
