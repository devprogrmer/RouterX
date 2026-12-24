---
name: routerx-android-battery
description: "Optimize Android VpnService battery usage, wake locks, timers, background execution, keepalive traffic, CPU utilization and network transitions. Require physical-device evidence for battery acceptance."
---

# routerx-android-battery

## Objective

Optimize Android VpnService battery usage, wake locks, timers, background execution, keepalive traffic, CPU utilization and network transitions. Require physical-device evidence for battery acceptance.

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

Purpose: Reduce Android VpnService battery and background resource use while preserving required connectivity.

Use when the task directly concerns this specialization. Do not use for unrelated work. Read the active AGENTS.md and approved acceptance criteria first.

Coordinate with: routerx-android-networking, android-performance-observability. Read only applicable skills; existing approved contracts and owner constraints take precedence.

### Technical workflow
- Trace service lifecycle, wake locks, timers, keepalives, network callbacks, JNI workers and cancellation paths.
- Prefer event-driven work and bounded wake locks; coalesce timers only when the approved latency contract permits it.
- Measure idle, foreground gameplay, screen-off, reconnect and Wi-Fi/mobile transitions; distinguish CPU, radio and wake time.
- Test permission loss, process death and service stop; do not bypass Android background limits or change user battery settings automatically.

### Verification and required evidence
- Report device/OS, duration, workload, wake-lock duration and energy measurements; hosted proxy metrics are not physical battery proof.
- Verify no leaked locks/workers on stop and no connectivity regressions.

- Record revision, changed files, hosted evidence, limitations and exceptions. Preserve unfinished work and project memory. Follow AGENTS.md for offline Graphify and checkpoints.
- Compilation, tests, scans and benchmarks are for authorized free GitHub-hosted runners only. No subagents, paid APIs, unapproved dependencies, external data uploads, production changes or security bypasses.

### Reference material (consult only as needed)
- https://developer.android.com/topic/performance/power/power-details
- https://developer.android.com/develop/connectivity/vpn

<!-- routerx-skill-pack-v1:end -->
