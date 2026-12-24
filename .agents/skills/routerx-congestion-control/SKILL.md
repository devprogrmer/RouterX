---
name: routerx-congestion-control
description: "Review congestion control, pacing, queue management, bandwidth estimation, packet loss, fairness and multipath interactions. Validate under simulated congestion and asymmetric links. Reference RFC 9002."
---

# routerx-congestion-control

## Objective

Review congestion control, pacing, queue management, bandwidth estimation, packet loss, fairness and multipath interactions. Validate under simulated congestion and asymmetric links. Reference RFC 9002.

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

Purpose: Review pacing, congestion windows, fairness and multipath behavior for the approved RouterX transport.

Use when the task directly concerns this specialization. Do not use for unrelated work. Read the active AGENTS.md and approved acceptance criteria first.

Coordinate with: routerx-protocol-engine, routerx-multipath, routerx-network-testing. Read only applicable skills; existing approved contracts and owner constraints take precedence.

### Technical workflow
- Find the existing controller and distinguish congestion signals from random losses and application backpressure.
- Inspect pacing clocks, bytes-in-flight accounting, ACK delay, recovery, queue caps and per-path versus shared bottlenecks.
- Exercise bandwidth changes, competing flows, asymmetry, reordering, loss bursts and path handoff on disposable hosted fixtures.
- Retain interoperable library defaults unless measurements justify an approved change; never disable congestion control for lower apparent ping.

### Verification and required evidence
- Check bounded queues, stable recovery and fairness relative to the baseline.
- Publish throughput, loss, tail delay and fairness measurements under identical scenarios; mark unmeasured cases pending.

- Record revision, changed files, hosted evidence, limitations and exceptions. Preserve unfinished work and project memory. Follow AGENTS.md for offline Graphify and checkpoints.
- Compilation, tests, scans and benchmarks are for authorized free GitHub-hosted runners only. No subagents, paid APIs, unapproved dependencies, external data uploads, production changes or security bypasses.

### Reference material (consult only as needed)
- https://www.rfc-editor.org/rfc/rfc9002.html
- https://www.rfc-editor.org/rfc/rfc8085.html

<!-- routerx-skill-pack-v1:end -->
