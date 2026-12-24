---
name: routerx-anti-cheat-compatibility
description: 'Maintain supported game compatibility without circumventing anti-cheat, driver signing or platform restrictions.'
---

# routerx-anti-cheat-compatibility

<!-- routerx-skill-pack-v1:start -->
## RouterX specialization checklist (v1)

Purpose: Maintain supported game compatibility without circumventing anti-cheat, driver signing or platform restrictions.

Use when the task directly concerns this specialization. Do not use for unrelated work. Read the active AGENTS.md and approved acceptance criteria first.

Coordinate with: routerx-game-detection, routerx-windows-networking. Read only applicable skills; existing approved contracts and owner constraints take precedence.

### Technical workflow
- Inventory approved game integration and public vendor policies; distinguish network routing from game-process manipulation.
- Use documented OS networking interfaces and least privilege; do not inject code, tamper with game memory or hide processes/drivers.
- Check route selection, launch/exit cleanup and normal connectivity using approved fixtures; document game/vendor compatibility dependencies.
- If a game or anti-cheat policy blocks operation, fail safely and report the unsupported configuration for owner/vendor review.

### Verification and required evidence
- Record game/version/platform and public policy references; never claim verified compatibility from simulation alone.
- Physical game tests and vendor approval remain external gates; no bypasses.

- Record revision, changed files, hosted evidence, limitations and exceptions. Preserve unfinished work and project memory. Follow AGENTS.md for offline Graphify and checkpoints.
- Compilation, tests, scans and benchmarks are for authorized free GitHub-hosted runners only. No subagents, paid APIs, unapproved dependencies, external data uploads, production changes or security bypasses.

### Reference material (consult only as needed)
- https://learn.microsoft.com/en-us/windows-hardware/drivers/driversecurity/driver-security-checklist

<!-- routerx-skill-pack-v1:end -->
