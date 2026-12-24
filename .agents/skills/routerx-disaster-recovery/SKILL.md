---
name: routerx-disaster-recovery
description: "Define RTO, RPO, backup integrity, restore verification, failover, rollback, configuration recovery and incident procedures. Use disposable authorized test environments only."
---

# routerx-disaster-recovery

## Objective

Define RTO, RPO, backup integrity, restore verification, failover, rollback, configuration recovery and incident procedures. Use disposable authorized test environments only.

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

Purpose: Plan and verify backup, restore, failover and rollback for approved RouterX components.

Use when the task directly concerns this specialization. Do not use for unrelated work. Read the active AGENTS.md and approved acceptance criteria first.

Coordinate with: routerx-server-automation, disaster-recovery. Read only applicable skills; existing approved contracts and owner constraints take precedence.

### Technical workflow
- Inventory stateful services, keys, config and dependency order; classify criticality and approved RPO/RTO.
- Define encrypted backup retention, access controls, integrity checks and recovery ownership; keep secrets separate.
- Restore synthetic data in disposable hosted fixtures and verify schema, consistency, service readiness and rollback behavior.
- Document containment, failover, communication and recovery steps; do not operate on production or real backups without owner approval.

### Verification and required evidence
- Record restore duration, data age, integrity checks and reconciliation; compare to approved RPO/RTO.
- A backup alone is not proof of recovery; untested external restoration remains pending.

- Record revision, changed files, hosted evidence, limitations and exceptions. Preserve unfinished work and project memory. Follow AGENTS.md for offline Graphify and checkpoints.
- Compilation, tests, scans and benchmarks are for authorized free GitHub-hosted runners only. No subagents, paid APIs, unapproved dependencies, external data uploads, production changes or security bypasses.

### Reference material (consult only as needed)
- https://csrc.nist.gov/pubs/sp/800/61/r3/final

<!-- routerx-skill-pack-v1:end -->
