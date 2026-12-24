---
name: routerx-windows-driver-security
description: "Audit WFP, Wintun, privileged services, driver trust, signing, IPC authorization, buffer validation, resource cleanup and least privilege. Follow Microsoft driver security guidance. Never bypass OS or anti-cheat safeguards."
---

# routerx-windows-driver-security

## Objective

Audit WFP, Wintun, privileged services, driver trust, signing, IPC authorization, buffer validation, resource cleanup and least privilege. Follow Microsoft driver security guidance. Never bypass OS or anti-cheat safeguards.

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

Purpose: Audit Windows WFP/Wintun integration, privileged services, driver trust and local IPC security.

Use when the task directly concerns this specialization. Do not use for unrelated work. Read the active AGENTS.md and approved acceptance criteria first.

Coordinate with: routerx-windows-networking, routerx-release-engineering. Read only applicable skills; existing approved contracts and owner constraints take precedence.

### Technical workflow
- Map user-mode versus kernel boundaries, required privileges, service identities and driver package origin.
- Review service and IPC ACLs, peer identity, untrusted length/index handling, buffer ownership and cleanup on partial initialization.
- Prefer supported WFP and existing signed driver interfaces; check version and platform compatibility without disabling OS protections.
- Use authorized fixtures for malformed IPC, unprivileged access denial, upgrade/uninstall cleanup and recovery; keep physical driver validation pending.

### Verification and required evidence
- Unprivileged fixtures cannot invoke privileged operations outside policy; resource cleanup and signing provenance are recorded.
- Never disable signing, HVCI or anti-cheat; real driver compatibility requires approved physical evidence.

- Record revision, changed files, hosted evidence, limitations and exceptions. Preserve unfinished work and project memory. Follow AGENTS.md for offline Graphify and checkpoints.
- Compilation, tests, scans and benchmarks are for authorized free GitHub-hosted runners only. No subagents, paid APIs, unapproved dependencies, external data uploads, production changes or security bypasses.

### Reference material (consult only as needed)
- https://learn.microsoft.com/en-us/windows-hardware/drivers/driversecurity/driver-security-checklist
- https://learn.microsoft.com/en-us/windows-hardware/drivers/install/windows-driver-signing-tutorial

<!-- routerx-skill-pack-v1:end -->
