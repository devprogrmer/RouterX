---
name: routerx-support-diagnostics
description: 'Produce useful, redacted support diagnostics without collecting unrelated traffic or personal information.'
---

# routerx-support-diagnostics

<!-- routerx-skill-pack-v1:start -->
## RouterX specialization checklist (v1)

Purpose: Produce useful, redacted support diagnostics without collecting unrelated traffic or personal information.

Use when the task directly concerns this specialization. Do not use for unrelated work. Read the active AGENTS.md and approved acceptance criteria first.

Coordinate with: routerx-privacy-engineering, routerx-network-testing. Read only applicable skills; existing approved contracts and owner constraints take precedence.

### Technical workflow
- Map common failures to safe error codes, relevant component versions and bounded diagnostic fields.
- Redact tokens, credentials, personal paths, subscriber identifiers and packet payloads before export; require user consent for any real support upload.
- Provide actionable local recovery guidance and correlation IDs with limited retention; avoid elevated commands as a default.
- Test synthetic error cases, redaction, bundle size limits and failure handling; never send logs externally without permission.

### Verification and required evidence
- Diagnostic fixtures reveal the failure class without leaking sensitive fields.
- Report unresolved issues and avoid claiming a diagnosis without evidence.

- Record revision, changed files, hosted evidence, limitations and exceptions. Preserve unfinished work and project memory. Follow AGENTS.md for offline Graphify and checkpoints.
- Compilation, tests, scans and benchmarks are for authorized free GitHub-hosted runners only. No subagents, paid APIs, unapproved dependencies, external data uploads, production changes or security bypasses.

### Reference material (consult only as needed)
- https://www.nist.gov/privacy-framework

<!-- routerx-skill-pack-v1:end -->
