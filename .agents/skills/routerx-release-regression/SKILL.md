---
name: routerx-release-regression
description: 'Prevent reintroduction of verified RouterX failures and qualify release candidates against approved gates.'
---

# routerx-release-regression

<!-- routerx-skill-pack-v1:start -->
## RouterX specialization checklist (v1)

Purpose: Prevent reintroduction of verified RouterX failures and qualify release candidates against approved gates.

Use when the task directly concerns this specialization. Do not use for unrelated work. Read the active AGENTS.md and approved acceptance criteria first.

Coordinate with: routerx-release-engineering, routerx-cross-platform-testing. Read only applicable skills; existing approved contracts and owner constraints take precedence.

### Technical workflow
- Map each fixed bug and acceptance item to the exact regression fixture, platform and previous failure signature.
- Prioritize changed contracts, high-risk flows, installer/update behavior, network reconnect and bilingual UI.
- Run authorized revision-specific hosted tests and compare to known baseline; record flaky/skipped cases without suppressing checks.
- Ensure rollback artifacts and unresolved physical/signing/production gates are reported separately.

### Verification and required evidence
- Each required gate links to exact revision, run and test result; failures or missing evidence block verified status.
- No public release or deployment without explicit owner approval.

- Record revision, changed files, hosted evidence, limitations and exceptions. Preserve unfinished work and project memory. Follow AGENTS.md for offline Graphify and checkpoints.
- Compilation, tests, scans and benchmarks are for authorized free GitHub-hosted runners only. No subagents, paid APIs, unapproved dependencies, external data uploads, production changes or security bypasses.

### Reference material (consult only as needed)
- https://slsa.dev/

<!-- routerx-skill-pack-v1:end -->
